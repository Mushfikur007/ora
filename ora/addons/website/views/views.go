// Package views defines UI view definitions for the website module.
package views

import "ora-erp/kernel"

// Register adds all website view definitions to the view registry.
func Register(vr *kernel.ViewRegistry) {
	vr.Register(
		// ── Websites ────────────────────────────────────────────
		kernel.ViewDef{
			ID:       "website_list",
			Name:     "Websites",
			Model:    "websites",
			Module:   "website",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Sortable: true, Searchable: true},
					{Name: "domain", Label: "Domain", Type: "char", Searchable: true},
					{Name: "default_lang_id", Label: "Default Language", Type: "char"},
					{Name: "is_active", Label: "Active", Type: "boolean"},
				},
			},
		},
		kernel.ViewDef{
			ID:       "website_form",
			Name:     "Website",
			Model:    "websites",
			Module:   "website",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Required: true},
					{Name: "domain", Label: "Domain", Type: "char"},
					{Name: "company_id", Label: "Company", Type: "char"},
					{Name: "default_lang_id", Label: "Default Language", Type: "char"},
					{Name: "homepage_url", Label: "Homepage URL", Type: "char"},
					{Name: "google_analytics_key", Label: "Google Analytics", Type: "char"},
					{Name: "cdn_activated", Label: "CDN Activated", Type: "boolean"},
					{Name: "cdn_url", Label: "CDN URL", Type: "char"},
					{Name: "cookies_bar", Label: "Cookies Bar", Type: "boolean"},
					{Name: "is_active", Label: "Active", Type: "boolean"},
				},
			},
		},

		// ── Pages ───────────────────────────────────────────────
		kernel.ViewDef{
			ID:       "website_page_list",
			Name:     "Pages",
			Model:    "website_pages",
			Module:   "website",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Sortable: true, Searchable: true},
					{Name: "url", Label: "URL", Type: "char", Searchable: true},
					{Name: "website_id", Label: "Website", Type: "char"},
					{Name: "is_published", Label: "Published", Type: "boolean", Sortable: true},
				},
			},
		},
		kernel.ViewDef{
			ID:       "website_page_form",
			Name:     "Page",
			Model:    "website_pages",
			Module:   "website",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Required: true},
					{Name: "url", Label: "URL", Type: "char", Required: true},
					{Name: "website_id", Label: "Website", Type: "char"},
					{Name: "is_published", Label: "Published", Type: "boolean"},
					{Name: "date_publish", Label: "Publish Date", Type: "datetime"},
					{Name: "seo_name", Label: "SEO Name", Type: "char"},
					{Name: "website_meta_title", Label: "Meta Title", Type: "char"},
					{Name: "website_meta_description", Label: "Meta Description", Type: "text"},
				},
			},
		},

		// ── Menus ───────────────────────────────────────────────
		kernel.ViewDef{
			ID:       "website_menu_list",
			Name:     "Menus",
			Model:    "website_menus",
			Module:   "website",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Sortable: true, Searchable: true},
					{Name: "url", Label: "URL", Type: "char"},
					{Name: "parent_id", Label: "Parent", Type: "char"},
					{Name: "sequence", Label: "Sequence", Type: "integer", Sortable: true},
				},
			},
		},
		kernel.ViewDef{
			ID:       "website_menu_form",
			Name:     "Menu",
			Model:    "website_menus",
			Module:   "website",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Required: true},
					{Name: "url", Label: "URL", Type: "char"},
					{Name: "new_window", Label: "New Window", Type: "boolean"},
					{Name: "sequence", Label: "Sequence", Type: "integer"},
					{Name: "parent_id", Label: "Parent", Type: "char"},
					{Name: "website_id", Label: "Website", Type: "char"},
					{Name: "is_mega_menu", Label: "Mega Menu", Type: "boolean"},
				},
			},
		},

		// ── Visitors ────────────────────────────────────────────
		kernel.ViewDef{
			ID:       "website_visitor_list",
			Name:     "Visitors",
			Model:    "website_visitors",
			Module:   "website",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Sortable: true, Searchable: true},
					{Name: "website_id", Label: "Website", Type: "char"},
					{Name: "page_count", Label: "Page Views", Type: "integer", Sortable: true},
					{Name: "visit_count", Label: "Visits", Type: "integer", Sortable: true},
					{Name: "is_connected", Label: "Connected", Type: "boolean"},
				},
			},
		},
		kernel.ViewDef{
			ID:       "website_visitor_form",
			Name:     "Visitor",
			Model:    "website_visitors",
			Module:   "website",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char"},
					{Name: "website_id", Label: "Website", Type: "char"},
					{Name: "email", Label: "Email", Type: "char"},
					{Name: "mobile", Label: "Mobile", Type: "char"},
					{Name: "country_id", Label: "Country", Type: "char"},
					{Name: "page_count", Label: "Page Views", Type: "integer", Readonly: true},
					{Name: "visit_count", Label: "Visits", Type: "integer", Readonly: true},
					{Name: "last_connection_datetime", Label: "Last Connection", Type: "datetime", Readonly: true},
				},
			},
		},

		// ── Redirects ───────────────────────────────────────────
		kernel.ViewDef{
			ID:       "website_redirect_list",
			Name:     "Redirects",
			Model:    "website_redirects",
			Module:   "website",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "url_from", Label: "From URL", Type: "char", Sortable: true, Searchable: true},
					{Name: "url_to", Label: "To URL", Type: "char", Searchable: true},
					{Name: "redirect_type", Label: "Type", Type: "selection", Sortable: true},
					{Name: "is_active", Label: "Active", Type: "boolean"},
				},
			},
		},
		kernel.ViewDef{
			ID:       "website_redirect_form",
			Name:     "Redirect",
			Model:    "website_redirects",
			Module:   "website",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "url_from", Label: "From URL", Type: "char", Required: true},
					{Name: "url_to", Label: "To URL", Type: "char", Required: true},
					{Name: "redirect_type", Label: "Type", Type: "selection"},
					{Name: "website_id", Label: "Website", Type: "char"},
					{Name: "is_active", Label: "Active", Type: "boolean"},
				},
			},
		},
	)
}
