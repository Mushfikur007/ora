// Package controllers defines HTTP handlers for the calendar module.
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

// RegisterRoutes mounts all calendar routes on the given router.
func (h *Handlers) RegisterRoutes(r chi.Router) {
	// Calendar Events — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/events", "calendar_events",
		"id,name,start,stop,user_id,partner_ids,allday")

	// Attendees — list, create, update, delete
	r.Get("/attendees", h.crud.List("calendar_attendees",
		"id,event_id,partner_id,state"))
	r.Post("/attendees", h.crud.Create("calendar_attendees"))
	r.Put("/attendees/{id}", h.crud.Update("calendar_attendees"))
	r.Delete("/attendees/{id}", h.crud.Delete("calendar_attendees"))

	// Alarms — list, create, update, delete
	r.Get("/alarms", h.crud.List("calendar_alarms",
		"id,name,alarm_type,duration"))
	r.Post("/alarms", h.crud.Create("calendar_alarms"))
	r.Put("/alarms/{id}", h.crud.Update("calendar_alarms"))
	r.Delete("/alarms/{id}", h.crud.Delete("calendar_alarms"))

	// Recurrence — list, create, update
	r.Get("/recurrence", h.crud.List("calendar_recurrence",
		"id,event_id,rrule_type,interval"))
	r.Post("/recurrence", h.crud.Create("calendar_recurrence"))
	r.Put("/recurrence/{id}", h.crud.Update("calendar_recurrence"))
}
