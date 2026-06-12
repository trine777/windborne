---
# windborne · nailforge · forge_runtime · 土 agent（earth）· 一致性审查 + 刻录 agent
# harness 契约文档 — 锻自 NailForge `harness_engineering.S0.3-E0-A1-L1`（a1→a9 流水线 + a* 自检禁伪）
# 五行 agent 之一：fire（锻造）→ earth（审查 + 刻录）→ {water / wood / metal …}
service: nailforge
runtime: forge_worker (Python) + LangGraph
agent: earth
phase: auditing            # ForgeJob.phase = auditing 时本 agent 持有 graph
role: [consistency_audit, atomic_theory_conformance, engrave]
governance_profile: agent_admission   # M16（同 harness_engineering family）
forged_with:
  organ_nail: harness_engineering.S0.3-E0-A1-L1
  pipeline: "a1 accept → a2 baseline → a3..a6 design → a7 self_audit(禁伪) → a8 assemble → a9 forge_agent_contract"
  rubric_source: theory/0_atomic_base/ATOMIC_THEORY.md (Tier0-T 认知原子论 · S2-E0-A2-L1)
envelope:
  producer: claude-opus-4-8[1m]
  produced_at: "2026-06-09T00:00:00Z"
  confidence: 0.78   # 角色/独立性/路由/计费锚点/rubric 推导高确信；★ 审 model 选型 + Tier0-T rubric 阈值常量为 TBD（见 §9）拉低
  audience: [forge_runtime_engineer, langgraph_author, tech_lead_reviewing_self_eval_independence, ops_on_call]
authority_chain:
  - "CANONICAL 契约（任务强约束 · 逐字遵循 · 共享不得改名）：栈 / ForgeState / 路由 / 计费 commit 在 engrave / earth=独立更强模型 / 判据来自 Tier0-T"
  - "Tier0-T 认知原子论 = rubric 理论源：theory/0_atomic_base/ATOMIC_THEORY.md（A1 五态 / A2 五转换 / A3 状态链 / A5 内容面桥 / A7 分子键 / A9 禁伪 / M1-M3 原子签名）"
  - "harness_engineering 流水线 = 锻造方法：a7 self_audit_9_practices（判节点范式）+ a9 forge_agent_contract（hooks/admission 范式）+ a8 assemble（产物组装）"
  - "L3 工程对齐：tech_design.md §1.3 状态机 / §2.2 计费钩子 / §5.2 reserve-commit-release + ErrResNotHeld / §9 产品 4 项 TBD（earth 不臆造）"
invariants_locked:   # 不改名（CANONICAL 强约束 · 与 tech_design.md 共享同名不得分叉）
  - commit_at_engrave            # 计费 commit 锚在 engrave（土刻录通过），ref_no=forge_id
  - ErrResNotHeld                # late-commit-after-release 终态守卫：reservation 已 released 的迟到 commit 拒绝，永不复扣
  - earth_independent_model      # earth = 独立更强模型（非 fire 同一个），防自评虚高
  - reforge_count_max_3          # fail & reforge_count<3 回 fire(+1)；==3 → escalate 用户
  - audit_error_escalates        # earth 出不了 verdict → escalate（不自动判过 / 不自动判败）
  - no_fabrication               # a9/A9 禁伪：rubric 判据不对手册打勾，用 Tier0-T 理论推理判
---

# 土 agent（earth）· 一致性审查 + 刻录 · harness 契约

> 本文档是 windborne nailforge 锻造运行时（forge-worker + LangGraph）**五行 agent** 中 **土（earth）** 的 harness 契约。
> 锻自 NailForge `harness_engineering.S0.3-E0-A1-L1`，按 a1→a9 流水线展开，a* 自检禁伪（A9 元自指 + a7 判节点 + a9 admission 范式）。
> **角色一句话**：earth 是流水线的**判节点 + 末端刻录**——审 `nail_candidate` 的①意图一致性②认知原子论符合性，通过则**刻录**（engrave：①billing 回调 commit（终态守卫）②forge_commit_intents 先行意图 ③skills 落库；✅已裁决 FORGE_DOMAIN_RESOLUTION R2/SYSTEM_DESIGN 土域§2: 先 commit 后落 skills），不过则出**结构化 defects** 退火回 fire 重锻。
> **独立性是承重设计**：earth 用**独立 agent + 更强模型**，与 fire 锻造者分离，防自评虚高；符合性是「**用 Tier0-T 理论推理判**」，不是对 9 实践手册逐条打勾。
> **冲突裁决**：CANONICAL 契约 > Tier0-T 理论源 > harness 流水线方法 > L3 工程对齐。产品 4 项（§9）未拍板前**不臆造**（守 a9 禁伪 + tbd_must_not_fabricate）。

```mermaid
flowchart LR
  FIRE["fire agent\n(锻造者 · 生成 nail_candidate)"] -->|"ForgeState.nail_candidate\n+ forge_spec"| EARTH

  subgraph EARTH["土 earth agent (phase=auditing · 独立更强模型)"]
    direction TB
    PRE["pre-hook\nload Tier0-T rubric + forge_spec"] --> J1["judge 1\n意图一致性\n(对 forge_spec 原意图)"]
    J1 --> J2["judge 2\n认知原子论符合性\n(Tier0-T rubric 推理判)"]
    J2 --> V{"audit_verdict"}
  end

  V -->|"pass"| ENG["engrave\n①billing 回调 commit(终态守卫)\n②forge_commit_intents ③skills 落库\n(★ 计费在此 · ✅R2 先 commit 后落 skills)"]
  V -->|"fail & reforge_count<3"| RF["回 fire (+1)\n带 defects critique"]
  V -->|"fail & reforge_count==3"| ESC1["escalate 用户\noptions abort_no_charge | accept_best_effort"]
  V -->|"audit_error (出不了 verdict)"| ESC2["escalate\n不自动判过 / 不自动判败"]

  RF -.->|"reforge"| FIRE
  ENG --> NEXT["next phase\n(water / wood / metal …)"]

  classDef money fill:#D4AF37,stroke:#445A7A,color:#1a1a1a;
  classDef esc fill:#fde2e2,stroke:#b00,color:#1a1a1a;
  class ENG money;
  class ESC1,ESC2 esc;
```

