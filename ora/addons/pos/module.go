// Package pos — Point of Sale Sessions, Orders, Payments, Configs.
package pos

import (
	"github.com/go-chi/chi/v5"
	"ora-erp/kernel"

	"ora-erp/addons/pos/controllers"
	"ora-erp/addons/pos/models"
	"ora-erp/addons/pos/security"
	"ora-erp/addons/pos/views"
)

// Module implements the pos addon.
type Module struct {
	handlers *controllers.Handlers
}

// New creates a new pos module instance.
func New() *Module { return &Module{} }

// Name returns the module identifier.
func (m *Module) Name() string { return "pos" }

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

// RegisterRoutes mounts the pos HTTP routes.
func (m *Module) RegisterRoutes(r chi.Router) {
	m.handlers.RegisterRoutes(r)
}
