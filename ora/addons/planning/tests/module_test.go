package planning_test

import (
	"testing"

	"ora-erp/addons/planning"
)

func TestModuleName(t *testing.T) {
	m := planning.New()
	if m.Name() != "planning" {
		t.Errorf("expected module name 'planning', got %q", m.Name())
	}
}

func TestNewModule(t *testing.T) {
	m := planning.New()
	if m == nil {
		t.Fatal("expected non-nil module")
	}
}
