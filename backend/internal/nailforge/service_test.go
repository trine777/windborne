package nailforge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/windborne/backend/internal/shared/bus"
	"github.com/windborne/backend/internal/shared/events"
	"github.com/windborne/backend/internal/shared/objectstore"
)

// ---- fakes ----

type fakeWallet struct {
	mu sync.Mutex

	reserveFreeErr error
	reserveErr     error
	commitErr      error
	releaseErr     error

	calls []string
	seq   int
}

func (w *fakeWallet) record(call string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.calls = append(w.calls, call)
}

func (w *fakeWallet) count(prefix string) int {
	w.mu.Lock()
	defer w.mu.Unlock()
	n := 0
	for _, call := range w.calls {
		if strings.HasPrefix(call, prefix) {
			n++
		}
	}
	return n
}

func (w *fakeWallet) Reserve(_ context.Context, _ string, _ int64, _ string) (Reservation, error) {
	w.record("reserve")
	if w.reserveErr != nil {
		return Reservation{}, w.reserveErr
	}
	w.seq++
	return Reservation{ID: fmt.Sprintf("res-paid-%d", w.seq), Kind: ReservationKindPaid}, nil
}

func (w *fakeWallet) ReserveFree(_ context.Context, _, _ string) (Reservation, error) {
	w.record("reserve_free")
	if w.reserveFreeErr != nil {
		return Reservation{}, w.reserveFreeErr
	}
	w.seq++
	return Reservation{ID: fmt.Sprintf("res-free-%d", w.seq), Kind: ReservationKindFree}, nil
}

func (w *fakeWallet) Commit(_ context.Context, id string) error {
	w.record("commit:" + id)
	return w.commitErr
}

func (w *fakeWallet) CommitFree(_ context.Context, id string) error {
	w.record("commit_free:" + id)
	return w.commitErr
}

func (w *fakeWallet) Release(_ context.Context, id string) error {
	w.record("release:" + id)
	return w.releaseErr
}

func (w *fakeWallet) ReleaseFree(_ context.Context, id string) error {
	w.record("release_free:" + id)
	return w.releaseErr
}

type fakeQueue struct {
	mu   sync.Mutex
	err  error
	msgs []events.ForgeJobMessage
}

func (q *fakeQueue) EnqueueForgeJob(_ context.Context, msg events.ForgeJobMessage) error {
	if q.err != nil {
		return q.err
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	q.msgs = append(q.msgs, msg)
	return nil
}

type fakeClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

type fixture struct {
	svc    *Service
	repo   *MemoryRepository
	wallet *fakeWallet
	queue  *fakeQueue
	clock  *fakeClock
	store  *objectstore.Memory
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	repo := NewMemoryRepository()
	wallet := &fakeWallet{}
	queue := &fakeQueue{}
	clock := &fakeClock{t: time.Date(2026, 6, 11, 12, 0, 0, 0, time.UTC)}
	store := objectstore.NewMemory()
	svc := NewService(ServiceDeps{
		Repo: repo, Wallet: wallet, Queue: queue, Store: store,
		Cfg: Settings{
			IntentMaxChars:       2000,
			ForgeTokenBudget:     2000,
			TokenGateBaseTokens:  1500,
			TokenGateInputFactor: 2,
			MaxActiveSessions:    2,
			MaxReforge:           2,
			AcceptDeadline:       time.Minute,
			QueueDeadline:        5 * time.Minute,
			EngraveGrace:         10 * time.Second,
			SignedURLTTL:         time.Hour,
			AttachmentMaxBytes:   1 << 20,
			AttachmentMaxCount:   3,
			ClarifyEnabled:       true,
			ClarifyMaxRounds:     1,
			ClarifyDeadline:      24 * time.Hour,
		},
		Now: clock.Now,
	})
	return &fixture{svc: svc, repo: repo, wallet: wallet, queue: queue, clock: clock, store: store}
}

func (f *fixture) createQueued(t *testing.T, accountID string) ForgeJob {
	t.Helper()
	res, err := f.svc.CreateForge(context.Background(), CreateForgeInput{
		AccountID: accountID, IntentBrief: "build a parser skill",
	})
	if err != nil {
		t.Fatalf("CreateForge: %v", err)
	}
	job, err := f.repo.GetJob(context.Background(), res.ForgeID)
	if err != nil {
		t.Fatalf("GetJob: %v", err)
	}
	return job
}

func codeOf(t *testing.T, err error) string {
	t.Helper()
	var apiErr *Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected coded error, got %v", err)
	}
	return apiErr.Code
}

