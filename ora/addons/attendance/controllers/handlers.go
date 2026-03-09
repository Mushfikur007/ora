// Package controllers defines HTTP handlers for the attendance module.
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

// RegisterRoutes mounts all attendance routes on the given router.
func (h *Handlers) RegisterRoutes(r chi.Router) {
	// Attendances — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/attendances", "hr_attendances",
		"id,employee_id,check_in,check_out,worked_hours")

	// Overtime — list only
	r.Get("/overtime", h.crud.List("hr_attendance_overtime",
		"id,employee_id,date,duration,adjustment"))
}
