// Package views defines UI view definitions for the approvals module.
package views

import "ora-erp/kernel"

// Register adds all approvals view definitions to the view registry.
func Register(vr *kernel.ViewRegistry) {
	vr.Register(
		// ── Approval Requests ───────────────────────────────
		kernel.ViewDef{
			ID: "approval_requests_list", Name: "Approval Requests List", Model: "approval_requests",
			Module: "approvals", Type: "list", Priority: 16,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Request", Type: "char", Sortable: true, Searchable: true},
				{Name: "category_id", Label: "Category", Type: "char", Sortable: true},
				{Name: "request_owner_id", Label: "Request Owner", Type: "char", Sortable: true},
				{Name: "request_status", Label: "Status", Type: "selection", Sortable: true},
				{Name: "date", Label: "Date", Type: "datetime", Sortable: true},
			}},
		},
		kernel.ViewDef{
			ID: "approval_requests_form", Name: "Approval Request Form", Model: "approval_requests",
			Module: "approvals", Type: "form", Priority: 20,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Request", Type: "char", Required: true},
				{Name: "category_id", Label: "Category", Type: "char", Required: true},
				{Name: "request_owner_id", Label: "Request Owner", Type: "char", Required: true},
				{Name: "request_status", Label: "Status", Type: "selection"},
				{Name: "date", Label: "Date", Type: "datetime"},
				{Name: "date_start", Label: "Start Date", Type: "datetime"},
				{Name: "date_end", Label: "End Date", Type: "datetime"},
				{Name: "quantity", Label: "Quantity", Type: "decimal"},
				{Name: "amount", Label: "Amount", Type: "decimal"},
				{Name: "reference", Label: "Reference", Type: "char"},
				{Name: "partner_id", Label: "Partner", Type: "char"},
				{Name: "location", Label: "Location", Type: "char"},
				{Name: "reason", Label: "Reason", Type: "text"},
				{Name: "is_active", Label: "Active", Type: "boolean"},
			}},
		},

		// ── Approval Categories ─────────────────────────────
		kernel.ViewDef{
			ID: "approval_categories_list", Name: "Approval Categories List", Model: "approval_categories",
			Module: "approvals", Type: "list", Priority: 16,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Category", Type: "char", Sortable: true, Searchable: true},
				{Name: "sequence", Label: "Sequence", Type: "integer", Sortable: true},
				{Name: "approval_type", Label: "Approval Type", Type: "selection", Sortable: true},
				{Name: "approval_minimum", Label: "Minimum Approvals", Type: "integer", Sortable: true},
			}},
		},
		kernel.ViewDef{
			ID: "approval_categories_form", Name: "Approval Category Form", Model: "approval_categories",
			Module: "approvals", Type: "form", Priority: 20,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Category", Type: "char", Required: true},
				{Name: "sequence", Label: "Sequence", Type: "integer"},
				{Name: "description", Label: "Description", Type: "text"},
				{Name: "approval_type", Label: "Approval Type", Type: "selection"},
				{Name: "approval_minimum", Label: "Minimum Approvals", Type: "integer"},
				{Name: "manager_approval", Label: "Manager Approval", Type: "selection"},
				{Name: "has_quantity", Label: "Has Quantity", Type: "selection"},
				{Name: "has_amount", Label: "Has Amount", Type: "selection"},
				{Name: "has_product", Label: "Has Product", Type: "selection"},
				{Name: "is_active", Label: "Active", Type: "boolean"},
			}},
		},
	)
}
