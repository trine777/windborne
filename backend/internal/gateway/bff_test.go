package gateway

import (
	"crypto/ed25519"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"

	"github.com/windborne/backend/internal/shared/auth"
	"github.com/windborne/backend/internal/shared/config"
)

func TestRateLimitGlobalReturns429WithRetryAfter(t *testing.T) {
	gw := NewWithClock(config.Config{
		AccountURL:      "http://account.local",
		RateLimitGlobal: 2,
	}, func() time.Time { return time.Date(2026, 6, 11, 12, 0, 0, 0, time.UTC) })
	gw.transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return textResponse(http.StatusOK, ""), nil
	})

	send := func(ip string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/v1/auth/register", nil)
		req.Header.Set("X-Forwarded-For", ip+", 10.0.0.1")
		rec := httptest.NewRecorder()
		gw.ServeHTTP(rec, req)
		return rec
	}

	for i := 0; i < 2; i++ {
		if rec := send("1.2.3.4"); rec.Code != http.StatusOK {
			t.Fatalf("request %d status = %d, want 200", i+1, rec.Code)
		}
	}
	rec := send("1.2.3.4")
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429", rec.Code)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Fatal("429 response is missing Retry-After")
	}
	// XFF first hop identifies the client: a different IP has its own bucket.
	if rec := send("9.9.9.9"); rec.Code != http.StatusOK {
		t.Fatalf("other-IP status = %d, want 200", rec.Code)
	}
}

func TestRateLimitLoginFamilyIsStricterThanGlobal(t *testing.T) {
	gw := NewWithClock(config.Config{
		AccountURL:      "http://account.local",
		CommerceURL:     "http://commerce.local",
		RateLimitGlobal: 100,
		RateLimitLogin:  2,
	}, func() time.Time { return time.Date(2026, 6, 11, 12, 0, 0, 0, time.UTC) })
	gw.transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return textResponse(http.StatusOK, ""), nil
	})

	send := func(path string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, path, nil)
		req.Header.Set("X-Forwarded-For", "1.2.3.4")
		rec := httptest.NewRecorder()
		gw.ServeHTTP(rec, req)
		return rec
	}

	loginPaths := []string{"/v1/auth/login/password", "/v1/auth/register", "/v1/auth/email/verification/start", "/v1/auth/password/reset", "/v1/auth/password/forgot"}
	for i, path := range loginPaths {
		rec := send(path)
		want := http.StatusOK
		if i >= 2 {
			want = http.StatusTooManyRequests
		}
		if rec.Code != want {
			t.Fatalf("login request %d (%s) status = %d, want %d", i+1, path, rec.Code, want)
		}
	}
	// The global bucket is untouched enough for non-login traffic.
	if rec := send("/v1/auth/refresh"); rec.Code != http.StatusOK {
		t.Fatalf("non-login-family path status = %d, want 200", rec.Code)
	}
}

func TestGatewayRoutesPayoutToPayment(t *testing.T) {
	_, privateKey, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	gw := NewWithClock(config.Config{
		PaymentURL:           "http://payment.local",
		GatewayJWTPublicKeys: auth.PublicKeySetFromPrivate(privateKey, "kid-test"),
	}, func() time.Time { return time.Date(2026, 6, 11, 12, 0, 0, 0, time.UTC) })

	var sawPath string
	gw.transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "payment.local" {
			t.Fatalf("host = %q, want payment.local", r.URL.Host)
		}
		if r.Header.Get("X-Account-Id") != "acct_real" {
			t.Fatalf("X-Account-Id = %q", r.Header.Get("X-Account-Id"))
		}
		sawPath = r.URL.Path
		return textResponse(http.StatusOK, ""), nil
	})

	req := httptest.NewRequest(http.MethodPost, "/v1/payout/accounts", nil)
	req.Header.Set("Authorization", "Bearer "+signToken(t, privateKey, "acct_real"))
	rec := httptest.NewRecorder()
	gw.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || sawPath != "/v1/payout/accounts" {
		t.Fatalf("status=%d path=%q", rec.Code, sawPath)
	}

	// Payout is jwt-gated.
	rec = httptest.NewRecorder()
	gw.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/payout/accounts", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated payout status = %d, want 401", rec.Code)
	}
}

