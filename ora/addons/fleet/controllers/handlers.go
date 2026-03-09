// Package controllers provides HTTP handlers for the fleet module.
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

// NewHandlers creates fleet handlers backed by the given services.
func NewHandlers(svc kernel.ModuleServices) *Handlers {
	return &Handlers{svc: svc, crud: kernel.NewCRUD(svc.DB)}
}

// RegisterRoutes mounts all fleet HTTP routes.
func (h *Handlers) RegisterRoutes(r chi.Router) {
	// Vehicles — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/vehicles", "fleet_vehicles",
		"id,name,license_plate,model_id,driver_id,state_id")

	// Vehicle Models — list, create
	r.Get("/models", h.crud.List("fleet_vehicle_models", "id,name,brand_id,vehicle_type"))
	r.Post("/models", h.crud.Create("fleet_vehicle_models"))

	// Vehicle Brands — list, create
	r.Get("/brands", h.crud.List("fleet_vehicle_brands", "id,name"))
	r.Post("/brands", h.crud.Create("fleet_vehicle_brands"))

	// Service Logs — list, create, update
	r.Get("/services", h.crud.List("fleet_vehicle_log_services", "id,vehicle_id,service_type_id,date,amount,state"))
	r.Post("/services", h.crud.Create("fleet_vehicle_log_services"))
	r.Put("/services/{id}", h.crud.Update("fleet_vehicle_log_services"))

	// Contracts — list, create, update
	r.Get("/contracts", h.crud.List("fleet_vehicle_log_contracts", "id,vehicle_id,cost_subtype_id,start_date,expiration_date,state"))
	r.Post("/contracts", h.crud.Create("fleet_vehicle_log_contracts"))
	r.Put("/contracts/{id}", h.crud.Update("fleet_vehicle_log_contracts"))

	// Odometer — list, create
	r.Get("/odometer", h.crud.List("fleet_vehicle_odometer", "id,vehicle_id,value,date,unit"))
	r.Post("/odometer", h.crud.Create("fleet_vehicle_odometer"))
}
