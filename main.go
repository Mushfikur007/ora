// ORA ERP — single-command entry point.
//
// Start the entire ERP server (kernel + all addons) with:
//
//	go run . -c ora.conf
//
// Or build and run:
//
//	go build -o ora-bin .
//	./ora-bin -c ora.conf
//
// All addon modules are loaded in-process — no separate terminals needed.
// Logs from all modules are unified in a single terminal output.
package main

import (
	"flag"
	"fmt"
	"os"

	"ora-erp/kernel"
	"ora-erp/kernel/pkg/sdk"

	// ── Import addons ───────────────────────────────────────────
	// Each import triggers the addon's init() which calls sdk.Register().
	// To add a new addon, add one line here and restart.
	_ "ora-erp/addons/inventory"
	_ "ora-erp/addons/sales"
)

func main() {
	configPath := flag.String("c", "", "path to config file (YAML)")
	showVersion := flag.Bool("version", false, "print version and exit")
	listAddons := flag.Bool("list-addons", false, "list registered addon modules and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println("ORA ERP v0.1.0")
		os.Exit(0)
	}

	if *listAddons {
		modules := sdk.RegisteredModules()
		if len(modules) == 0 {
			fmt.Println("No addon modules registered.")
		} else {
			fmt.Printf("%-20s %-10s %s\n", "NAME", "VERSION", "DESCRIPTION")
			for _, m := range modules {
				manifest := m.Manifest()
				fmt.Printf("%-20s %-10s %s\n", manifest.Name, manifest.Version, manifest.Description)
			}
		}
		os.Exit(0)
	}

	// Load configuration.
	// Priority: env vars > config file values > defaults.
	if *configPath != "" {
		if err := kernel.LoadConfigFile(*configPath); err != nil {
			fmt.Fprintf(os.Stderr, "ERROR: failed to load config file: %v\n", err)
			os.Exit(1)
		}
	}
	cfg := kernel.LoadConfig()

	// Print startup banner.
	modules := sdk.RegisteredModules()
	fmt.Println("┌─────────────────────────────────────────────┐")
	fmt.Println("│              ORA ERP Server                 │")
	fmt.Println("├─────────────────────────────────────────────┤")
	fmt.Printf("│  Address:  %s:%-25d  │\n", cfg.Server.Host, cfg.Server.Port)
	fmt.Printf("│  Addons:   %-33d│\n", len(modules))
	for _, m := range modules {
		manifest := m.Manifest()
		fmt.Printf("│    ✓ %-20s v%-15s│\n", manifest.Name, manifest.Version)
	}
	fmt.Println("└─────────────────────────────────────────────┘")
	fmt.Println()

	// Create and start the kernel server with all registered addons.
	srv, err := kernel.NewServer(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: failed to start ORA ERP: %v\n", err)
		os.Exit(1)
	}

	if err := srv.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
		os.Exit(1)
	}
}
