// Package survey — Surveys, Questions, Answer Options, User Inputs.
package survey

import (
	"github.com/go-chi/chi/v5"
	"ora-erp/kernel"

	"ora-erp/addons/survey/controllers"
	"ora-erp/addons/survey/models"
	"ora-erp/addons/survey/security"
	"ora-erp/addons/survey/views"
)

// Module implements the survey addon.
type Module struct {
	handlers *controllers.Handlers
}

// New creates a new survey module instance.
func New() *Module { return &Module{} }

// Name returns the module identifier.
func (m *Module) Name() string { return "survey" }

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

// RegisterRoutes mounts the survey HTTP routes.
func (m *Module) RegisterRoutes(r chi.Router) {
	m.handlers.RegisterRoutes(r)
}
