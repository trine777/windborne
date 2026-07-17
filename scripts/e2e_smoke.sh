#!/usr/bin/env bash
# E2E smoke subset of SCOPE §9 (ops_and_deploy §6.2): build images, raise
# deploy/compose.test.yml, drive register -> order -> mock pay -> wallet
# credit -> forge -> asset download through the public gateway surface.
set -euo pipefail
cd "$(dirname "$0")/.."

TEST_COMPOSE_PROJECT=${TEST_COMPOSE_PROJECT:-windborne-smoke-$$}
TEST_GATEWAY_PORT=${TEST_GATEWAY_PORT:-18088}
TEST_VMQ_PORT=${TEST_VMQ_PORT:-18089}
TEST_BTCPAY_PORT=${TEST_BTCPAY_PORT:-18090}
TEST_ADMIN_PORT=${TEST_ADMIN_PORT:-18091}
TEST_MINIO_PORT=${TEST_MINIO_PORT:-19000}
MINIO_PUBLIC_ENDPOINT=${MINIO_PUBLIC_ENDPOINT:-http://127.0.0.1:$TEST_MINIO_PORT}
export TEST_COMPOSE_PROJECT TEST_GATEWAY_PORT TEST_VMQ_PORT TEST_BTCPAY_PORT
export TEST_ADMIN_PORT TEST_MINIO_PORT MINIO_PUBLIC_ENDPOINT

GW=http://127.0.0.1:$TEST_GATEWAY_PORT
VMQ=http://127.0.0.1:$TEST_VMQ_PORT
ADMIN=http://127.0.0.1:$TEST_ADMIN_PORT
TEST_NETWORK=${TEST_COMPOSE_PROJECT}_default
COMPOSE="docker compose -f deploy/compose.test.yml"
CREDITS_PACK=5d4f1a9c-2b87-4f3e-9a61-0c2d8f5e7a01
# Seed IDs from backend/internal/commerce/usecase/seed.go
NAIL_PACK=9e7b3c61-84d5-4a2f-b1c8-6f0a4d9e2b02

step() { printf '\n== %s\n' "$*"; }
fail() { echo "SMOKE FAILED: $*" >&2; $COMPOSE logs --tail 30 account payment commerce nailforge-control forge-worker entitlement admin >&2 || true; exit 1; }
jqr()  { python3 -c "import sys,json;d=json.load(sys.stdin);print(d$1)"; }

if [ "${SMOKE_SKIP_BUILD:-0}" != "1" ]; then
  step "build images"
  for svc in gateway account commerce payment entitlement nailforge forge-worker admin vmq-mock btcpay-mock; do
    docker build -q --build-arg SERVICE=$svc -t windborne/$svc:dev backend/ > /dev/null \
      || docker build -q --build-arg SERVICE=$svc -t windborne/$svc:dev backend/ > /dev/null \
      || fail "build $svc"
  done
fi

step "generate jwt keys"
eval "$(cd backend && go run ./cmd/genkeys | sed 's/^/export TEST_/')"

cleanup() { if [ "${SMOKE_KEEP:-0}" != "1" ]; then $COMPOSE down -v > /dev/null 2>&1 || true; fi }
trap cleanup EXIT

step "compose up"
$COMPOSE down -v > /dev/null 2>&1 || true
$COMPOSE up -d --quiet-pull || fail "compose up"

step "wait for gateway + downstream health"
for _ in $(seq 1 60); do
  if curl -fsS -m 2 "$GW/healthz" > /dev/null 2>&1; then break; fi
  sleep 2
done
curl -fsS "$GW/healthz" > /dev/null || fail "gateway never became healthy"
sleep 5   # let stateful services finish migrate + jetstream ensure

step "9.x register + login (email verification flow)"
SMOKE_EMAIL="smoke@example.com"
# Registration now requires a verified email code (account email-verification
# closure): request a code, read it from the dev LogMailer INFO line (SMTP is
# unset in the test stack), then register with it.
curl -fsS -X POST "$GW/v1/auth/email/verification/start" -H 'Content-Type: application/json' \
  -d "{\"email\":\"$SMOKE_EMAIL\"}" > /dev/null || fail "email verification start"
VCODE=""
for _ in $(seq 1 10); do
  VCODE=$($COMPOSE logs account 2>/dev/null \
    | grep 'dev email-verification code' | grep "$SMOKE_EMAIL" | tail -1 \
    | grep -o '"verification_code":"[0-9]*"' | tail -1 | cut -d'"' -f4)
  [ -n "$VCODE" ] && break
  sleep 1
done
[ -n "$VCODE" ] || fail "no dev verification code in account logs"
echo "verification_code=$VCODE"
REG=$(curl -fsS -X POST "$GW/v1/auth/register" -H 'Content-Type: application/json' \
  -d "{\"provider\":\"account\",\"provider_uid\":\"$SMOKE_EMAIL\",\"credential\":{\"password\":\"Sm0ke-test-pass!\"},\"email_verification_code\":\"$VCODE\"}") \
  || fail "register"
ACCOUNT_ID=$(echo "$REG" | jqr "['account_id']")
JWT=$(echo "$REG" | jqr "['jwt']")
[ -n "$JWT" ] || fail "no jwt from register"
echo "account_id=$ACCOUNT_ID"

step "9.3 product read + order (credits pack, CNY)"
curl -fsS "$GW/v1/products/$CREDITS_PACK" -H "Authorization: Bearer $JWT" > /dev/null || fail "get product"
ORDER=$(curl -fsS -X POST "$GW/v1/orders" -H "Authorization: Bearer $JWT" \
  -H 'Content-Type: application/json' -H "Idempotency-Key: smoke-order-1" \
  -d "{\"product_id\":\"$CREDITS_PACK\",\"provider\":\"wechat_vmq\"}") || fail "create order"
ORDER_NO=$(echo "$ORDER" | jqr "['order_no']")
echo "order_no=$ORDER_NO"

step "9.3 mock user payment (vmq notify with real signature)"
PAY_ID=$(curl -fsS "$VMQ/_test/orders" | jqr "[0]['payId']")
[ -n "$PAY_ID" ] || fail "no provider order found"
PAID=$(curl -fsS -X POST "$VMQ/_test/pay" -H 'Content-Type: application/json' \
  -d "{\"pay_id\":\"$PAY_ID\"}") || fail "mock pay"
echo "$PAID" | grep -q '"accepted":true' || fail "webhook not accepted: $PAID"

step "9.1 wallet credited via fulfill saga"
BALANCE=""
for _ in $(seq 1 30); do
  BALANCE=$(curl -fsS "$GW/v1/wallet/balance" -H "Authorization: Bearer $JWT" || true)
  if echo "$BALANCE" | grep -q '"balance":[^0]'; then break; fi
  sleep 2
done
echo "balance=$BALANCE"
echo "$BALANCE" | grep -q '"balance":[^0]' || fail "wallet never credited"

step "9.4 forge (mock DeepSeek pipeline)"
FORGE=$(curl -fsS -X POST "$GW/v1/forge" -H "Authorization: Bearer $JWT" \
  -H 'Content-Type: application/json' -H "Idempotency-Key: smoke-forge-1" \
  -d '{"intent_brief":"Forge a nail that summarises my daily notes into actionable items."}') \
  || fail "create forge"
FORGE_ID=$(echo "$FORGE" | jqr "['forge_id']")
echo "forge_id=$FORGE_ID"
STATUS=""
for _ in $(seq 1 60); do
  STATUS=$(curl -fsS "$GW/v1/forge/$FORGE_ID" -H "Authorization: Bearer $JWT" || true)
  # progress visibility (api_spec §5): log where execution is on every poll.
  CUR_NODE=$(echo "$STATUS" | grep -o '"current_node":"[^"]*"' | head -1 | cut -d'"' -f4)
  CUR_STATUS=$(echo "$STATUS" | grep -o '"status":"[^"]*"' | head -1 | cut -d'"' -f4)
  echo "  poll: status=${CUR_STATUS:-?} current_node=${CUR_NODE:--}"
  if echo "$STATUS" | grep -Eq '"status":"(done|failed|rejected)"'; then break; fi
  sleep 2
done
echo "forge status: $(echo "$STATUS" | head -c 300)"
echo "$STATUS" | grep -q '"status":"done"' || fail "forge did not complete: $STATUS"
# progress object derived from the forge_steps trace (api_spec §5).
echo "$STATUS" | grep -q '"progress":{' || fail "progress object missing: $STATUS"
echo "$STATUS" | grep -q '"nodes_done":\[{"node":"wind"' || fail "progress.nodes_done missing/unordered: $STATUS"
echo "$STATUS" | grep -q '"reforge_round":{"round":[1-9]' || fail "progress.reforge_round missing: $STATUS"
echo "$STATUS" | grep -Eq '"tokens_spent":[1-9][0-9]*' || fail "progress.tokens_spent not accumulated: $STATUS"

step "9.4b order loop: materials/confirm nodes + flag fields + final acceptance"
# acceptance lands moments after done (worker calls it after water/void).
for _ in $(seq 1 30); do
  STATUS=$(curl -fsS "$GW/v1/forge/$FORGE_ID" -H "Authorization: Bearer $JWT" || true)
  if echo "$STATUS" | grep -q '"acceptance_state":"accepted"'; then break; fi
  sleep 2
done
echo "$STATUS" | grep -q '"node":"materials"' || fail "materials RAG node missing from trace"
echo "$STATUS" | grep -q '"node":"confirm"'   || fail "confirm supervisor node missing from trace"
for flag in materials_retrieved plan_confirmed forged audited engraved documented accepted; do
  echo "$STATUS" | grep -q "\"$flag\":true" || fail "completion flag $flag not set: $STATUS"
done
echo "$STATUS" | grep -q '"acceptance_state":"accepted"' || fail "final acceptance not accepted: $STATUS"
echo "order loop ok (flags complete, acceptance accepted)"

step "9.4c materials yard retrieval surface (seeded ore reachable)"
MAT=$(docker run --rm --network "$TEST_NETWORK" curlimages/curl -fsS \
  -H "X-Internal-Token: test-internal-token" \
  "http://nailforge-control:8085/internal/materials/search?q=acceptance+criteria&limit=3") \
  || fail "materials search endpoint"
echo "$MAT" | grep -q '"items":\[' || fail "materials search shape: $MAT"
echo "$MAT" | grep -q '"id":' || fail "seeded materials not retrievable: $MAT"
# Transformer paradigm (forge_order_loop_spec §8.4): the smoke forge intent
# must retrieve real ore (OR-token recall over the quality-source seed) and
# internal_only ore must never reach the forge retrieval surface.
MAT2=$(docker run --rm --network "$TEST_NETWORK" curlimages/curl -fsS \
  -H "X-Internal-Token: test-internal-token" \
  "http://nailforge-control:8085/internal/materials/search?q=Forge+a+nail+that+summarises+my+daily+notes+into+actionable+items&limit=5") \
  || fail "smoke-intent materials search"
echo "$MAT2" | grep -qi 'distillation' || fail "smoke intent retrieved no quality-source ore: $MAT2"
echo "$MAT2" | grep -qi 'calibration' && fail "internal_only ore leaked into forge retrieval surface: $MAT2"
echo "materials governance ok (smoke-intent ore retrievable, internal_only filtered)"

step "9.4d quality-source supply loop (forge_order_loop_spec §10)"
ICURL="docker run --rm --network $TEST_NETWORK curlimages/curl -fsS -H X-Internal-Token:test-internal-token"
NF=http://nailforge-control:8085
FW=http://forge-worker:8090
# seed one domain_reference ore so the distill retrieval has input
$ICURL -X POST "$NF/internal/ops/materials" -H 'Content-Type: application/json' \
  -d '{"source":"smoke","external_id":"smoke-ref-1","title":"smoke presentation reference","content":"reference ore: voice paradigms and slide craft notes for distillation","category":"domain_reference","ip_grade":"commercial"}' \
  > /dev/null || fail "seed domain_reference ore"
# gap report (worker-side bypass endpoint), twice -> aggregation
for i in 1 2; do
  GAPS=$($ICURL -X POST "$NF/internal/forge/$FORGE_ID/material-gaps" -H 'Content-Type: application/json' \
    -d '{"items":[{"domain":"presentation","gap":"positive voice paradigms","detail":"smoke gap"}]}') \
    || fail "gap report $i"
done
echo "$GAPS" | grep -q '"landed":1' || fail "gap report shape: $GAPS"
TICKETS=$($ICURL "$NF/internal/ops/material-requests?status=open") || fail "ticket list"
echo "$TICKETS" | grep -q '"seen_count":2' || fail "gap aggregation missing: $TICKETS"
REQ_ID=$(echo "$TICKETS" | python3 -c "import sys,json;print(json.load(sys.stdin)['items'][0]['id'])")
echo "ticket=$REQ_ID (seen_count=2)"
# admin read-only observation proxy
ADM_REQ=$(curl -fsS "$ADMIN/admin/material-requests?status=open" -H "X-Admin-Token: test-admin-token") \
  || fail "admin material-requests proxy"
echo "$ADM_REQ" | grep -q "$REQ_ID" || fail "ticket not visible via admin proxy: $ADM_REQ"
# distillation (mock LLM): domain_reference top-N + gap -> pending_review ore
DIST=$($ICURL -X POST "$FW/internal/distill" -H 'Content-Type: application/json' \
  -d "{\"request_id\":\"$REQ_ID\",\"domain\":\"presentation\",\"gap\":\"positive voice paradigms\",\"query\":\"voice paradigms\"}") \
  || fail "distill endpoint"
echo "$DIST" | grep -q '"review_status":"pending_review"' || fail "distill must land pending_review: $DIST"
MAT_ID=$(echo "$DIST" | python3 -c "import sys,json;print(json.load(sys.stdin)['material_id'])")
echo "distilled material=$MAT_ID"
# review gate: pending ore is NOT retrievable until approved
PRE=$($ICURL "$NF/internal/materials/search?q=mock+distilled+quality+source&limit=5") || fail "pre-review search"
echo "$PRE" | grep -q "$MAT_ID" && fail "pending_review ore leaked into retrieval: $PRE"
$ICURL -X POST "$NF/internal/ops/materials/$MAT_ID/review" -H 'Content-Type: application/json' \
  -d '{"action":"approve","note":"smoke approve"}' | grep -q '"review_status":"approved"' || fail "review approve"
POST_REVIEW=$($ICURL "$NF/internal/materials/search?q=mock+distilled+quality+source&limit=5") || fail "post-review search"
echo "$POST_REVIEW" | grep -q "$MAT_ID" || fail "approved distilled ore not retrievable: $POST_REVIEW"
# ticket auto-fulfilled by the distill write-back
$ICURL "$NF/internal/ops/material-requests?status=fulfilled" | grep -q "$REQ_ID" || fail "ticket not fulfilled"
echo "supply loop ok (gap -> ticket -> distill -> review -> retrievable)"

step "9.4e nail package delivery (forge_order_loop_spec §11: owner download = zip)"
SKILLS=$(curl -fsS "$GW/me/skills" -H "Authorization: Bearer $JWT") || fail "list my skills"
SKILL_ID=$(echo "$SKILLS" | python3 -c "import sys,json;print(json.load(sys.stdin)['items'][0]['id'])") \
  || fail "no skill row from the smoke forge: $SKILLS"
DL_BODY=$(curl -fsS "$GW/me/skills/$SKILL_ID/download" -H "Authorization: Bearer $JWT") || fail "owner download"
SIGNED=$(echo "$DL_BODY" | jqr "['signed_url']")
case "$SIGNED" in
  *"/skills/$FORGE_ID/nail_pack.zip"*) echo "artifact_ref -> package zip ok" ;;
  *) fail "owner download is not the package zip: $SIGNED" ;;
