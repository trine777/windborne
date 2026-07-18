#!/usr/bin/env bash
# Read-only release environment contract. Never sources or prints secret values.
# Usage: release_env_check.sh --mode=production|staging [--env-file=PATH] [--first-deploy]
set -uo pipefail

cd "$(dirname "$0")/.."

MODE=""
ENV_FILE=""
FIRST_DEPLOY=0

usage() {
  sed -n '2,3p' "$0"
}

for arg in "$@"; do
  case "$arg" in
    --mode=production|--mode=staging) MODE=${arg#*=} ;;
    --env-file=*) ENV_FILE=${arg#*=} ;;
    --first-deploy) FIRST_DEPLOY=1 ;;
    -h|--help) usage; exit 0 ;;
    *) echo "ENV_CHECK usage_error unsupported_argument" >&2; usage >&2; exit 2 ;;
  esac
done

[ -n "$MODE" ] || { echo "ENV_CHECK usage_error missing_mode" >&2; exit 2; }
[ -n "$ENV_FILE" ] || {
  if [ "$MODE" = production ]; then ENV_FILE=.env; else ENV_FILE=.env.staging; fi
}

failures=0
fail() {
  echo "ENV_CHECK $MODE FAIL $*" >&2
  failures=$((failures + 1))
}

if [ ! -f "$ENV_FILE" ]; then
  fail "file_missing"
  echo "OPS_RESULT FAIL env-check mode=$MODE" >&2
  exit 1
fi

# A release env is a secret-bearing host file. Follow workflow-created symlinks
# and require its target to be owner-only.
mode=""
if stat -L -c '%a' "$ENV_FILE" >/dev/null 2>&1; then
  mode=$(stat -L -c '%a' "$ENV_FILE")
elif stat -f '%Lp' "$ENV_FILE" >/dev/null 2>&1; then
  mode=$(stat -f '%Lp' "$ENV_FILE")
fi
[ "$mode" = 600 ] || fail "file_mode expected=600 actual=${mode:-unknown}"

