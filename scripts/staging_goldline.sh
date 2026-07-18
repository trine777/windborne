#!/usr/bin/env bash
# Staging goldline gate GL-1..GL-5 (ops_and_deploy §8.2 / ✅R2-5).
# Runs against a live staging stack (compose -p windborne-staging) through the
# PUBLIC edge only — the whole point is to see what a real browser would see.
#
# Required env (.env.staging or shell):
#   STAGING_BASE_URL              e.g. http://<host>:8080  (front-proxy edge)
#   STAGING_DISCORD_WEBHOOK_URL   Discord channel webhook (results are posted)
# Optional:
#   GL_PRODUCT_ID        credits product for GL-1 (default: ¥100 pack seed id;
#                        recommend a staging-only ¥0.01 test product, §8.2)
#   GL_NAIL_PACK_ID      nail pack product id for GL-4 entitlement (default seed id)
#   GL_PAY_PROVIDER      wechat_vmq | usdt_btcpay   (default wechat_vmq)
#   GL_PAY_TIMEOUT       seconds to wait for the human payment step (default 300)
#   GL2_INTENT           complete first-free forge intent (default: meeting PPT skill)
#   GL_SKIP              comma list, e.g. GL_SKIP=GL-1,GL-4
set -uo pipefail
cd "$(dirname "$0")/.."

BASE=${STAGING_BASE_URL:?STAGING_BASE_URL required}
HOOK=${STAGING_DISCORD_WEBHOOK_URL:-}
PRODUCT=${GL_PRODUCT_ID:-5d4f1a9c-2b87-4f3e-9a61-0c2d8f5e7a01}
NAIL_PACK=${GL_NAIL_PACK_ID:-9e7b3c61-84d5-4a2f-b1c8-6f0a4d9e2b02}
PROVIDER=${GL_PAY_PROVIDER:-wechat_vmq}
PAY_TIMEOUT=${GL_PAY_TIMEOUT:-300}
GL2_INTENT=${GL2_INTENT:-Create a reusable Agent skill that turns supplied meeting facts into a 16:9 weekly project status meeting PPTX for company leadership. Inputs are the meeting title and date, attendees, agenda, completed work, metrics, risks, decisions, and next actions. Produce 8-10 concise professional Chinese slides: title, agenda, executive summary, progress, metrics, risks, decisions, actions, and optional appendix. Use a neutral professional visual style with no brand assets required. Use only supplied facts, label missing data, and include an owner and deadline for every action. Acceptance requires a readable 1920x1080 PPTX that opens successfully, contains every applicable section, and invents no facts.}
RUN_TAG="$(date +%Y%m%d-%H%M%S)"
STAGING_COMPOSE=(docker compose -p windborne-staging
  --env-file .env.staging
  -f deploy/docker-compose.yml -f deploy/compose.staging.yml)

declare -a RESULTS=()
OVERALL=PASS

jqr()  { python3 -c "import sys,json;d=json.load(sys.stdin);print(d$1)" 2>/dev/null; }
note() { printf '\n== %s\n' "$*"; }

record() { # record GL-x PASS|FAIL|SKIP detail
  RESULTS+=("$1 $2 — $3")
  [ "$2" = "FAIL" ] && OVERALL=FAIL
  printf '   -> %s %s (%s)\n' "$1" "$2" "$3"
}

skipped() { case ",${GL_SKIP:-}," in *",$1,"*) return 0;; *) return 1;; esac; }

register_staging_account() { # email password -> registration JSON on stdout
  local email=$1 password=$2 code="" payload=""
  curl -fsS -X POST "$BASE/v1/auth/email/verification/start" \
    -H 'Content-Type: application/json' \
    -d "{\"email\":\"$email\"}" > /dev/null || return 1

  # Staging uses ENV=dev with SMTP unset. Consume the LogMailer code inside
  # this process; never print or export it.
  for _ in $(seq 1 15); do
    code=$("${STAGING_COMPOSE[@]}" logs --no-color account 2>/dev/null \
      | grep -F 'dev email-verification code' | grep -F "$email" | tail -1 \
      | grep -o '"verification_code":"[0-9]*"' | tail -1 | cut -d'"' -f4 || true)
    [ -n "$code" ] && break
    sleep 1
  done
  [ -n "$code" ] || return 1

  payload=$(python3 - "$email" "$password" "$code" <<'PY'
import json, sys
print(json.dumps({
    "provider": "account",
    "provider_uid": sys.argv[1],
    "credential": {"password": sys.argv[2]},
    "email_verification_code": sys.argv[3],
}))
PY
  )
  curl -fsS -X POST "$BASE/v1/auth/register" \
    -H 'Content-Type: application/json' -d "$payload"
}

