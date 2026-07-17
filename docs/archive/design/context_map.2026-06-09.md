# Windborne · 战略层上下文映射 (Context Map · 跨服务 · L1.5)

> **归档状态**：2026-06-09 战略设计快照。事件、服务和接口的当前事实以 `docs/eng_spec/`、服务实现与 2026-07-16 一致性审计为准。
>
> **本文档是 windborne 的战略层跨服务事实源**（介于 L1 大框架与 L2 DDD 之间）。
> 它从 L2 `ddd/design_doc.md` 的 context_map / event_flow 抽取，并用 **L1 `ARCHITECTURE.md §0 v0.2 范畴收缩`** + 6 个 L3 服务方案校正。
> **冲突时以 L1 v0.2 + BUSINESS_LOGIC + PRICING 为最高权威**；L2/L3 偏离记入 `services/_CONSISTENCY_AUDIT.md`。
>
> **锻造工具**：NailForge `architecture_forge.S0.3-E0-A0-L1` 流水线 a1→a10（重点 a10 cross_spec_consistency_audit + PR-AR-10 grounded_first + PR-AR-11 fair_audit_prompt）。
> 中文讨论 · 英文 code/spec · mermaid 遵守 lint（禁 U+00B7 中点 / 禁标签内分号 / 括号平衡 / 含标点标签双引号）。

```yaml
envelope:
  producer: claude-opus-4-8[1m]
  produced_at: "2026-06-09T00:00:00Z"
  confidence: 0.86
  layer: strategic_context_map        # L1.5 · 跨服务战略层
  authority: "L1 v0.2 + BUSINESS_LOGIC + PRICING > L2 DDD > L3 service designs"
  source:
    L1:  [ARCHITECTURE.md (§0 v0.2 最高优先), TECH_DESIGN.md, ENGINEERING_LOGIC.md]
    biz: [BUSINESS_LOGIC.md, PRICING_AND_BILLING.md]
    L2:  [ddd/design_doc.md, ddd/design_doc_delta_v2.md, ddd/design_doc_delta_v3.md,
          ddd/ddd_contract.yaml, ddd/ddd_contract_delta_v3.yaml,
          ddd/diagrams/{context_map_v2.mmd, event_flow.mmd, event_flow_v3.mmd, trade_flow.mmd},
          eng_spec/{api_spec.md, backend_eng_spec.md, migration_plan.md}]
    L3:  [services/{gateway, account-wallet, commerce, payment, entitlement, nailforge}/tech_design.md]
  audit_ref: services/_CONSISTENCY_AUDIT.md
```

---

## 0. v0.2 范畴摘要 (Scope Summary · L1 最高权威)

> 来源 `ARCHITECTURE.md §0 v0.2 范畴收缩`（「本块优先于下方冲突条目」）+ `PRICING_AND_BILLING.md §9` + `BUSINESS_LOGIC.md §6`。**纯收缩（降复杂度），不新增能力。**

| 维度 | v0.2 锁定值 | 与 L2 的差异 |
|---|---|---|
| 首发服务数 | **6**（gateway / account+wallet / commerce / payment / entitlement / nailforge） | L2 = 7（含 Discovery） → Discovery **后置 P2** |
| Discovery / 意图推荐 | **后置 P2**（首发只直链购买） | L2 delta_v2 当 P0 能力 |
| 课程 / subscription | **移出系统**（第三方平台）；entitlement 仅 `asset` | L2 entitlement 有 course/subscription + SubscriptionExpired |
| 退款 / Refund | **移出系统**（邮件人工；mismatch→quarantine） | L2 delta_v3 有 RefundRequest 聚合 + 退款 saga |
| 商品种类 | **仅 {credits_pack, nail_pack}** 直链（nail_pack = ¥5000 固定单品） | L2 products.kind 四值 + 任意 skill 上架 |
| USDT 汇率 | **固定 1 USDT = 6 元**（常量，无报价服务） | — |
| 文件包 | **单个 ¥5000 成套包 = 认知原子论 md 文档集**（数份 .md；**`warehouse/` nail 文件与 `theory_formal/` 均不入包**）<!-- ✅站主澄清 2026-06-11: 包内容物=认知原子论 md 文档集 --> | — |
| 锻造 | DeepSeek 驱动 + **首锻免费** + 充值折扣（600→8折 / 1000→6.5折）+ **单次 token 闸** | — |
| payout（USDT 代付） | **P1 一等目标**（不在 OUT） | L2 一致（delta_v3 建 Payout） |
| 计费单位 | credit = ¥0.01（内部 fen 记账）；1 次标准锻造 = 500 fen-credit = ¥5 | — |
| OUT（明确不做） | 多租户 / 团队 / RBAC / 套餐 tier / 技能浏览市场 / catalog / 多卖家 / 企业配额 / federation / 托管钱包 / 自动续费 / 大规模向量召回 | — |

