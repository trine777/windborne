package gateway

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/windborne/backend/internal/shared/config"
	"github.com/windborne/backend/internal/shared/objectstore"
)

func newReleaseGateway(t *testing.T, store blobStore) *Handler {
	t.Helper()
	gw := New(config.Config{})
	gw.SetReleaseStore(store)
	return gw
}

func TestMCPReleaseDownloadsBinaryPublicly(t *testing.T) {
	store := objectstore.NewMemory()
	_ = store.Put(context.Background(), mcpReleasePrefix+"darwin_arm64", []byte("ELF-or-macho-bytes"), "")
	gw := newReleaseGateway(t, store)

	// No Authorization header: the route must not require a JWT.
	rec := httptest.NewRecorder()
	gw.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/mcp/releases/darwin/arm64", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Content-Type"); got != "application/octet-stream" {
		t.Fatalf("content-type = %q", got)
	}
	if got := rec.Header().Get("Content-Disposition"); got != `attachment; filename="windborne-mcp_darwin_arm64"` {
		t.Fatalf("content-disposition = %q", got)
	}
	if rec.Body.String() != "ELF-or-macho-bytes" {
		t.Fatalf("body = %q", rec.Body.String())
	}
}

func TestMCPReleaseWindowsFilenameHasExe(t *testing.T) {
	store := objectstore.NewMemory()
	_ = store.Put(context.Background(), mcpReleasePrefix+"windows_amd64", []byte("MZ"), "")
	gw := newReleaseGateway(t, store)

	rec := httptest.NewRecorder()
	gw.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/mcp/releases/windows/amd64", nil))
	if got := rec.Header().Get("Content-Disposition"); got != `attachment; filename="windborne-mcp_windows_amd64.exe"` {
		t.Fatalf("content-disposition = %q", got)
	}
}

func TestMCPReleaseManifestAndChecksums(t *testing.T) {
	store := objectstore.NewMemory()
	_ = store.Put(context.Background(), mcpReleasePrefix+"manifest.json", []byte(`{"version":"abc1234"}`), "")
	_ = store.Put(context.Background(), mcpReleasePrefix+"checksums.txt", []byte("deadbeef  windborne-mcp_darwin_arm64\n"), "")
	gw := newReleaseGateway(t, store)

	for _, tc := range []struct {
		path        string
		contentType string
	}{
		{"/v1/mcp/releases", "application/json; charset=utf-8"},
		{"/v1/mcp/releases/manifest.json", "application/json; charset=utf-8"},
		{"/v1/mcp/releases/checksums.txt", "text/plain; charset=utf-8"},
	} {
		rec := httptest.NewRecorder()
		gw.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d", tc.path, rec.Code)
		}
		if got := rec.Header().Get("Content-Type"); got != tc.contentType {
			t.Fatalf("%s content-type = %q, want %q", tc.path, got, tc.contentType)
		}
		if rec.Header().Get("Content-Disposition") != "" {
			t.Fatalf("%s should not force download", tc.path)
		}
	}
}

func TestMCPReleaseRejectsUnknownPlatform(t *testing.T) {
	gw := newReleaseGateway(t, objectstore.NewMemory())
	rec := httptest.NewRecorder()
	gw.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/mcp/releases/plan9/sparc", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}

func TestMCPReleaseMissingArtifactIs404(t *testing.T) {
	gw := newReleaseGateway(t, objectstore.NewMemory())
	rec := httptest.NewRecorder()
	gw.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/mcp/releases/linux/amd64", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}

func TestMCPReleaseUnconfiguredIs503(t *testing.T) {
	gw := New(config.Config{}) // no release store
	rec := httptest.NewRecorder()
	gw.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/mcp/releases/linux/amd64", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", rec.Code)
	}
}
