package nailforge

import (
	"context"
	"errors"
	"log/slog"
	"sort"
	"strings"

	"github.com/windborne/backend/internal/shared/events"
	"github.com/windborne/backend/internal/shared/httpapi"
)

// Decomposition selection-gate actions (forge_order_loop_spec §13.4): the
// owner either keeps the full proposed plan at its tier (continue) or trims
// a subset of packages to land on a cheaper tier (subset).
const (
	DecompActionContinue = "continue"
	DecompActionSubset   = "subset"
)

const (
	decompMaxPackagesPerNode = 50       // hard ceiling on a single LLM proposal
	decompSweepBatch         = 50       // decompose-timeout sweep page size
	decompPackageTitleCap    = 200      // rune cap per package title
)

// DecompTier is the billed-tier projection of a package count under the
// ladder (forge_order_loop_spec §13.4): units (500 reservation units),
// credits, and over_limit when the count breaks the ceiling.
type DecompTier struct {
	Count     int  `json:"count"`
	Units     int  `json:"units"`
	Credits   int64 `json:"credits"`
	OverLimit bool `json:"over_limit"`
}

func (s *Service) decompTier(count int) DecompTier {
	units, overLimit := DecompUnits(count, s.cfg.decompPerUnit(), s.cfg.decompMaxUnits())
	return DecompTier{Count: count, Units: units, Credits: int64(units) * PaidForgeAmount, OverLimit: overLimit}
}

// decompMaxPackages is the inclusive ceiling on billable packages
// (PackagesPerUnit * MaxUnits; default 5*3 = 15).
func (s *Service) decompMaxPackages() int {
	return s.cfg.decompPerUnit() * s.cfg.decompMaxUnits()
}

// DecompositionResult is the worker-facing verdict of recording a plan: the
// proposed count, the tier it lands on, and whether the selection gate was
// opened (gate_required) so the worker pauses instead of proceeding to fire.
type DecompositionResult struct {
	ProposedCount int    `json:"proposed_count"`
	BilledUnits   int    `json:"billed_units"`
	BilledCount   int    `json:"billed_count"`
	GateRequired  bool   `json:"gate_required"`
	OverLimit     bool   `json:"over_limit"`
	Status        string `json:"status"`
}

// DecompositionView is the owner/timeline echo of the settled (or pending)
// plan (api_spec confirm-gate contract).
type DecompositionView struct {
	Packages        []DecompositionPackage `json:"packages"`
	ProposedCount   int                    `json:"proposed_count"`
	Status          string                 `json:"status"`
	SelectedIndices []int                  `json:"selected_indices,omitempty"`
	BilledCount     int                    `json:"billed_count,omitempty"`
	BilledUnits     int                    `json:"billed_units,omitempty"`
	Credits         int64                  `json:"credits,omitempty"`
}

func newDecompositionView(d *Decomposition) *DecompositionView {
	if d == nil {
		return nil
	}
	view := &DecompositionView{
		Packages:        d.Packages,
		ProposedCount:   d.ProposedCount,
		Status:          d.Status,
		SelectedIndices: d.SelectedIndices,
		BilledCount:     d.BilledCount,
		BilledUnits:     d.BilledUnits,
	}
	if d.BilledUnits > 0 {
		view.Credits = int64(d.BilledUnits) * PaidForgeAmount
	}
	return view
}

// PendingDecompositionView is the open selection gate surfaced to the owner
// (confirm-gate response): the full proposed package list plus the tier
// math for the two choices -- continue at the current tier, or trim a
// subset down to a cheaper tier (forge_order_loop_spec §13.4).
type PendingDecompositionView struct {
	Packages      []DecompositionPackage `json:"packages"`
	ProposedCount int                    `json:"proposed_count"`
	// CurrentTier is what `continue` would bill (units/credits for the full
	// proposed count); OverLimit means continue is blocked and the owner
	// MUST trim to <= MaxPackages.
	CurrentTier DecompTier `json:"current_tier"`
	// PackagesPerUnit / MaxUnits / MaxPackages expose the ladder so the UI
	// can render the tier thresholds without hard-coding them.
	PackagesPerUnit int   `json:"packages_per_unit"`
	MaxUnits        int   `json:"max_units"`
	MaxPackages     int   `json:"max_packages"`
	UnitCredits     int64 `json:"unit_credits"`
}