discord() { # post $1 as message; silent no-op when webhook unset
  [ -n "$HOOK" ] || return 0
  python3 - "$HOOK" "$1" <<'PY' 2>/dev/null || true
import json,sys,urllib.request
req=urllib.request.Request(sys.argv[1],
    data=json.dumps({"content":sys.argv[2][:1900]}).encode(),
    headers={"Content-Type":"application/json"})
urllib.request.urlopen(req,timeout=10)
PY
}

# ---------------------------------------------------------------------------
note "edge health"
EDGE_READY=0
for _ in $(seq 1 30); do
  if curl -fsS -m 5 "$BASE/v1/products/$PRODUCT" > /dev/null 2>&1; then
    EDGE_READY=1
    break
  fi
  sleep 2
done
[ "$EDGE_READY" = "1" ] \
  || { echo "edge unreachable / product missing after 60s: $BASE"; exit 1; }

note "register fresh staging account"
UID_MAIL="gl-${RUN_TAG}@staging.windborne.local"
REG=$(register_staging_account "$UID_MAIL" "Gl-${RUN_TAG}!x") \
  || { echo "verified register failed: $UID_MAIL"; exit 1; }
JWT=$(echo "$REG" | jqr "['jwt']")
[ -n "$JWT" ] || { echo "register failed: $REG"; exit 1; }
echo "account: $UID_MAIL"

# --- GL-1 充值金线（半自动：人工付款） -------------------------------------
note "GL-1 recharge goldline ($PROVIDER)"
if skipped GL-1; then record GL-1 SKIP "GL_SKIP"; else
  ORDER=$(curl -fsS -X POST "$BASE/v1/orders" -H "Authorization: Bearer $JWT" \
    -H 'Content-Type: application/json' -H "Idempotency-Key: gl1-$RUN_TAG" \
    -d "{\"product_id\":\"$PRODUCT\",\"provider\":\"$PROVIDER\"}")
  ORDER_NO=$(echo "$ORDER" | jqr "['order_no']")
  if [ -z "$ORDER_NO" ]; then record GL-1 FAIL "create order: $(echo "$ORDER" | head -c 120)"; else
    PAY_INFO=$(echo "$ORDER" | python3 -c "import sys,json;d=json.load(sys.stdin);p=d.get('pay_info',{});print(p.get('checkout_link') or p.get('qr') or '')")
    echo ""
    echo "  ↓↓↓ 人工付款步骤 ↓↓↓"
    echo "  order_no=$ORDER_NO"
    echo "  pay: ${PAY_INFO:-<pay_info missing>}"
    discord "[staging $RUN_TAG] GL-1 等待人工付款: order=$ORDER_NO ${PAY_INFO:+pay=$PAY_INFO}"
    echo "  (微信=扫码付 ¥真单 / BTCPay testnet=打开 checkout_link 用测试币付)"
    echo "  等待入账（最长 ${PAY_TIMEOUT}s）..."
    CREDITED=0
    for _ in $(seq 1 $((PAY_TIMEOUT / 5))); do
      BAL=$(curl -fsS "$BASE/v1/wallet/balance" -H "Authorization: Bearer $JWT" || true)
      if echo "$BAL" | grep -q '"balance":[1-9]'; then CREDITED=1; break; fi
      sleep 5
    done
    if [ "$CREDITED" = "1" ]; then record GL-1 PASS "真实支付→结算→钱包入账 ($(echo "$BAL" | head -c 60))"
    else record GL-1 FAIL "付款后 ${PAY_TIMEOUT}s 内钱包未入账"; fi
  fi
fi