func TestDashboardDegradesFailingPieceButStays200(t *testing.T) {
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
	metrics := NewMetricsForTest(prometheus.NewRegistry())
	gw.SetMetrics(metrics)

	gw.transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("X-Internal-Token") != "secret" && r.URL.Path != "/v1/wallet/balance" {
			t.Fatalf("internal read without token: %s", r.URL.Path)
		}
		switch r.URL.Host {
		case "account.local":
			return jsonResponse(http.StatusOK, `{"balance":150,"currency":"credits"}`), nil
		case "commerce.local":
			return jsonResponse(http.StatusOK, `{"items":[{"order_no":"WB1"}],"cursor":null}`), nil
		case "entitlement.local":
			return jsonResponse(http.StatusOK, `{"items":[{"asset_ref":"a"},{"asset_ref":"b"}],"cursor":null}`), nil
		case "nailforge.local":
			return textResponse(http.StatusInternalServerError, "boom"), nil
		default:
			t.Fatalf("unexpected host %s", r.URL.Host)
			return nil, nil
		}
	})

	req := httptest.NewRequest(http.MethodGet, "/me/dashboard", nil)
	req.Header.Set("Authorization", "Bearer "+signToken(t, privateKey, "acct_real"))
	rec := httptest.NewRecorder()
	gw.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s, want 200 despite degraded piece", rec.Code, rec.Body.String())
	}

	var body map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	for _, key := range []string{"wallet", "recent_orders", "library_count"} {
		if _, ok := body[key]; !ok {
			t.Fatalf("healthy key %q missing from %s", key, rec.Body.String())
		}
	}
	// Degraded piece = missing key (OPEN_ISSUES §6.4), never null/empty stub.
	if _, ok := body["recent_jobs"]; ok {
		t.Fatalf("recent_jobs should be absent when nailforge fails: %s", rec.Body.String())
	}
	if string(body["library_count"]) != "2" {
		t.Fatalf("library_count = %s, want 2", body["library_count"])
	}
	if got := counterValue(t, metrics.dashboardDegraded.WithLabelValues("nailforge")); got != 1 {
		t.Fatalf("me_dashboard_degraded_total{svc=nailforge} = %v, want 1", got)
	}
	if got := counterValue(t, metrics.dashboardDegraded.WithLabelValues("account")); got != 0 {
		t.Fatalf("me_dashboard_degraded_total{svc=account} = %v, want 0", got)
	}
}

func TestMeSkillDetailEnforcesOwnership(t *testing.T) {
	_, privateKey, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	gw := NewWithClock(config.Config{
		NailforgeURL:         "http://nailforge.local",
		InternalToken:        "secret",
		GatewayJWTPublicKeys: auth.PublicKeySetFromPrivate(privateKey, "kid-test"),
	}, func() time.Time { return time.Date(2026, 6, 11, 12, 0, 0, 0, time.UTC) })
	gw.transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return jsonResponse(http.StatusOK, `{"id":"sk_1","account_id":"acct_other","doc_status":"published"}`), nil
	})

	req := httptest.NewRequest(http.MethodGet, "/me/skills/sk_1", nil)
	req.Header.Set("Authorization", "Bearer "+signToken(t, privateKey, "acct_real"))
	rec := httptest.NewRecorder()
	gw.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d body=%s, want 403 SkillNotOwned", rec.Code, rec.Body.String())
	}
}

func counterValue(t *testing.T, c prometheus.Counter) float64 {
	t.Helper()
	var m dto.Metric
	if err := c.Write(&m); err != nil {
		t.Fatalf("read counter: %v", err)
	}
	return m.GetCounter().GetValue()
}

func jsonResponse(status int, body string) *http.Response {
	resp := textResponse(status, body)
	resp.Header.Set("Content-Type", "application/json")
	return resp
}
