package src

import (
	"context"
	"database/sql"
	"log/slog"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// Module defines the interface every addon must implement.
// No reflection, no init() magic — modules are registered statically.
type Module interface {
	// Name returns the unique module identifier.
	Name() string

	// Init is called once during startup to let the module run migrations,
	// seed data, or set up event subscriptions using the provided services.
	Init(svc ModuleServices) error

	// RegisterRoutes mounts the module's HTTP routes on the given Chi router.
	// The router is already sub-mounted under /api/v1/{module-name}/.
	RegisterRoutes(r chi.Router)
}

// ModuleServices provides kernel services to addon modules.
// Modules receive this during Init — no globals, no singletons.
type ModuleServices struct {
	DB       *DB
	Cache    *Cache
	Events   *EventBus
	Auth     *Auth
	Logger   *slog.Logger
	Views    *ViewRegistry
	Menus    *MenuRegistry
	Access   *AccessRegistry
}

// ModuleLoader manages static module registration and initialization.
type ModuleLoader struct {
	modules  []Module
	services ModuleServices
	logger   *slog.Logger
}

// NewModuleLoader creates a loader with the provided kernel services.
func NewModuleLoader(svc ModuleServices, logger *slog.Logger) *ModuleLoader {
	return &ModuleLoader{
		services: svc,
		logger:   logger,
	}
}

// Register adds a module to the loader. Call before Init.
func (ml *ModuleLoader) Register(mods ...Module) {
	ml.modules = append(ml.modules, mods...)
}

// InitAll initializes all registered modules and mounts their routes.
func (ml *ModuleLoader) InitAll(r chi.Router) error {
	for _, mod := range ml.modules {
		name := mod.Name()
		ml.logger.Info("initializing module", "module", name)

		modLogger := ml.logger.With("module", name)
		svc := ml.services
		svc.Logger = modLogger

		if err := mod.Init(svc); err != nil {
			return &ModuleInitError{Module: name, Err: err}
		}

		// Mount module routes under /api/v1/{module-name}/
		r.Route("/api/v1/"+name, func(sub chi.Router) {
			mod.RegisterRoutes(sub)
		})

		ml.logger.Info("module loaded", "module", name)
	}
	return nil
}

// Modules returns the list of registered modules.
func (ml *ModuleLoader) Modules() []Module {
	return ml.modules
}

// ── Module CRUD (database-backed module registry) ───────────────────

// ModuleRecord represents a row in the modules table.
type ModuleRecord struct {
	ID          string
	Name        string
	Label       string
	Description string
	IsActive    bool
	CreatedBy   string
}

// EnsureModuleRegistered inserts a module record if it doesn't exist.
func EnsureModuleRegistered(ctx context.Context, db *DB, name, label, description string) (string, error) {
	var id string
	err := db.QueryRow(ctx,
		`SELECT id FROM modules WHERE name = $1`, name,
	).Scan(&id)

	if err == sql.ErrNoRows {
		id = uuid.New().String()
		_, err = db.Exec(ctx,
			`INSERT INTO modules (id, name, label, description, is_active, created_at, updated_at)
			 VALUES ($1, $2, $3, $4, true, now(), now())`,
			id, name, label, description,
		)
		if err != nil {
			return "", err
		}
		return id, nil
	}

	return id, err
}

// ── Errors ──────────────────────────────────────────────────────────

// ModuleInitError wraps a module initialization failure.
type ModuleInitError struct {
	Module string
	Err    error
}

func (e *ModuleInitError) Error() string {
	return "module " + e.Module + " init failed: " + e.Err.Error()
}

func (e *ModuleInitError) Unwrap() error { return e.Err }
