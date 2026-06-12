---
# windborne · entitlement 服务 · 自包含技术方案（一服务一文档）
# Forged with NailForge design_doc_forge.S0.2-E0-A0-L1 (a1→a10; 3×3 矩阵 collapse 成单服务自包含文档)
# kernel = 权益领域聚合/不变量 · engineering = API/schema/事件/ACL/交付 · runtime = 对象存储/签名URL/可观测
service: entitlement
port: 8084
db: entitlement_db
forge:
  organ_nail: design_doc_forge.S0.2-E0-A0-L1
  flow: "a1 kernel.construct → a2 kernel.product → a3 kernel.appearance → a4 eng.construct → a5 eng.product → a6 eng.appearance → a7 runtime.construct → a8 runtime.product → a9 audit(禁伪) → a10 contract"
  matrix_note: "3×3 矩阵（construction×engineering×runtime × kernel/product/appearance）压缩进本服务文档的 §0..§7；FM-DD-02 已知 gap（v0.1 缺 runtime.appearance）在 §7 用可观测+测试覆盖近似补全"
envelope:
  producer: claude-opus-4-8[1m]
  produced_at: "2026-06-09T00:00:00Z"
  confidence: 0.83
  audience: [backend_engineer_implementing_entitlement, tech_lead_reviewing_delivery_path, ops_on_call]
authority_chain:
  - "L1 最高优先: ARCHITECTURE.md §0 v0.2 范畴收缩（entitlement 仅 asset / 去 course+subscription / 课程移出系统 / 退款移出系统）"
  - "业务: BUSINESS_LOGIC.md §5 (¥5000 包 IP 边界硬规则) + PRICING_AND_BILLING.md §5 (¥5000 购买+交付原子流程图)"
  - "L2 切片: ddd/{design_doc.md(v1 Entitlement 聚合), design_doc_delta_v2.md §2.2/§3/§5 (Skill-as-asset/事件/saga), design_doc_delta_v3.md §6 (download race ADR-013) + §9 (unpublish 不撤销)}"
  - "L2 工程: eng_spec/{api_spec.md §4, migration_plan.md §4, backend_eng_spec.md §3.1/§4.6}"
  - "IP 边界来源: NailForge/CLAUDE.md (theory/+warehouse/ 公开 · theory_formal/ 私有不灌远程)"
invariants_locked:  # 不改名（任务强约束）
  - asset_perpetual_never_revoked     # asset 永久、不随 skill unpublish 撤销
  - async_delivery_202                 # grant 在途 → 202 DownloadPending + Retry-After（拒同步 grant-at-fulfill）
  - buyer_download_by_entitlement      # buyer 下载凭权益（与 owner 取回独立、禁合并）
  - outbox                             # save aggregate + outbox 同一 tx
scope_v0_2:
  in: [asset]
  out: [course, subscription, refund]   # course→第三方平台 · subscription→不做 · refund→邮件人工系统外
---

# windborne · entitlement 服务技术方案（自包含）

> 本文档是 entitlement 一个服务的全部技术方案，自包含、不依赖读者翻阅其它 L2 文档即可实现。
> 锻造自 NailForge `design_doc_forge.S0.2`，按 a1→a10 跑；3×3 矩阵（construction × engineering × runtime）×（kernel/product/appearance）压缩进 §0..§7。
> **冲突裁决**：以 L1 `ARCHITECTURE.md §0 v0.2` + 业务为准，不臆造。诚实标 partial/TBD。
> §6 逻辑图先内联 mermaid，后续由 `technical_diagram_forge` 出独立 `.mmd`。

---

## 0. 职责边界（construction.kernel / construction.product · a1+a2）

### 0.1 一句话职责
entitlement 是 windborne 的**权益授予 + 文件交付核心**：消费履约事件把「买家买了什么」收敛成统一的 `Entitlement` 权益聚合（**v0.2 仅 `kind=asset`**），并用 **`ObjectStorePort` 签名 URL** 把 ¥5000 `nail_pack` 文件包**惰性交付**给买家；用 **「权益判定」与「所有权判定」两条独立授权路径**保证 buyer 下载（凭权益）与 owner 取回（凭 skills 所有权，在 nailforge 服务）互不耦合。

### 0.2 IN（entitlement 做）
- **Entitlement（仅 asset）聚合**：消费 `OrderFulfilled(kind=file)` → `grant()` 授予 `kind=asset` 权益 → 发 `AssetGranted`。**asset ⇒ 永久**（`validity` NULL）、**幂等** per `(account_id, asset_ref)`（DB `UNIQUE` 兜底）。
- **buyer 下载授权 + 签名 URL 交付**：`GET /v1/assets/:asset_ref/download` 校验 `(account_id, asset_ref)` 的 active `kind=asset` 权益 → 调 `ObjectStorePort.SignGetURL(ref, ttl)` 签时限 URL → 发 `AssetAccessIssued`（审计事实，**非 re-grant**）。
- **202 grant-in-flight 竞态消歧（ADR-013）**：active 权益 → 签 URL；**已支付的 file Order 且 grant 在途 → 202 `DownloadPending` + `Retry-After`**；既无权益又无已支付订单 → 403 `AssetNotEntitled`。
- **¥5000 包打包 IP 边界（硬规则）**：交付的 `nail_pack` 内容 = **认知原子论 md 文档集**（数份 .md，成套=一包多份 md），**`theory_formal/` 与 `warehouse/` 均绝不入包**（来源 NailForge/CLAUDE.md；护城河 + nail 配方为私有生产资产）。本服务在交付前对 artifact 做 IP 边界断言（见 §5.4）。<!-- ✅站主澄清 2026-06-11: 包内容物=认知原子论 md 文档集 -->
- **审计**：`asset_access_log` 记每次签发，驱动 `/me/downloads` 读模型。
- **outbox**：save aggregate + INSERT outbox 同一 tx，relay 转发 NATS（解决 dual-write）。

### 0.3 OUT（entitlement 不做 · 边界硬线 · v0.2 范畴收缩）
| 不做 | 归属 | 依据 |
|---|---|---|
| **course / subscription 权益** | **移出系统**（课程在第三方平台；订阅不做） | ARCHITECTURE §0 v0.2(2)；BUSINESS_LOGIC §6；PRICING §0 |
| **course/subscription 表 + 到期扫描 + SubscriptionExpired** | **不建**（v0.2 收缩；见 §3、§8） | 同上 |
| **owner 取回 skill artifact** | **nailforge 服务**（`GET /internal/skills/:id/artifact-url`，凭 `skills.account_id` 所有权） | api_spec §5.1；backend_eng_spec §3.1 |
| 订单生命周期 / 履约编排 / mark_paid | **commerce 服务**（本服务只消费 `OrderFulfilled`） | api_spec §3 |
| 钱包 credits / reserve-commit-release | account 服务 | TECH_DESIGN §2 |
| 支付对账 / 收款 webhook | payment 服务 | api_spec §3.1 |
| **artifact bytes 存储 / 打包写入对象存储** | 单 skill artifact = **nailforge 锻造流水线**（package step 写 blob）；**nail_pack 整包 = 站主离线制备链 `scripts/pack_nail`**（✅已裁决 O11，ops_and_deploy §7——打包不属任何在线服务）。entitlement 只签 GET URL，**不写、不打包** | migration_plan §6；ops_and_deploy §7；§5.2 |
| **退款 / Refund** | **移出系统**（邮件人工酌情；asset 不退款） | ARCHITECTURE §0 v0.2(3)；BUSINESS_LOGIC §6 |
| 多租户 / RBAC / 权益类型分层 tier | descope（单用户站） | ARCHITECTURE §0 OUT |

