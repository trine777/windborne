package forgeworker

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func okBody(content string) []byte {
	body, _ := json.Marshal(map[string]any{
		"model": "deepseek-chat",
		"choices": []map[string]any{
			{"message": map[string]any{"content": content}},
		},
		"usage": map[string]any{"prompt_tokens": 10, "completion_tokens": 5},
	})
	return body
}

func TestMockDeepSeekDeterministic(t *testing.T) {
	mock := &MockDeepSeek{}
	req := ChatRequest{Messages: []ChatMessage{{Role: "user", Content: "hello"}}}
	a, err := mock.ChatCompletion(context.Background(), req)
	if err != nil {
		t.Fatalf("mock: %v", err)
	}
	b, _ := mock.ChatCompletion(context.Background(), req)
	if a.Content != b.Content || a.Usage != b.Usage {
		t.Fatalf("mock output not deterministic: %+v vs %+v", a, b)
	}
	if a.Usage.Total() == 0 {
		t.Fatalf("mock must report usage")
	}
}

// TestContainsPhaseIgnoresTier0DomainWords pins the mock routing fix: bare
// domain words inside the resident Tier0 prefix must not be mistaken for a
// domain target; only the explicit phase=<node> marker counts.
func TestContainsPhaseIgnoresTier0DomainWords(t *testing.T) {
	polluted := ChatRequest{Messages: []ChatMessage{
		{Role: "system", Content: "theory text mentioning wind fire earth water everywhere. You are the wind domain. phase=wind"},
		{Role: "user", Content: "earth fire"},
	}}
	if ContainsPhase(polluted, "earth") || ContainsPhase(polluted, "fire") || ContainsPhase(polluted, "water") {
		t.Fatalf("bare domain words in system/user must not match")
	}
	if !ContainsPhase(polluted, "wind") {
		t.Fatalf("phase=wind marker must match")
	}

	// Mock earth detection follows the marker, not the words.
	mock := &MockDeepSeek{}
	resp, err := mock.ChatCompletion(context.Background(), polluted)
	if err != nil {
		t.Fatalf("mock: %v", err)
	}
	if !strings.HasPrefix(resp.Content, "mock-output") {
		t.Fatalf("polluted wind call must not get an audit verdict: %q", resp.Content)
	}
	earthReq := ChatRequest{Messages: []ChatMessage{
		{Role: "system", Content: "theory text with wind water words. Audit it. phase=earth"},
		{Role: "user", Content: "artifact"},
	}}
	resp, err = mock.ChatCompletion(context.Background(), earthReq)
	if err != nil {
		t.Fatalf("mock: %v", err)
	}
	if !strings.Contains(resp.Content, "audit_verdict") {
		t.Fatalf("earth call must return an audit verdict: %q", resp.Content)
	}
}

func TestHTTPDeepSeekRotatesKeyOn429(t *testing.T) {
	var mu sync.Mutex
	var keysSeen []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("Authorization")
		mu.Lock()
		keysSeen = append(keysSeen, key)
		mu.Unlock()
		if key == "Bearer key-1" {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(okBody("rotated"))
	}))
	defer server.Close()

	client := &HTTPDeepSeek{
		BaseURL: server.URL,
		Keys:    []string{"key-1", "key-2"},
		Model:   "deepseek-chat",
		Sleep:   func(context.Context, time.Duration) {},
	}
	resp, err := client.ChatCompletion(context.Background(), ChatRequest{
		Messages: []ChatMessage{{Role: "user", Content: "hi"}},
	})
	if err != nil {
		t.Fatalf("ChatCompletion: %v", err)
	}
	if resp.Content != "rotated" || resp.Usage.PromptTokens != 10 {
		t.Fatalf("resp = %+v", resp)
	}
	if len(keysSeen) != 2 || keysSeen[1] != "Bearer key-2" {
		t.Fatalf("keys = %v, want 429 -> key rotation", keysSeen)
	}
}

