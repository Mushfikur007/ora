// Package controllers defines HTTP handlers for the project module.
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

// RegisterRoutes mounts all project routes on the given router.
func (h *Handlers) RegisterRoutes(r chi.Router) {
	// Projects — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/projects", "project_projects",
		"id,name,partner_id,user_id,date_start,date,state,color")

	// Tasks — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/tasks", "project_tasks",
		"id,name,project_id,user_ids,state,priority,date_deadline,stage_id")

	// Stages — list, create, update (no delete, no individual get)
	r.Get("/stages", h.crud.List("project_task_stages",
		"id,name,sequence,fold"))
	r.Post("/stages", h.crud.Create("project_task_stages"))
	r.Put("/stages/{id}", h.crud.Update("project_task_stages"))

	// Milestones — list, create, update (no delete, no individual get)
	r.Get("/milestones", h.crud.List("project_milestones",
		"id,name,project_id,deadline,is_reached"))
	r.Post("/milestones", h.crud.Create("project_milestones"))
	r.Put("/milestones/{id}", h.crud.Update("project_milestones"))

	// Updates — list, create (no update, no delete)
	r.Get("/updates", h.crud.List("project_updates",
		"id,name,project_id,status,date"))
	r.Post("/updates", h.crud.Create("project_updates"))

	// Tags — list, create (no update, no delete)
	r.Get("/tags", h.crud.List("project_tags", "id,name,color"))
	r.Post("/tags", h.crud.Create("project_tags"))
}