> **首发精简栈（6 服务）**：`gateway` / `account+wallet`（充值折扣+首免）/ `commerce`（credits_pack + ¥5000 nail_pack 直链）/ `payment`（USDT 固定 1:6 + δ · 微信 V免签 · mismatch→quarantine · 无退款 · payout P1）/ `entitlement`（仅 asset）/ `nailforge`（DeepSeek + token 闸 + 首免）。

---

## 1. 服务清单与部署拓扑 (6 服务 · 引用)

| 服务 | 端口 | BC | 自有库 | 子域类型 | 核心职责 |
|---|---|---|---|---|---|
| **gateway** | 8080 | Gateway | 无（无状态 BFF） | generic | JWT 校验 + 注入 X-Account-Id + 路由 + 限流 + `/me/*` 读模型聚合 |
| **account** | 8081 | Account/Identity + Account/Wallet | account_db | core | 3-provider 身份 + credits 钱包(fen) + reserve/commit/release(+free) + 首免额度 + 充值入账 |
| **commerce** | 8082 | Commerce | commerce_db | supporting | Product{credits_pack, nail_pack} + Order(paid-once) + 履约编排 |
| **payment** | 8083 | Payment | payment_db | core | PaymentIntent + AmountLock(金额即键) + Payout(P1) + webhook 验签 |
| **entitlement** | 8084 | Entitlement | entitlement_db | supporting | Entitlement(仅 asset · 永久) + 签名 URL 交付 + IP 边界断言 |
| **nailforge** | 8085 | Forge | forge_db | core | ForgeJob 流水线(DeepSeek) + Skill 持久化/owner/publish + token 闸 |
| ~~discovery~~ | ~~8086~~ | ~~Discovery~~ | ~~discovery_db~~ | ~~supporting~~ | **后置 P2 · v0.2 首发不部署**（SkillIndex + Recommendation + Memory/WM ACL） |

> **部署拓扑权威**：每服务无状态、12-factor、独立镜像、独立 Postgres 库；docker-compose 起步 → k8s-ready。NATS JetStream 持久化事件总线 + 每库 `outbox` + relay poller。完整运行时图见 `diagrams/deployment_topology.mmd`（注：该图当前仍是 **7 服务/含 refunds 表/含 course-sub-file** 的 pre-v0.2 版本，需刷新对齐 v0.2，见审计 F-09）。

### 1.1 BC 关系图 (Context Map · v0.2 · mermaid)

