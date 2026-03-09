// Package controllers provides HTTP handlers for the mrp module.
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

// NewHandlers creates mrp handlers backed by the given services.
func NewHandlers(svc kernel.ModuleServices) *Handlers {
	return &Handlers{svc: svc, crud: kernel.NewCRUD(svc.DB)}
}

// RegisterRoutes mounts all mrp HTTP routes.
func (h *Handlers) RegisterRoutes(r chi.Router) {
	// Productions — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/productions", "mrp_productions",
		"id,name,product_id,product_qty,state,date_start,date_finished")

	// BOMs — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/boms", "mrp_boms",
		"id,product_tmpl_id,product_qty,bom_type,code")

	// BOM Lines — list, create
	r.Get("/bom-lines", h.crud.List("mrp_bom_lines", "id,bom_id,product_id,product_qty"))
	r.Post("/bom-lines", h.crud.Create("mrp_bom_lines"))

	// Work Centers — list, create, update
	r.Get("/workcenters", h.crud.List("mrp_workcenters", "id,name,code,working_state,capacity"))
	r.Post("/workcenters", h.crud.Create("mrp_workcenters"))
	r.Put("/workcenters/{id}", h.crud.Update("mrp_workcenters"))

	// Work Orders — list, create, update
	r.Get("/workorders", h.crud.List("mrp_workorders", "id,name,production_id,workcenter_id,state,duration"))
	r.Post("/workorders", h.crud.Create("mrp_workorders"))
	r.Put("/workorders/{id}", h.crud.Update("mrp_workorders"))

	// Routings — list, create
	r.Get("/routings", h.crud.List("mrp_routings", "id,name,workcenter_id,bom_id,time_cycle"))
	r.Post("/routings", h.crud.Create("mrp_routings"))

	// Unbuild — list, create
	r.Get("/unbuild", h.crud.List("mrp_unbuild", "id,product_id,product_qty,mo_id,state"))
	r.Post("/unbuild", h.crud.Create("mrp_unbuild"))
}
