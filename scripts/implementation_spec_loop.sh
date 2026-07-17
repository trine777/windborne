#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
manifest="$repo_root/docs/spec/source_manifest.sha256"
mode="${1:-check}"

collect_sources() {
  {
    printf '%s\n' \
      deploy/Caddyfile \
      deploy/docker-compose.yml \
      deploy/compose.test.yml \
      deploy/compose.prod.yml \
      deploy/postgres/init.sh \
      backend/internal/shared/config/config.go \
      backend/internal/shared/events/events.go \
      backend/internal/shared/bus/topology.go \
      backend/internal/shared/bus/consumer.go \
      backend/internal/shared/bus/relay.go \
      backend/internal/shared/service/runtime.go \
      backend/internal/gateway/gateway.go \
      backend/internal/gateway/bff.go \
      backend/internal/account/app/http.go \
      backend/internal/account/build.go \
      backend/internal/commerce/http/handler.go \
      backend/cmd/commerce/main.go \
      backend/internal/payment/http/handler.go \
      backend/cmd/payment/main.go \
      backend/internal/entitlement/http.go \
      backend/cmd/entitlement/main.go \
      backend/internal/nailforge/http.go \
      backend/internal/nailforge/app.go \
      backend/internal/nailforge/background.go \
      backend/internal/nailforge/intake_service.go \
      backend/internal/nailforge/decomposition.go \
      backend/internal/admin/admin.go \
      backend/cmd/admin/main.go \
      backend/cmd/forge-worker/main.go \
      backend/internal/forgeworker/worker.go \
      backend/internal/forgeworker/pipeline.go \
      backend/internal/forgeworker/control_client.go \
      web/package.json \
      web/next.config.ts \
      web/lib/i18n/config.ts
    rg --files backend/migrations -g '*.up.sql'
    rg --files web/app -g 'page.tsx' -g 'layout.tsx' -g 'route.ts'
  } | LC_ALL=C sort -u
}

snapshot() {
  collect_sources | while IFS= read -r path; do
    if [[ ! -f "$repo_root/$path" ]]; then
      printf 'MISSING  %s\n' "$path"
      continue
    fi
    hash="$(shasum -a 256 "$repo_root/$path" | awk '{print $1}')"
    printf '%s  %s\n' "$hash" "$path"
  done
}

tmp="$(mktemp)"
trap 'rm -f "$tmp"' EXIT
snapshot >"$tmp"

case "$mode" in
  refresh)
    mv "$tmp" "$manifest"
    trap - EXIT
    printf 'implementation spec source manifest refreshed\n'
    ;;
  check)
    if [[ ! -f "$manifest" ]]; then
      printf 'missing %s; run %s refresh\n' "$manifest" "$0" >&2
      exit 1
    fi
    if ! diff -u "$manifest" "$tmp"; then
      printf '\nimplementation spec is stale; review docs/spec, audit drift, then run:\n' >&2
      printf '  %s refresh\n' "$0" >&2
      exit 1
    fi
    printf 'implementation spec source manifest is current\n'
    ;;
  *)
    printf 'usage: %s [check|refresh]\n' "$0" >&2
    exit 2
    ;;
esac
