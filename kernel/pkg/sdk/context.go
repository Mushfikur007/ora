package sdk

import (
	"fmt"
	"log/slog"
	"net/http"
)

// KernelServices holds the shared infrastructure provided by the kernel
// when loading modules in-process (single-binary mode).
type KernelServices struct {
	ModuleName string
	Logger     *slog.Logger
	RedisAddr  string
	RedisPass  string
	RedisDB    int
	NatsURL    string
	KernelURL  string
}

// ModuleContext is the central object passed to a module's Init() method.
// It provides access to all kernel services:
//
//	Router      — register HTTP routes
//	Events      — publish/subscribe to events
//	Store       — tenant-scoped data persistence
//	Cache       — fast key-value caching
//	Log         — structured logger
//	Config      — hierarchical configuration
//	Permissions — declare & enforce permissions
//	UI          — declare UI extensions
type ModuleContext struct {
	name   string
	logger *slog.Logger

	router      *Router
	events      *EventBus
	store       *Datastore
	cache       *Cache
	config      *ConfigAccessor
	permissions *PermissionManager
	ui          *UIManager
	mux         *http.ServeMux
}

// NewModuleContextFromKernel creates a ModuleContext using shared kernel services.
// Called by the kernel server when loading addon modules in-process.
func NewModuleContextFromKernel(ks KernelServices) (*ModuleContext, error) {
	// Datastore (Redis)
	store, err := newDatastore(ks.RedisAddr, ks.RedisPass, ks.RedisDB, ks.ModuleName)
	if err != nil {
		return nil, fmt.Errorf("datastore for %s: %w", ks.ModuleName, err)
	}

	// Event bus (NATS)
	events, err := newEventBus(ks.NatsURL, ks.ModuleName, ks.Logger)
	if err != nil {
		store.close()
		return nil, fmt.Errorf("event bus for %s: %w", ks.ModuleName, err)
	}

	mux := http.NewServeMux()
	router := newRouter(mux)
	cache := newCache(store.Client(), ks.ModuleName)
	config := newConfigAccessor(ks.KernelURL, "", ks.ModuleName)
	perms := newPermissionManager()
	ui := newUIManager()

	return &ModuleContext{
		name:        ks.ModuleName,
		logger:      ks.Logger,
		router:      router,
		events:      events,
		store:       store,
		cache:       cache,
		config:      config,
		permissions: perms,
		ui:          ui,
		mux:         mux,
	}, nil
}

// Router returns the route registration interface.
//
// Example:
//
//	ctx.Router().GET("/products", listProducts)
//	ctx.Router().POST("/products", createProduct, sdk.WithPermission("inventory.write"))
func (c *ModuleContext) Router() *Router {
	return c.router
}

// Events returns the event bus for publish/subscribe.
//
// Example:
//
//	ctx.Events().Publish(r.Context(), "inventory.updated", data)
//	ctx.Events().Subscribe("order.created", handler)
func (c *ModuleContext) Events() *EventBus {
	return c.events
}

// Store returns the tenant-scoped datastore.
//
// Example:
//
//	products := ctx.Store().ForTenant(tenantID).Collection("products")
//	products.Set(ctx, "p1", product)
func (c *ModuleContext) Store() *Datastore {
	return c.store
}

// Cache returns the module-scoped cache.
//
// Example:
//
//	ctx.Cache().Set(r.Context(), "stats", stats, 5*time.Minute)
func (c *ModuleContext) Cache() *Cache {
	return c.cache
}

// Log returns the module's structured logger.
//
// Example:
//
//	ctx.Log().Info("product created", "id", product.ID)
func (c *ModuleContext) Log() *slog.Logger {
	return c.logger
}

// Config returns the configuration accessor.
//
// Example:
//
//	warehouses := ctx.Config().GetWithDefault(r.Context(), "max_warehouses", "10")
func (c *ModuleContext) Config() *ConfigAccessor {
	return c.config
}

// Permissions returns the permission declaration/enforcement interface.
//
// Example:
//
//	ctx.Permissions().Declare("inventory.read", "View inventory data")
func (c *ModuleContext) Permissions() *PermissionManager {
	return c.permissions
}

// UI returns the UI extension manager.
//
// Example:
//
//	ctx.UI().AddMenuItem(sdk.MenuItem{Label: "Inventory", Icon: "package", Path: "/inventory"})
func (c *ModuleContext) UI() *UIManager {
	return c.ui
}

// ModuleName returns the name of this module.
func (c *ModuleContext) ModuleName() string {
	return c.name
}

// Mux returns the module's HTTP mux (used by the kernel to mount routes).
func (c *ModuleContext) Mux() *http.ServeMux {
	return c.mux
}

// Close releases resources owned by the module context.
func (c *ModuleContext) Close() {
	if c.store != nil {
		c.store.close()
	}
	if c.events != nil {
		c.events.close()
	}
}
