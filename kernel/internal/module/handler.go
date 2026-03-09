package module

import (
	"encoding/json"
	"net/http"

	"ora-erp/kernel/internal/auth"
)

// Handler provides HTTP endpoints for module management.
type Handler struct {
	installer *Installer
	registry  *Registry
}

// NewHandler creates a module management Handler.
func NewHandler(installer *Installer, registry *Registry) *Handler {
	return &Handler{installer: installer, registry: registry}
}

// RegisterRoutes registers module management endpoints.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/modules", h.listModules)
	mux.HandleFunc("GET /api/v1/modules/{name}", h.getModule)
	mux.HandleFunc("POST /api/v1/modules/install", h.installModule)
	mux.HandleFunc("POST /api/v1/modules/{name}/enable", h.enableModule)
	mux.HandleFunc("POST /api/v1/modules/{name}/disable", h.disableModule)
	mux.HandleFunc("DELETE /api/v1/modules/{name}", h.uninstallModule)
}

func (h *Handler) listModules(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromContext(r.Context())
	if claims == nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "not authenticated"})
		return
	}

	modules, err := h.registry.ListInstalled(r.Context(), claims.TenantID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to list modules"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{"data": modules})
}

func (h *Handler) getModule(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromContext(r.Context())
	if claims == nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "not authenticated"})
		return
	}

	name := r.PathValue("name")
	inst, err := h.registry.GetInstance(r.Context(), claims.TenantID, name)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "module not found"})
		return
	}

	writeJSON(w, http.StatusOK, inst)
}

func (h *Handler) installModule(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromContext(r.Context())
	if claims == nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "not authenticated"})
		return
	}

	var req struct {
		Manifest json.RawMessage   `json:"manifest"`
		Endpoint string            `json:"endpoint"`
		Config   map[string]string `json:"config"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	manifest, err := ParseManifestBytes(req.Manifest)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	inst, err := h.installer.Install(r.Context(), InstallRequest{
		TenantID: claims.TenantID,
		Manifest: manifest,
		Endpoint: req.Endpoint,
		Config:   req.Config,
	})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, inst)
}

func (h *Handler) enableModule(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromContext(r.Context())
	if claims == nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "not authenticated"})
		return
	}

	name := r.PathValue("name")
	if err := h.installer.Enable(r.Context(), claims.TenantID, name); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "module enabled"})
}

func (h *Handler) disableModule(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromContext(r.Context())
	if claims == nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "not authenticated"})
		return
	}

	name := r.PathValue("name")
	if err := h.installer.Disable(r.Context(), claims.TenantID, name); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "module disabled"})
}

func (h *Handler) uninstallModule(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromContext(r.Context())
	if claims == nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "not authenticated"})
		return
	}

	name := r.PathValue("name")
	if err := h.installer.Uninstall(r.Context(), claims.TenantID, name); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "module uninstalled"})
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
