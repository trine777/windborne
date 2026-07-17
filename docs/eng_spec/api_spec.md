# Windborne · L2 Backend API Spec (per Bounded Context)

> Forged with NailForge `backend_eng_spec_forge.S0.1-E0-A0-L1` (pipeline a1→a2→(a3∥a4∥a5∥a6)→a7→a8→a9).
> **Contract source is DERIVED** — there is no `feature_contract_forge` artifact for windborne; the DTOs, error
> codes, and idempotency keys consumed here are **derived from the L2 DDD bundle** (`docs/ddd/design_doc.md` v1 +
> `design_doc_delta_v2.md` + `design_doc_delta_v3.md` + `ddd_contract*.yaml` + `repositories/*.yaml` +
> `handoffs/*.md`) and the locked L1 (`ARCHITECTURE.md §0`; early technical testimony now archived at
> `archive/design/TECH_DESIGN.v0.1.md`). `sign_off = "derived"`. See
> `be_spec_contract.yaml` and `backend_eng_spec.md §1` for the honest derived-contract declaration.
>
> Caller: **windborne**, Go + Gin, PostgreSQL **database-per-service**, NATS JetStream, hexagonal ports/adapters.
> Single-user station (no multi-tenant / team / RBAC / plan-tier). USDT payout is a **first-class P1**.

---

## 0. Conventions

- **Auth**: all `/v1/**` and `/me/**` routes are behind the Gateway; the Gateway validates the JWT and injects
  `X-Account-Id` to downstream services (downstream **trusts** the header). JWT = **EdDSA (Ed25519)**: signed by
  the **account** service's private key (`ACCOUNT_JWT_PRIVATE_KEY`), verified by the Gateway against
  `GATEWAY_JWT_PUBLIC_KEYS` (up to 2 keys in parallel, JWT header `kid` selects the verification key — dual-key
  rotation); access TTL = **15min** (env `JWT_ACCESS_TTL`, default 900s), no access revocation (✅已裁决 见
  SECURITY_DESIGN S1). Auth column values below:
  - `public` — no JWT (login / webhook / share-link product read);
  - `jwt` — valid access token required;
  - `jwt+owner` — JWT **and** the caller must own the target resource (ownership = `resource.account_id == X-Account-Id`);
  - `jwt+entitlement` — JWT **and** the caller holds an active entitlement for the target asset;
  - `internal` — service-to-service only (the Gateway **never** proxies `/internal/**`): auth = header
    `X-Internal-Token == env INTERNAL_TOKEN` + compose `internal` network isolation, **no mTLS in v0.2**
    (✅已裁决 见 SECURITY_DESIGN S4); the operator 面 lives on `/internal/ops/*` endpoints, not routed through
    the Gateway, same `X-Internal-Token` auth (✅已裁决 见 SECURITY_DESIGN S3; 端点契约见 §9);
  - `webhook-sig` — no JWT; authenticated by provider signature (V免签 md5 / BTCPay HMAC-SHA256).
- **Idempotency-Key column**:
  - `header:Idempotency-Key` — client-supplied UUID, deduped in a per-service `idempotency_keys` table
    (`dedup_window` shown per endpoint);
  - `body:<field>` — a business key in the request body is the dedup anchor (`order_no` / `ref_no` /
    `payout_no` / `(account_id,ref_no)`);
  - `provider:<field>` — provider event id is the dedup anchor for webhooks (`payId` / `invoiceId`);
  - `n/a (read)` — GET endpoints are naturally idempotent, no key.
- **tx**: transaction boundary of the **write** behind the endpoint (`isolation_level / tx_scope`); reads are
  `none`. One aggregate per transaction (DDD ADR-002); cross-aggregate effects fan out via the **outbox** in the
  same tx, then NATS. No synchronous external IO inside a tx (the one allowed sync hop is Forge→Wallet
  reserve/commit/release, modeled as `cross_aggregate` over REST and called **outside** the local tx).
- **Money** = decimal string + currency ∈ {CNY, USDT}; **Credits** = integer ≥ 0. DTO names are the DDD VOs/entities.
- All error responses share the shape `{ "error": { "code": "<ErrCode>", "message": "...", "detail": {...} } }`.
- **API 版本策略（✅已裁决）**: v0.2 单版本 `/v1` 前缀；破坏性变更须升 `/v2` 并双版本并行一个弃用期（P2 前不会发生）。

### 0.1 错误码 → HTTP 状态全站映射（✅已裁决 O4）

全站对外（`/v1/**`、`/me/**`）端点统一按此表回 HTTP 状态；`error.code` 为分支真相，HTTP 状态仅是载体。

| HTTP | error.code | 备注 |
|---|---|---|
| 202 | `DownloadPending` | 唯一以错误码形态出现的非错响应：`202 + Retry-After`（grant 在途，v3 ADR-013） |
| 400 | `ValidationError`（含 400 子码 `INTENT_REQUIRED` / `INTENT_TOO_LONG` / `UPLOAD_NOT_SUPPORTED`） | 请求形态不合法 |
| 401 | `AuthFailed`, `NonceExpired` | 既有 §1.1 语义（O4 未变更）；含 refresh 重用检测整族吊销后的 401 |
| 402 | `ErrInsufficient` | credits 不足（forge 受理拒绝） |
| 403 | `AssetNotEntitled`, `SkillNotOwned`; `AccountSuspended`（O4 未单列，按禁止语义归 403） | 权益 / 所有权 / 账号状态拒绝 |
| 404 | `ErrNotFound` | |
| 404 | `ProductDelisted` | 商品已下架对外不区分不存在（✅已裁决，关 G-06） |
| 409 | `IdentityConflict`, `NonceReplay`, `ForgeSessionClosed`, `ClarifyTurnStale` | |
| 409 | `SkillNotForged` | publish 前置守卫：artifact 未就绪（✅已裁决，关 G-06） |
| 410 | `Gone`, `AssetGone` | `AssetGone` = 权益 active 但 blob 已显式下架（SYSTEM_DESIGN buyer 下载 7 态） |
| 422 | `ErrTokenBudgetExceeded`, `ErrAmountMismatch` | |
| 423 | （登录锁定）**对外仍返回 `AuthFailed` 文案** | login_lockouts 连续失败 5 次锁 15min，不泄露锁定状态（SECURITY_DESIGN S6） |
| 429 | `TooManyActiveSessions` + gateway 限流 | |
| 500 | （内部错误） | message 不外泄内部细节 |
| 503 | `ProviderUnavailable`, `ForgeQueueSaturated`, `ObjectStoreUnavailable` | |

> 本表范围外：① `internal` 服务间端点以 `error.code` 分支为准（终态守卫 / 未知预留类 `ErrUnknownRes`/`ErrResNotHeld` 载 409，`ErrAmountSlotExhausted`/`ErrNoFreeQuota` 由调用方服务转译，不对公网暴露）；② `/webhooks/wechat` 响应契约特殊（HTTP 200 + literal `success`/`fail` body，payment_integration_spec §1.5），不适用本表；③ `RecommendationUnavailable` 随 Discovery P2 不部署。

### 0.2 分页规约（全站 cursor 分页 ✅已裁决 O3）

- 所有 GET 列表端点统一：`?cursor=<base64(created_at,id)>&limit=20`（limit 默认 20，max 100）。
- 响应 `{items: [...], cursor?: "<base64>"}`；`cursor` 缺省 = 无下一页。
- 排序 = keyset `(created_at, id)`（默认倒序，最新优先）；cursor 是不透明令牌，客户端不得解析。
- 适用面：§1 `/internal/ledger`、§2 `/internal/orders`、§4 `/internal/entitlements` + `/internal/access-log`、§5 `/internal/forge-jobs` + `/internal/skills`、§7 `/me/*` 列表读、§9 ops 列表读面。
- 不做 offset 分页；不加 version 列（并发统一走应用层 40001 冲突重试，✅已裁决 O2，见 ops_and_deploy.md）。

---

## 1. Account BC — Identity + Wallet (`account` svc, :8081)

### 1.1 Identity (commands + reads)

