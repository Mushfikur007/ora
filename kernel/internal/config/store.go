package config

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/redis/go-redis/v9"

	"ora-erp/kernel/internal/auth"
	"ora-erp/kernel/internal/store"
)

// Store provides hierarchical configuration storage backed by Redis.
// Resolution order: module → tenant → global (most-specific wins).
type Store struct {
	redis *store.RedisStore
}

// NewStore creates a config Store.
func NewStore(r *store.RedisStore) *Store {
	return &Store{redis: r}
}

// ──────────────────────── Global config ──────────────────────────────

// SetGlobal sets a global config value.
func (s *Store) SetGlobal(ctx context.Context, key, value string) error {
	return s.redis.HSet(ctx, store.KeyConfigGlobal(), map[string]interface{}{key: value})
}

// GetGlobal returns a single global config value.
func (s *Store) GetGlobal(ctx context.Context, key string) (string, error) {
	v, err := s.redis.HGet(ctx, store.KeyConfigGlobal(), key)
	if errors.Is(err, redis.Nil) {
		return "", nil
	}
	return v, err
}

// GetAllGlobal returns the entire global config map.
func (s *Store) GetAllGlobal(ctx context.Context) (map[string]string, error) {
	return s.redis.HGetAll(ctx, store.KeyConfigGlobal())
}

// DeleteGlobal removes a global config value.
func (s *Store) DeleteGlobal(ctx context.Context, key string) error {
	return s.redis.HDel(ctx, store.KeyConfigGlobal(), key)
}

// ──────────────────────── Tenant config ──────────────────────────────

// SetTenant sets a tenant-scoped config value.
func (s *Store) SetTenant(ctx context.Context, tenantID, key, value string) error {
	return s.redis.HSet(ctx, store.KeyConfigTenant(tenantID), map[string]interface{}{key: value})
}

// GetTenant returns a single tenant config value.
func (s *Store) GetTenant(ctx context.Context, tenantID, key string) (string, error) {
	v, err := s.redis.HGet(ctx, store.KeyConfigTenant(tenantID), key)
	if errors.Is(err, redis.Nil) {
		return "", nil
	}
	return v, err
}

// GetAllTenant returns the entire tenant config map.
func (s *Store) GetAllTenant(ctx context.Context, tenantID string) (map[string]string, error) {
	return s.redis.HGetAll(ctx, store.KeyConfigTenant(tenantID))
}

// ──────────────────────── Module config ──────────────────────────────

// SetModule sets a module-scoped config value for a tenant.
func (s *Store) SetModule(ctx context.Context, tenantID, module, key, value string) error {
	return s.redis.HSet(ctx, store.KeyConfigModule(tenantID, module), map[string]interface{}{key: value})
}

// GetModule returns a single module config value.
func (s *Store) GetModule(ctx context.Context, tenantID, module, key string) (string, error) {
	v, err := s.redis.HGet(ctx, store.KeyConfigModule(tenantID, module), key)
	if errors.Is(err, redis.Nil) {
		return "", nil
	}
	return v, err
}

// GetAllModule returns the entire module config map.
func (s *Store) GetAllModule(ctx context.Context, tenantID, module string) (map[string]string, error) {
	return s.redis.HGetAll(ctx, store.KeyConfigModule(tenantID, module))
}

// ──────────────────────── Resolved config ────────────────────────────

// Resolve returns the effective value for a key, resolving module → tenant → global.
func (s *Store) Resolve(ctx context.Context, tenantID, module, key string) (string, error) {
	// 1. Module-level
	if module != "" {
		v, err := s.GetModule(ctx, tenantID, module, key)
		if err != nil {
			return "", err
		}
		if v != "" {
			return v, nil
		}
	}

	// 2. Tenant-level
	if tenantID != "" {
		v, err := s.GetTenant(ctx, tenantID, key)
		if err != nil {
			return "", err
		}
		if v != "" {
			return v, nil
		}
	}

	// 3. Global
	return s.GetGlobal(ctx, key)
}

// ResolveAll returns a merged config map with module → tenant → global precedence.
func (s *Store) ResolveAll(ctx context.Context, tenantID, module string) (map[string]string, error) {
	merged := make(map[string]string)

	global, err := s.GetAllGlobal(ctx)
	if err != nil {
		return nil, fmt.Errorf("global config: %w", err)
	}
	for k, v := range global {
		merged[k] = v
	}

	if tenantID != "" {
		tenant, err := s.GetAllTenant(ctx, tenantID)
		if err != nil {
			return nil, fmt.Errorf("tenant config: %w", err)
		}
		for k, v := range tenant {
			merged[k] = v
		}
	}

	if module != "" {
		mod, err := s.GetAllModule(ctx, tenantID, module)
		if err != nil {
			return nil, fmt.Errorf("module config: %w", err)
		}
		for k, v := range mod {
			merged[k] = v
		}
	}

	return merged, nil
}

// ──────────────────────── HTTP handler ────────────────────────────

// Handler provides HTTP endpoints for config management.
type Handler struct {
	store *Store
}

// NewHandler creates a config Handler.
func NewHandler(s *Store) *Handler {
	return &Handler{store: s}
}

// RegisterRoutes registers config management HTTP routes.
func (h *Handler) RegisterRoutes(mux *http.ServeMux, authMw, adminMw func(http.Handler) http.Handler) {
	mux.Handle("GET /api/v1/config/global", adminMw(authMw(http.HandlerFunc(h.getGlobalConfig))))
	mux.Handle("PUT /api/v1/config/global", adminMw(authMw(http.HandlerFunc(h.setGlobalConfig))))
	mux.Handle("GET /api/v1/config/tenant", authMw(http.HandlerFunc(h.getTenantConfig)))
	mux.Handle("PUT /api/v1/config/tenant", authMw(http.HandlerFunc(h.setTenantConfig)))
	mux.Handle("GET /api/v1/config/resolve", authMw(http.HandlerFunc(h.resolveConfig)))
}

func (h *Handler) getGlobalConfig(w http.ResponseWriter, r *http.Request) {
	cfg, err := h.store.GetAllGlobal(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, cfg)
}

func (h *Handler) setGlobalConfig(w http.ResponseWriter, r *http.Request) {
	var body map[string]string
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	for k, v := range body {
		if err := h.store.SetGlobal(r.Context(), k, v); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) getTenantConfig(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromContext(r.Context())
	if claims == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	cfg, err := h.store.GetAllTenant(r.Context(), claims.TenantID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, cfg)
}

func (h *Handler) setTenantConfig(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromContext(r.Context())
	if claims == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var body map[string]string
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	for k, v := range body {
		if err := h.store.SetTenant(r.Context(), claims.TenantID, k, v); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) resolveConfig(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromContext(r.Context())
	if claims == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	module := r.URL.Query().Get("module")
	cfg, err := h.store.ResolveAll(r.Context(), claims.TenantID, module)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, cfg)
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
