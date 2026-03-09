// Package controllers defines HTTP handlers for the payroll module.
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

// RegisterRoutes mounts all payroll routes on the given router.
func (h *Handlers) RegisterRoutes(r chi.Router) {
	// Payslips — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/payslips", "payroll_payslips",
		"id,name,employee_id,state,date_from,date_to,net_wage")

	// Structures — list, create, update (no get, no delete)
	r.Get("/structures", h.crud.List("payroll_structures", "id,name,type_id"))
	r.Post("/structures", h.crud.Create("payroll_structures"))
	r.Put("/structures/{id}", h.crud.Update("payroll_structures"))

	// Structure Types — list, create
	r.Get("/structure-types", h.crud.List("payroll_structure_types",
		"id,name,wage_type"))
	r.Post("/structure-types", h.crud.Create("payroll_structure_types"))

	// Salary Rules — list, create, update (no get, no delete)
	r.Get("/rules", h.crud.List("payroll_salary_rules",
		"id,name,code,category_id,struct_id,amount_select"))
	r.Post("/rules", h.crud.Create("payroll_salary_rules"))
	r.Put("/rules/{id}", h.crud.Update("payroll_salary_rules"))

	// Rule Categories — list, create
	r.Get("/rule-categories", h.crud.List("payroll_rule_categories",
		"id,name,code"))
	r.Post("/rule-categories", h.crud.Create("payroll_rule_categories"))

	// Payslip Batches — list, create, update (no get, no delete)
	r.Get("/batches", h.crud.List("payroll_payslip_runs",
		"id,name,state,date_start,date_end"))
	r.Post("/batches", h.crud.Create("payroll_payslip_runs"))
	r.Put("/batches/{id}", h.crud.Update("payroll_payslip_runs"))

	// Contributions — list, create
	r.Get("/contributions", h.crud.List("payroll_contributions",
		"id,name,partner_id,contribution_type"))
	r.Post("/contributions", h.crud.Create("payroll_contributions"))
}