> ⚠️ **去 course/subscription 说明（v0.2 与 L2 v1/v2/v3 的冲突裁决，以 L1 为准）**：L2 `design_doc.md §5` 的 Entitlement 聚合含 `course=perpetual / subscription=validity Period`，`delta_v3 §9` 含 `SubscriptionExpired` 到期扫描。但 **ARCHITECTURE §0 v0.2(2) 明确「课程移出系统、entitlement 仅剩 asset 型（去 course/subscription）」**，本块「优先于下方冲突条目」。故本服务方案：**不建 course/subscription 权益、不建对应表行、不开到期扫描端点、不发 `SubscriptionExpired` 事件**。L2 中的 course/subscription/SubscriptionExpired 段在本服务视为**已被 v0.2 收缩否决**，仅作历史 trace 记录于 §9。`entitlements.kind` 的 CHECK 约束在本服务**收紧为仅 `('asset')`**（见 §3.1，与 migration_plan §4.1 的三值 CHECK 的差异即此裁决落点）。

### 0.4 与上下游的关系（construction.product）
```
commerce ──OrderFulfilled(kind=file)──▶ NATS ──▶ entitlement.grant(account_id, asset_ref)  # 履约即授权（异步）
web/gateway ──REST sync──▶ entitlement.issueBuyerDownload(/v1/assets/:asset_ref/download)   # 买家惰性下载
entitlement ──REST by-id read──▶ commerce GET /internal/orders/by-asset?account_id=&asset_ref=  # 202 竞态判定（✅已裁决 O6，契约见 §2.2）
entitlement ──ObjectStorePort.SignGetURL──▶ MinIO/S3                                          # 签时限 URL（artifact bytes 由 nailforge 写入）
entitlement ──AssetGranted / AssetAccessIssued──▶ NATS                                        # 权益/访问事实外溢（outbox）
```
- 上游 **published_language（异步）**：commerce → entitlement（`OrderFulfilled` 履约即授权）。
- 同步 **customer_supplier（读，by-id）**：entitlement → commerce（202 竞态判定，只读订单状态、by-id、不持有 Order 实体）。
- 外部 **anticorruption_layer**：对象存储（MinIO/S3）在 `ObjectStorePort` 适配器后；domain 不 import 任何 MinIO/S3 SDK。
- 下游 **published_language（异步）**：`AssetGranted` / `AssetAccessIssued` 经 outbox→NATS 外溢，下游（读模型 / 审计）幂等消费。
- **owner 取回路径与本服务独立**：buyer 下载（本服务，凭权益）与 owner 取回（nailforge，凭 `skills` 所有权）是两条**禁合并**的授权路径（见 §6.3）。

---

## 1. 领域模型（Kernel · construction.kernel — what entitlement IS · a1）

> 内容面：**construction × kernel** = 核心对象 + 法则。entitlement 的「核」是 **Entitlement 聚合根（仅 asset）** + 一组不可变 VO + 一个领域端口 `ObjectStorePort`。状态基（state-based，GORM/Postgres，非事件溯源，承 design_doc.md §3 ADR-002）；collection-oriented repository，端口在 domain 层、适配器在 infra 层（hexagonal）。domain 包**零框架 import**（无 gorm/gin/MinIO SDK）。

### 1.1 聚合根 · Entitlement（仅 asset）

| 字段 | 类型 | 法则 |
|---|---|---|
| `id` | `EntitlementId` (uuid v7) | 不可变标识 |
| `accountId` | `AccountId` (VO) | by-id 引用 account；不持有 Account 实体 |
| `kind` | `Kind` (VO 枚举) | **v0.2 唯一合法值 = `asset`**（course/subscription 已被 v0.2 否决，见 §0.3） |
| `ref` (= `assetRef`) | `AssetRef` (VO) | 对象存储 key，**== `Forge.ArtifactRef`**（同一 blob，零额外存储；migration_plan §6 / delta_v2 §2.2） |
| `validity` | `*Period` (VO 指针) | **asset ⇒ NULL**（永久；delta_v2 §3 INV `kind=asset ⇒ perpetual`） |
| `status` | `Status` (VO 枚举) | `active` / `expired`；**asset 永远 `active`**（无到期路径；§1.3 不变量 INV-1） |
| `grantedAt` | `time.Time` | 授予时刻（审计） |

**语义方法（无 public setter）**：
- `Grant(accountId, assetRef) → AssetGranted`：构造 active asset 权益；**幂等** per `(accountId, assetRef)`（聚合内 + DB `UNIQUE` 双层兜底，见 §3.1、§4 的 idempotent no-op）。
- `IsActive(now) bool`：asset 恒 `true`（`validity==nil` ⇒ 永久）。
- `PullEvents() []any`：取未提交事件交 outbox（承 design_doc.md §7 Wallet 范式）。

> **issueDownload 不在聚合根**：签发下载是**应用层**职责（read + 签 URL + append `asset_access_log` + 发 `AssetAccessIssued`），**不改 Entitlement 聚合状态**——`AssetAccessIssued` 是审计事实、**非 re-grant**（delta_v2 §3 / delta_v3 §6）。

### 1.2 值对象（VO · immutable · equals-by-value · ctor-validated · no setter）

| VO | 内部值 | ctor 校验 | 法则 |
|---|---|---|---|
| `AssetRef` | `string` | 非空 | 对象存储 key；`== Forge.ArtifactRef`（共享 blob）；equals-by-value（delta_v2 §4） |
| `AccountId` | `uuid.UUID` | — | by-id 引用 |
| `Kind` | `string` 枚举 | **∈ {`asset`}**（v0.2 收紧） | 加新权益类型 = 加一个枚举值 + 一条 grant 分支，核心不改（ARCHITECTURE §2 框架级抽象「Entitlement 权益」扩展点） |
| `Status` | `string` 枚举 | ∈ {`active`,`expired`} | asset 仅用 `active` |
| `Period` | `from,to time.Time` | `from ≤ to` | `contains(now)`；**asset 不实例化 Period**（NULL）；保留 VO 定义以兼容扩展点，但 v0.2 无 subscription 使用方 |

> `Period` VO 在 v0.2 **保留定义但无 asset 使用方**（asset 永久 ⇒ validity NULL）。这是「框架级抽象保留、当前实例收缩」的体现：未来若解锁 subscription，加 `Kind=subscription` + 用 `Period` 即可，核心不改。诚实标记：v0.2 `Period` 为 **dormant VO**（见 §9）。

### 1.3 单用户站的承重不变量（Invariants · 不改名）

1. **INV-1 `asset_perpetual_never_revoked`** — `kind=asset ⇒ validity=NULL ⇒ status 恒 active`；**skill unpublish 不撤销已授予 asset 权益**（delta_v3 §9：perpetual right preserved；in-flight order 履约到底）。entitlement **不消费 `SkillUnpublished`**（无撤销路径）。
2. **INV-2 `buyer_download_by_entitlement`** — buyer 下载判定**只查 `entitlements` 表**的 active asset 权益，**绝不查 `skills` 所有权**；owner 取回判定**只查 `skills` 所有权**（在 nailforge），**绝不查权益**。两路独立、**禁合并、禁互相回退**（backend_eng_spec §3.1 load-bearing decision）。
3. **INV-3 `async_delivery_202`** — grant 由 `OrderFulfilled` 异步驱动；**拒绝同步 grant-at-fulfill**（避免把履约延迟耦合进 settle path，承 ADR-002/004 最终一致）。下载落在「paid 但 grant 未落」的窗口 → **202 DownloadPending + Retry-After**，**非错误**（delta_v3 §10：out-of-order = not-ready，never error）。
4. **INV-4 `idempotent_grant`** — `grant` 幂等 per `(accountId, assetRef)`；DB `UNIQUE(account_id, kind, ref)` 是硬地板，重放 = no-op（api_spec §4 / backend_eng_spec §4.6）。
5. **INV-5 `outbox`** — save aggregate + INSERT outbox 同一 tx；事件经 relay→NATS；下游幂等消费（design_doc.md §3 ADR-004）。
6. **INV-6 `ip_packaging_boundary`**（硬规则）— 交付内容 = **认知原子论 md 文档集**（数份 .md）；`theory_formal/` 与 `warehouse/` **均绝不入包**（NailForge/CLAUDE.md；BUSINESS_LOGIC §5；PRICING §5；✅站主澄清 2026-06-11: 包内容物=认知原子论 md 文档集）。

