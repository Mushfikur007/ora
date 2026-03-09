// Package security defines access rules for the recruitment module.
package security

import "ora-erp/kernel"

// Register adds all recruitment access rules to the access registry.
func Register(ar *kernel.AccessRegistry) {
	tables := []string{
		"hr_applicants",
		"hr_recruitment_stages",
		"hr_applicant_categories",
		"hr_recruitment_sources",
		"hr_recruitment_degrees",
	}
	for _, table := range tables {
		ar.Register(
			kernel.AccessRule{
				ID:         "access_" + table + "_admin",
				Name:       table + " admin full access",
				Model:      table,
				Module:     "recruitment",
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
				Module:     "recruitment",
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
				Module:     "recruitment",
				Group:      "user",
				PermRead:   true,
				PermWrite:  false,
				PermCreate: false,
				PermUnlink: false,
			},
		)
	}
}
