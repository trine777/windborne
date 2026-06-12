#!/usr/bin/env bash
# CI migration lane (ops_and_deploy §6.5): for every service run
# up -> down -> up against a throwaway dockerized postgres.
set -euo pipefail
cd "$(dirname "$0")/.."

CONTAINER=windborne-migrate-dryrun
PORT="${MIGRATE_DRYRUN_PORT:-55432}"

cleanup() { docker rm -f "$CONTAINER" > /dev/null 2>&1 || true; }
trap cleanup EXIT
cleanup

docker run -d --name "$CONTAINER" -p "${PORT}:5432" \
  -e POSTGRES_USER=windborne -e POSTGRES_PASSWORD=dryrun \
  pgvector/pgvector:pg17 > /dev/null

echo "waiting for postgres..."
for _ in $(seq 1 30); do
  if docker exec "$CONTAINER" pg_isready -U windborne > /dev/null 2>&1; then break; fi
  sleep 1
done

SERVICES="account commerce payment entitlement nailforge forge-worker admin"
for svc in $SERVICES; do
  db="${svc//-/_}_db"
  [ "$svc" = nailforge ] && db=forge_db
  docker exec "$CONTAINER" createdb -U windborne "$db" 2>/dev/null || true
  # payment needs btree_gist (created by superuser in prod init.sh)
  docker exec "$CONTAINER" psql -U windborne -d "$db" \
    -c "CREATE EXTENSION IF NOT EXISTS btree_gist;" > /dev/null

  dsn="postgres://windborne:dryrun@localhost:${PORT}/${db}?sslmode=disable"
  # skip services without a migrations dir (e.g. stateless variants)
  dir=$svc; [ "$svc" = nailforge ] && dir=forge
  [ -d "backend/migrations/$dir" ] || { echo "skip $svc (no migrations)"; continue; }

  echo "== $svc: up -> down -> up =="
  (cd backend && \
    go run ./cmd/migrate --service "$svc" --dsn "$dsn" --direction up && \
    go run ./cmd/migrate --service "$svc" --dsn "$dsn" --direction down && \
    go run ./cmd/migrate --service "$svc" --dsn "$dsn" --direction up)
done

echo "migration dryrun: all services OK"
