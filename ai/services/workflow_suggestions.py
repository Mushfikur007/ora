"""
AI Module 4 – Personalised Workflow Suggestions
──────────────────────────────────────────────────
Algorithm choices:
  • Collaborative Filtering (ALS / matrix factorisation) – user × action matrix (default)
  • Sequence model (LSTM / Transformer) – next-action prediction from event logs
  • Rule-based + ML hybrid – fast bootstrap for new companies with sparse data

Input data: erp_events table (ClickHouse) – user action sequences per session
"""

from __future__ import annotations

import logging
from typing import List

import numpy as np
from fastapi import APIRouter, Query
from pydantic import BaseModel

logger = logging.getLogger(__name__)
router = APIRouter()


# ──────────────────────────────────────────────────────────────
# Catalogue of known ERP actions
# ──────────────────────────────────────────────────────────────

ACTION_CATALOGUE: dict[str, dict] = {
    "create_invoice":        {"module": "finance",   "label": "Create Invoice"},
    "approve_leave":         {"module": "hr",        "label": "Approve Leave Request"},
    "reorder_stock":         {"module": "inventory", "label": "Reorder Stock"},
    "confirm_sale_order":    {"module": "sales",     "label": "Confirm Sale Order"},
    "run_payroll":           {"module": "hr",        "label": "Run Payroll"},
    "generate_report":       {"module": "reports",   "label": "Generate Report"},
    "close_opportunity":     {"module": "sales",     "label": "Close Opportunity"},
    "reconcile_accounts":    {"module": "finance",   "label": "Reconcile Accounts"},
    "transfer_stock":        {"module": "inventory", "label": "Transfer Stock"},
    "send_quotation":        {"module": "sales",     "label": "Send Quotation"},
    "post_journal_entry":    {"module": "finance",   "label": "Post Journal Entry"},
    "onboard_employee":      {"module": "hr",        "label": "Onboard Employee"},
}

ALL_ACTIONS = list(ACTION_CATALOGUE.keys())


# ──────────────────────────────────────────────────────────────
# Schemas
# ──────────────────────────────────────────────────────────────

class Suggestion(BaseModel):
    action_id: str
    label: str
    module: str
    score: float        # confidence 0–1
    reason: str


class SuggestionsResponse(BaseModel):
    user_id: str
    company_id: str
    suggestions: List[Suggestion]


# ──────────────────────────────────────────────────────────────
# Simulated user-action matrix  (replace with ClickHouse query)
# ──────────────────────────────────────────────────────────────

def build_interaction_matrix(
    company_id: str, n_users: int = 50
) -> np.ndarray:
    """
    Returns a (users × actions) frequency matrix.

    Production:
        SELECT actor_id, event_type, count() AS freq
        FROM erp_events
        WHERE company_id = %(company_id)s AND event_time >= today() - 90
        GROUP BY actor_id, event_type
    """
    rng = np.random.default_rng(abs(hash(company_id)) % (2**31))
    mat = rng.poisson(lam=5, size=(n_users, len(ALL_ACTIONS))).astype(float)
    # Sparse: 60% zeros
    mask = rng.random(mat.shape) < 0.6
    mat[mask] = 0
    return mat


# ──────────────────────────────────────────────────────────────
# Lightweight ALS (Alternating Least Squares) matrix factorisation
# ──────────────────────────────────────────────────────────────

def als_factorisation(
    R: np.ndarray,
    n_factors: int = 10,
    n_iter: int = 20,
    regularisation: float = 0.1,
) -> tuple[np.ndarray, np.ndarray]:
    """
    Decompose  R ≈ U · V^T
    U: (users × factors), V: (actions × factors)

    For 200k-user scale use implicit-als or LightFM in production.
    """
    n_users, n_items = R.shape
    rng = np.random.default_rng(0)
    U = rng.normal(0, 0.1, (n_users, n_factors))
    V = rng.normal(0, 0.1, (n_items, n_factors))

    for _ in range(n_iter):
        for i in range(n_users):
            A = V.T @ V + regularisation * np.eye(n_factors)
            b = V.T @ R[i]
            U[i] = np.linalg.solve(A, b)
        for j in range(n_items):
            A = U.T @ U + regularisation * np.eye(n_factors)
            b = U.T @ R[:, j]
            V[j] = np.linalg.solve(A, b)

    return U, V


# ──────────────────────────────────────────────────────────────
# Rule-based cold-start fallback
# ──────────────────────────────────────────────────────────────

ROLE_DEFAULTS: dict[str, list[str]] = {
    "accountant": ["create_invoice", "post_journal_entry", "reconcile_accounts"],
    "hr_manager": ["approve_leave", "run_payroll", "onboard_employee"],
    "sales_rep":  ["send_quotation", "confirm_sale_order", "close_opportunity"],
    "warehouse":  ["reorder_stock", "transfer_stock"],
    "default":    ["generate_report", "confirm_sale_order", "create_invoice"],
}


# ──────────────────────────────────────────────────────────────
# Route
# ──────────────────────────────────────────────────────────────

@router.get("/suggestions", response_model=SuggestionsResponse)
def get_workflow_suggestions(
    user_id: str = Query(...),
    company_id: str = Query(...),
    user_index: int = Query(0, ge=0, le=49, description="Simulated user row index (0-49)"),
    role: str = Query("default"),
    top_k: int = Query(5, ge=1, le=10),
) -> SuggestionsResponse:
    """
    Return personalised ERP action suggestions for a user.

    Method:
    1. Build user × action interaction matrix from last 90 days of events
    2. Factor via ALS to find latent preference patterns
    3. Score unseen / low-frequency actions for the target user
    4. Fall back to role-based defaults for cold-start users
    """
    R = build_interaction_matrix(company_id)
    U, V = als_factorisation(R)

    user_vec = U[min(user_index, len(U) - 1)]
    scores = V @ user_vec                   # (n_actions,)
    # Boost unseen actions (exploration)
    seen_mask = R[min(user_index, len(R) - 1)] > 0
    scores[seen_mask] *= 0.5

    top_indices = np.argsort(scores)[::-1][:top_k]

    suggestions: list[Suggestion] = []
    for idx in top_indices:
        action_id = ALL_ACTIONS[idx]
        info = ACTION_CATALOGUE[action_id]
        raw_score = float(scores[idx])
        normalised = float(1 / (1 + np.exp(-raw_score)))   # sigmoid
        suggestions.append(Suggestion(
            action_id=action_id,
            label=info["label"],
            module=info["module"],
            score=round(normalised, 4),
            reason="Collaborative-filter recommendation based on similar users in your company",
        ))

    # Cold-start fallback: top up with role defaults if < top_k suggestions
    if len(suggestions) < top_k:
        defaults = ROLE_DEFAULTS.get(role, ROLE_DEFAULTS["default"])
        existing_ids = {s.action_id for s in suggestions}
        for act in defaults:
            if act not in existing_ids and len(suggestions) < top_k:
                info = ACTION_CATALOGUE.get(act, {"label": act, "module": "core"})
                suggestions.append(Suggestion(
                    action_id=act,
                    label=info["label"],
                    module=info["module"],
                    score=0.50,
                    reason=f"Default recommendation for role: {role}",
                ))

    return SuggestionsResponse(
        user_id=user_id,
        company_id=company_id,
        suggestions=suggestions,
    )
