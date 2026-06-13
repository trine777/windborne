#!/usr/bin/env bash
# Cloud-GPU embedding backfill orchestrator (migration path A1).
#
# Unlike embed_backfill_orchestrate.sh (dev-machine BGE-M3 + reverse SSH
# tunnel), this drives the SAME embed-backfill binary against a remote
# cloud TEI endpoint (e.g. an Aliyun GPU ECS running ghcr.io/huggingface/
# text-embeddings-inference with BAAI/bge-m3). The heavy embedding compute
# runs on the cloud GPU, NOT on the prod host CPU (capacity_assessment
# discipline holds: the prod host only runs the lightweight binary =
# DB-local writes + outbound HTTP to the cloud endpoint).
#
#   Aliyun GPU ECS (TEI /embed)  <--HTTPS--  prod host  -->  prod PG (local)
#
# PRECONDITION (hard gate): scripts/embed_consistency_check.py must PASS
# against <cloud-embed-url> BEFORE running this -- mixing vectors from a
# different space silently poisons HNSW cosine retrieval. This script
# refuses to run unless --i-ran-consistency-check is passed.
#
# Robustness (inherits the 2026-06-12 discipline): per-parent atomic tx,
# idempotent/resumable (embedding IS NULL only), embedclient 3x backoff,
# outer retry loop on transient failure, final sweep + verify.
#
# Usage:
#   # 1) calibrate (throughput + ETA, no full run):
#   scripts/embed_backfill_cloud.sh ops@<prod> https://<gpu-host>:8080 \
#       --i-ran-consistency-check --calibrate 200 --concurrency 16
#   # 2) full run (long; nohup/tmux it):
#   scripts/embed_backfill_cloud.sh ops@<prod> https://<gpu-host>:8080 \
#       --i-ran-consistency-check --concurrency 16
#
# NOTE on auth: the embed-backfill binary / embedclient send NO Authorization
# header (TEI native). Use a GPU ECS whose security group only allows the
# prod host IP (no token needed). A token-gated endpoint (PAI-EAS) would
# require adding an EMBEDDING_AUTH header to embedclient first -- see
# docs/ops/runbooks/embed_backfill.md "Cloud GPU form".
set -uo pipefail

HOST=${1:?usage: embed_backfill_cloud.sh <prod-ssh-host> <cloud-embed-url> [flags...]}
EMBED_URL=${2:?usage: embed_backfill_cloud.sh <prod-ssh-host> <cloud-embed-url> [flags...]}
shift 2

# Hard gate: force the operator to acknowledge the consistency check.
GATE_OK=0
PASS_FLAGS=()
for a in "$@"; do
  if [ "$a" = "--i-ran-consistency-check" ]; then GATE_OK=1; else PASS_FLAGS+=("$a"); fi
done
if [ "$GATE_OK" -ne 1 ]; then
  echo "REFUSING: run scripts/embed_consistency_check.py against $EMBED_URL first,"
  echo "then re-run with --i-ran-consistency-check. (cosine~1.0 vs stored vectors is mandatory)"
  exit 2
fi

# Preflight: probe the cloud endpoint shape before touching the DB.
echo "[cloud-backfill] probing $EMBED_URL/embed ..."
PROBE=$(curl -s -m 20 -X POST "${EMBED_URL%/}/embed" \
  -H 'Content-Type: application/json' -d '{"inputs":["ping"]}' 2>&1)
if ! printf '%s' "$PROBE" | grep -qE '^\[\[|"embedding"|"embeddings"'; then
  echo "FATAL: $EMBED_URL/embed did not return a TEI-shaped vector response:"
  printf '%s\n' "${PROBE:0:200}"
  exit 1
fi
echo "[cloud-backfill] endpoint reachable, vector response OK"

# Ensure the Linux binary exists on the prod host; build via the golang
# container from the CD-synced source if missing (idempotent).
ssh "$HOST" 'set -uo pipefail; cd ~/windborne
  if [ ! -x backend/embed-backfill-linux ]; then
    echo "[prod] building embed-backfill-linux (golang container) ..."
    docker run --rm -v "$PWD":/src -w /src/backend golang:1.25-alpine \
      sh -c "go build -o embed-backfill-linux ./cmd/embed-backfill" \
      || { echo "FATAL: build failed"; exit 1; }
  fi
  echo "[prod] embed-backfill-linux ready"' || exit 1

# Resumable outer retry loop: the run is idempotent (embedding IS NULL),
# so a transient blip just continues from the first still-NULL parent.
ATTEMPTS=0
while :; do
  ATTEMPTS=$((ATTEMPTS + 1))
  ssh "$HOST" "set -uo pipefail
    cd ~/windborne
    PGIP=\$(docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}} {{end}}' deploy-postgres-1 | awk '{print \$1}')
    DSN=\$(grep '^FORGE_DB_DSN=' .env | cut -d= -f2- | sed \"s/@postgres:/@\$PGIP:/\")
    exec backend/embed-backfill-linux --dsn \"\$DSN\" --embed-url \"$EMBED_URL\" ${PASS_FLAGS[*]:-}"
  RC=$?
  [ $RC -eq 0 ] && break
  if [ $ATTEMPTS -ge 5 ]; then
    echo "[cloud-backfill] failed $ATTEMPTS times, giving up (rc=$RC)"; exit $RC
  fi
  echo "[cloud-backfill] exited rc=$RC; resuming in 10s (attempt $ATTEMPTS/5)"
  sleep 10
done

# Final verify (count parents still NULL).
ssh "$HOST" "cd ~/windborne
  PGIP=\$(docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}} {{end}}' deploy-postgres-1 | awk '{print \$1}')
  docker exec deploy-postgres-1 psql -U postgres -d forge_db -tc \
    \"SELECT count(*) AS still_null FROM materials WHERE parent_id IS NULL AND embedding IS NULL;\""
echo "[cloud-backfill] complete (attempt $ATTEMPTS)"
