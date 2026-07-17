# Windborne Agent Production SaaS Backend Scope

> v0.2 backend implementation scope. This document is the implementation entrypoint for a microservice build. It
> narrows the existing architecture into shippable service boundaries, runtime components, contracts, operator
> surfaces, and acceptance tests.

## 0. Product Definition

Windborne v0.2 is an **agent skill production SaaS**:

1. Users sign in.
2. Users submit a natural-language forge intent.
3. The platform runs a DeepSeek-backed forge worker.
4. A successful forge creates a downloadable skill artifact.
5. Standard forge price is **500 fen-credit = ¥5**.
6. DeepSeek execution cost baseline is **¥0.5 per forge**.
7. Each account gets **one successful free forge**.
8. Users can recharge credits and buy the fixed **¥5000 nail_pack** asset.

Out of v0.2: Discovery recommendation, course/subscription delivery, refund automation, multi-tenant workspace,
RBAC, marketplace browsing, automatic renewal.

## 1. Service Topology

| Service | Port | DB | Runtime role | Ships in v0.2 |
|---|---:|---|---|---|
| gateway | 8080 | none | public API entry, JWT verification, route proxy, BFF reads | yes |
| account | 8081 | account_db | identity, JWT issuing, wallet, free forge quota, reservations | yes |
| commerce | 8082 | commerce_db | product catalog, order lifecycle, fulfilment mapping | yes |
| payment | 8083 | payment_db | payment intent, amount lock, webhook verification, payout P1 | yes |
| entitlement | 8084 | entitlement_db | asset grants, buyer download authorization, access audit | yes |
| nailforge-control | 8085 | forge_db | forge job control plane, skill records, owner download | yes |
| forge-worker | 8090 | none | stateless Go pipeline; recovery via JetStream redelivery and idempotent control callbacks | yes |
| admin | 8087 | admin_db | internal/SSH operator API and feedback store | yes |
| embedding | internal image port | none | degradable BGE-M3 embedding channel; FTS fallback | yes |
| discovery | 8086 | discovery_db | intent recommendation and skill index | P2 only |

The control plane and current forge worker are Go. The worker is a separate deployable runtime from
`nailforge-control` and has no database checkpoint dependency.

## 2. Deployment Units

### 2.1 Required Processes

| Process | Responsibility |
|---|---|
| `gateway` | Validate JWT, strip spoofed identity headers, inject `X-Account-Id`, proxy public routes. 绝不代理 `/internal/**` (route table explicitly excludes the prefix); `/webhooks/*` raw-body 反代不做 JWT (streaming reverse proxy preserves raw body for HMAC). ✅已裁决 见 SECURITY_DESIGN S4 |
| `account` | Serve auth and wallet APIs; run reservation TTL sweeper; publish account/wallet events. |
| `commerce` | Serve products/orders; consume `PaymentSettled`; publish `OrderFulfilled`. |
| `payment` | Create provider payment intents; verify webhooks; run intent expiry sweeper; run provider poll reconciler (30s, payment_integration_spec §5); run payout poller in P1. |
| `entitlement` | Consume file fulfilment; grant asset; sign buyer download URLs. |
| `nailforge-control` | Accept forge jobs; enqueue work; receive worker phase/billing callbacks; persist skills. |
| `forge-worker` | Pull forge jobs; run materials/clarify/confirm/decompose/reserve/fire/lint/earth/engrave/water/acceptance flow; upload artifacts; heartbeat long jobs with JetStream `InProgress`. |
| `admin` | Serve feedback/operator reads on the internal network; no public Web proxy. |
| `embedding` | Serve BGE-M3 vectors; failure degrades Nailforge retrieval to FTS. |
| `outbox-relay` | Embedded in each event-owning service; publish unsent outbox rows to NATS JetStream. |

### 2.2 Infrastructure

