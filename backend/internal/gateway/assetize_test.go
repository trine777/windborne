package gateway

import (
	"crypto/ed25519"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/windborne/backend/internal/shared/auth"
	"github.com/windborne/backend/internal/shared/config"
)

func newAssetizeGateway(t *testing.T) (*Handler, ed25519.PrivateKey) {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	gw := NewWithClock(config.Config{
		NailforgeURL:         "http://nailforge.local",
		EntitlementURL:       "http://entitlement.local",
		InternalToken:        "secret",
		RateLimitGlobal:      1000,
		GatewayJWTPublicKeys: auth.PublicKeySetFromPrivate(priv, "kid-test"),
	}, func() time.Time { return time.Date(2026, 6, 11, 12, 0, 0, 0, time.UTC) })
	return gw, priv
}

func TestMeSkillRenameProxiesToNailforge(t *testing.T) {
	gw, priv := newAssetizeGateway(t)
	var sawPath, sawAccount string
	gw.transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		sawPath = r.URL.Path
		sawAccount = r.Header.Get("X-Account-Id")
		return jsonResponse(http.StatusOK, `{"id":"sk_1","name":"新名","version":"0.1.0"}`), nil
	})

	req := httptest.NewRequest(http.MethodPost, "/me/skills/sk_1/rename",
		strings.NewReader(`{"name":"新名"}`))
	req.Header.Set("Authorization", "Bearer "+signToken(t, priv, "acct_real"))
	rec := httptest.NewRecorder()
	gw.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	if sawPath != "/v1/skills/sk_1/rename" || sawAccount != "acct_real" {
		t.Fatalf("downstream path=%q account=%q", sawPath, sawAccount)
	}
}

func TestMeSkillAssetizeResolvesArtifactRefThenGrants(t *testing.T) {
	gw, priv := newAssetizeGateway(t)
	var assetizeBody map[string]any
	gw.transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		switch {
		case r.URL.Host == "nailforge.local" && r.URL.Path == "/internal/skills/sk_1":
			return jsonResponse(http.StatusOK,
				`{"id":"sk_1","account_id":"acct_real","artifact_ref":"skills/sk_1.tar.gz"}`), nil
		case r.URL.Host == "entitlement.local" && r.URL.Path == "/internal/assets/assetize":
			raw, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(raw, &assetizeBody)
			return jsonResponse(http.StatusOK,
				`{"asset_ref":"skills/sk_1.tar.gz","title":"我的技能","tags":["a"],"granted_at":"2026-06-11T12:00:00Z"}`), nil
		default:
			t.Fatalf("unexpected downstream %s%s", r.URL.Host, r.URL.Path)
			return nil, nil
		}
	})

	req := httptest.NewRequest(http.MethodPost, "/me/skills/sk_1/assetize",
		strings.NewReader(`{"title":"我的技能","category":"skill","tags":["a"]}`))
	req.Header.Set("Authorization", "Bearer "+signToken(t, priv, "acct_real"))
	rec := httptest.NewRecorder()
	gw.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	// Gateway injects identity + asset binding; client cannot spoof them.
	if assetizeBody["account_id"] != "acct_real" ||
		assetizeBody["asset_ref"] != "skills/sk_1.tar.gz" ||
		assetizeBody["source_skill_id"] != "sk_1" {
		t.Fatalf("assetize body = %#v", assetizeBody)
	}
	if assetizeBody["title"] != "我的技能" {
		t.Fatalf("title not forwarded: %#v", assetizeBody)
	}
}

func TestMeSkillAssetizeRejectsNonOwner(t *testing.T) {
	gw, priv := newAssetizeGateway(t)
	gw.transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return jsonResponse(http.StatusOK,
			`{"id":"sk_1","account_id":"acct_other","artifact_ref":"skills/sk_1.tar.gz"}`), nil
	})
	req := httptest.NewRequest(http.MethodPost, "/me/skills/sk_1/assetize",
		strings.NewReader(`{"title":"偷"}`))
	req.Header.Set("Authorization", "Bearer "+signToken(t, priv, "acct_real"))
	rec := httptest.NewRecorder()
	gw.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403; body=%s", rec.Code, rec.Body.String())
	}
}