func (s *Service) pendingDecompositionView(d *Decomposition) *PendingDecompositionView {
	return &PendingDecompositionView{
		Packages:        d.Packages,
		ProposedCount:   d.ProposedCount,
		CurrentTier:     s.decompTier(d.ProposedCount),
		PackagesPerUnit: s.cfg.decompPerUnit(),
		MaxUnits:        s.cfg.decompMaxUnits(),
		MaxPackages:     s.decompMaxPackages(),
		UnitCredits:     PaidForgeAmount,
	}
}

// sanitizeDecompPackages trims/validates the proposed package list: blank
// titles are dropped, titles capped, and the whole list capped at a sane
// per-node ceiling so a runaway LLM proposal cannot blow the jsonb column.
func sanitizeDecompPackages(packages []DecompositionPackage) []DecompositionPackage {
	out := make([]DecompositionPackage, 0, len(packages))
	for _, p := range packages {
		title := strings.TrimSpace(p.Title)
		if title == "" {
			continue
		}
		if r := []rune(title); len(r) > decompPackageTitleCap {
			title = string(r[:decompPackageTitleCap])
		}
		resp := make([]string, 0, len(p.Responsibilities))
		for _, r := range p.Responsibilities {
			if r = strings.TrimSpace(r); r != "" {
				resp = append(resp, r)
			}
		}
		out = append(out, DecompositionPackage{Title: title, Responsibilities: resp})
		if len(out) >= decompMaxPackagesPerNode {
			break
		}
	}
	return out
}

// RecordDecomposition is the decompose-node callback (worker): it persists
// the proposed packages, computes the billed tier on the package count, and
// either auto-decides (N <= PackagesPerUnit -> 1 unit, the primary
// reservation already covers it, no gate) or opens the selection gate
// (N > PackagesPerUnit -> status=clarifying; the owner must choose the tier
// or trim a subset before any extra reservation is placed and billing
// commits). Idempotent: a replay after the plan is decided returns the
// settled tier without re-opening the gate.
func (s *Service) RecordDecomposition(ctx context.Context, forgeID string, packages []DecompositionPackage) (DecompositionResult, error) {
	if strings.TrimSpace(forgeID) == "" {
		return DecompositionResult{}, ErrValidation
	}
	cleaned := sanitizeDecompPackages(packages)
	if len(cleaned) == 0 {
		return DecompositionResult{}, coded(httpapi.CodeValidationError, "at least one decomposition package is required")
	}
	job, err := s.repo.GetJob(ctx, forgeID)
	if err != nil {
		return DecompositionResult{}, err
	}
	if job.Terminal() || job.Status == StatusDone {
		return DecompositionResult{}, ErrForgeSessionClosed
	}
	// Idempotent resume: a decided plan is authoritative (the worker must
	// not re-propose, so N never drifts across redeliveries).
	if job.Decomposition != nil && job.Decomposition.Status == DecompDecided {
		d := job.Decomposition
		return DecompositionResult{
			ProposedCount: d.ProposedCount, BilledUnits: d.BilledUnits,
			BilledCount: d.BilledCount, GateRequired: false, Status: DecompDecided,
		}, nil
	}

	proposed := len(cleaned)
	perUnit := s.cfg.decompPerUnit()
	units, overLimit := DecompUnits(proposed, perUnit, s.cfg.decompMaxUnits())
	now := s.now().UTC()

	// No gate: a single tier (N <= PackagesPerUnit). The primary 500
	// reservation already covers it, so auto-decide and let the worker
	// proceed straight to fire.
	if proposed <= perUnit {
		job.Decomposition = &Decomposition{
			Packages: cleaned, ProposedCount: proposed, Status: DecompDecided,
			BilledCount: proposed, BilledUnits: 1, DecidedAt: &now,
		}
		job.UpdatedAt = now
		if err := s.repo.UpdateJob(ctx, job, nil); err != nil {
			return DecompositionResult{}, err
		}
		s.metrics.DecompositionGate("auto")
		return DecompositionResult{
			ProposedCount: proposed, BilledUnits: 1, BilledCount: proposed,
			GateRequired: false, Status: DecompDecided,
		}, nil
	}

	// Gate: N > PackagesPerUnit -> pause for the owner. The plan is stored
	// pending; the tier is only the projection if they continue.
	job.Decomposition = &Decomposition{
		Packages: cleaned, ProposedCount: proposed, Status: DecompPending, BilledUnits: units,
	}
	job.Status = StatusClarifying
	job.UpdatedAt = now
	if err := s.repo.UpdateJob(ctx, job, nil); err != nil {
		return DecompositionResult{}, err
	}
	s.metrics.DecompositionGate("raised")
	return DecompositionResult{
		ProposedCount: proposed, BilledUnits: units, BilledCount: proposed,
		GateRequired: true, OverLimit: overLimit, Status: DecompPending,
	}, nil
}

