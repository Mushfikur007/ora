.PHONY: dev bootstrap up down run-api run-ai run-frontend \
        test test-rust test-go test-frontend test-ai \
        fmt lint db-init db-reset seed status logs

# ─── ONE-LINE LOCAL DEV ──────────────────────────────────────
## Start entire ORA ERP stack locally (infra + services)
dev:
	@bash dev.sh all

## Infrastructure only (DB, cache, brokers, monitoring)
infra:
	@bash dev.sh infra

stop:
	@bash dev.sh stop

logs:
	@bash dev.sh logs

status:
	@bash dev.sh status

# ─── BOOTSTRAP ───────────────────────────────────────────────
bootstrap:
	[ -f .env ] || cp .env.example .env
	[ -d .venv ] || python3 -m venv .venv
	.venv/bin/pip install --upgrade pip
	.venv/bin/pip install -r requirements.txt
	cd frontend && npm install
	cd backend/api && go mod tidy
	cd backend/core && cargo check

# ─── INDIVIDUAL SERVICES ─────────────────────────────────────
run-api:
	cd backend/api && go run ./cmd/server

run-ai:
	.venv/bin/uvicorn ai.services.main:app \
		--host 0.0.0.0 --port 8001 --reload

run-frontend:
	cd frontend && npm run dev

# ─── TESTING ─────────────────────────────────────────────────
test: test-rust test-go test-ai test-frontend

test-rust:
	cd backend/core && cargo test

test-go:
	cd backend/api && go test ./...

test-frontend:
	cd frontend && npm test -- --passWithNoTests --ci

test-ai:
	.venv/bin/pytest ai/tests -v

# ─── DB ──────────────────────────────────────────────────────
db-init:
	docker compose up -d db-init

db-reset:
	@bash scripts/reset_db.sh

seed:
	@bash scripts/seed_data.sh

# ─── CODE QUALITY ────────────────────────────────────────────
lint:
	.venv/bin/ruff check ai
	cd backend/core && cargo clippy -- -D warnings

fmt:
	.venv/bin/ruff format ai
	cd backend/core && cargo fmt
	cd backend/api  && gofmt -w .

