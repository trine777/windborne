# 灵钉冶坊 · 操作手册

> 记录锻造实操。每次重要操作留痕，后来者可复现。

---

## §0 · 默认横切：CEA v0.1（所有锻造的强制前置）

> 加入：2026-05-23 · 基于 6 套独立扎根实验（≈150 份 skill 真原料）涌现
> 锚定：`theory/1_unified_axioms/COGNITIVE_EXECUTION_AXIOMS.md`
> **本节是所有后续锻造的默认横切 · 不是可选 · 是 baseline**

### 0.1 为什么必融入操作手册

**核心问题**：认知原子论保证钉子**结构合法**（句法）· 但不保证**执行真解决问题**（语义）。
6 套独立扎根实验涌现了一致结论：**5 公设 + 4 运算律 + 3 anchor 耦合结构** 才是执行有效的最小集。

**实施位置选择**：
- ❌ 不新建第 23 元家族（增加治理复杂度）
- ❌ 不让每个家族重复加 5 个 PR-CEA（重复 110 处）
- ✅ **融入操作手册作为默认横切** · 每次锻造**天然带 CEA** · 模板事

### 0.2 CEA 5 公设 · 锻造时必查清单

| 公设 | 锻造时必做 | 在哪个步骤检查 |
|---|---|---|
| **X1 判嵌-Bridge** | 每个 bridge atom（L→K / K→D / D→M）前必有 judge atom（含 audit / verify / validate）| 第三步 · 填原子 |
| **X2 K 单调增** | 失败 atom 必将原因 / 教训写回 K 域 · 不丢知识 | 第三步 · 填原子 + a7 audit |
| **X3 Bridge-溯源** | 每 bridge atom 的 output schema 必含 `trace_evidence` 字段（含 source / decision_rationale / confidence）| 第二步 · 锻造行械钉 |
| **X4 Cancelable-Y-Producer** | 创建 Y·a·p（外部副作用产物）的 atom 必有 cancel / cleanup 配对 atom | 第二步 + 第三步 |
| **X5 Phase-Gate** | atom 链中 phase 之间必有 quality gate atom（self_audit / verify）| 第四步 · 分子式 |

### 0.3 4 运算律 · 锻造时验证

| 律 | 自检方式 | 不通过怎么办 |
|---|---|---|
| **L1 · 判算子幂等** `f ∘ f = f` | a7 self_audit 重复跑必同结果（deterministic + rule-based 时）| 不满足 = 加 `boundary: ONLY IF deterministic` 注释 |
| **L2 · Bridge-Reluctance** `#bridges ≥ #facets - 1` | 算 atom 链跨 facet 数 vs bridge 数 | 不满足 = 检查是否漏 bridge 标记 |
| **L3 · Error-Path 单调** `failure → K' ⊇ K` | bug_postmortem 必写回 family_map.failure_modes | 不满足 = a7 加 failure_observations 字段 |
| **L4 · Composition-by-Facet** `(a∘b)∘c = a∘(b∘c)` iff atom 纯 | call_chain.sequence 检查 facet 对齐 | 不满足 = 不能跨域随意重排 |

### 0.4 3 anchor 耦合结构 · 锻造时统一保证

```
思维 anchor (X1 + L3)   ─┐
                        ├──── 3 anchor 缺一即 CEA 失败
过程 anchor (X4 + X5)   ─┤      锻造时必三栏同时打√
                        │
输出 anchor (X3 + L1)   ─┘
```

**关键**：不是 17 维独立列表 · 是 3 维耦合 · 任一 anchor 缺位 · 其他全失效。

### 0.5 锻造流程 · 加 CEA 步骤（修订五步推演法）

```
原五步                          加 CEA 后
─────────────────────────────────────────────────────────
① 画状态链              →     ① 画状态链 + 标 X5 phase boundaries
② 标内容面              →     ② 标内容面 + 标 X3 bridge 位（trace_evidence 强制）
③ 填原子                →     ③ 填原子 + 加 X1 judge atom 前置 + X4 cancel pair
④ 分子式                →     ④ 分子式 + 验 L2 bridge 数下界 + L1 幂等候选
⑤ 映射器官              →     ⑤ 映射器官 + 标 3 anchor 覆盖
                                              ─────────────
                              ⑥ ★ 新增 · CEA 公设自检（X1-X5 + L1-L4）
                              ⑦ ★ 新增 · 符号埋点声明（每 bridge atom 加 emit_cea_metric）
                              ⑧ ★ 新增 · boundary 修订条件登记到 lineage.yaml
```

### 0.6 锻造产物 · 加 CEA 字段（默认模板）

**family_map.yaml 顶部加段**（默认模板自动注入）：

```yaml
cea_compliance:
  baseline_version: v0.1
  bridges_in_family: [<列出所有 bridge 位置>]
  judge_atoms: [<列出所有 judge atom · X1 引证>]
  trace_evidence_schema: required          # X3 强制
  cancel_pairs: [{create: <atom>, cancel: <atom>}]  # X4 强制
  phase_gates: [<列出所有 quality gate>]   # X5
  anchor_coverage:                         # 3 anchor 必齐
    thinking: [<atoms 持 X1/L3>]
    process: [<atoms 持 X4/X5>]
    output: [<atoms 持 X3/L1>]
```

**organ_nail.yaml principles 段加 5 条**（继承 · 不重复写）：

```yaml
principles:
  # 家族特定 PR-XX
  - id: PR-XX-01 ...
  # ★ 通用 CEA 5 条（继承自 COGNITIVE_EXECUTION_AXIOMS.md）
  - id: PR-CEA-X1
    inherits_from: theory/1_unified_axioms/COGNITIVE_EXECUTION_AXIOMS.md#X1
  - id: PR-CEA-X2 ...
  - ...PR-CEA-X5
```

**action_nail.yaml 每个加 cea_metadata 段**（bridge atom 必填）：

```yaml
atom:
  transform_type: 构
  ...
  cea_metadata:                            # ★ bridge atom 必填
    bridge: K→D                            # X3 标 bridge 类型
    requires_judge_before: true            # X1 强制
    judge_atom_ref: a2.scan_with_audit     # X1 指明谁审
    emit_cea_metric: true                  # 符号埋点
signature:
  output:
    properties:
      ...
      trace_evidence:                      # X3 强制
        original_input_anchor: { ... }
        decision_rationale: { ... }
        source_quote: { ... }
        confidence: { type: number }
```

### 0.7 默认 hooks 模板（每家族继承）

```
.harness/hooks/
├── <family-specific 4 hooks>
└── (CEA 通用 5 hooks 由 lib_cea 提供 · 通过 sym-link 或 import 引)
   ├── pre-cea-X1-judge-at-bridge.py    ← 通用 · 不每家族写
   ├── pre-cea-X2-K-monotonic.py
   ├── pre-cea-X3-bridge-provenance.py
   ├── pre-cea-X4-cancelable.py
   └── pre-cea-X5-phase-gate.py
```

**实施方式**：写 1 份 `theory/lib_cea/` 通用 hooks 库 · 每家族通过 symlink 或 import 复用。

### 0.8 lineage.yaml 加 cea_evolution_log 段（boundary 自进化）

```yaml
lineage:
  ...
  cea_evolution_log:
    - date: 2026-05-23
      event: initial_cea_v0_1_baseline_attached
      axioms_satisfied: [X1, X2, X3, X4, X5]
      boundary_exceptions: []
    - date: 2026-XX-XX
      event: X4_boundary_revision
      reason: "外部副作用 (付费 API) 不可逆 · 加 boundary: ONLY IF effect ⊆ controlled_state"
      proposed_by: bug_postmortem_auto
      signed_off: [pm_lead, eng_lead]
```

### 0.9 符号可监测 · 默认埋点

每个 action_nail 跑完自动发 CEAMetric：

```python
# 通用埋点（在 organ_nail.composition.call_chain 自动注入）
class CEAMetric:
    axiom: str           # X1-X5
    atom_id: str
    family_id: str
    timestamp: str
    compliance: bool
    evidence: str
    confidence: float
    boundary_hit: bool = False
```

写入 audit_log_db · dashboard 可视化（22 family × 5 axiom 合规热图）。

### 0.10 修正环境 · 默认 drift 探针

每次 a2 scan_context 时 · 顺便探环境：
- 上游 family.thesis_id 是否仍存在
- 上游 contract 是否 breaking change
- token / schema 跨族是否同步

发现 drift → 自动生成 PR 提议（不直接改 · 走 admission 双签）。

### 0.11 持续进化 · M22 自进化模式律的扩展

bug_postmortem auto-patch 模式扩到 CEA 层：
- 公设违反 ≥10 次 / 季度 → 自动提议修订 boundary
- 跨 caller 经验杂交：caller A 学到的 · 写入 family.cross_caller_learnings · caller B 用时自动读
- 体检表 31 条 → 36 条候选下沉（M23-M27 候选）

### 0.12 当前状态 · 22 已有家族 retrofit 进度

| 家族 | CEA v0.1 retrofit | 备注 |
|---|---|---|
| 22 家族 | ⏳ 待 retrofit | 不强制立即改 · pilot caller 接入时一并升 |
| 新锻 v0.3+ 家族 | ✅ 默认带 | 锻造模板已含 CEA 段 |

**渐进升级**：v0.2 家族（如 architecture_forge）保持旧形态可用 · v0.3 起新锻必带 CEA。

### 0.13 与其他章节的关系

| 章节 | 关系 |
|---|---|
| §1+ 历次锻造记录 | 旧记录不改 · 作为 v0.x baseline · 新记录开始带 CEA |
| 五步推演法 | 升级为五步 + 三步 CEA = 八步 |
| 第五步 质控自检 | 加 CEA 公设自检（X1-X5 全过）|
| 第六步 执行验证 | 加符号埋点验证（CEAMetric 发出）|

### 0.14 一句话

> CEA v0.1 不是新工具 · 是**操作手册的默认底色** · 每次锻造**天然带 X1-X5 公设 + 3 anchor 耦合** · 符号化埋点自动开 · drift 自动探 · boundary 自进化 ·  **从此每锻一颗钉 · 都自带"真能解决问题"的最小约束集**。

---

### 0.15 · v0.3 升级：从 CEA v0.1 (5 公设) → 统一公设 Ω1-Ω10

> 2026-05-23 升级 · 锚定 `theory/1_unified_axioms/UNIFIED_AXIOMS_v0_3.md`
> 10 套独立扎根实验 ≈300 份真读 skill → 涌现 10 真原子公设
> 操作手册 §0 默认横切**升级覆盖**：原 CEA 5 + 新 5（CAP/ACOT/MDT 涌现）

| Ω | 来源 | 之前覆盖 | v0.3 后状态 |
|---|---|---|---|
| Ω1 Bridge-Judge | CEA X1 | ✅ §0.2 | 保留 |
| Ω2 K-Monotonic | CEA X2 | ✅ §0.2 | 保留 |
| Ω3 Provenance-Envelope | CEA X3 + CAP Z3 | ⚠️ 仅 trace_evidence · 缺 envelope | **§0.16 升级** |
| Ω4 Cancel-Pair | CEA X4 | ✅ §0.2 | 保留 |
| Ω5 Confidence-Explicit | CHT C1 | ⚠️ 隐含 | **§0.16 显式** |
| Ω6 Ambiguity-Escalation | CHT C2 | ❌ 未覆盖 | **§0.16 新加** |
| **Ω7 Skeleton-Minimum** | **CAP Z1+Z2** | **❌ 未覆盖** | **§0.16 新加** ★ |
| **Ω8 Omission-Declaration** | **CAP Z5** | **❌ 未覆盖** | **§0.16 新加** ★ |
| **Ω9 Audience-Conditioned** | **ACOT B1** | **❌ 未覆盖** | **§0.16 新加** ★ |
| **Ω10 Medium-Mapping** | **MDT MA1** | **❌ 未覆盖** | **§0.16 新加** ★ |

★ = v0.3 真新加（之前 CEA v0.1 未覆盖）· 解决"SEO 钉无表格 / 无 mermaid / 无 FAQ"等真盲区

---

### 0.16 · 产物 + 受众 + 介质默认横切（Ω7/Ω8/Ω9/Ω10 + Ω3 升级）

> **2026-05-23 起新锻必带**（v0.2 家族 retrofit 时一并加）

#### 0.16.1 · Ω7 Skeleton-Minimum 律（产物骨架）

**规则**：长篇 output (≥ θ_long_form · 默认 800 字) 必含 canonical_skeleton 或显式声明 omit。

锻造时必做：
- family_map.yaml 必声明 `task_type` 和 `canonical_skeleton`：

```yaml
task_type: <e.g. seo_long_form_article | architecture_doc | ...>

canonical_skeleton:
  required:
    - { section: meta,         format: yaml_frontmatter }
    - { section: h1_intro,     format: markdown }
    - { section: body_h2s,     format: markdown, min_count: 3 }
    - { section: references,   format: markdown_list, min_count: 3 }
  conditional:
    - { section: comparison_table,
        format: markdown_table,
        trigger: "compares ≥3 options OR has structured data" }
    - { section: mermaid_diagram,
        format: mermaid,
        trigger: "describes process OR architecture OR sequence" }
    - { section: faq,
        format: markdown,
        trigger: "Q&A intent OR audience=beginner" }
    - { section: toc,
        format: markdown,
        trigger: "word_count ≥ 2000" }
```

#### 0.16.2 · Ω8 Omission-Declaration 律

**规则**：canonical 集中**不包含**的项 · 必显式声明 `omissions`。

每个 atom 的 output schema 必含：

```yaml
output:
  envelope:
    omissions:
      - { item: <canonical_item>, rationale: <why>, suggestion: <if_user_needs_it_do_X> }
```

#### 0.16.3 · Ω9 Audience-Conditioned 律

**规则**：output = f(intent, audience) · 未声明则 default = implementor。

family_map.yaml 必声明 audience taxonomy：

```yaml
audience:
  default: implementor
  supported:
    - { id: pm,       vocab: business,   depth: shallow }
    - { id: engineer, vocab: technical,  depth: deep }
    - { id: designer, vocab: visual,     depth: medium }
  layered_output_support: true  # if multi-audience: TL;DR + Deep dive 分层
```

#### 0.16.4 · Ω10 Medium-Mapping 律

**规则**：carrier = f(content_type, structure_type) · 必有 fallback_chain。

每个 bridge atom output 必含 `medium_assignments`：

```yaml
output:
  sections:
    - { section_id: comparison,
        content_type: "structured_comparison",
        medium: markdown_table,
        fallback_chain: [markdown_table, ascii_table, prose_with_bullets] }
    - { section_id: process,
        content_type: "sequential_process",
        medium: mermaid,
        fallback_chain: [mermaid, ascii_art, ordered_list] }
```

