# 锻造域统一裁决 (FORGE_DOMAIN_RESOLUTION) · v0.2

> 产出: 2026-06-10 · 目的: 关闭 REVIEW_GAPS B1 批次（G-02/G-03/G-07/G-22/G-42/G-48/G-53/G-59）。
> 本文是锻造域冲突的**裁决记录 + 回写指令源**。裁决一经回写到权威文件（migration_plan / api_spec / SCOPE / nailforge tech_design / SYSTEM_DESIGN / FORGE_RUNTIME），以回写后的权威文件为准，本文降级为决策留痕。
> 裁决原则: ①L1 v0.2 优先 ②6/10 最新批次 > 6/9 ③产品级取保守 MVP、机制级取 SYSTEM_DESIGN/FORGE_RUNTIME 最新设计 ④全部标注「站主可改」项。

---

## R1. 词汇表统一：三套阶段模型的关系（裁决 G-53/G-59 之「步集」）

三套词汇**全部保留，各司其职，闭集锁死**：

| 词汇表 | 闭集 | 用途 | 落点 |
|---|---|---|---|
| ForgeJob.status（粗粒度） | `pending → queued → forging → done \| failed \| rejected` | 控制面状态机 + 客户可见 | forge_jobs.status CHECK |
| 节点 node（9 个） | `wind · reserve · fire · earth · engrave · water · void · escalate · fail_release` | 执行面 LangGraph 图 + phase 回调 node 字段 + forge_steps.step | forge_steps.step CHECK |
| phase 事件（6 个） | `clarifying(wind) · forging(fire) · auditing(earth) · documenting(water) · done · failed` | 对外进度（poll/SSE）+ phase 回调 phase 字段 | API DTO 枚举 |

- **旧四步 `parse|generate|validate|package` 全面废弃**（v0.1 残留）。migration_plan §6.2 与 nailforge tech_design §3.2 的 step 注释改为 9 节点闭集并锁 CHECK。
- 映射：`parse≈wind`、`generate≈fire`、`validate≈earth`、`package≈water`，语义由五域定义接管。
- `clarifying/auditing/documenting` 是 `forging` 的细粒度子态（FORGE_RUNTIME §6.1 既有裁决），不改粗粒度 status；唯 `done/failed` 改终态。
- 新增 `queued` 态（SYSTEM_DESIGN 土域 W2）：受理完成（闸+reserve+enqueue 成功）后、worker 第一个 phase 回调到达前。

## R2. 计费锚点与执行序（裁决 G-22/G-53 之「计费锚点两套」）

**v0.2 统一时序**（Model A 受理时同步 reserve；与 SCOPE/api_spec/L3 三源一致，UX 立即 402/422）：

```
POST /v1/forge
  → D2 形态校验 (INTENT_MAX_CHARS=4000, 超→400 INTENT_TOO_LONG)
  → L0 受理 token 闸 (R4, 超→422 ErrTokenBudgetExceeded, 永不进 forging, 零计费)
  → 同步 reserve: free_forge_quota>0 ? reserve-free : reserve(500, ref_no=forge_id)
      (ErrInsufficient→402, job=rejected; ErrNoFreeQuota→自动降级付费 reserve)
  → tx1: forge_jobs(status=queued, queued_at=now) + outbox(ForgeRequested{forge_id,account_id,brief_hash})
  → enqueue forge.jobs {forge_id, account_id, intent_brief, materials_ref?, idempotency_key}
  → 202 {forge_id, status:"queued"}
worker 拉取 → 第一个 phase 回调(clarifying/wind) → 控制面 forge_jobs.status=forging
  → wind(v0.2 one-shot 产 forge_spec) → reserve 节点(v0.2 退化为 GET billing-state 校验==reserved 的守卫)
  → fire ⇄ earth (质量回炼 ≤MAX_REFORGE, 带 critique; ==MAX_REFORGE → escalate)
  → earth.audit_verdict.passed==true → engrave 节点:
      POST /internal/forge/:id/billing {action: commit|commit_free}
      控制面执行（计费集中在控制面，worker 永不直连 account——SCOPE §3.6 "centralized" 确认为是）:
        ① account.commit(/commit-free)（终态守卫 ErrResNotHeld）
        ② tx-intent: forge_commit_intents(skill_payload, skills_landed=false) 单独先提交
        ③ tx-main: skills 行 + forge_jobs(done, skill_id) + outbox(ForgeCompleted, SkillForged)
        ④ forge_commit_intents.skills_landed=true
      应答 4 类处置矩阵照 SYSTEM_DESIGN 土域 §4（200/ErrResNotHeld/ErrUnknownRes/超时回查）
  → water(bundle 覆写 full/degraded → phase 回调更新 skills.doc_status/bundle_state + outbox DeliverableUpgraded)
  → void(fail-open 旁路) → END
任意节点失败/token 累计超闸 → fail_release 节点:
      POST /internal/forge/:id/billing {action: release|release_free}
      控制面: account.release → forge_jobs(failed, fail_reason) + outbox(ForgeFailed)
```

