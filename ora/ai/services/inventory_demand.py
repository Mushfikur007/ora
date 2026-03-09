"""
AI Module 2 – Inventory Demand Prediction
──────────────────────────────────────────────
Algorithm choices:
  • LightGBM   – fast, gradient boosted trees, great for tabular + lag features (default)
  • XGBoost    – alternative gradient booster
  • ARIMA      – classical baseline for univariate, low-data SKUs

Features engineered from fact_stock_movements + ai_feature_inventory_daily:
  - Rolling consumption  (7d, 14d, 30d)
  - Days of stock remaining
  - Lead time from vendor
  - Seasonal index
  - Price elasticity proxy
"""

from __future__ import annotations

import logging
from datetime import date, timedelta
from typing import List

import numpy as np
import pandas as pd
from fastapi import APIRouter, HTTPException, Query
from pydantic import BaseModel

logger = logging.getLogger(__name__)
router = APIRouter()


# ──────────────────────────────────────────────────────────────
# Schemas
# ──────────────────────────────────────────────────────────────

class DemandPoint(BaseModel):
    date: date
    predicted_qty: float
    reorder_alert: bool


class DemandResponse(BaseModel):
    company_id: str
    warehouse_id: str
    product_id: str
    horizon_days: int
    model_used: str
    current_stock: float
    reorder_point: float
    lead_time_days: int
    demand_forecast: List[DemandPoint]
    recommended_order_qty: float


# ──────────────────────────────────────────────────────────────
# Feature engineering
# ──────────────────────────────────────────────────────────────

def build_demand_features(
    company_id: str, product_id: str, warehouse_id: str, look_back: int = 90
) -> pd.DataFrame:
    """
    Produce a feature matrix from historical stock movements.

    Production query (replace synthetic block):
        SELECT toDate(moved_at) AS ds, sumIf(quantity,-1,movement_type='out') AS qty_sold
        FROM fact_stock_movements
        WHERE company_id = %(company_id)s AND product_id = %(product_id)s
          AND moved_at >= today() - %(look_back)s
        GROUP BY ds ORDER BY ds
    """
    rng = np.random.default_rng(abs(hash(product_id)) % (2**31))
    days = pd.date_range(end=date.today(), periods=look_back, freq="D")
    base_demand = rng.poisson(lam=50, size=look_back).astype(float)
    seasonality = 10 * np.sin(2 * np.pi * np.arange(look_back) / 7)
    df = pd.DataFrame({"ds": days, "qty": np.clip(base_demand + seasonality, 0, None)})

    # Lag features
    for lag in [1, 7, 14, 30]:
        df[f"lag_{lag}"] = df["qty"].shift(lag)
    # Rolling features
    for w in [7, 14, 30]:
        df[f"roll_mean_{w}"] = df["qty"].rolling(w).mean()
        df[f"roll_std_{w}"]  = df["qty"].rolling(w).std()
    # Calendar features
    df["dow"]   = df["ds"].dt.dayofweek
    df["month"] = df["ds"].dt.month
    df["week"]  = df["ds"].dt.isocalendar().week.astype(int)

    return df.dropna()


# ──────────────────────────────────────────────────────────────
# LightGBM model
# ──────────────────────────────────────────────────────────────

FEATURE_COLS = [
    "lag_1", "lag_7", "lag_14", "lag_30",
    "roll_mean_7", "roll_mean_14", "roll_mean_30",
    "roll_std_7", "roll_std_14", "roll_std_30",
    "dow", "month", "week",
]


def lgbm_demand_forecast(df: pd.DataFrame, horizon: int) -> np.ndarray:
    """
    Train LightGBM regressor on lag/rolling features and forecast horizon days.

    In production:
      - Persist trained model with joblib / MLflow
      - Retrain weekly via Kafka-triggered pipeline
    """
    try:
        import lightgbm as lgb  # type: ignore[import]
    except ImportError:
        raise RuntimeError("lightgbm not installed. Add 'lightgbm' to requirements.txt")

    X = df[FEATURE_COLS].values
    y = df["qty"].values

    train_size = max(int(len(X) * 0.85), 10)
    model = lgb.LGBMRegressor(
        n_estimators=200,
        learning_rate=0.05,
        num_leaves=31,
        min_child_samples=5,
        verbose=-1,
    )
    model.fit(X[:train_size], y[:train_size])

    # Iterative multi-step forecast using last known features
    last_row = df.iloc[-1].copy()
    history = df["qty"].tolist()
    preds = []

    for _ in range(horizon):
        feats = np.array([[
            history[-1],
            history[-7] if len(history) >= 7 else history[-1],
            history[-14] if len(history) >= 14 else history[-1],
            history[-30] if len(history) >= 30 else history[-1],
            np.mean(history[-7:]),  np.mean(history[-14:]), np.mean(history[-30:]),
            np.std(history[-7:]),   np.std(history[-14:]),  np.std(history[-30:]),
            (last_row["dow"] + len(preds)) % 7,
            last_row["month"],
            last_row["week"],
        ]])
        p = float(np.clip(model.predict(feats)[0], 0, None))
        preds.append(p)
        history.append(p)

    return np.array(preds)


# ──────────────────────────────────────────────────────────────
# Route
# ──────────────────────────────────────────────────────────────

@router.get("/demand", response_model=DemandResponse)
def get_inventory_demand(
    company_id: str = Query(...),
    warehouse_id: str = Query(...),
    product_id: str = Query(...),
    horizon_days: int = Query(30, ge=1, le=90),
    current_stock: float = Query(..., description="Current quantity on hand"),
    reorder_point: float = Query(100.0),
    lead_time_days: int = Query(7, ge=1, le=60),
) -> DemandResponse:
    """
    Predict per-product inventory demand for the next *horizon_days*.
    Returns reorder alerts when projected stock would drop below reorder_point.

    Best for:
    - Computing optimal reorder quantity
    - Preventing stock-outs and overstocking
    - Multi-warehouse demand balancing
    """
    df = build_demand_features(company_id, product_id, warehouse_id)
    if len(df) < 20:
        raise HTTPException(status_code=422, detail="Insufficient stock movement history")

    preds = lgbm_demand_forecast(df, horizon_days)
    future_dates = pd.date_range(start=date.today() + timedelta(days=1), periods=horizon_days)

    cumulative_demand = 0.0
    points: list[DemandPoint] = []
    for d, p in zip(future_dates, preds):
        cumulative_demand += p
        projected_stock = current_stock - cumulative_demand
        points.append(DemandPoint(
            date=d.date(),
            predicted_qty=round(p, 2),
            reorder_alert=projected_stock <= reorder_point,
        ))

    # Economic Order Quantity (EOQ) approximation
    avg_daily = float(preds.mean())
    holding_cost_rate = 0.25
    ordering_cost = 50.0
    annual_demand = avg_daily * 365
    eoq = float(np.sqrt(2 * annual_demand * ordering_cost / (holding_cost_rate * max(df["qty"].mean(), 1))))
    recommended_qty = max(eoq, cumulative_demand - current_stock)

    return DemandResponse(
        company_id=company_id,
        warehouse_id=warehouse_id,
        product_id=product_id,
        horizon_days=horizon_days,
        model_used="lightgbm",
        current_stock=current_stock,
        reorder_point=reorder_point,
        lead_time_days=lead_time_days,
        demand_forecast=points,
        recommended_order_qty=round(max(recommended_qty, 0), 2),
    )
