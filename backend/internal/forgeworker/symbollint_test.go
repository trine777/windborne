package forgeworker

import (
	"context"
	"strings"
	"testing"

	"github.com/windborne/backend/internal/shared/events"
)

const lintNailFullCoverage = `# Test Nail

## Symbol & Term Legend

| Symbol | Meaning |
|---|---|
| Ω3 | provenance envelope metadata |
| Π1 | output lifecycle / freshness rule |
| A3 | state-chain law |
| ` + "`生`" + ` | generate transform type |

## Execution Steps

1. Apply Ω3 to the envelope and respect Π1 expiry; chain per A3 with a ` + "`生`" + ` atom. [生 · 無→生 · L·s·m]

## Envelope

confidence per Ω3, expires per Π1.
`

const lintNailMissingSymbols = `# Test Nail

## Symbol & Term Legend

| Symbol | Meaning |
|---|---|
| A3 | state-chain law |

## Execution Steps

1. Chain atoms per A3. [生 · 無→生 · L·s·m]

## Envelope

*信封（Ω3 / Π1）：参见上游契约的要求*
`

const lintNailNoLegend = `# Test Nail

## Execution Steps

1. Apply Ω3 to the envelope.
`

func TestSymbolLintFullCoveragePasses(t *testing.T) {
	res := lintSymbolCoverage(lintNailFullCoverage)
	if !res.Passed() {
		t.Fatalf("expected pass, got missing=%v legend_found=%v", res.Missing, res.LegendFound)
	}
	if len(res.Used) == 0 {
		t.Fatal("expected symbols to be extracted")
	}
}

func TestSymbolLintMissingSymbolsRejected(t *testing.T) {
	res := lintSymbolCoverage(lintNailMissingSymbols)
	if res.Passed() {
		t.Fatal("expected lint failure for uncovered Ω3/Π1")
	}
	missing := strings.Join(res.Missing, ",")
	for _, sym := range []string{"Ω3", "Π1"} {
		if !strings.Contains(missing, sym) {
			t.Fatalf("missing list %v lacks %s", res.Missing, sym)
		}
	}
	if strings.Contains(missing, "A3") {
		t.Fatalf("A3 is covered by the legend but reported missing: %v", res.Missing)
	}
	if c := res.Critique(); !strings.Contains(c, "Ω3") || !strings.Contains(c, "forbidden") {
		t.Fatalf("critique not actionable: %q", c)
	}
}

func TestSymbolLintLegendSectionMissingRejected(t *testing.T) {
	res := lintSymbolCoverage(lintNailNoLegend)
	if res.Passed() {
		t.Fatal("expected lint failure when the legend section is absent")
	}
	if res.LegendFound {
		t.Fatal("legend should not be detected")
	}
	if c := res.Critique(); !strings.Contains(c, "no Symbol & Term Legend") {
		t.Fatalf("critique should name the missing section: %q", c)
	}
}

func TestSymbolLintNoSymbolsPassesWithoutLegend(t *testing.T) {
	res := lintSymbolCoverage("# Plain Nail\n\n## Steps\n\n1. Do the work in plain language.\n")
	if !res.Passed() {
		t.Fatalf("symbol-free nail should pass, got %+v", res)
	}
}

func TestSymbolLintIgnoresEmbeddedTokensAndProse(t *testing.T) {
	res := lintSymbolCoverage("# Nail\n\n## Steps\n\n1. hash SHA256, id e5b797be, 生成内容并保存, item X12abc.\n")
	if len(res.Used) != 0 {
		t.Fatalf("embedded identifiers/prose hanzi must not count as symbols: %v", res.Used)
	}
}

func TestSymbolLintIgnoresVersionStrings(t *testing.T) {
	res := lintSymbolCoverage("# Nail\n\n## Steps\n\n1. plain step.\n\n*版本号：S0.1-E0-A0-L1-Q3*\n")
	if len(res.Used) != 0 {
		t.Fatalf("version codes must not count as symbol usage: %v", res.Used)
	}
}

func TestSymbolLintChineseLegendHeading(t *testing.T) {
	nail := "# 钉\n\n## 符号与术语说明\n\n- Ω3：溯源信封元数据\n\n## 步骤\n\n1. 按 Ω3 输出信封。\n"
	if res := lintSymbolCoverage(nail); !res.Passed() {
		t.Fatalf("Chinese legend heading should be recognised, got %+v", res)
	}
}

// Pipeline-level: a fire output failing the lint consumes the attempt and
// reforges (earth not called for that attempt); the next compliant attempt
// proceeds to earth and the forge completes.
func TestPipelineSymbolLintRejectionReforges(t *testing.T) {
	control := newFakeControl("paid")
	calls := 0
	llm := &scriptedFireLLM{inner: &MockDeepSeek{}, fire: func() string {
		calls++
		if calls == 1 {
			return asPackage(lintNailMissingSymbols)
		}
		return asPackage(lintNailFullCoverage)
	}}
	pipe, _ := newTestPipeline(control, llm)
	if err := pipe.Run(context.Background(), events.ForgeJobMessage{ForgeID: "f-lint", AccountID: "a1", IntentBrief: "intent"}); err != nil {
		t.Fatalf("run: %v", err)
	}
	if calls != 2 {
		t.Fatalf("expected 2 fire attempts (lint reject then pass), got %d", calls)
	}
	var lintReports, earthCalls int
	for _, rep := range control.phases {
		if rep.Node == "lint" {
			lintReports++
			if rep.Summary["passed"] != false {
				t.Fatalf("lint report should carry passed=false: %+v", rep.Summary)
			}
			if _, ok := rep.Summary["missing_symbols"]; !ok {
				t.Fatalf("lint report should name the missing symbols: %+v", rep.Summary)
			}
		}
		if rep.Node == "earth" && rep.State == "ok" {
			earthCalls++
		}
	}
	if lintReports != 1 {
		t.Fatalf("expected exactly 1 lint rejection report, got %d", lintReports)
	}
	if earthCalls != 1 {
		t.Fatalf("earth should run only for the compliant attempt, got %d ok reports", earthCalls)
	}
}

// asPackage wraps a nail body into the §11 multi-file package form (the
// symbol-lint fixtures predate the package contract; the lint now scans
// the whole package with the legend living in SKILL.md).
func asPackage(skill string) string {
	frontmatter := "---\nname: symbol-lint-fixture\ndescription: Symbol lint test fixture.\n---\n"
	return "=== FILE: SKILL.md ===\n" + frontmatter + skill + "\n=== END FILE ===\n" +
		"=== FILE: AGENTS.md ===\n" + validAgentContext + "=== END FILE ===\n"
}

// scriptedFireLLM overrides fire-phase content and delegates the rest.
type scriptedFireLLM struct {
	inner *MockDeepSeek
	fire  func() string
}

func (s *scriptedFireLLM) ChatCompletion(ctx context.Context, req ChatRequest) (ChatResponse, error) {
	resp, err := s.inner.ChatCompletion(ctx, req)
	if err == nil && ContainsPhase(req, "fire") {
		resp.Content = s.fire()
	}
	return resp, err
}
