package nailforge

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/windborne/backend/internal/shared/bus"
	"github.com/windborne/backend/internal/shared/migraterunner"
)

// Guarded by TEST_FORGE_DB_URL (skipped when unset):
//
//	TEST_FORGE_DB_URL=postgres://... go test ./internal/nailforge/
func newIntegrationRepo(t *testing.T) *PGRepository {
	t.Helper()
	dsn := os.Getenv("TEST_FORGE_DB_URL")
	if dsn == "" {
		t.Skip("TEST_FORGE_DB_URL not set; skipping forge Postgres integration tests")
	}
	if err := migraterunner.Up(dsn, "forge"); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	t.Cleanup(pool.Close)
	for _, table := range []string{"forge_commit_intents", "forge_steps", "skills", "forge_jobs", "idempotency_keys", "outbox"} {
		if _, err := pool.Exec(context.Background(), "DELETE FROM "+table); err != nil {
			t.Fatalf("clean %s: %v", table, err)
		}
	}
	return NewPGRepository(pool)
}

func TestPGJobLifecycle(t *testing.T) {
	repo := newIntegrationRepo(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Microsecond)

	job := ForgeJob{
		ID: NewUUID(), AccountID: NewUUID(),
		IntentBrief: "integration forge", BriefHash: BriefHash("integration forge"),
		Status: StatusPending, BillingState: BillingNone,
		CreatedAt: now, UpdatedAt: now,
	}
	if err := repo.InsertJob(ctx, job); err != nil {
		t.Fatalf("insert: %v", err)
	}

	job.Status = StatusQueued
	job.QueuedAt = &now
	job.ReservationID = NewUUID()
	job.ReservationKind = ReservationKindFree
	job.BillingState = BillingReserved
	requested := newEvent(now, "ForgeRequested", job.ID, map[string]string{"forge_id": job.ID})
	if err := repo.UpdateJob(ctx, job, []bus.OutboxRow{requested}); err != nil {
		t.Fatalf("update: %v", err)
	}

	got, err := repo.GetJob(ctx, job.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Status != StatusQueued || got.BillingState != BillingReserved ||
		got.ReservationKind != ReservationKindFree || got.IntentBrief != "integration forge" {
		t.Fatalf("roundtrip mismatch: %+v", got)
	}
	byRes, err := repo.GetJobByReservation(ctx, job.ReservationID)
	if err != nil || byRes.ID != job.ID {
		t.Fatalf("by reservation: %+v err=%v", byRes, err)
	}

	active, err := repo.CountActiveJobs(ctx, job.AccountID)
	if err != nil || active != 1 {
		t.Fatalf("active = %d err=%v", active, err)
	}
}

func TestPGStepIdempotencyFloor(t *testing.T) {
	repo := newIntegrationRepo(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Microsecond)

	job := ForgeJob{
		ID: NewUUID(), AccountID: NewUUID(), IntentBrief: "steps",
		BriefHash: BriefHash("steps"), Status: StatusQueued,
		BillingState: BillingReserved, ReservationID: NewUUID(),
		ReservationKind: ReservationKindPaid, CreatedAt: now, UpdatedAt: now,
	}
	if err := repo.InsertJob(ctx, job); err != nil {
		t.Fatalf("insert: %v", err)
	}

	step := ForgeStep{
		ID: NewUUID(), JobID: job.ID, Node: NodeWind, State: "ok",
		Phase: PhaseClarifying, PhaseSeq: 1,
		Tokens: &TokenUsage{PromptTokens: 11, CompletionTokens: 7, CostUSD: 0.001},
		At:     now,
	}
	job.Status = StatusForging
	inserted, err := repo.RecordStep(ctx, step, &job, nil)
	if err != nil || !inserted {
		t.Fatalf("first record = %v/%v", inserted, err)
	}
	step.ID = NewUUID() // same (job, node, seq) under a new row id
	inserted, err = repo.RecordStep(ctx, step, &job, nil)
	if err != nil || inserted {
		t.Fatalf("duplicate record = %v/%v, want skipped", inserted, err)
	}
	steps, err := repo.JobSteps(ctx, job.ID)
	if err != nil || len(steps) != 1 {
		t.Fatalf("steps = %d err=%v", len(steps), err)
	}
	if steps[0].Tokens == nil || steps[0].Tokens.PromptTokens != 11 {
		t.Fatalf("tokens roundtrip: %+v", steps[0].Tokens)
	}
}

func TestPGEngraveIntentLanding(t *testing.T) {
	repo := newIntegrationRepo(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Microsecond)

	job := ForgeJob{
		ID: NewUUID(), AccountID: NewUUID(), IntentBrief: "land",
		BriefHash: BriefHash("land"), Status: StatusForging,
		BillingState: BillingCommitted, ReservationID: NewUUID(),
		ReservationKind: ReservationKindPaid, CreatedAt: now, UpdatedAt: now,
	}
	if err := repo.InsertJob(ctx, job); err != nil {
		t.Fatalf("insert: %v", err)
	}
	intent := CommitIntent{
		ForgeID: job.ID, ReservationID: job.ReservationID, Action: ActionCommit,
		SkillPayload: SkillPayload{
			Name: "landed-skill", Version: "1.0.0",
			Manifest:    map[string]any{"entry": "skill.md"},
			ArtifactRef: "skills/" + job.ID + "/bundle.json",
		},
		CommittedAt: now,
	}
	if err := repo.InsertCommitIntent(ctx, intent); err != nil {
		t.Fatalf("intent: %v", err)
	}
	if err := repo.InsertCommitIntent(ctx, intent); err != nil {
		t.Fatalf("intent replay must be idempotent: %v", err)
	}

	unlanded, err := repo.UnlandedIntents(ctx, now.Add(time.Second), 10)
	if err != nil || len(unlanded) != 1 {
		t.Fatalf("unlanded = %d err=%v", len(unlanded), err)
	}

	skill := Skill{
		ID: NewUUID(), AccountID: job.AccountID, ForgeJobID: job.ID,
		Name: "landed-skill", Version: "1.0.0",
		Manifest:    map[string]any{"entry": "skill.md"},
		ArtifactRef: intent.SkillPayload.ArtifactRef,
		DocStatus:   DocStatusPending, BundleState: BundleNailOnly,
		PublishState: PublishStateUnpublished,
		CreatedAt:    now, UpdatedAt: now,
	}
	job.Status = StatusDone
	job.SkillID = skill.ID
	if err := repo.LandIntent(ctx, job, skill, nil); err != nil {
		t.Fatalf("land: %v", err)
	}

	count, err := repo.CountUnlanded(ctx, now.Add(time.Second))
	if err != nil || count != 0 {
		t.Fatalf("unlanded after landing = %d err=%v", count, err)
	}
	landed, err := repo.GetCommitIntent(ctx, job.ID)
	if err != nil || !landed.SkillsLanded {
		t.Fatalf("intent = %+v err=%v", landed, err)
	}
	gotSkill, err := repo.GetSkill(ctx, skill.ID)
	if err != nil || gotSkill.ArtifactRef != skill.ArtifactRef {
		t.Fatalf("skill = %+v err=%v", gotSkill, err)
	}

	// uq_skills_artifact floor: a second skill with the same artifact must
	// surface a unique violation for the landIntent resync path.
	dup := skill
	dup.ID = NewUUID()
	if err := repo.LandIntent(ctx, job, dup, nil); err == nil {
		t.Fatalf("duplicate artifact landing must fail")
	}
}