- **P1 迁移预告**：开启多轮澄清后 reserve 锚点移到 worker reserve 节点（SYSTEM_DESIGN 风域模型，澄清期间零计费），`queued` 态与 billing-state 回查端点已为此预留，对外契约不变。
- **恢复真相源排序 / P1–P7 崩溃矩阵 / 危险窗口 sweeper** 照 SYSTEM_DESIGN 土域 §4-§6 全文采纳（G-42 的回写即把这些从 SYSTEM_DESIGN 搬进 nailforge tech_design + SCOPE）。

## R3. 两个后台 daemon + 看门狗（裁决 G-42）

| 进程/任务 | 周期 | 谓词 | 动作 |
|---|---|---|---|
| **engrave reconcile-sweeper** | 30s | `forge_commit_intents WHERE skills_landed=false AND committed_at < now()-ENGRAVE_GRACE(60s)` FOR UPDATE SKIP LOCKED | 从 skill_payload 幂等补落 skills（uq_skills_artifact 兜底）+ 补 outbox；告警 orphan_commit_intent |
| **受理看门狗** | 60s | ① `status=pending AND age > ACCEPT_DEADLINE(5m)`（受理半途崩溃）② `status=queued AND age > QUEUE_DEADLINE(15m)`（worker 从未拉取/enqueue 丢失） | ① GET billing-state: none→rejected(accept_timeout) 零计费；reserved→release→rejected ② release(_free)→failed(enqueue_lost) |
| TTL link 消费者（既有） | 事件驱动 | `CreditsReleased{cause=ttl_sweep}` | forging→failed(ttl_release)，幂等 by reservation_id |

fail_reason 闭集（开放 text 收窄为应用层枚举，DB 不锁 CHECK——照 SYSTEM_DESIGN ④C.23 默认）：`ttl_release | pipeline_error | audit_failed | token_budget_exceeded | accept_timeout | enqueue_lost | escalate_abort | artifact_upload_failed`。

## R4. token 成本闸：两级设计（裁决 G-48）

锁定不变量 `token_cost_gate` 落地为**两级闸**，诚实分工：

- **L0 受理粗闸**（控制面，reserve 之前，驱动 `rejected`/422）：
  `est = TOKEN_GATE_BASE_TOKENS + ceil(chars(intent_brief)/2) × TOKEN_GATE_INPUT_FACTOR`
  `est > FORGE_TOKEN_BUDGET → 422 ErrTokenBudgetExceeded`。
  输入只有 intent_brief（forge_spec 是 wind 运行时产物，受理时不存在——三处文档对闸输入的分歧以此为准收口）。L0 是**形态级粗闸**（拦超长/明显超规模意图），不是精确预估。
