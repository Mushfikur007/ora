// Package views defines UI view definitions for the sale module.
package views

import "ora-erp/kernel"

// Register adds all sale view definitions to the view registry.
func Register(vr *kernel.ViewRegistry) {
	vr.Register(
		// ── Sale Orders ─────────────────────────────────────────
		kernel.ViewDef{
			ID:       "sale_order_list",
			Name:     "Sale Orders",
			Model:    "sale_orders",
			Module:   "sale",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Order Number", Type: "char", Sortable: true, Searchable: true},
					{Name: "partner_id", Label: "Customer", Type: "char", Searchable: true},
					{Name: "state", Label: "Status", Type: "selection", Sortable: true, Searchable: true},
					{Name: "date_order", Label: "Order Date", Type: "datetime", Sortable: true},
					{Name: "amount_total", Label: "Total", Type: "decimal", Sortable: true},
					{Name: "currency", Label: "Currency", Type: "char"},
					{Name: "invoice_status", Label: "Invoice Status", Type: "selection"},
				},
			},
		},
		kernel.ViewDef{
			ID:       "sale_order_form",
			Name:     "Sale Order",
			Model:    "sale_orders",
			Module:   "sale",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Order Number", Type: "char", Readonly: true},
					{Name: "partner_id", Label: "Customer", Type: "char", Required: true},
					{Name: "partner_invoice_id", Label: "Invoice Address", Type: "char"},
					{Name: "partner_shipping_id", Label: "Delivery Address", Type: "char"},
					{Name: "state", Label: "Status", Type: "selection"},
					{Name: "date_order", Label: "Order Date", Type: "datetime", Required: true},
					{Name: "validity_date", Label: "Expiration", Type: "date"},
					{Name: "commitment_date", Label: "Commitment Date", Type: "datetime"},
					{Name: "pricelist_id", Label: "Pricelist", Type: "char"},
					{Name: "currency", Label: "Currency", Type: "char", Required: true},
					{Name: "payment_term_id", Label: "Payment Terms", Type: "char"},
					{Name: "fiscal_position_id", Label: "Fiscal Position", Type: "char"},
					{Name: "warehouse_id", Label: "Warehouse", Type: "char"},
					{Name: "user_id", Label: "Salesperson", Type: "char"},
					{Name: "team_id", Label: "Sales Team", Type: "char"},
					{Name: "company_id", Label: "Company", Type: "char"},
					{Name: "amount_untaxed", Label: "Untaxed Amount", Type: "decimal", Readonly: true},
					{Name: "amount_tax", Label: "Tax", Type: "decimal", Readonly: true},
					{Name: "amount_total", Label: "Total", Type: "decimal", Readonly: true},
					{Name: "note", Label: "Terms and Conditions", Type: "text"},
					{Name: "require_signature", Label: "Online Signature", Type: "boolean"},
					{Name: "require_payment", Label: "Online Payment", Type: "boolean"},
					{Name: "invoice_status", Label: "Invoice Status", Type: "selection", Readonly: true},
					{Name: "delivery_status", Label: "Delivery Status", Type: "selection", Readonly: true},
				},
			},
		},

		// ── Sale Order Lines ────────────────────────────────────
		kernel.ViewDef{
			ID:       "sale_order_line_list",
			Name:     "Sale Order Lines",
			Model:    "sale_order_lines",
			Module:   "sale",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "order_id", Label: "Order", Type: "char"},
					{Name: "product_id", Label: "Product", Type: "char"},
					{Name: "name", Label: "Description", Type: "text"},
					{Name: "product_uom_qty", Label: "Quantity", Type: "decimal"},
					{Name: "price_unit", Label: "Unit Price", Type: "decimal"},
					{Name: "discount", Label: "Discount (%)", Type: "decimal"},
					{Name: "price_subtotal", Label: "Subtotal", Type: "decimal"},
				},
			},
		},
		kernel.ViewDef{
			ID:       "sale_order_line_form",
			Name:     "Sale Order Line",
			Model:    "sale_order_lines",
			Module:   "sale",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "order_id", Label: "Order", Type: "char", Required: true},
					{Name: "sequence", Label: "Sequence", Type: "integer"},
					{Name: "product_id", Label: "Product", Type: "char"},
					{Name: "name", Label: "Description", Type: "text", Required: true},
					{Name: "product_uom_qty", Label: "Quantity", Type: "decimal", Required: true},
					{Name: "product_uom_id", Label: "Unit of Measure", Type: "char"},
					{Name: "price_unit", Label: "Unit Price", Type: "decimal", Required: true},
					{Name: "discount", Label: "Discount (%)", Type: "decimal"},
					{Name: "tax_ids", Label: "Taxes", Type: "json"},
					{Name: "price_subtotal", Label: "Subtotal", Type: "decimal", Readonly: true},
					{Name: "price_tax", Label: "Tax Amount", Type: "decimal", Readonly: true},
					{Name: "price_total", Label: "Total", Type: "decimal", Readonly: true},
					{Name: "qty_delivered", Label: "Delivered", Type: "decimal"},
					{Name: "qty_invoiced", Label: "Invoiced", Type: "decimal", Readonly: true},
					{Name: "customer_lead", Label: "Lead Time", Type: "decimal"},
					{Name: "is_downpayment", Label: "Is Down Payment", Type: "boolean"},
				},
			},
		},

		// ── Sale Order Templates ────────────────────────────────
		kernel.ViewDef{
			ID:       "sale_order_template_list",
			Name:     "Quotation Templates",
			Model:    "sale_order_templates",
			Module:   "sale",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Template Name", Type: "char", Sortable: true, Searchable: true},
					{Name: "number_of_days", Label: "Quotation Duration", Type: "integer"},
					{Name: "is_active", Label: "Active", Type: "boolean"},
				},
			},
		},
		kernel.ViewDef{
			ID:       "sale_order_template_form",
			Name:     "Quotation Template",
			Model:    "sale_order_templates",
			Module:   "sale",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Template Name", Type: "char", Required: true},
					{Name: "note", Label: "Terms and Conditions", Type: "text"},
					{Name: "number_of_days", Label: "Quotation Duration (days)", Type: "integer"},
					{Name: "require_signature", Label: "Online Signature", Type: "boolean"},
					{Name: "require_payment", Label: "Online Payment", Type: "boolean"},
					{Name: "prepayment_percent", Label: "Prepayment (%)", Type: "decimal"},
					{Name: "mail_template_id", Label: "Confirmation Mail", Type: "char"},
					{Name: "journal_id", Label: "Invoicing Journal", Type: "char"},
					{Name: "company_id", Label: "Company", Type: "char"},
					{Name: "is_active", Label: "Active", Type: "boolean"},
				},
			},
		},
	)
}
