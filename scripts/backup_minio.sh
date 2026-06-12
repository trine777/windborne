#!/usr/bin/env bash
# Weekly minio volume tarball, 4 rolling copies (ops_and_deploy §4.1).
# Host crontab: 30 3 * * 0 /path/to/repo/scripts/backup_minio.sh
set -euo pipefail
cd "$(dirname "$0")/.."

STAMP=$(date +%Y%m%d)
mkdir -p backups

VOLUME=$(docker volume inspect -f '{{.Mountpoint}}' deploy_minio-data 2>/dev/null) || {
  scripts/notify_telegram.sh "backup_minio FAILED: volume not found" || true
  exit 1
}

# Artifacts are immutable blobs, so a hot tar of the live volume is
# acceptable (ops_and_deploy §4.1).
tar -czf "backups/minio_${STAMP}.tar.gz" -C "$VOLUME" . || {
  scripts/notify_telegram.sh "backup_minio FAILED: tar" || true
  exit 1
}

ls -1t backups/minio_*.tar.gz | tail -n +5 | xargs -r rm --
date -u +%Y-%m-%dT%H:%M:%SZ > backups/.last_ok_minio
