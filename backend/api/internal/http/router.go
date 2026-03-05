// Package http wires all HTTP routes for the ORA API Gateway.
// Each module (finance, hr, inventory, sales) registers sub-routers.
package http

import (
	"encoding/json"
	"net/http"
	"time"
)

// ─── Response helpers ────────────────────────────────────────────────────────

type HealthResponse struct {
	Status    string `json:"status"`
	Timestamp string `json:"timestamp"`
	Version   string `json:"version"`
}

type APIError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, APIError{Code: status, Message: msg})
}

// ─── Middleware ───────────────────────────────────────────────────────────────

// CORSMiddleware adds permissive CORS headers (tighten for production).
func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// RequestLogger logs method + path for every request.
func RequestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		_ = start // in production, log: method, path, latency, status
	})
}

// ─── Route registration ──────────────────────────────────────────────────────

func NewRouter() http.Handler {
	mux := http.NewServeMux()

	// Infrastructure
	mux.HandleFunc("/healthz", handleHealthz)
	mux.HandleFunc("/readyz",  handleReadyz)

	// Auth
	mux.HandleFunc("/api/v1/auth/login",   handleLogin)
	mux.HandleFunc("/api/v1/auth/refresh", handleRefresh)
	mux.HandleFunc("/api/v1/auth/logout",  handleLogout)

	// Company / tenant scoped
	mux.HandleFunc("/api/v1/companies",    handleListCompanies)
	mux.HandleFunc("/api/v1/users",        handleListUsers)
	mux.HandleFunc("/api/v1/modules",      handleListModules)

	// Finance
	mux.HandleFunc("/api/v1/finance/invoices",  handleListInvoices)
	mux.HandleFunc("/api/v1/finance/accounts",  handleListAccounts)

	// HR
	mux.HandleFunc("/api/v1/hr/employees", handleListEmployees)
	mux.HandleFunc("/api/v1/hr/leaves",    handleListLeaves)

	// Inventory
	mux.HandleFunc("/api/v1/inventory/products",  handleListProducts)
	mux.HandleFunc("/api/v1/inventory/stock",     handleListStock)

	// Sales
	mux.HandleFunc("/api/v1/sales/orders",        handleListSaleOrders)
	mux.HandleFunc("/api/v1/sales/opportunities", handleListOpportunities)

	// Chain middleware
	var h http.Handler = mux
	h = RequestLogger(h)
	h = CORSMiddleware(h)
	return h
}

// ─── Handlers ────────────────────────────────────────────────────────────────

func handleHealthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, HealthResponse{
		Status:    "ok",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Version:   "0.1.0",
	})
}

func handleReadyz(w http.ResponseWriter, _ *http.Request) {
	// TODO: check CockroachDB + Redis connectivity
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	// TODO: verify credentials, generate JWT, store session in Redis
	writeJSON(w, http.StatusOK, map[string]string{
		"access_token":  "stub-jwt-access-token",
		"refresh_token": "stub-jwt-refresh-token",
		"token_type":    "Bearer",
	})
}

func handleRefresh(w http.ResponseWriter, _ *http.Request) {
	// TODO: validate refresh token, issue new access token
	writeJSON(w, http.StatusOK, map[string]string{"access_token": "stub-new-access-token"})
}

func handleLogout(w http.ResponseWriter, _ *http.Request) {
	// TODO: invalidate session from Redis
	writeJSON(w, http.StatusOK, map[string]string{"status": "logged_out"})
}

func handleListCompanies(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"data": []any{}, "total": 0})
}

func handleListUsers(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"data": []any{}, "total": 0})
}

func handleListModules(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"modules": []string{"finance", "hr", "inventory", "sales"},
	})
}

func handleListInvoices(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"data": []any{}, "total": 0})
}

func handleListAccounts(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"data": []any{}, "total": 0})
}

func handleListEmployees(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"data": []any{}, "total": 0})
}

func handleListLeaves(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"data": []any{}, "total": 0})
}

func handleListProducts(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"data": []any{}, "total": 0})
}

func handleListStock(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"data": []any{}, "total": 0})
}

func handleListSaleOrders(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"data": []any{}, "total": 0})
}

func handleListOpportunities(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"data": []any{}, "total": 0})
}

