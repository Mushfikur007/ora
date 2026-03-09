// ORA ERP — single-command entry point.
//
// Start the entire ERP server (kernel + all addons) with:
//
//	go run . -c ora.conf
//
// CockroachDB (raw SQL), Redis (cache), NATS (MessagePack events), Chi router.
// Static module loading — no reflection, no init() magic.
package main

import (
	"flag"
	"fmt"
	"os"

	"ora-erp/kernel"

	// ── Static addon imports ────────────────────────────────────
	"ora-erp/addons/account"
	"ora-erp/addons/approvals"
	"ora-erp/addons/attendance"
	"ora-erp/addons/calendar"
	"ora-erp/addons/contacts"
	"ora-erp/addons/crm"
	"ora-erp/addons/documents"
	"ora-erp/addons/ecommerce"
	"ora-erp/addons/event"
	"ora-erp/addons/expense"
	"ora-erp/addons/fleet"
	"ora-erp/addons/helpdesk"
	"ora-erp/addons/hr"
	"ora-erp/addons/leave"
	"ora-erp/addons/lunch"
	"ora-erp/addons/mail"
	"ora-erp/addons/maintenance"
	"ora-erp/addons/mrp"
	"ora-erp/addons/planning"
	"ora-erp/addons/pos"
	"ora-erp/addons/project"
	"ora-erp/addons/purchase"
	"ora-erp/addons/payroll"
	"ora-erp/addons/quality"
	"ora-erp/addons/recruitment"
	"ora-erp/addons/repair"
	"ora-erp/addons/sale"
	"ora-erp/addons/sign"
	"ora-erp/addons/stock"
	"ora-erp/addons/survey"
	"ora-erp/addons/website"
)

func main() {
	configPath := flag.String("c", "", "path to config file (.env style)")
	showVersion := flag.Bool("version", false, "print version and exit")
	listAddons := flag.Bool("list-addons", false, "list registered addon modules and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println("ORA ERP v0.2.0")
		os.Exit(0)
	}

	// All modules are registered statically — no reflection.
	modules := []kernel.Module{
		account.New(),
		approvals.New(),
		attendance.New(),
		calendar.New(),
		contacts.New(),
		crm.New(),
		documents.New(),
		ecommerce.New(),
		event.New(),
		expense.New(),
		fleet.New(),
		helpdesk.New(),
		hr.New(),
		leave.New(),
		lunch.New(),
		mail.New(),
		maintenance.New(),
		mrp.New(),
		planning.New(),
		pos.New(),
		project.New(),
		purchase.New(),
		payroll.New(),
		quality.New(),
		recruitment.New(),
		repair.New(),
		sale.New(),
		sign.New(),
		stock.New(),
		survey.New(),
		website.New(),
	}

	if *listAddons {
		fmt.Printf("%-20s %s\n", "NAME", "DESCRIPTION")
		for _, m := range modules {
			fmt.Printf("%-20s %s\n", m.Name(), "addon module")
		}
		os.Exit(0)
	}

	// Load configuration.
	if *configPath != "" {
		if err := kernel.LoadConfigFile(*configPath); err != nil {
			fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
			os.Exit(1)
		}
	}
	cfg := kernel.LoadConfig()

	// Print startup banner.
	fmt.Println("┌─────────────────────────────────────────────┐")
	fmt.Println("│              ORA ERP Server                 │")
	fmt.Println("├─────────────────────────────────────────────┤")
	fmt.Printf("│  Address:  %s:%-25d│\n", cfg.Server.Host, cfg.Server.Port)
	fmt.Printf("│  Database: CockroachDB (raw SQL)            │\n")
	fmt.Printf("│  Cache:    Redis                            │\n")
	fmt.Printf("│  Events:   NATS + MessagePack               │\n")
	fmt.Printf("│  Router:   Chi                              │\n")
	fmt.Printf("│  Modules:  %-33d│\n", len(modules))
	for _, m := range modules {
		fmt.Printf("│    ✓ %-38s│\n", m.Name())
	}
	fmt.Println("└─────────────────────────────────────────────┘")
	fmt.Println()

	// Create the kernel server.
	srv, err := kernel.NewServer(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: failed to start ORA ERP: %v\n", err)
		os.Exit(1)
	}

	// Register all addon modules statically.
	srv.RegisterModules(modules...)

	// Start the server (blocks until shutdown signal).
	if err := srv.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
		os.Exit(1)
	}
}
