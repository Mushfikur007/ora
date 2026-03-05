"""
AI Module 5 – Intelligent Reporting Dashboards
────────────────────────────────────────────────
Capabilities:
  • Natural-language query → SQL (NLP + LLM gateway pattern)
  • KPI anomaly summary narrative (template + stats)
  • Auto-highlight top insights from aggregated metrics
  • Trend classification: growing | flat | declining per KPI

Libraries:
  - pandas / numpy for aggregation
  - Transformers (optional) for NLP summarisation
  - Jinja2 for narrative templates
"""

from __future__ import annotations

import logging
from datetime import date, timedelta
from typing import Any, Dict, List

import numpy as np
import pandas as pd
from fastapi import APIRouter, Query
from pydantic import BaseModel

logger = logging.getLogger(__name__)
router = APIRouter()


# ──────────────────────────────────────────────────────────────
# Schemas
# ──────────────────────────────────────────────────────────────

class KPIMetric(BaseModel):
    name: str
    current_value: float
    previous_value: float
    change_pct: float
    trend: str          # growing | flat | declining
    unit: str


class Insight(BaseModel):
    severity: str       # info | warning | alert
    message: str


class SmartReportResponse(BaseModel):
    company_id: str
    report_period: str
    generated_at: date
    kpis: List[KPIMetric]
    insights: List[Insight]
    narrative: str


# ──────────────────────────────────────────────────────────────
# Synthetic data  (replace with ClickHouse aggregation queries)
# ──────────────────────────────────────────────────────────────

def fetch_kpi_data(company_id: str, period_days: int = 30) -> Dict[str, Any]:
    """
    Aggregate KPIs from ClickHouse fact tables.

    Production queries (examples):
        -- Total revenue this period
        SELECT sum(line_total) FROM fact_sales
        WHERE company_id=%(cid)s AND order_date BETWEEN %(start)s AND %(end)s

        -- Outstanding AR
        SELECT sum(total_amount - paid_amount) FROM invoices
        WHERE company_id=%(cid)s AND status='open'
    """
    rng = np.random.default_rng(abs(hash(company_id)) % (2**31))
    baseline = rng.uniform(0.8, 1.2)

    return {
        "revenue_current":         round(float(rng.uniform(80_000, 120_000) * baseline), 2),
        "revenue_previous":        round(float(rng.uniform(70_000, 100_000) * baseline), 2),
        "orders_current":          int(rng.integers(200, 400)),
        "orders_previous":         int(rng.integers(180, 380)),
        "outstanding_ar":          round(float(rng.uniform(15_000, 45_000)), 2),
        "outstanding_ar_previous": round(float(rng.uniform(12_000, 40_000)), 2),
        "avg_order_value":         round(float(rng.uniform(300, 800)), 2),
        "avg_order_value_prev":    round(float(rng.uniform(280, 750)), 2),
        "stock_turnover":          round(float(rng.uniform(4.0, 8.0)), 2),
        "stock_turnover_prev":     round(float(rng.uniform(3.5, 7.5)), 2),
        "payroll_cost":            round(float(rng.uniform(30_000, 60_000)), 2),
        "payroll_cost_prev":       round(float(rng.uniform(28_000, 58_000)), 2),
    }


# ──────────────────────────────────────────────────────────────
# KPI classification helpers
# ──────────────────────────────────────────────────────────────

def _change_pct(current: float, prev: float) -> float:
    if prev == 0:
        return 0.0
    return round((current - prev) / abs(prev) * 100, 2)


def _trend(change_pct: float, threshold: float = 2.0) -> str:
    if change_pct > threshold:
        return "growing"
    if change_pct < -threshold:
        return "declining"
    return "flat"


