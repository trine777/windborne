package forgeworker

import (
	"context"
	"errors"
	"net/url"
	"strconv"

	"github.com/windborne/backend/internal/shared/internalclient"
)

// Tokens is the phase-callback tokens object (api_spec §5.2).
type Tokens struct {
	PromptTokens          int     `json:"prompt_tokens"`
	CompletionTokens      int     `json:"completion_tokens"`
	PromptCacheHitTokens  int     `json:"prompt_cache_hit_tokens,omitempty"`
	PromptCacheMissTokens int     `json:"prompt_cache_miss_tokens,omitempty"`
	Model                 string  `json:"model,omitempty"`
	CostUSD               float64 `json:"cost_usd"`
	PriceCardAsOf         string  `json:"price_card_as_of,omitempty"`
}

// SkillPayload is the engrave skill payload reported to the control plane.
type SkillPayload struct {
	Name        string         `json:"name"`
	Version     string         `json:"version"`
	Manifest    map[string]any `json:"manifest"`
	ArtifactRef string         `json:"artifact_ref"`
	DocStatus   string         `json:"doc_status,omitempty"`
	BundleState string         `json:"bundle_state,omitempty"`
}

type PhaseReport struct {
	Phase        string         `json:"phase"`
	Node         string         `json:"node"`
	PhaseSeq     int            `json:"phase_seq"`
	State        string         `json:"state"`
	Terminal     bool           `json:"terminal"`
	Flag         string         `json:"flag,omitempty"`
	Summary      map[string]any `json:"forge_state_summary,omitempty"`
	SkillPayload *SkillPayload  `json:"skill_payload,omitempty"`
	FailReason   string         `json:"fail_reason,omitempty"`
	Tokens       *Tokens        `json:"tokens,omitempty"`
}

// Flag completion-field names (forge_order_loop_spec §3; closed set owned
// by the control plane).
const (
	FlagMaterialsRetrieved = "materials_retrieved"
	FlagPlanConfirmed      = "plan_confirmed"
	FlagForged             = "forged"
	FlagAudited            = "audited"
	FlagEngraved           = "engraved"
	FlagDocumented         = "documented"
)

// MaterialHit is one materials-yard retrieval result. Content carries the
// capped full text: the transformer paradigm (forge_order_loop_spec §8)
// distils nail domain content from it, cited by material id.
type MaterialHit struct {
	ID       string  `json:"id"`
	Source   string  `json:"source"`
	Title    string  `json:"title"`
	Category string  `json:"category"`
	Excerpt  string  `json:"excerpt"`
	Content  string  `json:"content"`
	Score    float64 `json:"score"`
}

// MaterialGap is one quality-limiting ore gap reported to the control
// plane after the confirm verdict (forge_order_loop_spec §10.2).
type MaterialGap struct {
	Domain string `json:"domain"`
	Gap    string `json:"gap"`
	Detail string `json:"detail,omitempty"`
}

// MaterialIntake mirrors the nailforge ops-intake material body; the
// distill pipeline uses it to land pending_review quality-source ore
// (forge_order_loop_spec §10.4).
type MaterialIntake struct {
	Source          string   `json:"source"`
	ExternalID      string   `json:"external_id"`
	Title           string   `json:"title"`
	Description     string   `json:"description"`
	Content         string   `json:"content"`
	Tags            []string `json:"tags"`
	Category        string   `json:"category"`
	IPGrade         string   `json:"ip_grade"`
	ReviewStatus    string   `json:"review_status,omitempty"`
	Origin          string   `json:"origin,omitempty"`
	DistilledFrom   []string `json:"distilled_from,omitempty"`
	OriginRequestID string   `json:"origin_request_id,omitempty"`
}

// AcceptanceResult is the final acceptance verdict from the control plane.
type AcceptanceResult struct {
	AcceptanceState string   `json:"acceptance_state"`
	MissingFlags    []string `json:"missing_flags,omitempty"`
}

// Attachment is one user-brought reference attachment bound to the forge
// (forge-0008 §A). ExtractedText is non-empty only for text-class kinds;
// binary (pdf/image) carries metadata only -- the LLM does not read it.
type Attachment struct {
	ID            string `json:"id"`
	Filename      string `json:"filename"`
	ContentType   string `json:"content_type"`
	Kind          string `json:"kind"`
	SizeBytes     int64  `json:"size_bytes"`
	ExtractedText string `json:"extracted_text,omitempty"`
}

// ClarifyTurn is one settled/ pending intent-clarify turn (forge-0008 §B):
// the worker reads answered turns to fold the owner's answers into the
// forge context and to count rounds used.
type ClarifyTurn struct {
	TurnSeq   int      `json:"turn_seq"`
	Questions []string `json:"questions"`
	Answer    string   `json:"answer,omitempty"`
	Status    string   `json:"status"`
}

type BillingState struct {
	State         string `json:"billing_state"`
	ReservationID string `json:"reservation_id,omitempty"`
	Kind          string `json:"kind,omitempty"` // paid|free
}

