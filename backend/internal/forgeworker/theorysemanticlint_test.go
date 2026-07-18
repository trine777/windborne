package forgeworker

import (
	"context"
	"strings"
	"testing"
)

const semanticValidSkill = `## Execution Steps
1. Read the supplied brief [生 · 無→生 · L·s·m]
2. Structure the brief [構 · 生→構 · L·s·m]
3. Judge completeness [判 · 構→判 · L·s·m]
4. Map the judgment into a data plan [變 · 判→生 · D·s·m]
5. Structure the data plan [構 · 生→構 · D·s·m]
6. Judge the plan [判 · 構→判 · D·s·m]
7. Form the accepted plan [生 · 判→成 · D·s·m]
8. Export the result [變 · 成→外 · L·s·f]

## Acceptance Criteria
- complete
`

func TestTheorySemanticLintAcceptsCanonicalChain(t *testing.T) {
	if got := lintTheorySemantics(semanticValidSkill); !got.Passed() {
		t.Fatalf("valid chain failed: %v", got.Issues)
	}
}

func TestTheorySemanticLintReportsA2A3A5Together(t *testing.T) {
	skill := `## Execution Steps
1. Bad preserve [保 · 無→構 · L·s·m]
2. Plane jump [判 · 生→判 · K·s·m]
3. Premature output [變 · 判→外 · K·s·m]
4. Uses terminal input [保 · 外→外 · K·s·m]
`
	got := lintTheorySemantics(skill)
	if got.Passed() {
		t.Fatal("invalid chain unexpectedly passed")
	}
	critique := got.Critique()
	for _, want := range []string{"A2", "A3", "A5", "terminal sink", "final output", "insert a separate state-changing 變 bridge", "A3 chain remains continuous"} {
		if !strings.Contains(critique, want) {
			t.Fatalf("critique missing %q: %s", want, critique)
		}
	}
}

func TestTheorySemanticLintAcceptsSimplifiedVariants(t *testing.T) {
	skill := `## Execution Steps
1. Read [生 · 无→生 · L·s·m]
2. Structure [构 · 生→构 · L·s·m]
`
	if got := lintTheorySemantics(skill); !got.Passed() {
		t.Fatalf("simplified variants failed: %v", got.Issues)
	}
}

func TestNormalizeA2TransformsPreservesStatesAndRepairsSymbols(t *testing.T) {
	skill := `## Execution Steps
1. Read [保 · 無→生 · L·s·m]
2. Hold the live input [變 · 生→生 · L·s·m]
3. Structure it [保 · 生→構 · L·s·m]
4. Judge it [構 · 構→判 · L·s·m]

## Acceptance Criteria
- complete
`
	normalized, repairs := normalizeA2Transforms(skill)
	if repairs != 4 {
		t.Fatalf("repairs=%d, want 4\n%s", repairs, normalized)
	}
	for _, want := range []string{
		"[生 · 無→生 · L·s·m]",
		"[保 · 生→生 · L·s·m]",
		"[構 · 生→構 · L·s·m]",
		"[判 · 構→判 · L·s·m]",
	} {
		if !strings.Contains(normalized, want) {
			t.Fatalf("normalized output missing %q: %s", want, normalized)
		}
	}
	if lint := lintTheorySemantics(normalized); !lint.Passed() {
		t.Fatalf("normalized chain still invalid: %v", lint.Issues)
	}
}

func TestNormalizeA2TransformsPreservesAndCreatesA5Bridge(t *testing.T) {
	t.Run("preserves valid explicit bridge", func(t *testing.T) {
		skill := `## Execution Steps
1. Read [生 · 無→生 · L·s·m]
2. Cross into the data plane [變 · 生→構 · D·s·m]
`
		normalized, repairs := normalizeA2Transforms(skill)
		if repairs != 0 || !strings.Contains(normalized, "[變 · 生→構 · D·s·m]") {
			t.Fatalf("repairs=%d normalized=%s", repairs, normalized)
		}
		if lint := lintTheorySemantics(normalized); !lint.Passed() {
			t.Fatalf("valid bridge broken: %v", lint.Issues)
		}
	})

	t.Run("repairs first atom on new plane to bridge", func(t *testing.T) {
		skill := `## Execution Steps
1. Read [生 · 無→生 · L·s·m]
2. Cross into the data plane [保 · 生→構 · D·s·m]
`
		normalized, repairs := normalizeA2Transforms(skill)
		if repairs != 1 || !strings.Contains(normalized, "[變 · 生→構 · D·s·m]") {
			t.Fatalf("repairs=%d normalized=%s", repairs, normalized)
		}
		if lint := lintTheorySemantics(normalized); !lint.Passed() {
			t.Fatalf("repaired bridge invalid: %v", lint.Issues)
		}
	})
}

