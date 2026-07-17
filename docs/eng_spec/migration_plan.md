# Windborne · L2 DB Migration Plan (a3 db_migration_plan)

> **当前执行入口（2026-07-16）**：数据库重建只执行 `backend/migrations/<service>/*.up.sql`；
> 本文后续展开的 SQL 是设计解释，不再作为可直接复制的 schema 真相。
>
> 当前版本索引：
>
> - account：`0001_account_wallet_core`、`0002_email_verification`
> - commerce：`0001_commerce_core`、`0002_order_lifecycle`
> - payment：`0001_payment_core`、`0002_intent_ops`、`0003_bsc_rail`
> - entitlement：`0001_entitlement_core`、`0002_asset_details`、`0003_library_remove`
> - forge：`0001_forge_core` 至 `0010_skill_soft_delete`
> - admin：`0001_admin_core`
>
> 每个新增迁移必须同时提交 up/down，并在本索引追加版本摘要；CI/审计以迁移目录为执行真相。

> Forged with `backend_eng_spec_forge.S0.1-E0-A0-L1` atom a3 (PR-BE-SPEC-02 reversible).
> migration_tool = **golang-migrate** (versioned SQL per service, per `TECH_DESIGN §6`; GORM AutoMigrate only for
> scaffold). Each service has its **own Postgres database** (database-per-service); **NO cross-database FK / join**
> — cross-BC references are plain id columns reconciled via events.
> **PR-BE-SPEC-02 floor: every `schema_change` ships both `up_ddl` and `down_ddl`.** `migrations_with_down_pct = 100`.
> `tx_isolation_for_migration = read_committed` (default); rollback window = 15 min; `rollback_test_required = true`.
> Money = `numeric(38,8)` (decimal, never float); Credits = `bigint`; ids = `uuid` (uuid_v7, app-generated);
> status = `text` enum via `CHECK`. `created_at/updated_at = timestamptz default now()`.

Tables grouped by service DB. The **skill-persistence + workbench-read** tables are §6 (forge_db) — the gap focus.

---

## 1. account_db (`accounts / identities / credentials / wallets / credit_ledger / reservations / nonces / outbox / refresh_tokens / idempotency_keys / one_time_tokens`)

### 1.1 accounts
```sql
-- up
CREATE TABLE accounts (
  id          uuid PRIMARY KEY,
  status      text NOT NULL DEFAULT 'active' CHECK (status IN ('active','suspended')),
  created_at  timestamptz NOT NULL DEFAULT now(),
  updated_at  timestamptz NOT NULL DEFAULT now()
);
-- down
DROP TABLE accounts;
```

### 1.2 identities  (unique floor for IdentityConflict)
```sql
-- up
CREATE TABLE identities (
  id           uuid PRIMARY KEY,
  account_id   uuid NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
  provider     text NOT NULL CHECK (provider IN ('account','wallet','wechat')),
  provider_uid text NOT NULL,
  union_id     text,
  linked_at    timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_identity_provider UNIQUE (provider, provider_uid)
);
CREATE INDEX ix_identities_account ON identities (account_id);
-- down
DROP TABLE identities;
```

### 1.3 credentials
```sql
-- up
CREATE TABLE credentials (
  id          uuid PRIMARY KEY,
  account_id  uuid NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
  kind        text NOT NULL DEFAULT 'password' CHECK (kind IN ('password')),
  hash        text NOT NULL,           -- argon2id (m=64MiB, t=3, p=2)，淘汰 bcrypt 选项；NEVER plaintext ✅已裁决 见 SECURITY_DESIGN S6
  created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ix_credentials_account ON credentials (account_id);
CREATE UNIQUE INDEX uq_credential_password ON credentials (account_id) WHERE kind = 'password';
-- down
DROP TABLE credentials;
```

### 1.4 wallets
```sql
-- up
CREATE TABLE wallets (
  account_id  uuid PRIMARY KEY,        -- logical ref to accounts.id (separate aggregate, no FK by design)
  balance     bigint NOT NULL DEFAULT 0 CHECK (balance >= 0),
  reserved    bigint NOT NULL DEFAULT 0 CHECK (reserved >= 0 AND reserved <= balance),
  free_forge_quota integer NOT NULL DEFAULT 1 CHECK (free_forge_quota >= 0),
  updated_at  timestamptz NOT NULL DEFAULT now()
);
-- down
DROP TABLE wallets;
```

### 1.5 credit_ledger  (★ idempotency hard floor — ADR-008)
```sql
-- up
CREATE TABLE credit_ledger (
  id          uuid PRIMARY KEY,
  account_id  uuid NOT NULL,
  delta       bigint NOT NULL,         -- + credit / - debit
  reason      text NOT NULL,
  ref_no      text NOT NULL,
  created_at  timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_ledger_acct_ref UNIQUE (account_id, ref_no)   -- ★ dedup floor; duplicate => no-op
);
CREATE INDEX ix_ledger_account_created ON credit_ledger (account_id, created_at DESC);  -- /me/wallet/ledger paging
-- down
DROP TABLE credit_ledger;
```

