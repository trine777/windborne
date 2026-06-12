# NailForge 操作手册 v0.4 · 一份从 0 锻造 + 治理 + 进化的真实手册

> 2026-05-23 · v0.4 全新写 · 整合 11 套扎根 / 16 真原子 / 23 元家族
> 与历史 OPERATION_MANUAL.md（2154 行 · v0.3 累积）并行 · 本文是**最新工作手册**
> 自指 dogfood：本文档自身满足 Ω + Π 16 公设

---

## §0 · 信封（Ω3 + Π1 + Π2 自指）

```yaml
produced_by:    nailforge_operation_manual_v0_4
produced_for:   [nailforge_designers, caller_agents, theory_consumers]
source_intent:  "v0.4 全新工作手册 · 取代 v0.3 累积 · 精炼为 1 份可执行"
audience:       new_caller + meta_family_forger
confidence:     0.85
source_kind:    consolidation_synthesis
produced_at:    2026-05-23
expires_at:     2026-11-23                    # 6 月后必复核
recheck_at:     2026-08-23                    # 3 月预警
freshness_class: stable                       # 工作流程稳定 · 不快变
omissions:
  - "不含历史锻造逐次记录"（看 OPERATION_MANUAL.md 旧版 §1+）
  - "不含具体 yaml 字段全表"（看 META_FAMILY_PATTERN.md）
  - "不含元家族个案审计"（看 docs/archive/dogfood_history/）
```

---

## §1 · NailForge 是什么 · 一段话

> NailForge 是 **skill 锻造与治理系统**。
> 用**认知原子论**给每个 skill 5 维原子签名（生/构/判/変/保 + L/K/D/M）·
> 用 **9 atom 同构**让任何元家族走同一拓扑 ·
> 用 **16 真原子公设**（Ω 生产 + Π 生命周期）保证 skill 真诚实 / 真有效 / 真可追 ·
> 用 **三段式 ship**（L1 quality_check + L2 出厂审 + L3 dogfood）保证不伪造。

---

## §2 · v0.4 理论体系一览

### 基础层（认知原子论 v0.4 候选）

| 公设 | 内容 |
|---|---|
| A1 信息 8 态 | 无 → 生 → 构 → 判 → 成 → 外 → 老 → 弃 |
| A2 五种转换 | 生 Gn / 构 St / 判 Ev / 変 Tf / 保 Pv |
| A3 状态链约束 | 前 output 状态 = 后 input 状态 |
| A5 内容面转换律 | L → K → D → M（bridge 跨界跃迁） |
| A6 三层分离律 | atom / organ / family 三层不混 |
| A7 分子键三协议 | atom 间 facet 对齐 + cancel pair |

### 上层（v0.4 双体系 · 16 真原子）

**Ω 体系（生产时刻 · 10 公设）**
```
Ω1  Bridge-Judge          Ω2  K-Monotonic        Ω3  Provenance-Envelope
Ω4  Cancel-Pair           Ω5  Confidence-Explicit Ω6  Ambiguity-Escalation
Ω7  Skeleton-Minimum      Ω8  Omission-Declaration
Ω9  Audience-Conditioned  Ω10 Medium-Mapping
```

**Π 体系（生命周期时刻 · 6 公设）★ v0.4 真新**
```
Π1  Time-Indexed Envelope          Π2  Source-Kind Tagged
Π3  Phase-Gated External Verifier   Π4  Deprecation Migration
Π5  Rollback Cascade Notification   Π6  Timestamped Archive
```

详见 `UNIFIED_AXIOMS_v0_4.md`。

---

## §3 · 一颗钉子的完整形态（9 元素）

```
warehouse/<area>/<family>/
│
├── family_map.yaml          (1) 家族元数据 + canonical_skeleton + audience + medium_taxonomy
├── lineage.yaml             (2) 谱系演化
├── quality_check.py         (3) L1 真跑（5 观火台 + 5 鉴铸台）
│
├── active/
│   ├── organ_nails/
│   │   └── <family>.yaml    (4) 编排 9 atom + principles + failure_modes
│   │
│   └── action_nails/        (5) 9 atom × yaml
│
├── .harness/hooks/          (6) 4 hooks · runtime admission gate
│
# (Matrix admission gate · 项目已废弃 · 不再生成 matrix-stub/)
    ├── check<X>AdmissionGate.go
    └── INSTALL.md           (8) 23 元家族同栈对照

最后:
├── docs/<family>.shipping_verdict.md (9) L2 出厂审 3 派盲审
└── docs/<family>.dogfood.md          (9) L3 fixture 真验
```