func TestHTTPDeepSeekRejectsEmptySuccessfulResponse(t *testing.T) {
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts++
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"model":"deepseek-v4-pro","choices":[]}`))
	}))
	defer server.Close()

	client := &HTTPDeepSeek{
		BaseURL: server.URL,
		Keys:    []string{"key"},
		Model:   "deepseek-v4-pro",
		Sleep:   func(context.Context, time.Duration) {},
	}
	_, err := client.ChatCompletion(context.Background(), ChatRequest{
		Messages: []ChatMessage{{Role: "user", Content: "hi"}},
	})
	if err == nil || !errors.Is(err, errMalformedResponse) {
		t.Fatalf("err=%v, want malformed response", err)
	}
	if attempts != maxServerRetries+1 {
		t.Fatalf("attempts=%d, want %d", attempts, maxServerRetries+1)
	}
}

func TestHTTPDeepSeekRetries5xxWithBackoff(t *testing.T) {
	var mu sync.Mutex
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		attempts++
		n := attempts
		mu.Unlock()
		if n <= 2 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(okBody("recovered"))
	}))
	defer server.Close()

	var slept []time.Duration
	client := &HTTPDeepSeek{
		BaseURL: server.URL,
		Keys:    []string{"key-1"},
		Model:   "deepseek-chat",
		Sleep:   func(_ context.Context, d time.Duration) { slept = append(slept, d) },
	}
	resp, err := client.ChatCompletion(context.Background(), ChatRequest{
		Messages: []ChatMessage{{Role: "user", Content: "hi"}},
	})
	if err != nil {
		t.Fatalf("ChatCompletion: %v", err)
	}
	if resp.Content != "recovered" {
		t.Fatalf("content = %s", resp.Content)
	}
	if len(slept) != 2 || slept[0] != time.Second || slept[1] != 2*time.Second {
		t.Fatalf("backoff = %v, want [1s 2s]", slept)
	}
}

func TestHTTPDeepSeekGivesUpAfterMax5xx(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := &HTTPDeepSeek{
		BaseURL: server.URL,
		Keys:    []string{"key-1"},
		Sleep:   func(context.Context, time.Duration) {},
	}
	if _, err := client.ChatCompletion(context.Background(), ChatRequest{}); err == nil {
		t.Fatalf("persistent 5xx must fail")
	}
}

func TestHTTPDeepSeekRetriesTruncated2xxJSON(t *testing.T) {
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts++
		w.Header().Set("Content-Type", "application/json")
		if attempts == 1 {
			_, _ = w.Write([]byte(`{"model":"deepseek-v4-pro","choices":[`))
			return
		}
		_, _ = w.Write(okBody("recovered after truncated json"))
	}))
	defer server.Close()

	var slept []time.Duration
	client := &HTTPDeepSeek{
		BaseURL: server.URL,
		Keys:    []string{"key-1"},
		Sleep:   func(_ context.Context, d time.Duration) { slept = append(slept, d) },
	}
	resp, err := client.ChatCompletion(context.Background(), ChatRequest{})
	if err != nil {
		t.Fatalf("ChatCompletion: %v", err)
	}
	if resp.Content != "recovered after truncated json" || attempts != 2 {
		t.Fatalf("resp=%+v attempts=%d, want recovered/2", resp, attempts)
	}
	if len(slept) != 1 || slept[0] != time.Second {
		t.Fatalf("backoff=%v, want [1s]", slept)
	}
}

func TestHTTPDeepSeekGivesUpAfterPersistentMalformed2xx(t *testing.T) {
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts++
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"choices":[`))
	}))
	defer server.Close()

	client := &HTTPDeepSeek{
		BaseURL: server.URL,
		Keys:    []string{"key-1"},
		Sleep:   func(context.Context, time.Duration) {},
	}
	_, err := client.ChatCompletion(context.Background(), ChatRequest{})
	if err == nil || !errors.Is(err, errMalformedResponse) || !strings.Contains(err.Error(), "after 3 retries") {
		t.Fatalf("err=%v, want malformed response after bounded retries", err)
	}
	if attempts != maxServerRetries+1 {
		t.Fatalf("attempts=%d, want %d", attempts, maxServerRetries+1)
	}
}