### 1.6 reservations  (terminal-state guard lives in domain; DB tracks state)
```sql
-- up
CREATE TABLE reservations (
  id          uuid PRIMARY KEY,
  account_id  uuid NOT NULL,
  amount      bigint NOT NULL CHECK (amount >= 0),
  kind        text NOT NULL DEFAULT 'paid' CHECK (kind IN ('paid','free')),
  ref_no      text NOT NULL,
  state       text NOT NULL DEFAULT 'held' CHECK (state IN ('held','committed','released')),
  expires_at  timestamptz NOT NULL,
  created_at  timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_reservation_acct_ref UNIQUE (account_id, ref_no)   -- idempotent Reserve
);
CREATE INDEX ix_reservations_sweep ON reservations (state, expires_at) WHERE state = 'held';  -- TTL sweep
-- down
DROP TABLE reservations;
```

### 1.7 nonces  (single-use anti-replay; may alternatively be Redis with native TTL)
```sql
-- up
CREATE TABLE nonces (
  address     text NOT NULL,
  nonce       text NOT NULL,
  issued_at   timestamptz NOT NULL DEFAULT now(),
  consumed_at timestamptz,
  expires_at  timestamptz NOT NULL,
  CONSTRAINT pk_nonce PRIMARY KEY (address, nonce)
);
CREATE INDEX ix_nonces_expiry ON nonces (expires_at);
-- down
DROP TABLE nonces;
```

