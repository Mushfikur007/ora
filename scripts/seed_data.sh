#!/usr/bin/env bash
set -euo pipefail

docker compose exec cockroachdb cockroach sql --insecure --host=cockroachdb:26257 --database=ora --file=/workspace/db/seeds/001_seed.sql

echo "Seed data loaded."