- **L1 运行累计硬闸**（worker，真实成本保护）：每次 LLM 调用后 `token_spent` 累加，`> FORGE_TOKEN_BUDGET` → 路由 fail_release（release，不 commit，成本已花部分记录供毛利分析）；单原子 `ATOM_MAX_TOKENS` 截断。

**常量（运行期配置，.env 键名 = 左列，站主可调）**：

| 键 | 默认 | 说明 |
|---|---|---|
| `FORGE_TOKEN_BUDGET` | 400000 | 单锻全程累计上限（SYSTEM_DESIGN #17 现值） |
| `ATOM_MAX_TOKENS` | 32000 | 单原子 max_tokens |
| `TOKEN_GATE_BASE_TOKENS` | 150000 | L0 粗闸：五域流水线固定开销估值（实测后校准） |
| `TOKEN_GATE_INPUT_FACTOR` | 50 | L0 粗闸：输入 token 放大系数 |
| `INTENT_MAX_CHARS` | 4000 | D2 形态闸 |
| `FREE_FORGE_TOKEN_BUDGET` | 400000 | 首免线累计上限（SCOPE §8 要求 ≤ 付费线；v0.2 取同值） |
| `MAX_REFORGE` | 3 | 见 R5 |

指标 `forge_token_gate_rejected_total{gate=l0|l1}` 区分两级命中。

## R5. 重锻次数（裁决 G-53 之「0 vs ≤3」冲突）⚠️ 产品级，站主可改

**采纳 MAX_REFORGE=3**（FORGE_RUNTIME 不变量 `reforge_bounded_3` + SYSTEM_DESIGN DEC-4），否决 SCOPE §8 的「0 MVP」：
- 理由：fire⇄earth 质量回炼是流水线内在设计（earth 审查不过带 critique 回炼），砍为 0 等于「earth 一票失败」，首锻失败率与体验不可接受；成本风险已由 L1 累计闸（R4）硬封顶，回炼不会突破 FORGE_TOKEN_BUDGET。
- 语义：同 forge_id 内部回炼不另计费；`==MAX_REFORGE` → escalate（用户选 abort→release / accept_best_effort→engrave）。「再炼一次」=新 forge_id=新计费（不引入 parent_job_id）。
- 回写 SCOPE §8 行：`Max reforge inside same paid forge | 3 (config MAX_REFORGE; internal quality loop, no extra billing; cost capped by FORGE_TOKEN_BUDGET)`。

## R6. nailforge tech_design §9.1 产品定义 4 项 TBD → 全部已裁决

| # | 裁决 | 来源 |
|---|---|---|
| ① spec | 对外 `/v1/forge` body = `{intent_brief: string(≤4000), materials_ref?: string}`；`forge_spec{organ_nail_id,version,a1_inputs}` 是 wind 运行时内部产物，客户端永不传 | SYSTEM_DESIGN DEC-1 + 风域 2 |
| ② 流水线深度 | 按 organ_nail call_chain 数据驱动（几步就几步），不另砍轻量线；成本由 token 闸守 | SYSTEM_DESIGN DEC-2 |
| ③ 成功判定 | `earth.audit_verdict.passed == true` 是 forging→done 唯一门槛（validate=earth 审查，同一判据）；audit 不过且回炼耗尽 → escalate；abort→failed 不扣费 | SYSTEM_DESIGN DEC-3 |
| ④ 重试/迭代计费 | 同 forge_id 内部回炼 ≤3 不另计费；失败 release 不扣；重试/再炼=新 forge_id 新计费 | SYSTEM_DESIGN DEC-4 + R5 |

`forge_jobs.spec` 列改名语义：存 `{intent_brief, materials_ref?, brief_hash}` 受理快照（列名不改，注释改）；ForgeRequested 载荷 `spec_hash → brief_hash`。

## R7. API 增量（裁决 G-02/G-03，回写 api_spec §5 + SCOPE §3.6）