// DecompositionPackage is one independent, separately-deliverable SKILL
// package proposed by the decompose node (forge_order_loop_spec §13.4); the
// nail count is the number of these packages, not the hidden atomic steps
// inside any single package.
type DecompositionPackage struct {
	Title            string   `json:"title"`
	Responsibilities []string `json:"responsibilities,omitempty"`
}

// DecompositionResult is the control plane's verdict on a recorded plan:
// the billed tier on the package count and whether the selection gate was
// opened (the worker pauses on GateRequired, exactly like a clarify pause).
type DecompositionResult struct {
	ProposedCount int    `json:"proposed_count"`
	BilledUnits   int    `json:"billed_units"`
	BilledCount   int    `json:"billed_count"`
	GateRequired  bool   `json:"gate_required"`
	OverLimit     bool   `json:"over_limit"`
	Status        string `json:"status"`
}

// DecompositionPlan is the settled (or pending) plan the worker reads back
// on resume: a decided plan carries the kept packages + billed tier so the
// worker proceeds to fire without re-proposing (N never drifts).
type DecompositionPlan struct {
	Packages        []DecompositionPackage `json:"packages"`
	ProposedCount   int                    `json:"proposed_count"`
	Status          string                 `json:"status"`
	SelectedIndices []int                  `json:"selected_indices,omitempty"`
	BilledCount     int                    `json:"billed_count,omitempty"`
	BilledUnits     int                    `json:"billed_units,omitempty"`
}

// SelectedPackages returns the kept subset (decided gate) or all packages.
func (p *DecompositionPlan) SelectedPackages() []DecompositionPackage {
	if p == nil {
		return nil
	}
	if len(p.SelectedIndices) == 0 {
		return p.Packages
	}
	out := make([]DecompositionPackage, 0, len(p.SelectedIndices))
	for _, i := range p.SelectedIndices {
		if i >= 0 && i < len(p.Packages) {
			out = append(out, p.Packages[i])
		}
	}
	return out
}

// Control-plane billing answer classification (4-class disposition).
var (
	ErrBillingNotHeld = errors.New("ErrResNotHeld")
	ErrBillingUnknown = errors.New("ErrUnknownRes")
)

// ControlPlane is the worker -> nailforge callback port (api_spec §5.2 +
// forge_order_loop_spec §4); the worker never talks to the account wallet
// directly.
type ControlPlane interface {
	ReportPhase(ctx context.Context, forgeID string, report PhaseReport) error
	Billing(ctx context.Context, forgeID, action, idempotencyKey string) (BillingState, error)
	BillingState(ctx context.Context, forgeID string) (BillingState, error)
	// SearchMaterials is the materials-yard RAG retrieval (forging never
	// produces from thin air); category is the optional closed-set
	// pre-filter ("" = all categories).
	SearchMaterials(ctx context.Context, query, category string, limit int) ([]MaterialHit, error)
	// Acceptance triggers the terminal completeness check.
	Acceptance(ctx context.Context, forgeID string) (AcceptanceResult, error)
	// ReportMaterialGaps lands the confirm supervisor's gap report
	// (forge_order_loop_spec §10.2; callers treat failures as WARN-only).
	ReportMaterialGaps(ctx context.Context, forgeID string, gaps []MaterialGap) error
	// UpsertMaterial is the ops intake used by the distill pipeline
	// (§10.4); returns the landed material id.
	UpsertMaterial(ctx context.Context, m MaterialIntake) (string, error)
	// SetMaterialRequestStatus writes back a fulfilled/dismissed ticket.
	SetMaterialRequestStatus(ctx context.Context, requestID, status, fulfilledBy string) error
	// Attachments returns the user-brought attachments bound to the forge
	// (forge-0008 §A); text kinds carry their extracted body.
	Attachments(ctx context.Context, forgeID string) ([]Attachment, error)
	// RaiseClarify pauses the forge for owner clarification (forge-0008
	// §B): records the question turn and flips the job to clarifying.
	RaiseClarify(ctx context.Context, forgeID string, questions []string) error
	// ClarifyTurns returns the forge's clarify-turn history (settled +
	// pending) so the worker folds answers in and counts rounds.
	ClarifyTurns(ctx context.Context, forgeID string) ([]ClarifyTurn, error)
	// RecordDecomposition reports the decompose node's proposed packages
	// (forge_order_loop_spec §13.4); the verdict tells the worker the
	// billed tier and whether to pause for the owner's selection gate.
	RecordDecomposition(ctx context.Context, forgeID string, packages []DecompositionPackage) (DecompositionResult, error)
	// Decomposition reads the settled/pending plan on resume; nil when the
	// forge never ran the decompose node.
	Decomposition(ctx context.Context, forgeID string) (*DecompositionPlan, error)
}

// HTTPControlPlane talks to nailforge-control over NAILFORGE_URL with
// X-Internal-Token auth.
type HTTPControlPlane struct {
	client internalclient.Client
}

func NewHTTPControlPlane(client internalclient.Client) HTTPControlPlane {
	return HTTPControlPlane{client: client}
}

