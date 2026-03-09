// Package views defines UI view definitions for the hr module.
package views

import "ora-erp/kernel"

// Register adds all hr view definitions to the view registry.
func Register(vr *kernel.ViewRegistry) {
	vr.Register(
		// ── Employees ───────────────────────────────────────────
		kernel.ViewDef{
			ID:       "hr_employee_list",
			Name:     "Employees",
			Model:    "hr_employees",
			Module:   "hr",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Employee Name", Type: "char", Sortable: true, Searchable: true},
					{Name: "job_id", Label: "Job Position", Type: "char", Searchable: true},
					{Name: "department_id", Label: "Department", Type: "char", Searchable: true},
					{Name: "work_email", Label: "Work Email", Type: "char", Searchable: true},
					{Name: "work_phone", Label: "Work Phone", Type: "char"},
					{Name: "is_active", Label: "Active", Type: "boolean"},
				},
			},
		},
		kernel.ViewDef{
			ID:       "hr_employee_form",
			Name:     "Employee",
			Model:    "hr_employees",
			Module:   "hr",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Employee Name", Type: "char", Required: true},
					{Name: "job_id", Label: "Job Position", Type: "char"},
					{Name: "job_title", Label: "Job Title", Type: "char"},
					{Name: "department_id", Label: "Department", Type: "char"},
					{Name: "parent_id", Label: "Manager", Type: "char"},
					{Name: "coach_id", Label: "Coach", Type: "char"},
					{Name: "work_email", Label: "Work Email", Type: "char"},
					{Name: "work_phone", Label: "Work Phone", Type: "char"},
					{Name: "mobile_phone", Label: "Mobile", Type: "char"},
					{Name: "work_location_id", Label: "Work Location", Type: "char"},
					{Name: "employee_type", Label: "Employee Type", Type: "selection"},
					{Name: "marital", Label: "Marital Status", Type: "selection"},
					{Name: "gender", Label: "Gender", Type: "selection"},
					{Name: "birthday", Label: "Date of Birth", Type: "date"},
					{Name: "country_id", Label: "Nationality", Type: "char"},
					{Name: "emergency_contact", Label: "Emergency Contact", Type: "char"},
					{Name: "emergency_phone", Label: "Emergency Phone", Type: "char"},
					{Name: "is_active", Label: "Active", Type: "boolean"},
				},
			},
		},

		// ── Departments ─────────────────────────────────────────
		kernel.ViewDef{
			ID:       "hr_department_list",
			Name:     "Departments",
			Model:    "hr_departments",
			Module:   "hr",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Department Name", Type: "char", Sortable: true, Searchable: true},
					{Name: "parent_id", Label: "Parent Department", Type: "char"},
					{Name: "manager_id", Label: "Manager", Type: "char"},
					{Name: "company_id", Label: "Company", Type: "char"},
				},
			},
		},
		kernel.ViewDef{
			ID:       "hr_department_form",
			Name:     "Department",
			Model:    "hr_departments",
			Module:   "hr",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Department Name", Type: "char", Required: true},
					{Name: "parent_id", Label: "Parent Department", Type: "char"},
					{Name: "manager_id", Label: "Manager", Type: "char"},
					{Name: "company_id", Label: "Company", Type: "char"},
					{Name: "note", Label: "Note", Type: "text"},
					{Name: "is_active", Label: "Active", Type: "boolean"},
				},
			},
		},

		// ── Contracts ───────────────────────────────────────────
		kernel.ViewDef{
			ID:       "hr_contract_list",
			Name:     "Contracts",
			Model:    "hr_contracts",
			Module:   "hr",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Contract Reference", Type: "char", Sortable: true, Searchable: true},
					{Name: "employee_id", Label: "Employee", Type: "char", Searchable: true},
					{Name: "state", Label: "Status", Type: "selection", Sortable: true},
					{Name: "date_start", Label: "Start Date", Type: "date", Sortable: true},
					{Name: "date_end", Label: "End Date", Type: "date"},
					{Name: "wage", Label: "Wage", Type: "decimal", Sortable: true},
				},
			},
		},
		kernel.ViewDef{
			ID:       "hr_contract_form",
			Name:     "Contract",
			Model:    "hr_contracts",
			Module:   "hr",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Contract Reference", Type: "char", Required: true},
					{Name: "employee_id", Label: "Employee", Type: "char", Required: true},
					{Name: "department_id", Label: "Department", Type: "char"},
					{Name: "job_id", Label: "Job Position", Type: "char"},
					{Name: "state", Label: "Status", Type: "selection"},
					{Name: "date_start", Label: "Start Date", Type: "date", Required: true},
					{Name: "date_end", Label: "End Date", Type: "date"},
					{Name: "trial_date_end", Label: "Trial End Date", Type: "date"},
					{Name: "wage", Label: "Wage", Type: "decimal", Required: true},
					{Name: "wage_type", Label: "Wage Type", Type: "selection"},
					{Name: "notes", Label: "Notes", Type: "text"},
					{Name: "is_active", Label: "Active", Type: "boolean"},
				},
			},
		},
	)
}