```mermaid
flowchart TB
    classDef core fill:#fde2e2,stroke:#c0392b,stroke-width:2px;
    classDef supporting fill:#e8f0fe,stroke:#3367d6,stroke-width:1px;
    classDef generic fill:#eee,stroke:#888,stroke-width:1px,stroke-dasharray:4 2;
    classDef external fill:#fff7e6,stroke:#d68910,stroke-width:1px,stroke-dasharray:6 3;
    classDef deferred fill:#f3f3f3,stroke:#aaa,stroke-width:1px,stroke-dasharray:2 4,color:#999;

    GW["Gateway BC (generic)<br/>JWT verify + route + rate-limit<br/>stateless no db"]:::generic

    subgraph Account["Account BC (core)"]
        IDENTITY["Identity subdomain<br/>Account + Identity + Credential"]
        WALLET["Wallet subdomain (core)<br/>credits ledger + reservations + free_forge_quota"]
    end
    class Account core

    COMMERCE["Commerce BC (supporting)<br/>Product (credits_pack + nail_pack) + Order<br/>paid-once + snapshot"]:::supporting
    PAYMENT["Payment BC (core)<br/>PaymentIntent + AmountLock + Payout (P1)<br/>amount-as-key + webhook verify"]:::core
    ENTITLEMENT["Entitlement BC (supporting)<br/>Entitlement (kind=asset only)<br/>signed URL delivery"]:::supporting
    FORGE["Forge BC (core)<br/>ForgeJob (DeepSeek pipeline) + Skill<br/>token gate + first-forge-free"]:::core
    DISCOVERY["Discovery BC (supporting)<br/>DEFERRED P2 (v0.2 not shipped)<br/>SkillIndex + Recommendation"]:::deferred

    VMQ["V免签 WeChat collect (external)"]:::external
    BTCPAY["BTCPay USDt TRON collect (external)"]:::external
    TRON["TRON network payout P1 (external)"]:::external
    WECHATO["WeChat OAuth (external)"]:::external
    OBJ["Object Store MinIO S3 (external)<br/>shared blob = Forge.artifactRef"]:::external
    MEM["Memory System (external, deferred P2)"]:::deferred
    WM["World-Model (external, deferred P2)"]:::deferred

    %% ---- Gateway published_language (REST + JWT) to all ----
    GW -- "PL REST + JWT (X-Account-Id injected, downstream trusts)" --> Account
    GW -- "PL REST + JWT" --> COMMERCE
    GW -- "PL REST + JWT" --> PAYMENT
    GW -- "PL REST + JWT" --> ENTITLEMENT
    GW -- "PL REST + JWT" --> FORGE

    %% ---- synchronous customer_supplier ----
    FORGE -- "C/S sync REST wallet.reserve/commit/release (+free)" --> WALLET
    COMMERCE -- "C/S sync REST CreateIntent(order)" --> PAYMENT

    %% ---- async published_language over NATS (PascalCase canonical names) ----
    PAYMENT -. "PL async PaymentSettled{orderNo}" .-> COMMERCE
    PAYMENT -. "PL async PaymentIntentExpired{intentId}" .-> COMMERCE
    COMMERCE -. "PL async OrderFulfilled{kind=credits}" .-> WALLET
    COMMERCE -. "PL async OrderFulfilled{kind=file}" .-> ENTITLEMENT
    WALLET -. "PL async CreditsReleased{cause=ttl_sweep}" .-> FORGE
    FORGE -. "PL async SkillPublished / SkillUnpublished (P2 consumer)" .-> COMMERCE

    %% ---- ACL ports to external systems ----
    PAYMENT == "ACL Provider md5 + amount-as-key" ==> VMQ
    PAYMENT == "ACL Provider HMAC raw-bytes" ==> BTCPAY
    PAYMENT == "ACL PayoutProvider sign/broadcast/confirm (P1)" ==> TRON
    Account == "ACL WeChatProvider Exchange(code)" ==> WECHATO
    FORGE == "ACL ArtifactStorePort PutObject (write)" ==> OBJ
    ENTITLEMENT == "ACL ObjectStorePort SignGetURL (read)" ==> OBJ

    %% ---- deferred P2 edges (Discovery + Memory/WM) ----
    DISCOVERY -. "C/S recommend(intent) to file purchase (P2)" .-> COMMERCE
    FORGE -. "PL SkillPublished to SkillIndexed (P2)" .-> DISCOVERY
    DISCOVERY == "ACL RecallPort (P2)" ==> MEM
    DISCOVERY == "ACL RerankPort (P2)" ==> WM

    %% ---- LEGEND ----
    %% PL = published_language - C/S = customer_supplier - ACL = anticorruption_layer
    %% solid --> sync REST - dotted -.-> async NATS event - thick ==> ACL port to external
    %% red core - blue supporting - grey-dashed generic or deferred-P2
    %% Discovery BC + Memory + World-Model are DEFERRED P2 (v0.2 not shipped)
```

### 1.2 Evans 关系模式 (映射模式表)

| 上游 → 下游 | 模式 | 同步/异步 | 契约 |
|---|---|---|---|
| Gateway → 全部 5 服务 | **published_language** | sync REST | REST + JWT，注入 X-Account-Id，下游信任 |
| Forge → Wallet | **customer_supplier** | sync REST | `reserve/commit/release(+free)`（全站唯一用户等待时的同步钱包路径） |
| Commerce → Payment | **customer_supplier** | sync REST | `POST /internal/intents{order_no, expected_amount, provider}` |
| Payment → Commerce | **published_language** | async NATS | `PaymentSettled` / `PaymentIntentExpired` |
| Commerce → Wallet | **published_language** | async NATS | `OrderFulfilled{kind=credits}` |
| Commerce → Entitlement | **published_language** | async NATS | `OrderFulfilled{kind=file}` |
| Wallet → Forge | **published_language** | async NATS | `CreditsReleased{cause=ttl_sweep}`（杀死锻造死态） |
| Entitlement → Commerce | **customer_supplier** | sync REST(只读 by-id) | 202 竞态判定（查"是否有已支付 file Order"，契约 TBD，见审计 F-13） |
| Payment / Account → 外部 | **anticorruption_layer** | ACL port | V免签 / BTCPay / TRON / WeChat OAuth |
| Forge / Entitlement → Object Store | **anticorruption_layer** | ACL port | ArtifactStorePort（写）/ ObjectStorePort（签 URL 读），**共享同一 blob** |
| Forge → Commerce/Discovery（P2） | **published_language** | async NATS | `SkillPublished` / `SkillUnpublished`（commerce 首发不消费，见审计 F-08） |

