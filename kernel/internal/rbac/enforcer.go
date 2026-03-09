package rbac

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"ora-erp/kernel/internal/store"
)

var (
	ErrRoleNotFound   = errors.New("role not found")
	ErrRoleExists     = errors.New("role already exists")
	ErrSystemRole     = errors.New("cannot modify system role")
	ErrAccessDenied   = errors.New("access denied")
)

// Enforcer evaluates RBAC permissions against Redis-stored policies.
type Enforcer struct {
	store  *store.RedisStore
	logger *slog.Logger
}

// NewEnforcer creates an RBAC enforcer.
func NewEnforcer(s *store.RedisStore, logger *slog.Logger) *Enforcer {
	return &Enforcer{store: s, logger: logger}
}

// Can checks whether a user has the specified action on a resource.
//
// Algorithm:
//  1. Load all role IDs for user+tenant
//  2. For each role, check if the permission set contains:
//     - exact match "resource:action"
//     - resource wildcard "resource:*"
//     - global wildcard "*:*"
//  3. Returns true on first match (short-circuit).
func (e *Enforcer) Can(ctx context.Context, tenantID, userID, resource string, action Action) (bool, error) {
	roleIDs, err := e.store.SMembers(ctx, store.KeyUserRoles(tenantID, userID))
	if err != nil {
		return false, fmt.Errorf("get user roles: %w", err)
	}

	target := PermissionString(resource, action)
	wildResource := PermissionString(resource, ActionAll)
	wildAll := PermissionString("*", ActionAll)

	pipe := e.store.Pipeline()
	checks := make(map[string][3]*redis.BoolCmd, len(roleIDs))
	for _, roleID := range roleIDs {
		key := store.KeyRolePerms(tenantID, roleID)
		checks[roleID] = [3]*redis.BoolCmd{
			pipe.SIsMember(ctx, key, target),
			pipe.SIsMember(ctx, key, wildResource),
			pipe.SIsMember(ctx, key, wildAll),
		}
	}
	pipe.Exec(ctx)

	for _, cmds := range checks {
		for _, cmd := range cmds {
			if ok, _ := cmd.Result(); ok {
				return true, nil
			}
		}
	}

	return false, nil
}

// ──────────────────────── Role CRUD ──────────────────────────────────

// CreateRole creates a new role for a tenant.
func (e *Enforcer) CreateRole(ctx context.Context, tenantID string, req CreateRoleRequest) (*Role, error) {
	role := &Role{
		ID:          uuid.New().String(),
		TenantID:    tenantID,
		Name:        req.Name,
		Description: req.Description,
		Permissions: req.Permissions,
		IsSystem:    false,
		CreatedAt:   time.Now().Unix(),
		UpdatedAt:   time.Now().Unix(),
	}

	return role, e.saveRole(ctx, role)
}

// GetRole retrieves a role by ID.
func (e *Enforcer) GetRole(ctx context.Context, tenantID, roleID string) (*Role, error) {
	data, err := e.store.Get(ctx, store.KeyRole(tenantID, roleID))
	if err != nil {
		return nil, ErrRoleNotFound
	}
	var role Role
	if err := json.Unmarshal([]byte(data), &role); err != nil {
		return nil, fmt.Errorf("unmarshal role: %w", err)
	}
	return &role, nil
}

// ListRoles returns all roles for a tenant.
func (e *Enforcer) ListRoles(ctx context.Context, tenantID string) ([]*Role, error) {
	ids, err := e.store.SMembers(ctx, store.KeyTenantRoles(tenantID))
	if err != nil {
		return nil, fmt.Errorf("list roles: %w", err)
	}

	roles := make([]*Role, 0, len(ids))
	for _, id := range ids {
		role, err := e.GetRole(ctx, tenantID, id)
		if err == nil {
			roles = append(roles, role)
		}
	}
	return roles, nil
}