---

## §4 · 锻造一颗新钉子的 8 步流程

### Step 1 · 召唤识别（什么时候要新钉）

6 类召唤信号：

| 信号 | 描述 |
|---|---|
| 重复造样板 | 多 caller 写相似 yaml |
| 治理缺位 | 改动无 admission · 出事故 |
| 跨族 drift | id 跨族不同步 |
| 新方法论 | 行业新模式（如 SDD / Pact）|
| 失败模式累积 | 同类失败 ≥3 次 |
| 新领域 | 新行业 / 新场景需治理 |

→ 至少 1 类信号触发 · 才锻新钉。

### Step 2 · 原料粉碎（从 materials/fulltext/ 选）

```bash
cd /Users/trine/windborneos/NailForge/materials/fulltext/
ls | grep -iE "<相关关键词>" | shuf -n 100 | head -80
```

选 **8-22 份真原料** · 真读 ≥5 份验证 · 记录 path + 行数 + role。

### Step 3 · 五步推演法 + 默认横切

经典五步：
1. 画**状态链**（5 态 / 8 态 ATOMIC A1）
2. 标**内容面**（L K D M + bridge）
3. 填**原子**（5 维签名 · transform_type + method + object + state + facet）
4. **分子式**（a1 → a2 → (a3∥a4∥a5∥a6) → a7 → a8 → a9）
5. **映射器官**（chixinhe / xingkong_zuo / yujie_shu / yinglan_xuan / zhiqi_shu）

**默认横切**（Step 3+）：
- ✅ Ω1-Ω10 必落 yaml 字段（详见 §6）
- ✅ Π1-Π6 必落 envelope（详见 §7）

### Step 4 · 锻造 yaml（sub-agent 并行）

```
派 sub-agent 锻 9 atom（4 维并设可并行 · a3/a4/a5/a6 一组）
```

每 atom yaml 必含：
- atom 5 维签名
- cea_metadata（声明 enforces_omega: [...]）
- output schema 含 trace_evidence + envelope
- signature.input / output JSON Schema

### Step 5 · L1 quality_check 真跑（必 10/10）

```bash
cd warehouse/<area>/<family>/
python3 quality_check.py
```

必通过 5 观火台（atom 结构）+ 5 鉴铸台（家族完整）= **10/10** · 任何 fail 必修 yaml 再跑。

### Step 6 · L2 出厂审 3 派盲审

写 `docs/<family>.shipping_verdict.md`：
- 风险派 0-100 + 风险点 ≥3
- 客户派 0-100 + 使用场景 ≥3
- 运维派 0-100 + 维护成本评估
- 主席仲裁 → GO / CONDITIONAL_GO / BLOCK

总分 ≥60 → CONDITIONAL_GO · ≥80 → GO。

### Step 7 · L3 dogfood ≥6 fixture

写 `docs/<family>.dogfood.md`：
- happy ≥2 · edge ≥2 · violation ≥2
- 真跑（不是 mock）OR 显式标 mock_run

### Step 8 · 实体化 hooks（matrix-stub 已废弃）

写 4 hooks + 1 admission gate Go stub + INSTALL.md（含 23 元家族同栈对照）。

---

## §5 · 三段式 ship 流程（必走完）

```
锻造完毕                    ✅ Step 1-8
      ↓
L1 quality_check 10/10       ✅ 机械确定
      ↓
L2 出厂审 ≥60 + 主席 verdict  ✅ 主观判断
      ↓
L3 dogfood ≥6 fixture 真跑    ✅ 事实验证
      ↓
pilot caller ≤2 + 2 周观察   ✅ 真实验
      ↓
ship + 反哺 lineage          ✅ 上架
```

**禁止**：
- 跳过任一阶段
- 伪造 quality_check 数字
- 标 GO 但没真跑 fixture

---

