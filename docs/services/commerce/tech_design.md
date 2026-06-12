---
# windborne · commerce 服务 · 自包含技术方案（一服务一文档）
# Forged with NailForge design_doc_forge.S0.2-E0-A0-L1 (a1→a10; 3×3 矩阵 collapse 成单服务自包含文档)
# kernel = 领域聚合/不变量（Product + Order） · engineering = API/schema/事件/ACL · runtime = 部署/sweep worker/可观测
service: commerce
port: 8082
db: commerce_db
forge:
  organ_nail: design_doc_forge.S0.2-E0-A0-L1
  flow: "a1 kernel.construct → a2 kernel.product → a3 kernel.appearance → a4 eng.construct → a5 eng.product → a6 eng.appearance → a7 runtime.construct → a8 runtime.product → a9 audit(禁伪) → a10 contract"
  matrix_note: "3×3 矩阵（construction×engineering×runtime × kernel/product/appearance）压缩进本服务文档的 §1..§7；FM-DD-02 已知 gap（v0.1 缺 runtime.appearance）在 §7 用可观测+测试覆盖近似补全"
  bounded_contexts: [Product, Order]
envelope:
  producer: claude-opus-4-8[1m]
  produced_at: "2026-06-09T00:00:00Z"
  confidence: 0.82
  audience: [backend_engineer_implementing_commerce, tech_lead_reviewing_order_path, ops_on_call]
authority_chain:
  - "L1 最高优先: ARCHITECTURE.md §0 v0.2 范畴收缩（首发 6 服务 / 无任意 skill 市场 / Discovery 后置 P2 / 课程移出 / 退款移出 / USDT 固定 1:6）"
  - "业务计算: BUSINESS_LOGIC.md §2 + PRICING_AND_BILLING.md §0/§1/§5（充值折扣 600→8折 / 1000→6.5折 · ¥5000 文件包 · fen-credit）"
  - "L2 切片: ddd/{design_doc.md(v1) §1/§4/§5, design_doc_delta_v2.md §2.2/§5(file purchase), design_doc_delta_v3.md §9(unpublish cascade)/§10(ordering)}"
  - "L2 工程: eng_spec/{api_spec.md §2(commerce 端点), migration_plan.md §2(products/orders) + §7(约束/索引/幂等)}"
  - "事件流: ddd/diagrams/{event_flow.mmd, trade_flow.mmd, event_flow_v3.mmd}"
invariants_locked:  # 不改名（任务强约束 · 逐字抄 design_doc/delta）
  - order_paid_once          # Order 一旦 paid 不可再 paid（幂等 mark-paid）
  - outbox                   # save aggregate + INSERT outbox 同一 tx
  - reference_by_id_only     # Order 持 product_id + snapshot，不持跨聚合实体
  - product_snapshot_frozen  # 下单时冻结 ProductSnapshot，价格/grant_spec 后改不影响在途单
  - no_silent_fulfill        # 未 settled 不 fulfill；mismatch 由 payment quarantine，不入 commerce
scope_lock_v0_2:  # 强约束：首发只两类商品；无任意 skill 市场；Discovery 后置
  product_kinds: [credits_pack, nail_pack]   # nail_pack = ¥5000 固定单品（v0.2 文件包）；无任意 file/catalog
  no_browse_market: true                      # 入口=直链商品页/分享链，无意图推荐
  discovery: deferred_P2
  courses: out_of_system
  refunds: out_of_system
---

# windborne · commerce 服务技术方案（自包含）

> 本文档是 commerce 一个服务的全部技术方案，自包含、不依赖读者翻阅其它 L2 文档即可实现。
> 锻造自 NailForge `design_doc_forge.S0.2`，按 a1→a10 跑；3×3 矩阵（construction × engineering × runtime）×（kernel/product/appearance）压缩进 §1..§7。
> **冲突裁决**：以 L1 `ARCHITECTURE.md §0 v0.2` + 业务为准，不臆造。诚实标 partial/TBD。
> 逻辑图后续由 `technical_diagram_forge` 出；§6 内联 mermaid（下单 + 履约 saga）。

---

## 0. 职责边界（construction.kernel / construction.product · a1+a2）

### 0.1 一句话职责
commerce 是 windborne 的**商品目录 + 订单履约编排核心**：持有**两类商品**（`credits_pack` 充值商品、`nail_pack` ¥5000 文件包）与 **paid-once 订单聚合**；用 `Order` 状态机把「下单 → 待支付 → 已付 → 已履约」串起来，把「钱到账（PaymentSettled）」翻译成「履约出口（充值钱包 / 授予 asset 权益）」，全程**事件驱动、跨服务最终一致**。commerce **不碰钱、不持权益**——它只**编排**。

### 0.2 IN（commerce 做）
- **Product**：商品聚合（root）。首发**仅两类**：
  - `credits_pack` —— 充值商品。`grant_spec = {amount_rmb}`（✅已裁决 O7：原 `grant` 列因 PostgreSQL 保留字全站改名 `grant_spec`，指针 ops_and_deploy.md §7.3）；折扣档由 PRICING §1 决定（`N<600` 原价 / `600≤N<1000` 8折 / `N≥1000` 6.5折），**折扣换算与 fen-credit 落账在 account 服务**，commerce 只持商品定义与下单金额。首发折扣档样例 `600` / `1000`（PRICING §1 表）。
  - `nail_pack` —— **¥5000 固定单品**（v0.2 文件包，内容物=**认知原子论 md 文档集**（数份 .md）；`warehouse/` nail 文件与 `theory_formal/` 均不入包<!-- ✅站主澄清 2026-06-11: 包内容物=认知原子论 md 文档集 -->）。`grant_spec = {asset_ref}`；`asset_ref` 指向对象存储里的成套包 blob（与 entitlement/forge 共享 blob，零额外存储）。**固定单品、固定价、不可变**。
- **Order**：订单聚合（root）。`paid-once`；状态机 `placed → paid → fulfilled`，加 `placed → expired`（消费 `PaymentIntentExpired`，释放金额槽）。
  - `place()`：下单即冻结 `ProductSnapshot`（价格 + kind + grant_spec 快照），保证商品后改不影响在途单。
  - `markPaid()`：消费 `PaymentSettled` 置 `paid`，**paid-once 幂等**（重复投递 = no-op 返回既有事实）。
  - `fulfill()`：置 `fulfilled` 并发 `OrderFulfilled{kind ∈ credits|file}`，区分两条履约出口。
- **下单同步建收款意图**：`place()` 后**同步 REST** 调 payment `POST /internal/intents`（customer_supplier 上游 = commerce），拿回 `pay_info`（微信收款单 / USDT expected+δ+二维码）回给前端。
- **outbox**：save Order + INSERT outbox 同一 tx，relay 转发 NATS（解决 dual-write）。

### 0.3 OUT（commerce 不做 · 边界硬线）
| 不做 | 归属 | 依据 |
|---|---|---|
| 充值折扣换算 / fen-credit 落账 / credits 钱包 | **account 服务**（消费 `OrderFulfilled{kind=credits}`） | PRICING §1/§2；ARCHITECTURE §2「钱包就是充值体系」 |
| 收款意图状态机 / 金额对账 / 验签 / settle | **payment 服务** | api_spec §3；payment 服务方案 |
| 折扣/汇率/报价 | **不存在**（折扣是 account 落账逻辑；USDT 固定 1:6 由 payment 常量） | ARCHITECTURE §0 v0.2(4)；PRICING §0 |
| 授予 asset 权益 / 签名下载 URL / 打包脚本 | **entitlement 服务**（消费 `OrderFulfilled{kind=file}`→`AssetGranted`） | api_spec §4；PRICING §5 |
| **任意 skill 市场 / catalog 搜索 / 多卖家 / showcase** | **不做**（v0.2 强约束） | ARCHITECTURE §0 OUT；BUSINESS_LOGIC §0 |
| **意图推荐 / Discovery / SkillIndex** | **Discovery 服务（后置 P2）** | ARCHITECTURE §0 v0.2(1)；BUSINESS_LOGIC §6 |
| **退款 / Refund 聚合 / 退款端点** | **移出系统**（退款走邮件人工） | ARCHITECTURE §0 v0.2(3)；BUSINESS_LOGIC §6 |
| **课程商品 `kind=course`/`subscription`** | **移出系统**（第三方平台） | ARCHITECTURE §0 v0.2(2)；PRICING §0 |
| forge 锻造 / Skill 持有 / publish | **nailforge 服务** | api_spec §5 |

