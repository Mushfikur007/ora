// Package data provides seed data for the documents module.
package data

import (
	"context"

	"ora-erp/kernel"
)

// Seed inserts demo records into documents tables.
func Seed(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`INSERT INTO document_folders (id, name, description)
		 VALUES
			('folder-001', 'Human Resources', 'HR related documents'),
			('folder-002', 'Finance', 'Financial documents'),
			('folder-003', 'Projects', 'Project documentation')
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO documents (id, name, folder_id, type, mimetype)
		 VALUES
			('doc-001', 'Employee Handbook', 'folder-001', 'binary', 'application/pdf'),
			('doc-002', 'Budget Report Q1', 'folder-002', 'binary', 'application/pdf'),
			('doc-003', 'Project Plan', 'folder-003', 'binary', 'application/pdf')
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO document_facets (id, name, tooltip, sequence)
		 VALUES
			('facet-001', 'Status', 'Document status', 10),
			('facet-002', 'Priority', 'Document priority', 20)
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO document_tags (id, name, facet_id, sequence)
		 VALUES
			('tag-001', 'Draft', 'facet-001', 10),
			('tag-002', 'Final', 'facet-001', 20),
			('tag-003', 'High', 'facet-002', 10)
		 ON CONFLICT DO NOTHING`,
	}
	for _, q := range queries {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
