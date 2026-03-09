// Package controllers defines HTTP handlers for the sign module.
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

// RegisterRoutes mounts all sign routes on the given router.
func (h *Handlers) RegisterRoutes(r chi.Router) {
	// Templates — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/templates", "sign_templates",
		"id,name,attachment_id,responsible_id,num_pages")

	// Requests — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/requests", "sign_requests",
		"id,template_id,reference,state,create_uid")

	// Request Items — list, create, update (no get/delete)
	r.Get("/items", h.crud.List("sign_request_items",
		"id,sign_request_id,partner_id,role_id,state"))
	r.Post("/items", h.crud.Create("sign_request_items"))
	r.Put("/items/{id}", h.crud.Update("sign_request_items"))

	// Request Item Values — list, create
	r.Get("/item-values", h.crud.List("sign_request_item_values",
		"id,sign_request_item_id,sign_item_id,value"))
	r.Post("/item-values", h.crud.Create("sign_request_item_values"))

	// Roles — list, create
	r.Get("/roles", h.crud.List("sign_item_roles", "id,name,color"))
	r.Post("/roles", h.crud.Create("sign_item_roles"))

	// Types — list, create
	r.Get("/types", h.crud.List("sign_item_types", "id,name,item_type"))
	r.Post("/types", h.crud.Create("sign_item_types"))

	// Logs — list only
	r.Get("/logs", h.crud.List("sign_logs", "id,sign_request_id,action,log_date"))
}