| Component | Required use |
|---|---|
| PostgreSQL | active database-per-service: account_db, commerce_db, payment_db, entitlement_db, forge_db, admin_db. `forge_worker_db` is an unused forward-compatible reserve. |
| NATS JetStream | durable events and `forge.jobs` work queue. |
| Object store | artifact blobs: generated skill bundle and fixed nail_pack. |
| DeepSeek relay | key pool, rate limits, retry/backoff, cost accounting. |
| Secret store | `ACCOUNT_JWT_PRIVATE_KEY` · `GATEWAY_JWT_PUBLIC_KEYS` · `JWT_ACCESS_TTL=900` · `REFRESH_TTL=720h` · `INTERNAL_TOKEN` · `ARGON2_MEMORY=65536,ARGON2_TIME=3,ARGON2_THREADS=2` · `LOGIN_LOCKOUT_THRESHOLD=5,LOGIN_LOCKOUT_MINUTES=15`, plus provider secrets, BTCPay keys, VMQ key, TRON hot wallet key, object store credentials. v0.2 落点 = compose `.env` file (permission 600) + 异地加密备份; Vault/KMS deferred to P2. ✅已裁决 见 SECURITY_DESIGN S7 |
| Prometheus + Alertmanager | metrics scrape（每服务主端口暴露 `GET /metrics`）与告警路由（Telegram 通道）；部署形态/抓取配置表/告警规则归档 = ops_and_deploy.md §3。v0.2 单机 compose 内网组件，不发布宿主端口（SSH 隧道访问）。✅已裁决 见 ops_and_deploy.md §1/§3 (O1) |

## 3. Service Contracts

### 3.1 Gateway

Public responsibilities:

- Verify `Authorization: Bearer <jwt>`.
- Strip inbound `X-Account-Id`, `X-User-Id`, and any identity override headers.
- Inject `X-Account-Id = claims.sub`.
- Proxy `/v1/**` and `/me/**`.
- Provide BFF read models for dashboard, wallet, orders, forge jobs, skills, library, downloads.

Minimum v0.2 routes:

| Route | Downstream |
|---|---|
| `/v1/auth/**` | account |
| `/v1/wallet/balance` | account |
| `/v1/products/:id`, `/v1/orders/**` | commerce |
| `/webhooks/wechat`, `/webhooks/usdt` | front-proxy→gateway raw 反代→payment（签名在 payment 侧验，gateway 不做 JWT、保留 raw body/query。✅已裁决 见 SECURITY_DESIGN S4） |
| `/v1/assets/:asset_ref/download` | entitlement |
| `/v1/forge/**`, `/v1/skills/**` | nailforge-control |
| `/me/**` | composed reads/proxies |

Gateway must not issue JWTs. Account issues JWTs; gateway validates.

### 3.2 Account

Owns:

- `accounts`
- `identities`
- `credentials`
- `refresh_tokens`
- `wallets`
- `credit_ledger`
- `reservations`
- `nonces`
- `outbox`

> Note: `login/wechat` 砍出 v0.2, marked P1 deferred (资质前置); `identities.provider` CHECK keeps the `'wechat'` enum value so P1 enablement needs zero migration. ✅已裁决 见 SECURITY_DESIGN S8

Required APIs:

| API | Purpose |
|---|---|
| `POST /v1/auth/register` | Create account and default wallet with `free_forge_quota=1`. |
| `POST /v1/auth/login/password` | Password login. |
| `POST /v1/auth/login/wallet/challenge` | Issue nonce. |
| `POST /v1/auth/login/wallet/verify` | Verify wallet signature. |
| `POST /v1/auth/refresh` | Refresh JWT. |
| `POST /v1/auth/logout` | Revoke the presented refresh token (public + body credential); idempotent 200 (SECURITY_DESIGN S2). |
| `POST /v1/auth/password/change` | JWT-authed `{old_password, new_password}`: 验旧 → argon2id 写新 → 吊销全部 refresh token family。✅已裁决 (O10) |
| `POST /v1/wallet/reserve` | Hold 500 fen-credit for paid forge. |
| `POST /v1/wallet/reserve-free` | Hold free forge quota. |
| `POST /v1/wallet/commit` | Debit held paid reservation. |
| `POST /v1/wallet/commit-free` | Consume free forge quota. |
| `POST /v1/wallet/release` | Release paid hold. |
| `POST /v1/wallet/release-free` | Release free hold without consuming quota. |
| `POST /v1/wallet/credit` | Internal credit grant from fulfilment event only. |
| `GET /v1/wallet/balance` | Balance, reserved, available, free quota. |

