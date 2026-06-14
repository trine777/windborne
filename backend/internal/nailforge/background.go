package nailforge

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/windborne/backend/internal/shared/bus"
	"github.com/windborne/backend/internal/shared/events"
	"github.com/windborne/backend/internal/shared/httpapi"
)

const (
	watchdogInterval = time.Minute
	sweeperInterval  = 30 * time.Second
	sweepBatch       = 100
)

// RunWatchdog drives the acceptance watchdog loop (R3, 60s).
func (s *Service) RunWatchdog(ctx context.Context) {
	s.runPeriodic(ctx, watchdogInterval, func() {
		if err := s.WatchdogOnce(ctx); err != nil {
			s.logger.Error("accept watchdog round failed", slog.String("error", err.Error()))
		}
	})
}

// RunReconcileSweeper drives the engrave reconcile sweeper loop (R3, 30s).
func (s *Service) RunReconcileSweeper(ctx context.Context) {
	s.runPeriodic(ctx, sweeperInterval, func() {
		if err := s.ReconcileOnce(ctx); err != nil {
			s.logger.Error("engrave reconcile round failed", slog.String("error", err.Error()))
		}
	})
}

func (s *Service) runPeriodic(ctx context.Context, interval time.Duration, fn func()) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			fn()
		}
	}
}

// WatchdogOnce resolves stuck acceptances: pending past ACCEPT_DEADLINE
// (crash inside the acceptance window) and queued past QUEUE_DEADLINE
// (worker never pulled / enqueue lost).
func (s *Service) WatchdogOnce(ctx context.Context) error {
	now := s.now().UTC()
	acted, errs := 0, 0

	pending, err := s.repo.StaleJobs(ctx, StatusPending, now.Add(-s.cfg.AcceptDeadline), sweepBatch)
	if err != nil {
		return err
	}
	for _, job := range pending {
		if err := s.resolveStalePending(ctx, job); err != nil {
			errs++
			s.logger.Warn("watchdog pending resolve failed", slog.String("forge_id", job.ID), slog.String("error", err.Error()))
			continue
		}
		acted++
	}

	queued, err := s.repo.StaleJobs(ctx, StatusQueued, now.Add(-s.cfg.QueueDeadline), sweepBatch)
	if err != nil {
		return err
	}
	for _, job := range queued {
		if err := s.resolveStaleQueued(ctx, job); err != nil {
			errs++
			s.logger.Warn("watchdog queued resolve failed", slog.String("forge_id", job.ID), slog.String("error", err.Error()))
			continue
		}
		acted++
	}

	if acted > 0 || errs > 0 {
		s.logger.Info("accept watchdog round",
			slog.String("job", "accept_watchdog"),
			slog.Int("scanned", len(pending)+len(queued)),
			slog.Int("acted", acted), slog.Int("errors", errs))
	}
	s.JobRan("accept_watchdog")
	return nil
}

func (s *Service) resolveStalePending(ctx context.Context, job ForgeJob) error {
	// Local billing columns are the rebuilt billing-state truth: a crash
	// after reserve but before tx1 left billing_state=none while the
	// account may hold a reservation keyed ref_no=forge_id; that hold is
	// recovered by the account-side reservation TTL sweep (E6 link).
	if err := s.releaseJobReservation(ctx, job); err != nil {
		return err
	}
	s.releaseExtras(ctx, &job)
	if job.BillingState == BillingReserved {
		job.BillingState = BillingReleased
	}
	job.Status = StatusRejected
	job.FailReason = FailAcceptTimeout
	job.UpdatedAt = s.now().UTC()
	if err := s.repo.UpdateJob(ctx, job, nil); err != nil {
		return err
	}
	s.metrics.JobRejected(RejectAcceptTimeout)
	return nil
}

func (s *Service) resolveStaleQueued(ctx context.Context, job ForgeJob) error {
	if err := s.releaseJobReservation(ctx, job); err != nil {
		return err
	}
	s.releaseExtras(ctx, &job)
	now := s.now().UTC()
	if job.BillingState == BillingReserved {
		job.BillingState = BillingReleased
	}
	job.Status = StatusFailed
	job.FailReason = FailEnqueueLost
	job.UpdatedAt = now
	failed := newEvent(now, events.EventForgeFailed, job.ID, events.ForgeFailed{
		ForgeID: job.ID, AccountID: job.AccountID, FailReason: FailEnqueueLost,
	})
	if err := s.repo.UpdateJob(ctx, job, []bus.OutboxRow{failed}); err != nil {
		return err
	}
	s.metrics.JobTerminal(StatusFailed)
	return nil
}

