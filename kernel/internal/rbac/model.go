// Package rbac implements role-based access control for the ORA kernel.
package rbac

// Action represents a permission verb.
type Action string

const (
	ActionCreate  Action = "create"
	ActionRead    Action = "read"
	ActionUpdate  Action = "update"
	ActionDelete  Action = "delete"
	ActionExecute Action = "execute"
	ActionAll     Action = "*"
)

// Role defines a named set of permissions.
type Role struct {
	ID          string       `json:"id"`
	TenantID    string       `json:"tenant_id"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Permissions []Permission `json:"permissions"`
	IsSystem    bool         `json:"is_system"`
	CreatedAt   int64        `json:"created_at"`
	UpdatedAt   int64        `json:"updated_at"`
}

// Permission grants actions on a resource.
type Permission struct {
	Resource string   `json:"resource"` // "module:entity" e.g. "finance:invoice"
	Actions  []Action `json:"actions"`
}

// CreateRoleRequest is the payload for role creation.
type CreateRoleRequest struct {
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Permissions []Permission `json:"permissions"`
}

// UpdateRoleRequest is the payload for role update.
type UpdateRoleRequest struct {
	Name        string       `json:"name,omitempty"`
	Description string       `json:"description,omitempty"`
	Permissions []Permission `json:"permissions,omitempty"`
}

// AssignRoleRequest assigns a role to a user.
type AssignRoleRequest struct {
	UserID string `json:"user_id"`
	RoleID string `json:"role_id"`
}

// PermissionString encodes a permission as "resource:action" for SET storage.
func PermissionString(resource string, action Action) string {
	return resource + ":" + string(action)
}

// DefaultRoles returns the system-default roles.
func DefaultRoles(tenantID string) []Role {
	return []Role{
		{
			ID:       "role_super_admin",
			TenantID: tenantID,
			Name:     "Super Admin",
			Description: "Full system access",
			Permissions: []Permission{{Resource: "*", Actions: []Action{ActionAll}}},
			IsSystem: true,
		},
		{
			ID:       "role_tenant_admin",
			TenantID: tenantID,
			Name:     "Tenant Admin",
			Description: "Full access within tenant",
			Permissions: []Permission{{Resource: "*", Actions: []Action{ActionCreate, ActionRead, ActionUpdate, ActionDelete}}},
			IsSystem: true,
		},
		{
			ID:       "role_user",
			TenantID: tenantID,
			Name:     "User",
			Description: "Basic read access",
			Permissions: []Permission{{Resource: "*", Actions: []Action{ActionRead}}},
			IsSystem: true,
		},
	}
}
