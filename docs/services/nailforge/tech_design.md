---
# windborne · nailforge 服务 · 自包含技术方案（一服务一文档 · L3 技术方案）
# Forged with NailForge design_doc_forge.S0.2-E0-A0-L1 (a1→a10; 3×3 矩阵 collapse 成单服务自包含文档)
# kernel = 锻造领域/Skill 聚合/不变量 · engineering = 流水线/API/schema/计费钩子/事件 · runtime = DeepSeek 调用/token 闸/可观测
service: nailforge
port: 8085
db: forge_db
bc: [ForgeJob, Skill]
forge:
  organ_nail: design_doc_forge.S0.2-E0-A0-L1
  flow: "a1 kernel.construct → a2 kernel.product → a3 kernel.appearance → a4 eng.construct → a5 eng.product → a6 eng.appearance → a7 runtime.construct → a8 runtime.product → a9 audit(禁伪) → a10 contract"
  matrix_note: "3×3 矩阵（construction×engineering×runtime × kernel/product/appearance）压缩进本服务文档的 §0..§7；FM-DD-02 已知 gap（v0.1 缺 runtime.appearance）在 §7 用可观测+测试覆盖近似补全；锻造域 v0.2 统一裁决（FORGE_DOMAIN_RESOLUTION R1–R8）已并入本文"
envelope:
  producer: claude-opus-4-8[1m]
  produced_at: "2026-06-09T00:00:00Z"
  confidence: 0.90   # 状态机/计费钩子/持久化/publish/owner 取回/TTL link 高确信；原产品定义 4 项 TBD 已裁决（FORGE_DOMAIN_RESOLUTION R6，见 §9.1）
  audience: [backend_engineer_implementing_nailforge, tech_lead_reviewing_forge_cost_path, ops_on_call]
authority_chain:
  - "L1 最高优先: ARCHITECTURE.md §0 v0.2 范畴收缩（DeepSeek 驱动 / 首锻免费 / 单次 token 成本闸 / nailforge 厚壳 parse→generate→validate→package）——厚壳四步为 v0.1 历史表述，v0.2 已裁决 9 节点五域，见 FORGE_DOMAIN_RESOLUTION R1"
  - "业务计算: BUSINESS_LOGIC.md §4（单位经济·R1 吃毛利→设上限）+ PRICING_AND_BILLING.md §0/§3（500c=¥5 / 首免成功才扣失败复原 / 单次 token 闸 / 锻造扣费原子流程）"
  - "L2 切片: ddd/{design_doc.md(v1 §5 实体表 + §7 reserve/commit/release Go 参考), design_doc_delta_v2.md(§2.2 Skill-as-asset/publish), design_doc_delta_v3.md(§8 forge TTL linkage GAP-T + §1 terminal-state guard ADR-008)}"
  - "L2 工程: eng_spec/{api_spec.md §5 + §5.1 owner 取回 vs buyer 下载, migration_plan.md §6 forge_db, backend_eng_spec.md §3.1/§4.7 forge_service}"
  - "L2 交互图: diagrams/db_interaction_forge.mmd（reserve→pipeline→commit|release + TTL sweep cascade）"
invariants_locked:  # 不改名（任务强约束）
  - reserve_commit_release       # 两阶段钱包协议（forge 失败不白扣）
  - ErrResNotHeld                # 终态守卫：对 released 的迟到 Commit 拒绝，永不复扣
  - ttl_link_kills_dead_forging  # CreditsReleased{cause=ttl_sweep} → ForgeJob forging→failed(ttl_release)，idempotent by reservationId
  - owner_retrieve_vs_buyer_download_independent  # owner 凭 skills.account_id 所有权 / buyer 凭 asset 权益，两路独立禁合并
  - outbox                       # save aggregate + INSERT outbox 同一 tx，relay 转发 NATS
  - token_cost_gate              # token 预算闸（控 DeepSeek R1 失控成本；v0.2 已裁决两级闸 L0+L1，见 FORGE_DOMAIN_RESOLUTION R4）
  - first_forge_free             # 每账号 1 次首锻免费；成功才消耗，失败 release_free 复原
---

# windborne · nailforge 服务技术方案（自包含）

> 本文档是 nailforge（锻造 · 核心 SaaS）一个服务的全部技术方案，自包含、不依赖读者翻阅其它 L2 文档即可实现。
> 锻造自 NailForge `design_doc_forge.S0.2`，按 a1→a10 跑；3×3 矩阵（construction × engineering × runtime）×（kernel/product/appearance）压缩进 §0..§7。
> **冲突裁决**：以 L1 `ARCHITECTURE.md §0 v0.2` + 业务为准，不臆造。诚实标 partial / TBD。
> ✅ **产品定义 4 项已裁决（v0.2，见 FORGE_DOMAIN_RESOLUTION R6）**：①客户输入 = `{intent_brief, materials_ref?}` ②流水线深度 = 按 organ_nail call_chain 数据驱动（9 节点五域）③"成功"判定 = `earth.audit_verdict.passed == true` ④同 forge_id 内部回炼 ≤3 不另计费、重试/再炼=新 forge_id 新计费。原问题文字保留在 §9.1 作历史；其余（状态机/计费钩子/持久化/publish/owner 取回/TTL link）照 L2 设计**写实**。

---

## 0. 职责边界（construction.kernel / construction.product · a1+a2）

### 0.1 一句话职责
nailforge 是 windborne 的**主营变现核心**：**按次自助锻造（¥5/次 = 500 fen-credit，首锻免费）**的厚壳服务。它持有两个聚合 —— **ForgeJob**（锻造作业的生命周期 `pending→queued→forging→done|failed|rejected`）与 **Skill**（锻造产物的持久化 + owner 归属 + 上架/下架）。它驱动 **DeepSeek** 跑流水线（9 节点五域 `wind·reserve·fire·earth·engrave·water·void·escalate·fail_release`，v0.2 已裁决见 FORGE_DOMAIN_RESOLUTION R1；旧四步 `parse→generate→validate→package` 废弃），并用 **预留→提交→释放（reserve→commit→release）** 两阶段钱包协议保证「锻造失败不白扣」，用 **两级 token 成本闸（R4）** 守住 DeepSeek（尤其 R1-reasoner）的失控成本以护毛利。

### 0.2 IN（nailforge 做）
- **ForgeJob 聚合**：作业意图 + 生命周期状态机 + 流水线步骤追踪（`forge_steps`）。状态机 `pending→queued→forging→done|failed|rejected`（§1.3）。
- **Skill 聚合**：锻造产物持久化。`owner = account_id`；`manifest jsonb`；`artifact_ref`（对象存储 handle，**== buyer asset_ref，零额外存储**）；`publish_state{unpublished|published}` + `list_price`；`publish()` / `unpublish()`（§1.2 / §1.4）。
- **计费钩子（同步 REST 到 account/Wallet，本地 tx 外）**：`reserve(500c 或首免, ref=forge_id)` → 成功 `commit` / 失败 `release`（§2.2 / §5.1）。这是全站唯一允许的「用户等待结果时」的同步钱包路径（api_spec §1.2）。
- **首锻免费**：每账号 1 次；首免路径走 `reserve_free`/`commit_free`/`release_free`，**成功才消耗额度，失败复原**（PRICING §3 / §7）。
- **token 成本闸（两级 · v0.2 已裁决，FORGE_DOMAIN_RESOLUTION R4）**：L0 受理粗闸（reserve 之前，超闸 → `rejected`/422 `ErrTokenBudgetExceeded`，永不进 forging）+ L1 运行累计硬闸（worker `token_spent` 累加超 `FORGE_TOKEN_BUDGET` → fail_release），防 R1 失控吃毛利（BUSINESS_LOGIC §4 / PRICING §3；§1.1 inv2）。
- **DeepSeek 流水线编排**：9 节点五域 `wind·reserve·fire·earth·engrave·water·void·escalate·fail_release`（v0.2 已裁决，FORGE_DOMAIN_RESOLUTION R1；旧四步 `parse→generate→validate→package` 废弃；成功判定 = `earth.audit_verdict.passed`，R6③），全程经 ACL 端口调 DeepSeek（domain 不 import SDK）；**记录每步真实 token 成本供毛利核算**（PRICING §3/§8）。
- **TTL link 杀锻造死态**：消费 `CreditsReleased{cause=ttl_sweep}` → `ForgeJob forging→failed(reason=ttl_release)`，idempotent by `reservation_id`（design_doc_delta_v3 §8 GAP-T）。
- **owner 取回**：`GET /internal/skills/:id/artifact-url`，凭 `skills.account_id` 所有权签名对象存储 URL，与 buyer 下载**独立**（api_spec §5.1）。
- **outbox**：save aggregate + INSERT outbox 同一 tx，relay 转发 NATS（解决 dual-write）。
- 事件外溢：`ForgeRequested / ForgeCompleted / ForgeFailed / SkillForged / SkillPublished / SkillUnpublished`（§4）。

### 0.3 OUT（nailforge 不做 · 边界硬线）
| 不做 | 归属 | 依据 |
|---|---|---|
| credits 钱包内部 / 余额 / reserve-commit-release 的**真实记账** | **account 服务（Wallet 聚合）** | design_doc §7；nailforge 只**同步调** reserve/commit/release，不碰钱包内部不变量 |
| TTL sweep 本身（扫描 held 超时 reservation 并 release） | **account 服务（钱包 TTL sweeper）** | nailforge 只**消费** `CreditsReleased{cause=ttl_sweep}`，不扫钱包 |
| 充值 / 折扣换算 / credits 入账 | **commerce + payment + account（消费 OrderFulfilled）** | PRICING §2；与锻造扣费解耦 |
| 把 Skill 变成可售商品 `Product(kind=file)` | **commerce（消费 SkillPublished）** | delta_v2 §2.2；nailforge 只发 `SkillPublished`，不建商品 |
| 给 **buyer** 发 asset 权益 + buyer 下载授权（202/403） | **entitlement 服务** | api_spec §5.1；owner 取回 ≠ buyer 下载，两路独立 |
| 把已售 asset 权益**撤销** | **不做**（unpublish 不撤销已售权益） | delta_v3 §9；perpetual 权益保留 |
| 意图推荐 / 把 Skill 索引进召回集 | **discovery 服务（后置 P2）** | delta_v2 §2.1；nailforge 只发 SkillPublished/Unpublished 供其消费 |
| **DeepSeek 模型选型 / prompt 工程** 的方法论归属 | 不在本服务领域设计范围（运行期配置 + ACL 适配器实现细节） | design_doc_forge scope.excludes（"LLM 模型选型/prompt 工程不在本家族范围"）|
| 内部 Opus meta-forge（100k–700k tokens，成本好几美元） | **完全隔离**，绝不暴露给 ¥5 客户线 | BUSINESS_LOGIC §4（两条成本结构必须隔离）|

