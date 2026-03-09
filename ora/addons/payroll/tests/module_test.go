package payroll_test

import (
	"testing"

	"ora-erp/addons/payroll"
)

func TestModuleName(t *testing.T) {
	m := payroll.New()
	if m.Name() != "payroll" {
		t.Errorf("expected module name 'payroll', got %q", m.Name())
	}
}

func TestNewModule(t *testing.T) {
	m := payroll.New()
	if m == nil {
		t.Fatal("expected non-nil module")
	}
}
