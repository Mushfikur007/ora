// Package views defines UI view definitions for the repair module.
package views

import "ora-erp/kernel"

// Register adds all repair view definitions to the view registry.
func Register(vr *kernel.ViewRegistry) {
	vr.Register(
		// ── Repair Orders ───────────────────────────────────
		kernel.ViewDef{
			ID: "repair_orders_list", Name: "Repair Orders List", Model: "repair_orders",
			Module: "repair", Type: "list", Priority: 16,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Repair Reference", Type: "char", Sortable: true, Searchable: true},
				{Name: "product_id", Label: "Product", Type: "char", Sortable: true},
				{Name: "partner_id", Label: "Customer", Type: "char", Sortable: true},
				{Name: "state", Label: "Status", Type: "selection", Sortable: true},
				{Name: "schedule_date", Label: "Scheduled Date", Type: "datetime", Sortable: true},
				{Name: "priority", Label: "Priority", Type: "selection", Sortable: true},
			}},
		},
		kernel.ViewDef{
			ID: "repair_orders_form", Name: "Repair Order Form", Model: "repair_orders",
			Module: "repair", Type: "form", Priority: 20,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Repair Reference", Type: "char", Required: true},
				{Name: "product_id", Label: "Product", Type: "char", Required: true},
				{Name: "product_qty", Label: "Quantity", Type: "decimal"},
				{Name: "partner_id", Label: "Customer", Type: "char"},
				{Name: "state", Label: "Status", Type: "selection"},
				{Name: "schedule_date", Label: "Scheduled Date", Type: "datetime"},
				{Name: "location_id", Label: "Location", Type: "char", Required: true},
				{Name: "invoice_method", Label: "Invoice Method", Type: "selection"},
				{Name: "internal_notes", Label: "Internal Notes", Type: "text"},
				{Name: "quotation_notes", Label: "Quotation Notes", Type: "text"},
				{Name: "description", Label: "Description", Type: "text"},
				{Name: "under_warranty", Label: "Under Warranty", Type: "boolean"},
				{Name: "is_active", Label: "Active", Type: "boolean"},
			}},
		},

		// ── Repair Order Lines ──────────────────────────────
		kernel.ViewDef{
			ID: "repair_order_lines_list", Name: "Repair Order Lines List", Model: "repair_order_lines",
			Module: "repair", Type: "list", Priority: 16,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Description", Type: "char", Sortable: true, Searchable: true},
				{Name: "repair_id", Label: "Repair Order", Type: "char", Sortable: true},
				{Name: "product_id", Label: "Product", Type: "char", Sortable: true},
				{Name: "product_uom_qty", Label: "Quantity", Type: "decimal", Sortable: true},
				{Name: "price_unit", Label: "Unit Price", Type: "decimal", Sortable: true},
				{Name: "type", Label: "Type", Type: "selection", Sortable: true},
			}},
		},
		kernel.ViewDef{
			ID: "repair_order_lines_form", Name: "Repair Order Line Form", Model: "repair_order_lines",
			Module: "repair", Type: "form", Priority: 20,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Description", Type: "char", Required: true},
				{Name: "repair_id", Label: "Repair Order", Type: "char", Required: true},
				{Name: "product_id", Label: "Product", Type: "char"},
				{Name: "product_uom_qty", Label: "Quantity", Type: "decimal"},
				{Name: "price_unit", Label: "Unit Price", Type: "decimal"},
				{Name: "type", Label: "Type", Type: "selection"},
				{Name: "state", Label: "Status", Type: "selection"},
			}},
		},
	)
}
