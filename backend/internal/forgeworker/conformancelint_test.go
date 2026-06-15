package forgeworker

import "testing"

const conformanceConformantSkill = `# Intent
something

## Execution Steps

1. 逐发言切分转写,每段归一个发言者 [構 · 無→構 · L·s·m]
2. 抽取信号并配≤30字原话锚点 [判 · 構→判 · K·s·f]
3. 频次×阻断度评分后降序排列 [變 · 判→生 · D·b·m]

## Acceptance Criteria
- ok
`

func TestConformanceLintAcceptsCanonical(t *testing.T) {
	r := lintTheoryConformance(conformanceConformantSkill)
	if !r.Passed() {
		t.Fatalf("canonical-tagged steps should pass, got: %v", r.NonConformant)
	}
	if r.StepCount != 3 {
		t.Fatalf("StepCount = %d, want 3", r.StepCount)
	}
}

func TestConformanceLintAcceptsSimplifiedVariants(t *testing.T) {
	// 构/变/无 简体变体应被接受,不误判为违规
	skill := "## Execution Steps\n\n1. 切分 [构 · 无→构 · K·g·m]\n2. 评分 [变 · 构→生 · D·b·m]\n\n## End\n"
	if r := lintTheoryConformance(skill); !r.Passed() {
		t.Fatalf("simplified CJK variants should pass, got: %v", r.NonConformant)
	}
}

func TestConformanceLintAcceptsCitationBracket(t *testing.T) {
	// 步骤里既有引用方括号又有规范标签 -> 任一括号合规即通过
	skill := "## Execution Steps\n\n1. 依据[material m1]切分发言 [構 · 無→構 · L·s·m]\n\n## End\n"
	if r := lintTheoryConformance(skill); !r.Passed() {
		t.Fatalf("citation bracket alongside a valid tag should pass, got: %v", r.NonConformant)
	}
}

func TestConformanceLintRejectsMissingTag(t *testing.T) {
	skill := "## Execution Steps\n\n1. 切分发言段落然后抽取信号\n2. 评分 [變 · 判→生 · D·b·m]\n\n## End\n"
	r := lintTheoryConformance(skill)
	if r.Passed() {
		t.Fatal("a step without a tag must fail")
	}
	if len(r.NonConformant) != 1 {
		t.Fatalf("want 1 non-conformant step, got %d: %v", len(r.NonConformant), r.NonConformant)
	}
}

func TestConformanceLintRejectsAdHocNotation(t *testing.T) {
	// 自造英文记号 raw->struct / St() 不含规范符号 -> 违规
	skill := "## Execution Steps\n\n1. 切分 [raw->struct St(split)]\n\n## End\n"
	if r := lintTheoryConformance(skill); r.Passed() {
		t.Fatal("ad-hoc English notation must fail conformance")
	}
}

func TestConformanceLintRejectsPartialTag(t *testing.T) {
	// 有 transform+state 但缺 content_facet -> 违规
	skill := "## Execution Steps\n\n1. 切分 [構 · 無→構]\n\n## End\n"
	if r := lintTheoryConformance(skill); r.Passed() {
		t.Fatal("a tag missing the content_facet must fail")
	}
}

func TestConformanceLintLenientWhenNoSection(t *testing.T) {
	// 无执行步骤段 -> 不由本 lint 决定(交给 package/earth 闸)
	if r := lintTheoryConformance("# Just intent\nno steps here\n"); !r.Passed() {
		t.Fatal("absence of an Execution Steps section should pass (lenient)")
	}
}
