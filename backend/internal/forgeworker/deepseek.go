// Package forgeworker is the v0.2 Go forge worker: a forge.jobs pull
// consumer driving the five-domain pipeline (wind -> fire <-> earth ->
// engrave -> water) against a DeepSeek adapter, with all billing routed
// through the nailforge control plane (SCOPE §3.7, FORGE_DOMAIN_RESOLUTION
// R2). It keeps no database of its own: redelivery recovery rebuilds from
// the control plane billing/phase state.
package forgeworker

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatRequest struct {
	Model     string        `json:"model"`
	Messages  []ChatMessage `json:"messages"`
	MaxTokens int           `json:"max_tokens,omitempty"`
}

// Usage mirrors the DeepSeek usage block consumed by phase callbacks
// (payment_integration_spec §3.3 token shape).
type Usage struct {
	PromptTokens          int `json:"prompt_tokens"`
	CompletionTokens      int `json:"completion_tokens"`
	PromptCacheHitTokens  int `json:"prompt_cache_hit_tokens"`
	PromptCacheMissTokens int `json:"prompt_cache_miss_tokens"`
}

func (u Usage) Total() int { return u.PromptTokens + u.CompletionTokens }

// cacheHitDiscount mirrors the DeepSeek price card: cache-hit input is
// ~1/10 of the cache-miss input price.
const cacheHitDiscount = 10

// Billable weighs usage for the R4 L1 cumulative budget ("真实成本保护").
// The resident Tier0 prefix (~54k tokens) is a prompt-cache hit on every
// call after the first; counting hits at full weight turns the token
// FORGE_TOKEN_BUDGET into a ~7-call counter (observed busting a single
// 2-reforge real forge on 2026-06-12), so cache hits count at the price
// ratio instead.
func (u Usage) Billable() int {
	hit := u.PromptCacheHitTokens
	if hit > u.PromptTokens {
		hit = u.PromptTokens
	}
	return (u.PromptTokens - hit) + hit/cacheHitDiscount + u.CompletionTokens
}

type ChatResponse struct {
	Content string
	Model   string
	Usage   Usage
}

// DeepSeekClient is the LLM port: one chat completion with usage.
type DeepSeekClient interface {
	ChatCompletion(ctx context.Context, req ChatRequest) (ChatResponse, error)
}

// ---- mock adapter (deterministic output + injectable failure) ----

// MockDeepSeek returns deterministic content derived from the request so
// pipeline runs (and artifact refs) are reproducible. FailIf injects
// failures; AuditFailFirst makes the first N earth audits report failure
// to exercise the fire<->earth reforge loop; PlanRejectFirst makes the
// first N confirm verdicts reject to exercise the plan_rejected path;
// InsufficientFirst makes the first N confirm verdicts judge the yard ore
// insufficient to exercise the insufficient_materials re-ore path.
type MockDeepSeek struct {
	Model  string
	FailIf func(req ChatRequest) error

	AuditFailFirst    int
	auditCalls        atomic.Int64
	PlanRejectFirst   int
	InsufficientFirst int
	confirmCalls      atomic.Int64
	// ReportGaps makes every approved confirm verdict carry one
	// material_gaps entry (forge_order_loop_spec §10.2 wiring tests).
	ReportGaps bool
	// PackageBreakFirst makes the first N fire outputs miss the mandatory
	// AGENTS.md file to exercise the package-structure reforge path
	// (forge_order_loop_spec §11.4).
	PackageBreakFirst int
	fireCalls         atomic.Int64
	// ClarifyNeedFirst makes the first N clarify-router verdicts request
	// clarification (forge-0008 §B); 0 (default) always proceeds, keeping
	// the one-shot path for tests that do not exercise clarify.
	ClarifyNeedFirst int
	clarifyCalls     atomic.Int64
	// DecomposePackages is how many independent SKILL packages the
	// decompose router proposes (forge_order_loop_spec §13.4); 0 (default)
	// proposes a single package (tier 1, no selection gate).
	DecomposePackages int
}

