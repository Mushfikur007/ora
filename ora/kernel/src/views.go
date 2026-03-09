package src

import (
	"encoding/json"
	"net/http"
	"sync"

	"github.com/go-chi/chi/v5"
)

// ── View types ──────────────────────────────────────────────────────

// ViewDef describes a UI view for a data model (list, form, kanban, etc.).
type ViewDef struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Model    string    `json:"model"`
	Module   string    `json:"module"`
	Type     string    `json:"type"` // list, form, kanban, calendar, graph, pivot, search
	Priority int       `json:"priority"`
	Arch     ViewArch  `json:"arch"`
}

// ViewArch is the architecture/layout of a view.
type ViewArch struct {
	Fields  []ViewField  `json:"fields"`
	Filters []ViewFilter `json:"filters,omitempty"`
	Actions []ViewAction `json:"actions,omitempty"`
}

// ViewField describes one field in a view.
type ViewField struct {
	Name       string `json:"name"`
	Label      string `json:"label"`
	Type       string `json:"type"` // char, text, integer, float, decimal, boolean, date, datetime, selection, many2one, one2many, json
	Required   bool   `json:"required,omitempty"`
	Readonly   bool   `json:"readonly,omitempty"`
	Invisible  bool   `json:"invisible,omitempty"`
	Sortable   bool   `json:"sortable,omitempty"`
	Searchable bool   `json:"searchable,omitempty"`
	Widget     string `json:"widget,omitempty"`
	Default    string `json:"default,omitempty"`
}

// ViewFilter defines a predefined filter for a view.
type ViewFilter struct {
	Name   string `json:"name"`
	Label  string `json:"label"`
	Domain string `json:"domain"`
}

// ViewAction defines a button/action in a view.
type ViewAction struct {
	Name   string `json:"name"`
	Label  string `json:"label"`
	Type   string `json:"type"` // button, action, link
	Method string `json:"method,omitempty"`
	Confirm string `json:"confirm,omitempty"`
}

// ── View Registry ───────────────────────────────────────────────────

// ViewRegistry stores view definitions from all modules.
type ViewRegistry struct {
	mu    sync.RWMutex
	views map[string][]ViewDef // keyed by model name
}

// NewViewRegistry creates an empty view registry.
func NewViewRegistry() *ViewRegistry {
	return &ViewRegistry{views: make(map[string][]ViewDef)}
}

// Register adds one or more view definitions.
func (vr *ViewRegistry) Register(views ...ViewDef) {
	vr.mu.Lock()
	defer vr.mu.Unlock()
	for _, v := range views {
		vr.views[v.Model] = append(vr.views[v.Model], v)
	}
}

// GetByModel returns all views for a given model.
func (vr *ViewRegistry) GetByModel(model string) []ViewDef {
	vr.mu.RLock()
	defer vr.mu.RUnlock()
	return vr.views[model]
}

// GetByType returns the first view of a given type for a model.
func (vr *ViewRegistry) GetByType(model, viewType string) *ViewDef {
	vr.mu.RLock()
	defer vr.mu.RUnlock()
	for _, v := range vr.views[model] {
		if v.Type == viewType {
			return &v
		}
	}
	return nil
}

// AllModels returns all model names that have views registered.
func (vr *ViewRegistry) AllModels() []string {
	vr.mu.RLock()
	defer vr.mu.RUnlock()
	models := make([]string, 0, len(vr.views))
	for m := range vr.views {
		models = append(models, m)
	}
	return models
}

// All returns all registered views.
func (vr *ViewRegistry) All() []ViewDef {
	vr.mu.RLock()
	defer vr.mu.RUnlock()
	var all []ViewDef
	for _, vs := range vr.views {
		all = append(all, vs...)
	}
	return all
}

// ── View API routes ─────────────────────────────────────────────────

// RegisterViewRoutes mounts API endpoints for serving view definitions.
func RegisterViewRoutes(r chi.Router, vr *ViewRegistry) {
	r.Get("/api/v1/views", func(w http.ResponseWriter, _ *http.Request) {
		JSON(w, http.StatusOK, vr.All())
	})

	r.Get("/api/v1/views/models", func(w http.ResponseWriter, _ *http.Request) {
		JSON(w, http.StatusOK, vr.AllModels())
	})

	r.Get("/api/v1/views/{model}", func(w http.ResponseWriter, r *http.Request) {
		model := chi.URLParam(r, "model")
		views := vr.GetByModel(model)
		if views == nil {
			views = []ViewDef{}
		}
		JSON(w, http.StatusOK, views)
	})

	r.Get("/api/v1/views/{model}/{viewType}", func(w http.ResponseWriter, r *http.Request) {
		model := chi.URLParam(r, "model")
		vt := chi.URLParam(r, "viewType")
		view := vr.GetByType(model, vt)
		if view == nil {
			JSONERR(w, http.StatusNotFound, "view not found")
			return
		}
		JSON(w, http.StatusOK, view)
	})
}

// ── Menu types ──────────────────────────────────────────────────────

// MenuDef describes a menu entry in the application navigation.
type MenuDef struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Module   string    `json:"module"`
	Parent   string    `json:"parent,omitempty"`
	Sequence int       `json:"sequence"`
	Action   string    `json:"action,omitempty"` // model to open
	Icon     string    `json:"icon,omitempty"`
	Children []MenuDef `json:"children,omitempty"`
}

// MenuRegistry stores menu definitions.
type MenuRegistry struct {
	mu    sync.RWMutex
	menus []MenuDef
}

// NewMenuRegistry creates an empty menu registry.
func NewMenuRegistry() *MenuRegistry {
	return &MenuRegistry{}
}

// Register adds menu definitions.
func (mr *MenuRegistry) Register(menus ...MenuDef) {
	mr.mu.Lock()
	defer mr.mu.Unlock()
	mr.menus = append(mr.menus, menus...)
}

// All returns all registered menus.
func (mr *MenuRegistry) All() []MenuDef {
	mr.mu.RLock()
	defer mr.mu.RUnlock()
	return mr.menus
}

// RegisterMenuRoutes mounts API endpoints for menus.
func RegisterMenuRoutes(r chi.Router, mr *MenuRegistry) {
	r.Get("/api/v1/menus", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(mr.All())
	})
}
