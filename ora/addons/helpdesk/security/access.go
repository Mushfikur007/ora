// Package security defines access rules for the helpdesk module.
package security

import "ora-erp/kernel"

// Register adds all helpdesk access rules to the access registry.
func Register(ar *kernel.AccessRegistry) {
	tables := []string{
		"helpdesk_teams",
		"helpdesk_stages",
		"helpdesk_ticket_types",
		"helpdesk_tickets",
		"helpdesk_sla",
	}

	for _, table := range tables {
		ar.Register(
			kernel.AccessRule{
				ID: "access_" + table + "_admin", Name: table + " admin access",
				Model: table, Module: "helpdesk", Group: "admin",
				PermRead: true, PermWrite: true, PermCreate: true, PermUnlink: true,
			},
			kernel.AccessRule{
				ID: "access_" + table + "_manager", Name: table + " manager access",
				Model: table, Module: "helpdesk", Group: "manager",
				PermRead: true, PermWrite: true, PermCreate: true, PermUnlink: false,
			},
			kernel.AccessRule{
				ID: "access_" + table + "_user", Name: table + " user access",
				Model: table, Module: "helpdesk", Group: "user",
				PermRead: true, PermWrite: false, PermCreate: false, PermUnlink: false,
			},
		)
	}
}