## §6 · Ω 默认横切（生产时刻）

每个新钉锻造时必自动注入：

### family_map.yaml 必加段

```yaml
task_type: <e.g. seo_long_form_article | architecture_doc>

canonical_skeleton:                    # Ω7
  required:    [...]
  conditional: [...trigger 条件]

audience:                              # Ω9
  default: implementor
  supported: [...]
  layered_output_support: true|false

medium_taxonomy:                       # Ω10
  canonical_media:
    # 每条引真扎根 source · 不凭空
    structured_comparison: [markdown_table, ascii_table, prose_with_bullets]   # v3_omega T1/T2 真用
    sequential_process:    [mermaid_sequence, ordered_list, ascii_art]          # v3_omega T2 真用
    qa_pairs:              [markdown_h3_qa]                                     # CAP grounded
    code_sample:           [fenced_code_block, inline_code]                     # CAP grounded
    design_decision:       [adr_markdown, markdown]                             # CAP C012 (真扎根)
    architecture_overview: [h2_sectioned_markdown, flat_markdown]               # CAP C008-C014 (真扎根 · dykyi-roman ADT)
    context_diagram:       [mermaid_flowchart, ascii_art]                       # CAP §3 · v3_omega 真用
    layer_table:           [markdown_table, ascii_table]                        # CAP §3
    tech_stack:            [layer_table, bulleted_list]                         # CAP §3
    citation_list:         [markdown_footnote, markdown_list, inline_link]      # v3_omega T2 真用
    definition_list:       [markdown_dl, markdown_list]                         # v3_omega T2 真用
    prose_only:            [markdown, plain_text]                               # v3_omega T1/T2 真用
  # ★ canonical_media 真扎根来自 11 套 grounded + dogfood 真用 · 不凭空
  # ★ 漏列的 content_type · 必显式声明 Ω8 omission · 不默认 JSON

omega_compliance:
  enforces: [Ω1, Ω2, Ω3, Ω4, Ω5, Ω6, Ω7, Ω8, Ω9, Ω10]
```

### 每 bridge atom output 必含

```yaml
output:
  envelope:                            # Ω3 + Π1 + Π2
    produced_by:    <skill_id>
    produced_for:   <audience>
    source_intent:  <intent>
    confidence:     <0-1>              # Ω5
    omissions:      [...]              # Ω8
    medium_assignments: [...]          # Ω10
    trace_evidence:
      source:             <path or URL>
      source_kind:        official_doc | llm_inference | conjecture   # Π2
      decision_rationale: <text>
```

### a7 self_audit 必含

```yaml
output.audit_verdict:
  omega_1_judge_at_bridge_check
  omega_2_K_monotonic_check
  omega_3_envelope_check
  omega_5_confidence_check
  omega_6_ambiguity_check
  omega_7_skeleton_check
  omega_8_omission_check
  omega_9_audience_check
  omega_10_medium_check
```

---

## §7 · Π 默认横切（生命周期时刻 · v0.4 真新）

### family_map.yaml 加 Π 配置

```yaml
lifecycle:                             # Π 体系
  freshness_class: evergreen | stable | time_sensitive | volatile
  default_ttl: 6_months                # Π1
  recheck_at_factor: 0.5               # 中间预警（如 3 月）
  
  source_kind_policy:                  # Π2
    official_doc:         { confidence_ceiling: 0.95 }
    third_party_verified: { confidence_ceiling: 0.85 }
    llm_inference:        { confidence_ceiling: 0.65 }
    user_testimony:       { confidence_ceiling: 0.50 }
    conjecture:           { confidence_ceiling: 0.30 }
  
  external_verifier_required_when:    # Π3
    stake: high
    OR claim_type: numerical_spec
  
  deprecation_policy:                  # Π4
    grace_period: 3_months
    migration_target_required: true
  
  rollback_cascade:                    # Π5
    notify_within: 24h
    notify_channels: [audit_log, email, webhook]
  
  archive_policy:                      # Π6
    timestamp: required
    ground_truth_snapshot: required
```

### 每 output 必加时间索引字段（v0.4 真新）