esac
PKG_TMP=$(mktemp -d)
docker run --rm --network "$TEST_NETWORK" --entrypoint sh minio/mc -c "
  mc alias set t http://minio:9000 testminio testminio123 >/dev/null &&
  mc cat t/windborne-artifacts/skills/$FORGE_ID/nail_pack.zip" > "$PKG_TMP/nail_pack.zip" \
  || fail "fetch package zip from object store"
python3 - "$PKG_TMP/nail_pack.zip" <<'PYEOF' || fail "package zip content invalid"
import json, sys, zipfile
zf = zipfile.ZipFile(sys.argv[1])
names = set(zf.namelist())
required = {"manifest.json", "SKILL.md", "AGENTS.md", "README.md"}
missing = required - names
assert not missing, f"missing package members: {missing}"
m = json.loads(zf.read("manifest.json"))
assert m["entry"] == "SKILL.md" and m["agent_context"] == "AGENTS.md", m
listed = {f["path"] for f in m["files"]}
assert {"SKILL.md", "AGENTS.md", "README.md"} <= listed, listed
print("package ok:", sorted(names))
PYEOF
rm -rf "$PKG_TMP"
echo "nail package delivery ok (zip carries SKILL.md + AGENTS.md + README.md + manifest)"

step "9.4f forge intake: attachment upload + clarify loop + nail provenance (forge-0008)"
# upload a text attachment as extra user ore (no draft_id -> server mints one).
ATT=$(printf '# Brand voice notes\nTone: calm, precise. Avoid hype words. Prefer short declaratives.\n' \
  | curl -fsS -X POST "$GW/v1/forge/attachments" -H "Authorization: Bearer $JWT" \
    -F 'file=@-;filename=brand_notes.md;type=text/markdown') || fail "attachment upload"