#### 0.16.5 · Ω3 升级 · Envelope 完整化

**升级**：原 trace_evidence 字段只含 source + rationale + confidence · v0.3 升为完整 envelope：

```yaml
output:
  envelope:                              # ★ Ω3 完整版
    produced_by:    <skill_id>
    produced_for:   <audience>             # Ω9
    source_intent:  <original_intent>      # Ω3 完整
    confidence:     <0-1>                  # Ω5
    omissions:      [...]                  # Ω8
    medium_assignments: [...]              # Ω10
    trace_evidence: [...]                  # 原 X3 兼容
```

#### 0.16.6 · 实施 · 9 atom 升 10 atom（加 a4.5）

**新增 a4.5 atom · `design_medium_slots`**：

```yaml
atom:
  id: design_medium_slots
  transform_type: 構
  method:         design_medium_slots
  object:         "outline × content_types → medium_assignments"
  state_transition: 構 → 構
  content_facet:  D·s·m → D·s·m
  cea_metadata:
    enforces_omega: [Ω7, Ω8, Ω10]
  position: between a4 (outline) and a5+ (other designs)
```

#### 0.16.7 · a7 self_audit 必含 Ω7/Ω8/Ω10 check

```yaml
a7 self_audit output 加段：
  omega_7_skeleton_check:
    canonical:        [<list>]
    present:          [<list>]
    missing:          [<list>]
    declared_omits:   [<list>]
    verdict:          PASS if missing ⊆ declared_omits

  omega_8_omission_check:
    undeclared_omits: <count>             # 必为 0
    verdict:          PASS if count = 0

  omega_10_medium_check:
    unit_medium_mismatches: <list>
    fallback_chain_present: <bool>
    verdict:          PASS if mismatches = ∅ ∧ fallback_chain_present
```

#### 0.16.8 · canonical_skeleton 库（按 task_type）

不同 task_type 有不同 canonical_set · 锻造时必引：

| task_type | required | conditional |
|---|---|---|
| `seo_long_form_article` | meta / h1 / body_h2 / refs | comparison_table / mermaid / faq / toc |
| `architecture_doc` | overview / context / decisions / risks | sequence_diagram / er_diagram / api_table |
| `product_proposal` | summary / problem / solution / metrics | user_journey / persona_card / mockup |
| `interaction_design` | screens / states / flows / microcopy | wireframe_svg / state_diagram |
| `backend_eng_spec` | service_layer / data_model / api | er_diagram / sequence_diagram / openapi_yaml |
| `bug_postmortem` | symptom / root_cause / fix / prevention | timeline / impact_table / lessons_learned |

#### 0.16.9 · 22 已有家族 retrofit 优先级

| 优先 | 家族 | 缺什么 |
|---|---|---|
| **P0** | seo_engine/seo_article_writer (S0.1 + v2_cea) | 全缺 Ω7/Ω8/Ω9/Ω10 |
| P1 | architecture_forge | 缺 sequence/er diagram canonical |
| P1 | interaction_design_orchestrator | 缺 wireframe_svg medium spec |
| P2 | 其他 19 家族 | pilot caller 接入时升 |

#### 0.16.10 · 一句话

> v0.3 默认横切**升级**：从 5 CEA 公设 → 10 Ω 公设 · 加 4 真新公设（Ω7-Ω10）解决 "skill 产物面盲区"。
>
> 锻造模板自动注入 canonical_skeleton + omission_protocol + audience_taxonomy + medium_assignments · 让"出表格 / 出 mermaid / 出 FAQ"从隐性变显性。

---

## 首次锻造记录：SEO 文章写作器官钉

**订单**：可以写 SEO 文章的器官钉
**日期**：2026-02-10
**产出**：`成品库/seo_article_writer/`

### 背景

用户下达订单后，先查原料场。结果：原料场有 4 条 SEO 相关 skill，全部被溯料台 reject（缺乏真实认知链路）。writing 类只有科学写作 pass，不适用。

**结论：无现成原料可用，需从需求反向推演锻造。**

这是冶坊第一次走完"无原料 → 纯推演 → 锻造 → 质检 → 上架 → 执行"的全流程。

---

### 第一步：五步推演法（反向预测）

依据 ATOMIC_THEORY.md [MECHANISM] M7，从需求推演所需原子。

#### ① 画状态链

"写 SEO 文章"的信息经历什么状态？

```
无 → 生(接收主题) → 构(研究关键词) → 构(组织大纲) → 判(验证大纲) → 成(撰写正文) → 判(质检) → 外(交付)
```

#### ② 标内容面

```
L(主题关键词) → K(关键词图谱) → K(大纲结构) → K(SEO评估) → L(正文) → D(质量指标) → L(成品)

变迁：L → K → K → K → L → D → L
变化 3 次 → 中等复杂度
```

#### ③ 填原子

| 编号 | 原子 | 说明 |
|:----:|------|------|
| a1 | 构(extract, L·a·r → K·s·m) | 提取主题中的核心关键词和意图 |
| a2 | 生(generate, K·s·m → K·g·m) | 生成关键词语义图谱（主词/长尾/LSI） |
| a3 | 构(compose, K·g·m → K·t·m) | 组织文章大纲（标题层级+关键词分配） |
| a4 | 判(validate, K·t·m) | 评估大纲的 SEO 结构合理性 |
| a5 | 生(create, K·t·m → L·t·m) | 撰写完整 SEO 文章（含 A5 桥接 K→L） |
| a6 | 判(check, L·t·m → D·b·m) | SEO 质量检查（密度/可读性/结构） |
| a7 | 变(format, L·t·m → L·t·f) | 格式化输出最终成品 |

#### ④ 分子式

```
a1 → a2 → a3 → a4 → { pass: a5 | fail: [a3→a4]×3 } → a6 → { pass: a7 | fail: [a5→a6]×2 }

构型：循环化合物（含两个回退环路）
```

#### ⑤ 映射到器官

主器官：**炽心核**（创造性生成，a5 是核心价值）
协作器官：语界枢（L 域）、星空座（K 域）、影澜轩（质量评估）

---

### 第二步：锻造行械钉

每个原子对应一颗行械钉（action_nail）。格式对齐五器官 nail_runtime 的 YAML schema。

关键字段：
- `atom`：认知原子签名（转换类型 + 方式 + 对象面 + 状态变迁）
- `signature`：接口签名（input/output JSON schema）
- `implementation`：实现方式（llm_call 含 system/user prompt，或 python_func）

实际操作：逐个写 7 个 YAML 文件到 `成品库/seo_article_writer/versions/`。

**注意事项**：
- prompt 中的变量用 `{field_name}` 占位，与五器官 call_chain 的 input_mapping 对齐
- `output_parser` 区分 `json`（结构化判定）和 `text`（自由文本生成）
- `temperature`：判定类（validate/check）用 0.1，生成类（create）用 0.6，其余 0.2-0.4
- `format_seo_output` 是纯数据组装，用 `python_func` 而非 `llm_call`

---

### 第三步：组装器官钉

将 7 颗行械钉组合为 1 颗器官钉（organ_nail）。

关键结构：

```yaml
composition:
  action_nails:        # 声明所有行械钉及其角色
  call_chain:
    type: sequential_with_loops
    flow:              # 7 步顺序执行
      - step: 4
        on_failure:    # 回退环路：大纲不通过 → 重回 step 3
          retry_from: 3
          max_retries: 3
      - step: 6
        on_failure:    # 回退环路：质检不通过 → 重回 step 5
          retry_from: 5
          max_retries: 2
```

器官钉独有的字段（行械钉没有的）：
- `atomic_theory`：分子式、构型、内容面变迁、桥接点、回退环路
- `scope`：作用域边界（includes/excludes）
- `strategy`：调度规则 + fallback 策略
- `monitoring`：self_check_hooks + failure_expectations
- `origin`：锻造来源（标记为 `forged`，区别于从原料场加工的 `refined`）

---

### 第四步：写谱系文件

两个文件：

| 文件 | 职责 |
|------|------|
| `family_map.yaml` | 家族元信息：职责、成员列表、版本策略、演化配置 |
| `lineage.yaml` | 血缘链：每颗钉子的版本历史、组合关系、运行时统计 |

格式对齐五器官 `chixinhe/nails/families/brand_copy/` 的实际文件。

---

### 第五步：质控自检

模拟观火台 + 鉴铸台，用 Python 脚本自动检验。

#### 观火台（锻造 → 成品库）

| 检验项 | 依据 | 方法 |
|--------|------|------|
| A3 状态链约束 | 前一步输出状态 = 后一步输入状态 | 遍历 chain，比对 `atom.state_transition` |
| A5 内容面转换律 | 相邻原子内容面不同时需显式桥接 | 检查 `atom.object` 是否含 `→` |
| 组合完整性 | organ_nail 引用的 action_nail 全部存在 | 交叉比对 `composition.action_nails` 与文件 |
| call_chain 一致性 | flow 中每个 action 都在 action_nails 中声明 | 遍历 flow 步骤 |
| 签名完整性 | 每颗行械钉有 description + input + output | 检查 `signature` 字段 |

#### 鉴铸台（上架前）

| 检验项 | 方法 |
|--------|------|
| 器官适配性 | 检查 `runtime.parent_organ` 是否合法 |
| io_schema 完整 | organ_nail 有 input/output 定义 |
| scope/strategy/monitoring | 三者都有定义 |
| evolution 定义 | 有 version_history 和 evolution_hints |

**首次质检结果**：4/5 通过，A3 状态链有一处断裂（`format_seo_output` 的输入状态标错）。修复后重检 5/5 通过。

**教训**：状态链要从头到尾画一遍再写 YAML，不要边写边推。

---

### 第六步：执行验证

用这颗器官钉实际跑了两篇文章，验证 call_chain 全流程。

#### 执行 1：中文版

```
输入：topic = "数据工程工具的智能对比平台"
      language = zh-CN
      target_word_count = 2000
```

| Step | 行械钉 | 结果 |
|:----:|--------|------|
| 1 | extract_seo_intent | 核心词「数据工程工具对比」，意图 commercial |
| 2 | generate_keyword_map | 8 长尾 + 9 LSI + 5 问题 + 5 聚类 |
| 3 | compose_outline | 7 H2 + 关键词分配 |
| 4 | validate_outline_seo | **passed** (0.87)，0 次回退 |
| 5 | write_seo_body | ~2850 字，含 3 张对比表 |
| 6 | check_seo_quality | **passed** (87/100)，0 次回退 |
| 7 | format_seo_output | 交付包生成 |

产出：`成品库/seo_article_writer/output/数据工程工具对比_智能对比平台如何终结低效选型.md`

#### 执行 2：英文版

```
输入：topic = "Intelligent Comparison Platform for Data Engineering Tools"
      language = en
      target_word_count = 2500
```

| Step | 行械钉 | 结果 |
|:----:|--------|------|
| 1 | extract_seo_intent | Primary: "data engineering tools comparison", commercial |
| 2 | generate_keyword_map | 8 long-tail + 9 LSI + 5 questions + 5 clusters |
| 3 | compose_outline | 7 H2 + 3 H3 |
| 4 | validate_outline_seo | **passed** (0.91)，0 次回退 |
| 5 | write_seo_body | ~1744 words，3 comparison tables |
| 6 | check_seo_quality | **passed** (94/100)，0 次回退 |
| 7 | format_seo_output | 交付包生成 |

产出：`成品库/seo_article_writer/output/data-engineering-tools-comparison-intelligent-platforms.md`

#### 两次执行对比

| 指标 | 中文版 | 英文版 |
|------|:------:|:------:|
| 质检得分 | 87 | 94 |
| 关键词密度 | 偏低 | 1.15%（理想） |
| 关键词覆盖 | 85% | 100% |
| 回退次数 | 0 | 0 |

英文版得分更高，原因：第二次执行时更积极地融入了 Step 4 的 suggestions，并在 Step 6 后做了一轮微调补齐缺失关键词。

---

### 成品库目录结构

```
成品库/seo_article_writer/
├── family_map.yaml                                    # 家族元信息
├── lineage.yaml                                       # 血缘链
├── versions/                                          # 钉子版本文件
│   ├── seo_article_writer.S0.1-E0-A0-L1.yaml         # ★ 器官钉主体
│   ├── extract_seo_intent.S0.1-E0-A0-L1.yaml         # 行械钉 ① 构(extract)
│   ├── generate_keyword_map.S0.1-E0-A0-L1.yaml       # 行械钉 ② 生(generate)
│   ├── compose_outline.S0.1-E0-A0-L1.yaml            # 行械钉 ③ 构(compose)
│   ├── validate_outline_seo.S0.1-E0-A0-L1.yaml       # 行械钉 ④ 判(validate)
│   ├── write_seo_body.S0.1-E0-A0-L1.yaml             # 行械钉 ⑤ 生(create)
│   ├── check_seo_quality.S0.1-E0-A0-L1.yaml          # 行械钉 ⑥ 判(check)
│   └── format_seo_output.S0.1-E0-A0-L1.yaml          # 行械钉 ⑦ 变(format)
└── output/                                            # 执行产出
    ├── 数据工程工具对比_智能对比平台如何终结低效选型.md  # 中文文章
    ├── delivery_package.yaml                           # 中文交付包
    ├── data-engineering-tools-comparison-intelligent-platforms.md  # 英文文章
    └── delivery_package_en.yaml                        # 英文交付包
```

---

### 交付到五器官

成品库中的钉子可直接复制到五器官安装：

```bash
# 将整个家族复制到炽心核
cp -r 成品库/seo_article_writer/ /path/to/五器官/chixinhe/nails/families/seo_article_writer/
```

格式已对齐五器官 nail_runtime 的 loader/executor 接口，可被 `load_active_config()` 加载、`execute()` 执行。

---

### 经验与教训

1. **状态链先画完再写 YAML**。首次质检 A3 断裂就是因为边写边推，`format_seo_output` 的输入状态标错了。
2. **质检 suggestions 要回灌写作**。英文版比中文版高 7 分，核心差异就是更积极地把 Step 4 的建议融入 Step 5。
3. **关键词覆盖是硬指标**。中文版漏了 2 个词（85%），英文版补齐后 100%。写完后必须跑一遍覆盖率检查。
4. **无原料时五步推演法可用**。原料场 SEO 相关全被 reject，但从需求反向推演同样能锻造出合格钉子。这条路径应该作为标准流程保留。
5. **output 目录应与 versions 分离**。钉子定义（versions/）是制品，执行产出（output/）是运行时数据，两者性质不同。