> ⚠️ **v0.2 与 L2 schema 的冲突裁决（以 L1 为准）**：L2 `migration_plan.md §2.1` 的 `products.kind` CHECK 含 `'credits_pack','course','subscription','file'` 四值，且 L2 delta_v2 把「卖任意 forged Skill 为 `Product(kind=file)`」设为通用能力（配合 Discovery 意图推荐）。但 **ARCHITECTURE §0 v0.2 明确：首发无任意 skill 市场、Discovery 后置 P2、课程移出系统**，BUSINESS_LOGIC §6 进一步锁「首发只卖 1 个固定 ¥5000 商品」。故本服务方案 **v0.2 落地**：
> - `course` / `subscription` 两值**不进首发 CHECK**（课程外置）；
> - 通用 `file`（任意 forged skill 上架）**收缩为单一固定 `nail_pack`**——首发不开 `POST /products`、不消费 `SkillPublished` 建商品、不做 catalog；`nail_pack` 由**部署期 seed** 写入（见 §7.4）。
> - L2 的 `kind=file` / `SkillPublished→Product` / Discovery 推荐链在本服务视为 **被 v0.2 收缩为「单一 nail_pack 直链」**，仅作历史 trace 记录于 §9；`expand` 路径保留（§3.4），P2 解锁 Discovery 时可平滑放开 CHECK。

### 0.4 与上下游的关系（construction.product）
```
buyer ──REST(jwt)──▶ commerce.PlaceOrder(product_id)         # 直链商品页/分享链下单（无意图推荐）
commerce ──REST sync──▶ payment.CreateIntent(order_no,...)   # 下单即建收款意图（customer_supplier，commerce=上游）
commerce ──OrderPlaced──▶ NATS                               # 下单事实外溢（审计/读模型）
payment ──PaymentSettled{order_no}──▶ NATS ──▶ commerce.markPaid   # 钱到账 → 置 paid → fulfill
payment ──PaymentIntentExpired{intent_id}──▶ NATS ──▶ commerce      # 超时 → placed→expired，释放金额槽（间接）
commerce ──OrderFulfilled{kind=credits}──▶ NATS ──▶ account（钱包 Credit 加 credits）
commerce ──OrderFulfilled{kind=file}──▶ NATS ──▶ entitlement（grant kind=asset → AssetGranted）
```
- 上游 **customer_supplier（同步）**：commerce → payment（建意图）。
- 下游 **published_language（异步）**：`OrderPlaced` / `OrderFulfilled` 经 outbox→NATS 外溢，下游幂等消费。
- commerce **自身无外部系统依赖**（无微信/USDT/TRON/对象存储 SDK）；所有外部交互折进 payment / entitlement 后。

---

## 1. 领域模型 —— Product + Order（kernel · construction.kernel · a1）

> 内容面 **construction × kernel** = 核心对象 + 法则。commerce 持有**两个聚合根**：`Product`（商品定义）与 `Order`（订单履约）。两者同库（commerce_db）但**一聚合一事务**，互相只**by-id 引用**（Order 持 `product_id` + 冻结 snapshot，不持 Product 实体）。来源：design_doc.md §5（Product/Order 实体表）+ delta_v2 §2.2 + delta_v3 §9。

### 1.1 Product 聚合（root · supporting）

| 字段 | 类型 | 法则 / 不变量 |
|---|---|---|
| `id` | `ProductId`(uuid_v7) | 主键；时间有序 |
| `kind` | enum `{credits_pack, nail_pack}` | **v0.2 仅两值**（收缩自 L2 四值，见 §0.3） |
| `price` | `Money`(amount + currency∈{CNY,USDT}) | `credits_pack`：充值面额（如 ¥600/¥1000）；`nail_pack`：**固定 ¥5000** |
| `grant_spec` | `jsonb` | `credits_pack ⇒ {amount_rmb:N}`；`nail_pack ⇒ {asset_ref}`（✅已裁决 O7：原名 `grant`，PostgreSQL 保留字改名，DDL/DTO/L3 全站同步） |
| `asset_ref` | `text?`(`AssetRef` VO) | **INV `kind=nail_pack ⇒ asset_ref 非空`**（DB CHECK `ck_file_has_asset`）；指向对象存储成套包 blob（认知原子论 md 文档集） |
| `purchasable` | `bool` | 是否可下单；首发恒 true（无 unpublish cascade，见 §0.3 收缩） |

**Product 不变量（INV）**
1. **`kind ∈ {credits_pack, nail_pack}`** —— 无 course/subscription/任意 file（v0.2）。
2. **`kind=nail_pack ⇒ asset_ref 非空`** —— 文件包必有交付 blob 句柄（DB `ck_file_has_asset`）。
3. **`nail_pack` 固定单品** —— 首发只有**一行** nail_pack 商品，价 ¥5000，由 seed 注入；无运行时创建端点（§7.4）。
4. **`isPurchasable()`** —— 下单前置：`purchasable=true` 否则 `ProductDelisted`。

**Product 行为方法（无 public setter）**
- `isPurchasable() bool`
- `snapshotForOrder() ProductSnapshot` —— 产出冻结快照（price + kind + grant_spec + asset_ref）供 `Order.place()`。
- ~~`fromSkill(SkillPublished)`~~ —— **v0.2 不实现**（L2 delta_v2 §2.2 的「SkillPublished→Product(kind=file)」随 Discovery 后置；§9 trace）。

### 1.2 Order 聚合（root · supporting）—— paid-once 状态机

| 字段 | 类型 | 法则 / 不变量 |
|---|---|---|
| `order_no` | `OrderNo`(业务键, text) | 主键；非空唯一；幂等锚点 |
| `account_id` | `AccountId`(uuid) | by-id 跨服务引用（无跨库 FK） |
| `product_id` | `ProductId`(uuid) | by-id 引用同库 Product（聚合边界故 FK 省略） |
| `kind` | enum `{credits_pack, nail_pack}` | 下单时从 Product 拷贝（snapshot 的一部分） |
| `status` | enum `{placed, paid, fulfilled, expired}` | 状态机见下 |
| `amount` + `currency` | `Money` | 下单冻结金额（= snapshot.price） |
| `snapshot` | `jsonb`(`ProductSnapshot` VO) | **冻结**：下单瞬间的 price+kind+grant_spec+asset_ref；商品后改不回溯 |

**Order 状态机（INV `order_paid_once`）**
```
            place()                  PaymentSettled            OrderFulfilled
   (∅) ──────────────▶ placed ──────────────────▶ paid ──────────────────▶ fulfilled   (terminal 成功)
                          │
                          │ PaymentIntentExpired（消费）
                          ▼
                       expired   (terminal 失败 · 释放金额槽)
```
- **`placed → paid`** 只能发生一次（paid-once）：重复 `markPaid()`（NATS 重投 `PaymentSettled`）→ **no-op 返回既有事实**，不二次置位、不二次 fulfill。
- **`placed → expired`** 由 `PaymentIntentExpired` 触发；`expired` 终态，释放该单占用的 USDT 金额槽（payment 侧 amount_lock，commerce 侧仅置状态，slot 释放是 payment 行为，commerce 通过事件协同）。
- **`paid → fulfilled`** 紧随 `markPaid()`（同 tx 内 record `OrderFulfilled` 入 outbox，或 paid 后由本服务 saga 步进；见 §6）。
- **终态后拒绝逆转**：`paid`/`fulfilled`/`expired` 后任何 `markPaid`/`expire` 投递都是幂等 no-op（terminal-state guard，对齐 delta_v3 §2 的「terminal 守卫」精神，移植到 Order）。

**Order 行为方法（无 public setter，语义方法）**
- `place(product Product, account AccountId) (OrderPlaced, error)` —— 校验 `product.isPurchasable()`；冻结 snapshot；emit `OrderPlaced{order_no, account_id, kind, amount}`。
- `markPaid(paidAmount Money) (paidEvt, error)` —— 守卫：仅 `placed` 可迁移；非 `placed` → no-op；置 `paid`。
- `fulfill() (OrderFulfilled, error)` —— 守卫：仅 `paid` 可迁移；按 `kind` 出 `OrderFulfilled{kind=credits|file, ...}`（§4.2）。
- `expire() (OrderExpired?, error)` —— 守卫：仅 `placed` 可迁移；置 `expired`。
- `PullEvents() []any` —— 取出未提交事件供 Save→outbox。

### 1.3 值对象（VO · 不可变 · equals-by-value · ctor 校验）

| VO | 归属 | 法则 |
|---|---|---|
| `OrderNo` | Order | 业务键；ctor 非空 / 唯一；幂等去重锚点（design_doc §5） |
| `ProductId` | Product | uuid_v7；equals-by-value |
| `AccountId` | cross | uuid；by-id 跨服务引用 |
| `Money` | cross(Payment/Commerce) | `amount`（decimal, 不用 float）+ `currency∈{CNY,USDT}`；ctor 校验；`equals` 按值（design_doc §5 ADR-003，杀 primitive obsession） |
| `AssetRef` | Commerce/Entitlement（blob 归 Forge） | 对象存储 key；`== Forge.ArtifactRef`（共享 blob）；ctor 非空（delta_v2 §4） |
| `ProductSnapshot` | Order | **冻结快照** VO：`{kind, price, currency, grant_spec, asset_ref}`；下单时凝固，不可变（INV `product_snapshot_frozen`） |

