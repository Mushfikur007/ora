package observability

import (
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Metrics holds all Prometheus metrics for the ORA kernel.
type Metrics struct {
	HTTPRequestsTotal    *prometheus.CounterVec
	HTTPRequestDuration  *prometheus.HistogramVec
	HTTPResponseSize     *prometheus.HistogramVec
	ActiveConnections    prometheus.Gauge
	ModulesInstalled     prometheus.Gauge
	ModulesActive        prometheus.Gauge
	EventsPublished      *prometheus.CounterVec
	EventsReceived       *prometheus.CounterVec
	EventProcessDuration *prometheus.HistogramVec
	AuthTokensIssued     prometheus.Counter
	AuthLoginFailures    prometheus.Counter
	RedisOpsTotal        *prometheus.CounterVec
	RedisOpDuration      *prometheus.HistogramVec
	TenantCount          prometheus.Gauge
}

// NewMetrics registers and returns kernel Prometheus metrics.
func NewMetrics(reg prometheus.Registerer) *Metrics {
	m := &Metrics{
		HTTPRequestsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: "ora",
			Subsystem: "http",
			Name:      "requests_total",
			Help:      "Total HTTP requests by method, path, and status.",
		}, []string{"method", "path", "status"}),

		HTTPRequestDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: "ora",
			Subsystem: "http",
			Name:      "request_duration_seconds",
			Help:      "HTTP request latency distribution.",
			Buckets:   []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10},
		}, []string{"method", "path"}),

		HTTPResponseSize: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: "ora",
			Subsystem: "http",
			Name:      "response_size_bytes",
			Help:      "HTTP response body size distribution.",
			Buckets:   prometheus.ExponentialBuckets(100, 10, 7),
		}, []string{"method", "path"}),

		ActiveConnections: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: "ora",
			Subsystem: "http",
			Name:      "active_connections",
			Help:      "Number of active HTTP connections.",
		}),

		ModulesInstalled: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: "ora",
			Subsystem: "module",
			Name:      "installed_total",
			Help:      "Number of installed modules.",
		}),

		ModulesActive: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: "ora",
			Subsystem: "module",
			Name:      "active_total",
			Help:      "Number of active modules.",
		}),

		EventsPublished: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: "ora",
			Subsystem: "event",
			Name:      "published_total",
			Help:      "Total events published by type.",
		}, []string{"type"}),

		EventsReceived: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: "ora",
			Subsystem: "event",
			Name:      "received_total",
			Help:      "Total events received by type.",
		}, []string{"type"}),

		EventProcessDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: "ora",
			Subsystem: "event",
			Name:      "process_duration_seconds",
			Help:      "Event processing duration distribution.",
			Buckets:   prometheus.DefBuckets,
		}, []string{"type"}),

		AuthTokensIssued: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: "ora",
			Subsystem: "auth",
			Name:      "tokens_issued_total",
			Help:      "Total JWT tokens issued.",
		}),

		AuthLoginFailures: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: "ora",
			Subsystem: "auth",
			Name:      "login_failures_total",
			Help:      "Total failed login attempts.",
		}),

		RedisOpsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: "ora",
			Subsystem: "redis",
			Name:      "operations_total",
			Help:      "Total Redis operations by command.",
		}, []string{"command"}),

		RedisOpDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: "ora",
			Subsystem: "redis",
			Name:      "operation_duration_seconds",
			Help:      "Redis operation duration distribution.",
			Buckets:   []float64{0.0001, 0.0005, 0.001, 0.005, 0.01, 0.05, 0.1},
		}, []string{"command"}),

		TenantCount: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: "ora",
			Subsystem: "tenant",
			Name:      "count",
			Help:      "Number of tenants.",
		}),
	}

	reg.MustRegister(
		m.HTTPRequestsTotal,
		m.HTTPRequestDuration,
		m.HTTPResponseSize,
		m.ActiveConnections,
		m.ModulesInstalled,
		m.ModulesActive,
		m.EventsPublished,
		m.EventsReceived,
		m.EventProcessDuration,
		m.AuthTokensIssued,
		m.AuthLoginFailures,
		m.RedisOpsTotal,
		m.RedisOpDuration,
		m.TenantCount,
	)

	return m
}

// Handler returns an HTTP handler that exposes metrics at the configured path.
func Handler() http.Handler {
	return promhttp.Handler()
}

// InstrumentHandler wraps an HTTP handler with request metrics.
func (m *Metrics) InstrumentHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		m.ActiveConnections.Inc()
		defer m.ActiveConnections.Dec()

		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		start := time.Now()

		next.ServeHTTP(sw, r)

		duration := time.Since(start).Seconds()
		path := normalizePath(r.URL.Path)

		m.HTTPRequestsTotal.WithLabelValues(r.Method, path, strconv.Itoa(sw.status)).Inc()
		m.HTTPRequestDuration.WithLabelValues(r.Method, path).Observe(duration)
		m.HTTPResponseSize.WithLabelValues(r.Method, path).Observe(float64(sw.written))
	})
}

type statusWriter struct {
	http.ResponseWriter
	status  int
	written int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	n, err := w.ResponseWriter.Write(b)
	w.written += n
	return n, err
}

// normalizePath reduces path cardinality for metrics labels by collapsing
// UUID/ID segments to `:id`.
func normalizePath(path string) string {
	// Keep first 3 segments: /api/v1/resource
	parts := splitPath(path)
	if len(parts) > 3 {
		parts = parts[:3]
		// Append :id if there was more
		parts = append(parts, ":id")
	}
	result := "/"
	for i, p := range parts {
		if i > 0 {
			result += "/"
		}
		result += p
	}
	return result
}

func splitPath(path string) []string {
	var parts []string
	for _, p := range split(path, '/') {
		if p != "" {
			parts = append(parts, p)
		}
	}
	return parts
}

func split(s string, sep byte) []string {
	var parts []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == sep {
			if i > start {
				parts = append(parts, s[start:i])
			}
			start = i + 1
		}
	}
	if start < len(s) {
		parts = append(parts, s[start:])
	}
	return parts
}