> **未采用模式（Omega8 显式省略）**：shared_kernel / conformist / separate_ways / partnership / open_host_service 均不用；多卖家 catalog / 浏览市场映射 v0.2 锁定 OUT。

---

## 2. 跨服务事件目录 (Event Catalog · 逐字 · 生产者/消费者/下游)

> **命名权威**：L3 服务方案 + L2 design_doc/event_flow/trade_flow 统一用 **PascalCase**（`PaymentSettled` 等）。
> ✅ **命名已收口（F-07，6/10）**：event type = **PascalCase** + NATS subject = 确定性映射 `<owner_svc>.evt.<snake_case(EventType)>`（如 `PaymentSettled → payment.evt.payment_settled`），权威登记于 `eng_spec/event_wire_spec.md` §0.2（D1）。`diagrams/deployment_topology.mmd` 与 `ddd/diagrams/context_map_v2.mmd` 的 dotted 旧形（`payment.settled` / `order.fulfilled` 等）一律废弃，图待刷新。
> **wire 接线权威分工**：subject / stream / consumer / DLQ 等 wire 接线以 `eng_spec/event_wire_spec.md` 为唯一权威；本表只管语义与幂等键（载荷 camelCase 写法为语义速记，wire 形态统一 snake_case，权威 schema 见其 §5）。
> 全部事件携 `EventMetadata{event_id, occurred_at, causation_id, correlation_id, version}`；经 outbox + NATS JetStream（at-least-once），消费方幂等。`causation_id = 源事件 event_id`；`correlation_id` 串 saga（order_no / forge_id / payout_no / intent_id）。

### 2.1 v0.2 首发活跃事件 (6 服务)

| # | 事件 (PascalCase 权威) | 生产者 | 关键载荷 | 消费者 | 触发的下游 | 幂等键 |
|---|---|---|---|---|---|---|
| E1 | `AccountRegistered` | account | `{accountId, provider}` | (审计) | — | accountId |
| E2 | `IdentityLinked` | account | `{accountId, provider, providerUid}` | (审计) | — | (provider, providerUid) |
| E3 | `WalletCredited` | account | `{accountId, amount, refNo}` | (读模型/审计) | — | (account_id, ref_no) |
| E4 | `CreditsReserved` | account | `{accountId, reservationId, amount, refNo, kind?}` | nailforge(关联 job) | — | reservationId / refNo |
| E5 | `CreditsCommitted` | account | `{accountId, reservationId, kind?}` | nailforge / 毛利核算 | — | reservationId |
| E6 | `CreditsReleased{cause}` | account | `{accountId, reservationId, cause∈{forge_fail, ttl_sweep}, kind?}` | **nailforge**（`cause=ttl_sweep` → ForgeJob forging→failed） | ForgeFailed | reservationId |
| E7 | `OrderPlaced` | commerce | `{orderNo, accountId, productId, kind, amount, currency}` | (读模型/审计) | — | orderNo |
| E8 | `OrderFulfilled` | commerce | `{account_id, kind∈{credits, file}, ref=order_no, amount_rmb?, asset_ref?}`（D7 锁定·**不含 credits 字段**） | `kind=credits`→**account**；`kind=file`→**entitlement** | WalletCredited / AssetGranted | order_no |
| E9 | `PaymentIntentCreated` | payment | `{intentId, orderNo, provider, expectedAmount, expiresAt}` | (审计) | — | intentId / orderNo |
| E10 | `PaymentSettled` | payment | `{orderNo, paidAmount}` | **commerce**（置 paid） | OrderFulfilled | orderNo |
| E11 | `PaymentIntentExpired` | payment | `{intentId, orderNo}` | **commerce**（placed→expired, 释放 δ 槽） | — | intentId |
| E12 | `PaymentAmountMismatched` | payment | `{intentId, expected, paid, kind∈{underpay, overpay, wrong_slot}}` | **operator**（邮件人工·告警） | (系统外·不自动退补) | intentId |
| E13 | `PayoutRequested` | payment | `{payoutNo, toAddress, amount}` | (审计·poll worker 据 state 拾取) | — | payoutNo |
| E14 | `PayoutBroadcast` | payment | `{payoutNo, txHash}` | (审计·poll worker 据 txHash 续查) | — | payoutNo (anchor txHash) |
| E15 | `PayoutConfirmed` | payment | `{payoutNo, txHash, confirmations}` | (财务核账) | hot_wallet debit-once | payoutNo |
| E16 | `PayoutFailed` | payment | `{payoutNo, reason}` | **operator**（告警·不 debit） | — | payoutNo |
| E17 | `PayoutFrozen` | payment | `{payoutNo, reason∈{address_flagged, no_confirm_ttl}}` | **operator**（处置：cancel 或重发新 payoutNo·不 debit） | — | payoutNo |
| E18 | `AssetGranted` | entitlement | `{entitlementId, accountId, assetRef}` | (读模型 /me/library) | — | (account_id, kind=asset, ref) |
| E19 | `AssetAccessIssued` | entitlement | `{accountId, assetRef, issuedAt}` | (审计 /me/downloads) | — | (本次下载 trace·非 re-grant) |
| E20 | `ForgeRequested` | nailforge | `{forge_id, account_id, brief_hash}` | (读模型/审计) | — | forge_id |
| E21 | `ForgeCompleted` | nailforge | `{forgeId, accountId, skillId}` | gateway 读模型 | — | forge_id |
| E22 | `ForgeFailed` | nailforge | `{forgeId, accountId, failReason, failedStep?}` | 读模型/告警 | — | forge_id |
| E23 | `SkillForged` | nailforge | `{skill_id, account_id, forge_job_id, manifest, artifact_ref, doc_status, bundle_state}` | gateway 读模型 | — | skill_id |
| E24 | `SkillPublished` | nailforge | `{skillId, accountId, listPrice, listCurrency, artifactRef}` | **commerce(P2)** + **discovery(P2)** | (P2) Product(kind=file) / SkillIndexed | skill_id |
| E25 | `SkillUnpublished` | nailforge | `{skillId, accountId}` | **commerce(P2)** + **discovery(P2)** | (P2) delist / retire；**不撤已售 asset 权益** | skill_id |
| E26 | `DeliverableUpgraded` | nailforge | `{skill_id, account_id, artifact_ref, doc_status, bundle_state}` | (读模型刷新 doc_status chip·审计) | — | (skill_id, bundle_state) |
| E27 | `BackfillExhausted` | nailforge | `{skill_id, account_id, artifact_ref, attempts}` | **operator**（告警面） | — | skill_id |