| Method | Path | Auth | Idempotency-Key | tx | Error codes | Req → Resp |
|---|---|---|---|---|---|---|
| POST | `/v1/auth/email/verification/start` | public | `body:email`（60s 同邮箱重发闸 + IP 简限） | `serializable / single_aggregate` (EmailVerificationChallenge issue) | `ValidationError`, `RateLimited`, `EmailUnavailable` | `{email}` → `200 {masked_email, expires_in:600, resend_after:60}`（✅2026-06-13 注册邮箱归属验证：6 位数字码，TTL 10min，最多 5 次尝试；已注册/未注册响应同形，已注册不发注册码；SMTP 未配置时 fail-closed 返回 `503 EmailUnavailable`） |
| POST | `/v1/auth/register` | public | `body:provider+provider_uid` (unique floor) | `serializable / single_aggregate` (EmailVerificationChallenge consume + Account) | `IdentityConflict`, `ValidationError`, `EmailVerificationRequired`, `EmailVerificationInvalid`, `EmailVerificationExpired` | `{provider, provider_uid, credential?, email_verification_code}` → `201 {account_id, jwt, refresh}`（✅R2-2 / 2026-06-13 修订：`provider=account` 时 `provider_uid` 必须为**邮箱**且必须先通过邮箱验证码；验证码消费一次性，错/过期/缺失均结构化错误；手机号已取消） |
| POST | `/v1/auth/login/password` | public | n/a (read-verify) | none | `AuthFailed`, `AccountSuspended` | `{provider_uid, password}` → `200 {jwt, refresh}` |
| POST | `/v1/auth/login/wallet/challenge` | public | `body:address` (nonce single-use) | `read_committed / single_aggregate` (Nonce issue) | `ValidationError` | `{address, chain}` → `200 {nonce, message, expires_at}`（✅2026-06-13 钱包绑定波：`message` = 服务端构造的规范签名文本 **域名+地址+nonce+过期时间**，verify 侧按同一模板重建后验签；`chain="evm"` 时地址必须为 `0x`+40hex，归一化小写存储） |
| POST | `/v1/auth/login/wallet/verify` | public | `body:address+nonce` (consumeOnce) | `serializable / single_aggregate` (Nonce consume) | `NonceReplay`, `NonceExpired`, `AuthFailed`, `AccountSuspended` | `{address, chain, nonce, signature}` → `200 {jwt, refresh}`（验签按 `chain` 分派：`evm` = EIP-191 personal_sign secp256k1 ecrecover（MetaMask / 币安 Web3 钱包）；其余回退 v0.2 ed25519 占位；TRON(TronLink) 适配 P1 待补） |
| POST | `/v1/profile/identities` | gateway 注入 `X-Account-Id`（BFF `POST /me/profile/identities` 下游，§7.2） | `body:address+nonce` (consumeOnce + uq_identity_provider) | `serializable / single_aggregate` (Nonce consume; Identity insert) | `ValidationError`(provider≠wallet/地址违形), `NonceReplay`, `NonceExpired`, `AuthFailed`(验签失败), `IdentityConflict`(409 地址已属他号), `AccountSuspended` | `{provider:"wallet", address, chain, nonce, signature}` → `200 {provider, provider_uid, linked_at}`（✅2026-06-13 钱包绑定波：登录态绑定钱包地址。**一地址至多属一账号**（uq_identity_provider），一账号可绑多地址；同账号重绑幂等返回既有行；写 IdentityLinked outbox） |
| POST | `/v1/auth/login/wechat` **「P1 deferred（个人主体资质前置, SECURITY_DESIGN S8）」** | public | `provider:code` | `serializable / single_aggregate` (Account) | `AuthFailed`, `ProviderUnavailable`, `AccountSuspended` | `{code}` → `200 {jwt, refresh, account_id}` |
| POST | `/v1/auth/refresh` | public | `body:refresh` (账本式轮换 — 一次一换，旧 refresh 立刻失效, `rotated_to` 消耗标记; SECURITY_DESIGN S2) | `serializable / single_aggregate` (refresh_tokens rotate) | `AuthFailed` (过期/未知; **重用检测**: 已消耗/已吊销 refresh → 该 family 整族吊销 + 401) | `{refresh}` → `200 {jwt, refresh}` |
| POST | `/v1/auth/logout` | public | `body:refresh` (revoke 幂等 — replay 返回 `200`) | `read_committed / single_aggregate` (refresh_tokens revoke) | (none — 幂等 `200`; SECURITY_DESIGN S2) | `{refresh}` → `200 {}` |
| POST | `/v1/auth/password/change` | jwt | n/a（验旧即守卫 — replay 时旧密码已失效 → `AuthFailed`） | `serializable / single_aggregate` (Credential + refresh_tokens family revoke) | `AuthFailed`(旧密码错), `ValidationError` | `{old_password, new_password}` → `200 {}`（验旧 → argon2id 写新 → **吊销该账号全部 refresh family** ✅已裁决 O10） |
| POST | `/v1/auth/password/reset` | public | `body:one_time_token`（单次消耗） | `serializable / single_aggregate` (Credential + refresh_tokens family revoke) | `AuthFailed`(token 无效/过期/已用), `ValidationError` | `{one_time_token, new_password}` → `200 {}`（token 由 **§S11 邮箱自助链或** operator `reset-credential` 签发，TTL **30min** 单次有效，见 §9.2；写新密码后同样吊销全部 refresh family ✅已裁决 O10） |
| POST | `/v1/auth/password/forgot` | public | `body:provider_uid`（重复请求=重签新码，旧码并存至各自 TTL；单次消费互斥不变） | `read_committed / single_aggregate` (OneTimeToken issue) | `ValidationError`（仅缺字段；**账号存在性永不泄露**） | `{provider_uid}` → 恒 `200 {}`（✅站主裁决 R2-3，SECURITY_DESIGN S11.2：邮箱账号→签发重置码+SMTP 发信；账号不存在/非邮箱标识→不发信响应同形；纳入 gateway 登录族限流 S6） |
| GET | `/internal/profile` | internal (gateway BFF `/me/profile` 下游读) | n/a (read) | none | `ErrNotFound` | `?account_id` → `200 {account_id, status, identities:[{provider, provider_uid, linked_at}]}`（★ ✅已裁决 关 G-01 收口：`/me/profile` 此前无下游契约，现开列） |

> `refresh` follows the **账本式轮换 (ledger-style rotating) `refresh_tokens`** semantics — one-shot rotation
> (`rotated_to`), family-wide revocation on reuse, revoke-on-logout, **30d** TTL (env `REFRESH_TTL`) — see
> SECURITY_DESIGN S2.
>
> **账号生命周期（✅已裁决 O10，关 G-66）**: v0.2 自助面只有改密（`password/change`）；找回 = operator 兜底
> （§9.2 `POST /internal/ops/accounts/:id/reset-credential` → 站主人工把 `one_time_token` 发给用户 →
> `password/reset` 公开端点）；注册邮箱归属验证已上线（S11.3）；注销不做（ADR-011）；suspend/unsuspend = operator 动作（§9.2）。

### 1.2 Wallet (commands + reads) — `reserve/commit/release` is the **only** sync wallet path

| Method | Path | Auth | Idempotency-Key | tx | Error codes | Req → Resp |
|---|---|---|---|---|---|---|
| POST | `/internal/wallet/reserve` | internal (Forge→Wallet) | `body:(account_id,ref_no)` → `reservations` | `serializable / single_aggregate` (Wallet) | `ErrInsufficient`, `ValidationError` | `{account_id, amount, ref_no}` → `200 {reservation_id, state:"held", expires_at}` |
| POST | `/internal/wallet/reserve-free` | internal (Forge→Wallet) | `body:(account_id,ref_no)` → `reservations` | `serializable / single_aggregate` (Wallet) | `ErrNoFreeQuota`, `ValidationError` | `{account_id, ref_no}` → `200 {reservation_id, state:"held", kind:"free", expires_at}` |
| POST | `/internal/wallet/commit` | internal | `body:reservation_id` (terminal-state guard) | `serializable / single_aggregate` (Wallet) | `ErrUnknownRes`, `ErrResNotHeld` | `{reservation_id}` → `200 {state:"committed"}` |
| POST | `/internal/wallet/commit-free` | internal | `body:reservation_id` (terminal-state guard) | `serializable / single_aggregate` (Wallet) | `ErrUnknownRes`, `ErrResNotHeld` | `{reservation_id}` → `200 {state:"committed", kind:"free"}` |
| POST | `/internal/wallet/release` | internal | `body:reservation_id` (terminal-state guard) | `serializable / single_aggregate` (Wallet) | `ErrUnknownRes`, `ErrResNotHeld` | `{reservation_id}` → `200 {state:"released"}` |
| POST | `/internal/wallet/release-free` | internal | `body:reservation_id` (terminal-state guard) | `serializable / single_aggregate` (Wallet) | `ErrUnknownRes`, `ErrResNotHeld` | `{reservation_id}` → `200 {state:"released", kind:"free"}` |
| POST | `/internal/wallet/credit` | internal (event-fulfilment only) | `body:(account_id,ref_no)` → `credit_ledger UNIQUE` | `serializable / single_aggregate` (Wallet) | (none — duplicate is a **no-op returning prior fact**) | `{account_id, amount, ref_no}` → `200 {balance, ledger_id}` |
| GET | `/v1/wallet/balance` | jwt+owner | n/a (read) | none | `ErrNotFound` | `?account_id` → `200 {balance, reserved, available, free_forge_quota}`（补 `free_forge_quota`，对齐 L3 `services/account-wallet/tech_design.md` §2.2） |
| GET | `/internal/ledger` | internal (gateway BFF `/me/wallet/ledger` 下游读) | n/a (read) | none | — | `?account_id&cursor&limit` → `200 {items:[{delta, reason, ref_no, at}], cursor?}`（§0.2 分页 ✅已裁决 O8） |

> Wallet credit is **never** open to external direct top-up (anti-fraud, L1 §3.3 / TECH_DESIGN §5); it is reached
> only by the recharge fulfilment saga consumer. `reserve/commit/release` are `internal` because only the Forge
> service calls them synchronously while the user waits for a forge result. Free-forge endpoints do not change
> `balance`/`reserved`; `commit-free` consumes `wallets.free_forge_quota` exactly once, while `release-free` leaves
> the quota intact.

---

## 2. Commerce BC (`commerce` svc, :8082)

