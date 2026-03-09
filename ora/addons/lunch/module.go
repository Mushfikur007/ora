// Package lunch — Lunch Orders, Products, Suppliers, Alerts, Locations.
package lunch

import (
	"github.com/go-chi/chi/v5"
	"ora-erp/kernel"

	"ora-erp/addons/lunch/controllers"
	"ora-erp/addons/lunch/models"
	"ora-erp/addons/lunch/security"
	"ora-erp/addons/lunch/views"
)

// Module implements the lunch addon.
type Module struct {
	handlers *controllers.Handlers
}

// New creates a new lunch module instance.
func New() *Module { return &Module{} }

// Name returns the module identifier.
func (m *Module) Name() string { return "lunch" }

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

// RegisterRoutes mounts the lunch HTTP routes.
func (m *Module) RegisterRoutes(r chi.Router) {
	m.handlers.RegisterRoutes(r)
}