DRAFT_ID=$(echo "$ATT" | jqr "['draft_id']")
ATT_ID=$(echo "$ATT" | jqr "['attachment']['id']")
echo "draft_id=$DRAFT_ID attachment_id=$ATT_ID kind=$(echo "$ATT" | jqr "['attachment']['kind']")"
[ -n "$DRAFT_ID" ] && [ -n "$ATT_ID" ] || fail "attachment upload shape: $ATT"
# draft listing (account-scoped) must surface the just-uploaded attachment.
LST=$(curl -fsS "$GW/v1/forge/attachments?draft_id=$DRAFT_ID" -H "Authorization: Bearer $JWT") || fail "attachment list"
echo "$LST" | grep -q "$ATT_ID" || fail "uploaded attachment not in draft list: $LST"
# submit a forge that binds the draft + trips the clarify sentinel.
FORGE2=$(curl -fsS -X POST "$GW/v1/forge" -H "Authorization: Bearer $JWT" \
  -H 'Content-Type: application/json' -H "Idempotency-Key: smoke-forge-intake-1" \
  -d "{\"intent_brief\":\"MOCK_NEEDS_CLARIFY Forge a nail that applies my brand voice notes.\",\"attachment_draft_id\":\"$DRAFT_ID\"}") \
  || fail "create intake forge"
