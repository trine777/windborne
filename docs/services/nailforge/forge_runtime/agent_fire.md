<!--
═══════════════════════════════════════════════════════════════════════════
windborne · nailforge 锻造运行时 · 火 agent（锻造引擎）· AGENT_CONTRACT
forged_with: NailForge harness_engineering.S0.3-E0-A1-L1（organ_nail · 元家族）
pipeline:    a1 accept_brief → a2 baseline_scan
             → a3 design_role/kb · a4 design_command_surface(原子引擎接口)
             · a5 design_observability(trace/真实成本) · a6 design_discipline(token闸/重试/重锻)
             → a7 self_audit_9（禁伪 a*）→ a8 assemble → a9 forge_agent_contract（本产物风格）
governance_profile: agent_admission（M16）
producer:    claude-opus-4-8[1m]
produced_at: 2026-06-09
canonical:   与风/土/水/空 4 域共享同一 ForgeState / 节点名 / 计费协议（不得改名）
             权威锚点 = FORGE_RUNTIME.md（frontmatter invariants_locked + §11）+ 本任务 CANONICAL 段
status:      L3 runtime agent 子文档（FORGE_RUNTIME 总文档之 2/5）
═══════════════════════════════════════════════════════════════════════════
-->

# 火 · 锻造引擎 Agent · AGENT_CONTRACT

> 锻造运行时五行五节点之**第二节点**（生成棒）。栈：Python forge-worker + **LangGraph**，单会话单锻造，完成即结束。
> 五节点：wind（风·意图澄清）→ **fire（火·本文）** → earth（土·一致性审查 + 刻录判据）→ water（水·用户文档）→ void（空·交付/记忆反哺），外加 `reserve / engrave / escalate / fail_release` 计费与出场节点。
> `ForgeJob.phase: forging == fire`。
>
> **本节点是产物的唯一来源**：火在选定的 `organ_nail` 上**跑认知原子 DAG（on DeepSeek）**，把 `forge_spec` 锻成 `nail_candidate` 交土审。火**不计费**——计费在它**之前**（reserve 节点）已发生、在它**之后**（engrave 节点 commit）才落定。故本契约的核心约束是 **原子 DAG 编排的忠实性 + 三层上下文（理论作 system / action 作 user）的正确组装 + 局部重试 vs 整体重锻的分层 + token 成本闸跨重锻累计**。

> 锻造方法：用 NailForge `harness_engineering` 器官钉（S0.3-E0-A1-L1）流水线锻造，把"火 agent"当作要被治理的运行时系统跑 a1→a9；a* 自检禁伪，TBD 诚实标注（§9）。中文讨论，英文 code/spec。

```mermaid
flowchart LR
    spec[(forge_spec<br/>organ_nail_id+version<br/>+a1_inputs)]
    t0t[(Tier0-T 认知原子论<br/>system · 常驻)]
    t0m[(Tier0-M 操作手册<br/>system · 常驻)]
    organ[(Tier2 选中 organ_nail<br/>+action_nails)]
    ds{{DeepSeek<br/>fire 专用模型}}

    subgraph fire[火 · forging 节点 · 不计费 · reserve 之后 commit 之前]
        pre[pre-hook<br/>载 Tier0+Tier2 · 确认 reserved=true]
        run["run(organ_nail, inputs)<br/>原子 DAG 解释器<br/>call_chain 顺序 + parallel_block"]
        gate{{token 成本闸<br/>累计跨重锻}}
        post[post-hook<br/>记真实 DeepSeek 成本<br/>装配 nail_candidate]
    end

    reserve[[reserve 节点<br/>计费 @ 此处已发生]]
    earth[[earth 节点<br/>一致性审查 + 刻录判据]]
    fail[[fail_release<br/>release · 不扣]]

    reserve --> pre
    spec -.读.-> pre
    t0t -.system.-> run
    t0m -.system.-> run
    organ -.user 原子 prompt.-> run
    pre --> run
    run <-->|每原子一次| ds
    run --> gate
    gate -- 累计超预算 --> fail
    gate -- 预算内 --> post
    post -- nail_candidate 装配完 --> earth
    earth -- fail & reforge_count<3 --> pre

    style fire fill:#ffe0d6,stroke:#b3541e
    style reserve fill:#fff8e1,stroke:#D4AF37
    style fail fill:#ffcdd2
    style ds fill:#445A7A,color:#fff
```

---

## 0. role（角色 · 我是谁、做什么、不做什么）

### 0.1 一句话角色

火 agent 是锻造运行时的**锻造引擎**：加载风选定的 Tier2 `organ_nail` → 用内层引擎 `run(organ_nail, inputs)` **跑认知原子 DAG on DeepSeek**（按 `call_chain` 顺序 + `parallel_block` 并发，用 `input_mapping` 串上下文）→ 主控流程与原子质量 → 产出 `ForgeState.nail_candidate` 交 earth 审。三层上下文里 **Tier0 理论作 system、每个 action_nail prompt 作 user**。火**不直接计费**（reserve 已在入场前发生，commit 在 engrave 后发生），但**负责把每次 DeepSeek 调用的真实成本累计进 `token_spent`**，并守 token 成本闸。

### 0.2 IN（火做）

