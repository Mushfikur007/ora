package scaffold

// All scaffold templates as Go string constants.
// These generate a complete, runnable module skeleton.

var tplManifest = `{
  "name": "{{.Name}}",
  "version": "1.0.0",
  "description": "{{.Description}}",
  "author": "{{.Author}}",

  "dependencies": [],

  "routes": [
    {"method": "GET",    "path": "/items",     "permission": "{{.Name}}.items.read"},
    {"method": "POST",   "path": "/items",     "permission": "{{.Name}}.items.write"},
    {"method": "GET",    "path": "/items/:id",  "permission": "{{.Name}}.items.read"},
    {"method": "PUT",    "path": "/items/:id",  "permission": "{{.Name}}.items.write"},
    {"method": "DELETE", "path": "/items/:id",  "permission": "{{.Name}}.items.delete"}
  ],

  "events": {
    "publish": [
      "{{.Name}}.item.created",
      "{{.Name}}.item.updated",
      "{{.Name}}.item.deleted"
    ],
    "subscribe": []
  },

  "permissions": [
    "{{.Name}}.items.read",
    "{{.Name}}.items.write",
    "{{.Name}}.items.delete",
    "{{.Name}}.admin"
  ],

  "settings": [
    {
      "key": "max_items",
      "type": "int",
      "default": "1000",
      "label": "Maximum Items",
      "description": "Maximum number of items allowed"
    }
  ]
}
`

var tplModule = `package main

import (
	"ora-erp/kernel/pkg/sdk"
)

// {{.NameTitle}}Module implements the {{.Name}} ERP module.
type {{.NameTitle}}Module struct {
	handler *Handler
	service *Service
}

func (m *{{.NameTitle}}Module) Manifest() sdk.Manifest {
	return sdk.Manifest{
		Name:        "{{.Name}}",
		Version:     "1.0.0",
		Description: "{{.Description}}",
		Author:      "{{.Author}}",
	}
}

func (m *{{.NameTitle}}Module) Init(ctx *sdk.ModuleContext) error {
	// Initialize services
	m.service = NewService(ctx)
	m.handler = NewHandler(ctx, m.service)

	// ── Register routes ─────────────────────────────────────
	r := ctx.Router()
	r.GET("/items", m.handler.List)
	r.POST("/items", m.handler.Create)
	r.GET("/items/{id}", m.handler.Get)
	r.PUT("/items/{id}", m.handler.Update)
	r.DELETE("/items/{id}", m.handler.Delete)

	// ── Declare permissions ─────────────────────────────────
	ctx.Permissions().DeclareGroup("{{.Name}}.items",
		"read", "View {{.Name}} items",
		"write", "Create and edit {{.Name}} items",
		"delete", "Delete {{.Name}} items",
	)
	ctx.Permissions().Declare("{{.Name}}.admin", "Full {{.Name}} administration")

	// ── Register UI extensions ──────────────────────────────
	ctx.UI().AddMenuItem(sdk.MenuItem{
		Label: "{{.NameTitle}}",
		Icon:  "package",
		Path:  "/{{.Name}}",
		Order: 100,
	})

	ctx.UI().AddPage(sdk.Page{
		Path:      "/{{.Name}}",
		Component: "{{.NameTitle}}List",
		Title:     "{{.NameTitle}}",
	})

	ctx.UI().AddPage(sdk.Page{
		Path:      "/{{.Name}}/new",
		Component: "{{.NameTitle}}Form",
		Title:     "New Item",
	})

	// ── Subscribe to events ─────────────────────────────────
	// ctx.Events().Subscribe("some.event", m.onSomeEvent)

	ctx.Log().Info("{{.Name}} module initialized")
	return nil
}

func main() {
	sdk.Run(&{{.NameTitle}}Module{})
}
`