func (m *MockDeepSeek) ChatCompletion(_ context.Context, req ChatRequest) (ChatResponse, error) {
	if m.FailIf != nil {
		if err := m.FailIf(req); err != nil {
			return ChatResponse{}, err
		}
	}
	var prompt bytes.Buffer
	for _, msg := range req.Messages {
		prompt.WriteString(msg.Role)
		prompt.WriteString(":")
		prompt.WriteString(msg.Content)
		prompt.WriteString("\n")
	}
	sum := sha256.Sum256(prompt.Bytes())
	digest := hex.EncodeToString(sum[:8])

	content := fmt.Sprintf("mock-output %s", digest)
	if ContainsPhase(req, "fire") {
		// Deterministic nail package (forge_order_loop_spec §11): SKILL.md
		// task contract + AGENTS.md operations context, sentinel-delimited.
		skill := "---\nname: mock-nail\ndescription: Deterministic mock skill used for forge verification.\n---\n# Mock Nail " + digest + "\n\n## Intent & Scope\nmock intent distilled from the brief.\n\n" +
			"## Symbol & Term Legend\n(no theory symbols used)\n\n## Inputs & Outputs\nmock io.\n\n" +
			"## Execution Steps\n1. mock step [生 · 無→生 · L·s·m].\n\n## Acceptance Criteria\n- mock criterion.\n\n" +
			"## Failure Handling & Escalation\nmock handling.\n\n## Provenance\n[source: user intent]\n"
		agents := "# Agent Operations Context " + digest + "\n\n## Context Probe\nmock probe: check inputs exist.\n\n" +
			"## Situation Routing\n| situation | detection | action |\n|---|---|---|\n| first run | no prior output | run the steps |\n| re-run | output exists | verify then refresh |\n" +
			"| missing or malformed inputs | an input is absent or invalid | stop and report the input defect |\n| partially completed prior work | some expected outputs exist | validate and resume only missing work |\n| leftover failure state | a prior failure trace exists | diagnose before retrying |\n\n" +
			"## Acceptance Self-Check\nmock self-check.\n\n## Failure Handling & Escalation\nmock escalation rules.\n\n## State Convention\nrecord run trace in run_log.md.\n"
		if int(m.fireCalls.Add(1)) <= m.PackageBreakFirst {
			content = "=== FILE: SKILL.md ===\n" + skill + "=== END FILE ===\n"
		} else {
			content = "=== FILE: SKILL.md ===\n" + skill + "=== END FILE ===\n" +
				"=== FILE: AGENTS.md ===\n" + agents + "=== END FILE ===\n"
		}
	}
	if ContainsPhase(req, "water") {
		content = "=== FILE: README.md ===\n# Mock README " + digest + "\n\nmock human-layer doc.\n=== END FILE ===\n"
	}
	if ContainsPhase(req, "earth") {
		if int(m.auditCalls.Add(1)) <= m.AuditFailFirst {
			content = `{"audit_verdict":{"passed":false},"critique":"mock critique ` + digest + `"}`
		} else {
			content = `{"audit_verdict":{"passed":true}}`
		}
	}
	if ContainsPhase(req, "clarify") {
		// Content sentinel for the local e2e stack (forge-0008 §B): an intent
		// carrying MOCK_NEEDS_CLARIFY asks for clarification exactly once --
		// suppressed as soon as the owner's answers are folded in (the intent
		// then carries the "Owner clarifications" block), so the answered
		// re-run proceeds to done. Order-independent, unlike the counter.
		sentinel := strings.Contains(prompt.String(), "MOCK_NEEDS_CLARIFY") &&
			!strings.Contains(prompt.String(), "Owner clarifications")
		if sentinel || int(m.clarifyCalls.Add(1)) <= m.ClarifyNeedFirst {
			content = `{"clarify_verdict":{"need_clarification":true,"questions":["mock clarify question ` + digest + `"],"reason":"mock ambiguous intent"}}`
		} else {
			content = `{"clarify_verdict":{"need_clarification":false,"questions":[]}}`
		}
	}
	if ContainsPhase(req, "decompose") {
		n := m.DecomposePackages
		if n < 1 {
			n = 1
		}
		var b strings.Builder
		b.WriteString(`{"decomposition":{"packages":[`)
		for i := 0; i < n; i++ {
			if i > 0 {
				b.WriteString(",")
			}
			fmt.Fprintf(&b, `{"title":"mock package %d %s","responsibilities":["mock responsibility"]}`, i+1, digest)
		}
		b.WriteString(`]}}`)
		content = b.String()
	}
	if ContainsPhase(req, "distill") {
		content = `{"title":"mock distilled quality source","description":"mock distilled judgment rules ` + digest + `",` +
			`"content":"Rule 1: mock judgment rule distilled from the supplied ore. [source: material mock]",` +
			`"tags":["mock"]}`
	}
	if ContainsPhase(req, "confirm") {
		switch calls := int(m.confirmCalls.Add(1)); {
		case calls <= m.InsufficientFirst:
			content = `{"plan_verdict":{"confirmed":true,"materials_sufficient":false,"missing_materials":["mock missing ore: domain caliber rules"]}}`
		case calls <= m.InsufficientFirst+m.PlanRejectFirst:
			content = `{"plan_verdict":{"confirmed":false,"materials_sufficient":true}}`
		default:
			content = `{"plan_verdict":{"confirmed":true,"materials_sufficient":true,"missing_materials":[]}}`
			if m.ReportGaps {
				content = `{"plan_verdict":{"confirmed":true,"materials_sufficient":true,"missing_materials":[],` +
					`"material_gaps":[{"domain":"mockdomain","gap":"mock positive voice paradigms","detail":"mock detail"}]}}`
			}
		}
	}
	model := m.Model
	if model == "" {
		model = "deepseek-mock"
	}
	promptTokens := prompt.Len() / 4
	if promptTokens < 8 {
		promptTokens = 8
	}
	return ChatResponse{
		Content: content,
		Model:   model,
		Usage: Usage{
			PromptTokens:          promptTokens,
			CompletionTokens:      64,
			PromptCacheMissTokens: promptTokens,
		},
	}, nil
}