> **6/10 登记（G-63 收口）**：E26/E27 新登记、E23 扩 `doc_status/bundle_state`（SYSTEM_DESIGN 水域裁决）；E20 `specHash→brief_hash`（`spec_hash` 废弃，见 `FORGE_DOMAIN_RESOLUTION.md` R6）。逐事件载荷权威 schema 见 `eng_spec/event_wire_spec.md` §5。
> **`OrderFulfilled.kind` 双出口映射**：Order 聚合的 `kind ∈ {credits_pack, nail_pack}`（商品类型）；事件载荷的 `kind ∈ {credits, file}`（履约出口）。commerce `fulfill()` 做映射：`credits_pack→credits`、`nail_pack→file`。✅ 已收口（F-06/F-11，6/10）：D7 全站唯一形态**不含 `credits` 字段**——credits 由 account 消费侧按 `floor(amount_rmb×100/d)` 算（PRICING §1 折扣档），权威登记于 `eng_spec/event_wire_spec.md` §5.2；`ddd/diagrams/event_flow.mmd` 已刷新，trade_flow（pre-v0.2）旧形态 `{kind=credits_pack, credits}` 作废待回写（G-60）。

### 2.2 v0.2 已 descoped 事件 (仅记录·不实现)

| 事件 | L2 出处 | descope 依据 |
|---|---|---|
| `CourseGranted` / `SubscriptionGranted` | event_flow.mmd / design_doc §saga | v0.2(2) 课程移出系统 |
| `SubscriptionExpired` | delta_v3 §9 / ddd_contract_delta_v3 | v0.2(2) entitlement 仅 asset |
| `RefundRequested` / `Refunded` / `RefundFailed` | delta_v3 §10 / seq_refund.mmd | v0.2(3) 退款移出系统 |
| `IntentSubmitted` / `RecommendationsGenerated` / `SkillIndexed` | delta_v2 §3 | Discovery 后置 P2 |

---

## 3. Saga 目录 (履约/锻造/文件购买/payout)

### 3.1 SAGA 充值/履约 (Recharge & Fulfilment) · v0.2 活跃

```
OrderPlaced → PaymentIntentCreated → (用户支付) → PaymentSettled → OrderFulfilled → WalletCredited
```
- **链路**：`commerce.place()` → `commerce → payment.CreateIntent`(sync) → 用户经 V免签/BTCPay 支付 → payment webhook 验签 + 精确金额匹配 → `payment.settle() ⇒ PaymentSettled` → commerce `markPaid()`(paid-once) → `OrderFulfilled{kind=credits}` → account `Wallet.Credit(credits, ref_no=order_no)`（按折扣档 `floor(N×100/d)` 入 fen-credit，d 由充值额 N 定）。
- **不变量**：paid-once（order_no）；no_silent_fulfill（未 settled 不 fulfill）；幂等 by (account_id, ref_no)。
- **失败/异常**：TTL → `PaymentIntentExpired` → commerce `expire()`(释放 δ 槽)；金额不符 → `PaymentAmountMismatched` → quarantine + 邮件人工（不进 commerce）。

