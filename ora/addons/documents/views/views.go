// Package views defines UI view definitions for the documents module.
package views

import "ora-erp/kernel"

// Register adds all documents view definitions to the view registry.
func Register(vr *kernel.ViewRegistry) {
	vr.Register(
		// ── Documents ───────────────────────────────────────────
		kernel.ViewDef{
			ID:       "document_list",
			Name:     "Documents",
			Model:    "documents",
			Module:   "documents",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Sortable: true, Searchable: true},
					{Name: "folder_id", Label: "Folder", Type: "char", Searchable: true},
					{Name: "owner_id", Label: "Owner", Type: "char"},
					{Name: "type", Label: "Type", Type: "selection", Sortable: true},
					{Name: "mimetype", Label: "MIME Type", Type: "char"},
					{Name: "file_size", Label: "Size", Type: "integer", Sortable: true},
				},
			},
		},
		kernel.ViewDef{
			ID:       "document_form",
			Name:     "Document",
			Model:    "documents",
			Module:   "documents",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Required: true},
					{Name: "folder_id", Label: "Folder", Type: "char", Required: true},
					{Name: "owner_id", Label: "Owner", Type: "char"},
					{Name: "partner_id", Label: "Partner", Type: "char"},
					{Name: "type", Label: "Type", Type: "selection"},
					{Name: "url", Label: "URL", Type: "char"},
					{Name: "mimetype", Label: "MIME Type", Type: "char"},
					{Name: "description", Label: "Description", Type: "text"},
				},
			},
		},

		// ── Folders ─────────────────────────────────────────────
		kernel.ViewDef{
			ID:       "document_folder_list",
			Name:     "Folders",
			Model:    "document_folders",
			Module:   "documents",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Sortable: true, Searchable: true},
					{Name: "parent_folder_id", Label: "Parent Folder", Type: "char"},
					{Name: "company_id", Label: "Company", Type: "char"},
					{Name: "sequence", Label: "Sequence", Type: "integer", Sortable: true},
				},
			},
		},
		kernel.ViewDef{
			ID:       "document_folder_form",
			Name:     "Folder",
			Model:    "document_folders",
			Module:   "documents",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Required: true},
					{Name: "parent_folder_id", Label: "Parent Folder", Type: "char"},
					{Name: "company_id", Label: "Company", Type: "char"},
					{Name: "description", Label: "Description", Type: "text"},
					{Name: "sequence", Label: "Sequence", Type: "integer"},
					{Name: "user_specific", Label: "User Specific", Type: "boolean"},
				},
			},
		},
	)
}