```yaml
output:
  envelope:
    produced_at:   <ISO 8601>          # Π1
    expires_at:    <ISO 8601>          # Π1
    freshness_class: <enum>            # Π1
    
    source_attribution:                # Π2
      - { claim: "...", source_kind: official_doc, url: "...", verified_at: "..." }
      - { claim: "...", source_kind: llm_inference, confidence: 0.65 }
    
    external_verifications:            # Π3
      - { claim: "...", verifier: "...", verified_at: "..." }
      - { claim: "...", verifier: null, marked: "do_not_cite" }
```

---

## §7.5 · Δ 默认横切（执行主体 · executor）★ v0.4.1 新增

> **为什么不是新公设**：执行主体与「变换型」正交——变换型说**做哪种认知变换**（生/构/判/変/保），
> executor 说**这次变换由谁驱动**。它不改信息转换律，故**不进认知原子论 A1-A9**，
> 只作 nail schema 的**横切 meta-field**（与 Ω/Π 同级，第三根正交轴 Δ = Driver）。
> grounding 现状：`conceptual`（仅 1 家族 screencast_course_producer 设计中用过）·
> 未达 M12 实践反哺门槛（≥2 家族真用）· **不得当成已扎根机制四处套用**。

### 三档主体（executor 枚举）

| 值 | 标记 | 驾驶位 / 执行位 | 含义 | 典型钉子 |
|---|---|---|---|---|
| `human_driver` | 🅰 | 人驾驶 · AI 执行（人机协同） | 人定 **WHAT**（讲什么 / 范围 / 深度 / 价值取向），AI 跑认知加工落地 | 课程框架填充、大纲范围裁定 |
| `ai_auto` | 🅱 | AI 驾驶 · AI 执行（全自动） | **HOW** 全由 AI 定且执行——纯认知加工，无世界真相 / 价值取舍缺口 | 脚本化、字幕标注、章节同步、聚合 |
| `human_exec` | 🅲 | 人驾驶 · 人执行（菜品期 / 物理执行） | 物理产出环节，AI 只能交付**工序卡（production_kit）**，由人执行 | 真人录屏、配音 / 合成语音校准、试讲 |

### WHAT / HOW 分界线（判 executor 的唯一标尺）

```
讲什么内容（WHAT：课程框架 / 范围 / 深度 / 价值取向）   → human_driver  🅰
怎么呈现（HOW：脚本化 / 标注 / 同步 / 聚合 · 纯认知加工） → ai_auto      🅱
物理产出（菜品：录屏 / 配音 / 真人讲）                   → human_exec   🅲
```

### 让位三处（与「不能伪造」同源）

AI 可**独断**的只有**认知加工**（拆 / 排 / 写 / 标）。命中以下任一，executor 必**不为 `ai_auto`**：

1. **世界真相** —— 需 ground truth / 外部数据背书 → 走 Π2 source_kind + 数据 snapshot（不得 llm_inference 冒充 official）
2. **价值判断** —— 取舍 / 优先级 / 对错 → Ω6 ambiguity-escalation + WM hard_constraint escalate（升 `human_driver`）
3. **物理执行** —— 真实世界动作 → `human_exec`（AI 只出工序卡，菜品由人做）

> 三处让位 = 「不能伪造和跳过」在主体维度的投影：AI 不假装拥有它没有的真相 / 权柄 / 手脚。

---

## §8 · 治理矩阵（admission gate · 23 元家族同栈）

所有元家族 admission gate 走同栈（`schema_only_with_anchor` 当前 · v0.5 升 `admission_runtime_full`）。

**3 签字模式**：

| 模式 | 必签 | 用于 |
|---|---|---|
| **single** | any_authorized | 跑 audit / 加 caller |
| **strict_double** | 2 角色（如 pm + eng）| 改 atom / 改 gate / 改 topology |
| **strict_triple** | 3 角色（如 pm + eng + security）| 改 constitution / 改 critical 公设 |

**典型签字矩阵示例**（spec_driven_cicd）：

```yaml
sign_off_matrix:
  modify_constitution:         { signers: [pm, eng, security], strict_triple: true }
  modify_interception_gate:    { signers: [pm, eng], strict_double: true }
  modify_system_topology:      { signers: [eng, ops], strict_double: true }
  add_caller:                  { signers: [pm], single: true }
  run_pipeline:                { signers: [any_authorized], single: true }
```