### 1.4 承重不变量汇总（本服务的「核」）
1. **`order_paid_once`** —— 一旦 `paid` 不可再 `paid`；重投幂等 no-op。**最关键的财务安全不变量**（防双重履约 = 双重加 credits / 双重授权）。
2. **`product_snapshot_frozen`** —— 下单冻结 snapshot；¥5000 改价 / credits_pack 调档不影响在途单。
3. **`reference_by_id_only`** —— Order 持 `product_id` + snapshot，绝不持 Product 实体（聚合边界，design_doc §6 反模式 Entity References = 0）。
4. **`no_silent_fulfill`** —— 未收到 `PaymentSettled` 绝不 fulfill；金额不符由 payment quarantine（不进 commerce）。
5. **`outbox`** —— 状态变更 + 事件入 outbox 同一 tx，relay 转发 NATS。

---

## 2. API 端点表（engineering · engineering.product · a5）

> 内容面 **engineering × product** = API 调用链。来源：`api_spec.md §2`（commerce BC，逐字切片）+ §0 约定。
> Auth 等级：`public`（无 JWT，商品页直链可读）/ `jwt`（需 access token）/ `jwt+owner`（且 owner = `resource.account_id == X-Account-Id`）/ `internal`（服务间，不经 gateway，`X-Internal-Token == env INTERNAL_TOKEN` + internal 网络隔离，v0.2 无 mTLS——✅已裁决，原「mTLS/网络策略」话术作废，指针 SECURITY_DESIGN S3/S4）。
> 所有 `/v1/**` 经 gateway，gateway 校验 JWT 注入 `X-Account-Id`，下游信任（gateway 服务方案 §1.4）。错误体统一 `{ "error": { "code", "message", "detail" } }`。

### 2.1 对外 + 内部端点

| Method | Path | Auth | Idempotency-Key | tx（写边界） | Error codes | Req → Resp |
|---|---|---|---|---|---|---|
| GET | `/v1/products/:id` | public | n/a (read) | none | `ErrNotFound`, `ProductDelisted` | → `200 Product{id, kind, price, currency, asset_ref?, grant_spec, purchasable}` |
| POST | `/v1/orders` | jwt | `header:Idempotency-Key` + `body:product_id` → `orders UNIQUE(order_no)` | `read_committed / single_aggregate`（Order；emit `OrderPlaced`） | `ProductDelisted`, `ErrAmountSlotExhausted`, `ProviderUnavailable`(503), `ValidationError` | `{product_id, provider}` → `201 Order{order_no, status:"placed", amount, currency, pay_info}` |
| GET | `/v1/orders/:order_no` | jwt+owner | n/a (read) | none | `ErrNotFound` | → `200 Order{order_no, status, amount, currency, snapshot, pay_info?}`（`status=placed` 时含 `pay_info` 透传 ✅已裁决 B3，见下注） |
| POST | `/internal/orders/:order_no/mark-paid` | internal（`PaymentSettled` consumer） | `body:order_no`（**paid-once**） | `read_committed / single_aggregate`（Order） | （重投幂等 no-op） | `{paid_amount}` → `200 Order{status:"paid"}` |
| GET | `/internal/orders/by-asset` | internal（entitlement 202 判定调用方） | n/a (read) | none | `ErrNotFound`(404) | `?account_id=&asset_ref=` → `200 {order_no, status, paid_at?}` |
| GET | `/internal/orders` | internal（gateway BFF `/me/orders` 下游读） | n/a (read) | none | `ValidationError` | `?account_id=&cursor=&limit=` → `200 {items:[{order_no, kind, status, amount, at}], cursor?}` |

> - **`POST /v1/orders` body**（✅已裁决 O5）：`{product_id, provider}`，`provider ∈ {wechat_vmq, usdt_btcpay}` **必传**（非法/缺失 → `ValidationError`），原样传入 payment `CreateIntent`。
> - **`POST /v1/orders` 调用链**：校验 `product.isPurchasable()` → `Order.place()` 冻结 snapshot（本地 tx：INSERT order + INSERT outbox `OrderPlaced`）→ **tx 外**同步 REST 调 payment `POST /internal/intents{order_no, expected_amount, provider}` 拿 `pay_info`（微信收款单 / USDT `expected=base+δ`+二维码）→ **存入 `orders.pay_info` jsonb 列**（✅已裁决 B3）→ 回 `201`。payment 侧 slot 池满 → `ErrAmountSlotExhausted`（可重试 busy），commerce 透传。
> - **`GET /v1/orders/:order_no` 的 `pay_info` 透传（✅已裁决 2026-06-11 前端收口波 B3）**：`status=placed` 时响应含 `pay_info`（统一形 = api_spec §2 B1：`{pay_amount, qr?|checkout_link?, is_auto?, expires_at}`；`pay_amount` = 用户应付精确额单源，`amount` = 不含尾差的标价）。来源 = 下单链 payment `POST /internal/intents` 201 响应，**下单时存入 `orders.pay_info` jsonb 列**（migration_plan §2.2 expand 迁移，up/down 齐备）——读端点直读本行透传，**不实时回查 payment**；非 placed 态不返回该字段。关闭：收银台硬刷新丢 QR / USDT 按标价少付 δ 两个金钱路径缺口。
> - **建意图 provider 外呼失败**（✅已裁决 P5，指针 payment_integration_spec §0/§1.7）：payment 置 intent `failed_provision` + 释放 amount_lock + 回 `503 ProviderUnavailable` → commerce **对客户透传 503**，**order 留 placed**，由本服务 expire sweep 收尾（payment 此路径**不发** `PaymentIntentExpired`，避免双信号）；客户重新下单。
> - **`GET /internal/orders/by-asset`**（✅已裁决 O6，api_spec §2 同步新行）：entitlement 202 竞态判定的只读契约。实现 = `SELECT order_no, status, updated_at FROM orders WHERE account_id=$1 AND kind='nail_pack' AND snapshot->>'asset_ref'=$2 AND status IN ('paid','fulfilled') ORDER BY created_at DESC LIMIT 1`；命中 → `200 {order_no, status, paid_at?}`（`paid_at` 取置 paid 时刷新的 `updated_at`，不加列）；未命中 → `404 ErrNotFound`。**202/403 的判定语义归调用方 entitlement**（本端点只回订单事实）。单用户站低量，`ix_orders_account_created` 足够支撑，不加专用索引。
> - **`GET /internal/orders`**（✅已裁决 O8）：gateway BFF `/me/orders` 下游读。O3 cursor 分页：`?cursor=<base64(created_at,order_no)>&limit=20`（默认 20，max 100）→ `{items, cursor?}`；本表主键为 `order_no`（无 uuid `id` 列），cursor 第二键以 `order_no` 替 `id`，O3 语义不变；`ix_orders_account_created` 支撑。
> - **`mark-paid` 内部专用**：仅 `PaymentSettled` 消费者调，`internal` 路由不经 gateway。**paid-once**：`order_no` 为幂等键，重复 → no-op 返回既有 `paid` 事实（不二次 fulfill）。
> - **无 `POST /products`**（v0.2：nail_pack 由 seed 注入，无运行时商品创建）；**无 `/v1/refund`**（退款外置）；**对外无 catalog/搜索/list 端点**（无浏览市场；`/internal/orders` 是 BFF 下游读面，非对外 catalog）。
> - **fulfill 无独立端点**：`paid → fulfilled` 由本服务内部 saga 步进（§6），不暴露。

### 2.2 v0.2 后置/不开端点（诚实标记）

| Path | 状态 | 依据 |
|---|---|---|
| `POST /v1/products`（运行时建商品） | **不开**（nail_pack seed 注入） | v0.2 单一固定商品 |
| catalog / `GET /v1/products`（列表/搜索） | **不开**（无浏览市场） | ARCHITECTURE §0 OUT |
| `SkillPublished` → 自动建 `Product(kind=file)` | **后置 P2**（随 Discovery） | §0.3 收缩；§9 trace |
| `/v1/refund` | **移出系统**（邮件人工） | ARCHITECTURE §0 v0.2(3) |

---

## 3. DB Schema —— commerce_db（engineering · engineering.kernel · a4）

> 内容面 **engineering × kernel** = DB schema（契约级）。来源：`migration_plan.md §2`（products/orders/idempotency_keys/outbox）+ §7（约束/索引/幂等汇总）。
> migration_tool = **golang-migrate**（每服务版本化 SQL，每库独立，**无跨库 FK/join**；跨 BC 引用走 id 列 + 事件对账）。**PR-BE-SPEC-02 floor：每个 schema_change 同时给 `up` + `down`**。
> Money = `numeric(38,8)`（decimal，不用 float）；ids = `uuid`（uuid_v7，应用生成）；status = `text` enum via `CHECK`；`created_at/updated_at = timestamptz default now()`。
> **v0.2 落点**：`kind` CHECK 收缩为 `{credits_pack, nail_pack}`（去 course/subscription/file，见 §0.3）。