var tplHandler = `package main

import (
	"net/http"

	"ora-erp/kernel/pkg/sdk"
)

// Handler provides HTTP handlers for the {{.Name}} module.
type Handler struct {
	ctx     *sdk.ModuleContext
	service *Service
}

// NewHandler creates a Handler.
func NewHandler(ctx *sdk.ModuleContext, svc *Service) *Handler {
	return &Handler{ctx: ctx, service: svc}
}

// List returns all items for the current tenant.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	tenantID := sdk.TenantFromContext(r.Context())
	items, err := h.service.List(r.Context(), tenantID)
	if err != nil {
		sdk.InternalError(w, err.Error())
		return
	}
	sdk.OK(w, items)
}

// Get returns a single item by ID.
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	tenantID := sdk.TenantFromContext(r.Context())
	id := r.PathValue("id")

	item, err := h.service.Get(r.Context(), tenantID, id)
	if err != nil {
		if err == sdk.ErrNotFound {
			sdk.NotFound(w, "item not found")
			return
		}
		sdk.InternalError(w, err.Error())
		return
	}
	sdk.OK(w, item)
}

// Create adds a new item.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var input Item
	if err := sdk.ReadJSON(r, &input); err != nil {
		sdk.BadRequest(w, "invalid JSON")
		return
	}

	tenantID := sdk.TenantFromContext(r.Context())
	item, err := h.service.Create(r.Context(), tenantID, input)
	if err != nil {
		sdk.InternalError(w, err.Error())
		return
	}

	// Publish creation event
	if h.ctx.Events() != nil {
		h.ctx.Events().Publish(r.Context(), "{{.Name}}.item.created", map[string]interface{}{
			"item_id": item.ID,
			"name":    item.Name,
		})
	}

	sdk.Created(w, item)
}

// Update modifies an existing item.
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var input Item
	if err := sdk.ReadJSON(r, &input); err != nil {
		sdk.BadRequest(w, "invalid JSON")
		return
	}

	tenantID := sdk.TenantFromContext(r.Context())
	input.ID = id
	item, err := h.service.Update(r.Context(), tenantID, input)
	if err != nil {
		if err == sdk.ErrNotFound {
			sdk.NotFound(w, "item not found")
			return
		}
		sdk.InternalError(w, err.Error())
		return
	}

	sdk.OK(w, item)
}

// Delete removes an item.
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	tenantID := sdk.TenantFromContext(r.Context())
	id := r.PathValue("id")

	if err := h.service.Delete(r.Context(), tenantID, id); err != nil {
		if err == sdk.ErrNotFound {
			sdk.NotFound(w, "item not found")
			return
		}
		sdk.InternalError(w, err.Error())
		return
	}

	sdk.OK(w, map[string]string{"status": "deleted"})
}
`