### 1.4 领域端口 · ObjectStorePort（hexagonal port，domain 层）

```go
// entitlement/domain — 端口在 domain 层，适配器在 infra（ACL）。domain 不 import MinIO/S3 SDK。
type ObjectStorePort interface {
    // 签时限 GET URL；ref 即 AssetRef(== Forge.ArtifactRef)；ttl 默认 10m（见 §5.1）
    SignGetURL(ref string, ttl time.Duration) (signedURL string, expiresAt time.Time, err error)
}
type EntitlementRepository interface {
    FindActiveAsset(accountId AccountId, assetRef AssetRef) (*Entitlement, error)
    Save(e *Entitlement) error // 持久化 root + INSERT outbox（同一 tx），再 release PullEvents()
}
```

---

## 2. API 端点（Engineering · engineering.product — how entitlement is called · a5）

> 内容面：**engineering × product** = API call chain。对外端点经 gateway（JWT 校验 → 注入 `X-Account-Id`）；`/internal/*` 不经 gateway（服务间 `X-Internal-Token == env INTERNAL_TOKEN` + internal 网络隔离，v0.2 无 mTLS——✅已裁决，原「mTLS/网络策略」话术作废，指针 SECURITY_DESIGN S3/S4）。所有路径**无 path-level account id**，主体恒取自 `X-Account-Id`（单用户站，services/gateway/tech_design.md §1.3 INV-1）。承 api_spec §4 + backend_eng_spec §4.6。

### 2.1 端点表

| Method | Path | Auth | Idempotency-Key | tx | Error codes | Req → Resp · 事件 |
|---|---|---|---|---|---|---|
| GET | `/v1/assets/:asset_ref/download` | **jwt+entitlement** | n/a（读；签 URL；re-sign 安全） | none（审计 append 经 outbox） | `AssetNotEntitled`(403), `DownloadPending`(202) | → `200 {signed_url, expires_at}`（或 `302`）<br>+ `AssetAccessIssued` |
| GET | `/v1/entitlements/check` | jwt+owner | n/a（读） | none | `ErrNotFound` | `?kind=asset&ref=` → `200 {active:bool}` |
| POST | `/internal/entitlements/grant` | internal（`OrderFulfilled` 消费方） | `body:(account_id,kind,ref)` → `entitlements UNIQUE` | `read_committed / single_aggregate`(Entitlement) | （重放幂等 no-op） | `{account_id, kind:"asset", ref}` → `200 Entitlement{id, status:"active"}`<br>+ `AssetGranted` |
| GET | `/internal/entitlements` | internal（gateway BFF `/me/library` 下游读 · X-Internal-Token） | n/a（读） | none | `ValidationError` | `?account_id=&cursor=&limit=` → `200 {items:[{asset_ref(=ref 列), granted_at}], cursor?}`（字段集以 api_spec §4 为准） |
| GET | `/internal/access-log` | internal（gateway BFF `/me/downloads` 下游读 · X-Internal-Token） | n/a（读） | none | `ValidationError` | `?account_id=&cursor=&limit=` → `200 {items:[{asset_ref, issued_at}], cursor?}` |

> 端点表与 api_spec §4 一致，**剔除** course/subscription 相关项（`expire_subscription` cron、`kind=course|subscription` 入参）；`kind` 入参在本服务**只接受 `asset`**，其它值 → `ValidationError`（v0.2 收缩，见 §0.3）。
> **✅已裁决（O8 + O3）internal 分页读**：上两行 GET 为 gateway BFF `/me/*` 下游读面，统一 O3 cursor 分页——`?cursor=<base64(排序键,id)>&limit=20`（默认 20，max 100），响应 `{items, cursor?}`。本服务两表无 `created_at` 列，cursor 排序键分别取 `granted_at`（entitlements）与 `issued_at`（asset_access_log）倒序、第二键 `id`（O3 语义不变）；`ix_entitlements_lib` / `ix_access_log_account` 支撑。

### 2.2 三种下载结局（buyer download 判定 · ADR-013）

`GET /v1/assets/:asset_ref/download`（`jwt+entitlement`，主体 = `X-Account-Id`）：

| 结局 | 判定条件 | HTTP | 副作用 |
|---|---|---|---|
| **签发** | `entitlements` 有 active `kind=asset` for `(account_id, asset_ref)` | `200 {signed_url, expires_at}` | `SignGetURL(ref,10m)` + append `asset_access_log` + `AssetAccessIssued`（审计，非 re-grant） |
| **在途（竞态）** | 无权益，但 commerce 有该 `(account_id, asset_ref)` 的**已支付 file Order**（grant 在途） | **202 `DownloadPending` + `Retry-After`** | 无（不签、不审计）；客户端按 `Retry-After` 重试，grant 落地后转「签发」 |
| **拒绝** | 既无权益、又无已支付订单（从未购买） | **403 `AssetNotEntitled`** | 无 |

> **202 判定的同步读 ✅已裁决（O6，T-5 关闭）**：契约 = commerce `GET /internal/orders/by-asset?account_id=&asset_ref=`（X-Internal-Token；api_spec §2 新行；commerce 侧实现 = 查 orders `WHERE account_id AND kind='nail_pack' AND snapshot->>'asset_ref'=? AND status IN ('paid','fulfilled')`）→ `200 {order_no, status, paid_at?}` | `404`。**202/403 判定语义归本服务（调用方）**，判定伪代码：
>
> ```
> ent := repo.FindActiveAsset(accountId, assetRef)
> if ent != nil:                  // grant 已落
>     return 200 {signed_url, expires_at}        // 签 URL + access_log + AssetAccessIssued
> resp := commerce.GET /internal/orders/by-asset?account_id=&asset_ref=
> if resp.status == 200:          // 200 即「已支付未授权」（paid|fulfilled 由 commerce 侧 WHERE 过滤）
>     return 202 DownloadPending + Retry-After   // grant 在途，not-ready 非错误
> else:                           // 404 = 无已支付订单（从未购买/仅 placed）
>     return 403 AssetNotEntitled
> ```
>
> 仍是 **by-id 只读**（`feature_envy_across_aggregates: pass`，delta_v3 §11 注：download-race reads Order state by-id only）：entitlement **不持有** Order 实体、不改 Order 状态。`Retry-After` 的具体秒数是 **policy 非常量**（runtime 可调；见 §9 TBD，delta_v3 §10 honest 列表）。

### 2.3 错误码（engineering.appearance · a6 摘要，详见 §4 事件 / §7 可观测）

| code | HTTP | 触发 | 不变量关联 |
|---|---|---|---|
| `AssetNotEntitled` | 403 | 无权益 + 无已支付订单 | INV-2 |
| `DownloadPending` | 202 | 已支付、grant 在途 | INV-3 |
| `ErrNotFound` | 404 | check 查无该权益 | — |
| `ValidationError` | 400 | `kind != asset` / `asset_ref` 非法 | §0.3 收缩 |
| `ObjectStoreUnavailable` | 503 | `SignGetURL` 失败（ACL 降级） | §5.3 |

> 全站错误码→HTTP 状态映射 ✅已裁决（O4）：api_spec §0 映射表为权威（本表各行与之一致：403 AssetNotEntitled / 202 DownloadPending / 404 ErrNotFound / 400 ValidationError / 503 ObjectStoreUnavailable）。

---

## 3. DB Schema（Engineering · engineering.kernel — `entitlement_db` · a4）

