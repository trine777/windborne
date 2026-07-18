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
if [ "$STAGING_ONLY" = "1" ] || [ "$SKIP_STAGING" != "1" ]; then
  scripts/release_env_check.sh --mode=staging --env-file=.env.staging \
    || { echo "precondition: staging environment contract failed" >&2; exit 2; }
fi
if [ "$STAGING_ONLY" != "1" ]; then
  PROD_ENV_CHECK=(scripts/release_env_check.sh --mode=production --env-file=.env)
  [ "$FIRST_DEPLOY" = "1" ] && PROD_ENV_CHECK+=(--first-deploy)
  "${PROD_ENV_CHECK[@]}" \
    || { echo "precondition: production environment contract failed" >&2; exit 2; }
fi
if [ "$STAGING_ONLY" != "1" ]; then
  grep -qE '^IMAGE_TAG=' .env 2>/dev/null \
    || { echo "precondition: .env missing IMAGE_TAG line" >&2; exit 2; }
fi
# Fail before an actual production rollout when the newly enforced account
# mail contract is absent. SMTP_FROM is intentionally optional at runtime and
# falls back to SMTP_USER; a staging-only run must not depend on prod SMTP.
if [ "$STAGING_ONLY" != "1" ]; then
  (set -a; . ./.env; set +a
   [ "${ENV:-}" = "prod" ] \
     || { echo "precondition: production release requires ENV=prod" >&2; exit 2; }
   [ -z "${PAYMENT_TEST_NAILPACK_PRICE_RMB:-}" ] \
     || { echo "precondition: PAYMENT_TEST_NAILPACK_PRICE_RMB is forbidden in production" >&2; exit 2; }
   case "${FORGE_DECOMP_ENABLED:-false}" in
     1|true|TRUE|yes|YES|on|ON)
       echo "precondition: FORGE_DECOMP_ENABLED is not production-safe" >&2; exit 2 ;;
   esac
   case "${FORGE_FIRE_ATOMIC:-false}" in
     1|true|TRUE|yes|YES|on|ON)
       echo "precondition: FORGE_FIRE_ATOMIC is not production-safe" >&2; exit 2 ;;
   esac
   for key in SMTP_HOST SMTP_USER SMTP_PASS MINIO_ACCESS_KEY MINIO_SECRET_KEY MINIO_PUBLIC_ENDPOINT NAIL_PACK_SHA256; do
     [ -n "${!key:-}" ] || { echo "precondition: prod .env missing $key" >&2; exit 2; }
   done
   case "$MINIO_PUBLIC_ENDPOINT" in
     https://*) ;;
     *) echo "precondition: MINIO_PUBLIC_ENDPOINT must use https" >&2; exit 2 ;;
   esac
   [[ "$NAIL_PACK_SHA256" =~ ^[0-9A-Fa-f]{64}$ ]] \
     || { echo "precondition: NAIL_PACK_SHA256 must be exactly 64 hex characters" >&2; exit 2; }
   if [ "$FIRST_DEPLOY" = "1" ]; then
     [ -n "${NAIL_PACK_SOURCE:-}" ] && [ -f "$NAIL_PACK_SOURCE" ] \
       || { echo "precondition: --first-deploy requires an existing NAIL_PACK_SOURCE file" >&2; exit 2; }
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
  STAGING_DEEPSEEK_KEYS=$(set -a; . ./.env.staging; set +a; printf '%s' "${DEEPSEEK_KEYS:-}")
  [ -n "$STAGING_DEEPSEEK_KEYS" ] \
    || step_fail staging_gate "DEEPSEEK_KEYS missing: release goldline requires the real provider"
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

# --- paid asset preflight / first-deploy bootstrap --------------------------
# Pin the audited client image: this container receives object-store
# credentials, so a floating tag would be a release-time supply-chain hole.
MC_IMAGE="minio/mc@sha256:a7fe349ef4bd8521fb8497f55c6042871b2ae640607cf99d9bede5e9bdf11727"

verify_archive_file() {
  archive=$1
  expected_sha=$2
  listing=$3
  actual_sha=$(sha256sum "$archive" | awk '{print $1}') || return 1
  expected_sha=$(printf '%s' "$expected_sha" | tr '[:upper:]' '[:lower:]')
  [ "$actual_sha" = "$expected_sha" ] || {
    echo "paid asset preflight: SHA-256 mismatch" >&2
    return 1
  }
  tar -tzf "$archive" > "$listing" || return 1
  [ -s "$listing" ] || { echo "paid asset preflight: archive is empty" >&2; return 1; }
}

# Existing installations must prove the already-live storage edge before any
# IMAGE_TAG mutation. This covers the exact browser-facing presign path.
verify_paid_asset_public() (
  set -a
  . ./.env
  set +a
  asset_ref="nail_packs/workshop-theory-pack-v1.tar.gz"
  bucket="${MINIO_BUCKET:-windborne-artifacts}"
  tmp=$(mktemp -d) || exit 1
  trap 'rm -rf "$tmp"' EXIT
  mc_host="${MINIO_PUBLIC_ENDPOINT%%://*}://${MINIO_ACCESS_KEY}:${MINIO_SECRET_KEY}@${MINIO_PUBLIC_ENDPOINT#*://}"
  share_json=""
  for _ in $(seq 1 40); do
    share_json=$(docker run --rm \
      -e MC_HOST_wb="$mc_host" \
      "$MC_IMAGE" share download --json --expire=5m "wb/$bucket/$asset_ref" 2>/dev/null) \
      && break
    sleep 3
  done
  [ -n "$share_json" ] || exit 1
  signed_url=$(printf '%s\n' "$share_json" \
    | sed -n 's/.*"share":"\([^"]*\)".*/\1/p' \
    | sed 's/\\u0026/\&/g')
  case "$signed_url" in
    https://*) ;;
    *) echo "paid asset preflight: public signed URL missing or non-HTTPS" >&2; exit 1 ;;
  esac
  curl -fsS --max-time 120 "$signed_url" -o "$tmp/nail-pack.tar.gz" || exit 1
  verify_archive_file "$tmp/nail-pack.tar.gz" "$NAIL_PACK_SHA256" "$tmp/listing"
)