### 0.4 与上下游的关系（construction.product）
```
web ──(经 gateway, jwt)──▶ nailforge.POST /v1/forge {intent_brief, materials_ref?}   # 提交锻造（异步作业 202）
nailforge ──REST sync(本地 tx 外)──▶ account.wallet.reserve/commit/release(ref=forge_id)   # 唯一同步钱包路径
nailforge ──ACL──▶ DeepSeek(parse/generate/validate)            # 流水线 LLM 调用（domain 不 import SDK）
nailforge ──ACL──▶ Object Store(PutObject → artifact_ref / SignGetURL)   # 产物字节 + owner 取回签名 URL
account   ──NATS async──▶ nailforge: CreditsReleased{cause=ttl_sweep}    # TTL sweep 杀锻造死态
nailforge ──ForgeRequested/Completed/Failed · SkillForged/Published/Unpublished──▶ NATS ──▶ commerce / discovery(后置) / 读模型
```
- 上游 **customer_supplier（同步）**：nailforge → account/Wallet（reserve/commit/release）。这是**全站唯一**用户等待时的同步钱包跨 BC 调用（api_spec §0/§1.2）。
- 外部 **anticorruption_layer**：DeepSeek（`LLMForgePort`）+ Object Store（`ArtifactStorePort` / `ObjectStorePort`）全部在 ACL 适配器后，domain 零 SDK import（design_doc §6 hexagonal）。
- 下游 **published_language（异步）**：所有锻造/技能事实经 outbox→NATS 外溢，下游（commerce 建 `Product(kind=file)`、discovery 索引、gateway 读模型）幂等消费。

---

## 1. 领域模型（Kernel · construction.kernel/product/appearance · a1+a2+a3）

> 内容面：**construction × kernel** = 核心对象 + 法则。nailforge 持有 **ForgeJob**（聚合根）+ 其子 **Skill**（v1 design_doc §5 标 Skill 为 ForgeJob 的 child entity；本服务把 Skill 落为**可独立读取/上架**的行，见 §1.2 持久化裁决）+ 步骤日志 `forge_steps`。下游领域对象（Wallet / Product / Entitlement）只**引用 by-id**不复制。

### 1.1 ForgeJob（聚合根） — 锻造作业的生命周期核

来源：design_doc §5（`ForgeJob` Entity root：`id, accountId, spec, status, reservationId, skillId`；行为 `request(), attachReservation(), advance(), complete(), fail()`）+ delta_v3 §8（TTL linkage）。

| 属性 | 类型 | 法则 / 不变量 |
|---|---|---|
| `id` | uuid_v7（app 生成） | 主键 |
| `account_id` | uuid | 发起锻造的用户 = **owner-to-be**（成功后落 `skills.account_id`）|
| `spec` | jsonb（受理快照） | **v0.2 已裁决（FORGE_DOMAIN_RESOLUTION R6①）**：存 `{intent_brief, materials_ref?, brief_hash}` 受理快照（列名不改，注释改）；`forge_spec{organ_nail_id,version,a1_inputs}` 是 wind 运行时内部产物，客户端永不传 |
| `status` | text enum | `pending → queued → forging → done｜failed｜rejected`（§1.3 状态机；`queued` 为 v0.2 新增，FORGE_DOMAIN_RESOLUTION R1）|
| `reservation_id` | uuid（by-id ref → account_db.reservations，**无跨库 FK**） | reserve 成功后 `attachReservation()` 挂上；TTL link 的关联键 |
| `skill_id` | uuid（by-id → 同库 skills.id） | 仅 `done` 时 set |
| `fail_reason` | text | 应用层闭集（R3，DB 不锁 CHECK）：`ttl_release \| pipeline_error \| audit_failed \| token_budget_exceeded \| accept_timeout \| enqueue_lost \| escalate_abort \| artifact_upload_failed` |

**ForgeJob 不变量（承重）**
1. **insufficient 永不进 forging**：`reserve` 不足 → `402 ErrInsufficient`（✅O4 映射表，api_spec §0.1） → job 直接 `rejected`，**绝不**进入 `forging`（db_interaction_forge REJECT R0；backend_eng_spec §4.7）。
2. **token 闸先于一切（两级闸 · v0.2 已裁决，见 FORGE_DOMAIN_RESOLUTION R4）**：**L0 受理粗闸**（控制面，reserve 之前）`est = TOKEN_GATE_BASE_TOKENS + ceil(chars(intent_brief)/2) × TOKEN_GATE_INPUT_FACTOR`，`est > FORGE_TOKEN_BUDGET` → `422 ErrTokenBudgetExceeded`，job `rejected`，连 reserve 都不发、永不进 forging（输入只有 intent_brief，形态级粗闸）；**L1 运行累计硬闸**（worker）每次 LLM 调用后 `token_spent` 累加，`> FORGE_TOKEN_BUDGET` → 路由 fail_release（release 不 commit）；单原子 `ATOM_MAX_TOKENS` 截断（PRICING §3 闸；§6 mermaid）。常量见 §7.1 配置表。
3. **TTL link idempotent**：`CreditsReleased{cause=ttl_sweep, reservationId}` 到达 → 若 job 仍 `forging` 则 `→ failed(ttl_release)`；按 `reservation_id` 幂等（重复投递 no-op）（delta_v3 §8）。
4. **一聚合一事务**：ForgeJob 的本地写在 forge_db 单事务内；跨 BC（Wallet）经 REST 在**本地 tx 外**调（api_spec §0 / backend_eng_spec §4.7 `cross_aggregate`）。

### 1.2 Skill（产物实体 · owner 归属 + 上架核）

来源：design_doc §5（Skill child：`id, manifest, artifactRef`）+ delta_v2 §2.2/§4（Skill 获 `publishState`、`listPrice`、`publish(Money)→SkillPublished`；INV：`publish()` 要求 `artifactRef` 存在=DONE forge；`assetRef == artifactRef` 同 blob）+ delta_v3 §9（unpublish 不撤已售权益）。

| 属性 | 类型 | 法则 / 不变量 |
|---|---|---|
| `id` | uuid_v7 | 主键 |
| `account_id` | uuid | **★ OWNER** —— 驱动 owner 取回授权（§5.1）；owner 路径唯一真相源 |
| `forge_job_id` | uuid（FK → forge_jobs，同库聚合内 FK 允许） | 产自哪个 job；`ON DELETE RESTRICT` |
| `name` / `version` | text | `SkillManifest` 的标识字段 |
| `manifest` | jsonb（`SkillManifest` VO 快照） | 不可变快照；equals-by-value |
| `artifact_ref` | text（对象存储 key） | **== buyer 的 `asset_ref`（共享同一 blob，零额外存储）**；唯一索引 `uq_skills_artifact` |
| `publish_state` | text enum `unpublished｜published` | 默认 `unpublished` |
| `list_price` / `list_currency` | numeric / text∈{CNY,USDT} | published 时必非空（CHECK `ck_published_has_price`）|

**Skill 不变量（承重）**
1. **publish 需 artifact**：`publish()` 仅当 `artifact_ref` 存在（即对应 ForgeJob 为 `done`）才允许，否则 `SkillNotForged`（delta_v2 §2.2 / api_spec §5）。
2. **publish 同 blob**：上架后 buyer 的 `asset_ref == artifact_ref`，不复制字节（delta_v2 §2.2 / migration §6.3）。
3. **unpublish 不撤已售权益**：`unpublish()` → `SkillUnpublished`；commerce 下架 `Product(kind=file)`、discovery 退出召回集，但 **entitlement 已授予的 asset 权益不撤销**（perpetual），**在途订单照常完成**（delta_v3 §9）。撤销逻辑不在 nailforge。
4. **owner 取回独立于 publish/购买**：owner 凭 `skills.account_id` 即可取回自己的 artifact，**无需上架、无需"购买"自己的 skill**（§5.1）。

> **持久化裁决（partial）**：DDD v1 把 Skill 标为 ForgeJob 的 **child entity**；但 delta_v2 + L2 工程（migration §6.3 / api_spec §7.1 `/me/skills`）要求 Skill 能**被独立读取、上架、owner 取回**。本服务按 L2 工程落地为 **独立行 `skills`**（仍由 ForgeJob 的 `complete()` 创建、`forge_job_id` 回指），二者不冲突：聚合一致性边界仍是「一次锻造成功 = 一行 forge_jobs(done) + 一行 skills，同一 tx 写」。

### 1.3 ForgeJob 状态机（construction.appearance — 状态呈现序）

```mermaid
stateDiagram-v2
  [*] --> pending: POST /v1/forge {intent_brief, materials_ref?} (写 forge_jobs + outbox ForgeRequested, tx1)
  pending --> rejected: L0 token 闸超限 (422) OR wallet.reserve 不足 (402, 永不进 forging)
  pending --> rejected: 受理看门狗 ACCEPT_DEADLINE(5m) 超时 → accept_timeout (回查 billing-state, 零计费)
  pending --> queued: reserve 成功 (attachReservation) + enqueue forge.jobs 成功
  queued --> forging: worker 首个 phase 回调 (clarifying/wind)
  queued --> failed: 受理看门狗 QUEUE_DEADLINE(15m) 超时 → release(_free) → enqueue_lost
  forging --> done: earth.audit_verdict.passed → engrave (wallet.commit → 落 skills + SkillForged)
  forging --> failed: 任一节点 error / token 累计超闸 → fail_release (wallet.release, 不扣)
  forging --> failed: CreditsReleased{cause=ttl_sweep} → ttl_release (idempotent by reservation_id)
  done --> [*]
  failed --> [*]
  rejected --> [*]
```

- `done` / `failed` / `rejected` 均为**终态**。
- **`queued` 态（v0.2 新增，FORGE_DOMAIN_RESOLUTION R1/R2）**：受理完成（闸+reserve+enqueue 成功）后、worker 第一个 phase 回调到达前。`pending → queued` 由 reserve 成功 + enqueue 落定触发；`queued → forging` 由首个 phase 回调（clarifying/wind）触发。
- **看门狗两条出边（R3）**：①`pending` 超 `ACCEPT_DEADLINE`(5m)（受理半途崩溃）→ GET billing-state 回查：none→`rejected(accept_timeout)` 零计费、reserved→release→`rejected`；②`queued` 超 `QUEUE_DEADLINE`(15m)（worker 从未拉取/enqueue 丢失）→ release(_free)→`failed(enqueue_lost)`。
- `forging → failed` 有两条因：①节点 error / token 累计超闸（worker 路由 fail_release 节点主动 release）；②worker 崩溃后 account 端 TTL sweep 释放 → Forge 消费 `CreditsReleased{cause=ttl_sweep}` 杀死态（delta_v3 §8）。
- **"成功"判定（`forging → done` 的触发条件）已裁决（v0.2，FORGE_DOMAIN_RESOLUTION R6③）**：`earth.audit_verdict.passed == true` 是唯一门槛；audit 不过且回炼耗尽 → escalate（abort→failed 不扣费）。

