package entitlement

import (
	"context"
	"net/http"
	"testing"
)

// manifestJSON mirrors the forgeworker buildManifest shape: files[] with
// path/bytes/sha256 (mode/role optional). Only files[] is read.
const manifestJSON = `{
  "name": "解析器",
  "version": "1.0.0",
  "forge_id": "fid-1",
  "entry": "SKILL.md",
  "agent_context": "AGENTS.md",
  "files": [
    {"path": "SKILL.md", "bytes": 1024, "sha256": "aaaa"},
    {"path": "AGENTS.md", "bytes": 512, "sha256": "bbbb"},
    {"path": "README.md", "bytes": 256, "sha256": "cccc", "role": "doc"}
  ]
}`

// seedNailAsset grants an entitlement on a skills/<id>/nail_pack.zip asset
// and lands its manifest.json sibling object so the detail read can pull
// the real per-file listing.
func seedNailAsset(t *testing.T, env *testEnv, account, forgeID, manifest string) string {
	t.Helper()
	assetRef := "skills/" + forgeID + "/nail_pack.zip"
	doInternal(t, env.mux, http.MethodPost, "/internal/entitlements/grant",
		[]byte(`{"account_id":"`+account+`","kind":"asset","ref":"`+assetRef+`"}`))
	if err := env.store.Put(context.Background(), "skills/"+forgeID+"/manifest.json",
		[]byte(manifest), "application/json"); err != nil {
		t.Fatalf("seed manifest: %v", err)
	}
	return assetRef
}

func TestAssetDetailSurfacesManifestFiles(t *testing.T) {
	env := newTestEnv(t)
	assetRef := seedNailAsset(t, env, "acct_1", "fid-1", manifestJSON)

	resp := doInternal(t, env.mux, http.MethodGet,
		"/internal/assets?account_id=acct_1&asset_ref="+assetRef, nil)
	var detail assetDetailResponse
	decode(t, resp, &detail)

	if detail.Manifest == nil {
		t.Fatalf("manifest is nil; want files[] surfaced. detail=%#v", detail)
	}
	if len(detail.Manifest.Files) != 3 {
		t.Fatalf("files = %#v, want 3", detail.Manifest.Files)
	}
	first := detail.Manifest.Files[0]
	if first.Path != "SKILL.md" || first.Bytes != 1024 || first.SHA256 != "aaaa" {
		t.Fatalf("first file = %#v", first)
	}
	if detail.Manifest.Files[2].Role != "doc" {
		t.Fatalf("third file role = %q, want doc", detail.Manifest.Files[2].Role)
	}
}

func TestAssetDetailManifestRequiresEntitlement(t *testing.T) {
	env := newTestEnv(t)
	// Land a manifest object but never grant the entitlement: the read must
	// still 403 (manifest exposure never bypasses authorization).
	if err := env.store.Put(context.Background(), "skills/fid-x/manifest.json",
		[]byte(manifestJSON), "application/json"); err != nil {
		t.Fatalf("seed manifest: %v", err)
	}
	rec := getInternal(env.mux,
		"/internal/assets?account_id=acct_1&asset_ref=skills/fid-x/nail_pack.zip")
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403; body=%s", rec.Code, rec.Body.String())
	}
}

func TestAssetDetailNonNailAssetHasNoManifest(t *testing.T) {
	env := newTestEnv(t)
	// A purchased non-nail bundle: entitled, no nail_pack.zip suffix.
	doInternal(t, env.mux, http.MethodPost, "/internal/entitlements/grant",
		[]byte(`{"account_id":"acct_1","kind":"asset","ref":"asset_1"}`))
	resp := doInternal(t, env.mux, http.MethodGet,
		"/internal/assets?account_id=acct_1&asset_ref=asset_1", nil)
	var detail assetDetailResponse
	decode(t, resp, &detail)
	if detail.Manifest != nil {
		t.Fatalf("manifest = %#v, want nil for non-nail asset", detail.Manifest)
	}
}

func TestAssetDetailNailAssetMissingManifestObjectDegrades(t *testing.T) {
	env := newTestEnv(t)
	// Entitled nail pack but no manifest.json object landed (older pack /
	// object store gap): degrade to no files, never error.
	assetRef := "skills/fid-missing/nail_pack.zip"
	doInternal(t, env.mux, http.MethodPost, "/internal/entitlements/grant",
		[]byte(`{"account_id":"acct_1","kind":"asset","ref":"`+assetRef+`"}`))
	resp := doInternal(t, env.mux, http.MethodGet,
		"/internal/assets?account_id=acct_1&asset_ref="+assetRef, nil)
	var detail assetDetailResponse
	decode(t, resp, &detail)
	if detail.Manifest != nil {
		t.Fatalf("manifest = %#v, want nil when object is absent", detail.Manifest)
	}
}

func TestAssetDetailMalformedManifestDegrades(t *testing.T) {
	env := newTestEnv(t)
	assetRef := seedNailAsset(t, env, "acct_1", "fid-bad", "{not valid json")
	resp := doInternal(t, env.mux, http.MethodGet,
		"/internal/assets?account_id=acct_1&asset_ref="+assetRef, nil)
	var detail assetDetailResponse
	decode(t, resp, &detail)
	if detail.Manifest != nil {
		t.Fatalf("manifest = %#v, want nil on malformed json", detail.Manifest)
	}
}

func TestManifestObjectKey(t *testing.T) {
	cases := []struct {
		ref     string
		wantKey string
		wantOK  bool
	}{
		{"skills/fid-1/nail_pack.zip", "skills/fid-1/manifest.json", true},
		{"skills/a/b/nail_pack.zip", "skills/a/b/manifest.json", true},
		{"asset_1", "", false},
		{"skills/fid-1/other.zip", "", false},
		{"nail_pack.zip", "", false}, // no prefix slash: not a skills artifact
	}
	for _, c := range cases {
		gotKey, gotOK := manifestObjectKey(c.ref)
		if gotKey != c.wantKey || gotOK != c.wantOK {
			t.Fatalf("manifestObjectKey(%q) = (%q,%v), want (%q,%v)",
				c.ref, gotKey, gotOK, c.wantKey, c.wantOK)
		}
	}
}
