---
# windborne · nailforge 锻造执行运行时 · 总设计文档（FORGE_RUNTIME · L3 运行时设计）
# Forged with NailForge design_doc_forge.S0.2-E0-A0-L1 (a1→a10; 3×3 矩阵 collapse 成单运行时自包含文档)
# kernel = LangGraph 状态机/五域/三层上下文加载内核 · engineering = 节点接口/原子引擎/失败矩阵/计费不变量 · runtime = 模型路由/escalation/PoC 闭环
doc: FORGE_RUNTIME
subject: nailforge 锻造执行运行时（LangGraph 五域 harness + 火内层原子引擎 + 三层上下文加载内核）
sibling_subdocs:                # 本文是 5 个 agent 子文档的共享基准（canonical 锚点见 §11）
  - agent_wind.md               # 风 · 意图澄清（interrupt 人在环）
  - agent_fire.md               # 火 · 锻造引擎（organ-nail 原子 DAG on DeepSeek）
  - agent_earth.md              # 土 · 一致性审查 + 刻录（独立更强模型）
  - agent_water.md              # 水 · 用户文档
  - agent_void.md               # 空 · per-account 记忆（旁路）
forge:
  organ_nail: design_doc_forge.S0.2-E0-A0-L1
  flow: "a1 kernel.construct → a2 kernel.product → a3 kernel.appearance → a4 eng.construct → a5 eng.product → a6 eng.appearance → a7 runtime.construct → a8 runtime.product → a9 audit(禁伪) → a10 contract"
  matrix_note: "3×3 矩阵（construction×engineering×runtime × kernel/product/appearance）压缩进本文档 §1..§9；FM-DD-02 已知 gap（v0.1 缺 runtime.appearance）用 §10 状态/事件呈现 + §8 PoC 观测近似补全"
envelope:
  producer: claude-opus-4-8[1m]
  produced_at: "2026-06-09T00:00:00Z"
  confidence: 0.78   # LangGraph 拓扑/状态 schema/计费不变量/失败矩阵高确信；★理论蒸馏具体形态 + DeepSeek 能否撑理论推理 = TBD（§9）拉低整体
  audience: [backend_engineer_implementing_forge_worker, tech_lead_reviewing_forge_runtime, ops_on_call, agent_subdoc_authors]
authority_chain:
  - "本文上承 L3 服务方案: docs/services/nailforge/tech_design.md（ForgeJob/Skill/计费钩子/owner 取回/状态机/事件）—— 控制面（Go nailforge svc）逐字复用，本文不改名不漂移"
  - "本文承载: 执行面（Python forge-worker + LangGraph）的运行时设计 —— 控制面方案里的 forging 阶段在本文展开为五域 StateGraph"
  - "理论基准: NailForge theory/0_atomic_base/{ATOMIC_THEORY.md(认知原子论·符号学+认知理论+原子论), OPERATION_MANUAL.md(操作手册·SOP·Ω 公设横切)} —— Tier0 常驻 system ✅backend 已接线（站主裁决 2026-06-11 扩为四文件全文常驻: +OPERATION_MANUAL_v0_4.md 工作流补充层 +BLUEPRINT.md 选矿厂四步/生产链, 定序 embed 于 backend/internal/forgeworker/tier0/, 合计 121,673 字符 < THEORY_SOP_MAX_CHARS; 蒸馏形态 TBD-A 仍开放）"
  - "执行模型: NailForge organ_nail(call_chain/input_mapping/state_chain) + action_nail(单 LLM 调用原子) + scripts/run_*.py(现有解释器，本文火内层引擎泛化自它)"
  - "护城河边界: theory_formal/(私有形式化理论) + materials/(原料场) 不进客户交付，见 §3.6"
invariants_locked:   # 与 tech_design.md 共享 · 不改名（任务强约束）· 本文新增执行面不变量
  # —— 承自 tech_design.md（控制面）——
  - reserve_commit_release        # 两阶段钱包协议（forge 失败不白扣）
  - ErrResNotHeld                 # 终态守卫：对 released 的迟到 commit 拒绝，永不复扣
  - ttl_link_kills_dead_forging   # CreditsReleased{cause=ttl_sweep} → ForgeJob forging→failed(ttl_release)，idempotent by reservationId
  - token_cost_gate               # 单次 token 预算闸（控 DeepSeek thinking 模式失控成本；旧 R1 id 2026-07-24 停用，X11/payment_integration_spec §3.2）
  - first_forge_free              # 每账号 1 次首锻免费；成功才消耗，失败 release_free 复原
  - outbox                        # save aggregate + INSERT outbox 同一 tx，relay 转发 NATS
  # —— 本文新增（执行面 · LangGraph 运行时）——
  - single_session_single_forge   # 单会话单锻造，完成即结束（无长驻 agent 循环）
  - at_most_one_charge            # 全程至多扣一次：reserve@reserve / commit@engrave / release@fail_release
  - reforge_bounded_3             # 火↔土质量重锻 ≤3 次·带 critique 定向修；==3 → escalate
  - wind_free_before_fire         # 风（意图澄清）在进火前全程免费；reserve 触点在 reserve 节点
  - earth_stronger_model          # earth=独立更强模型（其余四域=DeepSeek），一致性审查 + 刻录判据独立
  - tier0_theory_resident         # Tier0 认知原子论 + 操作手册常驻 system；也是土的符合性判据
  - private_theory_not_shipped    # theory_formal + materials 私有不进客户交付（护城河）
---

# windborne · nailforge 锻造执行运行时 · 总设计文档

> 本文是 nailforge **执行面**（Python forge-worker + **LangGraph**）的全部运行时设计，自包含。
> **控制面**（Go nailforge svc：持 ForgeJob + 钱包 + 发事件）见 `../tech_design.md`，本文不重复其领域模型/DB/API，只在接线处（§6）引用。
> 锻造自 NailForge `design_doc_forge.S0.2`，按 a1→a10 跑；3×3 矩阵（construction × engineering × runtime）×（kernel/product/appearance）压缩进 §1..§9。
> **a9 自检禁伪**：诚实标 partial / TBD（§9）。理论蒸馏的具体形态、DeepSeek 能否撑理论推理 = 两大 TBD，**不臆造**。
> **本文是 5 个 agent 子文档（agent_wind/fire/earth/water/void.md）的共享 canonical 基准**：ForgeState 字段名 / 节点名 / 事件名 / 计费触点逐字锚定于此（§11），子文档不得改名/漂移。

---

## 1. 架构总览（construction.kernel / construction.product · a1+a2）

### 1.1 一句话职责
锻造执行运行时是 nailforge **forging 阶段**的执行面：一个 **Python forge-worker** 用 **LangGraph StateGraph**（`checkpointer=Postgres`）把"接客户意图 → 跑 organ-nail 原子 DAG → 一致性审查 + 刻录 → 出用户文档 → 落账户记忆"编排为 **五域**（风/火/土/水/空）有向状态机，**单会话单锻造、完成即结束**。它由控制面（Go nailforge svc）通过 work-queue 触发，全程经计费触点回调 Go wallet（reserve/commit/release，幂等 by `ref_no=forge_id`，**全程至多扣一次**），并把 phase 事件回吐控制面驱动 `ForgeJob` 状态机。

### 1.2 控制面（Go） / 执行面（Python + LangGraph）分离

```
┌──────────────────────── 控制面 · Go nailforge svc (:8085, tech_design.md) ────────────────────────┐
│  持有: ForgeJob 聚合(pending→queued→forging→done|failed|rejected · R1) · Skill 聚合 · forge_db · outbox │
│  做:   POST /v1/forge 受理 → L0 token 闸 → 同步 reserve(R2) → enqueue(202 queued) → 收 phase 事件推进  │
│        状态机 → 计费钩子的 HTTP 服务端(被执行面回调) → 落 skills + 发 SkillForged/ForgeCompleted    │
└───────────────┬───────────────────────────────────────────────────────────▲────────────────────────┘
                │ enqueue {forge_id, account_id, intent_brief, materials_ref?, idempotency_key}   │ phase 事件回吐(clarifying/forging/auditing/documenting/done|failed)
                ▼  (R2/R6①: forge_spec 由 wind 在 worker 内从 intent_brief 产出)                    │ + 计费回调(commit/release · R2)
┌──────────────────────── 执行面 · Python forge-worker + LangGraph ──────────────────────────────────┐
│  外层 harness = StateGraph 五域:                                                                     │
│     wind(风·意图澄清, interrupt 人在环) → reserve(辅助·计费预留)                                       │
│       → fire(火·锻造引擎) ⇄ earth(土·一致性审查+刻录)   ← 火↔土质量重锻循环 reforge_count≤3            │
│       → engrave(辅助·刻录提交) → water(水·用户文档) → void(空·per-account 记忆, 旁路) → END             │
│     辅助节点: reserve / engrave / escalate / fail_release                                             │
│  checkpointer = Postgres(forge_worker_db, LangGraph 内置) — infra 崩溃可 checkpoint 续跑              │
└────────────────────────────────────────────────────────────────────────────────────────────────────┘
```

- **职责硬线**：控制面**持有真相**（ForgeJob 生命周期 + 钱包 + 事件外溢 + Skill 持久化），执行面**只跑算法 + 回调/回吐**。执行面不写 forge_db 的领域行（只写 LangGraph checkpointer 的 worker 自有库）；落 `skills` + 状态推进由控制面在收到 phase 事件后做（tech_design §1.2 / §4）。
- **为什么两套库**：LangGraph checkpointer 是**执行进度**（哪个节点跑到哪、ForgeState 快照），不是领域真相。它在 `forge_worker_db`（worker 私有），与 `forge_db`（控制面领域库）解耦——避免执行细节污染领域聚合（tech_design §3 一聚合一事务）。
- **触发与回吐契约**：控制面 enqueue 的载荷 = `{forge_id, account_id, intent_brief, materials_ref?, idempotency_key}`（✅v0.2 已裁决，FORGE_DOMAIN_RESOLUTION R2/R6①——载荷不含 forge_spec，`forge_spec{organ_nail_id, version, a1_inputs}` 由 wind 在 worker 内从 intent_brief 产出）；执行面回吐 = phase 事件（§6.2）+ 计费回调（§5.3）。两者构成执行面与控制面的全部接口。

### 1.3 嵌套 harness（外层五域 + 火内层原子 DAG）

锻造运行时是**两层嵌套的 harness**：

