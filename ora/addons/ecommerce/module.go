// Package ecommerce — Website Sale, Carts, Wishlists, Payment Transactions.
package ecommerce

import (
	"github.com/go-chi/chi/v5"
	"ora-erp/kernel"

	"ora-erp/addons/ecommerce/controllers"
	"ora-erp/addons/ecommerce/models"
	"ora-erp/addons/ecommerce/security"
	"ora-erp/addons/ecommerce/views"
)

// Module implements the ecommerce addon.
type Module struct {
	handlers *controllers.Handlers
}

// New creates a new ecommerce module instance.
func New() *Module { return &Module{} }

// Name returns the module identifier.
func (m *Module) Name() string { return "ecommerce" }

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

// RegisterRoutes mounts the ecommerce HTTP routes.
func (m *Module) RegisterRoutes(r chi.Router) {
	m.handlers.RegisterRoutes(r)
}
