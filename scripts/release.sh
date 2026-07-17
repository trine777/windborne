#!/usr/bin/env bash
# Scripted release (ops_and_deploy §0.1 five steps; runbook docs/ops/runbooks/release.md).
# Usage: scripts/release.sh [TAG] [--skip-ci] [--skip-staging] [--staging-only] [--allow-dirty] [--first-deploy]
#   TAG defaults to `git rev-parse --short HEAD`.
#   --staging-only: the 预发布 button -- ci+build+staging goldline only, then
#     stop. Prod is never touched (no set_tag/rollout). Same gated pipeline as a
#     full release, so "what you validate in staging IS what you'll release".
# Agent contract: OPS_STEP <name> OK|FAIL|SKIP lines, final OPS_RESULT OK|FAIL.
# Exit: 0 ok / 1 step failed / 2 usage or precondition (no side effects).
set -uo pipefail
cd "$(dirname "$0")/.."

TAG=""
SKIP_STAGING=0
SKIP_CI=0
ALLOW_DIRTY=0
FIRST_DEPLOY=0
STAGING_ONLY=0
for arg in "$@"; do
  case "$arg" in
    --skip-ci)      SKIP_CI=1 ;;
    --skip-staging) SKIP_STAGING=1 ;;
    --staging-only) STAGING_ONLY=1 ;;
    --allow-dirty)  ALLOW_DIRTY=1 ;;
    --first-deploy) FIRST_DEPLOY=1 ;;
    -h|--help) sed -n '2,10p' "$0"; exit 0 ;;
    -*) echo "unknown flag: $arg" >&2; exit 2 ;;
    *) TAG="$arg" ;;
  esac
done
TAG="${TAG:-$(git rev-parse --short HEAD 2>/dev/null || true)}"
[ -n "$TAG" ] || { echo "cannot derive TAG (not a git repo?); pass it explicitly" >&2; exit 2; }
[[ "$TAG" =~ ^[A-Za-z0-9_][A-Za-z0-9_.-]{0,127}$ ]] \
  || { echo "precondition: TAG is not a valid Docker image tag" >&2; exit 2; }
if [ "$STAGING_ONLY" = "1" ] && [ "$SKIP_STAGING" = "1" ]; then
  echo "precondition: --staging-only conflicts with --skip-staging (nothing would run)" >&2; exit 2
fi

COMPOSE="docker compose --env-file .env -f deploy/docker-compose.yml -f deploy/compose.prod.yml"
STAGING_COMPOSE=(docker compose -p windborne-staging
  -f deploy/docker-compose.yml -f deploy/compose.staging.yml
  --env-file .env.staging)
STAGING_ACTIVE=0
step_ok()   { echo "OPS_STEP $1 OK ${2:-}"; }
step_fail() { echo "OPS_STEP $1 FAIL ${2:-}"; echo "OPS_RESULT FAIL"; exit 1; }
staging_cleanup() {
  [ "$STAGING_ACTIVE" = "1" ] || return 0
  if "${STAGING_COMPOSE[@]}" down; then
    STAGING_ACTIVE=0
    return 0
  fi
  # Keep the flag set so a normal-path failure is retried by the EXIT trap.
  return 1
}
# A partial `up`, red goldline, remote SSH loss, or workflow cancellation must
# not leave a second stack competing with production on the 4C8G host.
trap 'staging_cleanup >/dev/null 2>&1 || true' EXIT
trap 'exit 130' INT TERM

# --- preconditions (exit 2, no side effects) --------------------------------
if [ "$ALLOW_DIRTY" != "1" ] && [ -n "$(git status --porcelain 2>/dev/null)" ]; then
  echo "precondition: working tree dirty (use --allow-dirty to override)" >&2; exit 2
fi
grep -qE '^IMAGE_TAG=' .env 2>/dev/null \
  || { echo "precondition: .env missing IMAGE_TAG line" >&2; exit 2; }
# Fail before an actual production rollout when the newly enforced account
# mail contract is absent. SMTP_FROM is intentionally optional at runtime and
# falls back to SMTP_USER; a staging-only run must not depend on prod SMTP.
if [ "$STAGING_ONLY" != "1" ]; then
  (set -a; . ./.env; set +a
   if [ "${ENV:-dev}" = "prod" ]; then
     for key in SMTP_HOST SMTP_USER SMTP_PASS; do
       [ -n "${!key:-}" ] || { echo "precondition: prod .env missing $key" >&2; exit 2; }
     done
   fi) || exit $?
fi
# staging-only never touches prod, so the "prod stack running" gate doesn't apply.
if [ "$FIRST_DEPLOY" != "1" ] && [ "$STAGING_ONLY" != "1" ]; then
  RUNNING=$($COMPOSE ps --status running -q 2>/dev/null || true)
  [ -n "$RUNNING" ] || { echo "precondition: prod stack not running (use --first-deploy)" >&2; exit 2; }
fi

# --- 1 ci --------------------------------------------------------------------
if [ "$SKIP_CI" = "1" ]; then
  echo "OPS_STEP ci SKIP explicitly skipped (GitHub ci workflow is the release gate)"
else
  make ci && step_ok ci || step_fail ci "make ci nonzero"
fi

# --- 2 build -----------------------------------------------------------------
make release TAG="$TAG" && step_ok build "tag=$TAG" || step_fail build "make release nonzero"

# --- 3 staging gate ----------------------------------------------------------
if [ "$SKIP_STAGING" = "1" ]; then
  echo "OPS_STEP staging_gate SKIP explicitly skipped (treat run as confirm_required)"
