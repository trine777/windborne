// Package nailforge implements the Forge BC control plane (api_spec §5,
// FORGE_DOMAIN_RESOLUTION R1-R8): forge job acceptance, worker callbacks,
// centralized billing, the engrave commit-intent chain, skills persistence
// and the operator surface.
package nailforge

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/windborne/backend/internal/shared/httpapi"
)

// ForgeJob.status closed set (R1 + forge-0008 intake increment: clarifying
// is the pre-charge intent-clarification wait state, see
// docs/eng_spec/forge_intake_attachments_clarify.md §B).
const (
	StatusPending    = "pending"
	StatusQueued     = "queued"
	StatusClarifying = "clarifying"
	StatusForging    = "forging"
	StatusDone       = "done"
	StatusFailed     = "failed"
	StatusRejected   = "rejected"
)

// Node execution closed set (R1 9 nodes + order-loop extension
// forge_order_loop_spec.md: materials RAG retrieval + confirm supervisor;
// + lint = the worker's deterministic guards between fire and earth --
// symbol coverage and package structure, forge_order_loop_spec §11.4).
const (
	NodeWind        = "wind"
	NodeMaterials   = "materials"
	NodeClarify     = "clarify"
	NodeConfirm     = "confirm"
	NodeReserve     = "reserve"
	NodeFire        = "fire"
	NodeLint        = "lint"
	NodeEarth       = "earth"
	NodeEngrave     = "engrave"
	NodeWater       = "water"
	NodeVoid        = "void"
	NodeEscalate    = "escalate"
	NodeFailRelease = "fail_release"
)

// phase event closed set (R1, enum6).
const (
	PhaseClarifying  = "clarifying"
	PhaseForging     = "forging"
	PhaseAuditing    = "auditing"
	PhaseDocumenting = "documenting"
	PhaseDone        = "done"
	PhaseFailed      = "failed"
)

// Billing state closed set (api_spec §5.2 billing-state).
const (
	BillingNone      = "none"
	BillingReserved  = "reserved"
	BillingCommitted = "committed"
	BillingReleased  = "released"
)

const (
	ReservationKindPaid = "paid"
	ReservationKindFree = "free"
)

// Billing actions (R7).
const (
	ActionCommit      = "commit"
	ActionCommitFree  = "commit_free"
	ActionRelease     = "release"
	ActionReleaseFree = "release_free"
)

// fail_reason application-layer closed set (R3) plus "abandoned" for the
// R7 owner-abandon path and the order-loop reasons (plan_rejected /
// flags_incomplete, forge_order_loop_spec §6).
const (
	FailTTLRelease      = "ttl_release"
	FailPipelineError   = "pipeline_error"
	FailAuditFailed     = "audit_failed"
	FailTokenBudget     = "token_budget_exceeded"
	FailAcceptTimeout   = "accept_timeout"
	FailEnqueueLost     = "enqueue_lost"
	FailEscalateAbort   = "escalate_abort"
	FailArtifactUpload  = "artifact_upload_failed"
	FailAbandoned       = "abandoned"
	FailPlanRejected    = "plan_rejected"
	FailFlagsIncomplete = "flags_incomplete"
	// FailInsufficientMaterials is the transformer-paradigm reject
	// (forge_order_loop_spec §8.3): the confirm supervisor judged the
	// retrieved ore insufficient to forge without inventing domain content.
	FailInsufficientMaterials = "insufficient_materials"
	// FailClarifyTimeout is the intake-clarify deadline reject (forge-0008
	// §B): the job sat in clarifying past CLARIFY_DEADLINE unanswered, so
	// the hold is released with zero billing.
	FailClarifyTimeout = "clarify_timeout"
)

// Flag completion-field closed set (forge_order_loop_spec §3).
const (
	FlagMaterialsRetrieved = "materials_retrieved"
	FlagPlanConfirmed      = "plan_confirmed"
	FlagForged             = "forged"
	FlagAudited            = "audited"
	FlagEngraved           = "engraved"
	FlagDocumented         = "documented"
	FlagAccepted           = "accepted"
)

// Final acceptance state closed set (forge_jobs.acceptance_state).
const (
	AcceptancePending  = "pending"
	AcceptanceAccepted = "accepted"
	AcceptanceFailed   = "failed"
)

var validFlags = map[string]bool{
	FlagMaterialsRetrieved: true, FlagPlanConfirmed: true, FlagForged: true,
	FlagAudited: true, FlagEngraved: true, FlagDocumented: true,
}

