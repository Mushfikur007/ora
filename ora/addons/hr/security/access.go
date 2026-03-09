// Package security defines access rules for the hr module.
package security

import "ora-erp/kernel"

// Register adds all hr access rules to the access registry.
func Register(ar *kernel.AccessRegistry) {
	tables := []string{
		"hr_employees",
		"hr_departments",
		"hr_jobs",
		"hr_work_locations",
		"hr_contracts",
		"hr_skill_types",
		"hr_skills",
		"hr_skill_levels",
		"hr_employee_skills",
		"hr_plans",
		"hr_departure_reasons",
	}
	for _, table := range tables {
		ar.Register(
			kernel.AccessRule{
				ID:         "access_" + table + "_admin",
				Name:       table + " admin full access",
				Model:      table,
				Module:     "hr",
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
				Module:     "hr",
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
				Module:     "hr",
				Group:      "user",
				PermRead:   true,
				PermWrite:  false,
				PermCreate: false,
				PermUnlink: false,
			},
		)
	}
}
