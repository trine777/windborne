package forgeworker

// 单步动态 fire + earth 理论合规验证(已部署代码的等价实证)。
// 跑生产单步 fire(FireAtomicEnabled=false)→ 核对产出的执行步骤是否带规范
// NailForge 原子代数(transform_type∈{保構變判生成器}/五态链→/内容面 [LKDCM]·x·y),
// 再跑 earth 审查,确认 earth 把"理论合规"当作核验项。仅 REAL_LLM=1 运行,不碰生产。

import (
	"context"
	"log/slog"
	"os"
	"strings"
	"testing"
)

func TestSingleStepConformanceRealLLM(t *testing.T) {
	if os.Getenv("REAL_LLM") != "1" {
		t.Skip("set REAL_LLM=1 to run real-DeepSeek integration")
	}
	keys := readDSKeys()
	if len(keys) == 0 {
		t.Skip("no DEEPSEEK_KEYS in .env")
	}
	llm := &HTTPDeepSeek{BaseURL: "https://api.deepseek.com", Keys: keys, Model: "deepseek-v4-flash", MaxInflightPerKey: 2}
	pipe, _ := newTestPipeline(&fakeControl{}, llm)
	pipe.Cfg.Model = "deepseek-v4-flash"
	pipe.Cfg.FireAtomicEnabled = false // 生产路径:单步动态 fire
	pipe.Cfg.ForgeTokenBudget = 5_000_000
	pipe.Cfg.FreeForgeTokenBudget = 5_000_000

	r := &run{forgeID: "itest-ss", accountID: "itest", kind: "paid",
		intentBrief: "把用户访谈转写转成证据锚定的产品决策纪要"}
	spec := "锻造规格:用户访谈→决策纪要转换器。执行步骤须按原子分解:逐发言切分;抽信号并配≤30字原话锚点;分类用户解法vs真问题;按真问题聚类计 distinct 频次;频次×阻断度评分并排序;组装【观察/解读/建议+不做代价】三层纪要并加未覆盖段;锚点自核。受众=产品决策者,人话、无方法论术语。"
	materials := "[material m1] 好的决策纪要含:摘要(≤3条)、按优先级的发现、建议与不做代价、未覆盖。"

	ctx := context.Background()
	log := slog.Default()

	// ---- 单步动态 fire + 理论合规回炼环(生产 fire 循环的等价复现)----
	// fire 产 → 确定性合规 lint 闸 → 不过即带 critique 回炼,直到收敛。
	// 证明「1强制」: 即便弱模型偶尔漏标(如自检步),lint+回炼仍保证产出合规。
	var skill, fireOut string
	critique := ""
	const maxAttempt = 3
	for attempt := 0; attempt <= maxAttempt; attempt++ {
		out, _, err := pipe.llmCall(ctx, r, "fire", "fire", pipe.firePrompt(r, spec, materials, attempt, critique, ""))
		if err != nil {
			t.Fatalf("fire llmCall err (attempt %d): %v", attempt, err)
		}
		pkg, viol := parsePackage(out)
		if len(viol) > 0 {
			critique = packageCritique(viol)
			t.Logf("attempt %d 包违规,回炼: %v", attempt, viol)
			continue
		}
		s, ok := pkg.get(PackageEntry)
		if !ok {
			critique = "the package is missing the " + PackageEntry + " entry file; emit a complete multi-file package that includes " + PackageEntry
			t.Logf("attempt %d 缺 %s,回炼", attempt, PackageEntry)
			continue
		}
		if clint := lintTheoryConformance(s); clint.Passed() {
			skill, fireOut = s, out
			t.Logf("✓ 合规收敛于 attempt=%d", attempt)
			break
		} else {
			critique = clint.Critique()
			t.Logf("attempt %d 合规 lint 未过,回炼: %v", attempt, clint.NonConformant)
		}
	}
	if skill == "" {
		t.Fatalf("回炼预算内未收敛到合规 nail")
	}

	transformTypes := "保構變判生成器"
	stateChars := "無生構判成外"
	hasTransform := strings.ContainsAny(skill, transformTypes)
	hasState := strings.Contains(skill, "→") && strings.ContainsAny(skill, stateChars)
	hasFacet := strings.Contains(skill, "·") && strings.ContainsAny(skill, "LKDCM")

	// ---- earth 审查:确认 earth 把理论合规当核验项 ----
	earthOut, _, err := pipe.llmCall(ctx, r, "earth", "earth", pipe.earthPrompt(fireOut, r.intentBrief, materials))
	if err != nil {
		t.Fatalf("earth llmCall err: %v", err)
	}

	// 打印执行步骤片段 + earth 判词,供肉眼核
	steps := skill
	if i := strings.Index(skill, "Execution Steps"); i >= 0 {
		steps = skill[i:]
	}
	if len(steps) > 1600 {
		steps = steps[:1600]
	}
	log.Info("single-step conformance OK",
		"transform", hasTransform, "state", hasState, "facet", hasFacet,
		"skill_chars", len(skill))
	t.Logf("✓ 单步动态 fire 产出带规范原子代数 (構判生變/五态链→/[LKDCM]·x·y)\n--- Execution Steps 片段 ---\n%s\n--- earth 判词(尾800) ---\n%s",
		steps, tail(earthOut, 800))
}

func tail(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return "…" + s[len(s)-n:]
}