---

## §9 · 自指 dogfood（理论 + 钉自己满足自己）

### 理论层

`UNIFIED_AXIOMS_v0_4.md` §0 自身的 envelope 满足 Ω3 + Π1 + Π2：
- produced_by / produced_for / source_intent ✅
- confidence: 0.85 ✅
- expires_at + freshness_class ✅
- source_kind ✅

### 钉子层

每锻一颗新钉 · 它自身必满足 16 公设：
- Ω 检查 → a7 self_audit 真跑
- Π 检查 → quality_check 真扫 envelope 时间字段

### 操作手册自身

**本文** §0 envelope 已含全部 Π 字段 · 这是真自指。

---

## §10 · 22 已有家族 retrofit 优先级

| 优先 | 家族 | 缺什么 |
|---|---|---|
| **P0** | seo_engine/seo_article_writer | 全缺 Ω7-10 + Π1-6 → 已有 v2_cea + v3_omega · 待 v4_alt |
| **P0** | spec_driven_cicd_orchestrator | 缺 Π1 expires_at + Π4 sunset |
| **P1** | architecture_forge | 缺 sequence/er diagram canonical + Π2 source_kind |
| **P1** | interaction_design_orchestrator | 缺 wireframe_svg medium + Π1 expires |
| **P2** | 其余 18 家族 | pilot caller 接入时一并升 |

---

## §11 · 工具速查

```bash
# 锻新钉
cd /Users/trine/windborneos/NailForge
mkdir -p warehouse/<area>/<family>/{active/{organ_nails,action_nails,dogfood_fixtures},.harness/hooks,draft,deprecated,retired}

# 跑 quality_check
cd warehouse/<area>/<family>/
python3 quality_check.py

# 看依赖图
python3 governance/build_family_graph.py
cat governance/family_graph.json | jq '.summary'

# 看钉子全景
cat docs/nailforge_capability_topography.md

# 看 23 元家族矩阵
cat theory/0_atomic_base/META_FAMILY_PATTERN.md | grep "^|"

# 查公设
cat theory/1_unified_axioms/UNIFIED_AXIOMS_v0_4.md  # 16 真原子
cat theory/0_atomic_base/ATOMIC_THEORY.md        # A1-A9 / M1-M22

# 跑 A/B 实验
warehouse/quality_assurance/ab_test_orchestrator/  # 第 23 元家族 · 横切

# 看历史锻造
docs/archive/dogfood_history/      # 27 份出厂审 + dogfood
docs/archive/ab_experiments/        # 2 轮真 A/B
```

---

## §12 · 常见反模式（不要这么干）

| ❌ 反模式 | ✅ 正确 |
|---|---|
| 不跑 quality_check 就标 GO | 必 10/10 真跑 |
| L2 出厂审打 100 分但没真验 | 给 60-85 真实区间 · 含 ≥3 风险 |
| L3 fixture 全 mock_run · 标 ship | 至少 1 真跑（even mini case）|
| 跨族改 anchor id 不通知下游 | 走 Π5 cascade notification |
| confidence 写 1.0 没 verifier | Ω5 + Π2 双约束：必降到 0.95 或 0.65 |
| canonical_skeleton 缺 table 不声明 | Ω7 + Ω8 必显式 omit + rationale |
| envelope 没 expires_at | Π1 必有 · 不知就标 "evergreen" |
| 改 admission gate 没双签 | strict_double 是硬约束 · 不能绕 |
| 钉子修 bug 后没 patched_in family_map | M15 失败归因律 · 必入 K |

---

## §13 · 一句话总结

> NailForge 锻造 = **5 维原子 + 9 atom 同构 + 16 公设双横切（Ω + Π）+ 三段式 ship + 23 元家族同栈 admission**。
>
> 每颗钉 · 自带：**生产时刻诚实 (Ω) + 生命周期诚实 (Π) + 真扎根背书 (≥5 真原料) + 真可证伪 (反例 ≥2) + 真审计 (3 派 + dogfood + grep)**。
>
> 本手册自身满足 16 公设 · 这是真自指 dogfood。
>
> **从此每一颗钉 · 都是"真能被信赖的 AI 工具"**。
