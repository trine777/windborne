package forgeworker

// 多步原子 fire(火升级:不一次喷)。站主目标 2026-06-15:最终锻出的必须是
// 满足 nail 原子论、可计算的 nail,而非散文 skill——fire 不准一次性喷出整包。
//
// 三阶段(替代单发 firePrompt):
//   F1 plan    : 从 spec+materials 产出「结构化原子计划」(JSON atoms[]),
//                经确定性粒度 lint 核(每原子单一动作/单认知面/带验收)——这是
//                「原子 + 可计算」的骨架,plan 不过则带 critique 自重规划(≤PlanRetry)。
//   F2 per-atom: 锁定计划后,逐原子各一次 LLM 调用产出该步执行内容(= 不一次喷),
//                上游原子产出串进下游(input_mapping 式上下文)。
//   F3 assemble: 把逐原子产出 + 契约要求的其余段(意图/图例/输入输出/验收/失败/风格/溯源)
//                组装成多文件包(=== FILE 块),交既有 parsePackage/lint/earth 流程。
//
// 输出与单发 fire 完全同形(fireOut),下游(parsePackage/三 lint/earth 回炼)零改动。

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
)

// planAtom 是执行步骤的一个原子(结构化、可计算核)。
type planAtom struct {
	ID         string `json:"id"`
	Transition string `json:"transition"` // 单一状态迁移,如 "无→构"
	Facet      string `json:"facet"`      // 单一认知面,如 "L·s·m→K·g·m"
	Action     string `json:"action"`     // 单一原子动作/判断(一句,禁串多动作)
	Acceptance string `json:"acceptance"` // 该原子的独立验收点
}

type atomPlan struct {
	Atoms []planAtom `json:"atoms"`
}

// fireAtomic 多步原子产出 nail 包,替代单发 llmPhase(fire)。返回 fireOut(同形)。
// node 一律报 "fire"(多次 started/ok = 不一次喷在时间线可见),末尾 okAndGate 打 FlagForged。
func (p *Pipeline) fireAtomic(ctx context.Context, r *run, spec, materials string, attempt int, critique string, log *slog.Logger) (string, error) {
	// materials 巨大(检索全文,实测可达 ~250k token),每个 fire 子调用重复全量会爆
	// token 预算。fire 阶段对素材的需求是「转化 top 相关片段」,故截断到 maxFireMaterialsChars
	// (检索已按相关度排序,top 部分即最相关);完整溯源由素材 id 体系保证。
	mat := materials
	if len(mat) > maxFireMaterialsChars {
		mat = mat[:maxFireMaterialsChars] + "\n…(materials truncated for fire; cite by material id)"
	}

	// ── F1 plan(带确定性粒度 lint 的自重规划) ──
	planRetry := p.Cfg.FirePlanRetry
	if planRetry <= 0 {
		planRetry = 2
	}
	var plan atomPlan
	planCritique := critique
	planned := false
	for pa := 0; pa <= planRetry; pa++ {
		out, tok, err := p.llmCall(ctx, r, "fire", "forging", p.firePlanPrompt(r, spec, mat, attempt, planCritique))
		if err != nil {
			return "", err
		}
		if gerr := p.okAndGate(ctx, r, "fire", "forging", "", tok, map[string]any{"fire_stage": "plan", "plan_attempt": pa}); gerr != nil {
			return "", gerr
		}
		parsed, perr := parseAtomPlan(out)
		if perr != nil {
			planCritique = "上次原子计划不是合法 JSON {\"atoms\":[{id,transition,facet,action,acceptance}]}:" + perr.Error()
			log.Info("fire plan parse failed, replanning", slog.Int("plan_attempt", pa), slog.String("err", perr.Error()))
			continue
		}
		if v := lintAtomPlan(parsed); len(v) > 0 {
			planCritique = "原子计划粒度不合规,逐条修:" + strings.Join(v, "; ")
			log.Info("fire plan granularity lint failed, replanning", slog.Int("plan_attempt", pa), slog.String("violations", strings.Join(v, "; ")))
			continue
		}
		plan = parsed
		planned = true
		break
	}
	if !planned {
		return "", fmt.Errorf("%w: fire 原子计划在 %d 次内未达确定性粒度规约", errFirePlan, planRetry+1)
	}

	// ── F2 per-atom emit(逐原子各一次调用 = 不一次喷) ──
	atomOut := make([]string, len(plan.Atoms))
	for i, atom := range plan.Atoms {
		prior := strings.Join(atomOut[:i], "\n---\n")
		out, tok, err := p.llmCall(ctx, r, "fire", "forging", p.fireAtomPrompt(r, spec, plan, i, prior))
		if err != nil {
			return "", err
		}
		if gerr := p.okAndGate(ctx, r, "fire", "forging", "", tok, map[string]any{"fire_stage": "atom", "atom": atom.ID, "atom_idx": i + 1, "atoms_total": len(plan.Atoms)}); gerr != nil {
			return "", gerr
		}
		atomOut[i] = strings.TrimSpace(out)
	}

	// ── F3 assemble(逐原子产出 + 其余契约段 → 多文件包) ──
	fireOut, tok, err := p.llmCall(ctx, r, "fire", "forging", p.fireAssemblePrompt(r, spec, mat, plan, atomOut, critique))
	if err != nil {
		return "", err
	}
	// 末段打 FlagForged(等价单发 fire 的完成态)+ token 闸。
	if gerr := p.okAndGate(ctx, r, "fire", "forging", FlagForged, tok, map[string]any{"fire_stage": "assemble", "atoms": len(plan.Atoms), "one_shot": false}); gerr != nil {
		return "", gerr
	}
	return fireOut, nil
}

