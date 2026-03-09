// Package crm — Leads, Opportunities, Pipeline, Teams, Activities.
package crm

import (
	"github.com/go-chi/chi/v5"
	"ora-erp/kernel"

	"ora-erp/addons/crm/controllers"
	"ora-erp/addons/crm/models"
	"ora-erp/addons/crm/security"
	"ora-erp/addons/crm/views"
)

// Module implements the crm addon.
type Module struct {
	handlers *controllers.Handlers
}

// New creates a new crm module instance.
func New() *Module { return &Module{} }

// Name returns the module identifier.
func (m *Module) Name() string { return "crm" }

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

// RegisterRoutes mounts the crm HTTP routes.
func (m *Module) RegisterRoutes(r chi.Router) {
	m.handlers.RegisterRoutes(r)
}