else
  [ -f .env.staging ] || step_fail staging_gate ".env.staging missing"
  grep -qE '^IMAGE_TAG=' .env.staging \
    || step_fail staging_gate ".env.staging missing IMAGE_TAG line"
  STAGING_TAG_FILE=.env.staging
  # point staging at the candidate tag, raise it, run the goldline gate
  sed -i.bak "s/^IMAGE_TAG=.*/IMAGE_TAG=$TAG/" "$STAGING_TAG_FILE" || step_fail staging_gate "cannot set staging IMAGE_TAG"
  STAGING_ACTIVE=1
  "${STAGING_COMPOSE[@]}" up -d || step_fail staging_gate "staging up failed"
  # Compose's --env-file only supplies interpolation; it does not export the
  # goldline inputs to this shell. Keep them scoped to the gate subprocess.
  (set -a; . ./.env.staging; set +a; scripts/staging_goldline.sh) \
    && step_ok staging_gate "GL all green" \
    || step_fail staging_gate "goldline red - candidate rejected"
fi

# A green gate no longer needs the transient stack. Free its resources before
# returning or touching production; red/cancelled paths are covered by the
# EXIT trap above while production remains untouched.
if [ "$SKIP_STAGING" != "1" ]; then
  staging_cleanup \
    && step_ok staging_cleanup "transient stack stopped" \
    || step_fail staging_cleanup "cannot stop transient staging stack"
fi

# 预发布按钮在此停:候选版本已在 staging 验过金线,正式分毫未动。
if [ "$STAGING_ONLY" = "1" ]; then
  echo "OPS_STEP staging_only OK candidate $TAG validated on staging; prod untouched"
  echo "OPS_RESULT OK tag=$TAG staging-only"
  exit 0
fi

# --- 4 set_tag ---------------------------------------------------------------
OLD_TAG=$(grep -E '^IMAGE_TAG=' .env | head -1 | cut -d= -f2 | cut -d' ' -f1)
printf '%s' "$OLD_TAG" > .env.image_tag.prev || step_fail set_tag "cannot save prev tag"
sed -i.bak "s/^IMAGE_TAG=.*/IMAGE_TAG=$TAG/" .env || step_fail set_tag "sed failed"
step_ok set_tag "prev=$OLD_TAG new=$TAG"

# --- 5 rollout ---------------------------------------------------------------
$COMPOSE up -d && step_ok rollout || step_fail rollout "compose up failed (consider rollback.sh)"

# --- 6 verify ----------------------------------------------------------------
SERVICES="web gateway account commerce payment entitlement nailforge-control admin forge-worker postgres nats minio"
for svc in $SERVICES; do
  ok=0
  DEADLINE=$((SECONDS + 120))
  while [ $SECONDS -lt $DEADLINE ]; do
    HEALTH=$($COMPOSE ps --format '{{.Service}} {{.Health}}' 2>/dev/null | awk -v s="$svc" '$1==s {print $2}')
    if [ "$HEALTH" = "healthy" ]; then ok=1; break; fi
    sleep 3
  done
  [ "$ok" = "1" ] || step_fail verify "$svc not healthy within window - run scripts/rollback.sh"
done

# front-proxy intentionally has no container healthcheck; still require it to
# be running so a green backend cannot mask a dead public edge.
EDGE_STATE=$($COMPOSE ps --status running --services 2>/dev/null | awk '$0=="front-proxy" {print $0}')
[ "$EDGE_STATE" = "front-proxy" ] || step_fail verify "front-proxy not running"

# Exercise the actual origin TLS/router and both user-facing branches. The API
# request reaches gateway + commerce (and its DB), which is stronger than the
# process-only Go /healthz endpoint.
PUBLIC_HOST_VALUE=$(set -a; . ./.env; set +a; printf '%s' "${PUBLIC_HOST:-}")
[ -n "$PUBLIC_HOST_VALUE" ] || step_fail verify "PUBLIC_HOST missing"
for path in / /v1/products/5d4f1a9c-2b87-4f3e-9a61-0c2d8f5e7a01; do
  curl -fsS --max-time 15 \
    --resolve "$PUBLIC_HOST_VALUE:443:127.0.0.1" \
    "https://$PUBLIC_HOST_VALUE$path" >/dev/null \
    || step_fail verify "public edge probe failed: $path"
done

# Observability loss must page/escalate, but must not turn an otherwise healthy
# application rollout into a rollback loop.
for svc in prometheus grafana alertmanager; do
  HEALTH=$($COMPOSE ps --format '{{.Service}} {{.Health}}' 2>/dev/null | awk -v s="$svc" '$1==s {print $2}')
  [ "$HEALTH" = "healthy" ] || echo "OPS_STEP observability WARN $svc not healthy"
done
step_ok verify "core services healthy; public web/API edge green"

# --- 7 mcp_release (best-effort) --------------------------------------------
# Cross-compile + publish the windborne-mcp client binaries to MinIO so the
# gateway can serve them at /v1/mcp/releases/* (mcp_access_spec §9). This is
# self-hosted distribution, not a service-health gate: a hiccup here logs a
# warning but never fails an otherwise-healthy rollout.
if scripts/build_mcp_release.sh "$TAG" dist/mcp && scripts/publish_mcp_release.sh dist/mcp; then
  step_ok mcp_release "binaries published to mcp-releases/current"
else
  echo "OPS_STEP mcp_release WARN build/publish failed - rerun scripts/{build,publish}_mcp_release.sh"
fi

echo "OPS_RESULT OK tag=$TAG prev=$OLD_TAG"
