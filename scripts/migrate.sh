#!/bin/bash
set -euo pipefail

DB_DSN="${DATABASE_URL:-host=localhost port=5432 user=ticketforge password=ticketforge dbname=ticketforge sslmode=disable}"

echo "Running migrations..."
if command -v goose &> /dev/null; then
    goose -dir migrations postgres "$DB_DSN" up
else
    echo "goose not installed. Install with: go install github.com/pressly/goose/v3/cmd/goose@latest"
    exit 1
fi

echo "Migrations complete."
