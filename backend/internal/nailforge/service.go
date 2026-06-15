package nailforge

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/windborne/backend/internal/shared/bus"
	"github.com/windborne/backend/internal/shared/config"
	"github.com/windborne/backend/internal/shared/embedclient"
	"github.com/windborne/backend/internal/shared/events"
	"github.com/windborne/backend/internal/shared/httpapi"
	"github.com/windborne/backend/internal/shared/idem"
	"github.com/windborne/backend/internal/shared/objectstore"
)

// Settings is the runtime-tunable acceptance/billing knob set (R4 + R3).
type Settings struct {
	IntentMaxChars       int
	ForgeTokenBudget     int
	TokenGateBaseTokens  int
	TokenGateInputFactor int
	MaxActiveSessions    int
	MaxReforge           int
	AcceptDeadline       time.Duration
	QueueDeadline        time.Duration
	EngraveGrace         time.Duration
	SignedURLTTL         time.Duration

	// Intake (forge-0008).
	AttachmentMaxBytes int64
	AttachmentMaxCount int
	ClarifyEnabled     bool
	ClarifyMaxRounds   int
	ClarifyDeadline    time.Duration

	// Decomposition tier billing + selection gate (forge_order_loop_spec
	// §13.4).
	DecompEnabled         bool
	DecompPackagesPerUnit int
	DecompMaxUnits        int
}

func SettingsFromConfig(cfg config.Config) Settings {
	return Settings{
		IntentMaxChars:       cfg.IntentMaxChars,
		ForgeTokenBudget:     cfg.ForgeTokenBudget,
		TokenGateBaseTokens:  cfg.TokenGateBaseTokens,
		TokenGateInputFactor: cfg.TokenGateInputFactor,
		MaxActiveSessions:    cfg.MaxActiveSessionsPerAccount,
		MaxReforge:           cfg.MaxReforge,
		AcceptDeadline:       cfg.AcceptDeadline,
		QueueDeadline:        cfg.QueueDeadline,
		EngraveGrace:         cfg.EngraveGrace,
		SignedURLTTL:         cfg.SignedURLTTL,
		AttachmentMaxBytes:   cfg.AttachmentMaxBytes,
		AttachmentMaxCount:   cfg.AttachmentMaxCount,
		ClarifyEnabled:       cfg.ClarifyEnabled,
		ClarifyMaxRounds:     cfg.ClarifyMaxRounds,
		ClarifyDeadline:      cfg.ClarifyDeadline,
		DecompEnabled:         cfg.DecompEnabled,
		DecompPackagesPerUnit: cfg.DecompPackagesPerUnit,
		DecompMaxUnits:        cfg.DecompMaxUnits,
	}
}

// decompPerUnit/decompMaxUnits resolve the tier knobs with safe defaults so
// a zero-valued Settings (unit doubles) still ladders sanely.
func (s Settings) decompPerUnit() int {
	if s.DecompPackagesPerUnit > 0 {
		return s.DecompPackagesPerUnit
	}
	return 5
}

func (s Settings) decompMaxUnits() int {
	if s.DecompMaxUnits > 0 {
		return s.DecompMaxUnits
	}
	return 3
}

// IdemStore is the header:Idempotency-Key dedup floor port; satisfied by
// shared idem.Store (Postgres) and MemoryIdem (tests).
type IdemStore interface {
	Begin(ctx context.Context, key, endpoint, accountID, requestHash string) (replay bool, response []byte, err error)
	Complete(ctx context.Context, key string, response any) error
}

type memIdemEntry struct {
	requestHash string
	response    []byte
}

type MemoryIdem struct {
	mu sync.Mutex
	m  map[string]*memIdemEntry
}

func NewMemoryIdem() *MemoryIdem { return &MemoryIdem{m: map[string]*memIdemEntry{}} }

func (s *MemoryIdem) Begin(_ context.Context, key, _, _, requestHash string) (bool, []byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if entry, ok := s.m[key]; ok {
		if entry.requestHash != requestHash {
			return false, nil, idem.ErrKeyConflict
		}
		return true, entry.response, nil
	}
	s.m[key] = &memIdemEntry{requestHash: requestHash}
	return false, nil, nil
}

func (s *MemoryIdem) Complete(_ context.Context, key string, response any) error {
	raw, err := json.Marshal(response)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if entry, ok := s.m[key]; ok {
		entry.response = raw
	}
	return nil
}

// Service implements the nailforge-control use cases.
type Service struct {
	repo    Repository
	wallet  WalletClient
	queue   Enqueuer
	store   objectstore.Store
	idem    IdemStore
	metrics *Metrics
	logger  *slog.Logger
	cfg     Settings

	// embedder powers the semantic retrieval channel and the ingest-side
	// embedding hook (forge_order_loop_spec §9). nil = channel disabled;
	// runtime failures degrade to pure FTS and never block.
	embedder   embedclient.Client
	embedModel string

	// OutboxStats backs GET /internal/ops/outbox (wired from the runtime
	// outbox store; nil returns zeros).
	OutboxStats func(ctx context.Context) (unsent int64, oldestAge time.Duration, err error)
	// JobRan marks one background job round (silent-death sentinel).
	JobRan func(job string)

	now   func() time.Time
	newID func() string
}

type ServiceDeps struct {
	Repo       Repository
	Wallet     WalletClient
	Queue      Enqueuer
	Store      objectstore.Store
	Idem       IdemStore
	Metrics    *Metrics
	Logger     *slog.Logger
	Cfg        Settings
	Embedder   embedclient.Client // nil = semantic channel disabled
	EmbedModel string
	Now        func() time.Time
	NewID      func() string
}

func NewService(deps ServiceDeps) *Service {
	s := &Service{
		repo: deps.Repo, wallet: deps.Wallet, queue: deps.Queue, store: deps.Store,
		idem: deps.Idem, metrics: deps.Metrics, logger: deps.Logger, cfg: deps.Cfg,
		embedder: deps.Embedder, embedModel: deps.EmbedModel,
		now: deps.Now, newID: deps.NewID,
	}
	if s.now == nil {
		s.now = time.Now
	}
	if s.newID == nil {
		s.newID = NewUUID
	}
	if s.idem == nil {
		s.idem = NewMemoryIdem()
	}
	if s.logger == nil {
		s.logger = slog.Default()
	}
	if s.metrics == nil {
		s.metrics = &Metrics{}
	}
	if s.JobRan == nil {
		s.JobRan = func(string) {}
	}
	return s
}

// ---- acceptance (POST /v1/forge) ----

type CreateForgeInput struct {
	AccountID    string
	IntentBrief  string
	MaterialsRef string
	// AttachmentDraftID binds the account's still-unbound attachments of
	// this draft to the new forge job (forge-0008 §A).
	AttachmentDraftID string
	IdempotencyKey    string
	RequestHash       string
}

type AcceptResult struct {
	ForgeID string `json:"forge_id"`
	Status  string `json:"status"`
	// ErrorCode preserves a rejected acceptance for idempotent replays.
	ErrorCode string `json:"error_code,omitempty"`
}

var acceptanceErrors = map[string]*Error{
	ErrIntentRequired.Code:  ErrIntentRequired,
	ErrIntentTooLong.Code:   ErrIntentTooLong,
	ErrTokenBudgetL0.Code:   ErrTokenBudgetL0,
	ErrInsufficient.Code:    ErrInsufficient,
	ErrTooManySessions.Code: ErrTooManySessions,
	ErrQueueSaturated.Code:  ErrQueueSaturated,
}

