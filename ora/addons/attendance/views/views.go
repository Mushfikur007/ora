// Package views defines UI view definitions for the attendance module.
package views

import "ora-erp/kernel"

// Register adds all attendance view definitions to the view registry.
func Register(vr *kernel.ViewRegistry) {
	vr.Register(
		// ── Attendances ─────────────────────────────────────────
		kernel.ViewDef{
			ID:       "hr_attendance_list",
			Name:     "Attendances",
			Model:    "hr_attendances",
			Module:   "attendance",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "employee_id", Label: "Employee", Type: "char", Searchable: true},
					{Name: "check_in", Label: "Check In", Type: "datetime", Sortable: true},
					{Name: "check_out", Label: "Check Out", Type: "datetime", Sortable: true},
					{Name: "worked_hours", Label: "Worked Hours", Type: "decimal", Sortable: true},
					{Name: "overtime_hours", Label: "Overtime", Type: "decimal", Sortable: true},
					{Name: "in_mode", Label: "Check In Mode", Type: "char"},
				},
			},
		},
		kernel.ViewDef{
			ID:       "hr_attendance_form",
			Name:     "Attendance",
			Model:    "hr_attendances",
			Module:   "attendance",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "employee_id", Label: "Employee", Type: "char", Required: true},
					{Name: "check_in", Label: "Check In", Type: "datetime", Required: true},
					{Name: "check_out", Label: "Check Out", Type: "datetime"},
					{Name: "worked_hours", Label: "Worked Hours", Type: "decimal", Readonly: true},
					{Name: "overtime_hours", Label: "Overtime", Type: "decimal", Readonly: true},
					{Name: "in_mode", Label: "Check In Mode", Type: "char"},
					{Name: "out_mode", Label: "Check Out Mode", Type: "char"},
					{Name: "in_ip_address", Label: "Check In IP", Type: "char"},
					{Name: "out_ip_address", Label: "Check Out IP", Type: "char"},
					{Name: "reason", Label: "Reason", Type: "char"},
				},
			},
		},

		// ── Overtime ────────────────────────────────────────────
		kernel.ViewDef{
			ID:       "hr_attendance_overtime_list",
			Name:     "Overtime",
			Model:    "hr_attendance_overtime",
			Module:   "attendance",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "employee_id", Label: "Employee", Type: "char", Searchable: true},
					{Name: "date", Label: "Date", Type: "date", Sortable: true},
					{Name: "duration", Label: "Duration", Type: "decimal", Sortable: true},
					{Name: "duration_real", Label: "Real Duration", Type: "decimal"},
					{Name: "adjustment", Label: "Adjustment", Type: "boolean"},
					{Name: "company_id", Label: "Company", Type: "char"},
				},
			},
		},
	)
}
