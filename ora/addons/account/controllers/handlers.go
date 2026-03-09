package controllers

import (
	"github.com/go-chi/chi/v5"
	"ora-erp/kernel"
)

// Handlers holds the service dependencies for all account HTTP handlers.
type Handlers struct {
	svc  kernel.ModuleServices
	crud *kernel.CRUD
}

// NewHandlers creates a new Handlers instance.
func NewHandlers(svc kernel.ModuleServices) *Handlers {
	return &Handlers{svc: svc, crud: kernel.NewCRUD(svc.DB)}
}

// RegisterRoutes mounts all account routes on the given router.
func (h *Handlers) RegisterRoutes(r chi.Router) {
	// Journals — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/journals", "account_journals",
		"id,name,code,journal_type,currency,is_active")

	// Accounts — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/accounts", "account_accounts",
		"id,name,code,account_type,currency,reconcile,is_active")

	// Moves (Invoices/Bills) — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/moves", "account_moves",
		"id,name,move_type,state,partner_id,invoice_date,amount_total,currency")

	// Move Lines — list + create only
	r.Get("/move-lines", h.crud.List("account_move_lines",
		"id,move_id,account_id,name,debit,credit,balance"))
	r.Post("/move-lines", h.crud.Create("account_move_lines"))

	// Payments — list, create, get, update (no delete)
	r.Get("/payments", h.crud.List("account_payments",
		"id,payment_type,partner_type,amount,currency,state,payment_date"))
	r.Post("/payments", h.crud.Create("account_payments"))
	r.Get("/payments/{id}", h.crud.Get("account_payments"))
	r.Put("/payments/{id}", h.crud.Update("account_payments"))

	// Taxes — list, create, get, update (no delete)
	r.Get("/taxes", h.crud.List("account_taxes",
		"id,name,tax_type,amount_type,amount,is_active"))
	r.Post("/taxes", h.crud.Create("account_taxes"))
	r.Get("/taxes/{id}", h.crud.Get("account_taxes"))
	r.Put("/taxes/{id}", h.crud.Update("account_taxes"))

	// Fiscal Positions — list + create only
	r.Get("/fiscal-positions", h.crud.List("account_fiscal_positions",
		"id,name,is_active"))
	r.Post("/fiscal-positions", h.crud.Create("account_fiscal_positions"))

	// Bank Statements — list + create only
	r.Get("/bank-statements", h.crud.List("account_bank_statements",
		"id,name,journal_id,date,balance_start,balance_end,state"))
	r.Post("/bank-statements", h.crud.Create("account_bank_statements"))

	// Reconciliation Models — list + create only
	r.Get("/reconcile-models", h.crud.List("account_reconcile_models",
		"id,name,rule_type,match_nature"))
	r.Post("/reconcile-models", h.crud.Create("account_reconcile_models"))
}
