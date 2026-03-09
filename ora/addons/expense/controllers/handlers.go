// Package controllers defines HTTP handlers for the expense module.
package controllers

import (
	"github.com/go-chi/chi/v5"
	"ora-erp/kernel"
)

// Handlers holds references to kernel services and CRUD helpers.
type Handlers struct {
	svc  kernel.ModuleServices
	crud *kernel.CRUD
}

// NewHandlers creates a new Handlers instance.
func NewHandlers(svc kernel.ModuleServices) *Handlers {
	return &Handlers{svc: svc, crud: kernel.NewCRUD(svc.DB)}
}

// RegisterRoutes mounts all expense routes on the given router.
func (h *Handlers) RegisterRoutes(r chi.Router) {
	// Expenses — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/expenses", "hr_expenses",
		"id,name,employee_id,product_id,total_amount,state,date")

	// Expense Sheets — list, create, get, update (no delete)
	r.Get("/sheets", h.crud.List("hr_expense_sheets",
		"id,name,employee_id,state,total_amount,approval_state"))
	r.Post("/sheets", h.crud.Create("hr_expense_sheets"))
	r.Get("/sheets/{id}", h.crud.Get("hr_expense_sheets"))
	r.Put("/sheets/{id}", h.crud.Update("hr_expense_sheets"))
}
