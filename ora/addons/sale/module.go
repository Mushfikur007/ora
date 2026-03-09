// Package sale — Sales Orders, Order Lines, Quotation Templates.
package sale

import (
	"github.com/go-chi/chi/v5"
	"ora-erp/kernel"

	"ora-erp/addons/sale/controllers"
	"ora-erp/addons/sale/models"
	"ora-erp/addons/sale/security"
	"ora-erp/addons/sale/views"
)

// Module implements the sale addon.
type Module struct {
	handlers *controllers.Handlers
}

// New creates a new sale module instance.
func New() *Module { return &Module{} }

// Name returns the module identifier.
func (m *Module) Name() string { return "sale" }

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

// RegisterRoutes mounts the sale HTTP routes.
func (m *Module) RegisterRoutes(r chi.Router) {
	m.handlers.RegisterRoutes(r)
}