// ---- acceptance gates (R2/R4) ----

func TestCreateForgeQueuedWithFreeReservation(t *testing.T) {
	f := newFixture(t)
	res, err := f.svc.CreateForge(context.Background(), CreateForgeInput{
		AccountID: "acct_1", IntentBrief: "  build a parser skill  ",
	})
	if err != nil {
		t.Fatalf("CreateForge: %v", err)
	}
	if res.Status != StatusQueued {
		t.Fatalf("status = %s, want queued", res.Status)
	}
	job, _ := f.repo.GetJob(context.Background(), res.ForgeID)
	if job.BillingState != BillingReserved || job.ReservationKind != ReservationKindFree {
		t.Fatalf("billing = %s/%s, want reserved/free", job.BillingState, job.ReservationKind)
	}
	if job.BriefHash != BriefHash("build a parser skill") {
		t.Fatalf("brief hash mismatch")
	}
	if job.QueuedAt == nil {
		t.Fatalf("queued_at not set")
	}
	if len(f.queue.msgs) != 1 || f.queue.msgs[0].ForgeID != res.ForgeID {
		t.Fatalf("queue msgs = %+v", f.queue.msgs)
	}
	if got := f.repo.EventsOfType(events.EventForgeRequested); len(got) != 1 {
		t.Fatalf("ForgeRequested events = %d, want 1", len(got))
	}
}

func TestCreateForgeShapeGates(t *testing.T) {
	f := newFixture(t)
	_, err := f.svc.CreateForge(context.Background(), CreateForgeInput{AccountID: "acct_1", IntentBrief: "   "})
	if codeOf(t, err) != "INTENT_REQUIRED" {
		t.Fatalf("code = %s", codeOf(t, err))
	}
	_, err = f.svc.CreateForge(context.Background(), CreateForgeInput{
		AccountID: "acct_1", IntentBrief: strings.Repeat("长", 2001),
	})
	if codeOf(t, err) != "INTENT_TOO_LONG" {
		t.Fatalf("code = %s", codeOf(t, err))
	}
	if f.wallet.count("reserve") != 0 {
		t.Fatalf("wallet must not be touched by shape gate rejections")
	}
}

func TestCreateForgeActiveSessionGate(t *testing.T) {
	f := newFixture(t)
	f.createQueued(t, "acct_1")
	f.createQueued(t, "acct_1")
	_, err := f.svc.CreateForge(context.Background(), CreateForgeInput{
		AccountID: "acct_1", IntentBrief: "third concurrent forge",
	})
	if codeOf(t, err) != "TooManyActiveSessions" {
		t.Fatalf("code = %s", codeOf(t, err))
	}
}

func TestCreateForgeL0TokenGate(t *testing.T) {
	f := newFixture(t)
	// est = 1500 + ceil(600/2)*2 = 2100 > budget 2000.
	_, err := f.svc.CreateForge(context.Background(), CreateForgeInput{
		AccountID: "acct_1", IntentBrief: strings.Repeat("x", 600),
	})
	if codeOf(t, err) != "ErrTokenBudgetExceeded" {
		t.Fatalf("code = %s", codeOf(t, err))
	}
	if f.wallet.count("reserve") != 0 {
		t.Fatalf("L0 rejection must precede the wallet hop")
	}
	jobs, _ := f.repo.ListJobs(context.Background(), "acct_1", StatusRejected, nil, 10)
	if len(jobs) != 1 || jobs[0].FailReason != FailTokenBudget {
		t.Fatalf("rejected job not persisted: %+v", jobs)
	}
}

func TestCreateForgeFreeDowngradeToPaid(t *testing.T) {
	f := newFixture(t)
	f.wallet.reserveFreeErr = WalletErrNoFreeQuota
	res, err := f.svc.CreateForge(context.Background(), CreateForgeInput{
		AccountID: "acct_1", IntentBrief: "paid forge",
	})
	if err != nil {
		t.Fatalf("CreateForge: %v", err)
	}
	job, _ := f.repo.GetJob(context.Background(), res.ForgeID)
	if job.ReservationKind != ReservationKindPaid {
		t.Fatalf("kind = %s, want paid downgrade", job.ReservationKind)
	}
	if f.wallet.count("reserve_free") != 1 || f.wallet.count("reserve:") == 1 {
		t.Fatalf("calls = %v", f.wallet.calls)
	}
}