```
外层 harness (LangGraph StateGraph · 五域 + 辅助节点)
  └─ fire 节点内部 = 内层 harness (organ-nail 原子 DAG 解释器)
         organ_nail.composition.call_chain (sequential / parallel_block)
           ├─ action_nail a1  (单 LLM 调用原子 · system=Tier0, user=该 action prompt+input_mapping)
           ├─ action_nail a2
           ├─ { action_nail a3 ∥ a4 ∥ a5 ∥ a6 }   ← parallel_block(并设)
           └─ action_nail a7..aN
         (每原子 on DeepSeek · 解释器泛化自现有 scripts/run_*.py)
```

| 层 | 调度对象 | 调度器 | 状态 | 失败语义 |
|---|---|---|---|---|
| **外层** | 五域 + 辅助节点 | LangGraph StateGraph 条件边 | ForgeState（§2） | L1-L5（§5）：火↔土重锻 / token 闸 / 阶段降级 / checkpoint 续跑 / escalate |
| **内层（火内）** | organ_nail 的 action_nail | 原子引擎 `run(organ_nail, inputs)`（§4） | 原子 outputs dict（引擎私有，不进 ForgeState 细节，只回 `nail_candidate`） | L0 原子瞬态（超时/解析失败）退避重试 2-3 次，不计重锻预算 |

- **关键分野**：外层 reforge（L1，火↔土质量重锻 ≤3 次）≠ 内层 retry（L0，单原子瞬态退避）。前者带 critique 重跑**整条 organ-nail**并计预算；后者只重发**单次 LLM 调用**不计预算。子文档 agent_fire 详化内层，本文 §4 定其接口。
- **认知原子论映射**：外层五域 = 一条 organ-nail 级的"超分子"链（A8 行技 ↔ workflow）；内层 organ-nail = 一颗 organ_nail 的 call_chain（A6 三层分离 · 第 2 层钉子）。两层都受状态链 A3 + 内容面转换律 A5 约束（火出 `nail_candidate`=K/C，土判 `audit_verdict`=D，是 K/C→D 的判嵌 bridge，符合 Ω1 Bridge-Judge）。

### 1.4 上下游关系（construction.product）

```
控制面 ──work-queue(forge_id, account_id, intent_brief, materials_ref?, idempotency_key)──▶ forge-worker(LangGraph 入口=wind · wind 产 forge_spec)
wind ──interrupt──▶ 客户(经控制面 SSE/poll 往返澄清, 进火前免费)
reserve(v0.2=GET billing-state 守卫, R2)/engrave/fail_release ──HTTP 同步回调──▶ 控制面计费触点 ──REST──▶ account/Wallet(commit/release, ref_no=forge_id; v0.2 reserve 已在受理时)
fire ──ACL LLMForgePort──▶ DeepSeek(organ-nail 原子 DAG, 每原子记 token 成本)
earth ──ACL LLMForgePort──▶ 独立更强模型(一致性审查 + 刻录判据)
engrave ──▶ 控制面: 落 skills(artifact_ref) + 发 SkillForged(tech_design §1.2/§4)
water ──▶ deliverable(用户文档) ──▶ 控制面交付
void ──旁路·ACL──▶ per-account 记忆服务(空失败不阻断, 记日志跳过)
每节点完成 ──phase 事件──▶ 控制面 ──推进 ForgeJob 状态机 + outbox 外溢
```

> **单会话单锻造**：一次 `/v1/forge` = 一个 forge_id = 一次 LangGraph 运行（一个 thread_id=forge_id）= 一颗 organ-nail 的一次锻造。**done/failed 即 END，无重入、无长驻 agent 轮询**（不变量 `single_session_single_forge`）。客户要"再炼"= 新 forge_id（计费触点重新走，✅已裁决：新 forge_id=新计费，FORGE_DOMAIN_RESOLUTION R6④）。

---

## 2. LangGraph StateGraph 完整定义（construction.appearance · a3 · 状态呈现序）

> 内容面：**construction × appearance** = 状态机的呈现序。这是运行时内核的骨架：ForgeState schema + 全部节点 + 条件边路由 + 火↔土循环 + interrupt 人在环 + checkpointer。逐字锚定 canonical 锻造运行时契约（§11 五子文档共享）。

### 2.1 ForgeState schema（LangGraph TypedDict · 锚点 · 子文档不得改名）

```python
from typing import TypedDict, Annotated, Literal
from langgraph.graph.message import add_messages

class AuditVerdict(TypedDict):
    passed: bool                       # 土判定: 是否通过一致性审查
    defects: list[dict]                # [{severity, locus, theory_ref, critique}] 供火定向重锻

class Escalation(TypedDict):
    reason: str                        # max_reforge | audit_error | infeasible | value_judgment
    options: list[str]                 # e.g. ["abort_no_charge", "accept_best_effort"]

class Billing(TypedDict):
    reserved: bool                     # reserve 节点置 true（或首免）
    committed: bool                    # engrave 节点置 true
    released: bool                     # fail_release 节点置 true
    reservation_id: str | None         # 控制面回传，TTL link 关联键
    free_path: bool                    # 是否走首免路径（reserve_free/commit_free/release_free）

class ForgeState(TypedDict):
    session_id: str                    # == forge_id == LangGraph thread_id（单会话单锻造）
    account_id: str                    # 发起锻造的用户（owner-to-be）
    messages: Annotated[list, add_messages]   # 风域人在环对话历史（LangGraph reducer 累加）
    forge_spec: dict                   # {organ_nail_id, version, a1_inputs} — wind 在 worker 内从 intent_brief 产出（R2/R6①，enqueue 载荷不含）
    nail_candidate: dict | None        # 火域产出的候选 nail（organ-nail 跑完的产物 · K/C）
    audit_verdict: AuditVerdict | None # 土域产出（D）
    reforge_count: int                 # 火↔土重锻计数 · 初始 0 · 上界 3（reforge_bounded_3）
    finalized_nail: dict | None        # engrave 刻录后的定稿 nail
    deliverable: dict | None           # 水域产出的用户文档
    escalation: Escalation | None      # escalate 节点写入
    billing: Billing                   # 计费状态机（at_most_one_charge 的进程内镜像）
    token_spent: int                   # 全局累计 token（L2 成本闸用 · 跨重锻累加）
```

- **`session_id` = `forge_id` = `thread_id`**：三位一体。LangGraph 用 `thread_id` 做 checkpoint 键，正好是控制面的 `forge_id`，无需额外映射（不变量 `single_session_single_forge`）。
- **`messages` 用 `add_messages` reducer**：仅风域人在环往返用；进火后不再追加（风=进火前）。
- **`billing` 是进程内镜像**：真相在控制面 wallet（reserve/commit/release 的应答）；ForgeState 的 `billing` 只是路由判据 + 守卫（防同节点重复触发），不是记账真相（不变量 `at_most_one_charge` 在控制面 + 这里双重守卫）。
- **`token_spent` 跨重锻累加**：L2 全局成本闸（§5）按它判，**最高优先级** —— 任何节点入口先查它超闸即 `fail_release`。

### 2.2 全部节点（5 域 + 4 辅助 · 节点名 = canonical 锚点）

| 节点 | 域/角色 | 模型 | 读 ForgeState | 写 ForgeState | phase 事件 | 计费触点 |
|---|---|---|---|---|---|---|
| `wind` | 风·意图澄清 | DeepSeek | intent_brief(enqueue 载荷), messages | forge_spec(v0.2 one-shot 在 worker 内从 intent_brief 产出——R2/R6①), messages, escalation(infeasible) | `clarifying` | 免费（wind_free_before_fire）|
| `reserve` | 辅助·计费预留 | —（无 LLM）| account_id, session_id | billing{reserved,reservation_id,free_path}, escalation(insufficient) | — | **reserve@reserve**（500c 或首免）|
| `fire` | 火·锻造引擎 | DeepSeek | forge_spec, nail_candidate, audit_verdict.defects, reforge_count | nail_candidate, reforge_count(+1 if 带 critique 重入), token_spent | `forging` | — |
| `earth` | 土·一致性审查+刻录判据 | **独立更强模型** | nail_candidate, forge_spec | audit_verdict{passed,defects}, token_spent | `auditing` | — |
| `engrave` | 辅助·刻录提交 | —（确定性）| nail_candidate, audit_verdict | finalized_nail, billing{committed} | — | **commit@engrave** |
| `water` | 水·用户文档 | DeepSeek | finalized_nail, forge_spec | deliverable | `documenting` | — |
| `void` | 空·per-account 记忆（旁路）| DeepSeek | account_id, finalized_nail, deliverable | —（旁路·失败不写状态，只记日志）| `done`（含 void）| — |
| `escalate` | 辅助·价值判断/不可行/审计错 | —（确定性，呈现 options 给用户）| escalation | escalation(options) | （维持上个 phase）| 视用户选择: abort→**release**(若已 reserve) / accept_best_effort→走 engrave |
| `fail_release` | 辅助·失败释放 | —（确定性）| billing | billing{released} | `failed` | **release@fail_release**（仅当 reserved 且未 committed）|

> **辅助节点无 LLM**：reserve/engrave/fail_release 是确定性计费/刻录动作（HTTP 回调控制面 + 写状态）；escalate 是把决策权交还用户的呈现节点（产 `options`，经控制面送客户，等回选）。**模型只在 wind/fire/water/void(DeepSeek) + earth(更强模型) 五域**（模型路由 §7）。
>
> **v0.2 reserve 锚点（✅已裁决，FORGE_DOMAIN_RESOLUTION R2）**：v0.2 reserve 锚点在控制面受理时（POST /v1/forge 同步 reserve），worker `reserve` 节点退化为 `GET /internal/forge/:id/billing-state` 校验 `billing_state=="reserved"` 的守卫（P1 澄清开启后迁回本节点）。

### 2.3 条件边路由（完整 · 逐字锚定契约）

```
[START] → wind

wind ──┬─ (spec_ok)        → reserve
       └─ (infeasible)     → END                         # 不计费（连 reserve 都不到）

reserve ──┬─ (ok | free)   → fire
          └─ (insufficient) → END (ErrInsufficient)      # 不计费（reserve 被拒）

fire → earth                                              # 火出 nail_candidate 必经土审

earth ──┬─ (pass)                          → engrave
        ├─ (fail & reforge_count < 3)      → fire   (reforge_count+1, 带 defects critique)   # L1 质量重锻
        ├─ (fail & reforge_count == 3)     → escalate (reason=max_reforge,
        │                                              options=[abort_no_charge, accept_best_effort])
        └─ (audit_error)                   → escalate (reason=audit_error)                    # 土自身异常

engrave → water → void → END                              # 成功主链（commit 在 engrave）

escalate ──┬─ (user: abort_no_charge)      → fail_release  # release 预留（若已 reserve），不扣
           └─ (user: accept_best_effort)   → engrave       # 接受当前最佳产物，commit 扣费

fail_release → END                                         # release 后终止

# —— 全局横切（任意 LLM 节点入口先查，最高优先级）——
任意节点 ── (token_spent > 全局成本闸)      → fail_release  (reason=token_budget_exceeded)     # L2
```