// parseAtomPlan 宽松解析(剥 ```json 围栏 + 取首个 {...})。
func parseAtomPlan(out string) (atomPlan, error) {
	s := strings.TrimSpace(out)
	if i := strings.Index(s, "```"); i >= 0 {
		s = s[i+3:]
		s = strings.TrimPrefix(s, "json")
		if j := strings.Index(s, "```"); j >= 0 {
			s = s[:j]
		}
	}
	lo, hi := strings.Index(s, "{"), strings.LastIndex(s, "}")
	if lo < 0 || hi <= lo {
		return atomPlan{}, fmt.Errorf("未找到 JSON 对象")
	}
	var plan atomPlan
	if err := json.Unmarshal([]byte(s[lo:hi+1]), &plan); err != nil {
		return atomPlan{}, err
	}
	return plan, nil
}

// lintAtomPlan 确定性原子粒度核(可计算,非 LLM 判):
//   - 至少 minPlanAtoms 个原子;
//   - 每原子有 id/action/acceptance;
//   - action 不得串联多动作(然后/接着/并/再/and/then/;);
//   - id 唯一。
func lintAtomPlan(plan atomPlan) []string {
	var v []string
	if len(plan.Atoms) < minPlanAtoms {
		v = append(v, fmt.Sprintf("原子数 %d < 下限 %d(计划过粗)", len(plan.Atoms), minPlanAtoms))
	}
	seen := map[string]bool{}
	for i, a := range plan.Atoms {
		tag := a.ID
		if tag == "" {
			tag = fmt.Sprintf("#%d", i+1)
		}
		if strings.TrimSpace(a.ID) == "" {
			v = append(v, fmt.Sprintf("原子 %s 缺 id", tag))
		} else if seen[a.ID] {
			v = append(v, fmt.Sprintf("原子 id 重复: %s", a.ID))
		}
		seen[a.ID] = true
		if strings.TrimSpace(a.Action) == "" {
			v = append(v, fmt.Sprintf("原子 %s 缺 action", tag))
		}
		if strings.TrimSpace(a.Acceptance) == "" {
			v = append(v, fmt.Sprintf("原子 %s 缺 acceptance(无独立验收点)", tag))
		}
		for _, w := range coarseConnectors {
			if strings.Contains(a.Action, w) {
				v = append(v, fmt.Sprintf("原子 %s 的 action 串了多动作(含 %q),须拆成单原子", tag, w))
				break
			}
		}
	}
	return v
}

// coarseConnectors 标记「一步揉多动作」的连接词(伪原子信号)。
var coarseConnectors = []string{"然后", "接着", "再", "并且", "；", ";", " and then ", " then "}

const minPlanAtoms = 3

// maxFireMaterialsChars 截断 fire 阶段的 materials(检索全文可达 ~250k token,
// 每子调用重复全量会爆 token 预算;top 部分即最相关,完整溯源靠 material id)。
const maxFireMaterialsChars = 48000

var errFirePlan = errors.New("ErrFirePlanUngranular")

// ── 三阶段 prompt ────────────────────────────────────────────────────