// UpdateRole modifies a non-system role.
func (e *Enforcer) UpdateRole(ctx context.Context, tenantID, roleID string, req UpdateRoleRequest) (*Role, error) {
	role, err := e.GetRole(ctx, tenantID, roleID)
	if err != nil {
		return nil, err
	}
	if role.IsSystem {
		return nil, ErrSystemRole
	}

	if req.Name != "" {
		role.Name = req.Name
	}
	if req.Description != "" {
		role.Description = req.Description
	}
	if req.Permissions != nil {
		role.Permissions = req.Permissions
	}
	role.UpdatedAt = time.Now().Unix()

	return role, e.saveRole(ctx, role)
}

// DeleteRole removes a non-system role.
func (e *Enforcer) DeleteRole(ctx context.Context, tenantID, roleID string) error {
	role, err := e.GetRole(ctx, tenantID, roleID)
	if err != nil {
		return err
	}
	if role.IsSystem {
		return ErrSystemRole
	}

	pipe := e.store.Pipeline()
	pipe.Del(ctx, store.KeyRole(tenantID, roleID))
	pipe.Del(ctx, store.KeyRolePerms(tenantID, roleID))
	pipe.SRem(ctx, store.KeyTenantRoles(tenantID), roleID)
	_, err = pipe.Exec(ctx)
	return err
}

// AssignRole assigns a role to a user.
func (e *Enforcer) AssignRole(ctx context.Context, tenantID, userID, roleID string) error {
	exists, err := e.store.Exists(ctx, store.KeyRole(tenantID, roleID))
	if err != nil || !exists {
		return ErrRoleNotFound
	}
	return e.store.SAdd(ctx, store.KeyUserRoles(tenantID, userID), roleID)
}

// RevokeRole removes a role from a user.
func (e *Enforcer) RevokeRole(ctx context.Context, tenantID, userID, roleID string) error {
	return e.store.SRem(ctx, store.KeyUserRoles(tenantID, userID), roleID)
}

// GetUserRoles returns role IDs assigned to a user.
func (e *Enforcer) GetUserRoles(ctx context.Context, tenantID, userID string) ([]string, error) {
	return e.store.SMembers(ctx, store.KeyUserRoles(tenantID, userID))
}

// EnsureDefaultRoles creates system roles for a new tenant.
func (e *Enforcer) EnsureDefaultRoles(ctx context.Context, tenantID string) error {
	for _, role := range DefaultRoles(tenantID) {
		r := role // capture
		if err := e.saveRole(ctx, &r); err != nil {
			return fmt.Errorf("create default role %s: %w", role.Name, err)
		}
	}
	return nil
}

// RegisterModulePermissions adds a module's declared permissions into the system.
// This is called by the module installer during install. The permissions become
// available for assignment to roles.
func (e *Enforcer) RegisterModulePermissions(ctx context.Context, moduleName string, perms []Permission) error {
	for _, perm := range perms {
		resource := moduleName + ":" + perm.Resource
		for _, action := range perm.Actions {
			ps := PermissionString(resource, action)
			e.logger.Info("registered permission", "perm", ps)
			_ = ps // Permissions are stored per-role, not globally. This logs registration.
		}
	}
	return nil
}

// ──────────────────────── internal ───────────────────────────────────

func (e *Enforcer) saveRole(ctx context.Context, role *Role) error {
	data, err := json.Marshal(role)
	if err != nil {
		return fmt.Errorf("marshal role: %w", err)
	}

	pipe := e.store.Pipeline()
	pipe.Set(ctx, store.KeyRole(role.TenantID, role.ID), string(data), 0)
	pipe.SAdd(ctx, store.KeyTenantRoles(role.TenantID), role.ID)

	// Rebuild the permission set for this role.
	permKey := store.KeyRolePerms(role.TenantID, role.ID)
	pipe.Del(ctx, permKey)
	for _, perm := range role.Permissions {
		for _, action := range perm.Actions {
			ps := PermissionString(perm.Resource, action)
			pipe.SAdd(ctx, permKey, ps)
		}
	}

	_, err = pipe.Exec(ctx)
	return err
}

// parsePermission breaks "resource:action" into parts.
func parsePermission(p string) (resource string, action string) {
	parts := strings.SplitN(p, ":", 2)
	if len(parts) == 2 {
		return parts[0], parts[1]
	}
	return p, ""
}