FORGE2_ID=$(echo "$FORGE2" | jqr "['forge_id']")
echo "intake forge_id=$FORGE2_ID"
# poll until the forge pauses for clarification (pre-charge waiting state).
TURN_ID=""
JOB=""
for _ in $(seq 1 40); do
  JOB=$(curl -fsS "$GW/v1/forge/$FORGE2_ID" -H "Authorization: Bearer $JWT" || true)
  ST=$(echo "$JOB" | grep -o '"status":"[^"]*"' | head -1 | cut -d'"' -f4)
  echo "  poll: status=${ST:-?}"
  if [ "$ST" = "clarifying" ]; then
    TURN_ID=$(echo "$JOB" | python3 -c "import sys,json;print(json.load(sys.stdin)['pending_clarify']['turn_id'])")
    echo "$JOB" | grep -q '"questions":\[' || fail "pending_clarify questions missing: $JOB"
    break
  fi
  echo "$JOB" | grep -Eq '"status":"(done|failed|rejected)"' && fail "forge went terminal before clarifying: $JOB"
  sleep 2
done
[ -n "$TURN_ID" ] || fail "forge never entered clarifying"
echo "clarifying turn=$TURN_ID"
# the bound attachment must be visible on the owner job view.
echo "$JOB" | grep -q '"attachments":\[' || fail "bound attachments not surfaced on job view: $JOB"
echo "$JOB" | grep -q 'brand_notes.md' || fail "attachment filename not on job view: $JOB"
# answer the clarification -> job re-enqueues from wind (clarify_round bump) -> done.
curl -fsS -X POST "$GW/v1/forge/$FORGE2_ID/clarify" -H "Authorization: Bearer $JWT" \
  -H 'Content-Type: application/json' \
  -d "{\"turn_id\":\"$TURN_ID\",\"answer\":\"Use a calm, precise tone and produce a one-page nail.\"}" \
  > /dev/null || fail "answer clarify"
