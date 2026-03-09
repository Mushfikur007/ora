# ORA ERP Module Development Platform

## Table of Contents

1. [Architecture](#1-architecture)
2. [Developer Experience (DX)](#2-developer-experience)
3. [User Experience (UX)](#3-user-experience)
4. [Module SDK](#4-module-sdk)
5. [CLI Tool](#5-cli-tool)
6. [Module Structure](#6-module-structure)
7. [Module Lifecycle](#7-module-lifecycle)
8. [UI Extension System](#8-ui-extension-system)
9. [Example Module — Inventory](#9-example-module)
10. [Developer Workflow](#10-developer-workflow)
11. [Best Practices](#11-best-practices)

---

## 1. Architecture

### System Overview

The ORA ERP platform follows a **modular kernel + plugin** architecture. The kernel provides core infrastructure; modules extend it with business functionality.

```
┌─────────────────────────────────────────────────────────────┐
│                      Frontend (SPA)                         │
│  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐       │
│  │ Shell UI │ │ Module A │ │ Module B │ │ Settings │       │
│  │  Layout  │ │   Pages  │ │   Pages  │ │   Panel  │       │
│  └──────────┘ └──────────┘ └──────────┘ └──────────┘       │
└────────────────────────┬────────────────────────────────────┘
                         │ HTTP
┌────────────────────────▼────────────────────────────────────┐
│                    KERNEL (Go)                              │
│  ┌───────────┐ ┌───────────┐ ┌───────────┐ ┌────────────┐  │
│  │  Gateway   │ │   Auth    │ │   RBAC    │ │  Tenant    │  │
│  │  (proxy)   │ │   (JWT)   │ │           │ │  Manager   │  │
│  ├───────────┤ ├───────────┤ ├───────────┤ ├────────────┤  │
│  │  Module   │ │  Config   │ │  Event    │ │ Observ-    │  │
│  │  Registry │ │  Store    │ │  Bus      │ │ ability    │  │
│  └───────────┘ └───────────┘ └───────────┘ └────────────┘  │
└───────┬─────────────┬──────────────┬───────────────────────┘
        │             │              │
   ┌────▼────┐   ┌────▼────┐   ┌────▼────┐
   │ Module  │   │ Module  │   │ Module  │   ← Separate processes
   │ Service │   │ Service │   │ Service │
   │  :9001  │   │  :9002  │   │  :9003  │
   └────┬────┘   └────┬────┘   └────┬────┘
        │             │              │
   ┌────▼─────────────▼──────────────▼────┐
   │          Redis  │  NATS              │
   │        (data)   │  (events)          │
   └──────────────────────────────────────┘
```

### Key Architectural Decisions

| Decision | Choice | Rationale |
|----------|--------|-----------|
| Module isolation | Separate processes | Crash isolation, independent deployment |
| Inter-module communication | Events (NATS) | Loose coupling, async-first |
| Data storage | Redis per-tenant | Fast, simple, tenant-isolated by key prefix |
| Authentication | JWT via kernel | Single auth boundary |
| API routing | Kernel gateway proxy | Centralized rate limiting, auth, routing |
| Module SDK | Go library (`pkg/sdk`) | Type safety, single-import DX |

### Request Flow

1. Client sends `GET /api/v1/inventory/products` to kernel
2. Kernel gateway authenticates JWT, resolves tenant, checks RBAC
3. Gateway proxies to the inventory module at `http://module:9001/products`
4. Module receives the request with injected headers:
   - `X-Tenant-ID`, `X-User-ID`, `X-User-Roles`, `X-Request-ID`
5. Module processes request using SDK services (Store, Cache, Events)
6. Response flows back through the gateway to the client

### Event Flow

1. Module A publishes: `ctx.Events().Publish(ctx, "order.completed", data)`
2. NATS subject: `ora.{tenant_id}.order.completed`
3. Module B subscribed: `ctx.Events().Subscribe("order.completed", handler)`
4. Handler receives: `Event{Type, TenantID, Data, Metadata}`

---

## 2. Developer Experience

### Design Principles

1. **Zero boilerplate** — `sdk.Run(&MyModule{})` is all you need
2. **Single import** — one package (`pkg/sdk`) provides everything
3. **CLI-first** — `erp module create inventory` scaffolds a complete module
4. **Convention over configuration** — sensible defaults for everything
5. **Type-safe** — compile-time checks, no string-based configuration
6. **Self-documenting** — GoDoc on every public method with usage examples

### Getting Started (30 seconds)

```bash
# Install the CLI
go install ora-erp/kernel/cmd/erp@latest

# Create a module
erp module create inventory --description "Product and stock management"

# Run in dev mode
cd inventory
erp module dev
```

### Module SDK API Surface

The entire SDK is accessible through a single `ModuleContext` object:

```go
func (m *MyModule) Init(ctx *sdk.ModuleContext) error {
    ctx.Router()       // → *Router       — HTTP route registration
    ctx.Events()       // → *EventBus     — publish/subscribe events
    ctx.Store()        // → *Datastore    — tenant-scoped persistence
    ctx.Cache()        // → *Cache        — fast key-value cache
    ctx.Log()          // → *slog.Logger  — structured logging
    ctx.Config()       // → *ConfigAccessor — module settings
    ctx.Permissions()  // → *PermissionManager — declare/enforce permissions
    ctx.UI()           // → *UIManager    — register UI extensions
    ctx.ModuleName()   // → string        — module identity
    return nil
}
```

### Error Handling

The SDK provides standard HTTP error helpers:

```go
sdk.OK(w, data)                    // 200
sdk.Created(w, data)               // 201
sdk.BadRequest(w, "invalid input") // 400
sdk.NotFound(w, "not found")       // 404
sdk.Forbidden(w, "access denied")  // 403
sdk.InternalError(w, "server err") // 500
sdk.Paginated(w, data, total, page, size) // 200 with meta
```

### Testing

```go
func TestCreateProduct(t *testing.T) {
    tc := sdk.NewTestContext("inventory")
    defer tc.Cleanup()

    tc.SetTenant("test-tenant")
    // Use tc.ModuleContext() to access Store, Cache, etc.
    // Use tc.Mux() to make HTTP requests with httptest
}
```

---

## 3. User Experience

### Module Installation (Admin)

1. **Browse marketplace** — Admin opens the Module Marketplace in the ERP UI
2. **Select module** — Clicks "Install" on the inventory module card
3. **Configure** — Sets initial configuration (warehouse names, thresholds)
4. **Enable** — Activates the module for selected tenants
5. **Assign roles** — Maps module permissions to existing roles

### Module Interaction (End User)

1. Module appears in the sidebar after installation
2. Navigation items, pages, and dashboards load dynamically
3. Module settings accessible under Settings > Module Name
4. Widgets appear on customizable dashboards

### Configuration Flow

```
Admin Panel → Settings → Inventory Module
  ├── Low Stock Threshold: [10]
  ├── Auto Reorder: [✓]
  └── Default Warehouse: [main ▾]
```

Settings are stored in the kernel config store and accessible via:
```go
threshold := ctx.Config().GetWithDefault(ctx, "low_stock_threshold", "10")
```

---

## 4. Module SDK

### Package: `ora-erp/kernel/pkg/sdk`

#### Core Interfaces

```go
// Module — the minimum interface every module must implement.
type Module interface {
    Manifest() Manifest
    Init(ctx *ModuleContext) error
}

// LifecycleModule — optional lifecycle hooks.
type LifecycleModule interface {
    Module
    Start(ctx context.Context) error
    Stop(ctx context.Context) error
}
```

#### Manifest

```go
type Manifest struct {
    Name         string       // unique module identifier
    Version      string       // semver
    Description  string       // human-readable description
    Author       string       // maintainer
    Dependencies []Dependency // required modules
    Routes       []RouteDef   // declared HTTP endpoints
    Events       EventsDef    // published/subscribed events
    Permissions  []string     // declared permissions
    Settings     []SettingDef // configurable settings
    UI           UIDef        // UI extensions
}
```

#### Router

Method-based registration with compile-time safety:

```go
r := ctx.Router()
r.GET("/products", listProducts)
r.POST("/products", createProduct, sdk.WithPermission("inventory.write"))

// Groups share a prefix and middleware
admin := r.Group("/admin")
admin.Use(sdk.RequireAuth())
admin.GET("/audit", auditLog)
```

#### Datastore

Tenant-scoped Redis collections:

```go
products := ctx.Store().ForTenant(tenantID).Collection("products")
products.Set(ctx, id, product)        // Create/update
products.Get(ctx, id, &product)       // Read
products.Delete(ctx, id)              // Delete
products.List(ctx)                    // List IDs
products.Count(ctx)                   // Count records
products.Exists(ctx, id)             // Check existence

// Auto-resolve tenant from request context:
products := ctx.Store().ForContext(r.Context()).Collection("products")
```

Key format: `mod:{module}:{tenant}:{collection}:{id}`

#### Event Bus

```go
// Publish with automatic enrichment
ctx.Events().Publish(r.Context(), "inventory.stock.updated", map[string]interface{}{
    "product_id": "123",
    "quantity":   42,
})
// → Subject: ora.{tenant_id}.inventory.stock.updated

// Subscribe across all tenants
ctx.Events().Subscribe("order.completed", func(ctx context.Context, evt sdk.Event) error {
    orderID := evt.Data["order_id"]
    // Process event
    return nil
})

// Subscribe for specific tenant
ctx.Events().SubscribeForTenant("tenant-1", "order.completed", handler)
```

#### Cache

```go
// Simple set/get
ctx.Cache().Set(ctx, "stats", stats, 5*time.Minute)
ctx.Cache().Get(ctx, "stats", &stats)

// Cache-aside pattern
stats, err := ctx.Cache().GetOrSet(ctx, "stats", 5*time.Minute, func() (interface{}, error) {
    return computeStats()
})
```

#### Permissions

```go
// Declare in Init()
ctx.Permissions().Declare("inventory.products.read", "View products")
ctx.Permissions().DeclareGroup("inventory.stock",
    "read", "View stock",
    "write", "Modify stock",
)

// Enforce on routes
r.GET("/products", handler, sdk.WithPermission("inventory.products.read"))

// Middleware
r.Use(ctx.Permissions().Require("inventory.admin"))
```

---

## 5. CLI Tool

### Binary: `erp`

```bash
# Build
go install ora-erp/kernel/cmd/erp@latest
```

### Commands

| Command | Description |
|---------|-------------|
| `erp module create <name>` | Scaffold a new module with all files |
| `erp module dev` | Run module in dev mode (from module dir) |
| `erp module build` | Build module binary |
| `erp module test` | Run module tests |
| `erp module list` | List installed modules (kernel API) |
| `erp module install <path>` | Register module with kernel |
| `erp module enable <name>` | Enable a module |
| `erp module disable <name>` | Disable a module |
| `erp version` | Print CLI version |

### Scaffold Output

`erp module create inventory` generates:

```
inventory/
├── manifest.json          # Module identity, routes, events, permissions
├── module.go              # Entry point — Init(), Manifest(), main()
├── api/
│   └── handler.go         # HTTP handlers skeleton
├── services/
│   └── service.go         # Business logic skeleton
├── models/
│   └── model.go           # Data model
├── migrations/
│   └── 001_initial.go     # Data migration stub
├── permissions.yaml       # Permission + role declarations
├── ui/
│   └── extensions.json    # Menu items, pages, dashboards
├── go.mod                 # Go module with kernel SDK dependency
├── Dockerfile             # Production container build
├── .env                   # Development environment variables
└── README.md              # API docs, permissions, structure
```

### Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `ORA_KERNEL_URL` | `http://localhost:8080` | Kernel API address |
| `ORA_MODULE_TOKEN` | (empty) | Auth token for kernel API |

---

## 6. Module Structure

### File Organization

A typical module follows this structure:

```
my-module/
├── manifest.json       # Declarative module definition
├── module.go           # Module entry point
│   ├── Manifest()      # Returns module identity
│   ├── Init()          # Registers routes, events, permissions, UI
│   └── main()          # Calls sdk.Run()
├── handler.go          # HTTP route handlers
├── service.go          # Business logic layer
├── models.go           # Data types and DTOs
├── permissions.yaml    # RBAC permission definitions
├── ui/
│   └── extensions.json # UI extension declarations
├── go.mod              # Dependencies
├── Dockerfile          # Container build
├── .env                # Dev environment
└── README.md           # Documentation
```

### Layer Separation

```
HTTP Request → Handler (handler.go)
                  ↓ validates input, extracts params
              Service (service.go)
                  ↓ business rules, orchestration
              SDK Store/Cache/Events
                  ↓ tenant-scoped data operations
              Redis / NATS
```

### Package Layout

For simple modules, all Go files live in `package main` (single binary).
For complex modules, extract sub-packages:

```
complex-module/
├── module.go          (package main)
├── api/
│   ├── products.go    (package api)
│   └── orders.go
├── domain/
│   ├── product.go     (package domain)
│   └── order.go
├── service/
│   └── inventory.go   (package service)
└── ...
```

---

## 7. Module Lifecycle

### Phases

```
┌──────────┐     ┌──────────┐     ┌──────────┐     ┌──────────┐
│  Create   │ ──▶ │ Install  │ ──▶ │  Enable  │ ──▶ │  Active  │
│ (scaffold)│     │ (kernel) │     │          │     │          │
└──────────┘     └──────────┘     └──────────┘     └──────────┘
                                       ▲                 │
                                       │                 ▼
                                  ┌──────────┐     ┌──────────┐
                                  │ Disable  │ ◀── │  Stop    │
                                  │          │     │          │
                                  └──────────┘     └──────────┘
```

### 1. Create (Development)

```bash
erp module create inventory
```

Generates the module skeleton. Developer implements business logic.

### 2. Install (Registration)

```bash
erp module install ./inventory --url http://localhost:9001
```

The kernel:
1. Reads the module's manifest (via HTTP call to `/manifest`)
2. Registers the module in the module registry
3. Stores module metadata in Redis
4. Registers the module's permissions in the RBAC system

### 3. Enable (Activation)

```bash
erp module enable inventory
```

The kernel:
1. Adds the module's routes to the API gateway
2. Activates event subscriptions
3. Makes UI extensions visible to the frontend
4. Marks the module as "active" in the registry

### 4. Runtime

During runtime, `sdk.Run(module)` orchestrates:

```
1. Read environment variables (Redis, NATS, kernel URL, port)
2. Connect to Redis (Datastore + Cache)
3. Connect to NATS (EventBus)
4. Create ModuleContext with all services
5. Call module.Init(ctx) — registers routes, events, permissions, UI
6. Register system endpoints (/healthz, /manifest, /ui/extensions, /permissions)
7. If LifecycleModule: call Start(ctx)
8. Start HTTP server
9. Block until SIGTERM/SIGINT
10. If LifecycleModule: call Stop(ctx)
11. Graceful HTTP shutdown (10s timeout)
12. Close Redis and NATS connections
```

### 5. Health Checks

Every module exposes `GET /healthz`:
```json
{"status": "ok", "module": "inventory"}
```

The kernel periodically pings this endpoint to verify module health.

### 6. Disable / Uninstall

- **Disable**: Removes gateway routes, hides UI, stops routing events
- **Uninstall**: Removes all module data, permissions, and metadata

---

## 8. UI Extension System

### Overview

Modules declare UI extensions that the frontend shell renders dynamically. The kernel aggregates extensions from all active modules and serves them to the frontend via `/api/v1/ui/extensions`.

### Extension Types

#### Menu Items

```go
ctx.UI().AddMenuItem(sdk.MenuItem{
    Label: "Inventory",
    Icon:  "package",          // icon name (lucide-react, material, etc.)
    Path:  "/inventory",
    Order: 200,                // sort position in sidebar
    Children: []sdk.MenuItem{  // sub-menu items
        {Label: "Products", Icon: "box", Path: "/inventory/products"},
        {Label: "Stock", Icon: "bar-chart-2", Path: "/inventory/stock"},
    },
})
```

#### Pages

```go
ctx.UI().AddPage(sdk.Page{
    Path:       "/inventory/products",
    Component:  "InventoryProductList",   // frontend component name
    Title:      "Products",
    Layout:     "default",                // default, full, settings
    Permission: "inventory.products.read",
})
```

#### Dashboards

```go
ctx.UI().AddDashboard(sdk.Dashboard{
    ID:      "inventory-overview",
    Title:   "Inventory Overview",
    Widgets: []string{"total-products", "low-stock", "stock-value"},
    Default: true,
})
```

#### Widgets

```go
ctx.UI().AddWidget(sdk.Widget{
    ID:          "total-products",
    Title:       "Total Products",
    Component:   "InventoryTotalWidget",
    Size:        "small",     // small, medium, large, full
    Refreshable: true,
})
```

#### Settings Pages

```go
ctx.UI().AddSettingsPage(sdk.SettingsPage{
    Path:      "/settings/inventory",
    Title:     "Inventory Settings",
    Component: "InventorySettings",
})
```

### Frontend Integration

The frontend shell:

1. Fetches `GET /api/v1/ui/extensions` from the kernel
2. Renders the sidebar from aggregated `menu_items`
3. Registers routes from `pages`
4. Builds dashboard layouts from `dashboards` and `widgets`
5. Adds links to settings from `settings`

Extensions from each module are namespaced and permission-gated.

### Static Declaration (Alternative)

Extensions can also be declared in `ui/extensions.json`:

```json
{
  "menu_items": [
    {"label": "Inventory", "icon": "package", "path": "/inventory", "order": 200}
  ],
  "pages": [
    {"path": "/inventory/products", "component": "InventoryProductList", "title": "Products"}
  ]
}
```

This file is read by the scaffold system and can be used for modules that prefer declarative over programmatic registration.

---

## 9. Example Module

### Inventory Module

**Location**: `examples/inventory/`

Demonstrates:
- Product CRUD with tenant isolation
- Stock adjustment operations
- Dashboard statistics with caching
- Event publishing and subscription
- Permission declaration
- UI extensions (menu, pages, dashboard, widgets, settings)
- Lifecycle hooks (Start/Stop)

### Key Files

| File | Purpose |
|------|---------|
| `module.go` | Entry point — Manifest, Init, lifecycle hooks, event handlers |
| `handler.go` | HTTP handlers — ListProducts, CreateProduct, GetProduct, UpdateProduct, DeleteProduct, AdjustStock, DashboardStats |
| `service.go` | Business logic — CRUD operations with SDK Store, stock adjustments |
| `models.go` | Product, input DTOs, response types |
| `manifest.json` | Module identity, routes, events, permissions, settings |
| `permissions.yaml` | RBAC permission and role definitions |
| `ui/extensions.json` | Menu items, pages, dashboards, widgets |

### Example: Creating a Product

```bash
curl -X POST http://localhost:8080/api/v1/inventory/products \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Widget A",
    "sku": "WDG-001",
    "description": "Standard widget",
    "price": 29.99,
    "initial_stock": 100,
    "unit": "pcs",
    "category": "widgets"
  }'
```

Response:
```json
{
  "success": true,
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "Widget A",
    "sku": "WDG-001",
    "price": 29.99,
    "stock_qty": 100,
    "unit": "pcs",
    "category": "widgets",
    "status": "active",
    "created_at": "2024-01-15T10:30:00Z",
    "updated_at": "2024-01-15T10:30:00Z"
  }
}
```

### Example: Stock Adjustment

```bash
curl -X POST http://localhost:8080/api/v1/inventory/products/550e.../stock \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"adjustment": -5, "reason": "sale"}'
```

---

## 10. Developer Workflow

### Day 1: Create and Run

```bash
# Step 1: Scaffold
erp module create inventory \
  --description "Product and stock management" \
  --author "Jane Developer"

# Step 2: Review generated files
cd inventory
cat manifest.json   # Module identity
cat module.go       # Entry point

# Step 3: Run in dev mode
erp module dev
# → Module listening on :9000
# → Healthcheck at localhost:9000/healthz
```

### Day 2: Implement Business Logic

```go
// In module.go — register routes
func (m *InventoryModule) Init(ctx *sdk.ModuleContext) error {
    m.svc = NewInventoryService(ctx)

    ctx.Router().GET("/products", m.svc.ListProducts)
    ctx.Router().POST("/products", m.svc.CreateProduct)

    ctx.Permissions().Declare("inventory.products.read", "View products")

    ctx.Events().Subscribe("order.completed", m.onOrderCompleted)

    return nil
}
```

### Day 3: Test

```bash
# Run tests
erp module test

# Or with Go directly
go test -v ./...
```

### Day 4: Build and Deploy

```bash
# Build binary
erp module build
# → inventory-module

# Build Docker image
docker build -t ora/inventory:1.0.0 .

# Deploy to platform
erp module install . --url http://inventory-service:9000
erp module enable inventory
```

### Day 5: Monitor

```bash
# List installed modules
erp module list

# NAME                VERSION    STATUS     URL
# ────────────────────────────────────────────────────────
# inventory           1.0.0      active     http://inventory:9000
# hr                  1.2.0      active     http://hr:9001
```

---

## 11. Best Practices

### Module Design

1. **Keep Init() clean** — only register routes, permissions, events, and UI. No business logic.
2. **Use the service layer** — handlers validate input, services contain business logic.
3. **Always scope by tenant** — use `sdk.TenantFromContext(r.Context())` or `ctx.Store().ForContext(r.Context())`.
4. **Publish events for side effects** — don't call other modules directly; publish events.
5. **Declare all permissions** — even if the kernel gateway enforces them; module-level is defense-in-depth.

### Data Access

```go
// ✅ Good — tenant-scoped
products := ctx.Store().ForTenant(tenantID).Collection("products")

// ✅ Good — auto-resolve tenant from request
products := ctx.Store().ForContext(r.Context()).Collection("products")

// ❌ Bad — no tenant isolation
redis.Set(ctx, "product:123", data, 0)
```

### Error Handling

```go
// ✅ Good — use SDK error helpers
if err == sdk.ErrNotFound {
    sdk.NotFound(w, "product not found")
    return
}

// ✅ Good — structured logging
ctx.Log().Error("create product failed", "error", err, "tenant", tenantID)
sdk.InternalError(w, "failed to create product")

// ❌ Bad — expose internal details
http.Error(w, err.Error(), 500)
```

### Events

```go
// ✅ Good — include identifiers
ctx.Events().Publish(ctx, "inventory.product.created", map[string]interface{}{
    "product_id": product.ID,
    "name":       product.Name,
    "sku":        product.SKU,
})

// ✅ Good — use consistent naming: {module}.{entity}.{action}
"inventory.product.created"
"inventory.stock.adjusted"
"order.line_item.added"

// ❌ Bad — vague event names
"updated"
"something_happened"
```

### Permissions

```go
// ✅ Good — granular, namespaced
ctx.Permissions().DeclareGroup("inventory.products",
    "read", "View products",
    "write", "Create and edit products",
    "delete", "Remove products",
)

// ✅ Good — use WithPermission on routes
r.GET("/products", handler, sdk.WithPermission("inventory.products.read"))

// ❌ Bad — too broad
ctx.Permissions().Declare("inventory", "All inventory access")
```

### Caching

```go
// ✅ Good — cache computed results with reasonable TTL
ctx.Cache().Set(ctx, "stats:"+tenantID, stats, 5*time.Minute)

// ✅ Good — cache-aside pattern
stats, err := ctx.Cache().GetOrSet(ctx, key, 5*time.Minute, computeStats)

// ❌ Bad — cache everything forever
ctx.Cache().Set(ctx, key, val, 0) // no expiry
```

### Testing

```go
func TestProductService(t *testing.T) {
    tc := sdk.NewTestContext("inventory")
    defer tc.Cleanup()

    tc.SetTenant("test-tenant")
    svc := NewInventoryService(tc.ModuleContext())

    // Test with real Redis (DB 15) or fallback to mock
    product, err := svc.CreateProduct(ctx, "test-tenant", input)
    assert.NoError(t, err)
    assert.Equal(t, "Widget", product.Name)
}
```

### Performance

1. **Use pipelines for batch ops** — the SDK's Collection uses Redis pipelines internally.
2. **Cache hot data** — use `ctx.Cache()` for frequently read, rarely written data.
3. **Avoid N+1** — use `Collection.GetAll()` instead of looping with `Collection.Get()`.
4. **Set TTLs** — use `SetWithTTL()` for ephemeral data; prevent Redis memory bloat.

### Security

1. **Never trust client input** — validate in handlers before passing to services.
2. **Use tenant context** — the SDK enforces tenant isolation via key prefixes.
3. **Declare permissions** — the kernel RBAC system denies access by default.
4. **Don't leak internals** — use `sdk.InternalError()` with a generic message, log the real error.
5. **Validate path parameters** — check that `r.PathValue("id")` is non-empty and valid.

---

## Appendix: File Reference

### Kernel SDK (`pkg/sdk/`)

| File | Purpose | Lines |
|------|---------|-------|
| `types.go` | Foundation types (Manifest, UI types, Event, API response) | ~170 |
| `module.go` | Module interface, Run() entry point, KernelClient | ~330 |
| `context.go` | ModuleContext — central service accessor | ~110 |
| `router.go` | Method-based route registration, response helpers | ~200 |
| `middleware.go` | Logging, recovery, CORS, auth middleware | ~100 |
| `events.go` | NATS event bus — publish/subscribe | ~175 |
| `datastore.go` | Tenant-scoped Redis — Collection API | ~210 |
| `cache.go` | Redis cache with GetOrSet pattern | ~120 |
| `config.go` | Hierarchical config via kernel API | ~100 |
| `permissions.go` | Permission declaration and enforcement | ~100 |
| `tenant.go` | Context key management, header injection | ~100 |
| `ui.go` | UI extension registration | ~80 |
| `testing.go` | Test context with Redis DB 15, mock events | ~130 |

### Scaffold (`pkg/scaffold/`)

| File | Purpose |
|------|---------|
| `scaffold.go` | Directory creation and template rendering |
| `templates.go` | All 12 scaffold template strings |

### CLI (`cmd/erp/`)

| File | Purpose |
|------|---------|
| `main.go` | CLI binary with module subcommands |
