package forgeworker

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"
)

// captureLLM records every user-message content so tests can assert what
// context the pipeline injected into the prompts.
type captureLLM struct {
	inner DeepSeekClient
	mu    sync.Mutex
	users []string
}

func (c *captureLLM) ChatCompletion(ctx context.Context, req ChatRequest) (ChatResponse, error) {
	c.mu.Lock()
	for _, m := range req.Messages {
		if m.Role == "user" {
			c.users = append(c.users, m.Content)
		}
	}
	c.mu.Unlock()
	return c.inner.ChatCompletion(ctx, req)
}

func (c *captureLLM) joined() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return strings.Join(c.users, "\n----\n")
}

// TestPipelineAttachmentsInjectedAndProvenance pins forge-0008 §A: text
// attachments inline their extracted body into the prompts, binary
// attachments are noted not-machine-read, and BOTH appear in the nail
// manifest's user_attachments provenance.
func TestPipelineAttachmentsInjectedAndProvenance(t *testing.T) {
	control := newFakeControl("paid")
	control.attachments = []Attachment{
		{ID: "att-1", Filename: "spec.md", ContentType: "text/markdown", Kind: "text",
			SizeBytes: 32, ExtractedText: "USER-ORE-XYZ payload"},
		{ID: "att-2", Filename: "diagram.png", ContentType: "image/png", Kind: "binary", SizeBytes: 999},
	}
	cap := &captureLLM{inner: &MockDeepSeek{}}
	pipe, store := newTestPipeline(control, cap)

	if err := pipe.Run(context.Background(), testJob()); err != nil {
		t.Fatalf("Run: %v", err)
	}

	prompts := cap.joined()
	if !strings.Contains(prompts, "USER-ORE-XYZ payload") {
		t.Fatalf("text attachment body not injected into prompts")
	}
	if !strings.Contains(prompts, "spec.md") {
		t.Fatalf("text attachment filename not surfaced in prompts")
	}
	if !strings.Contains(prompts, "diagram.png") || !strings.Contains(prompts, "binary") {
		t.Fatalf("binary attachment not surfaced as not-machine-read")
	}

	// Manifest provenance carries both attachments.
	mj, ok := store.Get("skills/forge-1/manifest.json")
	if !ok {
		t.Fatalf("manifest object missing")
	}
	var manifest map[string]any
	if err := json.Unmarshal(mj, &manifest); err != nil {
		t.Fatalf("manifest unmarshal: %v", err)
	}
	prov, ok := manifest["user_attachments"].([]any)
	if !ok || len(prov) != 2 {
		t.Fatalf("manifest user_attachments wrong: %v", manifest["user_attachments"])
	}
	var sawText, sawBinary bool
	for _, e := range prov {
		m := e.(map[string]any)
		if m["filename"] == "spec.md" && m["machine_read"] == true {
			sawText = true
		}
		if m["filename"] == "diagram.png" && m["machine_read"] == false {
			sawBinary = true
		}
	}
	if !sawText || !sawBinary {
		t.Fatalf("provenance flags wrong: %v", prov)
	}
}

// TestPipelineClarifyPauses pins forge-0008 §B: when the router requests
// clarification, the forge pauses (RaiseClarify called) before any billing
// commit and never engraves.
func TestPipelineClarifyPauses(t *testing.T) {
	control := newFakeControl("paid")
	pipe, _ := newTestPipeline(control, &MockDeepSeek{ClarifyNeedFirst: 1})
	pipe.Cfg.ClarifyEnabled = true
	pipe.Cfg.ClarifyMaxRounds = 1

	if err := pipe.Run(context.Background(), testJob()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(control.raised) != 1 || len(control.raised[0]) == 0 {
		t.Fatalf("expected one clarify raise with questions, got %v", control.raised)
	}
	if len(control.bills) != 0 {
		t.Fatalf("clarify pause must not bill (no commit/release): %v", control.bills)
	}
	trace := strings.Join(control.nodes(), ",")
	if strings.Contains(trace, "engrave/ok") {
		t.Fatalf("paused forge must not engrave: %s", trace)
	}
	if !strings.Contains(trace, "clarify/ok") {
		t.Fatalf("clarify node not reported: %s", trace)
	}
}

// TestPipelineDeterministicClarifyFloor pins forge_order_loop_spec §A-1:
// a thin/pure-test intent forces clarification even when the LLM router
// judges no clarification needed (mock ClarifyNeedFirst=0 -> no-clarify).
func TestPipelineDeterministicClarifyFloor(t *testing.T) {
	control := newFakeControl("paid")
	pipe, _ := newTestPipeline(control, &MockDeepSeek{}) // router says no-clarify
	pipe.Cfg.ClarifyEnabled = true
	pipe.Cfg.ClarifyMaxRounds = 1

	job := testJob()
	job.IntentBrief = "test"
	if err := pipe.Run(context.Background(), job); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(control.raised) != 1 || len(control.raised[0]) == 0 {
		t.Fatalf("deterministic floor should raise clarify, got %v", control.raised)
	}
	if len(control.bills) != 0 {
		t.Fatalf("deterministic clarify pause must not bill: %v", control.bills)
	}
	trace := strings.Join(control.nodes(), ",")
	if strings.Contains(trace, "engrave/ok") {
		t.Fatalf("paused forge must not engrave: %s", trace)
	}
}

// TestPipelineClarifyDisabledBypass: with clarify disabled the router is
// never consulted and a (would-be ambiguous) intent forges one-shot.
func TestPipelineClarifyDisabledBypass(t *testing.T) {
	control := newFakeControl("paid")
	pipe, _ := newTestPipeline(control, &MockDeepSeek{ClarifyNeedFirst: 1})
	// ClarifyEnabled defaults to false in newTestPipeline.

	if err := pipe.Run(context.Background(), testJob()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(control.raised) != 0 {
		t.Fatalf("clarify disabled must not raise: %v", control.raised)
	}
	if got := control.bills; len(got) != 1 || got[0] != "commit" {
		t.Fatalf("billing actions = %v, want [commit]", got)
	}
}

// TestPipelineClarifyAnswerFoldedIn pins that an already-answered clarify
// turn folds the owner's answer into the forge context and, having spent
// the round budget, proceeds to forge without re-asking.
func TestPipelineClarifyAnswerFoldedIn(t *testing.T) {
	control := newFakeControl("paid")
	control.clarifyTurns = []ClarifyTurn{
		{TurnSeq: 1, Questions: []string{"what format?"}, Answer: "ANSWER-USE-JSON", Status: "answered"},
	}
	cap := &captureLLM{inner: &MockDeepSeek{ClarifyNeedFirst: 1}}
	pipe, _ := newTestPipeline(control, cap)
	pipe.Cfg.ClarifyEnabled = true
	pipe.Cfg.ClarifyMaxRounds = 1

	if err := pipe.Run(context.Background(), testJob()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	// Round budget already spent -> no new clarify raised.
	if len(control.raised) != 0 {
		t.Fatalf("must not re-clarify after the round budget is spent: %v", control.raised)
	}
	if got := control.bills; len(got) != 1 || got[0] != "commit" {
		t.Fatalf("billing actions = %v, want [commit]", got)
	}
	if !strings.Contains(cap.joined(), "ANSWER-USE-JSON") {
		t.Fatalf("owner clarify answer not folded into the forge context")
	}
}
