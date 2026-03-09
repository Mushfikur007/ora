// Package sdk provides the public Module SDK for building ORA ERP modules.
//
// Modules import this package to declare routes, subscribe to events,
// access tenant-scoped data, and register UI extensions.
//
// Example:
//
//	func main() {
//	    sdk.Run(&InventoryModule{})
//	}
package sdk

import "encoding/json"

// ──────────────────────── Manifest ───────────────────────────────

// Manifest declares a module's identity, capabilities, and requirements.
type Manifest struct {
	Name         string       `json:"name"`
	Version      string       `json:"version"`
	Description  string       `json:"description"`
	Author       string       `json:"author"`
	Dependencies []Dependency `json:"dependencies,omitempty"`
	Routes       []RouteDef   `json:"routes,omitempty"`
	Events       EventsDef    `json:"events,omitempty"`
	Permissions  []string     `json:"permissions,omitempty"`
	Settings     []SettingDef `json:"settings,omitempty"`
	UI           UIDef        `json:"ui,omitempty"`
}

// Dependency specifies a required module.
type Dependency struct {
	Name    string `json:"name"`
	Version string `json:"version,omitempty"`
}

// RouteDef declares an API route.
type RouteDef struct {
	Method     string `json:"method"`
	Path       string `json:"path"`
	Permission string `json:"permission,omitempty"`
}

// EventsDef lists published and subscribed events.
type EventsDef struct {
	Publish   []string `json:"publish,omitempty"`
	Subscribe []string `json:"subscribe,omitempty"`
}

// SettingDef declares a configurable setting.
type SettingDef struct {
	Key          string `json:"key"`
	Type         string `json:"type"`  // string, int, bool, select
	Default      string `json:"default,omitempty"`
	Label        string `json:"label"`
	Description  string `json:"description,omitempty"`
	Required     bool   `json:"required,omitempty"`
	Options      []string `json:"options,omitempty"` // for select type
}

// ──────────────────────── UI types ───────────────────────────────

// UIDef declares all UI extensions for a module.
type UIDef struct {
	MenuItems  []MenuItem    `json:"menu_items,omitempty"`
	Pages      []Page        `json:"pages,omitempty"`
	Dashboards []Dashboard   `json:"dashboards,omitempty"`
	Settings   []SettingsPage `json:"settings,omitempty"`
	Widgets    []Widget      `json:"widgets,omitempty"`
}

// MenuItem adds an entry in the ERP sidebar/nav.
type MenuItem struct {
	Label    string     `json:"label"`
	Icon     string     `json:"icon"`
	Path     string     `json:"path"`
	Order    int        `json:"order,omitempty"`
	Parent   string     `json:"parent,omitempty"`   // for sub-menus
	Children []MenuItem `json:"children,omitempty"`
	Permission string  `json:"permission,omitempty"`
}

// Page declares a full-page UI component.
type Page struct {
	Path       string `json:"path"`
	Component  string `json:"component"`
	Title      string `json:"title"`
	Layout     string `json:"layout,omitempty"`     // default, full, settings
	Permission string `json:"permission,omitempty"`
}

// Dashboard declares a dashboard view.
type Dashboard struct {
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	Widgets    []string `json:"widgets"` // widget IDs
	Permission string   `json:"permission,omitempty"`
	Default    bool     `json:"default,omitempty"`
}

// SettingsPage declares a module settings page.
type SettingsPage struct {
	Path       string `json:"path"`
	Title      string `json:"title"`
	Component  string `json:"component"`
	Permission string `json:"permission,omitempty"`
}

// Widget declares a reusable UI widget/card.
type Widget struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Component   string `json:"component"`
	Size        string `json:"size,omitempty"` // small, medium, large, full
	Refreshable bool   `json:"refreshable,omitempty"`
	Permission  string `json:"permission,omitempty"`
}

// ──────────────────────── Event envelope ─────────────────────────

// Event is the envelope passed to event handlers.
type Event struct {
	ID        string                 `json:"id"`
	Type      string                 `json:"type"`
	Source    string                 `json:"source"`
	TenantID  string                 `json:"tenant_id"`
	Timestamp string                 `json:"timestamp"`
	Data      map[string]interface{} `json:"data"`
	Metadata  map[string]string      `json:"metadata,omitempty"`
}

// ──────────────────────── API response helpers ───────────────────

// APIResponse is a standard API response wrapper.
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *APIError   `json:"error,omitempty"`
	Meta    *APIMeta    `json:"meta,omitempty"`
}

// APIError is a structured error response.
type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

func (e *APIError) Error() string { return e.Message }

// APIMeta holds pagination and other response metadata.
type APIMeta struct {
	Total      int64 `json:"total,omitempty"`
	Page       int   `json:"page,omitempty"`
	PageSize   int   `json:"page_size,omitempty"`
	TotalPages int   `json:"total_pages,omitempty"`
}

// ──────────────────────── JSON helpers ───────────────────────────

// MustJSON marshals v to JSON bytes, panicking on error.
func MustJSON(v interface{}) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic("sdk: json marshal: " + err.Error())
	}
	return b
}
