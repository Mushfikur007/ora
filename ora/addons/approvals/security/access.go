// Package security defines access rules for the approvals module.
package security

import "ora-erp/kernel"

// Register adds all approvals access rules to the access registry.
func Register(ar *kernel.AccessRegistry) {
	tables := []string{
		"approval_categories",
		"approval_requests",
		"approval_approvers",
		"approval_product_lines",
	}

	for _, table := range tables {
		ar.Register(
			kernel.AccessRule{
				ID: "access_" + table + "_admin", Name: table + " admin access",
				Model: table, Module: "approvals", Group: "admin",
				PermRead: true, PermWrite: true, PermCreate: true, PermUnlink: true,
			},
			kernel.AccessRule{
				ID: "access_" + table + "_manager", Name: table + " manager access",
				Model: table, Module: "approvals", Group: "manager",
				PermRead: true, PermWrite: true, PermCreate: true, PermUnlink: false,
			},
			kernel.AccessRule{
				ID: "access_" + table + "_user", Name: table + " user access",
				Model: table, Module: "approvals", Group: "user",
				PermRead: true, PermWrite: false, PermCreate: false, PermUnlink: false,
			},
		)
	}
}
