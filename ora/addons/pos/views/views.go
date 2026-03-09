// Package views defines UI view definitions for the pos module.
package views

import "ora-erp/kernel"

// Register adds all pos view definitions to the view registry.
func Register(vr *kernel.ViewRegistry) {
	vr.Register(
		// ── POS Configs ─────────────────────────────────────────
		kernel.ViewDef{
			ID:       "pos_config_list",
			Name:     "POS Configurations",
			Model:    "pos_configs",
			Module:   "pos",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Sortable: true, Searchable: true},
					{Name: "picking_type_id", Label: "Picking Type", Type: "char"},
					{Name: "pricelist_id", Label: "Pricelist", Type: "char"},
					{Name: "is_active", Label: "Active", Type: "boolean"},
				},
			},
		},
		kernel.ViewDef{
			ID:       "pos_config_form",
			Name:     "POS Configuration",
			Model:    "pos_configs",
			Module:   "pos",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Required: true},
					{Name: "company_id", Label: "Company", Type: "char"},
					{Name: "picking_type_id", Label: "Picking Type", Type: "char"},
					{Name: "journal_id", Label: "Journal", Type: "char"},
					{Name: "warehouse_id", Label: "Warehouse", Type: "char"},
					{Name: "pricelist_id", Label: "Pricelist", Type: "char"},
					{Name: "iface_tax_included", Label: "Tax Display", Type: "selection"},
					{Name: "cash_control", Label: "Cash Control", Type: "boolean"},
					{Name: "is_active", Label: "Active", Type: "boolean"},
				},
			},
		},

		// ── POS Sessions ────────────────────────────────────────
		kernel.ViewDef{
			ID:       "pos_session_list",
			Name:     "POS Sessions",
			Model:    "pos_sessions",
			Module:   "pos",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Session", Type: "char", Sortable: true, Searchable: true},
					{Name: "config_id", Label: "Config", Type: "char", Searchable: true},
					{Name: "user_id", Label: "Responsible", Type: "char"},
					{Name: "state", Label: "State", Type: "selection", Sortable: true},
					{Name: "start_at", Label: "Opened At", Type: "datetime", Sortable: true},
				},
			},
		},
		kernel.ViewDef{
			ID:       "pos_session_form",
			Name:     "POS Session",
			Model:    "pos_sessions",
			Module:   "pos",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Session", Type: "char", Required: true},
					{Name: "config_id", Label: "Config", Type: "char", Required: true},
					{Name: "user_id", Label: "Responsible", Type: "char", Required: true},
					{Name: "state", Label: "State", Type: "selection"},
					{Name: "start_at", Label: "Opened At", Type: "datetime"},
					{Name: "stop_at", Label: "Closed At", Type: "datetime"},
					{Name: "cash_register_balance_start", Label: "Opening Balance", Type: "decimal"},
					{Name: "cash_register_balance_end_real", Label: "Closing Balance", Type: "decimal"},
					{Name: "order_count", Label: "Order Count", Type: "integer", Readonly: true},
					{Name: "total_payments_amount", Label: "Total Payments", Type: "decimal", Readonly: true},
				},
			},
		},

		// ── POS Orders ──────────────────────────────────────────
		kernel.ViewDef{
			ID:       "pos_order_list",
			Name:     "POS Orders",
			Model:    "pos_orders",
			Module:   "pos",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Order", Type: "char", Sortable: true, Searchable: true},
					{Name: "session_id", Label: "Session", Type: "char", Searchable: true},
					{Name: "partner_id", Label: "Customer", Type: "char", Searchable: true},
					{Name: "amount_total", Label: "Total", Type: "decimal", Sortable: true},
					{Name: "state", Label: "State", Type: "selection", Sortable: true},
					{Name: "date_order", Label: "Date", Type: "datetime", Sortable: true},
				},
			},
		},
		kernel.ViewDef{
			ID:       "pos_order_form",
			Name:     "POS Order",
			Model:    "pos_orders",
			Module:   "pos",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Order", Type: "char", Required: true},
					{Name: "session_id", Label: "Session", Type: "char", Required: true},
					{Name: "partner_id", Label: "Customer", Type: "char"},
					{Name: "date_order", Label: "Date", Type: "datetime"},
					{Name: "amount_tax", Label: "Tax", Type: "decimal", Readonly: true},
					{Name: "amount_total", Label: "Total", Type: "decimal", Readonly: true},
					{Name: "amount_paid", Label: "Paid", Type: "decimal", Readonly: true},
					{Name: "amount_return", Label: "Change", Type: "decimal", Readonly: true},
					{Name: "state", Label: "State", Type: "selection"},
					{Name: "note", Label: "Note", Type: "text"},
				},
			},
		},

		// ── POS Order Lines ─────────────────────────────────────
		kernel.ViewDef{
			ID:       "pos_order_line_list",
			Name:     "POS Order Lines",
			Model:    "pos_order_lines",
			Module:   "pos",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "order_id", Label: "Order", Type: "char"},
					{Name: "product_id", Label: "Product", Type: "char", Searchable: true},
					{Name: "qty", Label: "Quantity", Type: "decimal"},
					{Name: "price_unit", Label: "Unit Price", Type: "decimal"},
					{Name: "price_subtotal_incl", Label: "Total", Type: "decimal", Sortable: true},
				},
			},
		},
		kernel.ViewDef{
			ID:       "pos_order_line_form",
			Name:     "POS Order Line",
			Model:    "pos_order_lines",
			Module:   "pos",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "order_id", Label: "Order", Type: "char", Required: true},
					{Name: "product_id", Label: "Product", Type: "char", Required: true},
					{Name: "qty", Label: "Quantity", Type: "decimal", Required: true},
					{Name: "price_unit", Label: "Unit Price", Type: "decimal", Required: true},
					{Name: "discount", Label: "Discount %", Type: "decimal"},
					{Name: "price_subtotal", Label: "Subtotal", Type: "decimal", Readonly: true},
					{Name: "price_subtotal_incl", Label: "Total (incl.)", Type: "decimal", Readonly: true},
				},
			},
		},

		// ── POS Payments ────────────────────────────────────────
		kernel.ViewDef{
			ID:       "pos_payment_list",
			Name:     "POS Payments",
			Model:    "pos_payments",
			Module:   "pos",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "order_id", Label: "Order", Type: "char"},
					{Name: "payment_method_id", Label: "Method", Type: "char"},
					{Name: "amount", Label: "Amount", Type: "decimal", Sortable: true},
					{Name: "payment_date", Label: "Date", Type: "datetime", Sortable: true},
				},
			},
		},
		kernel.ViewDef{
			ID:       "pos_payment_form",
			Name:     "POS Payment",
			Model:    "pos_payments",
			Module:   "pos",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "order_id", Label: "Order", Type: "char", Required: true},
					{Name: "payment_method_id", Label: "Method", Type: "char", Required: true},
					{Name: "amount", Label: "Amount", Type: "decimal", Required: true},
					{Name: "payment_date", Label: "Date", Type: "datetime"},
					{Name: "card_type", Label: "Card Type", Type: "char"},
					{Name: "cardholder_name", Label: "Cardholder", Type: "char"},
				},
			},
		},

		// ── POS Payment Methods ─────────────────────────────────
		kernel.ViewDef{
			ID:       "pos_payment_method_list",
			Name:     "POS Payment Methods",
			Model:    "pos_payment_methods",
			Module:   "pos",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Sortable: true, Searchable: true},
					{Name: "type", Label: "Type", Type: "selection", Sortable: true},
					{Name: "is_active", Label: "Active", Type: "boolean"},
				},
			},
		},
		kernel.ViewDef{
			ID:       "pos_payment_method_form",
			Name:     "POS Payment Method",
			Model:    "pos_payment_methods",
			Module:   "pos",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Required: true},
					{Name: "type", Label: "Type", Type: "selection"},
					{Name: "is_cash_count", Label: "Cash Count", Type: "boolean"},
					{Name: "journal_id", Label: "Journal", Type: "char"},
					{Name: "split_transactions", Label: "Split Transactions", Type: "boolean"},
					{Name: "is_active", Label: "Active", Type: "boolean"},
				},
			},
		},

		// ── POS Categories ──────────────────────────────────────
		kernel.ViewDef{
			ID:       "pos_category_list",
			Name:     "POS Categories",
			Model:    "pos_categories",
			Module:   "pos",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Sortable: true, Searchable: true},
					{Name: "parent_id", Label: "Parent", Type: "char"},
					{Name: "sequence", Label: "Sequence", Type: "integer", Sortable: true},
				},
			},
		},
		kernel.ViewDef{
			ID:       "pos_category_form",
			Name:     "POS Category",
			Model:    "pos_categories",
			Module:   "pos",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Required: true},
					{Name: "parent_id", Label: "Parent Category", Type: "char"},
					{Name: "sequence", Label: "Sequence", Type: "integer"},
				},
			},
		},
	)
}
