#!/usr/bin/env bash
# =============================================================
# dev.sh  –  ORA ERP one-line local development starter
#
# Usage:
#   bash dev.sh              # start everything
#   bash dev.sh infra        # infra only (db, cache, brokers)
#   bash dev.sh services     # app services only (requires infra)
#   bash dev.sh stop         # tear down all containers
#   bash dev.sh logs         # follow all container logs
#   bash dev.sh status       # show running services + ports
# =============================================================

set -euo pipefail

COMPOSE="docker compose"
VENV=".venv"
RESET='\033[0m'
BOLD='\033[1m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
CYAN='\033[0;36m'
RED='\033[0;31m'

# ─── Helpers ──────────────────────────────────────────────────

banner() { echo -e "\n${BOLD}${CYAN}── $* ──${RESET}"; }
ok()     { echo -e "  ${GREEN}✓${RESET} $*"; }
warn()   { echo -e "  ${YELLOW}⚠${RESET}  $*"; }
die()    { echo -e "  ${RED}✗${RESET} $*"; exit 1; }

check_dep() {
    command -v "$1" &>/dev/null || die "'$1' not found. Please install it first."
    ok "$1 found"
}

# ─── Preflight ────────────────────────────────────────────────

preflight() {
    banner "Preflight checks"
    check_dep docker
    check_dep node
    check_dep python3
    # Go + cargo are optional for local dev (compose handles build)
    command -v go    &>/dev/null && ok "go found"    || warn "go not found – skip local Go builds"
    command -v cargo &>/dev/null && ok "cargo found" || warn "cargo not found – skip local Rust builds"
}

# ─── Environment setup ────────────────────────────────────────

setup_env() {
    banner "Environment"
    if [[ ! -f .env ]]; then
        cp .env.example .env
        ok "Created .env from .env.example – review before production deployment"
    else
        ok ".env already exists"
    fi
}

# ─── Python venv ─────────────────────────────────────────────

setup_python() {
    banner "Python virtual environment"
    if [[ ! -d "$VENV" ]]; then
        python3 -m venv "$VENV"
        ok "Created $VENV"
    fi
    # shellcheck disable=SC1090
    source "$VENV/bin/activate"
    pip install --quiet --upgrade pip
    pip install --quiet -r requirements.txt
    ok "Python dependencies installed"
}

# ─── Node modules ─────────────────────────────────────────────

setup_node() {
    banner "Frontend (Node.js)"
    pushd frontend > /dev/null
    if [[ ! -d node_modules ]]; then
        npm ci --silent
        ok "npm packages installed"
    else
        ok "node_modules already present"
    fi
    popd > /dev/null
}

# ─── Start infrastructure containers ─────────────────────────

start_infra() {
    banner "Starting infrastructure containers"
    $COMPOSE up -d cockroachdb clickhouse redis nats kafka opensearch
    echo -ne "  Waiting for CockroachDB"
    for i in {1..30}; do
        $COMPOSE exec -T cockroachdb cockroach sql --insecure \
            --execute "SELECT 1" &>/dev/null && break || true
        echo -n "."
        sleep 2
    done
    echo ""
    ok "CockroachDB ready"
    $COMPOSE up -d db-init
    ok "DB schema applied"
}

# ─── Start application services ──────────────────────────────

start_services() {
    banner "Starting application services"
    $COMPOSE up -d ai-service api-gateway frontend prometheus grafana
    ok "All services started"
}

# ─── Status summary ──────────────────────────────────────────

show_status() {
    banner "ORA ERP is running"
    echo ""
    printf "  %-30s %s\n" "Service"         "URL"
    printf "  %-30s %s\n" "──────────────"  "──────────────────────"
    printf "  %-30s %s\n" "Frontend"         "http://localhost:3000"
    printf "  %-30s %s\n" "API Gateway"      "http://localhost:8080"
    printf "  %-30s %s\n" "AI Service"       "http://localhost:8001/docs"
    printf "  %-30s %s\n" "CockroachDB UI"   "http://localhost:8081"
    printf "  %-30s %s\n" "ClickHouse HTTP"  "http://localhost:8123"
    printf "  %-30s %s\n" "Prometheus"       "http://localhost:9090"
    printf "  %-30s %s\n" "Grafana"          "http://localhost:3001  (admin/admin)"
    printf "  %-30s %s\n" "NATS Monitor"     "http://localhost:8222"
    printf "  %-30s %s\n" "Redpanda Console" "http://localhost:8082"
    echo ""
    echo -e "  ${BOLD}Stop with:${RESET}  bash dev.sh stop"
    echo ""
}

# ─── Main dispatch ───────────────────────────────────────────

CMD="${1:-all}"

case "$CMD" in
    all)
        preflight
        setup_env
        setup_python
        setup_node
        start_infra
        start_services
        show_status
        ;;
    infra)
        preflight
        setup_env
        start_infra
        show_status
        ;;
    services)
        start_services
        show_status
        ;;
    stop)
        banner "Stopping all containers"
        $COMPOSE down
        ok "Done"
        ;;
    logs)
        $COMPOSE logs -f
        ;;
    status)
        $COMPOSE ps
        show_status
        ;;
    *)
        echo "Usage: bash dev.sh [all|infra|services|stop|logs|status]"
        exit 1
        ;;
esac
