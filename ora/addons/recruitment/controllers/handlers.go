// Package controllers defines HTTP handlers for the recruitment module.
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

// RegisterRoutes mounts all recruitment routes on the given router.
func (h *Handlers) RegisterRoutes(r chi.Router) {
	// Applicants — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/applicants", "hr_applicants",
		"id,partner_name,email_from,job_id,stage_id,priority,kanban_state")

	// Stages — list, create, update (no get, no delete)
	r.Get("/stages", h.crud.List("hr_recruitment_stages",
		"id,name,sequence,is_active"))
	r.Post("/stages", h.crud.Create("hr_recruitment_stages"))
	r.Put("/stages/{id}", h.crud.Update("hr_recruitment_stages"))

	// Categories — list, create
	r.Get("/categories", h.crud.List("hr_applicant_categories",
		"id,name,color"))
	r.Post("/categories", h.crud.Create("hr_applicant_categories"))

	// Sources — list, create
	r.Get("/sources", h.crud.List("hr_recruitment_sources",
		"id,source_id,medium_id,job_id"))
	r.Post("/sources", h.crud.Create("hr_recruitment_sources"))

	// Degrees — list, create
	r.Get("/degrees", h.crud.List("hr_recruitment_degrees",
		"id,name,sequence"))
	r.Post("/degrees", h.crud.Create("hr_recruitment_degrees"))
}