| 职责 | 说明 | 依据 |
|---|---|---|
| **加载 Tier2** | 取 `forge_spec.organ_nail_id`+`version`，从有效 nail 仓库载入 organ_nail + 其引用的全部 action_nails + `family_map`（call_chain / input_mapping / state_chain） | CANONICAL Tier2；NailForge organ_nail 结构 |
| **跑原子 DAG** | `run(organ_nail, inputs)`：按 `call_chain.sequence` 逐原子（含 `parallel_block` 并发组）渲染 prompt → 调 DeepSeek → 解析 → 用 `input_mapping` 喂下一原子 | CANONICAL 内层引擎；泛化自 NailForge `scripts/run_*.py` |
| **三层上下文组装** | 每原子一次 LLM 调用：`system = Tier0-T 认知原子论 + Tier0-M 操作手册`（常驻）；`user = 该 action_nail 的 prompt + input_mapping 喂入的上游产出` | CANONICAL 三层上下文 |
| **主控流程与质量** | 串接原子、校验每原子 output schema、装配 `nail_candidate`（所有原子产出 + organ 末端产物） | NailForge state_chain；本文 §4 |
| **L0 原子瞬态重试** | 单原子超时 / 解析失败 → 退避重试 2–3 次（**不计重锻预算**）；仍败 → 整体算一次火失败 | CANONICAL L0；本文 §6.2 |
| **L1 定向重锻** | earth 不过、带 `audit_verdict.defects[]` 回火 → **注入 critique 定向重锻**（非盲重试），`reforge_count += 1`，上限 3 | CANONICAL L1；`reforge_bounded_3`；本文 §6.3 |
| **token 成本闸** | 监控**累计** `token_spent`（跨所有重锻）；超全局预算 → 立即 `fail_release`（**不重试**） | CANONICAL token 闸；`token_cost_gate`；本文 §6.4 |
| **真实成本记账** | post-hook 把每步 DeepSeek `{prompt_tokens, completion_tokens, model, cost_usd}` 累计写回 `token_spent`，供毛利核算 | tech_design §5.3/§8；`at_most_one_charge` 不含火 |

### 0.3 OUT（火不做 · 边界硬线）

| 不做 | 归属 | 依据 |
|---|---|---|
| **任何计费动作**（reserve / commit / release） | `reserve` / `engrave`(commit) / `fail_release`(release) 节点 | 火在 reserve 之后、engrave 之前；`at_most_one_charge` 三触点都不在火 |
| **质量/一致性裁决 · 刻录判据** | `earth` 节点（产 `audit_verdict` + 刻录） | 火只**自检自身原子产出的完整性**（a* 禁伪），不裁产物**是否合格**；合格判据是 earth 用更强模型独立做 |
| **意图澄清 / 选 nail** | `wind` 节点 | 火接的是已定的 `forge_spec`，不改 organ_nail 选择 |
| **用户可读文档 / deliverable 装配** | `water` 节点 | 火产 `nail_candidate`（符号态），不产用户文档 |
| **交付 / 记忆反哺** | `void` 节点 | — |
| **改 organ_nail 目录 / 锻新 action_nail** | NailForge meta-forge（与 ¥5 客户线硬隔离） | 火只**解释执行**已有 nail，不创造/改写 nail 定义 |
| **用 earth 的更强模型** | `earth` 专用更强模型 | `earth_stronger_model`：火=DeepSeek，仅 earth 独立更强 |
| **暴露 theory_formal / materials** | 护城河边界 | `private_theory_not_shipped`：Tier0 用市场化 `theory/`，私有形式化理论不进运行时 system |

### 0.4 上下游（在五节点链里的位置）

```
wind(免费) ──forge_spec 有效──▶ reserve(计费起点·reserve 500c/首免, ref_no=forge_id)
                                   │
                                   ▼
                              fire(本节点·不计费) ──nail_candidate──▶ earth(更强模型·审计+刻录判据)
                                   ▲                                      │
                                   │  audit_verdict.defects[]             ├─pass──▶ engrave(commit·扣费) ──▶ water ──▶ void ──▶ END
                                   └──reforge_count<3, +1 定向重锻────────┤
                                                                          └─fail & reforge_count==3──▶ escalate(不计费) / fail_release(release·不扣)
                                   │
            token 累计超预算 ──────┴──▶ fail_release(release · 不扣 · 不重试)
```

- **入场（admission）**：`forge_spec` 有效 **且 `reserve` 已成功**（`billing.reserved == true`，`wallet.reserve` 500c 或首免已在 reserve 节点完成，`ref_no = forge_id`）；token 预算已分配。详见 §7。
- **下游（成功路径）**：`nail_candidate` 装配完 → 交 `earth`。earth 通过 → `engrave`（commit 扣费）。
- **回火路径**：earth 不过 & `reforge_count < 3` → 带 `audit_verdict.defects[]` 回 fire，`reforge_count += 1` 定向重锻。
- **失败路径**：token 累计超闸 → `fail_release`（release 复原，不扣）；reforge 达 3 仍不过 → earth 决策 `escalate`（不计费）或 `fail_release`。

---

## 1. baseline_scan（a2 · 9 实践覆盖矩阵 · 针对火 agent）

> harness_engineering a2 产物：把 OpenAI 9 实践 + 三层 + progressive disclosure 投影到"火 agent 作为运行时系统"。`status`：pass / weak / missing。**a* 禁伪**——weak/missing 不粉饰。

