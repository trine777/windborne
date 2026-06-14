package nailforge

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"github.com/windborne/backend/internal/shared/events"
	"github.com/windborne/backend/internal/shared/httpapi"
)

// ---- A. attachment upload (forge-0008 §A) ----

const (
	clarifyMaxQuestions = 5
	clarifySweepBatch   = 50
	clarifySweepEvery   = time.Minute
)

type UploadAttachmentInput struct {
	AccountID   string
	DraftID     string // optional; server-generated when empty
	Filename    string
	ContentType string
	Data        []byte
}

type AttachmentResult struct {
	DraftID    string         `json:"draft_id"`
	Attachment AttachmentView `json:"attachment"`
}

// UploadAttachment stores one reference attachment to the object store and
// records its forge_attachments row. Text-class content is extracted for
// the pipeline; binary (pdf/image) is recorded metadata-only. Ownership is
// the JWT subject; attachments stay unbound until POST /v1/forge binds the
// draft. Type/size/count limits are enforced here (api_spec §5).
func (s *Service) UploadAttachment(ctx context.Context, input UploadAttachmentInput) (AttachmentResult, error) {
	if strings.TrimSpace(input.AccountID) == "" {
		return AttachmentResult{}, ErrValidation
	}
	kind, ok := AttachmentKindFor(input.ContentType)
	if !ok {
		return AttachmentResult{}, ErrUploadNotSupported
	}
	if len(input.Data) == 0 {
		return AttachmentResult{}, coded(httpapi.CodeValidationError, "attachment is empty")
	}
	if s.cfg.AttachmentMaxBytes > 0 && int64(len(input.Data)) > s.cfg.AttachmentMaxBytes {
		return AttachmentResult{}, ErrUploadNotSupported
	}
	draftID := strings.TrimSpace(input.DraftID)
	if draftID == "" {
		draftID = s.newID()
	} else if !isUUID(draftID) {
		return AttachmentResult{}, ErrValidation
	}

	count, err := s.repo.CountAttachmentsByDraft(ctx, input.AccountID, draftID)
	if err != nil {
		return AttachmentResult{}, err
	}
	if s.cfg.AttachmentMaxCount > 0 && count >= s.cfg.AttachmentMaxCount {
		return AttachmentResult{}, coded(httpapi.CodeValidationError, "attachment count limit reached")
	}

	id := s.newID()
	key := AttachmentObjectKey(draftID, id, input.Filename)
	if err := s.store.Put(ctx, key, input.Data, normalizeContentType(input.ContentType)); err != nil {
		return AttachmentResult{}, coded(httpapi.CodeObjectStoreUnavail, "object store put failed")
	}

	extracted := ""
	if kind == AttachmentKindText {
		extracted = capRunes(string(input.Data), attachmentTextCap)
	}
	now := s.now().UTC()
	a := Attachment{
		ID: id, DraftID: draftID, AccountID: input.AccountID,
		Filename: filenameOrDefault(input.Filename), ContentType: normalizeContentType(input.ContentType),
		SizeBytes: int64(len(input.Data)), ObjectKey: key, Kind: kind,
		ExtractedText: extracted, CreatedAt: now,
	}
	if err := s.repo.InsertAttachment(ctx, a); err != nil {
		return AttachmentResult{}, err
	}
	s.metrics.AttachmentUploaded()
	return AttachmentResult{DraftID: draftID, Attachment: attachmentView(a)}, nil
}

func filenameOrDefault(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "attachment"
	}
	if len([]rune(name)) > 200 {
		name = string([]rune(name)[:200])
	}
	return name
}

func attachmentView(a Attachment) AttachmentView {
	return AttachmentView{
		ID: a.ID, Filename: a.Filename, ContentType: a.ContentType,
		Kind: a.Kind, SizeBytes: a.SizeBytes,
	}
}

// ListDraftAttachments returns the owner's attachments for a draft (submit
// page echo / delete pre-check).
func (s *Service) ListDraftAttachments(ctx context.Context, accountID, draftID string) ([]AttachmentView, error) {
	if strings.TrimSpace(accountID) == "" || strings.TrimSpace(draftID) == "" {
		return nil, ErrValidation
	}
	attaches, err := s.repo.ListAttachmentsByDraft(ctx, accountID, draftID)
	if err != nil {
		return nil, err
	}
	out := make([]AttachmentView, 0, len(attaches))
	for _, a := range attaches {
		out = append(out, attachmentView(a))
	}
	return out, nil
}

