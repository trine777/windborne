---
# a2 distill_ubiquitous_language · output · medium=markdown_dl
artifact: ubiquitous_language_glossary
family: ddd_design_forge
session: windborne
envelope:
  producer: claude-opus-4-8
  produced_at: "2026-06-09T00:00:00Z"
  expires_at: "2027-06-09T00:00:00Z"
  recheck_at: "2026-12-09T00:00:00Z"
  source_kind: design_synthesis
  audience: [business_expert_glossary_signer, domain_architect, backend_engineer_implementing_ddd, tech_lead_reviewing_aggregate]
  confidence: 0.78
scope_meta:
  total_terms: 30
  expert_signed_terms: 0   # ★ no live business expert (single founder); core terms marked do_not_cite
  drift_risk_terms: 4      # Wallet, Credits, Reservation, Forge (>=3 synonyms in the wild)
relevant_standards:
  - { name: "Evans Blue Book Ch.2 Ubiquitous Language", source_kind: llm_inference, do_not_cite: true }
  - { name: "Vernon Red Book Ch.1 Getting Started", source_kind: llm_inference, do_not_cite: true }
note: >
  Pi3 — single founder = no external business-expert signer available.
  Core-domain terms are tagged source_kind=user_testimony with cite=do_not_cite
  (drawn from the locked L1 ARCHITECTURE.md/TECH_DESIGN.md, treated as testimony),
  NOT falsely marked expert_signed. drift_risk terms list aliases_forbidden to fight drift.
---

> ⚠️ **v0.1 历史文档（已被 v0.2 修订，2026-06-10 标注）**: 本表系 v1 30 词条快照——Course / Subscription 词条及 Product / Entitlement / Fulfilment 词条中的 course/subscription 语义已随 v0.2 descope 废弃（`products.kind` 现行仅 `{credits_pack, nail_pack}`、`entitlements.kind` 仅 `asset`），AmountLock 词条已按 B4 支付裁决就地修订（见下）。v0.2 增补 5 词条（free_forge_quota / queued / forge_commit_intents / dead_events / brief_hash）见 `../design_doc_delta_v4.md` §6（增补后全束共 59 词条）。 现行权威: design_doc_delta_v4.md §6 + L1 v0.2 权威链。

# Windborne · Ubiquitous Language Glossary

Definition list. Each term: **definition** · context (BC) · synonyms_used_in_wild · aliases_forbidden · examples · source_kind · confidence.

## Account BC — Identity subdomain (core)

Account
: The single-user customer unit. One person = one Account; it owns identities, credentials and a wallet. There is **no** tenant/team/org above it.
: **context** Account · **synonyms_used_in_wild** 用户, User, 客户 · **aliases_forbidden** Tenant, Workspace, Organization, Team (scope-locked OUT) · **examples** "register an Account", "suspend an Account" · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.9

Identity
: A login binding attached to an Account via one provider. Multiple identities can stack on one Account (wallet + wechat + email = same person).
: **context** Account · **synonyms_used_in_wild** 登录方式, login, auth-method · **aliases_forbidden** User (that is Account) · **examples** "link a wallet Identity", "wechat Identity via OAuth openid" · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.85

Provider
: The identity source kind for an Identity: one of `account` (email+password; phone dropped 2026-06-13), `wallet` (SIWE/TronLink signature), `wechat` (OAuth).
: **context** Account · **synonyms_used_in_wild** 登录渠道, auth provider · **aliases_forbidden** IdentityProvider service (this is a value, not a service) · **examples** "provider=wallet, providerUid=tron:T.." · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.85

Credential
: A secret proof bound to an Account, currently only `password` (argon2id hash, ✅已裁决 SECURITY_DESIGN S6). Used solely by the standalone-account provider.
: **context** Account · **synonyms_used_in_wild** 密码, secret · **aliases_forbidden** Token, JWT (those are issued, not stored) · **examples** "password Credential, kind=password" · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.8

## Account BC — Wallet subdomain (core)

