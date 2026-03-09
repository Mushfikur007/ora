// Package security defines access rules for the repair module.
package security

import "ora-erp/kernel"

// Register adds all repair access rules to the access registry.
func Register(ar *kernel.AccessRegistry) {
	tables := []string{
		"repair_orders",
		"repair_order_lines",
		"repair_tags",
	}

	for _, table := range tables {
		ar.Register(
			kernel.AccessRule{
				ID: "access_" + table + "_admin", Name: table + " admin access",
				Model: table, Module: "repair", Group: "admin",
				PermRead: true, PermWrite: true, PermCreate: true, PermUnlink: true,
			},
			kernel.AccessRule{
				ID: "access_" + table + "_manager", Name: table + " manager access",
				Model: table, Module: "repair", Group: "manager",
				PermRead: true, PermWrite: true, PermCreate: true, PermUnlink: false,
			},
			kernel.AccessRule{
				ID: "access_" + table + "_user", Name: table + " user access",
				Model: table, Module: "repair", Group: "user",
				PermRead: true, PermWrite: false, PermCreate: false, PermUnlink: false,
			},
		)
	}
}