func (p *Pipeline) firePlanPrompt(r *run, spec, materials string, attempt int, critique string) []ChatMessage {
	user := "spec:\n" + spec + "\n\nmaterials:\n" + materials
	if strings.TrimSpace(r.decompScope) != "" {
		user += "\n\n" + r.decompScope
	}
	if strings.TrimSpace(critique) != "" {
		user += "\n\n上次原子计划的修正意见(逐条改后重出):\n" + critique
	}
	return []ChatMessage{
		{Role: "system", Content: p.systemFor(
			"You are the fire-plan stage: from the forge spec, plan ONLY the nail's Execution Steps as a chain of ATOMS per the cognitive atomic theory above. " +
				"Output STRICT JSON: {\"atoms\":[{\"id\":\"a1\",\"transition\":\"<one state transition>\",\"facet\":\"<one content-plane transform, e.g. L·s·m→K·g·m>\",\"action\":\"<exactly ONE atomic action or judgment, ONE sentence, NEVER chain multiple actions with 然后/接着/再/并且/;>\",\"acceptance\":\"<one independent verifiable check for this atom>\"}, ...]}. " +
				"Discipline: one atom = one state transition + one cognitive facet + one atomic action/judgment; if a candidate step bundles several actions/decisions/facets (H1 high) split into more atoms; at least 3 atoms; ids unique a1..aN in execution order. Output ONLY the JSON object, no prose, no code fences. phase=fire")},
		{Role: "user", Content: user},
	}
}

// fireAtomPrompt 逐原子产步骤。**不带全量 materials**(materials 巨大,每原子重复
// 会爆 token 预算):per-atom 只就 spec + 本原子 + 上游产出 写「执行步骤的过程逻辑」,
// 真正的素材绑定/引用留到 assemble 阶段(那里带全量 materials)统一落实。
func (p *Pipeline) fireAtomPrompt(r *run, spec string, plan atomPlan, i int, prior string) []ChatMessage {
	atom := plan.Atoms[i]
	aj, _ := json.Marshal(atom)
	user := "forge spec:\n" + spec + "\n\nthis atom (emit ONLY this one step):\n" + string(aj)
	if strings.TrimSpace(prior) != "" {
		user += "\n\nprior atoms' produced steps (continue from these, do not repeat them):\n" + prior
	}
	return []ChatMessage{
		{Role: "system", Content: p.systemFor(
			"You are the fire stage emitting EXACTLY ONE execution-step atom of the nail (step " + atom.ID + "). " +
				"Produce only THIS step's content: a numbered execution step in plain language that performs exactly the single declared atomic action, advances its one state transition, stays in its one cognitive facet, and is checkable by its acceptance. " +
				"Write the step's PROCEDURE (what an agent does in this step); leave any source citation for the assembly stage. Do NOT emit other sections, do NOT restate other steps, do NOT surface theory symbols in the step text. Output the step's markdown only. phase=fire")},
		{Role: "user", Content: user},
	}
}

func (p *Pipeline) fireAssemblePrompt(r *run, spec, materials string, plan atomPlan, atomOut []string, critique string) []ChatMessage {
	var steps strings.Builder
	for i := range plan.Atoms {
		fmt.Fprintf(&steps, "%d. (atom %s · %s)\n%s\n\n", i+1, plan.Atoms[i].ID, plan.Atoms[i].Transition, atomOut[i])
	}
	user := "forge spec:\n" + spec + "\n\nmaterials:\n" + materials +
		"\n\nPRE-FORGED execution steps (forged atom-by-atom; use these VERBATIM and in order as the Execution Steps section, do NOT merge or rewrite):\n" + steps.String()
	if strings.TrimSpace(r.decompScope) != "" {
		user += "\n" + r.decompScope
	}
	if strings.TrimSpace(critique) != "" {
		user += "\n\naudit critique of the previous attempt (fix every item):\n" + critique
	}
	return []ChatMessage{
		{Role: "system", Content: p.systemFor(
			"You are the fire assemble stage: emit the COMPLETE nail as a multi-file package. The Execution Steps section of SKILL.md MUST be the PRE-FORGED steps supplied in the user message, verbatim and in order (they were forged atom-by-atom; never merge or rewrite them). Produce all OTHER required sections around them." +
				fireNailContract + firePackageContract + " phase=fire")},
		{Role: "user", Content: user},
	}
}
