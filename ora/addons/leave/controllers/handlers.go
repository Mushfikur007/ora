// Package controllers defines HTTP handlers for the leave module.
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

// RegisterRoutes mounts all leave routes on the given router.
func (h *Handlers) RegisterRoutes(r chi.Router) {
	// Leaves — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/leaves", "hr_leaves",
		"id,employee_id,holiday_status_id,state,date_from,date_to,number_of_days")

	// Allocations — list, create, get, update (no delete)
	r.Get("/allocations", h.crud.List("hr_leave_allocations",
		"id,employee_id,holiday_status_id,state,number_of_days,allocation_type"))
	r.Post("/allocations", h.crud.Create("hr_leave_allocations"))
	r.Get("/allocations/{id}", h.crud.Get("hr_leave_allocations"))
	r.Put("/allocations/{id}", h.crud.Update("hr_leave_allocations"))

	// Leave Types — list, create, update (no delete, no individual get)
	r.Get("/types", h.crud.List("hr_leave_types",
		"id,name,leave_validation_type,allocation_type"))
	r.Post("/types", h.crud.Create("hr_leave_types"))
	r.Put("/types/{id}", h.crud.Update("hr_leave_types"))

	// Accrual Plans — list, create (no update, no delete)
	r.Get("/accrual-plans", h.crud.List("hr_leave_accrual_plans",
		"id,name,transition_mode"))
	r.Post("/accrual-plans", h.crud.Create("hr_leave_accrual_plans"))
}
