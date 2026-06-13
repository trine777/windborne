package mcp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

// fakeGateway is a minimal stand-in for the public gateway surface.
type fakeGateway struct {
	mux        *http.ServeMux
	logins     atomic.Int64
	refreshes  atomic.Int64
	currentJWT atomic.Value // string: the token the protected surface accepts
}

func newFakeGateway(t *testing.T) (*fakeGateway, *httptest.Server) {
	t.Helper()
	g := &fakeGateway{mux: http.NewServeMux()}
	g.currentJWT.Store("jwt-1")
	g.mux.HandleFunc("POST /v1/auth/login/password", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ ProviderUID, Password string }
		var raw map[string]string
		_ = json.NewDecoder(r.Body).Decode(&raw)
		req.ProviderUID, req.Password = raw["provider_uid"], raw["password"]
		if req.ProviderUID != "smith@example.com" || req.Password != "anvil-pass" {
			writeWireError(w, 401, "AuthFailed", "authentication failed")
			return
		}
		g.logins.Add(1)
		_ = json.NewEncoder(w).Encode(map[string]string{"jwt": g.currentJWT.Load().(string), "refresh": "refresh-1"})
	})
	g.mux.HandleFunc("POST /v1/auth/refresh", func(w http.ResponseWriter, r *http.Request) {
		var raw map[string]string
		_ = json.NewDecoder(r.Body).Decode(&raw)
		if raw["refresh"] != "refresh-1" {
			writeWireError(w, 401, "AuthFailed", "unknown refresh")
			return
		}
		g.refreshes.Add(1)
		_ = json.NewEncoder(w).Encode(map[string]string{"jwt": g.currentJWT.Load().(string), "refresh": "refresh-2"})
	})
	server := httptest.NewServer(g.mux)
	t.Cleanup(server.Close)
	return g, server
}

// requireAuth guards a handler with the gateway bearer check.
func (g *fakeGateway) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+g.currentJWT.Load().(string) {
			writeWireError(w, 401, "AuthFailed", "authentication required")
			return
		}
		next(w, r)
	}
}

func writeWireError(w http.ResponseWriter, status int, code, msg string) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{"code": code, "message": msg}})
}

func newTestClient(server *httptest.Server) *Client {
	return &Client{BaseURL: server.URL, ProviderUID: "smith@example.com", Password: "anvil-pass"}
}

func TestClientLoginAndAuthedCall(t *testing.T) {
	g, server := newFakeGateway(t)
	g.mux.HandleFunc("GET /me/wallet", g.requireAuth(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"balance": 700, "available": 700, "free_forge_quota": 1})
	}))
	c := newTestClient(server)
	wallet, err := c.Wallet(context.Background())
	if err != nil {
		t.Fatalf("wallet: %v", err)
	}
	if wallet["balance"].(float64) != 700 {
		t.Fatalf("wallet body: %v", wallet)
	}
	if g.logins.Load() != 1 {
		t.Fatalf("want exactly 1 login, got %d", g.logins.Load())
	}
	// second call reuses the session
	if _, err := c.Wallet(context.Background()); err != nil {
		t.Fatalf("second wallet: %v", err)
	}
	if g.logins.Load() != 1 {
		t.Fatalf("session must be reused, got %d logins", g.logins.Load())
	}
}

func TestClientRefreshOn401(t *testing.T) {
	g, server := newFakeGateway(t)
	g.mux.HandleFunc("GET /me/wallet", g.requireAuth(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"balance": 1})
	}))
	c := newTestClient(server)
	if _, err := c.Wallet(context.Background()); err != nil {
		t.Fatalf("initial call: %v", err)
	}
	// expire the access token server-side: next call 401s, the client
	// must refresh-rotate and retry transparently.
	g.currentJWT.Store("jwt-2")
	if _, err := c.Wallet(context.Background()); err != nil {
		t.Fatalf("call after expiry: %v", err)
	}
	if g.refreshes.Load() != 1 {
		t.Fatalf("want 1 refresh, got %d", g.refreshes.Load())
	}
	if g.logins.Load() != 1 {
		t.Fatalf("re-login must not happen when refresh works, got %d", g.logins.Load())
	}
}

func TestClientAPIErrorDecoding(t *testing.T) {
	g, server := newFakeGateway(t)
	g.mux.HandleFunc("POST /v1/forge", g.requireAuth(func(w http.ResponseWriter, r *http.Request) {
		writeWireError(w, 402, "ErrInsufficient", "insufficient credits")
	}))
	c := newTestClient(server)
	_, err := c.SubmitForge(context.Background(), "forge something", "", "")
	apiErr := &APIError{}
	if !asAPIError(err, &apiErr) {
		t.Fatalf("want APIError, got %T %v", err, err)
	}
	if apiErr.Code != "ErrInsufficient" || apiErr.HTTPStatus != 402 {
		t.Fatalf("decoded error: %+v", apiErr)
	}
}

func TestClientNoCredentials(t *testing.T) {
	_, server := newFakeGateway(t)
	c := &Client{BaseURL: server.URL}
	_, err := c.Wallet(context.Background())
	apiErr := &APIError{}
	if !asAPIError(err, &apiErr) || apiErr.Code != "AuthFailed" {
		t.Fatalf("want AuthFailed, got %v", err)
	}
}

func TestClientForgeSubmitWiresIdempotencyKey(t *testing.T) {
	g, server := newFakeGateway(t)
	var gotKey, gotBrief string
	g.mux.HandleFunc("POST /v1/forge", g.requireAuth(func(w http.ResponseWriter, r *http.Request) {
		gotKey = r.Header.Get("Idempotency-Key")
		var body map[string]string
		_ = json.NewDecoder(r.Body).Decode(&body)
		gotBrief = body["intent_brief"]
		w.WriteHeader(http.StatusAccepted)
		_ = json.NewEncoder(w).Encode(map[string]string{"forge_id": "f-1", "status": "queued"})
	}))
	c := newTestClient(server)
	res, err := c.SubmitForge(context.Background(), "make a nail", "", "idem-42")
	if err != nil {
		t.Fatalf("submit: %v", err)
	}
	if res.ForgeID != "f-1" || gotKey != "idem-42" || gotBrief != "make a nail" {
		t.Fatalf("wire mismatch: res=%+v key=%q brief=%q", res, gotKey, gotBrief)
	}
}

func TestAssetRefEscaping(t *testing.T) {
	g, server := newFakeGateway(t)
	var gotPath string
	// the slashed asset_ref must arrive as one escaped segment
	g.mux.HandleFunc("/", g.requireAuth(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.EscapedPath()
		_ = json.NewEncoder(w).Encode(SignedURL{SignedURL: "http://signed", ExpiresAt: "2026-06-13T00:00:00Z"})
	}))
	c := newTestClient(server)
	if _, err := c.AssetDownloadURL(context.Background(), "nail_packs/pack-v1.tar.gz"); err != nil {
		t.Fatalf("asset url: %v", err)
	}
	if gotPath != "/v1/assets/nail_packs%2Fpack-v1.tar.gz/download" {
		t.Fatalf("asset_ref not escaped as a single segment: %q", gotPath)
	}
}

func asAPIError(err error, target **APIError) bool {
	for err != nil {
		if e, ok := err.(*APIError); ok {
			*target = e
			return true
		}
		type unwrapper interface{ Unwrap() error }
		u, ok := err.(unwrapper)
		if !ok {
			return false
		}
		err = u.Unwrap()
	}
	return false
}
