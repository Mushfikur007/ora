// Package controllers defines HTTP handlers for the planning module.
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

// RegisterRoutes mounts all planning routes on the given router.
func (h *Handlers) RegisterRoutes(r chi.Router) {
	// Slots — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/slots", "planning_slots",
		"id,employee_id,role_id,start_datetime,end_datetime,state")

	// Roles — list, create, update, delete (no get)
	r.Get("/roles", h.crud.List("planning_roles", "id,name,color,sequence"))
	r.Post("/roles", h.crud.Create("planning_roles"))
	r.Put("/roles/{id}", h.crud.Update("planning_roles"))
	r.Delete("/roles/{id}", h.crud.Delete("planning_roles"))

	// Recurrency — list, create, update, delete (no get)
	r.Get("/recurrency", h.crud.List("planning_recurrency",
		"id,slot_id,repeat_interval,repeat_type"))
	r.Post("/recurrency", h.crud.Create("planning_recurrency"))
	r.Put("/recurrency/{id}", h.crud.Update("planning_recurrency"))
	r.Delete("/recurrency/{id}", h.crud.Delete("planning_recurrency"))

	// Sends — list, create
	r.Get("/sends", h.crud.List("planning_sends",
		"id,note,start_datetime,end_datetime"))
	r.Post("/sends", h.crud.Create("planning_sends"))
}
