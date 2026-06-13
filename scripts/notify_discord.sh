#!/usr/bin/env bash
# Cron-job failure notifier (ops_and_deploy §4.1). Usage: notify_discord.sh "msg"
# Channel = Discord webhook (2026-06-12 ruling, same DISCORD_WEBHOOK_URL as alertmanager).
# Callers pass fixed ASCII-ish messages; no JSON escaping needed beyond quotes-free text.
set -euo pipefail
cd "$(dirname "$0")/.."

[ -f .env ] && set -a && . ./.env && set +a

: "${DISCORD_WEBHOOK_URL:?DISCORD_WEBHOOK_URL not set}"

curl -fsS -m 10 -H 'Content-Type: application/json' \
  -d "{\"content\": \"[windborne] $1\"}" \
  "$DISCORD_WEBHOOK_URL" > /dev/null