duplicates=$(awk '
  /^[[:space:]]*#/ || /^[[:space:]]*$/ { next }
  {
    line=$0; sub(/^[[:space:]]*/, "", line)
    if (line !~ /^[A-Za-z_][A-Za-z0-9_]*[[:space:]]*=/) next
    key=line; sub(/[[:space:]]*=.*/, "", key)
    if (++seen[key] == 2) print key
  }
' "$ENV_FILE")
if [ -n "$duplicates" ]; then
  while IFS= read -r key; do fail "duplicate_key key=$key"; done <<EOF
$duplicates
EOF
fi

value_of() {
  awk -v wanted="$1" '
    /^[[:space:]]*#/ { next }
    {
      line=$0; sub(/^[[:space:]]*/, "", line)
      if (line !~ /^[A-Za-z_][A-Za-z0-9_]*[[:space:]]*=/) next
      key=line; sub(/[[:space:]]*=.*/, "", key)
      if (key != wanted) next
      sub(/^[^=]*=/, "", line); sub(/^[[:space:]]*/, "", line); sub(/[[:space:]]*$/, "", line)
      if ((line ~ /^".*"$/) || (line ~ /^\047.*\047$/)) line=substr(line, 2, length(line)-2)
      else { sub(/[[:space:]]+#.*/, "", line); sub(/[[:space:]]*$/, "", line) }
      print line; exit
    }
  ' "$ENV_FILE"
}

require_keys() {
  for key in "$@"; do
    value=$(value_of "$key")
    [ -n "$value" ] || fail "missing_or_empty key=$key"
  done
}

COMMON_KEYS="IMAGE_TAG INTERNAL_TOKEN PUBLIC_BASE_URL OBS_HASH_SALT POSTGRES_PASSWORD
ACCOUNT_DB_DSN COMMERCE_DB_DSN PAYMENT_DB_DSN ENTITLEMENT_DB_DSN FORGE_DB_DSN ADMIN_DB_DSN
ACCOUNT_JWT_PRIVATE_KEY GATEWAY_JWT_PUBLIC_KEYS MINIO_PUBLIC_ENDPOINT MINIO_ACCESS_KEY MINIO_SECRET_KEY
DEEPSEEK_KEYS ADMIN_TOKEN GRAFANA_ADMIN_PASSWORD PUBLIC_HOST STORAGE_HOST"
WECHAT_KEYS="WECHATPAY_MCHID WECHATPAY_APPID WECHATPAY_MCH_SERIAL WECHATPAY_MCH_PRIVATE_KEY
WECHATPAY_APIV3_KEY WECHATPAY_WXPUB_KEY WECHATPAY_WXPUB_KEY_ID"
# shellcheck disable=SC2086
require_keys ENV $COMMON_KEYS $WECHAT_KEYS

if [ "$MODE" = production ]; then
  require_keys SMTP_HOST SMTP_USER SMTP_PASS NAIL_PACK_SHA256 DISCORD_WEBHOOK_URL BTCPAY_ENABLED BSC_ENABLED
  [ "$(value_of ENV)" = prod ] || fail "invalid_value key=ENV expected=prod"
  [ -z "$(value_of BTCPAY_ENABLED)" ] || [ "$(value_of BTCPAY_ENABLED)" = false ] || fail "paused_rail_enabled key=BTCPAY_ENABLED"
  [ -z "$(value_of BSC_ENABLED)" ] || [ "$(value_of BSC_ENABLED)" = false ] || fail "paused_rail_enabled key=BSC_ENABLED"
fi

is_staging_edge_url() {
  case "$1" in
    https://*|http://localhost|http://localhost:*|http://127.0.0.1|http://127.0.0.1:*|http://storage.localhost|http://storage.localhost:*) return 0 ;;
    *) return 1 ;;
  esac
}

public_base=$(value_of PUBLIC_BASE_URL)
minio_public=$(value_of MINIO_PUBLIC_ENDPOINT)
if [ "$MODE" = production ]; then
  [ -z "$public_base" ] || case "$public_base" in https://*) ;; *) fail "invalid_url key=PUBLIC_BASE_URL expected=https" ;; esac
  [ -z "$minio_public" ] || case "$minio_public" in https://*) ;; *) fail "invalid_url key=MINIO_PUBLIC_ENDPOINT expected=https" ;; esac
else
  [ -z "$public_base" ] || is_staging_edge_url "$public_base" \
    || fail "invalid_url key=PUBLIC_BASE_URL expected=https_or_loopback_http"
  [ -z "$minio_public" ] || is_staging_edge_url "$minio_public" \
    || fail "invalid_url key=MINIO_PUBLIC_ENDPOINT expected=https_or_loopback_http"
fi
wechat_appid=$(value_of WECHATPAY_APPID)
[ -z "$wechat_appid" ] || [[ "$wechat_appid" =~ ^wx[0-9A-Za-z]{16}$ ]] \
  || fail "invalid_value key=WECHATPAY_APPID expected=wx_plus_16_chars"
wechat_pub_id=$(value_of WECHATPAY_WXPUB_KEY_ID)
[ -z "$wechat_pub_id" ] || [[ "$wechat_pub_id" =~ ^PUB_KEY_ID_[0-9A-Za-z]{16,}$ ]] \
  || fail "invalid_value key=WECHATPAY_WXPUB_KEY_ID expected=PUB_KEY_ID"
wechat_mchid=$(value_of WECHATPAY_MCHID)
[ -z "$wechat_mchid" ] || [[ "$wechat_mchid" =~ ^[0-9]{8,16}$ ]] \
  || fail "invalid_value key=WECHATPAY_MCHID expected=8_to_16_digits"
wechat_serial=$(value_of WECHATPAY_MCH_SERIAL)
[ -z "$wechat_serial" ] || [[ "$wechat_serial" =~ ^[0-9A-Fa-f]{16,}$ ]] \
  || fail "invalid_value key=WECHATPAY_MCH_SERIAL expected=hex_serial"
for key in WECHATPAY_MCH_PRIVATE_KEY WECHATPAY_WXPUB_KEY; do
  material=$(value_of "$key")
  case "$material" in /*|~*) fail "invalid_value key=$key expected=inline_key_material" ;; esac
  [ -z "$material" ] || [ "${#material}" -ge 64 ] \
    || fail "invalid_length key=$key expected=key_material"
done
apiv3=$(value_of WECHATPAY_APIV3_KEY)
[ -z "$apiv3" ] || [ "${#apiv3}" -eq 32 ] || fail "invalid_length key=WECHATPAY_APIV3_KEY expected=32"

deepseek_keys=$(value_of DEEPSEEK_KEYS)
if [ -n "$deepseek_keys" ]; then
  IFS=, read -r -a deepseek_pool <<< "$deepseek_keys"
  for deepseek_key in "${deepseek_pool[@]}"; do
    [ "${#deepseek_key}" -ge 20 ] && case "$deepseek_key" in sk-*) true ;; *) false ;; esac \
      || { fail "invalid_value key=DEEPSEEK_KEYS expected=sk_key_pool"; break; }
  done
fi

test_price=$(value_of PAYMENT_TEST_NAILPACK_PRICE_RMB)
[ -z "$test_price" ] || fail "forbidden_key key=PAYMENT_TEST_NAILPACK_PRICE_RMB"
for key in FORGE_DECOMP_ENABLED FORGE_FIRE_ATOMIC; do
  case "$(value_of "$key")" in
    1|true|TRUE|yes|YES|on|ON) fail "unsafe_feature_enabled key=$key" ;;
  esac
done

if [ "$MODE" = production ]; then
  nail_sha=$(value_of NAIL_PACK_SHA256)
  if [ -n "$nail_sha" ]; then
    case "$nail_sha" in
      *[!0-9A-Fa-f]*) fail "invalid_sha256 key=NAIL_PACK_SHA256" ;;
      *) [ "${#nail_sha}" -eq 64 ] || fail "invalid_sha256 key=NAIL_PACK_SHA256" ;;
    esac
  fi
fi

if [ "$FIRST_DEPLOY" = 1 ]; then
  [ "$MODE" = production ] || fail "first_deploy_requires_production"
  source_path=$(value_of NAIL_PACK_SOURCE)
  if [ -z "$source_path" ]; then
    fail "missing_or_empty key=NAIL_PACK_SOURCE"
  elif [ ! -f "$source_path" ]; then
    fail "source_missing key=NAIL_PACK_SOURCE"
  else
    actual_sha=$(sha256sum "$source_path" 2>/dev/null | awk '{print $1}')
    expected_sha=$(value_of NAIL_PACK_SHA256 | tr '[:upper:]' '[:lower:]')
    [ -n "$actual_sha" ] && [ "$actual_sha" = "$expected_sha" ] \
      || fail "source_sha_mismatch key=NAIL_PACK_SOURCE"
    listing=$(mktemp)
    if ! tar -tzf "$source_path" >"$listing" 2>/dev/null || [ ! -s "$listing" ]; then
      fail "source_archive_invalid key=NAIL_PACK_SOURCE"
    fi
    rm -f "$listing"
  fi
fi

if [ "$failures" -gt 0 ]; then
  echo "OPS_RESULT FAIL env-check mode=$MODE failures=$failures" >&2
  exit 1
fi
echo "ENV_CHECK $MODE OK contract=release-providers-required"
echo "OPS_RESULT OK env-check mode=$MODE"