// TestHTTPDeepSeekRemovesKeyOn401 pins the §3.5 row: a bad key is pulled
// from rotation (cooldown removal) and later requests never touch it.
func TestHTTPDeepSeekRemovesKeyOn401(t *testing.T) {
	var mu sync.Mutex
	var keysSeen []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("Authorization")
		mu.Lock()
		keysSeen = append(keysSeen, key)
		mu.Unlock()
		if key == "Bearer bad-key" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(okBody("ok"))
	}))
	defer server.Close()

	client := &HTTPDeepSeek{
		BaseURL: server.URL,
		Keys:    []string{"bad-key", "good-key"},
		Sleep:   func(context.Context, time.Duration) {},
	}
	for i := 0; i < 3; i++ {
		resp, err := client.ChatCompletion(context.Background(), ChatRequest{
			Messages: []ChatMessage{{Role: "user", Content: "hi"}},
		})
		if err != nil {
			t.Fatalf("request %d: %v", i, err)
		}
		if resp.Content != "ok" {
			t.Fatalf("request %d content = %q", i, resp.Content)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	// First request hits bad-key once, removes it, succeeds on good-key;
	// the two follow-ups must go straight to good-key.
	if len(keysSeen) != 4 || keysSeen[0] != "Bearer bad-key" {
		t.Fatalf("keysSeen = %v, want one bad-key probe then good-key only", keysSeen)
	}
	for _, k := range keysSeen[1:] {
		if k != "Bearer good-key" {
			t.Fatalf("removed key must stay out of rotation: %v", keysSeen)
		}
	}
}

// TestHTTPDeepSeekAllKeysRemovedFails pins the 全池不可用 terminal: when
// 402 removes every key the request fails with ErrAllKeysUnavailable
// (escalate llm_unavailable) instead of hanging.
func TestHTTPDeepSeekAllKeysRemovedFails(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusPaymentRequired)
	}))
	defer server.Close()

	client := &HTTPDeepSeek{
		BaseURL: server.URL,
		Keys:    []string{"key-1", "key-2"},
		Sleep:   func(context.Context, time.Duration) {},
	}
	_, err := client.ChatCompletion(context.Background(), ChatRequest{})
	if !errors.Is(err, ErrAllKeysUnavailable) {
		t.Fatalf("err = %v, want ErrAllKeysUnavailable", err)
	}
}

// TestHTTPDeepSeekRetriesNetworkErrors pins the §3.5 transient row for
// connection-level failures: retried with backoff, then surfaced.
func TestHTTPDeepSeekRetriesNetworkErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	server.Close() // every dial now fails

	var slept []time.Duration
	client := &HTTPDeepSeek{
		BaseURL: server.URL,
		Keys:    []string{"key-1"},
		Sleep:   func(_ context.Context, d time.Duration) { slept = append(slept, d) },
	}
	_, err := client.ChatCompletion(context.Background(), ChatRequest{})
	if err == nil || !strings.Contains(err.Error(), "after 3 retries") {
		t.Fatalf("err = %v, want transport failure after 3 retries", err)
	}
	want := []time.Duration{time.Second, 2 * time.Second, 4 * time.Second}
	if len(slept) != len(want) || slept[0] != want[0] || slept[1] != want[1] || slept[2] != want[2] {
		t.Fatalf("backoff = %v, want %v", slept, want)
	}
}

// TestHTTPDeepSeek400NoRetry pins the engineering-bug row: 400 surfaces
// immediately with the upstream body snippet and no retry.
func TestHTTPDeepSeek400NoRetry(t *testing.T) {
	var mu sync.Mutex
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		attempts++
		mu.Unlock()
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":{"message":"invalid format"}}`))
	}))
	defer server.Close()

	client := &HTTPDeepSeek{
		BaseURL: server.URL,
		Keys:    []string{"key-1", "key-2"},
		Sleep:   func(context.Context, time.Duration) {},
	}
	_, err := client.ChatCompletion(context.Background(), ChatRequest{})
	if err == nil || !strings.Contains(err.Error(), "400") || !strings.Contains(err.Error(), "invalid format") {
		t.Fatalf("err = %v, want non-retried 400 with body snippet", err)
	}
	if attempts != 1 {
		t.Fatalf("attempts = %d, want exactly 1 (no retry, no key switch)", attempts)
	}
}

