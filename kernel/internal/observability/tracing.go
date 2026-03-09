package observability

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/google/uuid"
)

// requestIDKey is used to store/retrieve the request ID from context.
type requestIDKey struct{}

// Tracing provides request tracing via a unique request ID per request.
// For full distributed tracing (OpenTelemetry), integrate an OTLP exporter
// in production; this provides the foundational correlation ID.
type Tracing struct {
	logger *slog.Logger
}

// NewTracing creates a Tracing instance.
func NewTracing(logger *slog.Logger) *Tracing {
	return &Tracing{logger: logger}
}

// Middleware injects a unique X-Request-ID into each request context and
// response headers for request correlation across services.
func (t *Tracing) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Use incoming request ID if present, else generate one
		reqID := r.Header.Get("X-Request-ID")
		if reqID == "" {
			reqID = uuid.New().String()
		}

		// Set in response headers
		w.Header().Set("X-Request-ID", reqID)

		// Store in context
		ctx := context.WithValue(r.Context(), requestIDKey{}, reqID)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequestIDFromContext extracts the request ID from context.
func RequestIDFromContext(ctx context.Context) string {
	if id, ok := ctx.Value(requestIDKey{}).(string); ok {
		return id
	}
	return ""
}

// LoggingMiddleware wraps an HTTP handler with structured request logging.
func LoggingMiddleware(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			reqID := RequestIDFromContext(r.Context())
			l := logger.With(
				"request_id", reqID,
				"method", r.Method,
				"path", r.URL.Path,
				"remote_addr", r.RemoteAddr,
			)

			l.Info("request started")
			next.ServeHTTP(w, r)
			l.Info("request completed")
		})
	}
}
