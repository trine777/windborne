#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"; rm -f .env.staging' EXIT
checker="$PWD/scripts/release_env_check.sh"
deepseek_fixture="sk-$(printf '%020d' 0)"

write_fixture() {
  file=$1
  env_value=$2
  cat >"$file" <<EOF
ENV=$env_value
IMAGE_TAG=candidate
INTERNAL_TOKEN=internal
PUBLIC_BASE_URL=https://example.com
OBS_HASH_SALT=salt
POSTGRES_PASSWORD=password
ACCOUNT_DB_DSN=postgres://account
COMMERCE_DB_DSN=postgres://commerce
PAYMENT_DB_DSN=postgres://payment
ENTITLEMENT_DB_DSN=postgres://entitlement
FORGE_DB_DSN=postgres://forge
ADMIN_DB_DSN=postgres://admin
ACCOUNT_JWT_PRIVATE_KEY=private
GATEWAY_JWT_PUBLIC_KEYS=kid=public
SMTP_HOST=smtp.example.com
SMTP_USER=user
SMTP_PASS=pass
MINIO_PUBLIC_ENDPOINT=https://storage.example.com
MINIO_ACCESS_KEY=access
MINIO_SECRET_KEY=secret
NAIL_PACK_SHA256=aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
DEEPSEEK_KEYS=$deepseek_fixture
ADMIN_TOKEN=admin
GRAFANA_ADMIN_PASSWORD=grafana
DISCORD_WEBHOOK_URL=https://discord.example.com/hook
PUBLIC_HOST=example.com
STORAGE_HOST=storage.example.com
WECHATPAY_MCHID=1746893843
WECHATPAY_APPID=wx1234567890abcdef
WECHATPAY_MCH_SERIAL=ABCDEF0123456789ABCDEF0123456789
WECHATPAY_MCH_PRIVATE_KEY=ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/KEY
WECHATPAY_APIV3_KEY=12345678901234567890123456789012
WECHATPAY_WXPUB_KEY=ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/PUB
WECHATPAY_WXPUB_KEY_ID=PUB_KEY_ID_1234567890ABCDEF
BTCPAY_ENABLED=false
BSC_ENABLED=false
EOF
  chmod 600 "$file"
}

expect_ok() {
  name=$1; shift
  "$@" >"$tmp/out" 2>&1 || { echo "not ok - $name"; cat "$tmp/out"; exit 1; }
  echo "ok - $name"
}
expect_fail() {
  name=$1; pattern=$2; shift 2
  if "$@" >"$tmp/out" 2>&1; then echo "not ok - $name unexpectedly passed"; exit 1; fi
  grep -q "$pattern" "$tmp/out" || { echo "not ok - $name wrong failure"; cat "$tmp/out"; exit 1; }
  echo "ok - $name"
}

write_fixture "$tmp/prod" prod
expect_ok "production fixture" "$checker" --mode=production --env-file="$tmp/prod"

sed '/^WECHATPAY_WXPUB_KEY=/d' "$tmp/prod" >"$tmp/missing-wechat"; chmod 600 "$tmp/missing-wechat"
expect_fail "missing WeChat key" 'key=WECHATPAY_WXPUB_KEY' "$checker" --mode=production --env-file="$tmp/missing-wechat"

sed 's/^WECHATPAY_APIV3_KEY=.*/WECHATPAY_APIV3_KEY=do-not-print-this-secret/' "$tmp/prod" >"$tmp/redaction"; chmod 600 "$tmp/redaction"
expect_fail "provider failure is redacted" 'key=WECHATPAY_APIV3_KEY' "$checker" --mode=production --env-file="$tmp/redaction"
if grep -q 'do-not-print-this-secret' "$tmp/out"; then echo "not ok - provider value leaked"; exit 1; fi

write_fixture "$tmp/staging" dev
sed -e 's#^PUBLIC_BASE_URL=.*#PUBLIC_BASE_URL=http://localhost:8080#' \
    -e 's#^MINIO_PUBLIC_ENDPOINT=.*#MINIO_PUBLIC_ENDPOINT=http://storage.localhost:8080#' \
    "$tmp/staging" >"$tmp/staging-loopback"; chmod 600 "$tmp/staging-loopback"
expect_ok "staging loopback HTTP" "$checker" --mode=staging --env-file="$tmp/staging-loopback"

sed 's#^PUBLIC_BASE_URL=.*#PUBLIC_BASE_URL=http://staging.example.com#' "$tmp/staging" >"$tmp/staging-cleartext"; chmod 600 "$tmp/staging-cleartext"
expect_fail "staging external HTTP forbidden" 'key=PUBLIC_BASE_URL' "$checker" --mode=staging --env-file="$tmp/staging-cleartext"

sed '/^DEEPSEEK_KEYS=/d' "$tmp/staging" >"$tmp/no-llm"; chmod 600 "$tmp/no-llm"
expect_fail "staging requires real LLM" 'key=DEEPSEEK_KEYS' "$checker" --mode=staging --env-file="$tmp/no-llm"