> 内容面：**engineering × kernel** = DB schema + 约束。database-per-service（`entitlement_db`，独立库，ARCHITECTURE §3）。承 migration_plan §4，但**按 v0.2 收缩**：`kind` CHECK 收紧为仅 `('asset')`，**无 course/subscription 表、无 SubscriptionExpired 到期扫描索引**（§0.3 裁决）。golang-migrate up/down。**无跨库 FK**（migration_plan §7.2 跨服务引用 by-id）。

### 3.1 entitlements（asset = perpetual = validity NULL；unique grant 幂等）

```sql
-- up
CREATE TABLE entitlements (
  id            uuid PRIMARY KEY,
  account_id    uuid NOT NULL,                          -- by-id ref to account (no cross-db FK)
  kind          text NOT NULL CHECK (kind IN ('asset')),-- ★ v0.2 收紧：仅 asset（去 course/subscription）
  ref           text NOT NULL,                          -- asset_ref (== Forge.artifact_ref, shared blob)
  validity_from timestamptz,                            -- NULL for asset (perpetual)
  validity_to   timestamptz,                            -- NULL for asset (perpetual; no expiry path)
  status        text NOT NULL DEFAULT 'active' CHECK (status IN ('active')),  -- ★ asset 恒 active（无 expired 路径）
  granted_at    timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_entitlement_grant UNIQUE (account_id, kind, ref)   -- ★ idempotent grant 硬地板 (INV-4)
);
CREATE INDEX ix_entitlements_lib ON entitlements (account_id) WHERE kind = 'asset';  -- /me/library 读
-- down
DROP TABLE entitlements;
```

> **✅已同步(6/10): migration_plan §4.1 已收紧到 v0.2 裁决落点，与本 L3 一致**：
> 1. `kind` CHECK = **`IN ('asset')`**（去 course/subscription；migration_plan §4.1 已落）。
> 2. `status` CHECK = **`IN ('active')`**（asset 永久无到期；去 expired；migration_plan §4.1 已落）。
> 3. `ix_entitlements_expiry` **已删**（migration_plan §4.1 已无 `WHERE kind='subscription'` 到期扫描索引）——无 subscription ⇒ 无到期扫描。
> 4. `validity_from/to` 列**保留为 NULL 占位**（不删列，留作未来解锁 subscription 的 expand-phase 兼容点；v0.2 始终 NULL）。**诚实标记**：若要求 schema 极简，可在 v0.2 砍掉这两列、未来 expand 再加；本方案选**保留 NULL 列**以减少未来迁移摩擦（开口见 §9）。

### 3.2 asset_access_log（AssetAccessIssued 审计；驱动 /me/downloads）

```sql
-- up
CREATE TABLE asset_access_log (
  id          uuid PRIMARY KEY,
  account_id  uuid NOT NULL,
  asset_ref   text NOT NULL,
  issued_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ix_access_log_account ON asset_access_log (account_id, issued_at DESC);  -- /me/downloads 倒序
-- down
DROP TABLE asset_access_log;
```

### 3.3 outbox（每服务库通用形态；solve dual-write）

```sql
-- up
CREATE TABLE outbox (
  id             uuid PRIMARY KEY,
  aggregate_type text NOT NULL,                 -- 'Entitlement'
  aggregate_id   uuid NOT NULL,
  event_type     text NOT NULL,                 -- 'AssetGranted' | 'AssetAccessIssued'
  payload        jsonb NOT NULL,                -- 含 EventMeta(correlation/causation)
  occurred_at    timestamptz NOT NULL DEFAULT now(),
  sent_at        timestamptz                    -- NULL=未发送；relay 轮询置位（✅event_wire_spec §3.1 列名基线）
);
CREATE INDEX ix_outbox_unsent ON outbox (occurred_at) WHERE sent_at IS NULL;
-- down
DROP TABLE outbox;
```

> **无 course/subscription 表**（任务强约束 §3 已满足）。**无 refunds 表**（退款移出系统）。**无 idempotency_keys 表**——本服务唯一写命令 `grant` 用 `entitlements UNIQUE(account_id,kind,ref)` 做幂等地板，下载/check 为读（无需 client idempotency key）。

### 3.4 expand/contract 部署相位（runtime.construct 预告 · a7）
- 本服务 schema 是**纯 expand**（新建 3 表），无破坏性变更，先于消费 `OrderFulfilled` 部署。
- 未来若解锁 subscription = **expand phase**：放宽 `kind`/`status` CHECK + 加回 `ix_entitlements_expiry` + 加到期扫描端点（核心不改，对齐 ARCHITECTURE §2 扩展点）。

---

## 4. 事件 in/out（Engineering · engineering.product — 异步契约 · a5）

> 内容面：**engineering × product** = 事件 call chain。过去式不可变事实 + 完整 `EventMeta`（`event_id/occurred_at/causation_id/correlation_id/version`），outbox→NATS JetStream，幂等消费（design_doc.md §3 ADR-004 / delta_v3 §10 ordering）。`stream_per_aggregate` 有序；无全局跨聚合序；每个 consumed-then-emitted 事件 `causation_id = source event_id`，`correlation_id = orderNo` 串 saga。

### 4.1 消费（IN）

| 事件 | 来源 | 触发动作 | 幂等键 | 备注 |
|---|---|---|---|---|
| `OrderFulfilled{order_no, account_id, kind:"file", asset_ref}` | commerce | `grant(account_id, asset_ref)` → 写 active asset 权益 | `(account_id, kind=asset, ref=asset_ref)` UNIQUE | 履约即授权；**只消费 `kind=file`**，其它 kind 忽略（credits_pack 归 account；course/subscription 不存在） |

> **不消费 `SkillUnpublished`**（INV-1：unpublish 不撤销已授予 asset 权益；本服务无撤销路径）。这是「entitlement 故意不订阅某事件」的承重边界——unpublish 级联（commerce 下架 Product + discovery retire index）与 entitlement 无关（delta_v3 §9）。

### 4.2 生产（OUT）

| 事件 | 触发 | 消费方 | 语义 | causation/correlation |
|---|---|---|---|---|
| `AssetGranted{entitlement_id, account_id, asset_ref}` | `grant()` 成功（首次，非重放） | 读模型（/me/library） | **永久下载权**；幂等 per `(account_id, asset_ref)`（delta_v2 §3） | `causation_id = OrderFulfilled.event_id`；`correlation_id = order_no` |
| `AssetAccessIssued{account_id, asset_ref, issued_at}` | 应用层签发下载 URL 成功 | 审计读模型（/me/downloads） | **访问事实（签了一次 URL）；NOT a re-grant**（delta_v2 §3 / delta_v3 §6） | `correlation_id` = 本次下载请求 trace |

### 4.3 履约 saga 中本服务的位置（delta_v2 §5 Phase 2-3）

```
OrderPlaced(file) → PaymentSettled → OrderFulfilled(file) → [本服务] AssetGranted
                                                                  └──(惰性、买家点下载时)──▶ [本服务] AssetAccessIssued
```
- **两个购买入口**（delta_v2 §5）：推荐购买（Discovery，后置 P2）或 **DirectLinkPurchase**（¥5000 包商品页/分享链直购，v0.2 首发主路径）。两入口对本服务**无差异**——都收敛成 `OrderFulfilled(kind=file)`。
- **拒同步 grant-at-fulfill**（INV-3 / ADR-013）：`grant` 由 `OrderFulfilled` **异步**驱动，不在 settle path 同步授予，避免耦合履约延迟；代价 = 「paid 但 grant 未落」窗口 → 由 §6 的 202 竞态消歧兜底。

---

## 5. ObjectStorePort / MinIO 交互（Runtime · runtime.kernel — 交付实现路径 · a7）

> 内容面：**runtime × kernel** = 实现路径。entitlement domain 只认 `ObjectStorePort` 接口（§1.4）；具体 MinIO/S3 适配器在 `entitlement/infra`（ACL）。domain **不 import** MinIO/S3 SDK（delta_v2 §closing：Entitlement domain must not import MinIO SDK，仅 design-level，需 import-boundary lint，见 §7）。