Rules:

- `credit_ledger UNIQUE(account_id, ref_no)` is the credit idempotency floor.
- `reservations UNIQUE(account_id, ref_no)` is the reservation idempotency floor.
- `Commit` after `Release` returns `ErrResNotHeld`.
- `Release` after `Commit` returns `ErrResNotHeld`.
- TTL sweeper releases expired `held` reservations and emits `CreditsReleased{cause=ttl_sweep}`.
- Credit calculation for recharge is done here from `OrderFulfilled{kind=credits, amount_rmb}`:
  `credits = floor(amount_rmb * 100 / discount)`.

### 3.3 Commerce

Owns:

- `products`（履约配置列名 = `grant_spec`：原 `grant` 为 PostgreSQL 保留字改名，DDL/DTO/L3 全站同步。✅已裁决 (O7)）
- `orders`
- `idempotency_keys`
- `outbox`

Product kinds:

- `credits_pack`
- `nail_pack`

Required APIs:

| API | Purpose |
|---|---|
| `GET /v1/products/:id` | Public product read. |
| `POST /v1/orders` | Create order and payment intent. Body 必传 `provider ∈ {wechat_vmq, usdt_btcpay}`，透传 CreateIntent。✅已裁决 (O5) |
| `GET /v1/orders/:order_no` | Owner order read. |
| `GET /internal/orders/by-asset` | Entitlement 202 race disambiguation（202 与否由调用方判定）。schema 见 api_spec。✅已裁决 (O6) |
| `POST /internal/orders/:order_no/mark-paid` | Internal consumer entrypoint or service method. |

Rules:

- `credits_pack` fulfilment emits `OrderFulfilled{kind=credits, amount_rmb}`.
- `nail_pack` fulfilment emits `OrderFulfilled{kind=file, asset_ref}`.
- `placed -> paid -> fulfilled`.
- `placed -> expired` on `PaymentIntentExpired`.
- A paid order must be fulfilled exactly once.

### 3.4 Payment

Owns:

- `payment_intents`
- `amount_locks`
- `payouts`
- `hot_wallet_ledger`
- `idempotency_keys`
- `outbox`

Required APIs:

| API | Purpose |
|---|---|
| `POST /internal/intents` | Create payment intent for commerce order. |
| `GET /webhooks/wechat` | Verify VMQ callback (query string 传参；V免签 notify 为 GET，旧文 POST 作废) and settle/mismatch. ✅已裁决 (O12/X3) 见 payment_integration_spec §1.5 |
| `POST /webhooks/usdt` | Verify BTCPay raw-body HMAC and settle/mismatch. |
| `GET /internal/intents/:intent_id` | Internal state read. |
| `POST /v1/payout` | P1 payout request. |
| `GET /v1/payout/:payout_no` | Payout read. |
| `POST /internal/payout/:payout_no/confirm` | Payout poller state update. |

Rules:

