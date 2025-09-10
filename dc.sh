#!/usr/bin/env bash
set -euo pipefail

# Run from repo root (directory of this script)
cd "$(dirname "$0")"

# Prefer Docker Compose v2; fallback to v1
if docker compose version >/dev/null 2>&1; then
  COMPOSE=(docker compose)
elif command -v docker-compose >/dev/null 2>&1; then
  COMPOSE=(docker-compose)
else
  echo "Docker Compose not found. Install Docker Compose v2 (docker compose) or v1 (docker-compose)." >&2
  exit 1
fi

# Down (remove containers, networks, volumes), rebuild, and up
"${COMPOSE[@]}" down -v
"${COMPOSE[@]}" build
"${COMPOSE[@]}" up -d

# Show status
"${COMPOSE[@]}" ps