// ContainsPhase reports whether the request targets the given domain node.
// It matches the explicit "phase=<node>" marker that every domain action
// instruction carries AFTER the Tier0 block -- never a bare domain word:
// the resident Tier0 theory text mentions words like "wind", so substring
// sniffing on the whole system prompt would misroute once Tier0 is injected.
// (Verified: "phase=" occurs zero times inside the Tier0 source files.)
func ContainsPhase(req ChatRequest, phase string) bool {
	marker := []byte("phase=" + phase)
	for _, msg := range req.Messages {
		if msg.Role == "system" && bytes.Contains([]byte(msg.Content), marker) {
			return true
		}
	}
	return false
}

// ---- real HTTP adapter ----

// HTTPDeepSeek calls the DeepSeek chat completions API through the §3.4
// key-pool relay (keypool.go): per-key inflight semaphore + least-loaded
// scheduling, and the §3.5 error matrix -- 429 switches key (full pool
// rate-limited queues with backoff), 5xx/network transients retry the same
// key with 1s/2s/4s backoff capped at 30s for at most 3 retries, 401/402
// remove the key with cooldown recovery, 400/422 surface without retry.
type HTTPDeepSeek struct {
	BaseURL    string
	Keys       []string
	Model      string
	HTTPClient *http.Client
	// ContextTokenLimit is the local input + requested-output safety window.
	// Zero disables the preflight for isolated unit clients.
	ContextTokenLimit int
	// MaxInflightPerKey is RELAY_MAX_INFLIGHT_PER_KEY (<=0 -> 4).
	MaxInflightPerKey int
	// Metrics is optional (nil-safe): relay_* per-key series.
	Metrics *Metrics
	// Sleep is the backoff hook (tests override).
	Sleep func(ctx context.Context, d time.Duration)

	initOnce sync.Once
	pool     *keyPool
}

const (
	maxKeyRotations    = 8
	maxServerRetries   = 3
	maxErrBodyBytes    = 512
	serverBackoffStart = time.Second
	serverBackoffCap   = 30 * time.Second
)

var (
	ErrNoAPIKeys             = errors.New("no deepseek api keys configured")
	ErrContextWindowExceeded = errors.New("deepseek: context safety window exceeded")
	// errTransport marks connection-level failures (DNS, reset, timeout),
	// retried like 5xx per §3.5 "网络超时 = 上游瞬态".
	errTransport = errors.New("deepseek: transport error")
	// A truncated/invalid 2xx JSON body is an upstream delivery failure, not
	// a prompt 4xx. Retry it on the same key with the bounded transient policy.
	errMalformedResponse = errors.New("deepseek: malformed response")
)

