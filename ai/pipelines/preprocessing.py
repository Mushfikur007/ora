"""
ORA ERP – Data Preprocessing Pipeline
──────────────────────────────────────
Reads raw transactional data from CockroachDB / ClickHouse,
cleans / transforms it, and writes to ClickHouse feature store.

Run modes:
  python -m ai.pipelines.preprocessing --mode full
  python -m ai.pipelines.preprocessing --mode incremental --since 2026-02-01

Triggered automatically via Kafka event or Kubernetes CronJob.
"""

from __future__ import annotations

import argparse
import logging
import os
from datetime import date, timedelta
from typing import Iterator

import numpy as np
import pandas as pd

logger = logging.getLogger(__name__)
logging.basicConfig(level=logging.INFO, format="%(asctime)s %(levelname)s %(message)s")


# ──────────────────────────────────────────────────────────────
# Config  (read from environment / .env)
# ──────────────────────────────────────────────────────────────

COCKROACH_URL   = os.getenv("COCKROACH_URL",   "postgresql://root@localhost:26257/ora?sslmode=disable")
CLICKHOUSE_HOST = os.getenv("CLICKHOUSE_HOST", "localhost")
CLICKHOUSE_PORT = int(os.getenv("CLICKHOUSE_PORT", "8123"))
CLICKHOUSE_DB   = os.getenv("CLICKHOUSE_DB",   "ora_analytics")
BATCH_SIZE      = int(os.getenv("PIPELINE_BATCH_SIZE", "10000"))


# ──────────────────────────────────────────────────────────────
# Source adapters
# ──────────────────────────────────────────────────────────────

def read_cockroachdb(query: str) -> pd.DataFrame:
    """
    Read from CockroachDB using SQLAlchemy.

    Install: pip install sqlalchemy psycopg2-binary
    """
    try:
        from sqlalchemy import create_engine  # type: ignore[import]
        engine = create_engine(COCKROACH_URL, connect_args={"options": "-csearch_path=public"})
        return pd.read_sql(query, engine)
    except Exception as exc:
        logger.warning("CockroachDB unavailable (%s) – returning empty DataFrame", exc)
        return pd.DataFrame()


def read_clickhouse(query: str) -> pd.DataFrame:
    """
    Read from ClickHouse via HTTP JSON interface.

    Install: pip install clickhouse-connect
    """
    try:
        import clickhouse_connect  # type: ignore[import]
        client = clickhouse_connect.get_client(
            host=CLICKHOUSE_HOST, port=CLICKHOUSE_PORT, database=CLICKHOUSE_DB
        )
        return client.query_df(query)
    except Exception as exc:
        logger.warning("ClickHouse unavailable (%s) – returning empty DataFrame", exc)
        return pd.DataFrame()


def write_clickhouse(df: pd.DataFrame, table: str) -> None:
    """
    Write processed features back to ClickHouse.
    Uses INSERT via clickhouse-connect for batch efficiency.
    """
    if df.empty:
        logger.info("Nothing to write to %s", table)
        return
    try:
        import clickhouse_connect  # type: ignore[import]
        client = clickhouse_connect.get_client(
            host=CLICKHOUSE_HOST, port=CLICKHOUSE_PORT, database=CLICKHOUSE_DB
        )
        client.insert_df(table, df)
        logger.info("Wrote %d rows to %s", len(df), table)
    except Exception as exc:
        logger.error("Failed to write to ClickHouse (%s)", exc)


# ──────────────────────────────────────────────────────────────
# Cleaning helpers
# ──────────────────────────────────────────────────────────────

def impute_numeric(df: pd.DataFrame, cols: list[str]) -> pd.DataFrame:
    """Fill NaN in numeric columns with column median."""
    for col in cols:
        if col in df.columns:
            median = df[col].median()
            df[col] = df[col].fillna(median if not np.isnan(median) else 0)
    return df


def clip_outliers_iqr(df: pd.DataFrame, col: str, factor: float = 3.0) -> pd.DataFrame:
    """Clip extreme outliers using IQR method."""
    q1, q3 = df[col].quantile([0.25, 0.75])
    iqr = q3 - q1
    lower, upper = q1 - factor * iqr, q3 + factor * iqr
    df[col] = df[col].clip(lower, upper)
    return df


def drop_duplicates_safe(df: pd.DataFrame, subset: list[str]) -> pd.DataFrame:
    """Drop duplicates, log how many were removed."""
    before = len(df)
    df = df.drop_duplicates(subset=subset)
    removed = before - len(df)
    if removed:
        logger.info("Dropped %d duplicate rows on %s", removed, subset)
    return df


# ──────────────────────────────────────────────────────────────
# Pipeline steps
# ──────────────────────────────────────────────────────────────

