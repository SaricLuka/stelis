#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."
if [[ ! -f .env ]]; then
  echo "Copy .env.example to .env and set the database passwords first." >&2
  exit 1
fi

# Keep the original development volume and expose PostgreSQL only on localhost.
exec docker compose --project-directory . --env-file .env -f release/compose.yaml -f - "$@" <<'YAML'
name: stelis
services:
  server:
    build:
      dockerfile: ../../release/Dockerfile
  postgres:
    ports:
      - "127.0.0.1:${POSTGRES_PORT:-5432}:5432"
YAML
