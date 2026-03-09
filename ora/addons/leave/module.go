// Package leave — Time Off/Leave Requests, Allocations, Accrual Plans.
package leave

import (
	"github.com/go-chi/chi/v5"
	"ora-erp/kernel"

	"ora-erp/addons/leave/controllers"
	"ora-erp/addons/leave/models"
	"ora-erp/addons/leave/security"
	"ora-erp/addons/leave/views"
)

// Module implements the leave addon.
type Module struct {
	handlers *controllers.Handlers
}

// New creates a new leave module instance.
func New() *Module { return &Module{} }

// Name returns the module identifier.
func (m *Module) Name() string { return "leave" }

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

// RegisterRoutes mounts the leave HTTP routes.
func (m *Module) RegisterRoutes(r chi.Router) {
	m.handlers.RegisterRoutes(r)
}
