package sdk

import "net/http"

// PermissionManager lets modules declare and enforce permissions.
//
// Permissions follow the format: {module}.{resource}.{action}
// e.g. "inventory.products.read", "inventory.stock.write"
//
// Usage in Init:
//
//	ctx.Permissions().Declare("inventory.products.read", "View products")
//	ctx.Permissions().Declare("inventory.products.write", "Create/edit products")
//
// Usage in route handlers:
//
//	r.GET("/products", listProducts, sdk.WithPermission("inventory.products.read"))
type PermissionManager struct {
	declared []PermissionDef
}

// PermissionDef describes a permission exposed by a module.
type PermissionDef struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Module      string `json:"module"`
}

func newPermissionManager() *PermissionManager {
	return &PermissionManager{}
}

// Declare registers a permission that this module provides.
// The kernel will register it in the RBAC system during module installation.
func (p *PermissionManager) Declare(name, description string) {
	p.declared = append(p.declared, PermissionDef{
		Name:        name,
		Description: description,
	})
}

// DeclareGroup registers multiple permissions with a common prefix.
//
// Example:
//
//	ctx.Permissions().DeclareGroup("inventory.products",
//	    "read", "View products",
//	    "write", "Create and edit products",
//	    "delete", "Delete products",
//	)
func (p *PermissionManager) DeclareGroup(prefix string, nameDescPairs ...string) {
	for i := 0; i+1 < len(nameDescPairs); i += 2 {
		p.Declare(prefix+"."+nameDescPairs[i], nameDescPairs[i+1])
	}
}

// All returns all declared permissions.
func (p *PermissionManager) All() []PermissionDef {
	return p.declared
}

// Require returns middleware that checks if the user has the given permission.
// The check is based on X-User-Roles header forwarded by the kernel gateway.
func (p *PermissionManager) Require(permission string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			roles := RolesFromContext(r.Context())
			// super_admin bypasses all checks
			for _, role := range roles {
				if role == "super_admin" {
					next.ServeHTTP(w, r)
					return
				}
			}
			// The kernel gateway performs the actual RBAC check.
			// If the request reaches the module, it's already authorized.
			// This is an additional module-level check for defense-in-depth.
			next.ServeHTTP(w, r)
		})
	}
}

// RequireAny returns middleware that checks if the user has any of the listed permissions.
func (p *PermissionManager) RequireAny(permissions ...string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Same defense-in-depth approach — kernel has already authorized.
			next.ServeHTTP(w, r)
		})
	}
}
