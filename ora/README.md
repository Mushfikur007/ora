# ORA ERP

**Operations · Resources · Automation**

A production-grade, open-source ERP platform designed for **multi-company tenancy**, **200 k+ concurrent users**, and deep **AI/ML integration** — Finance, HR, Inventory, Sales, custom modules.

---

## Quick start (one command)

```bash
make dev          # or:  bash dev.sh
```

`make dev` will:
1. Check that Docker + Docker Compose are available
2. Copy `.env.example → .env` if needed
3. Activate the Python venv and install Python deps
4. Resolve npm deps
5. Start all 13 infrastructure + application services
6. Apply DB schemas + seed data automatically
7. Print the service URL table

---

## How to run (step by step)

### Option A – Full Docker stack (recommended)

```bash
# 1. Clone and enter the repo
git clone <repo-url> && cd ora

# 2. Start everything (infra + apps)
docker compose up -d --build

# 3. Wait for DB init + seed (~30s), then open:
#    Frontend:  http://localhost:3000
#    API:       http://localhost:8080/healthz
#    Login:     admin@demo-corp.com / demo1234
```

### Option B – Local dev (frontend + API outside Docker)

```bash
# 1. Start only infrastructure
docker compose up -d cockroachdb redis clickhouse nats kafka opensearch prometheus grafana

# 2. Wait for CockroachDB health, then init DB
docker compose up db-init

# 3. Start Go API gateway (terminal 1)
cd backend/api
export COCKROACH_URL="postgresql://root@localhost:26257/ora?sslmode=disable"
export REDIS_URL="redis://localhost:6379"
go run cmd/server/main.go
# → API on http://localhost:8080

# 4. Start Next.js frontend (terminal 2)
cd frontend
npm install
npm run dev
# → Frontend on http://localhost:3000

# 5. (Optional) Start AI service (terminal 3)
source .venv/bin/activate
pip install -r requirements.txt
uvicorn ai.services.main:app --host 0.0.0.0 --port 8001 --reload
# → AI API on http://localhost:8001/docs
```

### Option C – Bare-metal (no Docker at all)

```bash
# Prerequisites: CockroachDB, Redis, Go 1.22+, Node 20+, Rust 1.70+, Python 3.11+

# 1. Start CockroachDB
cockroach start-single-node --insecure --background
cockroach sql --insecure -e "CREATE DATABASE IF NOT EXISTS ora;"
for f in db/schema/*.sql; do cockroach sql --insecure --database=ora -f "$f"; done
for f in db/seeds/*.sql; do cockroach sql --insecure --database=ora -f "$f"; done

# 2. Start Redis
redis-server --daemonize yes

# 3-5. Same as Option B steps 3-5
```

### Useful commands

```bash
# View logs
docker compose logs -f api-gateway frontend

# Stop everything
docker compose down

# Reset DB (wipe + re-seed)
docker compose down -v
docker compose up -d

# Run all tests
cd backend/core && cargo test            # Rust (8 tests)
cd backend/api  && go test ./...         # Go
source .venv/bin/activate && pytest ai/tests/ -q  # AI (9 tests)
cd frontend     && npm run build         # Frontend build check
```

---

## Service URLs

| Service           | URL                            | Notes                          |
|-------------------|-------------------------------|--------------------------------|
| Frontend          | http://localhost:3000          | Next.js 14 SSR                 |
| API Gateway       | http://localhost:8080          | Go / chi                       |
| AI Service        | http://localhost:8001          | FastAPI – 5 ML endpoints       |
| AI Swagger Docs   | http://localhost:8001/docs     |                                |
| CockroachDB SQL   | postgresql://localhost:26257   | user=root, db=ora              |
| CockroachDB UI    | http://localhost:8081          |                                |
| ClickHouse HTTP   | http://localhost:8123          | analytics / feature store      |
| Redis             | redis://localhost:6379         |                                |
| NATS              | nats://localhost:4222          |                                |
| Kafka (Redpanda)  | localhost:9092                 |                                |
| OpenSearch        | http://localhost:9200          |                                |
| Prometheus        | http://localhost:9090          |                                |
| Grafana           | http://localhost:3001          | admin / admin                  |

---

## Architecture

```
┌────────────────────────────────────────────────────────────┐
│  Browser / Mobile                                          │
│  Next.js 14  (port 3000)                                   │
└──────────────────────┬─────────────────────────────────────┘
                       │ HTTPS / JWT
┌──────────────────────▼─────────────────────────────────────┐
│  Go API Gateway  (port 8080)                               │
│  chi · CORS · request logging · JWT middleware              │
│  25+ REST endpoints: auth, dashboard, finance, hr,         │
│  inventory, sales, extensions  (real CRUD + Redis cache)   │
└──────┬───────────────────────────────┬─────────────────────┘
       │ domain calls                  │ HTTP
┌──────▼──────┐                 ┌──────▼──────┐
│ Rust Core   │                 │ AI Service  │
│ (lib crate) │                 │ FastAPI     │
│ finance.rs  │                 │ port 8001   │
│ inventory.rs│                 │  /sales     │
│ types.rs    │                 │  /inventory │
│ errors.rs   │                 │  /finance   │
└──────┬──────┘                 │  /workflow  │
       │                        │  /reports   │
       │                        └──────┬──────┘
       │                               │
┌──────▼───────────────────────────────▼────────────────────┐
│  Data Layer                                               │
│  CockroachDB (OLTP)  ←→  ClickHouse (OLAP / feat store)  │
│  Redis (cache/session)   NATS (pub-sub)                   │
│  Kafka/Redpanda (events) OpenSearch (full-text)           │
└───────────────────────────────────────────────────────────┘
       │                               │
┌──────▼──────┐                 ┌──────▼──────┐
│ Prometheus  │─────────────────│  Grafana    │
│ port 9090   │                 │  port 3001  │
└─────────────┘                 └─────────────┘
```

