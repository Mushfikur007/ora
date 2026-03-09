// Package module implements the module lifecycle manager for the ORA kernel.
package module

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"ora-erp/kernel/internal/rbac"
)

// ──────────────────────── Status ─────────────────────────────────────

// Status represents a module's lifecycle state.
type Status string

const (
	StatusPending      Status = "pending"
	StatusInstalling   Status = "installing"
	StatusActive       Status = "active"
	StatusDisabled     Status = "disabled"
	StatusError        Status = "error"
	StatusUninstalling Status = "uninstalling"
)

// ──────────────────────── Manifest ───────────────────────────────────

// Manifest is the parsed manifest.json of a module.
type Manifest struct {
	SchemaVersion string       `json:"schema_version"`
	Name          string       `json:"name"`
	Version       string       `json:"version"`
	DisplayName   string       `json:"display_name"`
	Description   string       `json:"description"`
	Author        string       `json:"author"`
	License       string       `json:"license"`
	MinKernel     string       `json:"min_kernel"`
	Dependencies  []Dependency `json:"dependencies"`
	Permissions   []PermDef    `json:"permissions"`
	Routes        []RouteDef   `json:"routes"`
	Events        EventConfig  `json:"events"`
	Settings      []SettingDef `json:"settings"`
	HealthCheck   string       `json:"health_check"`
	Entrypoint    string       `json:"entrypoint"`
}

// Dependency declares a required or optional peer module.
type Dependency struct {
	Name       string `json:"name"`
	MinVersion string `json:"min_version"`
	Optional   bool   `json:"optional"`
}

// RouteDef maps an HTTP path to a module handler.
type RouteDef struct {
	Method     string `json:"method"`
	Path       string `json:"path"`
	Permission string `json:"permission"`
	Version    string `json:"version"`
}

// EventConfig declares published and subscribed events.
type EventConfig struct {
	Publishes  []string `json:"publishes"`
	Subscribes []string `json:"subscribes"`
}

// SettingDef declares a module configuration key.
type SettingDef struct {
	Key         string `json:"key"`
	Type        string `json:"type"` // string, int, bool, json
	Default     string `json:"default"`
	Required    bool   `json:"required"`
	Description string `json:"description"`
}

// PermDef declares a permission a module introduces.
type PermDef struct {
	Resource    string        `json:"resource"`
	Actions     []rbac.Action `json:"actions"`
	Description string        `json:"description"`
}

// Instance is the runtime state of an installed module for a tenant.
type Instance struct {
	Name        string            `json:"name"`
	Version     string            `json:"version"`
	TenantID    string            `json:"tenant_id"`
	Status      Status            `json:"status"`
	Endpoint    string            `json:"endpoint"`
	Config      map[string]string `json:"config"`
	InstalledAt int64             `json:"installed_at"`
	UpdatedAt   int64             `json:"updated_at"`
	Error       string            `json:"error,omitempty"`
}

// ──────────────────────── Manifest parsing ───────────────────────────

var (
	ErrInvalidManifest = errors.New("invalid manifest")
)

// ParseManifest reads and validates a manifest.json from a file path.
func ParseManifest(path string) (*Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read manifest: %w", err)
	}
	return ParseManifestBytes(data)
}

// ParseManifestBytes validates a manifest from raw JSON bytes.
func ParseManifestBytes(data []byte) (*Manifest, error) {
	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidManifest, err)
	}
	if err := validateManifest(&m); err != nil {
		return nil, err
	}
	return &m, nil
}

func validateManifest(m *Manifest) error {
	var errs []string
	if m.Name == "" {
		errs = append(errs, "name is required")
	}
	if m.Version == "" {
		errs = append(errs, "version is required")
	}
	if m.Entrypoint == "" && m.HealthCheck == "" {
		errs = append(errs, "entrypoint or health_check is required")
	}
	if len(errs) > 0 {
		return fmt.Errorf("%w: %s", ErrInvalidManifest, strings.Join(errs, "; "))
	}
	return nil
}
