package gateway

import (
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Proxy implements a reverse proxy to module backends.
type Proxy struct {
	router     *Router
	httpClient *http.Client
	logger     *slog.Logger
}

// NewProxy creates a reverse Proxy.
func NewProxy(router *Router, logger *slog.Logger) *Proxy {
	return &Proxy{
		router: router,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        200,
				MaxIdleConnsPerHost: 20,
				IdleConnTimeout:     90 * time.Second,
			},
		},
		logger: logger,
	}
}

// ServeHTTP handles proxying requests to the appropriate module backend.
func (p *Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	route, params := p.router.Resolve(r.Method, r.URL.Path)
	if route == nil {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}

	// Build the backend URL.
	backendPath := route.BackendPath
	for key, val := range params {
		backendPath = strings.ReplaceAll(backendPath, ":"+key, val)
	}

	backendURL, err := url.Parse(route.Backend)
	if err != nil {
		p.logger.Error("invalid backend URL", "backend", route.Backend, "error", err)
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}
	backendURL.Path = backendPath
	backendURL.RawQuery = r.URL.RawQuery

	// Create the proxied request.
	proxyReq, err := http.NewRequestWithContext(r.Context(), r.Method, backendURL.String(), r.Body)
	if err != nil {
		p.logger.Error("failed to create proxy request", "error", err)
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	// Forward headers.
	for key, values := range r.Header {
		for _, val := range values {
			proxyReq.Header.Add(key, val)
		}
	}

	// Add module context headers.
	proxyReq.Header.Set("X-Forwarded-For", r.RemoteAddr)
	proxyReq.Header.Set("X-Forwarded-Host", r.Host)
	proxyReq.Header.Set("X-Module-Name", route.Module)
	proxyReq.Header.Set("X-Route-Version", route.Version)

	// Execute the proxy request.
	start := time.Now()
	resp, err := p.httpClient.Do(proxyReq)
	elapsed := time.Since(start)

	if err != nil {
		p.logger.Error("proxy request failed",
			"module", route.Module,
			"backend", backendURL.String(),
			"error", err,
			"duration_ms", elapsed.Milliseconds(),
		)
		http.Error(w, `{"error":"module unavailable"}`, http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	p.logger.Debug("proxied request",
		"module", route.Module,
		"method", r.Method,
		"path", r.URL.Path,
		"status", resp.StatusCode,
		"duration_ms", elapsed.Milliseconds(),
	)

	// Copy response headers.
	for key, values := range resp.Header {
		for _, val := range values {
			w.Header().Add(key, val)
		}
	}

	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}

// GetRoutePermission returns the required permission for a route, if any.
func (p *Proxy) GetRoutePermission(method, path string) string {
	route, _ := p.router.Resolve(method, path)
	if route == nil {
		return ""
	}
	return route.Permission
}