```mermaid
stateDiagram-v2
  [*] --> wind
  wind --> reserve: spec_ok
  wind --> [*]: infeasible (不计费)
  reserve --> fire: ok / free
  reserve --> [*]: insufficient (ErrInsufficient · 不计费)
  fire --> earth
  earth --> engrave: pass
  earth --> fire: fail & reforge_count<3 (+1, 带 critique)
  earth --> escalate: fail & reforge_count==3 (max_reforge)
  earth --> escalate: audit_error
  engrave --> water
  water --> void
  void --> [*]: done
  escalate --> fail_release: abort_no_charge
  escalate --> engrave: accept_best_effort
  fail_release --> [*]: failed
  fire --> fail_release: token_budget_exceeded (L2 · 全局横切)
  earth --> fail_release: token_budget_exceeded (L2 · 全局横切)
```

### 2.4 火↔土循环（reforge_count ≤ 3 · 质量重锻）

- **触发**：`earth` 判 `audit_verdict.passed == false` 且 `reforge_count < 3` → 回 `fire`，`reforge_count += 1`，把 `audit_verdict.defects` 作为 critique 注入火的 user prompt（定向修，不盲目重跑）。
- **终止三态**：
  1. `passed == true` 任一轮 → `engrave`（成功）。
  2. `reforge_count == 3` 仍 fail → `escalate(max_reforge, options=[abort_no_charge | accept_best_effort])`（价值判断交用户 · L5）。
  3. `audit_error`（土自身调用/解析异常，非质量问题）→ `escalate(audit_error)`（不消耗重锻预算，因为不是火的质量问题）。
- **token 累加**：每轮火 + 土的 token 都累加进 `token_spent`；若某轮累加后超 L2 全局成本闸 → 立即 `fail_release`（成本闸优先于继续重锻，§5）。
- **critique 注入符合 Ω2 K-Monotonic**：失败的 defects 写回火的输入上下文（知识不丢），定向修而非重头猜（OPERATION_MANUAL §0.2 X2）。

### 2.5 interrupt 人在环（风域）

- **机制**：`wind` 节点用 LangGraph `interrupt()` 暂停图执行，把澄清问题经控制面（SSE/poll）送客户；客户答复经控制面 `POST /v1/forge/:id/clarify` 注入，LangGraph 用 checkpointer 恢复（`Command(resume=...)`）。
- **状态**：往返对话进 `messages`（`add_messages` reducer 累加）；`wind` 反复 interrupt 直到 `forge_spec.a1_inputs` 足够（spec_ok）或判定 infeasible。
- **免费保证**：风域 interrupt 全程在 `reserve` 节点之前，**进火前免费**（不变量 `wind_free_before_fire`）。客户多轮澄清不触发任何计费触点。
- **超时/放弃**：客户长期不答 → 由控制面（非执行面）按 ForgeJob 的会话超时策略处理（TBD，归控制面 SSE/poll 策略，tech_design §9.2）。

### 2.6 checkpointer（Postgres · infra 崩溃续跑）

- **配置**：`checkpointer = PostgresSaver(forge_worker_db)`（LangGraph 内置）；`thread_id = forge_id`。每个节点边界自动 checkpoint ForgeState 快照。
- **续跑（L4）**：worker 进程崩溃/重启 → 按 `thread_id` 从最后 checkpoint 续跑，不重跑已完成节点。**幂等保证**：reserve/engrave/fail_release 的计费回调用 `ref_no=forge_id` + billing 镜像守卫，续跑重入不重复扣（`at_most_one_charge`）。
- **TTL 兜底**：worker 真死透（checkpoint 也续不起来）→ 控制面侧 account TTL sweep 释放 held 预留 → 发 `CreditsReleased{cause=ttl_sweep}` → 控制面消费杀 ForgeJob 死态（tech_design §4.2，不变量 `ttl_link_kills_dead_forging`）。这是执行面续跑失败的最终兜底。

---

## 3. ★ 三层上下文加载内核（construction.kernel · a1 · 核心对象 + 法则）

> 内容面：**construction × kernel** = 运行时最核心的对象与法则。锻造质量 = 形（atom 结构）× 质（填进结构的真实上下文，ATOMIC_THEORY [SUBSTANCE]）。三层上下文加载就是**质的供给机制**：把"认知原子论 + 操作手册 + nail 目录 + 目标 nail"分层注入每次 LLM 调用。这是 windborne 锻造区别于"通用 LLM 套壳"的护城河所在。

### 3.1 `ContextLoader` 接口

```python
class ContextLoader:
    """三层上下文装配器。火/土/风/水各域按需取层；每原子调用前组装 system+user。"""

    # —— Tier0（常驻 · 全域共享 · 锻造启动时加载一次，缓存进程内）——
    def tier0_theory(self) -> str:
        """Tier0-T 认知原子论：ATOMIC_THEORY.md 蒸馏成可推理 system 串。
           = 符号学(L/K/C/D/M/Y 内容面 + a/s/t/g/b 结构面 + m/f/r/p/d 载体面 · M3)
           + 认知理论(5 态 A1 + 5 转换 A2 + 状态链 A3 + 内容面转换律 A5 + 三层分离 A6)
           + 原子论(原子=转换(方式,对象面) · M1/M6 · Ω1-Ω10 公设)。
           也是【土】的符合性判据来源。"""

    def tier0_manual(self) -> str:
        """Tier0-M 操作手册：OPERATION_MANUAL.md 的 SOP/程序 蒸馏。
           = 五步推演法(M7) + CEA/Ω 默认横切(§0) + canonical_skeleton 库(§0.16.8) + 选矿厂四步。
           = 'how to forge' 的程序性知识（与 Tier0-T 的'what is a nail'声明性知识分层）。"""

    # —— Tier1（catalog · 供风选 · 锻造启动时按 verdict 过滤加载）——
    def tier1_catalog(self) -> dict:
        """nail 目录：family_map 全集 → 经 verdict/shipping 过滤到【shipping/有效】nail。
           供【风】给客户选/澄清意图落到哪个 organ_nail 家族。
           只含 family_map 摘要(id, scope, atomic_theory.formula, audience)，不含 prompt 体。"""

    # —— Tier2（目标 nail · 供火装配 · 选定家族后加载）——
    def tier2_target(self, organ_nail_id: str, version: str) -> dict:
        """选中家族的 organ_nail + 其全部 action_nails(active 版)。
           供【火】跑内层原子 DAG。返回 {organ_nail, action_nails:{id->nail}}。"""

    # —— 每原子组装（火内层引擎每步调）——
    def assemble_atom_prompt(self, action_nail: dict, atom_inputs: dict) -> tuple[str, str]:
        """返回 (system, user):
           system = tier0_theory() + tier0_manual()         # Tier0 常驻
           user   = action_nail.implementation.prompt.user(渲染 input_mapping → atom_inputs)
                    + action_nail.implementation.prompt.system(该原子的角色指令并入 user 或 system 头)
           —— 即'每原子 system=Tier0, user=该 action prompt + input_mapping'(契约)。"""
```

### 3.2 Tier0-T：认知原子论怎么蒸馏成可推理 system（★ 关键 · 部分 TBD）

原始 `ATOMIC_THEORY.md` 是 2300+ 行的人读文档（含双层架构说明、体检表、dogfood 记录、HYPOTHESIS）。**不能整篇塞 system**（贵、噪声、超 context）。蒸馏目标 = 抽出**可被 LLM 推理引用的最小符号系统 + 法则**，分三块：

| 蒸馏块 | 来源（ATOMIC_THEORY）| 蒸馏后形态（system 串）|
|---|---|---|
| **符号学**（symbol system）| M3 三面分类法 + A2 五转换符号 | 内容面 `{L 语言, K 知识, C 代码, D 数据, M 媒体, Y 系统}` × 结构面 `{a,s,t,g,b}` × 载体面 `{m,f,r,p,d}`；转换型 `{保 Pv, 变 Tf, 构 St, 判 Ev, 生 Gn}` —— 紧凑符号表 + 一行义 |
| **认知理论**（cognition laws）| A1 五态 + A3 状态链 + A5 内容面转换律 + A6 三层分离 | "信息五态 无→生→构→判→成；链上前出=后入(A3)；相邻内容面变必有显式变(transform)桥接(A5)；原子无领域、领域在钉子层(A6)" —— 可推理的硬法则 |
| **原子论**（atom ontology）| M1/M6 原子结构 + Ω1-Ω10（OPERATION_MANUAL §0.15）| "原子=转换(方式, 对象面)；bridge 前必有 judge(Ω1)；失败写回 K(Ω2)；长产物必含 canonical_skeleton 或声明 omit(Ω7/Ω8)" —— 锻造与审查的共同判据 |

- **蒸馏=离线预处理**：蒸馏在**部署期**做一次（人审 + 固化成 `tier0_theory.txt`），不在运行时跑。运行时 `tier0_theory()` 只读固化串。这样保证土的判据稳定可复现（同 system → 同判据）。
- **★ TBD（§9 禁伪）**：蒸馏的**具体形态**尚未定——是「紧凑符号表 + 法则清单」纯文本，还是「带 few-shot 示例的推理脚手架」，还是「结构化 JSON schema 供模型 function-call 引用」？三种形态对 DeepSeek/更强模型的推理可用性差异未实测。**本文不臆造最终形态，标 TBD-A（§9.1）**。
- **双层分层（Tier0-T vs Tier0-M）**：认知原子论（声明性：什么是合法 nail）与操作手册（程序性：怎么锻造）分两个 system 块，对应 ATOMIC_THEORY 的"反思层/工程层"双层（§[USAGE]）。土只需 Tier0-T（判合法性），火需 Tier0-T + Tier0-M（既要合法又要会锻）。

### 3.3 Tier1：catalog 过滤规则（供风选）

```
全部 family_map (NailForge warehouse/<area>/<family>/family_map.yaml)
  → filter: lifecycle_status == active
  → filter: shipping_status.approved_to_ship == true  OR  shipping_status.internal_qc_passed (按运行配置)
  → filter: verdict 台判定 != reject（溯料台 verdicts/）
  → project: {family_id, scope.description, atomic_theory.formula, audience, organ_nail.id+version}
  → 装进 tier1_catalog（供风域 system 的'可选家族清单'）
```