func TestMeSkillAssetizeRejectsUnforgedSkill(t *testing.T) {
	gw, priv := newAssetizeGateway(t)
	gw.transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return jsonResponse(http.StatusOK,
			`{"id":"sk_1","account_id":"acct_real","artifact_ref":""}`), nil
	})
	req := httptest.NewRequest(http.MethodPost, "/me/skills/sk_1/assetize",
		strings.NewReader(`{"title":"未锻成"}`))
	req.Header.Set("Authorization", "Bearer "+signToken(t, priv, "acct_real"))
	rec := httptest.NewRecorder()
	gw.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity && rec.Code != http.StatusBadRequest && rec.Code != http.StatusConflict {
		// SkillNotForged status is resolved by httpapi; just assert non-2xx.
		if rec.Code < 400 {
			t.Fatalf("status = %d, want a client error; body=%s", rec.Code, rec.Body.String())
		}
	}
}

func TestMeLibraryDetailForwardsAssetRefAsQuery(t *testing.T) {
	gw, priv := newAssetizeGateway(t)
	var sawQuery, sawAccount string
	gw.transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "entitlement.local" || r.URL.Path != "/internal/assets" {
			t.Fatalf("unexpected downstream %s%s", r.URL.Host, r.URL.Path)
		}
		sawQuery = r.URL.Query().Get("asset_ref")
		sawAccount = r.URL.Query().Get("account_id")
		return jsonResponse(http.StatusOK, `{"asset_ref":"skills/sk_1.tar.gz","title":"X"}`), nil
	})
	req := httptest.NewRequest(http.MethodGet, "/me/library/detail?asset_ref=skills%2Fsk_1.tar.gz", nil)
	req.Header.Set("Authorization", "Bearer "+signToken(t, priv, "acct_real"))
	rec := httptest.NewRecorder()
	gw.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	if sawQuery != "skills/sk_1.tar.gz" || sawAccount != "acct_real" {
		t.Fatalf("downstream asset_ref=%q account=%q", sawQuery, sawAccount)
	}
}

func TestMeLibraryDetailPassesThroughManifestFiles(t *testing.T) {
	gw, priv := newAssetizeGateway(t)
	const downstream = `{"asset_ref":"skills/fid-1/nail_pack.zip","title":"X",` +
		`"manifest":{"files":[{"path":"SKILL.md","bytes":1024,"sha256":"aaaa"},` +
		`{"path":"AGENTS.md","bytes":512,"sha256":"bbbb"}]}}`
	gw.transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "entitlement.local" || r.URL.Path != "/internal/assets" {
			t.Fatalf("unexpected downstream %s%s", r.URL.Host, r.URL.Path)
		}
		return jsonResponse(http.StatusOK, downstream), nil
	})
	req := httptest.NewRequest(http.MethodGet,
		"/me/library/detail?asset_ref=skills%2Ffid-1%2Fnail_pack.zip", nil)
	req.Header.Set("Authorization", "Bearer "+signToken(t, priv, "acct_real"))
	rec := httptest.NewRecorder()
	gw.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	var body struct {
		Manifest struct {
			Files []struct {
				Path   string `json:"path"`
				Bytes  int64  `json:"bytes"`
				SHA256 string `json:"sha256"`
			} `json:"files"`
		} `json:"manifest"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v body=%s", err, rec.Body.String())
	}
	if len(body.Manifest.Files) != 2 || body.Manifest.Files[0].Path != "SKILL.md" ||
		body.Manifest.Files[0].Bytes != 1024 {
		t.Fatalf("manifest.files did not pass through: %#v", body.Manifest.Files)
	}
}

func TestMeLibraryDetailRequiresAssetRef(t *testing.T) {
	gw, priv := newAssetizeGateway(t)
	gw.transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		t.Fatalf("downstream should not be called without asset_ref")
		return nil, nil
	})
	req := httptest.NewRequest(http.MethodGet, "/me/library/detail", nil)
	req.Header.Set("Authorization", "Bearer "+signToken(t, priv, "acct_real"))
	rec := httptest.NewRecorder()
	gw.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body=%s", rec.Code, rec.Body.String())
	}
}