# --- GL-2 首免锻造金线（真 DeepSeek 全自动） --------------------------------
note "GL-2 first-free forge goldline (real DeepSeek)"
if skipped GL-2; then record GL-2 SKIP "GL_SKIP"; else
  GL2_PAYLOAD=$(python3 - "$GL2_INTENT" <<'PY'
import json, sys
print(json.dumps({"intent_brief": sys.argv[1]}))
PY
  )
  FORGE=$(curl -fsS -X POST "$BASE/v1/forge" -H "Authorization: Bearer $JWT" \
    -H 'Content-Type: application/json' -H "Idempotency-Key: gl2-$RUN_TAG" \
    -d "$GL2_PAYLOAD")
  FORGE_ID=$(echo "$FORGE" | jqr "['forge_id']")
  if [ -z "$FORGE_ID" ]; then record GL-2 FAIL "create forge: $(echo "$FORGE" | head -c 120)"; else
    STATUS=""
    for _ in $(seq 1 150); do   # 真 LLM 分钟级：上限 ~12.5min
      STATUS=$(curl -fsS "$BASE/v1/forge/$FORGE_ID" -H "Authorization: Bearer $JWT" || true)
      # A goldline intent is fully specified and has no human in the loop.
      # Treat a clarification gate as an immediate, diagnosable red result
      # instead of sleeping until the 12.5-minute terminal timeout.
      echo "$STATUS" | grep -Eq '"status":"(done|failed|rejected|clarifying)"' && break
      sleep 5
    done
    if echo "$STATUS" | grep -q '"status":"clarifying"'; then
      record GL-2 FAIL "完整金线意图仍要求 owner clarification"
    elif ! echo "$STATUS" | grep -q '"status":"done"'; then
      record GL-2 FAIL "forge 终态非 done: $(echo "$STATUS" | head -c 160)"
    else
      for _ in $(seq 1 30); do
        STATUS=$(curl -fsS "$BASE/v1/forge/$FORGE_ID" -H "Authorization: Bearer $JWT" || true)
        echo "$STATUS" | grep -q '"acceptance_state":"accepted"' && break
        sleep 2
      done
      MISSING=""
      for flag in materials_retrieved plan_confirmed forged audited engraved documented accepted; do
        echo "$STATUS" | grep -q "\"$flag\":true" || MISSING="$MISSING $flag"
      done
      if [ -z "$MISSING" ] && echo "$STATUS" | grep -q '"acceptance_state":"accepted"'; then
        record GL-2 PASS "真 LLM 五域流水线 done + 7 flag 齐 + acceptance accepted"
      else
        record GL-2 FAIL "flags缺[$MISSING] / acceptance: $(echo "$STATUS" | grep -o '"acceptance_state":"[a-z]*"' | head -1)"
      fi
    fi
  fi
fi

# --- GL-3 付费锻造金线（依赖 GL-1 余额） ------------------------------------
note "GL-3 paid forge goldline"
if skipped GL-3; then record GL-3 SKIP "GL_SKIP"; else
  BAL0=$(curl -fsS "$BASE/v1/wallet/balance" -H "Authorization: Bearer $JWT" | jqr "['balance']")
  if [ -z "$BAL0" ] || [ "$BAL0" = "0" ]; then record GL-3 SKIP "钱包无余额（GL-1 未过或跳过）"; else
    F2=$(curl -fsS -X POST "$BASE/v1/forge" -H "Authorization: Bearer $JWT" \
      -H 'Content-Type: application/json' -H "Idempotency-Key: gl3-$RUN_TAG" \
      -d '{"intent_brief":"Forge a nail that drafts a polite follow-up email from a short meeting note."}')
    F2_ID=$(echo "$F2" | jqr "['forge_id']")
    ST=""
    for _ in $(seq 1 150); do
      ST=$(curl -fsS "$BASE/v1/forge/$F2_ID" -H "Authorization: Bearer $JWT" || true)
      echo "$ST" | grep -Eq '"status":"(done|failed|rejected)"' && break
      sleep 5
    done
    BAL1=$(curl -fsS "$BASE/v1/wallet/balance" -H "Authorization: Bearer $JWT" | jqr "['balance']")
    if echo "$ST" | grep -q '"status":"done"' && [ "$BAL1" -lt "$BAL0" ] 2>/dev/null; then
      record GL-3 PASS "扣费锻造 done，余额 $BAL0 → $BAL1"
    else
      record GL-3 FAIL "status=$(echo "$ST" | grep -o '"status":"[a-z]*"' | head -1) balance $BAL0→$BAL1"
    fi
  fi
fi

