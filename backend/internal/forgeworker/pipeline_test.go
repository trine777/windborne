package forgeworker

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/windborne/backend/internal/shared/events"
	"github.com/windborne/backend/internal/shared/objectstore"
)

// fakeControl is the in-memory control plane double: it mimics the
// nailforge billing state machine and records every callback.
type fakeControl struct {
	mu sync.Mutex

	state  BillingState
	phases []PhaseReport
	bills  []string // action strings in call order

	phaseErr   error
	billingErr error

	materials    []MaterialHit
	materialsErr error
	searches     []string
	// targetedMaterials, when non-nil, is returned for category-filtered
	// searches (the auto-adjust gap-targeted lever, §8.3.2); a nil value
	// falls back to materials so existing doubles are unaffected.
	targetedMaterials []MaterialHit

	acceptCalls int
	acceptErr   error

	gapReports [][]MaterialGap
	gapErr     error
	intakes    []MaterialIntake
	intakeErr  error
	ticketSets []string // "id|status|fulfilledBy"

	attachments  []Attachment
	attachErr    error
	clarifyTurns []ClarifyTurn
	clarifyErr   error
	raised       [][]string // questions per RaiseClarify call
	raiseErr     error

	// Decomposition node doubles (forge_order_loop_spec §13.4).
	decompPlan     *DecompositionPlan // returned by Decomposition (resume)
	decompPlanErr  error
	decompResult   DecompositionResult // returned by RecordDecomposition
	decompErr      error
	recordedDecomp [][]DecompositionPackage // packages per RecordDecomposition call
}

func newFakeControl(kind string) *fakeControl {
	return &fakeControl{state: BillingState{State: "reserved", ReservationID: "res-1", Kind: kind}}
}

func (c *fakeControl) SearchMaterials(_ context.Context, query, category string, _ int) ([]MaterialHit, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if category != "" {
		query = category + ":" + query
	}
	c.searches = append(c.searches, query)
	if c.materialsErr != nil {
		return nil, c.materialsErr
	}
	if category != "" && c.targetedMaterials != nil {
		return c.targetedMaterials, nil
	}
	return c.materials, nil
}

func (c *fakeControl) ReportMaterialGaps(_ context.Context, _ string, gaps []MaterialGap) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.gapErr != nil {
		return c.gapErr
	}
	c.gapReports = append(c.gapReports, gaps)
	return nil
}

func (c *fakeControl) UpsertMaterial(_ context.Context, m MaterialIntake) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.intakeErr != nil {
		return "", c.intakeErr
	}
	c.intakes = append(c.intakes, m)
	return "mat-" + m.ExternalID, nil
}

func (c *fakeControl) SetMaterialRequestStatus(_ context.Context, id, status, fulfilledBy string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.ticketSets = append(c.ticketSets, id+"|"+status+"|"+fulfilledBy)
	return nil
}

// Acceptance mirrors the control-plane verdict: accepted iff every
// required flag was reported ok.
func (c *fakeControl) Acceptance(_ context.Context, _ string) (AcceptanceResult, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.acceptCalls++
	if c.acceptErr != nil {
		return AcceptanceResult{}, c.acceptErr
	}
	got := map[string]bool{}
	for _, p := range c.phases {
		if p.State == "ok" && p.Flag != "" {
			got[p.Flag] = true
		}
	}
	var missing []string
	for _, want := range []string{FlagMaterialsRetrieved, FlagPlanConfirmed, FlagForged, FlagAudited, FlagEngraved} {
		if !got[want] {
			missing = append(missing, want)
		}
	}
	if len(missing) > 0 {
		return AcceptanceResult{AcceptanceState: "failed", MissingFlags: missing}, nil
	}
	return AcceptanceResult{AcceptanceState: "accepted"}, nil
}

func (c *fakeControl) ReportPhase(_ context.Context, _ string, report PhaseReport) error {
	if c.phaseErr != nil {
		return c.phaseErr
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.phases = append(c.phases, report)
	return nil
}

func (c *fakeControl) Billing(_ context.Context, _ string, action, _ string) (BillingState, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.bills = append(c.bills, action)
	if c.billingErr != nil {
		return BillingState{}, c.billingErr
	}
	switch action {
	case "commit", "commit_free":
		c.state.State = "committed"
	case "release", "release_free":
		c.state.State = "released"
	}
	return c.state, nil
}

func (c *fakeControl) BillingState(_ context.Context, _ string) (BillingState, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.state, nil
}

func (c *fakeControl) Attachments(_ context.Context, _ string) ([]Attachment, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.attachErr != nil {
		return nil, c.attachErr
	}
	return c.attachments, nil
}

func (c *fakeControl) RaiseClarify(_ context.Context, _ string, questions []string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.raiseErr != nil {
		return c.raiseErr
	}
	c.raised = append(c.raised, questions)
	return nil
}

func (c *fakeControl) ClarifyTurns(_ context.Context, _ string) ([]ClarifyTurn, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.clarifyErr != nil {
		return nil, c.clarifyErr
	}
	return c.clarifyTurns, nil
}

func (c *fakeControl) RecordDecomposition(_ context.Context, _ string, packages []DecompositionPackage) (DecompositionResult, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.recordedDecomp = append(c.recordedDecomp, packages)
	if c.decompErr != nil {
		return DecompositionResult{}, c.decompErr
	}
	return c.decompResult, nil
}

func (c *fakeControl) Decomposition(_ context.Context, _ string) (*DecompositionPlan, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.decompPlanErr != nil {
		return nil, c.decompPlanErr
	}
	return c.decompPlan, nil
}

func (c *fakeControl) nodes() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []string
	for _, p := range c.phases {
		out = append(out, p.Node+"/"+p.State)
	}
	return out
}

func (c *fakeControl) terminalFail() *PhaseReport {
	c.mu.Lock()
	defer c.mu.Unlock()
	for i := range c.phases {
		if c.phases[i].Terminal && c.phases[i].Phase == "failed" {
			return &c.phases[i]
		}
	}
	return nil
}

// recordingLLM captures the system message of every chat request.
type recordingLLM struct {
	inner   DeepSeekClient
	mu      sync.Mutex
	systems []string
}

func (r *recordingLLM) ChatCompletion(ctx context.Context, req ChatRequest) (ChatResponse, error) {
	r.mu.Lock()
	if len(req.Messages) > 0 && req.Messages[0].Role == "system" {
		r.systems = append(r.systems, req.Messages[0].Content)
	}
	r.mu.Unlock()
	return r.inner.ChatCompletion(ctx, req)
}

type countingLLM struct {
	inner DeepSeekClient
	mu    sync.Mutex
	calls int
}

func (c *countingLLM) ChatCompletion(ctx context.Context, req ChatRequest) (ChatResponse, error) {
	c.mu.Lock()
	c.calls++
	c.mu.Unlock()
	return c.inner.ChatCompletion(ctx, req)
}

// testTier0 is a small fake Tier0 (no full text in unit tests). It
// deliberately CONTAINS the domain words wind/fire/earth/water -- the real
// theory text mentions such words too -- so every pipeline test doubles as
// a regression test that mock domain routing keys on the "phase=<node>"
// marker of the action suffix, never on bare words in the shared prefix.
var testTier0 = Tier0{
	System: "TIER0-FAKE: atomic axioms block; sop manual block. " +
		"Decoy domain words as in real theory text: wind fire earth water.",
	Chars: 116, Source: "test",
}

