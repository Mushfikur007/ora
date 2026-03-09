# ORA ERP Architecture

## Core stack

- Backend core engine: Rust (`backend/core`)
- API gateway and module manager: Go (`backend/api`)
- Frontend: Next.js + React (`frontend`)
- AI microservices: FastAPI (`ai/services`)
- Database: CockroachDB (`docker-compose.yml`)
- Cache: Redis (`docker-compose.yml`)
- Event system: NATS + Kafka-compatible broker (`docker-compose.yml`)

## Data flow

1. Frontend requests hit the Go API Gateway.
2. Gateway orchestrates module handlers and Rust core engine.
3. Operational data is persisted in CockroachDB.
4. Hot/session data is stored in Redis.
5. Async workflows are emitted through NATS/Kafka.
6. AI service consumes data/events and exposes prediction endpoints.
