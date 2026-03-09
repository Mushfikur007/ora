// Package event provides NATS event bus integration for the ORA kernel.
package event

import "time"

// Event is the canonical envelope for all bus messages.
type Event struct {
	ID        string                 `json:"id"`
	Type      string                 `json:"type"`
	Source    string                 `json:"source"`
	TenantID  string                 `json:"tenant_id"`
	Timestamp int64                  `json:"timestamp"`
	Version   string                 `json:"version"`
	Data      map[string]interface{} `json:"data"`
	Metadata  Metadata               `json:"metadata"`
}

// Metadata carries tracing and correlation info.
type Metadata struct {
	CorrelationID string `json:"correlation_id"`
	CausationID   string `json:"causation_id"`
	UserID        string `json:"user_id,omitempty"`
	TraceID       string `json:"trace_id,omitempty"`
}

// Handler is a function that processes an event.
type Handler func(event *Event) error

// Subscription tracks an active event subscription.
type Subscription struct {
	EventType string
	Module    string
	Handler   Handler
	CreatedAt time.Time
}

// ──────────────────────── Well-known event types ─────────────────────

const (
	// Kernel lifecycle
	TypeKernelStarted  = "kernel.started"
	TypeKernelStopping = "kernel.stopping"

	// Module lifecycle
	TypeModuleRegistered  = "module.registered"
	TypeModuleInstalled   = "module.installed"
	TypeModuleUninstalled = "module.uninstalled"
	TypeModuleEnabled     = "module.enabled"
	TypeModuleDisabled    = "module.disabled"
	TypeModuleError       = "module.error"
	TypeModuleLoadFailed  = "module.load_failed"
	TypeModuleUpgraded    = "module.upgraded"

	// Tenant lifecycle
	TypeTenantCreated   = "tenant.created"
	TypeTenantSuspended = "tenant.suspended"
	TypeTenantDeleted   = "tenant.deleted"

	// Auth events
	TypeAuthLogin  = "auth.login"
	TypeAuthLogout = "auth.logout"
	TypeAuthFailed = "auth.failed"

	// RBAC events
	TypeRBACRoleChanged = "rbac.role.changed"

	// Config events
	TypeConfigChanged = "config.changed"
)

// SubjectForTenant builds a NATS subject for tenant-scoped events.
// Format: ora.{tenant_id}.{event_type}
func SubjectForTenant(tenantID, eventType string) string {
	return "ora." + tenantID + "." + eventType
}

// SubjectForAll builds a NATS subject for wildcard subscriptions.
// Format: ora.*.{event_type}
func SubjectForAll(eventType string) string {
	return "ora.*." + eventType
}

// SubjectBroadcast returns the broadcast subject for system events.
func SubjectBroadcast() string {
	return "ora.system.>"
}