### 3.1 products （v0.2 kind 收缩；asset_ref by-id，无跨库 FK）
```sql
-- up
CREATE TABLE products (
  id          uuid PRIMARY KEY,
  kind        text NOT NULL CHECK (kind IN ('credits_pack','nail_pack')),   -- v0.2: 仅两类（收缩自 L2 四值）
  price       numeric(38,8) NOT NULL CHECK (price >= 0),
  currency    text NOT NULL CHECK (currency IN ('CNY','USDT')),
  grant_spec  jsonb NOT NULL,          -- credits_pack: {amount_rmb} | nail_pack: {asset_ref}（✅已裁决 O7：原列名 grant 为 PostgreSQL 保留字，改名 grant_spec）
  asset_ref   text,                    -- NOT NULL-by-CHECK when kind='nail_pack'
  purchasable boolean NOT NULL DEFAULT true,
  created_at  timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT ck_nail_has_asset CHECK (kind <> 'nail_pack' OR asset_ref IS NOT NULL)
);
-- down
DROP TABLE products;
```
> - **✅已裁决（O7）`grant` → `grant_spec` 全站改名**：`grant` 是 PostgreSQL 保留字（裸列名 DDL/查询均需引号，徒增 codegen 摩擦），列名定为 `grant_spec`，DDL/DTO/L3 文档全站同步（本文档各处已改）；seed 写入指引同步见 ops_and_deploy.md §7.3。
> - `ck_nail_has_asset` = INV「`kind=nail_pack ⇒ asset_ref 非空`」的 DB floor（对应 L2 `ck_file_has_asset`，kind 名随 v0.2 改）。
> - **无 `UNIQUE` 强制单行 nail_pack**：单品约束由 seed + 不开建商品端点保证（应用层），不在 DB 加单行约束（保留 P2 多商品扩展空间）。

### 3.2 orders （paid-once；status 含 expired；snapshot 冻结内嵌）
```sql
-- up
CREATE TABLE orders (
  order_no    text PRIMARY KEY,        -- business key, unique（幂等锚点）
  account_id  uuid NOT NULL,
  product_id  uuid NOT NULL,           -- by-id ref to products（同库；FK 因聚合边界省略）
  kind        text NOT NULL CHECK (kind IN ('credits_pack','nail_pack')),  -- v0.2 收缩
  status      text NOT NULL DEFAULT 'placed' CHECK (status IN ('placed','paid','fulfilled','expired')),
  amount      numeric(38,8) NOT NULL,
  currency    text NOT NULL CHECK (currency IN ('CNY','USDT')),
  snapshot    jsonb NOT NULL,          -- frozen ProductSnapshot at place time（price+kind+grant_spec+asset_ref）
  created_at  timestamptz NOT NULL DEFAULT now(),
  updated_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ix_orders_account_created ON orders (account_id, created_at DESC);  -- /me/orders 分页
-- down
DROP TABLE orders;
```

```sql
-- commerce-0002 · expand（✅已裁决 2026-06-11 前端收口波 B3：收银台 pay_info 透传；DDL 锚点 = migration_plan §2.2）
-- up
ALTER TABLE orders ADD COLUMN pay_info jsonb;   -- placed 态收银台凭据缓存：{pay_amount, qr?|checkout_link?, is_auto?, expires_at}（api_spec §2 B1 统一形）
-- down
ALTER TABLE orders DROP COLUMN pay_info;
```
> - **paid-once 是领域不变量**，DB 层由 `order_no PRIMARY KEY`（一单一行）+ 应用层状态守卫（`placed→paid` 仅一次）共同保证；status CHECK 枚举封死非法状态。
> - `snapshot jsonb` 冻结 = INV `product_snapshot_frozen`：商品后改不回溯在途单。
> - **无跨库 FK**：`account_id` / `product_id`（product_id 同库但仍按聚合边界省 FK）。

### 3.3 idempotency_keys + outbox （每写服务都有）
```sql
-- up  (idempotency_keys：通用 client Idempotency-Key 去重，24h 窗口)
CREATE TABLE idempotency_keys (
  key          text PRIMARY KEY,       -- client-supplied UUID (Idempotency-Key header)
  endpoint     text NOT NULL,
  account_id   uuid NOT NULL,
  request_hash text NOT NULL,
  response     jsonb,                  -- 缓存既有响应供重放
  created_at   timestamptz NOT NULL DEFAULT now(),
  expires_at   timestamptz NOT NULL    -- dedup_window (default 24h)
);
CREATE INDEX ix_idem_keys_expiry ON idempotency_keys (expires_at);
-- down
DROP TABLE idempotency_keys;

-- up  (outbox：与各服务库同形；save aggregate + INSERT outbox 同一 tx → relay 转 NATS)
CREATE TABLE outbox (
  id            uuid PRIMARY KEY,
  aggregate_id  uuid NOT NULL,
  event_type    text NOT NULL,
  payload       jsonb NOT NULL,
  occurred_at   timestamptz NOT NULL DEFAULT now(),
  sent_at       timestamptz
);
CREATE INDEX ix_outbox_unsent ON outbox (occurred_at) WHERE sent_at IS NULL;  -- relay scan
-- down
DROP TABLE outbox;
```

### 3.4 约束 / 索引 / 幂等汇总（PR-BE-SPEC-04 DB floor）

| 约束 / 索引 | 表 | 保证 |
|---|---|---|
| `order_no PRIMARY KEY` | orders | 一 order_no 一行；**paid-once** 的 DB 底座（配合领域守卫） |
| `ck_nail_has_asset CHECK` | products | `nail_pack ⇒ asset_ref` 非空 |
| `kind CHECK IN (credits_pack, nail_pack)` | products / orders | **v0.2 kind 收缩**封死 course/subscription/file |
| `status CHECK IN (placed,paid,fulfilled,expired)` | orders | 状态机封死非法态 |
| `ix_orders_account_created` | orders | `/me/orders` 分页（gateway BFF 读模型） |
| `key PRIMARY KEY`（Idempotency-Key） | idempotency_keys | client 重试去重，24h 窗口 |
| `ix_outbox_unsent` | outbox | relay 扫未发事件 |

**expand/contract 相容（migration_plan §8）**：首发是一次性 expand（上述表）。**P2 解锁 Discovery 时**，放开 `kind` CHECK 加 `'file'`（expand：加枚举值向后兼容）→ 开 `POST /products` / 消费 `SkillPublished`，无需改 orders 现有行（已有单 kind 不动）。**跨库 FK 规则**：`account_id`/`product_id` 为普通 id 列经 NATS 事件对账；FK 仅用于聚合内（本服务聚合内无父子表，故无 FK）。

---

## 4. 事件 in / out（engineering · 事件契约 · a4/a5）

> 事件 = 过去式不可变事实，携 `EventMetadata{event_id, occurred_at, causation_id, correlation_id, version}`（design_doc §1 / ADR-004）。
> 经 **outbox + NATS JetStream**：save aggregate + INSERT outbox 同一 tx，relay 转发，下游**幂等消费**。
> 事件名**逐字抄** design_doc/delta，不改名（任务强约束）。`correlation_id = order_no` 串整条履约 saga；`causation_id = 源事件 event_id`（delta_v3 §10 ordering）。

### 4.1 IN —— commerce 消费的事件（consumer）

| 事件 | 源聚合（服务） | commerce 处理 | 幂等键 | 来源 |
|---|---|---|---|---|
| `PaymentSettled{order_no}` | PaymentIntent（payment） | `Order.markPaid()`：`placed→paid`（**paid-once**），随后 saga 步进 `fulfill()` | `order_no`（重投 no-op） | design_doc §1 saga；api_spec §3.1 |
| `PaymentIntentExpired{intent_id}` | PaymentIntent（payment） | `Order.expire()`：`placed→expired`，释放金额槽（payment 侧 amount_lock 由 payment 释放） | `intent_id`/`order_no`（终态后 no-op） | delta_v3 §4；api_spec §2 |

> **不消费**：`PaymentAmountMismatched`（金额不符 → payment quarantine + 邮件人工，**不进 commerce**，INV `no_silent_fulfill`）；`SkillPublished`（v0.2 不建 file 商品，§0.3 收缩）；`SkillUnpublished`（无 file 商品则无 delist cascade，§9 trace）。

### 4.2 OUT —— commerce 发布的事件（producer · published_language）

| 事件 | 触发 | 载荷（关键字段） | 下游消费方 | 来源 |
|---|---|---|---|---|
| `OrderPlaced` | `Order.place()` | `{order_no, account_id, product_id, kind, amount, currency}` | （读模型 / 审计；payment 走同步建意图，非消费此事件） | design_doc §1；任务强约束「事件 OrderPlaced」 |
| `OrderFulfilled` | `Order.fulfill()` | `{account_id, kind: credits\|file, ref(=order_no), amount_rmb?, asset_ref?}`（D7 锁定形态，**不含 `credits` 字段**；`kind=credits` 必携 `amount_rmb`，`kind=file` 必携 `asset_ref`） | `kind=credits` → **account**（钱包 `Credit` 加 credits）；`kind=file` → **entitlement**（grant `kind=asset` → `AssetGranted`） | ✅已裁决 F-06/F-11（6/10）；权威=event_wire_spec §1/§5.2 |

