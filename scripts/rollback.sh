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
[[ "$TAG" =~ ^[0-9a-f]{7,40}$ ]] \
  || { echo "precondition: TAG must be a 7-40 character lowercase commit SHA" >&2; exit 2; }

COMPOSE="docker compose --env-file .env -f deploy/docker-compose.yml -f deploy/compose.prod.yml"
step_ok()   { echo "OPS_STEP $1 OK ${2:-}"; }
step_fail() { echo "OPS_STEP $1 FAIL ${2:-}"; echo "OPS_RESULT FAIL"; exit 1; }

# --- preconditions -----------------------------------------------------------
APP_IMAGES="web gateway account commerce payment entitlement nailforge admin forge-worker"
for image in $APP_IMAGES; do
  docker image inspect "windborne/$image:$TAG" > /dev/null 2>&1 \
    || { echo "precondition: image windborne/$image:$TAG not found locally" >&2; exit 2; }
done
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
SERVICES="web gateway account commerce payment entitlement nailforge-control admin forge-worker postgres nats minio"
for svc in $SERVICES; do
  ok=0
  DEADLINE=$((SECONDS + 120))
  while [ $SECONDS -lt $DEADLINE ]; do
    HEALTH=$($COMPOSE ps --format '{{.Service}} {{.Health}}' 2>/dev/null | awk -v s="$svc" '$1==s {print $2}')
    if [ "$HEALTH" = "healthy" ]; then ok=1; break; fi
    sleep 3
  done
  [ "$ok" = "1" ] || step_fail verify "$svc not healthy after rollback - ESCALATE"
done
EDGE_STATE=$($COMPOSE ps --status running --services 2>/dev/null | awk '$0=="front-proxy" {print $0}')
[ "$EDGE_STATE" = "front-proxy" ] || step_fail verify "front-proxy not running after rollback"
PUBLIC_HOST_VALUE=$(set -a; . ./.env; set +a; printf '%s' "${PUBLIC_HOST:-}")
[ -n "$PUBLIC_HOST_VALUE" ] || step_fail verify "PUBLIC_HOST missing"
for path in / /v1/products/5d4f1a9c-2b87-4f3e-9a61-0c2d8f5e7a01; do
  curl -fsS --max-time 15 \
    --resolve "$PUBLIC_HOST_VALUE:443:127.0.0.1" \
    "https://$PUBLIC_HOST_VALUE$path" >/dev/null \
    || step_fail verify "public edge probe failed after rollback: $path"
done
for svc in prometheus grafana alertmanager; do
  HEALTH=$($COMPOSE ps --format '{{.Service}} {{.Health}}' 2>/dev/null | awk -v s="$svc" '$1==s {print $2}')
  [ "$HEALTH" = "healthy" ] || echo "OPS_STEP observability WARN $svc not healthy after rollback"
done
step_ok verify "core services healthy; public web/API edge green"

echo "OPS_RESULT OK tag=$TAG rolled_back_from=$CUR_TAG"
