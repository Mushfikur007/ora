package module

import (
	"log/slog"
)

// SandboxConfig defines resource limits for a module.
type SandboxConfig struct {
	CPULimit    string `json:"cpu_limit"`    // e.g. "500m" (millicores)
	MemoryLimit string `json:"memory_limit"` // e.g. "256Mi"
	MaxConns    int    `json:"max_conns"`    // max outbound connections
	AllowedHosts []string `json:"allowed_hosts"` // network allow-list
	ReadOnlyFS  bool   `json:"read_only_fs"` // immutable filesystem
}

// Sandbox enforces resource limits and isolation for modules.
// In production, this delegates to Kubernetes resource quotas and network policies.
type Sandbox struct {
	logger  *slog.Logger
	defaults SandboxConfig
}

// NewSandbox creates a module Sandbox with default limits.
func NewSandbox(logger *slog.Logger) *Sandbox {
	return &Sandbox{
		logger: logger,
		defaults: SandboxConfig{
			CPULimit:    "500m",
			MemoryLimit: "256Mi",
			MaxConns:    100,
			AllowedHosts: []string{
				"kernel",    // Can reach the kernel API
				"redis",     // Can reach Redis through SDK
				"nats",      // Can reach NATS through SDK
			},
			ReadOnlyFS: true,
		},
	}
}

// DefaultConfig returns the default sandbox configuration.
func (s *Sandbox) DefaultConfig() SandboxConfig {
	return s.defaults
}

// ApplyLimits configures resource limits for a module container.
// In a real implementation, this would:
//   - Set Kubernetes ResourceQuota/LimitRange for the module's namespace
//   - Create NetworkPolicy to restrict egress
//   - Set SecurityContext for the pod
//
// This skeleton logs the intended limits.
func (s *Sandbox) ApplyLimits(moduleName string, cfg SandboxConfig) error {
	s.logger.Info("applying sandbox limits",
		"module", moduleName,
		"cpu", cfg.CPULimit,
		"memory", cfg.MemoryLimit,
		"max_conns", cfg.MaxConns,
		"read_only_fs", cfg.ReadOnlyFS,
		"allowed_hosts", cfg.AllowedHosts,
	)

	// Production implementation:
	//
	// 1. Kubernetes:
	//   - Apply ResourceQuota to module namespace
	//   - Apply LimitRange
	//   - Apply NetworkPolicy:
	//       egress only to allowed_hosts
	//       ingress only from kernel gateway
	//   - Set PodSecurityContext:
	//       readOnlyRootFilesystem: cfg.ReadOnlyFS
	//       runAsNonRoot: true
	//
	// 2. Docker (standalone):
	//   - Set --cpu and --memory flags
	//   - Use --network to isolate
	//   - Use --read-only for filesystem

	return nil
}

// RemoveLimits tears down sandbox resources for a module.
func (s *Sandbox) RemoveLimits(moduleName string) error {
	s.logger.Info("removing sandbox limits", "module", moduleName)
	return nil
}

// ValidateModuleRequest checks if a module request respects sandbox constraints.
// This is called by the gateway before proxying to a module.
func (s *Sandbox) ValidateModuleRequest(moduleName string, targetHost string, cfg SandboxConfig) bool {
	for _, allowed := range cfg.AllowedHosts {
		if targetHost == allowed {
			return true
		}
	}
	s.logger.Warn("sandbox violation: module attempted to reach unauthorized host",
		"module", moduleName,
		"target", targetHost,
	)
	return false
}
