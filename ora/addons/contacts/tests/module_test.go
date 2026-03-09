package contacts_test

import (
	"testing"

	"ora-erp/addons/contacts"
)

func TestModuleName(t *testing.T) {
	m := contacts.New()
	if m.Name() != "contacts" {
		t.Errorf("expected module name 'contacts', got %q", m.Name())
	}
}

func TestNewModule(t *testing.T) {
	m := contacts.New()
	if m == nil {
		t.Fatal("expected non-nil module")
	}
}