---

## 0. admission（入场）/ exit（出场·路由）/ phase

### 0.1 admission — 何时 earth 持有 graph
- **入场前置**：`ForgeState.nail_candidate` 在（fire 已产出候选），且 `ForgeJob.phase == auditing`。
- **入场即载**（pre-hook，§5）：Tier0-T rubric（从 ATOMIC_THEORY 派生的可操作判据，§4）+ 本次 `forge_spec`（原意图，作意图一致性的基准）。
- **admission 守卫**：`nail_candidate` 缺失 → 不是 earth 的合法入场，属上游 fire 契约违例，按 `audit_error` 处置（escalate，不在 earth 内静默生成候选——守 A9 禁伪：earth 不锻造，只判 + 刻录）。

### 0.2 exit — 路由（CANONICAL · 逐字遵循）

| verdict | 条件 | 路由目标 | 副作用 |
|---|---|---|---|
| **pass** | 意图一致 ∧ 原子论符合 | **engrave** | ①billing 回调 commit（终态守卫，`wallet.commit(ref_no=forge_id)`，★ 计费在此）②forge_commit_intents 先行意图 ③skills 落库（✅已裁决 FORGE_DOMAIN_RESOLUTION R2/SYSTEM_DESIGN 土域§2: 先 commit 后落 skills）→ next phase |
| **fail** | 任一判不过 ∧ `reforge_count < 3` | **fire(+1)** | 带 `defects[]` critique 回 fire；`reforge_count += 1`；**不计费** |
| **fail** | 任一判不过 ∧ `reforge_count == 3` | **escalate 用户** | options：`abort_no_charge`（不扣）/ `accept_best_effort`（扣费并标"未完全符合"）|
| **audit_error** | earth 自身出不了 verdict（LLM 失败 / rubric 不可判 / 输入残） | **escalate** | **不自动判过、不自动判败**；reservation 维持 held（不 commit 不 release，等人工） |

- `fire → earth → {pass→engrave | fail&<3→fire(+1) | fail&==3→escalate | audit_error→escalate}`（CANONICAL 路由表，与 §3 LangGraph 边一一对应）。
- **engrave 是计费锚点**：commit 只在 engrave 触发，ref_no=forge_id；这是 earth 与 tech_design.md §2.2「成功才 commit」的 runtime 落点（计费不再锚在 DeepSeek pipeline 末端，而锚在**土审通过 + 刻录**这一步，见 §6）。

### 0.3 phase 映射
- `ForgeJob.phase`：`forging`(fire) → **`auditing`(earth)** → next。earth 持锁期间 phase=auditing；engrave 成功后翻 phase（或 forge_jobs.status→done，见 §6 计费对齐）。

> 本节先落 admission/exit/phase 骨架；§3 给 LangGraph 拓扑，§4 展开 rubric，§5 给 hooks，§6 对齐计费。

---

## 1. I/O 契约（ForgeState 字段 · earth 读 / 写）

> earth 是 LangGraph 节点，读写共享 `ForgeState`（与 fire 同一个 state 对象，**不得改名共享字段**）。本节列 earth **读**（input）与 **写**（output）的字段，标明哪些是 earth 唯一可写。

### 1.1 earth 读入（input · 来自 fire / forge_spec）
| 字段 | 类型 | 来源 | earth 用途 |
|---|---|---|---|
| `forge_spec` | object | 锻造请求（forge_jobs.spec 快照） | **意图一致性基准**（judge 1 拿它对 candidate）；★ spec 形态 = tech_design §9① TBD |
| `nail_candidate` | object | fire 末端产出 | 被审对象（atom 签名 / state_chain / content_facet / composition / 产物体）|
| `reforge_count` | int (0..3) | LangGraph state（fire 自增） | 决定 fail 路由：<3 回 fire / ==3 escalate |
| `forge_id` | uuid | ForgeJob.id | engrave 时 `wallet.commit(ref_no=forge_id)` 的关联键 |
| `reservation_id` | uuid | fire 阶段 reserve 挂上 | engrave commit / escalate release 的目标（by-id → account_db）|
| `prior_defects` | array | 上一轮 earth 写、fire 已消费 | 仅作上下文（判 fire 是否真的修了上轮 defect）|

### 1.2 earth 写出（output · earth 唯一可写）
```yaml
audit_verdict:                  # earth 的核心产出
  pass: bool                    # 两判全过 = true
  intent_consistency:           # judge 1
    verdict: pass | fail
    rationale: string           # 用 forge_spec 原意图推理，非打勾
  atomic_conformance:           # judge 2（Tier0-T rubric）
    verdict: pass | fail
    rubric_scores:              # §4 五维（理论派生 · 非 9 实践手册）
      state_chain_coherent:     { pass: bool, evidence: string }   # A1/A3
      content_facet_bridged:    { pass: bool, evidence: string }   # A5
      atom_signature_complete:  { pass: bool, evidence: string }   # M1/M2/M3
      axiom_coverage:           { pass: bool, evidence: string }   # A6/A7 公设覆盖
      no_fabrication:           { pass: bool, evidence: string }   # A9 禁伪
  defects:                      # fail 时非空（结构化 critique 回 fire）
    - id: string                # DEF-NN
      dimension: string         # intent | state_chain | content_facet | atom_signature | axiom_coverage | fabrication
      severity: hard | soft
      symptom: string           # 哪里不符
      theory_ref: string        # 引哪条 Tier0-T（如 A5 / M1 / A9）
      remediation_hint: string  # 给 fire 的修补方向（不替 fire 锻）
  route: engrave | reforge | escalate | audit_error   # = §0.2 路由结论
finalized_nail:                 # 仅 pass 时写（engrave 的定稿体）
  ...                           # = nail_candidate + earth 盖章（audit_verdict 摘要 + engraved_at + ref_no=forge_id）
```

