// Package sign — Electronic Signatures, Templates, Requests, Items, Logs.
package sign

import (
	"github.com/go-chi/chi/v5"
	"ora-erp/kernel"

	"ora-erp/addons/sign/controllers"
	"ora-erp/addons/sign/models"
	"ora-erp/addons/sign/security"
	"ora-erp/addons/sign/views"
)

// Module implements the sign addon.
type Module struct {
	handlers *controllers.Handlers
}

// New creates a new sign module instance.
func New() *Module { return &Module{} }

// Name returns the module identifier.
func (m *Module) Name() string { return "sign" }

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

// RegisterRoutes mounts the sign HTTP routes.
func (m *Module) RegisterRoutes(r chi.Router) {
	m.handlers.RegisterRoutes(r)
}
