// Command erp is the developer CLI for the ORA ERP module platform.
//
// Usage:
//
//	erp module create <name>      Scaffold a new module
//	erp module list               List installed modules
//	erp module install <path>     Install a module to the kernel
//	erp module enable <name>      Enable an installed module
//	erp module disable <name>     Disable a module
//	erp module build              Build the module in the current directory
//	erp module test               Run module tests
//	erp module dev                Run module in development mode with hot reload
//	erp version                   Print version
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"ora-erp/kernel/pkg/scaffold"
)

const version = "0.1.0"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	var err error
	switch os.Args[1] {
	case "module":
		err = handleModule(os.Args[2:])
	case "version":
		fmt.Printf("erp cli v%s\n", version)
	case "help", "--help", "-h":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Print(`ORA ERP Module Developer CLI

Usage:
  erp <command> [arguments]

Commands:
  module create <name>     Scaffold a new module
  module list              List installed modules (requires running kernel)
  module install <path>    Install a module to the kernel
  module enable <name>     Enable an installed module
  module disable <name>    Disable a module
  module build             Build the current module
  module test              Run module tests
  module dev               Run in development mode
  version                  Print CLI version
  help                     Show this help

Environment:
  ORA_KERNEL_URL   Kernel API address (default: http://localhost:8080)
  ORA_MODULE_TOKEN Authentication token for kernel API

Examples:
  erp module create inventory
  erp module dev
  erp module build
  erp module install ./modules/inventory
  erp module enable inventory
`)
}

// ──────────────────────── Module sub-commands ─────────────────────

func handleModule(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("module subcommand required (create, list, install, enable, disable, build, test, dev)")
	}

	switch args[0] {
	case "create":
		return cmdModuleCreate(args[1:])
	case "list":
		return cmdModuleList()
	case "install":
		return cmdModuleInstall(args[1:])
	case "enable":
		return cmdModuleEnable(args[1:])
	case "disable":
		return cmdModuleDisable(args[1:])
	case "build":
		return cmdModuleBuild(args[1:])
	case "test":
		return cmdModuleTest(args[1:])
	case "dev":
		return cmdModuleDev(args[1:])
	default:
		return fmt.Errorf("unknown module subcommand: %s", args[0])
	}
}

// ──────────────────────── create ──────────────────────────────────

func cmdModuleCreate(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: erp module create <name> [--description <desc>] [--author <author>] [--output <dir>]")
	}

	name := args[0]
	description := ""
	author := ""
	outputDir := "."

	// Parse optional flags
	for i := 1; i < len(args); i++ {
		switch args[i] {
		case "--description", "-d":
			if i+1 < len(args) {
				i++
				description = args[i]
			}
		case "--author", "-a":
			if i+1 < len(args) {
				i++
				author = args[i]
			}
		case "--output", "-o":
			if i+1 < len(args) {
				i++
				outputDir = args[i]
			}
		}
	}

	// Compute relative path to kernel for go.mod replace directive
	kernelPath := computeKernelPath(outputDir, name)

	cfg := scaffold.Config{
		Name:        name,
		Description: description,
		Author:      author,
		OutputDir:   outputDir,
		KernelPath:  kernelPath,
	}

	fmt.Printf("Creating module '%s'...\n", name)

	if err := scaffold.Generate(cfg); err != nil {
		return fmt.Errorf("scaffold: %w", err)
	}

	moduleDir := filepath.Join(outputDir, name)
	abs, _ := filepath.Abs(moduleDir)

	fmt.Printf(`
✓ Module '%s' created at %s

Next steps:
  cd %s
  go mod tidy
  erp module dev

`, name, abs, moduleDir)

	return nil
}

