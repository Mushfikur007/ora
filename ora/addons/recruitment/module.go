// Package recruitment — Job Applicants, Stages, Interview, Talent Pools.
package recruitment

import (
	"github.com/go-chi/chi/v5"
	"ora-erp/kernel"

	"ora-erp/addons/recruitment/controllers"
	"ora-erp/addons/recruitment/models"
	"ora-erp/addons/recruitment/security"
	"ora-erp/addons/recruitment/views"
)

// Module implements the recruitment addon.
type Module struct {
	handlers *controllers.Handlers
}

// New creates a new recruitment module instance.
func New() *Module { return &Module{} }

// Name returns the module identifier.
func (m *Module) Name() string { return "recruitment" }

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

// RegisterRoutes mounts the recruitment HTTP routes.
func (m *Module) RegisterRoutes(r chi.Router) {
	m.handlers.RegisterRoutes(r)
}