- Fixed FX: `1 USDT = ¥6`.
- USDT expected amount: `round(rmb / 6, 6dp) + delta`.
- Delta pool: `0.000001..0.000999`.
- VMQ and USDT use exact amount matching.
- Signature-valid wrong amount goes to `mismatched`, emits `PaymentAmountMismatched`, and never fulfils.
- 无新增表，但 `payment_intents.state` 扩 `failed_provision`（provider 开票失败终态：释放 amount_lock，对 commerce 返 503 `ProviderUnavailable`，不发 `PaymentIntentExpired`），`mismatch_kind` 扩 `late_after_expire`（`expired|failed_provision` 后真实到账 → `mismatched(late_after_expire)` quarantine，绝不静默 settle）。✅已裁决 见 payment_integration_spec §4.2/§4.4 (P4/P5/X13)
- `provider_poll_reconciler`（30s 周期）扫 `state∈{created,processing}` intents 主动回查 provider（CNY `GET /getOrder`、USDT GET invoice）；webhook 与轮询双路汇聚同一 settle-once 幂等点——V免签 notify 无自动重试，轮询是兜底主路径。✅已裁决 见 payment_integration_spec §5 (P3)
- No `/v1/refund`, no `refunds` table. Refunds are manual/email outside the system.

### 3.5 Entitlement

Owns:

- `entitlements`
- `asset_access_log`
- `outbox`

Required APIs:

| API | Purpose |
|---|---|
| `GET /v1/entitlements/check` | Owner entitlement read. |
| `POST /internal/entitlements/grant` | Internal grant from `OrderFulfilled{kind=file}`. |
| `GET /v1/assets/:asset_ref/download` | Buyer asset download. |

Rules:

- Only `kind=asset` ships in v0.2.
- Asset rights are perpetual.
- Grant is idempotent by `(account_id, kind, ref)`.
- Buyer download states:
  - active entitlement -> signed URL.
  - paid file order but grant in flight -> `202 DownloadPending`.
  - no entitlement and no paid file order -> `403 AssetNotEntitled`.
- Buyer download never checks skill ownership.

### 3.6 Nailforge Control Plane

Owns:

- `forge_jobs`
- `forge_steps`
- `skills`
- `forge_commit_intents`
- `idempotency_keys`
- `outbox`

Required APIs:

| API | Purpose |
|---|---|
| `POST /v1/forge` | Accept `{intent_brief, materials_ref?}` and enqueue job. |
| `GET /v1/forge/:id` | Owner job status. |
| `GET /v1/forge/:id/stream` | P1 deferred and **not registered**; polling `GET /v1/forge/:id` is the current contract. |
| `POST /v1/forge/:id/clarify` | Active owner endpoint for answering the pending clarify turn. |
| `POST /v1/forge/:id/abandon` | v0.2. Cancel job: `pending`/`queued` -> `rejected` (zero billing or release), `forging` -> fail_release; idempotent, terminal states return current status (FORGE_DOMAIN_RESOLUTION R7). |
| `POST /v1/skills/:id/publish` | P2 if a la carte is enabled; disabled in v0.2 UI. |
| `POST /v1/skills/:id/unpublish` | P2 if publish is enabled. |
| `GET /internal/skills/:id/artifact-url` | Owner artifact URL after ownership is resolved. |
| `POST /internal/forge/:id/phase` | Worker phase callback. Schema: api_spec §5 / FORGE_DOMAIN_RESOLUTION R7. |
| `POST /internal/forge/:id/billing` | Worker/control billing transition callback; billing centralized here（已裁决）. Schema: api_spec §5 / FORGE_DOMAIN_RESOLUTION R7. |
| `GET /internal/forge/:id/billing-state` | Resolve uncertain billing state after retry/crash. Schema: api_spec §5 / FORGE_DOMAIN_RESOLUTION R7. |

Rules:

- `POST /v1/forge` does token precheck before any wallet hold.
- If `free_forge_quota > 0`, use free reservation.
- Otherwise reserve 500 fen-credit.
- Insufficient credits rejects the job before `forging`.
- Successful worker output commits wallet then persists skill.
- Failed worker output releases wallet and marks job failed.
- `CreditsReleased{cause=ttl_sweep}` marks still-forging jobs failed with `ttl_release`.
- `queued` means acceptance finished (token gate + reserve + enqueue all succeeded) and the job awaits the first worker phase callback (FORGE_DOMAIN_RESOLUTION R2).
- Acceptance watchdog: `pending` past `ACCEPT_DEADLINE` (5m) or `queued` past `QUEUE_DEADLINE` (15m) is resolved via `GET /internal/forge/:id/billing-state`, then rejected/failed with zero or released billing (FORGE_DOMAIN_RESOLUTION R3).
- engrave writes a `forge_commit_intents` row before the main transaction; a reconcile-sweeper (30s) idempotently back-fills `skills` from unlanded intents (FORGE_DOMAIN_RESOLUTION R2/R3).