// computeKernelPath figures out the relative path from the new module
// directory to the kernel root (for go.mod replace directive).
func computeKernelPath(outputDir, moduleName string) string {
	// Look for a go.mod with "ora-erp/kernel" in ancestor directories
	absOut, err := filepath.Abs(filepath.Join(outputDir, moduleName))
	if err != nil {
		return "../../kernel"
	}

	dir := filepath.Dir(absOut)
	for i := 0; i < 5; i++ {
		candidate := filepath.Join(dir, "kernel", "go.mod")
		if data, err := os.ReadFile(candidate); err == nil {
			if strings.Contains(string(data), "ora-erp/kernel") {
				rel, _ := filepath.Rel(absOut, filepath.Join(dir, "kernel"))
				return rel
			}
		}
		dir = filepath.Dir(dir)
	}

	return "../../kernel"
}

// ──────────────────────── list ────────────────────────────────────

func cmdModuleList() error {
	resp, err := kernelGet("/api/v1/modules")
	if err != nil {
		return fmt.Errorf("cannot reach kernel: %w\n\nIs the kernel running? Set ORA_KERNEL_URL if not using default", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("kernel returned %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		Data []struct {
			Name    string `json:"name"`
			Version string `json:"version"`
			Status  string `json:"status"`
			URL     string `json:"url"`
		} `json:"data"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		// Raw output fallback
		fmt.Println(string(body))
		return nil
	}

	if len(result.Data) == 0 {
		fmt.Println("No modules installed.")
		return nil
	}

	fmt.Printf("%-20s %-10s %-10s %s\n", "NAME", "VERSION", "STATUS", "URL")
	fmt.Println(strings.Repeat("─", 60))
	for _, m := range result.Data {
		fmt.Printf("%-20s %-10s %-10s %s\n", m.Name, m.Version, m.Status, m.URL)
	}

	return nil
}

// ──────────────────────── install ─────────────────────────────────

func cmdModuleInstall(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: erp module install <path-or-name>")
	}

	target := args[0]

	// Check if target is a local directory with a manifest.json
	manifestPath := filepath.Join(target, "manifest.json")
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return fmt.Errorf("cannot read %s: %w\n\nMake sure you point to a module directory with manifest.json", manifestPath, err)
	}

	var manifest struct {
		Name    string `json:"name"`
		Version string `json:"version"`
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		return fmt.Errorf("invalid manifest.json: %w", err)
	}

	// Determine the module URL — for install, we need the running module address
	moduleURL := ""
	for i := 1; i < len(args); i++ {
		if args[i] == "--url" && i+1 < len(args) {
			moduleURL = args[i+1]
		}
	}
	if moduleURL == "" {
		moduleURL = fmt.Sprintf("http://localhost:9000")
	}

	payload := map[string]interface{}{
		"name":     manifest.Name,
		"version":  manifest.Version,
		"url":      moduleURL,
		"manifest": json.RawMessage(data),
	}

	resp, err := kernelPost("/api/v1/modules/install", payload)
	if err != nil {
		return fmt.Errorf("cannot reach kernel: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return fmt.Errorf("install failed (%d): %s", resp.StatusCode, string(body))
	}

	fmt.Printf("✓ Module '%s' v%s installed successfully\n", manifest.Name, manifest.Version)
	return nil
}

// ──────────────────────── enable / disable ────────────────────────

func cmdModuleEnable(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: erp module enable <name>")
	}
	return toggleModule(args[0], "enable")
}

func cmdModuleDisable(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: erp module disable <name>")
	}
	return toggleModule(args[0], "disable")
}

func toggleModule(name, action string) error {
	resp, err := kernelPost(fmt.Sprintf("/api/v1/modules/%s/%s", name, action), nil)
	if err != nil {
		return fmt.Errorf("cannot reach kernel: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return fmt.Errorf("%s failed (%d): %s", action, resp.StatusCode, string(body))
	}

	fmt.Printf("✓ Module '%s' %sd\n", name, action)
	return nil
}

// ──────────────────────── build ──────────────────────────────────

func cmdModuleBuild(args []string) error {
	dir := "."
	if len(args) > 0 {
		dir = args[0]
	}

	// Verify this is a module directory
	if _, err := os.Stat(filepath.Join(dir, "manifest.json")); err != nil {
		return fmt.Errorf("no manifest.json found in %s — is this a module directory?", dir)
	}

	// Read module name from manifest
	data, _ := os.ReadFile(filepath.Join(dir, "manifest.json"))
	var manifest struct {
		Name string `json:"name"`
	}
	json.Unmarshal(data, &manifest)

	outputName := manifest.Name + "-module"
	if manifest.Name == "" {
		outputName = "module"
	}

	fmt.Printf("Building module '%s'...\n", manifest.Name)

	cmd := exec.Command("go", "build", "-o", outputName, ".")
	cmd.Dir = dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("build failed: %w", err)
	}

	abs, _ := filepath.Abs(filepath.Join(dir, outputName))
	fmt.Printf("✓ Built: %s\n", abs)
	return nil
}

// ──────────────────────── test ───────────────────────────────────

func cmdModuleTest(args []string) error {
	dir := "."
	if len(args) > 0 {
		dir = args[0]
	}

	fmt.Println("Running module tests...")

	cmd := exec.Command("go", "test", "-v", "-count=1", "./...")
	cmd.Dir = dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("tests failed: %w", err)
	}

	fmt.Println("✓ All tests passed")
	return nil
}

// ──────────────────────── dev ────────────────────────────────────

func cmdModuleDev(args []string) error {
	dir := "."
	if len(args) > 0 {
		dir = args[0]
	}

	// Verify this is a module directory
	if _, err := os.Stat(filepath.Join(dir, "manifest.json")); err != nil {
		return fmt.Errorf("no manifest.json found in %s — is this a module directory?", dir)
	}

	// Read module name from manifest
	data, _ := os.ReadFile(filepath.Join(dir, "manifest.json"))
	var manifest struct {
		Name string `json:"name"`
	}
	json.Unmarshal(data, &manifest)

	// Load .env if present
	loadDotEnv(filepath.Join(dir, ".env"))

	fmt.Printf("Starting module '%s' in development mode...\n", manifest.Name)
	fmt.Println("Press Ctrl+C to stop")

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cmd := exec.CommandContext(ctx, "go", "run", ".")
	cmd.Dir = dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// Pass through module env vars
	cmd.Env = os.Environ()
	if os.Getenv("ORA_LOG_LEVEL") == "" {
		cmd.Env = append(cmd.Env, "ORA_LOG_LEVEL=debug")
	}

	if err := cmd.Run(); err != nil {
		// Context cancelled is expected on Ctrl+C
		if ctx.Err() != nil {
			fmt.Println("\n✓ Module stopped")
			return nil
		}
		return fmt.Errorf("module exited with error: %w", err)
	}

	return nil
}

// ──────────────────────── HTTP helpers ────────────────────────────

func kernelURL() string {
	if u := os.Getenv("ORA_KERNEL_URL"); u != "" {
		return u
	}
	return "http://localhost:8080"
}

func kernelGet(path string) (*http.Response, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequest(http.MethodGet, kernelURL()+path, nil)
	if err != nil {
		return nil, err
	}
	if token := os.Getenv("ORA_MODULE_TOKEN"); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return client.Do(req)
}

func kernelPost(path string, body interface{}) (*http.Response, error) {
	client := &http.Client{Timeout: 10 * time.Second}

	var bodyReader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		bodyReader = strings.NewReader(string(data))
	}

	req, err := http.NewRequest(http.MethodPost, kernelURL()+path, bodyReader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if token := os.Getenv("ORA_MODULE_TOKEN"); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return client.Do(req)
}

// loadDotEnv reads a .env file and sets environment variables.
func loadDotEnv(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}

	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])
		// Only set if not already defined in the environment
		if os.Getenv(key) == "" {
			os.Setenv(key, val)
		}
	}
}
