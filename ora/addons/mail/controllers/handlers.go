// Package controllers defines HTTP handlers for the mail module.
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

// RegisterRoutes mounts all mail routes on the given router.
func (h *Handlers) RegisterRoutes(r chi.Router) {
	// Messages — list, create, get, delete (no update)
	r.Get("/messages", h.crud.List("mail_messages",
		"id,subject,model,res_id,message_type,date"))
	r.Post("/messages", h.crud.Create("mail_messages"))
	r.Get("/messages/{id}", h.crud.Get("mail_messages"))
	r.Delete("/messages/{id}", h.crud.Delete("mail_messages"))

	// Channels — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/channels", "mail_channels",
		"id,name,channel_type,group_public_id")

	// Activities — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/activities", "mail_activities",
		"id,res_model,res_id,activity_type_id,summary,date_deadline")

	// Activity Types — list, create, update (no get by id, no delete)
	r.Get("/activity-types", h.crud.List("mail_activity_types",
		"id,name,category,delay_count"))
	r.Post("/activity-types", h.crud.Create("mail_activity_types"))
	r.Put("/activity-types/{id}", h.crud.Update("mail_activity_types"))

	// Templates — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/templates", "mail_templates",
		"id,name,subject,model_id")

	// Aliases — list, create, update (no get by id, no delete)
	r.Get("/aliases", h.crud.List("mail_aliases",
		"id,alias_name,alias_model_id,alias_defaults"))
	r.Post("/aliases", h.crud.Create("mail_aliases"))
	r.Put("/aliases/{id}", h.crud.Update("mail_aliases"))
}