// GetDecomposition is the worker read of a job's decomposition plan on
// resume (forge_order_loop_spec §13.4): a decided plan tells the worker the
// kept packages + billed tier so it proceeds to fire without re-proposing.
func (s *Service) GetDecomposition(ctx context.Context, forgeID string) (*Decomposition, error) {
	if strings.TrimSpace(forgeID) == "" {
		return nil, ErrValidation
	}
	job, err := s.repo.GetJob(ctx, forgeID)
	if err != nil {
		return nil, err
	}
	return job.Decomposition, nil
}

// DecideDecompositionInput is the owner's selection-gate answer.
type DecideDecompositionInput struct {
	Action      string
	KeepIndices []int
}

// DecideDecomposition settles the selection gate (forge_order_loop_spec
// §13.4): it resolves the billed tier from the owner's choice, places the
// extra paid reservation units (units-1 beyond the primary) all-or-nothing,
// flips the job back to queued and re-enqueues it. Billing commit happens
// only later at engrave -- the reservations are held now, charged then.
// Guards: non-clarifying/no-open-gate -> ForgeSessionClosed; over-ceiling
// continue/subset -> DECOMP_OVER_LIMIT; unaffordable extra -> ErrInsufficient
// (gate stays open so the owner can trim).
func (s *Service) DecideDecomposition(ctx context.Context, accountID, forgeID string, input DecideDecompositionInput) (JobView, error) {
	job, err := s.ownedJob(ctx, accountID, forgeID)
	if err != nil {
		return JobView{}, err
	}
	if job.Status != StatusClarifying {
		return JobView{}, ErrForgeSessionClosed
	}
	d := job.Decomposition
	if d == nil || d.Status != DecompPending {
		return JobView{}, ErrForgeSessionClosed
	}
	maxPackages := s.decompMaxPackages()

	var selectedIdx []int
	var billedCount int
	switch input.Action {
	case DecompActionContinue:
		if d.ProposedCount > maxPackages {
			return JobView{}, ErrDecompOverLimit
		}
		billedCount = d.ProposedCount
	case DecompActionSubset:
		idx, ierr := normalizeKeepIndices(input.KeepIndices, d.ProposedCount)
		if ierr != nil {
			return JobView{}, ierr
		}
		if len(idx) > maxPackages {
			return JobView{}, ErrDecompOverLimit
		}
		selectedIdx = idx
		billedCount = len(idx)
	default:
		return JobView{}, coded(httpapi.CodeValidationError, "action must be continue or subset")
	}

	units, _ := DecompUnits(billedCount, s.cfg.decompPerUnit(), s.cfg.decompMaxUnits())
	extras, rerr := s.reserveExtraUnits(ctx, job, units)
	if rerr != nil {
		if isInsufficient(rerr) {
			s.metrics.DecompositionGate("insufficient")
			return JobView{}, ErrInsufficient
		}
		return JobView{}, coded(httpapi.CodeProviderUnavailable, "wallet reserve failed")
	}

	now := s.now().UTC()
	d.Status = DecompDecided
	d.SelectedIndices = selectedIdx
	d.BilledCount = billedCount
	d.BilledUnits = units
	d.DecidedAt = &now
	job.Decomposition = d
	job.ExtraReservations = extras
	job.Status = StatusQueued
	job.QueuedAt = &now
	job.UpdatedAt = now
	if err := s.repo.UpdateJob(ctx, job, nil); err != nil {
		return JobView{}, err
	}

	// Re-enqueue from wind (mirrors the clarify-answer resume). The round
	// rides above the clarify-turn count so the Nats-Msg-Id is unique vs
	// any prior delivery (queue.go keys on forge_id:r<round>).
	turns, _ := s.repo.ClarifyTurns(ctx, forgeID)
	round := len(turns) + 1
	if err := s.queue.EnqueueForgeJob(ctx, events.ForgeJobMessage{
		ForgeID: forgeID, AccountID: job.AccountID, IntentBrief: job.IntentBrief,
		MaterialsRef: job.MaterialsRef, IdempotencyKey: forgeID, ClarifyRound: round,
	}); err != nil {
		// Re-enqueue lost: the decompose-timeout sweeper (CLARIFY_DEADLINE)
		// releases every held unit with zero charge.
		s.logger.Warn("decompose re-enqueue failed", slog.String("forge_id", forgeID), slog.String("error", err.Error()))
		return JobView{}, ErrQueueSaturated
	}
	s.metrics.DecompositionGate("decided")
	return s.Job(ctx, accountID, forgeID)
}