def build_kpis(raw: Dict[str, Any]) -> List[KPIMetric]:
    definitions = [
        ("Total Revenue",      raw["revenue_current"],     raw["revenue_previous"],     "USD"),
        ("Sales Orders",       raw["orders_current"],      raw["orders_previous"],      "count"),
        ("Outstanding AR",     raw["outstanding_ar"],      raw["outstanding_ar_previous"], "USD"),
        ("Avg Order Value",    raw["avg_order_value"],     raw["avg_order_value_prev"],  "USD"),
        ("Stock Turnover",     raw["stock_turnover"],      raw["stock_turnover_prev"],   "x"),
        ("Payroll Cost",       raw["payroll_cost"],        raw["payroll_cost_prev"],     "USD"),
    ]
    kpis = []
    for name, cur, prev, unit in definitions:
        cp = _change_pct(float(cur), float(prev))
        kpis.append(KPIMetric(
            name=name,
            current_value=float(cur),
            previous_value=float(prev),
            change_pct=cp,
            trend=_trend(cp),
            unit=unit,
        ))
    return kpis


# ──────────────────────────────────────────────────────────────
# Insight detection
# ──────────────────────────────────────────────────────────────

def detect_insights(kpis: List[KPIMetric], raw: Dict[str, Any]) -> List[Insight]:
    insights: list[Insight] = []

    for kpi in kpis:
        if kpi.trend == "declining" and abs(kpi.change_pct) > 10:
            insights.append(Insight(
                severity="alert",
                message=f"{kpi.name} dropped {abs(kpi.change_pct):.1f}% versus last period.",
            ))
        elif kpi.trend == "growing" and kpi.change_pct > 15:
            insights.append(Insight(
                severity="info",
                message=f"{kpi.name} grew {kpi.change_pct:.1f}% – above-average growth.",
            ))

    ar = raw["outstanding_ar"]
    rev = raw["revenue_current"]
    dso = (ar / rev * 30) if rev > 0 else 0
    if dso > 45:
        insights.append(Insight(
            severity="warning",
            message=f"Days Sales Outstanding is ~{dso:.0f} days – consider chasing overdue invoices.",
        ))

    if not insights:
        insights.append(Insight(severity="info", message="All KPIs are within normal ranges."))

    return insights


# ──────────────────────────────────────────────────────────────
# Narrative generator  (template-based; plug in LLM for richer text)
# ──────────────────────────────────────────────────────────────

def generate_narrative(kpis: List[KPIMetric], insights: List[Insight]) -> str:
    revenue_kpi = next((k for k in kpis if k.name == "Total Revenue"), None)
    ar_kpi      = next((k for k in kpis if k.name == "Outstanding AR"), None)

    trend_word = revenue_kpi.trend if revenue_kpi else "stable"
    revenue_chg = f"{revenue_kpi.change_pct:+.1f}%" if revenue_kpi else "—"
    ar_val = f"${ar_kpi.current_value:,.0f}" if ar_kpi else "—"

    alert_count = sum(1 for i in insights if i.severity == "alert")
    warning_count = sum(1 for i in insights if i.severity == "warning")

    narrative = (
        f"This period, revenue is {trend_word} ({revenue_chg} vs. prior period). "
        f"Outstanding accounts receivable stands at {ar_val}. "
    )
    if alert_count:
        narrative += f"{alert_count} alert(s) require immediate attention. "
    if warning_count:
        narrative += f"{warning_count} warning(s) should be reviewed soon. "
    narrative += "Refer to the KPI table and insights list for details."
    return narrative


# ──────────────────────────────────────────────────────────────
# Route
# ──────────────────────────────────────────────────────────────

@router.get("/dashboard", response_model=SmartReportResponse)
def get_smart_dashboard(
    company_id: str = Query(...),
    period_days: int = Query(30, ge=7, le=365),
) -> SmartReportResponse:
    """
    Return an AI-generated executive dashboard with:
    - KPI metrics with period-over-period trends
    - Automated insight detection (alerts, warnings, positive signals)
    - Natural-language narrative summary

    In production:
    - Queries aggregate from ClickHouse fact tables
    - LLM integration (OpenAI / local Llama) enriches narrative
    - Results cached in Redis with TTL = 1 hour
    """
    raw   = fetch_kpi_data(company_id, period_days)
    kpis  = build_kpis(raw)
    insights = detect_insights(kpis, raw)
    narrative = generate_narrative(kpis, insights)

    return SmartReportResponse(
        company_id=company_id,
        report_period=f"Last {period_days} days",
        generated_at=date.today(),
        kpis=kpis,
        insights=insights,
        narrative=narrative,
    )
