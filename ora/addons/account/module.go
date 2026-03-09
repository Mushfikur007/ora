package account

import (
	"github.com/go-chi/chi/v5"
	"ora-erp/addons/account/controllers"
	"ora-erp/addons/account/models"
	"ora-erp/addons/account/security"
	"ora-erp/addons/account/views"
	"ora-erp/kernel"
)

type Module struct {
	handlers *controllers.Handlers
}

func New() *Module { return &Module{} }

func (m *Module) Name() string { return "account" }

func (m *Module) Init(svc kernel.ModuleServices) error {
	if err := models.CreateTables(svc.DB); err != nil {
		return err
	}
	views.Register(svc.Views)
	security.Register(svc.Access)
	m.handlers = controllers.NewHandlers(svc)
	return nil
}

func (m *Module) RegisterRoutes(r chi.Router) {
	m.handlers.RegisterRoutes(r)
}