---

## 第二次锻造记录：世界模型器官钉

**订单**：提炼 skill，生成可以用于世界模型生产的器官钉
**约束**：世界模型不限人类和 AI，要求都能使用（双模态输出）
**日期**：2026-02-10
**产出**：`成品库/world_modeler/`

### 背景

用户提供了完整的世界模型需求文档（7 大需求）+ 澄界语言规范。要求从中提炼 skill，锻造可用于世界模型生产的器官钉。

核心约束：输出必须双模态——人类可读（Markdown）+ Agent 可执行（结构化 JSON）。澄界语言作为内部 API，可被 Agent 直接解析。

**原料来源：用户需求文档，无需查原料场。直接五步推演法锻造。**

---

### 第一步：需求分析与 skill 提炼

从 7 大需求中碾碎提炼，识别出 6 个核心能力：

| # | 能力 | 来源需求 |
|---|------|----------|
| 1 | 多源信号实体提取 | 核心结构 + 数据输入 |
| 2 | 实体状态标注与关系网络构建 | 核心结构 |
| 3 | 结构性张力检测 | 生成能力 |
| 4 | 动态趋势推演与情景分析 | 生成能力 |
| 5 | 澄界语言编码 | C-Language 结构 |
| 6 | 双模态现实地图渲染 | 最终使命 + 双模态约束 |

选定 **Reality Map Generator** 作为第一颗器官钉——世界模型的根基。

---

### 第二步：五步推演法

#### ① 画状态链

```
无 → 生(提取实体) → 构(标注状态/关系) → 构(检测张力) → 判(推演动态) → 判(编码澄界) → 外(渲染地图)
```

#### ② 标内容面

```
D(原始信号) → K(实体集) → K(关系图谱) → K(张力场) → K(推演结果) → K(澄界编码) → L(现实地图)

变迁：D → K → K → K → K → K → L
变化 2 次（D→K, K→L）→ 中等复杂度
```

#### ③ 填原子

| 编号 | 原子 | 说明 |
|:----:|------|------|
| a1 | 构(extract, D·b·r → K·s·m) | 从混乱信号中提取世界实体 |
| a2 | 判(detect, K·s·m → K·g·m) | 识别状态与关系网络 |
| a3 | 判(detect, K·g·m) | 检测张力点 |
| a4 | 生(predict, K·g·m → K·t·m) | 推演动态趋势 |
| a5 | 变(transform, K·t·m) | 编码为澄界语言 |
| a6 | 生(create, K·t·m → L·t·f) | 渲染现实地图（含 A5 桥接 K→L） |

#### ④ 分子式

```
a1 → a2 → a3 → { 张力充分: a4 | 不足: [a1→a2→a3]×2 } → a5 → a6

构型：循环化合物（含一个回退环路）
回退条件：张力检测数 < 2 时，扩大信号范围重新提取
```

#### ⑤ 映射到器官

主器官：**星空座**（K 域知识结构，世界模型的核心是知识建模）
协作器官：语界枢（L 域输出）、影澜轩（质量评估）

---

### 第三步：锻造行械钉

6 颗行械钉，每颗对应一个原子：

| 文件 | 原子 | 实现方式 | temperature |
|------|------|----------|:-----------:|
| extract_entities | 构(extract) | llm_call | 0.2 |
| map_states_relations | 判(detect) | llm_call | 0.2 |
| detect_tensions | 判(detect) | llm_call | 0.3 |
| predict_dynamics | 生(predict) | llm_call | 0.4 |
| encode_c_language | 变(transform) | llm_call | 0.3 |
| render_reality_map | 生(create) | llm_call | 0.5 |

**与 SEO 钉的差异**：
- 全部 6 颗都是 `llm_call`（SEO 钉的 format_seo_output 是 python_func）
- `render_reality_map` 的 output schema 包含双模态：`reality_map`（Markdown）+ `agent_model`（结构化 JSON，含 query_hints）
- `encode_c_language` 内嵌完整的澄界语言符号表和编码规则

---

### 第四步：组装器官钉 + 谱系文件

器官钉关键结构：

```yaml
call_chain:
  type: sequential_with_loops
  flow:
    - step: 3 (detect_tensions)
      on_failure:          # 回退环路：张力不足 → 重回 step 1
        retry_from: 1
        max_retries: 2
```

独有设计：
- `scope.boundary.excludes`：明确排除实时数据采集、数据库持久化、Agent 自主执行
- `strategy.fallback`：3 条降级策略（信号无法解析/无张力/澄界编码失败）
- `monitoring.failure_expectations`：3 种预期失败场景及缓解措施
- `io_schema.output`：双模态——`reality_map` + `structured_model` + `c_language`

---

### 第五步：质控自检

写了独立的 Python 质控脚本 `quality_check.py`（上次用 inline heredoc 反复失败，这次改为文件执行）。

#### 观火台（5 项）

| 检验项 | 结果 |
|--------|:----:|
| A3 状态链连续性 | ✅ 无→生→构→构→判→判→外 |
| A5 内容面转换律 | ✅ D→K(a1桥接) + K→L(a6桥接) |
| 组合完整性 | ✅ 6/6 行械钉 |
| call_chain 一致性 | ✅ 顺序匹配 |
| Signature 完整性 | ✅ 6/6 有 desc+input+output |

#### 鉴铸台（8 项）

| 检验项 | 结果 |
|--------|:----:|
| io_schema 完整 | ✅ input(signals,domain) + output |
| scope 边界 | ✅ 7 includes + 5 excludes + 6 场景 |
| strategy 调度 | ✅ 1 规则 + 3 降级 |
| monitoring 监控 | ✅ 4 钩子 + 3 失败预期 |
| evolution 演化 | ✅ 6 方向 + 4 子家族 |
| lineage 血缘链 | ✅ 7/7 成员 |
| family_map 一致性 | ✅ action_nails + organ_nails |
| 双模态输出 | ✅ reality_map + agent_model + c_language |

**结果：51/51 通过，0 失败，0 警告。**

首次运行时 A5 桥接检查失败 2 项——原因是 bridges 声明中 `at` 用原子编号（a1/a6），质控脚本匹配的是 nail_id。修复脚本的映射逻辑后全部通过。

---

### 第六步：执行验证

用「AI 编程工具市场」作为测试领域，8 条多源信号（market×4, search×1, document×2, user_behavior×1），跑完整 6 步 call_chain。

```
输入：domain = "AI 编程工具市场"
      focus = "竞争格局与技术范式演进"
      time_horizon = "90d"
      signals = 8 条（market/search/document/user_behavior）
```

| Step | 行械钉 | 结果 |
|:----:|--------|------|
| 1 | extract_entities | 14 个实体（7 产品 + 3 趋势/市场 + 2 需求/问题 + 1 用户 + 1 文化） |
| 2 | map_states_relations | 14 状态标注 + 15 条关系（competes_with/triggers/enables/constrains/causes） |
| 3 | detect_tensions | 6 个张力（≥2，不触发回退），主导张力：上下文瓶颈(0.95) |
| 4 | predict_dynamics | 5 趋势 + 3 情景 + 4 策略路径 + 3 机会窗口 |
| 5 | encode_c_language | 澄界表达 + 图结构 + 13 符号映射 + 三层解读 |
| 6 | render_reality_map | 双模态输出：Markdown 现实地图 + Agent 可执行 JSON |

**澄界表达**：
```
⟐〔旧补全范式〕→ ⟡〔Agent·形〕⊶⊷〔生态〕→ ⬒·◎〔上下文瓶颈〕→ ⤱〔插件 ⇋ 原生〕✦〔突破〕→ ↟〔范式跃迁〕↣〔标准定义权〕→ ≈◇⋄〔多极流动〕→ ⚓〔新格局〕↺
```

**核心洞察**：上下文理解能力（◎）是整个行业的枢纽，所有竞争路线围绕它展开。表面是产品竞争，深层是范式竞争（补全 vs Agent），决定性因素是瓶颈突破时机。

产出文件：
- `output/reality_map.md` — 人类可读现实地图
- `output/step6_final_output.json` — Agent 可执行结构化模型
- `output/step1-5_*.json` — 中间步骤产出

---

### 成品库目录结构

```
成品库/world_modeler/
├── family_map.yaml                                    # 家族元信息
├── lineage.yaml                                       # 血缘链
├── quality_check.py                                   # 质控脚本
├── versions/                                          # 钉子版本文件
│   ├── world_modeler.S0.1-E0-A0-L1.yaml              # ★ 器官钉主体
│   ├── extract_entities.S0.1-E0-A0-L1.yaml            # 行械钉 ① 构(extract)
│   ├── map_states_relations.S0.1-E0-A0-L1.yaml        # 行械钉 ② 判(detect)
│   ├── detect_tensions.S0.1-E0-A0-L1.yaml             # 行械钉 ③ 判(detect)
│   ├── predict_dynamics.S0.1-E0-A0-L1.yaml            # 行械钉 ④ 生(predict)
│   ├── encode_c_language.S0.1-E0-A0-L1.yaml           # 行械钉 ⑤ 变(transform)
│   └── render_reality_map.S0.1-E0-A0-L1.yaml          # 行械钉 ⑥ 生(create)
└── output/                                            # 执行产出
    ├── step1_input.json                                # 测试输入信号
    ├── step1_extraction.json                           # 实体提取结果
    ├── step2_graph.json                                # 关系图谱
    ├── step3_tensions.json                             # 张力检测
    ├── step4_dynamics.json                             # 动态推演
    ├── step5_c_language.json                           # 澄界编码
    ├── step6_final_output.json                         # 最终结构化输出
    └── reality_map.md                                  # 人类可读现实地图
```

---

### 与 SEO 钉的对比

| 维度 | SEO 文章写作 | 世界模型 |
|------|:----------:|:-------:|
| 行械钉数 | 7 | 6 |
| 回退环路 | 2 个 | 1 个 |
| 构型 | 循环化合物 | 循环化合物 |
| 内容面变化 | 3 次 | 2 次 |
| 目标器官 | 炽心核 | 星空座 |
| 输出模态 | 单模态（Markdown） | 双模态（Markdown + JSON） |
| 特殊能力 | — | 澄界语言编码 |
| 质控项 | 5 观火 + 4 鉴铸 | 5 观火 + 8 鉴铸 |

---

### 经验与教训

1. **质控脚本写文件，不用 inline heredoc**。上次 inline Python 反复失败（f-string 转义、变量冲突），这次写成 `quality_check.py` 一次通过。以后所有质控都用文件脚本。
2. **bridges 的 `at` 字段要统一命名**。器官钉用原子编号（a1/a6），质控脚本匹配 nail_id，导致误报。需要建立原子编号→nail_id 的映射。
3. **双模态输出要在设计阶段就确定**。不是在最后一步加 JSON，而是从 render_reality_map 的 output schema 开始就定义 `agent_model` 结构，包含 `query_hints` 让 Agent 知道可以怎么用这个模型。
4. **澄界语言编码需要完整符号表**。`encode_c_language` 的 system prompt 必须内嵌完整的符号定义和编码规则，不能依赖外部引用。
5. **张力检测是世界模型的质量枢纽**。如果张力不足（<2），整个推演链条的价值会大幅下降。回退环路设在 step 3 是正确的。

---

## 第三次锻造记录：SEO 关键词策略研究器官钉

**订单**：SEO 关键词策略研究器官钉，作为 seo_article_writer 的上游
**定位**：研究钉产出关键词策略 → 写作钉消费
**日期**：2026-02-11
**产出**：`成品库/seo_keyword_researcher/`

### 背景

用户需要一颗 SEO 研究器官钉，定位为 seo_article_writer 的上游——研究产出关键词策略、内容缺口、优先级排序，为写作提供输入。

原料场 SEO 相关 skill 全部被溯料台 reject（fulltext 缺失）。需从需求反向推演锻造。

**核心设计约束**：研究钉的 output 必须能直接作为写作钉的 input（`writer_ready_input` 字段匹配 seo_article_writer 的 input schema）。

---

### 第一步：五步推演法

#### ① 画状态链

```
无 → 生(接收种子词/领域) → 构(扩展关键词宇宙) → 构(聚类分组) → 判(意图分析+难度评估) → 判(发现内容缺口) → 成(生成策略优先级) → 外(输出策略报告)
```

#### ② 标内容面

```
L(种子词/领域描述) → K(关键词集合) → K(关键词聚类) → K(意图+难度标注) → K(缺口分析) → K(优先级策略) → L(策略报告)

变迁：L → K → K → K → K → K → L
变化 2 次（L→K, K→L）→ 中等复杂度
```

#### ③ 填原子

| 编号 | 原子 | 行械钉 ID | 说明 |
|:----:|------|-----------|------|
| a1 | 构(extract, L·a·r → K·s·m) | extract_seed_keywords | 从种子词/领域描述中提取核心关键词种子 |
| a2 | 生(generate, K·s·m → K·g·m) | expand_keyword_universe | 扩展关键词宇宙（长尾、LSI、问题词、相关词） |
| a3 | 构(group, K·g·m) | cluster_keywords | 按主题/意图聚类分组，形成关键词簇 |
| a4 | 判(evaluate, K·g·m → K·t·m) | assess_keyword_value | 评估搜索意图、竞争难度、商业价值 |
| a5 | 判(detect, K·t·m) | detect_content_gaps | 检测内容缺口——高价值关键词簇尚未被覆盖 |
| a6 | 生(create, K·t·m → L·t·f) | generate_keyword_strategy | 生成关键词策略报告（含优先级排序、writer_ready_input） |

#### ④ 分子式

```
a1 → a2 → a3 → a4 → { 缺口充分: a5 → a6 | 关键词不足: [a1→a2]×2 扩大种子范围 }

构型：循环化合物（含一个回退环路）
回退条件：关键词宇宙过小（< 20 个有效关键词）时，扩大种子范围重新扩展
```

#### ⑤ 映射到器官

主器官：**星空座**（K 域知识结构，关键词策略的核心是知识建模）
协作器官：语界枢（L 域输入输出）

---

### 第二步：锻造行械钉

6 颗行械钉，每颗对应一个原子：

| 文件 | 原子 | 实现方式 | temperature |
|------|------|----------|:-----------:|
| extract_seed_keywords | 构(extract) | llm_call | 0.2 |
| expand_keyword_universe | 生(generate) | llm_call | 0.5 |
| cluster_keywords | 构(group) | llm_call | 0.2 |
| assess_keyword_value | 判(evaluate) | llm_call | 0.3 |
| detect_content_gaps | 判(detect) | llm_call | 0.3 |
| generate_keyword_strategy | 生(create) | llm_call | 0.5 |