| Method | Path | Auth | Idempotency-Key | tx | Error codes | Req → Resp |
|---|---|---|---|---|---|---|
| GET | `/v1/products/:id` | public | n/a (read) | none | `ErrNotFound`, `ProductDelisted` | → `200 Product{id, kind, price, currency, asset_ref?, grant_spec, purchasable}`（`currency` 补齐对齐 commerce L3 §2.1；`grant` 列因 PostgreSQL 保留字改名 `grant_spec`，DTO 同步 ✅已裁决 O7） |
| GET | `/v1/recharge/preview` | public | n/a (read) | none | `ValidationError` | `?amount=N` → `200 {amount_rmb, credits, discount_label, forge_times, usdt_amount}`（充值自填金额权威报价 ✅站主裁决 2026-06-13；折扣/积分/USDT 取整单源 = `backend/internal/shared/pricing`，前端只读不自算。`amount` 越界/非法 → `ValidationError` 400） |
| POST | `/v1/orders` | jwt | `header:Idempotency-Key` + `body:product_id(+amount)` → `orders UNIQUE(order_no)` | `read_committed / single_aggregate` (Order; emits OrderPlaced) | `ProductDelisted`, `ErrAmountSlotExhausted`, `ValidationError`, `ProviderUnavailable` (503, ✅已裁决 payment_integration_spec P5) | `{product_id, provider, amount?}` → `201 Order{order_no, status:"placed", amount, currency, pay_info}`（`provider ∈ {wechat_vmq, usdt_btcpay, usdt_bsc}` **必传** ✅O5；`amount` 为**自填充值金额**可选项，仅 `credits_pack` 生效:服务端按 ¥5–¥50000/≤2 位小数校验并据此定价,折扣与到账积分一律**后端按金额算,不接受前端传积分/折扣**(防篡改);非 credits_pack 传 amount → `ValidationError`;空 amount = 用商品固定价,向后兼容） |
| GET | `/v1/orders/:order_no` | jwt+owner | n/a (read) | none | `ErrNotFound` | → `200 Order{order_no, status, amount, currency, snapshot, pay_info?}`（`currency` 补齐对齐 commerce L3 §2.1；`status=placed` 时含 `pay_info` 透传 ✅已裁决 B1，形见下注） |
| POST | `/internal/orders/:order_no/mark-paid` | internal (PaymentSettled consumer) | `body:order_no` (paid-once) | `read_committed / single_aggregate` (Order) | (idempotent no-op on replay) | `{paid_amount}` → `200 Order{status:"paid"}` |
| GET | `/internal/orders/by-asset` | internal (entitlement 202/403 判定调用方) | n/a (read) | none | `ErrNotFound` (404 = 该账号无此资产的已付订单) | `?account_id&asset_ref` → `200 {order_no, status, paid_at?}`（✅已裁决 O6：是否给 202 `DownloadPending` 由 entitlement 依此判定） |
| GET | `/internal/orders` | internal (gateway BFF `/me/orders` 下游读) | n/a (read) | none | — | `?account_id&cursor&limit` → `200 {items:[Order{order_no, kind, status, amount, at}], cursor?}`（§0.2 分页 ✅已裁决 O8） |

> Order status machine: `placed → paid → fulfilled` plus `placed → expired` (on `PaymentIntentExpired`, frees the
> amount slot). In-flight orders for a now-unpublished skill are **honored** to completion (v3 unpublish cascade).
> v0.2 product kind is exactly `{credits_pack,nail_pack}`. `OrderFulfilled{account_id, kind, ref, amount_rmb?,
> asset_ref?}` fans out as fulfilment exits: `credits_pack -> kind=credits` consumed by account, where credits are
> computed from `amount_rmb`; `nail_pack -> kind=file` consumed by entitlement.
>
> **pay_info 统一形（✅已裁决 2026-06-11 前端收口波 B1）**: `POST /v1/orders` 的 201 响应与 `GET /v1/orders/:order_no`
> 在 `status=placed` 时的响应均含 `pay_info = {pay_amount: string, qr?: string, checkout_link?: string,
> is_auto?: 0|1, expires_at: timestamptz}`。`pay_amount` = **用户应付精确额**（CNY 轨 = V免签 `reallyPrice`；
> USDT 轨 = base+δ，6dp）；`order.amount` = **商品标价（不含尾差）**——**应付额单源 = `pay_info.pay_amount`**
> （关闭：收银台刷新丢 QR、前端按 amount 付款导致 USDT 少付 δ 的风险）。来源 = payment `POST /internal/intents`
> 201 响应（payment_integration_spec §1.7/§2.2 组装），下单时存入 `orders.pay_info` jsonb 列
> （migration_plan §2.2），读端点 placed 态直接透传；非 placed 态不返回该字段。
>
> **Provider 外呼失败（✅已裁决 payment_integration_spec P5）**: 下单链 commerce→payment `CreateIntent` 在 tx 外调
> provider 开票；失败时 payment 回 `503 ProviderUnavailable`，本端点对客户原样 503，order 留 `placed` 由既有
> expire sweep 收尾，客户重新下单。`nail_pack` 商品 seed（含 `asset_ref` 与 `grant_spec`）由站主离线制备链写入
> （✅已裁决 O11，见 ops_and_deploy.md 制备工具链）。

---

## 3. Payment BC (`payment` svc, :8083) — webhooks, intents, payout

### 3.1 Intent + webhooks (collect, P0)

| Method | Path | Auth | Idempotency-Key | tx | Error codes | Req → Resp |
|---|---|---|---|---|---|---|
| POST | `/internal/intents` | internal (Commerce→Payment sync) | `body:order_no` → `payment_intents` | `serializable / single_aggregate` (PaymentIntent + AmountLock); provider 开票 = `per_external_call`，**tx 外** | `ErrAmountSlotExhausted`, `ProviderUnavailable` (503: 开票失败 → intent 置 `failed_provision` + 释放 amount_lock，✅已裁决 payment_integration_spec P5/X14 §1.7) | `{order_no, expected_amount, provider}` → `201 {intent_id, provider_ref, pay_info, expires_at}` |
| GET | `/webhooks/wechat` | webhook-sig (md5) | `provider:payId` | `serializable / single_aggregate` (PaymentIntent) | `SignatureInvalid`, `ErrAmountMismatch`→quarantine | V免签 GET query params → **literal `success`** body (UTF-8)（方法 POST→**GET** ✅已裁决 O12，X3 实锤：V免签 notify 以 GET query string 传参，payment_integration_spec §1.5；front-proxy/gateway 直通 raw query 不重写）；**仅 V免签兜底轨使用** |
| POST | `/webhooks/wechatpay` | webhook-sig (微信支付公钥 RSA-SHA256 头签 + APIv3 AES-256-GCM resource 解密) | `provider:out_trade_no`（= CNY 轨 payId） | `serializable / single_aggregate` (PaymentIntent) | 401 验签失败（微信将重试）、404 官方轨未配置 | 官方微信支付 APIv3 notify（`TRANSACTION.SUCCESS` 加密 envelope）→ `200 {"code":"SUCCESS"}`；验签头 `Wechatpay-Serial/Timestamp/Nonce/Signature`（±5min 时间窗）；解密后 `out_trade_no` 反查 intent，`amount.total`（分→2dp 元）入 settle-once；重放 = noop ack（2026-06-13 官方接入，gateway raw 反代不重写 body） |
| POST | `/webhooks/usdt` | webhook-sig (HMAC-SHA256 raw bytes) | `provider:invoiceId` | `serializable / single_aggregate` (PaymentIntent) | `SignatureInvalid`, `ErrAmountMismatch`→quarantine | BTCPay `InvoiceSettled` raw body → `200` |
| GET | `/internal/intents/:intent_id` | internal | n/a (read) | none | `ErrNotFound` | → `200 {intent_id, order_no, provider, provider_ref, state, expected_amount, paid_amount?, mismatch_kind?, expires_at}`（不返回 ops-only raw hash / webhook attempts / review fields） |

> Webhook settle invariants: **settle-once** + **exact amount-match** + **signature-verified**. A sig-valid but
> non-exact payment goes to `mismatched (quarantine)` + `PaymentAmountMismatched{kind}` + operator escalation —
> **silent settle is forbidden** (financial control, v3 ADR-010). On settle, emits `PaymentSettled{order_no}`.
>
> **CNY 轨双适配器（2026-06-13 官方接入）**: provider wire 名保持 `wechat_vmq` 不变（commerce 入参/DB CHECK/前端
> 不动），payment 进程内按 WECHATPAY_* 配置选择适配器：官方微信支付 APIv3 Native（优先）或 V免签（兜底）。官方轨
> `out_trade_no = payId`（intent uuid base64url + attempt 后缀，≤32 字符），下单 = `POST /v3/pay/transactions/native`
> → `code_url` 进 `pay_info.qr`；金额精确无尾差（`pay_amount == order.amount`，`is_auto=0`）；查单兜底 =
> `GET /v3/pay/transactions/out-trade-no/:id`（poller 同 VMQ 走 `GetOrder` 端口，`SUCCESS/REFUND`→paid、
> `CLOSED/REVOKED/PAYERROR`→镜像过期）。退款 = 适配器层骨架（`POST /v3/refund/domestic/refunds` 已签名实现，
> 无 HTTP 路由，v0.2 人工触发）。

### 3.2 Payout (USDT, first-class P1)

