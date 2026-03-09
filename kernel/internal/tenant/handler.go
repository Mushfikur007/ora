package tenant

import (
	"encoding/json"
	"net/http"

	"ora-erp/kernel/internal/auth"
)

// Handler provides HTTP endpoints for tenant management.
type Handler struct {
	service *Service
}

// NewHandler creates a tenant Handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{service: svc}
}

// RegisterRoutes registers tenant management HTTP routes.
func (h *Handler) RegisterRoutes(mux *http.ServeMux, authMw, adminMw func(http.Handler) http.Handler) {
	mux.Handle("POST /api/v1/tenants", adminMw(authMw(http.HandlerFunc(h.create))))
	mux.Handle("GET /api/v1/tenants", adminMw(authMw(http.HandlerFunc(h.list))))
	mux.Handle("GET /api/v1/tenants/{id}", authMw(http.HandlerFunc(h.get)))
	mux.Handle("PUT /api/v1/tenants/{id}", adminMw(authMw(http.HandlerFunc(h.update))))
	mux.Handle("DELETE /api/v1/tenants/{id}", adminMw(authMw(http.HandlerFunc(h.delete))))
	mux.Handle("GET /api/v1/tenant/me", authMw(http.HandlerFunc(h.me)))
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var req CreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	t, err := h.service.Create(r.Context(), req)
	if err != nil {
		status := http.StatusInternalServerError
		switch err {
		case ErrDomainTaken:
			status = http.StatusConflict
		}
		http.Error(w, err.Error(), status)
		return
	}
	writeJSON(w, http.StatusCreated, t)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	ids, err := h.service.List(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	tenants := make([]*Tenant, 0, len(ids))
	for _, id := range ids {
		t, err := h.service.Get(r.Context(), id)
		if err != nil {
			continue
		}
		tenants = append(tenants, t)
	}
	writeJSON(w, http.StatusOK, tenants)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	t, err := h.service.Get(r.Context(), id)
	if err != nil {
		if err == ErrTenantNotFound {
			http.Error(w, "tenant not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var body struct {
		Name   string `json:"name"`
		Plan   string `json:"plan"`
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	t, err := h.service.Update(r.Context(), id, body.Name, body.Plan, body.Status)
	if err != nil {
		if err == ErrTenantNotFound {
			http.Error(w, "tenant not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := h.service.Delete(r.Context(), id); err != nil {
		if err == ErrTenantNotFound {
			http.Error(w, "tenant not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusNoContent, nil)
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromContext(r.Context())
	if claims == nil || claims.TenantID == "" {
		http.Error(w, "no tenant in token", http.StatusBadRequest)
		return
	}
	t, err := h.service.Get(r.Context(), claims.TenantID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if v != nil {
		json.NewEncoder(w).Encode(v)
	}
}
