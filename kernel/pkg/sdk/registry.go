package sdk

import (
	"fmt"
	"sync"
)

// ──────────────────────── Global Module Registry ─────────────────
//
// Modules register themselves from init() functions so the kernel
// can discover them automatically—no separate install step required.
//
// Usage in an addon:
//
//	package inventory
//
//	import "ora-erp/kernel/pkg/sdk"
//
//	func init() {
//	    sdk.Register(&InventoryModule{})
//	}

var (
	registryMu sync.Mutex
	registry   []Module
)

// Register adds a module to the global registry.
// Typically called from an addon package's init() function.
func Register(mod Module) {
	registryMu.Lock()
	defer registryMu.Unlock()

	name := mod.Manifest().Name
	for _, existing := range registry {
		if existing.Manifest().Name == name {
			panic(fmt.Sprintf("sdk: module %q already registered", name))
		}
	}

	registry = append(registry, mod)
}

// RegisteredModules returns all globally registered modules.
func RegisteredModules() []Module {
	registryMu.Lock()
	defer registryMu.Unlock()
	out := make([]Module, len(registry))
	copy(out, registry)
	return out
}

// ClearRegistry removes all registered modules (used in tests only).
func ClearRegistry() {
	registryMu.Lock()
	defer registryMu.Unlock()
	registry = nil
}
