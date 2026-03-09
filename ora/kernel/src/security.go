package src

import (
	"context"
	"fmt"
	"sync"
)

// ── Access Control types ────────────────────────────────────────────

// AccessRule defines who can do what on a model.
type AccessRule struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Model      string `json:"model"`
	Module     string `json:"module"`
	Group      string `json:"group"` // admin, manager, user, public
	PermRead   bool   `json:"perm_read"`
	PermWrite  bool   `json:"perm_write"`
	PermCreate bool   `json:"perm_create"`
	PermUnlink bool   `json:"perm_unlink"`
}

// ── Access Rule Registry ────────────────────────────────────────────

// AccessRegistry stores access rules from all modules.
type AccessRegistry struct {
	mu    sync.RWMutex
	rules map[string][]AccessRule // keyed by model name
}

// NewAccessRegistry creates an empty access registry.
func NewAccessRegistry() *AccessRegistry {
	return &AccessRegistry{rules: make(map[string][]AccessRule)}
}

// Register adds access rules.
func (ar *AccessRegistry) Register(rules ...AccessRule) {
	ar.mu.Lock()
	defer ar.mu.Unlock()
	for _, r := range rules {
		ar.rules[r.Model] = append(ar.rules[r.Model], r)
	}
}

// Check verifies if a role has permission for an action on a model.
func (ar *AccessRegistry) Check(model, group, action string) bool {
	ar.mu.RLock()
	defer ar.mu.RUnlock()
	for _, r := range ar.rules[model] {
		if r.Group == group || r.Group == "public" {
			switch action {
			case "read":
				if r.PermRead {
					return true
				}
			case "write":
				if r.PermWrite {
					return true
				}
			case "create":
				if r.PermCreate {
					return true
				}
			case "unlink", "delete":
				if r.PermUnlink {
					return true
				}
			}
		}
	}
	// Admins always have access.
	if group == "admin" {
		return true
	}
	return false
}

// GetByModel returns all access rules for a model.
func (ar *AccessRegistry) GetByModel(model string) []AccessRule {
	ar.mu.RLock()
	defer ar.mu.RUnlock()
	return ar.rules[model]
}

// All returns all registered access rules.
func (ar *AccessRegistry) All() []AccessRule {
	ar.mu.RLock()
	defer ar.mu.RUnlock()
	var all []AccessRule
	for _, rs := range ar.rules {
		all = append(all, rs...)
	}
	return all
}

// ── Persistence ─────────────────────────────────────────────────────

// SeedAccessRules inserts access rules into the database if they don't exist.
func SeedAccessRules(ctx context.Context, db *DB, rules []AccessRule) error {
	for _, r := range rules {
		_, err := db.Exec(ctx,
			`INSERT INTO access_rules (id, name, model, module, group_name, perm_read, perm_write, perm_create, perm_unlink)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			 ON CONFLICT (id) DO NOTHING`,
			r.ID, r.Name, r.Model, r.Module, r.Group,
			r.PermRead, r.PermWrite, r.PermCreate, r.PermUnlink,
		)
		if err != nil {
			return fmt.Errorf("seed access rule %s: %w", r.ID, err)
		}
	}
	return nil
}

// CreateAccessRulesTable creates the access_rules table if it doesn't exist.
func CreateAccessRulesTable(ctx context.Context, db *DB) error {
	_, err := db.Exec(ctx, `CREATE TABLE IF NOT EXISTS access_rules (
		id          STRING PRIMARY KEY,
		name        STRING NOT NULL,
		model       STRING NOT NULL,
		module      STRING NOT NULL,
		group_name  STRING NOT NULL,
		perm_read   BOOL NOT NULL DEFAULT false,
		perm_write  BOOL NOT NULL DEFAULT false,
		perm_create BOOL NOT NULL DEFAULT false,
		perm_unlink BOOL NOT NULL DEFAULT false,
		created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
	)`)
	return err
}
