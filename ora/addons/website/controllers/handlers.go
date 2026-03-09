// Package controllers defines HTTP handlers for the website module.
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

// RegisterRoutes mounts all website routes on the given router.
func (h *Handlers) RegisterRoutes(r chi.Router) {
	// Sites — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/sites", "websites",
		"id,name,domain,default_lang_id")

	// Pages — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/pages", "website_pages",
		"id,name,url,website_id,is_published")

	// Menus — list, create, update (no get by id, no delete)
	r.Get("/menus", h.crud.List("website_menus",
		"id,name,url,parent_id,sequence"))
	r.Post("/menus", h.crud.Create("website_menus"))
	r.Put("/menus/{id}", h.crud.Update("website_menus"))

	// Visitors — list, get (read-only)
	r.Get("/visitors", h.crud.List("website_visitors",
		"id,name,website_id,page_count,visit_count"))
	r.Get("/visitors/{id}", h.crud.Get("website_visitors"))

	// Redirects — list, create, delete (no update)
	r.Get("/redirects", h.crud.List("website_redirects",
		"id,url_from,url_to,redirect_type"))
	r.Post("/redirects", h.crud.Create("website_redirects"))
	r.Delete("/redirects/{id}", h.crud.Delete("website_redirects"))
}
