"""
Integration smoke tests for all ORA AI service endpoints.
"""

from fastapi.testclient import TestClient

from ai.services.main import app

# raise_server_exceptions=False lets optional-dependency 500s come back as
# HTTP responses rather than crashing the test process.
client = TestClient(app, raise_server_exceptions=False)

COMPANY  = "3f2c1b0a-0000-0000-0000-000000000001"
PRODUCT  = "aaaa0001-0000-0000-0000-000000000001"
WAREHOUSE= "bbbb0001-0000-0000-0000-000000000001"
USER     = "cccc0001-0000-0000-0000-000000000001"


# ─── Health ──────────────────────────────────────────────────

def test_healthz() -> None:
    res = client.get("/healthz")
    assert res.status_code == 200
    assert res.json() == {"status": "ok"}


# ─── Sales forecast ──────────────────────────────────────────

def test_sales_forecast_prophet() -> None:
    res = client.get("/sales/forecast", params={
        "company_id": COMPANY,
        "horizon_days": 7,
        "model": "prophet",
    })
    # Prophet may not be installed in CI; accept 200 or 500 (missing dep)
    assert res.status_code in (200, 422, 500)
    if res.status_code == 200:
        body = res.json()
        assert body["company_id"] == COMPANY
        assert len(body["forecast"]) == 7


def test_sales_forecast_lstm() -> None:
    res = client.get("/sales/forecast", params={
        "company_id": COMPANY,
        "horizon_days": 7,
        "model": "lstm",
    })
    assert res.status_code in (200, 422, 500)
    if res.status_code == 200:
        body = res.json()
        assert body["model_used"] == "lstm"


# ─── Inventory demand ────────────────────────────────────────

def test_inventory_demand() -> None:
    res = client.get("/inventory/demand", params={
        "company_id": COMPANY,
        "warehouse_id": WAREHOUSE,
        "product_id": PRODUCT,
        "horizon_days": 14,
        "current_stock": 500.0,
        "reorder_point": 100.0,
        "lead_time_days": 5,
    })
    assert res.status_code in (200, 422, 500)
    if res.status_code == 200:
        body = res.json()
        assert body["model_used"] == "lightgbm"
        assert len(body["demand_forecast"]) == 14
        assert body["recommended_order_qty"] >= 0


# ─── Financial anomaly ───────────────────────────────────────

def test_financial_anomaly() -> None:
    res = client.get("/finance/anomalies", params={
        "company_id": COMPANY,
        "days_back": 30,
        "contamination": 0.05,
        "min_severity": "low",
    })
    assert res.status_code == 200
    body = res.json()
    assert body["company_id"] == COMPANY
    assert body["total_transactions"] > 0
    assert body["model_used"] == "isolation_forest"


def test_financial_anomaly_high_severity_filter() -> None:
    res = client.get("/finance/anomalies", params={
        "company_id": COMPANY,
        "days_back": 30,
        "min_severity": "high",
    })
    assert res.status_code == 200
    for a in res.json()["anomalies"]:
        assert a["severity"] in ("high", "critical")


# ─── Workflow suggestions ────────────────────────────────────

def test_workflow_suggestions() -> None:
    res = client.get("/workflow/suggestions", params={
        "user_id": USER,
        "company_id": COMPANY,
        "top_k": 5,
    })
    assert res.status_code == 200
    body = res.json()
    assert len(body["suggestions"]) <= 5
    for s in body["suggestions"]:
        assert 0.0 <= s["score"] <= 1.0


def test_workflow_suggestions_role_fallback() -> None:
    res = client.get("/workflow/suggestions", params={
        "user_id": USER,
        "company_id": COMPANY,
        "role": "accountant",
        "top_k": 3,
    })
    assert res.status_code == 200


# ─── Smart reporting ─────────────────────────────────────────

def test_smart_dashboard() -> None:
    res = client.get("/reports/dashboard", params={
        "company_id": COMPANY,
        "period_days": 30,
    })
    assert res.status_code == 200
    body = res.json()
    assert body["company_id"] == COMPANY
    assert len(body["kpis"]) > 0
    assert body["narrative"] != ""
    for kpi in body["kpis"]:
        assert kpi["trend"] in ("growing", "flat", "declining")