type dsAPIResponse struct {
	Model   string `json:"model"`
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Usage Usage `json:"usage"`
}

func (c *HTTPDeepSeek) ChatCompletion(ctx context.Context, req ChatRequest) (ChatResponse, error) {
	if len(c.Keys) == 0 {
		return ChatResponse{}, ErrNoAPIKeys
	}
	if c.ContextTokenLimit > 0 {
		estimatedInput := estimatePromptTokens(req.Messages)
		if estimatedInput+req.MaxTokens > c.ContextTokenLimit {
			return ChatResponse{}, fmt.Errorf("%w: estimated_input=%d requested_output=%d limit=%d",
				ErrContextWindowExceeded, estimatedInput, req.MaxTokens, c.ContextTokenLimit)
		}
	}
	c.initOnce.Do(func() {
		c.pool = newKeyPool(c.Keys, c.MaxInflightPerKey, nil)
	})
	if req.Model == "" {
		req.Model = c.Model
	}
	body, err := json.Marshal(req)
	if err != nil {
		return ChatResponse{}, err
	}
	sleep := c.Sleep
	if sleep == nil {
		sleep = func(ctx context.Context, d time.Duration) {
			select {
			case <-ctx.Done():
			case <-time.After(d):
			}
		}
	}
	client := c.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Minute}
	}

	rotations := 0
	poolBackoff := serverBackoffStart // full-pool 429/unavailable cycles
	var exclude *poolKey
	for {
		if err := ctx.Err(); err != nil {
			return ChatResponse{}, err
		}
		waitStart := time.Now()
		key, err := c.pool.acquire(ctx, exclude)
		if err != nil {
			if !errors.Is(err, ErrAllKeysUnavailable) {
				return ChatResponse{}, err
			}
			// Whole pool removed by 401/402 cooldowns: wait out a backoff
			// slice in case a cooldown expires, bounded by maxKeyRotations.
			rotations++
			if rotations > maxKeyRotations {
				return ChatResponse{}, fmt.Errorf("%w: llm_unavailable", ErrAllKeysUnavailable)
			}
			sleep(ctx, poolBackoff)
			poolBackoff = bumpBackoff(poolBackoff)
			exclude = nil
			continue
		}
		c.Metrics.RelaySemWait(time.Since(waitStart).Seconds())
		c.Metrics.RelayInflight(key.idxLabel(), key.hash, 1)

		status, resp, derr := c.tryKey(ctx, client, key, body, sleep)
		c.pool.release(key)
		c.Metrics.RelayInflight(key.idxLabel(), key.hash, -1)

		switch {
		case derr == nil && status == http.StatusOK:
			c.Metrics.RelayRequest(key.idxLabel(), key.hash, "ok")
			return resp, nil
		case status == http.StatusTooManyRequests:
			// §3.5: account-level concurrency hit -> switch to another
			// (异源) key; a full cycle through the pool sleeps before retry.
			c.Metrics.RelayRequest(key.idxLabel(), key.hash, "429")
			c.Metrics.RelayKeySwitch()
			rotations++
			if rotations > maxKeyRotations {
				return ChatResponse{}, fmt.Errorf("deepseek: rate limited on all keys (llm_unavailable)")
			}
			if rotations%len(c.Keys) == 0 {
				sleep(ctx, poolBackoff)
				poolBackoff = bumpBackoff(poolBackoff)
			}
			exclude = key
		case status == http.StatusUnauthorized:
			// §3.5: bad key -- remove from rotation, try the rest.
			c.Metrics.RelayRequest(key.idxLabel(), key.hash, "401")
			c.pool.disable(key, status, keyCooldown401)
			exclude = nil
		case status == http.StatusPaymentRequired:
			// §3.5: account balance exhausted -- remove until cooldown
			// (recovers after top-up without a restart).
			c.Metrics.RelayRequest(key.idxLabel(), key.hash, "402")
			c.pool.disable(key, status, keyCooldown402)
			exclude = nil
		case derr != nil:
			c.Metrics.RelayRequest(key.idxLabel(), key.hash, errCode(status, derr))
			return ChatResponse{}, derr
		default:
			// 400/422/other 4xx: engineering-bug surface, no retry (§3.5).
			c.Metrics.RelayRequest(key.idxLabel(), key.hash, fmt.Sprintf("%d", status))
			return ChatResponse{}, fmt.Errorf("deepseek: unexpected status %d: %s", status, resp.Content)
		}
	}
}