- **过滤目的**：客户意图（风域澄清）只能落到**真能跑、质检过、未被 reject** 的 nail 家族。draft/newborn/deprecated/retired 不进 catalog（M13 生命周期律加载行为）。
- **不含 prompt 体**：Tier1 只给摘要（让风能描述"我们能锻什么"），选定后才由 Tier2 加载完整 prompt（避免一次性塞全仓库 prompt）。
- **shipping gate 可配**：是否要求 `approved_to_ship`（严）还是 `internal_qc_passed`（宽）由运行配置定——windborne 早期可能放宽到 qc_passed 以增加可锻家族数（运行期 policy，§7）。

### 3.4 Tier2：目标 nail 装配（供火）

```
选定 organ_nail_id + version
  → 读 active/organ_nails/<organ_nail_id>.<version>.yaml          # 编排器: call_chain/input_mapping/state_chain
  → 读 active/action_nails/<每个 composition.action_nails.file>   # 原子: 单 LLM 调用的 prompt 体
  → 组装 {organ_nail, action_nails:{id->nail}}
  → 交火内层引擎 run(organ_nail, inputs)（§4）
```

- **只装选中家族**：不预加载全仓库 action_nails（护城河 + context 预算）。一次锻造 = 一个家族的一颗 organ_nail。
- **版本锁定**：`forge_spec.version` 锁定具体版本（S/E/A/L），保证可复现（同 spec + 同版本 → 同锻造路径）。

### 3.5 每原子 system+user 组装（火内层每步）

```
对 organ_nail.composition.call_chain 的每个 action_nail step:
  system = Tier0-T(认知原子论蒸馏) + Tier0-M(操作手册蒸馏)        # 常驻 · 全原子共享
  user   = render(action_nail.implementation.prompt.user,         # 该 action 的 user 模板
                  ctx = input_mapping 解析后的 atom_inputs)        # {{上游原子.output.字段}} → 实值
           （action_nail 自带的 prompt.system 角色指令作 user 头部或合入 system 尾）
  → call DeepSeek(system, user, temperature, max_tokens)          # action_nail.implementation 的参数
  → parse_json_lenient(raw) → normalize → 存入 outputs[action_nail.id]
```

- **input_mapping 渲染**：完全复用现有 `run_*.py` 的 `render_template` + `build_context` 模式（§4 泛化）：`{{write_kernel_construct.output.file_path}}` 这类引用从已执行原子的 outputs dict 解析。
- **Tier0 进 system 的代价**：每原子调用都带 Tier0（system 不变 → 可被 DeepSeek 的 prompt cache 命中，降成本）。这是把"质"注入每个原子的代价，也是锻造质量的来源（ATOMIC_THEORY [SUBSTANCE]：同形 + 厚质 ≫ 同形 + 薄质）。

### 3.6 IP / 护城河边界（private_theory_not_shipped）

| 资产 | 进 system? | 进客户交付? | 边界依据 |
|---|---|---|---|
| `theory/0_atomic_base/ATOMIC_THEORY.md`（蒸馏后）| ✅ Tier0-T system | ❌ 只在 system，不出现在 deliverable | 蒸馏串是判据，不是交付物 |
| `theory/0_atomic_base/OPERATION_MANUAL.md`（蒸馏后）| ✅ Tier0-M system | ❌ | 同上 |
| `theory_formal/`（私有形式化理论）| ❌ 不加载 | ❌ | NailForge CLAUDE.md「theory_formal 不灌市场化 box」· 不变量 `private_theory_not_shipped` |
| `materials/`（原料场 · 外部采集 skill）| ❌ 不加载进锻造 | ❌ | 原料是锻造 nail 的离线输入，不是运行时上下文 |
| `nail_candidate` / `finalized_nail`（锻造产物）| —（是产出）| ✅ 经水域转成 deliverable 交付 | 客户买的是产物 |
| organ_nail / action_nail 的 **prompt 体**（Tier2）| ✅ 火内部用 | ⚠️ **不直接出现在交付**（交付的是产物，不是配方）| 配方=护城河；deliverable 只含成果 + 用户文档 |

- **核心护城河律**：客户交付（`deliverable`）= 锻造**产物** + 水域用户文档，**绝不**包含 Tier0 蒸馏理论、theory_formal、materials、或 nail 的 prompt 配方。客户拿到"锻好的钉子"，拿不到"怎么锻的理论 + 配方"。
- **与 tech_design 对齐**：tech_design §0.3 OUT「DeepSeek 模型选型/prompt 工程不在本服务领域设计范围」——本文补全：prompt 配方虽是运行时输入，但**不外溢到交付**，护城河靠"产物可见、配方不可见"维持。

---

## 4. 火内层原子引擎接口（engineering.kernel · a4 · API contract）

> 内容面：**engineering × kernel** = 火域内部的执行引擎接口。泛化自现有 `scripts/run_experience_forge.py` / `run_harness_engineering.py` / `run_serial_proposal_to_experience.py`：把"读 family_map → 按 call_chain 顺序/并设跑 action_nail → render input_mapping → 调 LLM → 容错解析 → 收集 outputs"抽象成通用 `run(organ_nail, inputs)`。

### 4.1 引擎签名

```python
class AtomEngine:
    """火内层原子 DAG 解释器。泛化自 run_*.py。DeepSeek 驱动。"""

    def run(self, organ_nail: dict, action_nails: dict, inputs: dict,
            critique: list[dict] | None = None) -> NailCandidate:
        """跑一颗 organ_nail 的完整 call_chain，返回候选 nail。
           organ_nail   : Tier2 装配的编排器（composition.call_chain + input_mapping）
           action_nails : {id -> action_nail yaml}（Tier2 装配）
           inputs       : forge_spec.a1_inputs（风域澄清后的初始输入 = call_chain 的 request 锚点）
           critique     : 上一轮土的 audit_verdict.defects（重锻时注入，定向修；首轮 None）
           返回 NailCandidate{outputs: {atom_id->dict}, terminal_output, token_spent, atom_trace}
        """

    # 内部（从 run_*.py 抽象，逐个对应现有函数）：
    def _build_context(self, action_nail_id, outputs, inputs, input_mapping) -> dict   # ← build_context_for
    def _render(self, template: str, ctx: dict) -> str                                 # ← render_template (flatten + {{}})
    def _call_deepseek(self, system, user, temperature, max_tokens) -> str             # → DeepSeek API 契约/价卡/usage 映射见 payment_integration_spec §3（✅已裁决）
    def _parse(self, raw: str) -> dict                                                 # ← parse_json_lenient
    def _normalize(self, parsed, atom_id) -> dict                                      # ← _normalize_atom_output
```

### 4.2 call_chain 调度（sequential + parallel_block）

引擎读 `organ_nail.composition.call_chain.type` 与 `sequence`，支持两种构型（覆盖现有家族的全部拓扑）：

```
sequential（design_doc_forge / harness / proposal）:
  for step in call_chain.sequence:                     # a1→a2→...→a10 线性
    ctx     = _build_context(step.nail, outputs, inputs, input_mapping[step.nail])
    system  = ContextLoader.tier0_theory() + tier0_manual()
    user    = _render(action_nail[step.nail].prompt.user, ctx) + critique_block(if critique & step is reforge target)
    raw     = _call_deepseek(system, user, temp, max_tok)   # L0 退避重试 2-3 次在此
    outputs[step.nail] = _normalize(_parse(raw), step.nail)

parallel_block（experience_forge 的 a3∥a4∥a5∥a6 并设）:
  block = call_chain 中标 parallel 的 step 集
  并发跑 block 内每个 action_nail（asyncio / thread pool）— 它们 inputs_from 同一组上游，互不依赖
  汇合后继续 sequential
```

- **现有依据**：`run_experience_forge.py` 的 a3-a6 是 4 并设（design_information_architecture ∥ design_visual_language ∥ ...），其 `build_context_for` 给每个并设原子喂相同上游（product_brief + jtbd）。引擎把这个并设块抽象为 `parallel_block`。
- **input_mapping = 状态链显式接线**：`call_chain.sequence[i].inputs_from` + `input_mapping` 声明每原子吃哪些上游原子的 output（如 design_doc_forge 的 `write_kernel_appearance.inputs_from: [write_kernel_construct, write_kernel_product]`）。引擎按此从 outputs dict 取值渲染——**状态链 A3 在此机械落地**。
- **L0 容错（不计重锻预算）**：`_call_deepseek` 内置退避重试 2-3 次（超时/网络）；`_parse` 用 `parse_json_lenient`（剥 ```json 围栏 / 取首尾大括号）；`_normalize` 处理 LLM 顶层返 list 的情况（包成 dict）。这些是**原子瞬态失败**（L0，§5），不进 `reforge_count`。

### 4.3 critique 注入（重锻定向修）

```
若 critique（上轮土 defects）非空:
  对每个 defect.locus 命中的 action_nail step:
    user += "\n\n## 上一轮审查缺陷（定向修复，不要重头猜）:\n" + render(defect.critique, defect.theory_ref)
  reforge_count 在外层 fire 节点 +1（引擎不管计数，只管用 critique 重跑）