# A genuinely empty host has no Caddy/MinIO public edge to preflight. Validate
# the operator-supplied approved archive first, bootstrap only MinIO, and seed
# the object before the application/public edge can become purchasable.
bootstrap_paid_asset() (
  set -a
  . ./.env
  set +a
  source_path=$NAIL_PACK_SOURCE
  case "$source_path" in /*) ;; *) source_path="$(pwd)/$source_path" ;; esac
  tmp=$(mktemp -d) || exit 1
  trap 'rm -rf "$tmp"' EXIT
  verify_archive_file "$source_path" "$NAIL_PACK_SHA256" "$tmp/listing" || exit 1
  $COMPOSE up -d --no-deps minio || exit 1
  minio_cid=$($COMPOSE ps -q minio 2>/dev/null) || exit 1
  [ -n "$minio_cid" ] || exit 1
  healthy=0
  for _ in $(seq 1 40); do
    health=$(docker inspect --format '{{.State.Health.Status}}' "$minio_cid" 2>/dev/null || true)
    if [ "$health" = "healthy" ]; then healthy=1; break; fi
    sleep 3
  done
  [ "$healthy" = "1" ] || exit 1
  internal_host="http://${MINIO_ACCESS_KEY}:${MINIO_SECRET_KEY}@127.0.0.1:9000"
  docker run --rm --network "container:$minio_cid" \
    -e MC_HOST_wb="$internal_host" \
    "$MC_IMAGE" mb --ignore-existing "wb/${MINIO_BUCKET:-windborne-artifacts}" >/dev/null || exit 1
  docker run --rm --network "container:$minio_cid" \
    -v "$source_path:/seed/nail-pack.tar.gz:ro" \
    -e MC_HOST_wb="$internal_host" \
    "$MC_IMAGE" cp --quiet /seed/nail-pack.tar.gz \
      "wb/${MINIO_BUCKET:-windborne-artifacts}/nail_packs/workshop-theory-pack-v1.tar.gz" || exit 1
)

if [ "$FIRST_DEPLOY" = "1" ]; then
  bootstrap_paid_asset \
    && step_ok paid_asset_bootstrap "approved archive seeded before public edge startup" \
    || step_fail paid_asset_bootstrap "cannot seed approved archive; application rollout not started"
else
  verify_paid_asset_public \
    && step_ok paid_asset "public signed download, SHA-256 and tar integrity verified" \
    || step_fail paid_asset "paid nail-pack is not deliverable; production untouched"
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

# On first deployment the public edge did not exist before rollout. The exact
# approved object was seeded while only MinIO was running; now prove the same
# browser-facing signed-download path required on every later upgrade.
if [ "$FIRST_DEPLOY" = "1" ]; then
  if verify_paid_asset_public; then
    step_ok paid_asset "first-deploy public signed download verified"
  else
    # The product must never remain purchasable after a failed delivery-path
    # check. Preserve stateful volumes for diagnosis, but close the only public
    # ingress immediately; use kill as a fail-safe if graceful stop fails.
    $COMPOSE stop -t 10 front-proxy >/dev/null 2>&1 \
      || $COMPOSE kill front-proxy >/dev/null 2>&1 \
      || true
    if ! RUNNING_SERVICES=$($COMPOSE ps --status running --services 2>/dev/null); then
      step_fail paid_asset "CRITICAL: signed download failed and public edge closure cannot be confirmed"
    fi
    EDGE_RUNNING=$(printf '%s\n' "$RUNNING_SERVICES" \
      | awk '$0=="front-proxy" {print $0}')
    if [ -n "$EDGE_RUNNING" ]; then
      step_fail paid_asset "CRITICAL: signed download failed and public edge could not be closed"
    fi
    step_fail paid_asset "first-deploy storage edge failed; public edge stopped, volumes preserved"
  fi
fi

# front-proxy intentionally has no container healthcheck; still require it to
# be running so a green backend cannot mask a dead public edge.
EDGE_STATE=$($COMPOSE ps --status running --services 2>/dev/null | awk '$0=="front-proxy" {print $0}')
[ "$EDGE_STATE" = "front-proxy" ] || step_fail verify "front-proxy not running"

# Exercise the actual origin TLS/router and both user-facing branches. The API
# request reaches gateway + commerce (and its DB), which is stronger than the
# process-only Go /healthz endpoint.
PUBLIC_HOST_VALUE=$(set -a; . ./.env; set +a; printf '%s' "${PUBLIC_HOST:-}")
[ -n "$PUBLIC_HOST_VALUE" ] || step_fail verify "PUBLIC_HOST missing"
for path in / /v1/products/5d4f1a9c-2b87-4f3e-9a61-0c2d8f5e7a01 /v1/products/9e7b3c61-84d5-4a2f-b1c8-6f0a4d9e2b02; do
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