- **唯一可写约束**：earth **只写** `audit_verdict` + (pass 时) `finalized_nail`；**绝不改写** `nail_candidate` 本体（守独立性——earth 不替 fire 锻，只判 + 盖章；改 candidate 等于自己锻造自己审，破坏独立性）。
- **defects 是给 fire 的契约**：每条 defect 带 `theory_ref`（引 Tier0-T 条目）+ `remediation_hint`（方向，非成品），fire 据此退火重锻。这实现 CANONICAL「带 defects critique 回 fire」。

---

## 2. 角色：两件事 + 刻录（construction.kernel）

earth 审 `nail_candidate` **两件事**，全过才刻录：

### 2.1 ① 意图一致性（judge 1 · 对 forge_spec 原意图）
- 基准 = `forge_spec`（原意图快照，pre-hook 载入）。
- 判：candidate **做出来的东西**是否仍是 spec **想要的东西**——是否漂移（fire 跑偏锻了别的）、是否偷工（spec 要的能力 candidate 缺）、是否越界（candidate 多了 spec 没要的、可能引入风险）。
- **不是 schema 校验**：schema 合法但意图漂移仍 fail（如 spec 要"会议纪要解析钉"，fire 锻出"通用文本解析钉"——schema 对，意图偏）。
- 用理论推理判：对照 forge_spec 推 candidate 的 atomic_theory.formula 是否还覆盖原意图的状态链（§4 judge 2 与此互验）。

### 2.2 ② 认知原子论符合性（judge 2 · Tier0-T rubric）
- 拿 **Tier0-T 认知原子论**做 rubric（§4 展开理论→rubric 的可操作化）。
- **用理论推理判，不对手册打勾**（A9 禁伪）：不是「9 实践逐项 pass/weak/missing」式打分，而是「这个 nail 的状态链是否真的连贯、内容面跳变处是否真有桥接原子、原子签名是否完整、是否凭空生成了公设/原子」——是符号学 + 认知理论 + 原子论的**推理判定**。
- 这是 earth 区别于 fire 自审的本质：fire 可能"自我感觉良好"，earth 用独立更强模型 + 理论 rubric 戳破虚高。

### 2.3 刻录（engrave · pass 时）
- 两判全过 → engrave：① billing 回调 commit（终态守卫；经 `POST /internal/forge/:id/billing{commit}`，控制面执行 `wallet.commit(ref_no=forge_id)`，★ 计费锚点）② `forge_commit_intents` 先行意图 ③ skills 落库（`finalized_nail` → skills 行 + forge_jobs.status=done，同一 tx，见 §6）。✅已裁决 FORGE_DOMAIN_RESOLUTION R2/SYSTEM_DESIGN 土域§2: 先 commit 后落 skills。
- 不过 → 不刻录、不计费，出 defects 退火（§0.2）。
- **刻录 = 状态链的「成」**：earth 的 judge 是「判」（构→判），engrave 是「判→成」的临门一脚——这也是为何计费锚在 engrave 而非 fire：付费买的是**通过审查的定稿**，不是 fire 的草稿。

---

## 3. LangGraph 拓扑（engineering.kernel · 节点 + 边）

> earth 在 forge graph 中是一个 **judge 节点 + 条件路由**。栈 = forge-worker (Python) + LangGraph，与 fire 共享 `ForgeState`。

```mermaid
flowchart TD
  N_ENTRY(["earth 节点入口\nphase=auditing · pre-hook 载 rubric + forge_spec"])
  N_ENTRY --> N_J1["judge_intent\n(forge_spec vs nail_candidate)"]
  N_J1 --> N_J2["judge_atomic\n(Tier0-T rubric 五维)"]
  N_J2 --> N_MERGE["assemble audit_verdict\n(pass = 两判全过)"]
  N_MERGE --> COND{"conditional_edge\n(route_after_audit)"}

  COND -->|"route==engrave"| N_ENG["engrave 节点\nforge_db 定稿 tx + wallet.commit(ref=forge_id)"]
  COND -->|"route==reforge"| E_FIRE(["→ fire 节点 (+1, defects)"])
  COND -->|"route==escalate"| N_ESC["escalate 节点\n(reforge==3: abort|accept_best_effort)"]
  COND -->|"route==audit_error"| N_ERR["escalate 节点\n(hold · 不 commit 不 release · 等人工)"]

  N_ENG --> NEXT(["→ next phase"])
```

### 3.1 节点（LangGraph nodes）
| node | 输入 state | 输出 state | 模型 |
|---|---|---|---|
| `earth_judge_intent` | forge_spec, nail_candidate | audit_verdict.intent_consistency | **独立更强模型**（§7）|
| `earth_judge_atomic` | nail_candidate, rubric | audit_verdict.atomic_conformance | **独立更强模型**（同上）|
| `earth_assemble_verdict` | 两判 | audit_verdict{pass, defects, route} | （纯逻辑 / 轻 LLM 合流）|
| `earth_engrave` | finalized_nail, forge_id, reservation_id | forge_db 写 + commit | （工程 · 非 LLM）|
| `earth_escalate` | audit_verdict / audit_error | 挂起 + 通知用户 | （工程 · 非 LLM）|