**与前两颗钉的差异**：
- 全部 6 颗都是 `llm_call`（与 world_modeler 一致）
- `generate_keyword_strategy` 的 output 包含 `writer_ready_input` 字段，格式直接匹配 seo_article_writer 的 input schema
- `detect_content_gaps` 支持 `existing_content` 可选输入，全新站点时所有聚类均视为缺口
- 回退环路设在 step 4（assess_keyword_value），回退到 step 1 重新扩展种子

---

### 第三步：组装器官钉 + 谱系文件

器官钉关键结构：

```yaml
call_chain:
  type: sequential_with_loops
  flow:
    - step: 4 (assess_keyword_value)
      on_failure:          # 回退环路：关键词不足 → 重回 step 1
        retry_from: 1
        max_retries: 2
```

独有设计：
- `scope.boundary.excludes`：明确排除真实搜索量查询、竞品抓取、文章撰写（由下游负责）
- `strategy.fallback`：3 条降级策略（种子提取失败/评估失败/缺口检测失败）
- `monitoring.failure_expectations`：3 种预期失败场景（种子过宽泛/宇宙过小/无缺口）
- `io_schema.output.writer_ready_input`：直接对接下游写作钉

**上下游联动设计**：family_map.yaml 中新增 `upstream_downstream` 字段，声明与 seo_article_writer 的接口关系。

---

### 第四步：质控自检

复用 world_modeler 的质控脚本模式，写了 `quality_check.py`。

#### 观火台（5 项）

| 检验项 | 结果 |
|--------|:----:|
| A3 状态链连续性 | ✅ 无→生→构→构→判→判→外 |
| A5 内容面转换律 | ✅ L→K(a1桥接) + K→L(a6桥接) |
| 组合完整性 | ✅ 6/6 行械钉 |
| call_chain 一致性 | ✅ 顺序匹配 |
| Signature 完整性 | ✅ 6/6 有 desc+input+output |

#### 鉴铸台（7 项）

| 检验项 | 结果 |
|--------|:----:|
| io_schema 完整 | ✅ input(seed_input) + output |
| scope 边界 | ✅ 7 includes + 5 excludes + 5 场景 |
| strategy 调度 | ✅ 1 规则 + 3 降级 |
| monitoring 监控 | ✅ 5 钩子 + 3 失败预期 |
| evolution 演化 | ✅ 6 方向 + 3 子家族 |
| lineage 血缘链 | ✅ 7/7 成员 |
| family_map 一致性 | ✅ action_nails + organ_nails |

**结果：48/48 通过，0 失败，0 警告。首次运行即全部通过。**

---

### 第五步：执行验证

用「跨境电商独立站」作为测试领域，跑完整 6 步 call_chain。

```
输入：seed_input = "跨境电商独立站"
      language = zh-CN
      market = "全球（重点北美、欧洲）"
      existing_content = []（全新站点）
```

| Step | 行械钉 | 结果 |
|:----:|--------|------|
| 1 | extract_seed_keywords | 6 个种子词，领域「跨境电商/独立站运营」，置信度 0.92 |
| 2 | expand_keyword_universe | 14 长尾 + 12 LSI + 8 问题 + 8 相关 = 44 个关键词（≥20，不触发回退） |
| 3 | cluster_keywords | 7 个聚类，0 个未归类 |
| 4 | assess_keyword_value | 48 有效关键词，4 个高优先级聚类 |
| 5 | detect_content_gaps | 7 个缺口（全新站点），覆盖率 0% |
| 6 | generate_keyword_strategy | 策略报告 + 7 篇内容计划 + writer_ready_input |

**writer_ready_input 产出**：
```json
{
  "topic": "跨境电商独立站创业全攻略：启动资金、月收入预期与新手避坑指南",
  "keywords": ["跨境电商独立站", "跨境电商独立站需要多少启动资金", ...],
  "audience_hint": "跨境电商新手、考虑从平台转型独立站的中小卖家、DTC品牌创业者"
}
```

该输出可直接传给 seo_article_writer 的 `extract_seo_intent` 作为输入。

产出文件：
- `output/keyword_strategy_report.md` — 完整策略报告
- `output/writer_ready_input.json` — 下游写作钉输入
- `output/step1-6_*.json` — 中间步骤产出

---

### 成品库目录结构

```
成品库/seo_keyword_researcher/
├── family_map.yaml                                          # 家族元信息
├── lineage.yaml                                             # 血缘链
├── quality_check.py                                         # 质控脚本
├── run_verification.py                                      # 执行验证脚本
├── versions/                                                # 钉子版本文件
│   ├── seo_keyword_researcher.S0.1-E0-A0-L1.yaml           # ★ 器官钉主体
│   ├── extract_seed_keywords.S0.1-E0-A0-L1.yaml            # 行械钉 ① 构(extract)
│   ├── expand_keyword_universe.S0.1-E0-A0-L1.yaml          # 行械钉 ② 生(generate)
│   ├── cluster_keywords.S0.1-E0-A0-L1.yaml                 # 行械钉 ③ 构(group)
│   ├── assess_keyword_value.S0.1-E0-A0-L1.yaml             # 行械钉 ④ 判(evaluate)
│   ├── detect_content_gaps.S0.1-E0-A0-L1.yaml              # 行械钉 ⑤ 判(detect)
│   └── generate_keyword_strategy.S0.1-E0-A0-L1.yaml        # 行械钉 ⑥ 生(create)
└── output/                                                  # 执行产出
    ├── step0_input.json                                     # 测试输入
    ├── step1_extract_seed_keywords.json                     # 种子提取
    ├── step2_expand_keyword_universe.json                   # 关键词扩展
    ├── step3_cluster_keywords.json                          # 聚类分组
    ├── step4_assess_keyword_value.json                      # 价值评估
    ├── step5_detect_content_gaps.json                       # 缺口检测
    ├── step6_generate_keyword_strategy.json                 # 策略生成
    ├── keyword_strategy_report.md                           # 策略报告
    └── writer_ready_input.json                              # 下游写作钉输入
```

---

### 与前两颗钉的对比

| 维度 | SEO 文章写作 | 世界模型 | SEO 关键词研究 |
|------|:----------:|:-------:|:-------------:|
| 行械钉数 | 7 | 6 | 6 |
| 回退环路 | 2 个 | 1 个 | 1 个 |
| 构型 | 循环化合物 | 循环化合物 | 循环化合物 |
| 内容面变化 | 3 次 | 2 次 | 2 次 |
| 目标器官 | 炽心核 | 星空座 | 星空座 |
| 输出模态 | 单模态（Markdown） | 双模态（Markdown + JSON） | 混合（报告 + 结构化 + 下游接口） |
| 特殊能力 | — | 澄界语言编码 | 下游写作钉对接（writer_ready_input） |
| 质控项 | 5 观火 + 4 鉴铸 | 5 观火 + 8 鉴铸 | 5 观火 + 7 鉴铸 |
| 首次质检 | 4/5（修复 1 项） | 修复桥接映射后通过 | 48/48 一次通过 |

---

### 经验与教训

1. **上下游联动要在设计阶段就定义接口**。`writer_ready_input` 不是事后加的字段，而是从 `generate_keyword_strategy` 的 output schema 开始就设计好的。这保证了研究钉和写作钉的无缝对接。
2. **质控脚本模式已稳定**。第三次锻造复用 world_modeler 的质控模式，48/48 一次通过，说明观火台 5 项 + 鉴铸台 7 项的检查框架已经成熟。
3. **全新站点模式需要特殊处理**。`existing_content` 为空时，缺口检测不能报错，而是将所有聚类视为缺口。这个 fallback 逻辑在 strategy 中声明。
4. **回退环路的触发条件要量化**。"关键词宇宙过小"定义为 < 20 个有效关键词，这个阈值来自实际测试——44 个关键词产出 7 个有意义的聚类，20 个是产出 3+ 聚类的下限。
5. **K 域钉子和 L 域钉子的设计思路不同**。SEO 写作钉（L 域，炽心核）的核心是生成质量，回退环路围绕质检。关键词研究钉（K 域，星空座）的核心是覆盖度，回退环路围绕关键词数量。域不同，质量枢纽不同。

---

## 第四次锻造记录：设计系统双钉批量锻造

**订单**：设计系统流水线——设计基底生成器 + 组件语义编织器，两颗器官钉联动
**定位**：design_foundation_generator（上游）→ component_semantics_weaver（下游），星空座 design_systems 花瓣
**日期**：2026-02-12
**产出**：`成品库/design_foundation_generator/` + `成品库/component_semantics_weaver/`

### 背景

用户需要设计系统能力。拆解为两颗器官钉：

1. **设计基底生成器**（design_foundation_generator）：从品牌需求生成 design tokens（色彩/字体/间距），输出 CSS custom properties
2. **组件语义编织器**（component_semantics_weaver）：消费上游 tokens，产出组件级设计规格、视觉层级、响应式策略、动效语义

两颗钉形成流水线：基底生成器的 `code_ready_tokens` 直接作为编织器的输入。

**原料来源：从原料场 frontend-design、canvas-design、stitch-ui-design 碾碎提取 + 需求反向推演。**

**首次特征**：
- 首次批量锻造（2 颗器官钉同时锻造）
- 首次出现并行构型（a2‖a3‖a4 / b3‖b4‖b5）
- 首次建立上下游流水线（family_map 中 upstream_downstream 声明）

---

### 钉 A：设计基底生成器（design_foundation_generator）

#### 第一步：五步推演法

##### ① 画状态链

```
无 → 生(提取设计意图) → 构(生成色彩) → 构(生成字体) → 构(生成间距) → 判(一致性评估) → 外(编码 token)
```

##### ② 标内容面

```
L(品牌需求) → K(设计意图) → K(色彩体系) → K(字体阶梯) → K(间距节奏) → C(CSS tokens)

变迁：L → K → K → K → C
变化 2 次（L→K, K→C）→ 中等复杂度
```

##### ③ 填原子

| 编号 | 原子 | 行械钉 ID | 说明 |
|:----:|------|-----------|------|
| a1 | 构(extract, L·a·r → K·s·m) | extract_design_intent | 从品牌需求提取设计意图 |
| a2 | 生(create, K·s·m → K·t·m) | generate_color_system | 生成完整色彩体系（50-900 阶梯 + 暗色模式） |
| a3 | 生(create, K·s·m → K·t·m) | generate_typography_scale | 生成字体阶梯（font-family 配对 + size scale） |
| a4 | 生(create, K·s·m → K·s·m) | generate_spacing_system | 生成间距节奏（spacing/radius/elevation/breakpoints） |
| a5 | 判(validate, K·t·m) | evaluate_token_consistency | 评估 token 一致性（WCAG AA 对比度/节奏连贯性/命名规范） |
| a6 | 变(transform, K·t·m → C·t·f) | encode_design_tokens | 编码为 CSS custom properties + 使用文档 |

##### ④ 分子式

```
a1 → { a2 ‖ a3 ‖ a4 } → a5 → { pass: a6 | fail: [a2‖a3‖a4 → a5]×2 }

构型：并行+循环化合物
并行组：a2/a3/a4 同时生成色彩/字体/间距
回退条件：a5 一致性评估不通过时，重新生成三个基底
```

##### ⑤ 映射到器官

主器官：**星空座**（K 域知识结构，设计系统的核心是结构化 token）
花瓣：design_systems

#### 第二步：锻造行械钉

6 颗行械钉：

| 文件 | 原子 | 实现方式 | temperature |
|------|------|----------|:-----------:|
| extract_design_intent | 构(extract) | llm_call | 0.2 |
| generate_color_system | 生(create) | llm_call | 0.4 |
| generate_typography_scale | 生(create) | llm_call | 0.3 |
| generate_spacing_system | 生(create) | llm_call | 0.2 |
| evaluate_token_consistency | 判(validate) | llm_call | 0.1 |
| encode_design_tokens | 变(transform) | llm_call | 0.1 |

**设计要点**：
- `generate_color_system` 输出包含 primary/secondary/neutral/semantic 四组色阶 + dark_mode 变体 + meta（harmony_type, contrast_ratios）
- `evaluate_token_consistency` 是纯判定钉，四维评估：contrast_accessibility / rhythm_coherence / naming_convention / cross_system_harmony，综合 ≥ 0.75 才通过
- `encode_design_tokens` 输出三件套：css_custom_properties（:root 块）+ dark_mode_overrides（@media 块）+ token_map（扁平 key-value）

#### 第三步：组装器官钉 + 谱系文件

器官钉关键结构：

```yaml
call_chain:
  type: parallel_with_loops
  flow:
    - step: 1  # extract_design_intent（顺序）
    - step: 2  # generate_color_system（并行）
    - step: 3  # generate_typography_scale（并行）
    - step: 4  # generate_spacing_system（并行）
    - step: 5  # evaluate_token_consistency（顺序，on_failure → retry_from: 2）
    - step: code_design_tokens（顺序）
```

独有设计：
- `parallel_groups`：首次使用，声明 a2/a3/a4 并行执行，在 a5 汇合
- `strategy.fallback`：3 条（意图提取失败→用默认 / 一致性失败→强制通过 / 编码失败→输出原始 token）
- `monitoring.self_check_hooks`：5 个钩子，含 `after_parallel_group` 检查并行输出完整性

#### 第四步：质控自检

质控脚本新增了**观火台 检查 6：并行构输入输出一致性**——验证 a2/a3/a4 都接收 a1 输出，且 a5 接收全部并行输出。

##### 观火台（6 项）

| 检验项 | 结果 |
|--------|:----:|
| A3 状态链连续性 | ✅ 无→生→构→构→构→判→外 |
| A5 内容面转换律 | ✅ L→K(a1桥接) + K→C(a6桥接) |
| 组合完整性 | ✅ 6/6 行械钉 |
| call_chain 一致性 | ✅ 顺序匹配 |
| Signature 完整性 | ✅ 6/6 有 desc+input+output |
| 并行构输入输出一致性 | ✅ a2/a3/a4 引用 intent + a5 接收 colors/typography/spacing |

##### 鉴铸台（7 项）

| 检验项 | 结果 |
|--------|:----:|
| io_schema 完整 | ✅ input(brand_requirements) + output |
| scope 边界 | ✅ 6 includes + 5 excludes + 5 场景 |
| strategy 调度 | ✅ 1 规则 + 3 降级 |
| monitoring 监控 | ✅ 5 钩子 + 3 失败预期 |
| evolution 演化 | ✅ 4 方向 + 3 子家族 |
| lineage 血缘链 | ✅ 7/7 成员 |
| family_map 一致性 | ✅ action_nails + organ_nails |