```

- **定向 vs 重跑**：critique 命中的原子带缺陷上下文重跑；未命中的原子**理论上可复用上轮 output**（省 token），但首版 PoC 为简单起见整条 organ-nail 重跑（§8 PoC 注明可优化）。
- **符合 Ω2/X2**：defects 写回火的输入（K 单调增，知识不丢）。

### 4.4 引擎产出 → ForgeState.nail_candidate

```
NailCandidate{
  outputs: {atom_id -> dict},        # 每原子产出（引擎私有细节）
  terminal_output: dict,             # call_chain 末端原子的产出 = 候选 nail 主体（如 design_doc_forge 的 a10/a8 产物）
  token_spent: int,                  # 本轮 organ-nail 累计 DeepSeek token
  atom_trace: list                   # [{atom_id, ok, duration, token}] 供可观测（仿 run_*.py 的 trace）
}
→ fire 节点把 terminal_output 写进 ForgeState.nail_candidate
→ token_spent 累加进 ForgeState.token_spent（跨重锻累加，L2 闸用）
```

- **与现有 run_*.py 的差异**：现有脚本调本地 Gemma（`127.0.0.1:11435`）并把产物写 docs/markdown；运行时引擎调 DeepSeek（ACL `LLMForgePort`，tech_design §5.3），产物进 ForgeState 不落盘（落盘由控制面 engrave 后做）。**核心解释逻辑（context 装配 + render + parse + normalize）逐字复用**。
- **★ TBD（§9 禁伪）**：现有 run_*.py 实证是**本地 Gemma**跑通；**DeepSeek 能否撑 Tier0 理论推理 + organ-nail 多原子链**（尤其土的更强模型判据）= 未实测，标 TBD-B（§9.1）。引擎接口设计与模型无关，但**质量可用性待 PoC 验证**。

---

## 5. 失败-重试矩阵（5 层）+ 计费不变量（engineering.product · a5 · saga）

> 内容面：**engineering × product** = 失败处理的调用链/saga + 计费不变量。锻造运行时的承重健壮性设计。5 层失败按**优先级**处理（L2 成本闸 > 其余），与计费触点（reserve/commit/release）的不变量交织。

### 5.1 失败-重试 5 层矩阵

| 层 | 名称 | 触发 | 处理 | 计预算? | 落点 | 不变量 |
|---|---|---|---|---|---|---|
| **L0** | 原子瞬态 | 单 action_nail 调用超时 / JSON 解析失败 / 网络抖动 | 退避重试 2-3 次（`_call_deepseek` + `_parse` 内置）| ❌ 不计重锻预算 | §4.2 引擎内 | 瞬态不污染质量重锻计数 |
| **L1** | 火↔土质量重锻 | 土判 `audit_verdict.passed==false` 且 `reforge_count<3` | 回 fire，`reforge_count+1`，带 `defects` critique 定向修 | ✅ 计 reforge_count | §2.4 火↔土循环 | `reforge_bounded_3`（≤3 次）|
| **L2** | token 全局成本闸 | `token_spent > 全局成本闸`（跨重锻累加）| **立即 `fail_release`**（reason=token_budget_exceeded）| —（终止）| §2.3 全局横切 | `token_cost_gate` · **最高优先级**（任意 LLM 节点入口先查）|
| **L3** | 阶段失败 | 水域失败 / 空域失败 | 水失败 → **降级交付裸 nail（finalized_nail）不退**；空失败 → 记日志跳过（旁路）| —（不重锻）| §5.2 阶段降级 | 阶段失败不撤已 commit 的扣费 |
| **L4** | infra 崩溃 | worker 进程崩溃 / 重启 | checkpoint 续跑（§2.6）；续不起 → TTL 兜底 | —（续跑透明）| §2.6 checkpointer | `ttl_link_kills_dead_forging`（兜底）|
| **L5** | 价值判断 / 不可行 | reforge==3 仍 fail / audit_error / wind 判 infeasible | `escalate` 交用户决策（options）/ infeasible 直接 END 不计费 | —（交人）| §2.3 escalate | escalation 协议（§7.2）|

### 5.2 L3 阶段降级细则（engrave 之后的失败不退费）

- **水域失败（用户文档生成失败）**：`engrave` 已 commit（扣费已发生，成功的锻造产物已刻录）→ 水失败**不回滚 commit**，降级为「交付裸 `finalized_nail`（无精修用户文档）」+ 标 `deliverable.degraded=true`。理由：客户已得到合格锻造产物（土已 pass），用户文档是增值包装，缺它不构成"锻造失败"。
- **空域失败（per-account 记忆写入失败）**：空是**旁路**（§2.2）→ 失败只记日志、发 telemetry，**不阻断 done、不影响交付、不影响计费**。记忆是账户侧增强，非锻造产物。符合「空失败→记日志跳过」契约。
- **关键**：L3 失败发生在 `engrave`（commit）**之后**，所以**不触发 release**——扣费对应的是"合格产物已刻录"，与后续包装/记忆无关。

### 5.3 计费不变量（回调控制面 wallet · ref_no=forge_id · 幂等）

执行面**不直接调 account/Wallet**，而是回调**控制面**的计费触点（控制面再 REST 调 account，tech_design §2.2/§5.2）。三触点与节点一一对应：

| 触点 | 节点 | 控制面动作（→ account）| 进程内守卫 | 不变量 |
|---|---|---|---|---|
| **reserve** | `reserve` | `wallet.reserve(500, ref_no=forge_id)` 或首免 `reserve_free`（v0.2 已裁决：在控制面受理时同步执行，本节点退化为 GET billing-state 守卫——R2，P1 迁回）| `if billing.reserved: skip`（续跑重入幂等）| `reserve_commit_release` · `first_forge_free`（成功才扣失败复原）|
| **commit** | `engrave` | `wallet.commit(reservation_id)` 或 `commit_free` | `if billing.committed: skip` + `if not billing.reserved: error` | `at_most_one_charge` · `ErrResNotHeld`（迟到 commit 被 TTL release 抢先 → 拒绝，永不复扣）|
| **release** | `fail_release` | `wallet.release(reservation_id)` 或 `release_free` | `if not billing.reserved or billing.committed: skip`（已扣不释/未留不释）| `reserve_commit_release` · 幂等 no-op |

**计费不变量总纲（at_most_one_charge）**：

```
全程至多扣一次。三条互斥路径恰一条命中:
  ① 成功:   reserve@reserve → commit@engrave        (扣 1 次)          [wind→reserve→fire⇄earth(pass)→engrave→water→void→END]
  ② 失败:   reserve@reserve → release@fail_release   (扣 0 次 · 释放)   [...→escalate(abort)→fail_release→END  或  L2/L3-before-commit]
  ③ 未到火: 无 reserve                                (扣 0 次)          [wind(infeasible)→END  或  reserve(insufficient)→END]
风=进火前免费（wind_free_before_fire）: reserve 触点在 fire 之前的 reserve 节点，风域多轮 interrupt 不扣。
```

- **late-commit-after-release 守卫（ErrResNotHeld）**：worker 假死被 TTL sweep release 后又"复活"跑到 engrave 调 commit → 控制面/account 终态守卫返回 `ErrResNotHeld`，**永不复扣**；执行面收到后维持 ForgeJob failed(ttl_release) 不改判（tech_design §2.2 / delta_v3 ADR-008）。
- **TTL-sweep 兜底**：worker 彻底死透（checkpoint 续不起）→ account TTL sweep 释放 held → `CreditsReleased{cause=ttl_sweep}` → 控制面消费杀死态（不变量 `ttl_link_kills_dead_forging`）。执行面对此无感（它已死），是控制面侧兜底。
- **escalate 的计费分叉**：`abort_no_charge` → `fail_release`（release，扣 0）；`accept_best_effort` → `engrave`（commit，扣 1，客户接受"尽力而为"的最佳产物）。两条都满足 at_most_one_charge。

### 5.4 失败回路（mermaid · runtime.appearance 近似补全 FM-DD-02）

```mermaid
flowchart TD
  A0["action_nail 调用"] -->|超时/解析失败| L0["L0: 退避重试 2-3 次 (不计预算)"]
  L0 -->|仍失败| FAILE["引擎抛错 → fire 节点视为本轮失败"]
  E["earth 判 audit_verdict"] -->|"pass"| ENG["engrave (commit)"]
  E -->|"fail & count<3"| L1["L1: 回 fire +1 带 critique 定向修"]
  E -->|"fail & count==3"| L5a["L5: escalate(max_reforge)"]
  E -->|"audit_error"| L5b["L5: escalate(audit_error)"]
  ANY["任意 LLM 节点入口"] -->|"token_spent>闸"| L2["L2: fail_release (最高优先级)"]
  ENG -->|"water 失败"| L3a["L3: 降级交付裸 nail · 不退费"]
  ENG -->|"void 失败"| L3b["L3: 记日志跳过 (旁路)"]
  WK["worker 崩溃"] -->|"重启"| L4["L4: checkpoint 续跑"]
  L4 -->|"续不起"| TTL["TTL sweep → CreditsReleased(ttl) → 控制面杀死态"]
  L5a -->|"abort"| REL["fail_release (release · 扣0)"]
  L5a -->|"accept"| ENG
  L2 --> REL
```

---

## 6. ForgeJob 5 段状态机 + 事件回控制面 + 与 L3 接线（engineering.appearance · a6 · events/error codes）

> 内容面：**engineering × appearance** = 事件名 + 阶段 phase + 错误码（运行时与控制面的接缝）。执行面的五域 + 辅助节点把 phase 事件回吐控制面，驱动 tech_design 的 ForgeJob 状态机；这里定义 phase↔节点映射与接线，不重定义控制面已有的领域事件。

### 6.1 ForgeJob phase 事件（5 段 · 执行面回吐 → 控制面推进）

| phase | 由哪个节点进入时回吐 | 控制面 ForgeJob 动作（tech_design §1.3）| 对应领域事件（控制面发 · tech_design §4.1）|
|---|---|---|---|
| `clarifying` | `wind` 开始 | v0.2：第一个 phase 回调到达，ForgeJob `queued→forging`（R1/R2）| —（内部进度，经 SSE/poll 推客户）|
| `forging` | `fire` 开始（首轮）| ForgeJob 已在 forging（v0.2 reserve 在受理时、首个回调置 forging——R2）| `ForgeRequested` 早已在受理时发 |
| `auditing` | `earth` 开始 | （forging 子态）| — |
| `documenting` | `water` 开始 | （forging 子态）| — |
| `done`（含 void）| `void` 完成 → END | ForgeJob `forging→done`，落 skills，发事件 | `ForgeCompleted` + `SkillForged`（commit 已在 engrave 发生）|
| `failed` | `fail_release` → END，或 wind/reserve 早退 | ForgeJob `→failed`（或 `rejected` 若早退）| `ForgeFailed`（不计费，已 release）|

```mermaid
stateDiagram-v2
  [*] --> clarifying: wind (interrupt 人在环)
  clarifying --> failed: infeasible (不计费) / insufficient (rejected)
  clarifying --> forging: reserve ok → fire
  forging --> auditing: fire → earth
  auditing --> forging: reforge (count<3)
  auditing --> documenting: pass → engrave → water
  auditing --> failed: escalate→abort / token闸 (release)
  documenting --> done: water → void → END (degraded 时降级交付)
  done --> [*]
  failed --> [*]
```

- **phase 映射注意**：tech_design 的 ForgeJob 状态机是**粗粒度**（pending→queued→forging→done|failed|rejected，queued 为 v0.2 新增——R1）；本文五域是 forging 的**细粒度子态**。clarifying/auditing/documenting 都是 forging 内部进度（经 phase 事件给客户看进度条），不改 ForgeJob 的粗粒度 status。只有 done/failed 改 ForgeJob 终态。
- **rejected vs failed**：`wind(infeasible)` 和 `reserve(insufficient)` 是**进火前**早退 → ForgeJob `rejected`（从未 forging，不计费，对齐 tech_design「insufficient 永不进 forging」+ token 闸 rejected；v0.2 已裁决：insufficient 在受理同步 reserve 时即 402→rejected，不到 worker——R2）。`fire` 之后的失败（L1 耗尽 / L2 闸 / abort）→ ForgeJob `failed`（已 reserve 已 release）。

### 6.2 事件回吐机制（执行面 → 控制面）

```
执行面节点完成 → POST {控制面}/internal/forge/:id/phase {phase, node, phase_seq, state, terminal, forge_state_summary?, ...}
  （完整 schema=api_spec internal 端点，R7；幂等键 (forge_id, node, phase_seq)）