// DeleteAttachment removes an unbound attachment owned by the caller.
func (s *Service) DeleteAttachment(ctx context.Context, accountID, id string) error {
	if strings.TrimSpace(accountID) == "" || strings.TrimSpace(id) == "" {
		return ErrValidation
	}
	return s.repo.DeleteAttachment(ctx, id, accountID)
}

// ForgeAttachments is the worker read of a job's bound attachments
// (internal; includes extracted text so the worker injects user-brought
// ore without an object-store round trip).
func (s *Service) ForgeAttachments(ctx context.Context, forgeID string) ([]Attachment, error) {
	if strings.TrimSpace(forgeID) == "" {
		return nil, ErrValidation
	}
	return s.repo.ListAttachmentsByForge(ctx, forgeID)
}

// ---- B. intent clarification (forge-0008 §B) ----

// RaiseClarify is the worker callback that pauses a forge for owner
// clarification: it records the pending turn and flips the job to
// clarifying. The reservation stays held (no charge until commit). A
// terminal/done job rejects with ForgeSessionClosed.
func (s *Service) RaiseClarify(ctx context.Context, forgeID string, questions []string) (ClarifyTurn, error) {
	cleaned := make([]string, 0, len(questions))
	for _, q := range questions {
		if q = strings.TrimSpace(q); q != "" {
			cleaned = append(cleaned, q)
		}
		if len(cleaned) >= clarifyMaxQuestions {
			break
		}
	}
	if len(cleaned) == 0 {
		return ClarifyTurn{}, coded(httpapi.CodeValidationError, "at least one clarify question is required")
	}
	job, err := s.repo.GetJob(ctx, forgeID)
	if err != nil {
		return ClarifyTurn{}, err
	}
	if job.Terminal() || job.Status == StatusDone {
		return ClarifyTurn{}, ErrForgeSessionClosed
	}
	turns, err := s.repo.ClarifyTurns(ctx, forgeID)
	if err != nil {
		return ClarifyTurn{}, err
	}
	now := s.now().UTC()
	turn := ClarifyTurn{
		ID: s.newID(), ForgeID: forgeID, TurnSeq: len(turns) + 1,
		Questions: cleaned, Status: ClarifyPending, CreatedAt: now,
	}
	job.Status = StatusClarifying
	job.UpdatedAt = now
	if err := s.repo.RaiseClarify(ctx, job, turn); err != nil {
		return ClarifyTurn{}, err
	}
	s.metrics.ClarifyTurn("raised")
	return turn, nil
}

type AnswerClarifyInput struct {
	TurnID string
	Answer string
	Skip   bool
}

// AnswerClarify settles the open clarify turn (answered or skipped), flips
// the job back to queued and re-enqueues it for the worker. Guards:
// non-clarifying/terminal -> ForgeSessionClosed; not the latest pending
// turn -> ClarifyTurnStale. Billing is untouched (the hold persists; no
// charge happens during clarification).
func (s *Service) AnswerClarify(ctx context.Context, accountID, forgeID string, input AnswerClarifyInput) (JobView, error) {
	job, err := s.ownedJob(ctx, accountID, forgeID)
	if err != nil {
		return JobView{}, err
	}
	if job.Status != StatusClarifying {
		return JobView{}, ErrForgeSessionClosed
	}
	if !input.Skip && strings.TrimSpace(input.Answer) == "" {
		return JobView{}, coded(httpapi.CodeValidationError, "answer is required unless skipping")
	}
	turn, err := s.repo.LatestClarifyTurn(ctx, forgeID)
	if err != nil {
		return JobView{}, err
	}
	if turn.Status != ClarifyPending || turn.ID != input.TurnID {
		return JobView{}, ErrClarifyTurnStale
	}

	now := s.now().UTC()
	turn.Answer = strings.TrimSpace(input.Answer)
	turn.Status = ClarifyAnswered
	if input.Skip {
		turn.Status = ClarifySkipped
	}
	turn.AnsweredAt = &now

	job.Status = StatusQueued
	job.QueuedAt = &now
	job.UpdatedAt = now
	if err := s.repo.AnswerClarify(ctx, turn, job); err != nil {
		return JobView{}, err
	}
	if err := s.queue.EnqueueForgeJob(ctx, events.ForgeJobMessage{
		ForgeID: forgeID, AccountID: job.AccountID, IntentBrief: job.IntentBrief,
		MaterialsRef: job.MaterialsRef, IdempotencyKey: forgeID, ClarifyRound: turn.TurnSeq,
	}); err != nil {
		// Re-enqueue lost: leave the job queued for the accept watchdog
		// (QUEUE_DEADLINE) to release with zero charge.
		s.logger.Warn("clarify re-enqueue failed", slog.String("forge_id", forgeID), slog.String("error", err.Error()))
		return JobView{}, ErrQueueSaturated
	}
	if input.Skip {
		s.metrics.ClarifyTurn("skipped")
	} else {
		s.metrics.ClarifyTurn("answered")
	}
	return s.Job(ctx, accountID, forgeID)
}