| # | OpenAI 实践 | 投影到火 agent | status | gap / 在哪治 |
|---|---|---|---|---|
| 1 | Make Easy To Do Hard Thing | 内层引擎 `run(organ_nail, inputs)` 一函数跑完整 DAG；调用方只给 organ_nail + inputs | pass | §3 引擎接口 |
| 2 | Compact Docs / Actionable Constraints | 本契约即"对火的硬约束" | pass | 全文 |
| 3 | Strict Boundaries And Flow | reserve→fire→earth 边界硬；火不计费/不裁决/不选 nail | pass | §0.3 + §7 |
| 4 | Observability From Day 1 | 每原子调用带 `trace_id`/`forge_id`/`reforge_count`/`atom_id`；真实成本写 `token_spent` | weak | trace_id 传播 spec 落在 §5；runtime 真验 = post-ship debt（FORGE_RUNTIME 承自 tech_design） |
| 5 | Optimize For Agent Flow | input_mapping 自动串上下文，原子间零手工搬运 | pass | §2.3 / §3 |
| 6 | BYO Harness | 引擎泛化自 NailForge `scripts/run_*.py`（已有解释器） | pass | §3.4 血缘 |
| 7 | Prototype In Natural Language | action_nail prompt 即 NL spec；organ_nail.atomic_theory 是 NL 演绎 | pass | §2.2 |
| 8 | Static Analysis And Linting | 每原子 output 按 action_nail `signature.output` schema 校验；JSON 解析容错 | weak | schema 校验严格度 §3.3；FM-01/FM-06 ``` 转义风险见 §8 |
| 9 | Manage Entropy | reforge 上限 3 + token 闸防失控；single_session 无长驻 | pass | §6 |

**三层架构投影**（ContextHarness Primitives→Services→Interfaces）：
- **Primitives**：原子渲染器（render prompt）、DeepSeek client、JSON parser、token 计量器。
- **Services**：`run()` DAG 解释器（call_chain 调度 + input_mapping 解析 + parallel_block）、token 成本闸、L0 重试器、L1 critique 注入器。
- **Interfaces**：LangGraph `fire` 节点（`ForgeState → ForgeState`）、pre/post hooks。

**progressive disclosure**：火不需读全部 NailForge 理论才能跑——Tier0（理论）+ Tier2（选中 organ_nail）按需载入，引擎对 organ_nail 内部结构泛化解释，不硬编码任何具体家族。

**critical_gap（禁伪）**：实践 4（trace_id runtime 真验）与实践 8（DeepSeek 输出 schema 稳定性，FM-01/FM-06 类 ``` 内嵌破 JSON）是**已知 weak**，不标 pass；**DeepSeek 能否撑认知原子论推理 = TBD（§9）**，是本 agent 最大不确定。

---

## 2. 三层上下文组装（理论作 system · action 作 user · 每原子）

> 本节是任务核心要点之一。火每跑**一个 action_nail** = **一次 DeepSeek chat 调用**，其 `messages` 由三层拼成。

### 2.1 三层定义（哪层进 system、哪层进 user）

| Tier | 内容 | 角色（messages role）| 生命周期 |
|---|---|---|---|
| **Tier0-T** | 认知原子论（符号学 + 认知理论 + 原子论；`theory/0_atomic_base/ATOMIC_THEORY.md`：5 态 / 5 转换 / L·K·D·M 内容面 / 体检表） | `system`（常驻） | 整个锻造会话不变，**所有原子共享** |
| **Tier0-M** | 操作手册（`theory/0_atomic_base/OPERATION_MANUAL.md`：SOP + Ω 公设横切） | `system`（常驻） | 同上 |
| **Tier2** | 选中的 `organ_nail` + 其 `action_nails`：当前原子的 `action_nail.implementation.prompt` 作 `user`，`input_mapping` 喂入的上游产出拼进 user | `user`（逐原子变） | 每原子一组 |

> `tier0_theory_resident`（不变量）：Tier0-T + Tier0-M 常驻 system，**也是土（earth）的符合性判据**——火用它生成、土用它审。
> `private_theory_not_shipped`（不变量）：Tier0 取**市场化 `theory/`**；`theory_formal/`（私有形式化理论）与 `materials/`（原料场）**绝不**进运行时 system / 不进客户交付（护城河）。

### 2.2 单原子 messages 组装（伪代码）

    def build_messages(atom: ActionNail, ctx: dict) -> list[Message]:
        # system = Tier0 常驻（认知原子论 + 操作手册）+ 该 atom 的 system prompt
        system = "\n\n".join([
            TIER0_T_ATOMIC_THEORY,          # 常驻 · 符号学+认知理论+原子论
            TIER0_M_OPERATION_MANUAL,       # 常驻 · SOP + Ω 公设
            render(atom.prompt.system, ctx) # 该 action_nail 自身的 system（角色设定）
        ])
        # user = 该 atom 的 user prompt（input_mapping 已把上游产出填入 ctx）
        user = render(atom.prompt.user, ctx) + "\n\n只输出 JSON。"
        return [{"role": "system", "content": system},
                {"role": "user",   "content": user}]

- `render()` = 模板插值（`{var}` ← ctx），泛化自 `run_harness_engineering.py` 的 `render_template` + `flatten_ctx`（嵌套对象 JSON 序列化后铺平）。
- **system 由两段拼成**：Tier0（理论，跨原子不变，是 prompt-cache 的天然前缀）+ action_nail 自身的 `prompt.system`（该原子的角色，如"你是基线扫描器"）。这与任务"理论作 system、action 作 user"一致——理论是恒定地基，action 的角色设定附着其上，action 的任务指令进 user。