Wallet
: The per-Account credits balance and the recharge system itself. Filled by both payment rails into the **same** wallet. Holds balance, reserved amount, ledger and reservations.
: **context** Account/Wallet · **synonyms_used_in_wild** 钱包, credits 账户, 余额, balance-account (DRIFT, >=3) · **aliases_forbidden** Account-balance (that conflates with Account), CustodialWallet (we are non-custodial of fiat/crypto; wallet here = credits only) · **examples** "wallet.credit(N)", "wallet available = balance - reserved" · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.9

Credits
: The unit of prepaid usage (次数). A non-negative integer. Bought via a credits_pack, spent one-per-forge. Default non-expiring.
: **context** Account/Wallet · **synonyms_used_in_wild** 次数, 点数, points, quota (DRIFT, >=3) · **aliases_forbidden** Token (crypto token), Coin, Money (Credits is NOT money — Money is the fiat/USDT VO) · **examples** "reserve 1 credit", "credits_pack grants 100 credits" · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.9

Reservation
: A time-limited hold of credits inside the Wallet (held → committed | released). Decrements available without touching balance until commit. Carries a `refNo` for idempotency.
: **context** Account/Wallet · **synonyms_used_in_wild** 预留, 冻结, hold, freeze, lock (DRIFT, >=3) · **aliases_forbidden** AmountLock (that is a Payment-BC concept for fiat amount disambiguation, unrelated) · **examples** "reserve held → forge ok → committed", "TTL expiry → released" · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.9

CreditLedgerEntry
: An append-only line in the wallet ledger recording a credits delta with a reason and `refNo`. Source of truth for audit.
: **context** Account/Wallet · **synonyms_used_in_wild** 流水, ledger, 账目 · **aliases_forbidden** Transaction (overloaded with DB tx) · **examples** "delta=+100 reason=recharge ref=order_no", "delta=-1 reason=forge_commit" · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.8

Reserve / Commit / Release
: The two-phase credits protocol. `reserve` holds N credits; `commit` finalizes the debit + writes ledger; `release` returns the hold on failure/timeout. Prevents charging for failed forges.
: **context** Account/Wallet · **synonyms_used_in_wild** 预留/提交/释放, hold/capture/void · **aliases_forbidden** debit (debit is the single-shot path, not the two-phase one) · **examples** "forge success → commit", "forge fail → release" · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.9

RefNo
: An idempotency key (usually order_no or forge_id) used to dedup wallet operations and ledger entries under at-least-once delivery.
: **context** Account/Wallet · **synonyms_used_in_wild** 幂等键, idempotency-key, dedup-key · **aliases_forbidden** OrderNo (refNo may equal orderNo but is a distinct role) · **examples** "ref_no=order_no on credit", "ref_no=forge_id on reserve" · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.85

## Commerce BC (supporting)

Product
: A purchasable item with a kind ∈ {credits_pack, course, subscription}. Carries price (Money) and a grant descriptor (credits or period).
: **context** Commerce · **synonyms_used_in_wild** 商品, item, SKU · **aliases_forbidden** Skill (a Skill is a forge output, not a sellable Product), Plan tier (no tiers — scope-locked) · **examples** "credits_pack(100)", "course X", "subscription 30d" · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.85

CreditsPack
: A Product of kind=credits_pack that grants N credits to the wallet upon fulfilment. The recharge product.
: **context** Commerce · **synonyms_used_in_wild** 充值包, recharge pack, top-up · **aliases_forbidden** Subscription (a pack is one-shot, not periodic) · **examples** "buy credits_pack → wallet +100" · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.85

Order
: A customer's purchase request for one Product. Has a status machine created → paid → fulfilled; paid-once idempotent; freezes a product snapshot at placement.
: **context** Commerce · **synonyms_used_in_wild** 订单, purchase, 采购单 · **aliases_forbidden** Cart, PaymentIntent (an Order is not a payment) · **examples** "place order", "markPaid on payment.settled" · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.9

OrderNo
: The globally unique business key of an Order, used as the correlation key across the fulfilment saga (and often as refNo).
: **context** Commerce · **synonyms_used_in_wild** 订单号, order id · **aliases_forbidden** IntentId · **examples** "payment.settled{orderNo}" · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.85