### 1.8 outbox (account_db) — pattern repeated in every service DB
```sql
-- up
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

### 1.9 refresh_tokens  (ledger-style rotating refresh; reuse ⇒ family-wide revoke — ✅已裁决 见 SECURITY_DESIGN S2)
```sql
-- up
CREATE TABLE refresh_tokens (
  id           uuid PRIMARY KEY,                 -- uuid_v7
  account_id   uuid NOT NULL,
  family_id    uuid NOT NULL,                    -- 登录时生成；轮换链共享，重用检测按 family 整族吊销
  token_hash   text NOT NULL,                    -- sha256(token)；明文永不落库
  issued_at    timestamptz NOT NULL DEFAULT now(),
  expires_at   timestamptz NOT NULL,             -- 默认 30d (env REFRESH_TTL)
  rotated_to   uuid,                             -- 轮换后指向新 token id（非 NULL 即已消耗）
  revoked_at   timestamptz,                      -- logout / 重用检测 / operator 吊销
  CONSTRAINT uq_refresh_hash UNIQUE (token_hash)
);
CREATE INDEX ix_refresh_account ON refresh_tokens (account_id, expires_at);
CREATE INDEX ix_refresh_family  ON refresh_tokens (family_id) WHERE revoked_at IS NULL;
-- down
DROP TABLE refresh_tokens;
```
> 清理策略：account 例行 job 删 `expires_at < now()-7d` 行（SECURITY_DESIGN S2）。

### 1.10 idempotency_keys (account_db) — §2.3 形态实例化 ✅已裁决 关 G-08
```sql
-- up
CREATE TABLE idempotency_keys (
  key          text PRIMARY KEY,       -- client-supplied UUID (Idempotency-Key header)
  endpoint     text NOT NULL,
  account_id   uuid NOT NULL,
  request_hash text NOT NULL,
  response     jsonb,                  -- cached prior response for replay
  created_at   timestamptz NOT NULL DEFAULT now(),
  expires_at   timestamptz NOT NULL    -- dedup_window 按端点：link_identity 24h（默认）；login_wechat 10m（P9 已砍出 v0.2，窗口参数预留，零迁移启用）
);
CREATE INDEX ix_idem_keys_expiry ON idempotency_keys (expires_at);  -- sweep expired keys
-- down
DROP TABLE idempotency_keys;
```
> 与 `backend_eng_spec §4.1` 幂等存储声明对齐：`link_identity` / `login_wechat` 的 `store_table=idempotency_keys`
> 至此在 account_db 有落点（此前仅 §2.3 一句 "repeated per write service"，account_db 无显式实例——G-08）。
> 形态与 §2.3 逐字一致，差异仅在 `expires_at` 注释的端点窗口表。

### 1.11 one_time_tokens  (password reset 单次令牌 — operator 签发 ✅已裁决 O10，关 G-66 收口)
```sql
-- up
CREATE TABLE one_time_tokens (
  id          uuid PRIMARY KEY,
  account_id  uuid NOT NULL,
  token_hash  text NOT NULL UNIQUE,
  purpose     text NOT NULL CHECK (purpose IN ('password_reset')),
  issued_at   timestamptz NOT NULL DEFAULT now(),
  expires_at  timestamptz NOT NULL,
  consumed_at timestamptz
);
CREATE INDEX ix_ott_expiry ON one_time_tokens (expires_at);
-- down
DROP TABLE one_time_tokens;
```
> **30min TTL、单次消费**（`consumed_at` 非空即已用）、**operator 签发**（api_spec §9.2 `POST
> /internal/ops/accounts/:id/reset-credential` → 公开端点 `POST /v1/auth/password/reset`，api_spec §1.1）。
> token 明文不落库，存 sha256 hash（`token_hash` UNIQUE）；清理随 refresh_tokens 例行 job（§1.9 注）。
> L3 镜像见 `services/account-wallet/tech_design.md §3.11`。greenfield expand 步，`data_loss_risk=none`。

---

## 2. commerce_db (`products / orders / idempotency_keys / outbox`)

### 2.1 products  (v0.2: credits_pack + single fixed nail_pack)
```sql
-- up
CREATE TABLE products (
  id          uuid PRIMARY KEY,
  kind        text NOT NULL CHECK (kind IN ('credits_pack','nail_pack')),
  price       numeric(38,8) NOT NULL CHECK (price >= 0),
  currency    text NOT NULL CHECK (currency IN ('CNY','USDT')),
  grant_spec  jsonb NOT NULL,          -- credits_pack: {amount_rmb}; nail_pack: {asset_ref} ✅已裁决改名 见 O7
  asset_ref   text,                    -- NOT NULL-by-CHECK when kind='nail_pack'
  purchasable boolean NOT NULL DEFAULT true,
  created_at  timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT ck_nail_pack_has_asset CHECK (kind <> 'nail_pack' OR asset_ref IS NOT NULL)
);
-- down
DROP TABLE products;
```
> **改名注记（O7）**：原列名 `grant` 是 PostgreSQL 保留字（`GRANT`），裸用需永久加引号且易踩 ORM/工具坑——
> ✅已裁决全站改名 `grant_spec`（DDL/DTO/L3 同步，本文件为 DDL 锚点）。`ck_nail_pack_has_asset` 只引用
> `kind/asset_ref`，不受改名连动；本表无其他引用旧列名的约束/索引。

### 2.2 orders  (status += expired from delta_v3; snapshot embedded)
```sql
-- up
CREATE TABLE orders (
  order_no    text PRIMARY KEY,        -- business key, unique
  account_id  uuid NOT NULL,
  product_id  uuid NOT NULL,           -- by-id ref to products (same db) — FK omitted by aggregate boundary
  kind        text NOT NULL CHECK (kind IN ('credits_pack','nail_pack')),
  status      text NOT NULL DEFAULT 'placed' CHECK (status IN ('placed','paid','fulfilled','expired')),
  amount      numeric(38,8) NOT NULL,
  currency    text NOT NULL,
  snapshot    jsonb NOT NULL,          -- frozen ProductSnapshot at place time
  created_at  timestamptz NOT NULL DEFAULT now(),
  updated_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ix_orders_account_created ON orders (account_id, created_at DESC);  -- /me/orders paging
-- down
DROP TABLE orders;
```

```sql
-- commerce-0002 · expand（✅已裁决 2026-06-11 前端收口波 B3）
-- up
ALTER TABLE orders ADD COLUMN pay_info jsonb;
  -- placed 态收银台凭据缓存，统一形 {pay_amount, qr?|checkout_link?, is_auto?, expires_at}（api_spec §2 B1）；
  -- 下单链 payment POST /internal/intents 201 后回写；GET /v1/orders/:order_no 在 status=placed 时透传，
  -- 非 placed 态不返回（commerce L3 §2.1）。无 CHECK/索引需求（jsonb 透传缓存，非查询面）。
-- down
ALTER TABLE orders DROP COLUMN pay_info;
```

### 2.3 idempotency_keys (commerce_db) — generic client `Idempotency-Key` dedup; repeated per write service
```sql
-- up
CREATE TABLE idempotency_keys (
  key          text PRIMARY KEY,       -- client-supplied UUID (Idempotency-Key header)
  endpoint     text NOT NULL,
  account_id   uuid NOT NULL,
  request_hash text NOT NULL,
  response     jsonb,                  -- cached prior response for replay
  created_at   timestamptz NOT NULL DEFAULT now(),
  expires_at   timestamptz NOT NULL    -- dedup_window (default 24h)
);
CREATE INDEX ix_idem_keys_expiry ON idempotency_keys (expires_at);  -- sweep expired keys
-- down
DROP TABLE idempotency_keys;
```
> outbox: identical to §1.8, in commerce_db.

---

## 3. payment_db (`payment_intents / amount_locks / payouts / hot_wallet_ledger / idempotency_keys / outbox`)

> ✅已裁决 **payment-0002 增量已并入本节 greenfield 建表 DDL**（行内标 `[payment-0002]`；源 =
> `payment_integration_spec.md §4.1-§4.4`，B4 回写矩阵 W10）。对**已建库**环境不走本节建表，按彼文 §4 的
> ALTER up/down 执行增量迁移（全部可逆）。前置：`CREATE EXTENSION IF NOT EXISTS btree_gist;`（§3.2 复合 EXCLUDE）。

### 3.1 payment_intents  (delta_v3: +expired/mismatched/paid_amount/mismatch_kind; payment-0002: +failed_provision/late_after_expire/provider_order_id/provision_attempts/pay_info)
```sql
-- up
CREATE TABLE payment_intents (
  id             uuid PRIMARY KEY,
  order_no       text NOT NULL,        -- by-id ref (no cross-db FK)
  provider       text NOT NULL CHECK (provider IN ('wechat_vmq','usdt_btcpay')),
  provider_ref   text,                 -- wechat_vmq: 我方 payId "<intent_id>-<attempt>"（notify 反查键, P2）; usdt_btcpay: invoiceId
  provider_order_id text,              -- [payment-0002] V免签云端 orderId（getOrder/closeOrder 凭据，非匹配键）；BTCPay 轨 NULL
  provision_attempts integer NOT NULL DEFAULT 0,  -- [payment-0002] createOrder/开票尝试数；payId attempt 来源（重试必换 payId）
  pay_info       jsonb,                -- [payment-0002] {qr, is_auto, really_price} | {checkout_link}（provision 成功 tx2 回写）
  expected_amount numeric(38,8) NOT NULL,
  paid_amount    numeric(38,8),
  mismatch_kind  text CHECK (mismatch_kind IN ('underpay','overpay','wrong_slot','late_after_expire')),  -- [payment-0002] +late_after_expire (X13)
  state          text NOT NULL DEFAULT 'created'
                 CHECK (state IN ('created','processing','settled','expired','mismatched','failed_provision')),  -- [payment-0002] +failed_provision (P5)
  expires_at     timestamptz NOT NULL,
  created_at     timestamptz NOT NULL DEFAULT now(),
  updated_at     timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_intent_order UNIQUE (order_no)
);
CREATE INDEX ix_intents_provider_ref ON payment_intents (provider, provider_ref);  -- webhook/notify 反查（双轨）
CREATE INDEX ix_intents_sweep ON payment_intents (state, expires_at)
  WHERE state IN ('created','processing');  -- TTL expiry sweep
CREATE INDEX ix_intents_poll ON payment_intents (provider, state)               -- [payment-0002]
  WHERE state IN ('created','processing') AND provider_ref IS NOT NULL;         -- provider_poll_reconciler 主扫描面（§5.2 彼文）
CREATE INDEX ix_intents_late_watch ON payment_intents (provider, state, expires_at)  -- [payment-0002]
  WHERE state = 'expired';                  -- USDT 迟到监视面（24h 窗口谓词在查询侧）
-- down
DROP TABLE payment_intents;
```
> 状态机增量（payment_integration_spec §4.4）：`created →(provision 失败)→ failed_provision`（释放 lock，不发
> PaymentIntentExpired）；新边 `expired | failed_provision → mismatched(late_after_expire)`（打破 expired 吸收态，
> 仅当 kind='late_after_expire' 放行）。`wrong_slot` 枚举**保留但 v0.2 不再产生**（匹配键已改 payId/invoiceId
> 精确反查），不删枚举以免 down 不可逆。

### 3.2 amount_locks  (双轨金额槽: CNY=登记 reallyPrice / USDT=我方 δ 6dp; exhaustion ⇒ ErrAmountSlotExhausted)
```sql
-- up
CREATE TABLE amount_locks (
  id            uuid PRIMARY KEY,
  intent_id     uuid NOT NULL REFERENCES payment_intents(id) ON DELETE CASCADE,
  currency      text NOT NULL CHECK (currency IN ('CNY','USDT')),  -- [payment-0002] 币种隔离：¥100.01 与 100.01 USDT 不互斥 (P1/G-47)
  locked_amount numeric(38,8) NOT NULL,
  state         text NOT NULL DEFAULT 'held' CHECK (state IN ('held','released')),
  released_at   timestamptz,            -- [payment-0002] 释放时刻；held 行恒 NULL（宽限期判定键）
  expires_at    timestamptz NOT NULL,
  CONSTRAINT uq_amount_lock_pending
    EXCLUDE USING gist (currency WITH =, locked_amount WITH =) WHERE (state = 'held')  -- [payment-0002] 复合
);
CREATE INDEX ix_amount_locks_grace ON amount_locks (currency, locked_amount, released_at)
  WHERE state = 'released';             -- [payment-0002] 24h 宽限期排除查询面
-- down
DROP TABLE amount_locks;
```
> 复合 `EXCLUDE ... WHERE state='held'` enforces "同币种两个 pending intents never share a tail"（needs
> `btree_gist`，节首注前置已建；extension 不可用时退化 partial `UNIQUE INDEX uq_amount_lock_held ON
> amount_locks(currency, locked_amount) WHERE state='held'` — same guarantee）。down drops the table either way.
>
> **宽限分配注（payment-0002 · payment_integration_spec §4.1）**：任何 release（settled/expired/mismatched/
> failed_provision）必须 `SET state='released', released_at=now()`。USDT δ 分配查询排除 held 行**及
> `released_at > now() - interval '24 hours'` 的已释放行**（`AMOUNT_LOCK_GRACE=24h`，与 BTCPay
> monitoringExpiration 默认 1440min 对齐）——迟到链上到账在金额取证维度仍唯一；空集 → `ErrAmountSlotExhausted`
> (503 busy)。CNY 行 `locked_amount` = createOrder 返回的 **reallyPrice**（V免签服务端 tmp_price 错位，**非我方
> 预分配**——旧「商户 +0.01..0.99」说法已作废 ✅已裁决 见 payment_integration_spec P1/X1）；EXCLUDE 在 CNY 域是对
> V免签侧唯一性的本地镜像 + fork 漂移防线。

### 3.3 payouts  (★ USDT P1; UNIQUE(payout_no) idempotency; debit-once-on-confirm)
```sql
-- up
CREATE TABLE payouts (
  payout_no     text PRIMARY KEY,      -- business key = idempotency anchor
  account_id    uuid NOT NULL,
  to_address    text NOT NULL,
  chain         text NOT NULL DEFAULT 'TRON' CHECK (chain IN ('TRON','EVM')),
  amount        numeric(38,8) NOT NULL CHECK (amount > 0),
  state         text NOT NULL DEFAULT 'requested'
                CHECK (state IN ('requested','signing','broadcast','confirmed','failed','frozen')),
  tx_hash       text,                  -- on-chain anchor; NULL until broadcast
  confirmations integer NOT NULL DEFAULT 0,
  reason        text,                  -- insufficient_hot_wallet | signing_error | broadcast_failed | address_flagged
  created_at    timestamptz NOT NULL DEFAULT now(),
  updated_at    timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ix_payouts_state ON payouts (state) WHERE state IN ('signing','broadcast');  -- confirm poller
-- down
DROP TABLE payouts;
```

### 3.4 hot_wallet_ledger  (debit recorded exactly once, on payout confirm; +deposit 人工登记行)
```sql
-- up
CREATE TABLE hot_wallet_ledger (
  id          uuid PRIMARY KEY,
  ref_no      text NOT NULL,           -- payout 行 = payout_no；deposit 行 = 'deposit-<YYYYMMDD>-<n>'（人工登记，不冲突）
  kind        text NOT NULL CHECK (kind IN ('deposit','payout')),  -- [payment-0002] (P6/G-21)
  delta       numeric(38,8) NOT NULL,  -- payout 负 / deposit 正
  created_at  timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_hotwallet_ref UNIQUE (ref_no),  -- debit/deposit-once floor
  CONSTRAINT ck_hotwallet_kind_sign             -- [payment-0002] 符号一致性
    CHECK ((kind = 'payout' AND delta < 0) OR (kind = 'deposit' AND delta > 0))
);
-- down
DROP TABLE hot_wallet_ledger;
```
> **payout preflight SQL 注（payment-0002 · payment_integration_spec §4.3 锁定）**——与 `INSERT payouts` 同一
> serializable tx 内执行，防并发双付超额：
> ```sql
> SELECT
>   COALESCE((SELECT SUM(delta) FROM hot_wallet_ledger), 0)              -- 已确认账面余额（deposit 正 / payout 负）
> - COALESCE((SELECT SUM(amount) FROM payouts
>               WHERE state IN ('requested','signing','broadcast')), 0)  -- in-flight 预留（确认前不 debit，显式扣减）
>   >= $1 AS sufficient;    -- $1 = 请求 amount；false → ErrInsufficientHotWallet（不建 payout 行）
> ```
> `payout_no_debit_before_confirm` 不变量不动：debit 行仍只在 confirmed 同 tx 写入。入金 = 站主人工登记 deposit
> 行（v0.2 无自动链上入金监听，operator runbook 项）。
>
> Refunds are v0.2-descoped and handled outside the system by email/operator process. idempotency_keys (§2.3
> shape) + outbox (§1.8 shape) also exist in payment_db.

---

## 4. entitlement_db (`entitlements / asset_access_log / outbox`)

### 4.1 entitlements  (v0.2: asset only; perpetual = validity NULL; unique grant)
```sql
-- up
CREATE TABLE entitlements (
  id            uuid PRIMARY KEY,
  account_id    uuid NOT NULL,
  kind          text NOT NULL DEFAULT 'asset' CHECK (kind IN ('asset')),
  ref           text NOT NULL,         -- asset_ref
  validity_from timestamptz,           -- NULL for asset (perpetual)
  validity_to   timestamptz,           -- NULL for perpetual
  status        text NOT NULL DEFAULT 'active' CHECK (status IN ('active')),
  granted_at    timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_entitlement_grant UNIQUE (account_id, kind, ref)   -- idempotent grant
);
CREATE INDEX ix_entitlements_lib ON entitlements (account_id, kind) WHERE kind = 'asset';  -- /me/library
-- down
DROP TABLE entitlements;
```

### 4.2 asset_access_log  (AssetAccessIssued audit; powers /me/downloads)
```sql
-- up
CREATE TABLE asset_access_log (
  id          uuid PRIMARY KEY,
  account_id  uuid NOT NULL,
  asset_ref   text NOT NULL,
  issued_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ix_access_log_account ON asset_access_log (account_id, issued_at DESC);
-- down
DROP TABLE asset_access_log;
```
> outbox (§1.8 shape) also exists in entitlement_db.

---

## 5. discovery_db (`skill_index / recommendations / ranked_items / buyer_intents / outbox`) — P2 deferred

> v0.2 does not create or migrate discovery_db. This section is retained as a P2 contract sketch; do not include it
> in the first migration set.

### 5.1 skill_index  (status += retired on unpublish; embedding_ref opaque, NOT a vector)
```sql
-- up
CREATE TABLE skill_index (
  skill_id      uuid PRIMARY KEY,
  embedding_ref text NOT NULL,         -- opaque handle into external Memory System (no vector stored)
  status        text NOT NULL DEFAULT 'active' CHECK (status IN ('active','retired')),
  indexed_at    timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ix_skill_index_active ON skill_index (status) WHERE status = 'active';  -- recall candidate set
-- down
DROP TABLE skill_index;
```

### 5.2 recommendations + ranked_items  (immutable dated snapshot)
```sql
-- up
CREATE TABLE recommendations (
  id           uuid PRIMARY KEY,
  intent_id    uuid NOT NULL,
  account_id   uuid NOT NULL,
  generated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ix_reco_account ON recommendations (account_id, generated_at DESC);
CREATE TABLE ranked_items (
  recommendation_id uuid NOT NULL REFERENCES recommendations(id) ON DELETE CASCADE,
  skill_id          uuid NOT NULL,
  score             numeric(6,5) NOT NULL CHECK (score >= 0 AND score <= 1),
  reason            text NOT NULL,     -- WM rationale; INV non-empty (no opaque ranking)
  rank              integer NOT NULL,
  CONSTRAINT pk_ranked_item PRIMARY KEY (recommendation_id, rank)
);
-- down
DROP TABLE ranked_items;
DROP TABLE recommendations;
```

### 5.3 buyer_intents
```sql
-- up
CREATE TABLE buyer_intents (
  id          uuid PRIMARY KEY,
  account_id  uuid NOT NULL,
  need_text   text,
  structured  jsonb,
  status      text NOT NULL DEFAULT 'submitted' CHECK (status IN ('submitted','recommended')),
  created_at  timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT ck_intent_present CHECK (need_text IS NOT NULL OR structured IS NOT NULL)
);
-- down
DROP TABLE buyer_intents;
```
> outbox (§1.8 shape) also exists in discovery_db.

---

## 6. ★ forge_db — skill persistence + owner retrieval + workbench reads (THE GAP FOCUS)

`forge_db` is how a forged skill is **saved with its owner** and how the workbench (`/me/skills`, `/me/forge-jobs`)
reads it back. The artifact **bytes** live in the shared object store; `skills.artifact_ref` is the handle (which
doubles as the buyer's `asset_ref` — zero extra storage).

### 6.1 forge_jobs
```sql
-- up
CREATE TABLE forge_jobs (
  id             uuid PRIMARY KEY,
  account_id     uuid NOT NULL,        -- the forging user (owner-to-be)
  spec           jsonb NOT NULL,       -- {intent_brief, materials_ref?, brief_hash} 受理快照（列名不改，FORGE_DOMAIN_RESOLUTION R6）
  status         text NOT NULL DEFAULT 'pending'
                 CHECK (status IN ('pending','queued','forging','done','failed','rejected')),
  reservation_id uuid,                 -- by-id ref to account_db.reservations (no cross-db FK)
  skill_id       uuid,                 -- set on done
  fail_reason    text,                 -- e.g. ttl_release
  queued_at      timestamptz,          -- 受理完成入队时间（看门狗谓词）
  created_at     timestamptz NOT NULL DEFAULT now(),
  updated_at     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ix_forge_jobs_account ON forge_jobs (account_id, created_at DESC);  -- /me/forge-jobs paging
CREATE INDEX ix_forge_jobs_reservation ON forge_jobs (reservation_id);           -- CreditsReleased(ttl) linkage
-- down
DROP TABLE forge_jobs;
```
> `'queued'` 态 + `queued_at` 增量来源 FORGE_DOMAIN_RESOLUTION R8：greenfield 直接并入建表 DDL（如上）；对已建库则为 expand 可逆迁移（up = DROP/ADD CONSTRAINT 放宽 CHECK + ADD COLUMN，down = 反向收窄 CHECK + DROP COLUMN）。

### 6.2 forge_steps  (pipeline trace: wind→reserve→fire⇄earth→engrave→water→void + escalate/fail_release)
```sql
-- up
CREATE TABLE forge_steps (
  id          uuid PRIMARY KEY,
  job_id      uuid NOT NULL REFERENCES forge_jobs(id) ON DELETE CASCADE,
  step        text NOT NULL            -- 9 节点闭集（FORGE_DOMAIN_RESOLUTION R1；旧四步 parse|generate|validate|package 已废弃）
              CHECK (step IN ('wind','reserve','fire','earth','engrave','water','void','escalate','fail_release')),
  state       text NOT NULL CHECK (state IN ('started','ok','error')),
  detail      jsonb,                   -- {phase, phase_seq, tokens:{prompt_tokens,completion_tokens,model,cost_usd}, summary}
  at          timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ix_forge_steps_job ON forge_steps (job_id, at);
-- down
DROP TABLE forge_steps;
```

> **forge-0003 · expand（订单闭环 + 原料场，2026-06-12 · forge_order_loop_spec）**——已落仓
> `backend/migrations/forge/0003_materials_order_loop.{up,down}.sql`，up→down→up dryrun 过：
> (a) `forge_jobs` + `flags jsonb NOT NULL DEFAULT '{}'`（完成 flag 闭集 7 项合并落库）+
> `acceptance_state text NOT NULL DEFAULT 'pending' CHECK (IN ('pending','accepted','failed'))`（终局验收态）；
> (b) `forge_steps.step` CHECK 放宽 9→11 节点（+`materials`,`confirm`）；
> (c) 新表 `materials`（原料场 v0.2：`id, source, external_id, title, description, content, tags, fetched_at,
> created_at, tsv tsvector GENERATED`（FTS）+ `UNIQUE(source, external_id)` + GIN(tsv)）+ 市场化种子样例
> （IP 边界：零 warehouse/ 内容）。全部可逆（down = drop 表/列 + 收窄 CHECK）。

> **forge-0004 · expand（原料库治理 · 转换器范式，2026-06-12 · forge_order_loop_spec §8.4）**——已落仓
> `backend/migrations/forge/0004_materials_governance.{up,down}.sql`：
> (a) `materials` + `category text NOT NULL DEFAULT 'generic' CHECK (IN ('quality_source','domain_reference','generic'))`
> （质源类目）+ `ip_grade text NOT NULL DEFAULT 'commercial' CHECK (IN ('commercial','internal_only'))`（IP 分级——
> 锻造检索面恒过滤 commercial）；(b) 自写质源种子 4 条（笔记蒸馏/演示叙事/费用口径 + 1 条 internal_only 演示分级；
> 首条覆盖 smoke intent 保证检索得到料；零 warehouse/theory_formal 拷贝）。可逆（down = 删种子 + drop 两列）。

> **forge-0005 · expand（混合检索语义通道，2026-06-12 · forge_order_loop_spec §9.2）**——已落仓
> `backend/migrations/forge/0005_materials_embedding.{up,down}.sql`：
> (a) `CREATE EXTENSION IF NOT EXISTS vector`（pgvector 非 trusted 扩展：生产由 `deploy/postgres/init.sh` 超管预建，
> 迁移内 IF NOT EXISTS 为 dryrun/dev 兜底）；(b) `materials` + `embedding vector(1024)`（钉死 BGE-M3 dense，换维度=新迁移重建索引）
> + `embedding_model` + `content_hash`（入料幂等）+ 切块支持 `parent_id uuid REFERENCES materials ON DELETE CASCADE` + `chunk_idx`；
> (c) HNSW 索引（vector_cosine_ops）+ parent_id 部分索引。可逆（down = 删块行 + drop 索引/五列；**有意不 drop 扩展**——
> 迁移角色无超管权限，up→down→up 对称已过 dryrun）。前置：postgres 镜像须为 pgvector/pgvector:pg17（ops_and_deploy §1.2）。

### 6.3 ★ skills  (id, account_id=owner, forge_job_id, manifest, artifact_ref, doc_status, bundle_state, publish_state, list_price)
```sql
-- up
CREATE TABLE skills (
  id            uuid PRIMARY KEY,
  account_id    uuid NOT NULL,         -- ★ OWNER — drives owner-retrieval authorization
  forge_job_id  uuid NOT NULL REFERENCES forge_jobs(id) ON DELETE RESTRICT,
  name          text NOT NULL,
  version       text NOT NULL,
  manifest      jsonb NOT NULL,        -- SkillManifest snapshot
  artifact_ref  text NOT NULL,         -- object-store key; == buyer asset_ref (shared blob)
  doc_status    text NOT NULL DEFAULT 'pending'
                CHECK (doc_status IN ('complete','pending')),     -- water 域两列, FORGE_DOMAIN_RESOLUTION R8 (expand)
  bundle_state  text NOT NULL DEFAULT 'nail_only'
                CHECK (bundle_state IN ('nail_only','full','degraded')),
  publish_state text NOT NULL DEFAULT 'unpublished'
                CHECK (publish_state IN ('unpublished','published')),
  list_price    numeric(38,8),         -- set when published; NULL otherwise
  list_currency text CHECK (list_currency IN ('CNY','USDT')),
  created_at    timestamptz NOT NULL DEFAULT now(),
  updated_at    timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT ck_published_has_price CHECK (publish_state <> 'published' OR list_price IS NOT NULL)
);
CREATE INDEX ix_skills_owner ON skills (account_id, created_at DESC);            -- ★ /me/skills owner list
CREATE INDEX ix_skills_published ON skills (publish_state) WHERE publish_state = 'published';
CREATE UNIQUE INDEX uq_skills_artifact ON skills (artifact_ref);                  -- one skill row per blob
-- down
DROP TABLE skills;
```
> outbox (§1.8 shape) also exists in forge_db. `skills.account_id` is the single source of truth for the
> **owner-retrieval** authorization path (`api_spec.md §5.1 / §7.2`); the buyer-download path never reads this
> table — it reads `entitlement_db.entitlements`.

### 6.4 ★ forge_commit_intents  (engrave 先行意图日志，危险窗口补偿的真相载体 — FORGE_DOMAIN_RESOLUTION R8)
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
> 保留策略：已收敛行（`skills_landed=true`）保留 30d，对齐冷备期（SYSTEM_DESIGN ④C.21）。

---

## 7. Constraints, indexes, and idempotency summary

### 7.1 Idempotency-enforcing constraints (PR-BE-SPEC-04 DB floor)
| Constraint | Table (db) | Guarantees |
|---|---|---|
| `uq_ledger_acct_ref UNIQUE(account_id, ref_no)` | credit_ledger (account_db) | recharge/credit deduped; duplicate = no-op returning prior fact |
| `uq_reservation_acct_ref UNIQUE(account_id, ref_no)` | reservations (account_db) | idempotent Reserve |
| `pk_nonce PRIMARY KEY(address, nonce)` + `consumed_at` | nonces (account_db) | single-use anti-replay |
| `uq_refresh_hash UNIQUE(token_hash)` | refresh_tokens (account_db) | one row per refresh token; rotate-once + reuse ⇒ family revoke (SECURITY_DESIGN S2) |
| `uq_intent_order UNIQUE(order_no)` | payment_intents (payment_db) | one intent per order |
| `EXCLUDE (currency, locked_amount) WHERE state='held'` (gist 复合, payment-0002) | amount_locks (payment_db) | 同币种内 no two pending intents share a tail（CNY/USDT 隔离）；released 槽 24h 宽限不复用（`released_at` + ix_amount_locks_grace, §3.2 宽限分配注） |
| `payout_no PRIMARY KEY` | payouts (payment_db) | idempotent payout request |
| `uq_hotwallet_ref UNIQUE(ref_no)` | hot_wallet_ledger (payment_db) | hot wallet debited exactly once（payout 行）/ deposit 登记一次；符号一致性由 `ck_hotwallet_kind_sign` 强制（payout 负/deposit 正, payment-0002, 非幂等约束附记） |
| `order_no PRIMARY KEY` | orders (commerce_db) | one order per order_no; paid-once in domain |
| `uq_entitlement_grant UNIQUE(account_id, kind, ref)` | entitlements (entitlement_db) | idempotent grant; asset right per (acct, asset_ref) |
| `forge_id PRIMARY KEY` | forge_commit_intents (forge_db) | one commit intent per forge; reconcile-sweeper 幂等补落 skills（`uq_skills_artifact` 兜底） |
| `key PRIMARY KEY` (Idempotency-Key) | idempotency_keys (per write svc, account_db 实例见 §1.10) | client retry dedup, 24h window（端点窗口差异见 §1.10 注） |

### 7.2 Cross-service FK rule
NO cross-database FK / join (database-per-service). `account_id / order_no / product_id / reservation_id /
asset_ref / skill_id / intent_id / payout_no` are plain id columns reconciled via NATS events. FK is
used **only within an aggregate** (e.g. `identities→accounts`, `forge_steps→forge_jobs`, `skills→forge_jobs`,
`forge_commit_intents→forge_jobs`, `ranked_items→recommendations`, `amount_locks→payment_intents`).

---

## 8. Expand / Contract deploy phasing

The greenfield bring-up is one **expand** migration set (all v0.2 active tables above). Subsequent additive
columns/states (`nail_pack`/`asset` delivery shape, `expired/mismatched` states, `paid_amount`, `mismatch_kind`,
`publish_state/list_price`) follow expand/contract. Discovery-only states such as `status='retired'` are P2 and are
not part of the v0.2 migration set:

| Phase | Steps |
|---|---|
| **expand** | add nullable column / add new enum value to CHECK / create new table — backward compatible; old code ignores new columns. Deploy schema **before** code. |
| **migrate_data** | backfill where needed (e.g. set `wallets.reserved=0`, default `publish_state='unpublished'`); idempotent, re-runnable; `pre_deploy_check_sql` counts affected rows. |
| **contract** | only **after** all code reads/writes the new shape: tighten (NOT NULL, narrow CHECK, drop legacy column). Each contract step has a `down_ddl` re-adding the column/value. |
| **verify** | `post_deploy_verify_sql` asserts row counts and that no row violates the new CHECK before contract proceeds. |

**Reversibility**: all changes here are reversible (`reversible=true`, `migrations_with_down_pct=100`,
`irreversible_with_backup_strategy_pct=100` — vacuously, there are no irreversible changes). A future **destructive
contract step that drops a column with live data is the only case requiring `backup_strategy`**: per MEMORY rule,
any change to `credit_ledger` / `wallets` (credits accounting) requires a **cold `pg_dump` of account_db** to
`backups/account_db_<ts>.dump` (retain 30 days) **before** the migration, never an online-only mutation — and the
same cold-backup discipline applies to memory/world-model-coupled data. `rollback_plan.expected_data_loss_risk =
none` for expand/migrate steps; `medium` for any future destructive contract step (mitigated by the cold backup).
`rollback_command = migrate -path migrations/<svc> -database $DSN down 1`; `rollback_window_minutes = 15`.
