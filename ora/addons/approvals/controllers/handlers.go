// Package controllers provides HTTP handlers for the approvals module.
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

// NewHandlers creates approvals handlers backed by the given services.
func NewHandlers(svc kernel.ModuleServices) *Handlers {
	return &Handlers{svc: svc, crud: kernel.NewCRUD(svc.DB)}
}

// RegisterRoutes mounts all approvals HTTP routes.
func (h *Handlers) RegisterRoutes(r chi.Router) {
	// Approval Requests — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/requests", "approval_requests",
		"id,name,category_id,request_owner_id,request_status")

	// Approval Categories — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/categories", "approval_categories",
		"id,name,sequence,approval_type")

	// Approval Approvers — list, create, update, delete
	r.Get("/approvers", h.crud.List("approval_approvers", "id,request_id,user_id,status"))
	r.Post("/approvers", h.crud.Create("approval_approvers"))
	r.Put("/approvers/{id}", h.crud.Update("approval_approvers"))
	r.Delete("/approvers/{id}", h.crud.Delete("approval_approvers"))

	// Product Lines — list, create, update
	r.Get("/product-lines", h.crud.List("approval_product_lines", "id,approval_request_id,product_id,quantity"))
	r.Post("/product-lines", h.crud.Create("approval_product_lines"))
	r.Put("/product-lines/{id}", h.crud.Update("approval_product_lines"))
}
