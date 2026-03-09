// Package controllers defines HTTP handlers for the event module.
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

// RegisterRoutes mounts all event routes on the given router.
func (h *Handlers) RegisterRoutes(r chi.Router) {
	// Events — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/events", "events",
		"id,name,date_begin,date_end,organizer_id,stage_id")

	// Registrations — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/registrations", "event_registrations",
		"id,event_id,partner_id,name,email,state")

	// Tickets — list, create, update, delete
	r.Get("/tickets", h.crud.List("event_tickets",
		"id,event_id,name,seats_max,price"))
	r.Post("/tickets", h.crud.Create("event_tickets"))
	r.Put("/tickets/{id}", h.crud.Update("event_tickets"))
	r.Delete("/tickets/{id}", h.crud.Delete("event_tickets"))

	// Stages — list, create, update
	r.Get("/stages", h.crud.List("event_stages",
		"id,name,sequence,pipe_status"))
	r.Post("/stages", h.crud.Create("event_stages"))
	r.Put("/stages/{id}", h.crud.Update("event_stages"))

	// Tracks — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/tracks", "event_tracks",
		"id,name,event_id,stage_id,partner_id")

	// Sponsors — list, create
	r.Get("/sponsors", h.crud.List("event_sponsors",
		"id,event_id,partner_id,sponsor_type_id"))
	r.Post("/sponsors", h.crud.Create("event_sponsors"))
}