ProductSnapshot
: An immutable copy of the relevant Product fields (price, kind, grant) captured into the Order at placement, so later catalog edits cannot retroactively change a placed order.
: **context** Commerce · **synonyms_used_in_wild** 产品快照, snapshot · **aliases_forbidden** Product (snapshot is a frozen copy, not the live root) · **examples** "load product snapshot on markPaid" · **source_kind** llm_inference · **confidence** 0.75

Fulfilment
: The act of delivering what an Order bought after payment: emit `order.fulfilled`, which fans out to wallet credit / course grant / subscription grant.
: **context** Commerce · **synonyms_used_in_wild** 履约, delivery · **aliases_forbidden** Settlement (settlement is the payment side) · **examples** "order.fulfilled{kind, credits, days}" · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.85

## Payment BC (core)

PaymentIntent
: A single attempt to collect payment for one Order via one provider rail. Holds expected amount, providerRef, status; settle-once; amount-matched; signature-verified.
: **context** Payment · **synonyms_used_in_wild** 支付单, 收款单, payment, charge · **aliases_forbidden** Order (intent ≠ order), Invoice (BTCPay-internal term) · **examples** "create intent → QR", "settle on verified webhook" · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.85

AmountLock
: A reserved unique payable amount used to disambiguate concurrent payments by amount.（v0.2 修订）CNY 轨尾数由 V免签**服务端自动错位**（回传 `reallyPrice`），商户**不预分配** +0.01..0.99 尾数；USDT 轨由**我方分配**尾数 δ（6dp）——见 `eng_spec/payment_integration_spec.md`（B4）。
: **context** Payment · **synonyms_used_in_wild** 金额锁, 唯一金额, amount disambiguation · **aliases_forbidden** Reservation (wallet concept), PriceLock · **examples** "CNY: expected=base, V免签回传 reallyPrice=100.07 → settle keyed by reallyPrice", "USDT: expected = base + δ(6dp), 我方分配" · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.85

Provider (Payment)
: A payment rail adapter implementing CreateIntent + VerifyCallback: `wechat_vmq` (V免签) or `usdt_btcpay` (BTCPay/TRON). The framework extension point for payment.
: **context** Payment · **synonyms_used_in_wild** 支付渠道, 通道, payment gateway · **aliases_forbidden** Identity Provider (different extension axis) · **examples** "vmq.CreateIntent", "btcpay.VerifyCallback" · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.85

ProviderRef
: The external provider's correlation handle for an intent (V免签 payId, BTCPay invoiceId). Lets a webhook find the originating intent.
: **context** Payment · **synonyms_used_in_wild** 外部单号, invoiceId, payId · **aliases_forbidden** OrderNo (internal), IntentId (internal) · **examples** "metadata.orderId ↔ providerRef" · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.8

AmountMatch
: The invariant check that the actually-paid amount equals the intent's expected amount (including the unique tail) before settling.
: **context** Payment · **synonyms_used_in_wild** 金额校验, amount verification · **aliases_forbidden** — · **examples** "reallyPrice == expectedAmount → settle" · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.8

Payout
: An outbound USDT transfer from the project's own TRON hot wallet to an external ChainAddress. First-class P1 capability (代付), symmetric to collection.
: **context** Payment · **synonyms_used_in_wild** 代付, withdrawal, 提现, 打款 · **aliases_forbidden** Refund (a payout is not necessarily a refund) · **examples** "Payout to tron:T.. amount USDT" · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.8

ChainAddress
: An on-chain wallet address value (TRON `T..` or EVM `0x..`), used for wallet-signature login and for USDT payouts.
: **context** Payment / Account · **synonyms_used_in_wild** 链上地址, address, 钱包地址 · **aliases_forbidden** Wallet (the credits Wallet is unrelated) · **examples** "tron:T..", "evm:0x.." · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.8

## Entitlement BC (supporting)