func TestCreateForgeInsufficientCredits(t *testing.T) {
	f := newFixture(t)
	f.wallet.reserveFreeErr = WalletErrNoFreeQuota
	f.wallet.reserveErr = WalletErrInsufficient
	_, err := f.svc.CreateForge(context.Background(), CreateForgeInput{
		AccountID: "acct_1", IntentBrief: "no credits",
	})
	if codeOf(t, err) != "ErrInsufficient" {
		t.Fatalf("code = %s", codeOf(t, err))
	}
}

func TestCreateForgeEnqueueFailureReleasesReservation(t *testing.T) {
	f := newFixture(t)
	f.queue.err = errors.New("jetstream down")
	_, err := f.svc.CreateForge(context.Background(), CreateForgeInput{
		AccountID: "acct_1", IntentBrief: "queue saturated",
	})
	if codeOf(t, err) != "ForgeQueueSaturated" {
		t.Fatalf("code = %s", codeOf(t, err))
	}
	if f.wallet.count("release_free:") != 1 {
		t.Fatalf("reservation not released: %v", f.wallet.calls)
	}
	jobs, _ := f.repo.ListJobs(context.Background(), "acct_1", StatusRejected, nil, 10)
	if len(jobs) != 1 || jobs[0].BillingState != BillingReleased {
		t.Fatalf("job state = %+v", jobs)
	}
}

func TestCreateForgeIdempotencyKeyReplay(t *testing.T) {
	f := newFixture(t)
	input := CreateForgeInput{
		AccountID: "acct_1", IntentBrief: "idempotent forge",
		IdempotencyKey: "key-1", RequestHash: "hash-1",
	}
	first, err := f.svc.CreateForge(context.Background(), input)
	if err != nil {
		t.Fatalf("first: %v", err)
	}
	second, err := f.svc.CreateForge(context.Background(), input)
	if err != nil {
		t.Fatalf("replay: %v", err)
	}
	if second.ForgeID != first.ForgeID {
		t.Fatalf("replay forge_id = %s, want %s", second.ForgeID, first.ForgeID)
	}
	if len(f.queue.msgs) != 1 {
		t.Fatalf("queue msgs = %d, want 1", len(f.queue.msgs))
	}
	input.RequestHash = "hash-2"
	if _, err := f.svc.CreateForge(context.Background(), input); err == nil {
		t.Fatalf("conflicting request hash must fail")
	}
}

// ---- abandon (R7) ----

func TestAbandonQueuedThenIdempotent(t *testing.T) {
	f := newFixture(t)
	job := f.createQueued(t, "acct_1")

	out, err := f.svc.Abandon(context.Background(), "acct_1", job.ID)
	if err != nil {
		t.Fatalf("Abandon: %v", err)
	}
	if out.Status != StatusRejected || out.BillingState != BillingReleased {
		t.Fatalf("state = %s/%s", out.Status, out.BillingState)
	}
	if f.wallet.count("release_free:") != 1 {
		t.Fatalf("release calls = %v", f.wallet.calls)
	}

	again, err := f.svc.Abandon(context.Background(), "acct_1", job.ID)
	if err != nil {
		t.Fatalf("idempotent abandon: %v", err)
	}
	if again.Status != StatusRejected {
		t.Fatalf("replay status = %s", again.Status)
	}
	if f.wallet.count("release_free:") != 1 {
		t.Fatalf("terminal replay must not release again: %v", f.wallet.calls)
	}
}

func TestAbandonForgingFails(t *testing.T) {
	f := newFixture(t)
	job := f.createQueued(t, "acct_1")
	if err := f.svc.ApplyPhase(context.Background(), job.ID, PhaseInput{
		Phase: PhaseClarifying, Node: NodeWind, PhaseSeq: 1, State: "started",
	}); err != nil {
		t.Fatalf("ApplyPhase: %v", err)
	}
	out, err := f.svc.Abandon(context.Background(), "acct_1", job.ID)
	if err != nil {
		t.Fatalf("Abandon: %v", err)
	}
	if out.Status != StatusFailed || out.FailReason != FailAbandoned {
		t.Fatalf("state = %s/%s", out.Status, out.FailReason)
	}
	if got := f.repo.EventsOfType(events.EventForgeFailed); len(got) != 1 {
		t.Fatalf("ForgeFailed events = %d", len(got))
	}
}

