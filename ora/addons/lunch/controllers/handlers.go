// Package controllers defines HTTP handlers for the lunch module.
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

// RegisterRoutes mounts all lunch routes on the given router.
func (h *Handlers) RegisterRoutes(r chi.Router) {
	// Orders — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/orders", "lunch_orders",
		"id,user_id,product_id,date,state,price")

	// Products — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/products", "lunch_products",
		"id,name,category_id,supplier_id,price")

	// Categories — list, create, update (no get/delete)
	r.Get("/categories", h.crud.List("lunch_product_categories",
		"id,name,company_id"))
	r.Post("/categories", h.crud.Create("lunch_product_categories"))
	r.Put("/categories/{id}", h.crud.Update("lunch_product_categories"))

	// Suppliers — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/suppliers", "lunch_suppliers",
		"id,name,company_id,send_by,delivery")

	// Alerts — list, create, update (no get/delete)
	r.Get("/alerts", h.crud.List("lunch_alerts",
		"id,name,mode,recipients"))
	r.Post("/alerts", h.crud.Create("lunch_alerts"))
	r.Put("/alerts/{id}", h.crud.Update("lunch_alerts"))

	// Locations — list, create, update (no get/delete)
	r.Get("/locations", h.crud.List("lunch_locations",
		"id,name,address,company_id"))
	r.Post("/locations", h.crud.Create("lunch_locations"))
	r.Put("/locations/{id}", h.crud.Update("lunch_locations"))
}
