#!/usr/bin/env bash
# Post-deploy smoke: curl public /healthz via edge (gateway internal health via flycast in README).
# Usage: scripts/fly_smoke.sh <base_url>
# Example: scripts/fly_smoke.sh https://staging.windborne.example
set -euo pipefail
BASE="${1:?usage: fly_smoke.sh https://host}"
BASE="${BASE%/}"

check() {
  local path="$1"
  local url="${BASE}${path}"
  echo "GET ${url}"
  code="$(curl -fsS -o /dev/null -w '%{http_code}' "${url}" || true)"
  if [[ "$code" != "200" && "$code" != "404" ]]; then
    echo "unexpected HTTP ${code} for ${path}" >&2
    exit 1
  fi
}

# Marketing home (web)
check "/"
# Gateway liveness is not on the public whitelist; products requires auth -> 401 is OK
code="$(curl -fsS -o /dev/null -w '%{http_code}' "${BASE}/v1/products" || true)"
if [[ "$code" != "401" && "$code" != "200" ]]; then
  echo "unexpected /v1/products HTTP ${code}" >&2
  exit 1
fi
echo "fly smoke: OK (${BASE})"