> **★ `OrderFulfilled.kind` 两条履约出口（任务核心区分）**：
> - **充值单**（`Order.kind=credits_pack`）→ `OrderFulfilled{kind=credits, account_id, amount_rmb}` → **account** 消费：按 PRICING §1 折扣档 `floor(N×100/d)` 算 fen-credit，`Wallet.Credit(credits, ref_no=order_no)`（`UNIQUE(account_id, ref_no)` 幂等），发 `WalletCredited`。**折扣换算在 account，不在 commerce**。
> - **¥5000 文件单**（`Order.kind=nail_pack`）→ `OrderFulfilled{kind=file, account_id, asset_ref}` → **entitlement** 消费：`grant(kind=asset, ref=asset_ref)`（`UNIQUE(account_id, kind, ref)` 幂等，永久权益），发 `AssetGranted`；后续下载由 entitlement 交付（包内=认知原子论 md 文档集；排除 `theory_formal/` 与 `warehouse/`）+ 签名 URL。<!-- ✅站主澄清 2026-06-11: 包内容物=认知原子论 md 文档集 -->
>
> **载荷 `kind` 字面量**：事件名 `OrderFulfilled` 携 `kind ∈ {credits, file}`（逐字抄 design_doc/trade_flow 的 `WalletCredited`/`AssetGranted` 两出口与任务约束）。注意 **Order 聚合的 `kind`** 是商品类型 `{credits_pack, nail_pack}`，**事件的 `kind`** 是履约出口 `{credits, file}`——`fulfill()` 做这层映射（`credits_pack→credits`、`nail_pack→file`）。

### 4.3 outbox relay（事件可靠外溢）
- `Order.PullEvents()` 在 `Save` 时把未提交事件写入 `outbox`（同一 tx）；独立 relay worker 扫 `ix_outbox_unsent` → 发 NATS JetStream → 标 `sent_at`。
- **at-least-once**：可能重发 → 下游必须幂等消费（account 用 `ref_no=order_no`、entitlement 用 `(account_id,kind,ref)`）。

---

## 5. 与 payment / entitlement / account 的交互（construction.product / engineering · a2/a5）

> commerce 是 saga 的**编排中枢**：一条同步上游边（→payment）+ 两条异步下游边（→account / →entitlement），加一条异步回边（payment→commerce）。

### 5.1 与 payment —— customer_supplier（同步建意图）+ published_language（异步回结算）

| 方向 | 机制 | 契约 | 不变量 |
|---|---|---|---|
| commerce → payment | **同步 REST**（customer_supplier，commerce=上游 customer） | `POST /internal/intents{order_no, expected_amount, provider}` → `201 {intent_id, provider_ref, pay_info, expires_at}` | 下单 tx **外**调用（无 tx 内同步外部 IO，api_spec §0）；slot 满 → `ErrAmountSlotExhausted` 透传 |
| payment → commerce | **异步事件**（published_language） | `PaymentSettled{order_no}` → `markPaid`；`PaymentIntentExpired{intent_id}` → `expire` | 幂等消费；**未 settled 不 fulfill**（`no_silent_fulfill`）；金额不符 payment quarantine 不外溢给 commerce |

> **金额传递**：commerce 持 `Order.amount`（CNY 面额 = 充值额 N 或 ¥5000）；USDT 换算（`base=round(N/6,6dp)+δ`）由 **payment** 在建意图时做（固定 1:6 常量，PRICING §4），commerce **不算汇率**。`expected_amount` 传给 payment 的是 CNY 面额 + provider 选择，payment 内部出 USDT expected。

### 5.2 与 account —— published_language（异步，充值履约出口）
- commerce **不直接调** account；通过 `OrderFulfilled{kind=credits}` 事件单向通知。
- account 消费：折扣换算（`d` by N）+ `floor(N×100/d)` fen-credit + `Wallet.Credit(ref_no=order_no)` 幂等加次 + 发 `WalletCredited`。
- **边界**：commerce 不知道「N 元换多少 credit」——那是 account 的计费逻辑（PRICING §1/§2）。commerce 只传「这单是 credits_pack、面额 N、account 是谁」。

### 5.3 与 entitlement —— published_language（异步，文件履约出口）
- commerce **不直接调** entitlement；通过 `OrderFulfilled{kind=file, asset_ref}` 事件单向通知。
- entitlement 消费：`grant(account_id, kind=asset, ref=asset_ref)` 幂等（`UNIQUE(account_id,kind,ref)`，永久）+ 发 `AssetGranted`。
- **下载与交付**全在 entitlement（`jwt+entitlement` 授权 + 签名 URL；包内=认知原子论 md 文档集、排 `theory_formal/` 与 `warehouse/`<!-- ✅站主澄清 2026-06-11: 包内容物=认知原子论 md 文档集 -->）；commerce **不碰 blob、不签 URL**。
- **下载 race（delta_v3 §6 / ADR-013）**：`paid` 但 `AssetGranted` 未落 → entitlement 返 `202 DownloadPending`（最终一致窗口），非 commerce 职责。

### 5.4 交互边界小结
```
                    ┌──────────────── 同步上游（customer_supplier）────────────────┐
   buyer ─jwt─▶ commerce ─REST─▶ payment（建意图，commerce 不算汇率/不验签）
                    │                         │
                    │ OrderPlaced(异步,审计)    │ PaymentSettled / PaymentIntentExpired（异步回边）
                    ▼                         ▼
                  NATS ◀───────────── commerce.markPaid / expire（幂等）
                    │
       ┌────────────┴─────────────┐   OrderFulfilled（异步下游 published_language）
       │ kind=credits             │ kind=file
       ▼                          ▼
   account（折扣换算+加 credits）   entitlement（grant asset+签名下载，打包排 theory_formal/）
```
- commerce **零外部 SDK**：微信/USDT/TRON 在 payment 后，对象存储在 entitlement 后。
- **一聚合一事务**：每条边的写都是单聚合 + 同 tx outbox；跨服务一律最终一致。

---

## 6. 业务计算 —— 下单 + 履约 saga（construction.product / engineering.product · a2/a5）

> 内容面 **business calculation**：下单 → 收款意图 → settle → fulfill 的编排，**区分充值单 vs ¥5000 文件单两条履约出口**。
> 履约 saga 名逐字抄 design_doc §1 / trade_flow.mmd（任务强约束）：
> `OrderPlaced → PaymentIntentCreated → PaymentSettled → OrderFulfilled → {WalletCredited(充值) | AssetGranted(¥5000包)}`。
> 逻辑图后续由 `technical_diagram_forge` 出正式版；此处内联 mermaid 作 §6 自包含。

### 6.1 履约 saga（内联 mermaid · 两条履约出口）

```mermaid
flowchart TD
  A["buyer 点商品页/分享链下单<br/>POST /v1/orders {product_id, provider} (O5)"] --> B{"product.isPurchasable()?"}
  B -->|"否"| DELIST["ProductDelisted（错误返回）"]
  B -->|"是"| PLACE["Order.place()：冻结 ProductSnapshot<br/>INSERT order(status=placed)+outbox(OrderPlaced) 同一 tx"]
  PLACE -->|"OrderPlaced 外溢 NATS（审计/读模型）"| OUTBOX1["outbox → relay → NATS"]
  PLACE --> INTENT["（tx 外）同步 REST → payment<br/>POST /internal/intents{order_no, expected_amount=面额, provider}"]
  INTENT --> IRES{"建意图结果"}
  IRES -->|"slot 池满"| SLOT["ErrAmountSlotExhausted（可重试 busy）<br/>placed 单交 expire sweep 收尾"]
  IRES -->|"provider 外呼失败 = failed_provision（P5）"| PFAIL["503 ProviderUnavailable 透传给客户<br/>order 留 placed → expire sweep 收尾（payment 不发 PaymentIntentExpired）"]
  IRES -->|"成功 = PaymentIntentCreated"| PAY["返回 201 Order{status:placed, pay_info}<br/>微信收款单 / USDT expected=base+δ+二维码"]
  PAY --> WAIT["buyer 支付（微信 V免签 / USDT BTCPay）<br/>对账=payment 职责（金额即键 + 验签 + settle-once）"]
  WAIT --> SETTLE{"payment 回边事件"}
  SETTLE -->|"PaymentIntentExpired（TTL 超时）"| EXP["Order.expire()：placed→expired（终态）<br/>释放金额槽（payment 释放 amount_lock）"]
  SETTLE -->|"金额不符"| QQ["payment quarantine → 邮件人工<br/>★ 不外溢给 commerce（no_silent_fulfill）"]
  SETTLE -->|"PaymentSettled{order_no}（精确匹配+验签）"| MARK["Order.markPaid()：placed→paid<br/>★ paid-once 幂等（重投 no-op）"]
  MARK --> FUL["Order.fulfill()：paid→fulfilled<br/>按 Order.kind 映射履约出口 kind"]
  FUL --> SPLIT{"Order.kind?"}

  SPLIT -->|"credits_pack（充值单）"| C1["OrderFulfilled{kind=credits, account_id, amount_rmb=N}"]
  C1 --> C2["account 消费：折扣档 d by N<br/>（N<600→1.0 / 600≤N<1000→0.8 / N≥1000→0.65）"]
  C2 --> C3["credits = floor(N×100 / d) fen-credit"]
  C3 --> C4["Wallet.Credit(credits, ref_no=order_no)<br/>UNIQUE(account_id,ref_no) 幂等"]
  C4 --> C5["WalletCredited · 余额可用（充值出口完成）"]

  SPLIT -->|"nail_pack（¥5000 文件单）"| F1["OrderFulfilled{kind=file, account_id, asset_ref}"]
  F1 --> F2["entitlement 消费：grant(kind=asset, ref=asset_ref)<br/>UNIQUE(account_id,kind,ref) 幂等 · 永久"]
  F2 --> F3["AssetGranted（文件出口完成）"]
  F3 --> F4["（懒）下载：jwt+entitlement → 包=认知原子论 md 文档集<br/>排除 theory_formal/ 与 warehouse/ → 签名 URL · AssetAccessIssued"]
```