// CreateForge runs the R2 acceptance sequence: shape gate -> active
// session gate -> L0 token gate -> reserve (free with paid downgrade) ->
// tx1 queued + ForgeRequested -> enqueue -> 202.
func (s *Service) CreateForge(ctx context.Context, input CreateForgeInput) (AcceptResult, error) {
	if strings.TrimSpace(input.AccountID) == "" {
		return AcceptResult{}, ErrValidation
	}

	finish := func(res AcceptResult, err error) (AcceptResult, error) {
		if input.IdempotencyKey != "" {
			var coded *Error
			if errors.As(err, &coded) {
				if _, ok := acceptanceErrors[coded.Code]; ok {
					_ = s.idem.Complete(ctx, acceptIdemKey(input.IdempotencyKey), AcceptResult{ErrorCode: coded.Code})
				}
			} else if err == nil {
				_ = s.idem.Complete(ctx, acceptIdemKey(input.IdempotencyKey), res)
			}
		}
		return res, err
	}

	if input.IdempotencyKey != "" {
		replay, stored, err := s.idem.Begin(ctx, acceptIdemKey(input.IdempotencyKey), "POST /v1/forge", input.AccountID, input.RequestHash)
		if errors.Is(err, idem.ErrKeyConflict) {
			return AcceptResult{}, coded(httpapi.CodeIdentityConflict, "idempotency key reused with a different request")
		}
		if err != nil {
			return AcceptResult{}, err
		}
		if replay {
			if stored == nil {
				return AcceptResult{}, coded(httpapi.CodeIdentityConflict, "request with this idempotency key is in flight")
			}
			var res AcceptResult
			if err := json.Unmarshal(stored, &res); err != nil {
				return AcceptResult{}, err
			}
			if res.ErrorCode != "" {
				return AcceptResult{}, acceptanceErrors[res.ErrorCode]
			}
			return res, nil
		}
	}

	// D2 shape gate.
	brief := strings.TrimSpace(input.IntentBrief)
	if brief == "" {
		return finish(AcceptResult{}, ErrIntentRequired)
	}
	if len([]rune(brief)) > s.cfg.IntentMaxChars {
		s.metrics.JobRejected(RejectIntentTooLong)
		return finish(AcceptResult{}, ErrIntentTooLong)
	}

	// Active session gate.
	active, err := s.repo.CountActiveJobs(ctx, input.AccountID)
	if err != nil {
		return AcceptResult{}, err
	}
	if active >= s.cfg.MaxActiveSessions {
		s.metrics.JobRejected(RejectTooManySessions)
		return finish(AcceptResult{}, ErrTooManySessions)
	}

	now := s.now().UTC()
	forgeID := s.newID()
	job := ForgeJob{
		ID: forgeID, AccountID: input.AccountID,
		IntentBrief: brief, MaterialsRef: strings.TrimSpace(input.MaterialsRef),
		BriefHash:    BriefHash(brief),
		Status:       StatusPending,
		BillingState: BillingNone,
		CreatedAt:    now, UpdatedAt: now,
	}

	// L0 coarse token gate (R4): est = BASE + ceil(chars/2) * FACTOR.
	chars := len([]rune(brief))
	est := s.cfg.TokenGateBaseTokens + ((chars+1)/2)*s.cfg.TokenGateInputFactor
	if est > s.cfg.ForgeTokenBudget {
		job.Status = StatusRejected
		job.FailReason = FailTokenBudget
		if err := s.repo.InsertJob(ctx, job); err != nil {
			return AcceptResult{}, err
		}
		s.metrics.TokenGateRejected("l0")
		s.metrics.JobRejected(RejectTokenGateL0)
		return finish(AcceptResult{}, ErrTokenBudgetL0)
	}

	// Persist the pending acceptance fact before the wallet hop so the
	// accept watchdog can resolve a crash in the reserve window (R3).
	if err := s.repo.InsertJob(ctx, job); err != nil {
		return AcceptResult{}, err
	}

	reservation, err := s.reserveAuto(ctx, input.AccountID, forgeID)
	if errors.Is(err, WalletErrInsufficient) {
		job.Status = StatusRejected
		job.UpdatedAt = s.now().UTC()
		if err := s.repo.UpdateJob(ctx, job, nil); err != nil {
			return AcceptResult{}, err
		}
		s.metrics.JobRejected(RejectInsufficientCredits)
		return finish(AcceptResult{}, ErrInsufficient)
	}
	if err != nil {
		// Wallet unreachable: leave the pending row for the watchdog
		// (billing-state none -> rejected(accept_timeout), zero billing).
		return AcceptResult{}, coded(httpapi.CodeProviderUnavailable, "wallet reserve failed")
	}

	now = s.now().UTC()
	job.Status = StatusQueued
	job.QueuedAt = &now
	job.ReservationID = reservation.ID
	job.ReservationKind = reservation.Kind
	job.BillingState = BillingReserved
	job.UpdatedAt = now
	requested := newEvent(now, events.EventForgeRequested, forgeID, events.ForgeRequested{
		ForgeID: forgeID, AccountID: input.AccountID, BriefHash: job.BriefHash,
	})
	if err := s.repo.UpdateJob(ctx, job, []bus.OutboxRow{requested}); err != nil {
		return AcceptResult{}, err
	}

	// Bind the draft's attachments to this forge job (forge-0008 §A); a
	// failure here is non-fatal -- the forge proceeds without the extra
	// ore rather than blocking acceptance.
	if input.AttachmentDraftID != "" {
		if n, berr := s.repo.BindAttachments(ctx, input.AccountID, input.AttachmentDraftID, forgeID); berr != nil {
			s.logger.Warn("attachment bind failed", slog.String("forge_id", forgeID), slog.String("error", berr.Error()))
		} else if n > 0 {
			s.metrics.AttachmentsBound(n)
		}
	}

	msgKey := input.IdempotencyKey
	if msgKey == "" {
		msgKey = forgeID
	}
	if err := s.queue.EnqueueForgeJob(ctx, events.ForgeJobMessage{
		ForgeID: forgeID, AccountID: input.AccountID,
		IntentBrief: brief, MaterialsRef: job.MaterialsRef, IdempotencyKey: msgKey,
	}); err != nil {
		s.releaseQuiet(ctx, reservation)
		job.Status = StatusRejected
		job.FailReason = FailEnqueueLost
		job.BillingState = BillingReleased
		job.UpdatedAt = s.now().UTC()
		if uerr := s.repo.UpdateJob(ctx, job, nil); uerr != nil {
			return AcceptResult{}, uerr
		}
		s.metrics.JobRejected(RejectQueueSaturated)
		return finish(AcceptResult{}, ErrQueueSaturated)
	}

	return finish(AcceptResult{ForgeID: forgeID, Status: StatusQueued}, nil)
}

func acceptIdemKey(key string) string { return "forge:" + key }

func (s *Service) reserveAuto(ctx context.Context, accountID, forgeID string) (Reservation, error) {
	res, err := s.wallet.ReserveFree(ctx, accountID, forgeID)
	if err == nil {
		return res, nil
	}
	if !errors.Is(err, WalletErrNoFreeQuota) {
		return Reservation{}, err
	}
	return s.wallet.Reserve(ctx, accountID, PaidForgeAmount, forgeID)
}

func (s *Service) releaseQuiet(ctx context.Context, reservation Reservation) {
	var err error
	if reservation.Kind == ReservationKindFree {
		err = s.wallet.ReleaseFree(ctx, reservation.ID)
	} else {
		err = s.wallet.Release(ctx, reservation.ID)
	}
	if err != nil && !errors.Is(err, WalletErrResNotHeld) {
		s.logger.Warn("reservation release failed", slog.String("reservation_id", reservation.ID), slog.String("error", err.Error()))
	}
}

// releaseByJob releases the job's reservation tolerating terminal-state
// replies; returns false when the account reports committed conflict.
func (s *Service) releaseJobReservation(ctx context.Context, job ForgeJob) error {
	if job.ReservationID == "" || job.BillingState != BillingReserved {
		return nil
	}
	var err error
	if job.ReservationKind == ReservationKindFree {
		err = s.wallet.ReleaseFree(ctx, job.ReservationID)
	} else {
		err = s.wallet.Release(ctx, job.ReservationID)
	}
	if err != nil && !errors.Is(err, WalletErrResNotHeld) {
		return err
	}
	return nil
}

// ---- owner reads + abandon ----

type JobView struct {
	ID       string       `json:"id"`
	Status   string       `json:"status"`
	Phase    string       `json:"phase,omitempty"`
	Progress ProgressView `json:"progress"`
	Steps    []StepView   `json:"steps"`
	SkillID  string       `json:"skill_id,omitempty"`
	// IntentBrief is the user's original forge intent, echoed so the
	// detail page can show what was requested (B-intent).
	IntentBrief string `json:"intent_brief,omitempty"`
	FailReason  string `json:"fail_reason,omitempty"`
	// FailDetail is the human-facing explanation surfaced on terminal
	// failure (forge_order_loop_spec §A-2): for an escalate->abort it
	// carries the last earth critique so the owner sees WHY the forge was
	// rejected, not just the closed-set fail_reason code.
	FailDetail string `json:"fail_detail,omitempty"`
	// ReservationKind is the billing kind held for this forge
	// (free|paid), preserved through release so the failure copy can be
	// conditioned on whether free quota was actually consumed (B-1).
	ReservationKind string              `json:"reservation_kind,omitempty"`
	Flags           map[string]bool     `json:"flags"`
	AcceptanceState string              `json:"acceptance_state"`
	EstimatedWait   int                 `json:"estimated_wait,omitempty"`
	PendingClarify  *PendingClarifyView `json:"pending_clarify,omitempty"`
	// PendingDecomposition is the open §13.4 selection gate awaiting the
	// owner's tier/subset decision; present only while status=clarifying
	// with a pending decomposition plan.
	PendingDecomposition *PendingDecompositionView `json:"pending_decomposition,omitempty"`
	// Decomposition echoes the settled tier decision once decided (for the
	// detail timeline); nil when the forge never ran the decompose node.
	Decomposition *DecompositionView `json:"decomposition,omitempty"`
	Attachments   []AttachmentView   `json:"attachments,omitempty"`
	CreatedAt     time.Time          `json:"created_at"`
}

