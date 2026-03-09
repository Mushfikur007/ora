// Package kernel provides the public API for starting the ORA ERP server.
//
// CockroachDB (raw SQL) is the primary data store.
// Redis is used only as a cache layer.
// NATS + MessagePack for binary event serialization.
// Chi router for HTTP routing.
// Static module loading — no reflection.
//
// Usage:
//
//	import "ora-erp/kernel"
//
//	func main() {
//	    kernel.LoadConfigFile("ora.conf")
//	    cfg := kernel.LoadConfig()
//	    srv, _ := kernel.NewServer(cfg)
//	    srv.RegisterModules(myModule1, myModule2)
//	    srv.Run()
//	}
package kernel

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	k "ora-erp/kernel/src"
)

// Re-export core types so addons only import "ora-erp/kernel".
type (
	Config         = k.Config
	Server         = k.Server
	Module         = k.Module
	ModuleServices = k.ModuleServices
	DB             = k.DB
	Cache          = k.Cache
	EventBus       = k.EventBus
	Event          = k.Event
	EventHandler   = k.EventHandler
	Auth           = k.Auth
	Claims         = k.Claims
	Permission     = k.Permission
	CRUD           = k.CRUD
	ViewDef        = k.ViewDef
	ViewArch       = k.ViewArch
	ViewField      = k.ViewField
	ViewFilter     = k.ViewFilter
	ViewAction     = k.ViewAction
	ViewRegistry   = k.ViewRegistry
	MenuDef        = k.MenuDef
	MenuRegistry   = k.MenuRegistry
	AccessRule     = k.AccessRule
	AccessRegistry = k.AccessRegistry
)

// Re-export functions.
var (
	LoadConfig             = k.LoadConfig
	NewServer              = k.NewServer
	AuthMiddleware         = k.AuthMiddleware
	RequireRole            = k.RequireRole
	ClaimsFromContext      = k.ClaimsFromContext
	MarshalPayload         = k.MarshalPayload
	UnmarshalPayload       = k.UnmarshalPayload
	EnsureModuleRegistered = k.EnsureModuleRegistered
	NewCRUD                = k.NewCRUD
	BuildInsert            = k.BuildInsert
	BuildUpdate            = k.BuildUpdate
	JSON                   = k.JSON
	JSONERR                = k.JSONERR
	SeedAccessRules        = k.SeedAccessRules
)

// Re-export errors.
var (
	ErrInvalidCredentials = k.ErrInvalidCredentials
	ErrUserNotFound       = k.ErrUserNotFound
	ErrUserInactive       = k.ErrUserInactive
	ErrTokenExpired       = k.ErrTokenExpired
	ErrTokenInvalid       = k.ErrTokenInvalid
	ErrForbidden          = k.ErrForbidden
)

// LoadConfigFile reads a .env-style config file and sets environment
// variables before LoadConfig() is called.
//
// File format (one per line, blank lines and # comments are ignored):
//
//	ORA_HOST=0.0.0.0
//	ORA_PORT=8080
//	ORA_DB_HOST=localhost
//	ORA_DB_PORT=26257
//	ORA_DB_NAME=ora
//	ORA_REDIS_ADDR=localhost:6379
//	ORA_NATS_URL=nats://localhost:4222
//	ORA_JWT_SECRET=my-secret
//	ORA_LOG_LEVEL=info
func LoadConfigFile(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open config file: %w", err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())

		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return fmt.Errorf("config line %d: expected KEY=VALUE, got %q", lineNo, line)
		}

		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)

		// Strip surrounding quotes.
		if len(value) >= 2 {
			if (value[0] == '"' && value[len(value)-1] == '"') ||
				(value[0] == '\'' && value[len(value)-1] == '\'') {
				value = value[1 : len(value)-1]
			}
		}

		// Env vars take precedence over file values.
		if os.Getenv(key) == "" {
			os.Setenv(key, value)
		}
	}

	return scanner.Err()
}
