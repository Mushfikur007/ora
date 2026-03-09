// Package controllers defines HTTP handlers for the documents module.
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

// RegisterRoutes mounts all documents routes on the given router.
func (h *Handlers) RegisterRoutes(r chi.Router) {
	// Documents — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/documents", "documents",
		"id,name,folder_id,owner_id,type,mimetype")

	// Folders — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/folders", "document_folders",
		"id,name,parent_folder_id,company_id")

	// Shares — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/shares", "document_shares",
		"id,name,folder_id,type,date_deadline")

	// Tags — list, create, update (no get/delete)
	r.Get("/tags", h.crud.List("document_tags", "id,name,facet_id,sequence"))
	r.Post("/tags", h.crud.Create("document_tags"))
	r.Put("/tags/{id}", h.crud.Update("document_tags"))

	// Facets — list, create, update (no get/delete)
	r.Get("/facets", h.crud.List("document_facets", "id,name,tooltip,sequence"))
	r.Post("/facets", h.crud.Create("document_facets"))
	r.Put("/facets/{id}", h.crud.Update("document_facets"))

	// Workflow Rules — list, create, update (no get/delete)
	r.Get("/workflow-rules", h.crud.List("document_workflow_rules",
		"id,name,domain,folder_id"))
	r.Post("/workflow-rules", h.crud.Create("document_workflow_rules"))
	r.Put("/workflow-rules/{id}", h.crud.Update("document_workflow_rules"))
}
