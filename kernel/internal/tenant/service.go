// Package tenant provides multi-tenant management for the ORA kernel.
// Each tenant gets isolated data, modules, configs, and RBAC roles.
package tenant

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"ora-erp/kernel/internal/store"
)

var (
	ErrTenantNotFound   = errors.New("tenant not found")
	ErrTenantExists     = errors.New("tenant already exists")
	ErrDomainTaken      = errors.New("domain already assigned to a tenant")
	ErrTenantDisabled   = errors.New("tenant is disabled")
)

// Tenant represents an isolated organizational boundary.
type Tenant struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Domain    string   `json:"domain"`    // optional custom domain
	Plan      string   `json:"plan"`      // free, pro, enterprise
	Status    string   `json:"status"`    // active, disabled, suspended
	Modules   []string `json:"modules"`   // installed module names
	CreatedAt int64    `json:"created_at"`
	UpdatedAt int64    `json:"updated_at"`
}

// CreateRequest is the payload for creating a tenant.
type CreateRequest struct {
	Name   string `json:"name"`
	Domain string `json:"domain"`
	Plan   string `json:"plan"`
}

// Service manages tenant lifecycle.
type Service struct {
	redis *store.RedisStore
}

// NewService creates a tenant Service.
func NewService(r *store.RedisStore) *Service {
	return &Service{redis: r}
}

// Create provisions a new tenant with all required Redis structures.
func (s *Service) Create(ctx context.Context, req CreateRequest) (*Tenant, error) {
	// Validate
	if req.Name == "" {
		return nil, errors.New("tenant name required")
	}
	if req.Plan == "" {
		req.Plan = "free"
	}

	// Check domain uniqueness
	if req.Domain != "" {
		exists, err := s.redis.Exists(ctx, store.KeyTenantDomain(req.Domain))
		if err != nil {
			return nil, fmt.Errorf("check domain: %w", err)
		}
		if exists {
			return nil, ErrDomainTaken
		}
	}

	now := time.Now().Unix()
	t := &Tenant{
		ID:        uuid.New().String(),
		Name:      req.Name,
		Domain:    req.Domain,
		Plan:      req.Plan,
		Status:    "active",
		Modules:   []string{},
		CreatedAt: now,
		UpdatedAt: now,
	}

	// Store tenant hash
	data, err := json.Marshal(t)
	if err != nil {
		return nil, err
	}
	if err := s.redis.Set(ctx, store.KeyTenant(t.ID), string(data), 0); err != nil {
		return nil, fmt.Errorf("save tenant: %w", err)
	}

	// Add to tenant index
	if err := s.redis.SAdd(ctx, store.KeyTenantIndex(), t.ID); err != nil {
		return nil, fmt.Errorf("index tenant: %w", err)
	}

	// Map domain → tenant
	if req.Domain != "" {
		if err := s.redis.Set(ctx, store.KeyTenantDomain(req.Domain), t.ID, 0); err != nil {
			return nil, fmt.Errorf("set domain: %w", err)
		}
	}

	return t, nil
}

// Get retrieves a tenant by ID.
func (s *Service) Get(ctx context.Context, id string) (*Tenant, error) {
	data, err := s.redis.Get(ctx, store.KeyTenant(id))
	if errors.Is(err, redis.Nil) {
		return nil, ErrTenantNotFound
	}
	if err != nil {
		return nil, err
	}
	var t Tenant
	if err := json.Unmarshal([]byte(data), &t); err != nil {
		return nil, err
	}
	return &t, nil
}

// GetByDomain resolves a tenant from a custom domain.
func (s *Service) GetByDomain(ctx context.Context, domain string) (*Tenant, error) {
	id, err := s.redis.Get(ctx, store.KeyTenantDomain(domain))
	if errors.Is(err, redis.Nil) {
		return nil, ErrTenantNotFound
	}
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, id)
}

// List returns all tenant IDs.
func (s *Service) List(ctx context.Context) ([]string, error) {
	return s.redis.SMembers(ctx, store.KeyTenantIndex())
}

// Update modifies a tenant's mutable fields.
func (s *Service) Update(ctx context.Context, id string, name, plan, status string) (*Tenant, error) {
	t, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if name != "" {
		t.Name = name
	}
	if plan != "" {
		t.Plan = plan
	}
	if status != "" {
		t.Status = status
	}
	t.UpdatedAt = time.Now().Unix()

	data, err := json.Marshal(t)
	if err != nil {
		return nil, err
	}
	if err := s.redis.Set(ctx, store.KeyTenant(id), string(data), 0); err != nil {
		return nil, err
	}
	return t, nil
}

// Disable marks a tenant as disabled.
func (s *Service) Disable(ctx context.Context, id string) error {
	_, err := s.Update(ctx, id, "", "", "disabled")
	return err
}

// Delete removes a tenant and all associated data.
func (s *Service) Delete(ctx context.Context, id string) error {
	t, err := s.Get(ctx, id)
	if err != nil {
		return err
	}

	// Remove domain mapping
	if t.Domain != "" {
		_ = s.redis.Del(ctx, store.KeyTenantDomain(t.Domain))
	}

	// Remove from index
	_ = s.redis.SRem(ctx, store.KeyTenantIndex(), id)

	// Remove tenant data
	return s.redis.Del(ctx, store.KeyTenant(id))
}
