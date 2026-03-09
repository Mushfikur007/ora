// Package security defines access rules for the maintenance module.
package security

import "ora-erp/kernel"

// Register adds all maintenance access rules to the access registry.
func Register(ar *kernel.AccessRegistry) {
	tables := []string{
		"maintenance_equipment_categories",
		"maintenance_equipment",
		"maintenance_stages",
		"maintenance_requests",
	}

	for _, table := range tables {
		ar.Register(
			kernel.AccessRule{
				ID: "access_" + table + "_admin", Name: table + " admin access",
				Model: table, Module: "maintenance", Group: "admin",
				PermRead: true, PermWrite: true, PermCreate: true, PermUnlink: true,
			},
			kernel.AccessRule{
				ID: "access_" + table + "_manager", Name: table + " manager access",
				Model: table, Module: "maintenance", Group: "manager",
				PermRead: true, PermWrite: true, PermCreate: true, PermUnlink: false,
			},
			kernel.AccessRule{
				ID: "access_" + table + "_user", Name: table + " user access",
				Model: table, Module: "maintenance", Group: "user",
				PermRead: true, PermWrite: false, PermCreate: false, PermUnlink: false,
			},
		)
	}
}