### 对外（v0.2 范围）
| Method | Path | Auth | 说明 |
|---|---|---|---|
| POST | `/v1/forge` | jwt | body `{intent_brief, materials_ref?}` → `202 {forge_id, status:"queued"}`；错误 400(INTENT_REQUIRED\|INTENT_TOO_LONG\|UPLOAD_NOT_SUPPORTED)/422 ErrTokenBudgetExceeded/402 ErrInsufficient/429 TooManyActiveSessions/503 ForgeQueueSaturated |
| GET | `/v1/forge/:id` | jwt+owner | → `200 {id, status, phase?, steps[], skill_id?, fail_reason?, estimated_wait?, pending_clarify?}` |
| POST | `/v1/forge/:id/abandon` | jwt+owner | body `{}` → `200 {status:"rejected"\|"failed"}` 幂等；pending/queued→rejected(零计费或 release)，forging→失败路由 fail_release；终态→200 返现状 |

### 对外（P1 注册，v0.2 禁用——MVP wind one-shot 无澄清，轮询替代 SSE）
| Method | Path | 说明 |
|---|---|---|
| POST | `/v1/forge/:id/clarify` | body `{clarify_turn_id, answer}`；409 ForgeSessionClosed/409 ClarifyTurnStale/410 Gone |
| GET | `/v1/forge/:id/stream` | SSE，event∈{clarify,progress,escalation,done,failed}，单调 id + Last-Event-ID 补发 |

### internal（worker ↔ 控制面，G-03 schema）
| Method | Path | Req | Resp |
|---|---|---|---|
| POST | `/internal/forge/:id/phase` | `{phase: enum6, node: enum9, phase_seq: int, state: "started"\|"ok"\|"error", terminal: bool, forge_state_summary?: object, skill_payload?: {name,version,manifest,artifact_ref,doc_status,bundle_state}, fail_reason?: string, tokens?: {prompt_tokens,completion_tokens,model,cost_usd}}` | `200 {accepted:true}`；幂等键 `(forge_id, node, phase_seq)`；乱序(seq<已收) 丢弃 200；terminal 去重 |
| POST | `/internal/forge/:id/billing` | `{action: "commit"\|"commit_free"\|"release"\|"release_free", idempotency_key: "<forge_id>:<action>:<attempt_group>"}` | `200 {billing_state}`；执行 R2 控制面链；4 类应答处置照土域矩阵 |
| GET | `/internal/forge/:id/billing-state` | — | `200 {billing_state: "none"\|"reserved"\|"committed"\|"released", reservation_id?, kind?: "paid"\|"free"}`（REC-3 崩溃回查，以 account 终态为真相重建） |

新错误码并入闭集（owner=nailforge）：`ForgeSessionClosed(409)`、`ClarifyTurnStale(409)`、`TooManyActiveSessions(429)`、`ForgeQueueSaturated(503)`、`INTENT_TOO_LONG/INTENT_REQUIRED/UPLOAD_NOT_SUPPORTED(400 子码)`。

## R8. forge_db DDL 增量（裁决 G-07/G-59，回写 migration_plan §6 + nailforge tech_design §3）

