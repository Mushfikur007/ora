package recruitment_test

import (
	"testing"

	"ora-erp/addons/recruitment"
)

func TestModuleName(t *testing.T) {
	m := recruitment.New()
	if m.Name() != "recruitment" {
		t.Errorf("expected module name 'recruitment', got %q", m.Name())
	}
}

func TestNewModule(t *testing.T) {
	m := recruitment.New()
	if m == nil {
		t.Fatal("expected non-nil module")
	}
}