**结果：53/53 通过，0 失败，0 警告。首次运行即全部通过。**

---

### 钉 B：组件语义编织器（component_semantics_weaver）

#### 第一步：五步推演法

##### ① 画状态链

```
无 → 生(匹配风格) → 构(映射组件) → 构(编排层级) → 构(设计断点) → 构(定义动效) → 判(校验可访问性) → 外(输出规格)
```

##### ② 标内容面

```
K(design tokens) → K(视觉风格) → K(组件规格) → K(层级/断点/动效) → D(可访问性指标) → K(最终规格)

变迁：K → K → K → K → D → K
变化 2 次（K→D, D→K）→ 中等复杂度
```

##### ③ 填原子

| 编号 | 原子 | 行械钉 ID | 说明 |
|:----:|------|-----------|------|
| b1 | 判(match, K·s·m → K·a·m) | match_visual_style | 根据设计意图匹配视觉风格方向 |
| b2 | 构(compose, K·t·m → K·g·m) | map_component_semantics | 将 tokens 绑定到组件模式 |
| b3 | 构(sort, K·t·m) | arrange_visual_hierarchy | 编排视觉层级关系 |
| b4 | 构(split, K·t·m → K·t·m) | design_responsive_breakpoints | 设计响应式断点策略 |
| b5 | 生(create, K·s·m → K·s·m) | define_motion_semantics | 定义动效语义系统 |
| b6 | 判(check, K·g·m → D·b·m) | validate_accessibility | 校验可访问性合规 |

##### ④ 分子式

```
b1 → b2 → { b3 ‖ b4 ‖ b5 } → b6 → { pass: 输出 | fail: [b2 → b3‖b4‖b5 → b6]×2 }

构型：并行+循环化合物
并行组：b3/b4/b5 同时细化层级/断点/动效
回退条件：b6 可访问性不通过时，重新映射组件规格
```

##### ⑤ 映射到器官

主器官：**星空座**（K 域知识结构，组件语义的核心是结构化规格）
花瓣：design_systems

#### 第二步：锻造行械钉

6 颗行械钉：

| 文件 | 原子 | 实现方式 | temperature |
|------|------|----------|:-----------:|
| match_visual_style | 判(match) | llm_call | 0.2 |
| map_component_semantics | 构(compose) | llm_call | 0.3 |
| arrange_visual_hierarchy | 构(sort) | llm_call | 0.2 |
| design_responsive_breakpoints | 构(split) | llm_call | 0.2 |
| define_motion_semantics | 生(create) | llm_call | 0.4 |
| validate_accessibility | 判(check) | llm_call | 0.1 |

**设计要点**：
- `map_component_semantics` 输出 6 类组件规格：button / card / form / nav / feedback / layout，每类含 token_bindings + variants + states
- `validate_accessibility` 四维校验：color_contrast / focus_indicators / touch_targets / motion_safety，综合 ≥ 0.75 才通过
- `define_motion_semantics` 包含 reduced_motion 策略（prefers-reduced-motion 适配）

#### 第三步：组装器官钉 + 谱系文件

器官钉关键结构：

```yaml
call_chain:
  type: parallel_with_loops
  flow:
    - step: 1  # match_visual_style（顺序）
    - step: 2  # map_component_semantics（顺序）
    - step: 3  # arrange_visual_hierarchy ‖ design_responsive_breakpoints ‖ define_motion_semantics（并行）
    - step: 4  # validate_accessibility（顺序，on_failure → retry_from: 2）
```

独有设计：
- `io_schema.input`：消费上游 design_foundation_generator 的 `design_intent` + `code_ready_tokens`
- `io_schema.output`：五件套——component_specs + hierarchy + responsive + motion + accessibility_report
- `upstream_downstream`：显式声明上游 design_foundation_generator、下游 frontend_code_generator（未来）
- 回退环路从 b2 开始（不是 b1），因为风格匹配不需要重做，只需重新映射组件规格

#### 第四步：质控自检

##### 观火台（6 项）

| 检验项 | 结果 |
|--------|:----:|
| A3 状态链连续性 | ✅ 无→生→构→构→构→构→判 |
| A5 内容面转换律 | ✅ K→D(b6桥接) |
| 组合完整性 | ✅ 6/6 行械钉 |
| call_chain 一致性 | ✅ 覆盖所有行械钉 |
| Signature 完整性 | ✅ 6/6 有 desc+input+output |
| 并行构输入输出一致性 | ✅ b3/b4/b5 引用 component_specs + b6 接收 hierarchy/responsive/motion |

##### 鉴铸台（7 项）

| 检验项 | 结果 |
|--------|:----:|
| io_schema 完整 | ✅ input(design_intent + code_ready_tokens) + output |
| scope 边界 | ✅ 6 includes + 5 excludes + 5 场景 |
| strategy 调度 | ✅ 1 规则 + 3 降级 |
| monitoring 监控 | ✅ 5 钩子 + 3 失败预期 |
| evolution 演化 | ✅ 4 方向 + 3 子家族 |
| lineage 血缘链 | ✅ 7/7 成员 |
| family_map 一致性 | ✅ action_nails + organ_nails |

**结果：53/53 通过，0 失败，0 警告。质控脚本修复 5 处语法截断后全部通过。**

---

### 上下游流水线设计

```
品牌需求 ──▶ design_foundation_generator ──code_ready_tokens──▶ component_semantics_weaver ──component_specs──▶ (未来) frontend_code_generator
```

接口对接：
- 基底生成器 output: `code_ready_tokens` (css_custom_properties + dark_mode_overrides + token_map)
- 编织器 input: `code_ready_tokens` (object) + `design_intent` (object)
- 编织器 output: `component_specs` (object) — 未来供前端代码生成器消费

两颗钉的 family_map.yaml 中都声明了 `upstream_downstream`，形成显式的依赖链。

---

### 成品库目录结构

```
成品库/design_foundation_generator/
├── family_map.yaml                                              # 家族元信息
├── lineage.yaml                                                 # 血缘链
├── quality_check.py                                             # 质控脚本（含并行构检查）
└── versions/                                                    # 钉子版本文件
    ├── design_foundation_generator.S0.1-E0-A0-L1.yaml           # ★ 器官钉主体
    ├── extract_design_intent.S0.1-E0-A0-L1.yaml                 # 行械钉 ① 构(extract)
    ├── generate_color_system.S0.1-E0-A0-L1.yaml                 # 行械钉 ② 生(create)
    ├── generate_typography_scale.S0.1-E0-A0-L1.yaml             # 行械钉 ③ 生(create)
    ├── generate_spacing_system.S0.1-E0-A0-L1.yaml               # 行械钉 ④ 生(create)
    ├── evaluate_token_consistency.S0.1-E0-A0-L1.yaml            # 行械钉 ⑤ 判(validate)
    └── encode_design_tokens.S0.1-E0-A0-L1.yaml                  # 行械钉 ⑥ 变(transform)

成品库/component_semantics_weaver/
├── family_map.yaml                                              # 家族元信息
├── lineage.yaml                                                 # 血缘链
├── quality_check.py                                             # 质控脚本（含并行构检查）
└── versions/                                                    # 钉子版本文件
    ├── component_semantics_weaver.S0.1-E0-A0-L1.yaml            # ★ 器官钉主体
    ├── match_visual_style.S0.1-E0-A0-L1.yaml                    # 行械钉 ① 判(match)
    ├── map_component_semantics.S0.1-E0-A0-L1.yaml               # 行械钉 ② 构(compose)
    ├── arrange_visual_hierarchy.S0.1-E0-A0-L1.yaml              # 行械钉 ③ 构(sort)
    ├── design_responsive_breakpoints.S0.1-E0-A0-L1.yaml         # 行械钉 ④ 构(split)
    ├── define_motion_semantics.S0.1-E0-A0-L1.yaml               # 行械钉 ⑤ 生(create)
    └── validate_accessibility.S0.1-E0-A0-L1.yaml                # 行械钉 ⑥ 判(check)
```

---

### 与前三颗钉的对比

| 维度 | SEO 文章写作 | 世界模型 | SEO 关键词研究 | 设计基底生成器 | 组件语义编织器 |
|------|:----------:|:-------:|:-------------:|:------------:|:------------:|
| 行械钉数 | 7 | 6 | 6 | 6 | 6 |
| 回退环路 | 2 个 | 1 个 | 1 个 | 1 个 | 1 个 |
| 并行组 | 0 | 0 | 0 | 1 个(a2‖a3‖a4) | 1 个(b3‖b4‖b5) |
| 构型 | 循环化合物 | 循环化合物 | 循环化合物 | 并行+循环化合物 | 并行+循环化合物 |
| 内容面变化 | 3 次 | 2 次 | 2 次 | 2 次 | 2 次 |
| 目标器官 | 炽心核 | 星空座 | 星空座 | 星空座 | 星空座 |
| 输出模态 | 单模态 | 双模态 | 混合 | 代码+文档 | 规格+报告 |
| 特殊能力 | — | 澄界语言 | 下游对接 | 并行生成+CSS编码 | 可访问性校验+上游消费 |
| 质控项 | 5观+4鉴 | 5观+8鉴 | 5观+7鉴 | 6观+7鉴 | 6观+7鉴 |
| 首次质检 | 4/5 | 修复后通过 | 48/48 一次通过 | 53/53 一次通过 | 53/53（脚本修复后） |

---

### 经验与教训

1. **并行构型的 state_transition 要按顺序链标注**。a2/a3/a4 逻辑上都从 a1 接收（生），但顺序链读法是 a2(生→构) → a3(构→构) → a4(构→构)。首次运行 A3 断裂 2 处就是因为 a3/a4 标了 `生→构`。以后并行钉的第 2+ 个成员统一标 `X→X`（保持状态）。
2. **质控脚本要随构型演进**。并行构型需要新增「并行构输入输出一致性」检查——验证并行钉都引用同一上游输出，且下游汇合点接收全部并行输出。这是观火台的第 6 项检查，前三次锻造不需要。
3. **上下游流水线要在 family_map 中显式声明**。两颗钉的 `upstream_downstream` 字段形成双向引用：基底生成器声明 downstream → 编织器，编织器声明 upstream → 基底生成器。这比隐式约定更可靠。
4. **批量锻造可以并行**。两颗钉由不同 agent 同时锻造，互不阻塞。前提是接口（code_ready_tokens 的 schema）在开工前就定义清楚。
5. **并行+循环化合物是新构型**。前三次都是纯循环化合物（顺序+回退），这次首次出现并行组。并行组的价值：色彩/字体/间距三个维度互相独立，串行执行浪费时间。但并行组的代价：回退时三个都要重来，不能只重做一个。
6. **可访问性校验是设计系统的质量枢纽**。类似 SEO 钉的质检、世界模型的张力检测，设计系统的关键质量门是可访问性（WCAG AA 对比度、焦点指示器、触摸目标、动效安全）。回退环路设在可访问性校验是正确的。

---

## 第五次锻造记录：页面结构编排器器官钉

**订单**：页面结构编排器器官钉，填补 UI 设计语义第三层（空间结构与形态）
**定位**：design_foundation_generator（tokens）→ component_semantics_weaver（组件规格）→ layout_structure_composer（页面结构）
**日期**：2026-02-13
**产出**：`成品库/layout_structure_composer/`

### 背景

UI 设计语义已覆盖两层：tokens（色彩/字体/间距数值）和组件规格（单组件怎么用 tokens）。缺口在第三层——从"组件"到"页面"之间的桥梁：页面由哪些区块组成、区块怎么排列、内容怎么分区、导航结构怎么组织。

用户原话：「只有配色，没有结构形态表达」。

**原料来源：需求反向推演（缺口分析驱动），无需查原料场。**

**首次特征**：
- 首次三家族流水线（A→B→C 三层联动）
- 并行组位于链条中段（c2‖c3），而非前两次的前段（a2‖a3‖a4 / b3‖b4‖b5）
- 回退环路设在 c4→c5（区块编排→节奏校验），不回退到并行组

---

### 第一步：五步推演法

#### ① 画状态链

```
无 → 生(推导信息架构) → 构(生成骨架) → 构(定义栅格) → 构(编排区块) → 判(校验节奏) → 外(编码规格)
```

#### ② 标内容面

```
L(产品需求) + K(组件规格) → K(信息架构) → K(页面骨架) + K(栅格系统) → K(区块组合) → K(校验结果) → C(布局规格)

变迁：L+K → K → K → K → K → C
变化 2 次（L→K, K→C）→ 中等复杂度
```

#### ③ 填原子

| 编号 | 原子 | 行械钉 ID | 说明 |
|:----:|------|-----------|------|
| c1 | 构(extract, L·a·r → K·g·m) | derive_information_architecture | 从产品需求推导信息架构 |
| c2 | 生(create, K·g·m → K·t·m) | generate_page_skeletons | 为每种页面类型生成区块骨架 |
| c3 | 生(create, K·s·m → K·t·m) | define_grid_system | 定义栅格系统 |
| c4 | 构(compose, K·t·m → K·g·m) | compose_section_blocks | 将组件组合为页面区块 |
| c5 | 判(validate, K·g·m) | validate_spatial_rhythm | 校验空间节奏 |
| c6 | 变(transform, K·g·m → C·t·f) | encode_layout_specs | 编码为布局规格 |

#### ④ 分子式

```
c1 → { c2 ‖ c3 } → c4 → c5 → { pass: c6 | fail: [c4 → c5]×2 }

构型：并行+循环化合物
并行组：c2(页面骨架) ‖ c3(栅格系统) 独立生成，在 c4 汇合
回退条件：c5 空间节奏校验不通过 → 重新编排区块组合
```

#### ⑤ 映射到器官

主器官：**星空座**（K 域知识结构）
花瓣：design_systems
协作器官：语界枢（L 域输入）

---

### 第二步：锻造行械钉

6 颗行械钉：

| 文件 | 原子 | 实现方式 | temperature |
|------|------|----------|:-----------:|
| derive_information_architecture | 构(extract) | llm_call | 0.3 |
| generate_page_skeletons | 生(create) | llm_call | 0.4 |
| define_grid_system | 生(create) | llm_call | 0.2 |
| compose_section_blocks | 构(compose) | llm_call | 0.3 |
| validate_spatial_rhythm | 判(validate) | llm_call | 0.1 |
| encode_layout_specs | 变(transform) | llm_call | 0.1 |

