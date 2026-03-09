package module

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/redis/go-redis/v9"

	"ora-erp/kernel/internal/store"
)

var ErrModuleNotFound = errors.New("module not found")

// Registry stores module metadata in Redis.
type Registry struct {
	store *store.RedisStore
}

// NewRegistry creates a module Registry.
func NewRegistry(s *store.RedisStore) *Registry {
	return &Registry{store: s}
}

// RegisterManifest stores a module manifest in the catalog, keyed by name+version.
func (r *Registry) RegisterManifest(ctx context.Context, m *Manifest) error {
	data, err := json.Marshal(m)
	if err != nil {
		return fmt.Errorf("marshal manifest: %w", err)
	}

	key := store.KeyModuleManifest(m.Name, m.Version)
	if err := r.store.Set(ctx, key, string(data), 0); err != nil {
		return fmt.Errorf("store manifest: %w", err)
	}

	// Track known versions as a sorted set (score = timestamp).
	return r.store.ZAdd(ctx, store.KeyModuleVersions(m.Name), redis.Z{
		Score:  float64(0), // caller can set a real timestamp
		Member: m.Version,
	})
}

// GetManifest retrieves a manifest by name and version.
func (r *Registry) GetManifest(ctx context.Context, name, version string) (*Manifest, error) {
	data, err := r.store.Get(ctx, store.KeyModuleManifest(name, version))
	if errors.Is(err, redis.Nil) {
		return nil, ErrModuleNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get manifest: %w", err)
	}

	var m Manifest
	if err := json.Unmarshal([]byte(data), &m); err != nil {
		return nil, fmt.Errorf("unmarshal manifest: %w", err)
	}
	return &m, nil
}

// GetInstance retrieves the runtime state of an installed module for a tenant.
func (r *Registry) GetInstance(ctx context.Context, tenantID, name string) (*Instance, error) {
	data, err := r.store.Get(ctx, store.KeyModuleInstance(tenantID, name))
	if errors.Is(err, redis.Nil) {
		return nil, ErrModuleNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get instance: %w", err)
	}

	var inst Instance
	if err := json.Unmarshal([]byte(data), &inst); err != nil {
		return nil, fmt.Errorf("unmarshal instance: %w", err)
	}
	return &inst, nil
}

// SaveInstance stores the runtime state of a module instance.
func (r *Registry) SaveInstance(ctx context.Context, inst *Instance) error {
	data, err := json.Marshal(inst)
	if err != nil {
		return fmt.Errorf("marshal instance: %w", err)
	}

	pipe := r.store.Pipeline()
	pipe.Set(ctx, store.KeyModuleInstance(inst.TenantID, inst.Name), string(data), 0)
	pipe.SAdd(ctx, store.KeyModulesInstalled(inst.TenantID), inst.Name)
	_, err = pipe.Exec(ctx)
	return err
}

// RemoveInstance deletes a module instance record.
func (r *Registry) RemoveInstance(ctx context.Context, tenantID, name string) error {
	pipe := r.store.Pipeline()
	pipe.Del(ctx, store.KeyModuleInstance(tenantID, name))
	pipe.SRem(ctx, store.KeyModulesInstalled(tenantID), name)
	_, err := pipe.Exec(ctx)
	return err
}

// ListInstalled returns all installed module instances for a tenant.
func (r *Registry) ListInstalled(ctx context.Context, tenantID string) ([]*Instance, error) {
	names, err := r.store.SMembers(ctx, store.KeyModulesInstalled(tenantID))
	if err != nil {
		return nil, fmt.Errorf("list installed: %w", err)
	}

	instances := make([]*Instance, 0, len(names))
	for _, name := range names {
		inst, err := r.GetInstance(ctx, tenantID, name)
		if err == nil {
			instances = append(instances, inst)
		}
	}
	return instances, nil
}

// GetInstalledMap returns installed modules as a name→instance map (for dependency resolution).
func (r *Registry) GetInstalledMap(ctx context.Context, tenantID string) (map[string]*Instance, error) {
	list, err := r.ListInstalled(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	m := make(map[string]*Instance, len(list))
	for _, inst := range list {
		m[inst.Name] = inst
	}
	return m, nil
}

// IsInstalled checks if a module is installed for a tenant.
func (r *Registry) IsInstalled(ctx context.Context, tenantID, name string) (bool, error) {
	return r.store.SIsMember(ctx, store.KeyModulesInstalled(tenantID), name)
}
