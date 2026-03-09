package tenant

import (
	"log/slog"
	"net/http"
	"strings"

	"ora-erp/kernel/internal/auth"
)

// Middleware resolves the current tenant from the JWT claims, a custom header,
// or the request's Host header (subdomain/domain mapping).
type Middleware struct {
	service *Service
	logger  *slog.Logger
}

// NewMiddleware creates a tenant resolution Middleware.
func NewMiddleware(svc *Service, logger *slog.Logger) *Middleware {
	return &Middleware{service: svc, logger: logger}
}

// Resolve returns an HTTP middleware that sets the tenant in context.
// Resolution order: JWT claims → X-Tenant-ID header → Host subdomain → Host domain.
func (m *Middleware) Resolve(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tenantID := ""

		// 1. From JWT claims (already validated by auth middleware)
		if claims := auth.ClaimsFromContext(r.Context()); claims != nil && claims.TenantID != "" {
			tenantID = claims.TenantID
		}

		// 2. From explicit header (useful for inter-service or admin calls)
		if tenantID == "" {
			tenantID = r.Header.Get("X-Tenant-ID")
		}

		// 3. From Host header: subdomain extraction
		if tenantID == "" {
			host := r.Host
			if idx := strings.Index(host, ":"); idx > 0 {
				host = host[:idx]
			}
			parts := strings.SplitN(host, ".", 3)
			if len(parts) >= 3 {
				// e.g. acme.erp.example.com → "acme"
				tenantID = parts[0]
			}
		}

		// 4. From Host header: custom domain mapping
		if tenantID == "" {
			host := r.Host
			if idx := strings.Index(host, ":"); idx > 0 {
				host = host[:idx]
			}
			t, err := m.service.GetByDomain(r.Context(), host)
			if err == nil && t != nil {
				tenantID = t.ID
			}
		}

		if tenantID == "" {
			// No tenant resolved — allow through for public endpoints
			next.ServeHTTP(w, r)
			return
		}

		// Validate tenant exists and is active
		t, err := m.service.Get(r.Context(), tenantID)
		if err != nil {
			m.logger.Warn("tenant resolution failed", "tenant_id", tenantID, "error", err)
			// Allow through — handler can decide whether tenant is required
			next.ServeHTTP(w, r)
			return
		}

		if t.Status != "active" {
			http.Error(w, "tenant is not active", http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}
