// Package helpdesk — Tickets, Teams, Stages, SLA Policies.
package helpdesk

import (
	"github.com/go-chi/chi/v5"
	"ora-erp/addons/helpdesk/controllers"
	"ora-erp/addons/helpdesk/models"
	"ora-erp/addons/helpdesk/security"
	"ora-erp/addons/helpdesk/views"
	"ora-erp/kernel"
)

// Module implements kernel.Module for the helpdesk addon.
type Module struct {
	handlers *controllers.Handlers
}

// New returns a new helpdesk module instance.
func New() *Module { return &Module{} }

// Name returns the unique module identifier.
func (m *Module) Name() string { return "helpdesk" }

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
