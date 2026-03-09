// Package expense — Employee Expense Reports and Expense Lines.
package expense

import (
	"github.com/go-chi/chi/v5"
	"ora-erp/kernel"

	"ora-erp/addons/expense/controllers"
	"ora-erp/addons/expense/models"
	"ora-erp/addons/expense/security"
	"ora-erp/addons/expense/views"
)

// Module implements the expense addon.
type Module struct {
	handlers *controllers.Handlers
}

// New creates a new expense module instance.
func New() *Module { return &Module{} }

// Name returns the module identifier.
func (m *Module) Name() string { return "expense" }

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

// RegisterRoutes mounts the expense HTTP routes.
func (m *Module) RegisterRoutes(r chi.Router) {
	m.handlers.RegisterRoutes(r)
}
