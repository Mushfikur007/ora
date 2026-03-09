"""
ORA ERP – AI Service Gateway
Serves all ML predictions via FastAPI.
Routes:  /sales   /inventory   /finance   /workflow   /reports
"""

from fastapi import FastAPI
from fastapi.middleware.cors import CORSMiddleware

from ai.services import (
    sales_forecast,
    inventory_demand,
    financial_anomaly,
    workflow_suggestions,
    smart_reporting,
)

app = FastAPI(
    title="ORA AI Service",
    version="0.1.0",
    description="ML microservice hub for ORA ERP – sales forecasting, "
    "inventory demand, financial anomaly detection, workflow AI, and smart reports.",
)

app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_methods=["*"],
    allow_headers=["*"],
)

app.include_router(sales_forecast.router,        prefix="/sales",     tags=["Sales Forecasting"])
app.include_router(inventory_demand.router,      prefix="/inventory", tags=["Inventory Demand"])
app.include_router(financial_anomaly.router,     prefix="/finance",   tags=["Financial Anomaly"])
app.include_router(workflow_suggestions.router,  prefix="/workflow",  tags=["Workflow AI"])
app.include_router(smart_reporting.router,       prefix="/reports",   tags=["Smart Reports"])


@app.get("/healthz")
def healthz() -> dict[str, str]:
    return {"status": "ok"}
