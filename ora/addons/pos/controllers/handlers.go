// Package controllers defines HTTP handlers for the pos module.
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

// RegisterRoutes mounts all pos routes on the given router.
func (h *Handlers) RegisterRoutes(r chi.Router) {
	// Configs — list, create, get, update (no delete)
	r.Get("/configs", h.crud.List("pos_configs",
		"id,name,is_active,picking_type_id,pricelist_id"))
	r.Post("/configs", h.crud.Create("pos_configs"))
	r.Get("/configs/{id}", h.crud.Get("pos_configs"))
	r.Put("/configs/{id}", h.crud.Update("pos_configs"))

	// Sessions — list, create, get, update (no delete)
	r.Get("/sessions", h.crud.List("pos_sessions",
		"id,name,config_id,user_id,state"))
	r.Post("/sessions", h.crud.Create("pos_sessions"))
	r.Get("/sessions/{id}", h.crud.Get("pos_sessions"))
	r.Put("/sessions/{id}", h.crud.Update("pos_sessions"))

	// Orders — list, create, get, update (no delete)
	r.Get("/orders", h.crud.List("pos_orders",
		"id,name,session_id,partner_id,amount_total,state"))
	r.Post("/orders", h.crud.Create("pos_orders"))
	r.Get("/orders/{id}", h.crud.Get("pos_orders"))
	r.Put("/orders/{id}", h.crud.Update("pos_orders"))

	// Order Lines — list, create (no get, no update, no delete)
	r.Get("/order-lines", h.crud.List("pos_order_lines",
		"id,order_id,product_id,qty,price_unit"))
	r.Post("/order-lines", h.crud.Create("pos_order_lines"))

	// Payments — list, create (no get, no update, no delete)
	r.Get("/payments", h.crud.List("pos_payments",
		"id,order_id,amount,payment_method_id"))
	r.Post("/payments", h.crud.Create("pos_payments"))

	// Payment Methods — list, create, update (no get by id, no delete)
	r.Get("/payment-methods", h.crud.List("pos_payment_methods",
		"id,name,type"))
	r.Post("/payment-methods", h.crud.Create("pos_payment_methods"))
	r.Put("/payment-methods/{id}", h.crud.Update("pos_payment_methods"))

	// Categories — list, create, update (no get by id, no delete)
	r.Get("/categories", h.crud.List("pos_categories",
		"id,name,parent_id,sequence"))
	r.Post("/categories", h.crud.Create("pos_categories"))
	r.Put("/categories/{id}", h.crud.Update("pos_categories"))
}