### 6.2 充值单 vs ¥5000 文件单 —— 两条出口对照

| 维度 | 充值单（credits_pack） | ¥5000 文件单（nail_pack） |
|---|---|---|
| Order.kind | `credits_pack` | `nail_pack` |
| Order.amount | 充值面额 N（如 ¥600 / ¥1000） | **固定 ¥5000** |
| OrderFulfilled.kind | **`credits`** | **`file`** |
| 履约出口事件 | `WalletCredited`（account 发） | `AssetGranted`（entitlement 发） |
| 消费方 | **account** | **entitlement** |
| 出口计算 | 折扣换算 `floor(N×100/d)` fen-credit（在 account） | grant 永久 asset 权益（无金额计算） |
| 幂等键 | `(account_id, ref_no=order_no)` | `(account_id, kind=asset, ref=asset_ref)` |
| 交付物 | 钱包 +credits（高频消费用 ¥5/次锻造） | 成套包（认知原子论 md 文档集）签名下载（排 `theory_formal/` 与 `warehouse/`），永久可重下 |
| 退款 | 系统外（邮件人工） | 系统外（邮件人工） |

> **commerce 的计算边界（诚实）**：commerce **不做折扣换算、不做 fen-credit、不做 USDT 汇率**。它只做**下单金额冻结**（snapshot.price = N 或 ¥5000）+ **kind 映射**（`credits_pack→credits` / `nail_pack→file`）+ **paid-once 守卫**。所有「钱的计算」（折扣档 d、`floor(N×100/d)`、`round(N/6,6dp)+δ`）分别落在 **account**（折扣/credit）与 **payment**（USDT 报价），见 PRICING §1/§2/§4。

### 6.3 异常 / 边界路径（已决）

| 场景 | commerce 处置 | 依据 |
|---|---|---|
| `product.isPurchasable()=false` | `ProductDelisted` 拒下单 | api_spec §2 |
| payment slot 池满 | `ErrAmountSlotExhausted`（busy，可重试）；placed 单交 expire sweep 收尾 | delta_v3 §4 |
| 建意图 provider 外呼失败（`failed_provision`） | 对客户透传 `503 ProviderUnavailable`；**order 留 placed**，由本服务 expire sweep 收尾（payment 释放 amount_lock、**不发** `PaymentIntentExpired`）；客户重新下单 | ✅已裁决 P5；payment_integration_spec §1.7/§4.4 |
| `PaymentSettled` 重投 | `markPaid` no-op 返回既有 paid 事实（**paid-once**） | INV `order_paid_once` |
| `PaymentIntentExpired` 重投 | `expire` 终态后 no-op | delta_v3 §4 |
| 金额不符（多付/少付/错槽） | **不进 commerce** → payment quarantine + 邮件人工 | INV `no_silent_fulfill`；PRICING §6 |
| `OrderFulfilled` 重发（at-least-once） | 下游幂等（account `ref_no` / entitlement `(acct,kind,ref)`） | §4.3 |
| 已 `fulfilled`/`expired` 后再收回边事件 | terminal-state guard，幂等 no-op | §1.2 |
| 锻造失败 | 与 commerce 无关（那是 nailforge 的 reserve/release，非订单） | PRICING §3/§6 |

---

## 7. 可观测 + 测试（runtime · runtime.construct / runtime.product · a7/a8）

> 内容面 **runtime**：部署 / sweep worker / 可观测 / 测试。FM-DD-02 已知 gap（3×3 矩阵 v0.1 缺 runtime.appearance）在本节用 **error codes + 结构化日志 + 测试** 近似补全（对齐 payment/gateway 服务方案做法）。
> 栈：Go + Gin，PostgreSQL（commerce_db 独立库），NATS JetStream，hexagonal ports/adapters；docker-compose 起步、k8s-ready（ARCHITECTURE §3/§4）。

### 7.1 部署（runtime.construct）
- **二进制**：`cmd/commerce/main.go`（monorepo 单 go.mod 多二进制，ARCHITECTURE §4）；`:8082`；独立库 `commerce_db`。
- **进程内组件**：① Gin HTTP server（`/v1/products`、`/v1/orders`、`/internal/orders/*`——含 mark-paid、by-asset、O8 分页读）；② NATS consumer（`PaymentSettled` / `PaymentIntentExpired`）；③ outbox relay worker（扫 `ix_outbox_unsent` 发 NATS）；④ order expire sweep（**必开**，✅已裁决 P5：`failed_provision`/悬挂 placed 单由本服务 sweep 置 expired——payment 该路径不发 `PaymentIntentExpired`；周期对齐 ops_and_deploy §5.4 sweeper 惯例 30s 级，未单列表行，运维可调）。
- **无状态**：commerce 自身无外部 SDK；重启不丢（状态在 commerce_db + NATS JetStream 持久化）；12-factor 配置（DSN / NATS URL / payment 内部地址）。
- **依赖**：同步依赖 payment `/internal/intents`（下单链路）；异步依赖 NATS（消费/发布）。payment 不可达 → 下单 `503`/降级（见 §7.3）。

### 7.2 nail_pack seed（runtime · v0.2 单一固定商品落地 · ✅已裁决 O11 + seed 方式收口）
- **¥5000 文件包不靠运行时建商品端点**（§0.3 收缩）。**seed 方式（原「部署期 seed vs 启动 ensure」二选一）✅已裁决 = 「seed migration 固定行 + 启动时校验存在」**：
  - seed migration 写入唯一一行 `products{kind='nail_pack', price=5000, currency='CNY', grant_spec={asset_ref:'nail_packs/PENDING'}, asset_ref='nail_packs/PENDING', purchasable=true}`（`asset_ref` 先占位 `nail_packs/PENDING`——blob 制备晚于 schema 迁移，时序必然；ops_and_deploy §7.3）；
  - 服务**启动时仅校验**该 nail_pack 行存在（查无 → fail-fast 拒启动），**不做启动 ensure 写入**（写入路径唯一 = migration，避免双写源）。
- **`asset_ref` 真值来源 = 站主离线制备链**（✅已裁决 O11，权威 = ops_and_deploy.md §7）：内部 meta-forge 产出目录 → `scripts/pack_nail`（确定性 tar.gz + `manifest.json` + IP 出口扫描——路径命中 `theory_formal/` 即拒，exit 2）→ 上传对象存储 → 输出 `asset_ref=nail_packs/<name>-<version>.tar.gz` → 上架 runbook `UPDATE products SET asset_ref=...`（ops_and_deploy §7.3）。**打包不属任何在线服务**——原「打包脚本归 entitlement/forge 侧」话术作废（三方循环指派就此终结），commerce 仅持 key。
- credits_pack 商品（如 ¥600 / ¥1000 档样例）同样由 seed migration 注入；折扣档语义在 account，commerce 仅持面额。

### 7.3 可观测（runtime.appearance 近似 · error codes + 日志 + 指标）

> ✅observability_spec：指标/日志/告警唯一权威 = `eng_spec/observability_spec.md` §1.3（commerce 表）/§2/§4（A3/A4/A11）。

