// Package security defines access rules for the quality module.
package security

import "ora-erp/kernel"

// Register adds all quality access rules to the access registry.
func Register(ar *kernel.AccessRegistry) {
	tables := []string{
		"quality_points",
		"quality_checks",
		"quality_alert_stages",
		"quality_alert_teams",
		"quality_alerts",
	}

	for _, table := range tables {
		ar.Register(
			kernel.AccessRule{
				ID: "access_" + table + "_admin", Name: table + " admin access",
				Model: table, Module: "quality", Group: "admin",
				PermRead: true, PermWrite: true, PermCreate: true, PermUnlink: true,
			},
			kernel.AccessRule{
				ID: "access_" + table + "_manager", Name: table + " manager access",
				Model: table, Module: "quality", Group: "manager",
				PermRead: true, PermWrite: true, PermCreate: true, PermUnlink: false,
			},
			kernel.AccessRule{
				ID: "access_" + table + "_user", Name: table + " user access",
				Model: table, Module: "quality", Group: "user",
				PermRead: true, PermWrite: false, PermCreate: false, PermUnlink: false,
			},
		)
	}
}