func newTestPipeline(control ControlPlane, llm DeepSeekClient) (*Pipeline, *objectstore.Memory) {
	store := objectstore.NewMemory()
	return &Pipeline{
		LLM:     llm,
		Control: control,
		Store:   store,
		Metrics: NewMetrics(nil),
		Logger:  slog.New(slog.DiscardHandler),
		Tier0:   testTier0,
		Cfg: PipelineConfig{
			Model:                "deepseek-mock",
			AtomMaxTokens:        4096,
			ForgeTokenBudget:     60000,
			FreeForgeTokenBudget: 30000,
			MaxReforge:           2,
		},
	}, store
}

func testJob() events.ForgeJobMessage {
	return events.ForgeJobMessage{
		ForgeID: "forge-1", AccountID: "acct-1", IntentBrief: "build a parser skill",
	}
}

func TestPipelineSuccessPath(t *testing.T) {
	control := newFakeControl("paid")
	pipe, store := newTestPipeline(control, &MockDeepSeek{})
	// Match the production default so the deterministic mock must remain
	// compatible with the theory-conformance lint.
	pipe.Cfg.GranularityLintEnabled = true

	if err := pipe.Run(context.Background(), testJob()); err != nil {
		t.Fatalf("Run: %v", err)
	}

	if got := control.bills; len(got) != 1 || got[0] != "commit" {
		t.Fatalf("billing actions = %v, want [commit]", got)
	}
	trace := strings.Join(control.nodes(), ",")
	for _, want := range []string{"wind/started", "wind/ok", "reserve/ok", "fire/ok", "earth/ok", "engrave/ok", "water/ok"} {
		if !strings.Contains(trace, want) {
			t.Fatalf("trace missing %s: %s", want, trace)
		}
	}

	// Engrave reported the skill payload with the deterministic artifact key.
	var engrave *PhaseReport
	for i := range control.phases {
		if control.phases[i].Node == "engrave" {
			engrave = &control.phases[i]
		}
	}
	if engrave == nil || engrave.SkillPayload == nil {
		t.Fatalf("engrave payload missing")
	}
	if engrave.SkillPayload.ArtifactRef != "skills/forge-1/nail_pack.zip" {
		t.Fatalf("artifact_ref = %s", engrave.SkillPayload.ArtifactRef)
	}
	// Package form (§11): per-file objects + Go-owned manifest + zip.
	for _, key := range []string{"skills/forge-1/nail_pack.zip", "skills/forge-1/manifest.json",
		"skills/forge-1/SKILL.md", "skills/forge-1/AGENTS.md", "skills/forge-1/README.md"} {
		exists, err := store.Head(context.Background(), key)
		if err != nil || !exists {
			t.Fatalf("object %s missing (err=%v)", key, err)
		}
	}
	// The delivery zip carries manifest + mandatory files + README.
	zipBytes, _ := store.Get("skills/forge-1/nail_pack.zip")
	members := zipMembers(t, zipBytes)
	for _, want := range []string{"manifest.json", "SKILL.md", "AGENTS.md", "README.md"} {
		if !members[want] {
			t.Fatalf("zip missing %s (members=%v)", want, members)
		}
	}

	// Water upgraded the bundle and the manifest gained README.md.
	last := control.phases[len(control.phases)-1]
	if last.Node != "water" || last.SkillPayload == nil || last.SkillPayload.BundleState != "full" {
		t.Fatalf("water upgrade missing: %+v", last)
	}
	if !manifestListsPath(last.SkillPayload.Manifest, "README.md") {
		t.Fatalf("water manifest missing README.md: %+v", last.SkillPayload.Manifest)
	}

	// Phase seq is strictly increasing.
	prev := 0
	for _, p := range control.phases {
		if p.PhaseSeq <= prev {
			t.Fatalf("phase_seq not increasing: %+v", control.phases)
		}
		prev = p.PhaseSeq
	}
}

