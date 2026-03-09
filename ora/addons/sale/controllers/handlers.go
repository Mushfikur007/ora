// Package controllers defines HTTP handlers for the sale module.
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

// RegisterRoutes mounts all sale routes on the given router.
func (h *Handlers) RegisterRoutes(r chi.Router) {
	// Sale Orders — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/orders", "sale_orders",
		"id,name,state,partner_id,date_order,amount_total,currency")

	// Sale Order Lines — list, create, update, delete (no individual get)
	r.Get("/order-lines", h.crud.List("sale_order_lines",
		"id,order_id,product_id,name,product_uom_qty,price_unit,price_subtotal"))
	r.Post("/order-lines", h.crud.Create("sale_order_lines"))
	r.Put("/order-lines/{id}", h.crud.Update("sale_order_lines"))
	r.Delete("/order-lines/{id}", h.crud.Delete("sale_order_lines"))

	// Sale Order Templates — list, create, update (no delete, no individual get)
	r.Get("/templates", h.crud.List("sale_order_templates", "id,name,is_active"))
	r.Post("/templates", h.crud.Create("sale_order_templates"))
	r.Put("/templates/{id}", h.crud.Update("sale_order_templates"))
}
