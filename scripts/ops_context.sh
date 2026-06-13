#!/usr/bin/env bash
# Agent ops context sampler (docs/ops/agent_ops_loop.md §2 contract 1).
# One-shot JSON snapshot of: stack state, health, firing alerts, image tag,
# backup freshness, disk. Read-only; degrades gracefully when stack is down.
# Usage: scripts/ops_context.sh [--project <compose-project>]
# Exit: 0 = sample produced (content may contain degraded fields), 2 = usage.
set -uo pipefail
cd "$(dirname "$0")/.."

PROJECT=""
while [ $# -gt 0 ]; do
  case "$1" in
    --project) PROJECT="${2:?--project needs a value}"; shift 2 ;;
    -h|--help) sed -n '2,7p' "$0"; exit 0 ;;
    *) echo "usage: ops_context.sh [--project <name>]" >&2; exit 2 ;;
  esac
done

COMPOSE="docker compose --env-file .env -f deploy/docker-compose.yml -f deploy/compose.prod.yml"
[ -n "$PROJECT" ] && COMPOSE="$COMPOSE -p $PROJECT"

now_iso() { date -u +%Y-%m-%dT%H:%M:%SZ; }

# --- stack containers (name/state/health) ---------------------------------
CONTAINERS_JSON="[]"
STACK_UP=false
if PS=$($COMPOSE ps --format json 2>/dev/null) && [ -n "$PS" ]; then
  STACK_UP=true
  # `compose ps --format json` emits one JSON object per line.
  CONTAINERS_JSON=$(printf '%s\n' "$PS" | python3 -c '
import sys, json
out = []
for line in sys.stdin:
    line = line.strip()
    if not line:
        continue
    try:
        c = json.loads(line)
    except json.JSONDecodeError:
        continue
    items = c if isinstance(c, list) else [c]
    for it in items:
        out.append({
            "service": it.get("Service", ""),
            "state": it.get("State", ""),
            "health": it.get("Health", ""),
            "status": it.get("Status", ""),
        })
print(json.dumps(out))')
fi

# --- firing alerts via alertmanager API (inside internal net) --------------
ALERTS_JSON="null"
if $STACK_UP; then
  ALERTS_RAW=$($COMPOSE exec -T prometheus wget -qO- -T 5 \
    'http://alertmanager:9093/api/v2/alerts?active=true' 2>/dev/null || true)
  if [ -n "$ALERTS_RAW" ]; then
    ALERTS_JSON=$(printf '%s' "$ALERTS_RAW" | python3 -c '
import sys, json
try:
    alerts = json.load(sys.stdin)
    print(json.dumps([
        {"name": a.get("labels", {}).get("alertname", ""),
         "severity": a.get("labels", {}).get("severity", ""),
         "since": a.get("startsAt", "")}
        for a in alerts]))
except Exception:
    print("null")')
  fi
fi

# --- image tag --------------------------------------------------------------
IMAGE_TAG=$(grep -E '^IMAGE_TAG=' .env 2>/dev/null | head -1 | cut -d= -f2 | cut -d' ' -f1 || true)
PREV_TAG=$(cat .env.image_tag.prev 2>/dev/null || true)

# --- backup freshness -------------------------------------------------------
LAST_PG=$(cat backups/.last_ok_pg 2>/dev/null || true)
LAST_MINIO=$(cat backups/.last_ok_minio 2>/dev/null || true)

# --- disk --------------------------------------------------------------------
DISK_PCT=$(df -P . | awk 'NR==2 {gsub("%","",$5); print $5}')

python3 - "$STACK_UP" "$IMAGE_TAG" "$PREV_TAG" "$LAST_PG" "$LAST_MINIO" "$DISK_PCT" \
  "$CONTAINERS_JSON" "$ALERTS_JSON" "$(now_iso)" <<'PY'
import sys, json
stack_up, tag, prev, last_pg, last_minio, disk, containers, alerts, ts = sys.argv[1:10]
containers = json.loads(containers)
unhealthy = [c["service"] for c in containers
             if c["state"] != "running" or c["health"] in ("unhealthy", "starting")]
print(json.dumps({
    "sampled_at": ts,
    "stack_up": stack_up == "true",
    "image_tag": tag or None,
    "image_tag_prev": prev or None,
    "containers": containers,
    "unhealthy": unhealthy,
    "alerts_firing": json.loads(alerts),   # null = alertmanager unreachable
    "backup_last_ok": {"pg": last_pg or None, "minio": last_minio or None},
    "disk_used_pct": int(disk),
}, ensure_ascii=False, indent=2))
PY