func TestAbandonNotOwner(t *testing.T) {
	f := newFixture(t)
	job := f.createQueued(t, "acct_1")
	if _, err := f.svc.Abandon(context.Background(), "acct_2", job.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want not found", err)
	}
}

// ---- worker phase callback ----

func TestApplyPhaseIdempotentAndOrdering(t *testing.T) {
	f := newFixture(t)
	job := f.createQueued(t, "acct_1")

	input := PhaseInput{Phase: PhaseClarifying, Node: NodeWind, PhaseSeq: 1, State: "ok",
		Tokens: &TokenUsage{PromptTokens: 10, CompletionTokens: 20}}
	if err := f.svc.ApplyPhase(context.Background(), job.ID, input); err != nil {
		t.Fatalf("first: %v", err)
	}
	if err := f.svc.ApplyPhase(context.Background(), job.ID, input); err != nil {
		t.Fatalf("duplicate: %v", err)
	}
	steps, _ := f.repo.JobSteps(context.Background(), job.ID)
	if len(steps) != 1 {
		t.Fatalf("steps = %d, want 1 (idempotent)", len(steps))
	}
	got, _ := f.repo.GetJob(context.Background(), job.ID)
	if got.Status != StatusForging {
		t.Fatalf("status = %s, want forging", got.Status)
	}

	// Out-of-order (lower seq) is dropped.
	if err := f.svc.ApplyPhase(context.Background(), job.ID, PhaseInput{
		Phase: PhaseClarifying, Node: NodeReserve, PhaseSeq: 0, State: "ok",
	}); err != nil {
		t.Fatalf("stale seq: %v", err)
	}
	steps, _ = f.repo.JobSteps(context.Background(), job.ID)
	if len(steps) != 1 {
		t.Fatalf("stale seq must be dropped, steps = %d", len(steps))
	}
}

func TestApplyPhaseTerminalFailure(t *testing.T) {
	f := newFixture(t)
	job := f.createQueued(t, "acct_1")
	if err := f.svc.ApplyPhase(context.Background(), job.ID, PhaseInput{
		Phase: PhaseFailed, Node: NodeFailRelease, PhaseSeq: 5, State: "ok",
		Terminal: true, FailReason: FailTokenBudget,
	}); err != nil {
		t.Fatalf("ApplyPhase: %v", err)
	}
	got, _ := f.repo.GetJob(context.Background(), job.ID)
	if got.Status != StatusFailed || got.FailReason != FailTokenBudget {
		t.Fatalf("state = %s/%s", got.Status, got.FailReason)
	}
	if got := f.repo.EventsOfType(events.EventForgeFailed); len(got) != 1 {
		t.Fatalf("ForgeFailed events = %d", len(got))
	}
}

// TestJobViewSurfacesIntentAndFailDetail pins forge_order_loop_spec
// §A-2/B-1/B-intent: the owner job view echoes the original intent, the
// held reservation kind, and the terminal fail detail (last earth critique)
// recorded on the fail_release step summary.
func TestJobViewSurfacesIntentAndFailDetail(t *testing.T) {
	f := newFixture(t)
	job := f.createQueued(t, "acct_1")
	if err := f.svc.ApplyPhase(context.Background(), job.ID, PhaseInput{
		Phase: PhaseFailed, Node: NodeFailRelease, PhaseSeq: 7, State: "ok",
		Terminal: true, FailReason: FailEscalateAbort,
		Summary: map[string]any{"detail": "atoms #2 and #4 are too coarse; split them"},
	}); err != nil {
		t.Fatalf("ApplyPhase: %v", err)
	}
	view, err := f.svc.Job(context.Background(), "acct_1", job.ID)
	if err != nil {
		t.Fatalf("Job: %v", err)
	}
	if view.IntentBrief != "build a parser skill" {
		t.Fatalf("intent_brief = %q", view.IntentBrief)
	}
	if view.ReservationKind == "" {
		t.Fatalf("reservation_kind should be surfaced (got empty)")
	}
	if !strings.Contains(view.FailDetail, "too coarse") {
		t.Fatalf("fail_detail not surfaced: %q", view.FailDetail)
	}
}

