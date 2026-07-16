#!/usr/bin/env bash
# Non-destructive goldline for the long-lived local-test stack. It creates
# uniquely named test data and intentionally leaves the stack and volumes up.
set -euo pipefail
cd "$(dirname "$0")/.."

set -a
. ./.env.localtest
set +a

GW="http://127.0.0.1:${LOCALTEST_GATEWAY_PORT:-18088}"
VMQ="http://127.0.0.1:${LOCALTEST_VMQ_PORT:-18089}"
COMPOSE=(docker compose -p windborne-localtest --env-file .env.localtest -f deploy/compose.localtest.yml)
CREDITS_PACK=5d4f1a9c-2b87-4f3e-9a61-0c2d8f5e7a01
RUN_ID="$(date +%Y%m%d%H%M%S)-$$"

step() { printf '\n== %s\n' "$*"; }
fail() {
  echo "LOCALTEST SMOKE FAILED: $*" >&2
  "${COMPOSE[@]}" logs --tail 50 account commerce payment nailforge-control forge-worker entitlement >&2 || true
  exit 1
}
jqr() { python3 -c "import sys,json; data=json.load(sys.stdin); print(data$1)"; }

step "wait for gateway"
for _ in $(seq 1 60); do
  curl -fsS -m 2 "$GW/healthz" >/dev/null 2>&1 && break
  sleep 2
done
curl -fsS "$GW/healthz" >/dev/null || fail "gateway never became healthy"

step "register a unique local account"
email="localtest-${RUN_ID}@example.com"
curl -fsS -X POST "$GW/v1/auth/email/verification/start" \
  -H 'Content-Type: application/json' -d "{\"email\":\"$email\"}" >/dev/null \
  || fail "email verification start"

verification_code=""
for _ in $(seq 1 15); do
  verification_code=$("${COMPOSE[@]}" logs account 2>/dev/null \
    | grep 'dev email-verification code' | grep "$email" | tail -1 \
    | grep -o '"verification_code":"[0-9]*"' | cut -d'"' -f4 || true)
  [ -n "$verification_code" ] && break
  sleep 1
done
[ -n "$verification_code" ] || fail "verification code not found in account logs"

registration=$(curl -fsS -X POST "$GW/v1/auth/register" \
  -H 'Content-Type: application/json' \
  -d "{\"provider\":\"account\",\"provider_uid\":\"$email\",\"credential\":{\"password\":\"Local-test-pass-2026!\"},\"email_verification_code\":\"$verification_code\"}") \
  || fail "register"
jwt=$(printf '%s' "$registration" | jqr "['jwt']")
account_id=$(printf '%s' "$registration" | jqr "['account_id']")
[ -n "$jwt" ] || fail "registration returned no jwt"
echo "account_id=$account_id"

step "create and settle a mock CNY order"
order=$(curl -fsS -X POST "$GW/v1/orders" \
  -H "Authorization: Bearer $jwt" \
  -H 'Content-Type: application/json' \
  -H "Idempotency-Key: localtest-order-${RUN_ID}" \
  -d "{\"product_id\":\"$CREDITS_PACK\",\"provider\":\"wechat_vmq\"}") \
  || fail "create order"
order_no=$(printf '%s' "$order" | jqr "['order_no']")
pay_id=$(curl -fsS "$VMQ/_test/orders" | jqr "[0]['payId']")
[ -n "$pay_id" ] || fail "mock provider has no order"
curl -fsS -X POST "$VMQ/_test/pay" -H 'Content-Type: application/json' \
  -d "{\"pay_id\":\"$pay_id\"}" | grep -q '"accepted":true' \
  || fail "mock provider payment was not accepted"
echo "order_no=$order_no"

step "wait for wallet fulfillment"
balance=""
for _ in $(seq 1 40); do
  balance=$(curl -fsS "$GW/v1/wallet/balance" -H "Authorization: Bearer $jwt" || true)
  printf '%s' "$balance" | grep -Eq '"balance":[1-9][0-9]*' && break
  sleep 2
done
printf '%s' "$balance" | grep -Eq '"balance":[1-9][0-9]*' \
  || fail "wallet was not credited"
echo "wallet=$balance"

step "run the deterministic forge pipeline"
forge=$(curl -fsS -X POST "$GW/v1/forge" \
  -H "Authorization: Bearer $jwt" \
  -H 'Content-Type: application/json' \
  -H "Idempotency-Key: localtest-forge-${RUN_ID}" \
  -d '{"intent_brief":"Forge a maintainable checklist for reviewing a small code change."}') \
  || fail "create forge"
forge_id=$(printf '%s' "$forge" | jqr "['forge_id']")
status=""
for _ in $(seq 1 90); do
  status=$(curl -fsS "$GW/v1/forge/$forge_id" -H "Authorization: Bearer $jwt" || true)
  current=$(printf '%s' "$status" | grep -o '"status":"[^"]*"' | head -1 | cut -d'"' -f4 || true)
  echo "  forge=$forge_id status=${current:-unknown}"
  printf '%s' "$status" | grep -Eq '"status":"(done|failed|rejected)"' && break
  sleep 2
done
printf '%s' "$status" | grep -q '"status":"done"' \
  || fail "forge did not complete: $(printf '%s' "$status" | head -c 400)"

skills=$(curl -fsS "$GW/me/skills" -H "Authorization: Bearer $jwt") \
  || fail "list skills"
skill_id=$(printf '%s' "$skills" | python3 -c \
  "import sys,json; items=json.load(sys.stdin).get('items', []); print(items[0]['id'] if items else '')")
[ -n "$skill_id" ] || fail "completed forge is missing from skill library"
download=$(curl -fsS "$GW/me/skills/$skill_id/download" -H "Authorization: Bearer $jwt") \
  || fail "get owner skill download"
signed_url=$(printf '%s' "$download" | jqr "['signed_url']")
case "$signed_url" in
  *"/skills/$forge_id/nail_pack.zip"*) ;;
  *) fail "skill artifact does not match forge $forge_id: $signed_url" ;;
esac

echo
echo "LOCALTEST SMOKE PASSED"
echo "account_id=$account_id order_no=$order_no forge_id=$forge_id skill_id=$skill_id"