> **FM-DD-02 note**：3×3 矩阵第 9 cell（runtime.appearance）在 v0.1 family 缺；本服务用 §7 可观测（forge 状态/步骤指标 + 告警）+ 测试覆盖近似补全，§1.3 状态图 + §6 计费 mermaid 承担 appearance 的呈现序职责。

---

## 2. API 端点（Engineering · engineering.kernel · a4 · API contract）

> 内容面：**engineering × kernel** = API contract。逐字抽自 `api_spec.md §5 + §5.1 + §7.2`（owner 命令经 gateway BFF 代理）。鉴权：`/v1/**` 经 gateway 校验 JWT 注入 `X-Account-Id`；`/internal/**` 服务间（mTLS/网络策略）**不经 gateway**。错误响应统一 `{ "error": { "code": "<ErrCode>", "message": "...", "detail": {...} } }`。**v0.2 端点增量与请求体已裁决（FORGE_DOMAIN_RESOLUTION R7），api_spec §5 同步回写。**

### 2.1 Forge BC 对外/内部端点（nailforge :8085）

| Method | Path | Auth | Idempotency-Key | tx | Error codes | Req → Resp |
|---|---|---|---|---|---|---|
| POST | `/v1/forge` | jwt | `header:Idempotency-Key` → `idempotency_keys`(24h) + `forge_jobs`(by brief hash) | `read_committed / cross_aggregate`（ForgeJob 本地 tx；`Wallet.reserve` 经 REST 在 tx **外**） | 400(`INTENT_REQUIRED`\|`INTENT_TOO_LONG`\|`UPLOAD_NOT_SUPPORTED`)、`ErrTokenBudgetExceeded`(422)、`ErrInsufficient`(402)、`TooManyActiveSessions`(429)、`ForgeQueueSaturated`(503) | `{intent_brief, materials_ref?}` → `202 {forge_id, status:"queued"}`（异步；poll `/v1/forge/:id`；SSE=P1 禁用）|
| GET | `/v1/forge/:id` | jwt+owner | n/a（read） | none | `ErrNotFound` | → `200 {id, status, phase?, progress, steps[], flags, acceptance_state, skill_id?, fail_reason?, estimated_wait?, pending_clarify?, created_at}`；`progress` = `{current_node?, nodes_done:[{node,at}], reforge_round:{round,max}, tokens_spent, updated_at?}`，全部由 forge_steps 派生（细化定义见 api_spec §5）|
| POST | `/v1/forge/:id/abandon` | jwt+owner | 语义幂等（终态重放安全） | `read_committed / cross_aggregate`（release 经 REST 在 tx 外） | `ErrNotFound` | `{}` → `200 {status:"rejected"\|"failed"}` 幂等；pending/queued→rejected（零计费或 release），forging→失败路由 fail_release；终态→200 返现状（**v0.2 新增**，R7）|
| POST | `/v1/forge/:id/clarify` | jwt+owner | — | — | `ForgeSessionClosed`(409)、`ClarifyTurnStale`(409)、`Gone`(410) | **P1 注册，v0.2 禁用**（MVP wind one-shot 无澄清）：`{clarify_turn_id, answer}`（R7）|
| GET | `/v1/forge/:id/stream` | jwt+owner | n/a（read） | none | — | **P1 注册，v0.2 禁用**（轮询替代）：SSE，event∈{clarify,progress,escalation,done,failed}，单调 id + Last-Event-ID 补发（R7）|
| POST | `/v1/skills/:id/publish` | jwt+owner | `header:Idempotency-Key`(24h) | `read_committed / single_aggregate`(Skill) | `SkillNotOwned`、`SkillNotForged`、`ValidationError` | `{list_price, list_currency}` → `200 Skill{id, publish_state:"published", list_price}` + `SkillPublished` |
| POST | `/v1/skills/:id/unpublish` | jwt+owner | `header:Idempotency-Key`(24h) | `read_committed / single_aggregate`(Skill) | `SkillNotOwned` | → `200 Skill{publish_state:"unpublished"}` + `SkillUnpublished`（**不撤已售权益**）|
| GET | `/internal/skills/:id/artifact-url` | **internal（owner-resolved）** | n/a（read；签 URL，re-sign safe） | none | `ErrNotFound` | → `200 {signed_url, expires_at}`（owner 取回，§5.1）|
| GET | `/internal/forge-jobs` | **internal（X-Internal-Token）** | n/a（read） | none | — | `?account_id=&cursor=&limit=` → `200 {items:[{id, status, created_at, skill_id?}], cursor?}`（O3 cursor 分页规约；供 gateway BFF `/me/forge-jobs` 下游读；字段集逐字 = api_spec §5 对应行；★ ✅已裁决 O8/G-01）|
| GET | `/internal/skills` | **internal（X-Internal-Token）** | n/a（read） | none | — | `?account_id=&cursor=&limit=` → `200 {items:[{id, name, version, publish_state, list_price, created_at}], cursor?}`（O3 cursor 分页规约；供 gateway BFF `/me/skills` 下游读；字段集逐字 = api_spec §5 对应行；★ ✅已裁决 O8/G-01）|
| GET | `/internal/skills/:id` | **internal（X-Internal-Token）** | n/a（read） | none | `ErrNotFound` | → `200 Skill{id, account_id, name, version, manifest, artifact_ref?, publish_state, doc_status, bundle_state, forge_job_id, created_at}`（供 gateway BFF `/me/skills/:id` detail 下游读；owner 校验由 gateway 持 `X-Account-Id` 前置比对返回体 `account_id`（=`skills.account_id`）；字段集逐字 = api_spec §5 对应行；★ ✅已裁决 关 G-01 收口）|
| POST | `/internal/forge/:id/phase` | **internal**（worker→控制面） | 幂等键 `(forge_id, node, phase_seq)`；乱序(seq<已收)丢弃 200；terminal 去重 | `read_committed / single_aggregate`(ForgeJob) | — | `{phase: enum6, node: enum9, phase_seq: int, state: "started"\|"ok"\|"error", terminal: bool, forge_state_summary?: object, skill_payload?: {name,version,manifest,artifact_ref,doc_status,bundle_state}, fail_reason?: string, tokens?: {prompt_tokens,completion_tokens,prompt_cache_hit_tokens,prompt_cache_miss_tokens,model,cost_usd,price_card_as_of}}` → `200 {accepted:true}`（R7；tokens 形 ✅payment_integration_spec §3.3）|
| POST | `/internal/forge/:id/billing` | **internal**（worker→控制面） | `idempotency_key: "<forge_id>:<action>:<attempt_group>"` | `cross_aggregate`（执行 R2 engrave/fail_release 控制面链） | 4 类应答处置照土域矩阵（200/`ErrResNotHeld`/`ErrUnknownRes`/超时回查） | `{action: "commit"\|"commit_free"\|"release"\|"release_free", idempotency_key}` → `200 {billing_state}`（R7）|
| GET | `/internal/forge/:id/billing-state` | **internal** | n/a（read） | none | — | → `200 {billing_state: "none"\|"reserved"\|"committed"\|"released", reservation_id?, kind?: "paid"\|"free"}`（REC-3 崩溃回查，以 account 终态为真相重建；R7）|

> v0.2 端点增量裁决（FORGE_DOMAIN_RESOLUTION R7）：`abandon` 入 v0.2；`clarify`/`stream` 注册为 P1、v0.2 禁用；3 个 `/internal/forge/:id/*` 回调（worker↔控制面，不经 gateway）schema 逐字照 R7。新错误码并入闭集（owner=nailforge）：`ForgeSessionClosed(409)`、`ClarifyTurnStale(409)`、`TooManyActiveSessions(429)`、`ForgeQueueSaturated(503)`、`INTENT_TOO_LONG/INTENT_REQUIRED/UPLOAD_NOT_SUPPORTED(400 子码)`。

### 2.2 计费钩子调用的 account/Wallet 端点（nailforge 作为**调用方** · 同步 REST · 本地 tx 外）

> 这些端点**由 account 服务实现**（api_spec §1.2），nailforge 是唯一同步调用方。列此明确计费钩子契约；不在 forge_db。`amount = 500`（标准锻造）或走首免路径（§6）。

| nailforge 时机 | 调 account 端点 | 语义 | 幂等键 / 终态守卫 | 失败处置 |
|---|---|---|---|---|
| `POST /v1/forge` 受理后、进 forging 前 | `POST /v1/wallet/reserve {account_id, amount:500, ref_no:forge_id}` | 预留 500c | `(account_id, ref_no)` → `reservations` UNIQUE（幂等 reserve）| `ErrInsufficient` → job `rejected` + `402` |
| `earth.audit_verdict.passed==true` → engrave 节点经 `POST /internal/forge/:id/billing{commit}` 由控制面执行（✅R2 锚） | `POST /v1/wallet/commit {reservation_id}` | 提交扣 500c | `reservation_id` + **终态守卫**：对 `released` 的 Commit → `ErrResNotHeld`（永不复扣）| `ErrResNotHeld`（迟到 commit，被 TTL release 抢先）→ job 维持 `failed(ttl_release)` |
| pipeline 任一步失败 | `POST /v1/wallet/release {reservation_id}` | 释放预留（不扣）| `reservation_id` + 终态守卫：对 `committed` 的 Release → `ErrResNotHeld` | 幂等 no-op |

> **首免路径**：首锻（`free_forge_quota>0`）走对应的 free 变体（`reserve_free`/`commit_free`/`release_free`，account 侧实现）；语义同上但不动 credits 余额，只动免费额度计数（PRICING §3）。**首免与 reserve/commit/release 的端点形态在 account 侧的精确落法见 account 服务文档；本服务只需"成功才 commit_free、失败 release_free 复原"。**

### 2.3 owner 命令经 gateway BFF 的代理路由（边界说明，api_spec §7.2）

