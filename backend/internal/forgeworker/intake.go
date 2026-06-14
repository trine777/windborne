package forgeworker

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"unicode"
)

// loadIntake hydrates the run with the forge's intake context (forge-0008):
// user-brought attachments (extra user-intent-class ore + manifest
// provenance) and the owner's answered clarify turns. Both reads are
// best-effort -- an intake fetch failure must never strand a paid
// reservation, so the forge proceeds without the missing context.
func (p *Pipeline) loadIntake(ctx context.Context, r *run, log *slog.Logger) {
	if atts, err := p.Control.Attachments(ctx, r.forgeID); err != nil {
		log.Warn("attachment fetch failed; forging without user attachments", slog.String("error", err.Error()))
	} else if len(atts) > 0 {
		r.attachCtx, r.attachProv = renderAttachments(atts)
		r.suppliedOre = hasReadableAttachment(atts)
		log.Info("user attachments loaded", slog.Int("count", len(atts)),
			slog.Bool("supplied_ore", r.suppliedOre))
	}
	if turns, err := p.Control.ClarifyTurns(ctx, r.forgeID); err != nil {
		log.Warn("clarify history fetch failed; forging without prior answers", slog.String("error", err.Error()))
	} else {
		r.clarifyCtx, r.clarifyRounds = renderClarify(turns)
	}
}

// userIntake assembles the user-side source block fed to wind/confirm/fire:
// the brief, then the owner's clarification answers (authoritative intent),
// then the user-brought attachments. All three are user-intent-class
// sources under the transformer paradigm.
func (p *Pipeline) userIntake(r *run, brief string) string {
	parts := []string{brief}
	if strings.TrimSpace(r.clarifyCtx) != "" {
		parts = append(parts, r.clarifyCtx)
	}
	if strings.TrimSpace(r.attachCtx) != "" {
		parts = append(parts, r.attachCtx)
	}
	return strings.Join(parts, "\n\n")
}

// renderAttachments builds the prompt block + manifest provenance for the
// user's attachments. Text kinds inline their extracted body; binary kinds
// are recorded metadata-only and explicitly flagged not-machine-read so
// the smith never fabricates their contents (forge-0008 §A).
func renderAttachments(atts []Attachment) (string, []map[string]any) {
	var b strings.Builder
	b.WriteString("User-supplied attachments (additional raw materials the user brought for this forge; treat as user-intent-class sources, cite as [source: user attachment <filename>], never invent beyond them):\n")
	prov := make([]map[string]any, 0, len(atts))
	for _, a := range atts {
		entry := map[string]any{
			"id": a.ID, "filename": a.Filename, "content_type": a.ContentType,
			"kind": a.Kind, "bytes": a.SizeBytes,
		}
		if a.Kind == AttachmentKindText && strings.TrimSpace(a.ExtractedText) != "" {
			fmt.Fprintf(&b, "--- attachment file=%q type=%s ---\n%s\n", a.Filename, a.ContentType, strings.TrimSpace(a.ExtractedText))
			entry["machine_read"] = true
		} else {
			fmt.Fprintf(&b, "--- attachment file=%q type=%s (binary; the forge cannot read this content -- it is recorded as provenance only, do not fabricate what it contains) ---\n", a.Filename, a.ContentType)
			entry["machine_read"] = false
		}
		prov = append(prov, entry)
	}
	return b.String(), prov
}

// AttachmentKindText mirrors the control-plane attachment kind slug so the
// worker classifies text vs binary without importing nailforge.
const AttachmentKindText = "text"

// hasReadableAttachment reports whether the user brought at least one
// machine-readable attachment (text kind with non-empty extracted body).
// Such an attachment is supplied ore under the transformer paradigm
// (forge_order_loop_spec §8.3 route 2: the user's own document is the ore);
// in the upgrade case it carries the mother nail itself. Binary-only
// attachments do NOT qualify -- the smith cannot transform what it cannot
// read, so they must not exempt a from-thin-air request.
func hasReadableAttachment(atts []Attachment) bool {
	for _, a := range atts {
		if a.Kind == AttachmentKindText && strings.TrimSpace(a.ExtractedText) != "" {
			return true
		}
	}
	return false
}