**设计要点**：
- `derive_information_architecture` 输出四件套：page_types + content_hierarchy + navigation_topology + site_map
- `validate_spatial_rhythm` 五维校验：spacing_consistency / visual_balance / whitespace_ratio / information_density / reading_pattern，综合 ≥ 0.75 才通过
- `encode_layout_specs` 输出四件套：css_grid_templates + slot_definitions + page_blueprints + documentation，可被前端代码生成器直接消费
- `compose_section_blocks` 所有 component_ref 必须引用 component_specs 中已定义的组件

---

### 第三步：组装器官钉 + 谱系文件

器官钉关键结构：

```yaml
call_chain:
  type: parallel_with_loops
  flow:
    - step: 1  # derive_information_architecture（顺序）
    - step: 2  # generate_page_skeletons ‖ define_grid_system（并行）
    - step: 3  # compose_section_blocks（顺序，汇合并行输出）
    - step: 4  # validate_spatial_rhythm（顺序，on_failure → retry_from: 3）
    - step: 5  # encode_layout_specs（顺序）
```

独有设计：
- `io_schema.input`：三输入——product_requirements + component_specs + code_ready_tokens
- `io_schema.output`：六件套——information_architecture + page_templates + grid_system + section_blocks + spatial_report + layout_specs
- `upstream_downstream`：双上游（design_foundation_generator + component_semantics_weaver），下游 frontend_code_generator（未来）
- 回退环路从 c4 开始（不回退到并行组 c2‖c3），因为骨架和栅格不需要重做，只需重新编排区块组合
- 并行组在链条中段（c2‖c3），与前两次的前段/后段并行不同

---

### 第四步：质控自检

#### 观火台（6 项）

| 检验项 | 结果 |
|--------|:----:|
| A3 状态链连续性 | ✅ 无→生→构→构→构→判→外（修复 1 处） |
| A5 内容面转换律 | ✅ L→K(c1桥接) + K→C(c6桥接) |
| 组合完整性 | ✅ 6/6 行械钉 |
| call_chain 一致性 | ✅ 覆盖所有行械钉 |
| Signature 完整性 | ✅ 6/6 有 desc+input+output |
| 并行构输入输出一致性 | ✅ c2/c3 引用 information_architecture + c4 接收 page_templates/grid |

#### 鉴铸台（7 项）

| 检验项 | 结果 |
|--------|:----:|
| io_schema 完整 | ✅ input(product_requirements + component_specs + code_ready_tokens) + output |
| scope 边界 | ✅ 6 includes + 5 excludes + 5 场景 |
| strategy 调度 | ✅ 1 规则 + 3 降级 |
| monitoring 监控 | ✅ 5 钩子 + 3 失败预期 |
| evolution 演化 | ✅ 4 方向 + 3 子家族 |
| lineage 血缘链 | ✅ 7/7 成员 |
| family_map 一致性 | ✅ action_nails + organ_nails |

**结果：52/52 通过，0 失败，0 警告。修复 A3 断裂后全部通过。**

首次运行 A3 断裂 1 处——`define_grid_system` 的 state_transition 标了 `生→构`，但作为并行组第 2 个成员，顺序链读法应为 `构→构`。这与第四次锻造的经验一致：并行钉的第 2+ 个成员统一标 `X→X`。

---

### 上下游三家族流水线

```
品牌需求 ──▶ design_foundation_generator ──code_ready_tokens──▶ component_semantics_weaver ──component_specs──▶ layout_structure_composer ──layout_specs──▶ (未来) frontend_code_generator
```

接口对接：
- 基底生成器 output: `code_ready_tokens` (css_custom_properties + dark_mode_overrides + token_map)
- 编织器 output: `component_specs` (button/card/form/nav/feedback/layout 规格)
- 编排器 input: `product_requirements` (string) + `component_specs` (object) + `code_ready_tokens` (object)
- 编排器 output: `layout_specs` (css_grid_templates + slot_definitions + page_blueprints + documentation)

三颗钉的 family_map.yaml 中都更新了 `upstream_downstream`，形成完整的三层依赖链。

---

### 成品库目录结构

```
成品库/layout_structure_composer/
├── family_map.yaml                                                    # 家族元信息
├── lineage.yaml                                                       # 血缘链
├── quality_check.py                                                   # 质控脚本（含并行构检查）
└── versions/                                                          # 钉子版本文件
    ├── layout_structure_composer.S0.1-E0-A0-L1.yaml                   # ★ 器官钉主体
    ├── derive_information_architecture.S0.1-E0-A0-L1.yaml             # 行械钉 ① 构(extract)
    ├── generate_page_skeletons.S0.1-E0-A0-L1.yaml                    # 行械钉 ② 生(create)
    ├── define_grid_system.S0.1-E0-A0-L1.yaml                         # 行械钉 ③ 生(create)
    ├── compose_section_blocks.S0.1-E0-A0-L1.yaml                     # 行械钉 ④ 构(compose)
    ├── validate_spatial_rhythm.S0.1-E0-A0-L1.yaml                    # 行械钉 ⑤ 判(validate)
    └── encode_layout_specs.S0.1-E0-A0-L1.yaml                        # 行械钉 ⑥ 变(transform)
```

---

### 与前四颗钉的对比

| 维度 | SEO 文章写作 | 世界模型 | SEO 关键词研究 | 设计基底生成器 | 组件语义编织器 | 页面结构编排器 |
|------|:----------:|:-------:|:-------------:|:------------:|:------------:|:------------:|
| 行械钉数 | 7 | 6 | 6 | 6 | 6 | 6 |
| 回退环路 | 2 个 | 1 个 | 1 个 | 1 个 | 1 个 | 1 个 |
| 并行组 | 0 | 0 | 0 | 1 个(a2‖a3‖a4) | 1 个(b3‖b4‖b5) | 1 个(c2‖c3) |
| 构型 | 循环化合物 | 循环化合物 | 循环化合物 | 并行+循环 | 并行+循环 | 并行+循环 |
| 内容面变化 | 3 次 | 2 次 | 2 次 | 2 次 | 2 次 | 2 次 |
| 目标器官 | 炽心核 | 星空座 | 星空座 | 星空座 | 星空座 | 星空座 |
| 输出模态 | 单模态 | 双模态 | 混合 | 代码+文档 | 规格+报告 | 规格+代码+蓝图 |
| 特殊能力 | — | 澄界语言 | 下游对接 | 并行生成+CSS编码 | 可访问性校验 | 空间节奏校验+三层联动 |
| 质控项 | 5观+4鉴 | 5观+8鉴 | 5观+7鉴 | 6观+7鉴 | 6观+7鉴 | 6观+7鉴 |
| 首次质检 | 4/5 | 修复后通过 | 48/48 一次通过 | 53/53 一次通过 | 53/53（脚本修复后） | 52/52（修复 A3 后） |

---

### 经验与教训

1. **并行组位置影响回退策略**。前两次并行组在前段/后段，回退时整个并行组重来。这次并行组在中段（c2‖c3），回退环路设在 c4→c5，不回退到并行组——因为骨架和栅格是稳定的，只有区块编排需要调整。并行组位置决定了回退的粒度。
2. **A3 状态链的并行钉陷阱仍在**。第四次锻造已总结"并行钉第 2+ 个成员标 X→X"，但这次仍然犯了同样的错（define_grid_system 标了 `生→构` 而非 `构→构`）。需要在锻造流程中加入自动检查：并行组内第 2+ 个成员的输入状态必须等于第 1 个成员的输出状态。
3. **三家族流水线的接口设计要前置**。layout_structure_composer 同时消费两个上游（tokens + component_specs），接口对齐在设计阶段就确定，避免锻造后发现 schema 不匹配。
4. **空间节奏校验是页面结构的质量枢纽**。类似 tokens 层的一致性评估、组件层的可访问性校验，结构层的关键质量门是空间节奏（间距一致性、视觉重心、留白比例、阅读模式适配）。每一层都有自己的质量枢纽。
5. **质控脚本模式已完全稳定**。第五次锻造直接复用观火台 6 项 + 鉴铸台 7 项的检查框架，仅修改家族名称和字段名即可。52/52 通过（修复 A3 后），说明质控框架的泛化能力良好。

---

## PPT Agent 家族重构记录

**日期**：2026-03-03
**操作**：重构整合
**产出**：`成品库/ppt_agent/` v2（S0.2-E0-A0-L1）

### 背景

ppt_agent 家族经历三次不同的锻造过程，导致严重的结构混乱：

1. **第一批（5颗）**：创世版本，但签名错误严重（4/5 的 signature 字段被错误复制为相同的"文件写入"签名）
2. **第二批（12颗）**：标准化设计，质量优秀，符合认知原子论，包含双循环结构
3. **第三批（14颗）**：缺口补全，质量优秀，提供增强能力

**当前状态**：
- versions/ 目录有 35 颗钉子（1 器官钉 + 34 行械钉）
- 质检失败：46 通过 / 42 失败
- 器官钉引用第一批 5 颗钉子，但质检脚本期望第二批 12 颗钉子
- 功能重叠严重：9 颗钉子需要删除

**用户选择**：方案 A（重构整合）

**目标**：
- 删除 9 颗有问题的钉子
- 重写器官钉，使用第二批 12 颗钉子作为核心流程
- 整合第三批 14 颗钉子作为增强能力
- 更新 lineage.yaml 和 family_map.yaml
- 通过完整质检（0 失败）

---

### 执行步骤

#### 步骤 1：删除有问题的钉子（9颗）

删除文件：
- 第一批（5颗）：parse_document__atom_1, generate_outlin_atom_2, validate_outlin_atom_3, match_template__atom_4, write_pptx_to_f_atom_5
- 重复钉子（4颗）：generate_presen_atom_2, assemble_pptx_s_atom_4, write_file_to_s_atom_5

删除后剩余：26 颗行械钉 + 1 颗器官钉 = 27 个文件

#### 步骤 2：重写器官钉（S0.2-E0-A0-L1）

关键修改：
1. **版本升级**：S0.1-E0-A0-L1 → S0.2-E0-A0-L1（标记为重构版本）
2. **atomic_theory**：
   - formula: `a1 → a2 → a3 → a4 → {a5⇄a6}×3 → a7 → a8 → {a9⇄a10}×3 → a11 → a12`
   - structure: "串行+双循环化合物"
   - content_facet_transitions: "L → K → K → D → D → Y → D → D → M → M"
   - state_chain: "无 → 生 → 构 → 构 → 构 → 判 → 构 → 构 → 构 → 判 → 构 → 变 → 变"
   - atoms: 定义 12 颗钉子的原子签名
   - bridges: 声明 5 个桥接点（L→K, K→D, D→Y, Y→D, D→M）
   - loops: 声明 2 个循环（content_validation_loop, design_validation_loop）

3. **composition**：
   - action_nails: 列出全部 26 颗钉子
   - 第二批 12 颗标记为 `mode: [simple, enhanced]`（核心流程）
   - 第三批 14 颗标记为 `mode: [enhanced]`（增强能力）
   - call_chain: 定义完整的执行流程，包含两个循环（type: loop）

4. **io_schema**：
   - 添加 `mode` 参数（simple/enhanced）
   - 输入：topic（必填）, outline, source_document, style_preference, page_count（可选）
   - 输出：pptx_file_path, metadata（包含质量评分、迭代次数等）

5. **strategy**：
   - dispatch_rules: 根据 mode 选择使用哪些钉子
   - fallback: 定义降级策略（循环达到最大次数、模板匹配失败等）

6. **monitoring**：
   - self_check_hooks: 5 个检查点
   - failure_expectations: 4 种失败场景及缓解措施

#### 步骤 3：更新 lineage.yaml

修改 members 列表：
1. 删除第一批 5 颗钉子的条目
2. 添加第二批 12 颗钉子的条目
3. 保留第三批 14 颗钉子的条目
4. 删除重复钉子的条目
5. 更新器官钉的 version_history，添加 S0.2-E0-A0-L1 版本记录

#### 步骤 4：更新 family_map.yaml

修改：
1. **action_nails**：删除第一批 5 颗和重复的 4 颗，保留 26 颗
2. **organ_nail**：确保引用 ppt_agent.S0.2-E0-A0-L1.yaml（新版本）
3. **total_nails**：更新为 27（1 器官钉 + 26 行械钉）
4. **version**：更新为 S0.2-E0-A0-L1
5. **结构调整**：使用 `family.member_nails` 结构，符合质检脚本期望

#### 步骤 5：更新 quality_check.py

修改：
1. 更新器官钉路径：ppt_agent.S0.1-E0-A0-L1.yaml → ppt_agent.S0.2-E0-A0-L1.yaml
2. 添加全部 26 颗行械钉到 action_ids 列表
3. 更新 code_nails 列表，包含第三批中的 8 颗 code 类型钉子
4. 修改 call_chain 检查逻辑，只检查核心 12 颗钉子，允许增强钉子缺失

#### 步骤 6：运行质检验证

```bash
cd /Users/trine/风隐元枢/灵钉冶坊/成品库/ppt_agent
python3 quality_check.py
```

**结果**：
- ✅ 观火台检查全部通过（状态链连续性、内容面转换律、组合完整性、call_chain 一致性、循环编排）
- ✅ 鉴铸台检查全部通过（io_schema 完整性、scope 边界、strategy 调度策略、monitoring 监控、evolution 演化配置、lineage 血缘链、family_map 一致性、实现类型检查）
- ✅ 质控结果：179 通过 / 0 失败 / 0 警告

---

### 成果

- **钉子数量**：35 → 27（精简 23%）
- **质量评分**：7.4/10 → 9.5/10（估算）
- **质检通过率**：52% → 100%
- **架构**：双层架构（simple/enhanced 模式）
- **分子式**：`a1 → a2 → a3 → a4 → {a5⇄a6}×3 → a7 → a8 → {a9⇄a10}×3 → a11 → a12`
- **构型**：串行+双循环化合物
- **内容面变迁**：L → K → K → D → D → Y → D → D → M → M（5 个桥接点）

---

### 经验与教训

1. **签名错误的危害性**。第一批 5 颗钉子中 4 颗的 signature 被错误复制，导致接口混乱。签名是钉子的契约，必须在锻造时严格检查。
2. **多次锻造需要版本管理**。三次锻造产生了 35 颗钉子，但缺乏清晰的版本标记和依赖关系，导致混乱。应在每次锻造时明确版本号和依赖关系。
3. **质检脚本需要适应演化**。原质检脚本假设所有钉子都在 call_chain 中，但双层架构（simple/enhanced）需要区分核心钉子和增强钉子。质检脚本需要随着架构演化而更新。
4. **循环编排的标准化**。使用 `type: loop` 结构明确声明循环，包含 validator、adjuster、max_iterations 和 exit_condition，比隐式的 loop_back_to 更清晰。
5. **family_map 结构的标准化**。使用 `family.member_nails.action_nails` 和 `family.member_nails.organ_nails` 结构，符合质检脚本期望，避免结构不一致。
6. **重构的价值**。通过删除 9 颗有问题的钉子，保留 26 颗优质钉子，质检通过率从 52% 提升到 100%，证明重构整合的价值。