func (c HTTPControlPlane) ReportPhase(ctx context.Context, forgeID string, report PhaseReport) error {
	return c.client.Post(ctx, "/internal/forge/"+forgeID+"/phase", report, nil)
}

func (c HTTPControlPlane) Billing(ctx context.Context, forgeID, action, idempotencyKey string) (BillingState, error) {
	var state BillingState
	err := c.client.Post(ctx, "/internal/forge/"+forgeID+"/billing", map[string]string{
		"action": action, "idempotency_key": idempotencyKey,
	}, &state)
	if err != nil {
		return BillingState{}, mapBillingError(err)
	}
	return state, nil
}

func (c HTTPControlPlane) BillingState(ctx context.Context, forgeID string) (BillingState, error) {
	var state BillingState
	if err := c.client.Get(ctx, "/internal/forge/"+forgeID+"/billing-state", &state); err != nil {
		return BillingState{}, err
	}
	return state, nil
}

func (c HTTPControlPlane) SearchMaterials(ctx context.Context, query, category string, limit int) ([]MaterialHit, error) {
	var out struct {
		Items []MaterialHit `json:"items"`
	}
	path := "/internal/materials/search?q=" + url.QueryEscape(query) + "&limit=" + strconv.Itoa(limit)
	if category != "" {
		path += "&category=" + url.QueryEscape(category)
	}
	if err := c.client.Get(ctx, path, &out); err != nil {
		return nil, err
	}
	return out.Items, nil
}

func (c HTTPControlPlane) ReportMaterialGaps(ctx context.Context, forgeID string, gaps []MaterialGap) error {
	return c.client.Post(ctx, "/internal/forge/"+forgeID+"/material-gaps",
		map[string]any{"items": gaps}, nil)
}

func (c HTTPControlPlane) UpsertMaterial(ctx context.Context, m MaterialIntake) (string, error) {
	var out struct {
		ID string `json:"id"`
	}
	if err := c.client.Post(ctx, "/internal/ops/materials", m, &out); err != nil {
		return "", err
	}
	return out.ID, nil
}

func (c HTTPControlPlane) SetMaterialRequestStatus(ctx context.Context, requestID, status, fulfilledBy string) error {
	return c.client.Post(ctx, "/internal/ops/material-requests/"+requestID+"/status",
		map[string]string{"status": status, "fulfilled_by": fulfilledBy}, nil)
}

func (c HTTPControlPlane) Acceptance(ctx context.Context, forgeID string) (AcceptanceResult, error) {
	var out AcceptanceResult
	if err := c.client.Post(ctx, "/internal/forge/"+forgeID+"/acceptance", map[string]string{}, &out); err != nil {
		return AcceptanceResult{}, err
	}
	return out, nil
}

func (c HTTPControlPlane) Attachments(ctx context.Context, forgeID string) ([]Attachment, error) {
	var out struct {
		Items []Attachment `json:"items"`
	}
	if err := c.client.Get(ctx, "/internal/forge/"+forgeID+"/attachments", &out); err != nil {
		return nil, err
	}
	return out.Items, nil
}

func (c HTTPControlPlane) RaiseClarify(ctx context.Context, forgeID string, questions []string) error {
	return c.client.Post(ctx, "/internal/forge/"+forgeID+"/clarify-request",
		map[string]any{"questions": questions}, nil)
}

func (c HTTPControlPlane) ClarifyTurns(ctx context.Context, forgeID string) ([]ClarifyTurn, error) {
	var out struct {
		Items []ClarifyTurn `json:"items"`
	}
	if err := c.client.Get(ctx, "/internal/forge/"+forgeID+"/clarify-turns", &out); err != nil {
		return nil, err
	}
	return out.Items, nil
}

func (c HTTPControlPlane) RecordDecomposition(ctx context.Context, forgeID string, packages []DecompositionPackage) (DecompositionResult, error) {
	var out DecompositionResult
	err := c.client.Post(ctx, "/internal/forge/"+forgeID+"/decompose",
		map[string]any{"packages": packages}, &out)
	if err != nil {
		return DecompositionResult{}, err
	}
	return out, nil
}

func (c HTTPControlPlane) Decomposition(ctx context.Context, forgeID string) (*DecompositionPlan, error) {
	var out DecompositionPlan
	if err := c.client.Get(ctx, "/internal/forge/"+forgeID+"/decomposition", &out); err != nil {
		return nil, err
	}
	// A forge that never ran the decompose node returns a null body that
	// decodes to the zero value (no packages, empty status).
	if out.Status == "" && len(out.Packages) == 0 {
		return nil, nil
	}
	return &out, nil
}

func mapBillingError(err error) error {
	var clientErr internalclient.Error
	if !errors.As(err, &clientErr) {
		return err
	}
	switch clientErr.Code {
	case "ErrResNotHeld":
		return ErrBillingNotHeld
	case "ErrUnknownRes":
		return ErrBillingUnknown
	default:
		return err
	}
}