// PendingClarifyView is the open clarify turn awaiting the owner's answer
// (forge-0008 §B); present only while status=clarifying.
type PendingClarifyView struct {
	TurnID    string    `json:"turn_id"`
	Questions []string  `json:"questions"`
	AskedAt   time.Time `json:"asked_at"`
}

// AttachmentView is the owner-facing attachment digest (no object key /
// extracted text leaked into the job view).
type AttachmentView struct {
	ID          string `json:"id"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	Kind        string `json:"kind"`
	SizeBytes   int64  `json:"size_bytes"`
}

// ProgressView is the owner-facing progress digest derived from the
// already-persisted forge_steps trace (no extra worker reporting):
// current_node is where execution last reported (the worker sends a
// `started` callback before every LLM node), nodes_done lists each ok
// completion in callback order (fire/earth repeat across reforge rounds),
// reforge_round counts fire attempts against the MAX_REFORGE ceiling and
// tokens_spent sums the per-step token reports so far.
type ProgressView struct {
	CurrentNode  string           `json:"current_node,omitempty"`
	NodesDone    []NodeDoneView   `json:"nodes_done"`
	ReforgeRound ReforgeRoundView `json:"reforge_round"`
	TokensSpent  int              `json:"tokens_spent"`
	UpdatedAt    *time.Time       `json:"updated_at,omitempty"`
}

// NodeDoneView is one completed node with its completion timestamp.
type NodeDoneView struct {
	Node string    `json:"node"`
	At   time.Time `json:"at"`
}

// ReforgeRoundView reports the fire<->earth loop position: round is the
// 1-based fire attempt currently/last running (0 = fire not reached) and
// max is the total attempt ceiling (MAX_REFORGE + 1, R5).
type ReforgeRoundView struct {
	Round int `json:"round"`
	Max   int `json:"max"`
}

type StepView struct {
	Node     string      `json:"node"`
	Phase    string      `json:"phase"`
	PhaseSeq int         `json:"phase_seq"`
	State    string      `json:"state"`
	Tokens   *TokenUsage `json:"tokens,omitempty"`
	At       time.Time   `json:"at"`
}

func (s *Service) ownedJob(ctx context.Context, accountID, id string) (ForgeJob, error) {
	if strings.TrimSpace(accountID) == "" || strings.TrimSpace(id) == "" {
		return ForgeJob{}, ErrValidation
	}
	job, err := s.repo.GetJob(ctx, id)
	if err != nil {
		return ForgeJob{}, err
	}
	if job.AccountID != accountID {
		return ForgeJob{}, ErrNotFound
	}
	return job, nil
}

func (s *Service) Job(ctx context.Context, accountID, id string) (JobView, error) {
	job, err := s.ownedJob(ctx, accountID, id)
	if err != nil {
		return JobView{}, err
	}
	steps, err := s.repo.JobSteps(ctx, id)
	if err != nil {
		return JobView{}, err
	}
	flags := job.Flags
	if flags == nil {
		flags = map[string]bool{}
	}
	view := JobView{
		ID: job.ID, Status: job.Status, SkillID: job.SkillID,
		IntentBrief: job.IntentBrief,
		FailReason:  job.FailReason, CreatedAt: job.CreatedAt,
		ReservationKind: job.ReservationKind,
		Flags:           flags,
		AcceptanceState: defaultString(job.AcceptanceState, AcceptancePending),
		Steps:           make([]StepView, 0, len(steps)),
		Progress: ProgressView{
			NodesDone:    []NodeDoneView{},
			ReforgeRound: ReforgeRoundView{Max: s.cfg.MaxReforge + 1},
		},
	}
	for _, step := range steps {
		// Surface the terminal fail detail (forge_order_loop_spec §A-2):
		// the worker stores the last earth critique on the fail_release /
		// escalate step summary so the owner sees why the forge aborted.
		if step.Terminal && step.Summary != nil {
			if d, ok := step.Summary["detail"].(string); ok && strings.TrimSpace(d) != "" {
				view.FailDetail = d
			}
		}
		view.Steps = append(view.Steps, StepView{
			Node: step.Node, Phase: step.Phase, PhaseSeq: step.PhaseSeq,
			State: step.State, Tokens: step.Tokens, At: step.At,
		})
		view.Phase = step.Phase
		view.Progress.CurrentNode = step.Node
		at := step.At
		view.Progress.UpdatedAt = &at
		if step.State == "ok" {
			view.Progress.NodesDone = append(view.Progress.NodesDone, NodeDoneView{Node: step.Node, At: step.At})
		}
		if step.Node == NodeFire && step.State == "started" {
			view.Progress.ReforgeRound.Round++
		}
		if step.Tokens != nil {
			view.Progress.TokensSpent += step.Tokens.Total()
		}
	}
	// Pending clarify turn (forge-0008 §B): surface the open question set
	// so the owner can answer before charged forging resumes.
	if job.Status == StatusClarifying {
		if turn, terr := s.repo.LatestClarifyTurn(ctx, id); terr == nil && turn.Status == ClarifyPending {
			view.PendingClarify = &PendingClarifyView{
				TurnID: turn.ID, Questions: turn.Questions, AskedAt: turn.CreatedAt,
			}
		}
	}
	// Decomposition selection gate / settled decision (forge_order_loop_spec
	// §13.4): a pending plan on a clarifying job is the open gate the owner
	// must resolve; a decided plan rides the timeline.
	if d := job.Decomposition; d != nil {
		view.Decomposition = newDecompositionView(d)
		if job.Status == StatusClarifying && d.Status == DecompPending {
			view.PendingDecomposition = s.pendingDecompositionView(d)
		}
	}
	// Attachment digest (forge-0008 §A): the user-brought ore bound to
	// this forge job.
	if attaches, aerr := s.repo.ListAttachmentsByForge(ctx, id); aerr == nil {
		for _, a := range attaches {
			view.Attachments = append(view.Attachments, AttachmentView{
				ID: a.ID, Filename: a.Filename, ContentType: a.ContentType,
				Kind: a.Kind, SizeBytes: a.SizeBytes,
			})
		}
	}
	return view, nil
}

// Abandon implements R7: pending/queued -> rejected (zero billing or
// release); forging -> failed via the fail_release semantics; terminal
// replays return the current status.
func (s *Service) Abandon(ctx context.Context, accountID, id string) (ForgeJob, error) {
	job, err := s.ownedJob(ctx, accountID, id)
	if err != nil {
		return ForgeJob{}, err
	}
	return s.abandonJob(ctx, job)
}

func (s *Service) abandonJob(ctx context.Context, job ForgeJob) (ForgeJob, error) {
	if job.Terminal() {
		return job, nil
	}
	if err := s.releaseJobReservation(ctx, job); err != nil {
		return ForgeJob{}, err
	}
	s.releaseExtras(ctx, &job)
	now := s.now().UTC()
	if job.BillingState == BillingReserved {
		job.BillingState = BillingReleased
	}
	var rows []bus.OutboxRow
	switch job.Status {
	case StatusPending, StatusQueued, StatusClarifying:
		// Pre-fire states: abandon is a zero-charge rejection (clarifying
		// never reached fire, forge-0008 §B).
		job.Status = StatusRejected
		s.metrics.JobTerminal(StatusRejected)
	default: // forging
		job.Status = StatusFailed
		job.FailReason = FailAbandoned
		rows = append(rows, newEvent(now, events.EventForgeFailed, job.ID, events.ForgeFailed{
			ForgeID: job.ID, AccountID: job.AccountID,
			FailReason: FailAbandoned, FailedStep: NodeFailRelease,
		}))
		s.metrics.JobTerminal(StatusFailed)
	}
	job.UpdatedAt = now
	if err := s.repo.UpdateJob(ctx, job, rows); err != nil {
		return ForgeJob{}, err
	}
	return job, nil
}

// ---- worker phase callback ----

type PhaseInput struct {
	Phase        string         `json:"phase"`
	Node         string         `json:"node"`
	PhaseSeq     int            `json:"phase_seq"`
	State        string         `json:"state"`
	Terminal     bool           `json:"terminal"`
	Flag         string         `json:"flag,omitempty"`
	Summary      map[string]any `json:"forge_state_summary,omitempty"`
	SkillPayload *SkillPayload  `json:"skill_payload,omitempty"`
	FailReason   string         `json:"fail_reason,omitempty"`
	Tokens       *TokenUsage    `json:"tokens,omitempty"`
}

// ApplyPhase is idempotent on (forge_id, node, phase_seq); out-of-order
// callbacks (seq below the highest seen) are dropped with 200.
func (s *Service) ApplyPhase(ctx context.Context, forgeID string, input PhaseInput) error {
	if !validPhases[input.Phase] || !validNodes[input.Node] || !validStepStates[input.State] || input.PhaseSeq < 0 {
		return ErrValidation
	}
	if input.Flag != "" && !validFlags[input.Flag] {
		return coded(httpapi.CodeValidationError, "flag is not in the completion-field closed set")
	}
	job, err := s.repo.GetJob(ctx, forgeID)
	if err != nil {
		return err
	}
	steps, err := s.repo.JobSteps(ctx, forgeID)
	if err != nil {
		return err
	}
	maxSeq := -1
	for _, step := range steps {
		if step.PhaseSeq > maxSeq {
			maxSeq = step.PhaseSeq
		}
	}
	if input.PhaseSeq < maxSeq {
		return nil // out of order: drop
	}
	if job.Status == StatusFailed || job.Status == StatusRejected {
		// Terminal failure: late callbacks are dropped -- EXCEPT the
		// worker's own terminal fail_release report. The billing release
		// runs before that report and already marked the job failed with
		// the generic pipeline_error, so dropping it here would eat the
		// true fail reason (observed with token_budget_exceeded /
		// escalate_abort on the 2026-06-12 real-LLM runs).
		isFailRelease := input.Terminal && input.Phase == PhaseFailed &&
			input.Node == NodeFailRelease && job.Status == StatusFailed
		if !isFailRelease {
			return nil
		}
	}

	now := s.now().UTC()
	step := ForgeStep{
		ID: s.newID(), JobID: forgeID, Node: input.Node, State: input.State,
		Phase: input.Phase, PhaseSeq: input.PhaseSeq, Terminal: input.Terminal,
		Flag: input.Flag, Tokens: input.Tokens, Summary: input.Summary,
		SkillPayload: input.SkillPayload, FailReason: input.FailReason, At: now,
	}

	updated := job
	var rows []bus.OutboxRow
	if input.Flag != "" && input.State == "ok" {
		updated = updated.WithFlag(input.Flag)
	}
	if updated.Status == StatusPending || updated.Status == StatusQueued {
		updated.Status = StatusForging
	}
	if input.FailReason != "" && !updated.Terminal() {
		updated.FailReason = input.FailReason
	}
	// Refine the generic placeholder set by the preceding billing release
	// with the worker-reported true reason (fail_release path above).
	if input.FailReason != "" && job.Status == StatusFailed && updated.FailReason == FailPipelineError {
		updated.FailReason = input.FailReason
	}
	if input.Terminal && input.Phase == PhaseFailed && !job.Terminal() {
		updated.Status = StatusFailed
		if updated.FailReason == "" {
			updated.FailReason = FailPipelineError
		}
		rows = append(rows, newEvent(now, events.EventForgeFailed, job.ID, events.ForgeFailed{
			ForgeID: job.ID, AccountID: job.AccountID,
			FailReason: updated.FailReason, FailedStep: input.Node,
		}))
		s.metrics.JobTerminal(StatusFailed)
	}
	if job.Status == StatusDone {
		// Never mutate a done job's status/fail_reason from phase
		// callbacks; completion flags still merge monotonically (water's
		// documented flag arrives after the engrave commit landed done).
		updated = job
		if input.Flag != "" && input.State == "ok" {
			updated = updated.WithFlag(input.Flag)
		}
	}
	updated.UpdatedAt = now

	inserted, err := s.repo.RecordStep(ctx, step, &updated, rows)
	if err != nil || !inserted {
		return err
	}

	// Water backfill upgrades the landed skill (E26 DeliverableUpgraded).
	if input.Node == NodeWater && input.State == "ok" && input.SkillPayload != nil && job.SkillID != "" {
		skill, err := s.repo.GetSkill(ctx, job.SkillID)
		if err != nil {
			return err
		}
		changed := false
		if ds := input.SkillPayload.DocStatus; ds != "" && ds != skill.DocStatus {
			skill.DocStatus, changed = ds, true
		}
		if bs := input.SkillPayload.BundleState; bs != "" && bs != skill.BundleState {
			skill.BundleState, changed = bs, true
		}
		if changed {
			skill.UpdatedAt = now
			upgraded := newEvent(now, events.EventDeliverableUpgraded, skill.ID, events.DeliverableUpgraded{
				SkillID: skill.ID, AccountID: skill.AccountID, ArtifactRef: skill.ArtifactRef,
				DocStatus: skill.DocStatus, BundleState: skill.BundleState,
			})
			if err := s.repo.UpdateSkill(ctx, skill, []bus.OutboxRow{upgraded}); err != nil {
				return err
			}
		}
	}
	return nil
}

// ---- billing callback (centralized billing, R2) ----

type BillingView struct {
	BillingState  string `json:"billing_state"`
	ReservationID string `json:"reservation_id,omitempty"`
	Kind          string `json:"kind,omitempty"`
}

func billingView(job ForgeJob) BillingView {
	state := job.BillingState
	if state == "" {
		state = BillingNone
	}
	return BillingView{BillingState: state, ReservationID: job.ReservationID, Kind: job.ReservationKind}
}

func (s *Service) BillingState(ctx context.Context, forgeID string) (BillingView, error) {
	job, err := s.repo.GetJob(ctx, forgeID)
	if err != nil {
		return BillingView{}, err
	}
	return billingView(job), nil
}

// Bill executes one billing action idempotently on the body
// idempotency_key, with the 4-class disposition (ok / not_held / unknown
// / error) mapped onto coded errors.
func (s *Service) Bill(ctx context.Context, forgeID, action, idempotencyKey string) (BillingView, error) {
	switch action {
	case ActionCommit, ActionCommitFree, ActionRelease, ActionReleaseFree:
	default:
		return BillingView{}, ErrValidation
	}
	if strings.TrimSpace(idempotencyKey) == "" {
		return BillingView{}, coded(httpapi.CodeValidationError, "idempotency_key is required")
	}
	idemKey := "billing:" + idempotencyKey
	replay, stored, err := s.idem.Begin(ctx, idemKey, "POST /internal/forge/:id/billing", forgeID, idem.HashRequest([]byte(forgeID+":"+action)))
	if errors.Is(err, idem.ErrKeyConflict) {
		return BillingView{}, coded(httpapi.CodeIdentityConflict, "idempotency key reused with a different action")
	}
	if err != nil {
		return BillingView{}, err
	}
	if replay && stored != nil {
		var view BillingView
		if err := json.Unmarshal(stored, &view); err != nil {
			return BillingView{}, err
		}
		return view, nil
	}

	job, err := s.repo.GetJob(ctx, forgeID)
	if err != nil {
		return BillingView{}, err
	}
	if job.ReservationID == "" {
		return BillingView{}, ErrUnknownRes
	}
	free := action == ActionCommitFree || action == ActionReleaseFree
	if free != (job.ReservationKind == ReservationKindFree) {
		return BillingView{}, coded(httpapi.CodeValidationError, "billing action kind does not match the reservation kind")
	}

	var view BillingView
	if action == ActionCommit || action == ActionCommitFree {
		view, err = s.billCommit(ctx, job, action)
	} else {
		view, err = s.billRelease(ctx, job)
	}
	if err != nil {
		return BillingView{}, err
	}
	_ = s.idem.Complete(ctx, idemKey, view)
	return view, nil
}

func (s *Service) billCommit(ctx context.Context, job ForgeJob, action string) (BillingView, error) {
	// Pre-charge acceptance gate (forge_order_loop_spec §3): a commit is
	// only honored when the pre-commit completion flags are all reported.
	// Replays of an already-committed job pass through (idempotency).
	if job.BillingState != BillingCommitted {
		if missing := job.MissingFlags(PreCommitFlags); len(missing) > 0 {
			s.metrics.AcceptanceVerdict("commit_blocked")
			return BillingView{}, coded(httpapi.CodeValidationError,
				"completion flags missing before commit: "+strings.Join(missing, ","))
		}
	}
	// Validate the deliverable BEFORE charging the wallet. The nil-payload
	// check used to run only AFTER the primary commit + tier extras, so a
	// missing SkillPayload returned an error with the wallet already debited
	// but the skill never landed (charged-but-not-delivered divergence; the
	// later releaseExtras then tolerates ResNotHeld and marks them released).
	// Fetch+check first; on replay (already committed) the payload exists.
	payload, err := s.latestSkillPayload(ctx, job.ID)
	if err != nil {
		return BillingView{}, err
	}
	if payload == nil {
		return BillingView{}, coded(httpapi.CodeValidationError, "no skill_payload reported before commit")
	}

	var commitErr error
	if action == ActionCommitFree {
		commitErr = s.wallet.CommitFree(ctx, job.ReservationID)
	} else {
		commitErr = s.wallet.Commit(ctx, job.ReservationID)
	}
	switch {
	case commitErr == nil:
	case errors.Is(commitErr, WalletErrResNotHeld):
		// Terminal-state guard: already committed locally means this is
		// a replay attempt group; re-enter the landing chain idempotently.
		if job.BillingState != BillingCommitted {
			return BillingView{}, ErrResNotHeld
		}
	case errors.Is(commitErr, WalletErrUnknownRes):
		return BillingView{}, ErrUnknownRes
	default:
		return BillingView{}, commitErr
	}

	// Tier units beyond the primary commit alongside it (forge_order_loop_spec
	// §13.4): each extra 500 is captured at engrave just like the primary.
	// A hard wallet error here requests redelivery (the primary commit is
	// idempotent on replay), so we never land the skill having charged only
	// part of the tier.
	if err := s.commitExtras(ctx, &job); err != nil {
		return BillingView{}, err
	}

	now := s.now().UTC()
	intent := CommitIntent{
		ForgeID: job.ID, ReservationID: job.ReservationID, Action: action,
		SkillPayload: *payload, CommittedAt: now,
	}
	// tx-intent commits ahead of tx-main (R2 step 2): the sweeper's truth.
	if err := s.repo.InsertCommitIntent(ctx, intent); err != nil {
		return BillingView{}, err
	}
	job.BillingState = BillingCommitted
	if _, err := s.landIntent(ctx, job, intent); err != nil {
		return BillingView{}, err
	}
	job, err = s.repo.GetJob(ctx, job.ID)
	if err != nil {
		return BillingView{}, err
	}
	return billingView(job), nil
}

func (s *Service) latestSkillPayload(ctx context.Context, jobID string) (*SkillPayload, error) {
	steps, err := s.repo.JobSteps(ctx, jobID)
	if err != nil {
		return nil, err
	}
	var payload *SkillPayload
	for _, step := range steps {
		if step.SkillPayload != nil {
			p := *step.SkillPayload
			payload = &p
		}
	}
	return payload, nil
}

// landIntent is tx-main of R2 plus the idempotent replay short-circuit;
// shared between the billing commit chain and the reconcile sweeper.
func (s *Service) landIntent(ctx context.Context, job ForgeJob, intent CommitIntent) (string, error) {
	now := s.now().UTC()
	if job.SkillID != "" {
		if err := s.repo.MarkIntentLanded(ctx, job.ID, now); err != nil {
			return "", err
		}
		return job.SkillID, nil
	}
	// Commit tier extras inside the replayable land chain. The live path
	// commits them in billCommit, but ReconcileOnce calls landIntent directly
	// (bypassing billCommit) -- without re-committing here, a crash after the
	// wallet commit but before persistence leaves the extras committed in the
	// wallet yet reserved in the control plane forever (no sweeper fixes it).
	// commitExtras is idempotent (already-committed units are skipped and a
	// ResNotHeld reply is tolerated), so running it on every land is safe and
	// makes the persisted job (updated := job below) reflect the true state.
	if err := s.commitExtras(ctx, &job); err != nil {
		return "", err
	}
	payload := intent.SkillPayload
	skill := Skill{
		ID: s.newID(), AccountID: job.AccountID, ForgeJobID: job.ID,
		Name: payload.Name, Version: payload.Version, Manifest: payload.Manifest,
		ArtifactRef:  payload.ArtifactRef,
		DocStatus:    defaultString(payload.DocStatus, DocStatusPending),
		BundleState:  defaultString(payload.BundleState, BundleNailOnly),
		PublishState: PublishStateUnpublished,
		CreatedAt:    now, UpdatedAt: now,
	}
	if skill.Manifest == nil {
		skill.Manifest = map[string]any{}
	}
	if skill.Name == "" {
		skill.Name = "Forged Skill " + job.ID
	}
	if skill.Version == "" {
		skill.Version = "0.1.0"
	}

	updated := job
	updated.Status = StatusDone
	updated.SkillID = skill.ID
	updated.BillingState = BillingCommitted
	updated.FailReason = ""
	updated.UpdatedAt = now
	rows := []bus.OutboxRow{
		newEvent(now, events.EventSkillForged, skill.ID, events.SkillForged{
			SkillID: skill.ID, AccountID: skill.AccountID, ForgeJobID: job.ID,
			Manifest: skill.Manifest, ArtifactRef: skill.ArtifactRef,
			DocStatus: skill.DocStatus, BundleState: skill.BundleState,
		}),
		newEvent(now, events.EventForgeCompleted, job.ID, events.ForgeCompleted{
			ForgeID: job.ID, AccountID: job.AccountID, SkillID: skill.ID,
		}),
	}
	err := s.repo.LandIntent(ctx, updated, skill, rows)
	if err != nil {
		if isUniqueViolation(err) || errors.Is(err, ErrValidation) {
			// uq_skills_artifact floor: a concurrent landing won; resync.
			fresh, ferr := s.repo.GetJob(ctx, job.ID)
			if ferr != nil {
				return "", ferr
			}
			if fresh.SkillID != "" {
				if merr := s.repo.MarkIntentLanded(ctx, job.ID, now); merr != nil {
					return "", merr
				}
				return fresh.SkillID, nil
			}
		}
		return "", err
	}
	s.metrics.SkillForged()
	s.metrics.JobTerminal(StatusDone)
	return skill.ID, nil
}

func (s *Service) billRelease(ctx context.Context, job ForgeJob) (BillingView, error) {
	var relErr error
	if job.ReservationKind == ReservationKindFree {
		relErr = s.wallet.ReleaseFree(ctx, job.ReservationID)
	} else {
		relErr = s.wallet.Release(ctx, job.ReservationID)
	}
	switch {
	case relErr == nil:
	case errors.Is(relErr, WalletErrResNotHeld):
		if job.BillingState == BillingCommitted {
			return BillingView{}, ErrResNotHeld
		}
	case errors.Is(relErr, WalletErrUnknownRes):
		return BillingView{}, ErrUnknownRes
	default:
		return BillingView{}, relErr
	}

	// Release every held tier unit beyond the primary (forge_order_loop_spec
	// §13.4): a failed forge charges nothing, so all units are released.
	s.releaseExtras(ctx, &job)

	now := s.now().UTC()
	job.BillingState = BillingReleased
	var rows []bus.OutboxRow
	if !job.Terminal() {
		job.Status = StatusFailed
		if job.FailReason == "" {
			job.FailReason = FailPipelineError
		}
		rows = append(rows, newEvent(now, events.EventForgeFailed, job.ID, events.ForgeFailed{
			ForgeID: job.ID, AccountID: job.AccountID,
			FailReason: job.FailReason, FailedStep: NodeFailRelease,
		}))
		s.metrics.JobTerminal(StatusFailed)
	}
	job.UpdatedAt = now
	if err := s.repo.UpdateJob(ctx, job, rows); err != nil {
		return BillingView{}, err
	}
	return billingView(job), nil
}

// ---- internal list reads (gateway BFF downstream, O8) ----

type JobListItem struct {
	ID        string    `json:"id"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	SkillID   string    `json:"skill_id,omitempty"`
}