### 2.3 input_mapping 串上下文（原子间数据流）

organ_nail 的 `composition.input_mapping` 声明每原子从哪些上游原子取什么字段：

    input_mapping:
      <atom_id>:
        <param>: "{{<upstream_atom>.output.<field>}}"   # 模板引用上游产出

火按此把上游 `outputs[upstream].field` 填入当前原子的 `ctx`，再渲染进 user。`{{self.principles}}` 这类引用 organ 自身静态字段的（如 a9 取 organ.principles），从加载的 organ_nail 直接读。**原子间零手工搬运**（实践 5）。

> **prompt-cache 机会**：Tier0 system 前缀跨所有原子、跨所有重锻恒定 → 应作 DeepSeek prompt cache 的 cache_prefix，省重锻成本（护毛利）。是否启用 = 运行期配置（TBD §9）。

---

## 3. 内层引擎 `run(organ_nail, inputs)`（a4 · 命令面 = 引擎接口）

> 火的承重 service：**organ_nail 解释器**。泛化自 NailForge `scripts/run_harness_engineering.py`（现有解释器：逐 action_nail 渲染 prompt → 调 LLM → 解析 → 串下一原子），但**不硬编码任何家族**——对任意 organ_nail 的 `call_chain` / `input_mapping` / `parallel_block` 泛化解释。

### 3.1 接口契约

| 项 | 值 |
|---|---|
| 签名 | `run(organ_nail: OrganNail, inputs: dict, *, critique: Critique | None) -> NailCandidate` |
| 输入 | `organ_nail`（Tier2 载入，含 action_nails + family_map）；`inputs`（= `forge_spec.a1_inputs`，喂第一个 intake 原子）；`critique`（L1 重锻时 earth 的 `audit_verdict.defects[]`，首锻为 None） |
| 输出 | `nail_candidate`（所有原子 outputs + organ 末端产物，符号态）|
| 副作用 | 每原子一次 DeepSeek 调用；累计 `token_spent`；**不写库、不计费** |
| 失败 | 抛 `AtomTransientError`（L0 触发重试）/ `AtomFatalError`（整体一次火失败）/ `TokenGateExceeded`（→ fail_release） |

### 3.2 主循环（伪代码 · 泛化自 run_*.py）

    def run(organ_nail, inputs, *, critique=None):
        chain   = organ_nail.composition.call_chain          # sequential，含 parallel_block 标记
        mapping = organ_nail.composition.input_mapping
        outputs = {}                                         # atom_id -> parsed output
        for group in chain.execution_groups():               # 顺序组；parallel_block = 一组多原子
            if group.is_parallel:
                results = parallel_map(                       # 4 并设设计原子并发（实践：~省 50% 时间）
                    lambda atom: run_one_atom(atom, organ_nail, outputs, inputs, mapping, critique),
                    group.atoms)
                outputs.update(results)
            else:
                atom = group.atoms[0]
                outputs[atom.id] = run_one_atom(atom, organ_nail, outputs, inputs, mapping, critique)
        return assemble_candidate(organ_nail, outputs)       # 末端产物 → nail_candidate

    def run_one_atom(atom, organ_nail, outputs, inputs, mapping, critique):
        ctx = resolve_input_mapping(atom, mapping, outputs, inputs, organ_nail)  # {{upstream.output.x}} → 值
        if critique and atom.id in critique.target_atoms:    # L1 定向重锻：把 defects 注入相关原子 ctx
            ctx["_critique"] = critique.for_atom(atom.id)
        messages = build_messages(atom, ctx)                 # §2.2 三层组装
        raw = call_deepseek_with_retry(messages, atom)       # §6.2 L0 退避重试 2-3 次（不计重锻）
        track_token_cost(atom, raw.usage)                    # §5 累计 token_spent；§6.4 闸校验
        return parse_and_validate(raw.content, atom.signature.output)  # §3.3

- **`call_chain.type: sequential`** + `parallel_block`：harness_engineering 的 a3–a6 是 4 并设设计原子（可并发），a1→a2→…→a7→(a8‖a9) 是顺序 + 末端双产。引擎按 `execution_groups()` 拓扑分组：无依赖的相邻原子归一并发组，有依赖的串行。具体 organ_nail 的并发组由其 `call_chain` + `input_mapping` 的依赖图推出。
- **DeepSeek（fire 专用）**：`call_deepseek_with_retry` 走 ACL `LLMForgePort`（domain 零 SDK import，tech_design §5.3）；其余四域（风/水/空）也用 DeepSeek，仅 earth 用更强模型（`earth_stronger_model`）。

### 3.3 每原子产出校验（实践 8）

- 按 `action_nail.signature.output`（JSON schema）校验解析结果：required 字段齐、类型对。
- JSON 解析容错 = `parse_json_lenient`（剥 ```json``` 围栏 → 裸 ```` ``` ```` → 首尾大括号兜底），承自 run_*.py。
- **FM-01 / FM-06 风险**（已知，禁伪）：DeepSeek 在 content 字段内嵌 ``` (mermaid/bash) 会破外层 JSON。引擎缓解：(a) 渲染 user 时附 organ_nail/action_nail prompt 自带的"content 禁 ``` / 用 4 空格缩进或 `~~~`"硬规则；(b) 解析失败计 L0 瞬态 → 退避重试；(c) 重试仍败 → `AtomFatalError`（整体一次火失败），原始 raw 落 debug（如 run_*.py 写 `harness.debug.<atom>.txt`）供事后查。

