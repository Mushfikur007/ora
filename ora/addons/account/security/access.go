package security

import "ora-erp/kernel"

// tables lists every model managed by the account module.
var tables = []string{
	"account_journals",
	"account_accounts",
	"account_moves",
	"account_move_lines",
	"account_payments",
	"account_taxes",
	"account_fiscal_positions",
	"account_bank_statements",
	"account_bank_statement_lines",
	"account_reconcile_models",
	"account_payment_terms",
}

// Register adds access rules for every account table to the registry.
func Register(ar *kernel.AccessRegistry) {
	var rules []kernel.AccessRule
	for _, t := range tables {
		rules = append(rules,
			kernel.AccessRule{
				ID: "access_" + t + "_admin", Name: t + " Admin Full Access",
				Model: t, Module: "account", Group: "admin",
				PermRead: true, PermWrite: true, PermCreate: true, PermUnlink: true,
			},
			kernel.AccessRule{
				ID: "access_" + t + "_manager", Name: t + " Manager Access",
				Model: t, Module: "account", Group: "manager",
				PermRead: true, PermWrite: true, PermCreate: true, PermUnlink: false,
			},
			kernel.AccessRule{
				ID: "access_" + t + "_user", Name: t + " User Read Access",
				Model: t, Module: "account", Group: "user",
				PermRead: true, PermWrite: false, PermCreate: false, PermUnlink: false,
			},
		)
	}
	ar.Register(rules...)
}