for _ in $(seq 1 60); do
  JOB=$(curl -fsS "$GW/v1/forge/$FORGE2_ID" -H "Authorization: Bearer $JWT" || true)
  echo "$JOB" | grep -Eq '"status":"(done|failed|rejected)"' && break
  sleep 2
done
echo "$JOB" | grep -q '"status":"done"' || fail "intake forge did not complete after clarify: $(echo "$JOB" | head -c 300)"
echo "clarify loop ok (submit -> clarifying -> answer -> done)"
# nail manifest must carry user_attachments provenance (source = user attachment).
PKG2_TMP=$(mktemp -d)
docker run --rm --network "$TEST_NETWORK" --entrypoint sh minio/mc -c "
  mc alias set t http://minio:9000 testminio testminio123 >/dev/null &&
  mc cat t/windborne-artifacts/skills/$FORGE2_ID/nail_pack.zip" > "$PKG2_TMP/nail_pack.zip" \
  || fail "fetch intake package zip from object store"
python3 - "$PKG2_TMP/nail_pack.zip" <<'PYEOF' || fail "user_attachments provenance invalid"
import json, sys, zipfile
zf = zipfile.ZipFile(sys.argv[1])
m = json.loads(zf.read("manifest.json"))
atts = m.get("user_attachments")
assert atts, f"manifest missing user_attachments: {sorted(m)}"
a = next((x for x in atts if x.get("filename") == "brand_notes.md"), None)
assert a is not None, f"brand_notes.md not in provenance: {atts}"
assert a.get("machine_read") is True, f"text attachment must be machine_read=true: {a}"
print("user_attachments provenance ok:", atts)
PYEOF
rm -rf "$PKG2_TMP"
echo "intake provenance ok (nail manifest notes source=user attachment, machine_read=true)"

