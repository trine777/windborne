#!/usr/bin/env bash
# Nightly per-database dumps, 30d retention (ops_and_deploy §4.1).
# Host crontab: 30 2 * * * /path/to/repo/scripts/backup_pg.sh
set -euo pipefail
cd "$(dirname "$0")/.."

COMPOSE="docker compose --env-file .env -f deploy/docker-compose.yml -f deploy/compose.prod.yml"
DBS="account_db commerce_db payment_db entitlement_db forge_db forge_worker_db admin_db"
STAMP=$(date +%Y%m%d)
mkdir -p backups

fail() {
  scripts/notify_discord.sh "backup_pg FAILED on $1" || true
  exit 1
}

for db in $DBS; do
  $COMPOSE exec -T postgres pg_dump -Fc -U windborne "$db" | gzip \
    > "backups/${db}_${STAMP}.dump.gz" || fail "$db"
done

find backups/ -name '*.dump.gz' -mtime +30 -delete
date -u +%Y-%m-%dT%H:%M:%SZ > backups/.last_ok_pg
