package mail_test

import (
	"testing"

	"ora-erp/addons/mail"
)

func TestModuleName(t *testing.T) {
	m := mail.New()
	if m.Name() != "mail" {
		t.Errorf("expected module name 'mail', got %q", m.Name())
	}
}

func TestNewModule(t *testing.T) {
	m := mail.New()
	if m == nil {
		t.Fatal("expected non-nil module")
	}
}