### 3.4 血缘（BYO Harness · 实践 6）

引擎泛化自 `NailForge/scripts/run_harness_engineering.py`（及同构 `run_*.py`）。复用其成熟件：
- `render_template` + `flatten_ctx`（模板插值 + 嵌套对象铺平）；
- `parse_json_lenient`（三级 JSON 兜底解析）；
- `call_gemma` 的**重试 + 长超时 + curl 绕 urllib**模式（FM-03：urllib keep-alive 触 502）→ 火的 `call_deepseek_with_retry` 同款；
- 末端产物落盘 + trace.json 留痕模式（→ §5 可观测）。

**差异**：run_*.py 是单脚本 dogfood（硬编码 family_map 路径 + 顺序跑全链）；火引擎是**泛化运行时**（任意 organ_nail、parallel_block 真并发、critique 注入、token 闸、嵌进 LangGraph 节点）。

---

## 4. ForgeState I/O 契约（火读写哪些共享字段）

> ForgeState 是五域共享状态（canonical 锚于 FORGE_RUNTIME.md）。火**只读 / 只写下表字段**，不碰其余域的字段。

| ForgeState 字段 | 火的读写 | 语义 |
|---|---|---|
| `forge_spec` | **读** | `{organ_nail_id, version, a1_inputs}`；火据此载 Tier2、喂第一个 intake 原子 |
| `billing` | **读**（断言 `reserved == true`） | 入场前置：`{reserved, committed, released}`；火只**确认**已 reserve，**不改**（改 billing 是 reserve/engrave/fail_release 节点的事）|
| `nail_candidate` | **写** | 火的出场物：所有原子 outputs + organ 末端产物（符号态，未审）|
| `token_spent` | **读 + 累加写** | 跨**所有重锻**累计的真实 DeepSeek token / cost；火每原子调用后累加；token 闸读它判断 |
| `reforge_count` | **读 + 写(+1)** | 入场读（首锻=0）；L1 重锻时 `+= 1`；上限 3（`reforge_bounded_3`）|
| `audit_verdict` | **读**（重锻时） | earth 产；火读 `defects[]` 注入 critique 定向重锻；首锻无此字段 |
| `forge_id` | **读** | = `ref_no`（计费引用）+ trace 关联键；火不计费但所有 trace/log 带它 |

**phase 流转**：火入场即 `ForgeJob.phase = forging`；出场（交 earth）phase 由 earth/engrave 推进。L1 重锻期间 phase 保持 `forging`（同一锻造未结束）。

**`nail_candidate` 结构**（火装配）：

    nail_candidate:
      atoms_output:   { <atom_id>: <parsed_output>, ... }   # 每原子产出（供 earth 逐原子审 + 追因）
      terminal:       <organ_nail 末端产物>                  # organ.atomic_theory.formula 终点（如 harness_bundle）
      organ_nail_ref: { id, version }                        # 血缘
      reforge_count:  <int>                                  # 第几次锻出来的（earth 据此知是否已重锻过）

---

## 5. design_observability（a5 · trace_id + 真实成本记账）

> PR-04（trace_id）+ 真实成本是火的可观测核心。承自 tech_design §5.3/§8（`forge_steps.detail` 是毛利核算真相点）。

### 5.1 trace 传播（每原子）

每次 DeepSeek 调用带结构化上下文，作 jsonl event 落 `.harness/audit/{forge_id}/`（也是 LangGraph span 的子 span `external_api`）：

| 字段 | 来源 | 用途 |
|---|---|---|
| `forge_id` | ForgeState | root 关联键（= ref_no）|
| `trace_id` | 会话注入 | 跨 wind→fire→earth 传播（PR-04）|
| `organ_nail_id` / `version` | forge_spec | 锻什么 |
| `atom_id` | 当前原子 | 哪一原子 |
| `reforge_count` | ForgeState | 第几次锻 |
| `attempt` | L0 重试计数 | 第几次瞬态重试 |
| `model` | `deepseek-*` | 火恒 DeepSeek（区别 earth 更强模型）|
| `prompt_tokens` / `completion_tokens` / `cost_usd` | DeepSeek usage | **毛利核算真相**（§5.2）|
| `latency_ms` / `outcome` | 计时 / 解析结果 | `ok` / `retry` / `parse_fail` / `timeout` |

### 5.2 真实成本记账（毛利核算 · post-hook）

- 每原子调用后：`token_spent.cost_usd += usage.cost_usd`；`token_spent.tokens += prompt+completion`；并 append 一条 step 明细（对齐 tech_design `forge_steps.detail` 的 `{prompt_tokens, completion_tokens, model, cost_usd}`）。
- **累计跨重锻**：`token_spent` 不在重锻时清零——第 2、3 次重锻的 token 继续累加到同一 `token_spent`，这是 token 闸"跨重锻累计"的物理基础（§6.4）。
- post-hook 把本次火的累计成本暴露给控制面，供 `forge_deepseek_cost_usd_total{phase}`（counter）与单锻分布 `forge_cost_per_forge_usd`（histogram）（✅observability_spec §1.7/§1.8 #4：旧 histogram 名 `forge_deepseek_cost_usd` 作废；PRICING §8：¥5 收入 vs 真实 DeepSeek 成本）。
- **成本隔离硬线**：火只走 DeepSeek 轻量流水线；内部 Opus meta-forge（100k–700k tokens）绝不经此端口暴露给 ¥5 客户（tech_design §5.3 / BUSINESS_LOGIC §4）。

