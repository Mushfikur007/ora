package sdk

import (
	"context"
	"net/http"
)

// tenantKey is an unexported context key for tenant isolation.
type tenantKey struct{}
type userIDKey struct{}
type rolesKey struct{}
type requestIDKey struct{}

// TenantFromContext returns the tenant ID from request context.
// The kernel gateway injects X-Tenant-ID into proxied requests.
func TenantFromContext(ctx context.Context) string {
	if v, ok := ctx.Value(tenantKey{}).(string); ok {
		return v
	}
	return ""
}

// UserIDFromContext returns the authenticated user ID from request context.
func UserIDFromContext(ctx context.Context) string {
	if v, ok := ctx.Value(userIDKey{}).(string); ok {
		return v
	}
	return ""
}

// RolesFromContext returns the user's roles from request context.
func RolesFromContext(ctx context.Context) []string {
	if v, ok := ctx.Value(rolesKey{}).([]string); ok {
		return v
	}
	return nil
}

// RequestIDFromContext returns the trace/request ID from context.
func RequestIDFromContext(ctx context.Context) string {
	if v, ok := ctx.Value(requestIDKey{}).(string); ok {
		return v
	}
	return ""
}

// WithTenant injects a tenant ID into context (used in testing and middleware).
func WithTenant(ctx context.Context, tenantID string) context.Context {
	return context.WithValue(ctx, tenantKey{}, tenantID)
}

// WithUser injects a user ID into context.
func WithUser(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, userIDKey{}, userID)
}

// WithRoles injects roles into context.
func WithRoles(ctx context.Context, roles []string) context.Context {
	return context.WithValue(ctx, rolesKey{}, roles)
}

// WithRequestID injects a request ID into context.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey{}, id)
}

// InjectContextMiddleware is the SDK's internal middleware that extracts
// kernel-forwarded headers into the request context.
// The kernel gateway sets: X-Tenant-ID, X-User-ID, X-User-Roles, X-Request-ID
func InjectContextMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		if tid := r.Header.Get("X-Tenant-ID"); tid != "" {
			ctx = WithTenant(ctx, tid)
		}
		if uid := r.Header.Get("X-User-ID"); uid != "" {
			ctx = WithUser(ctx, uid)
		}
		if roles := r.Header.Get("X-User-Roles"); roles != "" {
			ctx = WithRoles(ctx, splitRoles(roles))
		}
		if rid := r.Header.Get("X-Request-ID"); rid != "" {
			ctx = WithRequestID(ctx, rid)
		}

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func splitRoles(s string) []string {
	var roles []string
	start := 0
	for i := 0; i <= len(s); i++ {
		if i == len(s) || s[i] == ',' {
			role := s[start:i]
			if role != "" {
				roles = append(roles, role)
			}
			start = i + 1
		}
	}
	return roles
}