cp "$tmp/staging" "$tmp/test-price"; echo 'PAYMENT_TEST_NAILPACK_PRICE_RMB=5' >>"$tmp/test-price"
expect_fail "test price forbidden" 'key=PAYMENT_TEST_NAILPACK_PRICE_RMB' "$checker" --mode=staging --env-file="$tmp/test-price"

expect_fail "first deploy requires source" 'key=NAIL_PACK_SOURCE' "$checker" --mode=production --env-file="$tmp/prod" --first-deploy

mkdir "$tmp/pack"; echo theory >"$tmp/pack/theory.md"; tar -czf "$tmp/theory.tar.gz" -C "$tmp/pack" .
sha=$(sha256sum "$tmp/theory.tar.gz" | awk '{print $1}')
sed "s/^NAIL_PACK_SHA256=.*/NAIL_PACK_SHA256=$sha/" "$tmp/prod" >"$tmp/first"
echo "NAIL_PACK_SOURCE=$tmp/theory.tar.gz" >>"$tmp/first"; chmod 600 "$tmp/first"
expect_ok "first deploy archive" "$checker" --mode=production --env-file="$tmp/first" --first-deploy

sed 's/^NAIL_PACK_SHA256=.*/NAIL_PACK_SHA256=bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb/' "$tmp/first" >"$tmp/mismatch"; chmod 600 "$tmp/mismatch"
expect_fail "first deploy SHA mismatch" 'source_sha_mismatch' "$checker" --mode=production --env-file="$tmp/mismatch" --first-deploy

# A greenfield host has no production .env yet. Staging-only must pass its own
# environment preconditions and reach build without consulting production.
[ ! -e .env.staging ] || { echo "not ok - test requires no existing .env.staging"; exit 1; }
cp "$tmp/staging-loopback" .env.staging
chmod 600 .env.staging
mkdir "$tmp/fakebin"
cat >"$tmp/fakebin/make" <<'EOF'
#!/usr/bin/env bash
exit 1
EOF
chmod +x "$tmp/fakebin/make"
if PATH="$tmp/fakebin:$PATH" scripts/release.sh candidate --staging-only --skip-ci --allow-dirty >"$tmp/release-out" 2>&1; then
  echo "not ok - staging-only fake build unexpectedly passed"; exit 1
fi
grep -q 'OPS_STEP build FAIL' "$tmp/release-out" \
  || { echo "not ok - staging-only did not reach build"; cat "$tmp/release-out"; exit 1; }
if grep -q '.env missing IMAGE_TAG' "$tmp/release-out"; then
  echo "not ok - staging-only consulted production env"; exit 1
fi
rm -f .env.staging
echo "ok - staging-only does not require production env"

# The staging Discord hook is optional. An empty value must render a valid
# no-op Alertmanager config instead of leaving an empty webhook_url and
# crash-looping the observability container during the release gate.
grep -Fq 'if [ -n "$$STAGING_DISCORD_WEBHOOK_URL" ]; then' deploy/compose.staging.yml \
  || { echo "not ok - staging alertmanager has no empty-hook guard"; exit 1; }
grep -Fq "receiver: noop" deploy/compose.staging.yml \
  || { echo "not ok - staging alertmanager has no empty-hook fallback"; exit 1; }
echo "ok - staging alertmanager tolerates an unset Discord hook"

# The unattended real-LLM goldline must use a complete production-like case;
# if intake still asks the owner, it must fail fast instead of consuming the
# full terminal poll window with no actor available to answer.
for marker in 'meeting PPTX' 'company leadership' 'Inputs are' 'Acceptance requires'; do
  grep -Fq "$marker" scripts/staging_goldline.sh \
    || { echo "not ok - GL-2 intent is missing $marker"; exit 1; }
done
grep -Fq 'done|failed|rejected|clarifying' scripts/staging_goldline.sh \
  || { echo "not ok - GL-2 does not stop on clarification"; exit 1; }
echo "ok - GL-2 has a complete meeting-PPT intent and clarification stop"

grep -Fq 'SKILL_ID=$(echo "$STATUS" | jqr "['"'"'skill_id'"'"']")' scripts/staging_goldline.sh \
  || { echo "not ok - GL-4 ignores the accepted forge skill_id"; exit 1; }
grep -Fq 'for _ in $(seq 1 15)' scripts/staging_goldline.sh \
  || { echo "not ok - GL-4 has no bounded skill-list fallback"; exit 1; }
echo "ok - GL-4 uses accepted forge skill_id with bounded fallback"

# Caddy splits /me/* API calls from browser page requests by Accept header.
# Every goldline /me probe must opt into JSON or the edge correctly serves the
# web route and the test observes a misleading Next.js 404.
me_calls=$(grep -c '"$BASE/me/' scripts/staging_goldline.sh)
json_accepts=$(grep -c "Accept: application/json" scripts/staging_goldline.sh)
[ "$me_calls" -gt 0 ] && [ "$me_calls" -eq "$json_accepts" ] \
  || { echo "not ok - staging /me probes do not all request JSON"; exit 1; }
echo "ok - staging /me probes select the JSON API route"

echo "OPS_RESULT OK release-env-check-tests"
