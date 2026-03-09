// Package controllers provides HTTP handlers for the repair module.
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

// NewHandlers creates repair handlers backed by the given services.
func NewHandlers(svc kernel.ModuleServices) *Handlers {
	return &Handlers{svc: svc, crud: kernel.NewCRUD(svc.DB)}
}

// RegisterRoutes mounts all repair HTTP routes.
func (h *Handlers) RegisterRoutes(r chi.Router) {
	// Repair Orders — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/orders", "repair_orders",
		"id,name,product_id,partner_id,state,schedule_date")

	// Repair Order Lines — list, create, update, delete
	r.Get("/lines", h.crud.List("repair_order_lines", "id,repair_id,product_id,product_uom_qty,price_unit,type"))
	r.Post("/lines", h.crud.Create("repair_order_lines"))
	r.Put("/lines/{id}", h.crud.Update("repair_order_lines"))
	r.Delete("/lines/{id}", h.crud.Delete("repair_order_lines"))

	// Repair Tags — list, create
	r.Get("/tags", h.crud.List("repair_tags", "id,name"))
	r.Post("/tags", h.crud.Create("repair_tags"))
}
