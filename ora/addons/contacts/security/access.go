// Package security defines access rules for the contacts module.
package security

import "ora-erp/kernel"

// Register adds all contacts access rules to the access registry.
func Register(ar *kernel.AccessRegistry) {
	tables := []string{
		"res_partners",
		"res_partner_addresses",
		"res_partner_banks",
		"res_partner_categories",
		"res_partner_titles",
		"res_partner_industries",
		"res_banks",
		"res_countries",
		"res_country_states",
		"res_currencies",
	}
	for _, table := range tables {
		ar.Register(
			kernel.AccessRule{
				ID:         "access_" + table + "_admin",
				Name:       table + " admin full access",
				Model:      table,
				Module:     "contacts",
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
				Module:     "contacts",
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
				Module:     "contacts",
				Group:      "user",
				PermRead:   true,
				PermWrite:  false,
				PermCreate: false,
				PermUnlink: false,
			},
		)
	}
}
