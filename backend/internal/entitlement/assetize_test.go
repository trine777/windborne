package entitlement

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

// postInternal / getInternal issue an internal-token request WITHOUT the
// doInternal success assertion, so negative (4xx) cases can be checked.
func postInternal(handler http.Handler, path string, body []byte) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body))
	req.Header.Set("X-Internal-Token", "secret")
	req.Header.Set("Content-Type", "application/json")
	handler.ServeHTTP(rec, req)
	return rec
}

func getInternal(handler http.Handler, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Header.Set("X-Internal-Token", "secret")
	handler.ServeHTTP(rec, req)
	return rec
}

func TestAssetizeGrantsEntitlementAndStoresDetail(t *testing.T) {
	env := newTestEnv(t)
	body := []byte(`{"account_id":"acct_1","asset_ref":"skills/parser.tar.gz",` +
		`"source_skill_id":"11111111-1111-4111-8111-111111111111",` +
		`"title":"解析器技能","summary":"把意图解析成结构","category":"skill",` +
		`"tags":["nlp","parser","parser"," "],"positioning":"载入自己的 agent 用"}`)

	resp := doInternal(t, env.mux, http.MethodPost, "/internal/assets/assetize", body)
	var detail assetDetailResponse
	decode(t, resp, &detail)
	if detail.Title != "解析器技能" || detail.Category != "skill" {
		t.Fatalf("detail = %#v", detail)
	}
	// Tags are trimmed + de-duped.
	if len(detail.Tags) != 2 {
		t.Fatalf("tags = %#v, want [nlp parser]", detail.Tags)
	}
	if got := countEvents(env.repo, "AssetGranted"); got != 1 {
		t.Fatalf("AssetGranted events = %d, want 1", got)
	}

	// Library list is enriched with the assetized form.
	list := doInternal(t, env.mux, http.MethodGet, "/internal/entitlements?account_id=acct_1", nil)
	var listBody struct {
		Items []libraryEntitlement `json:"items"`
	}
	decode(t, list, &listBody)
	if len(listBody.Items) != 1 || listBody.Items[0].Title != "解析器技能" {
		t.Fatalf("library items = %#v, want one enriched row", listBody.Items)
	}

	// Owner-scoped detail read.
	got := doInternal(t, env.mux, http.MethodGet,
		"/internal/assets?account_id=acct_1&asset_ref=skills/parser.tar.gz", nil)
	var detail2 assetDetailResponse
	decode(t, got, &detail2)
	if detail2.Title != "解析器技能" || detail2.GrantedAt.IsZero() {
		t.Fatalf("detail read = %#v", detail2)
	}
}

func TestAssetizeIsIdempotentAndEditable(t *testing.T) {
	env := newTestEnv(t)
	first := []byte(`{"account_id":"acct_1","asset_ref":"skills/x.tar.gz","title":"初版"}`)
	doInternal(t, env.mux, http.MethodPost, "/internal/assets/assetize", first)
	// Re-assetize edits the form; the grant is idempotent (no 2nd event).
	second := []byte(`{"account_id":"acct_1","asset_ref":"skills/x.tar.gz","title":"改版","summary":"补充"}`)
	resp := doInternal(t, env.mux, http.MethodPost, "/internal/assets/assetize", second)
	var detail assetDetailResponse
	decode(t, resp, &detail)
	if detail.Title != "改版" || detail.Summary != "补充" {
		t.Fatalf("detail = %#v, want edited form", detail)
	}
	if got := countEvents(env.repo, "AssetGranted"); got != 1 {
		t.Fatalf("AssetGranted events = %d, want 1 (idempotent grant)", got)
	}
}

func TestAssetizeRejectsBadInput(t *testing.T) {
	env := newTestEnv(t)
	cases := [][]byte{
		[]byte(`{"account_id":"acct_1","asset_ref":"skills/x.tar.gz"}`),                                 // missing title
		[]byte(`{"account_id":"acct_1","asset_ref":"skills/x.tar.gz","title":"t","category":"weapon"}`), // bad category
	}
	for i, body := range cases {
		rec := postInternal(env.mux, "/internal/assets/assetize", body)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("case %d status = %d, want 400; body=%s", i, rec.Code, rec.Body.String())
		}
	}
}

func TestAssetDetailRequiresEntitlement(t *testing.T) {
	env := newTestEnv(t)
	rec := getInternal(env.mux, "/internal/assets?account_id=acct_1&asset_ref=skills/unowned.tar.gz")
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403 AssetNotEntitled; body=%s", rec.Code, rec.Body.String())
	}
	var body map[string]map[string]any
	decode(t, rec, &body)
	if body["error"]["code"] != "AssetNotEntitled" {
		t.Fatalf("error code = %#v, want AssetNotEntitled", body["error"])
	}
}

func TestAssetDetailEntitledButNoFormReturnsMinimal(t *testing.T) {
	env := newTestEnv(t)
	doInternal(t, env.mux, http.MethodPost, "/internal/entitlements/grant",
		[]byte(`{"account_id":"acct_1","kind":"asset","ref":"asset_1"}`))
	resp := doInternal(t, env.mux, http.MethodGet, "/internal/assets?account_id=acct_1&asset_ref=asset_1", nil)
	var detail assetDetailResponse
	decode(t, resp, &detail)
	if detail.AssetRef != "asset_1" || detail.Title != "" || detail.GrantedAt.IsZero() {
		t.Fatalf("minimal detail = %#v", detail)
	}
}
