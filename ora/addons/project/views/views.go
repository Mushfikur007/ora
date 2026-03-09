// Package views defines UI view definitions for the project module.
package views

import "ora-erp/kernel"

// Register adds all project view definitions to the view registry.
func Register(vr *kernel.ViewRegistry) {
	vr.Register(
		// ── Projects ────────────────────────────────────────────
		kernel.ViewDef{
			ID:       "project_project_list",
			Name:     "Projects",
			Model:    "project_projects",
			Module:   "project",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Sortable: true, Searchable: true},
					{Name: "partner_id", Label: "Customer", Type: "char", Searchable: true},
					{Name: "user_id", Label: "Project Manager", Type: "char", Searchable: true},
					{Name: "state", Label: "Status", Type: "selection", Sortable: true},
					{Name: "date_start", Label: "Start Date", Type: "date", Sortable: true},
					{Name: "date", Label: "End Date", Type: "date", Sortable: true},
					{Name: "task_count", Label: "Tasks", Type: "integer"},
				},
			},
		},
		kernel.ViewDef{
			ID:       "project_project_form",
			Name:     "Project",
			Model:    "project_projects",
			Module:   "project",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Required: true},
					{Name: "label_tasks", Label: "Task Label", Type: "char"},
					{Name: "partner_id", Label: "Customer", Type: "char"},
					{Name: "user_id", Label: "Project Manager", Type: "char"},
					{Name: "state", Label: "Status", Type: "selection"},
					{Name: "date_start", Label: "Start Date", Type: "date"},
					{Name: "date", Label: "End Date", Type: "date"},
					{Name: "privacy_visibility", Label: "Visibility", Type: "selection"},
					{Name: "description", Label: "Description", Type: "text"},
					{Name: "allow_subtasks", Label: "Sub-tasks", Type: "boolean"},
					{Name: "allow_milestones", Label: "Milestones", Type: "boolean"},
					{Name: "allow_timesheets", Label: "Timesheets", Type: "boolean"},
				},
			},
		},

		// ── Tasks ───────────────────────────────────────────────
		kernel.ViewDef{
			ID:       "project_task_list",
			Name:     "Tasks",
			Model:    "project_tasks",
			Module:   "project",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Title", Type: "char", Sortable: true, Searchable: true},
					{Name: "project_id", Label: "Project", Type: "char", Searchable: true},
					{Name: "stage_id", Label: "Stage", Type: "char", Searchable: true},
					{Name: "state", Label: "State", Type: "selection", Sortable: true},
					{Name: "priority", Label: "Priority", Type: "selection", Sortable: true},
					{Name: "date_deadline", Label: "Deadline", Type: "date", Sortable: true},
					{Name: "progress", Label: "Progress", Type: "decimal"},
				},
			},
		},
		kernel.ViewDef{
			ID:       "project_task_form",
			Name:     "Task",
			Model:    "project_tasks",
			Module:   "project",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Title", Type: "char", Required: true},
					{Name: "project_id", Label: "Project", Type: "char"},
					{Name: "stage_id", Label: "Stage", Type: "char"},
					{Name: "state", Label: "State", Type: "selection"},
					{Name: "priority", Label: "Priority", Type: "selection"},
					{Name: "kanban_state", Label: "Kanban State", Type: "selection"},
					{Name: "date_deadline", Label: "Deadline", Type: "date"},
					{Name: "planned_hours", Label: "Planned Hours", Type: "decimal"},
					{Name: "remaining_hours", Label: "Remaining Hours", Type: "decimal", Readonly: true},
					{Name: "effective_hours", Label: "Hours Spent", Type: "decimal", Readonly: true},
					{Name: "progress", Label: "Progress", Type: "decimal", Readonly: true},
					{Name: "description", Label: "Description", Type: "text"},
					{Name: "milestone_id", Label: "Milestone", Type: "char"},
				},
			},
		},
	)
}
