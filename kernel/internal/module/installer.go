package module

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"ora-erp/kernel/internal/rbac"
)

// EventPublisher is the interface the installer uses to publish events.
type EventPublisher interface {
	Publish(ctx context.Context, tenantID, eventType string, data map[string]interface{}) error
}

// RouteRegistrar is the interface the installer uses to register/deregister gateway routes.
type RouteRegistrar interface {
	RegisterModuleRoutes(ctx context.Context, tenantID string, moduleName string, endpoint string, routes []RouteDef) error
	DeregisterModuleRoutes(ctx context.Context, tenantID string, moduleName string) error
}

// Installer orchestrates the full module install/uninstall lifecycle.
type Installer struct {
	registry  *Registry
	loader    *Loader
	enforcer  *rbac.Enforcer
	events    EventPublisher
	router    RouteRegistrar
	logger    *slog.Logger
}

// NewInstaller creates a module Installer.
func NewInstaller(
	registry *Registry,
	loader *Loader,
	enforcer *rbac.Enforcer,
	events EventPublisher,
	router RouteRegistrar,
	logger *slog.Logger,
) *Installer {
	return &Installer{
		registry: registry,
		loader:   loader,
		enforcer: enforcer,
		events:   events,
		router:   router,
		logger:   logger,
	}
}

// InstallRequest holds the parameters for installing a module.
type InstallRequest struct {
	TenantID string            `json:"tenant_id"`
	Manifest *Manifest         `json:"manifest"`
	Endpoint string            `json:"endpoint"` // URL where the module serves
	Config   map[string]string `json:"config"`
}

// Install performs the full module installation lifecycle:
//  1. Validate manifest
//  2. Check version compatibility
//  3. Resolve dependencies
//  4. Create instance record (status=installing)
//  5. Register permissions
//  6. Register routes
//  7. Start module / health check
//  8. Set status=active
//  9. Publish module.installed event
func (i *Installer) Install(ctx context.Context, req InstallRequest) (*Instance, error) {
	m := req.Manifest
	i.logger.Info("installing module", "module", m.Name, "version", m.Version, "tenant", req.TenantID)

	// 1. Check if already installed.
	installed, err := i.registry.IsInstalled(ctx, req.TenantID, m.Name)
	if err != nil {
		return nil, fmt.Errorf("check installed: %w", err)
	}
	if installed {
		return nil, fmt.Errorf("module %s is already installed for tenant %s", m.Name, req.TenantID)
	}

	// 2. Resolve dependencies.
	installedMap, err := i.registry.GetInstalledMap(ctx, req.TenantID)
	if err != nil {
		return nil, fmt.Errorf("get installed map: %w", err)
	}

	loadOrder, err := ResolveDependencies(m, installedMap)
	if err != nil {
		return nil, fmt.Errorf("dependency resolution: %w", err)
	}
	i.logger.Info("dependency resolution complete", "order", loadOrder)

	// 3. Create instance record.
	now := time.Now().Unix()
	inst := &Instance{
		Name:        m.Name,
		Version:     m.Version,
		TenantID:    req.TenantID,
		Status:      StatusInstalling,
		Endpoint:    req.Endpoint,
		Config:      req.Config,
		InstalledAt: now,
		UpdatedAt:   now,
	}
	if err := i.registry.SaveInstance(ctx, inst); err != nil {
		return nil, fmt.Errorf("save instance: %w", err)
	}

	// 4. Register module manifest in catalog.
	if err := i.registry.RegisterManifest(ctx, m); err != nil {
		return nil, fmt.Errorf("register manifest: %w", err)
	}

	// 5. Register permissions.
	if len(m.Permissions) > 0 {
		perms := make([]rbac.Permission, len(m.Permissions))
		for j, p := range m.Permissions {
			perms[j] = rbac.Permission{
				Resource: m.Name + ":" + p.Resource,
				Actions:  p.Actions,
			}
		}
		if err := i.enforcer.RegisterModulePermissions(ctx, m.Name, perms); err != nil {
			i.rollback(ctx, inst)
			return nil, fmt.Errorf("register permissions: %w", err)
		}
	}

	// 6. Register routes.
	if i.router != nil && len(m.Routes) > 0 {
		if err := i.router.RegisterModuleRoutes(ctx, req.TenantID, m.Name, req.Endpoint, m.Routes); err != nil {
			i.rollback(ctx, inst)
			return nil, fmt.Errorf("register routes: %w", err)
		}
	}

	// 7. Start / health check.
	if err := i.loader.StartModule(ctx, inst, m); err != nil {
		// Record error but don't necessarily uninstall.
		inst.Status = StatusError
		inst.Error = err.Error()
		inst.UpdatedAt = time.Now().Unix()
		i.registry.SaveInstance(ctx, inst)

		i.events.Publish(ctx, req.TenantID, "module.load_failed", map[string]interface{}{
			"module_name":    m.Name,
			"module_version": m.Version,
			"error":          err.Error(),
		})
		return inst, fmt.Errorf("start module: %w", err)
	}

	// 8. Activate.
	inst.Status = StatusActive
	inst.UpdatedAt = time.Now().Unix()
	if err := i.registry.SaveInstance(ctx, inst); err != nil {
		return nil, fmt.Errorf("activate instance: %w", err)
	}

	// 9. Publish event.
	i.events.Publish(ctx, req.TenantID, "module.installed", map[string]interface{}{
		"module_name":    m.Name,
		"module_version": m.Version,
	})

	i.logger.Info("module installed successfully", "module", m.Name, "tenant", req.TenantID)
	return inst, nil
}

