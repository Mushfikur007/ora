// Package contacts — Partners, Addresses, Bank Accounts, Categories, Titles.
package contacts

import (
	"github.com/go-chi/chi/v5"
	"ora-erp/kernel"

	"ora-erp/addons/contacts/controllers"
	"ora-erp/addons/contacts/models"
	"ora-erp/addons/contacts/security"
	"ora-erp/addons/contacts/views"
)

// Module implements the contacts addon.
type Module struct {
	handlers *controllers.Handlers
}

// New creates a new contacts module instance.
func New() *Module { return &Module{} }

// Name returns the module identifier.
func (m *Module) Name() string { return "contacts" }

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

// RegisterRoutes mounts the contacts HTTP routes.
func (m *Module) RegisterRoutes(r chi.Router) {
	m.handlers.RegisterRoutes(r)
}