def step_sales_features(since: date) -> None:
    """
    ETL: sale_order_lines (CockroachDB) → ai_feature_sales_daily (ClickHouse)
    """
    logger.info("Step: sales_features since=%s", since)

    query = f"""
        SELECT
            sol.order_id,
            so.company_id::text         AS company_id,
            sol.product_id::text        AS product_id,
            so.order_date::date         AS order_date,
            sol.quantity,
            sol.unit_price,
            sol.line_total,
            sol.discount_pct,
            COALESCE(sol.tax_rate * sol.line_total, 0) AS tax_amount
        FROM sale_order_lines sol
        JOIN sale_orders so ON so.id = sol.order_id
        WHERE so.status IN ('confirmed','delivered','invoiced')
          AND so.order_date >= '{since}'
    """
    raw = read_cockroachdb(query)
    if raw.empty:
        logger.info("No sales data found since %s", since)
        return

    raw = impute_numeric(raw, ["quantity", "unit_price", "line_total", "tax_amount"])
    raw = clip_outliers_iqr(raw, "line_total")
    raw = drop_duplicates_safe(raw, ["order_id", "product_id"])

    # Daily aggregation
    raw["order_date"] = pd.to_datetime(raw["order_date"]).dt.date
    agg = (
        raw.groupby(["order_date", "company_id", "product_id"])
        .agg(
            total_quantity=("quantity", "sum"),
            total_revenue=("line_total", "sum"),
            order_count=("order_id", "nunique"),
            avg_discount=("discount_pct", "mean"),
        )
        .reset_index()
    )

    # Rolling features (compute before writing)
    agg = agg.sort_values(["company_id", "product_id", "order_date"])
    agg["rolling_7d_qty"]  = agg.groupby(["company_id", "product_id"])["total_quantity"].transform(
        lambda s: s.rolling(7,  min_periods=1).sum()
    )
    agg["rolling_30d_qty"] = agg.groupby(["company_id", "product_id"])["total_quantity"].transform(
        lambda s: s.rolling(30, min_periods=1).sum()
    )
    agg.rename(columns={"order_date": "snapshot_date"}, inplace=True)

    write_clickhouse(agg, "ai_feature_sales_daily")


def step_inventory_features(since: date) -> None:
    """
    ETL: stock_movements (CockroachDB) → ai_feature_inventory_daily (ClickHouse)
    """
    logger.info("Step: inventory_features since=%s", since)

    query = f"""
        SELECT
            sm.company_id::text   AS company_id,
            sm.product_id::text   AS product_id,
            sm.warehouse_id::text AS warehouse_id,
            sm.moved_at::date     AS move_date,
            sm.movement_type,
            sm.quantity
        FROM stock_movements sm
        WHERE sm.moved_at >= '{since}'
    """
    raw = read_cockroachdb(query)
    if raw.empty:
        return

    raw["move_date"] = pd.to_datetime(raw["move_date"]).dt.date
    out_mask = raw["movement_type"] == "out"
    raw["qty_out"] = np.where(out_mask, raw["quantity"], 0)

    agg = (
        raw.groupby(["move_date", "company_id", "product_id", "warehouse_id"])
        .agg(qty_consumed=("qty_out", "sum"))
        .reset_index()
    )
    agg = agg.sort_values(["company_id", "product_id", "warehouse_id", "move_date"])

    grp_key = ["company_id", "product_id", "warehouse_id"]
    agg["qty_consumed_7d"]  = agg.groupby(grp_key)["qty_consumed"].transform(
        lambda s: s.rolling(7,  min_periods=1).sum()
    )
    agg["qty_consumed_30d"] = agg.groupby(grp_key)["qty_consumed"].transform(
        lambda s: s.rolling(30, min_periods=1).sum()
    )
    agg.rename(columns={"move_date": "snapshot_date"}, inplace=True)
    agg["qty_on_hand"]   = 0.0  # join with stock table in extended version
    agg["days_of_stock"] = 0.0  # = qty_on_hand / avg_daily_consumption

    write_clickhouse(agg, "ai_feature_inventory_daily")


def step_financial_facts(since: date) -> None:
    """
    ETL: journal_entry_lines (CockroachDB) → fact_financial_txns (ClickHouse)
    """
    logger.info("Step: financial_facts since=%s", since)

    query = f"""
        SELECT
            je.company_id::text   AS company_id,
            je.entry_date::date   AS txn_date,
            jel.account_id::text  AS account_id,
            a.account_type        AS account_type,
            jel.debit,
            jel.credit,
            jel.entry_id::text    AS entry_id
        FROM journal_entry_lines jel
        JOIN journal_entries je ON je.id = jel.entry_id
        JOIN accounts a ON a.id = jel.account_id
        WHERE je.status = 'posted'
          AND je.entry_date >= '{since}'
    """
    raw = read_cockroachdb(query)
    if raw.empty:
        return

    raw = impute_numeric(raw, ["debit", "credit"])
    write_clickhouse(raw, "fact_financial_txns")


# ──────────────────────────────────────────────────────────────
# Entry point
# ──────────────────────────────────────────────────────────────

def run_pipeline(mode: str, since: date | None) -> None:
    if mode == "full":
        since = date(2020, 1, 1)
    elif since is None:
        since = date.today() - timedelta(days=1)

    logger.info("Starting ERP preprocessing pipeline (mode=%s, since=%s)", mode, since)
    step_sales_features(since)
    step_inventory_features(since)
    step_financial_facts(since)
    logger.info("Pipeline complete")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description="ORA ERP preprocessing pipeline")
    parser.add_argument("--mode", choices=["full", "incremental"], default="incremental")
    parser.add_argument("--since", type=date.fromisoformat, default=None)
    args = parser.parse_args()
    run_pipeline(args.mode, args.since)