// The worker releases billing BEFORE its terminal fail_release report, so
// the release marks the job failed with the generic pipeline_error; the
// late terminal report must still land its step and refine the reason
// (observed losing token_budget_exceeded/escalate_abort on real-LLM runs).
func TestApplyPhaseFailReleaseRefinesGenericReason(t *testing.T) {
	f := newFixture(t)
	job := f.createQueued(t, "acct_1")
	if _, err := f.svc.Bill(context.Background(), job.ID, ActionReleaseFree, "k-rel-1"); err != nil {
		t.Fatalf("release: %v", err)
	}
	got, _ := f.repo.GetJob(context.Background(), job.ID)
	if got.Status != StatusFailed || got.FailReason != FailPipelineError {
		t.Fatalf("post-release state = %s/%s", got.Status, got.FailReason)
	}

	if err := f.svc.ApplyPhase(context.Background(), job.ID, PhaseInput{
		Phase: PhaseFailed, Node: NodeFailRelease, PhaseSeq: 9, State: "ok",
		Terminal: true, FailReason: FailEscalateAbort,
	}); err != nil {
		t.Fatalf("terminal report: %v", err)
	}
	got, _ = f.repo.GetJob(context.Background(), job.ID)
	if got.FailReason != FailEscalateAbort {
		t.Fatalf("fail reason = %s, want %s (refined)", got.FailReason, FailEscalateAbort)
	}
	steps, _ := f.repo.JobSteps(context.Background(), job.ID)
	found := false
	for _, s := range steps {
		if s.Node == NodeFailRelease && s.Terminal {
			found = true
		}
	}
	if !found {
		t.Fatal("fail_release step row not recorded")
	}
	// Still exactly one ForgeFailed event (from the release).
	if got := f.repo.EventsOfType(events.EventForgeFailed); len(got) != 1 {
		t.Fatalf("ForgeFailed events = %d, want 1", len(got))
	}
	// Other late callbacks stay dropped.
	if err := f.svc.ApplyPhase(context.Background(), job.ID, PhaseInput{
		Phase: PhaseForging, Node: NodeFire, PhaseSeq: 10, State: "ok",
	}); err != nil {
		t.Fatalf("late non-terminal: %v", err)
	}
	steps, _ = f.repo.JobSteps(context.Background(), job.ID)
	for _, s := range steps {
		if s.Node == NodeFire {
			t.Fatal("late non-terminal callback must stay dropped")
		}
	}
}

// ---- billing callback + engrave chain (R2/R8) ----

// reportEngrave drives the flag-carrying phases the worker now reports
// before a commit is honored (forge_order_loop_spec §3 pre-commit gate),
// ending with the engrave skill_payload report.
func (f *fixture) reportEngrave(t *testing.T, jobID string) {
	t.Helper()
	seq := 0
	for _, rep := range []PhaseInput{
		{Phase: PhaseClarifying, Node: NodeMaterials, State: "ok", Flag: FlagMaterialsRetrieved},
		{Phase: PhaseClarifying, Node: NodeConfirm, State: "ok", Flag: FlagPlanConfirmed},
		{Phase: PhaseForging, Node: NodeFire, State: "ok", Flag: FlagForged},
		{Phase: PhaseAuditing, Node: NodeEarth, State: "ok", Flag: FlagAudited},
	} {
		seq++
		rep.PhaseSeq = seq
		if err := f.svc.ApplyPhase(context.Background(), jobID, rep); err != nil {
			t.Fatalf("%s phase: %v", rep.Node, err)
		}
	}
	if err := f.svc.ApplyPhase(context.Background(), jobID, PhaseInput{
		Phase: PhaseForging, Node: NodeEngrave, PhaseSeq: seq + 1, State: "ok",
		Flag: FlagEngraved,
		SkillPayload: &SkillPayload{
			Name: "parser", Version: "1.0.0",
			Manifest:    map[string]any{"entry": "skill.md"},
			ArtifactRef: "skills/" + jobID + "/bundle.json",
		},
	}); err != nil {
		t.Fatalf("engrave phase: %v", err)
	}
}

