package sdk

import (
	"encoding/json"
	"net/http"
)

// Router provides method-based route registration with middleware support.
// Routes registered here become the module's HTTP API; the kernel gateway
// proxies matching requests to this module.
type Router struct {
	mux        *http.ServeMux
	prefix     string
	middleware []Middleware
	recorded   []RouteDef // kept for kernel registration
}

// Middleware is a standard HTTP middleware function.
type Middleware func(http.Handler) http.Handler

// newRouter creates a Router attached to the given mux.
func newRouter(mux *http.ServeMux) *Router {
	return &Router{
		mux:    mux,
		prefix: "",
	}
}

// ──────────────────────── Route registration ─────────────────────

// GET registers a handler for GET requests.
func (r *Router) GET(path string, handler http.HandlerFunc, opts ...RouteOption) {
	r.handle("GET", path, handler, opts...)
}

// POST registers a handler for POST requests.
func (r *Router) POST(path string, handler http.HandlerFunc, opts ...RouteOption) {
	r.handle("POST", path, handler, opts...)
}

// PUT registers a handler for PUT requests.
func (r *Router) PUT(path string, handler http.HandlerFunc, opts ...RouteOption) {
	r.handle("PUT", path, handler, opts...)
}

// PATCH registers a handler for PATCH requests.
func (r *Router) PATCH(path string, handler http.HandlerFunc, opts ...RouteOption) {
	r.handle("PATCH", path, handler, opts...)
}

// DELETE registers a handler for DELETE requests.
func (r *Router) DELETE(path string, handler http.HandlerFunc, opts ...RouteOption) {
	r.handle("DELETE", path, handler, opts...)
}

// Handle registers a raw http.Handler.
func (r *Router) Handle(method, path string, handler http.Handler, opts ...RouteOption) {
	cfg := applyRouteOptions(opts...)
	fullPath := r.prefix + path
	pattern := method + " " + fullPath

	// Wrap with middleware (inner-to-outer).
	h := handler
	for i := len(r.middleware) - 1; i >= 0; i-- {
		h = r.middleware[i](h)
	}

	r.mux.Handle(pattern, h)
	r.recorded = append(r.recorded, RouteDef{
		Method:     method,
		Path:       fullPath,
		Permission: cfg.permission,
	})
}

func (r *Router) handle(method, path string, handler http.HandlerFunc, opts ...RouteOption) {
	r.Handle(method, path, handler, opts...)
}

// ──────────────────────── Middleware ──────────────────────────────

// Use adds middleware to all routes registered after this call.
func (r *Router) Use(mw ...Middleware) {
	r.middleware = append(r.middleware, mw...)
}

// Group creates a sub-router with an additional path prefix.
// Middleware from the parent is inherited.
func (r *Router) Group(prefix string) *Router {
	return &Router{
		mux:        r.mux,
		prefix:     r.prefix + prefix,
		middleware: append([]Middleware{}, r.middleware...),
		recorded:   r.recorded, // share the same slice pointer for recording
	}
}

// Routes returns all recorded route definitions (used during kernel registration).
func (r *Router) Routes() []RouteDef {
	return r.recorded
}

// ──────────────────────── Route options ──────────────────────────

// RouteOption configures a route.
type RouteOption func(*routeConfig)

type routeConfig struct {
	permission string
}

func applyRouteOptions(opts ...RouteOption) routeConfig {
	cfg := routeConfig{}
	for _, o := range opts {
		o(&cfg)
	}
	return cfg
}

// WithPermission sets the required permission for a route.
func WithPermission(perm string) RouteOption {
	return func(cfg *routeConfig) {
		cfg.permission = perm
	}
}

// ──────────────────────── HTTP response helpers ──────────────────

// WriteJSON writes a JSON response with the given status code.
func WriteJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// OK writes a 200 success response.
func OK(w http.ResponseWriter, data interface{}) {
	WriteJSON(w, http.StatusOK, APIResponse{Success: true, Data: data})
}

// Created writes a 201 success response.
func Created(w http.ResponseWriter, data interface{}) {
	WriteJSON(w, http.StatusCreated, APIResponse{Success: true, Data: data})
}

// Error writes an error response.
func Error(w http.ResponseWriter, status int, code, message string) {
	WriteJSON(w, status, APIResponse{
		Success: false,
		Error:   &APIError{Code: code, Message: message},
	})
}

// BadRequest writes a 400 error.
func BadRequest(w http.ResponseWriter, message string) {
	Error(w, http.StatusBadRequest, "BAD_REQUEST", message)
}

// NotFound writes a 404 error.
func NotFound(w http.ResponseWriter, message string) {
	Error(w, http.StatusNotFound, "NOT_FOUND", message)
}

// Forbidden writes a 403 error.
func Forbidden(w http.ResponseWriter, message string) {
	Error(w, http.StatusForbidden, "FORBIDDEN", message)
}

// InternalError writes a 500 error.
func InternalError(w http.ResponseWriter, message string) {
	Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", message)
}

// ReadJSON decodes a JSON request body into v.
func ReadJSON(r *http.Request, v interface{}) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(v)
}

// Paginated writes a paginated response.
func Paginated(w http.ResponseWriter, data interface{}, total int64, page, pageSize int) {
	totalPages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		totalPages++
	}
	WriteJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Data:    data,
		Meta: &APIMeta{
			Total:      total,
			Page:       page,
			PageSize:   pageSize,
			TotalPages: totalPages,
		},
	})
}