### 3.2 SAGA 锻造 (Forge) · v0.2 活跃

```
ForgeRequested → [token 闸] → CreditsReserved → (DeepSeek pipeline) → CreditsCommitted → ForgeCompleted + SkillForged
                                                  └─失败─→ CreditsReleased → ForgeFailed
```
- **链路**：`nailforge.POST /v1/forge` → token 成本闸（超闸→rejected，永不进 forging）→ `free_forge_quota>0` ? **首免路径** `reserve_free` : **付费路径** `reserve(500c)` → forging → DeepSeek `parse→generate→validate→package` → 成功 `commit`/`commit_free`，失败 `release`/`release_free`。
- **不变量**：reserve/commit/release 两阶段（失败不白扣）；**ErrResNotHeld 终态守卫**（late-commit-after-release 永不复扣）；**first_forge_free**（成功才消耗额度，失败 release_free 复原）；token_cost_gate（护毛利）。
- **TTL link（GAP-T 闭合）**：worker 崩溃 → account TTL sweep `release` → `CreditsReleased{cause=ttl_sweep}` → nailforge 消费 → `ForgeJob forging→failed(ttl_release)`（幂等 by reservationId）+ 复合终态守卫（慢锻造迟到 commit → ErrResNotHeld）。

### 3.3 SAGA 文件购买 (File Purchase · 直链) · v0.2 活跃

```
OrderPlaced(nail_pack) → PaymentIntentCreated → PaymentSettled → OrderFulfilled{kind=file} → AssetGranted → (惰性) AssetAccessIssued
```
- **链路**：买家点 ¥5000 商品页/分享链下单（**无意图推荐**）→ 复用 §3.1 收款轨 → `OrderFulfilled{kind=file, asset_ref}` → entitlement `grant(kind=asset)`（永久权益）⇒ `AssetGranted` → 惰性下载：`GET /v1/assets/:asset_ref/download`(jwt+entitlement) → 验权益 → `ObjectStorePort.SignGetURL(10m)` ⇒ `AssetAccessIssued`。
- **下载 race（ADR-013）三态**：active 权益 → 签 URL；paid file order 但 grant 在途 → **202 DownloadPending + Retry-After**；从未购买 → **403 AssetNotEntitled**。
- **IP 边界硬规则**：交付内容 = **认知原子论 md 文档集**（数份 .md）；`theory_formal/` 与 `warehouse/` **均绝不入包**（entitlement 交付前二次断言，双前缀均拒）。<!-- ✅站主澄清 2026-06-11: 包内容物=认知原子论 md 文档集 -->
- **owner-vs-buyer 双路独立**：buyer 凭 asset 权益（entitlement）/ owner 凭 `skills.account_id` 所有权（nailforge）；签同一 blob，**禁合并禁互相回退**，均不随 unpublish 撤销。
- **v0.2 收缩**：仅 nail_pack 单一固定商品（seed 注入），无任意 skill 上架、无 Discovery 推荐入口。

### 3.4 SAGA Payout (USDT 对外代付) · P1

```
PayoutRequested → PayoutBroadcast{txHash} → PayoutConfirmed{txHash, confirmations}
              ├─ 余额不足/地址风控 → PayoutFailed / PayoutFrozen (不 debit)
              └─ 广播失败超退避 → PayoutFailed / poll TTL 无确认 → PayoutFrozen
```
- **链路**：`operator/self POST /v1/payout` → requested → preflight(余额+地址) → signing → `PayoutProvider`(TRON) 签+广播 → broadcast → **poll worker** 轮询确认 → confirmed（★唯一 debit 点）。
- **不变量**：`payout_no_debit_before_confirm`（热钱包只在 confirmed 落账一次，`hot_wallet_ledger UNIQUE(ref_no)` 兜底）；payoutNo 幂等；txHash 链上锚（worker 重启不重广播）；frozen 非死路（operator 可解到 failed 或重发新 payoutNo）。
- **v0.2 收缩**：~~USDT 退款复用 payout 轨~~（L2 delta_v3 有，v0.2 退款移出系统 → 不建 RefundRequest）。

### 3.5 SAGA 意图推荐→文件购买 (Discovery) · 后置 P2 (不实现·仅记录)

