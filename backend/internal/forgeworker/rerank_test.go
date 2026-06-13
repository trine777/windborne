package forgeworker

// Confirm-rerank tests (forge_order_loop_spec §9.6): the supervisor's
// selected_materials list narrows what fire/earth see; lenient fallback
// keeps the full retrieval set when the selection is absent or unmatched.

import (
	"context"
	"strings"
	"sync"
	"testing"
)

// confirmOverrideLLM answers phase=confirm with a fixed body and delegates
// every other phase to the mock.
type confirmOverrideLLM struct {
	inner   DeepSeekClient
	confirm string

	mu       sync.Mutex
	requests []ChatRequest
}

func (c *confirmOverrideLLM) ChatCompletion(ctx context.Context, req ChatRequest) (ChatResponse, error) {
	c.mu.Lock()
	c.requests = append(c.requests, req)
	c.mu.Unlock()
	if ContainsPhase(req, "confirm") {
		return ChatResponse{Content: c.confirm, Model: "mock", Usage: Usage{PromptTokens: 10, CompletionTokens: 5}}, nil
	}
	return c.inner.ChatCompletion(ctx, req)
}

func (c *confirmOverrideLLM) userTurnFor(t *testing.T, phase string) string {
	t.Helper()
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, req := range c.requests {
		if ContainsPhase(req, phase) {
			return req.Messages[len(req.Messages)-1].Content
		}
	}
	t.Fatalf("no request for phase=%s", phase)
	return ""
}

func rerankMaterials() []MaterialHit {
	return []MaterialHit{
		{ID: "m-keep", Source: "seed", Title: "relevant ore", Category: "quality_source",
			Content: "keepable distillation rules"},
		{ID: "m-drop", Source: "seed", Title: "off-topic ore", Category: "generic",
			Content: "irrelevant content the supervisor should drop"},
	}
}

func TestConfirmSelectionNarrowsFireAndEarthInjection(t *testing.T) {
	control := newFakeControl("paid")
	control.materials = rerankMaterials()
	llm := &confirmOverrideLLM{inner: &MockDeepSeek{},
		confirm: `{"plan_verdict":{"confirmed":true,"materials_sufficient":true,` +
			`"selected_materials":[{"id":"m-keep","reason":"covers the spec checklist"}]}}`}
	pipe, _ := newTestPipeline(control, llm)

	if err := pipe.Run(context.Background(), testJob()); err != nil {
		t.Fatalf("Run: %v", err)
	}

	// confirm saw the full retrieval set (it must judge the candidates)...
	confirmUser := llm.userTurnFor(t, "confirm")
	if !strings.Contains(confirmUser, "m-keep") || !strings.Contains(confirmUser, "m-drop") {
		t.Fatalf("confirm must see the full retrieval set: %q", confirmUser)
	}
	// ...fire and earth only the selection.
	for _, phase := range []string{"fire", "earth"} {
		user := llm.userTurnFor(t, phase)
		if !strings.Contains(user, "material id=m-keep") {
			t.Fatalf("%s missing selected ore: %q", phase, user)
		}
		if strings.Contains(user, "m-drop") {
			t.Fatalf("%s must not see dropped ore: %q", phase, user)
		}
	}

	// The selection lands in the confirm step summary.
	control.mu.Lock()
	defer control.mu.Unlock()
	found := false
	for _, p := range control.phases {
		if p.Node == "confirm" && p.State == "ok" && p.Summary != nil {
			ids, ok := p.Summary["selected_material_ids"].([]string)
			if ok && len(ids) == 1 && ids[0] == "m-keep" {
				found = true
			}
		}
	}
	if !found {
		t.Fatal("confirm summary missing selected_material_ids")
	}
}

func TestConfirmSelectionFallbacks(t *testing.T) {
	cases := []struct {
		name    string
		confirm string
	}{
		{"no selection field",
			`{"plan_verdict":{"confirmed":true,"materials_sufficient":true}}`},
		{"empty selection",
			`{"plan_verdict":{"confirmed":true,"materials_sufficient":true,"selected_materials":[]}}`},
		{"unmatched ids",
			`{"plan_verdict":{"confirmed":true,"materials_sufficient":true,` +
				`"selected_materials":[{"id":"m-ghost","reason":"hallucinated"}]}}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			control := newFakeControl("paid")
			control.materials = rerankMaterials()
			llm := &confirmOverrideLLM{inner: &MockDeepSeek{}, confirm: tc.confirm}
			pipe, _ := newTestPipeline(control, llm)
			if err := pipe.Run(context.Background(), testJob()); err != nil {
				t.Fatalf("Run: %v", err)
			}
			fireUser := llm.userTurnFor(t, "fire")
			if !strings.Contains(fireUser, "m-keep") || !strings.Contains(fireUser, "m-drop") {
				t.Fatalf("fallback must inject the full set: %q", fireUser)
			}
			control.mu.Lock()
			defer control.mu.Unlock()
			for _, p := range control.phases {
				if p.Node == "confirm" && p.State == "ok" && p.Summary != nil {
					if _, ok := p.Summary["selected_material_ids"]; ok {
						t.Fatal("fallback must not report selected_material_ids")
					}
				}
			}
		})
	}
}

func TestParsePlanVerdictSelectedMaterials(t *testing.T) {
	v := parsePlanVerdict("```json\n" +
		`{"plan_verdict":{"confirmed":true,"materials_sufficient":true,` +
		`"selected_materials":[{"id":"a","reason":"r1"},{"id":"b","reason":"r2"}]}}` + "\n```")
	if !v.Confirmed || !v.MaterialsSufficient || len(v.SelectedMaterials) != 2 || v.SelectedMaterials[1].ID != "b" {
		t.Fatalf("verdict = %+v", v)
	}
	// Non-JSON output keeps the lenient default: no selection.
	v = parsePlanVerdict("looks fine to me")
	if len(v.SelectedMaterials) != 0 || !v.Confirmed {
		t.Fatalf("lenient verdict = %+v", v)
	}
}

func TestConfirmPromptCarriesRerankContract(t *testing.T) {
	pipe, _ := newTestPipeline(newFakeControl("paid"), &MockDeepSeek{})
	sys := pipe.confirmPrompt(&run{intentBrief: "i"}, "s", "m")[0].Content
	for _, want := range []string{"selected_materials", "Ore selection", "recall candidates"} {
		if !strings.Contains(sys, want) {
			t.Fatalf("confirm prompt missing %q", want)
		}
	}
}
