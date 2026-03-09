// Package data provides seed data for the survey module.
package data

import (
	"context"

	"ora-erp/kernel"
)

// Seed inserts demo records into survey tables.
func Seed(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`INSERT INTO surveys (id, title, state, scoring_type, certification)
		 VALUES
			('srv-001', 'Employee Satisfaction Survey', 'open', 'no_scoring', false),
			('srv-002', 'Product Knowledge Certification', 'open', 'scoring_with_answers', true),
			('srv-003', 'Customer Feedback Form', 'draft', 'no_scoring', false)
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO survey_questions (id, survey_id, title, question_type, sequence)
		 VALUES
			('srv-q-001', 'srv-001', 'How satisfied are you with your work environment?', 'simple_choice', 10),
			('srv-q-002', 'srv-001', 'Any suggestions for improvement?', 'text_box', 20),
			('srv-q-003', 'srv-002', 'Which product line has the highest margin?', 'simple_choice', 10)
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO survey_question_answers (id, question_id, value, is_correct, answer_score, sequence)
		 VALUES
			('srv-a-001', 'srv-q-001', 'Very Satisfied', false, 0, 10),
			('srv-a-002', 'srv-q-001', 'Satisfied', false, 0, 20),
			('srv-a-003', 'srv-q-001', 'Neutral', false, 0, 30),
			('srv-a-004', 'srv-q-003', 'Enterprise Suite', true, 10, 10),
			('srv-a-005', 'srv-q-003', 'Basic Plan', false, 0, 20)
		 ON CONFLICT DO NOTHING`,
	}
	for _, q := range queries {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
