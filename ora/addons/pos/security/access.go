// Package security defines access rules for the pos module.
package security

import "ora-erp/kernel"

// Register adds all pos access rules to the access registry.
func Register(ar *kernel.AccessRegistry) {
	tables := []string{
		"pos_configs",
		"pos_sessions",
		"pos_orders",
		"pos_order_lines",
		"pos_payments",
		"pos_payment_methods",
		"pos_categories",
	}
	for _, table := range tables {
		ar.Register(
			kernel.AccessRule{
				ID:         "access_" + table + "_admin",
				Name:       table + " admin full access",
				Model:      table,
				Module:     "pos",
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
				Module:     "pos",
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
				Module:     "pos",
				Group:      "user",
				PermRead:   true,
				PermWrite:  false,
				PermCreate: false,
				PermUnlink: false,
			},
		)
	}
}
