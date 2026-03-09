// Package controllers defines HTTP handlers for the contacts module.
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

// RegisterRoutes mounts all contacts routes on the given router.
func (h *Handlers) RegisterRoutes(r chi.Router) {
	// Partners — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/partners", "res_partners",
		"id,name,email,phone,company_type,is_company")

	// Addresses — list, create, update, delete
	r.Get("/addresses", h.crud.List("res_partner_addresses",
		"id,partner_id,type,street,city,country_id"))
	r.Post("/addresses", h.crud.Create("res_partner_addresses"))
	r.Put("/addresses/{id}", h.crud.Update("res_partner_addresses"))
	r.Delete("/addresses/{id}", h.crud.Delete("res_partner_addresses"))

	// Bank Accounts — list, create, update, delete
	r.Get("/bank-accounts", h.crud.List("res_partner_banks",
		"id,partner_id,acc_number,bank_id"))
	r.Post("/bank-accounts", h.crud.Create("res_partner_banks"))
	r.Put("/bank-accounts/{id}", h.crud.Update("res_partner_banks"))
	r.Delete("/bank-accounts/{id}", h.crud.Delete("res_partner_banks"))

	// Categories — list, create, update
	r.Get("/categories", h.crud.List("res_partner_categories",
		"id,name,color,parent_id"))
	r.Post("/categories", h.crud.Create("res_partner_categories"))
	r.Put("/categories/{id}", h.crud.Update("res_partner_categories"))

	// Titles — list, create
	r.Get("/titles", h.crud.List("res_partner_titles",
		"id,name,shortcut"))
	r.Post("/titles", h.crud.Create("res_partner_titles"))

	// Industries — list, create
	r.Get("/industries", h.crud.List("res_partner_industries",
		"id,name,full_name"))
	r.Post("/industries", h.crud.Create("res_partner_industries"))

	// Countries — list only
	r.Get("/countries", h.crud.List("res_countries",
		"id,name,code,currency_id"))

	// States — list only
	r.Get("/states", h.crud.List("res_country_states",
		"id,name,code,country_id"))
}
