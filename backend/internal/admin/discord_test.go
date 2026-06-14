package admin

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func sampleFeedback() Feedback {
	created := time.Date(2026, 6, 14, 6, 19, 0, 0, time.UTC)
	return Feedback{
		ID:        "fb-abc-123",
		AccountID: "acc-0123456789abcdef",
		Category:  "bug",
		Content:   "结算页点击支付后白屏，控制台报 500。",
		Contact:   "alice@example.com",
		Status:    "new",
		CreatedAt: created,
		UpdatedAt: created,
	}
}

// Unconfigured webhook is a dormant no-op: Notify returns nil and never
// reaches out over the network.
func TestDiscordNotifierSkipsWhenUnconfigured(t *testing.T) {
	n := NewDiscordNotifier("", "https://windborneos.com", nil)
	if err := n.Notify(context.Background(), sampleFeedback()); err != nil {
		t.Fatalf("unconfigured Notify should be a no-op, got %v", err)
	}
}

// A configured webhook receives a structured, masked, mention-safe
// payload within Discord's 2000-rune ceiling.
func TestDiscordNotifierSendsPayload(t *testing.T) {
	var (
		gotBody        []byte
		gotContentType string
		hits           int32
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		gotContentType = r.Header.Get("Content-Type")
		gotBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	n := NewDiscordNotifier(srv.URL, "https://windborneos.com/", nil)
	if err := n.Notify(context.Background(), sampleFeedback()); err != nil {
		t.Fatalf("Notify: %v", err)
	}
	if got := atomic.LoadInt32(&hits); got != 1 {
		t.Fatalf("expected exactly one webhook hit, got %d", got)
	}
	if gotContentType != "application/json" {
		t.Fatalf("content-type = %q", gotContentType)
	}

	var payload discordPayload
	if err := json.Unmarshal(gotBody, &payload); err != nil {
		t.Fatalf("decode payload: %v\nbody=%s", err, gotBody)
	}
	content := payload.Content
	for _, want := range []string{
		"新用户反馈 [bug]",
		"结算页点击支付后白屏",
		"反馈ID: fb-abc-123",
		"https://windborneos.com/ops",
		"2026-06-14T06:19:00Z",
	} {
		if !strings.Contains(content, want) {
			t.Errorf("content missing %q\nfull=%s", want, content)
		}
	}
	// Account id and contact must be masked, never echoed in full.
	if strings.Contains(content, "acc-0123456789abcdef") {
		t.Errorf("full account id leaked into discord content: %s", content)
	}
	if strings.Contains(content, "alice@example.com") {
		t.Errorf("full contact leaked into discord content: %s", content)
	}
	if !strings.Contains(content, "a***@example.com") {
		t.Errorf("expected masked contact a***@example.com, got: %s", content)
	}
	// Mentions must be neutralised so user content can't ping the server.
	parse, ok := payload.AllowedMentions["parse"]
	if !ok {
		t.Fatalf("allowed_mentions.parse missing: %v", payload.AllowedMentions)
	}
	if arr, _ := parse.([]any); len(arr) != 0 {
		t.Errorf("allowed_mentions.parse should be empty, got %v", parse)
	}
	if rc := len([]rune(content)); rc > discordMaxContent {
		t.Errorf("content exceeds discord ceiling: %d runes", rc)
	}
}

// Long content is clipped (with an ellipsis) so the framed message stays
// under Discord's limit.
func TestDiscordNotifierClipsLongContent(t *testing.T) {
	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	fb := sampleFeedback()
	fb.Content = strings.Repeat("漢", 5000)
	n := NewDiscordNotifier(srv.URL, "https://windborneos.com", nil)
	if err := n.Notify(context.Background(), fb); err != nil {
		t.Fatalf("Notify: %v", err)
	}
	var payload discordPayload
	if err := json.Unmarshal(gotBody, &payload); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if rc := len([]rune(payload.Content)); rc > discordMaxContent {
		t.Errorf("clipped content still too long: %d runes", rc)
	}
	if !strings.Contains(payload.Content, "…") {
		t.Errorf("expected ellipsis marker in clipped content")
	}
}

// A non-2xx response surfaces as an error (after a retry) so the caller
// can log it; the caller never propagates it to the submitter.
func TestDiscordNotifierReportsFailure(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	n := NewDiscordNotifier(srv.URL, "", nil)
	err := n.Notify(context.Background(), sampleFeedback())
	if err == nil {
		t.Fatalf("expected error on 500 response")
	}
	if got := atomic.LoadInt32(&hits); got != discordMaxAttempts {
		t.Fatalf("expected %d attempts (retry), got %d", discordMaxAttempts, got)
	}
}

// --- handler integration: the push must never affect the 201 result ---

type recordingNotifier struct {
	mu   sync.Mutex
	seen []Feedback
	err  error
	ch   chan Feedback
}

func (r *recordingNotifier) Notify(_ context.Context, fb Feedback) error {
	r.mu.Lock()
	r.seen = append(r.seen, fb)
	r.mu.Unlock()
	if r.ch != nil {
		r.ch <- fb
	}
	return r.err
}

func TestCreateFeedbackInvokesNotifier(t *testing.T) {
	h, _, handler := newTestHandler(t, nil)
	rec := &recordingNotifier{ch: make(chan Feedback, 1)}
	h.SetFeedbackNotifier(rec)

	id := submitFeedback(t, handler, "请加深色模式")

	select {
	case got := <-rec.ch:
		if got.ID != id {
			t.Fatalf("notifier saw id %q, want %q", got.ID, id)
		}
		if got.Content != "请加深色模式" {
			t.Fatalf("notifier saw content %q", got.Content)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("notifier was not invoked within timeout")
	}
}

func TestCreateFeedbackSucceedsWhenNotifierFails(t *testing.T) {
	h, store, handler := newTestHandler(t, nil)
	rec := &recordingNotifier{ch: make(chan Feedback, 1), err: context.DeadlineExceeded}
	h.SetFeedbackNotifier(rec)

	id := submitFeedback(t, handler, "支付失败")
	// Drain the async push so the failure path executes deterministically.
	select {
	case <-rec.ch:
	case <-time.After(2 * time.Second):
		t.Fatal("notifier not invoked")
	}

	// Feedback is durably persisted regardless of the push outcome.
	if _, err := store.Get(context.Background(), id); err != nil {
		t.Fatalf("feedback should persist despite notifier failure: %v", err)
	}
}