### 5.1 签名 URL 交付（lazy delivery）
- buyer 下载判定通过后，应用层调 `ObjectStorePort.SignGetURL(assetRef, ttl=10m)`（默认 TTL 10 分钟，backend_eng_spec §3.1 `SignGetURL(ref, 10m)`；具体 TTL 是 **policy 非常量**，runtime 可调，见 §9）。
- 返回 `{signed_url, expires_at}`，前端直连对象存储下载（**不经 entitlement / gateway 转发字节流**——零额外带宽，delta_v2 §closing「zero extra storage」延伸为零额外字节中转）。
- **永久可重下**：asset 权益永久 → 买家可反复请求 `/v1/assets/:asset_ref/download` 重签新 URL（每次新 `expires_at` + 一条 `AssetAccessIssued` 审计）。

### 5.2 artifact bytes 的归属（边界）
- **artifact bytes 由 nailforge 锻造流水线的 package step 写入对象存储**（key = `artifact_ref`，migration_plan §6）；entitlement **只签 GET URL，不写、不打包、不删**。
- `entitlement.assetRef == forge.artifactRef`（同一 blob，共享存储桶，零额外存储；delta_v2 §2.2）。owner 取回（nailforge）与 buyer 下载（entitlement）**签的是同一个 blob 的 URL**，但授权判定不同（§6.3）。

### 5.3 ACL 降级（runtime.product 预告）
- `SignGetURL` 失败（对象存储不可达 / 签名服务异常）→ `503 ObjectStoreUnavailable`，**不**降级为「无签名直链」（绝不泄露未签名 URL）。客户端重试。
- 对象存储凭证（access key / secret）经配置/密钥层注入 infra 适配器（12-factor，ARCHITECTURE §4）；domain 无感。

### 5.4 ¥5000 包打包 IP 边界（硬规则 · 跨服务断言点）
> **谁打包 ✅已裁决（O11，权威 = ops_and_deploy.md §7）**：`nail_pack` 的打包 = **站主离线工具链 `scripts/pack_nail`**（认知原子论 md 文档目录 → 打包+manifest+IP 出口扫描 → 上传对象存储），**不属任何在线服务**——原「nailforge 锻造/发布侧 package step」指派作废（commerce/entitlement/nailforge 三方循环指派就此终结；nailforge 的单 skill package step 是另一回事，与 nail_pack 整包无关），entitlement 不打包。但 entitlement 是**交付出口**，是 IP 边界泄露的**最后一道闸**，故在此显式记录硬规则 + 交付前断言：<!-- ✅站主澄清 2026-06-11: 包内容物=认知原子论 md 文档集 -->

| 资产 | 进 ¥5000 包? | entitlement 交付侧行为 |
|---|---|---|
| **认知原子论 md 文档集**（数份 .md，成套=一包多份 md） | ✅ 入包 | 正常签 URL 交付 |
| `warehouse/` nail 文件 | ❌ **不入包** | **交付前断言 manifest 不含 `warehouse/` 路径前缀**；命中 → 拒绝签发 + 告警（nail 配方为私有生产资产） |
| `theory_formal/`（形式化理论） | ❌ **绝不入包** | **交付前断言 `assetRef` 指向的 manifest 不含 `theory_formal/` 路径前缀**；命中 → 拒绝签发 + 告警（护城河泄露 = 高危，见 §7 告警） |

> **一条不可违反的规则**（INV-6，来源 NailForge/CLAUDE.md「`theory_formal/` 私有·不灌远程」+ ✅站主澄清 2026-06-11）：**¥5000 包 = 认知原子论 md 文档集（数份 .md）；`warehouse/` nail 文件与 `theory_formal/` 均不入包。** entitlement 交付侧做**防御性二次断言**（即便打包正确，交付前再查一遍 manifest 路径前缀，断言前缀清单 = `theory_formal/` + `warehouse/`），双层防泄露。
> **✅已裁决（O11，T-2 关闭）manifest 路径明细约定 = `manifest.json` 随包分发**（包内根部；schema = ops_and_deploy §7.2：`files[]{path, sha256}` 全量路径明细 + `ip_assertion.{theory_formal_excluded, warehouse_excluded}` + `packed_at`）。第一道闸 = `scripts/pack_nail` 出口扫描（路径命中 `theory_formal/` 或 `warehouse/` → exit 2 拒打包，含明细的包根本打不出来）；本服务交付前二次断言依据该 manifest 的 `files[].path` 前缀扫描（双前缀均拒），**不再降级为「信任打包」**；买方亦可按 manifest 对包内每文件校验 sha256（买方可验证性，O11）。

---

## 6. 业务计算（核心承重 · construction.product + appearance · a2+a3）

> 本节是 entitlement 的承重业务计算：**(A) buyer 下载授权三结局 + (B) 202 grant-in-flight 竞态 + (C) ¥5000 包打包 IP 边界**。逻辑图先内联 mermaid（后续由 `technical_diagram_forge` 出独立 `.mmd`）。

### 6.1 buyer 下载授权 + 202 grant-in-flight 竞态（ADR-013）

承 PRICING §5「¥5000 购买+交付原子流程图」的下载段 + delta_v3 §6 读侧三结局消歧：

```mermaid
flowchart TD
  A["买家点下载 GET /v1/assets/:asset_ref/download<br/>(jwt+entitlement · 主体=X-Account-Id)"] --> B{"entitlements 有 active<br/>kind=asset for (account_id, asset_ref)?"}
  B -->|"是 (grant 已落)"| C["ObjectStorePort.SignGetURL(asset_ref, ttl=10m)"]
  C --> D["append asset_access_log + 发 AssetAccessIssued (审计,非 re-grant) [同一 tx + outbox]"]
  D --> R200["200 {signed_url, expires_at}<br/>买家直连对象存储下载 · 永久可重下"]
  B -->|"否 (无权益)"| E{"commerce GET /internal/orders/by-asset<br/>?account_id=&asset_ref= (O6)<br/>→ 200 {order_no,status,paid_at?} | 404"}
  E -->|"200 (paid/fulfilled · grant 在途)"| R202["202 DownloadPending + Retry-After<br/>(not-ready,非错误)"]
  R202 -.->|"客户端按 Retry-After 重试"| A
  E -->|"404 (从未购买/仅 placed)"| R403["403 AssetNotEntitled"]

  subgraph 异步授权链 [OrderFulfilled → grant (拒同步 grant-at-fulfill · INV-3)]
    F["commerce: OrderFulfilled(kind=file, asset_ref)"] -->|"NATS 异步"| G["entitlement.grant(account_id, asset_ref)"]
    G --> H["写 active asset 权益 (validity=NULL,永久) + 发 AssetGranted [同一 tx + outbox]"]
    H -.->|"grant 落地后<br/>下次重试命中 B=是"| B
  end
```

**计算要点**：
1. **判定顺序**：先查权益（B），命中即签；未命中再调 commerce `GET /internal/orders/by-asset`（E，✅已裁决 O6，契约+伪代码见 §2.2）区分 202 vs 403。**绝不**在 E 用 skill 所有权兜底（INV-2）。
2. **202 是 not-ready 非 error**（delta_v3 §10）：paid 但 grant 未落是**正常最终一致窗口**，给 `Retry-After` 让客户端轮询；grant 落地（异步链 F→G→H）后重试自然转 200。
3. **拒同步 grant-at-fulfill**（INV-3）：不在 `OrderFulfilled` 处理中同步签 URL；授权（grant）与交付（download）解耦，履约延迟不进 settle path。
4. **幂等**：`grant` per `(account_id, asset_ref)` 幂等（INV-4，DB UNIQUE）；重复 `OrderFulfilled` = no-op，不重发 `AssetGranted`（仅首次发）。