Entitlement
: A grant of access to a course or subscription for an Account. Course = perpetual; subscription = active within a validity Period.
: **context** Entitlement · **synonyms_used_in_wild** 权益, access, grant, 授权 · **aliases_forbidden** Credits (credits is the by-the-count product, entitlement is course/subscription), Role/Permission (no RBAC — scope-locked) · **examples** "grant course on order.fulfilled", "subscription active until expiry" · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.85

Course
: A one-time-purchase content product; once granted, the Entitlement is perpetual (no expiry).
: **context** Entitlement · **synonyms_used_in_wild** 课程, 视频教程, tutorial · **aliases_forbidden** Subscription · **examples** "CourseGranted{accountId, ref}" · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.85

Subscription
: A buy-a-period access product; the Entitlement is active only while now ∈ validity Period (expires = now + days). NOT auto-renewing (one-time payment per period).
: **context** Entitlement · **synonyms_used_in_wild** 订阅, 知识订阅, membership · **aliases_forbidden** Tier/Plan (no tiered plans — scope-locked), Auto-renew (descoped) · **examples** "SubscriptionGranted{expiresAt=now+30d}" · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.85

Period
: An immutable [from, to] time interval value object. Used for subscription validity; `contains(now)` decides active state.
: **context** Entitlement · **synonyms_used_in_wild** 有效期, validity, 周期 · **aliases_forbidden** — · **examples** "Period(now, now+30d)" · **source_kind** llm_inference · **confidence** 0.8

## Forge BC (core)

Forge
: The act of running the nailforge thick-shell pipeline (parse → generate → validate → sandbox/package) to produce a Skill, consuming 1 credit per success.
: **context** Forge · **synonyms_used_in_wild** 锻造, forging, build, generate (DRIFT, >=3) · **aliases_forbidden** Compile, Deploy · **examples** "POST /v1/forge", "forge success → commit 1 credit" · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.85

ForgeJob
: An asynchronous unit of forging with a status machine pending → forging → done | failed | rejected, owning the reservation and the resulting Skill.
: **context** Forge · **synonyms_used_in_wild** 锻造任务, job, task · **aliases_forbidden** Skill (the output, not the job) · **examples** "job_id returned, poll status", "rejected = insufficient credits" · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.85

ForgeSpec
: The immutable input descriptor of what skill to forge (validated request payload). Carried by ForgeRequested.
: **context** Forge · **synonyms_used_in_wild** 锻造参数, input spec, request · **aliases_forbidden** SkillManifest (that is output) · **examples** "ForgeSpec{inputSpec: {...}}" · **source_kind** llm_inference · **confidence** 0.75

Skill
: The artifact produced by a successful ForgeJob: a manifest (name/version/spec) plus an artifactRef to the object-store payload. The forge output.
: **context** Forge · **synonyms_used_in_wild** 技能, capability, plugin · **aliases_forbidden** Product (a Skill is not directly sold; SaaS-by-count is the product), Catalog item (no marketplace — scope-locked) · **examples** "SkillForged{skillId, manifest}" · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.8

SkillManifest
: The immutable metadata value object describing a Skill (name, version, spec JSON). Large artifact body lives in object storage, referenced by ArtifactRef.
: **context** Forge · **synonyms_used_in_wild** 清单, manifest · **aliases_forbidden** — · **examples** "manifest{name, version, spec}" · **source_kind** llm_inference · **confidence** 0.75

## Cross-cutting

Money
: An immutable amount + currency value object; currency ∈ {CNY, USDT}; amount carries 2 decimals (V免签 requires non-integer formatting). Distinct from Credits.
: **context** cross-cutting (Payment, Commerce) · **synonyms_used_in_wild** 金额, amount, price · **aliases_forbidden** Credits (Credits is the count unit, not Money) · **examples** "Money(100.00, CNY)", "Money(9.90, USDT)" · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.9

DomainEvent
: An immutable past-tense fact emitted by an aggregate after a state change, carrying EventMetadata (event_id, occurred_at, causation_id, correlation_id, version), dispatched via NATS + outbox.
: **context** cross-cutting · **synonyms_used_in_wild** 领域事件, event, message · **aliases_forbidden** Command (a command is a request, an event is a fact) · **examples** "PaymentSettled", "CreditsReserved" · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.85
