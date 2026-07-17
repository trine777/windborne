package forgeworker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

// Quality-source distillation (forge_order_loop_spec §10.4): a lightweight
// synchronous pipeline -- NOT a forge job (no order, no billing, no reforge
// loop) -- that smelts same-domain domain_reference ore plus a gap
// description into one candidate quality_source material. The candidate
// lands as origin=machine_distilled + review_status=pending_review and
// never reaches the forge retrieval surface before owner review.

const (
	distillRetrievalTopN = 8
	distillMaxBody       = 64 << 10
)

// ErrDistillNoOre marks the "nothing to distil from" refusal: with zero
// same-domain reference ore the transformer paradigm forbids producing a
// quality source from thin air (the self-write route applies instead).
var ErrDistillNoOre = errors.New("no domain_reference ore retrieved; distillation refused (self-write route)")

// errDistillBadOutput marks an LLM reply that violates the strict §10.4
// output contract (operator-facing endpoint: no lenient posture).
var errDistillBadOutput = errors.New("distillation output violates the contract")

type DistillRequest struct {
	// RequestID is the optional material_requests ticket id; when present
	// a successful distillation writes the ticket back as fulfilled.
	RequestID string `json:"request_id,omitempty"`
	Domain    string `json:"domain"`
	Gap       string `json:"gap"`
	Detail    string `json:"detail,omitempty"`
	// Query overrides the yard search keywords (default: domain + gap).
	Query string `json:"query,omitempty"`
}

type DistillResult struct {
	MaterialID    string   `json:"material_id"`
	ExternalID    string   `json:"external_id"`
	Title         string   `json:"title"`
	DistilledFrom []string `json:"distilled_from"`
	ReviewStatus  string   `json:"review_status"`
	TokensSpent   int      `json:"tokens_spent"`
}

// Distill runs the §10.4 pipeline: retrieve -> transform -> land pending
// review -> write the ticket back.
func (p *Pipeline) Distill(ctx context.Context, req DistillRequest) (DistillResult, error) {
	domain := strings.TrimSpace(strings.ToLower(req.Domain))
	gap := strings.TrimSpace(req.Gap)
	if domain == "" || gap == "" {
		return DistillResult{}, fmt.Errorf("domain and gap are required")
	}
	query := strings.TrimSpace(req.Query)
	if query == "" {
		query = domain + " " + gap
	}

	hits, err := p.Control.SearchMaterials(ctx, query, "domain_reference", distillRetrievalTopN)
	if err != nil {
		return DistillResult{}, fmt.Errorf("distill retrieval: %w", err)
	}
	if len(hits) == 0 {
		return DistillResult{}, ErrDistillNoOre
	}

	resp, err := p.LLM.ChatCompletion(ctx, ChatRequest{
		Model:     p.Cfg.Model,
		Messages:  p.distillPrompt(domain, gap, req.Detail, hits),
		MaxTokens: p.Cfg.AtomMaxTokens,
	})
	if err != nil {
		return DistillResult{}, fmt.Errorf("distill llm call: %w", err)
	}
	model := resp.Model
	if model == "" {
		model = p.Cfg.Model
	}
	p.Metrics.LLMUsage("distill", resp.Usage, costUSD(model, resp.Usage))

	var out struct {
		Title       string   `json:"title"`
		Description string   `json:"description"`
		Content     string   `json:"content"`
		Tags        []string `json:"tags"`
	}
	if err := json.Unmarshal([]byte(unfence(resp.Content)), &out); err != nil {
		return DistillResult{}, fmt.Errorf("%w: non-JSON reply: %v", errDistillBadOutput, err)
	}
	if strings.TrimSpace(out.Title) == "" || strings.TrimSpace(out.Content) == "" {
		return DistillResult{}, fmt.Errorf("%w: title and content are required", errDistillBadOutput)
	}

	sourceIDs := hitIDs(hits)
	externalID := "distilled-" + slugify(domain) + "-" + slugify(gap)
	materialID, err := p.Control.UpsertMaterial(ctx, MaterialIntake{
		Source:          "machine_distilled",
		ExternalID:      externalID, // idempotent: re-distilling a gap overwrites the prior candidate
		Title:           out.Title,
		Description:     out.Description,
		Content:         out.Content,
		Tags:            append(out.Tags, "machine_distilled"),
		Category:        "quality_source",
		IPGrade:         "commercial",
		ReviewStatus:    "pending_review",
		Origin:          "machine_distilled",
		DistilledFrom:   sourceIDs,
		OriginRequestID: req.RequestID,
	})
	if err != nil {
		return DistillResult{}, fmt.Errorf("distill intake: %w", err)
	}

	if req.RequestID != "" {
		if err := p.Control.SetMaterialRequestStatus(ctx, req.RequestID, "fulfilled", materialID); err != nil {
			p.Logger.Warn("distill ticket write-back failed",
				slog.String("request_id", req.RequestID), slog.String("error", err.Error()))
		}
	}
	p.Logger.Info("distillation landed pending review",
		slog.String("material_id", materialID), slog.String("external_id", externalID),
		slog.Int("sources", len(sourceIDs)))
	return DistillResult{
		MaterialID: materialID, ExternalID: externalID, Title: out.Title,
		DistilledFrom: sourceIDs, ReviewStatus: "pending_review",
		TokensSpent: resp.Usage.Total(),
	}, nil
}

