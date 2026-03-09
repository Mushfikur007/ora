// Package mrp — Manufacturing, BOM, Work Centers, Work Orders, Production.
package mrp

import (
	"github.com/go-chi/chi/v5"
	"ora-erp/addons/mrp/controllers"
	"ora-erp/addons/mrp/models"
	"ora-erp/addons/mrp/security"
	"ora-erp/addons/mrp/views"
	"ora-erp/kernel"
)

// Module implements kernel.Module for the mrp (Manufacturing) addon.
type Module struct {
	handlers *controllers.Handlers
}

// New returns a new mrp module instance.
func New() *Module { return &Module{} }

// Name returns the unique module identifier.
func (m *Module) Name() string { return "mrp" }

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
