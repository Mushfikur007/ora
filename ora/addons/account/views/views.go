package views

import "ora-erp/kernel"

// Register adds all account view definitions to the registry.
func Register(vr *kernel.ViewRegistry) {
	vr.Register(
		// ── Journals ────────────────────────────────────────
		kernel.ViewDef{
			ID: "account_journals_list", Name: "Journals List",
			Model: "account_journals", Module: "account",
			Type: "list", Priority: 16,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Name", Type: "char", Required: true, Sortable: true, Searchable: true},
				{Name: "code", Label: "Code", Type: "char", Required: true, Sortable: true, Searchable: true},
				{Name: "journal_type", Label: "Type", Type: "selection", Sortable: true},
				{Name: "currency", Label: "Currency", Type: "char"},
				{Name: "is_active", Label: "Active", Type: "boolean"},
			}},
		},
		kernel.ViewDef{
			ID: "account_journals_form", Name: "Journal Form",
			Model: "account_journals", Module: "account",
			Type: "form", Priority: 20,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Name", Type: "char", Required: true},
				{Name: "code", Label: "Code", Type: "char", Required: true},
				{Name: "journal_type", Label: "Type", Type: "selection", Required: true},
				{Name: "currency", Label: "Currency", Type: "char"},
				{Name: "default_account_id", Label: "Default Account", Type: "char"},
				{Name: "suspense_account_id", Label: "Suspense Account", Type: "char"},
				{Name: "company_id", Label: "Company", Type: "char"},
				{Name: "color", Label: "Color", Type: "integer"},
				{Name: "sequence", Label: "Sequence", Type: "integer"},
				{Name: "invoice_reference_type", Label: "Invoice Reference Type", Type: "selection"},
				{Name: "is_active", Label: "Active", Type: "boolean"},
				{Name: "show_on_dashboard", Label: "Show on Dashboard", Type: "boolean"},
				{Name: "restrict_mode_hash_table", Label: "Lock Posted Entries", Type: "boolean"},
			}},
		},

		// ── Accounts ────────────────────────────────────────
		kernel.ViewDef{
			ID: "account_accounts_list", Name: "Accounts List",
			Model: "account_accounts", Module: "account",
			Type: "list", Priority: 16,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "code", Label: "Code", Type: "char", Required: true, Sortable: true, Searchable: true},
				{Name: "name", Label: "Name", Type: "char", Required: true, Sortable: true, Searchable: true},
				{Name: "account_type", Label: "Type", Type: "selection", Sortable: true},
				{Name: "currency", Label: "Currency", Type: "char"},
				{Name: "reconcile", Label: "Allow Reconciliation", Type: "boolean"},
				{Name: "is_active", Label: "Active", Type: "boolean"},
			}},
		},
		kernel.ViewDef{
			ID: "account_accounts_form", Name: "Account Form",
			Model: "account_accounts", Module: "account",
			Type: "form", Priority: 20,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Name", Type: "char", Required: true},
				{Name: "code", Label: "Code", Type: "char", Required: true},
				{Name: "account_type", Label: "Type", Type: "selection", Required: true},
				{Name: "currency", Label: "Currency", Type: "char"},
				{Name: "reconcile", Label: "Allow Reconciliation", Type: "boolean"},
				{Name: "deprecated", Label: "Deprecated", Type: "boolean"},
				{Name: "company_id", Label: "Company", Type: "char"},
				{Name: "tax_ids", Label: "Default Taxes", Type: "json"},
				{Name: "tag_ids", Label: "Tags", Type: "json"},
				{Name: "group_id", Label: "Group", Type: "char"},
				{Name: "note", Label: "Internal Notes", Type: "text"},
				{Name: "is_active", Label: "Active", Type: "boolean"},
				{Name: "non_trade", Label: "Non-Trade", Type: "boolean"},
			}},
		},

		// ── Moves (Invoices / Bills) ────────────────────────
		kernel.ViewDef{
			ID: "account_moves_list", Name: "Journal Entries List",
			Model: "account_moves", Module: "account",
			Type: "list", Priority: 16,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Number", Type: "char", Sortable: true, Searchable: true},
				{Name: "move_type", Label: "Type", Type: "selection", Sortable: true},
				{Name: "state", Label: "Status", Type: "selection", Sortable: true},
				{Name: "partner_id", Label: "Partner", Type: "char", Searchable: true},
				{Name: "invoice_date", Label: "Invoice Date", Type: "date", Sortable: true},
				{Name: "amount_total", Label: "Total", Type: "decimal"},
				{Name: "currency", Label: "Currency", Type: "char"},
			}},
		},
		kernel.ViewDef{
			ID: "account_moves_form", Name: "Journal Entry Form",
			Model: "account_moves", Module: "account",
			Type: "form", Priority: 20,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Number", Type: "char"},
				{Name: "ref", Label: "Reference", Type: "char"},
				{Name: "move_type", Label: "Type", Type: "selection", Required: true},
				{Name: "state", Label: "Status", Type: "selection", Readonly: true},
				{Name: "date", Label: "Date", Type: "date", Required: true},
				{Name: "invoice_date", Label: "Invoice Date", Type: "date"},
				{Name: "invoice_date_due", Label: "Due Date", Type: "date"},
				{Name: "journal_id", Label: "Journal", Type: "char"},
				{Name: "partner_id", Label: "Partner", Type: "char"},
				{Name: "currency", Label: "Currency", Type: "char"},
				{Name: "amount_untaxed", Label: "Untaxed Amount", Type: "decimal", Readonly: true},
				{Name: "amount_tax", Label: "Tax Amount", Type: "decimal", Readonly: true},
				{Name: "amount_total", Label: "Total", Type: "decimal", Readonly: true},
				{Name: "amount_residual", Label: "Amount Due", Type: "decimal", Readonly: true},
				{Name: "payment_state", Label: "Payment Status", Type: "selection", Readonly: true},
				{Name: "fiscal_position_id", Label: "Fiscal Position", Type: "char"},
				{Name: "invoice_origin", Label: "Source Document", Type: "char"},
				{Name: "narration", Label: "Internal Note", Type: "text"},
			}},
		},

		// ── Payments ────────────────────────────────────────
		kernel.ViewDef{
			ID: "account_payments_list", Name: "Payments List",
			Model: "account_payments", Module: "account",
			Type: "list", Priority: 16,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Name", Type: "char", Sortable: true},
				{Name: "payment_type", Label: "Payment Type", Type: "selection", Sortable: true},
				{Name: "partner_type", Label: "Partner Type", Type: "selection"},
				{Name: "amount", Label: "Amount", Type: "decimal", Sortable: true},
				{Name: "currency", Label: "Currency", Type: "char"},
				{Name: "state", Label: "Status", Type: "selection", Sortable: true},
				{Name: "payment_date", Label: "Date", Type: "date", Sortable: true},
			}},
		},
		kernel.ViewDef{
			ID: "account_payments_form", Name: "Payment Form",
			Model: "account_payments", Module: "account",
			Type: "form", Priority: 20,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Name", Type: "char"},
				{Name: "payment_type", Label: "Payment Type", Type: "selection", Required: true},
				{Name: "partner_type", Label: "Partner Type", Type: "selection", Required: true},
				{Name: "partner_id", Label: "Partner", Type: "char"},
				{Name: "amount", Label: "Amount", Type: "decimal", Required: true},
				{Name: "currency", Label: "Currency", Type: "char"},
				{Name: "journal_id", Label: "Journal", Type: "char"},
				{Name: "payment_date", Label: "Date", Type: "date", Required: true},
				{Name: "payment_reference", Label: "Payment Reference", Type: "char"},
				{Name: "memo", Label: "Memo", Type: "char"},
				{Name: "state", Label: "Status", Type: "selection", Readonly: true},
				{Name: "is_reconciled", Label: "Reconciled", Type: "boolean", Readonly: true},
			}},
		},

		// ── Taxes ───────────────────────────────────────────
		kernel.ViewDef{
			ID: "account_taxes_list", Name: "Taxes List",
			Model: "account_taxes", Module: "account",
			Type: "list", Priority: 16,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Tax Name", Type: "char", Required: true, Sortable: true, Searchable: true},
				{Name: "tax_type", Label: "Tax Scope", Type: "selection", Sortable: true},
				{Name: "amount_type", Label: "Computation", Type: "selection"},
				{Name: "amount", Label: "Amount", Type: "decimal", Sortable: true},
				{Name: "is_active", Label: "Active", Type: "boolean"},
			}},
		},
		kernel.ViewDef{
			ID: "account_taxes_form", Name: "Tax Form",
			Model: "account_taxes", Module: "account",
			Type: "form", Priority: 20,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Tax Name", Type: "char", Required: true},
				{Name: "tax_type", Label: "Tax Scope", Type: "selection", Required: true},
				{Name: "amount_type", Label: "Computation", Type: "selection", Required: true},
				{Name: "amount", Label: "Amount", Type: "decimal", Required: true},
				{Name: "description", Label: "Description", Type: "char"},
				{Name: "sequence", Label: "Sequence", Type: "integer"},
				{Name: "price_include", Label: "Included in Price", Type: "boolean"},
				{Name: "include_base_amount", Label: "Affect Base of Subsequent Taxes", Type: "boolean"},
				{Name: "tax_group_id", Label: "Tax Group", Type: "char"},
				{Name: "tax_exigibility", Label: "Tax Exigibility", Type: "selection"},
				{Name: "country_id", Label: "Country", Type: "char"},
				{Name: "invoice_label", Label: "Label on Invoices", Type: "char"},
				{Name: "repartition_lines", Label: "Repartition Lines", Type: "json"},
				{Name: "is_active", Label: "Active", Type: "boolean"},
			}},
		},
	)
}
