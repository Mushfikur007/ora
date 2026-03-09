// Package security defines access rules for the leave module.
package security

import "ora-erp/kernel"

// Register adds all leave access rules to the access registry.
func Register(ar *kernel.AccessRegistry) {
	tables := []string{
		"hr_leaves",
		"hr_leave_allocations",
		"hr_leave_types",
		"hr_leave_accrual_plans",
	}
	for _, table := range tables {
		ar.Register(
			kernel.AccessRule{
				ID:         "access_" + table + "_admin",
				Name:       table + " admin full access",
				Model:      table,
				Module:     "leave",
				Group:      "admin",
				PermRead:   true,
				PermWrite:  true,
				PermCreate: true,
				PermUnlink: true,
			},
			kernel.AccessRule{
				ID:         "access_" + table + "_manager",
				Name:       table + " manager access",
				Model:      table,
				Module:     "leave",
				Group:      "manager",
				PermRead:   true,
				PermWrite:  true,
				PermCreate: true,
				PermUnlink: false,
			},
			kernel.AccessRule{
				ID:         "access_" + table + "_user",
				Name:       table + " user read access",
				Model:      table,
				Module:     "leave",
				Group:      "user",
				PermRead:   true,
				PermWrite:  false,
				PermCreate: false,
				PermUnlink: false,
			},
		)
	}
}
