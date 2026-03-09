// Package controllers provides HTTP handlers for the helpdesk module.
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

// NewHandlers creates helpdesk handlers backed by the given services.
func NewHandlers(svc kernel.ModuleServices) *Handlers {
	return &Handlers{svc: svc, crud: kernel.NewCRUD(svc.DB)}
}

// RegisterRoutes mounts all helpdesk HTTP routes.
func (h *Handlers) RegisterRoutes(r chi.Router) {
	// Tickets — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/tickets", "helpdesk_tickets",
		"id,name,team_id,user_id,partner_id,stage_id,priority,kanban_state")

	// Teams — list, create, update
	r.Get("/teams", h.crud.List("helpdesk_teams", "id,name,use_sla,use_rating,color"))
	r.Post("/teams", h.crud.Create("helpdesk_teams"))
	r.Put("/teams/{id}", h.crud.Update("helpdesk_teams"))

	// Stages — list, create, update
	r.Get("/stages", h.crud.List("helpdesk_stages", "id,name,sequence,fold,is_close"))
	r.Post("/stages", h.crud.Create("helpdesk_stages"))
	r.Put("/stages/{id}", h.crud.Update("helpdesk_stages"))

	// SLA Policies — list, create, update
	r.Get("/sla", h.crud.List("helpdesk_sla", "id,name,team_id,stage_id,priority,time_days,time_hours"))
	r.Post("/sla", h.crud.Create("helpdesk_sla"))
	r.Put("/sla/{id}", h.crud.Update("helpdesk_sla"))

	// Ticket Types — list, create
	r.Get("/types", h.crud.List("helpdesk_ticket_types", "id,name"))
	r.Post("/types", h.crud.Create("helpdesk_ticket_types"))
}
