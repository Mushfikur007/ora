// Package views defines UI view definitions for the survey module.
package views

import "ora-erp/kernel"

// Register adds all survey view definitions to the view registry.
func Register(vr *kernel.ViewRegistry) {
	vr.Register(
		// ── Surveys ─────────────────────────────────────────────
		kernel.ViewDef{
			ID:       "survey_list",
			Name:     "Surveys",
			Model:    "surveys",
			Module:   "survey",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "title", Label: "Title", Type: "char", Sortable: true, Searchable: true},
					{Name: "state", Label: "Status", Type: "selection", Sortable: true},
					{Name: "scoring_type", Label: "Scoring", Type: "selection"},
					{Name: "certification", Label: "Certification", Type: "boolean"},
					{Name: "answer_count", Label: "Answers", Type: "integer", Sortable: true},
					{Name: "success_ratio", Label: "Success Rate", Type: "decimal"},
				},
			},
		},
		kernel.ViewDef{
			ID:       "survey_form",
			Name:     "Survey",
			Model:    "surveys",
			Module:   "survey",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "title", Label: "Title", Type: "char", Required: true},
					{Name: "description", Label: "Description", Type: "text"},
					{Name: "description_done", Label: "End Message", Type: "text"},
					{Name: "state", Label: "Status", Type: "selection"},
					{Name: "access_mode", Label: "Access Mode", Type: "selection"},
					{Name: "questions_layout", Label: "Layout", Type: "selection"},
					{Name: "scoring_type", Label: "Scoring", Type: "selection"},
					{Name: "scoring_success_min", Label: "Min Score (%)", Type: "decimal"},
					{Name: "certification", Label: "Certification", Type: "boolean"},
					{Name: "is_time_limited", Label: "Time Limit", Type: "boolean"},
					{Name: "time_limit", Label: "Minutes", Type: "decimal"},
					{Name: "is_attempts_limited", Label: "Limit Attempts", Type: "boolean"},
					{Name: "attempts_limit", Label: "Max Attempts", Type: "integer"},
				},
			},
		},

		// ── Survey Questions ────────────────────────────────────
		kernel.ViewDef{
			ID:       "survey_question_list",
			Name:     "Questions",
			Model:    "survey_questions",
			Module:   "survey",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "title", Label: "Question", Type: "char", Sortable: true, Searchable: true},
					{Name: "survey_id", Label: "Survey", Type: "char"},
					{Name: "question_type", Label: "Type", Type: "selection"},
					{Name: "sequence", Label: "Sequence", Type: "integer", Sortable: true},
					{Name: "constr_mandatory", Label: "Mandatory", Type: "boolean"},
				},
			},
		},
		kernel.ViewDef{
			ID:       "survey_question_form",
			Name:     "Question",
			Model:    "survey_questions",
			Module:   "survey",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "title", Label: "Question", Type: "char", Required: true},
					{Name: "survey_id", Label: "Survey", Type: "char"},
					{Name: "question_type", Label: "Type", Type: "selection"},
					{Name: "sequence", Label: "Sequence", Type: "integer"},
					{Name: "description", Label: "Description", Type: "text"},
					{Name: "constr_mandatory", Label: "Mandatory", Type: "boolean"},
					{Name: "scoring_type", Label: "Scoring", Type: "selection"},
					{Name: "answer_score", Label: "Score", Type: "decimal"},
					{Name: "is_conditional", Label: "Conditional", Type: "boolean"},
					{Name: "placeholder", Label: "Placeholder", Type: "char"},
				},
			},
		},

		// ── Survey User Inputs ──────────────────────────────────
		kernel.ViewDef{
			ID:       "survey_user_input_list",
			Name:     "Participations",
			Model:    "survey_user_inputs",
			Module:   "survey",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "survey_id", Label: "Survey", Type: "char"},
					{Name: "partner_id", Label: "Partner", Type: "char"},
					{Name: "email", Label: "Email", Type: "char", Searchable: true},
					{Name: "state", Label: "Status", Type: "selection", Sortable: true},
					{Name: "scoring_total", Label: "Score", Type: "decimal", Sortable: true},
					{Name: "scoring_success", Label: "Passed", Type: "boolean"},
				},
			},
		},
		kernel.ViewDef{
			ID:       "survey_user_input_form",
			Name:     "Participation",
			Model:    "survey_user_inputs",
			Module:   "survey",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "survey_id", Label: "Survey", Type: "char", Required: true},
					{Name: "partner_id", Label: "Partner", Type: "char"},
					{Name: "email", Label: "Email", Type: "char"},
					{Name: "nickname", Label: "Nickname", Type: "char"},
					{Name: "state", Label: "Status", Type: "selection"},
					{Name: "scoring_total", Label: "Score", Type: "decimal", Readonly: true},
					{Name: "scoring_percentage", Label: "Score (%)", Type: "decimal", Readonly: true},
					{Name: "scoring_success", Label: "Passed", Type: "boolean", Readonly: true},
					{Name: "start_datetime", Label: "Start", Type: "datetime"},
					{Name: "end_datetime", Label: "End", Type: "datetime"},
				},
			},
		},
	)
}