step "9.5 seed sample nail-pack blob into minio"
docker run --rm --network "$TEST_NETWORK" --entrypoint sh minio/mc -c "
  mc alias set t http://minio:9000 testminio testminio123 >/dev/null &&
  mc mb -p t/windborne-artifacts >/dev/null 2>&1 || true &&
  echo '{\"sample\":\"nail-pack\"}' | mc pipe t/windborne-artifacts/nail_packs/workshop-theory-pack-v1.tar.gz" \
  || fail "seed minio blob"

step "9.5 nail pack order + entitlement + download"
ORDER2=$(curl -fsS -X POST "$GW/v1/orders" -H "Authorization: Bearer $JWT" \
  -H 'Content-Type: application/json' -H "Idempotency-Key: smoke-order-2" \
  -d "{\"product_id\":\"$NAIL_PACK\",\"provider\":\"wechat_vmq\"}") || fail "create nail order"
PAY_ID2=$(curl -fsS "$VMQ/_test/orders" | jqr "[0]['payId']")
curl -fsS -X POST "$VMQ/_test/pay" -H 'Content-Type: application/json' \
  -d "{\"pay_id\":\"$PAY_ID2\"}" > /dev/null || fail "mock pay 2"
DL_CODE=000
for _ in $(seq 1 30); do
  DL_CODE=$(curl -s -o /dev/null -w '%{http_code}' \
    "$GW/v1/assets/$(python3 -c "import urllib.parse;print(urllib.parse.quote('nail_packs/workshop-theory-pack-v1.tar.gz',safe=''))")/download" \
    -H "Authorization: Bearer $JWT")
  [ "$DL_CODE" = "200" ] || [ "$DL_CODE" = "302" ] && break
  sleep 2
