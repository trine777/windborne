package nailforge

// Order-loop tests (forge_order_loop_spec.md): flag completion fields,
// the pre-commit acceptance gate, the final acceptance verdict and the
// materials-yard retrieval surface.

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestPhaseFlagMergesIntoJob(t *testing.T) {
	f := newFixture(t)
	job := f.createQueued(t, "acct_1")

	if err := f.svc.ApplyPhase(context.Background(), job.ID, PhaseInput{
		Phase: PhaseClarifying, Node: NodeMaterials, PhaseSeq: 1, State: "ok",
		Flag: FlagMaterialsRetrieved, Summary: map[string]any{"hits": 2},
	}); err != nil {
		t.Fatalf("ApplyPhase: %v", err)
	}
	got, _ := f.repo.GetJob(context.Background(), job.ID)
	if !got.Flags[FlagMaterialsRetrieved] {
		t.Fatalf("flag not merged: %+v", got.Flags)
	}

	// state=error must NOT set the flag.
	if err := f.svc.ApplyPhase(context.Background(), job.ID, PhaseInput{
		Phase: PhaseClarifying, Node: NodeConfirm, PhaseSeq: 2, State: "error",
		Flag: FlagPlanConfirmed,
	}); err != nil {
		t.Fatalf("ApplyPhase error-state: %v", err)
	}
	got, _ = f.repo.GetJob(context.Background(), job.ID)
	if got.Flags[FlagPlanConfirmed] {
		t.Fatalf("error state must not set flag")
	}

	// Unknown flag is rejected (closed set).
	err := f.svc.ApplyPhase(context.Background(), job.ID, PhaseInput{
		Phase: PhaseForging, Node: NodeFire, PhaseSeq: 3, State: "ok", Flag: "bogus",
	})
	if err == nil {
		t.Fatalf("unknown flag must be rejected")
	}
}

func TestCommitBlockedUntilPreCommitFlagsComplete(t *testing.T) {
	f := newFixture(t)
	job := f.createQueued(t, "acct_1")

	// Engrave payload reported, but materials/confirm flags missing.
	if err := f.svc.ApplyPhase(context.Background(), job.ID, PhaseInput{
		Phase: PhaseForging, Node: NodeEngrave, PhaseSeq: 1, State: "ok",
		Flag: FlagEngraved,
		SkillPayload: &SkillPayload{
			Name: "p", Version: "1.0.0", Manifest: map[string]any{},
			ArtifactRef: "skills/" + job.ID + "/bundle.json",
		},
	}); err != nil {
		t.Fatalf("engrave phase: %v", err)
	}
	_, err := f.svc.Bill(context.Background(), job.ID, ActionCommitFree, "blocked-1")
	if err == nil || !strings.Contains(err.Error(), "completion flags missing") {
		t.Fatalf("commit must be blocked, err = %v", err)
	}
	if f.wallet.count("commit_free:") != 0 {
		t.Fatalf("wallet must not be touched when blocked: %v", f.wallet.calls)
	}

	// Complete the flags; commit goes through (fresh idempotency key --
	// the worker bumps the attempt group after a blocked commit).
	f.reportEngrave(t, job.ID)
	if _, err := f.svc.Bill(context.Background(), job.ID, ActionCommitFree, "blocked-2"); err != nil {
		t.Fatalf("commit after flags complete: %v", err)
	}
	got, _ := f.repo.GetJob(context.Background(), job.ID)
	if got.Status != StatusDone {
		t.Fatalf("status = %s", got.Status)
	}
}

func TestAcceptanceAcceptedWhenComplete(t *testing.T) {
	f := newFixture(t)
	job := f.createQueued(t, "acct_1")
	f.reportEngrave(t, job.ID)
	if _, err := f.svc.Bill(context.Background(), job.ID, ActionCommitFree, "acc-1"); err != nil {
		t.Fatalf("Bill: %v", err)
	}

	view, err := f.svc.Acceptance(context.Background(), job.ID)
	if err != nil {
		t.Fatalf("Acceptance: %v", err)
	}
	if view.AcceptanceState != AcceptanceAccepted || len(view.MissingFlags) != 0 {
		t.Fatalf("view = %+v", view)
	}
	got, _ := f.repo.GetJob(context.Background(), job.ID)
	if got.AcceptanceState != AcceptanceAccepted || !got.Flags[FlagAccepted] {
		t.Fatalf("job = %s flags=%v", got.AcceptanceState, got.Flags)
	}

	// Idempotent replay.
	again, err := f.svc.Acceptance(context.Background(), job.ID)
	if err != nil || again.AcceptanceState != AcceptanceAccepted {
		t.Fatalf("replay = %+v err=%v", again, err)
	}
}

