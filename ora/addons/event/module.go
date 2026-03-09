// Package event — Events, Registrations, Tickets, Stages, Event Tracks.
package event

import (
	"github.com/go-chi/chi/v5"
	"ora-erp/kernel"

	"ora-erp/addons/event/controllers"
	"ora-erp/addons/event/models"
	"ora-erp/addons/event/security"
	"ora-erp/addons/event/views"
)

// Module implements the event addon.
type Module struct {
	handlers *controllers.Handlers
}

// New creates a new event module instance.
func New() *Module { return &Module{} }

// Name returns the module identifier.
func (m *Module) Name() string { return "event" }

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

// RegisterRoutes mounts the event HTTP routes.
func (m *Module) RegisterRoutes(r chi.Router) {
	m.handlers.RegisterRoutes(r)
}
