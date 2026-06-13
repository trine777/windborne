#!/usr/bin/env bash
# Deploy Windborne Go microservices to Fly.io (one app per service).
# Usage: scripts/fly_deploy.sh <staging|production> [service...]
# Requires: flyctl, FLY_API_TOKEN (or fly auth login), apps pre-created per deploy/fly/README.md
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
ENV="${1:?usage: fly_deploy.sh staging|production [service...]}"
shift

case "$ENV" in
  staging)    PREFIX="${FLY_APP_PREFIX:-windborne-staging}" ;;
  production) PREFIX="${FLY_APP_PREFIX:-windborne-prod}" ;;
  *) echo "unknown env: $ENV" >&2; exit 2 ;;
esac

DEFAULT_SERVICES=(gateway account commerce payment entitlement nailforge forge-worker admin web edge)
SERVICES=("${@:-${DEFAULT_SERVICES[@]}}")

declare -A SERVICE_ARG=(
  [gateway]=gateway
  [account]=account
  [commerce]=commerce
  [payment]=payment
  [entitlement]=entitlement
  [nailforge]=nailforge
  [forge-worker]=forge-worker
  [admin]=admin
)

flyctl version >/dev/null

for svc in "${SERVICES[@]}"; do
  app="${PREFIX}-${svc}"
  echo "==> deploy ${app} (${svc})"
  case "$svc" in
    web)
      flyctl deploy \
        --app "$app" \
        --config "${ROOT}/deploy/fly/services/web/fly.toml" \
        --dockerfile "${ROOT}/web/Dockerfile" \
        --build-arg "IMAGE_TAG=${IMAGE_TAG:-$(git -C "$ROOT" rev-parse --short HEAD 2>/dev/null || echo dev)}" \
        --remote-only \
        --strategy rolling
      ;;
    edge)
      flyctl deploy \
        --app "$app" \
        --config "${ROOT}/deploy/fly/services/edge/fly.toml" \
        --dockerfile "${ROOT}/deploy/fly/edge/Dockerfile" \
        --build-context "${ROOT}/deploy/fly/edge" \
        --remote-only \
        --strategy rolling
      ;;
    gateway|account|commerce|payment|entitlement|nailforge|forge-worker|admin)
      arg="${SERVICE_ARG[$svc]}"
      flyctl deploy \
        --app "$app" \
        --config "${ROOT}/deploy/fly/services/${svc}/fly.toml" \
        --dockerfile "${ROOT}/backend/Dockerfile" \
        --build-arg "SERVICE=${arg}" \
        --remote-only \
        --strategy rolling
      ;;
    nats|minio|embedding)
      flyctl deploy \
        --app "$app" \
        --config "${ROOT}/deploy/fly/infra/${svc}/fly.toml" \
        --remote-only \
        --strategy rolling
      ;;
    *)
      echo "unknown service: $svc" >&2
      exit 2
      ;;
  esac
done

echo "fly deploy complete for env=${ENV}"