func TestBillCommitLandsSkillAndIsIdempotent(t *testing.T) {
	f := newFixture(t)
	job := f.createQueued(t, "acct_1")
	f.reportEngrave(t, job.ID)

	view, err := f.svc.Bill(context.Background(), job.ID, ActionCommitFree, "bk-1")
	if err != nil {
		t.Fatalf("Bill: %v", err)
	}
	if view.BillingState != BillingCommitted {
		t.Fatalf("billing = %s", view.BillingState)
	}
	got, _ := f.repo.GetJob(context.Background(), job.ID)
	if got.Status != StatusDone || got.SkillID == "" {
		t.Fatalf("job = %s skill=%q", got.Status, got.SkillID)
	}
	skill, err := f.repo.GetSkill(context.Background(), got.SkillID)
	if err != nil || skill.ArtifactRef != "skills/"+job.ID+"/bundle.json" {
		t.Fatalf("skill = %+v err=%v", skill, err)
	}
	intent, _ := f.repo.GetCommitIntent(context.Background(), job.ID)
	if !intent.SkillsLanded {
		t.Fatalf("intent not landed")
	}
	if len(f.repo.EventsOfType(events.EventSkillForged)) != 1 ||
		len(f.repo.EventsOfType(events.EventForgeCompleted)) != 1 {
		t.Fatalf("outbox missing SkillForged/ForgeCompleted")
	}

	// Replay with the same idempotency key: no second wallet commit, no
	// second skill.
	if _, err := f.svc.Bill(context.Background(), job.ID, ActionCommitFree, "bk-1"); err != nil {
		t.Fatalf("replay: %v", err)
	}
	if f.wallet.count("commit_free:") != 1 {
		t.Fatalf("wallet commits = %v", f.wallet.calls)
	}
	skills, _ := f.repo.ListSkills(context.Background(), "acct_1", nil, 10)
	if len(skills) != 1 {
		t.Fatalf("skills = %d, want 1", len(skills))
	}
}

func TestBillReleaseFailsJob(t *testing.T) {
	f := newFixture(t)
	job := f.createQueued(t, "acct_1")
	if err := f.svc.ApplyPhase(context.Background(), job.ID, PhaseInput{
		Phase: PhaseForging, Node: NodeFire, PhaseSeq: 2, State: "error", FailReason: FailPipelineError,
	}); err != nil {
		t.Fatalf("phase: %v", err)
	}
	view, err := f.svc.Bill(context.Background(), job.ID, ActionReleaseFree, "bk-rel")
	if err != nil {
		t.Fatalf("Bill: %v", err)
	}
	if view.BillingState != BillingReleased {
		t.Fatalf("billing = %s", view.BillingState)
	}
	got, _ := f.repo.GetJob(context.Background(), job.ID)
	if got.Status != StatusFailed {
		t.Fatalf("status = %s", got.Status)
	}
	if f.wallet.count("release_free:") != 1 {
		t.Fatalf("calls = %v", f.wallet.calls)
	}
}

func TestBillKindMismatchRejected(t *testing.T) {
	f := newFixture(t)
	job := f.createQueued(t, "acct_1") // free reservation
	if _, err := f.svc.Bill(context.Background(), job.ID, ActionCommit, "bk-x"); err == nil {
		t.Fatalf("paid action against free reservation must fail")
	}
}

func TestBillUnknownReservation(t *testing.T) {
	f := newFixture(t)
	now := f.clock.Now()
	_ = f.repo.InsertJob(context.Background(), ForgeJob{
		ID: "job-none", AccountID: "acct_1", Status: StatusPending,
		BillingState: BillingNone, CreatedAt: now, UpdatedAt: now,
	})
	if _, err := f.svc.Bill(context.Background(), "job-none", ActionRelease, "bk-u"); codeOf(t, err) != "ErrUnknownRes" {
		t.Fatalf("code = %s", codeOf(t, err))
	}
}

// ---- engrave reconcile sweeper (R3/R8) ----