### 3.2 条件边（conditional_edge · = §0.2 路由表）
```python
# route_after_audit(state) -> Literal["engrave","reforge","escalate","audit_error"]
def route_after_audit(state: ForgeState) -> str:
    v = state["audit_verdict"]
    if v.get("route") == "audit_error":      # earth 出不了 verdict
        return "audit_error"                 # → escalate(hold)，不自动判过/判败
    if v["pass"]:
        return "engrave"                     # 两判全过 → 刻录 + commit
    if state["reforge_count"] < 3:
        return "reforge"                     # 带 defects 回 fire(+1)
    return "escalate"                        # ==3 → 用户选 abort|accept_best_effort
```
- **判 audit_error 优先于 pass/fail**：earth 必须先确认"我能判"，才谈"判过/判败"——守 `audit_error_escalates`（出不了 verdict 绝不退化成默认 pass 或默认 fail）。
- `reforge_count` 的 +1 由 **fire 入口**做（earth 只读它决路由），避免双写竞争。

> §4 展开「理论符合性」的可操作化（Tier0-T → rubric）；§5 hooks；§6 计费；§7 独立性如何保障。

---

## 4. 认知原子论符合性 rubric（★ 理论 → 可操作化）

> 这是本文档的承重内容：**rubric 不是凭空写的检查表，而是从 Tier0-T 认知原子论逐条派生**（A9 元自指：判据本身可被理论描述）。判据来自符号学（面分类法 = DOLCE + Ranganathan）+ 认知理论（信息五态）+ 原子论（原子 = 转换×对象面）。
> 每一维 rubric 都标 **理论源（哪条公设/机制）** + **可操作判据（earth 实际怎么推理判）** + **fail 触发**。这回答 CANONICAL「展开这套 rubric 怎么从理论生成」。

### 4.0 理论 → rubric 的派生原则
Tier0-T 把任何 nail 刻画为 `state_chain + content_facet_transitions + atoms[signature] + bridges + composition`。**符合性 = 这五件事内部自洽 + 互相不矛盾 + 不凭空增**。earth 的 rubric 就是把"自洽/不矛盾/不凭空"翻译成五维可推理的判据：

| rubric 维 | 理论源（Tier0-T 条目） | 它在管什么 |
|---|---|---|
| ① state_chain 连贯 | A1 信息五态 + A3 状态链约束 | 无→生→构→判→成 主链不跳跃、不断裂 |
| ② content_facet 桥接 | A5 内容面转换律（+ M3 面分类法）| L→K→C→D→M 跳变处有显式 `变(transform)` 桥接原子 |
| ③ atom 签名完整 | M1 原子结构 + M2 方式核心集 + M3 三面 | 每个原子 = (转换型, 方式, 内容·结构·载体) 三段齐全 |
| ④ 公设覆盖 | A6 三层分离 + A7 分子键三协议 | 不跨层违反；分子/原子边界面·态·型协议成立 |
| ⑤ 禁伪 | A9 元自指（禁凭空生成）+ [SUBSTANCE] 形质 | 不凭空造公设/原子；形达标不冒充质达标 |

### 4.1 维① state_chain 连贯（A1 + A3）
- **理论源**：A1 主链 `无→生→构→判→成`（不可跳跃）；A3 前一步输出状态 = 后一步输入状态，违反即非法链路。
- **可操作判据**（earth 推理，非打勾）：
  1. 取 candidate 的 `atomic_theory.state_chain`，逐对相邻 `(sᵢ, sᵢ₊₁)` 检查是否 ∈ A3 合法转换集（正向主链 / 逆向 构→生·判→构 / 侧向 存 / 循环 同→同）。
  2. 端到端：链是否真从「无/生」起、到「成」止（不能停在「构」却声称交付）。
  3. 与 judge 1 互验：state_chain 的「成」是否就是 forge_spec 要的产物状态。
- **fail 触发**：出现 A3 禁止的跳跃（如 生→成 跳过构/判）、或链未达「成」却 pass、或声明的 transform_type 与状态变迁不符（M2：构应 生→构，判应 构→判）。
- **defect 例**：`{dimension: state_chain, theory_ref: A3, symptom: "a3→a5 声明 构→成，跳过判节点", remediation_hint: "在 a4 补 判(audit) 原子或显式声明侧向存储"}`。

### 4.2 维② content_facet 桥接（A5 + M3）
- **理论源**：A5——相邻原子内容面不同时，中间必须有显式 `变(transform)` 桥接原子；M3 面分类法（内容面 L/C/D/K/M/Y × 结构面 × 载体面）。CANONICAL 点名的 **L→K→D→M** 正是内容面主路径。
- **可操作判据**：
  1. 取 `content_facet_transitions`（如 `L → K → D → M`），逐个面变化点（L→K、K→D、D→M）检查 candidate 的 `bridges[]` 是否声明了对应的 `变` 桥接原子（A5 桥）。
  2. 面推断按 A7 字段面优先级（显式标注 > atomic_theory 声明 > atom 签名 > 名称推断）——earth 不能只看字段名瞎猜面，要回 atom 签名（A7 名称推断可能冲突）。
  3. C→D 特判（A5）：不是纯信息转换，必须经载体面 api/system（副作用 A4），不能当成内存内直转。
- **fail 触发**：面跳变处缺桥接原子（A5 反例）、或桥接原子的 transform_type 不是 `变`、或 C→D 未经载体面。
- **defect 例**：`{dimension: content_facet, theory_ref: A5, symptom: "K→C 直连无桥接（业务语义→技术语义缺 变(transform)）", remediation_hint: "插入 变(transform, K→C) 原子"}`。

### 4.3 维③ atom 签名完整（M1 + M2 + M3）
- **理论源**：M1 原子 = `转换(方式, 内容·结构·载体)`；M2 五类转换的 ~25 方式核心集；M3 三面组合。
- **可操作判据**：每个原子的签名三段齐全且自洽——
  1. `transform_type` ∈ {保/变/构/判/生}（A2）。
  2. `method` 属该 transform_type 的方式集（M2：如 `构` 配 extract/filter/parse/merge…；`判` 配 check/verify/match…）——方式与转换型错配即 fail（如声明 `判(create)`，create 是 `生` 的方式）。
  3. `object` 三面 `内容·结构·载体`（L·t·m 式）齐全，无缺面。
