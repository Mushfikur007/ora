// Package calendar — Events, Attendees, Alarms, Recurrence Rules.
package calendar

import (
	"github.com/go-chi/chi/v5"
	"ora-erp/kernel"

	"ora-erp/addons/calendar/controllers"
	"ora-erp/addons/calendar/models"
	"ora-erp/addons/calendar/security"
	"ora-erp/addons/calendar/views"
)

// Module implements the calendar addon.
type Module struct {
	handlers *controllers.Handlers
}

// New creates a new calendar module instance.
func New() *Module { return &Module{} }

// Name returns the module identifier.
func (m *Module) Name() string { return "calendar" }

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

// RegisterRoutes mounts the calendar HTTP routes.
func (m *Module) RegisterRoutes(r chi.Router) {
	m.handlers.RegisterRoutes(r)
}