// RequiredFlags is the acceptance-mandatory set; documented stays optional
// (L3 degraded delivery keeps its no-refund semantics).
var RequiredFlags = []string{
	FlagMaterialsRetrieved, FlagPlanConfirmed, FlagForged, FlagAudited, FlagEngraved,
}

// PreCommitFlags must all be set before a billing commit is honored
// (the pre-charge half of the acceptance gate; engraved is set by the
// same engrave report that carries the skill payload).
var PreCommitFlags = []string{
	FlagMaterialsRetrieved, FlagPlanConfirmed, FlagForged, FlagAudited, FlagEngraved,
}

const (
	PublishStateUnpublished = "unpublished"
	PublishStatePublished   = "published"

	DocStatusPending  = "pending"
	DocStatusComplete = "complete"

	BundleNailOnly = "nail_only"
	BundleFull     = "full"
	BundleDegraded = "degraded"
)

// PaidForgeAmount is the standard paid reserve (SCOPE §3.6: 500 fen-credit).
const PaidForgeAmount int64 = 500

var validNodes = map[string]bool{
	NodeWind: true, NodeMaterials: true, NodeClarify: true, NodeConfirm: true, NodeReserve: true,
	NodeFire: true, NodeLint: true, NodeEarth: true, NodeEngrave: true, NodeWater: true,
	NodeVoid: true, NodeEscalate: true, NodeFailRelease: true,
}

var validPhases = map[string]bool{
	PhaseClarifying: true, PhaseForging: true, PhaseAuditing: true,
	PhaseDocumenting: true, PhaseDone: true, PhaseFailed: true,
}

var validStepStates = map[string]bool{"started": true, "ok": true, "error": true}

