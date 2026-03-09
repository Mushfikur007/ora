// Package website — Sites, Pages, Menus, Visitors, Redirects.
package website

import (
	"github.com/go-chi/chi/v5"
	"ora-erp/kernel"

	"ora-erp/addons/website/controllers"
	"ora-erp/addons/website/models"
	"ora-erp/addons/website/security"
	"ora-erp/addons/website/views"
)

// Module implements the website addon.
type Module struct {
	handlers *controllers.Handlers
}

// New creates a new website module instance.
func New() *Module { return &Module{} }

// Name returns the module identifier.
func (m *Module) Name() string { return "website" }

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

// RegisterRoutes mounts the website HTTP routes.
func (m *Module) RegisterRoutes(r chi.Router) {
	m.handlers.RegisterRoutes(r)
}