- **结构化日志**（slog JSON + OpenTelemetry，ARCHITECTURE §3）：每条 saga 转移记 `{order_no(=correlation_id), event, from_status, to_status, kind, causation_id}`；下单链记 payment 建意图 RT + 结果。
- **error codes（runtime.appearance）**：`ErrNotFound`(404) / `ProductDelisted` / `ErrAmountSlotExhausted`（透传 payment）/ `ProviderUnavailable`(503，透传 payment P5) / `ValidationError`(400)；统一错误体 `{error:{code,message,detail}}`；全站错误码→HTTP 状态映射 ✅已裁决（O4）= api_spec §0 映射表为权威。
- **关键指标**（✅observability_spec §1.3 为权威）：`orders_placed_total{kind}`、`orders_paid_total`、`orders_fulfilled_total{kind=credits|file}`、`orders_expired_total`、`fulfill_lag_seconds`（histogram，paid→fulfilled 延迟）、`intent_create_errors_total{reason=slot_exhausted|provider_unavailable}`（✅闭集扩 provider_unavailable=P5 503 路径）、`outbox_unsent_rows`（✅旧名 `outbox_unsent_gauge` 作废，event_wire_spec §3 既有名，observability_spec §1.8 #12）。
- **告警**：outbox 积压（relay 卡）、`paid` 但长时间未 `fulfilled`（saga 断）、`PaymentSettled` 找不到对应 order（事件错配）。

### 7.4 测试（runtime.product · ★ paid-once 幂等为重点）

| 测试类 | 用例 | 断言 |
|---|---|---|
| **★ paid-once 幂等** | `markPaid` 重复投递（NATS 重投 `PaymentSettled`，同 `order_no`） | 仅一次 `placed→paid`；第二次 no-op 返回既有 paid；**只发一次 `OrderFulfilled`**（不双重履约 = 不双重加 credits / 不双重 grant） |
| **★ paid-once 竞态** | 两个并发 `mark-paid` 同 order | 一个成功一个 no-op；`order_no PRIMARY KEY` + 状态守卫保证不双 paid |
| terminal-state guard | `fulfilled`/`expired` 后再投 `PaymentSettled` / `PaymentIntentExpired` | 幂等 no-op，状态不逆转 |
| place 冻结 snapshot | 下单后改 Product.price/grant_spec | 在途 Order.snapshot 不变（INV `product_snapshot_frozen`） |
| 两条履约出口 | `credits_pack` 单 fulfill | 出 `OrderFulfilled{kind=credits, amount_rmb}`（→account） |
| 两条履约出口 | `nail_pack` 单 fulfill | 出 `OrderFulfilled{kind=file, asset_ref}`（→entitlement） |
| expire 释放槽 | `PaymentIntentExpired` | `placed→expired`；后续不可 paid |
| no_silent_fulfill | 金额不符场景 | commerce **不**收 mismatch 事件、**不** fulfill |
| outbox 原子性 | save Order 失败 | outbox 不写（同 tx 回滚）；save 成功则事件必入 outbox |
| Product CHECK | 插 `kind='course'`/`'file'` | DB CHECK 拒（v0.2 kind 收缩） |
| ck_nail_has_asset | 插 `nail_pack` 无 asset_ref | DB CHECK 拒 |

> **领域单测**：`Order` 聚合（place/markPaid/fulfill/expire 守卫）用纯 Go 单测，domain 层零框架（无 gorm/gin），repository 用 fake；saga 用 fake NATS + fake payment 端口断言事件序与幂等。

---

## 8. L1 / v0.2 / pricing 对齐（traceability · a9 输入）

> 逐条把本服务设计映射回 L1 / v0.2 范畴 / pricing，证明无臆造、无 scope creep。

| 对齐项 | 本服务落点 | 源 | 状态 |
|---|---|---|---|
| 首发 6 服务 | commerce `:8082` 独立部署独立库 | ARCHITECTURE §0/§5 | ✅ |
| **无任意 skill 市场 / catalog** | 无 list/搜索/建商品端点；只 `GET /v1/products/:id` 直链读 | ARCHITECTURE §0 OUT；BUSINESS_LOGIC §0 | ✅ |
| **Discovery 后置 P2** | 不消费 `SkillPublished`、不建 `kind=file`、无推荐链；expand 路径保留 | ARCHITECTURE §0 v0.2(1) | ✅（收缩，§9 trace） |
| 商品两类 | `kind ∈ {credits_pack, nail_pack}`（DB CHECK 封死） | 任务约束；ARCHITECTURE §0 v0.2(5) | ✅ |
| ¥5000 固定文件包 | `nail_pack` price=5000，seed 注入，固定单品 | BUSINESS_LOGIC §2；PRICING §0/§5 | ✅ |
| 充值折扣 600/1000 | commerce 持面额；**折扣换算在 account**（OrderFulfilled→account） | PRICING §1/§2 | ✅（边界正确归位） |
| USDT 固定 1:6 | commerce 不算汇率；payment 建意图时算 `round(N/6,6dp)+δ` | ARCHITECTURE §0 v0.2(4)；PRICING §4 | ✅（边界正确归位） |
| 课程移出系统 | 无 `kind=course/subscription`（CHECK 去除） | ARCHITECTURE §0 v0.2(2)；PRICING §0 | ✅ |
| 退款移出系统 | 无 `/v1/refund`、无 Refund 聚合；mismatch→payment quarantine | ARCHITECTURE §0 v0.2(3)；BUSINESS_LOGIC §6 | ✅ |
| paid-once | Order 状态守卫 + `order_no PK` + 幂等 mark-paid | design_doc §5；任务强约束 | ✅ |
| outbox | save+outbox 同 tx，relay 转 NATS | design_doc ADR-004 | ✅ |
| 事件名逐字 | `OrderPlaced`/`OrderFulfilled(kind=credits\|file)`、消费 `PaymentSettled`/`PaymentIntentExpired` | design_doc/delta；任务强约束 | ✅ |
| ¥5000 履约出口 | `OrderFulfilled{kind=file}`→entitlement `AssetGranted` | trade_flow.mmd Phase 2 | ✅ |
| 充值履约出口 | `OrderFulfilled{kind=credits}`→account `WalletCredited` | event_flow.mmd | ✅ |
| IP 边界（排 theory_formal/） | commerce 仅持 asset_ref；打包排除在站主离线制备链 `scripts/pack_nail`（✅已裁决 O11，ops_and_deploy §7） | BUSINESS_LOGIC §5；PRICING §5；ops_and_deploy §7 | ✅（边界归位） |

---

## 9. 开口 / TBD / 历史 trace（诚实 · a9 禁伪输入）

### 9.1 残留 TBD（非阻塞）
| TBD | 说明 | 优先级 |
|---|---|---|
| **fulfill 步进方式** | `paid→fulfilled` 是「markPaid 同 tx 内直接 record OrderFulfilled」还是「paid 后由独立 saga step 二段」？本方案默认前者（同 tx 出 OrderFulfilled 入 outbox，最简且 paid-once 天然覆盖 fulfill-once）；二段编排留作 P1 若需 fulfill 失败重试。 | P1 |
| ~~建意图失败补偿~~ | **✅已裁决（P5）**：order 留 placed，由本服务 expire sweep 收尾（§7.1 ④ 必开；payment `failed_provision` 释放 lock、不发 `PaymentIntentExpired`）。指针 payment_integration_spec §1.7/§4.4。仅余 sweep 周期数值 = 运维调参（30s 级惯例）。 | 已关闭 |
| ~~OrderFulfilled 载荷字段~~ | **✅已裁决（D7/F-06/F-11）**：传 `amount_rmb`（不含 `credits` 字段），折扣换算归 account；account 消费端已对齐（B2 收口）。权威 = event_wire_spec §1/§5.2。 | 已关闭 |
| **credit 过期策略** | PRICING §8 #7 尾标「credit 是否过期 待定」——与 commerce 无关（credit 在 account），但影响充值单的递延收入核算。 | P2（account） |
| **idempotency_keys 清理** | `ix_idem_keys_expiry` sweep 周期 = 运维调参。 | P2 |

### 9.2 历史 trace（被 v0.2 收缩的 L2 能力 · 仅记录不实现）
- **`kind=file`（任意 forged skill 上架）**：L2 delta_v2 §2.2 设计「`Skill.publish()→SkillPublished`→Commerce 建 `Product(kind=file)`→Discovery 索引→意图推荐→购买」的通用文件交易链。**v0.2 收缩为单一固定 `nail_pack` 直链**：不建任意 file 商品、不消费 `SkillPublished`、无 Discovery。`kind` CHECK 的 expand 路径（加 `'file'` 枚举值）保留，**P2 解锁 Discovery 时平滑放开**（§3.4）。
- **`SkillUnpublished` delist cascade**：L2 delta_v3 §9 设计「unpublish→Commerce delist Product(kind=file)，在途单 honored」。v0.2 无 file 商品 ⇒ 无此 cascade；`nail_pack` 恒 `purchasable=true`。P2 随 file 商品恢复。
- **`course` / `subscription` 商品**：L2 schema 原含；v0.2 课程移出系统 ⇒ CHECK 去除。
- **Refund 聚合 / `/v1/refund`**：L2 曾设计；v0.2 退款移出系统 ⇒ 不建。

> 以上收缩**纯降复杂度，不新增能力**（ARCHITECTURE §0 v0.2 原则）；任何恢复须先回 §0 解锁。

---

