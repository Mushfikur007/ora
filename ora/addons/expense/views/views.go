// Package views defines UI view definitions for the expense module.
package views

import "ora-erp/kernel"

// Register adds all expense view definitions to the view registry.
func Register(vr *kernel.ViewRegistry) {
	vr.Register(
		// ── Expenses ────────────────────────────────────────────
		kernel.ViewDef{
			ID:       "hr_expense_list",
			Name:     "Expenses",
			Model:    "hr_expenses",
			Module:   "expense",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Description", Type: "char", Sortable: true, Searchable: true},
					{Name: "employee_id", Label: "Employee", Type: "char", Searchable: true},
					{Name: "product_id", Label: "Product", Type: "char"},
					{Name: "date", Label: "Date", Type: "date", Sortable: true},
					{Name: "total_amount", Label: "Total Amount", Type: "decimal", Sortable: true},
					{Name: "state", Label: "Status", Type: "selection", Sortable: true, Searchable: true},
				},
			},
		},
		kernel.ViewDef{
			ID:       "hr_expense_form",
			Name:     "Expense",
			Model:    "hr_expenses",
			Module:   "expense",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Description", Type: "char", Required: true},
					{Name: "employee_id", Label: "Employee", Type: "char", Required: true},
					{Name: "product_id", Label: "Product", Type: "char"},
					{Name: "date", Label: "Expense Date", Type: "date", Required: true},
					{Name: "unit_amount", Label: "Unit Price", Type: "decimal", Required: true},
					{Name: "quantity", Label: "Quantity", Type: "decimal", Required: true},
					{Name: "total_amount", Label: "Total Amount", Type: "decimal", Readonly: true},
					{Name: "currency", Label: "Currency", Type: "char"},
					{Name: "payment_mode", Label: "Payment Mode", Type: "selection"},
					{Name: "state", Label: "Status", Type: "selection"},
					{Name: "description", Label: "Notes", Type: "text"},
					{Name: "reference", Label: "Reference", Type: "char"},
				},
			},
		},

		// ── Expense Sheets ──────────────────────────────────────
		kernel.ViewDef{
			ID:       "hr_expense_sheet_list",
			Name:     "Expense Reports",
			Model:    "hr_expense_sheets",
			Module:   "expense",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Report Name", Type: "char", Sortable: true, Searchable: true},
					{Name: "employee_id", Label: "Employee", Type: "char", Searchable: true},
					{Name: "state", Label: "Status", Type: "selection", Sortable: true, Searchable: true},
					{Name: "total_amount", Label: "Total Amount", Type: "decimal", Sortable: true},
					{Name: "approval_state", Label: "Approval", Type: "selection"},
					{Name: "payment_state", Label: "Payment", Type: "selection"},
				},
			},
		},
		kernel.ViewDef{
			ID:       "hr_expense_sheet_form",
			Name:     "Expense Report",
			Model:    "hr_expense_sheets",
			Module:   "expense",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Report Name", Type: "char", Required: true},
					{Name: "employee_id", Label: "Employee", Type: "char", Required: true},
					{Name: "manager_id", Label: "Manager", Type: "char"},
					{Name: "state", Label: "Status", Type: "selection"},
					{Name: "approval_state", Label: "Approval", Type: "selection"},
					{Name: "payment_state", Label: "Payment Status", Type: "selection"},
					{Name: "total_amount", Label: "Total Amount", Type: "decimal", Readonly: true},
					{Name: "untaxed_amount", Label: "Untaxed Amount", Type: "decimal", Readonly: true},
					{Name: "total_amount_taxes", Label: "Taxes", Type: "decimal", Readonly: true},
					{Name: "currency", Label: "Currency", Type: "char"},
					{Name: "payment_mode", Label: "Payment Mode", Type: "selection"},
					{Name: "department_id", Label: "Department", Type: "char"},
				},
			},
		},
	)
}
