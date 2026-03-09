// Package controllers defines HTTP handlers for the ecommerce module.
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

// RegisterRoutes mounts all ecommerce routes on the given router.
func (h *Handlers) RegisterRoutes(r chi.Router) {
	// Carts — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/carts", "ecommerce_carts",
		"id,partner_id,website_id,state,amount_total")

	// Cart Lines — list, create, update, delete (no individual get)
	r.Get("/cart-lines", h.crud.List("ecommerce_cart_lines",
		"id,cart_id,product_id,qty,price_unit"))
	r.Post("/cart-lines", h.crud.Create("ecommerce_cart_lines"))
	r.Put("/cart-lines/{id}", h.crud.Update("ecommerce_cart_lines"))
	r.Delete("/cart-lines/{id}", h.crud.Delete("ecommerce_cart_lines"))

	// Transactions — list, create, get (no update, no delete)
	r.Get("/transactions", h.crud.List("payment_transactions",
		"id,reference,amount,currency_id,partner_id,state"))
	r.Post("/transactions", h.crud.Create("payment_transactions"))
	r.Get("/transactions/{id}", h.crud.Get("payment_transactions"))

	// Providers — list, create, update (no get by id, no delete)
	r.Get("/providers", h.crud.List("payment_providers",
		"id,name,code,state"))
	r.Post("/providers", h.crud.Create("payment_providers"))
	r.Put("/providers/{id}", h.crud.Update("payment_providers"))

	// Tokens — list, create, delete (no update, no get by id)
	r.Get("/tokens", h.crud.List("payment_tokens",
		"id,partner_id,provider_id,payment_details"))
	r.Post("/tokens", h.crud.Create("payment_tokens"))
	r.Delete("/tokens/{id}", h.crud.Delete("payment_tokens"))

	// Wishlists — list, create, delete (no update, no get by id)
	r.Get("/wishlists", h.crud.List("product_wishlist",
		"id,partner_id,product_id,website_id"))
	r.Post("/wishlists", h.crud.Create("product_wishlist"))
	r.Delete("/wishlists/{id}", h.crud.Delete("product_wishlist"))

	// Pricelists — list, create, update (no get by id, no delete)
	r.Get("/pricelists", h.crud.List("product_pricelists",
		"id,name,currency_id,discount_policy"))
	r.Post("/pricelists", h.crud.Create("product_pricelists"))
	r.Put("/pricelists/{id}", h.crud.Update("product_pricelists"))
}
