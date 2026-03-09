// Package controllers provides HTTP handlers for the maintenance module.
package controllers

import (
	"github.com/go-chi/chi/v5"
	"ora-erp/kernel"
)

// Handlers holds references to kernel services and CRUD helper.
type Handlers struct {
	svc  kernel.ModuleServices
	crud *kernel.CRUD
}

// NewHandlers creates maintenance handlers backed by the given services.
func NewHandlers(svc kernel.ModuleServices) *Handlers {
	return &Handlers{svc: svc, crud: kernel.NewCRUD(svc.DB)}
}

// RegisterRoutes mounts all maintenance HTTP routes.
func (h *Handlers) RegisterRoutes(r chi.Router) {
	// Equipment — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/equipment", "maintenance_equipment",
		"id,name,category_id,technician_user_id,owner_user_id,serial_no")

	// Requests — list, create, get, update
	r.Get("/requests", h.crud.List("maintenance_requests", "id,name,equipment_id,request_date,stage_id,priority,maintenance_type"))
	r.Post("/requests", h.crud.Create("maintenance_requests"))
	r.Get("/requests/{id}", h.crud.Get("maintenance_requests"))
	r.Put("/requests/{id}", h.crud.Update("maintenance_requests"))

	// Stages — list, create
	r.Get("/stages", h.crud.List("maintenance_stages", "id,name,sequence,done,fold"))
	r.Post("/stages", h.crud.Create("maintenance_stages"))

	// Categories — list, create
	r.Get("/categories", h.crud.List("maintenance_equipment_categories", "id,name,technician_user_id,color"))
	r.Post("/categories", h.crud.Create("maintenance_equipment_categories"))
}