// renderClarify folds the settled clarify turns into an authoritative
// intent block and returns how many rounds were already used.
func renderClarify(turns []ClarifyTurn) (string, int) {
	var b strings.Builder
	count := 0
	for _, t := range turns {
		if t.Status != "answered" && t.Status != "skipped" {
			continue
		}
		count++
		for _, q := range t.Questions {
			fmt.Fprintf(&b, "Q: %s\n", q)
		}
		if t.Status == "skipped" || strings.TrimSpace(t.Answer) == "" {
			b.WriteString("A: (owner skipped; proceed with the manual-declared defaults)\n")
		} else {
			fmt.Fprintf(&b, "A: %s\n", strings.TrimSpace(t.Answer))
		}
	}
	if count == 0 {
		return "", 0
	}
	return "Owner clarifications (the user answered these clarifying questions -- treat the answers as authoritative intent):\n" + b.String(), count
}

// clarifyVerdict is the intent-clarify router's structured conclusion.
type clarifyVerdict struct {
	NeedClarification bool
	Questions         []string
	Reason            string
}

// parseClarifyVerdict reads the clarify router's reply. Non-JSON or a parse
// error defaults to NO clarification so a clear intent is never blocked
// (one-shot preserved, forge-0008 §B).
func parseClarifyVerdict(out string) clarifyVerdict {
	var v struct {
		ClarifyVerdict struct {
			NeedClarification bool     `json:"need_clarification"`
			Questions         []string `json:"questions"`
			Reason            string   `json:"reason"`
		} `json:"clarify_verdict"`
	}
	if err := json.Unmarshal([]byte(unfence(out)), &v); err != nil {
		return clarifyVerdict{}
	}
	questions := make([]string, 0, len(v.ClarifyVerdict.Questions))
	for _, q := range v.ClarifyVerdict.Questions {
		if q = strings.TrimSpace(q); q != "" {
			questions = append(questions, q)
		}
	}
	return clarifyVerdict{
		NeedClarification: v.ClarifyVerdict.NeedClarification,
		Questions:         questions,
		Reason:            v.ClarifyVerdict.Reason,
	}
}

// maybeClarify runs the intent-clarify gate (forge-0008 §B). It returns
// paused=true when the forge was suspended for the owner (caller acks the
// message; the answer re-enqueues from wind). The gate is skipped when
// disabled or the round budget is exhausted, and it defaults to NOT
// pausing on any router/error ambiguity so a clear intent stays one-shot.
func (p *Pipeline) maybeClarify(ctx context.Context, r *run, windOut, materialsCtx string, log *slog.Logger) (bool, error) {
	if !p.Cfg.ClarifyEnabled || p.Cfg.ClarifyMaxRounds <= 0 {
		return false, nil
	}
	if r.clarifyRounds >= p.Cfg.ClarifyMaxRounds {
		// Already clarified the allowed number of rounds: proceed with the
		// intent as-is rather than loop the owner forever.
		return false, nil
	}
	// Deterministic floor (forge_order_loop_spec §A-1): an empty,
	// placeholder, pure-test or too-short intent is forced into
	// clarification regardless of the LLM router -- such intents otherwise
	// slip through and only abort at escalate after wasting the forge.
	detNeeded, detQuestions := deterministicClarifyNeeded(r)
	out, tok, err := p.llmCall(ctx, r, "clarify", "clarifying", p.clarifyPrompt(r, windOut, materialsCtx))
	if err != nil {
		// Clarify is a best-effort router; a call failure must not fail the
		// forge. But the deterministic floor still applies -- a thin intent
		// must clarify even when the router is unavailable.
		if !detNeeded {
			log.Warn("clarify router call failed; proceeding without clarification", slog.String("error", err.Error()))
			return false, nil
		}
		log.Warn("clarify router call failed; falling back to deterministic clarify", slog.String("error", err.Error()))
		if rerr := p.Control.RaiseClarify(ctx, r.forgeID, detQuestions); rerr != nil {
			log.Warn("raise clarify failed; proceeding without clarification", slog.String("error", rerr.Error()))
			return false, nil
		}
		_ = p.report(ctx, r, PhaseReport{Phase: "clarifying", Node: "clarify", State: "ok",
			Summary: map[string]any{"paused": true, "questions": detQuestions, "deterministic": true}})
		log.Info("forge paused for owner clarification (deterministic floor)", slog.Int("questions", len(detQuestions)))
		return true, nil
	}
	verdict := parseClarifyVerdict(out)
	llmNeeded := verdict.NeedClarification && len(verdict.Questions) > 0
	needed := llmNeeded || detNeeded
	if gerr := p.okAndGate(ctx, r, "clarify", "clarifying", "", tok, map[string]any{"need_clarification": needed, "deterministic": detNeeded}); gerr != nil {
		return false, p.fail(ctx, r, "clarify", "clarifying", "clarify_failed", gerr, log)
	}
	if !needed {
		return false, nil
	}
	questions := verdict.Questions
	if len(questions) == 0 {
		questions = detQuestions
	}
	if err := p.Control.RaiseClarify(ctx, r.forgeID, questions); err != nil {
		log.Warn("raise clarify failed; proceeding without clarification", slog.String("error", err.Error()))
		return false, nil
	}
	_ = p.report(ctx, r, PhaseReport{Phase: "clarifying", Node: "clarify", State: "ok",
		Summary: map[string]any{"paused": true, "questions": questions, "deterministic": detNeeded && !llmNeeded}})
	log.Info("forge paused for owner clarification", slog.Int("questions", len(questions)), slog.Bool("deterministic", detNeeded && !llmNeeded))
	return true, nil
}

