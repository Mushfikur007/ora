// Package controllers defines HTTP handlers for the purchase module.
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

// RegisterRoutes mounts all purchase routes on the given router.
func (h *Handlers) RegisterRoutes(r chi.Router) {
	// Purchase Orders — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/orders", "purchase_orders",
		"id,name,state,partner_id,date_order,amount_total,currency")

	// Purchase Order Lines — list, create, update, delete (no individual get)
	r.Get("/order-lines", h.crud.List("purchase_order_lines",
		"id,order_id,product_id,name,product_qty,price_unit,price_subtotal"))
	r.Post("/order-lines", h.crud.Create("purchase_order_lines"))
	r.Put("/order-lines/{id}", h.crud.Update("purchase_order_lines"))
	r.Delete("/order-lines/{id}", h.crud.Delete("purchase_order_lines"))
}