// estimatePromptTokens is a network-free preflight estimate for mixed Chinese,
// English and code prompts. Non-ASCII runes count as one token; ASCII uses the
// common four-characters-per-token approximation. The provider remains the
// authority for actual usage returned after a successful call.
func estimatePromptTokens(messages []ChatMessage) int {
	total := 2
	for _, msg := range messages {
		ascii, nonASCII := 0, 0
		for _, r := range msg.Role + msg.Content {
			if r <= 0x7f {
				ascii++
			} else {
				nonASCII++
			}
		}
		total += 8 + (ascii+3)/4 + nonASCII
	}
	return total
}

// tryKey runs the same-key transient-retry loop (§3.5 row: 5xx / network
// timeout -> 1s/2s/4s backoff, cap 30s, at most 3 retries on the SAME key)
// while the key's semaphore slot stays held.
func (c *HTTPDeepSeek) tryKey(ctx context.Context, client *http.Client, key *poolKey, body []byte, sleep func(context.Context, time.Duration)) (int, ChatResponse, error) {
	retries := 0
	backoff := serverBackoffStart
	for {
		status, resp, err := c.doOnce(ctx, client, key.key, body)
		transient := status >= 500 || (err != nil && ctx.Err() == nil &&
			(errors.Is(err, errTransport) || errors.Is(err, errMalformedResponse)))
		if !transient {
			if err != nil && ctx.Err() != nil {
				return status, resp, ctx.Err()
			}
			return status, resp, err
		}
		c.Metrics.RelayRequest(key.idxLabel(), key.hash, errCode(status, err))
		retries++
		if retries > maxServerRetries {
			if err == nil {
				err = fmt.Errorf("deepseek: upstream %d after %d retries", status, maxServerRetries)
			} else {
				err = fmt.Errorf("deepseek: %w after %d retries", err, maxServerRetries)
			}
			return status, ChatResponse{}, err
		}
		sleep(ctx, backoff)
		backoff = bumpBackoff(backoff)
		if cerr := ctx.Err(); cerr != nil {
			return status, ChatResponse{}, cerr
		}
	}
}

// doOnce performs a single HTTP exchange. Non-200 statuses are returned
// with a bounded body snippet in resp.Content for error context (upstream
// error bodies carry no secrets). Transport failures wrap errTransport.
func (c *HTTPDeepSeek) doOnce(ctx context.Context, client *http.Client, key string, body []byte) (int, ChatResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return 0, ChatResponse{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+key)
	resp, err := client.Do(req)
	if err != nil {
		return 0, ChatResponse{}, fmt.Errorf("%w: %v", errTransport, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		snippet, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrBodyBytes))
		_, _ = io.Copy(io.Discard, resp.Body)
		return resp.StatusCode, ChatResponse{Content: string(bytes.TrimSpace(snippet))}, nil
	}
	var api dsAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&api); err != nil {
		return http.StatusOK, ChatResponse{}, fmt.Errorf("%w: decode response: %v", errMalformedResponse, err)
	}
	if len(api.Choices) == 0 || strings.TrimSpace(api.Choices[0].Message.Content) == "" {
		return http.StatusOK, ChatResponse{}, fmt.Errorf("%w: empty choices/content", errMalformedResponse)
	}
	out := ChatResponse{Model: api.Model, Usage: api.Usage, Content: api.Choices[0].Message.Content}
	return http.StatusOK, out, nil
}

func bumpBackoff(d time.Duration) time.Duration {
	d *= 2
	if d > serverBackoffCap {
		d = serverBackoffCap
	}
	return d
}

func errCode(status int, err error) string {
	if err != nil && errors.Is(err, errMalformedResponse) {
		return "malformed_response"
	}
	if err != nil && errors.Is(err, errTransport) {
		return "network"
	}
	if status > 0 {
		return fmt.Sprintf("%d", status)
	}
	return "error"
}