func TestAcceptanceFailsWithMissingFlags(t *testing.T) {
	f := newFixture(t)
	job := f.createQueued(t, "acct_1")

	view, err := f.svc.Acceptance(context.Background(), job.ID)
	if err != nil {
		t.Fatalf("Acceptance: %v", err)
	}
	if view.AcceptanceState != AcceptanceFailed || len(view.MissingFlags) == 0 {
		t.Fatalf("view = %+v", view)
	}
	got, _ := f.repo.GetJob(context.Background(), job.ID)
	if got.AcceptanceState != AcceptanceFailed {
		t.Fatalf("acceptance_state = %s", got.AcceptanceState)
	}
	// Billing untouched by the failed acceptance (L3: no rollback here).
	if got.BillingState != BillingReserved {
		t.Fatalf("billing must be untouched, got %s", got.BillingState)
	}
}

func TestDocumentedFlagMergesAfterDone(t *testing.T) {
	f := newFixture(t)
	job := f.createQueued(t, "acct_1")
	f.reportEngrave(t, job.ID)
	if _, err := f.svc.Bill(context.Background(), job.ID, ActionCommitFree, "doc-1"); err != nil {
		t.Fatalf("Bill: %v", err)
	}
	// Water reports after the job is already done; the flag still merges.
	if err := f.svc.ApplyPhase(context.Background(), job.ID, PhaseInput{
		Phase: PhaseDocumenting, Node: NodeWater, PhaseSeq: 9, State: "ok",
		Flag: FlagDocumented,
	}); err != nil {
		t.Fatalf("water phase: %v", err)
	}
	got, _ := f.repo.GetJob(context.Background(), job.ID)
	if got.Status != StatusDone || !got.Flags[FlagDocumented] {
		t.Fatalf("status=%s flags=%v", got.Status, got.Flags)
	}
}

func TestMaterialsSearchAndIntake(t *testing.T) {
	f := newFixture(t)

	if _, err := f.svc.SearchMaterials(context.Background(), "  ", "", 5); err == nil {
		t.Fatalf("empty query must be rejected")
	}

	m, err := f.svc.OpsUpsertMaterial(context.Background(), Material{
		Source: "seed", ExternalID: "m-1", Title: "JSON parser checklist",
		Description: "How to structure a parser skill.",
		Content:     "Declare inputs, steps and acceptance criteria.",
	})
	if err != nil {
		t.Fatalf("OpsUpsertMaterial: %v", err)
	}
	if m.ID == "" {
		t.Fatalf("id not assigned")
	}

	// Dedup on (source, external_id): same key keeps the same id.
	again, err := f.svc.OpsUpsertMaterial(context.Background(), Material{
		Source: "seed", ExternalID: "m-1", Title: "JSON parser checklist v2",
	})
	if err != nil || again.ID != m.ID {
		t.Fatalf("dedup failed: %+v err=%v", again, err)
	}

	hits, err := f.svc.SearchMaterials(context.Background(), "parser checklist", "", 0)
	if err != nil {
		t.Fatalf("SearchMaterials: %v", err)
	}
	if len(hits) != 1 || hits[0].ID != m.ID {
		t.Fatalf("hits = %+v", hits)
	}

	if _, err := f.svc.OpsUpsertMaterial(context.Background(), Material{Source: "seed"}); err == nil {
		t.Fatalf("missing fields must be rejected")
	}

	page, err := f.svc.OpsListMaterials(context.Background(), nil, 10)
	if err != nil || len(page.Items) != 1 {
		t.Fatalf("list = %+v err=%v", page, err)
	}
	if page.Items[0].Content != "" {
		t.Fatalf("list view must omit full content")
	}
}

// TestMaterialsGovernanceFields covers the forge_order_loop_spec §8.4
// increment: category/ip_grade closed sets with defaults, and the IP
// boundary on the forge retrieval surface (internal_only ore never
// returned to the worker).
func TestMaterialsGovernanceFields(t *testing.T) {
	f := newFixture(t)

	m, err := f.svc.OpsUpsertMaterial(context.Background(), Material{
		Source: "seed", ExternalID: "g-1", Title: "untyped ore",
	})
	if err != nil || m.Category != MaterialCategoryGeneric || m.IPGrade != IPGradeCommercial {
		t.Fatalf("defaults not applied: %+v err=%v", m, err)
	}

	if _, err := f.svc.OpsUpsertMaterial(context.Background(), Material{
		Source: "seed", ExternalID: "g-2", Title: "bad category", Category: "folklore",
	}); err == nil {
		t.Fatalf("category outside the closed set must be rejected")
	}
	if _, err := f.svc.OpsUpsertMaterial(context.Background(), Material{
		Source: "seed", ExternalID: "g-3", Title: "bad grade", IPGrade: "secret",
	}); err == nil {
		t.Fatalf("ip_grade outside the closed set must be rejected")
	}

	if _, err := f.svc.OpsUpsertMaterial(context.Background(), Material{
		Source: "seed", ExternalID: "g-4", Title: "internal calibration ore",
		Description: "calibration notes", Content: "calibration judgment rules",
		Category: MaterialCategoryQualitySource, IPGrade: IPGradeInternalOnly,
	}); err != nil {
		t.Fatalf("internal_only intake: %v", err)
	}
	qs, err := f.svc.OpsUpsertMaterial(context.Background(), Material{
		Source: "seed", ExternalID: "g-5", Title: "commercial calibration ore",
		Description: "calibration notes", Content: "calibration judgment rules",
		Category: MaterialCategoryQualitySource, IPGrade: IPGradeCommercial,
	})
	if err != nil {
		t.Fatalf("commercial intake: %v", err)
	}

	hits, err := f.svc.SearchMaterials(context.Background(), "calibration", "", 10)
	if err != nil {
		t.Fatalf("SearchMaterials: %v", err)
	}
	if len(hits) != 1 || hits[0].ID != qs.ID {
		t.Fatalf("forge surface must only return commercial ore: %+v", hits)
	}
	if hits[0].Category != MaterialCategoryQualitySource || hits[0].Content == "" {
		t.Fatalf("hit must carry category and content: %+v", hits[0])
	}
}

