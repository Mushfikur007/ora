// Package mail — Messaging, Discussion Channels, Activities, Mail Templates.
package mail

import (
	"github.com/go-chi/chi/v5"
	"ora-erp/kernel"

	"ora-erp/addons/mail/controllers"
	"ora-erp/addons/mail/models"
	"ora-erp/addons/mail/security"
	"ora-erp/addons/mail/views"
)

// Module implements the mail addon.
type Module struct {
	handlers *controllers.Handlers
}

// New creates a new mail module instance.
func New() *Module { return &Module{} }

// Name returns the module identifier.
func (m *Module) Name() string { return "mail" }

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

// RegisterRoutes mounts the mail HTTP routes.
func (m *Module) RegisterRoutes(r chi.Router) {
	m.handlers.RegisterRoutes(r)
}