> 这些是 **gateway** 暴露给前端的 `/me/*` 路由，gateway 做 owner 前置校验后**代理**到 §2.1 的 nailforge 端点；列此仅为闭合 owner 取回链路，**不由 nailforge 实现**。

| 前端路由（gateway） | 代理到 nailforge | 授权判定 |
|---|---|---|
| `GET /me/skills/:id/download` | `GET /internal/skills/:id/artifact-url`（owner 前置校验后） | `skills.account_id == self`（**所有权**；不查权益）|
| `POST /me/skills/:id/publish` | `POST /v1/skills/:id/publish` | jwt+owner |
| `POST /me/skills/:id/unpublish` | `POST /v1/skills/:id/unpublish` | jwt+owner |
| `GET /me/skills`、`/me/skills/:id`、`/me/forge-jobs(/:id)` | 列表读走 §2.1 `GET /internal/skills` / `GET /internal/forge-jobs`（O8 分页读端点，`?account_id=self`，O3 cursor）；detail 读走下游既有读 | jwt+owner 隐式（无 path-level account id）|

---

## 3. DB Schema（Engineering · engineering.kernel · a4 · forge_db）

> 内容面：**engineering × kernel** = DB schema。逐字抽自 `migration_plan.md §6`（forge_db 是「技能持久化 + owner 取回 + 工作台读」的 gap 焦点）。migration_tool = **golang-migrate**（每服务独立库，**无跨库 FK/join**）；每 `schema_change` 必带 up+down（PR-BE-SPEC-02，`migrations_with_down_pct=100`）。Money=`numeric(38,8)`；ids=`uuid`(uuid_v7 app 生成)；status=`text` enum via CHECK；`created_at/updated_at = timestamptz default now()`。

### 3.1 forge_jobs（锻造作业 + TTL link 关联键）
```sql
-- up
CREATE TABLE forge_jobs (
  id             uuid PRIMARY KEY,
  account_id     uuid NOT NULL,         -- the forging user (owner-to-be)
  spec           jsonb NOT NULL,        -- 受理快照 {intent_brief, materials_ref?, brief_hash}（列名不改、注释改 · R6①）
  status         text NOT NULL DEFAULT 'pending'
                 CHECK (status IN ('pending','queued','forging','done','failed','rejected')),
  reservation_id uuid,                  -- by-id ref to account_db.reservations (NO cross-db FK)
  skill_id       uuid,                  -- set on done
  fail_reason    text,                  -- 应用层闭集(R3): ttl_release|pipeline_error|audit_failed|token_budget_exceeded|accept_timeout|enqueue_lost|escalate_abort|artifact_upload_failed
  queued_at      timestamptz,           -- 受理完成入队时间（看门狗谓词 · v0.2 R8 expand）
  created_at     timestamptz NOT NULL DEFAULT now(),
  updated_at     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ix_forge_jobs_account ON forge_jobs (account_id, created_at DESC);  -- /me/forge-jobs paging
CREATE INDEX ix_forge_jobs_reservation ON forge_jobs (reservation_id);           -- ★ CreditsReleased(ttl) 关联查
-- down
DROP TABLE forge_jobs;
```
> `ix_forge_jobs_reservation`：TTL link 消费者凭 `CreditsReleased{reservationId}` 反查待杀 job 的索引（不变量 `ttl_link_kills_dead_forging`）。`reservation_id` 是 by-id 引用 account_db，**无跨库 FK**（§3.5）。

### 3.2 forge_steps（流水线步骤追踪 · 9 节点闭集，v0.2 已裁决 R1/R8）
```sql
-- up
CREATE TABLE forge_steps (
  id          uuid PRIMARY KEY,
  job_id      uuid NOT NULL REFERENCES forge_jobs(id) ON DELETE CASCADE,
  step        text NOT NULL
              CHECK (step IN ('wind','reserve','fire','earth','engrave','water','void','escalate','fail_release')),  -- 9 节点闭集（R1/R8）
  state       text NOT NULL CHECK (state IN ('started','ok','error')),
  detail      jsonb,                   -- {phase, phase_seq, tokens:{prompt_tokens,completion_tokens,prompt_cache_hit_tokens,prompt_cache_miss_tokens,model,cost_usd,price_card_as_of}, summary}（毛利核算 §6/§7；✅payment_integration_spec §3.3）
  at          timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ix_forge_steps_job ON forge_steps (job_id, at);
-- down
DROP TABLE forge_steps;
```
> `detail jsonb` 承载 DeepSeek 每步 `{prompt_tokens, completion_tokens, prompt_cache_hit_tokens, prompt_cache_miss_tokens, model, cost_usd, price_card_as_of}`（✅payment_integration_spec §3.3），是 PRICING §8 毛利核算的真实成本记录点。**步集 v0.2 已裁决（FORGE_DOMAIN_RESOLUTION R1）**：`step` 锁 9 节点闭集 CHECK；旧四步 `parse|generate|validate|package` 全面废弃（映射 `parse≈wind`、`generate≈fire`、`validate≈earth`、`package≈water`，语义由五域定义接管）。

### 3.3 ★ skills（id, account_id=owner, forge_job_id, manifest, artifact_ref, doc_status, bundle_state, publish_state, list_price）
```sql
-- up
CREATE TABLE skills (
  id            uuid PRIMARY KEY,
  account_id    uuid NOT NULL,         -- ★ OWNER — 驱动 owner 取回授权（§5.1 唯一真相源）
  forge_job_id  uuid NOT NULL REFERENCES forge_jobs(id) ON DELETE RESTRICT,
  name          text NOT NULL,
  version       text NOT NULL,
  manifest      jsonb NOT NULL,        -- SkillManifest snapshot
  artifact_ref  text NOT NULL,         -- object-store key; == buyer asset_ref (shared blob, 零额外存储)
  doc_status    text NOT NULL DEFAULT 'pending'
                CHECK (doc_status IN ('complete','pending')),            -- water 域（v0.2 R8）
  bundle_state  text NOT NULL DEFAULT 'nail_only'
                CHECK (bundle_state IN ('nail_only','full','degraded')), -- water 域（v0.2 R8）
  publish_state text NOT NULL DEFAULT 'unpublished'
                CHECK (publish_state IN ('unpublished','published')),
  list_price    numeric(38,8),         -- 上架时非空；否则 NULL
  list_currency text CHECK (list_currency IN ('CNY','USDT')),
  created_at    timestamptz NOT NULL DEFAULT now(),
  updated_at    timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT ck_published_has_price CHECK (publish_state <> 'published' OR list_price IS NOT NULL)
);
CREATE INDEX ix_skills_owner ON skills (account_id, created_at DESC);            -- ★ /me/skills owner list + owner 取回
CREATE INDEX ix_skills_published ON skills (publish_state) WHERE publish_state = 'published';
CREATE UNIQUE INDEX uq_skills_artifact ON skills (artifact_ref);                  -- 一 skill 行一 blob（同 blob 即 buyer asset_ref）
-- down
DROP TABLE skills;
```
> `skills.account_id` 是 **owner 取回授权路径的唯一真相源**（§5.1 / api_spec §5.1）；buyer 下载路径**绝不读此表**——它读 `entitlement_db.entitlements`。`uq_skills_artifact` 保证 artifact_ref 与 buyer 的 asset_ref 一一对应（零额外存储不变量）。

### 3.4 outbox（forge_db） + idempotency_keys（forge_db）
```sql
-- up
CREATE TABLE outbox (
  id            uuid PRIMARY KEY,
  aggregate_id  uuid NOT NULL,
  event_type    text NOT NULL,         -- ForgeRequested|ForgeCompleted|ForgeFailed|SkillForged|SkillPublished|SkillUnpublished
  payload       jsonb NOT NULL,
  occurred_at   timestamptz NOT NULL DEFAULT now(),
  sent_at       timestamptz
);
CREATE INDEX ix_outbox_unsent ON outbox (occurred_at) WHERE sent_at IS NULL;     -- relay scan
CREATE TABLE idempotency_keys (
  key          text PRIMARY KEY,       -- client Idempotency-Key header
  endpoint     text NOT NULL,
  account_id   uuid NOT NULL,
  request_hash text NOT NULL,          -- /v1/forge 的 spec hash dedup
  response     jsonb,                  -- 缓存上次响应供 replay
  created_at   timestamptz NOT NULL DEFAULT now(),
  expires_at   timestamptz NOT NULL    -- dedup_window 默认 24h
);
CREATE INDEX ix_idem_keys_expiry ON idempotency_keys (expires_at);
-- down
DROP TABLE idempotency_keys;
DROP TABLE outbox;
```
> outbox 形态与全站一致（migration §1.8）。`idempotency_keys` 让 `POST /v1/forge` 客户端重试去重（同 spec hash → 返回上次 `ForgeJob`，不重复 reserve）。

### 3.5 约束 / 索引 / 跨库规则小结
| 约束 / 索引 | 表 | 保证 |
|---|---|---|
| `forge_jobs.status CHECK` | forge_jobs | 状态机合法值 `pending/queued/forging/done/failed/rejected`（v0.2 加 `queued`，R8）|
| `ix_forge_jobs_reservation` | forge_jobs | TTL link 凭 reservation_id 反查死态 job |
| `forge_steps.job_id FK ON DELETE CASCADE` | forge_steps | 聚合内 FK（步骤随 job 删）|
| `ck_published_has_price` | skills | published 必有 list_price |
| `uq_skills_artifact UNIQUE(artifact_ref)` | skills | 一 blob 一 skill 行；artifact_ref==asset_ref |
| `skills.forge_job_id FK ON DELETE RESTRICT` | skills | 聚合内 FK；产物不可孤儿删 job |
| `idempotency_keys.key PK` | idempotency_keys | `/v1/forge` 客户端重试去重，24h |
| `forge_steps.step CHECK`（9 节点闭集） | forge_steps | 执行面节点合法值 `wind/reserve/fire/earth/engrave/water/void/escalate/fail_release`（R1/R8）|
| `forge_commit_intents PK(forge_id)` + `ix_commit_intents_unlanded` 部分索引 | forge_commit_intents | 一锻一意图行；reconcile-sweeper 扫描谓词 `skills_landed=false`（R8，§3.6）|

> **跨库 FK 规则**：`account_id / reservation_id / skill_id`（被外部引用时）是**纯 id 列**，跨 BC 经 NATS 事件协调，**无跨库 FK/join**（database-per-service，migration §7.2）。FK 仅用于 forge_db **聚合内**（`forge_steps→forge_jobs`、`skills→forge_jobs`）。
> **MEMORY 冷备份规则**：forge_db 本身不存 credits 账（那在 account_db）；但任何触及 credits 记账或记忆/世界模型耦合数据的破坏性 contract 步骤，须先冷 `pg_dump` 再迁移（migration §8）。本服务 schema 全为可逆 expand，无此类步骤。