```
IntentSubmitted → recommend(memory recall + WM rerank) → RecommendationsGenerated → (买家选) → §3.3 文件购买
```
- L2 delta_v2 §5 设计完整（RecallPort + RerankPort ACL + fail-closed RecommendationUnavailable），但 **v0.2 后置 P2**，首发不部署 discovery 服务。

---

## 4. ACL 端口清单 (External Ports · anticorruption_layer)

> 所有外部系统在 ACL 端口后；各服务 domain 层**不 import 任何外部 SDK**；适配器在 `<svc>/infra`。import-boundary 由 CI lint 强制（残留：当前 design-level，见审计 F-12）。

| 端口 | 归属服务 | 外部系统 | 关键方法 / 协议 | 状态 |
|---|---|---|---|---|
| `Provider`（WeChatProvider adapter） | payment | V免签 / WeChat collect | `CreateIntent` / `VerifyCallback`；`md5(payId+param+type+price+reallyPrice+key)` + 返回字面量 `success`；金额辨单（金额即键） | P0 |
| `Provider`（BTCPayProvider adapter） | payment | BTCPay USDt / TRON | `CreateIntent` / `VerifyCallback`；`HMAC-SHA256` over **raw bytes** + 定时安全比较；只认 `InvoiceSettled` | P0 |
| `PayoutProvider`（TronPayoutAdapter） | payment | TRON network | `Sign` / `Submit` / `GetConfirmations` / `Rebroadcast`；确认前不 debit | **P1** |
| `WeChatProvider` | account | WeChat OAuth | `Exchange(code) → {openid, unionId}` → Identity | P1 |
| `NonceStore` | account | Redis / DB | `Issue` / `ConsumeOnce`（钱包签名登录单次防重放） | P0 |
| `ArtifactStorePort` | nailforge | Object Store(MinIO/S3) | `PutObject(bytes) → artifact_ref`（package 步写产物） | P0 |
| `ObjectStorePort` | entitlement | Object Store(MinIO/S3) | `SignGetURL(ref, ttl=10m)`（buyer 下载签 URL，**共享 Forge.artifactRef 同一 blob**） | P0 |
| `LLMForgePort` | nailforge | DeepSeek | `ParseIntent / GenerateArtifact / Validate` + token 预估闸（步集/语义：五域已裁决见 FORGE_DOMAIN_RESOLUTION R1/R6，旧四步 parse/generate/validate/package 废弃映射 wind/fire/earth/water） | P0 |
| `RecallPort` | ~~discovery~~ | Memory System | `Embed` / `Recall(topK) → CandidateSkill`（向量召回初筛） | **后置 P2** |
| `RerankPort` | ~~discovery~~ | World-Model | `Rerank(cands, intent) → RelevanceScore + reason`（精排+理由） | **后置 P2** |

> **可用性单点**：V免签监控端 App 需常驻（手机/模拟器盯收款码），是 payment 收款的可用性单点 → 心跳 `vmq_monitor_down`（page 级，复用 watchdog 模式）。

---

## 5. Gateway Published-Language 契约 (REST + JWT)

> gateway = 对外唯一入口的无状态 BFF；对所有下游发布 published_language（REST + JWT）。完整端点见 `services/gateway/tech_design.md §2`。

