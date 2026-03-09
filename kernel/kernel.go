// Package kernel provides the public API for starting the ORA ERP server.
//
// All internal subsystems (auth, RBAC, gateway, event bus, etc.) are
// wired together here and exposed through a clean, minimal surface.
//
// Usage from the project root:
//
//	import "ora-erp/kernel"
//
//	func main() {
//	    kernel.LoadConfigFile("ora.conf")
//	    cfg := kernel.LoadConfig()
//	    srv, _ := kernel.NewServer(cfg)
//	    srv.Run()
//	}
package kernel

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"ora-erp/kernel/internal/config"
	"ora-erp/kernel/internal/server"
)

// Config is the kernel configuration.
// Re-exported so callers outside the kernel module can use it.
type Config = config.Kernel

// Server is the ORA kernel HTTP server.
type Server = server.Server

// LoadConfig reads configuration from environment variables with defaults.
// Call LoadConfigFile() first if you want to apply a config file.
func LoadConfig() *Config {
	return config.Load()
}

// NewServer creates a fully wired kernel server.
func NewServer(cfg *Config) (*Server, error) {
	return server.New(cfg)
}

// LoadConfigFile reads a .env-style config file and sets environment
// variables before config.Load() is called.
//
// File format (one per line, blank lines and # comments are ignored):
//
//	# ORA ERP Configuration
//	ORA_HOST=0.0.0.0
//	ORA_PORT=8080
//	ORA_REDIS_ADDRS=localhost:6379
//	ORA_NATS_URL=nats://localhost:4222
//	ORA_JWT_SECRET=my-secret
//	ORA_LOG_LEVEL=info
//	ORA_LOG_FORMAT=text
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

		// Skip empty lines and comments.
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return fmt.Errorf("config file line %d: expected KEY=VALUE, got %q", lineNo, line)
		}

		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)

		// Strip surrounding quotes (single or double).
		if len(value) >= 2 {
			if (value[0] == '"' && value[len(value)-1] == '"') ||
				(value[0] == '\'' && value[len(value)-1] == '\'') {
				value = value[1 : len(value)-1]
			}
		}

		// Only set if not already defined (env vars take precedence).
		if os.Getenv(key) == "" {
			os.Setenv(key, value)
		}
	}

	return scanner.Err()
}
