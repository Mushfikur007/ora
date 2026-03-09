package account_test

import (
	"testing"

	"ora-erp/addons/account"
)

func TestModuleName(t *testing.T) {
	m := account.New()
	if m.Name() != "account" {
		t.Errorf("expected module name %q, got %q", "account", m.Name())
	}
}

func TestNewModule(t *testing.T) {
	m := account.New()
	if m == nil {
		t.Fatal("expected non-nil module from New()")
	}
}
