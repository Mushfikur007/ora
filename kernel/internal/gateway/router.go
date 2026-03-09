// Package gateway implements the API gateway with dynamic routing, reverse proxy,
// and middleware chain.
package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"sync"

	"ora-erp/kernel/internal/module"
	"ora-erp/kernel/internal/store"
)

// Route is a registered gateway route pointing to a module backend.
type Route struct {
	Method     string `json:"method"`
	Pattern    string `json:"pattern"`     // "/api/v1/finance/invoices/:id"
	Module     string `json:"module"`
	Backend    string `json:"backend"`     // "http://mod-finance:8080"
	BackendPath string `json:"backend_path"` // "/invoices/:id" (path on the module)
	Permission string `json:"permission"`
	Version    string `json:"version"`
}

// Router manages dynamic route registration backed by Redis and an in-memory radix tree.
type Router struct {
	mu       sync.RWMutex
	routes   map[string][]Route // key: "METHOD /pattern"
	store    *store.RedisStore
	logger   *slog.Logger
}

// NewRouter creates a dynamic Router.
func NewRouter(s *store.RedisStore, logger *slog.Logger) *Router {
	return &Router{
		routes: make(map[string][]Route),
		store:  s,
		logger: logger,
	}
}

// RegisterModuleRoutes registers all routes declared by a module for a tenant.
// This satisfies the module.RouteRegistrar interface.
func (r *Router) RegisterModuleRoutes(ctx context.Context, tenantID string, moduleName string, endpoint string, routes []module.RouteDef) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, rd := range routes {
		version := rd.Version
		if version == "" {
			version = "v1"
		}

		// Build the gateway pattern: /api/{version}/{module}/{path}
		path := strings.TrimPrefix(rd.Path, "/")
		pattern := fmt.Sprintf("/api/%s/%s/%s", version, moduleName, path)

		route := Route{
			Method:      rd.Method,
			Pattern:     pattern,
			Module:      moduleName,
			Backend:     endpoint,
			BackendPath: rd.Path,
			Permission:  rd.Permission,
			Version:     version,
		}

		routeKey := rd.Method + " " + pattern
		r.routes[routeKey] = append(r.routes[routeKey], route)

		r.logger.Info("registered route",
			"method", rd.Method,
			"pattern", pattern,
			"module", moduleName,
			"backend", endpoint,
		)
	}

	// Persist to Redis for recovery.
	return r.persistRoutes(ctx, tenantID, moduleName)
}

// DeregisterModuleRoutes removes all routes for a module/tenant.
func (r *Router) DeregisterModuleRoutes(ctx context.Context, tenantID string, moduleName string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for key, routes := range r.routes {
		filtered := make([]Route, 0)
		for _, route := range routes {
			if route.Module != moduleName {
				filtered = append(filtered, route)
			}
		}
		if len(filtered) == 0 {
			delete(r.routes, key)
		} else {
			r.routes[key] = filtered
		}
	}

	r.logger.Info("deregistered routes", "module", moduleName, "tenant", tenantID)
	return r.store.HDel(ctx, store.KeyGatewayRoutes(tenantID), moduleName)
}

// Resolve finds the matching Route for a request method + path.
func (r *Router) Resolve(method, path string) (*Route, map[string]string) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Try exact match first.
	exactKey := method + " " + path
	if routes, ok := r.routes[exactKey]; ok && len(routes) > 0 {
		return &routes[0], nil
	}

	// Try parameterized match.
	for key, routes := range r.routes {
		parts := strings.SplitN(key, " ", 2)
		if len(parts) != 2 || parts[0] != method {
			continue
		}
		params, ok := matchPath(parts[1], path)
		if ok {
			return &routes[0], params
		}
	}

	return nil, nil
}

// ListRoutes returns all registered routes.
func (r *Router) ListRoutes() []Route {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var all []Route
	for _, routes := range r.routes {
		all = append(all, routes...)
	}
	return all
}

// ──────────────────────── internal ───────────────────────────────────

// matchPath matches a pattern like "/api/v1/finance/invoices/:id" against a path.
// Returns extracted parameters and whether it matched.
func matchPath(pattern, path string) (map[string]string, bool) {
	patternParts := strings.Split(strings.Trim(pattern, "/"), "/")
	pathParts := strings.Split(strings.Trim(path, "/"), "/")

	if len(patternParts) != len(pathParts) {
		return nil, false
	}

	params := make(map[string]string)
	for i, pp := range patternParts {
		if strings.HasPrefix(pp, ":") {
			params[pp[1:]] = pathParts[i]
		} else if pp != pathParts[i] {
			return nil, false
		}
	}
	return params, true
}

func (r *Router) persistRoutes(ctx context.Context, tenantID, moduleName string) error {
	// Collect all routes for this module.
	var modRoutes []Route
	for _, routes := range r.routes {
		for _, route := range routes {
			if route.Module == moduleName {
				modRoutes = append(modRoutes, route)
			}
		}
	}

	data, err := json.Marshal(modRoutes)
	if err != nil {
		return fmt.Errorf("marshal routes: %w", err)
	}

	return r.store.HSet(ctx, store.KeyGatewayRoutes(tenantID), map[string]interface{}{
		moduleName: string(data),
	})
}

// LoadRoutes loads persisted routes from Redis (called on startup).
func (r *Router) LoadRoutes(ctx context.Context, tenantID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	data, err := r.store.HGetAll(ctx, store.KeyGatewayRoutes(tenantID))
	if err != nil {
		return fmt.Errorf("load routes: %w", err)
	}

	for _, routesJSON := range data {
		var routes []Route
		if err := json.Unmarshal([]byte(routesJSON), &routes); err != nil {
			continue
		}
		for _, route := range routes {
			key := route.Method + " " + route.Pattern
			r.routes[key] = append(r.routes[key], route)
		}
	}

	r.logger.Info("loaded persisted routes", "tenant", tenantID, "count", len(r.routes))
	return nil
}
