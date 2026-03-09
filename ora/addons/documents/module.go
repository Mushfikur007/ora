// Package documents — Document Management, Folders, Shares, Workflow Rules, Tags.
package documents

import (
	"github.com/go-chi/chi/v5"
	"ora-erp/kernel"

	"ora-erp/addons/documents/controllers"
	"ora-erp/addons/documents/models"
	"ora-erp/addons/documents/security"
	"ora-erp/addons/documents/views"
)

// Module implements the documents addon.
type Module struct {
	handlers *controllers.Handlers
}

// New creates a new documents module instance.
func New() *Module { return &Module{} }

// Name returns the module identifier.
func (m *Module) Name() string { return "documents" }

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

// RegisterRoutes mounts the documents HTTP routes.
func (m *Module) RegisterRoutes(r chi.Router) {
	m.handlers.RegisterRoutes(r)
}
