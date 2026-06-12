#!/usr/bin/env bash
# Cron-job failure notifier (ops_and_deploy §4.1). Usage: notify_telegram.sh "msg"
set -euo pipefail
cd "$(dirname "$0")/.."

[ -f .env ] && set -a && . ./.env && set +a

: "${TELEGRAM_BOT_TOKEN:?TELEGRAM_BOT_TOKEN not set}"
: "${TELEGRAM_PAGE_CHAT_ID:?TELEGRAM_PAGE_CHAT_ID not set}"

curl -fsS -m 10 "https://api.telegram.org/bot${TELEGRAM_BOT_TOKEN}/sendMessage" \
  -d chat_id="${TELEGRAM_PAGE_CHAT_ID}" \
  --data-urlencode text="[windborne] $1" > /dev/null