// ClarifyHistory is the worker read of a job's clarify turns (internal):
// the worker folds answered turns into the wind context and counts rounds
// used against CLARIFY_MAX_ROUNDS.
func (s *Service) ClarifyHistory(ctx context.Context, forgeID string) ([]ClarifyTurn, error) {
	if strings.TrimSpace(forgeID) == "" {
		return nil, ErrValidation
	}
	return s.repo.ClarifyTurns(ctx, forgeID)
}

// RunClarifySweeper releases clarify jobs unanswered past CLARIFY_DEADLINE
// (zero charge), mirroring the accept watchdog discipline.
func (s *Service) RunClarifySweeper(ctx context.Context) {
	s.runPeriodic(ctx, clarifySweepEvery, func() {
		if err := s.ClarifySweepOnce(ctx); err != nil {
			s.logger.Error("clarify sweep round failed", slog.String("error", err.Error()))
		}
	})
}

func (s *Service) ClarifySweepOnce(ctx context.Context) error {
	before := s.now().UTC().Add(-s.cfg.ClarifyDeadline)
	turns, err := s.repo.PendingClarifyJobs(ctx, before, clarifySweepBatch)
	if err != nil {
		return err
	}
	acted, errs := 0, 0
	for _, turn := range turns {
		if err := s.expireClarifyTurn(ctx, turn); err != nil {
			errs++
			s.logger.Warn("clarify expire failed", slog.String("forge_id", turn.ForgeID), slog.String("error", err.Error()))
			continue
		}
		acted++
	}
	if acted > 0 || errs > 0 {
		s.logger.Info("clarify sweep round", slog.String("job", "clarify_sweep"),
			slog.Int("scanned", len(turns)), slog.Int("acted", acted), slog.Int("errors", errs))
	}
	s.JobRan("clarify_sweep")
	// The decomposition selection gate reuses status=clarifying but carries
	// no clarify turn, so its timeout sweep runs in the same loop
	// (forge_order_loop_spec §13.4).
	if err := s.DecompositionSweepOnce(ctx); err != nil {
		s.logger.Error("decompose sweep round failed", slog.String("error", err.Error()))
	}
	return nil
}

func (s *Service) expireClarifyTurn(ctx context.Context, turn ClarifyTurn) error {
	job, err := s.repo.GetJob(ctx, turn.ForgeID)
	if err != nil {
		return err
	}
	if job.Status != StatusClarifying {
		return nil // already resumed/settled
	}
	if err := s.releaseJobReservation(ctx, job); err != nil {
		return err
	}
	s.releaseExtras(ctx, &job)
	now := s.now().UTC()
	turn.Status = ClarifyExpired
	turn.AnsweredAt = &now
	if job.BillingState == BillingReserved {
		job.BillingState = BillingReleased
	}
	job.Status = StatusRejected
	job.FailReason = FailClarifyTimeout
	job.UpdatedAt = now
	if err := s.repo.ExpireClarify(ctx, turn, job, nil); err != nil {
		return err
	}
	s.metrics.ClarifyTurn("expired")
	s.metrics.JobTerminal(StatusRejected)
	return nil
}
