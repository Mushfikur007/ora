// ORA ERP Kernel — entry point.
//
// The kernel provides infrastructure services only:
// auth, RBAC, module lifecycle, API gateway, event bus,
// config management, observability, and multi-tenant support.
// All business logic lives in external modules loaded through the SDK.
package main

import (
	"fmt"
	"os"

	"ora-erp/kernel/internal/config"
	"ora-erp/kernel/internal/server"
)

func main() {
	cfg := config.Load()

	srv, err := server.New(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "kernel init failed: %v\n", err)
		os.Exit(1)
	}

	if err := srv.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "kernel error: %v\n", err)
		os.Exit(1)
	}
}
