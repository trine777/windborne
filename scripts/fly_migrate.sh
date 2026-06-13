#!/usr/bin/env bash
# Run golang-migrate for all Windborne schemas on Fly (release job).
# Usage: scripts/fly_migrate.sh <staging|production>
# Requires: fly app windborne-{env}-migrate (or override FLY_MIGRATE_APP) with DATABASE_URL secrets set.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
ENV="${1:?usage: fly_migrate.sh staging|production}"

case "$ENV" in
  staging)    APP="${FLY_MIGRATE_APP:-windborne-staging-migrate}" ;;
  production) APP="${FLY_MIGRATE_APP:-windborne-prod-migrate}" ;;
  *) echo "unknown env: $ENV" >&2; exit 2 ;;
esac

SERVICES=(account commerce payment entitlement nailforge admin)

echo "==> migrate via fly machine on ${APP}"
for svc in "${SERVICES[@]}"; do
  echo "--- ${svc}"
  flyctl ssh console --app "$APP" -C "go run ./cmd/migrate --service ${svc} --direction up" \
    || flyctl machine exec --app "$APP" -- \
       go run ./cmd/migrate --service "${svc}" --direction up
done

echo "migrate complete"