// deterministicClarifyNeeded is the Go-side clarify floor
// (forge_order_loop_spec §A-1): independent of the LLM router's verdict, an
// empty / placeholder / pure-test / too-short intent is forced into
// clarification rather than allowed through to escalate. It is skipped once
// the owner has already clarified a round or brought a machine-readable
// attachment (they have supplied real substance to transform).
func deterministicClarifyNeeded(r *run) (bool, []string) {
	if r.clarifyRounds > 0 || r.suppliedOre {
		return false, nil
	}
	if thinIntent(r.intentBrief) {
		return true, []string{
			"请补充这个技能的核心目标：它要解决的具体问题是什么？",
			"预期的输入与产出分别是什么，会用在什么场景？",
		}
	}
	return false, nil
}

// deterministicMinMeaningfulRunes is the floor below which an intent brief
// is treated as too short to forge faithfully (letters/digits only, so
// punctuation/whitespace padding does not inflate it). Tuned so a couple of
// real words (CJK or ASCII) clear it while bare fragments do not.
const deterministicMinMeaningfulRunes = 6

// placeholderIntents are normalized briefs that carry no real intent --
// pure-test strings and greetings that must always clarify.
var placeholderIntents = map[string]bool{
	"test": true, "tests": true, "testing": true, "demo": true, "sample": true,
	"hello": true, "hi": true, "abc": true, "asdf": true, "qwerty": true,
	"foo": true, "bar": true, "baz": true, "x": true, "xx": true, "xxx": true,
	"测试": true, "测试一下": true, "试试": true, "试一下": true, "试验": true,
	"你好": true, "随便": true, "啊": true, "哈哈": true, "无": true,
}

// thinIntent reports whether a brief is empty, a known placeholder, or too
// short to forge faithfully.
func thinIntent(brief string) bool {
	t := strings.TrimSpace(brief)
	if t == "" {
		return true
	}
	var norm strings.Builder
	meaningful := 0
	for _, ch := range t {
		if unicode.IsLetter(ch) || unicode.IsDigit(ch) {
			meaningful++
			norm.WriteRune(unicode.ToLower(ch))
		}
	}
	if placeholderIntents[norm.String()] {
		return true
	}
	return meaningful < deterministicMinMeaningfulRunes
}

// clarifyPrompt is the intent-clarify router (judge-only): it requests
// clarification only when the intent is too under-specified to forge
// faithfully even after the manual's default declarations -- ordinary
// ambiguity is handled by declared defaults, not by interrupting the user.
func (p *Pipeline) clarifyPrompt(r *run, windOut, materialsCtx string) []ChatMessage {
	return []ChatMessage{
		{Role: "system", Content: p.systemFor(
			"You are the intent-clarification router: judge only, never produce. The forge is a transformation and the operation manual already declares sensible defaults for ordinary ambiguity (Ω6 pick-and-declare, Ω8 omission-with-rationale). " +
				"Request clarification ONLY when the intent is so under-specified, contradictory, or missing its core goal that no faithful forge is possible without guessing what the user actually wants -- NEVER for ordinary unknowns you could declare a default for, and NEVER to gold-plate a clear request. " +
				"If the owner already answered earlier clarifications (shown in the intent), do not repeat or pile on -- proceed unless a genuine blocker remains. " +
				"When clarification is needed, ask 1-3 sharp, specific, answerable questions targeting exactly the blocking gaps. " +
				"Reply JSON {\"clarify_verdict\":{\"need_clarification\":bool,\"questions\":[string],\"reason\":string}}. phase=clarify")},
		{Role: "user", Content: "intent:\n" + p.userIntake(r, r.intentBrief) + "\n\ndraft spec:\n" + windOut + "\n\npreliminary materials:\n" + materialsCtx},
	}
}
