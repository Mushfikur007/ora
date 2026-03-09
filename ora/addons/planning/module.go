// Package planning — Planning Slots, Roles, Recurrency, Resource Allocation.
package planning

import (
	"github.com/go-chi/chi/v5"
	"ora-erp/kernel"

	"ora-erp/addons/planning/controllers"
	"ora-erp/addons/planning/models"
	"ora-erp/addons/planning/security"
	"ora-erp/addons/planning/views"
)

// Module implements the planning addon.
type Module struct {
	handlers *controllers.Handlers
}

// New creates a new planning module instance.
func New() *Module { return &Module{} }

// Name returns the module identifier.
func (m *Module) Name() string { return "planning" }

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

// RegisterRoutes mounts the planning HTTP routes.
func (m *Module) RegisterRoutes(r chi.Router) {
	m.handlers.RegisterRoutes(r)
}