// TestPipelineSystemPromptsCarryTier0 pins the FORGE_RUNTIME §3.1 contract:
// every LLM call's system prompt starts with the byte-stable Tier0 block
// (the DeepSeek prompt-cache prefix), with the per-domain action appended
// after it.
func TestPipelineSystemPromptsCarryTier0(t *testing.T) {
	control := newFakeControl("paid")
	rec := &recordingLLM{inner: &MockDeepSeek{}}
	pipe, _ := newTestPipeline(control, rec)

	if err := pipe.Run(context.Background(), testJob()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(rec.systems) < 5 { // wind, confirm, fire, earth, water
		t.Fatalf("expected >=5 LLM calls, got %d", len(rec.systems))
	}
	prefix := testTier0.System + "\n\n"
	for i, sys := range rec.systems {
		if !strings.HasPrefix(sys, prefix) {
			t.Fatalf("call %d system does not start with Tier0: %q", i, sys[:min(len(sys), 80)])
		}
		if len(sys) <= len(prefix) {
			t.Fatalf("call %d has no domain action after Tier0", i)
		}
	}

	// Nail output contract pins: fire demands the self-contained nail form
	// (symbol legend etc.), earth audits it. Locate by phase marker so the
	// pin survives pipeline-order changes.
	systemFor := func(phase string) string {
		for _, sys := range rec.systems {
			if strings.Contains(sys, "phase="+phase) {
				return sys
			}
		}
		t.Fatalf("no system prompt for phase=%s", phase)
		return ""
	}
	fireSys, earthSys := systemFor("fire"), systemFor("earth")
	for _, want := range []string{"Symbol & Term Legend", "Intent & Scope", "Acceptance Criteria", "Failure Handling"} {
		if !strings.Contains(fireSys, want) {
			t.Fatalf("fire system missing nail contract section %q", want)
		}
	}
	if !strings.Contains(earthSys, "self-contained") || !strings.Contains(earthSys, "legend") {
		t.Fatalf("earth system missing self-contained audit criterion")
	}
}

func TestPipelinePhaseFailureReleasesBilling(t *testing.T) {
	control := newFakeControl("free")
	llm := &MockDeepSeek{FailIf: func(req ChatRequest) error {
		if ContainsPhase(req, "fire") {
			return errors.New("deepseek down")
		}
		return nil
	}}
	pipe, _ := newTestPipeline(control, llm)

	if err := pipe.Run(context.Background(), testJob()); err != nil {
		t.Fatalf("Run must conclude (ack) on phase failure: %v", err)
	}
	if got := control.bills; len(got) != 1 || got[0] != "release_free" {
		t.Fatalf("billing = %v, want [release_free]", got)
	}
	fail := control.terminalFail()
	if fail == nil || fail.Node != "fail_release" || fail.FailReason != "fire_failed" {
		t.Fatalf("terminal fail report = %+v", fail)
	}
}

func TestPipelineL1TokenGate(t *testing.T) {
	control := newFakeControl("paid")
	pipe, _ := newTestPipeline(control, &MockDeepSeek{})
	pipe.Cfg.ForgeTokenBudget = 10 // first LLM call blows the budget

	if err := pipe.Run(context.Background(), testJob()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got := control.bills; len(got) != 1 || got[0] != "release" {
		t.Fatalf("billing = %v, want [release]", got)
	}
	fail := control.terminalFail()
	if fail == nil || fail.FailReason != "token_budget_exceeded" {
		t.Fatalf("fail report = %+v", fail)
	}
}

func TestPipelineAuditRetryThenPass(t *testing.T) {
	control := newFakeControl("paid")
	llm := &countingLLM{inner: &MockDeepSeek{AuditFailFirst: 1}}
	pipe, _ := newTestPipeline(control, llm)

	if err := pipe.Run(context.Background(), testJob()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	trace := strings.Join(control.nodes(), ",")
	if strings.Count(trace, "fire/ok") != 2 || strings.Count(trace, "earth/ok") != 2 {
		t.Fatalf("expected one reforge round, trace = %s", trace)
	}
	if got := control.bills; len(got) != 1 || got[0] != "commit" {
		t.Fatalf("billing = %v", got)
	}
}

// capturingLLM records full requests for prompt-content assertions.
type capturingLLM struct {
	inner DeepSeekClient
	mu    sync.Mutex
	reqs  []ChatRequest
}

func (c *capturingLLM) ChatCompletion(ctx context.Context, req ChatRequest) (ChatResponse, error) {
	c.mu.Lock()
	c.reqs = append(c.reqs, req)
	c.mu.Unlock()
	return c.inner.ChatCompletion(ctx, req)
}

// R5: "earth 审查不过带 critique 回炼" -- the audit critique must reach the
// next fire attempt (in the user turn; the system prefix stays cache-stable)
// and the earth step summary must record it for ops triage.
func TestPipelineReforgeFeedsCritiqueToFire(t *testing.T) {
	control := newFakeControl("paid")
	llm := &capturingLLM{inner: &MockDeepSeek{AuditFailFirst: 1}}
	pipe, _ := newTestPipeline(control, llm)

	if err := pipe.Run(context.Background(), testJob()); err != nil {
		t.Fatalf("Run: %v", err)
	}

	llm.mu.Lock()
	var fires []ChatRequest
	for _, req := range llm.reqs {
		if ContainsPhase(req, "fire") {
			fires = append(fires, req)
		}
	}
	llm.mu.Unlock()
	if len(fires) != 2 {
		t.Fatalf("fire calls = %d, want 2", len(fires))
	}
	if u := fires[0].Messages[1].Content; strings.Contains(u, "audit critique") {
		t.Fatalf("first fire attempt must carry no critique: %s", u)
	}
	if u := fires[1].Messages[1].Content; !strings.Contains(u, "mock critique") {
		t.Fatalf("reforge fire attempt missing the audit critique: %s", u)
	}

	control.mu.Lock()
	defer control.mu.Unlock()
	found := false
	for _, p := range control.phases {
		if p.Node == "earth" && p.State == "ok" && p.Summary != nil {
			if c, ok := p.Summary["critique"].(string); ok && strings.Contains(c, "mock critique") {
				found = true
			}
		}
	}
	if !found {
		t.Fatal("failed earth step summary missing critique excerpt")
	}
}

func TestAuditVerdictParsing(t *testing.T) {
	cases := []struct {
		name     string
		in       string
		pass     bool
		critique string
	}{
		{"plain pass", `{"audit_verdict":{"passed":true}}`, true, ""},
		{"fail with nested critique", `{"audit_verdict":{"passed":false,"critique":"missing legend"}}`, false, "missing legend"},
		{"fail with top-level critique", `{"audit_verdict":{"passed":false},"critique":"bare symbols"}`, false, "bare symbols"},
		{"fenced json", "```json\n{\"audit_verdict\":{\"passed\":false,\"critique\":\"no acceptance section\"}}\n```", false, "no acceptance section"},
	}
	for _, tc := range cases {
		pass, critique, err := auditVerdict(tc.in)
		if err != nil || pass != tc.pass || critique != tc.critique {
			t.Fatalf("%s: got (%v,%q,%v), want (%v,%q,nil)", tc.name, pass, critique, err, tc.pass, tc.critique)
		}
	}
	if _, err := parsePlanVerdict("```json\n{\"plan_verdict\":{\"confirmed\":true}}\n```"); err == nil {
		t.Fatal("parsePlanVerdict must reject a missing materials_sufficient field")
	}
	for _, invalid := range []string{"looks good overall", "AUDIT_FAIL: broken", "", `{}`, `{"audit_verdict":{}}`} {
		if _, _, err := auditVerdict(invalid); err == nil {
			t.Fatalf("invalid earth verdict unexpectedly passed: %q", invalid)
		}
	}
}

func TestParsePlanVerdictRouting(t *testing.T) {
	cases := []struct {
		name       string
		in         string
		confirmed  bool
		sufficient bool
		missing    int
	}{
		{"full verdict", `{"plan_verdict":{"confirmed":true,"materials_sufficient":true,"missing_materials":[]}}`, true, true, 0},
		{"insufficient with gaps", `{"plan_verdict":{"confirmed":true,"materials_sufficient":false,"missing_materials":["caliber rules","domain refs"]}}`, true, false, 2},
	}
	for _, tc := range cases {
		v, err := parsePlanVerdict(tc.in)
		if err != nil {
			t.Fatalf("%s: parse error: %v", tc.name, err)
		}
		if v.Confirmed != tc.confirmed || v.MaterialsSufficient != tc.sufficient || len(v.MissingMaterials) != tc.missing {
			t.Fatalf("%s: got %+v", tc.name, v)
		}
	}
	for _, invalid := range []string{"all good", "", `{}`, `{"plan_verdict":{"confirmed":true}}`} {
		if _, err := parsePlanVerdict(invalid); err == nil {
			t.Fatalf("invalid confirm verdict unexpectedly passed: %q", invalid)
		}
	}
}

func TestPipelineAuditExhaustedEscalatesToAbort(t *testing.T) {
	control := newFakeControl("paid")
	pipe, _ := newTestPipeline(control, &MockDeepSeek{AuditFailFirst: 100})
	pipe.Cfg.MaxReforge = 1

	if err := pipe.Run(context.Background(), testJob()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	trace := strings.Join(control.nodes(), ",")
	if !strings.Contains(trace, "escalate/ok") {
		t.Fatalf("escalate node missing: %s", trace)
	}
	if got := control.bills; len(got) != 1 || got[0] != "release" {
		t.Fatalf("billing = %v", got)
	}
	fail := control.terminalFail()
	if fail == nil || fail.FailReason != "escalate_abort" {
		t.Fatalf("fail report = %+v", fail)
	}
	if fail.Summary["failed_node"] != "earth" {
		t.Fatalf("failed_node = %v, want earth for an audit rejection", fail.Summary["failed_node"])
	}
	// A-2: the terminal fail report carries the last earth critique so the
	// owner sees WHY the forge aborted, not just the closed-set reason.
	detail, _ := fail.Summary["detail"].(string)
	if !strings.Contains(detail, "mock critique") {
		t.Fatalf("fail detail missing last critique: %q (summary=%+v)", detail, fail.Summary)
	}
	// The escalate node surfaces the same critique for the ops trace.
	var escalate *PhaseReport
	for i := range control.phases {
		if control.phases[i].Node == "escalate" {
			escalate = &control.phases[i]
		}
	}
	if escalate == nil {
		t.Fatalf("escalate report missing")
	}
	if lc, _ := escalate.Summary["last_critique"].(string); !strings.Contains(lc, "mock critique") {
		t.Fatalf("escalate last_critique missing: %+v", escalate.Summary)
	}
}

func TestLatestCritiqueSurfacesFinalDistinctFailure(t *testing.T) {
	history := appendCritiqueHistory(nil, "first structural failure")
	history = appendCritiqueHistory(history, "final A5 semantic failure")
	if got := latestCritique(history, "fallback"); got != "final A5 semantic failure" {
		t.Fatalf("latest critique = %q", got)
	}
	if got := latestCritique(nil, " fallback only "); got != "fallback only" {
		t.Fatalf("fallback critique = %q", got)
	}
}

func TestPipelineRedeliveryRecovery(t *testing.T) {
	for _, state := range []string{"committed", "released", "none"} {
		control := newFakeControl("paid")
		control.state.State = state
		llm := &countingLLM{inner: &MockDeepSeek{}}
		pipe, _ := newTestPipeline(control, llm)

		if err := pipe.Run(context.Background(), testJob()); err != nil {
			t.Fatalf("state=%s Run: %v", state, err)
		}
		if llm.calls != 0 {
			t.Fatalf("state=%s: redelivery must not call the LLM (calls=%d)", state, llm.calls)
		}
		if len(control.bills) != 0 {
			t.Fatalf("state=%s: redelivery must not re-bill (%v)", state, control.bills)
		}
	}
}

func TestPipelineCommitNotHeldButCommittedIsRecovered(t *testing.T) {
	control := newFakeControl("paid")
	control.billingErr = ErrBillingNotHeld
	// Billing rejects, but billing-state says committed: a previous
	// delivery's commit landed; the pipeline must conclude without error.
	control.state.State = "committed"
	pipe, _ := newTestPipeline(control, &MockDeepSeek{})
	// Preflight reads committed -> short-circuits; force the reserved path
	// by flipping state after preflight is not possible here, so emulate:
	// preflight sees reserved, commit sees not_held + committed truth.
	control.state.State = "reserved"
	flipped := false
	pipe.Control = controlFunc{
		report: control.ReportPhase,
		bill: func(ctx context.Context, forgeID, action, key string) (BillingState, error) {
			flipped = true
			return BillingState{}, ErrBillingNotHeld
		},
		state: func(ctx context.Context, forgeID string) (BillingState, error) {
			if flipped {
				return BillingState{State: "committed", Kind: "paid"}, nil
			}
			return BillingState{State: "reserved", ReservationID: "res-1", Kind: "paid"}, nil
		},
	}

	if err := pipe.Run(context.Background(), testJob()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	trace := strings.Join(control.nodes(), ",")
	if !strings.Contains(trace, "engrave/ok") {
		t.Fatalf("engrave must still be reported after commit recovery: %s", trace)
	}
}

// ---- order-loop tests (forge_order_loop_spec.md) ----

func (c *fakeControl) flags() map[string]bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := map[string]bool{}
	for _, p := range c.phases {
		if p.State == "ok" && p.Flag != "" {
			out[p.Flag] = true
		}
	}
	return out
}

func TestPipelineReportsFlagsAndAcceptance(t *testing.T) {
	control := newFakeControl("paid")
	control.materials = []MaterialHit{{ID: "m1", Source: "seed", Title: "parser ore", Excerpt: "how to parse"}}
	pipe, _ := newTestPipeline(control, &MockDeepSeek{})

	if err := pipe.Run(context.Background(), testJob()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	flags := control.flags()
	for _, want := range []string{FlagMaterialsRetrieved, FlagPlanConfirmed, FlagForged, FlagAudited, FlagEngraved, FlagDocumented} {
		if !flags[want] {
			t.Fatalf("flag %s not reported (flags=%v)", want, flags)
		}
	}
	trace := strings.Join(control.nodes(), ",")
	for _, want := range []string{"materials/ok", "confirm/started", "confirm/ok"} {
		if !strings.Contains(trace, want) {
			t.Fatalf("trace missing %s: %s", want, trace)
		}
	}
	if control.acceptCalls != 1 {
		t.Fatalf("acceptance calls = %d, want 1", control.acceptCalls)
	}
	if len(control.searches) != 1 || !strings.Contains(control.searches[0], "parser") {
		t.Fatalf("materials searches = %v", control.searches)
	}
}

func TestPipelinePlanRejectedReleasesBeforeFire(t *testing.T) {
	control := newFakeControl("paid")
	llm := &countingLLM{inner: &MockDeepSeek{PlanRejectFirst: 100}}
	pipe, _ := newTestPipeline(control, llm)

	if err := pipe.Run(context.Background(), testJob()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got := control.bills; len(got) != 1 || got[0] != "release" {
		t.Fatalf("billing = %v, want [release]", got)
	}
	fail := control.terminalFail()
	if fail == nil || fail.FailReason != "plan_rejected" {
		t.Fatalf("terminal fail = %+v", fail)
	}
	trace := strings.Join(control.nodes(), ",")
	if strings.Contains(trace, "fire/") {
		t.Fatalf("fire must not run after plan rejection: %s", trace)
	}
	if llm.calls != 2 { // wind + confirm only
		t.Fatalf("llm calls = %d, want 2", llm.calls)
	}
	if flags := control.flags(); flags[FlagPlanConfirmed] {
		t.Fatalf("plan_confirmed must not be set on rejection")
	}
}

func TestPipelineMaterialsErrorRequestsRedelivery(t *testing.T) {
	control := newFakeControl("paid")
	control.materialsErr = errors.New("materials yard down")
	pipe, _ := newTestPipeline(control, &MockDeepSeek{})

	if err := pipe.Run(context.Background(), testJob()); err == nil {
		t.Fatalf("materials retrieval error must request redelivery")
	}
	if len(control.bills) != 0 {
		t.Fatalf("no billing action on redelivery path: %v", control.bills)
	}
}

func TestPipelineZeroHitsStillSetsMaterialsFlag(t *testing.T) {
	control := newFakeControl("paid")
	pipe, _ := newTestPipeline(control, &MockDeepSeek{}) // no materials seeded

	if err := pipe.Run(context.Background(), testJob()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if flags := control.flags(); !flags[FlagMaterialsRetrieved] {
		t.Fatalf("zero hits still counts as retrieved (searched the yard)")
	}
}

func TestPipelineAcceptanceRunsOnDegradedWater(t *testing.T) {
	control := newFakeControl("paid")
	llm := &MockDeepSeek{FailIf: func(req ChatRequest) error {
		if ContainsPhase(req, "water") {
			return errors.New("water down")
		}
		return nil
	}}
	pipe, _ := newTestPipeline(control, llm)

	if err := pipe.Run(context.Background(), testJob()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	// Degraded delivery: commit happened, doc flag absent, acceptance ran.
	if got := control.bills; len(got) != 1 || got[0] != "commit" {
		t.Fatalf("billing = %v", got)
	}
	if control.acceptCalls != 1 {
		t.Fatalf("acceptance must run on the degraded path (calls=%d)", control.acceptCalls)
	}
	if flags := control.flags(); flags[FlagDocumented] {
		t.Fatalf("documented must be absent when water failed")
	}
}

// ---- transformer-paradigm tests (forge_order_loop_spec §8) ----

// fullRecordingLLM captures every chat request (system + user turns).
type fullRecordingLLM struct {
	inner    DeepSeekClient
	mu       sync.Mutex
	requests []ChatRequest
}

func (r *fullRecordingLLM) ChatCompletion(ctx context.Context, req ChatRequest) (ChatResponse, error) {
	r.mu.Lock()
	r.requests = append(r.requests, req)
	r.mu.Unlock()
	return r.inner.ChatCompletion(ctx, req)
}

func (r *fullRecordingLLM) requestFor(t *testing.T, phase string) ChatRequest {
	t.Helper()
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, req := range r.requests {
		if ContainsPhase(req, phase) {
			return req
		}
	}
	t.Fatalf("no request for phase=%s", phase)
	return ChatRequest{}
}

// TestPipelineInsufficientMaterialsRejectsBeforeFire covers the re-ore
// path (§8.3): the confirm supervisor's materials_sufficient=false routing
// verdict makes Go release with 0 charged, surface the missing-ore list,
// and never enter fire.
func TestPipelineInsufficientMaterialsRejectsBeforeFire(t *testing.T) {
	control := newFakeControl("paid")
	llm := &countingLLM{inner: &MockDeepSeek{InsufficientFirst: 100}}
	pipe, _ := newTestPipeline(control, llm)

	if err := pipe.Run(context.Background(), testJob()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got := control.bills; len(got) != 1 || got[0] != "release" {
		t.Fatalf("billing = %v, want [release]", got)
	}
	fail := control.terminalFail()
	if fail == nil || fail.FailReason != "insufficient_materials" {
		t.Fatalf("terminal fail = %+v", fail)
	}
	if cause, _ := fail.Summary["cause"].(string); !strings.Contains(cause, "mock missing ore") {
		t.Fatalf("fail cause must carry the missing-ore list: %v", fail.Summary)
	}
	trace := strings.Join(control.nodes(), ",")
	if strings.Contains(trace, "fire/") {
		t.Fatalf("fire must not run on insufficient ore: %s", trace)
	}
	if llm.calls != 2 { // wind + confirm only
		t.Fatalf("llm calls = %d, want 2", llm.calls)
	}
	if flags := control.flags(); flags[FlagPlanConfirmed] {
		t.Fatalf("plan_confirmed must not be set on insufficient ore")
	}
	// The confirm ok report carries the structured routing conclusion.
	found := false
	control.mu.Lock()
	for _, p := range control.phases {
		if p.Node == "confirm" && p.State == "ok" && p.Summary != nil {
			if suff, ok := p.Summary["materials_sufficient"].(bool); ok && !suff {
				if _, ok := p.Summary["missing_materials"]; ok {
					found = true
				}
			}
		}
	}
	control.mu.Unlock()
	if !found {
		t.Fatal("confirm summary missing materials_sufficient=false + missing_materials")
	}
}

// TestPipelineAttachmentOreExemptsInsufficientReject pins the
// upgrade-with-attachment exemption (forge_order_loop_spec §8.3 route 2):
// when the supervisor judges the YARD ore insufficient but the user
// brought a readable (text) attachment -- the upgrade case where that
// attachment is the mother nail itself -- the forge is NOT from thin air,
// so it must NOT hard-reject as insufficient_materials. The forge proceeds
// to commit and the confirm summary records the override for ops trace.
func TestPipelineAttachmentOreExemptsInsufficientReject(t *testing.T) {
	control := newFakeControl("paid")
	control.attachments = []Attachment{
		{ID: "att-1", Filename: "mother_nail.md", ContentType: "text/markdown", Kind: "text",
			SizeBytes: 64, ExtractedText: "# Mother nail SKILL.md\nupgrade this skill with a tighter acceptance gate."},
	}
	// Supervisor always judges the yard ore insufficient.
	pipe, _ := newTestPipeline(control, &MockDeepSeek{InsufficientFirst: 100})

	if err := pipe.Run(context.Background(), testJob()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	// The forge proceeded past confirm and committed -- no false reject.
	if got := control.bills; len(got) != 1 || got[0] != "commit" {
		t.Fatalf("attachment ore must let the forge proceed, bills = %v, want [commit]", got)
	}
	if fail := control.terminalFail(); fail != nil {
		t.Fatalf("must not terminally fail with an attachment, got %+v", fail)
	}
	trace := strings.Join(control.nodes(), ",")
	if !strings.Contains(trace, "fire/ok") || !strings.Contains(trace, "engrave/ok") {
		t.Fatalf("forge must reach fire/engrave after exemption: %s", trace)
	}
	if flags := control.flags(); !flags[FlagPlanConfirmed] {
		t.Fatalf("plan_confirmed must be set on the exempted path")
	}
	// The confirm summary records the override (yard short, attachment covered).
	control.mu.Lock()
	defer control.mu.Unlock()
	found := false
	for _, p := range control.phases {
		if p.Node == "confirm" && p.State == "ok" && p.Summary != nil {
			exempt, _ := p.Summary["attachment_ore_exempt"].(bool)
			yard, hasYard := p.Summary["yard_materials_sufficient"].(bool)
			suff, _ := p.Summary["materials_sufficient"].(bool)
			if exempt && hasYard && !yard && suff {
				found = true
			}
		}
	}
	if !found {
		t.Fatal("confirm summary must record attachment_ore_exempt + yard_materials_sufficient=false + materials_sufficient=true")
	}
}

// TestPipelineDanglingMotherNailRefNotInsufficient pins the second arm of
// the fix: an attached mother nail whose body cites material ids absent
// from THIS yard's retrieval set is a historical-provenance note, never a
// current gap -- the forge must not reject for it. The supervisor's
// missing-ore list is still folded into the §10.2 gap pool as a quality
// signal even though the forge proceeds.
func TestPipelineDanglingMotherNailRefNotInsufficient(t *testing.T) {
	control := newFakeControl("paid")
	control.attachments = []Attachment{
		{ID: "att-1", Filename: "mother_nail.md", ContentType: "text/markdown", Kind: "text",
			SizeBytes: 128, ExtractedText: "# Mother nail\n## Provenance\n[source: material 1401aeae-dead-beef-0000-000000000000]\n"},
	}
	pipe, _ := newTestPipeline(control, &MockDeepSeek{InsufficientFirst: 1})

	if err := pipe.Run(context.Background(), testJob()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if fail := control.terminalFail(); fail != nil {
		t.Fatalf("dangling mother-nail ref must not cause insufficient reject, got %+v", fail)
	}
	if got := control.bills; len(got) != 1 || got[0] != "commit" {
		t.Fatalf("bills = %v, want [commit]", got)
	}
	// Yard gap still reported (quality signal preserved on the exempt path).
	if len(control.gapReports) != 1 || len(control.gapReports[0]) != 1 {
		t.Fatalf("yard gap must still be reported as quality signal, got %+v", control.gapReports)
	}
	if gap := control.gapReports[0][0]; !strings.Contains(gap.Gap, "mock missing ore") {
		t.Fatalf("gap = %+v", gap)
	}
}

// TestPipelineNoAttachmentInsufficientStillRejects pins the floor ("矿很
// 重要，不能凭空生产"): with NO user attachment and a yard the supervisor
// judges insufficient (no on-topic hit), the forge still hard-rejects with
// insufficient_materials, releasing the hold with ZERO charged and never
// entering fire. This is the regression guard the exemption must not erode.
func TestPipelineNoAttachmentInsufficientStillRejects(t *testing.T) {
	control := newFakeControl("paid") // no attachments, no materials seeded
	llm := &countingLLM{inner: &MockDeepSeek{InsufficientFirst: 100}}
	pipe, _ := newTestPipeline(control, llm)

	if err := pipe.Run(context.Background(), testJob()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got := control.bills; len(got) != 1 || got[0] != "release" {
		t.Fatalf("from-thin-air request must release with 0 charged, bills = %v", got)
	}
	fail := control.terminalFail()
	if fail == nil || fail.FailReason != "insufficient_materials" {
		t.Fatalf("terminal fail = %+v, want insufficient_materials", fail)
	}
	trace := strings.Join(control.nodes(), ",")
	if strings.Contains(trace, "fire/") {
		t.Fatalf("fire must not run without supplied ore: %s", trace)
	}
	if llm.calls != 2 { // wind + confirm only
		t.Fatalf("llm calls = %d, want 2", llm.calls)
	}
	if flags := control.flags(); flags[FlagPlanConfirmed] {
		t.Fatalf("plan_confirmed must not be set on the floor reject")
	}
}

// ---- auto-adjust inner loop (forge_order_loop_spec §8.3.2) ----

// TestPipelineAutoAdjustRecoversInsufficient pins the phase-0 win: a first
// confirm round that judges the yard ore insufficient does NOT immediately
// reject. The worker re-tries materials->confirm with gap-targeted,
// category-aware retrieval (still pre-charge), the wider ore set flips the
// next confirm to sufficient, and the forge proceeds to commit. Zero charge
// is risked only after the loop, at reserve, which it now reaches.
func TestPipelineAutoAdjustRecoversInsufficient(t *testing.T) {
	control := newFakeControl("paid")
	control.materials = []MaterialHit{{ID: "m1", Source: "seed", Title: "base ore", Content: "narrow recall hit"}}
	// The gap-targeted, category-filtered searches surface extra ore the
	// narrow first query missed.
	control.targetedMaterials = []MaterialHit{
		{ID: "m2", Source: "seed", Title: "caliber rules", Category: "quality_source", Content: "domain caliber judgment rules"},
	}
	llm := &countingLLM{inner: &MockDeepSeek{InsufficientFirst: 1}}
	pipe, _ := newTestPipeline(control, llm)
	pipe.Cfg.AutoAdjustMax = 2

	if err := pipe.Run(context.Background(), testJob()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got := control.bills; len(got) != 1 || got[0] != "commit" {
		t.Fatalf("auto-adjust recovery must commit, bills = %v", got)
	}
	if fail := control.terminalFail(); fail != nil {
		t.Fatalf("must not fail after auto-adjust recovery, got %+v", fail)
	}
	trace := strings.Join(control.nodes(), ",")
	if !strings.Contains(trace, "fire/ok") || !strings.Contains(trace, "engrave/ok") {
		t.Fatalf("forge must reach fire/engrave after recovery: %s", trace)
	}
	// confirm ran twice (round 0 insufficient, round 1 sufficient).
	if n := strings.Count(trace, "confirm/ok"); n != 2 {
		t.Fatalf("confirm must run twice (initial + one auto-adjust), got %d: %s", n, trace)
	}
	// A category-targeted search happened (the gap lever).
	targeted := false
	for _, s := range control.searches {
		if strings.HasPrefix(s, "quality_source:") || strings.HasPrefix(s, "domain_reference:") {
			targeted = true
		}
	}
	if !targeted {
		t.Fatalf("auto-adjust must run category-targeted searches, searches = %v", control.searches)
	}
	// The auto-adjust materials report unioned the new ore (m2) and tagged
	// the round; the floor judgement was never relaxed -- confirm flipped on
	// its own once the ore widened.
	control.mu.Lock()
	defer control.mu.Unlock()
	adjusted := false
	for _, p := range control.phases {
		if p.Node == "materials" && p.State == "ok" && p.Summary != nil {
			if a, ok := p.Summary["auto_adjust_attempt"].(int); ok && a == 1 {
				ids, _ := p.Summary["material_ids"].([]string)
				if slices.Contains(ids, "m1") && slices.Contains(ids, "m2") {
					adjusted = true
				}
			}
		}
	}
	if !adjusted {
		t.Fatal("auto-adjust materials report must union the new ore (m1+m2) and tag the round")
	}
}

// TestPipelineAutoAdjustExhaustedStillRejects is the floor regression
// ("矿很重要，不能凭空生产"): when every confirm round still judges the yard
// insufficient and the user brought no readable ore, the auto-adjust loop
// exhausts AUTO_ADJUST_MAX and the forge fail_releases with ZERO charged --
// the loop only widened retrieval effort, it never relaxed the sufficiency
// judgement into a false approval.
func TestPipelineAutoAdjustExhaustedStillRejects(t *testing.T) {
	control := newFakeControl("paid")
	control.targetedMaterials = []MaterialHit{
		{ID: "m9", Source: "seed", Title: "off-topic", Content: "still not what the smith needs"},
	}
	llm := &countingLLM{inner: &MockDeepSeek{InsufficientFirst: 100}}
	pipe, _ := newTestPipeline(control, llm)
	pipe.Cfg.AutoAdjustMax = 2

	if err := pipe.Run(context.Background(), testJob()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got := control.bills; len(got) != 1 || got[0] != "release" {
		t.Fatalf("exhausted auto-adjust must release with 0 charged, bills = %v", got)
	}
	fail := control.terminalFail()
	if fail == nil || fail.FailReason != "insufficient_materials" {
		t.Fatalf("terminal fail = %+v, want insufficient_materials", fail)
	}
	trace := strings.Join(control.nodes(), ",")
	if strings.Contains(trace, "fire/") {
		t.Fatalf("fire must not run on exhausted auto-adjust: %s", trace)
	}
	// confirm ran AutoAdjustMax+1 = 3 times (initial + 2 auto-adjust rounds).
	if n := strings.Count(trace, "confirm/ok"); n != 3 {
		t.Fatalf("confirm must run AutoAdjustMax+1 times, got %d: %s", n, trace)
	}
	if flags := control.flags(); flags[FlagPlanConfirmed] {
		t.Fatalf("plan_confirmed must not be set when auto-adjust exhausts")
	}
}

// TestPipelineAttachmentExemptionSkipsAutoAdjust pins the priority order:
// the upgrade-with-attachment exemption (§8.3 route 2) clears the false
// insufficient on the FIRST confirm round, so the forge proceeds without
// burning any auto-adjust retrieval round even when AUTO_ADJUST_MAX > 0.
func TestPipelineAttachmentExemptionSkipsAutoAdjust(t *testing.T) {
	control := newFakeControl("paid")
	control.attachments = []Attachment{
		{ID: "att-1", Filename: "mother_nail.md", ContentType: "text/markdown", Kind: "text",
			SizeBytes: 64, ExtractedText: "# Mother nail SKILL.md\nupgrade this skill."},
	}
	llm := &countingLLM{inner: &MockDeepSeek{InsufficientFirst: 100}}
	pipe, _ := newTestPipeline(control, llm)
	pipe.Cfg.AutoAdjustMax = 2

	if err := pipe.Run(context.Background(), testJob()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got := control.bills; len(got) != 1 || got[0] != "commit" {
		t.Fatalf("attachment exemption must commit, bills = %v", got)
	}
	trace := strings.Join(control.nodes(), ",")
	if n := strings.Count(trace, "confirm/ok"); n != 1 {
		t.Fatalf("exemption must short-circuit before any auto-adjust, confirm ran %d times: %s", n, trace)
	}
	// No category-targeted search (auto-adjust never engaged).
	for _, s := range control.searches {
		if strings.HasPrefix(s, "quality_source:") || strings.HasPrefix(s, "domain_reference:") {
			t.Fatalf("attachment-exempt forge must not run auto-adjust searches, searches = %v", control.searches)
		}
	}
	if len(control.searches) != 1 {
		t.Fatalf("exempt path runs exactly the one base retrieval, searches = %v", control.searches)
	}
}

// TestPipelineTransformerContractPins pins the manual-anchored prompt
// contract vocabulary per node (§8.2): wind's required-materials checklist
// and material_query line, confirm's sufficiency routing, fire's
// transformer + provenance + audience-layer clauses, earth's provenance /
// effectiveness / audience-leak audit dimensions.
func TestPipelineTransformerContractPins(t *testing.T) {
	control := newFakeControl("paid")
	rec := &recordingLLM{inner: &MockDeepSeek{}}
	pipe, _ := newTestPipeline(control, rec)

	if err := pipe.Run(context.Background(), testJob()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	systemFor := func(phase string) string {
		for _, sys := range rec.systems {
			if strings.Contains(sys, "phase="+phase) {
				return sys
			}
		}
		t.Fatalf("no system prompt for phase=%s", phase)
		return ""
	}
	pins := map[string][]string{
		"wind":    {"Required materials checklist", "material_query: ", "declare the assumption explicitly", "delivery form (plan vs finished artifact)"},
		"confirm": {"materials_sufficient", "missing_materials", "judge only, never produce", "must not author domain knowledge", "user-supplied attachments", "historical provenance", "method-only/template forge", "quality-limiting craft references"},
		"fire":    {"Transformer contract", "ONLY permitted sources of domain knowledge", "[source: material <id>]", "Provenance", "Audience layering", "never exclude what a competent baseline would cover", "never implementation convenience"},
		"earth":   {"Provenance audit", "fabricated ore", "Effectiveness audit", "Audience layering", "Granularity guidance", "NEVER set passed=false solely"},
	}
	for phase, wants := range pins {
		sys := systemFor(phase)
		for _, want := range wants {
			if !strings.Contains(sys, want) {
				t.Fatalf("%s system missing contract pin %q", phase, want)
			}
		}
	}
}

func TestFireReforgePromptCarriesPreviousArtifact(t *testing.T) {
	pipe, _ := newTestPipeline(newFakeControl("paid"), &MockDeepSeek{})
	r := &run{intentBrief: "build a reusable meeting-deck skill"}
	previous := "=== FILE: SKILL.md ===\nprevious skill\n=== END FILE ==="

	messages := pipe.firePrompt(r, "spec", "materials", 1, "step 17 is missing its atomic tag", previous)
	if len(messages) != 2 {
		t.Fatalf("messages = %d, want 2", len(messages))
	}
	user := messages[1].Content
	for _, want := range []string{
		"reforge preservation contract",
		"Make the smallest changes",
		"preserve every already-conformant",
		"Re-emit the complete package",
		previous,
	} {
		if !strings.Contains(user, want) {
			t.Fatalf("reforge user prompt missing %q", want)
		}
	}
}

func TestFirePromptCarriesCompleteHardGateChecklist(t *testing.T) {
	pipe, _ := newTestPipeline(newFakeControl("paid"), &MockDeepSeek{})
	r := &run{intentBrief: "build a reusable meeting-deck skill"}

	for _, attempt := range []int{0, 1} {
		messages := pipe.firePrompt(r, "spec", "materials", attempt, "repair the prior output", "previous package")
		user := messages[1].Content
		for _, want := range []string{
			"Pre-emission hard-gate checklist",
			"first run, re-run, missing or malformed inputs",
			"canonical skeleton",
			"numeric confidence from 0 to 1",
			"A2 mapping, A3 state continuity, A5",
			"trace every domain-bearing section",
		} {
			if !strings.Contains(user, want) {
				t.Fatalf("attempt %d user prompt missing %q", attempt, want)
			}
		}
	}
}

// TestPipelineMaterialsInjectionCarriesIDs verifies the structured,
// id-cited injection (§8.3/§8.4): confirm, fire AND earth receive the
// material blocks (earth needs them for the provenance audit), the blocks
// carry the capped full content, and the materials report surfaces the
// retrieved ids for trace-level溯源.
func TestPipelineMaterialsInjectionCarriesIDs(t *testing.T) {
	control := newFakeControl("paid")
	control.materials = []MaterialHit{{
		ID: "m-42", Source: "seed", Title: "parser ore", Category: "quality_source",
		Excerpt: "short excerpt", Content: "full ore content for distillation",
	}}
	rec := &fullRecordingLLM{inner: &MockDeepSeek{}}
	pipe, _ := newTestPipeline(control, rec)

	if err := pipe.Run(context.Background(), testJob()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	for _, phase := range []string{"confirm", "fire", "earth"} {
		req := rec.requestFor(t, phase)
		user := req.Messages[len(req.Messages)-1].Content
		if !strings.Contains(user, "material id=m-42") || !strings.Contains(user, "category=quality_source") {
			t.Fatalf("%s user turn missing structured material block: %q", phase, user)
		}
		if !strings.Contains(user, "full ore content for distillation") {
			t.Fatalf("%s user turn must carry the material content, not just the excerpt", phase)
		}
	}
	control.mu.Lock()
	defer control.mu.Unlock()
	found := false
	for _, p := range control.phases {
		if p.Node == "materials" && p.State == "ok" && p.Summary != nil {
			ids, ok := p.Summary["material_ids"].([]string)
			if ok && len(ids) == 1 && ids[0] == "m-42" {
				found = true
			}
		}
	}
	if !found {
		t.Fatal("materials report summary missing material_ids")
	}
}

func TestMaterialQueryExtraction(t *testing.T) {
	intent := "build a parser skill"
	cases := []struct {
		name, windOut, want string
	}{
		{"explicit line", "spec...\nmaterial_query: parsing checklist ore\nmore", "parsing checklist ore"},
		{"bulleted backticked", "- `material_query: notes distillation`", "notes distillation"},
		{"missing falls back to intent", "spec without the line", intent},
		{"empty value falls back", "material_query: ", intent},
	}
	for _, tc := range cases {
		if got := materialQuery(tc.windOut, intent); got != tc.want {
			t.Fatalf("%s: got %q want %q", tc.name, got, tc.want)
		}
	}
	long := strings.Repeat("x", 300)
	if got := materialQuery("material_query: "+long, intent); len([]rune(got)) != 200 {
		t.Fatalf("query must cap at 200 runes, got %d", len([]rune(got)))
	}
}

// ---- quality-source supply loop (forge_order_loop_spec §10) ----

// TestPipelineReportsMaterialGapsOnApproval pins §10.2: an approved
// confirm verdict carrying material_gaps lands a gap report on the
// control plane, and the forge still completes normally.
func TestPipelineReportsMaterialGapsOnApproval(t *testing.T) {
	control := newFakeControl("paid")
	pipe, _ := newTestPipeline(control, &MockDeepSeek{ReportGaps: true})

	if err := pipe.Run(context.Background(), testJob()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(control.gapReports) != 1 || len(control.gapReports[0]) != 1 {
		t.Fatalf("gap reports = %+v, want one report with one gap", control.gapReports)
	}
	gap := control.gapReports[0][0]
	if gap.Domain != "mockdomain" || gap.Gap == "" {
		t.Fatalf("gap = %+v", gap)
	}
	if got := control.bills; len(got) != 1 || got[0] != "commit" {
		t.Fatalf("approved forge must still commit, bills = %v", got)
	}
}

// TestPipelineGapReportFailureDoesNotBlock pins the §10.2 bypass posture:
// a failing gap report endpoint is WARN-only.
func TestPipelineGapReportFailureDoesNotBlock(t *testing.T) {
	control := newFakeControl("paid")
	control.gapErr = errors.New("control plane down")
	pipe, _ := newTestPipeline(control, &MockDeepSeek{ReportGaps: true})

	if err := pipe.Run(context.Background(), testJob()); err != nil {
		t.Fatalf("Run must not fail on gap-report errors: %v", err)
	}
	if got := control.bills; len(got) != 1 || got[0] != "commit" {
		t.Fatalf("bills = %v, want [commit]", got)
	}
}

// TestPipelineInsufficiencyFoldsMissingIntoGaps pins §10.2: a reject for
// insufficient materials feeds missing_materials into the same ticket
// pool even when the verdict carries no material_gaps field.
func TestPipelineInsufficiencyFoldsMissingIntoGaps(t *testing.T) {
	control := newFakeControl("paid")
	pipe, _ := newTestPipeline(control, &MockDeepSeek{InsufficientFirst: 1})

	if err := pipe.Run(context.Background(), testJob()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(control.gapReports) != 1 || len(control.gapReports[0]) != 1 {
		t.Fatalf("gap reports = %+v, want missing_materials folded in", control.gapReports)
	}
	if gap := control.gapReports[0][0]; gap.Domain != "general" || !strings.Contains(gap.Gap, "mock missing ore") {
		t.Fatalf("gap = %+v", gap)
	}
	if fail := control.terminalFail(); fail == nil || fail.FailReason != "insufficient_materials" {
		t.Fatalf("terminal fail = %+v", fail)
	}
}

// TestDistillLandsPendingReview pins §10.4: retrieval-fed distillation
// lands a machine_distilled + pending_review quality source carrying the
// source material ids, and writes the ticket back fulfilled.
func TestDistillLandsPendingReview(t *testing.T) {
	control := newFakeControl("paid")
	control.materials = []MaterialHit{
		{ID: "ore-1", Title: "ref a", Category: "domain_reference", Content: "alpha"},
		{ID: "ore-2", Title: "ref b", Category: "domain_reference", Content: "beta"},
	}
	pipe, _ := newTestPipeline(control, &MockDeepSeek{})

	res, err := pipe.Distill(context.Background(), DistillRequest{
		RequestID: "req-1", Domain: "Presentation", Gap: "positive voice paradigms",
	})
	if err != nil {
		t.Fatalf("Distill: %v", err)
	}
	if len(control.searches) != 1 || !strings.HasPrefix(control.searches[0], "domain_reference:") {
		t.Fatalf("distill retrieval must pre-filter domain_reference, searches = %v", control.searches)
	}
	if len(control.intakes) != 1 {
		t.Fatalf("intakes = %+v", control.intakes)
	}
	in := control.intakes[0]
	if in.Source != "machine_distilled" || in.Origin != "machine_distilled" ||
		in.ReviewStatus != "pending_review" || in.Category != "quality_source" {
		t.Fatalf("intake governance fields wrong: %+v", in)
	}
	if in.ExternalID != "distilled-presentation-positive-voice-paradigms" {
		t.Fatalf("external_id = %s", in.ExternalID)
	}
	if len(in.DistilledFrom) != 2 || in.DistilledFrom[0] != "ore-1" || in.DistilledFrom[1] != "ore-2" {
		t.Fatalf("distilled_from = %v", in.DistilledFrom)
	}
	if in.OriginRequestID != "req-1" {
		t.Fatalf("origin_request_id = %s", in.OriginRequestID)
	}
	if res.ReviewStatus != "pending_review" || res.MaterialID == "" {
		t.Fatalf("result = %+v", res)
	}
	if len(control.ticketSets) != 1 || control.ticketSets[0] != "req-1|fulfilled|"+res.MaterialID {
		t.Fatalf("ticket write-back = %v", control.ticketSets)
	}
}

// TestDistillRefusesWithoutOre pins the no-thin-air rule: zero retrieved
// reference ore refuses distillation (self-write route).
func TestDistillRefusesWithoutOre(t *testing.T) {
	control := newFakeControl("paid")
	pipe, _ := newTestPipeline(control, &MockDeepSeek{})

	_, err := pipe.Distill(context.Background(), DistillRequest{Domain: "x", Gap: "y"})
	if !errors.Is(err, ErrDistillNoOre) {
		t.Fatalf("err = %v, want ErrDistillNoOre", err)
	}
	if len(control.intakes) != 0 {
		t.Fatalf("nothing must land without ore: %+v", control.intakes)
	}
}

// controlFunc adapts closures to the ControlPlane port.
type controlFunc struct {
	report func(context.Context, string, PhaseReport) error
	bill   func(context.Context, string, string, string) (BillingState, error)
	state  func(context.Context, string) (BillingState, error)
}

func (c controlFunc) SearchMaterials(context.Context, string, string, int) ([]MaterialHit, error) {
	return nil, nil
}

func (c controlFunc) Acceptance(context.Context, string) (AcceptanceResult, error) {
	return AcceptanceResult{AcceptanceState: "accepted"}, nil
}

func (c controlFunc) ReportMaterialGaps(context.Context, string, []MaterialGap) error { return nil }

func (c controlFunc) UpsertMaterial(context.Context, MaterialIntake) (string, error) {
	return "mat-1", nil
}

func (c controlFunc) SetMaterialRequestStatus(context.Context, string, string, string) error {
	return nil
}

func (c controlFunc) ReportPhase(ctx context.Context, forgeID string, report PhaseReport) error {
	return c.report(ctx, forgeID, report)
}

func (c controlFunc) Billing(ctx context.Context, forgeID, action, key string) (BillingState, error) {
	return c.bill(ctx, forgeID, action, key)
}

func (c controlFunc) BillingState(ctx context.Context, forgeID string) (BillingState, error) {
	return c.state(ctx, forgeID)
}

func (c controlFunc) Attachments(context.Context, string) ([]Attachment, error) { return nil, nil }

func (c controlFunc) RaiseClarify(context.Context, string, []string) error { return nil }

func (c controlFunc) ClarifyTurns(context.Context, string) ([]ClarifyTurn, error) { return nil, nil }

func (c controlFunc) RecordDecomposition(context.Context, string, []DecompositionPackage) (DecompositionResult, error) {
	return DecompositionResult{}, nil
}

func (c controlFunc) Decomposition(context.Context, string) (*DecompositionPlan, error) {
	return nil, nil
}