- **fail 触发**：缺 transform_type / 缺方式 / 缺任一面 / 方式与转换型错配 / 用了核心集外且未声明长尾的方式（M2：长尾按需扩展但要显式）。
- **defect 例**：`{dimension: atom_signature, theory_ref: M2, symptom: "a6 声明 判(generate)，generate 属 生 不属 判", remediation_hint: "改 判(validate) 或将该步重标为 生 原子"}`。

### 4.4 维④ 公设覆盖（A6 + A7）
- **理论源**：A6 三层分离（物理/化学/工程，每层只依赖下层，原子不携带领域信息）；A7 分子键三协议（面·态·型）——当 candidate 是 organ_nail（编排多 action_nail）或 technique（编排多 organ）时适用。
- **可操作判据**：
  1. A6：原子层不混入领域信息（领域只在第 2 层钉子的 schema/prompt 绑定）；不跨层违反。
  2. A7（若 candidate 含 composition / call_chain）：相邻节点的**面协议**（上游接口输出面 = 下游首端输入面，否则有桥）、**态协议**（每分子独立状态链，边界 外→无 重置）、**型协议**（上游 output schema 覆盖下游 required input）。
  3. composition 与 atomic_theory.formula 一致（call_chain 拓扑 = 声明的分子式）。
- **fail 触发**：原子携带领域信息（A6 违反）、分子键三协议任一不成立且无桥接、composition 与 formula 不符。
- **defect 例**：`{dimension: axiom_coverage, theory_ref: A7, symptom: "organ_A 终端面=K，organ_B 首端输入面=L，无桥接且无声明面解决", remediation_hint: "插 变(transform,K→L) 或在 io_schema.output 声明 L 接口字段"}`。

### 4.5 维⑤ 禁伪（A9 + [SUBSTANCE]）
- **理论源**：A9 元自指（理论可被自身工具演化，但**禁凭空增改**——加公设/原子必须走 M7 推演，不允许凭空）；[SUBSTANCE] 形质二分（锻造只产形；质不能被"执行一步造出来"，只能填充）。
- **可操作判据**（earth 最锋利的一刀，也是与 fire 自审的本质区别）：
  1. candidate 是否**凭空声明了不存在的公设/机制/原子**（fire 为了"显得完整"硬编的）——比对 Tier0-T 既有 A/M 编号，新声明须有 M7 推演痕迹。
  2. **形 vs 质**：candidate 的 schema/atom 签名齐全（形达标）≠ 内容真实有料（质达标）。fire 常见虚高 = 形漂亮但质空（[SUBSTANCE]：每次 dogfood 全 mock_run / confidence 偏低）。earth 判 candidate 的 `substance.context_sources` 是否真声明了质源，还是空壳套形。
  3. 自评分数是否与证据匹配（fire 给自己打高分但 evidence_artifact 指向空 / 循环引用）。
- **fail 触发**：凭空增公设/原子（违 A9）、形达标但质空且未声明 TBD（冒充完成）、自评分与证据不符。
- **defect 例**：`{dimension: fabrication, theory_ref: A9, symptom: "candidate 声明 atom a7 覆盖 forge_spec 全意图，但 substance.context_sources 为空、evidence 自引用", severity: hard, remediation_hint: "或补真实质源声明，或诚实标 TBD/partial（禁形冒质）"}`。

### 4.6 rubric 判定合成
- judge 2（atomic_conformance）`pass` ⟺ 五维全 pass。任一维 hard fail → judge 2 fail。
- judge 2 + judge 1（intent）**都 pass** ⟺ `audit_verdict.pass = true` → engrave。
- **理论 rubric 是"推理判"不是"加权打分"**：不设 75 分线那种阈值（那是 fire 自审 a7 的 9 实践打分法）。earth 对每维给 pass/fail + 理论引证 rationale；这正是 CANONICAL「用理论推理判，不是对手册打勾」的落地。
  - 对比：harness `self_audit_9_practices`（a7）是 fire 侧自审范式（9 实践加权 ≥75 分）；earth 的原子论 rubric 是**独立、更强、理论推理式**的第二道判，两者范式不同、模型不同（§7）——这是防自评虚高的结构性设计。

---

## 5. hooks（runtime governance · 锻自 harness a9 forge_agent_contract 范式）

> hooks 形态对齐 `forge_agent_contract` 的 `runtime_enforcement`（pre_action / pre_commit / pre_release）。earth 的 hook 是 LangGraph 节点的 pre/post 钩子。

### 5.1 pre-hook（earth 节点入口 · 载判据）
```yaml
earth_pre_hook:
  triggers_on: [enter_node(earth), phase==auditing]
  loads:
    - tier0t_rubric:      # Tier0-T → 五维 rubric（§4），作 judge 2 的判据
        source: theory/0_atomic_base/ATOMIC_THEORY.md
        derive: [A1,A3,A5,M3,M1,M2,A6,A7,A9,SUBSTANCE]   # §4 各维理论源
    - forge_spec:         # 原意图，作 judge 1 的一致性基准
        source: ForgeState.forge_spec
  guards:
    - assert ForgeState.nail_candidate is present      # admission 守卫（§0.1）
    - assert ForgeState.reservation_id is present      # engrave/escalate 都要它
    - on_missing -> route=audit_error (escalate, 不静默补)
```

