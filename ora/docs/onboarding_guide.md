# Onboarding Guide

## Prerequisites
- Docker and Docker Compose plugin
- Rust toolchain
- Go 1.22+
- Node.js 20+
- Python 3.11+

## Quick start
1. Copy environment template: `cp .env.example .env`
2. Start infra: `make up`
3. Install app dependencies: `make bootstrap`
4. Run services:
   - API: `make run-api`
   - AI: `make run-ai`
   - Frontend: `make run-frontend`