## a9 · 设计文档质量自审（audit_dd · 禁伪 · 判 変→判）

> design_doc_forge a9：3×3 矩阵完整性 + 追踪链 + 三 facet 覆盖。**诚实标 partial，不伪 100%**（对齐 organ_nail health=yellow_upgrade）。

### matrix_completeness（3×3 矩阵覆盖率）
| cell | 本文落点 | 状态 |
|---|---|---|
| construction.kernel | §0.1 职责 + §1 领域模型（Product/Order 聚合+不变量+VO） | ✅ |
| construction.product | §0.4 上下游 + §6.2 两出口对照 | ✅ |
| construction.appearance | §1.2 状态机文字图（无 UI；commerce 无前端呈现，appearance 退化为状态语义） | partial（服务无界面，合理退化） |
| engineering.kernel | §3 DB schema（products/orders up/down + 约束 + 索引） | ✅ |
| engineering.product | §2 API 端点表 + §4 事件 in/out + §5 交互 + §6 saga | ✅ |
| engineering.appearance | §7.3 error codes + 结构化日志 | ✅ |
| runtime.kernel | §7.1 部署组件 + §7.2 seed | ✅ |
| runtime.product | §7.4 测试（paid-once 幂等重点） | ✅ |
| runtime.appearance | §7.3 指标/告警（**FM-DD-02 已知 gap，用可观测近似补全**） | partial（已知 gap，诚实标） |
- `matrix_coverage_pct ≈ 9/9 cell 有内容（2 cell partial）`= **~89%**（≥80%，非 BLOCK）。

### traceability_check（feature_request → 三层）
- feature→kernel：**traced**（两 BC Product+Order 直追 design_doc §5 + delta_v2 §2.2 + 任务约束）。
- feature→engineering：**traced**（API §2 抄 api_spec §2；schema §3 抄 migration_plan §2；事件 §4 抄 design_doc §1/trade_flow）。
- feature→runtime：**traced**（部署/可观测/测试抄 ARCHITECTURE §3/§4 + payment/gateway 同构）。
- cross_doc_consistency：**1 处已裁决冲突**——L2 `kind` 四值 vs v0.2 两值 → 以 L1 v0.2 为准，§0.3 显式记录裁决 + §9.2 历史 trace（非矛盾遗留，是显式收缩）。

### three_facet_coverage
- technical：**~100%**（schema/API/事件/saga 全覆盖）。
- business：**~100%**（§6 两出口计算 + §8 pricing 对齐 + 充值折扣/¥5000 业务规则）。
- agent：**partial ~60%**（a10 contract 段补 agent 接入约束；本服务非 agent 直接操作对象，agent facet 主要体现在「改本文需签 DD 合同」）。

### overall
- `score ≈ 84`，`verdict = CONDITIONAL_GO`（three_facet.agent partial <规则阈值 → CONDITIONAL_GO；matrix≥80% + traceability 全 traced 未触 BLOCK）。
- **blockers**：无。
- **top_3_fixes**：① fulfill 步进与 OrderFulfilled 载荷待与 account 服务方案对齐（§9.1）；② runtime.appearance 仍是可观测近似（FM-DD-02，待 v0.3 a8b 真补第 9 cell）；③ agent facet 仅靠 a10 合同，本文无独立 agent 接入节。
- **诚实声明**：本审计为**设计级**自审；paid-once/outbox/幂等的「真实性」只在代码加 `order_no PK` + 状态守卫 + 幂等消费 + outbox-同-tx 后才成立——`§7.4 paid-once 重投测试`是验收闸（对齐 design_doc delta_v3 §2 「idempotency 只在代码里才 real」教训）。

---

## a10 · DD 治理合同（forge_dd_contract · 判→成）

> 仿 harness/experience/proposal admission 模式：agent 接本 design doc 修改/扩充任务前必签。schema_version 0.2。

```yaml
dd_agent_contract:
  schema_version: "0.2"
  identity_required: [framework, model, version, caller_id, attestation, dd_role]   # dd_role ∈ {tech_lead, backend_engineer, pm}
  scope_template:
    doc_paths: ["docs/services/commerce/tech_design.md"]
    task_types: [dd_authoring, dd_review, dd_extension, dd_consistency_check]
    permission_levels: [read, write]
    expires_default: P30D
  bound_principles:   # 9 PR-DD（v0.2 占位 advisory；v0.3 原料粉碎后真定）
    - { pr_id: PR-DD-01, severity: hard,     agent_facet_summary: "改本文须保 3×3 矩阵 9 cell 不掉（runtime.appearance partial 须保留诚实标注）", triggers_on: [dd_authoring, dd_extension] }
    - { pr_id: PR-DD-02, severity: hard,     agent_facet_summary: "新增段必映射回 L1/v0.2/pricing/L2 源，不臆造", triggers_on: [dd_authoring, dd_extension] }
    - { pr_id: PR-DD-03, severity: soft,     agent_facet_summary: "每节保 technical/business/agent 三 facet", triggers_on: [dd_authoring] }
    - { pr_id: PR-DD-04, severity: hard,     agent_facet_summary: "未签本合同不得改本 design doc", triggers_on: [dd_authoring, dd_extension] }
    - { pr_id: PR-DD-05, severity: advisory, agent_facet_summary: "deferred to v0.3 origin extraction", triggers_on: [] }
    - { pr_id: PR-DD-06, severity: advisory, agent_facet_summary: "deferred to v0.3 origin extraction", triggers_on: [] }
    - { pr_id: PR-DD-07, severity: advisory, agent_facet_summary: "deferred to v0.3 origin extraction", triggers_on: [] }
    - { pr_id: PR-DD-08, severity: advisory, agent_facet_summary: "deferred to v0.3 origin extraction", triggers_on: [] }
    - { pr_id: PR-DD-09, severity: advisory, agent_facet_summary: "deferred to v0.3 origin extraction", triggers_on: [] }
  # ★ 本服务承重不变量：改动须保（不改名）
  service_invariants_guarded: [order_paid_once, outbox, reference_by_id_only, product_snapshot_frozen, no_silent_fulfill]
  scope_lock_guarded: { product_kinds: [credits_pack, nail_pack], no_browse_market: true, discovery: deferred_P2, refunds: out_of_system, courses: out_of_system }
  runtime_enforcement:
    pre_authoring_hooks: [".dd-harness/hooks/pre-authoring.sh"]
    pre_extension_hooks: [".dd-harness/hooks/pre-extension.sh"]
    pre_handoff_hooks:   [".dd-harness/hooks/pre-handoff.sh"]   # chain_to: backend_forge（commerce 实现）
    violation_callback: "saas_room.checkDDAdmissionGate"
  violation_policy: { hard_violation: block_and_revert, soft_violation: warn_and_log, cognitive_uncertainty: escalate_human }
  observability: { trace_id_propagation: required, event_format: jsonl, audit_log_path_template: ".dd-harness/audit/{caller_id}/" }
```

hooks_spec（待 emit_dd_hooks.py 渲染 · pending S0.3）：
- `pre-authoring.sh`：校验 identity ≥6 字段 + dd_role 合法；checks=[identity_present, dd_role_valid]；exit {ok:0, block:1, warn:2, escalate:3}。
- `pre-extension.sh`：校验新段映射回源 + 不破承重不变量名 + kind 不越 {credits_pack,nail_pack}；checks=[traceability_to_source, invariant_names_unchanged, kind_scope_locked]；exit 同上。
- `pre-handoff.sh`：交接给 backend_forge（commerce 实现）前校验 §7.4 paid-once 测试列入验收；checks=[paid_once_test_listed, outbox_atomicity_test_listed]；chain_to=backend_forge；exit 同上。

admission_doc_summary（≤500 字纯文本）：
commerce 服务技术方案治理合同。本文是 windborne commerce 服务（两 BC：Product + Order）的自包含 L3 技术方案，锻造自 design_doc_forge S0.2。任何 agent 修改或扩充本文前须签此合同：声明 framework/model/version/caller_id/attestation/dd_role 六项身份。硬约束：一、不得改承重不变量名（order_paid_once、outbox、reference_by_id_only、product_snapshot_frozen、no_silent_fulfill）；二、商品 kind 锁死在 credits_pack 与 nail_pack 两类，不得加 course/subscription/任意 file（除非先回 ARCHITECTURE 第 0 节解锁 Discovery P2）；三、退款与课程移出系统，不得加 refund 端点或 course 商品；四、新增段落须映射回 L1 ARCHITECTURE 第 0 节 v0.2、PRICING、L2 ddd/eng_spec 源，不得臆造。折扣换算属 account、USDT 汇率属 payment、签名下载属 entitlement、nail_pack 打包属站主离线制备链 scripts/pack_nail（O11 已裁决，不属任何在线服务），本文不得把这些计算移入 commerce。违反硬约束 block_and_revert；软约束 warn_and_log；认知不确定 escalate_human。交接 backend_forge 实现前，paid-once 重投幂等测试与 outbox 原子性测试必须列入验收闸。
