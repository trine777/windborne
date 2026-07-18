package forgeworker

import (
	"context"
	"strings"
	"testing"
)

// A well-decomposed nail: each execution step is one short atomic action.
const fineGrainedSkill = `# Some Nail

## Execution Steps
1. Read the input file path from the argument.
2. Parse the file into a struct.
3. Validate the struct against the schema.
4. Write the validated struct to the output.

## Acceptance Criteria
- output exists.
`

// A coarse nail: one step welds many actions/sentences together (pseudo-atom).
const coarseGrainedSkill = `# Some Nail

## Execution Steps
1. 首先读取输入文件，然后解析成结构体，接着校验每个字段是否符合 schema 规则，随后对不合法的字段做归一化处理，再把结果写入输出文件，并记录一条审计日志，同时更新内部状态缓存以便下次运行复用，其次重建检索索引，之后通知下游系统刷新视图，以及最后回收临时资源。
2. Verify the output.

## Acceptance Criteria
- done.
`

func TestLintGranularityPassesFineGrained(t *testing.T) {
	res := lintGranularity(fineGrainedSkill)
	if !res.Passed() {
		t.Fatalf("fine-grained skill should pass, got coarse=%v", res.Coarse)
	}
	if res.StepCount != 4 {
		t.Fatalf("step count = %d, want 4", res.StepCount)
	}
}

func TestLintGranularityFlagsCoarseStep(t *testing.T) {
	res := lintGranularity(coarseGrainedSkill)
	if res.Passed() {
		t.Fatalf("coarse skill should produce a granularity advisory")
	}
	if len(res.Coarse) == 0 {
		t.Fatalf("expected at least one coarse finding")
	}
	if res.Critique() == "" {
		t.Fatalf("advisory guidance must be non-empty when findings exist")
	}
}

type coarseAdvisoryLLM struct{ inner *MockDeepSeek }

func (c *coarseAdvisoryLLM) ChatCompletion(ctx context.Context, req ChatRequest) (ChatResponse, error) {
	resp, err := c.inner.ChatCompletion(ctx, req)
	if err == nil && ContainsPhase(req, "fire") {
		coarse := "读取输入，然后解析字段，接着校验 schema，随后归一化错误值，再写入结果，并记录审计日志，同时更新缓存，其次重建索引，之后通知下游刷新，以及最后回收临时资源"
		resp.Content = strings.Replace(resp.Content, "mock step", coarse, 1)
	}
	return resp, err
}

func TestPipelineGranularityFindingIsAdvisory(t *testing.T) {
	control := newFakeControl("paid")
	pipe, _ := newTestPipeline(control, &coarseAdvisoryLLM{inner: &MockDeepSeek{}})
	pipe.Cfg.GranularityLintEnabled = true
	pipe.Cfg.MaxReforge = 0

	if err := pipe.Run(context.Background(), testJob()); err != nil {
		t.Fatalf("Run: %v", err)
	}

	if got := strings.Count(strings.Join(control.nodes(), ","), "fire/started"); got != 1 {
		t.Fatalf("fire attempts = %d, want 1; granularity advice must not reforge", got)
	}
	var lint *PhaseReport
	for i := range control.phases {
		if control.phases[i].Node == "lint" {
			lint = &control.phases[i]
		}
	}
	if lint == nil {
		t.Fatal("expected an observable lint advisory report")
	}
	if passed, _ := lint.Summary["passed"].(bool); !passed {
		t.Fatalf("advisory report must remain passed: %+v", lint.Summary)
	}
	if severity, _ := lint.Summary["granularity_severity"].(string); severity != "advisory" {
		t.Fatalf("granularity severity = %q, want advisory", severity)
	}
	if _, ok := lint.Summary["coarse_steps"]; !ok {
		t.Fatalf("advisory report missing coarse_steps: %+v", lint.Summary)
	}
}

func TestLintGranularityNoSectionPasses(t *testing.T) {
	// A nail without an Execution Steps section is not something the
	// deterministic lint can judge -- it must pass (only enforce what is
	// computable).
	res := lintGranularity("# Nail\n\n## Intent\njust prose, no steps.\n")
	if !res.Passed() || res.SectionFound {
		t.Fatalf("no-section skill should pass without a section, got %+v", res)
	}
}

func TestLintGranularityOversizedStep(t *testing.T) {
	var huge string
	for i := 0; i < 1300; i++ {
		huge += "字"
	}
	skill := "## Execution Steps\n1. " + huge + "\n"
	res := lintGranularity(skill)
	if res.Passed() {
		t.Fatalf("an oversized single step must be flagged")
	}
}

func TestLintGranularityMockSkillPasses(t *testing.T) {
	// The mock fire output (deepseek.go) has a single short step; it must
	// pass so enabling the lint never breaks the success-path doubles.
	mock := "## Execution Steps\n1. mock step.\n\n## Acceptance Criteria\n- mock criterion.\n"
	if res := lintGranularity(mock); !res.Passed() {
		t.Fatalf("mock skill must pass, got %+v", res)
	}
}