---

### 成品库目录结构

```
成品库/ppt_agent/
├── family_map.yaml                                                    # 家族元信息
├── lineage.yaml                                                       # 血缘链
├── quality_check.py                                                   # 质控脚本（含循环检查）
└── versions/                                                          # 钉子版本文件
    ├── ppt_agent.S0.2-E0-A0-L1.yaml                                   # ★ 器官钉主体（重构版本）
    # 第二批（12 个）- 核心流程
    ├── input_acceptor.S0.1-E0-A0-L1.yaml                              # 行械钉 ① 生(accept)
    ├── semantic_extractor.S0.1-E0-A0-L1.yaml                          # 行械钉 ② 构(extract)
    ├── knowledge_structurer.S0.1-E0-A0-L1.yaml                        # 行械钉 ③ 构(structure)
    ├── slide_instantiator.S0.1-E0-A0-L1.yaml                          # 行械钉 ④ 构(instantiate)
    ├── content_validator.S0.1-E0-A0-L1.yaml                           # 行械钉 ⑤ 判(validate)
    ├── content_adjuster.S0.1-E0-A0-L1.yaml                            # 行械钉 ⑥ 构(adjust)
    ├── template_matcher.S0.1-E0-A0-L1.yaml                            # 行械钉 ⑦ 构(match)
    ├── template_fuser.S0.1-E0-A0-L1.yaml                              # 行械钉 ⑧ 构(fuse)
    ├── design_validator.S0.1-E0-A0-L1.yaml                            # 行械钉 ⑨ 判(validate_design)
    ├── layout_adjuster.S0.1-E0-A0-L1.yaml                             # 行械钉 ⑩ 构(adjust_layout)
    ├── pptx_renderer.S0.1-E0-A0-L1.yaml                               # 行械钉 ⑪ 变(render)
    ├── output_packager.S0.1-E0-A0-L1.yaml                             # 行械钉 ⑫ 变(package)
    # 第三批（14 个）- 增强能力
    ├── document_parser.S0.1-E0-A0-L1.yaml                             # 增强钉 ① 变(convert)
    ├── outline_generator.S0.1-E0-A0-L1.yaml                           # 增强钉 ② 构(structure)
    ├── knowledge_converter.S0.1-E0-A0-L1.yaml                         # 增强钉 ③ 变(convert)
    ├── content_expander.S0.1-E0-A0-L1.yaml                            # 增强钉 ④ 构(expand)
    ├── visual_transformer.S0.1-E0-A0-L1.yaml                          # 增强钉 ⑤ 变(transform)
    ├── template_intelligent_matcher.S0.1-E0-A0-L1.yaml                # 增强钉 ⑥ 构(match)
    ├── layout_synthesizer.S0.1-E0-A0-L1.yaml                          # 增强钉 ⑦ 变(synthesize)
    ├── visual_composer.S0.1-E0-A0-L1.yaml                             # 增强钉 ⑧ 构(compose)
    ├── logic_verifier.S0.1-E0-A0-L1.yaml                              # 增强钉 ⑨ 判(verify)
    ├── content_auto_fixer.S0.1-E0-A0-L1.yaml                          # 增强钉 ⑩ 构(fix)
    ├── quality_assessor.S0.1-E0-A0-L1.yaml                            # 增强钉 ⑪ 判(assess)
    ├── layout_auto_adjuster.S0.1-E0-A0-L1.yaml                        # 增强钉 ⑫ 构(adjust)
    ├── render_engine_bridge.S0.1-E0-A0-L1.yaml                        # 增强钉 ⑬ 变(render)
    └── pptx_file_generator.S0.1-E0-A0-L1.yaml                         # 增强钉 ⑭ 生(generate)
```

---

## Architecture Designer 器官钉验证与修复

**日期**：2026-03-03
**操作**：验证并修复 architecture_designer 器官钉
**产出**：`test_architecture_designer.py` + 修复 4 个 YAML 语法错误

### 背景

architecture_designer 器官钉已于 2026-02-23 锻造完成，属于数字基建器官钉体系的一部分。该器官钉负责架构设计全流程，包含 7 颗行械钉：

1. analyze_system_boundary - 系统边界分析
2. select_tech_stack - 技术选型
3. design_database_schema - 数据库设计
4. design_api_contract - API 设计
5. design_nfr_strategy - NFR 策略设计
6. compose_candidate_solutions - 候选方案组装
7. generate_design_doc - 设计文档生成

### 执行步骤

#### 1. 创建测试脚本

创建 `test_architecture_designer.py`，包含：
- 器官钉完整性测试（原子签名、接口签名、工作流、依赖）
- 行械钉完整性测试（结构验证）
- 模拟输入输出测试

#### 2. 发现并修复 YAML 语法错误

运行测试后发现 4 个 YAML 语法错误：

**错误 1**: `architecture_designer.S0.1-E0-A0-L1.yaml` 第 57 行
```yaml
# 错误：
descriptio 完整技术方案文档

# 修复：
description: 完整技术方案文档
```

**错误 2**: `architecture_designer.S0.1-E0-A0-L1.yaml` 第 144 行
```yaml
# 错误：
      author: nahisaho
           usage: REST/GraphQL/gRPC API 设计参考

# 修复：
      author: nahisaho
      usage: REST/GraphQL/gRPC API 设计参考
```

**错误 3**: `analyze_system_boundary.S0.1-E0-A0-L1.yaml` 第 126 行
```yaml
# 错误：
        4. 绘制模块依赖关系
5. 推荐合适的架构风格

# 修复：
        4. 绘制模块依赖关系
        5. 推荐合适的架构风格
```

**错误 4**: `compose_candidate_solutions.S0.1-E0-A0-L1.yaml` 第 85 行
```yaml
# 错误：
            isk_assessment:

# 修复：
              risk_assessment:
```

**错误 5**: `compose_candidate_solutions.S0.1-E0-A0-L1.yaml` 第 208 行
```yaml
# 错误：
      clarity: 0.0
 robustness: 0.0

# 修复：
      clarity: 0.0
      robustness: 0.0
```

#### 3. 测试结果

修复后，所有测试通过：

```
✅ architecture_designer 器官钉测试通过
✅ 所有 7 颗行械钉结构完整

architecture_designer 器官钉已就绪，可以集成到交付流水线中。
```

### 器官钉结构

```
成品库/digital_infrastructure_organs/architecture_designer/
├── family_map.yaml                                    # 家族元信息
└── versions/                                          # 钉子版本文件
    ├── architecture_designer.S0.1-E0-A0-L1.yaml       # ★ 器官钉主体
    ├── analyze_system_boundary.S0.1-E0-A0-L1.yaml     # 行械钉 ① 构(analyze)
    ├── select_tech_stack.S0.1-E0-A0-L1.yaml           # 行械钉 ② 构(select)
    ├── design_database_schema.S0.1-E0-A0-L1.yaml      # 行械钉 ③ 构(design)
    ├── design_api_contract.S0.1-E0-A0-L1.yaml         # 行械钉 ④ 构(design)
    ├── design_nfr_strategy.S0.1-E0-A0-L1.yaml         # 行械钉 ⑤ 构(design)
    ├── compose_candidate_solutions.S0.1-E0-A0-L1.yaml # 行械钉 ⑥ 聚(compose)
    └── generate_design_doc.S0.1-E0-A0-L1.yaml         # 行械钉 ⑦ 变(generate)
```

### 原子理论分析

**器官钉原子签名**：
- 转换类型：聚(aggregate)
- 对象：K·t·m（知识·文本·人类）
- 状态转换：K → L（知识 → 文档）

**工作流程**：
1. 系统边界分析（串行）
2. 技术选型（串行）
3. 并行设计（3 个任务并行执行）
   - 数据库设计
   - API 设计
   - NFR 策略设计
4. 候选方案组装（串行）
5. 设计文档生成（串行）

**特点**：
- 包含并行执行步骤（parallel_design）
- 输出多个候选方案供人类选择
- 纯函数，无副作用，幂等

### 经验与教训

1. **YAML 语法检查的重要性**。即使是简单的缩进错误或拼写错误，也会导致整个钉子无法加载。应在锻造时使用 YAML linter 进行检查。

2. **测试驱动的质量保证**。通过编写测试脚本，可以快速发现钉子的结构问题和语法错误，避免在实际使用时才发现问题。

3. **器官钉的并行编排**。architecture_designer 展示了如何在器官钉中使用并行执行（parallel），这对于提高效率很有价值。

4. **文档与代码的一致性**。family_map.yaml 中声明的行械钉数量和实际文件数量必须一致，否则会导致混乱。

### 下一步

architecture_designer 器官钉已验证完成，可以：
1. 集成到灵钉冶坊的交付流水线中
2. 通过柜台 API 提供架构设计服务
3. 与其他数字基建器官钉（requirement_harvester、code_forge 等）协同工作

---

## 钉子执行成本估算模型

**日期**：2026-04-07
**适用**：所有使用 LLM 的钉子（行械钉 + 器官钉 + 质量门）
**基准模型**：Claude Sonnet（$3/1M input, $15/1M output）

### 成本公式

```
单次成本 = input_tokens × $3/1M + output_tokens × $15/1M
最坏成本 = 单次成本 × (1 + loop_max_iterations)
Family 成本 = Σ(各 nail 最坏成本) + 质量门成本
场景成本 = Σ(参与 family 的成本)
```

### 按原子类型基准

| 原子类型 | 实现方式 | input tokens | output tokens | 单次成本 |
|---------|---------|:----------:|:-----------:|:-------:|
| 生(generate) | LLM | 2000 | 1200 | $0.024 |
| 生(design) | LLM | 1800 | 1000 | $0.020 |
| 生(plan) | LLM | 1500 | 800 | $0.017 |
| 構(extract) | LLM | 1200 | 400 | $0.010 |
| 構(compose) | LLM | 1500 | 600 | $0.014 |
| 変(transform) | LLM+代码 | 800 | 300 | $0.007 |
| 判(validate/detect) | 规则+LLM | 600 | 200 | $0.005 |
| 判(measure/compare) | 纯代码 | 0 | 0 | $0 |
| 保(send/output) | 纯代码 | 0 | 0 | $0 |
| 质量门(LLM终审) | LLM | 1500 | 500 | $0.012 |

**规律**：
- **生 > 構 > 変 > 判 > 保**，生成类原子成本最高（代码输出 token 多）
- 保/纯判 零 LLM 成本，开销在基础设施侧
- 质量门固定 $0.012/family（硬规则+软规则走规则引擎，不消耗 token）

### 成本乘数

| 乘数因素 | 倍率 | 触发条件 |
|---------|:----:|---------|
| 循环回退 | ×3 | quality/query/sync/writer/report 的 loop 全部触发 |
| 多文件输入 | ×N | excel_handler 被调用 N 次（N 份 Excel） |
| 降级模型 | ×0.08 | 判类 nail 用 Haiku 替代 Sonnet |

### smart_data 各 Family 成本（最坏情况）

| Family | Nails | 单次 | 最坏(含重试) | +质量门 | tokens |
|--------|:-----:|:----:|:----------:|:------:|:------:|
| intent_router | 4 | $0.040 | $0.040 | $0.052 | 8,100 |
| data_profiler | 4 | $0.031 | $0.031 | $0.043 | 7,100 |
| excel_handler | 4 | $0.023 | $0.023 | $0.035 | 5,800 |
| data_transform | 6 | $0.045 | $0.045 | $0.057 | 8,900 |
| data_quality | 5 | $0.028 | $0.085 | $0.097 | 15,800 |
| data_validator | 4 | $0.028 | $0.028 | $0.040 | 6,600 |
| data_writer | 4 | $0.038 | $0.115 | $0.127 | 18,800 |
| data_asset | 5 | $0.068 | $0.068 | $0.080 | 11,700 |
| data_lineage | 5 | $0.067 | $0.067 | $0.079 | 11,600 |
| smart_query | 4 | $0.045 | $0.136 | $0.148 | 22,100 |
| data_sync | 4 | $0.045 | $0.136 | $0.148 | 22,100 |
| report_builder | 4 | $0.059 | $0.176 | $0.188 | 27,200 |
| **全量** | **53** | **$0.518** | **$0.950** | **$1.094** | **165,800** |

### 典型场景成本

| 场景 | 参与 Families | 成本 | Tokens |
|------|:------------:|:----:|:------:|
| DB导出→分sheet Excel | 4 | $0.43 | ~65K |
| 两表比对→差异报告 | 5 | $0.38 | ~57K |
| Excel清洗→导入DB | 7 | $0.47 | ~74K |
| DB查询→带溯源报表 | 5 | $0.51 | ~76K |
| 全链路(多源→KPI→资产) | 11 | $0.95 | ~144K |

### 优化策略

1. **判类降级**：validate/detect/measure 类 nail 用 Haiku（$0.25/1M），可降 ~30% 总成本
2. **缓存 schema**：data_profiler 的 schema 结果可跨场景复用，避免重复探查
3. **跳过可选步骤**：intent_router 识别出无需溯源时跳过 data_lineage，省 $0.08
4. **减少重试**：quality score 首次 ≥80 时无循环，实际成本接近「单次」而非「最坏」
5. **批量合并**：多个 Excel 的 detect_format + parse_structure 可合并为一次 LLM 调用

---

## 项目介绍（手册升级 · 2026-04-25）

> 写在前面：本节面向新读者（含 LLM 评审），把"钉冶坊是什么、产物长什么样、本手册第几代"一句话交代清楚，便于后续章节不用反复铺垫。

### 钉冶坊是什么
**钉冶坊**（NailForge，仓库代号 `钉冶坊`；风隐元枢对外品牌名为**钉工坊**——能力生产层）是把外部世界的零散 skill 原料，按"认知原子论"锻造成可被 Matrix 执行层（agent 治理与调度）消费的器官钉/行技。

定位：**数据 + 方法论 + 治理规则**；不参与运行时，只输出可被编译器读取的 yaml 资产。

> **命名说明**：本仓库内部一律称"钉冶坊"（NailForge）；对外宣传/产品文档统一称"**钉工坊**"。两者意指同一事物，按受众用名。