| Method | Path | Auth | Idempotency-Key | tx | Error codes | Req → Resp |
|---|---|---|---|---|---|---|
| POST | `/v1/payout` | jwt+owner (operator/self) | `header:Idempotency-Key` + `body:payout_no` → `payouts UNIQUE` | `serializable / single_aggregate` (Payout) | `ErrInsufficientHotWallet`, `AddressFlagged`, `ValidationError` | `{payout_no, to_address, amount}` → `202 Payout{payout_no, state:"requested"}` |
| GET | `/v1/payout/:payout_no` | jwt+owner | n/a (read) | none | `ErrNotFound` | → `200 Payout{state, tx_hash?, confirmations, reason?}` |
| POST | `/internal/payout/:payout_no/confirm` | internal (confirmation poller) | `body:payout_no` (debit-once on confirmed) | `serializable / single_aggregate` (Payout + hot-wallet ledger) | `ErrResNotHeld`-style state guard | `{confirmations}` → `200 {state:"confirmed"}` |

> Payout state machine `requested → signing → broadcast → confirmed | failed | frozen`; the hot wallet is
> **debited exactly once, only on `confirmed`** (v3 ADR-009). Refunds are v0.2-descoped and handled by manual
> email/operator process outside the system; no `/v1/refund` endpoint or `refunds` table is shipped. TRON SDK lives
> only in `payment/infra` (ACL `PayoutProvider`).

---

## 4. Entitlement BC (`entitlement` svc, :8084) — incl. asset delivery

| Method | Path | Auth | Idempotency-Key | tx | Error codes | Req → Resp |
|---|---|---|---|---|---|---|
| GET | `/v1/entitlements/check` | jwt+owner | n/a (read) | none | `ErrNotFound` | `?kind&ref` → `200 {active:bool, validity?}` |
| POST | `/internal/entitlements/grant` | internal (OrderFulfilled consumer) | `body:(account_id,kind,ref)` → `entitlements UNIQUE` | `read_committed / single_aggregate` (Entitlement) | (idempotent no-op on replay) | `{account_id, kind:"asset", ref}` → `200 Entitlement{id, status:"active"}` |
| GET | `/v1/assets/:asset_ref/download` | **jwt+entitlement** | n/a (read; signs URL) | none (audit event via outbox) | `AssetNotEntitled` (403), `DownloadPending` (202) | → `302`/`200 {signed_url, expires_at}` + `AssetAccessIssued` |
| POST | `/internal/assets/assetize` | internal (gateway BFF `/me/skills/:id/assetize` 编排) | `body:(account_id,asset_ref)` → `entitlements UNIQUE` + `asset_details` PK | `read_committed / single_aggregate`（一事务：Grant 幂等 + asset_details upsert） | `ValidationError` | `{account_id, asset_ref, source_skill_id?, title, summary?, category?, tags?, positioning?}` → `200 {asset_ref, title, summary?, category, tags, positioning?, source_skill_id?, granted_at, updated_at}`（首次插入发 `AssetGranted` E18；详见 skills_rename_assetize_spec §B） |
| GET | `/internal/assets` | internal (gateway BFF `/me/library/detail` 下游读) | n/a (read; nail 包另读对象存储 `manifest.json`) | none | `AssetNotEntitled` (403), `ValidationError` | `?account_id&asset_ref` → `200` 资产详情（无 active 权益 → 403；有权益无 asset_details → 最小详情，前端 catalog 兜底标题）。**nail 包资产**（`asset_ref` 形如 `skills/<forge_id>/nail_pack.zip`）附 `manifest:{files:[{path, bytes, sha256, mode?, role?}]}`：来源 = 锻造时 forgeworker 落库的 Go 自有 `skills/<forge_id>/manifest.json` 对象（由 asset_ref 派生 sibling key 读取，复用既有清单不重算 sha256）；非 nail 包资产 / 旧包无 manifest 对象 / 对象存储不可达 → 优雅省略 `manifest`（绝不报错，前端回落标准化结构描述）。owner 鉴权同 detail（先校验 active 权益再读 manifest，无权益绝不泄露文件清单） |
| GET | `/internal/entitlements` | internal (gateway BFF `/me/library` 下游读) | n/a (read) | none | — | `?account_id&cursor&limit` → `200 {items:[{asset_ref, granted_at, title?, summary?, category?, tags?, positioning?, source_skill_id?}], cursor?}`（§0.2 分页 ✅O8；**enrich**：LEFT JOIN `asset_details`，资产化条目带表单字段，缺省省略走前端 catalog 兜底） |
| GET | `/internal/access-log` | internal (gateway BFF `/me/downloads` 下游读) | n/a (read) | none | — | `?account_id&cursor&limit` → `200 {items:[{asset_ref, issued_at}], cursor?}`（`AssetAccessIssued` 审计读面，§0.2 分页 ✅已裁决 O8） |

> **Buyer download authorization** (`jwt+entitlement`): three outcomes (v3 ADR-013):
> active asset entitlement → **sign URL** + `AssetAccessIssued`; paid file order with grant in flight → **202
> `DownloadPending` + `Retry-After`**; no entitlement and no paid order → **403 `AssetNotEntitled`**.
> Asset entitlements are **perpetual** and are **not** revoked when the skill is unpublished.

---

## 5. Forge BC (`nailforge` svc, :8085) — forge jobs + skill persistence + publish

