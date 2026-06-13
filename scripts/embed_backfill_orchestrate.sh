#!/usr/bin/env bash
# Dev-machine orchestrator for the materials embedding backfill
# (capacity_assessment discipline: bulk embedding never runs on the prod
# host CPU -- vectors are computed here and written into prod PG).
#
# One process tree owns all three legs, so a crash/exit tears everything
# down together and a rerun resumes losslessly (embedding IS NULL):
#   1. local bge-m3 server (scripts/embed_backfill_server.py, MPS)
#   2. auto-reconnecting reverse SSH tunnel  prod:8089 -> local:8089
#   3. embed-backfill binary ON the prod host (DB-local writes; secrets
#      never leave the machine), talking to the tunnel endpoint
#
# Usage: embed_backfill_orchestrate.sh <prod-ssh-host> [extra embed-backfill flags...]
#   e.g. embed_backfill_orchestrate.sh ops@1.2.3.4 --calibrate 100
#        embed_backfill_orchestrate.sh ops@1.2.3.4 --concurrency 8
# Worst case of a dev-machine sleep/crash mid-run: the remote binary
# loses its embed endpoint, marks in-flight parents as SKIP/aborts;
# nothing is half-written (per-parent tx) -- just rerun this script.
set -uo pipefail
HOST=${1:?usage: embed_backfill_orchestrate.sh <prod-ssh-host> [flags...]}
shift

cleanup() { kill "${SERVER_PID:-}" "${TUNNEL_PID:-}" "${WATCHDOG_PID:-}" 2>/dev/null; }
trap cleanup EXIT INT TERM

SERVER_SCRIPT="$(dirname "$0")/embed_backfill_server.py"
start_server() {
  python3 "$SERVER_SCRIPT" ${EMBED_SERVER_FLAGS:-} >> /tmp/embed_server.log 2>&1 &
  SERVER_PID=$!
  for _ in $(seq 1 60); do
    curl -s -m 2 -X POST http://127.0.0.1:8089/embed -d '{"inputs":["ping"]}' >/dev/null 2>&1 && return 0
    sleep 5
  done
  return 1
}

# -- leg 1: local embedding server (skip if one is already serving) -----
if ! curl -s -m 2 -X POST http://127.0.0.1:8089/embed -d '{"inputs":["ping"]}' >/dev/null 2>&1; then
  start_server
fi
curl -s -m 5 -X POST http://127.0.0.1:8089/embed -d '{"inputs":["ping"]}' >/dev/null \
  || { echo "FATAL: local embed server not ready"; exit 1; }
echo "[orchestrate] local embed server ready"

# -- leg 1b: server watchdog. MPS inference can wedge under sustained
#    load (observed 2026-06-12: process alive, encode stuck holding the
#    lock, every request times out). Probe with a generous timeout; on
#    two consecutive failures kill -9 and respawn. Rows skipped during
#    the outage stay NULL and are swept up by the final rerun.
( FAILS=0
  while true; do
    sleep 60
    if curl -s -m 45 -X POST http://127.0.0.1:8089/embed -d '{"inputs":["watchdog"]}' >/dev/null 2>&1; then
      FAILS=0
    else
      FAILS=$((FAILS + 1))
      if [ "$FAILS" -ge 2 ]; then
        echo "[watchdog] embed server unresponsive; restarting"
        pkill -9 -f "embed_backfill_server\.py" 2>/dev/null
        sleep 2
        start_server && echo "[watchdog] embed server back" || echo "[watchdog] restart FAILED"
        FAILS=0
      fi
    fi
  done ) >> /tmp/embed_server.log 2>&1 &
WATCHDOG_PID=$!

# -- leg 2: reverse tunnel with auto-reconnect. Own log file, NOT the
#    script's stdout: an inherited stdout pipe would keep callers'
#    `... | tail` waiting for EOF after the script itself exits.
( while true; do
    ssh -N -R 8089:127.0.0.1:8089 \
        -o ServerAliveInterval=15 -o ServerAliveCountMax=3 \
        -o ExitOnForwardFailure=yes -o BatchMode=yes "$HOST"
    echo "[orchestrate] tunnel dropped; reconnecting in 3s"
    sleep 3
  done ) >> /tmp/embed_tunnel.log 2>&1 &
TUNNEL_PID=$!
sleep 5
ssh "$HOST" 'curl -s -m 10 -X POST http://127.0.0.1:8089/embed -d "{\"inputs\":[\"ping\"]}" >/dev/null' \
  || { echo "FATAL: tunnel probe failed"; exit 1; }
echo "[orchestrate] reverse tunnel up"

# -- leg 3: remote backfill (DSN derived on the prod host; the binary
#    runs against the postgres container IP -- secrets stay remote).
#    Outer retry loop = resilience to tunnel blips: the run is resumable,
#    so a retry just continues from the first still-NULL parent.
ATTEMPTS=0
while :; do
  ATTEMPTS=$((ATTEMPTS + 1))
  ssh "$HOST" "set -uo pipefail
    cd ~/windborne
    PGIP=\$(docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}} {{end}}' deploy-postgres-1 | awk '{print \$1}')
    DSN=\$(grep '^FORGE_DB_DSN=' .env | cut -d= -f2- | sed \"s/@postgres:/@\$PGIP:/\")
    exec backend/embed-backfill-linux --dsn \"\$DSN\" --embed-url http://127.0.0.1:8089 $*"
  RC=$?
  [ $RC -eq 0 ] && break
  if [ $ATTEMPTS -ge 5 ]; then
    echo "[orchestrate] backfill failed $ATTEMPTS times, giving up (rc=$RC)"; exit $RC
  fi
  echo "[orchestrate] backfill exited rc=$RC; resuming in 10s (attempt $ATTEMPTS/5)"
  sleep 10
done
echo "[orchestrate] backfill complete"
