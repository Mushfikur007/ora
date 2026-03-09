// Package controllers defines HTTP handlers for the crm module.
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

// RegisterRoutes mounts all crm routes on the given router.
func (h *Handlers) RegisterRoutes(r chi.Router) {
	// Leads — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/leads", "crm_leads",
		"id,name,partner_id,user_id,team_id,stage_id,type,probability,expected_revenue")

	// Stages — list, create, update (no delete, no individual get)
	r.Get("/stages", h.crud.List("crm_stages",
		"id,name,sequence,is_won,fold"))
	r.Post("/stages", h.crud.Create("crm_stages"))
	r.Put("/stages/{id}", h.crud.Update("crm_stages"))

	// Teams — list, create, update (no delete, no individual get)
	r.Get("/teams", h.crud.List("crm_teams",
		"id,name,user_id,member_ids,color"))
	r.Post("/teams", h.crud.Create("crm_teams"))
	r.Put("/teams/{id}", h.crud.Update("crm_teams"))

	// Lost Reasons — list, create (no update, no delete)
	r.Get("/lost-reasons", h.crud.List("crm_lost_reasons", "id,name"))
	r.Post("/lost-reasons", h.crud.Create("crm_lost_reasons"))

	// Tags — list, create (no update, no delete)
	r.Get("/tags", h.crud.List("crm_tags", "id,name,color"))
	r.Post("/tags", h.crud.Create("crm_tags"))
}