### 3.6 ★ forge_commit_intents（土域先行意图日志 · 危险窗口补偿的真相载体 · v0.2 新增，FORGE_DOMAIN_RESOLUTION R8）
```sql
-- up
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
> engrave 控制面链（§6 / R2）在 ①account.commit 之后、③tx-main 落 skills 之前，先以 ②单独事务写本表（`skills_landed=false`）；崩溃落在危险窗口由 reconcile-sweeper（§7.1 daemon · R3）从 `skill_payload` 幂等补落 skills（`uq_skills_artifact` 兜底）+ 补 outbox。保留策略：已收敛行保留 30d（对齐冷备期，SYSTEM_DESIGN ④C.21）。

---

## 4. 事件 in / out（Engineering · engineering.product · a5 · 事件 saga）

> 内容面：**engineering × product** = API call chain / saga。事件均为**过去时不可变事实**，带 EventMetadata（`event_id / occurred_at / version / causation_id / correlation_id`），经 **outbox→NATS JetStream** 发布，幂等消费（design_doc §6 / delta_v3 §10 ordering）。`causation_id = 源事件 event_id`；`correlation_id` 串 saga（这里用 `forge_id`）。

### 4.1 nailforge 发布（OUT · 写 forge_db.outbox 同一 tx）

| 事件 | 触发 | 载荷关键字段 | 下游消费方 | 备注 |
|---|---|---|---|---|
| `ForgeRequested` | `POST /v1/forge` 受理完成（闸+reserve 成功），tx1 写 `forge_jobs(queued)` 同一 tx（R2） | `{forge_id, account_id, brief_hash}` | （读模型 / 审计） | 受理事实；`spec_hash → brief_hash` v0.2 已裁决（R6）|
| `ForgeCompleted` | `earth.audit_verdict.passed`（R6③）+ engrave 链 commit 后，tx-main 写 `forge_jobs(done)` 同一 tx | `{forge_id, account_id, skill_id}` | gateway 读模型、（毛利核算）| 与 `SkillForged` 同 tx 发 |
| `SkillForged` | 同上（`done` 时落 `skills` 行）同一 tx | `{skill_id, account_id, forge_job_id, manifest, artifact_ref}` | gateway 读模型 | 产物已持久化 + owner 已定 |
| `ForgeFailed` | `forging→failed`（pipeline error 或 ttl_release）后，写 `forge_jobs(failed)` 同一 tx | `{forge_id, account_id, fail_reason, failed_step?}` | 读模型 / 告警 | **不计费**（已 release，§6）|
| `SkillPublished` | `POST /v1/skills/:id/publish` 同一 tx | `{skill_id, account_id, list_price, list_currency, artifact_ref(=asset_ref)}` | **commerce**（建 `Product(kind=file)`）、**discovery**（`SkillIndex.index()`，后置 P2）| 独立 fan-out（消费方互不假设对方已处理，delta_v3 §10）|
| `SkillUnpublished` | `POST /v1/skills/:id/unpublish` 同一 tx | `{skill_id, account_id}` | **commerce**（下架商品·在途订单照常）、**discovery**（`SkillIndex.retire()`）| **不触发**已售权益撤销（entitlement 不消费此事件做撤销）|

### 4.2 nailforge 消费（IN · 幂等）

| 事件 | 来源 | nailforge 动作 | 幂等键 | 不变量 |
|---|---|---|---|---|
| `CreditsReleased{cause=ttl_sweep, reservationId}` | **account/Wallet**（TTL sweeper 发） | 凭 `ix_forge_jobs_reservation` 反查 → 若 job 仍 `forging` 则 `→ failed(fail_reason=ttl_release)` + 发 `ForgeFailed` | `reservation_id`（重复投递 no-op）| `ttl_link_kills_dead_forging`：杀死 worker 崩溃后卡 `forging` 的死态（delta_v3 §8 GAP-T）|

> **不消费**：`CreditsReserved/CreditsCommitted/CreditsReleased{cause≠ttl_sweep}` 是 nailforge **同步 REST 调用的应答**（reserve/commit/release 的返回值），不走事件消费路径；只有 `cause=ttl_sweep` 这一条是 nailforge 必须异步消费的（因为它由 account 端定时扫描触发，nailforge 不在调用栈上）。这是 reserve/commit/release（同步）与 TTL link（异步事件）的关键分野。

### 4.3 事件流（forge saga 全景）
```
[L0 闸 + reserve 同步] ──▶ ForgeRequested(queued) ──▶ worker 首个 phase 回调 ──▶ forging
                                       │
            ┌──────────────────────────┼──────────────────────────┐
      audit passed                  任一步 error              worker 崩溃/超时
            │                          │                          │
 [engrave billing 回调→控制面       [release 同步]          account TTL sweep
  commit→intent→skills ✅R2]
            │                          │                          │
  ForgeCompleted+SkillForged      ForgeFailed          CreditsReleased{ttl_sweep}
            │                                                      │
   （commerce/discovery 见 SkillPublished 才动）            nailforge 消费 → ForgeFailed(ttl_release)
