#!/usr/bin/env bash
# Scripted rollback (ops_and_deploy §0.1 step 5; runbook docs/ops/runbooks/rollback.md).
# Usage: scripts/rollback.sh [TAG]
#   No TAG = read .env.image_tag.prev (written by release.sh).
# Agent contract: OPS_STEP lines + final OPS_RESULT. Exit 0/1/2 as release.sh.
# NOTE: migrate down is NOT automated here (confirm_required, see runbook).
set -uo pipefail
cd "$(dirname "$0")/.."

TAG="${1:-}"
if [ -z "$TAG" ]; then
  TAG=$(cat .env.image_tag.prev 2>/dev/null || true)
  [ -n "$TAG" ] || { echo "no TAG given and .env.image_tag.prev missing" >&2; exit 2; }
fi

COMPOSE="docker compose --env-file .env -f deploy/docker-compose.yml -f deploy/compose.prod.yml"
step_ok()   { echo "OPS_STEP $1 OK ${2:-}"; }
step_fail() { echo "OPS_STEP $1 FAIL ${2:-}"; echo "OPS_RESULT FAIL"; exit 1; }

# --- preconditions -----------------------------------------------------------
docker image inspect "windborne/gateway:$TAG" > /dev/null 2>&1 \
  || { echo "precondition: image windborne/gateway:$TAG not found locally" >&2; exit 2; }
grep -qE '^IMAGE_TAG=' .env 2>/dev/null \
  || { echo "precondition: .env missing IMAGE_TAG line" >&2; exit 2; }

# --- set_tag (save current as prev: rollback of the rollback) ----------------
CUR_TAG=$(grep -E '^IMAGE_TAG=' .env | head -1 | cut -d= -f2 | cut -d' ' -f1)
printf '%s' "$CUR_TAG" > .env.image_tag.prev || step_fail set_tag "cannot save current tag"
sed -i.bak "s/^IMAGE_TAG=.*/IMAGE_TAG=$TAG/" .env || step_fail set_tag "sed failed"
step_ok set_tag "from=$CUR_TAG to=$TAG"

# --- rollout ------------------------------------------------------------------
$COMPOSE up -d && step_ok rollout || step_fail rollout "compose up failed"

# --- verify -------------------------------------------------------------------
SERVICES="gateway account commerce payment entitlement nailforge-control admin forge-worker"
DEADLINE=$((SECONDS + 120))
for svc in $SERVICES; do
  ok=0
  while [ $SECONDS -lt $DEADLINE ]; do
    HEALTH=$($COMPOSE ps --format '{{.Service}} {{.Health}}' 2>/dev/null | awk -v s="$svc" '$1==s {print $2}')
    if [ "$HEALTH" = "healthy" ]; then ok=1; break; fi
    sleep 3
  done
  [ "$ok" = "1" ] || step_fail verify "$svc not healthy after rollback - ESCALATE"
done
step_ok verify "all services healthy"

echo "OPS_RESULT OK tag=$TAG rolled_back_from=$CUR_TAG"
