package forgeworker

// 真 DeepSeek 集成验证(部署前实证):用生产 fireAtomic 代码跑一次,确认
// 「不一次喷 + 执行步骤逐原子(granularity lint 过)= 可计算原子 nail」。
// 仅 REAL_LLM=1 时运行;读 windborne/.env 的 DEEPSEEK_KEYS。不碰生产。

import (
	"context"
	"log/slog"
	"os"
	"strings"
	"testing"
)

func readDSKeys() []string {
	b, err := os.ReadFile("/Users/trine/windborne/.env")
	if err != nil {
		return nil
	}
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(line, "DEEPSEEK_KEYS=") {
			v := strings.Trim(strings.TrimSpace(strings.TrimPrefix(line, "DEEPSEEK_KEYS=")), "\"")
			if v == "" {
				return nil
			}
			return strings.Split(v, ",")
		}
	}
	return nil
}

func TestFireAtomicRealLLM(t *testing.T) {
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
	pipe.Cfg.FireAtomicEnabled = true
	pipe.Cfg.ForgeTokenBudget = 5_000_000
	pipe.Cfg.FreeForgeTokenBudget = 5_000_000
	if pipe.Cfg.AtomMaxTokens == 0 {
		pipe.Cfg.AtomMaxTokens = 8000
	}
	r := &run{forgeID: "itest", accountID: "itest", kind: "paid", intentBrief: "把用户访谈转写转成证据锚定的产品决策纪要"}
	spec := "锻造规格:用户访谈→决策纪要转换器。执行步骤须按原子分解:逐发言切分;抽信号并配≤30字原话锚点;分类用户解法vs真问题;按真问题聚类计 distinct 频次;频次×阻断度评分并排序;组装【观察/解读/建议+不做代价】三层纪要并加未覆盖段;锚点自核。受众=产品决策者,人话、无方法论术语。"
	materials := "[material m1] 好的决策纪要含:摘要(≤3条)、按优先级的发现、建议与不做代价、未覆盖。"

	out, err := pipe.fireAtomic(context.Background(), r, spec, materials, 0, "", slog.Default())
	if err != nil {
		t.Fatalf("fireAtomic err (fireCalls=%d): %v", r.fireCalls, err)
	}
	if r.fireCalls < 2 {
		t.Fatalf("expected multi-call fire (不一次喷: plan + assemble; per-atom 阶段已废), got fireCalls=%d", r.fireCalls)
	}
	pkg, viol := parsePackage(out)
	if len(viol) > 0 {
		t.Fatalf("package parse violations: %v", viol)
	}
	skill, ok := pkg.get(PackageEntry)
	if !ok {
		t.Fatalf("no %s in package", PackageEntry)
	}
	if g := lintGranularity(skill); !g.Passed() {
		t.Fatalf("granularity lint FAILED — steps not atomic: %v", g.Coarse)
	}
	t.Logf("OK ✓ fireCalls=%d (不一次喷) · granularity PASS (原子可计算) · SKILL.md %d chars", r.fireCalls, len(skill))
}