func TestReconcileSweeperLandsOrphanIntent(t *testing.T) {
	f := newFixture(t)
	job := f.createQueued(t, "acct_1")

	// Simulate tx-intent committed but tx-main lost (crash between).
	job.BillingState = BillingCommitted
	if err := f.repo.UpdateJob(context.Background(), job, nil); err != nil {
		t.Fatalf("update: %v", err)
	}
	intent := CommitIntent{
		ForgeID: job.ID, ReservationID: job.ReservationID, Action: ActionCommitFree,
		SkillPayload: SkillPayload{
			Name: "orphan", Version: "1.0.0", ArtifactRef: "skills/" + job.ID + "/bundle.json",
		},
		CommittedAt: f.clock.Now(),
	}
	if err := f.repo.InsertCommitIntent(context.Background(), intent); err != nil {
		t.Fatalf("intent: %v", err)
	}

	f.clock.Advance(time.Minute) // past ENGRAVE_GRACE
	if err := f.svc.ReconcileOnce(context.Background()); err != nil {
		t.Fatalf("ReconcileOnce: %v", err)
	}
	got, _ := f.repo.GetJob(context.Background(), job.ID)
	if got.Status != StatusDone || got.SkillID == "" {
		t.Fatalf("job = %s skill=%q", got.Status, got.SkillID)
	}
	landed, _ := f.repo.GetCommitIntent(context.Background(), job.ID)
	if !landed.SkillsLanded {
		t.Fatalf("intent not landed")
	}
	// Replay round is a no-op.
	if err := f.svc.ReconcileOnce(context.Background()); err != nil {
		t.Fatalf("replay round: %v", err)
	}
	skills, _ := f.repo.ListSkills(context.Background(), "acct_1", nil, 10)
	if len(skills) != 1 {
		t.Fatalf("skills = %d, want 1", len(skills))
	}
}

// ---- acceptance watchdog (R3) ----

func TestWatchdogResolvesStaleJobs(t *testing.T) {
	f := newFixture(t)
	now := f.clock.Now()
	_ = f.repo.InsertJob(context.Background(), ForgeJob{
		ID: "stale-pending", AccountID: "acct_1", Status: StatusPending,
		BillingState: BillingNone, CreatedAt: now, UpdatedAt: now,
	})
	queued := f.createQueued(t, "acct_2")

	f.clock.Advance(10 * time.Minute) // past both deadlines
	if err := f.svc.WatchdogOnce(context.Background()); err != nil {
		t.Fatalf("WatchdogOnce: %v", err)
	}

	pending, _ := f.repo.GetJob(context.Background(), "stale-pending")
	if pending.Status != StatusRejected || pending.FailReason != FailAcceptTimeout {
		t.Fatalf("pending = %s/%s", pending.Status, pending.FailReason)
	}
	got, _ := f.repo.GetJob(context.Background(), queued.ID)
	if got.Status != StatusFailed || got.FailReason != FailEnqueueLost || got.BillingState != BillingReleased {
		t.Fatalf("queued = %s/%s/%s", got.Status, got.FailReason, got.BillingState)
	}
	if f.wallet.count("release_free:") != 1 {
		t.Fatalf("release calls = %v", f.wallet.calls)
	}
}

// ---- CreditsReleased consumer (E6 ttl_sweep) ----

func TestHandleCreditsReleasedTTLSweep(t *testing.T) {
	f := newFixture(t)
	job := f.createQueued(t, "acct_1")

	payload, _ := json.Marshal(events.CreditsReleased{
		AccountID: "acct_1", ReservationID: job.ReservationID, Cause: "ttl_sweep",
	})
	env := bus.Envelope{EventID: "evt-1", EventType: events.EventCreditsReleased, Payload: payload}
	if err := f.svc.HandleCreditsReleased(context.Background(), env); err != nil {
		t.Fatalf("handle: %v", err)
	}
	got, _ := f.repo.GetJob(context.Background(), job.ID)
	if got.Status != StatusFailed || got.FailReason != FailTTLRelease || got.BillingState != BillingReleased {
		t.Fatalf("job = %s/%s/%s", got.Status, got.FailReason, got.BillingState)
	}
	if len(f.repo.EventsOfType(events.EventForgeFailed)) != 1 {
		t.Fatalf("ForgeFailed missing")
	}

	// Non-ttl causes and unknown reservations are ignored.
	other, _ := json.Marshal(events.CreditsReleased{ReservationID: job.ReservationID, Cause: "forge_fail"})
	if err := f.svc.HandleCreditsReleased(context.Background(), bus.Envelope{EventID: "evt-2", EventType: events.EventCreditsReleased, Payload: other}); err != nil {
		t.Fatalf("forge_fail cause: %v", err)
	}
	missing, _ := json.Marshal(events.CreditsReleased{ReservationID: "res-missing", Cause: "ttl_sweep"})
	if err := f.svc.HandleCreditsReleased(context.Background(), bus.Envelope{EventID: "evt-3", EventType: events.EventCreditsReleased, Payload: missing}); err != nil {
		t.Fatalf("unknown reservation: %v", err)
	}
}

