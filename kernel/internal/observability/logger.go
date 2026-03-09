// Package observability provides structured logging, Prometheus metrics,
// and OpenTelemetry-compatible tracing for the ORA kernel.
package observability

import (
	"io"
	"log/slog"
	"os"
	"strings"
)

// NewLogger creates a structured slog.Logger.
// level: debug, info, warn, error
// format: json, text
func NewLogger(level, format string) *slog.Logger {
	var lvl slog.Level
	switch strings.ToLower(level) {
	case "debug":
		lvl = slog.LevelDebug
	case "warn", "warning":
		lvl = slog.LevelWarn
	case "error":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}

	opts := &slog.HandlerOptions{
		Level:     lvl,
		AddSource: lvl == slog.LevelDebug,
	}

	var handler slog.Handler
	var w io.Writer = os.Stdout
	switch strings.ToLower(format) {
	case "text":
		handler = slog.NewTextHandler(w, opts)
	default:
		handler = slog.NewJSONHandler(w, opts)
	}

	return slog.New(handler)
}

// WithComponent returns a child logger tagged with a component name.
func WithComponent(logger *slog.Logger, component string) *slog.Logger {
	return logger.With("component", component)
}

// WithTenant returns a child logger tagged with a tenant ID.
func WithTenant(logger *slog.Logger, tenantID string) *slog.Logger {
	return logger.With("tenant_id", tenantID)
}

// WithModule returns a child logger tagged with a module name.
func WithModule(logger *slog.Logger, module string) *slog.Logger {
	return logger.With("module", module)
}

// WithRequestID returns a child logger tagged with a request ID.
func WithRequestID(logger *slog.Logger, requestID string) *slog.Logger {
	return logger.With("request_id", requestID)
}
