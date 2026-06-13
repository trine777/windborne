#!/usr/bin/env bash
# Upload a built windborne-mcp release (scripts/build_mcp_release.sh output)
# to the stack's MinIO under mcp-releases/current/ so the gateway can serve
# it publicly at GET /v1/mcp/releases/* (mcp_access_spec §9).
#
# Usage: scripts/publish_mcp_release.sh [OUT_DIR]
#   OUT_DIR defaults to dist/mcp.
#
# Keys are version-free and overwritten in place (gateway serves "latest"
# without knowing the version; the version lives inside manifest.json):
#   mcp-releases/current/<os>_<arch>        the raw binary
#   mcp-releases/current/checksums.txt
#   mcp-releases/current/manifest.json
#
# Auth/transport: runs the official minio/mc image inside the running minio
# container's network namespace, so it reaches the server at 127.0.0.1:9000
# regardless of the compose project/network name; credentials come from .env.
set -euo pipefail
cd "$(dirname "$0")/.."

OUT_DIR="${1:-dist/mcp}"
[ -f "$OUT_DIR/manifest.json" ] || { echo "missing $OUT_DIR/manifest.json (run build_mcp_release.sh first)" >&2; exit 2; }

[ -f .env ] || { echo "missing .env (MINIO_ACCESS_KEY/MINIO_SECRET_KEY)" >&2; exit 2; }
# shellcheck disable=SC1091
set -a; . ./.env; set +a
: "${MINIO_ACCESS_KEY:?MINIO_ACCESS_KEY not set in .env}"
: "${MINIO_SECRET_KEY:?MINIO_SECRET_KEY not set in .env}"
BUCKET="${MINIO_BUCKET:-windborne-artifacts}"
PREFIX="mcp-releases/current"
MC_IMAGE="minio/mc"

COMPOSE="docker compose --env-file .env -f deploy/docker-compose.yml -f deploy/compose.prod.yml"
MINIO_CID="$($COMPOSE ps -q minio 2>/dev/null || true)"
[ -n "$MINIO_CID" ] || { echo "minio container not running (start the stack first)" >&2; exit 2; }

# mc inside the minio netns: localhost:9000 is the server. Mount the build
# output read-only and copy each artifact to the version-free keys.
mc() {
  docker run --rm --network "container:$MINIO_CID" \
    -e MC_HOST_wb="http://${MINIO_ACCESS_KEY}:${MINIO_SECRET_KEY}@127.0.0.1:9000" \
    -v "$PWD/$OUT_DIR":/dist:ro \
    "$MC_IMAGE" "$@"
}

echo "ensuring bucket wb/$BUCKET"
mc mb -p "wb/$BUCKET" >/dev/null 2>&1 || true

put() { # <local-name> <key> <content-type>
  echo "uploading $2"
  mc cp --attr "Content-Type=$3" "/dist/$1" "wb/$BUCKET/$PREFIX/$2" >/dev/null
}

for p in darwin/arm64 darwin/amd64 linux/amd64 linux/arm64 windows/amd64; do
  goos="${p%/*}"; goarch="${p#*/}"
  filename="windborne-mcp_${goos}_${goarch}"; [ "$goos" = "windows" ] && filename="${filename}.exe"
  [ -f "$OUT_DIR/$filename" ] || { echo "missing $OUT_DIR/$filename" >&2; exit 1; }
  put "$filename" "${goos}_${goarch}" "application/octet-stream"
done
put checksums.txt checksums.txt "text/plain; charset=utf-8"
put manifest.json manifest.json "application/json; charset=utf-8"

echo "published $(python3 -c 'import json;print(json.load(open("'"$OUT_DIR"'/manifest.json"))["version"])') to wb/$BUCKET/$PREFIX/"
