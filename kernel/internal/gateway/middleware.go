package gateway

import (
	"log/slog"
	"net/http"
	"strings"
	"time"

	"ora-erp/kernel/internal/auth"
	"ora-erp/kernel/internal/rbac"
)

// MiddlewareChain composes the full gateway middleware pipeline.
//
// Pipeline order:
//
//	Request → Recovery → CORS → Logging → Metrics → Auth → Tenant → RBAC → RateLimit → Proxy → Module
type MiddlewareChain struct {
	jwt         *auth.JWTManager
	enforcer    *rbac.Enforcer
	rateLimiter *RateLimiter
	proxy       *Proxy
	logger      *slog.Logger

	// Config
	rateLimit      int           // requests per window
	rateLimitWindow time.Duration
}

// NewMiddlewareChain creates the gateway middleware chain.
func NewMiddlewareChain(
	jwt *auth.JWTManager,
	enforcer *rbac.Enforcer,
	rateLimiter *RateLimiter,
	proxy *Proxy,
	logger *slog.Logger,
) *MiddlewareChain {
	return &MiddlewareChain{
		jwt:             jwt,
		enforcer:        enforcer,
		rateLimiter:     rateLimiter,
		proxy:           proxy,
		logger:          logger,
		rateLimit:       100,
		rateLimitWindow: time.Minute,
	}
}

// Handler returns the composed HTTP handler for proxied module routes.
func (mc *MiddlewareChain) Handler() http.Handler {
	// Build inside-out: proxy is innermost.
	var handler http.Handler = mc.proxy

	// RBAC check (for module routes that declare permissions).
	handler = mc.rbacMiddleware(handler)

	// Rate limiting.
	handler = mc.rateLimitMiddleware(handler)

	// Auth (required for module routes).
	handler = auth.Middleware(mc.jwt)(handler)

	// CORS.
	handler = mc.corsMiddleware(handler)

	// Logging.
	handler = mc.loggingMiddleware(handler)

	// Recovery.
	handler = mc.recoveryMiddleware(handler)

	return handler
}

// ──────────────────────── individual middleware ──────────────────────

func (mc *MiddlewareChain) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: 200}

		next.ServeHTTP(sw, r)

		mc.logger.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", sw.status,
			"duration_ms", time.Since(start).Milliseconds(),
			"remote", r.RemoteAddr,
		)
	})
}

func (mc *MiddlewareChain) corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, PATCH, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Tenant-ID")
		w.Header().Set("Access-Control-Max-Age", "86400")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (mc *MiddlewareChain) rbacMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		perm := mc.proxy.GetRoutePermission(r.Method, r.URL.Path)
		if perm == "" {
			// No permission declared — allow.
			next.ServeHTTP(w, r)
			return
		}

		claims := auth.ClaimsFromContext(r.Context())
		if claims == nil {
			http.Error(w, `{"error":"authentication required"}`, http.StatusUnauthorized)
			return
		}

		// Parse "module:resource:action" → resource="module:resource", action=last part.
		parts := strings.Split(perm, ":")
		if len(parts) < 2 {
			next.ServeHTTP(w, r)
			return
		}

		action := rbac.Action(parts[len(parts)-1])
		resource := strings.Join(parts[:len(parts)-1], ":")

		allowed, err := mc.enforcer.Can(r.Context(), claims.TenantID, claims.UserID, resource, action)
		if err != nil {
			mc.logger.Error("rbac check failed", "error", err)
			http.Error(w, `{"error":"permission check failed"}`, http.StatusInternalServerError)
			return
		}
		if !allowed {
			http.Error(w, `{"error":"access denied"}`, http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (mc *MiddlewareChain) rateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims := auth.ClaimsFromContext(r.Context())
		if claims == nil {
			next.ServeHTTP(w, r)
			return
		}

		allowed, err := mc.rateLimiter.Allow(r.Context(), claims.TenantID, r.URL.Path, mc.rateLimit, mc.rateLimitWindow)
		if err != nil {
			// Fail open on rate limiter errors.
			mc.logger.Warn("rate limiter error, failing open", "error", err)
			next.ServeHTTP(w, r)
			return
		}
		if !allowed {
			w.Header().Set("Retry-After", "60")
			http.Error(w, `{"error":"rate limit exceeded"}`, http.StatusTooManyRequests)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (mc *MiddlewareChain) recoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				mc.logger.Error("panic recovered", "error", err, "path", r.URL.Path)
				http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// statusWriter captures the HTTP status code.
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (sw *statusWriter) WriteHeader(code int) {
	sw.status = code
	sw.ResponseWriter.WriteHeader(code)
}