// TestHTTPDeepSeekFullPool429Backoff pins the 全池都 429 queueing rule: a
// full cycle through the pool sleeps before the next round, and recovery
// mid-cycle succeeds.
func TestHTTPDeepSeekFullPool429Backoff(t *testing.T) {
	var mu sync.Mutex
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		attempts++
		n := attempts
		mu.Unlock()
		if n <= 2 { // both keys 429 once
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(okBody("recovered"))
	}))
	defer server.Close()

	var slept []time.Duration
	client := &HTTPDeepSeek{
		BaseURL: server.URL,
		Keys:    []string{"key-1", "key-2"},
		Sleep:   func(_ context.Context, d time.Duration) { slept = append(slept, d) },
	}
	resp, err := client.ChatCompletion(context.Background(), ChatRequest{})
	if err != nil {
		t.Fatalf("ChatCompletion: %v", err)
	}
	if resp.Content != "recovered" {
		t.Fatalf("content = %q", resp.Content)
	}
	if len(slept) != 1 || slept[0] != time.Second {
		t.Fatalf("slept = %v, want one full-cycle backoff of 1s", slept)
	}
}

// R4 L1 gate accounting: cache-hit prompt tokens (the resident Tier0
// prefix on every call after the first) count at the price ratio, not
// full weight -- otherwise the budget degenerates into a call counter.
func TestUsageBillableDiscountsCacheHits(t *testing.T) {
	u := Usage{PromptTokens: 56000, CompletionTokens: 3000,
		PromptCacheHitTokens: 54000, PromptCacheMissTokens: 2000}
	want := 2000 + 54000/10 + 3000 // miss + hit/10 + completion
	if got := u.Billable(); got != want {
		t.Fatalf("Billable = %d, want %d", got, want)
	}
	if got := u.Total(); got != 59000 {
		t.Fatalf("Total = %d, want 59000", got)
	}
	// no cache fields (mock / legacy shape): Billable == Total
	plain := Usage{PromptTokens: 100, CompletionTokens: 10}
	if plain.Billable() != plain.Total() {
		t.Fatalf("plain Billable = %d, want %d", plain.Billable(), plain.Total())
	}
}

func TestHTTPDeepSeekRejectsContextWindowBeforeNetwork(t *testing.T) {
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts++
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := &HTTPDeepSeek{
		BaseURL:           server.URL,
		Keys:              []string{"key"},
		ContextTokenLimit: 40,
	}
	_, err := client.ChatCompletion(context.Background(), ChatRequest{
		Messages:  []ChatMessage{{Role: "user", Content: strings.Repeat("中", 20)}},
		MaxTokens: 16,
	})
	if !errors.Is(err, ErrContextWindowExceeded) {
		t.Fatalf("err = %v, want ErrContextWindowExceeded", err)
	}
	if attempts != 0 {
		t.Fatalf("network attempts = %d, want 0", attempts)
	}
}

func TestCostUSDUsesCacheHitPrice(t *testing.T) {
	u := Usage{PromptTokens: 1_000_000, CompletionTokens: 0, PromptCacheHitTokens: 1_000_000}
	if got := costUSD("deepseek-v4-flash", u); got != 0.0028 {
		t.Fatalf("flash all-hit cost = %v, want 0.0028", got)
	}
	miss := Usage{PromptTokens: 1_000_000}
	if got := costUSD("deepseek-v4-flash", miss); got != 0.14 {
		t.Fatalf("flash all-miss cost = %v, want 0.14", got)
	}
	out := Usage{CompletionTokens: 1_000_000}
	if got := costUSD("deepseek-v4-pro", out); got != 0.87 {
		t.Fatalf("pro output cost = %v, want 0.87", got)
	}
	if got := costUSD("unknown-model", miss); got != 0.435 {
		t.Fatalf("unknown-model fallback cost = %v, want conservative 0.435", got)
	}
}
