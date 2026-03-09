package sign_test

import (
	"testing"

	"ora-erp/addons/sign"
)

func TestModuleName(t *testing.T) {
	m := sign.New()
	if m.Name() != "sign" {
		t.Errorf("expected module name 'sign', got %q", m.Name())
	}
}

func TestNewModule(t *testing.T) {
	m := sign.New()
	if m == nil {
		t.Fatal("expected non-nil module")
	}
}