### 6.2 ¥5000 包购买 → 授权 → 交付 全链（PRICING §5）

```mermaid
flowchart TD
  A["点 购买 nail 文件包 ¥5000"] --> B["commerce 创建订单 · 商品=nail_pack · asset_ref"]
  B --> P["payment 收款 (微信 ¥5000 / USDT 833.333333+δ)"]
  P --> S{"settled?"}
  S -->|"成功"| OF["commerce: OrderFulfilled(kind=file, asset_ref)"]
  S -->|"TTL 超时"| X["expired → 取消单"]
  S -->|"金额不符"| Q["quarantine → 邮件人工 (不入本服务)"]
  OF -->|"NATS 异步 (本服务入口)"| G["★ entitlement.grant kind=asset · ref=asset_ref · account_id"]
  G --> GA["写永久权益 + AssetGranted (outbox)"]
  GA --> PK["打包边界 (已离线完成 · scripts/pack_nail · O11):<br/>认知原子论 md 文档集 · 排除 theory_formal/ 与 warehouse/ (私有护城河+私有生产资产)<br/>manifest.json 随包 (路径明细+sha256+ip_assertion)"]
  PK --> DL["★ entitlement: 校验 asset 权益 → SignGetURL (TTL) → AssetAccessIssued"]
  DL --> END["买家载入自己 agent · 永久可重下 · 无退款 (走邮件)"]
```

> 与 PRICING §5 流程图对齐；**双星 ★ 标本服务职责段**（grant + 签名 URL 交付）。打包段（PK）属站主离线制备链 `scripts/pack_nail`（✅已裁决 O11，上架前已完成，图中仅为逻辑位序），本服务在 DL 做交付前 IP 边界二次断言（§5.4）。

### 6.3 owner-vs-buyer 双路独立（INV-2 · 禁合并）

| 路径 | 端点 | 授权判定 | 查的表 | 服务 |
|---|---|---|---|---|
| **buyer 下载** | `GET /v1/assets/:asset_ref/download` | active `kind=asset` 权益 for `(account_id, asset_ref)` | `entitlement_db.entitlements` | **entitlement（本服务）** |
| **owner 取回** | `GET /me/skills/:id/download` → `/internal/skills/:id/artifact-url` | `skills.account_id == X-Account-Id`（所有权） | `forge_db.skills` | nailforge |

- 两路签**同一 blob**的 URL（`assetRef == artifactRef`），但**授权判定的真相源不同**：buyer 查权益表（+ 202/403 消歧），owner 查 skills 所有权列。
- **禁合并、禁互相回退**（backend_eng_spec §3.1 load-bearing decision）：买家没 forge 过也能下（凭权益）；owner 没"买"过自己的 skill 也能取（凭所有权）；**两路都不随 unpublish 撤销**（INV-1）。本服务**只实现 buyer 路**，owner 路在 nailforge——本节列出仅为划清边界。

---

## 7. 可观测 + 测试（Runtime · runtime.product / runtime.appearance · a8 + FM-DD-02 补全）

> 内容面：**runtime × product/appearance** = 部署/可观测/回滚 + 错误/日志界面。承 backend_eng_spec §5（每端点 metric+trace+log+alert）+ §6（contract/integration test）。FM-DD-02 已知 gap（v0.1 3×3 矩阵缺 runtime.appearance cell）在本节用「每端点告警 + 错误码界面 + 测试覆盖」近似补全。

### 7.1 日志（slog JSON）+ 链路（OpenTelemetry）
- 结构化 slog（JSON），每请求带 `trace_id` / `correlation_id`（= `order_no` for grant 链）；事件 payload 含完整 `EventMeta`（causation/correlation 串 saga）。
- trace 跨度：`issue_buyer_download`（含 entitlement 查询 + commerce by-id 读 + `SignGetURL` 外部调用 span）；`grant`（OrderFulfilled 消费 → save → outbox）。

### 7.2 关键指标（每端点 ≥1，endpoints_with_alert_pct=100）

> ✅observability_spec：指标/告警唯一权威 = `eng_spec/observability_spec.md` §1.5（entitlement 表）/§4（A22-A24）；旧名已按彼文 §1.8 #9-#11 修正。

| 指标 | 类型 | 维度 | 用途 |
|---|---|---|---|
| `asset_downloads_total`（✅旧 `entitlement_download_outcome_total` 作废——并入顶层 SCOPE 名） | counter | `path=buyer, result={signed,pending_202,denied_403}` | 监 202 竞态比例（持续高 = 履约链慢/grant 滞后）；owner 路在 nailforge 侧计 `path=owner` |
| ~~`entitlement_download_202_ratio`~~（✅作废：PromQL 派生，observability_spec §1.5 注） | — | — | 202 占比由 `asset_downloads_total` rate 比值推导（A22） |
| `entitlement_sign_url_duration_seconds`（✅旧 `entitlement_sign_url_latency` 作废，补单位后缀） | histogram | — | `SignGetURL` 对象存储延迟 |
| `entitlement_sign_url_errors_total` | counter | `code=object_store_unavailable` | 对象存储不可达 |
| `entitlement_grant_total` | counter | `result={granted,idempotent_noop}` | 履约授权量 + 重放比 |
| `entitlement_ip_boundary_block_total` | counter | — | **theory_formal/ 命中拒签次数（应恒 0；>0 = 护城河泄露高危，A24 page）** |

### 7.3 告警 + SLO

> ✅observability_spec §4：严重度收口为全站二级 `page|ticket` + Telegram 通道（本表 critical→page、warning→ticket；权威 expr 见 A22/A23/A24）。

| 告警 | 条件 | 严重度 |
|---|---|---|
| **IP 边界泄露** | `entitlement_ip_boundary_block_total > 0` | **critical**（护城河；立即停交付查打包） |
| 202 竞态持续高 | `download_202_ratio > 阈值` 持续 N 分钟 | warning（履约链滞后） |
| 对象存储不可达 | `sign_url_errors_total` 速率超阈值 | critical（交付中断） |
| grant 消费滞后 | `OrderFulfilled` 消费 lag 超阈值 | warning |
- SLO：下载签发 P99 < 阈值（含 `SignGetURL`）；grant 端到端（OrderFulfilled→可下载）最终一致窗口 < 目标（驱动 `Retry-After` 取值）。

### 7.4 测试（contract + integration · 三个承重场景必测）

| 测试 | 类型 | 断言 |
|---|---|---|
| **202 竞态消歧** | integration | paid file Order 但 grant 未落 → **202 + Retry-After**；grant 落地后重试 → **200 signed_url**；从未购买 → **403** |
| **unpublish 不撤销** | integration | 已授予 asset 权益 → 发 `SkillUnpublished` → 权益仍 active、下载仍 200（INV-1；entitlement 不消费该事件） |
| **IP 边界打包** | unit + offline | `manifest.json`（O11 随包，schema=ops_and_deploy §7.2）`files[].path` 含 `theory_formal/` **或** `warehouse/` 前缀 → **交付前断言拒签 + 计数告警**；仅认知原子论 md 文档路径 → 正常签（INV-6，✅站主澄清 2026-06-11）；离线侧 `pack_nail` 出口扫描（双前缀）exit 2 用例归制备链 |
| **owner-vs-buyer 独立** | contract | buyer 路只查 entitlements、owner 路只查 skills；两路禁合并（INV-2，与 nailforge 联测 `owner_vs_buyer_download`） |
| **grant 幂等** | unit | 重复 `OrderFulfilled` → DB UNIQUE no-op、不重发 `AssetGranted`（INV-4） |
| **AssetAccessIssued 非 re-grant** | unit | 多次下载 → 多条 access_log，但 entitlements 不变、不重发 AssetGranted |
| **ACL 边界 lint** | static | entitlement/domain **不 import** MinIO/S3 SDK（import-boundary lint，补 design-level caveat，delta_v2 §closing） |