### 3.7 Forge Worker

Owns:

- No customer-facing API.
- No database; `forge_worker_db` is a reserved empty database.
- Pull consumer for `forge.jobs`.

Required pipeline:

| Phase | Required output |
|---|---|
| wind | Intent route, constraints and material query. |
| materials | Hybrid FTS/vector retrieval with FTS degradation. |
| clarify | Optional owner question; ack current work item and resume by re-enqueue. |
| confirm | Material sufficiency and plan verdict before charge. |
| decompose | Independent package list and tier selection gate. |
| reserve | Control-plane billing reservation state confirmation. |
| fire | Nail generation/re-generation under token and atomicity contracts. |
| lint | Deterministic symbol/package/granularity/conformance checks. |
| earth | Quality and provenance audit verdict. |
| engrave | Commit boundary and artifact persistence intent. |
| water | Packaged deliverable and manifest in object storage. |
| acceptance | Final flag and delivery acceptance verdict. |

Worker invariants:

- Control-plane state and idempotent callbacks are the checkpoint truth.
- Repeat delivery of the same work message re-enters safely without duplicate skill or double billing.
- Long LLM calls send JetStream `InProgress` heartbeat every 30s against the 90s AckWait.
- All DeepSeek calls go through relay with cost recording.
- Real cost must be recorded per phase and per job.
- The worker never calls account directly; commit/release go only through `POST /internal/forge/:id/billing` and the control plane executes the billing chain (FORGE_DOMAIN_RESOLUTION R2).
- If worker crashes after reserve, account TTL sweep eventually releases and control plane marks job failed.

## 4. Event Catalog

### 4.1 Active v0.2 Events

| Event | Producer | Consumer | Idempotency key |
|---|---|---|---|
| `AccountRegistered` | account | audit/read model | account_id |
| `IdentityLinked` | account | audit/read model | provider+provider_uid |
| `WalletCredited` | account | audit/read model | account_id+ref_no |
| `CreditsReserved` | account | nailforge/read model | reservation_id |
| `CreditsCommitted` | account | nailforge/cost audit | reservation_id |
| `CreditsReleased` | account | nailforge | reservation_id |
| `OrderPlaced` | commerce | audit/read model | order_no |
| `OrderFulfilled` | commerce | account or entitlement | order_no |
| `PaymentIntentCreated` | payment | audit/read model | intent_id |
| `PaymentSettled` | payment | commerce | order_no |
| `PaymentIntentExpired` | payment | commerce | intent_id |
| `PaymentAmountMismatched` | payment | operator | intent_id |
| `PayoutRequested` | payment | audit | payout_no |
| `PayoutBroadcast` | payment | audit | payout_no |
| `PayoutConfirmed` | payment | audit/accounting | payout_no |
| `PayoutFailed` | payment | operator | payout_no |
| `PayoutFrozen` | payment | operator | payout_no |
| `AssetGranted` | entitlement | gateway/read model | account_id+asset_ref |
| `AssetAccessIssued` | entitlement | audit | trace_id |
| `ForgeRequested` | nailforge | read model | forge_id |
| `ForgeCompleted` | nailforge | read model | forge_id |
| `ForgeFailed` | nailforge | read model/operator | forge_id |
| `SkillForged` | nailforge | read model | skill_id（payload 扩 `doc_status`/`bundle_state`, event_wire_spec §5） |
| `DeliverableUpgraded` | nailforge | read model | (skill_id,bundle_state) |
| `BackfillExhausted` | nailforge | operator（告警面，无队列消费者，对齐 event_wire_spec §1 E27） | skill_id |

