#!/usr/bin/env bash
set -euo pipefail

docker compose exec cockroachdb cockroach sql --insecure --host=cockroachdb:26257 --execute "DROP DATABASE IF EXISTS ora; CREATE DATABASE ora;"
docker compose exec cockroachdb cockroach sql --insecure --host=cockroachdb:26257 --database=ora --file=/workspace/db/schema/001_core_schema.sql

echo "Database reset complete."