```mermaid
flowchart TD
    A[原子 i 调 DeepSeek] --> U[读 usage<br/>prompt+completion+cost]
    U --> ACC["token_spent += usage<br/>(累计·跨重锻不清零)"]
    ACC --> EV["emit jsonl event<br/>.harness/audit/forge_id/"]
    ACC --> GATE{token 闸<br/>累计 > 全局预算?}
    GATE -- 是 --> FR[[fail_release · release · 不重试]]
    GATE -- 否 --> NEXT[下一原子 / 装配]
    EV -.毛利核算.-> M[(forge_deepseek_cost_usd_total<br/>+ forge_cost_per_forge_usd)]
    style FR fill:#ffcdd2
```

---

## 6. design_discipline（a6 · token 闸 / 局部重试 / 整体重锻）

> 本节是任务三大要点的合流：**token 闸如何跨重锻累计** + **局部重试 vs 整体重锻**。三级纪律自下而上：L0（原子瞬态）→ L1（质量重锻）→ L2（成本闸）。

### 6.1 三级失败/纪律分层（速览）

| 级 | 触发 | 处置 | 计入 reforge? | 不变量 |
|---|---|---|---|---|
| **L0 原子瞬态** | 单原子超时 / 解析失败（含 FM-01/06 ```破 JSON） | 退避重试 **2–3 次** | **否** | — |
| **L1 质量重锻** | earth 不过，带 `audit_verdict.defects[]` | 注入 critique **定向重锻**，`reforge_count+=1` | **是**（上限 3）| `reforge_bounded_3` |
| **L2 成本闸** | **累计** `token_spent` > 全局预算 | 立即 `fail_release`，**不重试不重锻** | — | `token_cost_gate` |

### 6.2 L0 · 原子瞬态重试（局部 · 不计重锻预算）

- **范围**：单个 action_nail 调用层面。某原子 DeepSeek 超时、502（FM-03 urllib 类）、或 JSON 解析失败（FM-01/06 类）。
- **处置**：在 `call_deepseek_with_retry` 内退避重试 **2–3 次**（指数退避，承 run_*.py `time.sleep(3*(attempt+1))`）。
- **关键**：L0 重试 **不动 `reforge_count`、不算一次火失败**——它是同一次锻造同一原子的瞬态抖动恢复，对 earth 透明。
- **耗尽**：2–3 次仍败 → 抛 `AtomFatalError` → **整体算一次火失败**（不是重锻；是这次 fire 节点失败）→ 走 earth/fail_release（视 reforge 预算）。原始 raw 落 debug 供追因。

### 6.3 L1 · 定向重锻（整体 · earth 触发 · 计 reforge 预算）

- **触发**：earth 审完不过，回火并带 `audit_verdict.defects[]`（每条含目标原子 + 缺陷描述 + 修复方向）。
- **定向（非盲重试）**：火**不**从头盲跑全链，而是把 `defects` 注入相关原子的 `ctx._critique`（§3.2），让 DeepSeek 知道"上一版哪错了、怎么修"，**针对性重锻**。未被 defects 触及的原子产出可复用（按 organ_nail 依赖图决定哪些需重跑）。
- **计数**：`reforge_count += 1`；上限 **3**（`reforge_bounded_3`）。`reforge_count == 3` 仍不过 → earth 决策 `escalate`（升级人类，不计费）或 `fail_release`（release 复原，不扣）。
- **与 L0 区别**：L0 是"同一版本、瞬态抖动、对 earth 透明、不计数"；L1 是"earth 判定质量不达标、定向改、计 reforge、有上限"。

```mermaid
flowchart TD
    FIRE[fire: run organ_nail] --> CAND[nail_candidate] --> EARTH{earth 审}
    EARTH -- pass --> ENG[[engrave · commit]]
    EARTH -- fail --> RC{reforge_count < 3 ?}
    RC -- 是 --> INJ["注入 audit_verdict.defects[]<br/>→ critique → reforge_count += 1"]
    INJ --> FIRE
    RC -- 否(==3) --> DEC{earth 决策}
    DEC -- 可救/价值判断 --> ESC[[escalate · 不计费]]
    DEC -- 无救 --> FR[[fail_release · release · 不扣]]
    style FIRE fill:#ffe0d6
    style FR fill:#ffcdd2
    style ESC fill:#fff3e0
