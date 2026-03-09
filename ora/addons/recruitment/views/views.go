// Package views defines UI view definitions for the recruitment module.
package views

import "ora-erp/kernel"

// Register adds all recruitment view definitions to the view registry.
func Register(vr *kernel.ViewRegistry) {
	vr.Register(
		// ── Applicants ──────────────────────────────────────────
		kernel.ViewDef{
			ID:       "hr_applicant_list",
			Name:     "Applicants",
			Model:    "hr_applicants",
			Module:   "recruitment",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "partner_name", Label: "Applicant Name", Type: "char", Sortable: true, Searchable: true},
					{Name: "email_from", Label: "Email", Type: "char", Searchable: true},
					{Name: "job_id", Label: "Applied Job", Type: "char", Searchable: true},
					{Name: "stage_id", Label: "Stage", Type: "char", Sortable: true},
					{Name: "priority", Label: "Priority", Type: "selection", Sortable: true},
					{Name: "kanban_state", Label: "Kanban State", Type: "selection"},
				},
			},
		},
		kernel.ViewDef{
			ID:       "hr_applicant_form",
			Name:     "Applicant",
			Model:    "hr_applicants",
			Module:   "recruitment",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "partner_name", Label: "Applicant Name", Type: "char", Required: true},
					{Name: "email_from", Label: "Email", Type: "char"},
					{Name: "partner_phone", Label: "Phone", Type: "char"},
					{Name: "partner_mobile", Label: "Mobile", Type: "char"},
					{Name: "job_id", Label: "Applied Job", Type: "char"},
					{Name: "department_id", Label: "Department", Type: "char"},
					{Name: "stage_id", Label: "Stage", Type: "char"},
					{Name: "priority", Label: "Priority", Type: "selection"},
					{Name: "kanban_state", Label: "Kanban State", Type: "selection"},
					{Name: "salary_expected", Label: "Expected Salary", Type: "decimal"},
					{Name: "salary_proposed", Label: "Proposed Salary", Type: "decimal"},
					{Name: "availability", Label: "Availability", Type: "date"},
					{Name: "linkedin_profile", Label: "LinkedIn", Type: "char"},
					{Name: "description", Label: "Description", Type: "text"},
					{Name: "applicant_notes", Label: "Notes", Type: "text"},
					{Name: "is_active", Label: "Active", Type: "boolean"},
				},
			},
		},

		// ── Recruitment Stages ──────────────────────────────────
		kernel.ViewDef{
			ID:       "hr_recruitment_stage_list",
			Name:     "Recruitment Stages",
			Model:    "hr_recruitment_stages",
			Module:   "recruitment",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Stage Name", Type: "char", Sortable: true, Searchable: true},
					{Name: "sequence", Label: "Sequence", Type: "integer", Sortable: true},
					{Name: "fold", Label: "Folded", Type: "boolean"},
					{Name: "hired_stage", Label: "Hired Stage", Type: "boolean"},
					{Name: "is_active", Label: "Active", Type: "boolean"},
				},
			},
		},
		kernel.ViewDef{
			ID:       "hr_recruitment_stage_form",
			Name:     "Recruitment Stage",
			Model:    "hr_recruitment_stages",
			Module:   "recruitment",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Stage Name", Type: "char", Required: true},
					{Name: "sequence", Label: "Sequence", Type: "integer"},
					{Name: "fold", Label: "Folded in Kanban", Type: "boolean"},
					{Name: "hired_stage", Label: "Hired Stage", Type: "boolean"},
					{Name: "legend_blocked", Label: "Red Kanban Label", Type: "char"},
					{Name: "legend_done", Label: "Green Kanban Label", Type: "char"},
					{Name: "legend_normal", Label: "Grey Kanban Label", Type: "char"},
					{Name: "is_active", Label: "Active", Type: "boolean"},
				},
			},
		},
	)
}
