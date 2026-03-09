// Package purchase — Purchase Orders, RFQs, Vendor Bills.
package purchase

import (
	"github.com/go-chi/chi/v5"
	"ora-erp/kernel"

	"ora-erp/addons/purchase/controllers"
	"ora-erp/addons/purchase/models"
	"ora-erp/addons/purchase/security"
	"ora-erp/addons/purchase/views"
)

// Module implements the purchase addon.
type Module struct {
	handlers *controllers.Handlers
}

// New creates a new purchase module instance.
func New() *Module { return &Module{} }

// Name returns the module identifier.
func (m *Module) Name() string { return "purchase" }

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

// RegisterRoutes mounts the purchase HTTP routes.
func (m *Module) RegisterRoutes(r chi.Router) {
	m.handlers.RegisterRoutes(r)
}