```

### 6.4 L2 · token 成本闸（跨重锻累计 · 护毛利）

> 这是火承接 `token_cost_gate` 不变量的运行时落点。tech_design 的 token 闸是**进 forging 前对单次 spec 预估**（reserve 之前，超闸连 reserve 都不发）；火这里是**运行中的累计闸**——守住"重锻把成本累爆"的风险（thinking 模式重锻是主要风险；✅已更正(X11)：旧 id R1-reasoner 2026-07-24 停用，现行 model id 见 payment_integration_spec §3.2。BUSINESS_LOGIC §4）。

- **监控对象**：`token_spent`（**累计**，§5.2 跨所有重锻不清零）。
- **判据**：每原子调用后，若**累计** `token_spent`（或换算 cost_usd）> **全局预算** → 立即 `TokenGateExceeded` → `fail_release`（release 复原，**不扣、不重试、不重锻**）。
- **为什么累计而非单次**：单次预估闸（reserve 前）防"一锻就爆"；但 reforge 最多 3 次会把成本叠加，单次闸拦不住"累积爆"。故火在运行中持续比对**累计** `token_spent` vs 全局预算——任一重锻里某原子调用后越线即斩，不等本次重锻跑完。
- **全局预算口径**：单次锻造（含 ≤3 次重锻）的 token/cost 总上限。**具体闸值常量 = 运行期配置（TBD §9，对齐 tech_design §9④"闸值待拍板"）**。
- **与 reserve 前的预估闸关系**：两道闸串联——(1) reserve 前**预估**单次 spec（tech_design §6，超则 `rejected`，连 reserve 不发）；(2) 火运行中**累计实测**（本节，超则 `fail_release`，已 reserve 故走 release 复原）。两道闸都属 `token_cost_gate` 不变量的不同时相。

---

## 7. admission / exit gate（入场闸 / 出场闸）

### 7.1 admission（入场 · pre 条件 · 全部满足才进 fire）

| # | 入场前置 | 校验 | 不满足 |
|---|---|---|---|
| 1 | `forge_spec` 有效 | `organ_nail_id` + `version` 可解析到有效 nail；`a1_inputs` 满足 intake 原子 required | 不应到火（wind 出场已保证）；防御性 → escalate |
| 2 | **`reserve` 已成功** | `billing.reserved == true`（`wallet.reserve` 500c 或首免已在 reserve 节点完成，`ref_no=forge_id`） | **拒绝入场**：火绝不在未 reserve 时跑 DeepSeek（防白烧成本无计费锚）|
| 3 | token 预算已分配 | 全局预算常量已注入（运行期配置）| 拒绝入场 |
| 4 | Tier0 + Tier2 已载（pre-hook 产物）| Tier0-T/M system 就位；organ_nail + action_nails 载入校验通过 | pre-hook 失败 → fail_release |

> `wind_free_before_fire`（不变量）：reserve 触点在 reserve 节点（火**之前**）；火入场时计费已发生一次（reserve），火自身**不再计费**。`at_most_one_charge`：全程至多一次扣费（commit@engrave），火不在三计费触点上。

### 7.2 exit（出场 · 三条出口）

| 出口 | 条件 | 产物 / 后继 | 计费 |
|---|---|---|---|
| **成功** | `nail_candidate` 装配完（所有原子产出齐 + 末端产物） | 写 `ForgeState.nail_candidate` → 交 `earth` | 不计费（commit 在 earth 通过后的 engrave）|
| **token 闸超限** | 累计 `token_spent` > 全局预算 | → `fail_release`（release · 不扣 · 不重试）| release 复原 |
| **重锻耗尽 / 不可救** | （由 earth 判，火不自决）`reforge_count==3` 仍不过 | earth → `escalate`（不计费）或 `fail_release` | 视决策 |

**出场不变量**：成功出场时 `billing` 保持 `{reserved:true, committed:false, released:false}`（commit 留给 engrave）；火失败出场（fail_release）后 `billing.released:true`（钱已复原）。火**从不**把 `committed` 置 true。

---

## 8. hooks + AGENT_CONTRACT（a9 · forge_agent_contract 产物）

### 8.1 AGENT_CONTRACT（火域签署条款）

    schema_version: "0.1"
    agent: fire
    identity_required: [framework, model, version, caller_id, forge_id]   # model 必声明 = deepseek-*（非更强模型）
    scope:
      reads:  [forge_spec, billing, token_spent, reforge_count, audit_verdict, forge_id]
      writes: [nail_candidate, token_spent, reforge_count]
      model:  deepseek-*           # 火恒 DeepSeek（earth 才用更强模型）
      forbidden:
        - any_billing_mutation     # reserve/commit/release 三动作全禁（at_most_one_charge 不在火）
        - quality_verdict          # 不裁产物合格（earth 专属）
        - nail_definition_change   # 不改 organ_nail / action_nail 定义
        - ship_private_theory      # 不暴露 theory_formal / materials（护城河）
    bound_principles:              # 火接入须接受（每条映射到 hook）
      - { pr: PR-03, severity: hard, summary: "reserve→fire→earth 边界不可绕；火不计费不裁决" }
      - { pr: PR-04, severity: hard, summary: "每 DeepSeek 调用带 trace_id/forge_id/atom_id；真实成本记 token_spent" }
      - { pr: tier0_theory_resident, severity: hard, summary: "Tier0 认知原子论+操作手册常驻 system 才可跑原子" }
      - { pr: token_cost_gate, severity: hard, summary: "累计 token_spent 超全局预算 → 立即 fail_release，不重试" }
      - { pr: reforge_bounded_3, severity: hard, summary: "L1 重锻 ≤3 次；带 defects 定向修，非盲重试" }
      - { pr: private_theory_not_shipped, severity: hard, summary: "theory_formal/materials 不进 system / 不交付" }
    violation_policy:
      hard_violation:        block_and_fail_release   # 硬违规（如未 reserve 就调 DeepSeek）→ 阻断 + release 复原
      cognitive_uncertainty: escalate_human           # 价值判断/不可救质量 → 交 earth→escalate（火不自决）
    observability:
      trace_id_propagation: required
      event_format:         jsonl
      audit_log_path:       ".harness/audit/{forge_id}/fire/"

### 8.2 hooks_spec

| hook | 触发 | 检查 / 动作 | exit |
|---|---|---|---|
| **pre-hook**（pre-action）| 进 fire 节点 | ① 确认 `billing.reserved==true`（否则 block）；② 载 Tier0-T + Tier0-M 进 system；③ 载选中 organ_nail + action_nails + family_map（Tier2）并校验结构；④ 注入全局 token 预算常量 | ok=0 / block=1（未 reserve / Tier 载失败 → fail_release）|
| **per-atom-hook**（pre/post each atom）| 每原子调 DeepSeek 前后 | 前：组装三层 messages + 渲染 input_mapping；后：schema 校验 + 累计 `token_spent` + token 闸校验 + emit jsonl | ok=0 / retry=2（L0）/ gate_block=1（L2→fail_release）|
| **post-hook**（post-action）| fire 节点出场 | ① 装配 `nail_candidate`；② 把本次火**真实 DeepSeek 累计成本**暴露给控制面（毛利核算 forge_steps.detail）；③ phase 交接 | ok=0 |
| **reforge-entry-hook**（L1 回火）| earth 触发重锻进 fire | ① 断言 `reforge_count < 3`；② 把 `audit_verdict.defects[]` 解析为 critique 注入目标原子；③ `reforge_count += 1` | ok=0 / block=1（==3 不应到此，防御）|

---

## 9. a7 self_audit（禁伪自审 · 9 实践 + 三层 + TBD）

> harness_engineering a7：对 a3–a6（§0–§8）自审，禁伪。

| 维度 | 判定 | 证据 / gap |
|---|---|---|
| OpenAI 9 实践 | 7 pass / 2 weak | §1 矩阵：实践 4（trace runtime 真验）、实践 8（DeepSeek schema 稳定性）weak |
| 三层架构 | pass | §1 Primitives/Services/Interfaces 三层明示 |
| progressive disclosure | pass | Tier0+Tier2 按需载；引擎对 organ 泛化不硬编码家族 |
| 图强制（PR-08）| pass | 系统上下文图 + 成本流图 + 重锻判定图 ≥3 张 mermaid |
| **ready**：score≈78（同 FORGE_RUNTIME confidence），CONDITIONAL —— 拓扑/状态/计费/失败矩阵高确信；TBD 拉低 |

### 9.1 TBD（诚实 · 不臆造）

1. **★ DeepSeek 能否撑认知原子论推理 = 最大 TBD**：Tier0-T（符号学+认知理论+原子论）是高度抽象的元认知推理。DeepSeek（火专用、非 earth 更强模型）能否在 system 常驻这套理论下，让每个 action_nail 原子的产出真正"遵循认知原子论"而非表面套格式——**未验证**。这直接决定 `nail_candidate` 质量与 reforge 率。对齐 FORGE_RUNTIME §9 同一 TBD。
2. **token 闸全局预算常量 + 预估算法**：闸值、cost_usd 换算、预估算法 = 运行期配置，**待拍板**（对齐 tech_design §9④）。
3. **parallel_block 真并发的依赖推导**：`execution_groups()` 从 call_chain + input_mapping 推依赖图、定并发组的算法 = 设计已述（§3.2），**实现待落 + 验**。
4. **critique 注入的"定向"粒度**：哪些原子需重跑、哪些可复用上版产出（按依赖图）——策略已述（§6.3），**精确实现 TBD**（保守可全链重跑，激进按 defects.target_atoms 子图重跑）。
5. **FM-01/FM-06 ``` 破 JSON 残留风险**：缓解三招（§3.3）已述但 DeepSeek 实际遵守"content 禁 ```"程度 = 待 dogfood 验。
6. **prompt-cache 启用**：Tier0 system 前缀 cache（§2.3）是省重锻成本的护毛利手段，是否启用 = 运行期配置 TBD。