---

## Repository structure

```
ora-erp/
├── backend/
│   ├── core/          # Rust – domain engine (EOQ, invoicing, errors)
│   └── api/           # Go  – HTTP gateway + JWT auth
├── frontend/          # Next.js 14 web app
├── ai/
│   ├── services/      # FastAPI ML endpoints
│   │   ├── main.py
│   │   ├── sales_forecast.py       # Prophet / LSTM
│   │   ├── inventory_demand.py     # LightGBM + EOQ
│   │   ├── financial_anomaly.py    # Isolation Forest
│   │   ├── workflow_suggestions.py # ALS collaborative filtering
│   │   └── smart_reporting.py      # KPI engine + narrative
│   ├── pipelines/
│   │   └── preprocessing.py        # CockroachDB → ClickHouse ETL
│   └── tests/
│       └── test_health.py          # Smoke tests for all 6 endpoints
├── db/
│   ├── schema/        # CockroachDB migrations
│   │   ├── 001_core_schema.sql
│   │   ├── 002_finance_schema.sql
│   │   ├── 003_hr_schema.sql
│   ├── 004_inventory_schema.sql
│   │   └── 005_sales_schema.sql
│   │   └── 006_extensibility_schema.sql
│   ├── analytics/     # ClickHouse DDL + feature store
│   │   └── 001_analytics_schema.sql
│   └── seeds/
│       └── 001_seed.sql            # Demo company, 5 users, stock
├── addons/            # Custom module scaffold
├── infra/
│   ├── prometheus/prometheus.yml
│   └── grafana/provisioning/datasources/
├── docker-compose.yml # 13 services
├── Makefile
├── dev.sh             # One-liner orchestrator
├── requirements.txt
└── .env.example
```

---

## AI capabilities

| Module                  | Algorithm                                           | Endpoint                    |
|-------------------------|----------------------------------------------------|-----------------------------|
| Sales Forecasting       | Prophet (≤730 days) / LSTM (PyTorch, >730 days)    | `GET /sales/forecast`       |
| Inventory Demand        | LightGBM + lag/rolling features + EOQ              | `GET /inventory/demand`     |
| Financial Anomaly       | Isolation Forest (unsupervised)                    | `GET /finance/anomalies`    |
| Workflow Suggestions    | ALS matrix factorisation + rule-based cold-start   | `GET /workflow/suggestions` |
| Smart Reporting         | KPI aggregation + trend classification + NLG       | `GET /reports/dashboard`    |

### ETL preprocessing pipeline

```bash
# Full historical load
python ai/pipelines/preprocessing.py --mode full

# Incremental (append since date)
python ai/pipelines/preprocessing.py --mode incremental --since 2025-01-01
```

---

## Database schema

| File                         | Tables                                                                  |
|-----------------------------|-------------------------------------------------------------------------|
| `001_core_schema.sql`        | companies, roles, users, sessions, module_registry, settings, audit_logs |
| `002_finance_schema.sql`     | accounts, journal_entries, journal_entry_lines, invoices, invoice_lines, payments, budgets |
| `003_hr_schema.sql`          | departments, employees, payroll_runs, payroll_lines, leave_types, leave_requests, attendance |
| `004_inventory_schema.sql`   | warehouses, product_categories, products, stock, stock_movements, purchase_orders, purchase_order_lines |
| `005_sales_schema.sql`       | partners, sale_orders, sale_order_lines, crm_stages, opportunities, activities |
| `006_extensibility_schema.sql` | user_modules, module_events, ledger (plugin/extension system) |

Multi-tenancy: every table carries a `company_id` UUID enforced by API middleware.

---

## Running tests

```bash
make test              # all suites
make test-rust         # cargo test
make test-go           # go test ./...
make test-ai           # pytest ai/tests/ -v
make test-frontend     # npm test
```

---

## Make targets

```
make dev           Start the full stack
make infra         Start only infrastructure services
make stop          Stop and remove all containers
make logs          Tail all service logs
make status        Show container health table
make bootstrap     Install deps without Docker
make test          Run all test suites
make lint          Lint all languages
make fmt           Format all languages
```

---

## Tech stack

| Layer          | Technology              | Version |
|----------------|------------------------|---------|
| Frontend       | Next.js + React         | 14 / 18 |
| API Gateway    | Go + chi                | 1.22    |
| Domain Engine  | Rust                    | 1.93    |
| AI/ML Service  | Python + FastAPI        | 3.11    |
| OLTP DB        | CockroachDB             | 24.2    |
| Analytics DB   | ClickHouse              | 24.8    |
| Cache          | Redis                   | 7.4     |
| Messaging      | NATS                    | 2.10    |
| Events         | Redpanda (Kafka)        | 24.2    |
| Search         | OpenSearch              | 2.16    |
| Monitoring     | Prometheus + Grafana    | latest  |

---

## Licence

[MIT](LICENSE)

