package lunch_test

import (
	"testing"

	"ora-erp/addons/lunch"
)

func TestModuleName(t *testing.T) {
	m := lunch.New()
	if m.Name() != "lunch" {
		t.Errorf("expected module name 'lunch', got %q", m.Name())
	}
}

func TestNewModule(t *testing.T) {
	m := lunch.New()
	if m == nil {
		t.Fatal("expected non-nil module")
	}
}