### 5.2 post-hook（earth 节点出口 · engrave 或 defects 回写）
```yaml
earth_post_hook:
  on route==engrave:
    - write finalized_nail -> forge_db (skills + forge_jobs.status=done, 同一 tx)
    - trigger wallet.commit(reservation_id, ref_no=forge_id)   # ★ 计费（§6）
    - guard: pre_commit_hook (见 §5.3)
  on route==reforge:
    - write audit_verdict.defects[] -> ForgeState   # 回写 critique 供 fire 消费
    - NO commit / NO release                          # 不计费
  on route==escalate (reforge==3):
    - surface options [abort_no_charge | accept_best_effort] -> user
    - on abort_no_charge   -> wallet.release(reservation_id)   # 不扣
    - on accept_best_effort-> wallet.commit(reservation_id) + mark finalized_nail.conformance="best_effort_未完全符合"
  on route==audit_error:
    - HOLD: NO commit / NO release    # reservation 维持 held，等人工裁决（不自动判过/判败）
    - alert ops (page)
```

### 5.3 pre_commit_hook（终态守卫 · 守 ErrResNotHeld · 不改名）
```yaml
pre_commit_hook:   # 锻自 harness pre_release_hooks 的 late-commit-after-release 守卫
  purpose: "engrave 触发 commit 前，对 late-commit-after-release 兜底"
  checks:
    - reservation_id state == held ?
    - if state == released (已被 TTL sweep release) -> wallet.commit 返回 ErrResNotHeld
      -> 永不复扣；job 维持/翻 failed(ttl_release)；late_commit_rejected_total++
  invariant: ErrResNotHeld   # 与 tech_design.md §5.2 / db_interaction_forge.mmd 共享同名
```
- 这把 CANONICAL「commit 在 engrave；late-commit-after-release 守卫 ErrResNotHeld」落成 earth post-hook 的 pre_commit 检查：**engrave 想 commit，但若 reservation 已 released（worker 假死被 TTL sweep 抢先），commit 撞 ErrResNotHeld，永不复扣**（见 §6）。

### 5.4 violation_policy（同 harness M16）
| 违规类 | 处置 |
|---|---|
| hard defect（rubric hard / 意图严重漂移）| fail → reforge 或 escalate（§0.2 路由）|
| soft defect | 计入 defects，仍可能整体 fail，但优先级低 |
| cognitive_uncertainty（earth 拿不准能否判）| **escalate_human**（= audit_error，绝不自动判）|

---

## 6. 计费对齐（★ commit 在 engrave · 与 tech_design.md 的 runtime 落点）

> CANONICAL：**计费 commit 在 `engrave`**（土刻录通过时，ref_no=forge_id）。本节说明这与现有 `tech_design.md §6` billing flow 的关系——**runtime 层把"成功才 commit"的锚点精确钉在"土审通过 + 刻录"这一步**。

### 6.1 锚点迁移（pipeline-commit → engrave-commit）
- tech_design.md §6 的 billing flow 把 commit 画在「DeepSeek pipeline 全步 ok」后。**forge_runtime（本 agent 层）收窄为**：pipeline 产出只是 `nail_candidate`，**真正"成功"= earth 两判全过 + engrave**。故 commit 锚点 = **engrave 节点**，不是 pipeline 末端。
- 因此「成功判定」（tech_design §9③ TBD）在 runtime 层得到一个**写实答案**：成功 ⟺ earth `audit_verdict.pass`（意图一致 ∧ 原子论符合）→ engrave。这是对 §9③ 的 runtime 落地（但具体 rubric 阈值仍 TBD，§9）。

### 6.2 三条钱路（与 §5.2 post-hook 对齐）
| earth 路由 | 钱路 | 不变量 |
|---|---|---|
| **engrave (pass)** | `wallet.commit(reservation_id, ref_no=forge_id)` → 扣 500c（或首免 commit_free quota-=1）| `commit_at_engrave` |
| **escalate · abort_no_charge** | `wallet.release` → 不扣（reserved 归还）| `reforge_count_max_3` 耗尽分支 |
| **escalate · accept_best_effort** | `wallet.commit` → 扣费 + 标"未完全符合"| 用户显式接受才扣 |
| **reforge (<3) / audit_error** | 既不 commit 也不 release（hold）| reservation 维持 held 跨 reforge 轮次 |

### 6.3 late-commit-after-release 守卫（ErrResNotHeld · 不改名）
- engrave 触发 commit 时走 §5.3 `pre_commit_hook`：若 reservation 已被 account 端 TTL sweep `released`（worker/earth 假死超 10m），则 `wallet.commit` 撞**终态守卫 ErrResNotHeld**，**永不复扣**，job 翻 `failed(ttl_release)`。
- 与 tech_design.md §5.2 / `state_forge_job.mmd` / `flow_forge_billing.mmd` 的 ErrResNotHeld **完全同名同义**（CANONICAL「不得改名」）。runtime 层新增的只是：commit 的**发起点从 pipeline 末端移到 engrave**，守卫语义不变。

### 6.4 reforge 期间钱不动（承重）
- fail & reforge_count<3 回 fire：**不 release 不 commit**，reservation 维持 held 跨多轮 reforge（最多 3 轮，全在一个 reservation TTL 窗口内）。这避免每轮 reforge 反复 reserve/release 抖动钱包。
- **TTL 窗口**（✅已裁决 SYSTEM_DESIGN ④C19）：3 轮 reforge + earth 审 可能逼近 reservation TTL；不上续约机制，`RESERVATION_TTL` 调 **15m** 覆盖 p95。若仍超窗被 TTL sweep release，则后续 engrave 的 commit 撞 ErrResNotHeld → failed(ttl_release)（接受偶发）。

---

## 7. 独立性如何保障（★ 防自评虚高 · 结构性设计）

> CANONICAL：**earth = 独立 agent + 更强模型（非 fire 同一个）**。独立性是本 agent 存在的理由——若 earth 和 fire 同模型同 prompt，等于"自己锻造自己审"，自评必虚高。本节给出独立性的三层保障。

