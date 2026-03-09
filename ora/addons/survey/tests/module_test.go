package survey_test

import (
	"testing"

	"ora-erp/addons/survey"
)

func TestModuleName(t *testing.T) {
	m := survey.New()
	if m.Name() != "survey" {
		t.Errorf("expected module name 'survey', got %q", m.Name())
	}
}

func TestNewModule(t *testing.T) {
	m := survey.New()
	if m == nil {
		t.Fatal("expected non-nil module")
	}
}