### 5.1 鉴权契约
- **三 provider 登录**（独立账号/密码 argon2 · 钱包签名 SIWE/TronLink nonce 单次 · 微信 OAuth）→ **account 服务统一颁发自有 JWT**。
- **gateway 职责 = 校验，不颁发**：校验 access token → 注入 `X-Account-Id`(=`claims.sub`) → 下游信任；先 strip 客户端传入的同名头（防伪造）。
- **承重不变式**：`no_path_level_account_id`（/me/* 主体永取自 JWT sub）· `header_trust_boundary`（X-Account-Id 只能 gateway 注入）· `stateless` · `owner_vs_buyer_independent`。
- ⚠️ **JWT 颁发归属冲突**：L1 ARCHITECTURE §3 表「gateway 颁发/校验 JWT」+ §9 表「gateway 颁 JWT」 vs L2 api_spec §1.1 + TECH_DESIGN §3.2「account 颁发 / gateway 校验」。**L3 gateway 裁决：account 颁发 + gateway 校验**（与 L2/TECH_DESIGN 一致）。需统一（建议回写 L1 ARCHITECTURE §3，见审计 F-05）。JWT 验签算法/密钥分发 = TBD。

### 5.2 对外路由分类
| 类 | 前缀 | 性质 |
|---|---|---|
| 直透代理 | `/v1/**` | JWT 闸 + 注入 X-Account-Id + 路由 + 限流，不改 body |
| BFF 聚合/代理 | `/me/**` | gateway 拼装多下游读模型 + owner 命令代理（主体取自 JWT sub） |
| 不经 gateway | `/internal/**` | 服务间 mTLS / 网络策略 |
| webhook 专路 | `/webhooks/wechat`, `/webhooks/usdt` | webhook-sig，front-proxy→gateway raw 反代→payment（不解析/不重写 body 与 query；✅已裁决 SECURITY_DESIGN S4） |
| **后置 P2** | `/v1/intents`, `/v1/discover`, `/me/recommendations` | Discovery，v0.2 首发不注册或返 `{unavailable:true}` |

### 5.3 `/me/*` 读模型（BFF 契约 · frontend_eng_spec 直接消费）
`/me/dashboard` · `/me/wallet(+/ledger)` · `/me/skills(+/:id)(+/:id/download owner 路径)` · `/me/forge-jobs(+/:id)` · `/me/orders(+/:order_no)` · `/me/library`(仅 kind=asset) · `/me/downloads` · `/me/profile(+/identities)` · ~~`/me/recommendations`~~(P2)。读模型 DTO 名沿用下游 DDD 名；下游某片不可用 → 该片降级（不阻塞整页）。

---

## 6. 不变量与命名权威 (跨三层逐字一致基线)

> 以下是跨 L1/L2/L3 必须**逐字一致**的承重不变量、金额/精度、事件/ID 命名。任何层偏离即 finding（见 `_CONSISTENCY_AUDIT.md`）。

| 类别 | 权威值（逐字） | 跨层一致性 |
|---|---|---|
| USDT 汇率 | 固定 **1 USDT = 6 元**（常量，无报价服务） | L1/L2/L3 一致 ✅ |
| δ 精度 | `base = round(rmb/6, 6dp)`；`δ ∈ 0.000001..0.000999`；`expected = base + δ` | L1/L2/L3 一致 ✅ |
| 金额即键 | `amount_as_key`：同价单靠唯一 δ 区分；webhook/链上凭金额精确匹配定位 invoice | 一致 ✅ |
| 尾数不复用 | `tail_no_reuse`：`EXCLUDE locked_amount WHERE state='held'`；池满 `ErrAmountSlotExhausted`(503) | 一致 ✅ |
| 两阶段钱包 | `reserve / commit / release` + `ErrResNotHeld` 终态守卫（late-commit-after-release） | 一致 ✅ |
| 首免 | `free_forge_quota` + `reserve_free/commit_free/release_free`（成功才消耗，失败复原） | ⚠️ api_spec/migration_plan 已补（6/10）；ddd/ 层回写仍欠（B5 批次，GAP-FFQ，见审计 F-01） |
| paid-once | Order `placed→paid` 一次（order_no） | 一致 ✅ |
| asset 永久 | `kind=asset ⇒ validity=NULL`；不随 unpublish 撤销 | L1/L3 一致；⚠️ L2 还有 course/subscription（F-03/F-04） |
| owner-vs-buyer 独立 | owner 凭 skills.account_id / buyer 凭 asset 权益，两路独立禁合并 | 一致 ✅ |
| outbox | save aggregate + INSERT outbox 同一 tx + relay → NATS | 一致 ✅ |
| 错误码 | `ErrInsufficient / ErrUnknownRes / ErrResNotHeld / ErrAmountSlotExhausted / ErrAmountMismatch / SignatureInvalid / IdentityConflict / NonceReplay / AssetNotEntitled / DownloadPending / ErrInsufficientHotWallet / AddressFlagged` | 一致 ✅（首免 `ErrNoFreeQuota` 仅 L3，F-01） |
| 事件命名 | **PascalCase**（`PaymentSettled` 等）+ NATS subject 确定性映射 `<owner_svc>.evt.<snake_case(EventType)>` | ✅ 已收口（F-07，6/10）：权威登记于 `eng_spec/event_wire_spec.md` §0.2（D1）；deployment_topology/context_map_v2 的 dotted 旧形废弃待刷图 |
| 商品 kind | v0.2 **`{credits_pack, nail_pack}`** | ⚠️ L2 = `{credits_pack, course, subscription, file}`（F-02） |

---

> **本文档与审计配套**：所有 ⚠️ 标记的跨层漂移在 `services/_CONSISTENCY_AUDIT.md` 中以 file:line 取证 + 权威方 + 严重度 + 回写建议详列。
> **诚实声明**：本 context_map 以 v0.2 为权威重绘，但 L2（design_doc/eng_spec）+ `diagrams/deployment_topology.mmd` 仍是 pre-v0.2 的 7 服务/含课程退款版本；二者的源漂移是当前最大残留，需按审计回写清单收口。
