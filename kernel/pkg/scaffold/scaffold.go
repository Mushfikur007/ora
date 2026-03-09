// Package scaffold generates the file structure for new ORA ERP modules.
//
// It creates a complete, runnable module skeleton with manifest, Go code,
// permissions, UI extensions, Dockerfile, and README.
package scaffold

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"
	"time"
)

// Config holds the parameters for scaffolding a new module.
type Config struct {
	Name        string // module name (e.g. "inventory")
	Description string // short description
	Author      string // author name
	OutputDir   string // directory to create the module in
	KernelPath  string // relative path to kernel (for go.mod replace)
}

// Generate creates a complete module scaffold on disk.
func Generate(cfg Config) error {
	if cfg.Name == "" {
		return fmt.Errorf("module name is required")
	}
	if cfg.Description == "" {
		cfg.Description = cfg.Name + " module"
	}
	if cfg.Author == "" {
		cfg.Author = "ORA Team"
	}
	if cfg.OutputDir == "" {
		cfg.OutputDir = "."
	}
	if cfg.KernelPath == "" {
		cfg.KernelPath = "../../kernel"
	}

	moduleDir := filepath.Join(cfg.OutputDir, cfg.Name)

	// Create directory tree
	dirs := []string{
		"api",
		"services",
		"models",
		"migrations",
		"ui",
	}
	for _, d := range dirs {
		if err := os.MkdirAll(filepath.Join(moduleDir, d), 0o755); err != nil {
			return fmt.Errorf("mkdir %s: %w", d, err)
		}
	}

	data := templateData{
		Name:        cfg.Name,
		NameTitle:   toTitle(cfg.Name),
		Description: cfg.Description,
		Author:      cfg.Author,
		KernelPath:  cfg.KernelPath,
		Year:        time.Now().Year(),
	}

	// Generate all template files
	files := []struct {
		path    string
		content string
	}{
		{"manifest.json", tplManifest},
		{"module.go", tplModule},
		{"api/handler.go", tplHandler},
		{"services/service.go", tplService},
		{"models/model.go", tplModel},
		{"migrations/001_initial.go", tplMigration},
		{"permissions.yaml", tplPermissions},
		{"ui/extensions.json", tplUIExtensions},
		{"go.mod", tplGoMod},
		{"Dockerfile", tplDockerfile},
		{"README.md", tplReadme},
		{".env", tplDotEnv},
	}

	for _, f := range files {
		outPath := filepath.Join(moduleDir, f.path)
		if err := renderTemplate(outPath, f.content, data); err != nil {
			return fmt.Errorf("render %s: %w", f.path, err)
		}
	}

	return nil
}

type templateData struct {
	Name        string
	NameTitle   string
	Description string
	Author      string
	KernelPath  string
	Year        int
}

func renderTemplate(outPath, tmplContent string, data templateData) error {
	t, err := template.New(filepath.Base(outPath)).Parse(tmplContent)
	if err != nil {
		return fmt.Errorf("parse template: %w", err)
	}

	f, err := os.Create(outPath)
	if err != nil {
		return fmt.Errorf("create file: %w", err)
	}
	defer f.Close()

	return t.Execute(f, data)
}

func toTitle(s string) string {
	if s == "" {
		return ""
	}
	words := strings.Split(s, "_")
	for i, w := range words {
		if len(w) > 0 {
			words[i] = strings.ToUpper(w[:1]) + w[1:]
		}
	}
	return strings.Join(words, "")
}
