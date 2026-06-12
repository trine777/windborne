#!/usr/bin/env bash
# CI secret scan lane (ops_and_deploy §6.5): grep for obvious credential
# patterns in tracked source, excluding examples and specs.
set -euo pipefail
cd "$(dirname "$0")/.."

PATTERN='(sk-[A-Za-z0-9]{16,}|api_key *= *["'"'"'][^"'"'"']+|password *= *["'"'"'][^"'"'"']+|BEGIN (RSA|EC|OPENSSH|ED25519) PRIVATE KEY)'

if rg --no-heading -n -e "$PATTERN" \
    --glob '!**/*.example' --glob '!docs/**' --glob '!**/testdata/**' \
    --glob '!scripts/secret_scan.sh' \
    backend/ deploy/ scripts/ 2>/dev/null; then
  echo "secret scan: potential credentials found" >&2
  exit 1
fi
echo "secret scan: clean"