var tplService = `package main

import (
	"context"
	"time"

	"github.com/google/uuid"

	"ora-erp/kernel/pkg/sdk"
)

// Service provides business logic for the {{.Name}} module.
type Service struct {
	ctx *sdk.ModuleContext
}

// NewService creates a Service.
func NewService(ctx *sdk.ModuleContext) *Service {
	return &Service{ctx: ctx}
}

func (s *Service) collection(tenantID string) *sdk.Collection {
	return s.ctx.Store().ForTenant(tenantID).Collection("items")
}

// List returns all items for a tenant.
func (s *Service) List(ctx context.Context, tenantID string) ([]Item, error) {
	col := s.collection(tenantID)
	ids, err := col.List(ctx)
	if err != nil {
		return nil, err
	}

	items := make([]Item, 0, len(ids))
	for _, id := range ids {
		var item Item
		if err := col.Get(ctx, id, &item); err != nil {
			continue
		}
		items = append(items, item)
	}
	return items, nil
}

// Get returns a single item.
func (s *Service) Get(ctx context.Context, tenantID, id string) (*Item, error) {
	var item Item
	if err := s.collection(tenantID).Get(ctx, id, &item); err != nil {
		return nil, err
	}
	return &item, nil
}

// Create stores a new item.
func (s *Service) Create(ctx context.Context, tenantID string, input Item) (*Item, error) {
	now := time.Now().UTC()
	input.ID = uuid.New().String()
	input.CreatedAt = now
	input.UpdatedAt = now

	if err := s.collection(tenantID).Set(ctx, input.ID, input); err != nil {
		return nil, err
	}

	s.ctx.Log().Info("item created", "id", input.ID, "tenant", tenantID)
	return &input, nil
}

// Update modifies an existing item.
func (s *Service) Update(ctx context.Context, tenantID string, input Item) (*Item, error) {
	var existing Item
	if err := s.collection(tenantID).Get(ctx, input.ID, &existing); err != nil {
		return nil, err
	}

	if input.Name != "" {
		existing.Name = input.Name
	}
	if input.Description != "" {
		existing.Description = input.Description
	}
	existing.UpdatedAt = time.Now().UTC()

	if err := s.collection(tenantID).Set(ctx, existing.ID, existing); err != nil {
		return nil, err
	}
	return &existing, nil
}

// Delete removes an item.
func (s *Service) Delete(ctx context.Context, tenantID, id string) error {
	exists, err := s.collection(tenantID).Exists(ctx, id)
	if err != nil {
		return err
	}
	if !exists {
		return sdk.ErrNotFound
	}
	return s.collection(tenantID).Delete(ctx, id)
}
`

var tplModel = `package main

import "time"

// Item is the primary data model for the {{.Name}} module.
type Item struct {
	ID          string    ` + "`json:\"id\"`" + `
	Name        string    ` + "`json:\"name\"`" + `
	Description string    ` + "`json:\"description,omitempty\"`" + `
	Status      string    ` + "`json:\"status\"`" + `
	CreatedAt   time.Time ` + "`json:\"created_at\"`" + `
	UpdatedAt   time.Time ` + "`json:\"updated_at\"`" + `
}
`

var tplMigration = `package main

// Migration001 creates the initial data structures.
// For Redis-backed modules, this typically seeds default data.
// For SQL-backed modules, this would contain CREATE TABLE statements.

func init() {
	// Register migration with the module's migration runner.
	// Migrations are tracked by key in Redis to avoid re-running.
	//
	// sdk.RegisterMigration("001_initial", func(ctx context.Context, store *sdk.Datastore) error {
	//     // Seed default data here
	//     return nil
	// })
}
`

var tplPermissions = `# {{.NameTitle}} Module Permissions
#
# These permissions are registered with the kernel RBAC system
# when the module is installed.

permissions:
  - name: {{.Name}}.items.read
    description: "View {{.Name}} items"

  - name: {{.Name}}.items.write
    description: "Create and edit {{.Name}} items"

  - name: {{.Name}}.items.delete
    description: "Delete {{.Name}} items"

  - name: {{.Name}}.admin
    description: "Full {{.Name}} administration"

# Default role mappings
roles:
  {{.Name}}_viewer:
    description: "Can view {{.Name}} data"
    permissions:
      - {{.Name}}.items.read

  {{.Name}}_editor:
    description: "Can view and edit {{.Name}} data"
    permissions:
      - {{.Name}}.items.read
      - {{.Name}}.items.write

  {{.Name}}_admin:
    description: "Full {{.Name}} access"
    permissions:
      - {{.Name}}.items.read
      - {{.Name}}.items.write
      - {{.Name}}.items.delete
      - {{.Name}}.admin
`