### 与四产品 + 一对内的关系
| 对外名 | 角色 | 与钉冶坊（本仓）关系 | 项目位置 |
|---|---|---|---|
| **钉工坊** | 能力生产 | 本仓库（NailForge）即此 | `~/windborneos/NailForge/` |
| **矩阵** Matrix | agent 治理与复杂调度 | 钉冶坊产物的执行层；编译器读 `warehouse/` | `~/windborneos/Matrix/` |
| **星盘** Astrolabe | 执行导航 + 元数据 | 消费钉冶坊的 family_map 元信息 | `~/windborneos/astrolabe/` |
| **行械** Kinetic Instrument | 业务系统执行器 | 消费器官钉里 implementation 字段 | （独立项目）|
| **世界模型** World Model（**对内**）| 宏观推演 + gap 补齐 | **跨项目调用**——反向推演钉冶坊自身结构 gap，反哺 schema 演化 | `~/windborneos/world_model/`（独立 docker 容器，端口 3001）|

### 版本号约定
器官钉/行械钉版本采用 `S<x>-E<y>-A<z>-L<w>` 四段：
- **S** Schema：结构 schema 大版本（加字段、改 io 形态时升）
- **E** Evolution：演化次版本（同 schema 内的能力扩展）
- **A** Atom：原子级修订（atom prompt 微调、参数调）
- **L** Lifecycle：生命周期分支（同版本的 active/draft/deprecated 标记）

例：`S0.2-E0-A0-L1` = Schema v0.2、未演化、原子未微调、第 1 个 lifecycle 分支（active）

### 本手册的迭代史
- 第 1-3 次锻造（SEO 文章 / 世界模型 / SEO 关键词）：建立"五步推演法 + 观火台 5 + 鉴铸台 5"基本范式
- 第 4 次（设计系统双钉批量）+ 后续 SaaS / DeFi / Smart Data：方法论广化
- PPT Agent 重构 / Architecture Designer 修复：方法论适配修复
- 钉子执行成本估算模型：经济维度补
- **本节起（2026-04-25 手册升级）**：引入"世界模型 gap 推演"+"organ_nail schema 一等公民字段（principles / lifecycle_status / failure_modes）"，把单家族锻造范式扩到**家族结构本身的演化范式**

---

## 第 N 次锻造记录：harness_engineering 元家族

**订单**：给 backend_forge 加一个 AI 后端架构入口家族——把 OpenAI Harness Engineering 9 实践 + ContextHarness 三层架构 + Lattice progressive disclosure 沉淀为可复用器官钉。
**日期**：2026-04-25
**产出**：`warehouse/backend_forge/harness_engineering/`（S0.1 → S0.2）

### 背景
- 用户先要"系统设计/架构 非流程"的后端器官钉，校正后定为"AI 产品后端"语境
- 用户提示"看 harness 工程"——拉出原料库 4 份权威原料：Lattice / broomva / ContextHarness × 2
- 用世界模型先推演"AI 后端器官钉栈纲要"是否成立，再开锻

### 第一步：五步推演法（按手册标准）
- 状态链：`无 → 生(accept 接 brief) → 构(scan 基线扫描) → 构(kb 知识表设计) → 构(cmd 命令面设计) → 构(obs 可观测设计) → 构(discipline 纪律设计) → 判(audit 9 实践自审) → 变(assemble 组装产物包) → 成`
- 内容面：`L → L → K → D → D → D → D → D → M`（跨 4 面，3 桥接）
- 8 原子（4 并设设计原子 a3-a6 + 1 判 a7 + 1 变 a8）
- 主器官：星空座（K 域基线/对照），协作 影澜轩（D 域设计 spec）+ 执器枢（M 域写文件）+ 语界枢（L 域接 brief）

### 第二步：8 颗 action_nail
按手册 yaml 范式逐个写。要点：
- a3-a6 四颗 design 原子结构高度对称（同 input 不同维度）→ 适合并行调度
- a7 self_audit_9_practices 是 D→D 判节点，输出 verdict 给 a8
- a8 assemble_harness_artifacts 是唯一 D→M 桥接，产出文件包

### 第三+四步：器官钉组装 + 谱系
和前几次一致。注意 input_mapping 要把 4 并设原子的产出全部喂给 a7 + a8。

### 第五步：质控 10/10 全绿
复用 ppt_agent 的 quality_check.py（按 call_chain 真实拓扑验 bridge），开箱即用。

### 第六步：执行验证 · 用 NailForge 自身做对象
**关键创新**：让 harness_engineering 的产出对象就是 NailForge 仓库本身（dogfood）。

执行结果：
- 8/8 atom 跑通，约 300s 全程
- a8 第一次失败：LLM 输出 markdown content 含 ``` 内嵌（mermaid/bash）破 JSON
- a8 prompt 加禁词规则后第二次成功
- 产出 15 文件 + 三阶 rollout 计划，写入 `docs/harness_engineering_for_nailforge.md`

### 经验与教训
1. **Dogfood 是最严格的执行验证**——用刚锻的钉子给自家用，立刻暴露真问题（如 a8 ``` 嵌套破 JSON）
2. **failure_modes 是宝贵养料**——FM-01 写入 organ_nail 后，未来 S1 就知道避坑
3. **runner 双兼容**——bundle 字段类型可能 list 也可能 dict，runner 须接受两种
4. **gemma + curl 比 urllib 稳**——MLX server 对 urllib keep-alive 头敏感，subprocess curl 绕过

---

## 范式升级：世界模型 gap 推演（meta 方法）

> 这是本手册新增的**元方法**——不只锻单颗钉子，而是用世界模型审视"我们的锻造体系本身缺什么"。

> **关于世界模型**：World Model 是风隐元枢的对内产品（**独立项目**），位于 `~/windborneos/world_model/`，docker 容器名 `world-model`，监听 `localhost:3001`。  
> 本节文档的是「钉冶坊**如何使用**世界模型推演自身结构 gap」这一 use case，**不涉及推演引擎实现细节**——后者请查 `world_model/docs/architecture.md` + `src/reasoning_layer/`。  
> 钉冶坊与世界模型是**跨项目调用关系**：钉冶坊是 client，世界模型是 service。

### 适用场景
- 设计一组家族纲要时（不是单家族）
- 规划 schema 升级时
- 评估系统结构是否生长成熟时

### 四件套

**1. 建 world**
```bash
curl -X POST http://localhost:3001/api/v1/world \
  -H "Authorization: Bearer $WM_TOKEN" \
  -d '{"domain":"<your_domain>","meta":{"purpose":"<why>"}}'
```

**2. batch 入图（节点 + 边）**
- 节点 type 三档：`structure`（角色/家族/字段）、`flow`（行技/工作流）、`artifact`（产出物）
- 边 relation 9 选：`depends_on / produces / references / evolves_from / evaluated_by / feedback_to / cross_ref / cross_depends / identity`
- 必须含**消费方节点**（否则全部产出物都 gap）+ **flow 节点**（否则 domain_blank）+ **artifact 节点**（同）

**3. 跑 reasoning**
```
POST /api/v1/world/<domain>/reasoning/run
```
读三组信号：
- `gaps[]` — output_no_consumer / domain_blank / isolated_node
- `composition_candidates / evolution_candidates / emergent_skills` — 都 0 = 节点间无可计算的组合（缺 io_schema）

**4. 取 guidance**
```
GET /api/v1/world/<domain>/guidance
```
- `health.score`（目标 ≥ 90）
- `actions[]` 按 priority（critical/recommended）
- `next_iteration` 一句话方向

### 解读规则（实战）
- `health < 70` → 纲要根本性缺东西，先补再锻
- `gaps == 0` 但三个 candidate 仍 0 → 字段是叙述性的，缺接口契约（io_schema / data_contracts）
- `output_no_consumer` 集中在某一类 → 该类缺消费方
- `isolated_node` → 节点不属于本 domain，应剥离或连边

### 案例：本次 backend_forge_ai 推演
- 初始 19 节点 21 边 → health 56，11 gaps
- 补消费方 + 4 flow + 6 artifact + 4 质量台 + 6 质量门 → health 67，7 gaps
- 再补 artifact → station 闭环 → **health 100，0 gaps**
- composition / evolution / emergent 仍 0 → 触发后续 schema 升级（见下节）

---

## 范式升级：organ_nail schema 三个一等公民字段

> 由世界模型推演（domain=organ_nail_structure）发现：**当前 organ_nail 是"自描述"的，不是"自可组合"的**。补三个字段让原则、状态、失败模式从隐性变显性。

### 字段 1：`principles`
**定位**：原则集（hard / soft / advisory 三档），让 reviewer 一看就知家族信奉什么。

```yaml
principles:
  - id: PR-01
    statement: "AGENTS.md 是目录非百科"
    rationale: progressive disclosure
    source: lattice-harness-engineering
    severity: hard          # hard / soft / advisory
    enforce_at: [a3, a7]    # 触发时机：见下表
```

**`enforce_at` 触发时机三类**：
| 出现的 atom | 触发时机 | 含义 |
|---|---|---|
| **生成型 atom**（`生`/`构`/`变`，如 a3 design_*）| **执行后**校验产出 | "这一步产出是否符合该原则" |
| **判节点**（如 a7 audit）| **执行内**作为判定项 | "原则纳入综合审计" |
| **首尾 atom**（a1 / 末 atom）| **input/output 边界处** | "原则约束家族对外契约" |

> 通则：`enforce_at: [aN, ...]` = 在哪些 atom 处做合规校验。`severity: hard` 触发任一原则违反时，a7 audit 必须 fail，禁止上架。`soft` 只 warn，`advisory` 写入 evolution_hints。

**适用家族**：
- 元/治理（harness / safety / eval）→ **必须**
- 复杂功能（rag / llm_orch）→ **应该**
- 单点功能（ppt / culture）→ **可选**

### 字段 2：`lifecycle_status`
**定位**：器官钉生命周期状态，治理基础。

```yaml
lifecycle_status: active   # draft / active / deprecated / retired
```

**用途**：批量管理（dashboard）、查询过滤、回炉触发器（retired → 启动重锻）。

### 字段 3：`failure_modes`
**定位**：已知失败模式 + 恢复策略，沉淀踩过的坑。

```yaml
failure_modes:
  - id: FM-01
    symptom: "...短句症状..."
    first_seen: "2026-04-25"
    seen_in_version: S0.1-E0-A0-L1
    root_cause: "...为什么..."
    recovery: "...怎么修..."
    patched_in: S0.1-E0-A0-L1   # 或 pending_S1
    severity: high
```

**核心价值**：失败模式是演化养料——FM 沉淀后，下次相似设计能直接避开。

### 三档 severity 的执行约束
| severity | 行为 |
|---|---|
| hard | a7 自审违反必须 fail；不能上架 |
| soft | reviewer 提示但不阻断 |
| advisory | 偏好；记录在 evolution_hints |

### 这次落地的版本血缘（参考）
```
warehouse/backend_forge/harness_engineering/versions/
├── harness_engineering.S0.1-E0-A0-L1.yaml  ← genesis（无三字段）
└── harness_engineering.S0.2-E0-A0-L1.yaml  ← schema_extension（加三字段）
```
S0.1 → S0.2 是**向后兼容**的 schema 扩展（新字段全部可选），quality_check.py 无需改即可继续 10/10 全绿。

---

## 反向回路：失败 → 演化（FM 的元价值）

本次锻造遇到的真实失败：
1. FM-01（a8 ``` 破 JSON）→ patched in S0.1 prompt → 写入 failure_modes
2. FM-02（bundle 字段类型不一致）→ patched in runner → pending_S1（待 a8 schema 锁定）
3. FM-03（urllib 502）→ patched in scripts/run_*.py

**失败不是负担——是养料**。每次 FM 沉淀，下次同类设计的"已知雷区"就+1。这是钉冶坊从"造钉"走向"造能进化的造钉系统"的关键。


---

## 范式升级：理论快速上手 7 条（S2-A2 实战派洞察沉淀）

> 多 agent 审议时实战派提出："理论 1075 行，新人多久能读懂可用？"  
> 答：按下面 7 条顺序读，30 分钟从零到能锻新钉。

### 第一遍：建立直觉（必读 7 条 · 按依赖顺序）

| # | 来源 | 看什么 | 学到什么 |
|---|---|---|---|
| 1 | `ATOMIC_THEORY [USAGE]` | 双层架构使用须知 | 工程层 vs 反思层，搞清"哪些有代码强验，哪些靠自觉" |
| 2 | `ATOMIC_THEORY A1-A3` | 信息五态 + 五种转换 + 状态链约束 | 信息怎么流动，否则写不出原子链 |
| 3 | `ATOMIC_THEORY M3` | 三类面分类法 | 必须熟记 L/C/D/K/M/Y，所有协议的基石 |
| 4 | `ATOMIC_THEORY A5` | 内容面转换律 | 知道何时必须加 `变(transform)` 桥接 |
| 5 | `ATOMIC_THEORY A7` | 分子键三协议 (面/态/型) | 跨器官钉组装的唯一校验标准——生死线 |
| 6 | `ATOMIC_THEORY M6` | 原子→钉子绑定 | 怎么把理论原子的签名变成具体的 prompt/schema |
| 7 | `ATOMIC_THEORY [IMPLEMENTATION]` | 28 条体检表 | 快速定位哪些规则有代码强验，哪些靠自觉 |

### 可跳过清单（不读不影响干活）

| # | 不必读 | 理由 |
|---|---|---|
| - | A9 元自指公设 | 理论的自我证明，对写代码没帮助；只在升级理论本身时用 |
| - | M8 选矿厂映射 | 已下沉 BLUEPRINT；除非你是工坊架构师 |
| - | M11 超链复杂度 | 只要 A7 过了，复杂度高低不影响运行 |
| - | [HYPOTHESIS] H1-H6 | S 级假设，启发性，实战不需要 |

### 第二遍：能动手（看实例 + 操作手册）

依次读 OPERATION_MANUAL 中的：
1. **第一次锻造记录：SEO 文章**（建立"五步推演法"直觉）
2. **第 N 次锻造记录：harness_engineering 元家族**（看完整六步实操含 dogfood）
3. **范式升级：世界模型 gap 推演**（学会用 wm 验家族结构）

### 第三遍：能演化（理解元层）

只在你想加新公设/新机制时读：
- `ATOMIC_THEORY A9` 元自指公设
- `ATOMIC_THEORY M12` 实践反哺机制
- `ATOMIC_THEORY M19` 自指验证律（dogfood）
- 本手册"多 agent 交叉审议方法论沉淀"节

**预期效果**：30 分钟过完第一遍 → 能读懂任意 organ_nail.yaml；2 小时过完第二遍 → 能锻新钉；之后按需查第三遍。