done
echo "download http=$DL_CODE"
case "$DL_CODE" in 200|302|202) ;; *) fail "asset download returned $DL_CODE";; esac

step "9.5b signed url host = MINIO_PUBLIC_ENDPOINT (OPEN_ISSUES 7.5 dual endpoint)"
DL_URL=$(curl -fsS \
  "$GW/v1/assets/$(python3 -c "import urllib.parse;print(urllib.parse.quote('nail_packs/workshop-theory-pack-v1.tar.gz',safe=''))")/download" \
  -H "Authorization: Bearer $JWT" | jqr "['signed_url']") || fail "download body"
# Must match the compose.test default (browser-reachable host mapping).
PUB_EP="$MINIO_PUBLIC_ENDPOINT"
case "$DL_URL" in
  "$PUB_EP"/windborne-artifacts/*) echo "signed url host ok: ${DL_URL%%\?*}" ;;
  *) fail "signed url not on public endpoint ($PUB_EP): $DL_URL" ;;
esac

step "metrics surface"
curl -fsS "$GW/metrics" | grep -q http_requests_total || fail "gateway metrics missing"

step "admin console: healthz + feedback chain"
ADMIN_TOKEN=test-admin-token
curl -fsS "$ADMIN/healthz" | grep -q '"healthy"' || fail "admin never became healthy"
FB=$(curl -fsS -X POST "$GW/v1/feedback" -H "Authorization: Bearer $JWT" \
  -H 'Content-Type: application/json' -H "Idempotency-Key: smoke-fb-1" \
  -d '{"category":"bug","content":"smoke feedback: download button misaligned"}') \
  || fail "submit feedback"
FB_ID=$(echo "$FB" | jqr "['feedback_id']")
[ -n "$FB_ID" ] || fail "no feedback_id"
echo "feedback_id=$FB_ID"
# /admin/** requires the dedicated token (403 without), user JWT must not pass
ADM_CODE=$(curl -s -o /dev/null -w '%{http_code}' "$ADMIN/admin/feedback" -H "Authorization: Bearer $JWT")
[ "$ADM_CODE" = "403" ] || fail "admin surface reachable without admin token ($ADM_CODE)"
LIST=$(curl -fsS "$ADMIN/admin/feedback?status=new" -H "X-Admin-Token: $ADMIN_TOKEN") || fail "admin list feedback"
echo "$LIST" | grep -q "$FB_ID" || fail "submitted feedback not visible in admin list"
TRIAGED=$(curl -fsS -X POST "$ADMIN/admin/feedback/$FB_ID/status" -H "X-Admin-Token: $ADMIN_TOKEN" \
  -H 'Content-Type: application/json' -d '{"status":"triaged","note":"smoke triage"}') \
  || fail "feedback transition"
echo "$TRIAGED" | grep -q '"status":"triaged"' || fail "feedback not triaged: $TRIAGED"
# user-side read-back (admin_console_spec U1/U2): resolve with a note,
# then the submitter reads it back as `reply` through the gateway.
RESOLVED=$(curl -fsS -X POST "$ADMIN/admin/feedback/$FB_ID/status" -H "X-Admin-Token: $ADMIN_TOKEN" \
  -H 'Content-Type: application/json' -d '{"status":"resolved","note":"smoke reply: fixed"}') \
  || fail "feedback resolve"
echo "$RESOLVED" | grep -q '"status":"resolved"' || fail "feedback not resolved: $RESOLVED"
MY_FB=$(curl -fsS "$GW/v1/feedback/$FB_ID" -H "Authorization: Bearer $JWT") || fail "user feedback detail"
echo "$MY_FB" | grep -q '"reply":"smoke reply: fixed"' || fail "reply not visible to user: $MY_FB"
if echo "$MY_FB" | grep -q '"account_id"'; then fail "user feedback view leaks account_id"; fi
curl -fsS "$GW/v1/feedback?limit=5" -H "Authorization: Bearer $JWT" | grep -q "$FB_ID" \
  || fail "user feedback list missing own row"
curl -fsS "$ADMIN/admin/llm/keys" -H "X-Admin-Token: $ADMIN_TOKEN" | grep -q '"keys"' || fail "admin llm keys"
curl -fsS "$ADMIN/admin/overview" -H "X-Admin-Token: $ADMIN_TOKEN" | grep -q '"groups"' || fail "admin overview"

step "cross-account isolation spot check"
EMAIL_B="smoke-b@example.com"
curl -fsS -X POST "$GW/v1/auth/email/verification/start" -H 'Content-Type: application/json' \
  -d "{\"email\":\"$EMAIL_B\"}" > /dev/null || fail "email verification start (B)"
VCODE_B=""
for _ in $(seq 1 10); do
  VCODE_B=$($COMPOSE logs account 2>/dev/null \
    | grep 'dev email-verification code' | grep "$EMAIL_B" | tail -1 \
    | grep -o '"verification_code":"[0-9]*"' | tail -1 | cut -d'"' -f4)
  [ -n "$VCODE_B" ] && break
  sleep 1
done
[ -n "$VCODE_B" ] || fail "no dev verification code for B in account logs"
REG_B=$(curl -fsS -X POST "$GW/v1/auth/register" -H 'Content-Type: application/json' \
  -d "{\"provider\":\"account\",\"provider_uid\":\"$EMAIL_B\",\"credential\":{\"password\":\"Sm0ke-test-pass!\"},\"email_verification_code\":\"$VCODE_B\"}") \
  || fail "register (B)"
JWT_B=$(echo "$REG_B" | jqr "['jwt']")
ISO_CODE=$(curl -s -o /dev/null -w '%{http_code}' "$GW/v1/orders/$ORDER_NO" -H "Authorization: Bearer $JWT_B")
case "$ISO_CODE" in 403|404) ;; *) fail "isolation breach: B reads A order -> $ISO_CODE";; esac
FB_ISO=$(curl -s -o /dev/null -w '%{http_code}' "$GW/v1/feedback/$FB_ID" -H "Authorization: Bearer $JWT_B")
[ "$FB_ISO" = "404" ] || fail "isolation breach: B reads A feedback -> $FB_ISO"
echo "isolation ok ($ISO_CODE, feedback $FB_ISO)"

printf '\nE2E SMOKE PASSED\n'
