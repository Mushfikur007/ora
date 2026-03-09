package expense_test

import (
	"testing"

	"ora-erp/addons/expense"
)

func TestModuleName(t *testing.T) {
	m := expense.New()
	if m.Name() != "expense" {
		t.Errorf("expected module name 'expense', got %q", m.Name())
	}
}

func TestNewModule(t *testing.T) {
	m := expense.New()
	if m == nil {
		t.Fatal("expected non-nil module")
	}
}
