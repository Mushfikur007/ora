// Package security defines access rules for the payroll module.
package security

import "ora-erp/kernel"

// Register adds all payroll access rules to the access registry.
func Register(ar *kernel.AccessRegistry) {
	tables := []string{
		"payroll_payslips",
		"payroll_payslip_runs",
		"payroll_structures",
		"payroll_structure_types",
		"payroll_salary_rules",
		"payroll_rule_categories",
		"payroll_contributions",
		"payroll_work_entry_types",
	}
	for _, table := range tables {
		ar.Register(
			kernel.AccessRule{
				ID:         "access_" + table + "_admin",
				Name:       table + " admin full access",
				Model:      table,
				Module:     "payroll",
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
				Module:     "payroll",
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
				Module:     "payroll",
				Group:      "user",
				PermRead:   true,
				PermWrite:  false,
				PermCreate: false,
				PermUnlink: false,
			},
		)
	}
}
