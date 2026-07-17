package gateway

import (
	"bytes"
	"crypto/ed25519"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/windborne/backend/internal/shared/auth"
	"github.com/windborne/backend/internal/shared/config"
)

func TestGatewayRejectsMissingJWTForPrivateRoute(t *testing.T) {
	gw, _ := testGateway(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("downstream should not be called")
	}))

	rec := httptest.NewRecorder()
	gw.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/wallet/balance", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestGatewayNeverRoutesWalletMutations(t *testing.T) {
	gw, privateKey := testGateway(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatalf("wallet mutation reached downstream: %s %s", r.Method, r.URL.Path)
	}))
	token := "Bearer " + signToken(t, privateKey, "acct_real")
	for _, path := range []string{
		"/v1/wallet/reserve",
		"/v1/wallet/reserve-free",
		"/v1/wallet/commit",
		"/v1/wallet/commit-free",
		"/v1/wallet/release",
		"/v1/wallet/release-free",
		"/v1/wallet/credit",
	} {
		t.Run(path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{}`))
			req.Header.Set("Authorization", token)
			rec := httptest.NewRecorder()
			gw.ServeHTTP(rec, req)
			if rec.Code != http.StatusNotFound {
				t.Fatalf("status = %d body=%s, want 404", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestGatewayStripsSpoofedAccountAndInjectsClaimsSubject(t *testing.T) {
	downstream := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("X-Account-Id"); got != "acct_real" {
			t.Fatalf("X-Account-Id = %q, want acct_real", got)
		}
		if got := r.Header.Get("X-User-Id"); got != "" {
			t.Fatalf("X-User-Id was forwarded: %q", got)
		}
		w.WriteHeader(http.StatusNoContent)
	})
	gw, privateKey := testGateway(t, downstream)
	req := httptest.NewRequest(http.MethodGet, "/v1/wallet/balance", nil)
	req.Header.Set("Authorization", "Bearer "+signToken(t, privateKey, "acct_real"))
	req.Header.Set("X-Account-Id", "acct_spoof")
	req.Header.Set("X-User-Id", "user_spoof")

	rec := httptest.NewRecorder()
	gw.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestGatewayPublicAuthAndWebhookRoutesDoNotRequireJWT(t *testing.T) {
	var sawAuth, sawWebhook bool
	gw := New(config.Config{
		AccountURL: "http://account.local",
		PaymentURL: "http://payment.local",
	})
	gw.transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Host {
		case "account.local":
			sawAuth = r.URL.Path == "/v1/auth/login/password"
			return textResponse(http.StatusCreated, ""), nil
		case "payment.local":
			body, _ := io.ReadAll(r.Body)
			sawWebhook = r.URL.Path == "/webhooks/usdt" && r.URL.RawQuery == "k=v" && string(body) == "raw-body"
			return textResponse(http.StatusOK, ""), nil
		default:
			t.Fatalf("unexpected host %s", r.URL.Host)
			return nil, nil
		}
	})
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/login/password", nil)
	rec := httptest.NewRecorder()
	gw.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated || !sawAuth {
		t.Fatalf("auth status=%d saw=%v", rec.Code, sawAuth)
	}

	req = httptest.NewRequest(http.MethodPost, "/webhooks/usdt?k=v", bytes.NewBufferString("raw-body"))
	rec = httptest.NewRecorder()
	gw.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !sawWebhook {
		t.Fatalf("webhook status=%d saw=%v", rec.Code, sawWebhook)
	}
}

func TestGatewayDoesNotProxyInternalPrefix(t *testing.T) {
	gw, _ := testGateway(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("downstream should not be called")
	}))
	rec := httptest.NewRecorder()
	gw.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/internal/profile", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}

func TestGatewayMeRoutesProxyToInternalReadEndpoints(t *testing.T) {
	_, privateKey, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	gw := NewWithClock(config.Config{
		AccountURL:           "http://account.local",
		CommerceURL:          "http://commerce.local",
		EntitlementURL:       "http://entitlement.local",
		NailforgeURL:         "http://nailforge.local",
		InternalToken:        "secret",
		GatewayJWTPublicKeys: auth.PublicKeySetFromPrivate(privateKey, "kid-test"),
	}, func() time.Time { return time.Date(2026, 6, 11, 12, 0, 0, 0, time.UTC) })

	tests := []struct {
		name     string
		path     string
		wantHost string
		wantPath string
	}{
		{name: "profile", path: "/me/profile", wantHost: "account.local", wantPath: "/internal/profile"},
		{name: "ledger", path: "/me/wallet/ledger", wantHost: "account.local", wantPath: "/internal/ledger"},
		{name: "orders", path: "/me/orders", wantHost: "commerce.local", wantPath: "/internal/orders"},
		{name: "library", path: "/me/library", wantHost: "entitlement.local", wantPath: "/internal/entitlements"},
		{name: "downloads", path: "/me/downloads", wantHost: "entitlement.local", wantPath: "/internal/access-log"},
		{name: "forge jobs", path: "/me/forge-jobs", wantHost: "nailforge.local", wantPath: "/internal/forge-jobs"},
		{name: "skills", path: "/me/skills", wantHost: "nailforge.local", wantPath: "/internal/skills"},
	}

	var current struct {
		host string
		path string
	}
	gw.transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != current.host {
			t.Fatalf("host = %q, want %q", r.URL.Host, current.host)
		}
		if r.URL.Path != current.path {
			t.Fatalf("path = %q, want %q", r.URL.Path, current.path)
		}
		q := r.URL.Query()
		if q.Get("account_id") != "acct_real" {
			t.Fatalf("account_id = %q, want acct_real; raw query %q", q.Get("account_id"), r.URL.RawQuery)
		}
		if q.Get("cursor") != "cur_1" || q.Get("limit") != "25" {
			t.Fatalf("pagination query not preserved: %q", r.URL.RawQuery)
		}
		if r.Header.Get("X-Internal-Token") != "secret" {
			t.Fatalf("internal token = %q", r.Header.Get("X-Internal-Token"))
		}
		if r.Header.Get("X-Account-Id") != "acct_real" {
			t.Fatalf("X-Account-Id = %q, want acct_real", r.Header.Get("X-Account-Id"))
		}
		if r.Header.Get("X-User-Id") != "" {
			t.Fatalf("spoofed identity header was forwarded: %q", r.Header.Get("X-User-Id"))
		}
		return textResponse(http.StatusOK, ""), nil
	})

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			current.host = tt.wantHost
			current.path = tt.wantPath
			req := httptest.NewRequest(http.MethodGet, tt.path+"?account_id=acct_spoof&cursor=cur_1&limit=25", nil)
			req.Header.Set("Authorization", "Bearer "+signToken(t, privateKey, "acct_real"))
			req.Header.Set("X-Account-Id", "acct_spoof")
			req.Header.Set("X-User-Id", "user_spoof")
			req.Header.Set("X-Internal-Token", "spoofed-secret")
			rec := httptest.NewRecorder()
			gw.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestGatewayFeedbackRoutesAreJWTGatedAndProxyToAdmin(t *testing.T) {
	_, privateKey, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	gw := NewWithClock(config.Config{
		AdminURL:             "http://admin.local",
		GatewayJWTPublicKeys: auth.PublicKeySetFromPrivate(privateKey, "kid-test"),
	}, func() time.Time { return time.Date(2026, 6, 11, 12, 0, 0, 0, time.UTC) })

	var gotPath string
	gw.transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "admin.local" {
			t.Fatalf("host = %q, want admin.local", r.URL.Host)
		}
		if r.Header.Get("X-Account-Id") != "acct_real" {
			t.Fatalf("X-Account-Id = %q, want acct_real", r.Header.Get("X-Account-Id"))
		}
		gotPath = r.URL.Path
		return textResponse(http.StatusOK, ""), nil
	})

	for _, path := range []string{"/v1/feedback", "/v1/feedback/fb-123"} {
		// Without a JWT the route is rejected before any proxying.
		rec := httptest.NewRecorder()
		gw.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s without JWT: status = %d, want 401", path, rec.Code)
		}

		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("Authorization", "Bearer "+signToken(t, privateKey, "acct_real"))
		rec = httptest.NewRecorder()
		gw.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d body=%s", path, rec.Code, rec.Body.String())
		}
		if gotPath != path {
			t.Fatalf("proxied path = %q, want %q", gotPath, path)
		}
	}
}

func TestGatewayUnknownMeRouteReturnsNotFound(t *testing.T) {
	gw, privateKey := testGateway(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("downstream should not be called")
	}))
	req := httptest.NewRequest(http.MethodGet, "/me/unknown", nil)
	req.Header.Set("Authorization", "Bearer "+signToken(t, privateKey, "acct_real"))
	rec := httptest.NewRecorder()
	gw.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}

func testGateway(t *testing.T, downstream http.Handler) (http.Handler, ed25519.PrivateKey) {
	t.Helper()
	_, privateKey, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	cfg := config.Config{
		AccountURL:           "http://downstream.local",
		CommerceURL:          "http://downstream.local",
		PaymentURL:           "http://downstream.local",
		EntitlementURL:       "http://downstream.local",
		NailforgeURL:         "http://downstream.local",
		InternalToken:        "secret",
		GatewayJWTPublicKeys: auth.PublicKeySetFromPrivate(privateKey, "kid-test"),
	}
	gw := NewWithClock(cfg, func() time.Time { return time.Date(2026, 6, 11, 12, 0, 0, 0, time.UTC) })
	gw.transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		rec := httptest.NewRecorder()
		downstream.ServeHTTP(rec, r)
		return &http.Response{
			StatusCode: rec.Code,
			Status:     http.StatusText(rec.Code),
			Header:     rec.Result().Header,
			Body:       io.NopCloser(bytes.NewReader(rec.Body.Bytes())),
			Request:    r,
		}, nil
	})
	return gw, privateKey
}

func signToken(t *testing.T, privateKey ed25519.PrivateKey, accountID string) string {
	t.Helper()
	token, _, err := auth.SignAccessToken(privateKey, "kid-test", accountID, time.Minute, time.Date(2026, 6, 11, 12, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("SignAccessToken: %v", err)
	}
	return token
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func textResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Status:     http.StatusText(status),
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}
