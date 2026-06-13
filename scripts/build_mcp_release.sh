#!/usr/bin/env bash
# Cross-compile the windborne-mcp client binary for every supported
# platform and emit checksums.txt + manifest.json (mcp_access_spec §9).
# Self-hosted distribution: scripts/publish_mcp_release.sh uploads the
# output to MinIO and the gateway serves it at GET /v1/mcp/releases/*.
#
# Usage: scripts/build_mcp_release.sh [VERSION] [OUT_DIR]
#   VERSION  defaults to `git rev-parse --short HEAD` (else "dev").
#   OUT_DIR  defaults to dist/mcp (gitignored; binaries never enter git).
#
# Toolchain: uses host `go` when present, otherwise the golang:1.25-alpine
# image (matches backend/Dockerfile) so a release host with only Docker
# still produces binaries.
set -euo pipefail
cd "$(dirname "$0")/.."

VERSION="${1:-$(git rev-parse --short HEAD 2>/dev/null || echo dev)}"
OUT_DIR="${2:-dist/mcp}"
GO_IMAGE="golang:1.25-alpine"

# os/arch matrix (mcp_access_spec §9). darwin first so the most common
# website visitor's platform is the manifest head.
PLATFORMS=(darwin/arm64 darwin/amd64 linux/amd64 linux/arm64 windows/amd64)

USE_DOCKER=0
if ! command -v go >/dev/null 2>&1; then
  command -v docker >/dev/null 2>&1 || { echo "neither go nor docker is available" >&2; exit 2; }
  USE_DOCKER=1
  echo "host go not found; cross-compiling via $GO_IMAGE"
fi

sha256() {
  if command -v sha256sum >/dev/null 2>&1; then sha256sum "$1" | awk '{print $1}'
  else shasum -a 256 "$1" | awk '{print $1}'; fi
}

rm -rf "$OUT_DIR"
mkdir -p "$OUT_DIR"

build_one() {
  local goos="$1" goarch="$2" out="$3"
  if [ "$USE_DOCKER" = "1" ]; then
    # Mount the repo root (not backend/) so the -o path -- which is
    # OUT_DIR-relative to the repo root (e.g. dist/mcp/...) -- resolves to
    # the same dir sha256/manifest read on the host; build from /src/backend.
    docker run --rm -v "$PWD":/src -w /src/backend \
      -e CGO_ENABLED=0 -e GOOS="$goos" -e GOARCH="$goarch" \
      -e GOCACHE=/tmp/gocache -e GOFLAGS=-buildvcs=false \
      "$GO_IMAGE" \
      go build -trimpath -ldflags "-s -w -X main.version=$VERSION" \
        -o "/src/$out" ./cmd/windborne-mcp
  else
    ( cd backend && CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" \
      go build -trimpath -ldflags "-s -w -X main.version=$VERSION" \
        -o "../$out" ./cmd/windborne-mcp )
  fi
}

PLATFORM_JSON=()
for p in "${PLATFORMS[@]}"; do
  goos="${p%/*}"; goarch="${p#*/}"
  filename="windborne-mcp_${goos}_${goarch}"
  [ "$goos" = "windows" ] && filename="${filename}.exe"
  echo "building $p -> $filename"
  build_one "$goos" "$goarch" "$OUT_DIR/$filename"
  sum="$(sha256 "$OUT_DIR/$filename")"
  size="$(wc -c < "$OUT_DIR/$filename" | tr -d ' ')"
  PLATFORM_JSON+=("{\"os\":\"$goos\",\"arch\":\"$goarch\",\"filename\":\"$filename\",\"sha256\":\"$sum\",\"size\":$size}")
done

# checksums.txt: standard `<sha256>  <filename>` so users can verify with
# `shasum -a 256 -c checksums.txt` (or `sha256sum -c`) after download.
( cd "$OUT_DIR" && : > checksums.txt && for p in "${PLATFORMS[@]}"; do
    goos="${p%/*}"; goarch="${p#*/}"
    filename="windborne-mcp_${goos}_${goarch}"; [ "$goos" = "windows" ] && filename="${filename}.exe"
    if command -v sha256sum >/dev/null 2>&1; then sha256sum "$filename" >> checksums.txt
    else shasum -a 256 "$filename" >> checksums.txt; fi
  done )

built_at="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
platforms_csv="$(IFS=,; echo "${PLATFORM_JSON[*]}")"
cat > "$OUT_DIR/manifest.json" <<JSON
{
  "version": "$VERSION",
  "built_at": "$built_at",
  "platforms": [$platforms_csv]
}
JSON

echo
echo "built windborne-mcp $VERSION into $OUT_DIR:"
ls -1 "$OUT_DIR"
