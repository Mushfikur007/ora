package src

import (
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// NewRouter creates a Chi router with standard middleware.
func NewRouter(cfg GatewayConfig) chi.Router {
	r := chi.NewRouter()

	// ── Core Middleware ─────────────────────────────────────────
	r.Use(middleware.RealIP)
	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))

	// ── CORS ────────────────────────────────────────────────────
	r.Use(corsMiddleware(cfg.CORSOrigins))

	// ── Root Landing Page ───────────────────────────────────────
	r.Get("/", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprint(w, `<!doctype html>
<html lang="en">
<head>
	<meta charset="utf-8" />
	<meta name="viewport" content="width=device-width, initial-scale=1" />
	<title>ORA ERP API</title>
	<style>
		:root { color-scheme: dark; }
		body { margin: 0; font-family: Inter, Arial, sans-serif; background: #0b1020; color: #e5e7eb; }
		.wrap { max-width: 900px; margin: 0 auto; padding: 48px 20px; }
		.card { background: #11182d; border: 1px solid #24304d; border-radius: 16px; padding: 24px; box-shadow: 0 10px 30px rgba(0,0,0,.25); }
		h1 { margin: 0 0 10px; font-size: 32px; }
		p { color: #b4bfd3; line-height: 1.6; }
		.grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(220px, 1fr)); gap: 12px; margin-top: 24px; }
		a { display: block; padding: 14px 16px; border-radius: 12px; text-decoration: none; background: #17213a; border: 1px solid #28375c; color: #fff; }
		a:hover { background: #1d2948; }
		.muted { margin-top: 18px; font-size: 14px; color: #8ea0bf; }
		code { background: #0f172a; padding: 2px 6px; border-radius: 6px; }
	</style>
</head>
<body>
	<div class="wrap">
		<div class="card">
			<h1>ORA ERP API Gateway</h1>
			<p>The Go backend is running. The web UI is the Next.js frontend and should be opened on <code>http://localhost:3000</code>.</p>
			<div class="grid">
				<a href="http://localhost:3000">Open Frontend</a>
				<a href="/healthz">Health Check</a>
				<a href="/readyz">Readiness Check</a>
				<a href="/api/v1/views/models">View Models</a>
				<a href="/api/v1/views">All Views</a>
				<a href="/api/v1/menus">Menus</a>
			</div>
			<p class="muted">If the frontend is not available yet, start it from <code>frontend/</code> with <code>npm run dev</code>.</p>
		</div>
	</div>
</body>
</html>`)
	})

	return r
}

// RegisterHealthRoutes adds /healthz and /readyz endpoints.
func RegisterHealthRoutes(r chi.Router, db *DB, cache *Cache, events *EventBus) {
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		httpJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	r.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		// Check CockroachDB
		if err := db.Ping(ctx); err != nil {
			httpJSON(w, http.StatusServiceUnavailable, map[string]string{
				"status": "not_ready",
				"error":  "database unavailable",
			})
			return
		}

		// Check Redis cache
		if err := cache.Ping(ctx); err != nil {
			httpJSON(w, http.StatusServiceUnavailable, map[string]string{
				"status": "not_ready",
				"error":  "cache unavailable",
			})
			return
		}

		// Check NATS
		if !events.IsConnected() {
			httpJSON(w, http.StatusServiceUnavailable, map[string]string{
				"status": "not_ready",
				"error":  "event bus unavailable",
			})
			return
		}

		httpJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})
}

// corsMiddleware adds CORS headers.
func corsMiddleware(origins []string) func(http.Handler) http.Handler {
	originSet := make(map[string]bool, len(origins))
	allowAll := false
	for _, o := range origins {
		if o == "*" {
			allowAll = true
		}
		originSet[o] = true
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")

			if allowAll || originSet[origin] {
				w.Header().Set("Access-Control-Allow-Origin", origin)
			}

			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Accept, Authorization, Content-Type, X-Request-ID")
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Access-Control-Max-Age", "86400")

			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
