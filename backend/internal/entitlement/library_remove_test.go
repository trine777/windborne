package entitlement

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// deleteInternal issues an internal-token DELETE WITHOUT the doInternal
// success assertion, so negative (4xx) cases can be checked.
func deleteInternal(handler http.Handler, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, path, nil)
	req.Header.Set("X-Internal-Token", "secret")
	handler.ServeHTTP(rec, req)
	return rec
}

// grantAsset is the shared library seed: an active asset entitlement the
// owner can then soft-remove.
func grantAsset(t *testing.T, env *testEnv, accountID, ref string) {
	t.Helper()
	doInternal(t, env.mux, http.MethodPost, "/internal/entitlements/grant",
		[]byte(`{"account_id":"`+accountID+`","kind":"asset","ref":"`+ref+`"}`))
}

func libraryRefs(t *testing.T, env *testEnv, accountID string) []string {
	t.Helper()
	rec := doInternal(t, env.mux, http.MethodGet, "/internal/entitlements?account_id="+accountID, nil)
	var body struct {
		Items []libraryEntitlement `json:"items"`
	}
	decode(t, rec, &body)
	refs := make([]string, 0, len(body.Items))
	for _, it := range body.Items {
		refs = append(refs, it.AssetRef)
	}
	return refs
}

func TestRemoveFromLibraryHidesEntryKeepingEntitlement(t *testing.T) {
	env := newTestEnv(t)
	grantAsset(t, env, "acct_1", "asset_1")

	// Pre-condition: the asset is in the library.
	if refs := libraryRefs(t, env, "acct_1"); len(refs) != 1 || refs[0] != "asset_1" {
		t.Fatalf("seed library = %#v, want [asset_1]", refs)
	}

	rec := doInternal(t, env.mux, http.MethodDelete,
		"/internal/assets?account_id=acct_1&asset_ref=asset_1", nil)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("remove status = %d, want 204; body=%s", rec.Code, rec.Body.String())
	}

	// The library list no longer shows it (decision 1: hidden from list).
	if refs := libraryRefs(t, env, "acct_1"); len(refs) != 0 {
		t.Fatalf("library after remove = %#v, want empty", refs)
	}

	// Decision 2: the entitlement is retained — ownership/download intact.
	// removed_at only hides from the list; Find (download/check path) still
	// returns an active grant.
	ent, ok, err := env.repo.Find(context.Background(), "acct_1", KindAsset, "asset_1")
	if err != nil || !ok {
		t.Fatalf("Find after remove: ok=%v err=%v (entitlement must survive)", ok, err)
	}
	if !ent.Active() {
		t.Fatalf("entitlement status = %q, want active (removal must not deactivate)", ent.Status)
	}
}

func TestRemoveFromLibraryIsIdempotent(t *testing.T) {
	env := newTestEnv(t)
	grantAsset(t, env, "acct_1", "asset_1")

	for i := 0; i < 2; i++ {
		rec := doInternal(t, env.mux, http.MethodDelete,
			"/internal/assets?account_id=acct_1&asset_ref=asset_1", nil)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("remove #%d status = %d, want 204 (idempotent); body=%s", i, rec.Code, rec.Body.String())
		}
	}
	if refs := libraryRefs(t, env, "acct_1"); len(refs) != 0 {
		t.Fatalf("library after double remove = %#v, want empty", refs)
	}
}

func TestRemoveFromLibraryRejectsNonOwner(t *testing.T) {
	env := newTestEnv(t)
	grantAsset(t, env, "acct_1", "asset_1")

	// acct_2 never held this asset → 403 AssetNotEntitled (no leak: an
	// unowned ref is indistinguishable from one already absent).
	rec := deleteInternal(env.mux, "/internal/assets?account_id=acct_2&asset_ref=asset_1")
	if rec.Code != http.StatusForbidden {
		t.Fatalf("non-owner remove status = %d, want 403; body=%s", rec.Code, rec.Body.String())
	}
	// acct_1's library is untouched.
	if refs := libraryRefs(t, env, "acct_1"); len(refs) != 1 {
		t.Fatalf("owner library after foreign remove = %#v, want intact", refs)
	}
}

func TestRegrantResetsRemovedAt(t *testing.T) {
	env := newTestEnv(t)
	grantAsset(t, env, "acct_1", "asset_1")
	doInternal(t, env.mux, http.MethodDelete, "/internal/assets?account_id=acct_1&asset_ref=asset_1", nil)
	if refs := libraryRefs(t, env, "acct_1"); len(refs) != 0 {
		t.Fatalf("library after remove = %#v, want empty", refs)
	}

	// Re-grant the same asset → removed_at reset → reappears in the library
	// (decision 2 recovery via re-grant/assetize).
	grantAsset(t, env, "acct_1", "asset_1")
	if refs := libraryRefs(t, env, "acct_1"); len(refs) != 1 || refs[0] != "asset_1" {
		t.Fatalf("library after re-grant = %#v, want [asset_1] restored", refs)
	}
	// Re-grant of an existing row emits no second AssetGranted event.
	if got := countEvents(env.repo, "AssetGranted"); got != 1 {
		t.Fatalf("AssetGranted events = %d, want 1 (idempotent grant)", got)
	}
}

func TestReassetizeResetsRemovedAt(t *testing.T) {
	env := newTestEnv(t)
	doInternal(t, env.mux, http.MethodPost, "/internal/assets/assetize",
		[]byte(`{"account_id":"acct_1","asset_ref":"asset_1","title":"原版"}`))
	doInternal(t, env.mux, http.MethodDelete, "/internal/assets?account_id=acct_1&asset_ref=asset_1", nil)
	if refs := libraryRefs(t, env, "acct_1"); len(refs) != 0 {
		t.Fatalf("library after remove = %#v, want empty", refs)
	}

	// Re-assetize un-hides the asset and edits the form.
	resp := doInternal(t, env.mux, http.MethodPost, "/internal/assets/assetize",
		[]byte(`{"account_id":"acct_1","asset_ref":"asset_1","title":"改版"}`))
	var detail assetDetailResponse
	decode(t, resp, &detail)
	if detail.Title != "改版" {
		t.Fatalf("detail title = %q, want 改版", detail.Title)
	}
	if refs := libraryRefs(t, env, "acct_1"); len(refs) != 1 || refs[0] != "asset_1" {
		t.Fatalf("library after re-assetize = %#v, want [asset_1] restored", refs)
	}
}

func TestRemoveFromLibraryValidatesInput(t *testing.T) {
	env := newTestEnv(t)
	// Missing asset_ref → 400 ValidationError.
	rec := deleteInternal(env.mux, "/internal/assets?account_id=acct_1")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("missing asset_ref status = %d, want 400; body=%s", rec.Code, rec.Body.String())
	}
}
