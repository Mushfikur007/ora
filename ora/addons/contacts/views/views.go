// Package views defines UI view definitions for the contacts module.
package views

import "ora-erp/kernel"

// Register adds all contacts view definitions to the view registry.
func Register(vr *kernel.ViewRegistry) {
	vr.Register(
		// ── Partners ────────────────────────────────────────────
		kernel.ViewDef{
			ID:       "res_partner_list",
			Name:     "Contacts",
			Model:    "res_partners",
			Module:   "contacts",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Sortable: true, Searchable: true},
					{Name: "email", Label: "Email", Type: "char", Searchable: true},
					{Name: "phone", Label: "Phone", Type: "char"},
					{Name: "city", Label: "City", Type: "char", Searchable: true},
					{Name: "country_id", Label: "Country", Type: "char"},
					{Name: "company_type", Label: "Type", Type: "selection", Sortable: true},
					{Name: "is_company", Label: "Company", Type: "boolean"},
				},
			},
		},
		kernel.ViewDef{
			ID:       "res_partner_form",
			Name:     "Contact",
			Model:    "res_partners",
			Module:   "contacts",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Required: true},
					{Name: "company_type", Label: "Type", Type: "selection"},
					{Name: "is_company", Label: "Is Company", Type: "boolean"},
					{Name: "parent_id", Label: "Company", Type: "char"},
					{Name: "street", Label: "Street", Type: "char"},
					{Name: "street2", Label: "Street 2", Type: "char"},
					{Name: "city", Label: "City", Type: "char"},
					{Name: "state_id", Label: "State", Type: "char"},
					{Name: "zip", Label: "Zip", Type: "char"},
					{Name: "country_id", Label: "Country", Type: "char"},
					{Name: "email", Label: "Email", Type: "char"},
					{Name: "phone", Label: "Phone", Type: "char"},
					{Name: "mobile", Label: "Mobile", Type: "char"},
					{Name: "website", Label: "Website", Type: "char"},
					{Name: "vat", Label: "Tax ID", Type: "char"},
					{Name: "function", Label: "Job Position", Type: "char"},
					{Name: "title", Label: "Title", Type: "char"},
				},
			},
		},

		// ── Partner Bank Accounts ───────────────────────────────
		kernel.ViewDef{
			ID:       "res_partner_bank_list",
			Name:     "Bank Accounts",
			Model:    "res_partner_banks",
			Module:   "contacts",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "partner_id", Label: "Partner", Type: "char"},
					{Name: "acc_number", Label: "Account Number", Type: "char", Searchable: true},
					{Name: "bank_name", Label: "Bank", Type: "char"},
					{Name: "acc_holder_name", Label: "Holder", Type: "char"},
				},
			},
		},
		kernel.ViewDef{
			ID:       "res_partner_bank_form",
			Name:     "Bank Account",
			Model:    "res_partner_banks",
			Module:   "contacts",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "partner_id", Label: "Partner", Type: "char", Required: true},
					{Name: "acc_number", Label: "Account Number", Type: "char", Required: true},
					{Name: "acc_holder_name", Label: "Holder Name", Type: "char"},
					{Name: "bank_id", Label: "Bank", Type: "char"},
					{Name: "bank_name", Label: "Bank Name", Type: "char"},
					{Name: "bank_bic", Label: "BIC", Type: "char"},
					{Name: "currency_id", Label: "Currency", Type: "char"},
				},
			},
		},
	)
}