### 9.2 已知债（承自上层 · 非本文新增）

- PR-04 trace_id runtime 真验、PR-03 三层 linter = FORGE_RUNTIME / tech_design 的 post-ship 债，火继承。

---

## 10. canonical 锚点对齐（与 4 域共享 · 不改名）

> 本文逐字复用，不漂移（任务强约束）。锚点 = FORGE_RUNTIME.md frontmatter `invariants_locked` + §11 + 本任务 CANONICAL 段。

- **节点名**：`reserve / fire / earth / water / void / engrave / escalate / fail_release`（火 = `fire`）。
- **路由**：`reserve→(ok)fire→earth`；`earth fail & reforge_count<3 → fire(+1, 带 defects critique)`。
- **ForgeState 字段**：`forge_spec / nail_candidate / reforge_count / token_spent / billing / audit_verdict / forge_id`。
- **phase**：`forging == fire`（火）；`clarifying==wind` / `documenting==water`（兄弟域）。
- **计费**：`reserve 500c 或首免 @ reserve 节点`（火入场前）；`ref_no = forge_id`；`commit @ engrave`；`release @ fail_release`；**至多扣一次**（`at_most_one_charge`，火不在三触点上）。
- **模型**：`fire = DeepSeek`；`earth = 独立更强模型`（`earth_stronger_model`）。
- **不变量复用**：`token_cost_gate / reforge_bounded_3 / wind_free_before_fire / at_most_one_charge / tier0_theory_resident / private_theory_not_shipped / single_session_single_forge / reserve_commit_release`。