```

---

## 5. 与 Wallet / 对象存储 / DeepSeek 交互（Engineering · engineering.product/appearance · a5+a6）

> 内容面：**engineering × product**（调用链/ACL）+ **engineering × appearance**（error codes）。三个外部交互：①account/Wallet（同步 REST 计费钩子）②对象存储（ArtifactStorePort）③DeepSeek（LLMForgePort）。后两者经 ACL 端口，domain 零 SDK import。

### 5.1 ★ owner 取回 vs buyer 下载 —— 两条独立授权路径到同一 blob（承重设计）

来源：api_spec §5.1 + backend_eng_spec §3.1（`forge_skill_owner_download` vs `entitlement_buyer_download`）。

| 路径 | 端点 | 授权判定 | 读哪张表 | 签 URL 时机 | 错误 |
|---|---|---|---|---|---|
| **owner 取回**（nailforge 实现）| `GET /me/skills/:id/download`(gateway) → `GET /internal/skills/:id/artifact-url` | `skills.account_id == X-Account-Id`（**所有权**）| `forge_db.skills` | 调用方拥有该 skill 行，**无论是否购买/有无权益** | `SkillNotOwned`(403)、`ErrNotFound` |
| **buyer 下载**（entitlement 实现，**非本服务**）| `GET /v1/assets/:asset_ref/download` | active `kind=asset` 权益 for `(account_id, asset_ref)`（**资产权**）| `entitlement_db.entitlements` | 调用方买了文件（权益已授予），**即使不拥有该 skill** | `AssetNotEntitled`(403)、`DownloadPending`(202) |

- 两路**最终都调** `ObjectStorePort.SignGetURL(ref, ttl=10m)` 签同一 blob，但**授权决策完全不同**：owner 路径查 `skills` 的 owner 列，buyer 路径查 `entitlements` 的资产权 + 做 202-vs-403 消歧。
- **owner 路径绝不查 entitlements；buyer 路径绝不查 skill 所有权。** 自己没"买"过自己的 skill 也能 owner 取回；买家从没锻造过也能 buyer 下载。两路都**不因 unpublish 而撤销**（不变量 `owner_retrieve_vs_buyer_download_independent`）。
- nailforge 只实现 owner 路径（§2.1 `/internal/skills/:id/artifact-url`）；buyer 路径完全在 entitlement 服务（§0.3 OUT）。

### 5.2 account/Wallet 同步交互（计费钩子 · 本地 tx 外 · 唯一同步钱包路径）

来源：design_doc §7（`Reserve/Commit/Release` Go 参考）+ db_interaction_forge.mmd + backend_eng_spec §4.7。

- **reserve**：`POST /v1/wallet/reserve {account_id, amount:500, ref_no:forge_id}`。account 侧：`available = balance - reserved`；`available < 500` → `ErrInsufficient`（INV 不可超额预留）；否则写 `reservations(state=held, expires_at=now+10m)` + UNIQUE`(account_id,ref_no)` 幂等 + 发 `CreditsReserved`。返回 `reservation_id`。
- **commit**（成功）：`POST /v1/wallet/commit {reservation_id}`。account 侧：**终态守卫** —— `if state != held → ErrResNotHeld`（对 `released` 的迟到 commit 拒绝，**永不复扣**）；否则 `balance -= 500, reserved -= 500, state=committed(终态)` + 写 `credit_ledger(delta=-500, reason=forge, ref_no=forge_id)` + 发 `CreditsCommitted`。
- **release**（失败/TTL）：`POST /v1/wallet/release {reservation_id}`。account 侧：终态守卫 `if state != held → ErrResNotHeld`；否则 `reserved -= 500（balance 不变）, state=released(终态)` + 发 `CreditsReleased`。
- **为什么在本地 tx 外**：跨 BC 同步 IO 不能进 forge_db 的事务（一聚合一事务 + 禁 tx 内外部 IO）；建模为 `cross_aggregate / per_external_call`，REST 调用在 forge 本地事务之外（backend_eng_spec §4.7 / api_spec §0）。
- **错误码（forge 侧暴露）**：`reserve` 不足 → `402 ErrInsufficient`（job `rejected`）；`commit` 迟到 → `ErrResNotHeld`（job 维持 `failed(ttl_release)`，late_commit_rejected 计数 §7）。

### 5.3 DeepSeek 交互（LLMForgePort · ACL · runtime.kernel 预告）

- **端口**：`LLMForgePort.{ParseIntent, GenerateArtifact, Validate}`（v0.1 草案方法名；步集 v0.2 已裁决 9 节点五域，见 FORGE_DOMAIN_RESOLUTION R1，端口方法随 codegen 对齐）；domain 不 import DeepSeek SDK，适配器在 `nailforge/infra`。
- **token 成本闸（不变量 `token_cost_gate` · 两级，v0.2 已裁决 FORGE_DOMAIN_RESOLUTION R4）**：**L0 受理粗闸**（reserve 之前，输入只有 `intent_brief`，超闸 → `rejected`/422，连 reserve 都不发）+ **L1 运行累计硬闸**（worker `token_spent` 累加超 `FORGE_TOKEN_BUDGET` → fail_release；单原子 `ATOM_MAX_TOKENS` 截断）。**算法见 §1.1 inv2，常量见 §7.1 配置表**。R1-reasoner 重锻造是主要风险（BUSINESS_LOGIC §4）。
- **真实成本记录**：每步把 DeepSeek 实际 `{prompt_tokens, completion_tokens, prompt_cache_hit_tokens, prompt_cache_miss_tokens, model, cost_usd, price_card_as_of}` 写 `forge_steps.detail`（✅payment_integration_spec §3.3），供毛利核算（PRICING §8：¥5 收入 vs 真实 DeepSeek 成本）。
- **成本结构隔离**：客户 ¥5 线只走 DeepSeek 轻量流水线；内部 Opus meta-forge（100k–700k tokens）**绝不**经此端口暴露给 ¥5 客户（BUSINESS_LOGIC §4 硬隔离）。

### 5.4 对象存储交互（ArtifactStorePort / ObjectStorePort · ACL）

- **写产物**：`package` 步 `ArtifactStorePort.PutObject(bytes) → artifact_ref`（db_interaction_forge：OBJ 返回 artifact_ref）。字节落对象存储，forge_db 只存 handle。
- **签 URL（owner 取回）**：`ObjectStorePort.SignGetURL(artifact_ref, ttl=10m)`（§5.1）。
- **零额外存储**：`artifact_ref == buyer 的 asset_ref`，同一 blob 双路交付（owner 取回 / buyer 下载），不开第二个 bucket（delta_v2 §2.2）。

### 5.5 ACL 端口清单（hexagonal · domain 零 SDK）
| 端口 | 实现位置 | 外部系统 | 方法（草案，TBD 收窄） |
|---|---|---|---|
| `WalletPort`（同步 REST 客户端） | `nailforge/infra` | account 服务 | `Reserve / Commit / Release`（+首免变体）|
| `LLMForgePort` | `nailforge/infra` | DeepSeek | `ParseIntent / GenerateArtifact / Validate` + token 预估 |
| `ArtifactStorePort` / `ObjectStorePort` | `nailforge/infra` | 对象存储 | `PutObject → ref` / `SignGetURL(ref, ttl)` |

---

## 6. 业务计算：锻造扣费原子流程（Engineering · engineering.product · a5 · ★ 内联 mermaid）

> 这是本服务的承重业务计算：**L0 token 闸 → 首免/reserve → 入队(queued) → worker 五域流水线（L1 累计闸）→ engrave commit / fail_release**，全程记录真实 DeepSeek 成本供毛利核算。对齐 `PRICING_AND_BILLING.md §3`（锻造扣费原子流程）+ `db_interaction_forge.mmd`（reserve/commit/release + 终态守卫 + TTL sweep）+ **FORGE_DOMAIN_RESOLUTION R2（v0.2 统一时序）**。
> **标准锻造 = 500 fen-credit = ¥5**；**首锻免费**（成功才消耗额度，失败复原）；**两级 token 成本闸（R4）**控 R1 失控成本。逻辑图后续由 technical_diagram_forge 出；此处内联 mermaid 是业务计算的权威表达。

```mermaid
flowchart TD
  A["POST /v1/forge {intent_brief, materials_ref?} · D2 形态校验 (INTENT_MAX_CHARS=4000, 超→400 INTENT_TOO_LONG)"] --> T{"L0 受理粗闸 (R4): est = TOKEN_GATE_BASE_TOKENS + ceil(chars(intent_brief)/2) × TOKEN_GATE_INPUT_FACTOR > FORGE_TOKEN_BUDGET ?"}
  T -->|"est 超闸"| REJ["422 ErrTokenBudgetExceeded · job=rejected (零计费 · 防 R1 失控 · 永不进 forging)"]
  T -->|"OK"| Q{"free_forge_quota > 0 ? (首锻免费)"}
  Q -->|"是 (首免路径)"| FR["wallet.reserve_free(ref_no=forge_id) 预留免费额度 (ErrNoFreeQuota → 自动降级付费 reserve)"]
  Q -->|"否 (付费路径)"| RS["wallet.reserve(500, ref_no=forge_id) · REST 同步 · 本地 tx 外"]
  RS --> RB{"available = balance - reserved >= 500 ?"}
  RB -->|"否"| INS["ErrInsufficient → job=rejected → 402 提示充值 (永不进 forging)"]
  RB -->|"是 (held · attachReservation)"| FG["tx1: forge_jobs(status=queued, queued_at=now) + outbox ForgeRequested{forge_id, account_id, brief_hash} → enqueue forge.jobs → 202 {forge_id, status:queued}"]
  FR --> FG
  FG --> RUN["worker 拉取 → 首个 phase 回调(clarifying/wind) → status=forging · 五域: wind(one-shot 产 forge_spec) → reserve(GET billing-state 校验==reserved 守卫) → fire → earth"]
  RUN --> COST["每节点 phase 回调写 forge_steps.detail {phase, phase_seq, tokens:{prompt,completion,model,cost_usd}} · token_spent 累加 (供毛利核算 PRICING #8)"]
  RUN -->|"任一节点 error"| RL["fail_release: POST /internal/forge/:id/billing {action: release|release_free} → account.release → forge_jobs(failed, fail_reason) + outbox ForgeFailed (不扣 · 免费额度/credits 复原)"]
  RUN -->|"worker 崩溃 / 超时"| TTL["account TTL sweep: held 超时 → release → CreditsReleased{cause=ttl_sweep}"]
  COST --> L1{"L1 运行累计硬闸 (R4): token_spent > FORGE_TOKEN_BUDGET ?"}
  L1 -->|"超闸"| RL
  L1 -->|"OK"| S{"earth.audit_verdict.passed == true ? (成功判定 · 已裁决 R6③)"}
  S -->|"否 · 回炼 < MAX_REFORGE(3)"| RF["fire ⇄ earth 质量回炼 (带 critique · 同 forge_id 不另计费 · R5)"]
  RF --> COST
  S -->|"否 · 回炼 == MAX_REFORGE"| ESC["escalate: 用户选 abort / accept_best_effort"]
  ESC -->|"abort"| RL
  ESC -->|"accept_best_effort"| ENG
  S -->|"是"| ENG["engrave 控制面链 (R2): POST /internal/forge/:id/billing {action: commit|commit_free} → ①account.commit(/commit-free) 终态守卫 ErrResNotHeld ②tx-intent: forge_commit_intents(skill_payload, skills_landed=false) ③tx-main: skills 行 + forge_jobs(done, skill_id) + outbox(ForgeCompleted, SkillForged) ④skills_landed=true"]
  ENG --> WTR["water: bundle 覆写 full/degraded → phase 回调更新 skills.doc_status/bundle_state + outbox DeliverableUpgraded"]
  WTR --> VD["void (fail-open 旁路)"]
  VD --> ENDS["交付 (owner 可经 /me/skills/:id/download 取回) · 完成"]
  RL --> ENDF["失败 · 不计费"]
  TTL --> KILL["nailforge 消费 CreditsReleased{ttl_sweep} → forge_jobs forging→failed(ttl_release) · idempotent by reservation_id"]
  KILL --> LATE{"慢锻造在 sweep 后才完成?"}
  LATE -->|"是 · 迟到 commit"| GUARD["billing commit → ErrResNotHeld (reservation 已 released · 终态守卫 · 永不复扣)"]
  GUARD --> ENDF
  REJ --> ENDR["拒绝 · 不计费 · 不进 forging"]
  INS --> ENDR
