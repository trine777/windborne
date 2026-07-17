# 风(wind)升级为 Claude Code harness 内核 · 实现蓝图

> Tier-A 工程 spec(随代码同源)。决策轨迹在 box(`topic=wind-cc-harness`)指向本文。
> 关联:`forge_order_loop_spec`、`backend/internal/forgeworker/pipeline.go`、副记忆 nailforge box(warehouse/DAG)。

## 1. 目标与范围

把 forge 的**风(认知前半 = 解读意图→出钉清单→估积分→调粒度≤3→确认勾选)**从「Go 编排的单次 LLM 调用 + 散落节点」升级为**一个 Claude Code 代理循环(harness)做内核**。
- **只换风/规划环**;火(fire)/水/虚等**执行环仍是 Go + gates 不动**(与既有「整应用不上 CC、窄循环做执行」结论一致——风正是 harness 甜区)。
- 模型后端 = **DeepSeek 的 Anthropic 兼容端点**(`https://api.deepseek.com/anthropic/v1/messages`,deepseek-v4-pro,已验可直连),成本与现 production 一致。

## 2. 现状(被替换的点)

`pipeline.go:207` `windOut = p.llmPhase("wind",…,p.windPrompt(r))` —— 单次 chat/completions 调用。
其后是各自独立的 Go 节点:`retrieveMaterials` → `maybeClarify`(clarify 循环)→ `confirm` → `maybeDecompose`(粒度/分包)。这几步本质是**风 SOP 的多轮认知**,却拆成了无连贯 agent 状态的串行节点。

## 3. 目标架构

```
forge-worker(Go) ──HTTP /wind──▶ 风-agent 服务(Python · Claude Agent SDK 为内核)
  wind 节点不再 llmPhase                   │ system = 风 SOP
  传 intent + draft_id + account_ctx        │ tools  = 4 个(§5)
  收回 确认后的 nail manifest(§6)          │ backend= DeepSeek Anthropic 端点
                                            │ 多轮:意图→检索→出钉→clarify→估价→调粒度≤3→确认
  manifest 喂下游 fire/earth(Go+gates 不动)
```
- **风-agent**:独立 Python 服务(Claude Agent SDK / `claude` headless),与 forge-worker 同栈(compose 新增一个 service)。
- env:`ANTHROPIC_BASE_URL=https://api.deepseek.com/anthropic`、`ANTHROPIC_API_KEY=<deepseek key 池取一>`、`WIND_MODEL=deepseek-v4-pro`。

## 4. 风 SOP(system prompt 要点)

> 你是「风」——只解读与规划意图,**绝不产出钉本身**(那是火的事)。流程:
> ① 解读用户意图(读附件 draft);歧义→`clarify`(总轮数≤站主配置)。
> ② `retrieve_substance` 拉副记忆 warehouse/DAG + 物料场,据此**出钉清单**(每钉:标题/职责/依赖)。
> ③ `propose_nail_list` 给出清单 + **积分估算**(按 tier/包数,forge_order_loop_spec §13.4)。
> ④ 用户嫌粗/细 → `adjust_granularity` 重规划,**最多 3 次**。
> ⑤ 用户确认勾选 → 输出最终 manifest,结束。
> 纪律:不臆造物料;清单覆盖意图全部;粒度以「可独立交付的 SKILL 包」为单位。

## 5. Tools(接 nailforge-control internal API,读副记忆)

| tool | 作用 | 后端 |
|---|---|---|
| `retrieve_substance(query)` | 拉 warehouse/DAG + 物料场命中(风出钉的知识底座) | nailforge-control `/internal/materials/search` + DAG |
| `clarify(questions[])` | 向用户提问,暂停等答(≤配置轮数) | control `/internal/forge/{id}/clarify-request` |
| `propose_nail_list(packages[], credit_estimate)` | 出钉清单 + 积分估算供确认 | 写回 control(预扣前) |
| `adjust_granularity(direction, note)` | 重规划粒度,≤3 次(计数器内置) | 本地状态 + 重走 ②③ |

## 6. 输出契约(nail manifest,Go 消费)

```json
{
  "intent_resolved": "string",
  "packages": [{"title":"...", "responsibilities":["..."], "depends_on":["..."]}],
  "granularity_rounds_used": 0,
  "credit_estimate": {"units": 1, "credits": 500},
  "selected": ["package_title", "..."],
  "clarify_turns": [{"q":"...","a":"..."}]
}
```
= 现 `windOut` + decompose `packages` + confirm 选择的**合并结构化产物**,一次给齐,下游 fire 直接吃。

## 7. Go 集成

- `pipeline.go` 加 `windCCHarness(ctx, r)`:`WIND_CC_HARNESS=true` 时走 HTTP 调风-agent,否则保留 `llmPhase("wind")`(灰度开关 + 失败回退)。
- harness 路径下,`maybeClarify`/`confirm`/`maybeDecompose` 由 agent 内部多轮承担,Go 流水线在 wind 后直接拿 manifest 进 fire;**这三个 Go 节点保留作 flag-off 旧路 + harness 不可用兜底**。
- **gates 不变**:granularity/symbol/dag/conformance lint 仍在火后把关——harness 出的清单**不豁免任何 gate**(这正是当年 PoC「manual-conformant 但 auto-gate 不净」的兜底)。

## 8. 部署 / 灰度

- compose 新增 `wind-agent` service(Python);staging 先起,**金线 GL-2(真实锻造)在 flag-on 下必须全绿**才上正式。
- 灰度:`WIND_CC_HARNESS` 默认 off → staging A/B 对比(token/成本/钉清单质量/gate 通过率)→ 稳定再 prod on。
- 成本闸:风-agent 单次总 token 上限 + 超时 → 失败回退 legacy `llmPhase`,不阻断锻造。

## 9. 开放问题

- DeepSeek Anthropic 端点对**多工具循环 + 结构化输出**的稳定性(需 staging 实测一轮)。
- clarify 暂停态如何与现有 `forge.status=clarifying` + JetStream 重投对齐(复用 control 既有 clarify-turn 机制)。
- 风-agent 与 forge-worker 的鉴权(复用 `INTERNAL_TOKEN`)。
