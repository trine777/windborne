package gateway

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestMeSkillDeleteProxiesToNailforge: DELETE /me/skills/{id} reaches
// nailforge DELETE /v1/skills/{id} with account_id forced to the JWT sub
// (forge-0010 §决策1, same trust boundary as rename).
func TestMeSkillDeleteProxiesToNailforge(t *testing.T) {
	gw, priv := newAssetizeGateway(t)
	var sawMethod, sawPath, sawAccount, sawHost string
	gw.transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		sawMethod = r.Method
		sawPath = r.URL.Path
		sawHost = r.URL.Host
		sawAccount = r.Header.Get("X-Account-Id")
		return jsonResponse(http.StatusNoContent, ""), nil
	})

	req := httptest.NewRequest(http.MethodDelete, "/me/skills/sk_1", nil)
	req.Header.Set("Authorization", "Bearer "+signToken(t, priv, "acct_real"))
	rec := httptest.NewRecorder()
	gw.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	if sawMethod != http.MethodDelete || sawHost != "nailforge.local" ||
		sawPath != "/v1/skills/sk_1" || sawAccount != "acct_real" {
		t.Fatalf("downstream method=%q host=%q path=%q account=%q",
			sawMethod, sawHost, sawPath, sawAccount)
	}
}

// TestMeLibraryDeleteProxiesToEntitlement: DELETE /me/library/detail?asset_ref=
// reaches entitlement DELETE /internal/assets, asset_ref preserved in query,
// account_id forced to the JWT sub (entitlement-0003 §决策2).
func TestMeLibraryDeleteProxiesToEntitlement(t *testing.T) {
	gw, priv := newAssetizeGateway(t)
	var sawMethod, sawPath, sawHost, sawAssetRef, sawAccount string
	gw.transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		sawMethod = r.Method
		sawPath = r.URL.Path
		sawHost = r.URL.Host
		sawAssetRef = r.URL.Query().Get("asset_ref")
		sawAccount = r.URL.Query().Get("account_id")
		return jsonResponse(http.StatusNoContent, ""), nil
	})

	req := httptest.NewRequest(http.MethodDelete,
		"/me/library/detail?asset_ref=skills%2Ffid-1%2Fnail_pack.zip", nil)
	req.Header.Set("Authorization", "Bearer "+signToken(t, priv, "acct_real"))
	rec := httptest.NewRecorder()
	gw.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	if sawMethod != http.MethodDelete || sawHost != "entitlement.local" ||
		sawPath != "/internal/assets" {
		t.Fatalf("downstream method=%q host=%q path=%q", sawMethod, sawHost, sawPath)
	}
	// asset_ref preserved (object-key '/' rides the query, not the path);
	// account_id forced to the JWT subject (client cannot spoof it).
	if sawAssetRef != "skills/fid-1/nail_pack.zip" || sawAccount != "acct_real" {
		t.Fatalf("downstream asset_ref=%q account=%q", sawAssetRef, sawAccount)
	}
}