```

**计算要点（逐条对齐 PRICING §3 / §7）**
1. **token 闸两级（v0.2 已裁决，FORGE_DOMAIN_RESOLUTION R4）**：**L0 受理粗闸**在 reserve 之前（`est = TOKEN_GATE_BASE_TOKENS + ceil(chars(intent_brief)/2) × TOKEN_GATE_INPUT_FACTOR`，超 `FORGE_TOKEN_BUDGET` → 422，连预留都不发，job 直接 `rejected`；含首免也受闸约束，PRICING §7「首锻 token 超闸仍受单次上限约束」防免费滥用）；**L1 运行累计硬闸**在 worker（每次 LLM 调用后 `token_spent` 累加，超 `FORGE_TOKEN_BUDGET` → 路由 fail_release，成本已花部分记录供毛利分析；单原子 `ATOM_MAX_TOKENS` 截断）。指标 `forge_token_gate_rejected_total{gate=l0|l1}` 区分两级命中。
2. **首免 vs 付费分叉**：`free_forge_quota>0` 走 `reserve_free/commit_free/release_free`，不动 credits 余额、只动免费计数；否则走标准 `reserve(500)/commit/release`。
3. **成功才扣**：付费 `commit` 才真正 `balance -= 500` 并写 ledger；首免 `commit_free` 才 `quota -= 1`。**失败一律 release，本就不扣**（PRICING §6：「锻造失败不扣是 release 预留未提交，不是退款」）。
4. **首免失败复原**：首锻失败 → `release_free` → 免费额度**不消耗**（下次仍免费，PRICING §7）。
5. **终态守卫防复扣**：TTL release 后慢锻造迟到 `commit` → `ErrResNotHeld`，永不复扣（delta_v3 §1 ADR-008）。
6. **毛利核算**：`forge_steps.detail` 累加得本次真实 DeepSeek 成本 vs ¥5 收入（PRICING §8）。
7. **质量回炼有界（R5）**：fire⇄earth 回炼 ≤ `MAX_REFORGE`(3)，同 forge_id 内部回炼不另计费；`==MAX_REFORGE` → escalate（用户选 abort→release / accept_best_effort→engrave）；「再炼一次」=新 forge_id=新计费（不引入 parent_job_id）。
8. **engrave 先行意图日志（R2/R8）**：commit 链固定同序 ①account.commit(/commit-free) ②tx-intent 写 `forge_commit_intents` ③tx-main 落 skills + forge_jobs(done) + outbox ④`skills_landed=true`；崩溃落在危险窗口由 reconcile-sweeper（§7.1 daemon）从 `skill_payload` 幂等补落；4 类应答处置矩阵照 SYSTEM_DESIGN 土域 §4。
9. ✅ **原 4 处 TBD 已裁决（v0.2，FORGE_DOMAIN_RESOLUTION R4/R6）**：`T`/`L1`（两级 token 闸算法+常量 = §1.1 inv2 / §7.1 配置表）、`RUN`（9 节点五域 = R1/R6②）、`S`（成功判定 = `earth.audit_verdict.passed`，R6③）、入参（`{intent_brief, materials_ref?}` = R6①）。

---

## 7. 部署 / 可观测 / 测试（Runtime · runtime.kernel/product · a7+a8）

> 内容面：**runtime × kernel/product** = implementation path + deployment/rollback + observability。FM-DD-02（runtime.appearance gap）由本节可观测 + 测试覆盖近似补全。

### 7.1 部署 / 实现路径（runtime.kernel/product）
- **二进制**：`cmd/nailforge/main.go`，无状态 12-factor，独立镜像（`ARG SERVICE=nailforge`），独立库 `forge_db`，:8085（ARCHITECTURE §4）。compose 起步、k8s-ready。
- **异步 worker**：`POST /v1/forge` 受理即 202（status=queued），pipeline 由 worker 经 NATS work-queue 异步跑（db_interaction_forge：WK lifeline）；前端 poll `/v1/forge/:id`（SSE `/v1/forge/:id/stream` = P1 注册、v0.2 禁用，R7）。
- **outbox relay**：单独 relay 进程 poll `outbox WHERE sent_at IS NULL` → publish NATS → 标 `sent_at`。
- **TTL link 消费者**：常驻订阅 `CreditsReleased{cause=ttl_sweep}`，幂等杀死态 job（§4.2）。
- **engrave reconcile-sweeper（daemon · v0.2 新增，FORGE_DOMAIN_RESOLUTION R3）**：周期 30s，谓词 `forge_commit_intents WHERE skills_landed=false AND committed_at < now()-ENGRAVE_GRACE(60s)` FOR UPDATE SKIP LOCKED → 从 `skill_payload` 幂等补落 skills（`uq_skills_artifact` 兜底）+ 补 outbox；告警 `orphan_commit_intent`。
- **受理看门狗（daemon · v0.2 新增，R3）**：周期 60s：① `status=pending AND age > ACCEPT_DEADLINE(5m)`（受理半途崩溃）→ GET billing-state：none→`rejected(accept_timeout)` 零计费；reserved→release→`rejected`；② `status=queued AND age > QUEUE_DEADLINE(15m)`（worker 从未拉取/enqueue 丢失）→ release(_free)→`failed(enqueue_lost)`。
- **回滚**：`migrate -path migrations/nailforge -database $DSN down 1`；rollback 窗口 15 min；forge_db 全为可逆 expand（无破坏性步骤）。
- **运行期配置（.env 键名 = 左列，站主可调；v0.2 已裁决，FORGE_DOMAIN_RESOLUTION R3/R4）**：

| 键 | 默认 | 说明 |
|---|---|---|
| `FORGE_TOKEN_BUDGET` | 400000 | 单锻全程累计上限（SYSTEM_DESIGN #17 现值） |
| `ATOM_MAX_TOKENS` | 32000 | 单原子 max_tokens |
| `TOKEN_GATE_BASE_TOKENS` | 150000 | L0 粗闸：五域流水线固定开销估值（实测后校准） |
| `TOKEN_GATE_INPUT_FACTOR` | 50 | L0 粗闸：输入 token 放大系数 |
| `INTENT_MAX_CHARS` | 4000 | D2 形态闸 |
| `FREE_FORGE_TOKEN_BUDGET` | 400000 | 首免线累计上限（SCOPE §8 要求 ≤ 付费线；v0.2 取同值） |
| `MAX_REFORGE` | 3 | fire⇄earth 质量回炼上限（R5） |
| `ENGRAVE_GRACE` | 60s | reconcile-sweeper 补偿宽限（R3） |
| `ACCEPT_DEADLINE` | 5m | 受理看门狗：pending 超时（R3） |
| `QUEUE_DEADLINE` | 15m | 受理看门狗：queued 超时（R3） |

  其余 policy：reservation TTL（默认 10m，与 account 侧一致）、首免额度（默认每账号 1）、签名 URL TTL（10m）。

### 7.2 可观测（runtime.product · slog + OpenTelemetry · backend_eng_spec §5）

> ✅observability_spec：指标/日志/告警唯一权威 = `eng_spec/observability_spec.md` §1.6（nailforge-control 表）/§1.7（worker 表）/§4（A25-A29）；旧名已按彼文 §1.8 修正。

- **日志**：`json_structured`（slog），必含 `timestamp, level, trace_id, span_id, service, endpoint, account_id_hash(脱敏), latency_ms, status_code`（9 字段基线=observability_spec §2.1）；脱敏 `jwt/idempotency_key`，**spec/intent_brief 全文不落日志只落 brief_hash**（observability_spec §2.3 #9）。
- **业务指标**：
  - `forge_jobs_total{result=done|failed|rejected}` —— 锻造结果分布；受理拒绝细分 ★`forge_jobs_rejected_total{reason}`（observability_spec §1.6 新增）。
  - `wallet_reservations_total{kind,result}`（✅旧 `wallet_reserve_total` 作废）——计费钩子（发射点在 account，本服务经 REST 触发）；`late_commit_rejected_total` **唯一发射点=account**（observability_spec §1.9 #1，本服务不重复计）。
  - `skills_published_total` / `skills_forged_total`；★`forge_orphan_commit_intents`（gauge，reconcile-sweeper 数据面，A27）。
  - `asset_downloads_total{path=owner, result=signed|denied_403}`（✅label 补 result）—— owner 取回签名次数（buyer 在 entitlement 侧计 `path=buyer`）。
  - `forge_deepseek_cost_usd_total{phase}`（counter，✅旧 histogram 名 `forge_deepseek_cost_usd` 作废）+ 单锻分布 ★`forge_cost_per_forge_usd`（histogram，worker 侧）+ `forge_token_gate_rejected_total{gate=l0|l1}`（l0=本服务受理、l1=worker，observability_spec §1.9 #3）—— ★ 毛利核算 + 两级成本闸命中（R4；护毛利核心指标）。
  - `idempotent_replay_total{endpoint}`。
- **trace**：root server span + 子 span：`db_call`、`external_api`(DeepSeek / object-store / Wallet REST)、`nats_publish`、`nats_consume`。
- **告警**：`forge_failed_rate`(ticket)、`late_commit_rejected`(ticket, 0m)、`forge_token_gate_reject_spike`(ticket — 闸过紧/客户滥用信号)、`forge_deepseek_cost_p99_high`(page — 毛利侵蚀)、`outbox_lag`(ticket)。

### 7.3 测试（runtime.product · 契约 + 集成 · backend_eng_spec §6）
> 每端点 ≥1 契约测试（`fail_on_drift=true` vs DDD DTO/event 名）。承重集成场景（直接覆盖任务点名的 4 项）：

1. **★ TTL link 杀死态**（不变量 `ttl_link_kills_dead_forging`）：reserve → worker 假死 → account TTL sweep 发 `CreditsReleased{cause=ttl_sweep}` → 断言 `forge_jobs forging→failed(ttl_release)`；重复投递同 `reservation_id` → no-op（幂等）。
2. **★ 终态守卫 / 迟到 commit**（`ErrResNotHeld`）：reserve → TTL release → 慢锻造迟到 commit → `ErrResNotHeld`，钱包**未扣**，`late_commit_rejected_total` 自增，job 维持 `failed`。
3. **★ 首免失败复原**（`first_forge_free`）：首免 reserve_free → pipeline 失败 → release_free → 断言 `free_forge_quota` **未消耗**（下次仍首免）；首免成功 → commit_free → quota -= 1。
4. **★ token 闸（两级，R4）**：(a) L0 受理粗闸：`intent_brief` est 超闸 → 422、job `rejected`，**连 reserve 都未发**（断言无 `wallet_reservations_total` 增量，✅observability_spec §1.8 #2），`forge_token_gate_rejected_total{gate=l0}` 自增；含首免也受闸（首免超闸亦 reject）；(b) L1 累计硬闸：worker `token_spent` 超 `FORGE_TOKEN_BUDGET` → 路由 fail_release（release 不 commit），`forge_token_gate_rejected_total{gate=l1}` 自增。
5. **★ owner 取回 vs buyer 下载独立**（`owner_retrieve_vs_buyer_download_independent`）：(a) owner 未购买 → `/internal/skills/:id/artifact-url` 签 URL（凭所有权）；(b) 陌生人（非 owner、无权益）→ 403；(c) owner 路径**不查 entitlements**（断言无对 entitlement 的调用）。buyer 路径在 entitlement 服务侧测。
6. **publish 需 artifact**：对未 `done` 的 skill publish → `SkillNotForged`；非 owner publish → `SkillNotOwned`。
7. **unpublish 不撤已售权益**：publish → 售出（entitlement 授权）→ unpublish → 断言 `SkillUnpublished` 发出，但 entitlement 侧权益仍 active、在途订单照常（跨服务集成）。
8. **insufficient 永不进 forging**：余额不足 → reserve `ErrInsufficient` → job `rejected`（断言从未 `forging`）→ 402。
9. **migration down 可逆**：CI 对 forge_db 每张表 up→down，断言 schema 回退。

---

## 8. L1 / v0.2 / pricing 对齐（Runtime · 一致性自审 · a7 cross-layer）

| 约束源 | 要求 | 本文落点 | 状态 |
|---|---|---|---|
| ARCHITECTURE §0 v0.2(6) | 锻造 = DeepSeek 驱动 + 首锻免费 + 单次 token 上限（成本闸）| §0.2 / §5.3 / §6 | ✅ 写实 |
| ARCHITECTURE §0 IN | nailforge 厚壳，自带 parse→generate→validate→package | §0.1 / §1.3 / §5.3 / §6 | ✅ 写实（步集 v0.2 已裁决 9 节点，FORGE_DOMAIN_RESOLUTION R1）|
| ARCHITECTURE §2 | nailforge = 第一个权益消费方，reserve→commit→release 避免失败白扣 | §2.2 / §5.2 / §6 | ✅ 写实 |
| PRICING §0/§1 | 500 fen-credit = ¥5；1c=¥0.01 | §2.2 / §6 | ✅ 写实 |
| PRICING §3 | 锻造扣费原子流程（token 闸 → 首免/reserve → pipeline → commit/release）| §6 内联 mermaid | ✅ 逐条对齐 |
| PRICING §7 | 首锻失败 release_free 不消耗；首锻 token 超闸仍受上限 | §6 要点 3/4、§7.3 测试 3/4 | ✅ 写实 |
| PRICING §8 | 流程记录真实 DeepSeek 成本供毛利核算 | §3.2 `forge_steps.detail` / §5.3 / §7.2 指标 | ✅ 写实 |
| BUSINESS_LOGIC §4 | R1 吃毛利 → 设上限；Opus meta-forge ≠ ¥5 线（成本隔离）| §0.3 OUT / §5.3 | ✅ 写实 |
| delta_v3 §8 GAP-T | CreditsReleased{ttl_sweep} → ForgeJob failed(ttl_release) idempotent | §1.1 inv3 / §4.2 / §6 / §7.3 测试 1 | ✅ 写实 |
| delta_v3 §1 ADR-008 | 终态守卫 ErrResNotHeld（迟到 commit 拒绝）| §2.2 / §5.2 / §6 / §7.3 测试 2 | ✅ 写实 |
| delta_v2 §2.2 | Skill publish 需 artifact；asset_ref==artifact_ref；unpublish 不撤权益 | §1.2 inv1-3 / §3.3 / §4.1 / §7.3 测试 6/7 | ✅ 写实 |
| api_spec §5.1 | owner 取回 vs buyer 下载两路独立 | §5.1 / §7.3 测试 5 | ✅ 写实 |
| migration §6 | forge_db: forge_jobs/forge_steps/skills + outbox | §3 | ✅ 逐字对齐 |
| ARCHITECTURE §0 OUT | 单用户站无多租户/RBAC；discovery 后置 P2 | §0.3（SkillPublished 供后置 discovery 消费）| ✅ 写实 |

> **a7 cross-layer 结论**：consumed DTO（`ForgeJob/Skill/SkillManifest/ForgeSpec/Reservation/Credits/RefNo`）+ error codes（`ErrInsufficient/ErrUnknownRes/ErrResNotHeld/SkillNotOwned/SkillNotForged/ValidationError/ErrNotFound`）+ events（`ForgeRequested/Completed/Failed/SkillForged/Published/Unpublished/CreditsReleased`）全部 ⊆ L2 DDD/eng_spec 派生契约，未自造名字。

---

## 9. 开口 / TBD（Runtime · a7 honest residual + a9 禁伪）

### 9.1 ★★ 产品定义 4 项 —— **已裁决（v0.2，见 FORGE_DOMAIN_RESOLUTION R6）**
> 这 4 项是**产品/业务决策**；v0.2 已全部裁决（FORGE_DOMAIN_RESOLUTION R6）并回写 §1/§3/§6。下表逐项前缀 ✅裁决，原问题文字保留作历史。

| # | 原 TBD 项 | 现状（v0.2 裁决后）| ✅裁决 + 原问题（历史）| 影响面 |
|---|---|---|---|---|
| **①** | **客户输入 `spec` 是什么** | 对外 body = `{intent_brief: string(≤4000), materials_ref?: string}`；`forge_spec` 是 wind 运行时内部产物 | ✅裁决: 对外只收 intent_brief(+materials_ref?)，`forge_spec{organ_nail_id,version,a1_inputs}` 客户端永不传（R6①）。（历史）是自然语言意图？选模板 + 填槽？上传素材（已有 nail/文档）？三者组合？ | `forge_jobs.spec` 受理快照、`/v1/forge` 请求体、wind 节点语义 |
| **②** | **流水线是完整认知原子论 9 原子，还是轻量生成** | 9 节点闭集锁 CHECK（§3.2）；深度按 organ_nail call_chain 数据驱动 | ✅裁决: 按 call_chain 数据驱动（几步就几步），不另砍轻量线，成本由 token 闸守（R6②）。（历史）客户 ¥5 线跑完整 9 原子（贵、慢、可能 R1）还是轻量单次生成（便宜、快）？ | 步集、token 闸值、毛利、`forge_steps` schema、SLA |
| **③** | **"成功"判定（`forging → done` 门槛）** | `earth.audit_verdict.passed == true` 唯一门槛（§1.3/§6）| ✅裁决: earth 审查通过才 commit 才扣费（validate=earth 同一判据）；audit 不过且回炼耗尽 → escalate；abort→failed 不扣费（R6③）。（历史）validate 通过才算成功才扣费？还是 generate 出产物即算成功？validate 失败算 failed（不扣）还是 done（扣）？ | commit/release 触发点、计费正确性、§6 节点 `S` |
| **④** | **失败重试是否免费 / 迭代是否再计费** | 同 forge_id 内部回炼 ≤`MAX_REFORGE`(3) 不另计费；失败 release 不扣 | ✅裁决: 内部回炼 ≤3 不另计费；失败 release 不扣；重试/再炼=新 forge_id 新计费，不引入 parent_job_id（R6④ + R5）。（历史）同一 spec 失败后重试免费吗？客户对产物不满意要"再炼一次/微调"是新计费还是同单内迭代？ | 计费钩子触发次数、token 闸按 forge_id 累计（R4）|

> 另：token 闸的**具体阈值常量**已裁决（R4），见 §7.1 运行期配置表（站主可调）。

### 9.2 其它残留（技术 · 非阻塞）
- **首免端点在 account 侧的精确形态**：已定 —— account 侧为**独立端点**（`reserve_free`/`commit_free`/`release_free`）；本服务依赖"成功 commit_free、失败 release_free 复原"的语义（§2.2）。
- **Skill 持久化层级**：DDD v1 标 Skill 为 child entity，本文按 L2 工程落为独立 `skills` 行（§1.2 裁决，partial）。
- **a9 admission gate**：design_doc_forge a10 的 DD_AGENT_CONTRACT 运行期 gate 待 v0.3（family 自身 partial-30）；本文 §10 给出 contract 草案，但 runtime 强制为 pass-through。
- **SSE vs poll**：已定（FORGE_DOMAIN_RESOLUTION R7）—— v0.2 纯 poll；`GET /v1/forge/:id/stream`（SSE）注册为 P1、v0.2 禁用。

### 9.3 a9 质量自审（禁伪 · 不假装 100%）
- **matrix_completeness**：3×3 矩阵 9 cell 中，8 cell（construction/engineering/runtime × kernel/product + engineering.appearance §5/§6 error codes）有实质内容；**runtime.appearance（FM-DD-02 已知 family gap）**用 §7.2 可观测告警 + §1.3/§6 状态/计费图近似补全，标 **partial**。`matrix_coverage ≈ 89%（8/9 实 + 1 近似）`。
- **traceability**：feature→kernel（§1 ← design_doc §5）/ →engineering（§2/§3/§4 ← api_spec/migration）/ →runtime（§7 ← backend_eng_spec §5/§6）三层皆 traced（§8 对齐表是追踪锚）。
- **three_facet**：technical（schema/API/Go 参考引用）✅；business（§0/§6/§8 价值与计费）✅；agent（§10 DD contract + §9 禁伪边界）✅。
- **诚实声明**：本文消费的上游契约是从 L2 DDD/eng_spec **派生**（windborne 无 feature_contract_forge），与 backend_eng_spec §1 同源；产品定义 4 项 v0.2 已裁决并回写（FORGE_DOMAIN_RESOLUTION R6，§9.1）。verdict = **CONDITIONAL_GO**（设计层通过；原 4 项产品 TBD 已裁决并入，runtime.appearance partial 为已声明残留）。

---

## 10. a10 · DD 治理合约（草案 · 闭环 · runtime gate=pass-through 待 v0.3）

> design_doc_forge a10 末端治理合约：agent 接本 design doc 修改/扩充任务前应签。family 自身 a10 为 partial-30（emit_dd_hooks.py 未实装），故此为 **schema 草案 + 透明 pass-through**，不阻断。

```yaml
dd_agent_contract:
  schema_version: "0.2"
  doc_scope: docs/services/nailforge/tech_design.md
  identity_required: [framework, model, version, caller_id, attestation, dd_role]   # dd_role ∈ tech_lead|pm|design_lead
  task_types: [dd_authoring, dd_review, dd_extension, dd_consistency_check]
  bound_principles:   # PR-DD-01..09（v0.2 占位，v0.3 原料粉碎后真定）
    - { pr_id: PR-DD-01, severity: hard, summary: "3×3 矩阵完整性（本文 runtime.appearance partial，改文不得删 §7 可观测补全）" }
    - { pr_id: PR-DD-02, severity: hard, summary: "feature→kernel/eng/runtime 三层追踪链不得断（§8 对齐表是锚）" }
    - { pr_id: PR-DD-03, severity: soft, summary: "technical/business/agent 三 facet 每节保留" }
    - { pr_id: "PR-DD-04..09", severity: advisory, summary: "deferred to v0.3 origin extraction" }
  invariants_must_not_rename:   # 任务强约束
    - reserve_commit_release / ErrResNotHeld
    - ttl_link_kills_dead_forging
    - owner_retrieve_vs_buyer_download_independent
    - outbox
    - token_cost_gate / first_forge_free
  tbd_must_not_fabricate:       # ★ 原 4 项产品 TBD 已于 v0.2 裁决（FORGE_DOMAIN_RESOLUTION R6），禁自创变体
    - spec_definition (§9①) → resolved_see_FORGE_DOMAIN_RESOLUTION
    - pipeline_depth_9atoms_vs_lightweight (§9②) → resolved_see_FORGE_DOMAIN_RESOLUTION
    - success_criterion (§9③) → resolved_see_FORGE_DOMAIN_RESOLUTION
    - retry_iteration_billing (§9④) → resolved_see_FORGE_DOMAIN_RESOLUTION
  runtime_enforcement:
    pre_authoring_hooks: [".dd-harness/hooks/pre-authoring.sh (check matrix + traceability + no-rename + no-fabricate-TBD)"]
    pre_handoff_hooks: ["chain_to: technical_diagram_forge (§6 逻辑图后续出) + backend_code_forge"]
    violation_policy: { hard: block_and_revert, soft: warn_and_log, cognitive_uncertainty: escalate_human }
    current_mode: pass_through   # 透明 · 待 v0.3 实装 gate
  observability:
    trace_id_propagation: required
    audit_log_path_template: ".dd-harness/audit/{caller_id}/"
```

**admission_doc_summary**（≤500 字纯文本）：本文是 windborne nailforge（锻造核心 SaaS）服务的 L3 自包含技术方案，锻造自 design_doc_forge.S0.2（a1→a10）。改本文前须签 DD_AGENT_CONTRACT（dd_role 之一）。承重约束：reserve/commit/release 两阶段计费 + ErrResNotHeld 终态守卫不得复扣；CreditsReleased{cause=ttl_sweep} 必杀 forging 死态且按 reservationId 幂等；owner 取回（凭 skills.account_id）与 buyer 下载（凭 asset 权益）两路独立禁合并；publish 需 artifact、unpublish 不撤已售权益；outbox 与聚合同 tx；单次 token 成本闸 + 首锻免费（成功才扣、失败复原）。产品定义 4 项（spec 是什么 / 流水线深度 / 成功判定 / 重试计费）已于 v0.2 裁决（FORGE_DOMAIN_RESOLUTION R6），实现须与裁决闭集逐字一致、禁自创变体。上游契约从 L2 DDD/eng_spec 派生（无 feature_contract_forge），诚实声明。runtime gate 当前 pass-through，待 v0.3 实装。

