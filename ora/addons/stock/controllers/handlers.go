// Package controllers provides HTTP handlers for the stock module.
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

// NewHandlers creates stock handlers backed by the given services.
func NewHandlers(svc kernel.ModuleServices) *Handlers {
	return &Handlers{svc: svc, crud: kernel.NewCRUD(svc.DB)}
}

// RegisterRoutes mounts all stock HTTP routes.
func (h *Handlers) RegisterRoutes(r chi.Router) {
	// Products — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/products", "stock_products",
		"id,name,sku,product_type,categ_id,list_price,standard_price,is_active")

	// Product Categories — list, create, update
	r.Get("/categories", h.crud.List("stock_product_categories", "id,name,parent_id"))
	r.Post("/categories", h.crud.Create("stock_product_categories"))
	r.Put("/categories/{id}", h.crud.Update("stock_product_categories"))

	// Warehouses — list, create, update
	r.Get("/warehouses", h.crud.List("stock_warehouses", "id,name,code,partner_id"))
	r.Post("/warehouses", h.crud.Create("stock_warehouses"))
	r.Put("/warehouses/{id}", h.crud.Update("stock_warehouses"))

	// Locations — list, create, update
	r.Get("/locations", h.crud.List("stock_locations", "id,name,complete_name,usage,location_type"))
	r.Post("/locations", h.crud.Create("stock_locations"))
	r.Put("/locations/{id}", h.crud.Update("stock_locations"))

	// Pickings (Transfers) — list, create, get, update
	r.Get("/pickings", h.crud.List("stock_pickings", "id,name,state,origin,partner_id,picking_type_id,scheduled_date"))
	r.Post("/pickings", h.crud.Create("stock_pickings"))
	r.Get("/pickings/{id}", h.crud.Get("stock_pickings"))
	r.Put("/pickings/{id}", h.crud.Update("stock_pickings"))

	// Stock Moves — list, create
	r.Get("/moves", h.crud.List("stock_moves", "id,name,product_id,product_uom_qty,state,location_id,location_dest_id"))
	r.Post("/moves", h.crud.Create("stock_moves"))

	// Lots/Serial Numbers — list, create, update
	r.Get("/lots", h.crud.List("stock_lots", "id,name,product_id,ref,expiration_date"))
	r.Post("/lots", h.crud.Create("stock_lots"))
	r.Put("/lots/{id}", h.crud.Update("stock_lots"))

	// Quants (On-hand) — list only
	r.Get("/quants", h.crud.List("stock_quants", "id,product_id,location_id,lot_id,quantity,reserved_quantity"))

	// UoM — list, create
	r.Get("/uom", h.crud.List("stock_uom", "id,name,category_id,uom_type,factor,rounding"))
	r.Post("/uom", h.crud.Create("stock_uom"))

	// Scrap — list, create
	r.Get("/scrap", h.crud.List("stock_scrap", "id,product_id,scrap_qty,lot_id,state"))
	r.Post("/scrap", h.crud.Create("stock_scrap"))
}