控制面收到 →
  ① 更新 ForgeJob 进度（不一定改 status，多数是 forging 子态）
  ② done/failed 时改 ForgeJob status + 写 outbox（领域事件 ForgeCompleted/SkillForged/ForgeFailed，tech_design §4.1）
  ③ clarifying/auditing/documenting 经 SSE/poll 透传客户进度
计费回调单独走 → POST {控制面}/internal/forge/:id/billing {action: commit|commit_free|release|release_free, idempotency_key}（R7）
  （v0.2 worker 不发 reserve action——reserve 已在控制面受理时同步执行；reserve 节点改用 GET /internal/forge/:id/billing-state 守卫，R2）
  控制面再 REST 调 account/Wallet（本地 tx 外，tech_design §5.2）
```

- **为什么不让执行面直接调 account**：保持 tech_design §0.3 的边界——nailforge（控制面）是**唯一**同步调 account/Wallet 的方。执行面回调控制面，控制面代发，保证计费真相单点（at_most_one_charge 的控制面侧守卫 + 进程内 billing 镜像守卫双保险）。
- **phase 与计费解耦**：phase 事件（进度）与 billing 回调（钱）是两条独立通道。v0.2 reserve 在控制面受理时（R2，worker reserve 节点只做 billing-state 守卫），commit 在 documenting 前（engrave 节点），但事件与计费各走各的 endpoint。

### 6.3 与 L3 tech_design 接线表（一致性锚）

| tech_design 概念 | FORGE_RUNTIME 落点 | 关系 |
|---|---|---|
| ForgeJob `forging` 状态 | 整个五域 StateGraph 的执行期 | 执行面 = forging 阶段的展开 |
| ForgeJob `spec`（jsonb）| 受理快照 `{intent_brief, materials_ref?, brief_hash}`（列名不改，注释改——R6）| ✅已裁决（R6①/R2）：enqueue 只传 intent_brief，`forge_spec{organ_nail_id, version, a1_inputs}` 由 wind 在 worker 内产出 |
| 计费钩子 reserve/commit/release（§2.2）| reserve/engrave/fail_release 节点回调 | 触点一一对应；ref_no=forge_id 幂等 |
| pipeline `parse→generate→validate→package`（§5.3）| 火内层 organ-nail 原子 DAG（§4）取代/具化 | **具化**：抽象 4 步 → organ-nail 的 a1..aN 真原子链；✅已裁决（R1/R6②）：旧四步全面废弃（forge_steps.step=9 节点闭集），步集按 organ_nail call_chain 数据驱动 |
| "成功"判定（forging→done · §9③ ✅已裁决）| 土 `audit_verdict.passed`（earth pass）= 成功门槛 | **本文给出门槛**：土审通过=成功。✅已裁决（R6③）：`earth.audit_verdict.passed == true` 是 forging→done 唯一门槛（validate=earth 审查，同一判据）|
| `forge_steps.detail` token 成本（§3.2）| 引擎 `atom_trace` + `token_spent` 回吐控制面 | 执行面产 token 数据，控制面落 forge_steps（毛利核算）|
| token 闸（§5.3）| L2 全局成本闸（§5）+ 控制面 L0 受理粗闸 | ✅两级闸已裁决（R4）：L0 受理粗闸（控制面，422/rejected）+ L1 运行累计硬闸（执行面=本文 L2 层，fail_release）；算法+常量见 §7.3 |
| TTL link（§4.2）| L4 兜底 + 控制面消费 CreditsReleased{ttl_sweep} | 执行面续跑失败的兜底归控制面 |
| owner 取回 / Skill publish | 不在执行面（控制面 + entitlement）| 执行面只产 nail_candidate→finalized_nail，落 skills 由控制面 engrave 后做 |

> **双 token 闸澄清（✅算法+常量已裁决，FORGE_DOMAIN_RESOLUTION R4 两级闸）**：tech_design §1.1 inv2「token 闸先于一切，连 reserve 都不发」是 **L0 受理粗闸**（控制面，reserve 之前：`est = TOKEN_GATE_BASE_TOKENS + ceil(chars(intent_brief)/2) × TOKEN_GATE_INPUT_FACTOR`，`est > FORGE_TOKEN_BUDGET → 422 ErrTokenBudgetExceeded`，job=rejected——输入只有 intent_brief，forge_spec 是 wind 运行时产物受理时不存在；形态级粗闸非精确预估）；本文 L2 是 **L1 运行累计硬闸**（执行面，`token_spent` 跨重锻累加 `> FORGE_TOKEN_BUDGET → fail_release`，单原子 `ATOM_MAX_TOKENS` 截断）。两者不矛盾：前者拦超长/明显超规模意图，后者防"重锻累计失控"。都属不变量 `token_cost_gate`；常量见 §7.3（R4 七常量），指标 `forge_token_gate_rejected_total{gate=l0|l1}` 区分两级命中。命名对照：R4 的 L0/L1 是闸级编号，与本文失败矩阵 L0-L5 层无关（本文 L2 层 = R4 之 L1 闸）。

---

## 7. 模型路由 + escalation 协议（runtime.kernel · a7 · implementation path）

> 内容面：**runtime × kernel** = 运行时的模型选择与升级路径。

### 7.1 模型路由

| 域/节点 | 模型 | 理由 | ACL 端口（tech_design §5.5）|
|---|---|---|---|
| `wind` | DeepSeek | 意图澄清=对话，便宜够用 | `LLMForgePort.ParseIntent` |
| `fire` | DeepSeek | 锻造引擎跑 organ-nail 原子链；成本敏感（客户 ¥5 线）| `LLMForgePort.GenerateArtifact` |
| `earth` | **独立更强模型** | 一致性审查 + 刻录判据**必须独立且更强**：用同一个 DeepSeek 既锻又审会同质化盲点；土是质量守门员，判据基于 Tier0-T 理论符合性，需更强推理 | `LLMForgePort.Validate`（指向更强模型适配器）|
| `water` | DeepSeek | 用户文档=改写/包装，便宜够用 | （文档生成端口）|
| `void` | DeepSeek | 记忆摘要/编码，旁路低优先 | （记忆端口）|

- **earth 独立性（不变量 `earth_stronger_model`）**：土的更强模型与火的 DeepSeek 是**不同模型实例/不同端点**，保证审查不被锻造的同一分布偏差污染。土的判据 = Tier0-T 认知原子论符合性（状态链合法 A3 / 内容面桥接 A5 / Ω 公设 / 3×3 矩阵完整性 if design_doc 类）。
- **成本隔离（tech_design §5.3）**：客户 ¥5 线只走 DeepSeek（火/风/水/空）+ 一次更强模型审（土）。**内部 Opus meta-forge（100k-700k token）绝不经此路由暴露给 ¥5 客户**——那是 windborne 内部锻 nail 用的，不在客户运行时。
- **★ TBD-B（§9）**：DeepSeek 撑 Tier0 理论推理 + organ-nail 多原子链的**质量可用性**未实测；"更强模型"具体选型（更强档 `deepseek-v4-pro` / 外部模型；✅已更正(X11/W17)：旧 DeepSeek-R1 id 2026-07-24 停用，现行 model id 见 payment_integration_spec §3.2）未定。标 TBD（§9.1）。

### 7.2 escalation 协议（L5 价值判断 → 交用户）

```
escalate 节点产 escalation{reason, options}，经控制面送客户，等客户选 → Command(resume=choice) 续图

reason 三类:
  max_reforge   : reforge_count==3 仍 fail → options=[abort_no_charge, accept_best_effort]
  audit_error   : 土自身异常（非质量） → options=[retry_audit, abort_no_charge]  (retry 不计 reforge)
  infeasible    : wind 判意图根本不可锻（无匹配家族/超能力）→ 不进 escalate，wind 直接 END(不计费)

choice 路由（§2.3）:
  abort_no_charge   → fail_release（release 预留，扣 0）
  accept_best_effort→ engrave（接受当前 nail_candidate 为 finalized，commit 扣 1）
  retry_audit       → earth（重审，不+reforge_count）
```

- **价值判断归用户**：reforge 三轮仍不达标，是"花更多钱继续 vs 接受当前最佳 vs 不要了"的**价值权衡**，机器不替用户决定（符合 OPERATION_MANUAL Ω6 Ambiguity-Escalation：认知不确定 → escalate human）。
- **escalation 不阻塞计费真相**：abort 走 release（钱原路释放），accept 走 commit（钱扣）。无论选什么，at_most_one_charge 成立。
- **infeasible 早退**：wind 判不可行 → END 不计费（连 reserve 都不到），不进 escalate（escalate 是已 reserve 后的决策节点）。

### 7.3 运行期配置（policy 非常量）

| 配置 | 默认 | 归属 |
|---|---|---|
| 全局 token 成本闸（L2 = R4 之 L1 运行累计硬闸）| `FORGE_TOKEN_BUDGET=400000`（✅已裁决，FORGE_DOMAIN_RESOLUTION R4，常量表见下）| 运行配置 |
| reforge 上界 | `MAX_REFORGE=3`（✅已裁决 R5·站主可改；不变量 `reforge_bounded_3` 取其默认值）| 运行配置 |
| L0 原子重试次数 | 2-3 | 运行配置 |
| Tier1 shipping gate 严格度 | approved_to_ship / internal_qc_passed | 运行配置（§3.3）|
| earth 更强模型端点 | TBD（§9 选型）| 运行配置 |
| reservation TTL | 10m（与 account 侧一致，tech_design §7.1）| 控制面配置 |

**token 闸常量（✅v0.2 已裁决 · FORGE_DOMAIN_RESOLUTION R4 · 运行期配置，.env 键名 = 左列，站主可调）**：

| 键 | 默认 | 说明 |
|---|---|---|
| `FORGE_TOKEN_BUDGET` | 400000 | 单锻全程累计上限（SYSTEM_DESIGN #17 现值） |
| `ATOM_MAX_TOKENS` | 32000 | 单原子 max_tokens |
| `TOKEN_GATE_BASE_TOKENS` | 150000 | L0 粗闸：五域流水线固定开销估值（实测后校准） |
| `TOKEN_GATE_INPUT_FACTOR` | 50 | L0 粗闸：输入 token 放大系数 |
| `INTENT_MAX_CHARS` | 4000 | D2 形态闸 |
| `FREE_FORGE_TOKEN_BUDGET` | 400000 | 首免线累计上限（SCOPE §8 要求 ≤ 付费线；v0.2 取同值） |
| `MAX_REFORGE` | 3 | 见 R5 |

---

## 8. PoC 最小闭环计划 + 部署/可观测（runtime.product · a8 · deployment/observability）

> 内容面：**runtime × product** = 落地路径 + 可观测。FM-DD-02（runtime.appearance gap）由本节 PoC 观测 + §5.4/§6.1 状态/事件图近似补全。

### 8.1 PoC 最小闭环（验"理论蒸馏 + DeepSeek 可用性"两大 TBD）

PoC 目标 = **跑通一颗真 organ_nail 的五域闭环**，重点验证两大 TBD（§9）：

```
里程碑 M0（最小骨架 · 验拓扑）:
  - LangGraph StateGraph 五域 + 辅助节点接通（mock LLM，验路由/checkpointer/interrupt/计费触点）
  - 计费触点用 stub（断言 at_most_one_charge：成功扣1/失败扣0/未到火扣0）
  - 验火↔土循环 reforge_count≤3 + escalate 分叉