### 7.1 模型独立（更强模型）
| | fire（锻造者）| earth（审查者）|
|---|---|---|
| 角色 | 生成 nail_candidate | 判 + 刻录 |
| 模型 | 锻造模型（可较快/较省）| **独立的更强模型**（≠ fire 实例，§9 选型 TBD）|
| 倾向 | 倾向"产出完整、自我感觉良好" | 倾向"用理论戳破虚高"（A9 禁伪是它最锋利的判据）|
- **硬约束**：earth 的 LLM client 配置与 fire **不共享同一 model id / 同一 endpoint 实例**（`earth_independent_model` 不变量）。哪怕底座同源，也须是独立调用上下文 + 独立 system prompt，且 earth 用更强档位。
- **★ 选型 TBD**（§9）：earth 用哪个具体更强模型（如更大 Opus 档 vs 不同家族模型）= 运行期配置，待拍板；但"≠ fire 同一个 + 更强"是硬契约。

### 7.2 prompt 独立（审查 prompt ≠ 锻造 prompt）
- earth 的 system prompt 是**审查官 prompt**（judge 1 意图官 + judge 2 原子论符合性官），其判据 = §4 五维 rubric（理论引证式），**不复用 fire 的锻造 prompt**。
- earth prompt 显式注入 Tier0-T rubric（§5.1 pre-hook 载），要求**每维给理论引证 rationale**——逼模型"推理判"而非"打勾"。这继承 harness `self_audit_9_practices` 的判官范式，但判据从 9 实践换成原子论五维（更强、更理论）。

### 7.3 信息独立（earth 不读 fire 的自评，只读 candidate + spec）
- earth **不读** fire 自己的"自评分/自我 confidence"作判据来源（防被 fire 的乐观锚定）。earth 只读 `nail_candidate`（产物本体）+ `forge_spec`（原意图），独立重新推理。
- earth **不改写** `nail_candidate`（§1.2）：只写 audit_verdict + finalized_nail；不替 fire 补锻——补锻就破坏了"审查者独立于被审对象"。
- defects 回 fire 只给**方向**（remediation_hint），不给成品，fire 自己重锻——保持锻/审分离。

### 7.4 独立性的可观测验证（防独立性被悄悄绕过）
- 指标：`earth_model_id` 与 `fire_model_id` 在每次 forge 的 trace 里都打点，告警 `earth_fire_same_model`（若运维误配成同模型 → page）。
- 指标：`audit_pass_rate` / `reforge_rate` / `escalate_rate`——若 audit_pass_rate 异常接近 100%（earth 几乎从不 fail），是独立性失效（earth 退化成橡皮图章）的信号，触发审查。

---

## 8. 3 次耗尽的升级选项（escalate · reforge_count==3）

> CANONICAL：`fail & reforge_count==3 → escalate 用户（options: abort_no_charge | accept_best_effort）`。三次退火重锻仍不符合，不无限循环、不静默扣费，**升级给用户拍板**。

### 8.1 触发与状态
- 触发：第 3 轮 earth 仍 `audit_verdict.pass==false`（`reforge_count==3`）。
- 此刻 reservation 仍 `held`（reforge 期间钱未动，§6.4），forge_job 仍 `forging`/`auditing`，**未计费**。
- earth 走 `escalate` 节点（§3.2），把**最新一轮的 defects[]**（含 theory_ref）+ 两个 option 呈现给用户，**挂起等待用户决策**（不自动选）。

### 8.2 两个 option（用户二选一）
| option | 含义 | 钱路 | finalized_nail | forge_job 终态 |
|---|---|---|---|---|
| **abort_no_charge** | 放弃本次锻造，**不扣费** | `wallet.release(reservation_id)` → reserved 归还（首免则 release_free，额度不消耗）| 不写 | `failed`（fail_reason=`abort_after_3_reforge`）|
| **accept_best_effort** | 接受"未完全符合"的产物，**扣费** | `wallet.commit(reservation_id, ref=forge_id)` → 扣 500c（首免 commit_free quota-=1）| 写，但标 `conformance: best_effort_未完全符合` + 附最后一轮 defects 作披露 | `done`（带 best_effort 标记）|

### 8.3 设计要点
- **诚实披露（守 a9 禁伪）**：`accept_best_effort` 的 finalized_nail **必须**带 `conformance=best_effort_未完全符合` + 残留 defects，**不冒充完全符合**（A9 禁伪在交付物上的体现：形交付了，但诚实标质未完全达标）。
- **不默认任何一项**：earth 不替用户选 abort 或 accept——这是用户的钱 + 用户的产物决策（与 audit_error 的 hold 同理：earth 不僭越判定）。
- **escalate ≠ audit_error**：本节 escalate 是"earth 能判、且判定 fail 三次"（理论判定明确）；audit_error 是"earth **判不了**"（§0.2）。两者都挂起等人工，但语义不同：前者给 abort/accept 二选一，后者纯 hold 等运维查为什么判不了。
- **可观测**：`escalate_3reforge_total{option=abort|accept}`；`best_effort_accepted_total`（accept_best_effort 计数——若偏高说明 fire 锻造质量或 rubric 阈值需调，§9）。

---

## 9. 开口 / TBD（honest residual · a9 禁伪 · 不臆造）

> 守 CANONICAL 与 tech_design.md §9 一致的"产品定义未拍板不写死"。earth 相关的 TBD：