// ---- skills surface ----

func (f *fixture) forgeSkill(t *testing.T, accountID string) (ForgeJob, Skill) {
	t.Helper()
	job := f.createQueued(t, accountID)
	f.reportEngrave(t, job.ID)
	if _, err := f.svc.Bill(context.Background(), job.ID, ActionCommitFree, "bk-"+job.ID); err != nil {
		t.Fatalf("Bill: %v", err)
	}
	done, _ := f.repo.GetJob(context.Background(), job.ID)
	skill, err := f.repo.GetSkill(context.Background(), done.SkillID)
	if err != nil {
		t.Fatalf("skill: %v", err)
	}
	return done, skill
}

func TestArtifactURLOwnerCheck(t *testing.T) {
	f := newFixture(t)
	_, skill := f.forgeSkill(t, "acct_1")
	if err := f.store.Put(context.Background(), skill.ArtifactRef, []byte("{}"), "application/json"); err != nil {
		t.Fatalf("put: %v", err)
	}
	url, _, err := f.svc.ArtifactURL(context.Background(), skill.ID, "acct_1")
	if err != nil || url == "" {
		t.Fatalf("owner sign: url=%q err=%v", url, err)
	}
	if _, _, err := f.svc.ArtifactURL(context.Background(), skill.ID, "acct_2"); !errors.Is(err, ErrSkillNotOwned) {
		t.Fatalf("non-owner err = %v", err)
	}
}

func TestPublishUnpublishLifecycle(t *testing.T) {
	f := newFixture(t)
	_, skill := f.forgeSkill(t, "acct_1")

	published, err := f.svc.Publish(context.Background(), "acct_1", skill.ID, "9.90", "", "")
	if err != nil {
		t.Fatalf("Publish: %v", err)
	}
	if published.PublishState != PublishStatePublished || published.ListPrice != "9.90" {
		t.Fatalf("skill = %+v", published)
	}
	if len(f.repo.EventsOfType(events.EventSkillPublished)) != 1 {
		t.Fatalf("SkillPublished missing")
	}
	// Republish is idempotent on state: no second event.
	if _, err := f.svc.Publish(context.Background(), "acct_1", skill.ID, "9.90", "", ""); err != nil {
		t.Fatalf("republish: %v", err)
	}
	if len(f.repo.EventsOfType(events.EventSkillPublished)) != 1 {
		t.Fatalf("republish must not emit a second event")
	}

	if _, err := f.svc.Publish(context.Background(), "acct_2", skill.ID, "1.00", "", ""); !errors.Is(err, ErrSkillNotOwned) {
		t.Fatalf("non-owner publish err = %v", err)
	}

	unpublished, err := f.svc.Unpublish(context.Background(), "acct_1", skill.ID, "", "")
	if err != nil || unpublished.PublishState != PublishStateUnpublished {
		t.Fatalf("Unpublish = %+v err=%v", unpublished, err)
	}
	if len(f.repo.EventsOfType(events.EventSkillUnpublished)) != 1 {
		t.Fatalf("SkillUnpublished missing")
	}
}

// ---- ops surface ----

func TestOpsRetryOnlyNonTerminal(t *testing.T) {
	f := newFixture(t)
	job := f.createQueued(t, "acct_1")
	retried, err := f.svc.OpsRetryJob(context.Background(), job.ID, "stuck in queue")
	if err != nil {
		t.Fatalf("retry: %v", err)
	}
	if retried.Status != StatusQueued || len(f.queue.msgs) != 2 {
		t.Fatalf("retry = %s msgs=%d", retried.Status, len(f.queue.msgs))
	}
	if retried.BillingState != BillingReserved {
		t.Fatalf("retry must keep billing state, got %s", retried.BillingState)
	}

	done, _ := f.forgeSkill(t, "acct_2")
	if _, err := f.svc.OpsRetryJob(context.Background(), done.ID, "note"); err == nil {
		t.Fatalf("terminal retry must fail")
	}
}