### 7.5 部署 / 回滚（runtime.product）
- 无状态服务，独立镜像（Dockerfile ARG SERVICE），独立库 `entitlement_db`，docker-compose 起步 → k8s-ready（ARCHITECTURE §4）。
- 部署相位：先跑 expand migration（建 3 表）→ 部署消费 `OrderFulfilled` → 开放 `/v1/assets/*/download`。
- 回滚：服务无状态可直接回滚镜像；schema 为纯 expand（无破坏性 DDL），回滚不丢已授权益。

---

## 8. L1 / v0.2 对齐（traceability · a9 输入）

| L1 / 业务约束 | 本服务落点 | 状态 |
|---|---|---|
| **entitlement 仅 asset 型**（ARCHITECTURE §0 v0.2(2)） | `kind` CHECK 收紧为 `('asset')`；聚合/VO/事件仅 asset | ✅ |
| **去掉 course / subscription**（同上） | **无 course/subscription 表、无聚合分支、无 SubscriptionExpired、无到期扫描端点/索引**（§0.3/§3.1/§4.1 明确删） | ✅ 明确删 |
| **课程移出系统（第三方平台）** | entitlement 不建 course 权益；课程交付不在本系统 | ✅ |
| **退款移出系统**（ARCHITECTURE §0 v0.2(3)） | 无 Refund 聚合/端点；asset 不退款（邮件人工） | ✅ |
| **asset 永久、不随 unpublish 撤销**（delta_v3 §9） | INV-1；不消费 `SkillUnpublished`；validity NULL；status 恒 active | ✅ |
| **202 异步交付**（delta_v3 §6 ADR-013） | INV-3；§6.1 三结局；拒同步 grant-at-fulfill | ✅ |
| **buyer 下载凭权益（与 owner 取回独立）**（backend_eng_spec §3.1） | INV-2；§6.3 双路独立、禁合并；本服务只实现 buyer 路 | ✅ |
| **outbox**（design_doc.md §3 ADR-004） | INV-5；§3.3 outbox 表 + 同一 tx | ✅ |
| **¥5000 包 IP 边界**（NailForge/CLAUDE.md / BUSINESS_LOGIC §5 / PRICING §5） | INV-6；§5.4 交付前二次断言；§7 泄露告警 | ✅（manifest.json 随包分发 ✅已裁决 O11，T-2 关闭） |
| **ObjectStorePort / 签名 URL / 共享 blob**（delta_v2 §2.2） | §1.4 端口；§5 MinIO 交互；`assetRef==artifactRef` 零额外存储 | ✅ |
| **固定 1:6 / δ 尾数 / 收款对账** | **不在本服务**（payment）；本服务只消费 `OrderFulfilled` | ✅ 边界 |

> **v0.2 范畴收缩的本服务净效果**：相比 L2 v1+v2+v3 的 Entitlement BC，本服务**删了** course/subscription 权益类型、`SubscriptionExpired` 事件、`expire_subscription` cron、`ix_entitlements_expiry` 索引、`kind`/`status` 的多值 CHECK。**保留并强化** asset 全链（grant→202 竞态→签名 URL 交付→IP 边界）。

---

## 9. 开口 / TBD（honest residual — 不抹平 · a9 禁伪）

| # | 开口 | 性质 | 处置 |
|---|---|---|---|
| T-1 | `SignGetURL` TTL（默认 10m）+ 下载 `Retry-After` 秒数 | **policy 非常量**（delta_v3 §10 honest 列表） | runtime 可调；不写死，由 ops 调参 |
| ~~T-2~~ | ~~IP 边界二次断言依赖 manifest 路径明细~~ | **✅已裁决（O11）已关闭** | `manifest.json` 随包分发（包内根部），schema = ops_and_deploy §7.2（`files[]{path,sha256}` 全量明细 + `ip_assertion.theory_formal_excluded`）；打包归站主离线 `scripts/pack_nail`（出口扫描 exit 2 硬闸）；断言**不再降级**，落点见 §5.4 |
| T-3 | `validity_from/to` 列保留 NULL 占位 vs 砍列 | 设计取舍 | 本方案选**保留**（减未来 subscription expand 摩擦）；若要极简可砍列、未来 expand 再加 |
| T-4 | ACL import-boundary（domain 不 import MinIO SDK）+ outbox relay | **design-level only** | 需代码侧 import-lint + relay/poller 实装（承 design_doc.md §6 caveat：design-level，需 lint 强制） |
| ~~T-5~~ | ~~by-id 只读契约（端点/字段）~~ | **✅已裁决（O6）已关闭** | 契约 = commerce `GET /internal/orders/by-asset?account_id=&asset_ref=` → `200 {order_no, status, paid_at?}` \| `404`（api_spec §2 新行；commerce tech_design §2.1 实现行）；**202/403 判定语义归本服务调用方**，伪代码见 §2.2 |
| T-6 | credit 过期策略 | 系统级未定（PRICING §8 #7 尾） | 不影响 asset（asset 永久）；记此仅为完整性 |
| T-7 | 文件包盗版（无 DRM） | 业务风险（BUSINESS_LOGIC §7.1） | 靠信任+法律+客群质量兜底；系统不做 DRM；记此为已知 |

> **诚实声明**：本服务方案在 **design level pass**；T-2/T-5 已由本波裁决关闭（O11/O6，见上表），残余开口 = T-4（代码级 import-lint + relay 实装，不在本文档单方面可关闭）与 T-1/T-3 取舍项。confidence=0.83（envelope）。

---

## a9. 设计文档质量自审（audit_design_doc_quality · 禁伪 · honest verdict）

> design_doc_forge.a9：3×3 矩阵完整性 + feature→doc 追踪链 + 三 facet 覆盖。**禁伪 100%**（FM-DD-02 已知 gap 如实标）。

### a9.1 matrix_completeness（3×3 矩阵 collapse 成单服务文档的 9 cell 映射）

| cell | 本文档落点 | has_content | 备注 |
|---|---|---|---|
| construction.kernel | §0.1-0.3 + §1（聚合/VO/不变量/端口） | ✅ | 核心对象 + 法则 |
| construction.product | §0.4 上下游 + §6.2-6.3 业务全链 | ✅ | 产品语义 |
| construction.appearance | §6.1-6.2 内联 mermaid（业务呈现序） | ✅ | 逻辑图（后续 technical_diagram_forge 出 .mmd） |
| engineering.kernel | §3 DB schema + 约束 | ✅ | schema/约束 |
| engineering.product | §2 API 端点 + §4 事件 in/out | ✅ | API/事件 call chain |
| engineering.appearance | §2.3 错误码 + §4 事件契约 | ✅ | error codes |
| runtime.kernel | §5 ObjectStorePort/MinIO 实现路径 | ✅ | 实现路径 |
| runtime.product | §7.5 部署/回滚 + §7.1-7.3 可观测 | ✅ | deployment/rollback |
| runtime.appearance | §7.2-7.4 metric/告警/错误界面（**FM-DD-02 近似补全**） | ⚠️ partial | v0.1 矩阵原缺此 cell；本文用「每端点告警+错误码+测试」近似补，非独立长 cell |

- `matrix_coverage_pct ≈ 94`（9 cell 全有内容，runtime.appearance 为近似补全非独立完整 cell → 不报 100，honest）。

### a9.2 traceability_check（feature → doc 三层追踪）

| 层 | 追踪 | 锚点 |
|---|---|---|
| feature → kernel | **traced** | ARCHITECTURE §0 v0.2(2,5) + delta_v2 §2.2/§3 → §0/§1 聚合/VO/不变量 |
| feature → engineering | **traced** | api_spec §4 + migration_plan §4 + backend_eng_spec §4.6 → §2/§3/§4 |
| feature → runtime | **traced** | delta_v2 §closing(ObjectStorePort) + backend_eng_spec §5 + PRICING §5 → §5/§6/§7 |
- cross_doc_consistency：**1 处主动裁决冲突**（L2 含 course/subscription，L1 v0.2 去之）→ §0.3 显式以 L1 为准否决，**非矛盾遗留**（honest：裁决已记录）。

