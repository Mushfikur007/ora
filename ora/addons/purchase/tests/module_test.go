package purchase_test

import (
	"testing"

	"ora-erp/addons/purchase"
)

func TestModuleName(t *testing.T) {
	m := purchase.New()
	if m.Name() != "purchase" {
		t.Errorf("expected module name 'purchase', got %q", m.Name())
	}
}

func TestNewModule(t *testing.T) {
	m := purchase.New()
	if m == nil {
		t.Fatal("expected non-nil module")
	}
}
