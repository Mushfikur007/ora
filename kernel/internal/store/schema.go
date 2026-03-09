// Package schema defines Redis key naming conventions for the ORA kernel.
//
// Convention: {domain}:{scope}:{identifier}:{sub}
// All tenant-scoped keys embed the tenant ID.
// Module-scoped keys additionally embed the module name.
package store

import "fmt"

// ──────────────────────────── Tenant keys ────────────────────────────

func KeyTenant(tenantID string) string          { return "tenant:" + tenantID }
func KeyTenantDomain(domain string) string      { return "tenant:domain:" + domain }
func KeyTenantIndex() string                    { return "tenant:idx" }

// ──────────────────────────── Auth keys ──────────────────────────────

func KeyUser(userID string) string                        { return "auth:user:" + userID }
func KeyUserByEmail(email string) string                  { return "auth:email:" + email }
func KeySession(sessionID string) string                  { return "auth:session:" + sessionID }
func KeyRefreshToken(tokenHash string) string             { return "auth:refresh:" + tokenHash }
func KeyBlacklist(jti string) string                      { return "auth:blacklist:" + jti }
func KeyTenantUsers(tenantID string) string               { return "auth:user:tenant:" + tenantID }
func KeyLoginAttempts(email string) string                { return "auth:attempts:" + email }

// ──────────────────────────── RBAC keys ──────────────────────────────

func KeyRole(tenantID, roleID string) string              { return fmt.Sprintf("rbac:role:%s:%s", tenantID, roleID) }
func KeyRolePerms(tenantID, roleID string) string         { return fmt.Sprintf("rbac:role:perms:%s:%s", tenantID, roleID) }
func KeyUserRoles(tenantID, userID string) string         { return fmt.Sprintf("rbac:user:roles:%s:%s", tenantID, userID) }
func KeyTenantRoles(tenantID string) string               { return "rbac:roles:" + tenantID }

// ──────────────────────────── Module keys ────────────────────────────

func KeyModuleManifest(name, version string) string       { return fmt.Sprintf("mod:manifest:%s:%s", name, version) }
func KeyModuleVersions(name string) string                { return "mod:versions:" + name }
func KeyModulesInstalled(tenantID string) string           { return "mod:installed:" + tenantID }
func KeyModuleInstance(tenantID, name string) string       { return fmt.Sprintf("mod:instance:%s:%s", tenantID, name) }
func KeyModuleConfig(tenantID, name string) string        { return fmt.Sprintf("mod:config:%s:%s", tenantID, name) }
func KeyModuleDeps(name, version string) string           { return fmt.Sprintf("mod:deps:%s:%s", name, version) }
func KeyModuleData(tenantID, module, key string) string   { return fmt.Sprintf("mod:data:%s:%s:%s", tenantID, module, key) }

// ──────────────────────────── Gateway keys ───────────────────────────

func KeyGatewayRoutes(tenantID string) string             { return "gw:routes:" + tenantID }
func KeyRateLimit(tenantID, endpointHash string) string   { return fmt.Sprintf("gw:rl:%s:%s", tenantID, endpointHash) }

// ──────────────────────────── Config keys ────────────────────────────

func KeyConfigGlobal() string                             { return "config:global" }
func KeyConfigTenant(tenantID string) string              { return "config:tenant:" + tenantID }
func KeyConfigModule(tenantID, module string) string      { return fmt.Sprintf("config:module:%s:%s", tenantID, module) }

// ──────────────────────────── Event keys ─────────────────────────────

func KeyEventSubs(eventType string) string                { return "event:subs:" + eventType }
func KeyEventDLQ(eventID string) string                   { return "event:dlq:" + eventID }