### 4.2 Work Queue

`forge.jobs` is a JetStream work queue.

Message:

```json
{
  "forge_id": "uuid",
  "account_id": "uuid",
  "intent_brief": "string",
  "materials_ref": "optional-string",
  "idempotency_key": "string"
}
```

Rules:

- `Nats-Msg-Id = forge_id`.
- Durable pull consumer.
- Ack explicit.
- MaxDeliver = 5.
- DLQ subject = `forge.jobs.dlq`.
- Worker must send `InProgress` heartbeat before AckWait expires during long DeepSeek calls.

## 5. Data Ownership

| Data | Owner | Other services may store |
|---|---|---|
| Account identity | account | account_id only |
| Wallet balance/reservations | account | reservation_id only |
| Product/order | commerce | order_no/product_id only |
| Payment provider refs | payment | order_no only |
| Asset entitlement | entitlement | asset_ref only |
| Forge job/skill | nailforge-control | forge_id/skill_id/artifact_ref only |
| Worker execution recovery | nailforge-control + JetStream | forge_id, phase callbacks and idempotency keys only |
| Artifact blob | object store | artifact_ref only |

No cross-database foreign keys. Cross-service reconciliation uses events and ids.

## 6. Operator Backend

v0.2 needs operator surfaces even if they are internal-only endpoints or CLI commands. Without these, money and
forge failures cannot be run safely.

鉴权模型 = SECURITY_DESIGN S3（✅已裁决）: all operator reads/actions land on `/internal/ops/*` endpoints owned by
each service, 不经 gateway 暴露 (gateway does not route this prefix); auth = `X-Internal-Token`; audited actions
（全部 `/internal/ops/*` 动作 POST，✅已裁决 O9）请求体必带 `note`, and the service writes an audit log entry
(slog audit=true). Operator entry = CLI `wbctl` (P0 可用 curl 脚本代替) directly against internal network ports.
No RBAC/role claim in v0.2.

### 6.1 Required Operator Reads

> 端点契约（路径/请求/响应 schema，8 读面 + 7 动作 + G-66 三动作）= api_spec §9。✅已裁决 (O9)

| Surface | Minimum fields |
|---|---|
| Payment quarantine list | intent_id, order_no, provider, expected, paid, mismatch_kind, created_at. |
| Payment intent detail | state, provider_ref, amount lock, webhook attempts, raw provider event hash. |
| Orders | order_no, account_id, product kind, status, amount, payment intent id. |
| Wallet account view | balance, reserved, free_forge_quota, recent ledger, held reservations. |
| Forge jobs | forge_id, account_id, status, phase, token cost, fail_reason, reservation_id. |
| Artifacts | skill_id, artifact_ref, object head status, manifest summary. |
| Payouts | payout_no, state, tx_hash, confirmations, reason. |
| Outbox | service, unsent count, oldest unsent age. |

### 6.2 Required Operator Actions

| Action | Guard |
|---|---|
| Mark mismatched payment reviewed | Never auto-fulfil; requires note. |
| Retry outbox relay | Idempotent by event id. |
| Retry/abandon forge job | Only if not terminal; must preserve billing state. |
| Force release stale reservation | Account-only action; emits `CreditsReleased`. |
| Re-sign artifact URL for owner/buyer | Must re-run owner/entitlement predicate. |
| Freeze payout | Only before confirmed. |
| Mark payout failed | Only from requested/signing/broadcast/frozen. |
| Suspend account | `POST /internal/ops/accounts/:id/suspend`; note 必填。✅已裁决 (O10/G-66) |
| Unsuspend account | `POST /internal/ops/accounts/:id/unsuspend`; note 必填。✅已裁决 (O10/G-66) |
| Reset credential | `POST /internal/ops/accounts/:id/reset-credential` → 200 `{one_time_token, expires_at}`(30min，响应形态以 api_spec §9 为准)，站主人工转交，用户经公开端点 `POST /v1/auth/password/reset` 置新密码; note 必填。✅已裁决 (O10/G-66) |