// normalizeKeepIndices dedups + sorts the owner's kept-package indices and
// validates each is in range; at least one must be kept.
func normalizeKeepIndices(indices []int, proposed int) ([]int, error) {
	seen := map[int]bool{}
	out := make([]int, 0, len(indices))
	for _, i := range indices {
		if i < 0 || i >= proposed {
			return nil, coded(httpapi.CodeValidationError, "selected package index out of range")
		}
		if seen[i] {
			continue
		}
		seen[i] = true
		out = append(out, i)
	}
	if len(out) == 0 {
		return nil, coded(httpapi.CodeValidationError, "select at least one package to keep")
	}
	sort.Ints(out)
	return out, nil
}

// reserveExtraUnits places the tier units beyond the primary (seq 2..units)
// as independent 500 paid reservations, idempotent on ref_no so a replay
// reuses the held units. All-or-nothing: a mid-way failure releases the
// units placed in THIS call and returns the error, leaving the gate open.
func (s *Service) reserveExtraUnits(ctx context.Context, job ForgeJob, units int) ([]ExtraReservation, error) {
	existing := map[int]ExtraReservation{}
	for _, e := range job.ExtraReservations {
		existing[e.Seq] = e
	}
	var placed []ExtraReservation
	out := make([]ExtraReservation, 0, units)
	for seq := 2; seq <= units; seq++ {
		if e, ok := existing[seq]; ok && e.State != ExtraReservationReleased {
			out = append(out, e)
			continue
		}
		res, err := s.wallet.Reserve(ctx, job.AccountID, PaidForgeAmount, ExtraRefNo(job.ID, seq))
		if err != nil {
			for _, p := range placed {
				s.releaseQuiet(ctx, Reservation{ID: p.ReservationID, Kind: p.Kind})
			}
			return nil, err
		}
		er := ExtraReservation{ReservationID: res.ID, Kind: ReservationKindPaid, Seq: seq, State: ExtraReservationReserved}
		placed = append(placed, er)
		out = append(out, er)
	}
	return out, nil
}