// distillPrompt: the transformer paradigm bootstrapped onto itself -- the
// LLM converts reference ore into judgment rules, contributing structure
// and wording only, never domain assertions of its own.
func (p *Pipeline) distillPrompt(domain, gap, detail string, hits []MaterialHit) []ChatMessage {
	user := fmt.Sprintf("domain: %s\ngap (the missing quality-source type): %s\n", domain, gap)
	if strings.TrimSpace(detail) != "" {
		user += "detail: " + detail + "\n"
	}
	user += "\n" + renderMaterials(hits)
	return []ChatMessage{
		{Role: "system", Content: p.systemFor(
			"You are the distillation still: convert the supplied domain_reference ore into ONE quality-source material -- a compact set of judgment rules that closes the named gap for this domain. " +
				"Transformer contract: every rule must be distilled from the supplied materials; cite the supporting material ids inline as [source: material <id>] on each rule. A rule supported by none of the supplied materials must not appear -- if the ore cannot close the gap, output fewer rules rather than inventing any. Your own knowledge shapes structure and wording only. " +
				"Form: judgment rules (decision tables, if-then criteria, thresholds, negative lists), concise enough to inject into a forge prompt; plain language; no theory symbols. " +
				"Reply JSON only: {\"title\":string,\"description\":string,\"content\":string,\"tags\":[string]} -- content is the markdown body of the quality source. phase=distill")},
		{Role: "user", Content: user},
	}
}

func slugify(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			dash = false
		default:
			if !dash && b.Len() > 0 {
				b.WriteByte('-')
				dash = true
			}
		}
	}
	out := strings.Trim(b.String(), "-")
	if len(out) > 60 {
		out = strings.Trim(out[:60], "-")
	}
	if out == "" {
		out = "gap"
	}
	return out
}

// DistillHandler exposes POST /internal/distill on the worker's HTTP
// server (X-Internal-Token guarded; the worker joins the internal mesh as
// a server only for this operator-side endpoint).
func DistillHandler(p *Pipeline, internalToken string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if internalToken == "" || r.Header.Get("X-Internal-Token") != internalToken {
			writeDistillError(w, http.StatusUnauthorized, "Unauthenticated", "internal token required")
			return
		}
		var req DistillRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, distillMaxBody)).Decode(&req); err != nil {
			writeDistillError(w, http.StatusBadRequest, "ValidationError", "invalid request body")
			return
		}
		// One distillation = one LLM call; bound it independently of the
		// client connection's patience.
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Minute)
		defer cancel()
		res, err := p.Distill(ctx, req)
		switch {
		case err == nil:
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(res)
		case errors.Is(err, ErrDistillNoOre):
			writeDistillError(w, http.StatusUnprocessableEntity, "ErrDistillNoOre", err.Error())
		case errors.Is(err, errDistillBadOutput):
			writeDistillError(w, http.StatusBadGateway, "ErrDistillBadOutput", err.Error())
		case strings.Contains(err.Error(), "required"):
			writeDistillError(w, http.StatusBadRequest, "ValidationError", err.Error())
		default:
			p.Logger.Error("distill failed", slog.String("error", err.Error()))
			writeDistillError(w, http.StatusBadGateway, "ErrDistillUpstream", err.Error())
		}
	}
}

func writeDistillError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]string{"code": code, "message": message},
	})
}
