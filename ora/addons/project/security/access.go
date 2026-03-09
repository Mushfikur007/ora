// Package security defines access rules for the project module.
package security

import "ora-erp/kernel"

// Register adds all project access rules to the access registry.
func Register(ar *kernel.AccessRegistry) {
	tables := []string{
		"project_projects",
		"project_tasks",
		"project_task_stages",
		"project_milestones",
		"project_updates",
		"project_tags",
	}
	for _, table := range tables {
		ar.Register(
			kernel.AccessRule{
				ID:         "access_" + table + "_admin",
				Name:       table + " admin full access",
				Model:      table,
				Module:     "project",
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
				Module:     "project",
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
				Module:     "project",
				Group:      "user",
				PermRead:   true,
				PermWrite:  false,
				PermCreate: false,
				PermUnlink: false,
			},
		)
	}
}