## 7. Observability

> **✅observability_spec：埋点/日志/trace/告警的唯一权威 = `docs/eng_spec/observability_spec.md`**（指标注册表 §1、日志规范 §2、trace §3、告警索引 §4）。本节为需求级最小集速览；指标名/label 以彼文为准（已按其 §1.8 别名作废表修正旧名）。

### 7.1 Required Metrics

| Metric | Labels |
|---|---|
| `http_requests_total` | service, method, endpoint, status_code（✅method 补入，observability_spec §1.0） |
| `outbox_unsent_rows` | service |
| `outbox_oldest_unsent_age_seconds` | service |
| `wallet_reservations_total` | kind, result |
| `wallet_commits_total` | kind, result |
| `wallet_releases_total` | kind, cause |
| `payments_settled_total` | provider |
| `payment_quarantine_total`（✅旧名 `payment_mismatches_total` 作废，observability_spec §1.8 #1） | provider, kind |
| `forge_jobs_total` | result |
| `forge_phase_duration_seconds` | phase |
| `forge_deepseek_cost_usd_total`（✅USD 计；旧名 `forge_deepseek_cost_yuan_total` 作废，observability_spec §1.8 #3） | phase |
| `forge_deepseek_tokens_total` | phase, direction |
| `forge_token_gate_rejected_total` | gate (l0\|l1) |
| `artifact_upload_failures_total` | reason |
| `asset_downloads_total` | path, result |
| `payouts_total` | state |

### 7.2 Required Alerts

| Alert | Condition |
|---|---|
| Payment quarantine | Any new mismatch in 15 minutes. |
| Outbox stuck | Oldest unsent age > 5 minutes. |
| Forge cost spike | P95 forge DeepSeek cost > ¥0.5 baseline by configured multiplier. |
| Forge success drop | Success rate below configured threshold. |
| Reservation TTL releases spike | `ttl_sweep` releases above threshold. |
| Late commit rejected | Any `ErrResNotHeld` from commit path. |
| VMQ monitor down | Heartbeat missing. |
| BTCPay webhook failures | Signature or provider errors above threshold. |
| Payout frozen/failed | Any P1 payout terminal failure/frozen. |

Logs must hash account ids and must never include prompts, full artifacts, JWTs, provider secrets, wallet signatures,
private keys, or raw webhook secrets.（✅本段红线已并入唯一清单 = observability_spec §2.3）

## 8. Cost Controls

| Control | Default |
|---|---|
| Standard forge price | 500 fen-credit = ¥5 |
| DeepSeek cost baseline | ¥0.5 per successful or failed execution attempt |
| Pre-reserve token estimate gate | Required. Two-level gate: L0 coarse acceptance gate + L1 cumulative hard gate; constants in FORGE_DOMAIN_RESOLUTION R4 |
| Max attempts per forge | 1 MVP, configurable later |
| Max reforge inside same paid forge | 3 (config MAX_REFORGE; internal quality loop, no extra billing; cost capped by FORGE_TOKEN_BUDGET) |
| Per-account active forge sessions | 3 |
| Global in-flight forge jobs | config, start low |
| Free forge quota | 1 successful free forge per account |
| Free forge token cap | Same or lower than paid cap |

If actual cost exceeds the configured per-forge ceiling, the worker must fail the job before commit and release the
reservation. Cost data must still be written for margin analysis.

## 9. Acceptance Matrix

### 9.1 Money and Wallet

