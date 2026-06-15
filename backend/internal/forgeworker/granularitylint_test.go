package forgeworker

import "testing"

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
		t.Fatalf("coarse skill should fail the granularity lint")
	}
	if len(res.Coarse) == 0 {
		t.Fatalf("expected at least one coarse finding")
	}
	if res.Critique() == "" {
		t.Fatalf("critique must be non-empty on failure")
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