// Error is the coded API error carried through the service layer; HTTP
// status is resolved through api_spec §0.1 unless overridden.
type Error struct {
	Code    string
	Message string
	Status  int // optional override (400 sub-codes)
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

func (e *Error) HTTPStatus() int {
	if e.Status != 0 {
		return e.Status
	}
	return httpapi.StatusFor(e.Code)
}

func coded(code, message string) *Error { return &Error{Code: code, Message: message} }

var (
	ErrNotFound        = coded(httpapi.CodeErrNotFound, "resource not found")
	ErrValidation      = coded(httpapi.CodeValidationError, "request validation failed")
	ErrIntentRequired  = &Error{Code: "INTENT_REQUIRED", Message: "intent_brief is required", Status: http.StatusBadRequest}
	ErrIntentTooLong   = &Error{Code: "INTENT_TOO_LONG", Message: "intent_brief exceeds INTENT_MAX_CHARS", Status: http.StatusBadRequest}
	ErrTokenBudgetL0   = coded(httpapi.CodeErrTokenBudget, "estimated token cost exceeds FORGE_TOKEN_BUDGET")
	ErrInsufficient    = coded(httpapi.CodeErrInsufficient, "insufficient credits")
	ErrTooManySessions = coded(httpapi.CodeTooManySessions, "too many active forge sessions")
	ErrQueueSaturated  = coded(httpapi.CodeForgeQueueSaturated, "forge queue is saturated")
	ErrSkillNotOwned   = coded(httpapi.CodeSkillNotOwned, "skill is not owned by the caller")
	ErrSkillNotForged  = coded(httpapi.CodeSkillNotForged, "skill artifact is not ready")
	ErrResNotHeld      = coded(httpapi.CodeErrResNotHeld, "reservation is not held")
	ErrUnknownRes      = coded(httpapi.CodeErrUnknownRes, "unknown reservation")

	// Intake-clarify guards (forge-0008 §B).
	ErrForgeSessionClosed = coded(httpapi.CodeForgeSessionClosed, "forge session is not awaiting clarification")
	ErrClarifyTurnStale   = coded(httpapi.CodeClarifyTurnStale, "clarify turn is stale")
	// Attachment shape guard (api_spec §5 400 sub-code UPLOAD_NOT_SUPPORTED).
	ErrUploadNotSupported = &Error{Code: "UPLOAD_NOT_SUPPORTED", Message: "attachment type or size is not supported", Status: http.StatusBadRequest}
)

// TokenUsage mirrors the phase-callback tokens object (api_spec §5.2).
type TokenUsage struct {
	PromptTokens          int     `json:"prompt_tokens"`
	CompletionTokens      int     `json:"completion_tokens"`
	PromptCacheHitTokens  int     `json:"prompt_cache_hit_tokens,omitempty"`
	PromptCacheMissTokens int     `json:"prompt_cache_miss_tokens,omitempty"`
	Model                 string  `json:"model,omitempty"`
	CostUSD               float64 `json:"cost_usd"`
	PriceCardAsOf         string  `json:"price_card_as_of,omitempty"`
}

func (u TokenUsage) Total() int { return u.PromptTokens + u.CompletionTokens }

// SkillPayload is the engrave skill_payload shape (R8 forge_commit_intents).
type SkillPayload struct {
	Name        string         `json:"name"`
	Version     string         `json:"version"`
	Manifest    map[string]any `json:"manifest"`
	ArtifactRef string         `json:"artifact_ref"`
	DocStatus   string         `json:"doc_status,omitempty"`
	BundleState string         `json:"bundle_state,omitempty"`
}

// ForgeJob is the control-plane aggregate. Spec snapshot fields map to the
// forge_jobs.spec jsonb {intent_brief, materials_ref?, brief_hash} (R6).
type ForgeJob struct {
	ID           string
	AccountID    string
	IntentBrief  string
	MaterialsRef string
	BriefHash    string

	Status          string
	ReservationID   string
	ReservationKind string
	BillingState    string
	SkillID         string
	FailReason      string

	// Flags are the structured completion fields merged from worker phase
	// reports; AcceptanceState is the final acceptance verdict
	// (forge_order_loop_spec §3/§4).
	Flags           map[string]bool
	AcceptanceState string

	QueuedAt  *time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
}

// MissingFlags returns the required flags not yet set on the job.
func (j ForgeJob) MissingFlags(required []string) []string {
	var missing []string
	for _, flag := range required {
		if !j.Flags[flag] {
			missing = append(missing, flag)
		}
	}
	return missing
}

// WithFlag returns a copy of the job with the flag set (flags merge
// monotonically; never unset by callbacks).
func (j ForgeJob) WithFlag(flag string) ForgeJob {
	flags := make(map[string]bool, len(j.Flags)+1)
	for k, v := range j.Flags {
		flags[k] = v
	}
	flags[flag] = true
	j.Flags = flags
	return j
}

func (j ForgeJob) Terminal() bool {
	return j.Status == StatusDone || j.Status == StatusFailed || j.Status == StatusRejected
}

// ForgeStep is one forge_steps row; everything beyond (job, step, state, at)
// is carried in the detail jsonb (R8 §6.2).
type ForgeStep struct {
	ID    string
	JobID string
	Node  string // forge_steps.step
	State string // started|ok|error

	Phase        string         `json:"phase"`
	PhaseSeq     int            `json:"phase_seq"`
	Terminal     bool           `json:"terminal,omitempty"`
	Flag         string         `json:"flag,omitempty"`
	Tokens       *TokenUsage    `json:"tokens,omitempty"`
	Summary      map[string]any `json:"summary,omitempty"`
	SkillPayload *SkillPayload  `json:"skill_payload,omitempty"`
	FailReason   string         `json:"fail_reason,omitempty"`

	At time.Time
}

// Material category closed set (forge_order_loop_spec §8.4):
// quality_source = human-curated domain judgment (质源), domain_reference =
// domain facts, generic = generic engineering method.
const (
	MaterialCategoryQualitySource   = "quality_source"
	MaterialCategoryDomainReference = "domain_reference"
	MaterialCategoryGeneric         = "generic"
)

// Material IP grade closed set (forge_order_loop_spec §8.4): commercial may
// enter commercial nails; internal_only is reference material that the
// forge retrieval surface must never return.
const (
	IPGradeCommercial   = "commercial"
	IPGradeInternalOnly = "internal_only"
)

// Material review-status closed set (forge_order_loop_spec §10.5): the
// forge retrieval surface hard-filters on approved, so machine-distilled
// ore never enters a commercial nail before owner review.
const (
	ReviewApproved      = "approved"
	ReviewPendingReview = "pending_review"
	ReviewRejected      = "rejected"
)

// Material origin closed set (forge_order_loop_spec §10.5).
const (
	OriginHuman            = "human"
	OriginMachineDistilled = "machine_distilled"
)

// material_requests.status closed set (forge_order_loop_spec §10.3).
const (
	RequestOpen      = "open"
	RequestFulfilled = "fulfilled"
	RequestDismissed = "dismissed"
)

// Material is one materials-yard row (forge_order_loop_spec §5/§8.4);
// content is market-safe only (warehouse/ and theory_formal/ have zero
// entry). ContentHash/EmbeddingModel are ingest bookkeeping (§9.5) and
// never accepted from the operator request body.
type Material struct {
	ID          string    `json:"id"`
	Source      string    `json:"source"`
	ExternalID  string    `json:"external_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Content     string    `json:"content"`
	Tags        []string  `json:"tags"`
	Category    string    `json:"category"`
	IPGrade     string    `json:"ip_grade"`
	FetchedAt   *time.Time `json:"fetched_at,omitempty"`
	CreatedAt   time.Time `json:"created_at"`

	// Review gate + provenance lineage (forge_order_loop_spec §10.5).
	// ReviewStatus/Origin default to approved/human at intake;
	// DistilledFrom carries the source material ids of a distilled ore.
	ReviewStatus    string   `json:"review_status,omitempty"`
	Origin          string   `json:"origin,omitempty"`
	DistilledFrom   []string `json:"distilled_from,omitempty"`
	OriginRequestID string   `json:"origin_request_id,omitempty"`

	ContentHash    string `json:"-"`
	EmbeddingModel string `json:"-"`
}

// MaterialGap is one quality-limiting ore gap named by the confirm
// supervisor (forge_order_loop_spec §10.2) -- reported even on approved
// forges.
type MaterialGap struct {
	Domain string `json:"domain"`
	Gap    string `json:"gap"`
	Detail string `json:"detail,omitempty"`
}

// MaterialRequest is one aggregated re-ore ticket (forge_order_loop_spec
// §10.3): same (domain, gap_key) open gaps merge by bumping SeenCount.
type MaterialRequest struct {
	ID          string    `json:"id"`
	Domain      string    `json:"domain"`
	GapKey      string    `json:"gap_key"`
	GapLabel    string    `json:"gap_label"`
	Detail      string    `json:"detail"`
	Status      string    `json:"status"`
	SeenCount   int       `json:"seen_count"`
	LastForgeID string    `json:"last_forge_id,omitempty"`
	FulfilledBy string    `json:"fulfilled_by,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// GapKey normalizes a gap label into the aggregation key: lower-cased
// with whitespace runs folded to single spaces.
func GapKey(label string) string {
	return strings.Join(strings.Fields(strings.ToLower(label)), " ")
}

// MaterialChunk is one chunk row of a long ore (forge_order_loop_spec
// §9.2/§9.5): stored as an extra materials row carrying parent_id and
// chunk_idx; the vector channel may hit it and folds back to the parent.
type MaterialChunk struct {
	Idx       int
	Content   string
	Embedding []float32
}

// ContentHash is the §9.5 ingest idempotency key: embeddings and chunks
// are recomputed only when this hash changes.
func ContentHash(title, description, content string) string {
	sum := sha256.Sum256([]byte(title + "\x1f" + description + "\x1f" + content))
	return hex.EncodeToString(sum[:])
}

// MaterialHit is one retrieval result returned to the worker. Content is
// the capped full text the transformer distils from (forge_order_loop_spec
// §8.1: materials are the only domain-content source, cited by id).
type MaterialHit struct {
	ID       string  `json:"id"`
	Source   string  `json:"source"`
	Title    string  `json:"title"`
	Category string  `json:"category"`
	Excerpt  string  `json:"excerpt"`
	Content  string  `json:"content"`
	Score    float64 `json:"score"`
}

type Skill struct {
	ID           string
	AccountID    string
	ForgeJobID   string
	Name         string
	Version      string
	Manifest     map[string]any
	ArtifactRef  string
	DocStatus    string
	BundleState  string
	PublishState string
	ListPrice    string
	ListCurrency string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// CommitIntent is one forge_commit_intents row (R8): the engrave
// intent-ahead log that the reconcile sweeper lands from.
type CommitIntent struct {
	ForgeID       string
	ReservationID string
	Action        string // commit|commit_free
	SkillPayload  SkillPayload
	SkillsLanded  bool
	CommittedAt   time.Time
	LandedAt      *time.Time
}

// BriefHash is the locked E20 brief hash: sha256 hex of intent_brief (R6).
func BriefHash(intentBrief string) string {
	sum := sha256.Sum256([]byte(intentBrief))
	return hex.EncodeToString(sum[:])
}

// NewUUID returns a random RFC 4122 v4 UUID (forge_db keys are uuid typed).
func NewUUID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("uuid entropy: %w", err))
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
