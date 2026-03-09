// Package payroll — Payslips, Salary Rules, Structures, Contributions.
package payroll

import (
	"github.com/go-chi/chi/v5"
	"ora-erp/kernel"

	"ora-erp/addons/payroll/controllers"
	"ora-erp/addons/payroll/models"
	"ora-erp/addons/payroll/security"
	"ora-erp/addons/payroll/views"
)

// Module implements the payroll addon.
type Module struct {
	handlers *controllers.Handlers
}

// New creates a new payroll module instance.
func New() *Module { return &Module{} }

// Name returns the module identifier.
func (m *Module) Name() string { return "payroll" }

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

// RegisterRoutes mounts the payroll HTTP routes.
func (m *Module) RegisterRoutes(r chi.Router) {
	m.handlers.RegisterRoutes(r)
}