里程碑 M1（接真 organ_nail · 验引擎）:
  - 火内层引擎跑现有 design_doc_forge.S0.2 的 a1→a10（沿用 run_*.py 解释逻辑）
  - 先用本地 Gemma（现有 run_*.py 已验）跑通 → 再切 DeepSeek 对比质量（★ 验 TBD-B）
  - 土用更强模型审一致性（3×3 矩阵 + 状态链 + 内容面桥接）

里程碑 M2（验理论蒸馏 · ★ TBD-A）:
  - 固化 Tier0-T/Tier0-M 蒸馏串（三种形态各试：符号表/few-shot/JSON schema）
  - A/B 测：带 Tier0 vs 不带 Tier0 的锻造质量差（验"质"的价值，ATOMIC_THEORY [SUBSTANCE]）
  - 土的判据稳定性：同 system 重复审同产物是否同判（Ω1 幂等 L1）

里程碑 M3（端到端 · 一个真客户 spec）:
  - wind interrupt 真人在环澄清 → 全链 → 交付 deliverable + void 记忆
  - 接控制面真计费（reserve/commit/release）+ phase 事件回吐
```

- **PoC 不做**：多家族并发、water 精修文档优化、void 记忆深编码（先旁路 stub）、重锻的"只重跑命中原子"优化（先整链重跑）。
- **dogfood 路径**：用 FORGE_RUNTIME 自身作为 design_doc_forge 的输入做 dogfood（M19 自指验证律）——这份文档就是 design_doc_forge 跑出来的，闭环可自验。

### 8.2 部署 / 实现路径（runtime.product）

- **forge-worker**：Python 进程，订阅控制面 NATS work-queue（`forge.jobs`）；LangGraph app 单例 + PostgresSaver(forge_worker_db)。无状态可水平扩（thread_id=forge_id 隔离，checkpointer 持状态）。
- **ACL 适配器**：`LLMForgePort`（DeepSeek + 更强模型双适配器）、记忆端口（void）、文档端口（water）；domain/graph 零 SDK import（tech_design §5.5 hexagonal）。
- **与控制面**：work-queue 消费 + 两个回调 endpoint（phase / billing）。worker 崩溃 → checkpointer 续跑（L4）。
- **配置注入**：模型端点、token 闸值、reforge 上界、Tier1 gate 严格度经运行配置（§7.3）。

### 8.3 可观测（runtime.product · 近似补全 runtime.appearance）

> ✅observability_spec：指标名/label 闭集/告警的唯一权威 = `docs/eng_spec/observability_spec.md` §1.7（forge-worker 表）/§4；本表为语义速览，旧名漂移已按彼文 §1.8 别名作废表修正（`forge_token_gate_fail_release_total`→`forge_token_gate_rejected_total{gate=l1}`、`reforge_count_histogram`→`forge_reforge_count`、`forge_token_spent_histogram`→`forge_tokens_spent`）。

| 指标 | 含义 | 告警 |
|---|---|---|
| `forge_phase_total{phase}` | 各 phase 进入次数 | — |
| `forge_reforge_count`（histogram） | 重锻次数分布（0/1/2/3）| reforge==3 spike（土过严或火质量差）|
| `forge_escalate_total{reason}` | escalation 分布（max_reforge/audit_error）| max_reforge 率高 → 模型/理论蒸馏问题 |
| `forge_tokens_spent`（histogram） | 单锻 token（跨重锻）| p99 高 → 毛利侵蚀（page，tech_design §7.2）|
| `forge_token_gate_rejected_total{gate=l1}` | **L1 累计硬闸**命中（运行中失控；R4 两级闸无「L2」，旧名 `forge_token_gate_fail_release_total` 作废）| spike → 闸过紧/重锻失控 |
| `billing_action_total{action,result}` | reserve/commit/release + ErrResNotHeld 命中 | late_commit (ErrResNotHeld) → ticket（终态守卫工作）|
| `earth_audit_pass_rate` | 土首轮通过率 | 过低 → 火质量差；过高 → 土过松 |
| `atom_l0_retry_total{atom}` | L0 原子瞬态重试 | spike → DeepSeek 不稳/解析脆 |
| `void_skip_total` | 空旁路失败跳过次数 | spike → 记忆服务问题（不阻断锻造）|

- **trace**：root span（一次 forge）+ 子 span：每域节点、每 action_nail（火内）、每次 LLM 调用、每次计费回调。trace_id=forge_id 串全程。
- **runtime.appearance 补全声明**：3×3 矩阵第 9 cell（runtime.appearance）在 design_doc_forge v0.1 family 缺（FM-DD-02）；本文用 §5.4 失败回路图 + §6.1 phase 状态图 + 本节可观测指标**近似补全**，标 partial（§9.3）。

---

## 9. 开口 / TBD + a9 质量自审（禁伪 · 不假装 100%）

### 9.1 ★★ 两大核心 TBD —— 不臆造（a9 禁伪）

| # | TBD 项 | 现状（本文写实假设）| 待验证/拍板 | 影响面 |
|---|---|---|---|---|
| **TBD-A** | **认知原子论蒸馏成可推理 system 的具体形态** | §3.2 给出三块（符号学/认知理论/原子论）+ 离线固化思路；但最终是「紧凑符号表+法则」「few-shot 脚手架」还是「结构化 JSON schema」**未定，未实测** | PoC M2 三形态 A/B 测；土判据稳定性（Ω1 幂等）实测 | Tier0-T 串、火/土的推理可用性、护城河厚度 |
| **TBD-B** | **DeepSeek 能否撑理论推理 + organ-nail 多原子链** | 现有 run_*.py 实证是**本地 Gemma** 跑通；DeepSeek（火）+ 更强模型（土）的质量未实测 | PoC M1 先 Gemma 跑通再切 DeepSeek 对比；土更强模型选型未定 | 模型路由（§7.1）、锻造质量、毛利（更强模型成本）|

### 9.2 承自 tech_design 的 TBD（产品定义 4 项 · ✅v0.2 已全部裁决，见 FORGE_DOMAIN_RESOLUTION R6）

| # | TBD（tech_design §9）| 在本文的体现 |
|---|---|---|
| ① spec 是什么 | ✅已裁决（R6①/R2）：enqueue 载荷=`{intent_brief, materials_ref?, idempotency_key}`，`forge_spec{organ_nail_id,version,a1_inputs}` 由 wind 在 worker 内产出、客户端永不传；wind 域澄清落点见 §2.5（`a1_inputs` 细化形态随 TBD-A PoC）|
| ② 流水线深度（9 原子 vs 轻量）| ✅已裁决（R6②）：按 organ_nail call_chain 数据驱动（几步就几步），不另砍轻量线（§4.2）；token 闸常量已裁决（R4，§7.3）|
| ③ 成功判定 | ✅已裁决（R6③）：`earth.audit_verdict.passed == true` 是 forging→done 唯一门槛（validate=earth 审查，同一判据）——本文 §6.3 门槛正式拍板 |
| ④ 重试/迭代计费 | ✅已裁决（R6④/R5）：同 forge_id 内部回炼 ≤MAX_REFORGE=3 不另计费；失败 release 不扣；"再炼"=新 forge_id 新计费（§1.4/§5）|

### 9.3 其它残留（技术 · 非阻塞）

- **重锻"只重跑命中原子"优化**：首版整链重跑（§4.3），可优化为复用未命中原子的上轮 output（省 token），PoC 后做。
- **wind 会话超时策略**：客户长期不答的处理归控制面 SSE/poll 策略（§2.5），本文不锁（tech_design §9.2）。
- **void 深编码/衰减遗忘**：per-account 记忆的深编码 + 衰减遗忘是记忆系统侧能力（旁路调用），本文只定旁路接口，不定记忆内部算法。
- **water 文档与 design_doc_forge a8 的关系**：水域用户文档是"把锻造产物包装给客户读"，与 design_doc_forge 内部的 runtime.product doc 不同层；water 形态待 agent_water 子文档细化。

### 9.4 a9 质量自审（3×3 矩阵 + 追踪链 + 三 facet · 禁伪）

- **matrix_completeness**：3×3 矩阵 9 cell —— construction.kernel(§3 三层加载内核) / construction.product(§1.4 上下游) / construction.appearance(§2 StateGraph) / engineering.kernel(§4 引擎接口) / engineering.product(§5 失败矩阵+计费 saga) / engineering.appearance(§6 事件+phase) / runtime.kernel(§7 模型路由+escalation) / runtime.product(§8 PoC+可观测) 共 8 cell 实质内容；**runtime.appearance（FM-DD-02 family gap）**用 §5.4/§6.1 图 + §8.3 可观测近似补全，标 **partial**。`matrix_coverage ≈ 89%（8/9 实 + 1 近似）`。
- **traceability**：feature→kernel（§1-4 ← canonical 契约 + tech_design + ATOMIC_THEORY/OPERATION_MANUAL + run_*.py）/→engineering（§5-6 ← 计费不变量 + tech_design §2/§4/§5）/→runtime（§7-8 ← 模型路由 + PoC）三层皆 traced（§6.3 接线表 + §11 锚点是追踪锚）。
- **three_facet**：technical（StateGraph schema / 引擎接口 / 计费触点 Go 回调）✅；business（§1.1 主营变现核心 + §5.3 失败不白扣 + 护城河 §3.6）✅；agent（§10 DD contract + §11 给 5 子文档定锚 + §9 禁伪边界）✅。
- **诚实声明**：本文消费的上游 = canonical 锻造运行时契约（任务给定）+ tech_design.md（L3 派生）+ NailForge 理论/run_*.py（实证）。两大核心 TBD（理论蒸馏形态 / DeepSeek 可用性）**明确标 TBD 未臆造**，并给出 PoC 验证路径（§8.1）。**verdict = CONDITIONAL_GO**：拓扑/状态/计费/失败矩阵设计层通过且高确信；两大 TBD + runtime.appearance partial 为已声明残留，待 PoC 实测。

---

## 10. a10 · 交叉引用 5 个 agent 子文档 + DD 治理合约（草案 · pass-through）

> design_doc_forge a10 末端治理合约 + 本文作为 5 子文档共享基准的交叉引用。family a10 为 partial-30（emit_dd_hooks 未实装），故 contract 为 schema 草案 + 透明 pass-through，不阻断。

### 10.1 5 个 agent 子文档交叉引用（本文 = 共享基准）

| 子文档 | 域/节点 | 详化什么（本文定接口，子文档定内部）| 必须遵守本文的锚点（§11）|
|---|---|---|---|
| `agent_wind.md` | 风·wind | interrupt 人在环对话策略、spec 澄清→a1_inputs 落点、infeasible 判定、Tier1 catalog 选家族 | ForgeState.{messages,forge_spec,escalation}；节点名 wind；phase clarifying；wind_free_before_fire |
| `agent_fire.md` | 火·fire + 内层引擎 | organ-nail 原子 DAG 解释器实现、critique 注入、parallel_block、L0 容错、token 累加 | §4 AtomEngine 接口；ForgeState.{nail_candidate,reforge_count,token_spent}；节点名 fire；phase forging |
| `agent_earth.md` | 土·earth | Tier0-T 符合性判据细则、defects 结构、3×3 矩阵审查、audit_error 区分、更强模型 prompt | ForgeState.audit_verdict{passed,defects}；节点名 earth；earth_stronger_model；phase auditing；reforge_bounded_3 |
| `agent_water.md` | 水·water | finalized_nail → 用户文档的包装、degraded 降级交付（L3）、护城河（不外溢配方）| ForgeState.{finalized_nail,deliverable}；节点名 water；phase documenting；§3.6 IP 边界 |
| `agent_void.md` | 空·void | per-account 记忆旁路写入、深编码/衰减遗忘对接、空失败记日志跳过（L3）| ForgeState.{account_id,finalized_nail,deliverable}；节点名 void；旁路不阻断；phase done |

### 10.2 DD 治理合约（草案 · runtime gate = pass-through 待 v0.3）

```yaml
dd_agent_contract:
  schema_version: "0.2"
  doc_scope: docs/services/nailforge/forge_runtime/FORGE_RUNTIME.md
  is_canonical_base_for: [agent_wind.md, agent_fire.md, agent_earth.md, agent_water.md, agent_void.md]
  identity_required: [framework, model, version, caller_id, attestation, dd_role]   # dd_role ∈ tech_lead|forge_runtime_eng|design_lead
  task_types: [dd_authoring, dd_review, dd_extension, dd_consistency_check]
  bound_principles:
    - { pr_id: PR-DD-01, severity: hard, summary: "3×3 矩阵完整性（runtime.appearance partial，改文不得删 §5.4/§6.1 图 + §8.3 可观测补全）" }
    - { pr_id: PR-DD-02, severity: hard, summary: "feature→kernel/eng/runtime 三层追踪链不得断（§6.3 接线表 + §11 锚点是追踪锚）" }
    - { pr_id: PR-DD-03, severity: soft, summary: "technical/business/agent 三 facet 每节保留" }
    - { pr_id: "PR-DD-04..09", severity: advisory, summary: "deferred to v0.3 origin extraction" }
  invariants_must_not_rename:   # 任务强约束（§11.3 全集）
    - reserve_commit_release / ErrResNotHeld / ttl_link_kills_dead_forging / token_cost_gate / first_forge_free / outbox
    - single_session_single_forge / at_most_one_charge / reforge_bounded_3 / wind_free_before_fire
    - earth_stronger_model / tier0_theory_resident / private_theory_not_shipped
  canonical_names_must_not_drift:   # 5 子文档共享 · 不得改名
    forge_state_fields: [session_id, account_id, messages, forge_spec, nail_candidate, audit_verdict,
                         reforge_count, finalized_nail, deliverable, escalation, billing, token_spent]
    nodes: [wind, reserve, fire, earth, engrave, water, void, escalate, fail_release]
    phases: [clarifying, forging, auditing, documenting, done, failed]
    billing_touchpoints: [reserve@reserve, commit@engrave, release@fail_release]
  tbd_must_not_fabricate:   # ★ 禁伪
    - theory_distillation_form (§9.1 TBD-A)
    - deepseek_theory_reasoning_capability (§9.1 TBD-B)
    - spec_definition / pipeline_depth / success_criterion / retry_billing (承自 tech_design §9)
  runtime_enforcement:
    pre_authoring_hooks: [".dd-harness/hooks/pre-authoring.sh (check matrix + traceability + no-rename + no-fabricate-TBD)"]
    pre_handoff_hooks: ["chain_to: agent_wind/fire/earth/water/void.md (子文档须引本文锚点) + backend_code_forge(实现)"]
    violation_policy: { hard: block_and_revert, soft: warn_and_log, cognitive_uncertainty: escalate_human }
    current_mode: pass_through   # 透明 · 待 v0.3 实装 gate
  observability:
    trace_id_propagation: required (trace_id=forge_id)
    audit_log_path_template: ".dd-harness/audit/{caller_id}/"