var tplUIExtensions = `{
  "menu_items": [
    {
      "label": "{{.NameTitle}}",
      "icon": "package",
      "path": "/{{.Name}}",
      "order": 100
    }
  ],
  "pages": [
    {
      "path": "/{{.Name}}",
      "component": "{{.NameTitle}}List",
      "title": "{{.NameTitle}}"
    },
    {
      "path": "/{{.Name}}/new",
      "component": "{{.NameTitle}}Form",
      "title": "New {{.NameTitle}} Item"
    },
    {
      "path": "/{{.Name}}/:id",
      "component": "{{.NameTitle}}Detail",
      "title": "{{.NameTitle}} Detail"
    }
  ],
  "dashboards": [],
  "widgets": [],
  "settings": [
    {
      "path": "/settings/{{.Name}}",
      "title": "{{.NameTitle}} Settings",
      "component": "{{.NameTitle}}Settings"
    }
  ]
}
`

var tplGoMod = `module ora-erp/modules/{{.Name}}

go 1.22

require (
	ora-erp/kernel v0.0.0
	github.com/google/uuid v1.6.0
)

replace ora-erp/kernel => {{.KernelPath}}
`

var tplDockerfile = `FROM golang:1.22-alpine AS builder

RUN apk add --no-cache git ca-certificates

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w" -o /build/module .

FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /build/module /app/module
COPY manifest.json /app/manifest.json

ENV ORA_MODULE_PORT=9000
EXPOSE 9000

HEALTHCHECK --interval=10s --timeout=3s --start-period=5s \
    CMD wget -qO- http://localhost:9000/healthz || exit 1

ENTRYPOINT ["/app/module"]
`

var tplReadme = `# {{.NameTitle}} Module

{{.Description}}

## Quick Start

` + "```bash" + `
# Run in development mode
ORA_MODULE_PORT=9000 go run .

# Build
go build -o {{.Name}}-module .

# Test
go test ./...
` + "```" + `

## API Endpoints

| Method | Path        | Permission            | Description          |
|--------|-------------|-----------------------|----------------------|
| GET    | /items      | {{.Name}}.items.read  | List all items       |
| POST   | /items      | {{.Name}}.items.write | Create a new item    |
| GET    | /items/:id  | {{.Name}}.items.read  | Get item by ID       |
| PUT    | /items/:id  | {{.Name}}.items.write | Update an item       |
| DELETE | /items/:id  | {{.Name}}.items.delete| Delete an item       |

## Events

### Published
- ` + "`{{.Name}}.item.created`" + ` — emitted when an item is created
- ` + "`{{.Name}}.item.updated`" + ` — emitted when an item is updated
- ` + "`{{.Name}}.item.deleted`" + ` — emitted when an item is deleted

## Configuration

| Key       | Type | Default | Description             |
|-----------|------|---------|-------------------------|
| max_items | int  | 1000    | Maximum items allowed   |

## Permissions

| Permission             | Description                    |
|------------------------|--------------------------------|
| {{.Name}}.items.read   | View items                     |
| {{.Name}}.items.write  | Create and edit items          |
| {{.Name}}.items.delete | Delete items                   |
| {{.Name}}.admin        | Full module administration     |

## Project Structure

` + "```" + `
{{.Name}}/
├── manifest.json       # Module manifest (identity, routes, events, permissions)
├── module.go           # Module entry point and Init()
├── api/
│   └── handler.go      # HTTP handlers
├── services/
│   └── service.go      # Business logic
├── models/
│   └── model.go        # Data models
├── migrations/
│   └── 001_initial.go  # Data migrations
├── permissions.yaml    # Permission declarations
├── ui/
│   └── extensions.json # UI menu items, pages, dashboards
├── Dockerfile
├── go.mod
└── README.md
` + "```" + `
`

var tplDotEnv = `# {{.NameTitle}} Module Environment Variables

# Module port
ORA_MODULE_PORT=9000

# Redis connection
ORA_REDIS_ADDR=localhost:6379
ORA_REDIS_PASSWORD=
ORA_REDIS_DB=0

# NATS connection
ORA_NATS_URL=nats://localhost:4222

# Kernel connection
ORA_KERNEL_URL=http://localhost:8080
ORA_MODULE_TOKEN=

# Logging
ORA_LOG_LEVEL=debug
`