type alwaysInvalidSemanticLLM struct {
	inner      *MockDeepSeek
	fireCalls  int
	earthCalls int
}

func (l *alwaysInvalidSemanticLLM) ChatCompletion(ctx context.Context, req ChatRequest) (ChatResponse, error) {
	resp, err := l.inner.ChatCompletion(ctx, req)
	if err != nil {
		return resp, err
	}
	if ContainsPhase(req, "fire") {
		l.fireCalls++
		resp.Content = strings.Replace(resp.Content,
			"[生 · 無→生 · L·s·m]", "[保 · 外→外 · L·s·m]", 1)
	}
	if ContainsPhase(req, "earth") {
		l.earthCalls++
	}
	return resp, nil
}

func TestPipelineSemanticHardGateIsIndependentAndStopsRepeatedFailure(t *testing.T) {
	control := newFakeControl("paid")
	llm := &alwaysInvalidSemanticLLM{inner: &MockDeepSeek{}}
	pipe, _ := newTestPipeline(control, llm)
	pipe.Cfg.GranularityLintEnabled = false
	pipe.Cfg.MaxReforge = 5

	if err := pipe.Run(context.Background(), testJob()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if llm.fireCalls != 2 {
		t.Fatalf("fire calls = %d, want 2 identical failures then early stop", llm.fireCalls)
	}
	if llm.earthCalls != 0 {
		t.Fatalf("earth calls = %d, deterministic A2/A3/A5 failures must not spend earth tokens", llm.earthCalls)
	}
	var sawSemantic bool
	var escalate *PhaseReport
	for i := range control.phases {
		rep := &control.phases[i]
		if rep.Node == "lint" {
			_, sawSemantic = rep.Summary["semantic_violations"]
		}
		if rep.Node == "escalate" {
			escalate = rep
		}
	}
	if !sawSemantic {
		t.Fatal("lint report missing semantic_violations")
	}
	if escalate == nil || escalate.Summary["reason"] != "non_convergent_reforge" {
		t.Fatalf("escalate = %+v, want non_convergent_reforge", escalate)
	}
	fail := control.terminalFail()
	if fail == nil || fail.Summary["failed_node"] != "lint" {
		t.Fatalf("terminal failed_node = %+v, want lint", fail)
	}
}

type changingAuditLLM struct {
	inner     *MockDeepSeek
	earthCall int
	fireUsers []string
}

func (l *changingAuditLLM) ChatCompletion(ctx context.Context, req ChatRequest) (ChatResponse, error) {
	resp, err := l.inner.ChatCompletion(ctx, req)
	if err != nil {
		return resp, err
	}
	if ContainsPhase(req, "fire") {
		l.fireUsers = append(l.fireUsers, req.Messages[len(req.Messages)-1].Content)
	}
	if ContainsPhase(req, "earth") {
		l.earthCall++
		switch l.earthCall {
		case 1:
			resp.Content = `{"audit_verdict":{"passed":false,"critique":"fix provenance alpha"}}`
		case 2:
			resp.Content = `{"audit_verdict":{"passed":false,"critique":"fix routing beta"}}`
		default:
			resp.Content = `{"audit_verdict":{"passed":true,"critique":""}}`
		}
	}
	return resp, nil
}

func TestPipelineReforgeCarriesCumulativeCritiques(t *testing.T) {
	control := newFakeControl("paid")
	llm := &changingAuditLLM{inner: &MockDeepSeek{}}
	pipe, _ := newTestPipeline(control, llm)
	pipe.Cfg.MaxReforge = 2

	if err := pipe.Run(context.Background(), testJob()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(llm.fireUsers) != 3 {
		t.Fatalf("fire calls = %d, want 3", len(llm.fireUsers))
	}
	last := llm.fireUsers[2]
	for _, want := range []string{"fix provenance alpha", "fix routing beta", "previous attempt artifact"} {
		if !strings.Contains(last, want) {
			t.Fatalf("final reforge prompt missing %q", want)
		}
	}
}
