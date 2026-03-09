// Package views defines UI view definitions for the payroll module.
package views

import "ora-erp/kernel"

// Register adds all payroll view definitions to the view registry.
func Register(vr *kernel.ViewRegistry) {
	vr.Register(
		// ── Payslips ────────────────────────────────────────────
		kernel.ViewDef{
			ID:       "payroll_payslip_list",
			Name:     "Payslips",
			Model:    "payroll_payslips",
			Module:   "payroll",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Reference", Type: "char", Sortable: true, Searchable: true},
					{Name: "employee_id", Label: "Employee", Type: "char", Searchable: true},
					{Name: "state", Label: "Status", Type: "selection", Sortable: true, Searchable: true},
					{Name: "date_from", Label: "Date From", Type: "date", Sortable: true},
					{Name: "date_to", Label: "Date To", Type: "date", Sortable: true},
					{Name: "net_wage", Label: "Net Wage", Type: "decimal", Sortable: true},
				},
			},
		},
		kernel.ViewDef{
			ID:       "payroll_payslip_form",
			Name:     "Payslip",
			Model:    "payroll_payslips",
			Module:   "payroll",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Reference", Type: "char"},
					{Name: "number", Label: "Number", Type: "char", Readonly: true},
					{Name: "employee_id", Label: "Employee", Type: "char", Required: true},
					{Name: "department_id", Label: "Department", Type: "char"},
					{Name: "struct_id", Label: "Structure", Type: "char"},
					{Name: "contract_id", Label: "Contract", Type: "char"},
					{Name: "state", Label: "Status", Type: "selection"},
					{Name: "date_from", Label: "Date From", Type: "date", Required: true},
					{Name: "date_to", Label: "Date To", Type: "date", Required: true},
					{Name: "basic_wage", Label: "Basic Wage", Type: "decimal", Readonly: true},
					{Name: "gross_wage", Label: "Gross Wage", Type: "decimal", Readonly: true},
					{Name: "net_wage", Label: "Net Wage", Type: "decimal", Readonly: true},
					{Name: "total_tax", Label: "Total Tax", Type: "decimal", Readonly: true},
					{Name: "total_deduction", Label: "Total Deduction", Type: "decimal", Readonly: true},
					{Name: "currency", Label: "Currency", Type: "char"},
					{Name: "note", Label: "Notes", Type: "text"},
				},
			},
		},

		// ── Structures ──────────────────────────────────────────
		kernel.ViewDef{
			ID:       "payroll_structure_list",
			Name:     "Salary Structures",
			Model:    "payroll_structures",
			Module:   "payroll",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Sortable: true, Searchable: true},
					{Name: "code", Label: "Code", Type: "char", Searchable: true},
					{Name: "type_id", Label: "Type", Type: "char"},
					{Name: "schedule_pay", Label: "Schedule", Type: "selection"},
					{Name: "is_active", Label: "Active", Type: "boolean"},
				},
			},
		},
		kernel.ViewDef{
			ID:       "payroll_structure_form",
			Name:     "Salary Structure",
			Model:    "payroll_structures",
			Module:   "payroll",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Required: true},
					{Name: "code", Label: "Code", Type: "char"},
					{Name: "type_id", Label: "Type", Type: "char"},
					{Name: "schedule_pay", Label: "Scheduled Pay", Type: "selection"},
					{Name: "note", Label: "Note", Type: "text"},
					{Name: "is_active", Label: "Active", Type: "boolean"},
				},
			},
		},

		// ── Payslip Batches ─────────────────────────────────────
		kernel.ViewDef{
			ID:       "payroll_batch_list",
			Name:     "Payslip Batches",
			Model:    "payroll_payslip_runs",
			Module:   "payroll",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Sortable: true, Searchable: true},
					{Name: "state", Label: "Status", Type: "selection", Sortable: true},
					{Name: "date_start", Label: "Start Date", Type: "date", Sortable: true},
					{Name: "date_end", Label: "End Date", Type: "date", Sortable: true},
				},
			},
		},
		kernel.ViewDef{
			ID:       "payroll_batch_form",
			Name:     "Payslip Batch",
			Model:    "payroll_payslip_runs",
			Module:   "payroll",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Required: true},
					{Name: "state", Label: "Status", Type: "selection"},
					{Name: "date_start", Label: "Start Date", Type: "date", Required: true},
					{Name: "date_end", Label: "End Date", Type: "date", Required: true},
					{Name: "credit_note", Label: "Credit Note", Type: "boolean"},
				},
			},
		},
	)
}