```

**admission_doc_summary**（≤500 字纯文本）：本文是 windborne nailforge 锻造执行运行时（Python forge-worker + LangGraph）的总设计文档，锻造自 design_doc_forge.S0.2（a1→a10）。它是风/火/土/水/空 5 个 agent 子文档的共享 canonical 基准——ForgeState 字段、9 节点名、6 phase、3 计费触点逐字锚定于此，子文档不得改名/漂移。承重约束：单会话单锻造完成即结束；全程至多扣一次（reserve@reserve/commit@engrave/release@fail_release，ref_no=forge_id 幂等）；火↔土质量重锻≤3 带 critique，==3 escalate 交用户；风进火前免费；earth 用独立更强模型做一致性审查（其余四域 DeepSeek）；Tier0 认知原子论+操作手册常驻 system 且是土的判据；theory_formal/materials/nail 配方私有不进客户交付（护城河）。计费不变量 ErrResNotHeld 终态守卫不复扣、TTL link 杀死态、outbox 同 tx 承自控制面 tech_design.md。两大核心 TBD（理论蒸馏的具体形态 / DeepSeek 能否撑理论推理）明确标禁臆造，给出 PoC M0-M3 验证路径。runtime gate 当前 pass-through，待 v0.3 实装。

---

## 11. ★ 给 5 个子文档定下的 canonical 锚点（不得改名/漂移）

> 这是 agent_wind/fire/earth/water/void.md 共享的硬基准。任何子文档引用 ForgeState 字段/节点/事件/计费触点，必须逐字用以下名字。

### 11.1 ForgeState 字段（12 个 · §2.1）
`session_id`(=forge_id=thread_id) · `account_id` · `messages` · `forge_spec{organ_nail_id,version,a1_inputs}` · `nail_candidate` · `audit_verdict{passed,defects[]}` · `reforge_count` · `finalized_nail` · `deliverable` · `escalation{reason,options[]}` · `billing{reserved,committed,released,reservation_id,free_path}` · `token_spent`

### 11.2 节点名（9 个 · §2.2）+ phase 事件（6 个 · §6.1）
- 节点：`wind` · `reserve` · `fire` · `earth` · `engrave` · `water` · `void` · `escalate` · `fail_release`
- phase：`clarifying`(wind) · `forging`(fire) · `auditing`(earth) · `documenting`(water) · `done`(+void) · `failed`

### 11.3 计费触点（§5.3）+ 路由关键边（§2.3）
- 计费触点：`reserve@reserve`（500c 或首免）· `commit@engrave` · `release@fail_release`；ref_no=forge_id 幂等；全程至多扣一次。
- 路由关键边：wind→(spec_ok)reserve / wind→(infeasible)END(不计费) · reserve→(ok)fire / reserve→(insufficient)END(ErrInsufficient) · fire→earth · earth→{pass:engrave | fail&count<3:fire(+1) | fail&count==3:escalate(max_reforge) | audit_error:escalate} · engrave→water→void→END · escalate→{abort:fail_release | accept:engrave} · 任意→(token超闸)fail_release(L2)

### 11.4 不变量全集（§invariants_locked · 任务强约束不改名）
承自控制面：`reserve_commit_release` · `ErrResNotHeld` · `ttl_link_kills_dead_forging` · `token_cost_gate` · `first_forge_free` · `outbox`
本文新增：`single_session_single_forge` · `at_most_one_charge` · `reforge_bounded_3` · `wind_free_before_fire` · `earth_stronger_model` · `tier0_theory_resident` · `private_theory_not_shipped`

### 11.5 三层上下文锚（§3）
`ContextLoader.{tier0_theory(认知原子论蒸馏=符号学+认知理论+原子论), tier0_manual(操作手册SOP), tier1_catalog(verdict过滤的shipping nail), tier2_target(选中organ_nail+action_nails), assemble_atom_prompt(每原子 system=Tier0 / user=action prompt+input_mapping)}`；护城河：deliverable 不含 Tier0/theory_formal/materials/nail配方。

### 11.6 火内层引擎锚（§4）
`AtomEngine.run(organ_nail, action_nails, inputs, critique) → NailCandidate{outputs, terminal_output, token_spent, atom_trace}`；支持 sequential + parallel_block；L0 退避重试不计预算；泛化自 scripts/run_*.py。

---

## 12. windborne 实现注记（落地登记 · 不改设计正文）

- **2026-06-12 转换器范式（站主裁决「锻造是引用原料库，然后转换，deepseek只是转换器」）**：§3.6「materials 不加载进锻造」与 §11.2 九节点闭集已由 `docs/eng_spec/forge_order_loop_spec.md` 取代/扩展（11 节点 +materials +confirm）；v0.3 增量把"不许凭空"升级为四节点强约束——wind 列所需原料类型清单、confirm 兼任溯料台判原料充分度（缺料 → `insufficient_materials` 驳回扣 0）、fire 按选矿厂四步契约只做蒸馏重组（领域断言溯源标注 material_id）、earth 审计加溯源/审效/受众分层维度。手册锚定表与结构化路由结论（LLM 路由器 / Go 执行器分界）见 forge_order_loop_spec §8。本文 §3 三层上下文、§5.3 计费触点、§11.4 不变量全集不受影响。