### a9.3 three_facet_coverage

| facet | 覆盖 | 证据 |
|---|---|---|
| technical | ~100% | 每节有 API/schema/code/端口/事件细节 |
| business | ~90% | §0 职责、§6 业务计算、§8 业务对齐、§9 业务风险（盗版） |
| agent | ~70% | §1.4/§5 ACL 边界、§7.4 import-lint、§5.4 IP 边界断言（agent 接入交付侧约束） |
- 三 facet 均 ≥50%，无 BLOCK 级 facet gap。

### a9.4 overall verdict（honest，非 fake 100%）
- **score ≈ 88 / 100 · verdict = GO**（matrix≥80% + 三层 traced + 三 facet≥50%）。
- **blockers = []**（无阻塞）。
- **top_3_fixes**（carried，非 erased）：① ~~T-5 与 commerce 约定 202 判定只读契约~~ **✅已裁决（O6）关闭**（§2.2/§9）；② ~~T-2 manifest path-prefix 清单~~ **✅已裁决（O11）关闭**（manifest.json 随包，§5.4/§9）；③ T-4 落 import-boundary lint + outbox relay（design-level → code-level，仍开）。
- **honest residual**：runtime.appearance 为近似补全（FM-DD-02）；T-4 代码级，不在本文单方面可关（T-2/T-5 已由 O11/O6 关闭）。

---

## a10. DD 治理合约（forge_dd_contract · admission · schema 0.2）

> design_doc_forge.a10：agent 接本服务设计文档修改/扩充任务前必签。lightweight（v0.3 升 admission gate）。

```yaml
dd_agent_contract:
  schema_version: "0.2"
  identity_required: [framework, model, version, caller_id, attestation, dd_role]  # dd_role ∈ {tech_lead, pm, design_lead}
  scope_template:
    doc_paths: ["docs/services/entitlement/tech_design.md"]
    task_types: [dd_authoring, dd_review, dd_extension, dd_consistency_check]
    permission_levels: [read, write]
    expires_default: P30D
  bound_principles:   # 9 PR-DD-* v0.2 占位（deferred to v0.3 origin extraction）+ 本服务承重不变量绑定
    - { pr_id: PR-DD-01, severity: advisory, agent_facet_summary: "deferred to v0.3 origin extraction", triggers_on: [dd_extension] }
    - { pr_id: PR-DD-02, severity: advisory, agent_facet_summary: "deferred to v0.3 origin extraction", triggers_on: [dd_authoring] }
    - { pr_id: PR-DD-03, severity: advisory, agent_facet_summary: "deferred to v0.3 origin extraction", triggers_on: [dd_authoring] }
    - { pr_id: PR-DD-04, severity: advisory, agent_facet_summary: "deferred to v0.3 origin extraction", triggers_on: [dd_authoring] }
    - { pr_id: PR-DD-05, severity: advisory, agent_facet_summary: "deferred to v0.3 origin extraction", triggers_on: [] }
    - { pr_id: PR-DD-06, severity: advisory, agent_facet_summary: "deferred to v0.3 origin extraction", triggers_on: [] }
    - { pr_id: PR-DD-07, severity: advisory, agent_facet_summary: "deferred to v0.3 origin extraction", triggers_on: [] }
    - { pr_id: PR-DD-08, severity: advisory, agent_facet_summary: "deferred to v0.3 origin extraction", triggers_on: [] }
    - { pr_id: PR-DD-09, severity: advisory, agent_facet_summary: "deferred to v0.3 origin extraction", triggers_on: [] }
  service_invariants_bound:   # 本服务不改名不变量（任务强约束）
    - { id: asset_perpetual_never_revoked, severity: hard, triggers_on: [dd_extension] }
    - { id: async_delivery_202,            severity: hard, triggers_on: [dd_extension] }
    - { id: buyer_download_by_entitlement, severity: hard, triggers_on: [dd_extension] }
    - { id: ip_packaging_boundary,         severity: hard, triggers_on: [dd_extension, dd_review] }  # theory_formal/ 与 warehouse/ 均绝不入包（✅站主澄清 2026-06-11: 包内容物=认知原子论 md 文档集）
    - { id: outbox,                        severity: hard, triggers_on: [dd_extension] }
  runtime_enforcement:
    pre_authoring_hooks:  [".dd-harness/hooks/pre-authoring.sh"]
    pre_extension_hooks:  [".dd-harness/hooks/pre-extension.sh"]
    pre_handoff_hooks:    [".dd-harness/hooks/pre-handoff.sh"]   # chain_to: backend_forge (entitlement service impl)
    violation_callback:   "saas_room.checkDDAdmissionGate"
  violation_policy:
    hard_violation: block_and_revert        # 改 v0.2 范畴/不变量(如加回 course/subscription、合并 owner-buyer 路、放 theory_formal/ 或 warehouse/ 入包) → 拦
    soft_violation: warn_and_log
    cognitive_uncertainty: escalate_human
  observability:
    trace_id_propagation: required
    event_format: jsonl
    audit_log_path_template: ".dd-harness/audit/{caller_id}/"

hooks_spec:   # pending emit_dd_hooks.py 渲染（S0.3）
  - { path: ".dd-harness/hooks/pre-authoring.sh", purpose: "校验 3×3 矩阵 9 cell + 三 facet", triggers_on: [dd_authoring], checks: [matrix_completeness, three_facet], exit_codes: {ok: 0, block: 1, warn: 2, escalate: 3} }
  - { path: ".dd-harness/hooks/pre-extension.sh", purpose: "校验不改 v0.2 范畴/承重不变量", triggers_on: [dd_extension], checks: [scope_v0_2_locked, service_invariants_bound], exit_codes: {ok: 0, block: 1, warn: 2, escalate: 3} }
  - { path: ".dd-harness/hooks/pre-handoff.sh",   purpose: "交 backend_forge 前校验 traceability", triggers_on: [dd_handoff], checks: [traceability, chain_to_backend_forge], exit_codes: {ok: 0, block: 1, warn: 2, escalate: 3} }
```

**admission_doc_summary**（≤500 字纯文本，禁内嵌 markdown 块）：

本合约约束 agent 对 entitlement 服务技术方案的修改。entitlement 是 windborne 的权益授予加文件交付核心，v0.2 范畴仅 asset 型，去掉 course 和 subscription，退款移出系统。修改前须以 tech_lead 或 design_lead 身份签约，声明 framework model version caller_id attestation dd_role 六字段。五条承重不变量为 hard 级，违反即 block_and_revert：一 asset 权益永久且不随 skill unpublish 撤销；二 grant 在途时下载返回 202 DownloadPending 加 Retry-After，拒绝同步 grant-at-fulfill；三 buyer 下载凭权益判定，与 owner 取回凭所有权判定两路独立禁合并；四 theory_formal 与 warehouse 目录均绝不入 5000 元包，包内仅认知原子论 md 文档集（站主澄清 2026-06-11）；五 save aggregate 与 outbox 同一 tx。任何加回 course 或 subscription、合并 owner 与 buyer 授权路径、或放 theory_formal 或 warehouse 入包的改动，均触发 hard 拦截并回滚，须先回到 ARCHITECTURE 第 0 节 v0.2 解锁说明。九条 PR-DD 通用原则为 v0.2 占位 advisory 级，待 v0.3 原料粉碎后定真共性。

---

> 锻造完成：design_doc_forge.S0.2-E0-A0-L1 · a1→a10 全程 · 3×3 矩阵 collapse 单服务自包含文档 · honest GO (score≈88)。