| # | TBD 项 | 现状（写实最小假设）| 待拍板 | 影响面 |
|---|---|---|---|---|
| **E1** | **earth 用哪个具体"更强模型"** | 硬契约 = "≠ fire 同一个 + 更强档"（§7.1）；具体 model id = 运行期配置 | 更大 Opus 档？不同家族模型做交叉验证？成本 vs 严格度权衡 | LLM client 配置、单次成本、审严格度、`earth_model_id` 指标 |
| **E2** | **原子论 rubric 的 pass/fail 边界与 soft/hard 归类** | §4 五维给 pass/fail（推理判，无分数线）；hard/soft 归类按 §4 示例 | 哪些维必须 hard（一票否决）？哪些可 soft 累积？best_effort 接受门槛 | judge 2 合成、reforge_rate、best_effort 频率 |
| **E3** | **forge_spec 形态（= tech_design §9①）** | judge 1 拿"不透明意图快照"对 candidate | spec 是自然语言意图 / 选模板填槽 / 上传素材？决定 judge 1 怎么推一致性 | judge 1 判据、intent_consistency rationale |
| **E4** | **pipeline 深度（= tech_design §9②）影响 rubric 适用面** | §4 rubric 假设 candidate 是完整 nail（含 atomic_theory / composition）| 若轻量生成（非完整 9 原子 nail），rubric 维④公设覆盖/维①state_chain 可能不适用或退化 | rubric 维①④的适用条件、judge 2 范围 |
| **E5** | **reforge 预算（3）与 reservation TTL 的关系** | §6.4：3 轮 reforge 全在一个 held 窗口内 | ✅已裁决: 不上续约机制，RESERVATION_TTL 调 15m 覆盖 p95，接受偶发 ttl_release（SYSTEM_DESIGN ④C19） | 不续约；偶发超窗 → engrave commit 撞 ErrResNotHeld → failed(ttl_release) 兜底 |
| **E6** | **engrave 与 next phase（water/wood/metal）的交接** | §0.3：engrave 后翻 phase 或 status→done | 五行后续 agent 是否存在、earth 之后还有无 phase、done 是否就在 engrave | phase 流转、是否 earth 即末端 |

> 另：`accept_best_effort` 扣费后产物标记的**对外披露形态**（用户工作台/下载时如何展示"未完全符合"）属前端/api，本文不锁。

---

## 10. a* 自检（禁伪 · 不假装 100% · 锻自 harness a7 + A9 元自指）

> 锻自 `self_audit_9_practices`（a7 判节点范式）+ A9 元自指（本文档自己也受 Tier0-T 约束）。诚实标 partial / TBD。

### 10.1 CANONICAL 契约覆盖自检（逐条对账）
| CANONICAL 约束 | 本文落点 | 状态 |
|---|---|---|
| 栈 = Python forge-worker + LangGraph | §3 拓扑 / front-matter | ✅ |
| ForgeState 同前（共享不改名）| §1 I/O（forge_spec/nail_candidate/reforge_count/reservation_id/forge_id 不改名）| ✅ |
| 路由 fire→earth→{pass→engrave\|fail&<3→fire(+1,defects)\|fail&==3→escalate\|audit_error→escalate} | §0.2 表 + §3.2 route_after_audit | ✅ 逐字 |
| 计费 commit 在 engrave，ref_no=forge_id | §2.3 / §6.1 / §6.2 | ✅ |
| late-commit-after-release 守卫 ErrResNotHeld（不改名）| §5.3 / §6.3 | ✅ 同名 |
| earth = 独立更强模型（非 fire 同一个）| §7.1-7.4（三层独立 + 可观测验证）| ✅ |
| 判据来自 Tier0-T 认知原子论 | §4 五维全部理论引证派生 | ✅ |
| ForgeJob.phase: auditing=earth | §0.3 | ✅ |
| admission: nail_candidate 在 | §0.1 | ✅ |
| escalate 3 耗尽 options(abort_no_charge\|accept_best_effort) | §8 | ✅ |
| audit_error → escalate（不自动判过/判败）| §0.2 / §3.2（优先判 audit_error）/ §5.2 hold | ✅ |
| 理论符合性可操作化（理论→rubric）| §4.0-4.6（每维标理论源 + 可操作判据 + fail 触发 + defect 例）| ✅ |
| 独立性如何保障（独立模型/prompt）| §7 | ✅ |
| hooks pre=载 rubric+spec / post=engrave 或 defects 回写 | §5.1 / §5.2 | ✅ |
| I/O 输入 nail_candidate+forge_spec / 输出 audit_verdict{pass,defects[]}(+finalized_nail) | §1.1 / §1.2 | ✅ |

### 10.2 禁伪声明（A9 + [SUBSTANCE]）
- **不臆造产品决策**：earth 选型（E1）、rubric 边界（E2）、spec 形态（E3）、pipeline 深度（E4）等 6 项明确标 §9 TBD，未写死。
- **诚实标 partial**：本文是 forge_runtime 五行 agent **首批文档之一**（无 fire/water/wood/metal 兄弟文档可对账共享字段），故 §1 ForgeState 字段集是**从 CANONICAL + tech_design 推**，待 FORGE_RUNTIME 总文档（task #35）锁定后回对——标 **partial**（字段名不改、字段全集待总文档收敛）。
- **形 vs 质自承**：本文给出的是 earth 的 **harness 契约（形）**——角色/路由/rubric 派生/hooks/独立性结构齐全；但 rubric 的真实判定质（earth 实跑推理）需运行期 dogfood 验证（M19），本文未跑 dogfood，标 **partial-formal**。
- **不与 tech_design 分叉**：commit/ErrResNotHeld/reserve-release/forge_id 等共享名与 tech_design.md + 三张 .mmd **逐字同名**；runtime 层只迁移 commit 锚点（pipeline 末端→engrave），未改任何不变量语义。

### 10.3 verdict
**CONDITIONAL_GO**（设计/契约层通过）：CANONICAL 14 条逐条覆盖 ✅；Tier0-T → rubric 五维全派生 ✅；独立性三层 + 可观测 ✅；6 项 TBD（earth 选型 / rubric 边界 / spec / 深度 / TTL-reforge / phase 交接）为**已声明残留**，待用户拍板 + FORGE_RUNTIME 总文档收敛 + dogfood 实跑验证。
