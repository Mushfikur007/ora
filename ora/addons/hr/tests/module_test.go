package hr_test

import (
	"testing"

	"ora-erp/addons/hr"
)

func TestModuleName(t *testing.T) {
	m := hr.New()
	if m.Name() != "hr" {
		t.Errorf("expected module name 'hr', got %q", m.Name())
	}
}

func TestNewModule(t *testing.T) {
	m := hr.New()
	if m == nil {
		t.Fatal("expected non-nil module")
	}
}
