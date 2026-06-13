package gateway

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/windborne/backend/internal/shared/httpapi"
	"github.com/windborne/backend/internal/shared/objectstore"
)

// mcpReleasePrefix is the object-store key prefix the release pipeline
// uploads the current windborne-mcp build under (mcp_access_spec §9).
// Keys are version-free and overwritten each release, so the gateway
// serves "latest" without knowing the version string; the version lives
// inside manifest.json / checksums.txt content.
const mcpReleasePrefix = "mcp-releases/current/"

// mcpReleasePlatforms is the allow-list of {os}/{arch} pairs the
// distribution covers. It doubles as a guard against path traversal /
// arbitrary object reads through the public download route.
var mcpReleasePlatforms = map[string]bool{
	"darwin/arm64":  true,
	"darwin/amd64":  true,
	"linux/amd64":   true,
	"linux/arm64":   true,
	"windows/amd64": true,
}

// blobStore is the read-only slice of the object store the release route
// needs; *objectstore.MinIO and *objectstore.Memory both satisfy it, so
// the dependency stays injectable without touching objectstore.Store.
type blobStore interface {
	Open(ctx context.Context, key string) (*objectstore.Blob, error)
}

// SetReleaseStore wires the object store backing the public MCP-binary
// download route. Optional: when unset the route answers 503.
func (h *Handler) SetReleaseStore(s blobStore) {
	h.releases = s
}

// serveMCPReleases is the PUBLIC self-hosted distribution surface for the
// windborne-mcp client binary (mcp_access_spec §9): no JWT, same-origin on
// windborneos.com, so a user with only website access (no Git/Go) can pull
// a ready-to-run binary. It streams blobs straight from MinIO rather than
// redirecting, keeping the download on the apex host.
func (h *Handler) serveMCPReleases(w http.ResponseWriter, r *http.Request) {
	if h.releases == nil {
		httpapi.Error(w, http.StatusServiceUnavailable, "Unavailable", "mcp release distribution is not configured")
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		httpapi.Error(w, http.StatusMethodNotAllowed, "MethodNotAllowed", "only GET/HEAD are allowed")
		return
	}

	rest := strings.TrimPrefix(r.URL.Path, "/v1/mcp/releases")
	rest = strings.Trim(rest, "/")
	switch rest {
	case "", "manifest.json":
		h.streamRelease(w, r, mcpReleasePrefix+"manifest.json", "application/json; charset=utf-8", "")
		return
	case "checksums.txt":
		h.streamRelease(w, r, mcpReleasePrefix+"checksums.txt", "text/plain; charset=utf-8", "")
		return
	}

	parts := strings.Split(rest, "/")
	if len(parts) == 2 && mcpReleasePlatforms[parts[0]+"/"+parts[1]] {
		goos, goarch := parts[0], parts[1]
		filename := "windborne-mcp_" + goos + "_" + goarch
		if goos == "windows" {
			filename += ".exe"
		}
		h.streamRelease(w, r, mcpReleasePrefix+goos+"_"+goarch, "application/octet-stream", filename)
		return
	}
	httpapi.Error(w, http.StatusNotFound, "ErrNotFound", "unknown release artifact")
}

func (h *Handler) streamRelease(w http.ResponseWriter, r *http.Request, key, contentType, downloadName string) {
	blob, err := h.releases.Open(r.Context(), key)
	if err != nil {
		if errors.Is(err, objectstore.ErrObjectNotFound) {
			httpapi.Error(w, http.StatusNotFound, "ErrNotFound", "release artifact not yet published")
			return
		}
		httpapi.Error(w, http.StatusBadGateway, "BadGateway", "object store unavailable")
		return
	}
	defer blob.Close()

	w.Header().Set("Content-Type", contentType)
	if blob.Size > 0 {
		w.Header().Set("Content-Length", strconv.FormatInt(blob.Size, 10))
	}
	if downloadName != "" {
		w.Header().Set("Content-Disposition", "attachment; filename=\""+downloadName+"\"")
	}
	// Short cache: releases are overwritten in place, so let edges/browsers
	// hold the binary briefly without pinning a stale build for long.
	w.Header().Set("Cache-Control", "public, max-age=300")
	if r.Method == http.MethodHead {
		w.WriteHeader(http.StatusOK)
		return
	}
	_, _ = io.Copy(w, blob)
}
