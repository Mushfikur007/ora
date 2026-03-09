package project_test

import (
	"testing"

	"ora-erp/addons/project"
)

func TestModuleName(t *testing.T) {
	m := project.New()
	if m.Name() != "project" {
		t.Errorf("expected module name 'project', got %q", m.Name())
	}
}

func TestNewModule(t *testing.T) {
	m := project.New()
	if m == nil {
		t.Fatal("expected non-nil module")
	}
}
