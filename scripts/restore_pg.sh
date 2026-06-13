#!/usr/bin/env bash
# Single-database restore (ops_and_deploy §4.2; runbook docs/ops/runbooks/restore_pg.md).
# Usage: scripts/restore_pg.sh <db> <dump.gz> --yes [--project <name>]
#   <db> in: account_db commerce_db payment_db entitlement_db forge_db forge_worker_db admin_db
#   --yes is mandatory (destructive double-gate); --project windborne-staging = drill form.
# Agent contract: OPS_STEP lines + final OPS_RESULT. Exit 0/1/2.
set -uo pipefail
cd "$(dirname "$0")/.."

DB="${1:-}"; DUMP="${2:-}"; shift 2 2>/dev/null || true
YES=0; PROJECT=""
while [ $# -gt 0 ]; do
  case "$1" in
    --yes) YES=1; shift ;;
    --project) PROJECT="${2:?--project needs a value}"; shift 2 ;;
    *) echo "unknown arg: $1" >&2; exit 2 ;;
  esac
done

usage() { echo "usage: restore_pg.sh <db> <dump.gz> --yes [--project <name>]" >&2; exit 2; }
[ -n "$DB" ] && [ -n "$DUMP" ] || usage
[ "$YES" = "1" ] || { echo "refusing: destructive restore requires --yes (runbook restore_pg.md)" >&2; exit 2; }

case "$DB" in
  account_db)      APPS="account" ;;
  commerce_db)     APPS="commerce" ;;
  payment_db)      APPS="payment" ;;
  entitlement_db)  APPS="entitlement" ;;
  forge_db)        APPS="nailforge-control forge-worker" ;;
  forge_worker_db) APPS="forge-worker" ;;
  admin_db)        APPS="admin" ;;
  *) echo "unknown db: $DB" >&2; exit 2 ;;
esac

[ -f "$DUMP" ] || { echo "dump not found: $DUMP" >&2; exit 2; }
gunzip -t "$DUMP" 2>/dev/null || { echo "dump fails gunzip -t (corrupt?): $DUMP" >&2; exit 2; }

COMPOSE="docker compose --env-file .env -f deploy/docker-compose.yml -f deploy/compose.prod.yml"
[ -n "$PROJECT" ] && COMPOSE="$COMPOSE -p $PROJECT"

PG_RUNNING=$($COMPOSE ps --status running -q postgres 2>/dev/null || true)
[ -n "$PG_RUNNING" ] || { echo "precondition: postgres container not running" >&2; exit 2; }

step_ok()   { echo "OPS_STEP $1 OK ${2:-}"; }
step_fail() { echo "OPS_STEP $1 FAIL ${2:-}"; echo "OPS_RESULT FAIL"; exit 1; }

# --- 1 prerestore backup (makes mis-restore reversible) ----------------------
mkdir -p backups
TS=$(date +%Y%m%d_%H%M%S)
PRE="backups/${DB}_prerestore_${TS}.dump.gz"
$COMPOSE exec -T postgres pg_dump -Fc -U windborne "$DB" | gzip > "$PRE" \
  && step_ok prerestore_backup "$PRE" \
  || step_fail prerestore_backup "cannot snapshot current state - aborting before any damage"

# --- 2 stop dependent apps ----------------------------------------------------
$COMPOSE stop $APPS && step_ok stop_apps "$APPS" || step_fail stop_apps

# --- 3 drop + create -----------------------------------------------------------
$COMPOSE exec -T postgres dropdb -U windborne --if-exists "$DB" \
  && $COMPOSE exec -T postgres createdb -U windborne -O windborne "$DB" \
  && step_ok drop_create || step_fail drop_create

# --- 4 restore ------------------------------------------------------------------
if gunzip -c "$DUMP" | $COMPOSE exec -T postgres pg_restore -U windborne -d "$DB"; then
  step_ok restore "$DUMP"
else
  step_fail restore "pg_restore nonzero - DO NOT retry blindly, escalate (runbook)"
fi

# --- 5 start apps (startup runs migrate up to align schema) --------------------
$COMPOSE start $APPS && step_ok start_apps "$APPS" || step_fail start_apps

# --- 6 verify -------------------------------------------------------------------
DEADLINE=$((SECONDS + 120))
for svc in $APPS; do
  ok=0
  while [ $SECONDS -lt $DEADLINE ]; do
    HEALTH=$($COMPOSE ps --format '{{.Service}} {{.Health}}' 2>/dev/null | awk -v s="$svc" '$1==s {print $2}')
    if [ "$HEALTH" = "healthy" ]; then ok=1; break; fi
    sleep 3
  done
  [ "$ok" = "1" ] || step_fail verify "$svc not healthy after restore"
done
step_ok verify "apps healthy"

echo "OPS_RESULT OK db=$DB dump=$DUMP prerestore=$PRE"
echo "NOTE: per-db follow-ups required (runbook Verify): account_db ledger invariant;" \
     "payment_db manual reconciliation; forge_db materials search spot-check."
