#!/usr/bin/env bash
# MCP integration smoke: raise deploy/compose.test.yml (provider mocks +
# mock LLM forge-worker), prepare a funded account through the public
# gateway, then drive the windborne-mcp stdio server with a real MCP
# client sequence (scripts/mcp_smoke_driver.py):
# wallet_balance -> forge_submit -> forge_status poll -> forge_result
# -> nail_upgrade -> poll -> download, plus an error-path probe.
# Evidence lands in $MCP_EVIDENCE_DIR (default /tmp/mcp_smoke_evidence).
#
# Env knobs: SMOKE_SKIP_BUILD=1 reuse existing windborne/*:dev images;
#            SMOKE_KEEP=1 keep the stack up after the run.
set -euo pipefail
cd "$(dirname "$0")/.."

GW=http://127.0.0.1:18088
VMQ=http://127.0.0.1:18089
COMPOSE="docker compose -f deploy/compose.test.yml"
CREDITS_PACK=5d4f1a9c-2b87-4f3e-9a61-0c2d8f5e7a01
EVIDENCE="${MCP_EVIDENCE_DIR:-/tmp/mcp_smoke_evidence}"
UID_EMAIL="mcp-smoke@example.com"
PASSWORD="Mcp-smoke-pass!1"

step() { printf '\n== %s\n' "$*"; }
fail() { echo "MCP SMOKE FAILED: $*" >&2; $COMPOSE logs --tail 30 account nailforge-control forge-worker >&2 || true; exit 1; }
jqr()  { python3 -c "import sys,json;d=json.load(sys.stdin);print(d$1)"; }

if [ "${SMOKE_SKIP_BUILD:-0}" != "1" ]; then
  step "build images"
  for svc in gateway account commerce payment entitlement nailforge forge-worker admin vmq-mock btcpay-mock; do
    docker build -q --build-arg SERVICE=$svc -t windborne/$svc:dev backend/ > /dev/null || fail "build $svc"
  done
fi

step "build windborne-mcp host binary"
(cd backend && go build -o /tmp/windborne-mcp ./cmd/windborne-mcp) || fail "build mcp server"

step "generate jwt keys"
eval "$(cd backend && go run ./cmd/genkeys | sed 's/^/export TEST_/')"

cleanup() { if [ "${SMOKE_KEEP:-0}" != "1" ]; then $COMPOSE down -v > /dev/null 2>&1 || true; fi }
trap cleanup EXIT

step "compose up"
$COMPOSE down -v > /dev/null 2>&1 || true
$COMPOSE up -d --quiet-pull || fail "compose up"

step "wait for gateway health"
for _ in $(seq 1 60); do
  if curl -fsS -m 2 "$GW/healthz" > /dev/null 2>&1; then break; fi
  sleep 2
done
curl -fsS "$GW/healthz" > /dev/null || fail "gateway never became healthy"
sleep 5

step "register MCP account"
REG=$(curl -fsS -X POST "$GW/v1/auth/register" -H 'Content-Type: application/json' \
  -d "{\"provider\":\"account\",\"provider_uid\":\"$UID_EMAIL\",\"credential\":{\"password\":\"$PASSWORD\"}}") \
  || fail "register"
JWT=$(echo "$REG" | jqr "['jwt']")
[ -n "$JWT" ] || fail "no jwt from register"

step "fund the wallet (credits pack via vmq mock; two forges need credits)"
curl -fsS -X POST "$GW/v1/orders" -H "Authorization: Bearer $JWT" \
  -H 'Content-Type: application/json' -H "Idempotency-Key: mcp-smoke-order-1" \
  -d "{\"product_id\":\"$CREDITS_PACK\",\"provider\":\"wechat_vmq\"}" > /dev/null || fail "create order"
PAY_ID=$(curl -fsS "$VMQ/_test/orders" | jqr "[0]['payId']")
curl -fsS -X POST "$VMQ/_test/pay" -H 'Content-Type: application/json' \
  -d "{\"pay_id\":\"$PAY_ID\"}" | grep -q '"accepted":true' || fail "mock pay"
for _ in $(seq 1 30); do
  BALANCE=$(curl -fsS "$GW/v1/wallet/balance" -H "Authorization: Bearer $JWT" || true)
  if echo "$BALANCE" | grep -q '"balance":[^0]'; then break; fi
  sleep 2
done
echo "balance=$BALANCE"
echo "$BALANCE" | grep -q '"balance":[^0]' || fail "wallet never credited"

step "drive the MCP server (stdio client sequence)"
rm -rf "$EVIDENCE" && mkdir -p "$EVIDENCE"
WINDBORNE_BASE_URL="$GW" \
WINDBORNE_PROVIDER_UID="$UID_EMAIL" \
WINDBORNE_PASSWORD="$PASSWORD" \
python3 scripts/mcp_smoke_driver.py /tmp/windborne-mcp "$EVIDENCE" || fail "mcp driver"

printf '\nMCP SMOKE PASSED (evidence: %s)\n' "$EVIDENCE"
