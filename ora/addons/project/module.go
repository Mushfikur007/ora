// Package project — Projects, Tasks, Milestones, Updates, Tags.
package project

import (
	"github.com/go-chi/chi/v5"
	"ora-erp/kernel"

	"ora-erp/addons/project/controllers"
	"ora-erp/addons/project/models"
	"ora-erp/addons/project/security"
	"ora-erp/addons/project/views"
)

// Module implements the project addon.
type Module struct {
	handlers *controllers.Handlers
}

// New creates a new project module instance.
func New() *Module { return &Module{} }

// Name returns the module identifier.
func (m *Module) Name() string { return "project" }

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

// RegisterRoutes mounts the project HTTP routes.
func (m *Module) RegisterRoutes(r chi.Router) {
	m.handlers.RegisterRoutes(r)
}