// commitExtras commits every still-reserved extra unit (paid), tolerating a
// not-held reply as an idempotent replay. Mutates each unit's state in
// place so the caller persists the committed marks.
func (s *Service) commitExtras(ctx context.Context, job *ForgeJob) error {
	for i := range job.ExtraReservations {
		e := &job.ExtraReservations[i]
		if e.State != ExtraReservationReserved {
			continue
		}
		err := s.wallet.Commit(ctx, e.ReservationID)
		if err != nil && !isResNotHeld(err) {
			return err
		}
		e.State = ExtraReservationCommitted
	}
	return nil
}

// releaseExtras releases every still-reserved extra unit, tolerating a
// not-held reply (already released/swept). Best-effort: a hard wallet error
// is logged and the unit left reserved for the account-side TTL backstop.
func (s *Service) releaseExtras(ctx context.Context, job *ForgeJob) {
	for i := range job.ExtraReservations {
		e := &job.ExtraReservations[i]
		if e.State != ExtraReservationReserved {
			continue
		}
		err := s.wallet.Release(ctx, e.ReservationID)
		if err != nil && !isResNotHeld(err) {
			s.logger.Warn("extra reservation release failed",
				slog.String("reservation_id", e.ReservationID), slog.String("error", err.Error()))
			continue
		}
		e.State = ExtraReservationReleased
	}
}

func isInsufficient(err error) bool { return errors.Is(err, WalletErrInsufficient) }
func isResNotHeld(err error) bool   { return errors.Is(err, WalletErrResNotHeld) }

// ---- decompose-timeout sweeper (forge_order_loop_spec §13.4) ----

// DecompositionSweepOnce releases decomposition gates left unanswered past
// CLARIFY_DEADLINE (zero charge), mirroring the clarify-timeout sweeper. It
// is invoked from the same periodic loop as the clarify sweep.
func (s *Service) DecompositionSweepOnce(ctx context.Context) error {
	before := s.now().UTC().Add(-s.cfg.ClarifyDeadline)
	jobs, err := s.repo.PendingDecompositionJobs(ctx, before, decompSweepBatch)
	if err != nil {
		return err
	}
	acted, errs := 0, 0
	for _, job := range jobs {
		if err := s.expireDecomposition(ctx, job); err != nil {
			errs++
			s.logger.Warn("decompose expire failed", slog.String("forge_id", job.ID), slog.String("error", err.Error()))
			continue
		}
		acted++
	}
	if acted > 0 || errs > 0 {
		s.logger.Info("decompose sweep round", slog.String("job", "decompose_sweep"),
			slog.Int("scanned", len(jobs)), slog.Int("acted", acted), slog.Int("errors", errs))
	}
	s.JobRan("decompose_sweep")
	return nil
}

func (s *Service) expireDecomposition(ctx context.Context, job ForgeJob) error {
	fresh, err := s.repo.GetJob(ctx, job.ID)
	if err != nil {
		return err
	}
	if fresh.Status != StatusClarifying || fresh.Decomposition == nil || fresh.Decomposition.Status != DecompPending {
		return nil // already resumed/settled
	}
	if err := s.releaseJobReservation(ctx, fresh); err != nil {
		return err
	}
	s.releaseExtras(ctx, &fresh)
	now := s.now().UTC()
	if fresh.BillingState == BillingReserved {
		fresh.BillingState = BillingReleased
	}
	fresh.Status = StatusRejected
	fresh.FailReason = FailDecomposeTimeout
	fresh.UpdatedAt = now
	if err := s.repo.UpdateJob(ctx, fresh, nil); err != nil {
		return err
	}
	s.metrics.DecompositionGate("expired")
	s.metrics.JobTerminal(StatusRejected)
	return nil
}