func (s *Service) ListJobs(ctx context.Context, accountID string, cursor *httpapi.Cursor, limit int) (httpapi.Page[JobListItem], error) {
	jobs, err := s.repo.ListJobs(ctx, accountID, "", cursor, limit+1)
	if err != nil {
		return httpapi.Page[JobListItem]{}, err
	}
	items := make([]JobListItem, 0, len(jobs))
	for _, job := range jobs {
		items = append(items, JobListItem{ID: job.ID, Status: job.Status, CreatedAt: job.CreatedAt, SkillID: job.SkillID})
	}
	return httpapi.NewPage(items, limit, func(i JobListItem) (time.Time, string) { return i.CreatedAt, i.ID }), nil
}

type SkillListItem struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Version      string    `json:"version"`
	PublishState string    `json:"publish_state"`
	ListPrice    string    `json:"list_price,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

func (s *Service) ListSkills(ctx context.Context, accountID string, cursor *httpapi.Cursor, limit int) (httpapi.Page[SkillListItem], error) {
	skills, err := s.repo.ListSkills(ctx, accountID, cursor, limit+1)
	if err != nil {
		return httpapi.Page[SkillListItem]{}, err
	}
	items := make([]SkillListItem, 0, len(skills))
	for _, skill := range skills {
		items = append(items, SkillListItem{
			ID: skill.ID, Name: skill.Name, Version: skill.Version,
			PublishState: skill.PublishState, ListPrice: skill.ListPrice, CreatedAt: skill.CreatedAt,
		})
	}
	return httpapi.NewPage(items, limit, func(i SkillListItem) (time.Time, string) { return i.CreatedAt, i.ID }), nil
}

func (s *Service) Skill(ctx context.Context, id string) (Skill, error) {
	if strings.TrimSpace(id) == "" {
		return Skill{}, ErrValidation
	}
	return s.repo.GetSkill(ctx, id)
}

// ArtifactURL signs the owner-retrieval URL after the ownership predicate
// (api_spec §5.1 owner path). callerAccountID empty skips the predicate
// (trusted internal hop that already resolved ownership).
func (s *Service) ArtifactURL(ctx context.Context, skillID, callerAccountID string) (string, time.Time, error) {
	skill, err := s.repo.GetSkill(ctx, skillID)
	if err != nil {
		return "", time.Time{}, err
	}
	if callerAccountID != "" && skill.AccountID != callerAccountID {
		s.metrics.OwnerDownload("denied_403")
		return "", time.Time{}, ErrSkillNotOwned
	}
	if skill.ArtifactRef == "" {
		return "", time.Time{}, ErrSkillNotForged
	}
	url, err := s.store.SignGetURL(ctx, skill.ArtifactRef, s.cfg.SignedURLTTL)
	if err != nil {
		return "", time.Time{}, coded(httpapi.CodeObjectStoreUnavail, "object store sign failed")
	}
	s.metrics.OwnerDownload("signed")
	return url, s.now().UTC().Add(s.cfg.SignedURLTTL), nil
}

// ---- publish / unpublish (endpoints exist, v0.2 UI disabled) ----

var listPricePattern = regexp.MustCompile(`^[0-9]+(\.[0-9]{1,8})?$`)

func (s *Service) Publish(ctx context.Context, accountID, skillID, listPrice, idemKey, requestHash string) (Skill, error) {
	if !listPricePattern.MatchString(listPrice) || listPrice == "0" {
		return Skill{}, coded(httpapi.CodeValidationError, "list_price must be a positive decimal string")
	}
	if idemKey != "" {
		replay, stored, err := s.idem.Begin(ctx, "publish:"+idemKey, "POST /v1/skills/:id/publish", accountID, requestHash)
		if errors.Is(err, idem.ErrKeyConflict) {
			return Skill{}, coded(httpapi.CodeIdentityConflict, "idempotency key reused with a different request")
		}
		if err != nil {
			return Skill{}, err
		}
		if replay && stored != nil {
			return s.repo.GetSkill(ctx, skillID)
		}
	}
	skill, err := s.ownedSkill(ctx, accountID, skillID)
	if err != nil {
		return Skill{}, err
	}
	if skill.ArtifactRef == "" {
		return Skill{}, ErrSkillNotForged
	}
	now := s.now().UTC()
	transition := skill.PublishState != PublishStatePublished
	skill.PublishState = PublishStatePublished
	skill.ListPrice = listPrice
	skill.ListCurrency = defaultString(skill.ListCurrency, "CNY")
	skill.UpdatedAt = now
	var rows []bus.OutboxRow
	if transition {
		rows = append(rows, newEvent(now, events.EventSkillPublished, skill.ID, events.SkillPublished{
			SkillID: skill.ID, AccountID: skill.AccountID,
			ListPrice: skill.ListPrice, ListCurrency: skill.ListCurrency, ArtifactRef: skill.ArtifactRef,
		}))
	}
	if err := s.repo.UpdateSkill(ctx, skill, rows); err != nil {
		return Skill{}, err
	}
	if transition {
		s.metrics.SkillPublished()
	}
	if idemKey != "" {
		_ = s.idem.Complete(ctx, "publish:"+idemKey, map[string]string{"id": skill.ID, "publish_state": skill.PublishState})
	}
	return skill, nil
}

func (s *Service) Unpublish(ctx context.Context, accountID, skillID, idemKey, requestHash string) (Skill, error) {
	if idemKey != "" {
		replay, stored, err := s.idem.Begin(ctx, "unpublish:"+idemKey, "POST /v1/skills/:id/unpublish", accountID, requestHash)
		if errors.Is(err, idem.ErrKeyConflict) {
			return Skill{}, coded(httpapi.CodeIdentityConflict, "idempotency key reused with a different request")
		}
		if err != nil {
			return Skill{}, err
		}
		if replay && stored != nil {
			return s.repo.GetSkill(ctx, skillID)
		}
	}
	skill, err := s.ownedSkill(ctx, accountID, skillID)
	if err != nil {
		return Skill{}, err
	}
	now := s.now().UTC()
	transition := skill.PublishState == PublishStatePublished
	skill.PublishState = PublishStateUnpublished
	skill.UpdatedAt = now
	var rows []bus.OutboxRow
	if transition {
		rows = append(rows, newEvent(now, events.EventSkillUnpublished, skill.ID, events.SkillUnpublished{
			SkillID: skill.ID, AccountID: skill.AccountID,
		}))
	}
	if err := s.repo.UpdateSkill(ctx, skill, rows); err != nil {
		return Skill{}, err
	}
	if idemKey != "" {
		_ = s.idem.Complete(ctx, "unpublish:"+idemKey, map[string]string{"id": skill.ID, "publish_state": skill.PublishState})
	}
	return skill, nil
}

// maxSkillNameRunes caps the owner-chosen display name
// (skills_rename_assetize_spec §A).
const maxSkillNameRunes = 80

// Rename updates the skill's display name (skills_rename_assetize_spec
// §A): manifest.name is the M4 single source, the name column is its
// projection, so both are written. Version is unchanged. Naturally
// idempotent (same name in => same row out); no event (no downstream BC
// consumes the owner display name).
func (s *Service) Rename(ctx context.Context, accountID, skillID, name string) (Skill, error) {
	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > maxSkillNameRunes {
		return Skill{}, coded(httpapi.CodeValidationError, "name is required and must be at most 80 runes")
	}
	skill, err := s.ownedSkill(ctx, accountID, skillID)
	if err != nil {
		return Skill{}, err
	}
	now := s.now().UTC()
	skill.Name = name
	if skill.Manifest == nil {
		skill.Manifest = map[string]any{}
	}
	skill.Manifest["name"] = name
	skill.UpdatedAt = now
	if err := s.repo.UpdateSkill(ctx, skill, nil); err != nil {
		return Skill{}, err
	}
	return skill, nil
}

// DeleteSkill soft-deletes the owner's skill (forge-0010 §决策1): the row
// + object-store artifact are kept, only deleted_at is stamped so the skill
// drops out of /me/skills and owner downloads 404. Owner mismatch / missing
// skill returns ErrNotFound (no ownership leak: a non-owner cannot tell a
// foreign skill from a missing one). Idempotent: deleting an
// already-deleted skill is a no-op success (the row affects 0 rows but the
// post-state is the desired one).
func (s *Service) DeleteSkill(ctx context.Context, accountID, skillID string) error {
	if strings.TrimSpace(accountID) == "" || strings.TrimSpace(skillID) == "" {
		return ErrValidation
	}
	hit, err := s.repo.SoftDeleteSkill(ctx, accountID, skillID)
	if err != nil {
		return err
	}
	if hit {
		return nil
	}
	// hit=false: either already soft-deleted (idempotent success) or the
	// skill is missing / owned by someone else (not-found). Distinguish via
	// a raw existence probe that bypasses the deleted_at filter.
	deleted, err := s.repo.SkillDeleted(ctx, accountID, skillID)
	if err != nil {
		return err
	}
	if deleted {
		return nil // idempotent re-delete
	}
	return ErrNotFound
}

func (s *Service) ownedSkill(ctx context.Context, accountID, skillID string) (Skill, error) {
	if strings.TrimSpace(accountID) == "" || strings.TrimSpace(skillID) == "" {
		return Skill{}, ErrValidation
	}
	skill, err := s.repo.GetSkill(ctx, skillID)
	if err != nil {
		return Skill{}, err
	}
	if skill.AccountID != accountID {
		return Skill{}, ErrSkillNotOwned
	}
	return skill, nil
}

// ---- final acceptance (forge_order_loop_spec §4) ----

type AcceptanceView struct {
	AcceptanceState string   `json:"acceptance_state"`
	MissingFlags    []string `json:"missing_flags,omitempty"`
}

// Acceptance is the terminal completeness check (验令台·交付验收): a done
// job with every required flag is accepted; anything else fails the
// acceptance and is left for operator triage (billing is never rolled
// back here -- L3 semantics). Idempotent: a settled verdict replays.
func (s *Service) Acceptance(ctx context.Context, forgeID string) (AcceptanceView, error) {
	job, err := s.repo.GetJob(ctx, forgeID)
	if err != nil {
		return AcceptanceView{}, err
	}
	if job.AcceptanceState == AcceptanceAccepted {
		return AcceptanceView{AcceptanceState: AcceptanceAccepted}, nil
	}

	missing := job.MissingFlags(RequiredFlags)
	if job.Status != StatusDone {
		missing = append(missing, "status:"+job.Status)
	}
	now := s.now().UTC()
	if len(missing) > 0 {
		job.AcceptanceState = AcceptanceFailed
		job.UpdatedAt = now
		if err := s.repo.UpdateJob(ctx, job, nil); err != nil {
			return AcceptanceView{}, err
		}
		s.metrics.AcceptanceVerdict(AcceptanceFailed)
		s.logger.Warn("forge acceptance failed",
			slog.String("forge_id", job.ID), slog.Any("missing", missing))
		return AcceptanceView{AcceptanceState: AcceptanceFailed, MissingFlags: missing}, nil
	}
	job = job.WithFlag(FlagAccepted)
	job.AcceptanceState = AcceptanceAccepted
	job.UpdatedAt = now
	if err := s.repo.UpdateJob(ctx, job, nil); err != nil {
		return AcceptanceView{}, err
	}
	s.metrics.AcceptanceVerdict(AcceptanceAccepted)
	return AcceptanceView{AcceptanceState: AcceptanceAccepted}, nil
}

// ---- materials yard retrieval (hybrid, forge_order_loop_spec §9.4) ----

const (
	materialsDefaultLimit = 5
	materialsMaxLimit     = 20
	// hybridChannelLimit is the per-channel recall depth before RRF fusion.
	hybridChannelLimit = 50
	// rrfK is the reciprocal-rank-fusion constant (score = Σ 1/(k+rank)).
	rrfK = 60
	// queryEmbedTimeout bounds the query-side embedding call; on expiry
	// the search degrades to pure FTS (never blocks forging).
	queryEmbedTimeout = 3 * time.Second
)

// SearchMaterials runs the hybrid retrieval: metadata pre-filter
// (commercial-only is enforced in the repository; category is optional),
// FTS top-50 + vector top-50, RRF fusion, top-N. The semantic channel
// degrades to pure FTS with a WARN when the embedding service is
// unavailable (§9.3 degradation contract).
func (s *Service) SearchMaterials(ctx context.Context, query, category string, limit int) ([]MaterialHit, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, coded(httpapi.CodeValidationError, "q is required")
	}
	if category != "" && !validMaterialCategories[category] {
		return nil, coded(httpapi.CodeValidationError, "category outside the closed set")
	}
	if limit <= 0 {
		limit = materialsDefaultLimit
	}
	if limit > materialsMaxLimit {
		limit = materialsMaxLimit
	}

	ftsHits, err := s.repo.SearchMaterialsFTS(ctx, query, category, hybridChannelLimit)
	if err != nil {
		return nil, err
	}

	var vecHits []MaterialHit
	if s.embedder != nil {
		vecHits = s.vectorChannel(ctx, query, category)
	}

	hits := rrfFuse(ftsHits, vecHits)
	if len(hits) > limit {
		hits = hits[:limit]
	}
	if len(hits) == 0 {
		s.metrics.MaterialsSearch("miss")
	} else {
		s.metrics.MaterialsSearch("hit")
	}
	return hits, nil
}

// vectorChannel embeds the query and runs the pgvector channel; every
// failure path returns nil after a WARN -- degradation, never an error.
func (s *Service) vectorChannel(ctx context.Context, query, category string) []MaterialHit {
	embedCtx, cancel := context.WithTimeout(ctx, queryEmbedTimeout)
	defer cancel()
	vecs, err := s.embedder.Embed(embedCtx, []string{query})
	if err != nil || len(vecs) != 1 {
		s.logger.Warn("embedding service unavailable; retrieval degraded to pure FTS",
			slog.Any("error", err))
		s.metrics.MaterialsSearch("degraded")
		return nil
	}
	hits, err := s.repo.SearchMaterialsVector(ctx, vecs[0], category, hybridChannelLimit)
	if err != nil {
		s.logger.Warn("vector channel query failed; retrieval degraded to pure FTS",
			slog.String("error", err.Error()))
		s.metrics.MaterialsSearch("degraded")
		return nil
	}
	return hits
}

// rrfFuse merges ranked channel lists by reciprocal rank fusion; the hit
// payload of the first channel listing a document wins (identical fields
// either way), score becomes the fused score.
func rrfFuse(lists ...[]MaterialHit) []MaterialHit {
	type fused struct {
		hit   MaterialHit
		score float64
		seq   int // first-seen order, stable tiebreak
	}
	byID := map[string]*fused{}
	seq := 0
	for _, list := range lists {
		for rank, hit := range list {
			entry, ok := byID[hit.ID]
			if !ok {
				entry = &fused{hit: hit, seq: seq}
				seq++
				byID[hit.ID] = entry
			}
			entry.score += 1.0 / float64(rrfK+rank+1)
		}
	}
	out := make([]MaterialHit, 0, len(byID))
	entries := make([]*fused, 0, len(byID))
	for _, entry := range byID {
		entries = append(entries, entry)
	}
	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].score == entries[j].score {
			return entries[i].seq < entries[j].seq
		}
		return entries[i].score > entries[j].score
	})
	for _, entry := range entries {
		hit := entry.hit
		hit.Score = entry.score
		out = append(out, hit)
	}
	return out
}

var (
	validMaterialCategories = map[string]bool{
		MaterialCategoryQualitySource: true, MaterialCategoryDomainReference: true,
		MaterialCategoryGeneric: true,
	}
	validIPGrades       = map[string]bool{IPGradeCommercial: true, IPGradeInternalOnly: true}
	validReviewStatuses = map[string]bool{
		ReviewApproved: true, ReviewPendingReview: true, ReviewRejected: true,
	}
	validOrigins        = map[string]bool{OriginHuman: true, OriginMachineDistilled: true}
	validRequestUpdates = map[string]bool{RequestFulfilled: true, RequestDismissed: true}
)

// Ingest-side embedding knobs (forge_order_loop_spec §9.5).
const (
	// chunkThreshold: content at or below this many runes is not chunked.
	chunkThreshold = 2400
	// chunkTarget/chunkHardMax bound one chunk (paragraph-aware split).
	chunkTarget  = 1600
	chunkHardMax = 2000
	// maxChunks caps pathological inputs; overflow is dropped with a WARN.
	maxChunks = 32
	// parentEmbedContentCap aligns the parent embed text with the prompt
	// injection cap (left(content, 6000)).
	parentEmbedContentCap = 6000
	// ingestEmbedTimeout bounds the batch embedding call at intake.
	ingestEmbedTimeout = 60 * time.Second
)

// OpsUpsertMaterial is the operator intake endpoint; dedup on
// (source, external_id) keeps the yard's no-duplicate-entry principle.
// Category and IP grade are closed sets (forge_order_loop_spec §8.4),
// defaulting to generic/commercial. Embeddings and chunks are computed
// here (§9.5): idempotent on content hash, degraded (NULL embedding,
// WARN) when the embedding service is unavailable -- intake never fails
// because of it.
func (s *Service) OpsUpsertMaterial(ctx context.Context, m Material) (Material, error) {
	if strings.TrimSpace(m.Source) == "" || strings.TrimSpace(m.ExternalID) == "" || strings.TrimSpace(m.Title) == "" {
		return Material{}, coded(httpapi.CodeValidationError, "source, external_id and title are required")
	}
	m.Category = defaultString(m.Category, MaterialCategoryGeneric)
	m.IPGrade = defaultString(m.IPGrade, IPGradeCommercial)
	// §10.5 review gate defaults: human-authored intake is approved;
	// distillation explicitly sends machine_distilled + pending_review.
	m.ReviewStatus = defaultString(m.ReviewStatus, ReviewApproved)
	m.Origin = defaultString(m.Origin, OriginHuman)
	if !validMaterialCategories[m.Category] {
		return Material{}, coded(httpapi.CodeValidationError, "category outside the closed set")
	}
	if !validIPGrades[m.IPGrade] {
		return Material{}, coded(httpapi.CodeValidationError, "ip_grade outside the closed set")
	}
	if !validReviewStatuses[m.ReviewStatus] {
		return Material{}, coded(httpapi.CodeValidationError, "review_status outside the closed set")
	}
	if !validOrigins[m.Origin] {
		return Material{}, coded(httpapi.CodeValidationError, "origin outside the closed set")
	}
	if m.Tags == nil {
		m.Tags = []string{}
	}
	m.ContentHash = ContentHash(m.Title, m.Description, m.Content)

	// Hash-idempotent embedding: reuse the stored row identity and skip
	// recompute when the content is unchanged.
	contentChanged := true
	if existingID, existingHash, err := s.repo.MaterialMeta(ctx, m.Source, m.ExternalID); err == nil {
		m.ID = existingID
		contentChanged = existingHash != m.ContentHash
	} else if !errors.Is(err, ErrNotFound) {
		return Material{}, err
	}
	if m.ID == "" {
		m.ID = s.newID()
	}
	m.CreatedAt = s.now().UTC()

	var parentVec []float32
	var chunks []MaterialChunk
	if s.embedder != nil && contentChanged {
		parentVec, chunks = s.embedMaterial(ctx, m)
		if parentVec != nil {
			m.EmbeddingModel = s.embedModel
		}
	}

	stored, err := s.repo.UpsertMaterial(ctx, m, parentVec)
	if err != nil {
		return Material{}, err
	}
	// Chunk rows are rewritten only when content changed AND the embed
	// succeeded; an unchanged hash keeps the existing rows (idempotency),
	// a degraded embed keeps whatever was there before (stale chunks are
	// still better than none; the next successful re-ingest rewrites them).
	if contentChanged && parentVec != nil {
		if err := s.repo.ReplaceMaterialChunks(ctx, stored, chunks); err != nil {
			return Material{}, err
		}
	}
	return stored, nil
}

// embedMaterial computes the parent vector and the chunk set in one batch
// call. Any failure degrades to (nil, nil) with a WARN: the ore lands
// with a NULL embedding and stays retrievable through the FTS channel.
func (s *Service) embedMaterial(ctx context.Context, m Material) ([]float32, []MaterialChunk) {
	parentText := m.Title + "\n" + m.Description + "\n" + capRunes(m.Content, parentEmbedContentCap)
	chunkTexts := chunkContent(m.Content)
	if len(chunkTexts) > maxChunks {
		s.logger.Warn("material chunk count capped",
			slog.String("material_id", m.ID), slog.Int("chunks", len(chunkTexts)))
		chunkTexts = chunkTexts[:maxChunks]
	}

	texts := append([]string{parentText}, chunkTexts...)
	embedCtx, cancel := context.WithTimeout(ctx, ingestEmbedTimeout)
	defer cancel()
	vecs, err := s.embedder.Embed(embedCtx, texts)
	if err != nil || len(vecs) != len(texts) {
		s.logger.Warn("embedding service unavailable at intake; material stored without embedding",
			slog.String("material_id", m.ID), slog.Any("error", err))
		return nil, nil
	}

	chunks := make([]MaterialChunk, len(chunkTexts))
	for i, text := range chunkTexts {
		chunks[i] = MaterialChunk{Idx: i, Content: text, Embedding: vecs[i+1]}
	}
	return vecs[0], chunks
}

// chunkContent splits long ore into paragraph-aware chunks
// (forge_order_loop_spec §9.5): content <= chunkThreshold runes is not
// chunked; otherwise paragraphs are packed up to ~chunkTarget runes per
// chunk, and a single oversized paragraph is hard-split at chunkHardMax.
func chunkContent(content string) []string {
	if len([]rune(content)) <= chunkThreshold {
		return nil
	}
	var chunks []string
	var current strings.Builder
	currentRunes := 0
	flush := func() {
		if text := strings.TrimSpace(current.String()); text != "" {
			chunks = append(chunks, text)
		}
		current.Reset()
		currentRunes = 0
	}
	for _, para := range strings.Split(content, "\n\n") {
		paraRunes := len([]rune(para))
		if paraRunes > chunkHardMax {
			flush()
			runes := []rune(para)
			for start := 0; start < len(runes); start += chunkHardMax {
				end := min(start+chunkHardMax, len(runes))
				chunks = append(chunks, strings.TrimSpace(string(runes[start:end])))
			}
			continue
		}
		if currentRunes > 0 && currentRunes+paraRunes > chunkTarget {
			flush()
		}
		if currentRunes > 0 {
			current.WriteString("\n\n")
			currentRunes += 2
		}
		current.WriteString(para)
		currentRunes += paraRunes
	}
	flush()
	return chunks
}

func capRunes(s string, max int) string {
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max])
}

func (s *Service) OpsListMaterials(ctx context.Context, cursor *httpapi.Cursor, limit int) (httpapi.Page[Material], error) {
	materials, err := s.repo.ListMaterials(ctx, cursor, limit+1)
	if err != nil {
		return httpapi.Page[Material]{}, err
	}
	for i := range materials {
		materials[i].Content = "" // list view stays light; full text via intake echo
	}
	return httpapi.NewPage(materials, limit, func(m Material) (time.Time, string) { return m.CreatedAt, m.ID }), nil
}

// ---- quality-source supply loop (forge_order_loop_spec §10) ----

const (
	maxGapsPerReport     = 10
	requestsDefaultLimit = 50
	requestsMaxLimit     = 200
)

// ReportMaterialGaps lands the confirm supervisor's gap report into the
// aggregated material_requests pool (§10.2/§10.3). Items with an empty
// gap are skipped; the report is capped at maxGapsPerReport.
func (s *Service) ReportMaterialGaps(ctx context.Context, forgeID string, gaps []MaterialGap) (int, error) {
	if strings.TrimSpace(forgeID) == "" {
		return 0, ErrValidation
	}
	if len(gaps) > maxGapsPerReport {
		gaps = gaps[:maxGapsPerReport]
	}
	now := s.now().UTC()
	landed := 0
	for _, gap := range gaps {
		label := strings.TrimSpace(gap.Gap)
		if label == "" {
			continue
		}
		domain := GapKey(gap.Domain)
		if domain == "" {
			domain = "general"
		}
		req := MaterialRequest{
			ID: s.newID(), Domain: domain, GapKey: GapKey(label), GapLabel: label,
			Detail: strings.TrimSpace(gap.Detail), Status: RequestOpen, SeenCount: 1,
			LastForgeID: forgeID, CreatedAt: now, UpdatedAt: now,
		}
		stored, err := s.repo.UpsertMaterialRequest(ctx, req)
		if err != nil {
			return landed, err
		}
		landed++
		s.metrics.MaterialGapReported(stored.Domain)
	}
	return landed, nil
}

func (s *Service) OpsListMaterialRequests(ctx context.Context, status string, limit int) ([]MaterialRequest, error) {
	if status != "" && status != RequestOpen && !validRequestUpdates[status] {
		return nil, coded(httpapi.CodeValidationError, "status outside the closed set")
	}
	if limit <= 0 {
		limit = requestsDefaultLimit
	}
	if limit > requestsMaxLimit {
		limit = requestsMaxLimit
	}
	return s.repo.ListMaterialRequests(ctx, status, limit)
}

// OpsSetMaterialRequestStatus is the manual disposition + distill
// write-back path (open -> fulfilled|dismissed).
func (s *Service) OpsSetMaterialRequestStatus(ctx context.Context, id, status, fulfilledBy string) (MaterialRequest, error) {
	if strings.TrimSpace(id) == "" || !validRequestUpdates[status] {
		return MaterialRequest{}, coded(httpapi.CodeValidationError, "status must be fulfilled or dismissed")
	}
	return s.repo.SetMaterialRequestStatus(ctx, id, status, strings.TrimSpace(fulfilledBy))
}

// OpsReviewMaterial is the §10.5 owner review verdict: approve admits the
// ore to the forge retrieval surface, reject keeps it out permanently.
func (s *Service) OpsReviewMaterial(ctx context.Context, id, action string) (Material, error) {
	var status string
	switch action {
	case "approve":
		status = ReviewApproved
	case "reject":
		status = ReviewRejected
	default:
		return Material{}, coded(httpapi.CodeValidationError, "action must be approve or reject")
	}
	if strings.TrimSpace(id) == "" {
		return Material{}, ErrValidation
	}
	m, err := s.repo.SetMaterialReview(ctx, id, status)
	if err != nil {
		return Material{}, err
	}
	s.metrics.MaterialReviewed(status)
	return m, nil
}

func defaultString(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