# --- GL-4 交付金线（签名 URL 公网可达 · §7.5 探针） --------------------------
note "GL-4 delivery goldline (signed URL from PUBLIC viewpoint)"
if skipped GL-4; then record GL-4 SKIP "GL_SKIP"; else
  # 权益获取走 USDT testnet 真单（推荐）或预先人工授权；此处直接探下载面：
  # 已有权益(owner 技能 or nail_pack)任一可用。优先用 GL-2 锻出的 owner 技能。
  # The accepted forge status is the authoritative synchronous landing result
  # and already carries skill_id. Prefer it over a separate list read; keep a
  # bounded list retry only for GL-2-skipped/manual-entitlement runs.
  SKILL_ID=""
  if [ -n "${STATUS:-}" ]; then
    SKILL_ID=$(echo "$STATUS" | jqr "['skill_id']")
  fi
  if [ -z "$SKILL_ID" ]; then
    for _ in $(seq 1 15); do
      SKILLS=$(curl -fsS "$BASE/me/skills" -H "Authorization: Bearer $JWT" \
        -H 'Accept: application/json' || true)
      SKILL_ID=$(echo "$SKILLS" | python3 -c "import sys,json;d=json.load(sys.stdin);i=d.get('items') or [];print(i[0]['id'] if i else '')" 2>/dev/null)
      [ -n "$SKILL_ID" ] && break
      sleep 2
    done
  fi
  if [ -z "$SKILL_ID" ]; then record GL-4 FAIL "无 owner 技能可探下载面（GL-2 未产出？）"; else
    DL=$(curl -fsS "$BASE/me/skills/$SKILL_ID/download" -H "Authorization: Bearer $JWT" \
      -H 'Accept: application/json' || true)
    SIGNED=$(echo "$DL" | jqr "['signed_url']")
    if [ -z "$SIGNED" ]; then
      # 202 = 还在 grant 收敛窗口，重试一轮
      sleep 10
      DL=$(curl -fsS "$BASE/me/skills/$SKILL_ID/download" -H "Authorization: Bearer $JWT" \
        -H 'Accept: application/json' || true)
      SIGNED=$(echo "$DL" | jqr "['signed_url']")
    fi
    if [ -z "$SIGNED" ]; then record GL-4 FAIL "拿不到 signed_url: $(echo "$DL" | head -c 120)"; else
      # 公网视角拉真 blob —— §7.5 内网 host 签名在此必然暴露
      DL_CODE=$(curl -s -o /dev/null -w '%{http_code}' -m 15 "$SIGNED")
      if [ "$DL_CODE" = "200" ]; then record GL-4 PASS "签名 URL 公网 200（blob 真实可下）"
      else record GL-4 FAIL "签名 URL 公网视角 http=$DL_CODE（§7.5 未修复或路由缺）: ${SIGNED%%\?*}"; fi
    fi
  fi
fi

# --- GL-5 隔离抽查 -----------------------------------------------------------
note "GL-5 cross-account isolation"
if skipped GL-5; then record GL-5 SKIP "GL_SKIP"; else
  REG_B=$(register_staging_account "gl-b-${RUN_TAG}@staging.windborne.local" "Gl-${RUN_TAG}!y" || true)
  JWT_B=$(echo "$REG_B" | jqr "['jwt']")
  ISO_FAIL=""
  [ -n "$JWT_B" ] || ISO_FAIL="register_b=failed"
  if [ -n "${ORDER_NO:-}" ]; then
    C=$(curl -s -o /dev/null -w '%{http_code}' "$BASE/v1/orders/$ORDER_NO" -H "Authorization: Bearer $JWT_B")
    case "$C" in 403|404) ;; *) ISO_FAIL="orders=$C";; esac
  fi
  if [ -n "${FORGE_ID:-}" ]; then
    C=$(curl -s -o /dev/null -w '%{http_code}' "$BASE/v1/forge/$FORGE_ID" -H "Authorization: Bearer $JWT_B")
    case "$C" in 403|404) ;; *) ISO_FAIL="$ISO_FAIL forge=$C";; esac
  fi
  if [ -n "${SKILL_ID:-}" ]; then
    C=$(curl -s -o /dev/null -w '%{http_code}' "$BASE/me/skills/$SKILL_ID/download" \
      -H "Authorization: Bearer $JWT_B" -H 'Accept: application/json')
    case "$C" in 403|404) ;; *) ISO_FAIL="$ISO_FAIL download=$C";; esac
  fi
  if [ -z "$ISO_FAIL" ]; then record GL-5 PASS "订单/炉次/下载三面 B 户全拒"
  else record GL-5 FAIL "隔离破口: $ISO_FAIL"; fi
fi

# ---------------------------------------------------------------------------
note "verdict: $OVERALL"
SUMMARY="[staging goldline $RUN_TAG] **$OVERALL**"$'\n'
for r in "${RESULTS[@]}"; do SUMMARY="$SUMMARY- $r"$'\n'; printf '%s\n' "$r"; done
discord "$SUMMARY"

[ "$OVERALL" = "PASS" ]
