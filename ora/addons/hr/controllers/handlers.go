// Package controllers defines HTTP handlers for the hr module.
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

// RegisterRoutes mounts all hr routes on the given router.
func (h *Handlers) RegisterRoutes(r chi.Router) {
	// Employees — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/employees", "hr_employees",
		"id,name,job_id,department_id,work_email,work_phone,is_active")

	// Departments — list, create, update, delete (no individual get)
	r.Get("/departments", h.crud.List("hr_departments",
		"id,name,parent_id,manager_id,company_id"))
	r.Post("/departments", h.crud.Create("hr_departments"))
	r.Put("/departments/{id}", h.crud.Update("hr_departments"))
	r.Delete("/departments/{id}", h.crud.Delete("hr_departments"))

	// Jobs — list, create, update (no get, no delete)
	r.Get("/jobs", h.crud.List("hr_jobs",
		"id,name,department_id,no_of_recruitment,expected_employees"))
	r.Post("/jobs", h.crud.Create("hr_jobs"))
	r.Put("/jobs/{id}", h.crud.Update("hr_jobs"))

	// Work Locations — list, create
	r.Get("/work-locations", h.crud.List("hr_work_locations",
		"id,name,address_id,location_type"))
	r.Post("/work-locations", h.crud.Create("hr_work_locations"))

	// Contracts — list, create, get, update (no delete)
	r.Get("/contracts", h.crud.List("hr_contracts",
		"id,name,employee_id,state,date_start,date_end,wage"))
	r.Post("/contracts", h.crud.Create("hr_contracts"))
	r.Get("/contracts/{id}", h.crud.Get("hr_contracts"))
	r.Put("/contracts/{id}", h.crud.Update("hr_contracts"))

	// Skills — list, create
	r.Get("/skills", h.crud.List("hr_skills", "id,name,skill_type_id"))
	r.Post("/skills", h.crud.Create("hr_skills"))

	// Skill Types — list, create
	r.Get("/skill-types", h.crud.List("hr_skill_types", "id,name"))
	r.Post("/skill-types", h.crud.Create("hr_skill_types"))

	// Employee Skills — list, create
	r.Get("/employee-skills", h.crud.List("hr_employee_skills",
		"id,employee_id,skill_id,skill_level_id"))
	r.Post("/employee-skills", h.crud.Create("hr_employee_skills"))

	// Plans — list, create
	r.Get("/plans", h.crud.List("hr_plans", "id,name,plan_type"))
	r.Post("/plans", h.crud.Create("hr_plans"))
}
