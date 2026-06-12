package nailforge

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/windborne/backend/internal/shared/httpapi"
)

func testMux(f *fixture) http.Handler {
	mux := http.NewServeMux()
	NewHandler(f.svc).Register(mux)
	return mux
}

func doJSON(t *testing.T, mux http.Handler, method, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func decodeBody[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var out T
	if err := json.NewDecoder(bytes.NewReader(rec.Body.Bytes())).Decode(&out); err != nil {
		t.Fatalf("decode response body %q: %v", rec.Body.String(), err)
	}
	return out
}

func postPhase(t *testing.T, mux http.Handler, forgeID string, phase PhaseInput) {
	t.Helper()
	raw, err := json.Marshal(phase)
	if err != nil {
		t.Fatalf("marshal phase: %v", err)
	}
	rec := doJSON(t, mux, http.MethodPost, "/internal/forge/"+forgeID+"/phase", string(raw), nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("phase %s/%s status = %d body = %s", phase.Node, phase.State, rec.Code, rec.Body.String())
	}
}

func postEngravePath(t *testing.T, mux http.Handler, forgeID string) {
	t.Helper()
	for i, rep := range []PhaseInput{
		{Phase: PhaseClarifying, Node: NodeMaterials, State: "ok", Flag: FlagMaterialsRetrieved},
		{Phase: PhaseClarifying, Node: NodeConfirm, State: "ok", Flag: FlagPlanConfirmed},
		{Phase: PhaseForging, Node: NodeFire, State: "ok", Flag: FlagForged},
		{Phase: PhaseAuditing, Node: NodeEarth, State: "ok", Flag: FlagAudited},
		{
			Phase: PhaseForging, Node: NodeEngrave, State: "ok", Flag: FlagEngraved,
			SkillPayload: &SkillPayload{
				Name:        "http forged skill",
				Version:     "1.2.3",
				Manifest:    map[string]any{"entry": "SKILL.md"},
				ArtifactRef: "skills/" + forgeID + "/bundle.json",
				DocStatus:   DocStatusPending,
				BundleState: BundleNailOnly,
			},
		},
	} {
		rep.PhaseSeq = i + 1
		postPhase(t, mux, forgeID, rep)
	}
}

func TestHandlerForgeToOwnerArtifactLifecycle(t *testing.T) {
	f := newFixture(t)
	mux := testMux(f)

	create := doJSON(t, mux, http.MethodPost, "/v1/forge",
		`{"intent_brief":"build a browser automation nail","materials_ref":"materials://deck"}`,
		map[string]string{"X-Account-Id": "acct_1", "Idempotency-Key": "forge-http-1"})
	if create.Code != http.StatusAccepted {
		t.Fatalf("create status = %d body = %s", create.Code, create.Body.String())
	}
	created := decodeBody[struct {
		ForgeID string `json:"forge_id"`
		Status  string `json:"status"`
	}](t, create)
	if created.ForgeID == "" || created.Status != StatusQueued {
		t.Fatalf("create body = %+v", created)
	}

	queued := doJSON(t, mux, http.MethodGet, "/v1/forge/"+created.ForgeID, "",
		map[string]string{"X-Account-Id": "acct_1"})
	if queued.Code != http.StatusOK {
		t.Fatalf("get queued status = %d body = %s", queued.Code, queued.Body.String())
	}
	view := decodeBody[JobView](t, queued)
	if view.Status != StatusQueued || view.Progress.ReforgeRound.Max != f.svc.cfg.MaxReforge+1 {
		t.Fatalf("queued view = %+v", view)
	}

	postEngravePath(t, mux, created.ForgeID)
	bill := doJSON(t, mux, http.MethodPost, "/internal/forge/"+created.ForgeID+"/billing",
		`{"action":"commit_free","idempotency_key":"bill-http-1"}`, nil)
	if bill.Code != http.StatusOK {
		t.Fatalf("billing status = %d body = %s", bill.Code, bill.Body.String())
	}
	billing := decodeBody[BillingView](t, bill)
	if billing.BillingState != BillingCommitted || billing.Kind != ReservationKindFree {
		t.Fatalf("billing view = %+v", billing)
	}

	done := doJSON(t, mux, http.MethodGet, "/v1/forge/"+created.ForgeID, "",
		map[string]string{"X-Account-Id": "acct_1"})
	doneView := decodeBody[JobView](t, done)
	if doneView.Status != StatusDone || doneView.SkillID == "" {
		t.Fatalf("done view = %+v", doneView)
	}

	acceptance := doJSON(t, mux, http.MethodPost, "/internal/forge/"+created.ForgeID+"/acceptance", `{}`, nil)
	if acceptance.Code != http.StatusOK {
		t.Fatalf("acceptance status = %d body = %s", acceptance.Code, acceptance.Body.String())
	}
	verdict := decodeBody[AcceptanceView](t, acceptance)
	if verdict.AcceptanceState != AcceptanceAccepted || len(verdict.MissingFlags) != 0 {
		t.Fatalf("acceptance verdict = %+v", verdict)
	}

	postPhase(t, mux, created.ForgeID, PhaseInput{
		Phase: PhaseDocumenting, Node: NodeWater, PhaseSeq: 6, State: "ok", Flag: FlagDocumented,
		SkillPayload: &SkillPayload{
			DocStatus:   DocStatusComplete,
			BundleState: BundleFull,
		},
	})

	skill, err := f.repo.GetSkill(context.Background(), doneView.SkillID)
	if err != nil {
		t.Fatalf("get skill: %v", err)
	}
	if skill.DocStatus != DocStatusComplete || skill.BundleState != BundleFull {
		t.Fatalf("water backfill did not upgrade skill: %+v", skill)
	}
	if got := f.repo.EventsOfType("DeliverableUpgraded"); len(got) != 1 {
		t.Fatalf("DeliverableUpgraded events = %d, want 1", len(got))
	}
	if err := f.store.Put(context.Background(), skill.ArtifactRef, []byte("nail bundle"), "application/json"); err != nil {
		t.Fatalf("put artifact: %v", err)
	}
	artifact := doJSON(t, mux, http.MethodGet, "/internal/skills/"+skill.ID+"/artifact-url", "",
		map[string]string{"X-Account-Id": "acct_1"})
	if artifact.Code != http.StatusOK {
		t.Fatalf("artifact status = %d body = %s", artifact.Code, artifact.Body.String())
	}
	signed := decodeBody[struct {
		SignedURL string `json:"signed_url"`
		ExpiresAt string `json:"expires_at"`
	}](t, artifact)
	if !strings.Contains(signed.SignedURL, skill.ArtifactRef) || signed.ExpiresAt == "" {
		t.Fatalf("signed response = %+v", signed)
	}

	foreign := doJSON(t, mux, http.MethodGet, "/internal/skills/"+skill.ID+"/artifact-url", "",
		map[string]string{"X-Account-Id": "acct_2"})
	if foreign.Code != http.StatusForbidden {
		t.Fatalf("foreign artifact status = %d body = %s", foreign.Code, foreign.Body.String())
	}
	errBody := decodeBody[httpapi.ErrorBody](t, foreign)
	if errBody.Error.Code != "SkillNotOwned" {
		t.Fatalf("foreign error = %+v", errBody.Error)
	}
}

func TestHandlerWorkerAndBillingRejectInvalidRequests(t *testing.T) {
	f := newFixture(t)
	mux := testMux(f)
	job := f.createQueued(t, "acct_1")

	invalidPhase := doJSON(t, mux, http.MethodPost, "/internal/forge/"+job.ID+"/phase",
		`{"phase":"forging","node":"unknown","phase_seq":1,"state":"ok"}`, nil)
	if invalidPhase.Code != http.StatusBadRequest {
		t.Fatalf("invalid phase status = %d body = %s", invalidPhase.Code, invalidPhase.Body.String())
	}
	if got := decodeBody[httpapi.ErrorBody](t, invalidPhase); got.Error.Code != "ValidationError" {
		t.Fatalf("invalid phase error = %+v", got.Error)
	}

	missingIdem := doJSON(t, mux, http.MethodPost, "/internal/forge/"+job.ID+"/billing",
		`{"action":"commit_free"}`, nil)
	if missingIdem.Code != http.StatusBadRequest {
		t.Fatalf("missing idem status = %d body = %s", missingIdem.Code, missingIdem.Body.String())
	}
	if got := decodeBody[httpapi.ErrorBody](t, missingIdem); got.Error.Code != "ValidationError" {
		t.Fatalf("missing idem error = %+v", got.Error)
	}

	wrongOwner := doJSON(t, mux, http.MethodGet, "/v1/forge/"+job.ID, "",
		map[string]string{"X-Account-Id": "acct_2"})
	if wrongOwner.Code != http.StatusNotFound {
		t.Fatalf("wrong owner status = %d body = %s", wrongOwner.Code, wrongOwner.Body.String())
	}
	if got := decodeBody[httpapi.ErrorBody](t, wrongOwner); got.Error.Code != "ErrNotFound" {
		t.Fatalf("wrong owner error = %+v", got.Error)
	}
}