| Method | Path | Auth | Idempotency-Key | tx | Error codes | Req → Resp |
|---|---|---|---|---|---|---|
| POST | `/v1/forge` | jwt | `header:Idempotency-Key` → `forge_jobs` + `brief_hash` | `read_committed / cross_aggregate` (ForgeJob tx1: `status=queued` + outbox `ForgeRequested`; Wallet reserve over REST **outside** tx) | `400 (INTENT_REQUIRED\|INTENT_TOO_LONG\|UPLOAD_NOT_SUPPORTED)`, `ErrTokenBudgetExceeded` (422), `ErrInsufficient` (402), `TooManyActiveSessions` (429), `ForgeQueueSaturated` (503) | `{intent_brief, materials_ref?, attachment_draft_id?}` → `202 {forge_id, status:"queued"}`（async; poll — SSE deferred to P1）。`attachment_draft_id` = 预上传附件聚合（forge-0008 §A），受理后原子绑定该 draft 名下该账户未绑定附件；绑定失败非致命（无附件续锻） |
| POST | `/v1/forge/attachments` | jwt | n/a（multipart；附件 id 唯一防重复） | `single_aggregate` (forge_attachments) | `400 ValidationError`, `UPLOAD_NOT_SUPPORTED`（类型/大小越界）, `ObjectStoreUnavailable` (503) | `multipart {file, draft_id?}` → `201 {draft_id, attachment{id, filename, content_type, kind, size_bytes}}`（forge-0008 §A：首传无 `draft_id` 由后端生成，后续聚合同一 draft；`kind=text` 正文抽取入流水线，`kind=binary`(pdf/图片) 仅记元信息）。默认上限：单文件 `FORGE_ATTACHMENT_MAX_BYTES`(5MiB)、每 draft `FORGE_ATTACHMENT_MAX_COUNT`(5) |
| GET | `/v1/forge/attachments` | jwt | n/a (read) | none | `ValidationError` | `?draft_id` → `200 {items:[{id, filename, content_type, kind, size_bytes}]}`（账户软隔离：仅返本人该 draft 附件） |
| DELETE | `/v1/forge/attachments/:id` | jwt+owner | n/a (naturally idempotent) | `single_aggregate` | `ErrNotFound`（越权/已绑定/不存在统一返 404 不泄存在性） | → `200 {deleted:true}`（仅未绑定附件可删） |
| GET | `/v1/forge/:id` | jwt+owner | n/a (read) | none | `ErrNotFound` | → `200 ForgeJob{id, status, phase?, progress, steps[], flags, acceptance_state, skill_id?, intent_brief?, fail_reason?, fail_detail?, reservation_kind?, estimated_wait?, pending_clarify?, attachments?, created_at}`；`intent_brief` = 用户原始意图回显（B-intent，详情页展示/重锻预填）；`fail_detail` = 终态失败实质说明（forge_order_loop_spec §A-2：`escalate_abort` 时携最后一次 earth critique 摘要，源自终态 `fail_release` step summary 的 `detail`）；`reservation_kind ∈ {free,paid}` = 本炉持有的计费类型（释放后仍保留，前端据此条件化失败文案 B-1）；`pending_clarify` = `{turn_id, questions:[string], asked_at}`（仅 `status=clarifying` 出现，forge-0008 §B）；`pending_decomposition` = 分解选择闸（forge_order_loop_spec §13.4，confirm-gate 契约，见下）`{packages:[{title, responsibilities?:[string]}], proposed_count, current_tier:{count, units, credits, over_limit}, packages_per_unit, max_units, max_packages, unit_credits}`（仅 `status=clarifying` 且分解计划 N>每档包数时出现，与 `pending_clarify` 互斥）；`decomposition` = 已决/待决分解计划回显 `{packages, proposed_count, status:"pending"|"decided", selected_indices?, billed_count?, billed_units?, credits?}`（时间线展示 N 个独立包 + 计费档位）；`attachments` = `[{id, filename, content_type, kind, size_bytes}]`（本炉绑定的用户附件，forge-0008 §A）；`progress` = `{current_node?, nodes_done:[{node, at}], reforge_round:{round, max}, tokens_spent, updated_at?}` — 全部由既有 `forge_steps` 落库数据派生（worker 每个 LLM 节点先报 `started` 再报 `ok`，上报协议未变）：`current_node` = 最近一次回调的节点（含进行中心跳）、`nodes_done` = 按序 ok 完成记录（fire/earth 重锻轮次会重复出现）、`reforge_round.round` = 第 N 次 fire 尝试（0=未到 fire）/`max` = `MAX_REFORGE`+1、`tokens_spent` = 各 step token 上报累计、`updated_at` = 最近一次节点流转时间 |
| POST | `/v1/forge/:id/abandon` | jwt+owner | n/a (naturally idempotent — replay on a terminal job returns its current status) | `read_committed / cross_aggregate` (ForgeJob; Wallet release over REST **outside** tx) | `ErrNotFound` | `{}` → `200 {status:"rejected"\|"failed"}`; v0.2, idempotent: `pending/queued → rejected` (zero billing or release), `forging` → routed to `fail_release`, terminal → `200` current state (FORGE_DOMAIN_RESOLUTION R7) |
| POST | `/v1/forge/:id/clarify` | jwt+owner | `body:turn_id`（stale-turn guard） | `read_committed / cross_aggregate`（ForgeJob `clarifying→queued` + clarify_turn settle 同 tx；Wallet 不动——澄清零扣费） | `ErrNotFound`, `ForgeSessionClosed` (409, 非澄清态/终态), `ClarifyTurnStale` (409, 非最新 pending turn), `ValidationError` | `{turn_id, answer?, skip?}` → `200 ForgeJob`（forge-0008 §B：回答/跳过均零扣费，job 回 `queued` 并以 `clarify_round` 去重重投，worker 从 wind 携答案续锻） |
| POST | `/v1/forge/:id/decomposition` | jwt+owner (`header:X-Account-Id`) | n/a（决策天然幂等：已决/已重投后非 `clarifying` 态重放返当前态） | `read_committed / cross_aggregate`（ForgeJob `clarifying→queued` + decomposition settle 同 tx；Wallet 多预留在 tx 外按 REST 逐个 Reserve，全有或全无） | `ErrNotFound`, `ForgeSessionClosed`(409, 非澄清态/无开启闸), `DECOMP_OVER_LIMIT`(400, continue/subset 超 max_packages 上限), `ErrInsufficient`(402, 付费预留不足——闸保持打开供裁剪), `ValidationError` | `{action:"continue"|"subset", keep_indices?:[int]}` → `200 ForgeJob`（forge_order_loop_spec §13.4：`continue` 对全部 N 计费、`subset`+`keep_indices` 保留 ≤max_packages 个包按裁后档位计费；决策后置 `decomposition.status=decided`、按档位放置额外 500 付费预留单元、job 回 `queued` 以 `clarify_round+1` 去重重投；计费 commit 仍在 engrave） |
| POST | `/v1/skills/:id/publish` | jwt+owner | `header:Idempotency-Key` | `read_committed / single_aggregate` (Skill) | `SkillNotOwned`, `SkillNotForged`, `ValidationError` | `{list_price}` → `200 Skill{id, publish_state:"published", list_price}` + `SkillPublished` |
| POST | `/v1/skills/:id/unpublish` | jwt+owner | `header:Idempotency-Key` | `read_committed / single_aggregate` (Skill) | `SkillNotOwned` | → `200 Skill{publish_state:"unpublished"}` + `SkillUnpublished` |
| POST | `/v1/skills/:id/rename` | jwt+owner (`header:X-Account-Id`) | n/a (天然幂等) | `read_committed / single_aggregate` (Skill) | `SkillNotOwned`, `ValidationError` | `{name}`（trim 非空、≤80 runes）→ `200 {id, name, version}`（同写 `skills.manifest["name"]` 与 `name` 列，版本不变；不发事件；详见 skills_rename_assetize_spec §A） |
| GET | `/internal/skills/:id/artifact-url` | internal (owner-resolved) | n/a (read; signs URL) | none | `ErrNotFound` | → `200 {signed_url, expires_at}` |
| GET | `/internal/forge-jobs` | internal (gateway BFF `/me/forge-jobs` 下游读) | n/a (read) | none | — | `?account_id&cursor&limit` → `200 {items:[{id, status, created_at, skill_id?}], cursor?}`（§0.2 分页 ✅已裁决 O8） |
| GET | `/internal/skills` | internal (gateway BFF `/me/skills` 下游读) | n/a (read) | none | — | `?account_id&cursor&limit` → `200 {items:[{id, name, version, publish_state, list_price, created_at}], cursor?}`（§0.2 分页 ✅已裁决 O8） |
| GET | `/internal/skills/:id` | internal (gateway BFF `/me/skills/:id` detail 下游读) | n/a (read) | none | `ErrNotFound` | → `200 Skill{id, account_id, name, version, manifest, artifact_ref?, publish_state, doc_status, bundle_state, forge_job_id, created_at}`（owner 校验由 gateway 持 `X-Account-Id` 前置比对 `skills.account_id`——返回体含 `account_id` 供比对；★ ✅已裁决 关 G-01 收口） |

**P1 deferred：SSE 未注册，v0.2 只提供 poll。**

`GET /v1/forge/:id/stream` 当前不在 HTTP registrar 中，请求返回 404。未来实现 SSE 时必须连同 owner 鉴权、单调 event id、`Last-Event-ID` replay 和连接容量测试一起交付，不能先注册占位 handler。

> **`/v1/forge/:id/clarify` 已落地（forge-0008 §B）** — 原 P1 deferred 的澄清交互本次实现（poll 取代 SSE）。状态机扩
> `clarifying`（pre-charge 等待态）：worker 在 wind+materials 后由澄清路由 LLM 判定意图是否过模糊；需澄清则回调
> `/internal/forge/:id/clarify-request` 落 pending turn 并把 job 翻 `clarifying`（预留不释放、零扣费），ack 当前消息。
> 用户经 `/v1/forge/:id/clarify` 回答/跳过 → job 回 `queued` 并以 `clarify_round` 去重重投 JetStream；超时
> （`CLARIFY_DEADLINE`，默认 24h）未答由 clarify sweeper 释放预留并 `rejected(clarify_timeout)`。意图清晰时路由判定不澄清，
> 「一把过」体验不变；`CLARIFY_ENABLED=false` 或 `CLARIFY_MAX_ROUNDS` 用尽则直通。SSE 仍为未注册的 P1 deferred 能力。

> **Forge job → Wallet linkage** (v0.2 已裁决，见 FORGE_DOMAIN_RESOLUTION R2/R4): on `POST /v1/forge` the service
> runs the D2 shape gate (`INTENT_MAX_CHARS`=4000 → `400 INTENT_TOO_LONG`) and the L0 acceptance token gate
> (`est > FORGE_TOKEN_BUDGET` → `422 ErrTokenBudgetExceeded`, zero billing), then calls
> `wallet.reserve-free(ref=forge_id)` when `free_forge_quota > 0`, otherwise `wallet.reserve(500, ref=forge_id)`
> (`ErrNoFreeQuota` auto-downgrades to the paid reserve). Insufficient credits → `402 ErrInsufficient` and the job
> is **rejected** (never enters `forging`). Acceptance success → `forge_jobs(status=queued, queued_at=now)` +
> outbox `ForgeRequested` + enqueue, answered `202 {forge_id, status:"queued"}`; the worker's first phase callback
> flips `queued → forging`. Pipeline success → `commit`/`commit-free`; failure/TTL → `release`/`release-free` —
> both executed **by the control plane** on `POST /internal/forge/:id/billing` (§5.2; the worker never calls
> Wallet directly). A TTL sweep emitting
> `CreditsReleased{cause=ttl_sweep}` drives `ForgeJob forging → failed(reason=ttl_release)` (v3 GAP-T), and a late
> `Commit` after release is rejected by the terminal-state guard.

### 5.1 ★ Skill persistence + owner-retrieval vs buyer-download (the interface gap)

