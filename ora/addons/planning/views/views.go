// Package views defines UI view definitions for the planning module.
package views

import "ora-erp/kernel"

// Register adds all planning view definitions to the view registry.
func Register(vr *kernel.ViewRegistry) {
	vr.Register(
		// ── Planning Slots ──────────────────────────────────────
		kernel.ViewDef{
			ID:       "planning_slot_list",
			Name:     "Planning Slots",
			Model:    "planning_slots",
			Module:   "planning",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Sortable: true, Searchable: true},
					{Name: "employee_id", Label: "Employee", Type: "char", Searchable: true},
					{Name: "role_id", Label: "Role", Type: "char", Searchable: true},
					{Name: "start_datetime", Label: "Start", Type: "datetime", Sortable: true},
					{Name: "end_datetime", Label: "End", Type: "datetime", Sortable: true},
					{Name: "state", Label: "Status", Type: "selection", Sortable: true},
					{Name: "allocated_hours", Label: "Allocated Hours", Type: "decimal"},
				},
			},
		},
		kernel.ViewDef{
			ID:       "planning_slot_form",
			Name:     "Planning Slot",
			Model:    "planning_slots",
			Module:   "planning",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char"},
					{Name: "employee_id", Label: "Employee", Type: "char"},
					{Name: "role_id", Label: "Role", Type: "char"},
					{Name: "start_datetime", Label: "Start", Type: "datetime", Required: true},
					{Name: "end_datetime", Label: "End", Type: "datetime", Required: true},
					{Name: "allocated_hours", Label: "Allocated Hours", Type: "decimal"},
					{Name: "allocated_percentage", Label: "Allocated %", Type: "decimal"},
					{Name: "state", Label: "Status", Type: "selection"},
					{Name: "note", Label: "Note", Type: "text"},
					{Name: "repeat", Label: "Repeat", Type: "boolean"},
					{Name: "repeat_interval", Label: "Repeat Interval", Type: "integer"},
					{Name: "repeat_type", Label: "Repeat Type", Type: "selection"},
				},
			},
		},

		// ── Planning Roles ──────────────────────────────────────
		kernel.ViewDef{
			ID:       "planning_role_list",
			Name:     "Planning Roles",
			Model:    "planning_roles",
			Module:   "planning",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Sortable: true, Searchable: true},
					{Name: "color", Label: "Color", Type: "integer"},
					{Name: "sequence", Label: "Sequence", Type: "integer", Sortable: true},
				},
			},
		},
		kernel.ViewDef{
			ID:       "planning_role_form",
			Name:     "Planning Role",
			Model:    "planning_roles",
			Module:   "planning",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Required: true},
					{Name: "color", Label: "Color", Type: "integer"},
					{Name: "sequence", Label: "Sequence", Type: "integer"},
				},
			},
		},
	)
}