| Scenario | Expected result |
|---|---|
| Register account | wallet exists with `balance=0`, `reserved=0`, `free_forge_quota=1`. |
| Recharge ¥100 | payment settled -> order fulfilled -> wallet credited 10000 fen-credit. |
| Recharge ¥600 | wallet credited 75000 fen-credit. |
| Recharge ¥1000 | wallet credited 153846 fen-credit. |
| Duplicate `OrderFulfilled` | wallet credited once. |
| Paid forge success | reserve 500 -> commit -> balance decreases 500. |
| Paid forge failure | reserve 500 -> release -> balance unchanged. |
| Late commit after TTL release | returns `ErrResNotHeld`; no debit. |

### 9.2 Free Forge

| Scenario | Expected result |
|---|---|
| First forge success | `reserve-free -> commit-free`; `free_forge_quota` becomes 0; no ledger debit. |
| First forge failure | `reserve-free -> release-free`; `free_forge_quota` remains 1. |
| Free forge token gate exceeded | job rejected before reserve; quota remains 1. |
| Concurrent free forge attempts | at most one successful free commit; concurrent attempts auto-downgrade to paid reserve (✅已裁决 D4/api_spec §5: `ErrNoFreeQuota`→自动降级). |

### 9.3 Payment

| Scenario | Expected result |
|---|---|
| Valid VMQ callback exact amount | `PaymentSettled`; returns literal `success`. |
| Valid BTCPay `InvoiceSettled` exact amount | `PaymentSettled`. |
| Valid signature wrong amount | `PaymentAmountMismatched`; no fulfilment. |
| Intent TTL expires | `PaymentIntentExpired`; order becomes expired. |
| Delta slot exhaustion | order placement returns retryable error; no reused amount. |

### 9.4 Forge Production

| Scenario | Expected result |
|---|---|
| Valid intent with free quota | job accepted, worker runs, skill created, owner can download. |
| Valid intent with paid credits | reserve paid credits, worker runs, skill created, commit happens once. |
| DeepSeek wind failure | job failed, reservation released, cost recorded. |
| Artifact upload failure | nail blob upload failure before engrave → job failed + release (no commit); doc backfill failure after engrave → degraded delivery, commit stands (✅水域铁律: 水失败≠交易失败, FORGE_DOMAIN_RESOLUTION R2/水域 §2). |
| Worker crashes after reserve | TTL release occurs, control plane marks job failed. |
| Duplicate work queue delivery | worker re-enters through control-plane state/idempotent callbacks; no duplicate skill and no double commit. |

### 9.5 Asset Delivery

| Scenario | Expected result |
|---|---|
| Buy nail_pack | order fulfilled -> entitlement granted -> buyer gets signed URL. |
| Buyer downloads before grant consumer finishes | `202 DownloadPending`. |
| Stranger downloads asset | `403 AssetNotEntitled`. |
| Owner downloads own generated skill | signed URL from owner path without entitlement check. |
| Buyer downloads purchased asset | signed URL from entitlement path without skill ownership check. |

## 10. Implementation Order

1. Shared libraries: config, db, outbox, event envelope, HTTP client, auth middleware.
2. Account identity + wallet + free forge quota.
3. Commerce products/orders with mock payment intent.
4. Payment mock provider, then BTCPay, then VMQ.
5. Entitlement asset grant and signed URL.
6. Nailforge control plane with mock worker.
7. Forge worker with DeepSeek relay and object store.
8. End-to-end acceptance tests.
9. Operator reads/actions.
10. P1 payout.

## 11. Definition of Done

The backend is v0.2 complete only when all are true:

- The acceptance matrix in §9 passes in automated integration tests.
- Every service has migrations, rollback SQL, health endpoint, and outbox relay.
- The forge worker can run with a mock DeepSeek adapter and a real DeepSeek adapter.
- Cost is recorded per forge and compared to the ¥0.5 baseline.
- Operator can inspect and handle payment mismatch, stuck forge, stale reservation, stuck outbox, and payout failure.
- Cross-account access tests prove isolation for orders, wallet, forge jobs, skills, assets, and downloads.
- No active route/table/event implements course, subscription, refund, or discovery in v0.2.