// TestJobViewProgress pins the owner-facing progress digest derived from
// the forge_steps trace: current_node follows the latest callback
// (including `started` heartbeats), nodes_done collects ok completions in
// order with timestamps, reforge_round counts fire attempts against the
// MAX_REFORGE+1 ceiling and tokens_spent sums the per-step token reports.
func TestJobViewProgress(t *testing.T) {
	f := newFixture(t)
	job := f.createQueued(t, "acct_1")

	// Queued, no steps yet: empty progress shell.
	view, err := f.svc.Job(context.Background(), "acct_1", job.ID)
	if err != nil {
		t.Fatalf("Job: %v", err)
	}
	p := view.Progress
	if p.CurrentNode != "" || len(p.NodesDone) != 0 || p.UpdatedAt != nil ||
		p.TokensSpent != 0 || p.ReforgeRound.Round != 0 || p.ReforgeRound.Max != 3 {
		t.Fatalf("empty progress shell = %+v", p)
	}

	seq := 0
	apply := func(rep PhaseInput) {
		t.Helper()
		seq++
		rep.PhaseSeq = seq
		if err := f.svc.ApplyPhase(context.Background(), job.ID, rep); err != nil {
			t.Fatalf("%s/%s phase: %v", rep.Node, rep.State, err)
		}
		f.clock.Advance(time.Second)
	}
	tok := func(prompt, completion int) *TokenUsage {
		return &TokenUsage{PromptTokens: prompt, CompletionTokens: completion}
	}

	apply(PhaseInput{Phase: PhaseClarifying, Node: NodeWind, State: "started"})
	apply(PhaseInput{Phase: PhaseClarifying, Node: NodeWind, State: "ok", Tokens: tok(1000, 200)})
	apply(PhaseInput{Phase: PhaseClarifying, Node: NodeMaterials, State: "ok", Flag: FlagMaterialsRetrieved})
	// fire round 1 -> earth audit fails -> fire round 2 (reforge).
	apply(PhaseInput{Phase: PhaseForging, Node: NodeFire, State: "started"})
	apply(PhaseInput{Phase: PhaseForging, Node: NodeFire, State: "ok", Flag: FlagForged, Tokens: tok(2000, 500)})
	apply(PhaseInput{Phase: PhaseAuditing, Node: NodeEarth, State: "started"})
	apply(PhaseInput{Phase: PhaseAuditing, Node: NodeEarth, State: "ok", Tokens: tok(500, 100)})
	apply(PhaseInput{Phase: PhaseForging, Node: NodeFire, State: "started"})

	view, err = f.svc.Job(context.Background(), "acct_1", job.ID)
	if err != nil {
		t.Fatalf("Job: %v", err)
	}
	p = view.Progress
	if p.CurrentNode != NodeFire {
		t.Fatalf("current_node = %q, want fire (in-flight started heartbeat)", p.CurrentNode)
	}
	if p.ReforgeRound.Round != 2 || p.ReforgeRound.Max != 3 {
		t.Fatalf("reforge_round = %+v, want round 2 of max 3", p.ReforgeRound)
	}
	if p.TokensSpent != 1000+200+2000+500+500+100 {
		t.Fatalf("tokens_spent = %d", p.TokensSpent)
	}
	wantDone := []string{NodeWind, NodeMaterials, NodeFire, NodeEarth}
	if len(p.NodesDone) != len(wantDone) {
		t.Fatalf("nodes_done = %+v", p.NodesDone)
	}
	for i, want := range wantDone {
		if p.NodesDone[i].Node != want || p.NodesDone[i].At.IsZero() {
			t.Fatalf("nodes_done[%d] = %+v, want %s with timestamp", i, p.NodesDone[i], want)
		}
	}
	if p.UpdatedAt == nil || !p.UpdatedAt.After(p.NodesDone[0].At) {
		t.Fatalf("updated_at = %v, want the latest transition time", p.UpdatedAt)
	}
}

func TestAcceptanceUnknownJob(t *testing.T) {
	f := newFixture(t)
	if _, err := f.svc.Acceptance(context.Background(), NewUUID()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want not found", err)
	}
}