// ReconcileOnce lands unlanded commit intents past ENGRAVE_GRACE (R3) and
// refreshes the orphan gauge.
func (s *Service) ReconcileOnce(ctx context.Context) error {
	cutoff := s.now().UTC().Add(-s.cfg.EngraveGrace)
	intents, err := s.repo.UnlandedIntents(ctx, cutoff, sweepBatch)
	if err != nil {
		return err
	}
	landed, errs := 0, 0
	for _, intent := range intents {
		job, err := s.repo.GetJob(ctx, intent.ForgeID)
		if err != nil {
			errs++
			s.logger.Error("reconcile: job missing for intent", slog.String("forge_id", intent.ForgeID), slog.String("error", err.Error()))
			continue
		}
		if _, err := s.landIntent(ctx, job, intent); err != nil {
			errs++
			s.logger.Error("reconcile: land intent failed", slog.String("forge_id", intent.ForgeID), slog.String("error", err.Error()))
			continue
		}
		landed++
	}
	remaining, err := s.repo.CountUnlanded(ctx, cutoff)
	if err != nil {
		return err
	}
	s.metrics.SetOrphanIntents(remaining)
	if len(intents) > 0 {
		s.logger.Info("engrave reconcile round",
			slog.String("job", "engrave_reconcile"),
			slog.Int("scanned", len(intents)), slog.Int("acted", landed),
			slog.Int("errors", errs), slog.Int("orphans", remaining))
	}
	s.JobRan("engrave_reconcile")
	return nil
}

// HandleCreditsReleased consumes E6 on durable forge-credits_released:
// only cause=ttl_sweep acts, flipping a still-running job to
// failed(ttl_release); idempotent by reservation_id.
func (s *Service) HandleCreditsReleased(ctx context.Context, env bus.Envelope) error {
	var payload events.CreditsReleased
	if err := json.Unmarshal(env.Payload, &payload); err != nil {
		return err
	}
	if payload.Cause != "ttl_sweep" {
		return nil
	}
	job, err := s.repo.GetJobByReservation(ctx, payload.ReservationID)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if job.Terminal() && job.BillingState != BillingReserved {
		return nil
	}
	now := s.now().UTC()
	s.releaseExtras(ctx, &job)
	job.BillingState = BillingReleased
	var rows []bus.OutboxRow
	if !job.Terminal() {
		job.Status = StatusFailed
		job.FailReason = FailTTLRelease
		rows = append(rows, newEvent(now, events.EventForgeFailed, job.ID, events.ForgeFailed{
			ForgeID: job.ID, AccountID: job.AccountID, FailReason: FailTTLRelease,
		}))
		s.metrics.JobTerminal(StatusFailed)
	}
	job.UpdatedAt = now
	return s.repo.UpdateJob(ctx, job, rows)
}

// ---- operator surface (api_spec §9) ----

