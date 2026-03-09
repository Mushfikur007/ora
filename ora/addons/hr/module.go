// Package hr — Employees, Departments, Jobs, Work Locations, Skills, Contracts.
package hr

import (
	"github.com/go-chi/chi/v5"
	"ora-erp/kernel"

	"ora-erp/addons/hr/controllers"
	"ora-erp/addons/hr/models"
	"ora-erp/addons/hr/security"
	"ora-erp/addons/hr/views"
)

// Module implements the hr addon.
type Module struct {
	handlers *controllers.Handlers
}

// New creates a new hr module instance.
func New() *Module { return &Module{} }

// Name returns the module identifier.
func (m *Module) Name() string { return "hr" }

// Init creates tables, registers views and access rules.
func (m *Module) Init(svc kernel.ModuleServices) error {
	if err := models.CreateTables(svc.DB); err != nil {
		return err
	}
	views.Register(svc.Views)
	security.Register(svc.Access)
	m.handlers = controllers.NewHandlers(svc)
	return nil
}

// RegisterRoutes mounts the hr HTTP routes.
func (m *Module) RegisterRoutes(r chi.Router) {
	m.handlers.RegisterRoutes(r)
}
