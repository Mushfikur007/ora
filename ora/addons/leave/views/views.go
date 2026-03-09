// Package views defines UI view definitions for the leave module.
package views

import "ora-erp/kernel"

// Register adds all leave view definitions to the view registry.
func Register(vr *kernel.ViewRegistry) {
	vr.Register(
		// ── Leave Requests ──────────────────────────────────────
		kernel.ViewDef{
			ID:       "hr_leave_list",
			Name:     "Leave Requests",
			Model:    "hr_leaves",
			Module:   "leave",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "employee_id", Label: "Employee", Type: "char", Searchable: true},
					{Name: "holiday_status_id", Label: "Leave Type", Type: "char", Searchable: true},
					{Name: "state", Label: "Status", Type: "selection", Sortable: true, Searchable: true},
					{Name: "date_from", Label: "Start Date", Type: "datetime", Sortable: true},
					{Name: "date_to", Label: "End Date", Type: "datetime", Sortable: true},
					{Name: "number_of_days", Label: "Duration (Days)", Type: "decimal", Sortable: true},
				},
			},
		},
		kernel.ViewDef{
			ID:       "hr_leave_form",
			Name:     "Leave Request",
			Model:    "hr_leaves",
			Module:   "leave",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "employee_id", Label: "Employee", Type: "char", Required: true},
					{Name: "holiday_status_id", Label: "Leave Type", Type: "char", Required: true},
					{Name: "state", Label: "Status", Type: "selection"},
					{Name: "date_from", Label: "Start Date", Type: "datetime", Required: true},
					{Name: "date_to", Label: "End Date", Type: "datetime", Required: true},
					{Name: "number_of_days", Label: "Duration (Days)", Type: "decimal", Readonly: true},
					{Name: "number_of_hours", Label: "Duration (Hours)", Type: "decimal", Readonly: true},
					{Name: "department_id", Label: "Department", Type: "char"},
					{Name: "manager_id", Label: "Manager", Type: "char"},
					{Name: "holiday_type", Label: "Mode", Type: "selection"},
					{Name: "notes", Label: "Description", Type: "text"},
				},
			},
		},

		// ── Leave Allocations ───────────────────────────────────
		kernel.ViewDef{
			ID:       "hr_leave_allocation_list",
			Name:     "Leave Allocations",
			Model:    "hr_leave_allocations",
			Module:   "leave",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "employee_id", Label: "Employee", Type: "char", Searchable: true},
					{Name: "holiday_status_id", Label: "Leave Type", Type: "char", Searchable: true},
					{Name: "state", Label: "Status", Type: "selection", Sortable: true},
					{Name: "allocation_type", Label: "Allocation Type", Type: "selection"},
					{Name: "number_of_days", Label: "Days", Type: "decimal", Sortable: true},
				},
			},
		},
		kernel.ViewDef{
			ID:       "hr_leave_allocation_form",
			Name:     "Leave Allocation",
			Model:    "hr_leave_allocations",
			Module:   "leave",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "employee_id", Label: "Employee", Type: "char", Required: true},
					{Name: "holiday_status_id", Label: "Leave Type", Type: "char", Required: true},
					{Name: "state", Label: "Status", Type: "selection"},
					{Name: "allocation_type", Label: "Allocation Type", Type: "selection"},
					{Name: "number_of_days", Label: "Number of Days", Type: "decimal", Required: true},
					{Name: "date_from", Label: "Start Date", Type: "date"},
					{Name: "date_to", Label: "End Date", Type: "date"},
					{Name: "accrual_plan_id", Label: "Accrual Plan", Type: "char"},
					{Name: "notes", Label: "Reasons", Type: "text"},
				},
			},
		},

		// ── Leave Types ─────────────────────────────────────────
		kernel.ViewDef{
			ID:       "hr_leave_type_list",
			Name:     "Leave Types",
			Model:    "hr_leave_types",
			Module:   "leave",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Searchable: true},
					{Name: "leave_validation_type", Label: "Validation", Type: "selection"},
					{Name: "allocation_type", Label: "Allocation Type", Type: "selection"},
					{Name: "requires_allocation", Label: "Requires Allocation", Type: "selection"},
					{Name: "is_active", Label: "Active", Type: "boolean"},
				},
			},
		},
	)
}
