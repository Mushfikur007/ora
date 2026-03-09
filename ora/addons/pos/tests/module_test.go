package pos_test

import (
	"testing"

	"ora-erp/addons/pos"
)

func TestModuleName(t *testing.T) {
	m := pos.New()
	if m.Name() != "pos" {
		t.Errorf("expected module name 'pos', got %q", m.Name())
	}
}

func TestNewModule(t *testing.T) {
	m := pos.New()
	if m == nil {
		t.Fatal("expected non-nil module")
	}
}
