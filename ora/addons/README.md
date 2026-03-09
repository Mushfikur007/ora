# Addons

This folder contains ERP modules that can be enabled/disabled per tenant.

- `finance/`
- `hr/`
- `inventory/`
- `sales/`

# Start infrastructure
cd /home/betopia/ora/ora/ora
docker compose up -d cockroachdb redis nats

# Create database (first time only)
docker compose exec cockroachdb cockroach sql --insecure --execute "CREATE DATABASE IF NOT EXISTS ora;"

# Run the ERP server
go run . -c ora.conf