```sql
-- forge_jobs: queued 态 + queued_at（expand, 可逆）
ALTER TABLE forge_jobs DROP CONSTRAINT forge_jobs_status_check;
ALTER TABLE forge_jobs ADD CONSTRAINT forge_jobs_status_check
  CHECK (status IN ('pending','queued','forging','done','failed','rejected'));
ALTER TABLE forge_jobs ADD COLUMN queued_at timestamptz;        -- 受理完成入队时间（看门狗谓词）
-- down: 反向收窄 CHECK + DROP COLUMN（greenfield 直接并入建表）

-- forge_steps.step 收窄为 9 节点闭集
-- step text NOT NULL CHECK (step IN ('wind','reserve','fire','earth','engrave','water','void','escalate','fail_release'))
-- detail jsonb: {phase, phase_seq, tokens:{prompt_tokens,completion_tokens,model,cost_usd}, summary}

-- skills: water 域两列（expand）
ALTER TABLE skills ADD COLUMN doc_status  text NOT NULL DEFAULT 'pending'
  CHECK (doc_status IN ('complete','pending'));
ALTER TABLE skills ADD COLUMN bundle_state text NOT NULL DEFAULT 'nail_only'
  CHECK (bundle_state IN ('nail_only','full','degraded'));

-- ★ forge_commit_intents（土域先行意图日志，危险窗口补偿的真相载体）
CREATE TABLE forge_commit_intents (
  forge_id       uuid PRIMARY KEY REFERENCES forge_jobs(id) ON DELETE RESTRICT,
  reservation_id uuid NOT NULL,
  action         text NOT NULL CHECK (action IN ('commit','commit_free')),
  skill_payload  jsonb NOT NULL,    -- {name,version,manifest,artifact_ref,doc_status,bundle_state}: sweeper 补落 skills 的全部材料
  skills_landed  boolean NOT NULL DEFAULT false,
  committed_at   timestamptz NOT NULL DEFAULT now(),
  landed_at      timestamptz
);
CREATE INDEX ix_commit_intents_unlanded ON forge_commit_intents (committed_at)
  WHERE skills_landed = false;       -- reconcile-sweeper 扫描谓词
-- down
DROP TABLE forge_commit_intents;
```

保留策略：`forge_commit_intents` 已收敛行保留 30d（对齐冷备期，SYSTEM_DESIGN ④C.21）。

## R9. 回写矩阵（执行清单）

| 目标文件 | 动作 | 关闭 |
|---|---|---|
| eng_spec/migration_plan.md §6 | R8 DDL 并入（greenfield 直接建表形态 + 注明 expand 增量来源）；§6.2 step 注释改 9 节点 | G-07/G-59 |
| eng_spec/api_spec.md §5 | R7 全部端点替换/新增；错误码并入 §8 索引 | G-02/G-03 |
| services/nailforge/tech_design.md | §1.3 状态机加 queued；§2.1 端点对齐 R7（{spec}→{intent_brief}）；§3 DDL 对齐 R8；§6 mermaid 更新（两级闸/engrave 链/MAX_REFORGE）；§9.1 四项 TBD 改「已裁决→R6」；§7.1 配置表并入 R4 常量 | G-22/G-42/G-53 |
| MICROSERVICE_BACKEND_SCOPE.md | §3.6 端点表对齐 R7（abandon 入 v0.2，clarify/stream 标 P1，3 internal 回调标 schema 见 api_spec）；§3.6 规则补 queued/看门狗/sweeper；§8 MAX_REFORGE=3 + token 闸两级常量 | G-42/G-53 |
| SYSTEM_DESIGN.md | ④A.2/④A.4 标「已回写 ✅(本文)」；④B.9 标「已裁决=DEC-2 维持」；④C.17 常量标「已落 R4」 | G-42 |
| services/nailforge/forge_runtime/FORGE_RUNTIME.md | §1.4/§2.1 enqueue 载荷 forge_spec→intent_brief（wind 在 worker 内产 spec）；§6.2/§7 token 闸标「算法+常量=R4 已裁决」 | G-53 |

**未含（属其它批次）**：context_map E20 载荷与事件登记（B2）；ENGINEERING_LOGIC v0.1 标注（B5）；worker 测试/CI（B6）。

## R10. 站主可改的产品裁决汇总（默认已采纳，改动需重跑回写）

1. R5 MAX_REFORGE=3（保守可改 0：体验降级、首锻失败率升）
2. R4 全部常量默认值（实测后调）
3. clarify/SSE 押后 P1（改为 v0.2 启用则 D5 八态契约随之入 v0.2）
4. v0.2 reserve 锚点在受理时（P1 澄清开启后迁 worker reserve 节点）
