"""
AI Module 1 – Sales Forecasting per Company
──────────────────────────────────────────────
Algorithm choices:
  • Prophet   – fast, interpretable, handles seasonality + holidays (default)
  • LSTM      – sequence model for longer histories (> 2 years of data)
  • LightGBM  – tabular time-series when feature-rich dataset exists

Data source: ClickHouse  fact_sales  →  ai_feature_sales_daily
"""

from __future__ import annotations

import logging
from datetime import date, timedelta
from functools import lru_cache
from typing import List

import numpy as np
import pandas as pd
from fastapi import APIRouter, HTTPException, Query
from pydantic import BaseModel

logger = logging.getLogger(__name__)
router = APIRouter()


# ──────────────────────────────────────────────────────────────
# Pydantic schemas
# ──────────────────────────────────────────────────────────────

class ForecastPoint(BaseModel):
    ds: date
    yhat: float
    yhat_lower: float
    yhat_upper: float


class ForecastResponse(BaseModel):
    company_id: str
    product_id: str | None
    horizon_days: int
    model_used: str
    forecast: List[ForecastPoint]


# ──────────────────────────────────────────────────────────────
# Feature loading  (from ClickHouse via pandas + clickhouse-connect)
# ──────────────────────────────────────────────────────────────

def load_sales_history(
    company_id: str,
    product_id: str | None,
    lookback_days: int = 365,
) -> pd.DataFrame:
    """
    Pull daily aggregated revenue from ClickHouse feature store.
    Returns DataFrame with columns: ds (date), y (total_revenue).

    In production replace the synthetic data block below with:
        import clickhouse_connect
        client = clickhouse_connect.get_client(host=settings.CLICKHOUSE_HOST)
        df = client.query_df(query)
    """
    # ── Synthetic data for local dev / tests ────────────────────
    rng = np.random.default_rng(seed=abs(hash(company_id)) % (2**31))
    dates = pd.date_range(end=date.today(), periods=lookback_days, freq="D")
    trend = np.linspace(1000, 1500, lookback_days)
    seasonality = 200 * np.sin(2 * np.pi * np.arange(lookback_days) / 7)
    noise = rng.normal(0, 80, lookback_days)
    revenue = np.clip(trend + seasonality + noise, 0, None)

    df = pd.DataFrame({"ds": dates, "y": revenue})
    return df


# ──────────────────────────────────────────────────────────────
# Prophet model  (primary)
# ──────────────────────────────────────────────────────────────

def prophet_forecast(df: pd.DataFrame, horizon: int) -> pd.DataFrame:
    """
    Train a Prophet model on historical sales and return forecast.
    Prophet automatically handles:
      - Weekly / yearly seasonality
      - Holiday effects (configurable)
      - Trend change points
    """
    try:
        from prophet import Prophet  # type: ignore[import]
    except ImportError:
        raise RuntimeError("prophet not installed. Add 'prophet' to requirements.txt")

    model = Prophet(
        interval_width=0.90,
        yearly_seasonality=True,
        weekly_seasonality=True,
        daily_seasonality=False,
        seasonality_mode="multiplicative",
    )
    model.fit(df)
    future = model.make_future_dataframe(periods=horizon)
    forecast = model.predict(future)
    return forecast[["ds", "yhat", "yhat_lower", "yhat_upper"]].tail(horizon)


# ──────────────────────────────────────────────────────────────
# LSTM model  (for  > 730 days of history)
# ──────────────────────────────────────────────────────────────

def lstm_forecast(df: pd.DataFrame, horizon: int) -> pd.DataFrame:
    """
    Minimal PyTorch LSTM sequence model for time-series prediction.
    Window → LSTM hidden → Linear → horizon output.
    """
    import torch
    import torch.nn as nn

    LOOKBACK = 30

    values = df["y"].values.astype(np.float32)
    mean_, std_ = values.mean(), values.std() + 1e-8
    scaled = (values - mean_) / std_

    # Build sliding windows
    X, y_target = [], []
    for i in range(len(scaled) - LOOKBACK):
        X.append(scaled[i : i + LOOKBACK])
        y_target.append(scaled[i + LOOKBACK])

    X_t = torch.tensor(np.array(X)).unsqueeze(-1)       # (N, LOOKBACK, 1)
    y_t = torch.tensor(np.array(y_target)).unsqueeze(-1) # (N, 1)

    class _LSTM(nn.Module):
        def __init__(self) -> None:
            super().__init__()
            self.lstm = nn.LSTM(1, 64, num_layers=2, batch_first=True, dropout=0.1)
            self.fc   = nn.Linear(64, 1)

        def forward(self, x: torch.Tensor) -> torch.Tensor:
            out, _ = self.lstm(x)
            return self.fc(out[:, -1, :])

    model = _LSTM()
    optimizer = torch.optim.Adam(model.parameters(), lr=1e-3)
    loss_fn = nn.MSELoss()

    for _ in range(30):  # light training; in prod load a saved checkpoint
        optimizer.zero_grad()
        loss_fn(model(X_t), y_t).backward()
        optimizer.step()

    model.eval()
    window = scaled[-LOOKBACK:].tolist()
    preds = []
    with torch.no_grad():
        for _ in range(horizon):
            inp = torch.tensor([window[-LOOKBACK:]], dtype=torch.float32).unsqueeze(-1)
            p = model(inp).item()
            preds.append(p)
            window.append(p)

    preds_rescaled = np.array(preds) * std_ + mean_
    future_dates = pd.date_range(start=df["ds"].iloc[-1] + timedelta(days=1), periods=horizon)
    margin = preds_rescaled * 0.10
    return pd.DataFrame(
        {"ds": future_dates, "yhat": preds_rescaled,
         "yhat_lower": preds_rescaled - margin, "yhat_upper": preds_rescaled + margin}
    )


# ──────────────────────────────────────────────────────────────
# Route
# ──────────────────────────────────────────────────────────────

@router.get("/forecast", response_model=ForecastResponse)
def get_sales_forecast(
    company_id: str = Query(..., description="Company UUID"),
    product_id: str | None = Query(None, description="Optional product UUID for SKU-level forecast"),
    horizon_days: int = Query(30, ge=7, le=365, description="Number of days to forecast"),
    model: str = Query("prophet", description="Model: 'prophet' or 'lstm'"),
) -> ForecastResponse:
    """
    Returns a sales revenue forecast for a given company (and optionally product).

    - **prophet**: interpretable, handles seasonality, best for < 2 years of data
    - **lstm**: deep-learning model, better with long histories and complex patterns
    """
    df = load_sales_history(company_id, product_id)

    if len(df) < 14:
        raise HTTPException(status_code=422, detail="Insufficient historical data (< 14 days)")

    if model == "lstm" or len(df) > 730:
        fc = lstm_forecast(df, horizon_days)
        model_used = "lstm"
    else:
        fc = prophet_forecast(df, horizon_days)
        model_used = "prophet"

    points = [
        ForecastPoint(
            ds=row["ds"].date() if hasattr(row["ds"], "date") else row["ds"],
            yhat=round(float(row["yhat"]), 2),
            yhat_lower=round(float(row["yhat_lower"]), 2),
            yhat_upper=round(float(row["yhat_upper"]), 2),
        )
        for _, row in fc.iterrows()
    ]
    return ForecastResponse(
        company_id=company_id,
        product_id=product_id,
        horizon_days=horizon_days,
        model_used=model_used,
        forecast=points,
    )