type OpsJobItem struct {
	ForgeID       string    `json:"forge_id"`
	AccountID     string    `json:"account_id"`
	Status        string    `json:"status"`
	Phase         string    `json:"phase,omitempty"`
	TokenCost     int       `json:"token_cost"`
	FailReason    string    `json:"fail_reason,omitempty"`
	ReservationID string    `json:"reservation_id,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

func (s *Service) OpsForgeJobs(ctx context.Context, status string, cursor *httpapi.Cursor, limit int) (httpapi.Page[OpsJobItem], error) {
	jobs, err := s.repo.ListJobs(ctx, "", status, cursor, limit+1)
	if err != nil {
		return httpapi.Page[OpsJobItem]{}, err
	}
	items := make([]OpsJobItem, 0, len(jobs))
	for _, job := range jobs {
		item := OpsJobItem{
			ForgeID: job.ID, AccountID: job.AccountID, Status: job.Status,
			FailReason: job.FailReason, ReservationID: job.ReservationID, CreatedAt: job.CreatedAt,
		}
		steps, err := s.repo.JobSteps(ctx, job.ID)
		if err != nil {
			return httpapi.Page[OpsJobItem]{}, err
		}
		for _, step := range steps {
			item.Phase = step.Phase
			if step.Tokens != nil {
				item.TokenCost += step.Tokens.Total()
			}
		}
		items = append(items, item)
	}
	return httpapi.NewPage(items, limit, func(i OpsJobItem) (time.Time, string) { return i.CreatedAt, i.ForgeID }), nil
}

type OpsArtifactItem struct {
	SkillID          string         `json:"skill_id"`
	ArtifactRef      string         `json:"artifact_ref"`
	ObjectHeadStatus string         `json:"object_head_status"`
	ManifestSummary  map[string]any `json:"manifest_summary"`
	CreatedAt        time.Time      `json:"created_at"`
}

func (s *Service) OpsArtifacts(ctx context.Context, cursor *httpapi.Cursor, limit int) (httpapi.Page[OpsArtifactItem], error) {
	skills, err := s.repo.ListSkills(ctx, "", cursor, limit+1)
	if err != nil {
		return httpapi.Page[OpsArtifactItem]{}, err
	}
	items := make([]OpsArtifactItem, 0, len(skills))
	for _, skill := range skills {
		status := "ok"
		exists, err := s.store.Head(ctx, skill.ArtifactRef)
		switch {
		case err != nil:
			status = "error"
		case !exists:
			status = "missing"
		}
		items = append(items, OpsArtifactItem{
			SkillID: skill.ID, ArtifactRef: skill.ArtifactRef, ObjectHeadStatus: status,
			ManifestSummary: map[string]any{"name": skill.Name, "version": skill.Version},
			CreatedAt:       skill.CreatedAt,
		})
	}
	return httpapi.NewPage(items, limit, func(i OpsArtifactItem) (time.Time, string) { return i.CreatedAt, i.SkillID }), nil
}

var errOpsTerminalGuard = &Error{Code: "Conflict", Message: "job is in a terminal state", Status: 409}

// OpsRetryJob re-enqueues a non-terminal job, keeping the billing state
// intact (api_spec §9.2 guard).
func (s *Service) OpsRetryJob(ctx context.Context, id, note string) (ForgeJob, error) {
	job, err := s.repo.GetJob(ctx, id)
	if err != nil {
		return ForgeJob{}, err
	}
	if job.Terminal() {
		return ForgeJob{}, errOpsTerminalGuard
	}
	if err := s.queue.EnqueueForgeJob(ctx, events.ForgeJobMessage{
		ForgeID: job.ID, AccountID: job.AccountID,
		IntentBrief: job.IntentBrief, MaterialsRef: job.MaterialsRef, IdempotencyKey: job.ID,
	}); err != nil {
		return ForgeJob{}, ErrQueueSaturated
	}
	now := s.now().UTC()
	job.Status = StatusQueued
	job.QueuedAt = &now
	job.UpdatedAt = now
	if err := s.repo.UpdateJob(ctx, job, nil); err != nil {
		return ForgeJob{}, err
	}
	s.audit(ctx, "ops_forge_job_retry", note, job.ID, job.Status)
	return job, nil
}

func (s *Service) OpsAbandonJob(ctx context.Context, id, note string) (ForgeJob, error) {
	job, err := s.repo.GetJob(ctx, id)
	if err != nil {
		return ForgeJob{}, err
	}
	job, err = s.abandonJob(ctx, job)
	if err != nil {
		return ForgeJob{}, err
	}
	s.audit(ctx, "ops_forge_job_abandon", note, job.ID, job.Status)
	return job, nil
}

// OpsReSignSkillURL re-runs the owner predicate before signing (§9.2:
// never bypass the dual-authority semantics).
func (s *Service) OpsReSignSkillURL(ctx context.Context, skillID, accountID, note string) (string, time.Time, error) {
	if accountID == "" {
		return "", time.Time{}, coded(httpapi.CodeValidationError, "account_id is required")
	}
	url, expiresAt, err := s.ArtifactURL(ctx, skillID, accountID)
	if err != nil {
		return "", time.Time{}, err
	}
	s.audit(ctx, "ops_skill_re_sign_url", note, skillID, "signed")
	return url, expiresAt, nil
}

type OpsOutboxView struct {
	Service                string  `json:"service"`
	UnsentCount            int64   `json:"unsent_count"`
	OldestUnsentAgeSeconds float64 `json:"oldest_unsent_age_seconds"`
}

func (s *Service) OpsOutbox(ctx context.Context) (OpsOutboxView, error) {
	view := OpsOutboxView{Service: "nailforge-control"}
	if s.OutboxStats == nil {
		return view, nil
	}
	unsent, oldest, err := s.OutboxStats(ctx)
	if err != nil {
		return OpsOutboxView{}, err
	}
	view.UnsentCount = unsent
	view.OldestUnsentAgeSeconds = oldest.Seconds()
	return view, nil
}

func (s *Service) audit(ctx context.Context, action, note, target, result string) {
	s.logger.InfoContext(ctx, action,
		slog.Bool("audit", true),
		slog.String("note", note),
		slog.String("target", target),
		slog.String("result", result))
}
