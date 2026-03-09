// Package controllers provides HTTP handlers for the quality module.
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

// NewHandlers creates quality handlers backed by the given services.
func NewHandlers(svc kernel.ModuleServices) *Handlers {
	return &Handlers{svc: svc, crud: kernel.NewCRUD(svc.DB)}
}

// RegisterRoutes mounts all quality HTTP routes.
func (h *Handlers) RegisterRoutes(r chi.Router) {
	// Quality Points — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/points", "quality_points",
		"id,name,product_ids,picking_type_ids,test_type_id,measure_on")

	// Quality Checks — list, create, get, update
	r.Get("/checks", h.crud.List("quality_checks", "id,name,point_id,product_id,quality_state,control_date"))
	r.Post("/checks", h.crud.Create("quality_checks"))
	r.Get("/checks/{id}", h.crud.Get("quality_checks"))
	r.Put("/checks/{id}", h.crud.Update("quality_checks"))

	// Quality Alerts — list, create, get, update
	r.Get("/alerts", h.crud.List("quality_alerts", "id,name,product_tmpl_id,team_id,stage_id,priority"))
	r.Post("/alerts", h.crud.Create("quality_alerts"))
	r.Get("/alerts/{id}", h.crud.Get("quality_alerts"))
	r.Put("/alerts/{id}", h.crud.Update("quality_alerts"))

	// Alert Stages — list, create
	r.Get("/alert-stages", h.crud.List("quality_alert_stages", "id,name,sequence,fold,done"))
	r.Post("/alert-stages", h.crud.Create("quality_alert_stages"))

	// Alert Teams — list, create
	r.Get("/teams", h.crud.List("quality_alert_teams", "id,name,company_id,alias_id"))
	r.Post("/teams", h.crud.Create("quality_alert_teams"))
}
