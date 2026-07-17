package nailforge

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/windborne/backend/internal/shared/internalclient"
)

func TestHTTPWalletClientUsesInternalRoutesAndToken(t *testing.T) {
	var paths []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("X-Internal-Token"); got != "secret" {
			t.Fatalf("internal token = %q", got)
		}
		paths = append(paths, r.URL.Path)
		if r.URL.Path == "/internal/wallet/reserve" || r.URL.Path == "/internal/wallet/reserve-free" {
			_ = json.NewEncoder(w).Encode(map[string]string{
				"reservation_id": "res-1",
				"kind":           "paid",
			})
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewHTTPWalletClient(internalclient.Client{
		BaseURL:       server.URL,
		InternalToken: "secret",
		HTTPClient:    server.Client(),
	})
	ctx := context.Background()
	if _, err := client.Reserve(ctx, "acct", 500, "forge-1"); err != nil {
		t.Fatalf("Reserve: %v", err)
	}
	if _, err := client.ReserveFree(ctx, "acct", "forge-2"); err != nil {
		t.Fatalf("ReserveFree: %v", err)
	}
	for _, step := range []struct {
		name string
		call func() error
	}{
		{"commit", func() error { return client.Commit(ctx, "res-1") }},
		{"commit-free", func() error { return client.CommitFree(ctx, "res-1") }},
		{"release", func() error { return client.Release(ctx, "res-1") }},
		{"release-free", func() error { return client.ReleaseFree(ctx, "res-1") }},
	} {
		if err := step.call(); err != nil {
			t.Fatalf("%s: %v", step.name, err)
		}
	}

	want := []string{
		"/internal/wallet/reserve",
		"/internal/wallet/reserve-free",
		"/internal/wallet/commit",
		"/internal/wallet/commit-free",
		"/internal/wallet/release",
		"/internal/wallet/release-free",
	}
	if !reflect.DeepEqual(paths, want) {
		t.Fatalf("paths = %#v, want %#v", paths, want)
	}
}