// Uninstall removes a module for a tenant.
func (i *Installer) Uninstall(ctx context.Context, tenantID, moduleName string) error {
	inst, err := i.registry.GetInstance(ctx, tenantID, moduleName)
	if err != nil {
		return fmt.Errorf("get instance: %w", err)
	}

	i.logger.Info("uninstalling module", "module", moduleName, "tenant", tenantID)

	inst.Status = StatusUninstalling
	inst.UpdatedAt = time.Now().Unix()
	i.registry.SaveInstance(ctx, inst)

	// Deregister routes.
	if i.router != nil {
		i.router.DeregisterModuleRoutes(ctx, tenantID, moduleName)
	}

	// Stop module.
	i.loader.StopModule(ctx, inst)

	// Remove instance record.
	if err := i.registry.RemoveInstance(ctx, tenantID, moduleName); err != nil {
		return fmt.Errorf("remove instance: %w", err)
	}

	i.events.Publish(ctx, tenantID, "module.uninstalled", map[string]interface{}{
		"module_name": moduleName,
	})

	i.logger.Info("module uninstalled", "module", moduleName, "tenant", tenantID)
	return nil
}

// Enable activates a disabled module.
func (i *Installer) Enable(ctx context.Context, tenantID, moduleName string) error {
	inst, err := i.registry.GetInstance(ctx, tenantID, moduleName)
	if err != nil {
		return err
	}

	if inst.Status == StatusActive {
		return nil
	}

	inst.Status = StatusActive
	inst.Error = ""
	inst.UpdatedAt = time.Now().Unix()
	if err := i.registry.SaveInstance(ctx, inst); err != nil {
		return err
	}

	i.events.Publish(ctx, tenantID, "module.enabled", map[string]interface{}{
		"module_name": moduleName,
	})
	return nil
}

// Disable deactivates a module without uninstalling.
func (i *Installer) Disable(ctx context.Context, tenantID, moduleName string) error {
	inst, err := i.registry.GetInstance(ctx, tenantID, moduleName)
	if err != nil {
		return err
	}

	inst.Status = StatusDisabled
	inst.UpdatedAt = time.Now().Unix()
	if err := i.registry.SaveInstance(ctx, inst); err != nil {
		return err
	}

	i.events.Publish(ctx, tenantID, "module.disabled", map[string]interface{}{
		"module_name": moduleName,
	})
	return nil
}

func (i *Installer) rollback(ctx context.Context, inst *Instance) {
	i.logger.Warn("rolling back module installation", "module", inst.Name)
	if i.router != nil {
		i.router.DeregisterModuleRoutes(ctx, inst.TenantID, inst.Name)
	}
	i.registry.RemoveInstance(ctx, inst.TenantID, inst.Name)
}
