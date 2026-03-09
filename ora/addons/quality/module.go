// Package quality — Quality Points, Checks, Alerts, Control.
package quality

import (
	"github.com/go-chi/chi/v5"
	"ora-erp/addons/quality/controllers"
	"ora-erp/addons/quality/models"
	"ora-erp/addons/quality/security"
	"ora-erp/addons/quality/views"
	"ora-erp/kernel"
)

// Module implements kernel.Module for the quality addon.
type Module struct {
	handlers *controllers.Handlers
}

// New returns a new quality module instance.
func New() *Module { return &Module{} }

// Name returns the unique module identifier.
func (m *Module) Name() string { return "quality" }

// Init creates tables, registers views and access rules, and sets up handlers.
func (m *Module) Init(svc kernel.ModuleServices) error {
	if err := models.CreateTables(svc.DB); err != nil {
		return err
	}
	views.Register(svc.Views)
	security.Register(svc.Access)
	m.handlers = controllers.NewHandlers(svc)
	return nil
}

// RegisterRoutes mounts the module's HTTP routes on the given Chi router.
func (m *Module) RegisterRoutes(r chi.Router) {
	m.handlers.RegisterRoutes(r)
}
