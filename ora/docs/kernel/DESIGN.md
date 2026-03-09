# ORA ERP Kernel — Production Design Document

Version 1.0 · March 2026

---

## Table of Contents

1. [Software Requirements Specification](#1-software-requirements-specification)
2. [High-Level System Architecture](#2-high-level-system-architecture)
3. [Kernel Component Breakdown](#3-kernel-component-breakdown)
4. [Data Structures](#4-data-structures)
5. [Algorithms](#5-algorithms)
6. [Folder Structure](#6-folder-structure)
7. [Module SDK Design](#7-module-sdk-design)
8. [Redis Schema Design](#8-redis-schema-design)
9. [Event Bus Message Formats](#9-event-bus-message-formats)
10. [API Gateway Routing Strategy](#10-api-gateway-routing-strategy)
11. [Module Installation Lifecycle](#11-module-installation-lifecycle)
12. [Performance Optimization Strategies](#12-performance-optimization-strategies)
13. [Security Design](#13-security-design)
14. [Kernel Implementation Skeleton](#14-kernel-implementation-skeleton)

---

## 1. Software Requirements Specification

### 1.1 Purpose

The ORA ERP Kernel is a minimal, stable, horizontally-scalable runtime that manages the lifecycle of loosely-coupled ERP modules. It owns **zero business logic**. All domain features (Finance, HR, Inventory, Sales, CRM, etc.) are external modules that register with the kernel through a well-defined SDK.

### 1.2 Scope

| Responsibility | In Kernel | In Module |
|---|---|---|
| Authentication (JWT) | ✅ | — |
| Authorization (RBAC) | ✅ | Declares permissions |
| Module lifecycle | ✅ | Implements SDK interface |
| Dependency resolution | ✅ | Declares deps in manifest |
| API gateway routing | ✅ | Registers routes |
| Event bus integration | ✅ | Publishes / subscribes |
| Configuration management | ✅ | Reads own namespace |
| Logging & observability | ✅ | Uses SDK logger |
| Redis datastore abstraction | ✅ | Uses SDK store client |
| Plugin SDK | ✅ | Consumed by modules |
| Business logic | — | ✅ |
| Domain data models | — | ✅ |
| Domain UI components | — | ✅ |

### 1.3 Functional Requirements

**FR-01** The kernel MUST authenticate users via JWT (access + refresh tokens).
**FR-02** The kernel MUST enforce RBAC permissions before forwarding requests to modules.
**FR-03** The kernel MUST maintain a module registry with install, enable, disable, uninstall operations.
**FR-04** The kernel MUST resolve module dependency graphs and prevent circular dependencies.
**FR-05** The kernel MUST dynamically register/deregister API routes as modules are loaded/unloaded.
**FR-06** The kernel MUST provide a NATS-backed event bus with publish/subscribe semantics.
**FR-07** The kernel MUST support hierarchical configuration: global → tenant → module.
**FR-08** The kernel MUST emit structured logs and expose Prometheus metrics.
**FR-09** The kernel MUST provide a Redis-backed key-value store scoped per tenant per module.
**FR-10** The kernel MUST support multi-tenant isolation at every layer.
**FR-11** The kernel MUST version all external APIs (v1, v2, …).
**FR-12** The kernel MUST support safe module upgrades with rollback capability.

### 1.4 Non-Functional Requirements

**NFR-01** Kernel binary ≤ 30k SLOC (excluding generated code and tests).
**NFR-02** p99 gateway latency ≤ 5 ms (excluding module processing time).
**NFR-03** Support ≥ 10,000 concurrent connections per instance.
**NFR-04** Horizontal scaling via stateless instances behind a load balancer.
**NFR-05** Zero-downtime module upgrades.
**NFR-06** Health check endpoint responds within 50 ms.
**NFR-07** Module loading time ≤ 500 ms.
**NFR-08** Graceful shutdown within 30 seconds.

### 1.5 Constraints

- Language: Go 1.22+
- Primary datastore: Redis 7+
- Event bus: NATS 2.10+
- Search: OpenSearch 2.16+
- Analytics: ClickHouse 24+
- Deployment: Docker containers orchestrated by Kubernetes
- No ORM — Redis commands only for kernel state; modules may use any backing store for their own domain data.

---

## 2. High-Level System Architecture

```
                         ┌─────────────────────────────────────────────┐
                         │              Load Balancer (L7)             │
                         └──────────────────┬──────────────────────────┘
                                            │
                         ┌──────────────────▼──────────────────────────┐
                         │            ORA ERP KERNEL                   │
                         │  ┌────────────────────────────────────────┐ │
                         │  │         API Gateway (Router)           │ │
                         │  │  ┌──────┐ ┌──────┐ ┌───────────────┐  │ │
                         │  │  │ Auth │ │ RBAC │ │ Rate Limiter  │  │ │
                         │  │  └──┬───┘ └──┬───┘ └───────┬───────┘  │ │
                         │  │     └────────┴─────────────┘          │ │
                         │  └──────────────┬─────────────────────────┘ │
                         │                 │                           │
                         │  ┌──────────────▼─────────────────────────┐ │
                         │  │       Module Lifecycle Manager         │ │
                         │  │  ┌──────────┐  ┌────────────────────┐  │ │
                         │  │  │ Registry │  │ Dependency Solver  │  │ │
                         │  │  └──────────┘  └────────────────────┘  │ │
                         │  │  ┌──────────┐  ┌────────────────────┐  │ │
                         │  │  │ Loader   │  │ Sandbox            │  │ │
                         │  │  └──────────┘  └────────────────────┘  │ │
                         │  └──────────────┬─────────────────────────┘ │
                         │                 │                           │
                         │  ┌──────────────▼─────────────────────────┐ │
                         │  │        Infrastructure Layer            │ │
                         │  │  ┌───────┐ ┌──────┐ ┌──────────────┐  │ │
                         │  │  │ Redis │ │ NATS │ │ Config Store │  │ │
                         │  │  └───────┘ └──────┘ └──────────────┘  │ │
                         │  └────────────────────────────────────────┘ │
                         └──────┬──────┬──────┬──────┬───────┬────────┘
                                │      │      │      │       │
                 ┌──────────────┘      │      │      │       └──────────────┐
                 ▼                     ▼      ▼      ▼                     ▼
          ┌─────────────┐  ┌────────┐  │ ┌────────┐  │              ┌─────────────┐
          │  Module:    │  │Module: │  │ │Module: │  │              │  Module:    │
          │  Finance    │  │  HR    │  │ │ Sales  │  │              │  Custom     │
          │  ┌────────┐ │  │        │  │ │        │  │              │             │
          │  │manifest│ │  └────────┘  │ └────────┘  │              └─────────────┘
          │  │api/    │ │              │             │
          │  │svc/    │ │       ┌──────┘      ┌──────┘
          │  │models/ │ │       ▼             ▼
          │  └────────┘ │  ┌────────┐   ┌──────────┐
          └─────────────┘  │Module: │   │ Module:  │
                           │Invent. │   │   CRM    │
                           └────────┘   └──────────┘

                    Infrastructure:
          ┌─────────┐  ┌──────┐  ┌────────────┐  ┌────────────┐
          │  Redis  │  │ NATS │  │ OpenSearch  │  │ ClickHouse │
          │  7.4    │  │ 2.10 │  │   2.16     │  │    24.8    │
          └─────────┘  └──────┘  └────────────┘  └────────────┘
```

### 2.1 Communication Patterns

| Pattern | Technology | Use Case |
|---|---|---|
| Synchronous request/response | REST over HTTP/2 | Module API calls |
| Asynchronous events | NATS JetStream | Domain events, sagas |
| Pub/sub broadcast | NATS Core | System-wide notifications |
| Cache read-through | Redis | Hot data access |
| Full-text search | OpenSearch | Search queries |
| Analytics queries | ClickHouse | Reports, dashboards |

### 2.2 Multi-Tenancy Model

The kernel uses **namespace isolation**: every Redis key, NATS subject, and API request is scoped by `tenant_id`. Tenant resolution occurs at the gateway layer via:

1. JWT claims (`tenant_id` field)
2. HTTP header (`X-Tenant-ID`)
3. Subdomain matching (`{tenant}.ora.app`)

---

## 3. Kernel Component Breakdown

### 3.1 Auth Component (`internal/auth/`)

| Subcomponent | Responsibility |
|---|---|
| `jwt.go` | Token generation (access 15m, refresh 7d), validation, blacklisting |
| `service.go` | Login, register, refresh, logout, password hashing (bcrypt) |
| `handler.go` | HTTP handlers: `POST /auth/login`, `POST /auth/register`, `POST /auth/refresh`, `POST /auth/logout` |
| `middleware.go` | Extract + validate JWT from `Authorization: Bearer` header, inject into context |

### 3.2 RBAC Component (`internal/rbac/`)

| Subcomponent | Responsibility |
|---|---|
| `enforcer.go` | Permission check: `Can(tenantID, userID, resource, action) bool`. Uses bitfield operations for O(1) checks. |
| `model.go` | Role, Permission, PolicyRule types |
| `handler.go` | CRUD handlers for roles and permission assignments |
| `middleware.go` | Intercept requests, extract required permission from route metadata, delegate to enforcer |

### 3.3 Module Component (`internal/module/`)

| Subcomponent | Responsibility |
|---|---|
| `manifest.go` | Parse & validate `manifest.json`. Enforce schema version. |
| `registry.go` | Store/retrieve module metadata in Redis. List installed modules per tenant. |
| `loader.go` | Start module process/container, perform health check, register routes. |
| `installer.go` | Full install lifecycle: validate → resolve deps → register permissions → run migrations → load. |
| `dependency.go` | Topological sort with cycle detection. Semver range comparison. |
| `sandbox.go` | Resource limits (CPU, memory), network policies, filesystem isolation. |

### 3.4 Gateway Component (`internal/gateway/`)

| Subcomponent | Responsibility |
|---|---|
| `router.go` | Radix-tree based dynamic route table. Register/deregister routes at runtime. |
| `proxy.go` | Reverse proxy to module HTTP endpoints. Connection pooling, timeouts, retries. |
| `middleware.go` | Middleware chain: logging → metrics → auth → tenant → rbac → rate-limit → proxy. |
| `ratelimit.go` | Token bucket per tenant per endpoint, backed by Redis EVALSHA. |

### 3.5 Event Component (`internal/event/`)

| Subcomponent | Responsibility |
|---|---|
| `bus.go` | NATS connection management, publish, subscribe, request/reply. |
| `handler.go` | System event handlers (module events, health events). |
| `types.go` | Envelope format, well-known event types. |

### 3.6 Config Component (`internal/config/`)

| Subcomponent | Responsibility |
|---|---|
| `config.go` | Load kernel config from env vars, YAML, and CLI flags. |
| `store.go` | Hierarchical config: global → tenant → module. Redis-backed. |
| `handler.go` | HTTP handlers for config CRUD. |

### 3.7 Store Component (`internal/store/`)

| Subcomponent | Responsibility |
|---|---|
| `redis.go` | Redis client wrapper with connection pooling, pipelining, cluster support. |
| `repository.go` | Generic CRUD repository for hash-backed entities. |
| `schema.go` | Key schema constants and builders. |

### 3.8 Tenant Component (`internal/tenant/`)

| Subcomponent | Responsibility |
|---|---|
| `service.go` | Tenant CRUD, domain mapping, plan management. |
| `handler.go` | HTTP handlers for tenant management. |
| `middleware.go` | Resolve tenant from request, inject into context. |

### 3.9 Observability Component (`internal/observability/`)

| Subcomponent | Responsibility |
|---|---|
| `logger.go` | Structured JSON logging via `slog`. |
| `metrics.go` | Prometheus metrics: request count, latency histogram, active connections, module status. |
| `tracing.go` | OpenTelemetry trace propagation. |

---

## 4. Data Structures

### 4.1 Core Domain Types

```go
// Tenant represents an isolated organization
type Tenant struct {
    ID        string            `json:"id"`
    Name      string            `json:"name"`
    Domain    string            `json:"domain"`
    Status    TenantStatus      `json:"status"`    // active|suspended|archived
    Plan      string            `json:"plan"`      // free|starter|business|enterprise
    Settings  map[string]string `json:"settings"`
    CreatedAt int64             `json:"created_at"`
    UpdatedAt int64             `json:"updated_at"`
}

// User represents an authenticated identity
type User struct {
    ID           string   `json:"id"`
    TenantID     string   `json:"tenant_id"`
    Email        string   `json:"email"`
    Name         string   `json:"name"`
    PasswordHash string   `json:"-"`
    Roles        []string `json:"roles"`
    Status       string   `json:"status"` // active|disabled|locked
    CreatedAt    int64    `json:"created_at"`
}

// Role defines a named set of permissions
type Role struct {
    ID          string       `json:"id"`
    TenantID    string       `json:"tenant_id"`
    Name        string       `json:"name"`
    Description string       `json:"description"`
    Permissions []Permission `json:"permissions"`
    IsSystem    bool         `json:"is_system"`
    CreatedAt   int64        `json:"created_at"`
}

// Permission is resource + allowed actions
type Permission struct {
    Resource string   `json:"resource"` // "module_name:entity" e.g. "finance:invoice"
    Actions  []Action `json:"actions"`  // create, read, update, delete, execute
}

// Action is a permission verb
type Action string
const (
    ActionCreate  Action = "create"
    ActionRead    Action = "read"
    ActionUpdate  Action = "update"
    ActionDelete  Action = "delete"
    ActionExecute Action = "execute"
)
```

### 4.2 Module Types

```go
// ModuleManifest is the parsed manifest.json of a module
type ModuleManifest struct {
    SchemaVersion string             `json:"schema_version"` // "1.0"
    Name          string             `json:"name"`
    Version       string             `json:"version"`        // semver
    DisplayName   string             `json:"display_name"`
    Description   string             `json:"description"`
    Author        string             `json:"author"`
    License       string             `json:"license"`
    MinKernel     string             `json:"min_kernel"`     // minimum kernel version
    Dependencies  []ModuleDependency `json:"dependencies"`
    Permissions   []PermissionDef    `json:"permissions"`
    Routes        []RouteDefinition  `json:"routes"`
    Events        EventConfig        `json:"events"`
    Settings      []SettingDef       `json:"settings"`
    HealthCheck   string             `json:"health_check"`   // "/healthz"
    Entrypoint    string             `json:"entrypoint"`     // binary or container image
}

// ModuleDependency declares a required or optional peer module
type ModuleDependency struct {
    Name       string `json:"name"`
    MinVersion string `json:"min_version"` // semver constraint
    Optional   bool   `json:"optional"`
}

// RouteDefinition maps an HTTP path to a module handler
type RouteDefinition struct {
    Method     string `json:"method"`     // GET, POST, PUT, DELETE
    Path       string `json:"path"`       // "/invoices", "/invoices/:id"
    Permission string `json:"permission"` // "finance:invoice:read"
    Version    string `json:"version"`    // "v1"
}

// EventConfig declares published and subscribed events
type EventConfig struct {
    Publishes  []string `json:"publishes"`  // ["invoice.created", "invoice.paid"]
    Subscribes []string `json:"subscribes"` // ["payment.received"]
}

// SettingDef declares a module configuration setting
type SettingDef struct {
    Key          string `json:"key"`
    Type         string `json:"type"`          // string|int|bool|json
    Default      string `json:"default"`
    Required     bool   `json:"required"`
    Description  string `json:"description"`
}

// PermissionDef declares a permission a module introduces
type PermissionDef struct {
    Resource    string   `json:"resource"`    // "invoice"
    Actions     []Action `json:"actions"`
    Description string   `json:"description"`
}

// ModuleInstance is the runtime state of an installed module for a tenant
type ModuleInstance struct {
    Name        string       `json:"name"`
    Version     string       `json:"version"`
    TenantID    string       `json:"tenant_id"`
    Status      ModuleStatus `json:"status"`
    Endpoint    string       `json:"endpoint"`    // "http://mod-finance:8080"
    Config      map[string]string `json:"config"`
    InstalledAt int64        `json:"installed_at"`
    UpdatedAt   int64        `json:"updated_at"`
    Error       string       `json:"error,omitempty"`
}

type ModuleStatus string
const (
    ModuleStatusPending    ModuleStatus = "pending"
    ModuleStatusInstalling ModuleStatus = "installing"
    ModuleStatusActive     ModuleStatus = "active"
    ModuleStatusDisabled   ModuleStatus = "disabled"
    ModuleStatusError      ModuleStatus = "error"
    ModuleStatusUninstalling ModuleStatus = "uninstalling"
)
```

### 4.3 Event Envelope

```go
// Event is the canonical envelope for all bus messages
type Event struct {
    ID            string                 `json:"id"`
    Type          string                 `json:"type"`
    Source        string                 `json:"source"`
    TenantID      string                 `json:"tenant_id"`
    Timestamp     int64                  `json:"timestamp"`
    Version       string                 `json:"version"`
    Data          map[string]interface{} `json:"data"`
    Metadata      EventMetadata          `json:"metadata"`
}

type EventMetadata struct {
    CorrelationID string `json:"correlation_id"`
    CausationID   string `json:"causation_id"`
    UserID        string `json:"user_id,omitempty"`
    TraceID       string `json:"trace_id,omitempty"`
}
```

### 4.4 Gateway Types

```go
// Route is a registered gateway route
type Route struct {
    Method     string `json:"method"`
    Pattern    string `json:"pattern"`     // "/api/v1/finance/invoices/:id"
    Module     string `json:"module"`
    Backend    string `json:"backend"`     // "http://mod-finance:8080"
    Permission string `json:"permission"`
    Version    string `json:"version"`
}

// RateLimitConfig per tenant per endpoint
type RateLimitConfig struct {
    RequestsPerSecond int `json:"rps"`
    BurstSize         int `json:"burst"`
}
```

---

## 5. Algorithms

### 5.1 Dependency Resolution (Topological Sort with Cycle Detection)

```
ALGORITHM resolve_dependencies(target_module, installed_modules):
    graph = {}
    in_degree = {}

    # Build dependency graph
    queue = [target_module]
    while queue is not empty:
        mod = queue.pop()
        if mod.name in graph: continue
        graph[mod.name] = []
        in_degree.setdefault(mod.name, 0)
        for dep in mod.dependencies:
            if dep.name not in installed_modules and not dep.optional:
                ERROR "missing dependency: {dep.name}"
            if dep.name in installed_modules:
                installed_ver = installed_modules[dep.name].version
                if not semver_satisfies(installed_ver, dep.min_version):
                    ERROR "version mismatch: {dep.name} requires >={dep.min_version}, found {installed_ver}"
            graph[mod.name].append(dep.name)
            in_degree[dep.name] = in_degree.get(dep.name, 0) + 1
            queue.append(get_manifest(dep.name))

    # Kahn's algorithm for topological sort
    sorted = []
    start_queue = [n for n in graph if in_degree[n] == 0]
    while start_queue:
        node = start_queue.pop(0)
        sorted.append(node)
        for neighbor in graph[node]:
            in_degree[neighbor] -= 1
            if in_degree[neighbor] == 0:
                start_queue.append(neighbor)

    if len(sorted) != len(graph):
        ERROR "circular dependency detected"

    return sorted  # Load order (dependencies first)
```

### 5.2 Module Loading Sequence

```
ALGORITHM load_module(tenant_id, manifest):
    1. VALIDATE manifest schema and required fields
    2. VERIFY kernel version compatibility (manifest.min_kernel ≤ KERNEL_VERSION)
    3. RESOLVE dependencies via topological sort
    4. For each uninstalled dependency:
       a. INSTALL dependency recursively
    5. CREATE ModuleInstance record in Redis (status=installing)
    6. REGISTER permissions in RBAC system
    7. REGISTER routes in gateway router
    8. SUBSCRIBE to declared events on NATS
    9. START module process/container
   10. WAIT for health check (up to 30s, exponential backoff)
   11. If healthy:
       SET status = active
       PUBLISH event "module.loaded"
   12. If unhealthy:
       SET status = error
       ROLLBACK routes and permissions
       PUBLISH event "module.load_failed"
```

### 5.3 Permission Evaluation

```
ALGORITHM can(tenant_id, user_id, resource, action):
    roles = SMEMBERS("rbac:user:roles:{tenant_id}:{user_id}")
    for role_id in roles:
        perms = SMEMBERS("rbac:role:perms:{tenant_id}:{role_id}")
        if "{resource}:{action}" in perms:
            return ALLOW
        if "{resource}:*" in perms:
            return ALLOW
        if "*:*" in perms:
            return ALLOW
    return DENY
```

This uses Redis SETs for O(1) membership checks per role. With typical users having 1-3 roles, total check time is O(k) where k is the number of roles.

### 5.4 Rate Limiting (Sliding Window)

```
ALGORITHM check_rate_limit(tenant_id, endpoint, limit, window_sec):
    key = "gw:rl:{tenant_id}:{endpoint}"
    now = current_timestamp_ms()
    window_start = now - (window_sec * 1000)

    # Atomic Redis operation via Lua script
    ZREMRANGEBYSCORE(key, 0, window_start)   # Remove old entries
    count = ZCARD(key)                        # Count current window
    if count >= limit:
        return RATE_LIMITED
    ZADD(key, now, "{now}:{random}")         # Add current request
    EXPIRE(key, window_sec)                  # Auto-cleanup
    return ALLOWED
```

### 5.5 Tenant Resolution

```
ALGORITHM resolve_tenant(request):
    # Priority 1: JWT claim
    if request.jwt.tenant_id exists:
        return request.jwt.tenant_id

    # Priority 2: Header
    if request.header("X-Tenant-ID") exists:
        tid = request.header("X-Tenant-ID")
        VALIDATE tid exists in Redis
        return tid

    # Priority 3: Subdomain
    host = request.header("Host")
    subdomain = extract_subdomain(host)
    tid = GET("tenant:domain:{subdomain}")
    if tid exists:
        return tid

    return ERROR "tenant not resolved"
```

---

## 6. Folder Structure

```
kernel/
├── go.mod
├── go.sum
├── Dockerfile
├── Makefile
├── cmd/
│   └── kernel/
│       └── main.go                  # Entry point, wire dependencies, start server
├── internal/
│   ├── auth/
│   │   ├── jwt.go                   # JWT generation, validation, blacklist
│   │   ├── service.go               # Login, register, refresh, logout
│   │   ├── handler.go               # HTTP route handlers
│   │   └── middleware.go            # Auth middleware
│   ├── rbac/
│   │   ├── enforcer.go              # Permission check engine
│   │   ├── model.go                 # Role, Permission types
│   │   ├── handler.go               # CRUD handlers
│   │   └── middleware.go            # RBAC enforcement middleware
│   ├── module/
│   │   ├── manifest.go              # Parse and validate manifest.json
│   │   ├── registry.go              # Module metadata store (Redis)
│   │   ├── loader.go                # Start/stop module processes
│   │   ├── installer.go             # Full install/uninstall lifecycle
│   │   ├── dependency.go            # Dependency graph resolution
│   │   ├── sandbox.go               # Resource limits, isolation
│   │   └── handler.go               # Module management HTTP handlers
│   ├── gateway/
│   │   ├── router.go                # Dynamic radix-tree router
│   │   ├── proxy.go                 # Reverse proxy to modules
│   │   ├── middleware.go            # Middleware chain orchestration
│   │   └── ratelimit.go            # Redis-backed sliding window
│   ├── event/
│   │   ├── bus.go                   # NATS client, pub/sub/request
│   │   ├── handler.go              # System event handlers
│   │   └── types.go                # Event envelope, well-known types
│   ├── config/
│   │   ├── config.go               # Kernel config from env/yaml
│   │   ├── store.go                # Hierarchical config in Redis
│   │   └── handler.go              # Config CRUD handlers
│   ├── store/
│   │   ├── redis.go                # Redis client wrapper
│   │   ├── repository.go           # Generic hash-entity CRUD
│   │   └── schema.go               # Key naming conventions
│   ├── tenant/
│   │   ├── service.go              # Tenant lifecycle
│   │   ├── handler.go              # Tenant HTTP handlers
│   │   └── middleware.go           # Tenant resolution middleware
│   ├── observability/
│   │   ├── logger.go               # slog structured logging
│   │   ├── metrics.go              # Prometheus collectors
│   │   └── tracing.go              # OpenTelemetry trace context
│   └── server/
│       └── server.go               # HTTP server, graceful shutdown
├── pkg/
│   └── sdk/
│       ├── module.go               # Module interface contract
│       ├── context.go              # Request context helpers
│       ├── client.go               # Kernel API client for modules
│       ├── events.go               # Event publishing helpers
│       ├── store.go                # Scoped data store client
│       └── types.go                # Shared type definitions
└── examples/
    └── hello-module/
        ├── manifest.json
        ├── main.go
        ├── permissions.yaml
        └── Dockerfile
```

---

## 7. Module SDK Design

### 7.1 Module Interface

Every module must implement:

```go
type Module interface {
    Manifest() *ModuleManifest
    Init(ctx context.Context, kernel KernelClient) error
    Start(ctx context.Context) error
    Stop(ctx context.Context) error
    HealthCheck(ctx context.Context) error
}
```

### 7.2 KernelClient Interface

The SDK provides a client that modules use to interact with the kernel:

```go
type KernelClient interface {
    // Store operations (scoped to tenant + module)
    Store() StoreClient

    // Event operations
    Events() EventClient

    // Config operations (read-only for own module namespace)
    Config() ConfigClient

    // Logger
    Logger() *slog.Logger

    // Auth helpers
    CurrentUser(ctx context.Context) (*User, error)
    CurrentTenant(ctx context.Context) (*Tenant, error)
}

type StoreClient interface {
    Get(ctx context.Context, key string) (string, error)
    Set(ctx context.Context, key string, value string, ttl time.Duration) error
    Delete(ctx context.Context, key string) error
    List(ctx context.Context, prefix string) ([]string, error)
    HashGet(ctx context.Context, key, field string) (string, error)
    HashSet(ctx context.Context, key string, fields map[string]string) error
    HashGetAll(ctx context.Context, key string) (map[string]string, error)
}

type EventClient interface {
    Publish(ctx context.Context, eventType string, data map[string]interface{}) error
    Subscribe(eventType string, handler EventHandler) error
    Unsubscribe(eventType string) error
}

type ConfigClient interface {
    Get(ctx context.Context, key string) (string, error)
    GetAll(ctx context.Context) (map[string]string, error)
}
```

### 7.3 Module Registration Flow

1. Module binary starts and calls `sdk.Register(myModule)`
2. SDK reads `manifest.json` from the module's working directory
3. SDK connects to kernel's internal gRPC/HTTP registration endpoint
4. Kernel validates manifest, checks dependencies
5. Kernel registers routes, permissions, event subscriptions
6. Kernel marks module as `active`
7. Module starts serving on its declared endpoint

---

## 8. Redis Schema Design

### 8.1 Key Naming Convention

```
{domain}:{scope}:{identifier}:{sub-qualifier}
```

All tenant-scoped keys include `{tenant_id}` in the path. Module-scoped keys additionally include `{module_name}`.

### 8.2 Complete Key Map

```
# ─── Tenants ───
tenant:{tenant_id}                              → HASH {id, name, domain, status, plan, created_at, updated_at}
tenant:domain:{domain}                          → STRING tenant_id
tenant:idx                                      → SET of tenant_ids

# ─── Authentication ───
auth:user:{user_id}                             → HASH {id, tenant_id, email, name, password_hash, status, created_at}
auth:email:{email}                              → STRING user_id
auth:session:{session_id}                       → HASH {user_id, tenant_id, created_at, expires_at}  TTL=7d
auth:refresh:{refresh_token_hash}               → STRING session_id  TTL=7d
auth:blacklist:{jti}                            → STRING "1"  TTL=access_token_ttl
auth:user:tenant:{tenant_id}                    → SET of user_ids

# ─── RBAC ───
rbac:role:{tenant_id}:{role_id}                 → HASH {id, tenant_id, name, description, is_system, created_at}
rbac:role:perms:{tenant_id}:{role_id}           → SET of "resource:action" strings
rbac:user:roles:{tenant_id}:{user_id}           → SET of role_ids
rbac:roles:{tenant_id}                          → SET of role_ids

# ─── Module Registry ───
mod:manifest:{module_name}:{version}            → STRING (JSON-encoded manifest)
mod:versions:{module_name}                      → SORTED SET (version → timestamp)
mod:installed:{tenant_id}                       → SET of module_names
mod:instance:{tenant_id}:{module_name}          → HASH {name, version, status, endpoint, installed_at, updated_at, error}
mod:config:{tenant_id}:{module_name}            → HASH {key→value config entries}
mod:deps:{module_name}:{version}                → SET of "dep_name:min_version"
mod:data:{tenant_id}:{module_name}:{key}        → (any type — module's data namespace)

# ─── API Gateway ───
gw:routes:{tenant_id}                           → HASH {path_pattern → JSON(Route)}
gw:rl:{tenant_id}:{endpoint_hash}               → SORTED SET (timestamps for sliding window)

# ─── Configuration ───
config:global                                   → HASH {key→value}
config:tenant:{tenant_id}                       → HASH {key→value}
config:module:{tenant_id}:{module_name}         → HASH {key→value}

# ─── Events ───
event:subs:{event_type}                         → SET of module_names
event:dlq:{event_id}                            → HASH {id, type, data, error, attempts, last_attempt}
```

### 8.3 Index Strategy

- **Email lookup**: `auth:email:{email}` → direct user ID resolution, O(1)
- **Domain lookup**: `tenant:domain:{domain}` → direct tenant ID resolution, O(1)
- **Module listing**: `mod:installed:{tenant_id}` → SET membership, O(1) check
- **Permission check**: `rbac:role:perms:{tenant_id}:{role_id}` → SISMEMBER, O(1)

---

## 9. Event Bus Message Formats

### 9.1 Envelope Schema

```json
{
  "$schema": "ora-event/1.0",
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "type": "module.installed",
  "source": "kernel",
  "tenant_id": "t_abc123",
  "timestamp": 1709836800000,
  "version": "1.0",
  "data": {
    "module_name": "finance",
    "module_version": "2.1.0"
  },
  "metadata": {
    "correlation_id": "corr_xyz789",
    "causation_id": "cause_def456",
    "user_id": "u_admin01",
    "trace_id": "trace_00112233"
  }
}
```

### 9.2 NATS Subject Naming

```
ora.{tenant_id}.{domain}.{action}

Examples:
  ora.t_abc123.module.installed
  ora.t_abc123.module.uninstalled
  ora.t_abc123.finance.invoice.created
  ora.t_abc123.hr.employee.hired
  ora.*.system.health.check          (wildcard subscription)
```

### 9.3 Well-Known Kernel Events

| Event Type | Source | Description |
|---|---|---|
| `kernel.started` | kernel | Kernel instance booted |
| `kernel.stopping` | kernel | Graceful shutdown initiated |
| `module.registered` | kernel | New module version registered in catalog |
| `module.installed` | kernel | Module installed for tenant |
| `module.uninstalled` | kernel | Module removed for tenant |
| `module.enabled` | kernel | Module activated |
| `module.disabled` | kernel | Module deactivated |
| `module.error` | kernel | Module health check failed |
| `module.upgraded` | kernel | Module version changed |
| `tenant.created` | kernel | New tenant provisioned |
| `tenant.suspended` | kernel | Tenant suspended |
| `auth.login` | kernel | User authenticated |
| `auth.logout` | kernel | User session ended |
| `auth.failed` | kernel | Failed authentication attempt |
| `rbac.role.changed` | kernel | Role permissions modified |
| `config.changed` | kernel | Configuration value updated |

---

## 10. API Gateway Routing Strategy

### 10.1 URL Structure

```
/api/v{version}/{module_name}/{resource_path}

Examples:
  GET    /api/v1/finance/invoices
  POST   /api/v1/finance/invoices
  GET    /api/v1/finance/invoices/inv_001
  PUT    /api/v1/hr/employees/emp_001
  DELETE /api/v1/inventory/products/prod_001
```

### 10.2 Routing Pipeline

```
Request → [Log] → [Metrics] → [CORS] → [Auth] → [Tenant] → [RBAC] → [RateLimit] → [Proxy] → Module
                                                                                        ↓
Response ← [Log] ← [Metrics] ← ─────────────────────────────────────────────────── Module Response
```

### 10.3 Route Resolution Algorithm

1. Parse URL: extract version, module name, resource path
2. Lookup module instance for resolved tenant: `mod:instance:{tenant_id}:{module_name}`
3. Verify module status == `active`
4. Match method + path against module's registered routes
5. Extract required permission from route metadata
6. Enforce RBAC
7. Proxy request to module endpoint, rewriting path

### 10.4 Kernel-Reserved Routes

```
POST   /api/v1/auth/login
POST   /api/v1/auth/register
POST   /api/v1/auth/refresh
POST   /api/v1/auth/logout
GET    /api/v1/auth/me

GET    /api/v1/tenants
POST   /api/v1/tenants
GET    /api/v1/tenants/:id

GET    /api/v1/modules
POST   /api/v1/modules/install
POST   /api/v1/modules/:name/enable
POST   /api/v1/modules/:name/disable
DELETE /api/v1/modules/:name

GET    /api/v1/roles
POST   /api/v1/roles
PUT    /api/v1/roles/:id
DELETE /api/v1/roles/:id

GET    /api/v1/config
PUT    /api/v1/config/:key

GET    /healthz
GET    /readyz
GET    /metrics
```

---

## 11. Module Installation Lifecycle

### 11.1 Full Lifecycle State Machine

```
        ┌───────────┐
    ┌──▶│  pending   │◀── POST /modules/install
    │   └─────┬─────┘
    │         │ validate manifest
    │         ▼
    │   ┌───────────┐
    │   │installing  │── resolve deps, register perms, start process
    │   └─────┬─────┘
    │         │
    │    ┌────┴────┐
    │    ▼         ▼
    │ ┌──────┐ ┌───────┐
    │ │active│ │ error │──▶ rollback routes/perms
    │ └──┬───┘ └───────┘
    │    │
    │    ├── POST /modules/:name/disable
    │    ▼
    │ ┌──────────┐
    │ │ disabled  │
    │ └──┬───────┘
    │    │
    │    ├── POST /modules/:name/enable → active
    │    │
    │    ├── DELETE /modules/:name
    │    ▼
    │ ┌──────────────┐
    │ │ uninstalling  │── deregister routes, perms, stop process
    │ └──────┬───────┘
    │        │
    │        ▼
    │   (removed from registry)
    │
    └── POST /modules/install (re-install)
```

### 11.2 Safe Upgrade Procedure

1. Install new version alongside old version (blue-green)
2. Run new version's health check
3. Gradually shift traffic (canary: 10% → 50% → 100%)
4. If errors exceed threshold, automatic rollback
5. Remove old version after stabilization period (5 minutes default)

---

## 12. Performance Optimization Strategies

### 12.1 Redis Optimizations

| Strategy | Implementation |
|---|---|
| Connection pooling | `MinIdleConns=10`, `PoolSize=100` |
| Pipelining | Batch related reads into `Pipeline()` |
| Lua scripts | Rate limiting, atomic permission checks |
| Key expiry | Sessions, blacklist, rate-limit windows auto-expire |
| Hash packing | Store entities as HASHes, not individual keys |
| Cluster mode | Shard by tenant_id using hash tags `{tenant_id}` |

### 12.2 Gateway Optimizations

| Strategy | Implementation |
|---|---|
| Radix tree routing | O(k) lookup where k=path length, not route count |
| Connection pooling | Reuse TCP connections to module backends |
| Response streaming | Stream large responses without buffering |
| HTTP/2 | Multiplexed connections to modules |
| Circuit breaker | Fail-fast when module is unhealthy |
| Permission cache | LRU cache for RBAC decisions, 60s TTL |

### 12.3 Event Bus Optimizations

| Strategy | Implementation |
|---|---|
| NATS JetStream | At-least-once delivery with acknowledgment |
| Batch publishing | Accumulate events, flush every 10ms or 100 events |
| Subject partitioning | Partition by tenant_id for parallelism |
| Dead letter queue | Retry failed events 3 times with exponential backoff |

### 12.4 Kernel Optimizations

| Strategy | Implementation |
|---|---|
| Zero-allocation routing | Pre-compiled route patterns |
| sync.Pool | Reuse request/response buffers |
| Context propagation | Pass tenant/user via context, avoid repeated lookups |
| Graceful shutdown | Drain connections over 30s |
| Binary size | Disable CGO, use `-ldflags="-s -w"` |

---

## 13. Security Design

### 13.1 Authentication

- **Password storage**: bcrypt with cost=12
- **Access tokens**: JWT RS256, 15-minute expiry, contains `{user_id, tenant_id, roles, jti}`
- **Refresh tokens**: Opaque 256-bit random, 7-day expiry, stored as SHA256 hash in Redis
- **Token blacklist**: On logout, `jti` added to `auth:blacklist:{jti}` with TTL = remaining token lifetime
- **Brute-force protection**: Lock account after 5 failed attempts within 15 minutes

### 13.2 Authorization

- **RBAC model**: Users → Roles → Permissions (resource:action)
- **Default roles**: `super_admin` (all), `tenant_admin` (tenant-scoped all), `user` (read-only)
- **Module permissions**: Modules declare required permissions; kernel registers them at install
- **Wildcard permissions**: `*:*` (superadmin), `finance:*` (module admin)
- **Row-level security**: Delegated to modules via tenant_id scoping

### 13.3 Multi-Tenant Isolation

- Every Redis key is namespaced by tenant_id
- Every NATS subject includes tenant_id
- JWT contains tenant_id claim — cannot be spoofed
- Modules receive tenant_id via SDK context — enforced by kernel
- Cross-tenant access requires explicit `super_admin` permission

### 13.4 Module Sandboxing

- **Container isolation**: Each module runs in its own container/pod
- **Network policies**: Modules can only reach kernel API and their own datastores
- **Resource limits**: CPU/memory limits enforced via cgroups/Kubernetes resource quotas
- **No direct Redis access**: Modules use SDK StoreClient, which scopes all keys
- **API rate limiting**: Per-tenant, per-module, per-endpoint

### 13.5 Transport Security

- All internal communication over mTLS
- External API behind TLS 1.3 termination at load balancer
- NATS connections authenticated with NKEY or JWT credentials
- Redis requires password authentication, TLS in production

---

## 14. Implementation

See `kernel/` directory for the complete Go implementation skeleton.

The implementation follows Clean Architecture with Hexagonal ports-and-adapters:

- **Domain**: Pure Go types and interfaces (no dependencies)
- **Ports**: Interface definitions for external systems
- **Adapters**: Concrete implementations (Redis, NATS, HTTP)
- **Application**: Use cases that orchestrate domain logic through ports

Total estimated SLOC: ~5,000 (well within the 30k limit, leaving room for production hardening).
