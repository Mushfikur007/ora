// Package views defines UI view definitions for the purchase module.
package views

import "ora-erp/kernel"

// Register adds all purchase view definitions to the view registry.
func Register(vr *kernel.ViewRegistry) {
	vr.Register(
		// ── Purchase Orders ─────────────────────────────────────
		kernel.ViewDef{
			ID:       "purchase_order_list",
			Name:     "Purchase Orders",
			Model:    "purchase_orders",
			Module:   "purchase",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Order Number", Type: "char", Sortable: true, Searchable: true},
					{Name: "partner_id", Label: "Vendor", Type: "char", Searchable: true},
					{Name: "state", Label: "Status", Type: "selection", Sortable: true, Searchable: true},
					{Name: "date_order", Label: "Order Date", Type: "datetime", Sortable: true},
					{Name: "amount_total", Label: "Total", Type: "decimal", Sortable: true},
					{Name: "currency", Label: "Currency", Type: "char"},
					{Name: "invoice_status", Label: "Billing Status", Type: "selection"},
					{Name: "receipt_status", Label: "Receipt Status", Type: "selection"},
				},
			},
		},
		kernel.ViewDef{
			ID:       "purchase_order_form",
			Name:     "Purchase Order",
			Model:    "purchase_orders",
			Module:   "purchase",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Order Number", Type: "char", Readonly: true},
					{Name: "partner_id", Label: "Vendor", Type: "char", Required: true},
					{Name: "partner_ref", Label: "Vendor Reference", Type: "char"},
					{Name: "state", Label: "Status", Type: "selection"},
					{Name: "priority", Label: "Priority", Type: "selection"},
					{Name: "date_order", Label: "Order Date", Type: "datetime", Required: true},
					{Name: "date_approve", Label: "Approval Date", Type: "datetime", Readonly: true},
					{Name: "date_planned", Label: "Receipt Date", Type: "datetime"},
					{Name: "origin", Label: "Source Document", Type: "char"},
					{Name: "currency", Label: "Currency", Type: "char", Required: true},
					{Name: "fiscal_position_id", Label: "Fiscal Position", Type: "char"},
					{Name: "payment_term_id", Label: "Payment Terms", Type: "char"},
					{Name: "incoterm_id", Label: "Incoterm", Type: "char"},
					{Name: "dest_address_id", Label: "Drop Ship Address", Type: "char"},
					{Name: "picking_type_id", Label: "Deliver To", Type: "char"},
					{Name: "user_id", Label: "Purchase Representative", Type: "char"},
					{Name: "company_id", Label: "Company", Type: "char"},
					{Name: "amount_untaxed", Label: "Untaxed Amount", Type: "decimal", Readonly: true},
					{Name: "amount_tax", Label: "Tax", Type: "decimal", Readonly: true},
					{Name: "amount_total", Label: "Total", Type: "decimal", Readonly: true},
					{Name: "notes", Label: "Terms and Conditions", Type: "text"},
					{Name: "invoice_status", Label: "Billing Status", Type: "selection", Readonly: true},
					{Name: "receipt_status", Label: "Receipt Status", Type: "selection", Readonly: true},
					{Name: "receipt_reminder_email", Label: "Receipt Reminder", Type: "boolean"},
				},
			},
		},

		// ── Purchase Order Lines ────────────────────────────────
		kernel.ViewDef{
			ID:       "purchase_order_line_list",
			Name:     "Purchase Order Lines",
			Model:    "purchase_order_lines",
			Module:   "purchase",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "order_id", Label: "Order", Type: "char"},
					{Name: "product_id", Label: "Product", Type: "char"},
					{Name: "name", Label: "Description", Type: "text"},
					{Name: "product_qty", Label: "Quantity", Type: "decimal"},
					{Name: "price_unit", Label: "Unit Price", Type: "decimal"},
					{Name: "discount", Label: "Discount (%)", Type: "decimal"},
					{Name: "price_subtotal", Label: "Subtotal", Type: "decimal"},
				},
			},
		},
		kernel.ViewDef{
			ID:       "purchase_order_line_form",
			Name:     "Purchase Order Line",
			Model:    "purchase_order_lines",
			Module:   "purchase",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "order_id", Label: "Order", Type: "char", Required: true},
					{Name: "sequence", Label: "Sequence", Type: "integer"},
					{Name: "product_id", Label: "Product", Type: "char"},
					{Name: "name", Label: "Description", Type: "text", Required: true},
					{Name: "product_qty", Label: "Quantity", Type: "decimal", Required: true},
					{Name: "product_uom_id", Label: "Unit of Measure", Type: "char"},
					{Name: "price_unit", Label: "Unit Price", Type: "decimal", Required: true},
					{Name: "discount", Label: "Discount (%)", Type: "decimal"},
					{Name: "tax_ids", Label: "Taxes", Type: "json"},
					{Name: "price_subtotal", Label: "Subtotal", Type: "decimal", Readonly: true},
					{Name: "price_tax", Label: "Tax Amount", Type: "decimal", Readonly: true},
					{Name: "price_total", Label: "Total", Type: "decimal", Readonly: true},
					{Name: "qty_received", Label: "Received", Type: "decimal"},
					{Name: "qty_invoiced", Label: "Billed", Type: "decimal", Readonly: true},
					{Name: "date_planned", Label: "Expected Arrival", Type: "datetime"},
					{Name: "propagate_cancel", Label: "Propagate Cancellation", Type: "boolean"},
				},
			},
		},
	)
}