- **Persistence** (`forge_db`): `forge_jobs` + `forge_steps` + `skills(id, account_id=owner, forge_job_id, name,
  version, manifest jsonb, artifact_ref, publish_state, list_price, created_at)`. The **artifact bytes** live in
  the **shared object store** (key = `artifact_ref`); the DB stores only the handle (zero extra storage — the same
  blob is the buyer's `asset_ref`). See `migration_plan.md §6`.
- **包形态交付**（forge_order_loop_spec §11，v0.6）：产物 = nail 包（agent 可运维项目文件夹）。对象布局
  `skills/<forge_id>/` 前缀逐文件（`SKILL.md` 任务契约 + `AGENTS.md` agent 运维上下文 + `README.md` 人类层 +
  可选附加文件）+ Go 产 `manifest.json`（`{name, version, forge_id, entry, agent_context, files:[{path,bytes,sha256}],
  spec, generated_at}`）+ **`nail_pack.zip`**（整包归档）。`artifact_ref` 指 zip——owner/buyer 两条下载路径外形不变
  （单 URL = 整包）；water 成功后同 key 重打 zip（含 README），`artifact_ref` 不变。旧产物 `bundle.json` 退役，
  既有 skill 行的 artifact_ref 不迁移（照常签名）。
- **Two authorization paths to the same signed URL** — distinct authority, same delivery:

  | Path | Endpoint | Authority predicate | Signs URL when |
  |---|---|---|---|
  | **Owner retrieval** | `GET /me/skills/:id/download` (BFF) → `GET /internal/skills/:id/artifact-url` | `skills.account_id == X-Account-Id` (**ownership**) | the caller owns the skill row, regardless of any purchase/entitlement |
  | **Buyer download** | `GET /v1/assets/:asset_ref/download` | active `kind=asset` entitlement for `(account_id, asset_ref)` (**asset right**) | the caller bought the file (entitlement granted), even though they do **not** own the skill |

  Both ultimately call `ObjectStorePort.SignGetURL(ref, ttl=10m)`, but the **authorization decision differs**:
  owner retrieval checks the `skills` table owner column; buyer download checks the `entitlements` table for an
  active asset right and applies the 202-vs-403 disambiguation. An owner who never "bought" their own skill can
  still retrieve it; a buyer who never forged it can still download it. Neither path revokes on unpublish.

### 5.2 Internal forge callbacks (forge-worker ↔ control plane) — schema per FORGE_DOMAIN_RESOLUTION R7

| Method | Path | Auth | Idempotency-Key | tx | Error codes | Req → Resp |
|---|---|---|---|---|---|---|
| POST | `/internal/forge/:id/phase` | internal (forge-worker → nailforge) | `(forge_id, node, phase_seq)` — out-of-order (`phase_seq` < last seen) dropped with `200`; `terminal` deduped | `read_committed / single_aggregate` (ForgeJob + `forge_steps`) | (none — replays/out-of-order answered `200`) | `{phase: enum6, node: enum9, phase_seq: int, state: "started"\|"ok"\|"error", terminal: bool, forge_state_summary?: object, skill_payload?: {name,version,manifest,artifact_ref,doc_status,bundle_state}, fail_reason?: string, tokens?: {prompt_tokens,completion_tokens,prompt_cache_hit_tokens,prompt_cache_miss_tokens,model,cost_usd,price_card_as_of}}` → `200 {accepted:true}`（tokens 形 ✅payment_integration_spec §3.3） |
| POST | `/internal/forge/:id/billing` | internal (forge-worker → nailforge) | `body:idempotency_key` = `"<forge_id>:<action>:<attempt_group>"` | control-plane chain per FORGE_DOMAIN_RESOLUTION R2 (commit: account.commit → `tx-intent` `forge_commit_intents` → `tx-main` skills + forge_jobs + outbox; release: account.release → forge_jobs(failed) + outbox) | `ErrResNotHeld`, `ErrUnknownRes` (4-class response disposition incl. timeout requery — SYSTEM_DESIGN 土域 §4) | `{action: "commit"\|"commit_free"\|"release"\|"release_free", idempotency_key: "<forge_id>:<action>:<attempt_group>"}` → `200 {billing_state}` |
| GET | `/internal/forge/:id/billing-state` | internal (forge-worker reserve-guard + 看门狗 requery) | n/a (read) | none | `ErrNotFound` | — → `200 {billing_state: "none"\|"reserved"\|"committed"\|"released", reservation_id?, kind?: "paid"\|"free"}` (REC-3 crash requery; rebuilt with the account terminal state as truth) |
| POST | `/internal/forge/:id/acceptance` | internal (forge-worker → nailforge, post-water 终局验收) | n/a (idempotent re-verify: same flags ⇒ same verdict) | `read_committed / single_aggregate` | `ErrNotFound` | `{}` → `200 {acceptance_state: "accepted"\|"failed", missing_flags?: []}`（校验 7 个完成 flag 齐全；failed = 人工介入面，已交付物不回滚 — forge_order_loop_spec） |
| GET | `/internal/materials/search` | internal (forge-worker materials node → nailforge, 原料场 RAG) | n/a (read) | none | — | `?q&limit&category?` → `200 {items:[{id, source, title, category, excerpt, content, score}]}`（v0.4 = 混合检索：category/ip_grade 预过滤 → FTS top-50（AND→OR-token→ILIKE 三级）+ pgvector top-50（BGE-M3 查询向量，HNSW cosine，块命中折返父矿）→ RRF 融合 → top-N；embedding 服务缺位/失败优雅降级纯 FTS（WARN），外形不变；恒过滤 `ip_grade='commercial'` **且 `review_status='approved'`**——internal_only 与 pending_review/rejected 两通道均不出锻造检索面（蒸馏矿复核闸，§10.5）；`category` 取闭集 quality_source/domain_reference/generic，非法 400；`content` 截断 6k 字符供转换器蒸馏，forge_order_loop_spec §8.4/§9.4） |
| GET | `/internal/forge/:id/attachments` | internal (forge-worker → nailforge, 用户附件读取 forge-0008 §A) | n/a (read) | none | — | → `200 {items:[{id, filename, content_type, kind, size_bytes, extracted_text?}]}`（`kind=text` 携 `extracted_text` 供 worker 注入 prompt 上下文；`kind=binary` 仅元信息——LLM 不机读，nail manifest `user_attachments` 标注 `machine_read=false`） |
| POST | `/internal/forge/:id/clarify-request` | internal (forge-worker 澄清路由 → nailforge, forge-0008 §B) | n/a（同 forge_id 落新 turn_seq；非澄清前置可重复） | `read_committed / cross_aggregate`（ForgeJob `→clarifying` + clarify_turn pending 同 tx） | `ErrNotFound`, `ForgeSessionClosed`（终态/done）, `ValidationError`（空 questions） | `{questions:[string]}` → `200 {turn_id, turn_seq, questions, status:"pending"}`（job 翻 `clarifying`，预留不释放——零扣费） |
| GET | `/internal/forge/:id/clarify-turns` | internal (forge-worker → nailforge, 澄清历史 forge-0008 §B) | n/a (read) | none | — | → `200 {items:[{turn_seq, questions, answer?, status}]}`（worker 折叠 answered/skipped 答案入 wind 上下文并计已用轮次） |
| POST | `/internal/forge/:id/decompose` | internal (forge-worker decompose 节点 → nailforge, forge_order_loop_spec §13.4) | n/a（幂等：已决计划重放返已决档位不重开闸） | `read_committed / cross_aggregate`（ForgeJob decomposition 落库；N>每档包数时 `→clarifying`） | `ErrNotFound`, `ForgeSessionClosed`（终态）, `ValidationError`（空 packages） | `{packages:[{title, responsibilities?:[string]}]}` → `200 {proposed_count, billed_units, billed_count, gate_required, over_limit, status:"pending"|"decided"}`（N≤每档包数 → 自动 `decided`、worker 直通 fire；N>每档包数 → `gate_required=true`、job 翻 `clarifying`、worker 暂停） |
| GET | `/internal/forge/:id/decomposition` | internal (forge-worker resume 读已决计划 → nailforge) | n/a (read) | none | `ErrNotFound` | → `200 {packages, proposed_count, status, selected_indices?, billed_count?, billed_units?}`（worker resume 时读已决计划，把保留的包范围折进 fire 上下文，**不重新提案**） |
| POST / GET | `/internal/ops/materials` | internal ops（原料入库/盘点） | upsert on `(source, external_id)` | `read_committed` | `ValidationError`（category/ip_grade/review_status/origin 闭集外亦 400） | POST `{source, external_id, title, description?, content, tags?, category?='generic'\|'quality_source'\|'domain_reference', ip_grade?='commercial'\|'internal_only', review_status?='approved'\|'pending_review'\|'rejected'（缺省 approved）, origin?='human'\|'machine_distilled'（缺省 human）, distilled_from?: uuid[], origin_request_id?: uuid}` → `200 {id}`；GET `?cursor&limit` → `200 {items, cursor?}`（两级 ip_grade、三态 review_status 均可见——盘点面不过滤） |
| POST | `/internal/forge/:id/material-gaps` | internal (forge-worker confirm 节点 → nailforge，质源供给闭环 forge_order_loop_spec §10.2) | upsert on `(domain, gap_key) WHERE status='open'`（同域同类缺口合并计数，天然幂等） | `read_committed / single_aggregate` (material_requests) | `ValidationError`（空 items 400） | `{items:[{domain, gap, detail?}]}` → `200 {landed:int}`；`gap_key` = 服务端规范化（lower/trim/空白折叠），重复上报 `seen_count++`，worker 侧 fire-and-forget——上报失败不阻断锻造 |
| GET | `/internal/ops/material-requests` | internal ops（补矿工单观测；admin `GET /admin/material-requests` 只读代理本端点） | n/a (read) | none | `ValidationError`（status 闭集外 400） | `?status='open'\|'fulfilled'\|'dismissed'（缺省 open）&limit` → `200 {items:[{id, domain, gap_key, gap_label, detail, status, seen_count, last_forge_id, fulfilled_by?, created_at, updated_at}]}`，seen_count 降序 |
| POST | `/internal/ops/material-requests/:id/status` | internal ops（工单流转） | 幂等（同状态重设 no-op） | `read_committed / single_aggregate` | `ErrNotFound` / `ValidationError` | `{status:'fulfilled'\|'dismissed'\|'open', fulfilled_by?: uuid}` → `200 {id, status}` |
| POST | `/internal/ops/materials/:id/review` | internal ops（蒸馏矿复核闸：approved 才进锻造检索面） | 幂等（同 action 重放同果） | `read_committed / single_aggregate` (materials + 子 chunk 同步) | `ErrNotFound` / `ValidationError`（action 闭集外 400） | `{action:'approve'\|'reject', note?}` → `200 {id, review_status}` |
| POST | `/internal/distill` | **forge-worker** 进程（:8090），internal token（质源蒸馏 job，§10.4——独立轻管线，复用 worker LLM client/key pool/Tier0，无计费语义） | n/a（重复蒸馏产新 pending_review 矿，复核面去重） | none（写回走 nailforge ops 端点） | `400`（缺 domain/gap）/ `422 no_source_ore`（检索不到同域 domain_reference——不凭空生产）/ `502`（LLM 失败） | `{request_id?: uuid, domain, gap, query?, top_n?=8}` → `200 {material_id, title, review_status:'pending_review', origin:'machine_distilled', distilled_from:[uuid...], sources:int}`；成功且带 request_id 时回写工单 `fulfilled` |

> Closed sets (FORGE_DOMAIN_RESOLUTION R1, extended by forge_order_loop_spec): `enum6` (phase) = `clarifying(wind) ·
> forging(fire) · auditing(earth) · documenting(water) · done · failed`; node closed set (was `enum9`, now 14) =
> `wind · materials · clarify · confirm · decompose · reserve · fire · lint · earth · engrave · water · void · escalate · fail_release`
> (`decompose` = fire 前分解计划节点：LLM 提 N 个独立 SKILL 包定计费档位，N>每档包数时开选择闸，forge_order_loop_spec §13.4，migration forge-0009)
> (`lint` = worker 侧 fire 后确定性守门：符号覆盖 + 包结构，forge_order_loop_spec §11.4；forge-0007 收口——此前
> worker 已上报该节点但闭集未含，真实 lint 驳回会 422 → redelivery 循环);
> ForgeJob.status = `pending → queued → forging → done | failed | rejected`. Phase callback body additionally
> carries `flag?: "materials_retrieved"|"plan_confirmed"|"forged"|"audited"|"engraved"|"documented"|"accepted"`
> (merged into `forge_jobs.flags jsonb`; the first 5 are the pre-commit guard set — commit refused and the hold
> released as `flags_incomplete` if any is missing).
> Phase callbacks are idempotent on `(forge_id, node, phase_seq)`; billing actions are idempotent on
> `idempotency_key = "<forge_id>:<action>:<attempt_group>"` with the 4-class disposition matrix
> (200 / `ErrResNotHeld` / `ErrUnknownRes` / timeout → `GET billing-state` requery).

---

## 6. Discovery BC (`discovery` svc, :8086) — P2 deferred, not shipped in v0.2

| Method | Path | Auth | Idempotency-Key | tx | Error codes | Req → Resp |
|---|---|---|---|---|---|---|
| POST | `/v1/intents` | jwt | `header:Idempotency-Key` → `buyer_intents` | `read_committed / single_aggregate` (BuyerIntent) | `ValidationError` | `{need_text?, structured?}` → `201 {intent_id}` + `IntentSubmitted` |
| POST | `/v1/discover` | jwt | `header:Idempotency-Key` (cache per intent) | `read_committed / single_aggregate` (Recommendation snapshot) | `RecommendationUnavailable` (fail-closed) | `{intent_id, top_n?}` → `200 Recommendation{items:[{skill_id, score, reason, rank}]}` |
| POST | `/internal/skill-index/index` | internal (SkillPublished consumer) | `body:skill_id` (idempotent) | `read_committed / single_aggregate` (SkillIndex) | (idempotent no-op) | `{skill_id, embedding_ref}` → `200` + `SkillIndexed` |

> v0.2 does not deploy the discovery service or expose these routes. They are retained as a P2 contract sketch only.
> `recommend()` orchestrates external **Memory recall** (RecallPort) + **WM rerank** (RerankPort); both via ACL
> ports (no SDK in domain). On `RerankError`/`RecallError` it **fails closed** with `RecommendationUnavailable`
> (never a reasonless ranking); direct-link purchase (`GET /v1/products/:id` + `POST /v1/orders`) always works.

---

## 7. ★ Gateway BFF — User Workbench (`/me/*`, served by `gateway` svc, :8080)

The Gateway is a stateless **read-model BFF**: it composes downstream reads and proxies a small set of owner
commands. Every `/me/*` route resolves the subject from the JWT (`X-Account-Id`) — there is no path-level account
id, so a user can only ever reach **their own** resources (`jwt+owner` is implicit).

### 7.1 Reads (dashboard + history)

| Method | Path | Auth | Composed from | Resp (read model) |
|---|---|---|---|---|
| GET | `/me/dashboard` | jwt | wallet.balance + forge-jobs(recent) + orders(recent) + library(count) | `{wallet:{balance,available}, recent_jobs[], recent_orders[], library_count}` |
| GET | `/me/wallet` | jwt | account `/v1/wallet/balance` | `{balance, reserved, available}` |
| GET | `/me/wallet/ledger` | jwt | account `credit_ledger` (paged) | `{entries:[{delta, reason, ref_no, at}], cursor}` |
| GET | `/me/skills` | jwt+owner | forge `skills WHERE account_id=self` | `{skills:[{id, name, version, publish_state, list_price, created_at}]}` |
| GET | `/me/skills/:id` | jwt+owner | forge skill detail | `Skill{id, manifest, artifact_ref?, publish_state, list_price, forge_job_id}` |
| GET | `/me/forge-jobs` | jwt+owner | forge `forge_jobs WHERE account_id=self` (paged) | `{jobs:[{id, status, created_at, skill_id?}], cursor}` |
| GET | `/me/forge-jobs/:id` | jwt+owner | forge job detail + steps | `ForgeJob{id, status, steps[], skill_id?}` |
| GET | `/me/orders` | jwt+owner | commerce `orders WHERE account_id=self` (paged) | `{orders:[{order_no, kind, status, amount, at}], cursor}` |
| GET | `/me/orders/:order_no` | jwt+owner | commerce order detail | `Order{order_no, status, amount, snapshot}` |
| GET | `/me/library` | jwt+owner | entitlement `entitlements WHERE account_id=self AND kind=asset` | `{items:[{asset_ref, granted_at, title?, summary?, category?, tags?, positioning?, source_skill_id?}]}`（enrich LEFT JOIN `asset_details`：资产化条目带表单字段，缺省走前端 catalog 兜底；详见 skills_rename_assetize_spec §B） |
| GET | `/me/downloads` | jwt+owner | entitlement `AssetAccessIssued` audit (paged) | `{downloads:[{asset_ref, issued_at}], cursor}` |
| GET | `/me/profile` | jwt | account profile + identities | `{account_id, status, identities:[{provider, provider_uid, linked_at}]}` |
| GET | `/me/recommendations` | jwt | P2 placeholder | `{unavailable:true}` |

> ✅已裁决（本波 O3/O8）: §7.1 各列表读（`/me/wallet/ledger` `/me/skills` `/me/forge-jobs` `/me/orders`
> `/me/library` `/me/downloads`）wire 形态统一为 §0.2 `{items, cursor?}`（上表 `entries/jobs/orders/...` 键名仅示意
> read-model 内容）；下游数据源 = 各服务 O8 internal 分页读端点（§1.2 `/internal/ledger`、§2 `/internal/orders`、
> §4 `/internal/entitlements` + `/internal/access-log`、§5 `/internal/forge-jobs` + `/internal/skills`），BFF 不再
> 直读下游库。`/me/wallet` 随 §1.2 透传 `free_forge_quota`。

### 7.2 Commands (owner-scoped, proxied to downstream)

| Method | Path | Auth | Idempotency-Key | Proxies to | Error codes |
|---|---|---|---|---|---|
| GET | `/me/skills/:id/download` | **jwt+owner** | n/a (read; signs URL) | forge `/internal/skills/:id/artifact-url` after owner check | `SkillNotOwned` (403), `ErrNotFound` |
| POST | `/me/skills/:id/publish` | jwt+owner | `header:Idempotency-Key` | forge `/v1/skills/:id/publish` | `SkillNotOwned`, `SkillNotForged` |
| POST | `/me/skills/:id/unpublish` | jwt+owner | `header:Idempotency-Key` | forge `/v1/skills/:id/unpublish` | `SkillNotOwned` |
| POST | `/me/skills/:id/rename` | jwt+owner | — | forge `/v1/skills/:id/rename`（透传，注入 `X-Account-Id=sub`） | `SkillNotOwned`, `ValidationError` |
| POST | `/me/skills/:id/assetize` | jwt+owner | — | 先 `ownedSkill(id)` 解析 `artifact_ref`（owner 校验），再 entitlement `/internal/assets/assetize`（注入 `account_id=sub`、`asset_ref=artifact_ref`、`source_skill_id=id`） | `SkillNotOwned`, `SkillNotForged`, `ValidationError` |
| GET | `/me/library/detail` | jwt+owner | n/a (read) | entitlement `/internal/assets?account_id=sub&asset_ref=`（`asset_ref` 走 query 避开对象 key 内 `/` 切分；下游响应原样透传，含 nail 包的 `manifest.files[]` 真实逐文件清单） | `AssetNotEntitled`, `ValidationError` |
| POST | `/me/profile/identities` | jwt | `body:nonce` (consumeOnce；天然幂等键，Idempotency-Key header 不再要求) | account `/v1/profile/identities`（钱包地址绑定，✅2026-06-13 已落地，见 §1.1） | `IdentityConflict` (409), `NonceReplay`, `NonceExpired`, `AuthFailed`, `ValidationError` |

> **Owner retrieval (`/me/skills/:id/download`) vs buyer download (`/v1/assets/:asset_ref/download`)**: the BFF
> owner path authorizes on **ownership of the skill row** (`skills.account_id == self`) and never consults
> entitlements; the buyer path authorizes on an **asset entitlement** and never consults skill ownership. Same
> object-store blob, same signing port, two independent authority checks — this is the load-bearing distinction
> the workbench must preserve (see §5.1 and `backend_eng_spec.md §4` use-cases `forge_skill_owner_download` vs
> `entitlement_buyer_download`).

---

## 8. Endpoint → DTO / error-code derivation index (honesty trail)

Every DTO and error code above is **derived** from the cited source (DDD bundle, `FORGE_DOMAIN_RESOLUTION`,
`payment_integration_spec`, or the 2026-06 收口波站主裁决 O1-O12); none is invented by this spec.

- **DTOs**: `Account/Identity/Credential` (ddd §5), `Wallet/Reservation/CreditLedgerEntry/Credits/RefNo`
  (ddd §5 + repository_wallet.yaml), `Product/Order/OrderNo/AssetRef` (ddd §5 + delta_v2 §4), `PaymentIntent/
  AmountLock/Payout/Money/ChainAddress/TxHash/PayoutNo/MismatchKind` (ddd §5 + delta_v3 §11),
  `Entitlement` (asset only, ddd §5 narrowed by v0.2), `ForgeJob/Skill/SkillManifest/ForgeSpec` (ddd §5 + delta_v2 §2.2),
  `BuyerIntent/Recommendation/RankedItem/RelevanceScore/EmbeddingRef/Nonce` (delta_v2 §4 + delta_v3 §11).
- **Error codes**: `ErrInsufficient/ErrUnknownRes/ErrResNotHeld` (design_doc §7), `ErrAmountSlotExhausted/
  ErrAmountMismatch/SignatureInvalid` (delta_v3 §4 / TECH_DESIGN §4), `IdentityConflict/NonceReplay/NonceExpired/
  AccountSuspended` (delta_v3 §5), `RecommendationUnavailable` (delta_v3 §7), `AssetNotEntitled/DownloadPending`
  (delta_v3 §6), `ErrNoFreeQuota` (v0.2 first-forge-free), `ErrTokenBudgetExceeded` (v0.2 token gate),
  `ErrInsufficientHotWallet/AddressFlagged` (delta_v3 §3), `ForgeSessionClosed/ClarifyTurnStale/
  TooManyActiveSessions/ForgeQueueSaturated` and the 400 sub-codes `INTENT_REQUIRED/INTENT_TOO_LONG/
  UPLOAD_NOT_SUPPORTED` (FORGE_DOMAIN_RESOLUTION R7), `ProviderUnavailable` + intent 态 `failed_provision`
  (payment_integration_spec P5/X14 §1.7), `AssetGone/ObjectStoreUnavailable` (SYSTEM_DESIGN buyer 下载 7 态 +
  entitlement L3 §5.3), 全站错误码→HTTP 状态映射表 = §0.1（✅已裁决 O4）.
- **本波裁决新增端点/字段（2026-06 收口波 O1-O12）**: §0.2 cursor 分页规约（O3）; `POST /v1/orders` 的
  `provider` 必传入参（O5）; `GET /internal/orders/by-asset`（O6）; `products.grant → grant_spec` 改名（O7，
  PostgreSQL 保留字，DDL/DTO/L3 全站同步）; 六条 internal 分页读 `/internal/ledger` `/internal/orders`
  `/internal/entitlements` `/internal/access-log` `/internal/forge-jobs` `/internal/skills`（O8，gateway BFF
  `/me/*` 下游读）; §9 Operator API 8 读面 + 10 动作（O9/O10 + SCOPE §6 + SECURITY_DESIGN S3）;
  `POST /v1/auth/password/change|reset` 与 suspend/unsuspend/reset-credential 账号生命周期面（O10，关 G-66）;
  `/webhooks/wechat` 方法 POST→GET（O12 = payment_integration_spec X3 实锤）; `GET /v1/wallet/balance` 补
  `free_forge_quota`（对齐 account-wallet L3 §2.2）.
- **Idempotency keys**: `(account_id, ref_no)` ledger floor, `reservation_id` terminal guard, `order_no`,
  `payout_no`, provider `payId`/`invoiceId`, and a generic client `Idempotency-Key` header
  (idempotency_keys table) — all from `ddd_contract_delta_v3.idempotency_invariants` + `handoffs_delta_v3 §1`.

---

## 9. Operator API（`/internal/ops/*`）✅已裁决 O9/O10 · SECURITY_DESIGN S3 · SCOPE §6

通用约定：归各 owner 服务实现，operator 在 `internal` 网内直连 `service:port`（端口见 ops_and_deploy.md 服务清单），
**不经 gateway / front-proxy**（前缀不配路由，公网不可达）；auth 一律 `X-Internal-Token`；**全部动作 POST body
必带 `{note}`**（服务端落审计日志 slog `audit=true`，SECURITY_DESIGN S3）；列表读面适用 §0.2 cursor 分页；
错误码沿用 §0.1 载体语义（`ErrNotFound`/状态守卫 409）。入口 = CLI `wbctl`（P0 可用 curl 脚本代替）；v0.2 无
RBAC/独立 operator 身份（P2 再升级）。

### 9.1 读面（8，对齐 SCOPE §6.1）

| Owner svc | Method | Path | Req | Resp |
|---|---|---|---|---|
| payment :8083 | GET | `/internal/ops/quarantine` | `?cursor&limit` | `200 {items:[{intent_id, order_no, provider, expected, paid, mismatch_kind, created_at}], cursor?}` |
| payment :8083 | GET | `/internal/ops/intents/:intent_id` | — | `200 {state, provider_ref, amount_lock, webhook_attempts, raw_event_hash}`（含 `failed_provision`/`mismatched(late_after_expire)` 可见性，payment_integration_spec §4.4） |
| commerce :8082 | GET | `/internal/ops/orders` | `?status?&cursor&limit` | `200 {items:[{order_no, account_id, kind, status, amount, intent_id?}], cursor?}` |
| account :8081 | GET | `/internal/ops/wallet/:account_id` | — | `200 {balance, reserved, free_forge_quota, recent_ledger[], held_reservations[]}` |
| nailforge :8085 | GET | `/internal/ops/forge-jobs` | `?status?&cursor&limit` | `200 {items:[{forge_id, account_id, status, phase, token_cost, fail_reason?, reservation_id?}], cursor?}` |
| nailforge :8085 | GET | `/internal/ops/artifacts` | `?cursor&limit` | `200 {items:[{skill_id, artifact_ref, object_head_status, manifest_summary}], cursor?}` |
| payment :8083 | GET | `/internal/ops/payouts` | `?state?&cursor&limit` | `200 {items:[{payout_no, state, tx_hash?, confirmations, reason?}], cursor?}` |
| 各服务（每服务自带本面） | GET | `/internal/ops/outbox` | — | `200 {service, unsent_count, oldest_unsent_age_seconds}` |

### 9.2 动作（10 = SCOPE §6.2 七动作 + G-66 新增三动作 ✅已裁决 O10；POST body 必带 `{note}`）

| Owner svc | Method | Path | Req | Resp | Guard |
|---|---|---|---|---|---|
| payment | POST | `/internal/ops/intents/:intent_id/mark-reviewed` | `{note}` | `200 {state:"mismatched", reviewed:true}` | 绝不自动履约（钱的去向人工处置，v3 ADR-010 静默 settle 禁令不破） |
| 各服务 | POST | `/internal/ops/outbox/:event_id/retry` | `{note}` | `200 {relayed:bool}` | 按 event id 幂等 |
| nailforge | POST | `/internal/ops/forge-jobs/:id/retry` 与 `/internal/ops/forge-jobs/:id/abandon` | `{note}` | `200 {status}` | 仅非终态；billing 状态必须保持一致（`GET /internal/forge/:id/billing-state` 为真相源，§5.2） |
| account | POST | `/internal/ops/reservations/:reservation_id/force-release` | `{note}` | `200 {state:"released"}` | account 独占动作；发 `CreditsReleased{cause:"ttl_sweep"}`（复用闭集 `{forge_fail, ttl_sweep}`，event_wire_spec §5——nailforge 消费侧与 TTL sweep 同路 `forging→failed(ttl_release)`） |
| nailforge（owner 形态）/ entitlement（buyer 形态） | POST | `/internal/ops/skills/:id/re-sign-url` ／ `/internal/ops/assets/:asset_ref/re-sign-url` | `{account_id, note}` | `200 {signed_url, expires_at}` | **必须重跑** owner（`skills.account_id`）/ entitlement（active asset 权益）判定——不绕鉴权（§5.1 双路语义不破） |
| payment | POST | `/internal/ops/payouts/:payout_no/freeze` | `{note}` | `200 {state:"frozen"}` + `PayoutFrozen` | 仅 `confirmed` 前 |
| payment | POST | `/internal/ops/payouts/:payout_no/mark-failed` | `{note}` | `200 {state:"failed"}` + `PayoutFailed` | 仅自 `requested/signing/broadcast/frozen` |
| account | POST | `/internal/ops/accounts/:id/suspend` | `{note}` | `200 {status:"suspended"}` | 幂等；suspend 后登录族返回 `AccountSuspended`（✅已裁决 O10，关 G-66 suspended 无触发面） |
| account | POST | `/internal/ops/accounts/:id/unsuspend` | `{note}` | `200 {status:"active"}` | 幂等 |
| account | POST | `/internal/ops/accounts/:id/reset-credential` | `{note}` | `200 {one_time_token, expires_at}`（TTL **30min**，单次有效） | 找回兜底：站主人工把 token 发给用户 → 用户走 `POST /v1/auth/password/reset`（§1.1）✅已裁决 O10 |
