// Package attendance — Employee Check In/Out, Overtime Tracking.
package attendance

import (
	"github.com/go-chi/chi/v5"
	"ora-erp/kernel"

	"ora-erp/addons/attendance/controllers"
	"ora-erp/addons/attendance/models"
	"ora-erp/addons/attendance/security"
	"ora-erp/addons/attendance/views"
)

// Module implements the attendance addon.
type Module struct {
	handlers *controllers.Handlers
}

// New creates a new attendance module instance.
func New() *Module { return &Module{} }

// Name returns the module identifier.
func (m *Module) Name() string { return "attendance" }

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

// RegisterRoutes mounts the attendance HTTP routes.
func (m *Module) RegisterRoutes(r chi.Router) {
	m.handlers.RegisterRoutes(r)
}
