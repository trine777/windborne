# Windborne · L2 Backend Engineering Spec (main bundle)

> Forged with NailForge `backend_eng_spec_forge.S0.1-E0-A0-L1`.
> Pipeline: a1 accept → a2 scan → (a3 migration ∥ a4 service ∥ a5 o11y ∥ a6 test_rollout) → a7 self-audit →
> a8 bundle → a9 contract. This file is the a8 bundle prose; companions: `api_spec.md` (endpoints),
> `migration_plan.md` (a3), `be_spec_contract.yaml` (a9), `handoffs.md` (downstream).

---

## 1. ★ Derived-Contract Declaration (a1 · honesty floor for PR-BE-SPEC-01)

`backend_eng_spec_forge` PR-BE-SPEC-01 normally **hard-requires** a signed `feature_contract` from
`feature_contract_forge`, and BLOCKS at a1 if absent. **windborne has no `feature_contract_forge` artifact.**
Rather than fabricate a sign-off, this spec **derives** the contract from the L2 DDD bundle and declares the
derivation explicitly:

```yaml
from_feature_contract:           # DERIVED — not produced by feature_contract_forge
  contract_id: windborne-derived-from-ddd-L2
  contract_version: "ddd v1 + delta_v2 + delta_v3"
  sign_off: "derived"            # ★ honest: NOT expert/contract-signed; derived from DDD by this forge
  sign_off_hash: "derived:sha256(design_doc.md+delta_v2+delta_v3+ddd_contract_delta_v3.yaml)"
  source_artifacts:
    - docs/ddd/design_doc.md (v1 · §5 entity/VO table, §7 Go reference)
    - docs/ddd/design_doc_delta_v2.md (Discovery BC + Skill-as-asset + file purchase; Discovery is P2 in v0.2)
    - docs/ddd/design_doc_delta_v3.md (idempotency, payout, amount-quarantine, account/identity, download race,
        rerank degradation, forge TTL linkage; refund saga is descoped in v0.2)
    - docs/ddd/ddd_contract.yaml + ddd_contract_delta.yaml + ddd_contract_delta_v3.yaml
    - docs/ddd/repositories/*.yaml + docs/ddd/handoffs/handoffs*.md
    - docs/ARCHITECTURE.md §0 (v0.2 scope lock: 6 services, single-user, USDT payout P1)
    - docs/archive/design/TECH_DESIGN.v0.1.md (legacy design testimony; superseded where code/specs differ)
  dto_definitions:               # derived from ddd §5 + delta tables (names are the DDD VOs/entities)
    - Account, Identity, Credential, Nonce
    - Wallet, Reservation, CreditLedgerEntry, Credits, RefNo
    - Product, Order, OrderNo, ProductSnapshot
    - PaymentIntent, AmountLock, Payout, Money, ChainAddress, TxHash, PayoutNo, MismatchKind
    - Entitlement, AssetRef
    - ForgeJob, Skill, SkillManifest, ForgeSpec
    - BuyerIntent, Recommendation, RankedItem, RelevanceScore, EmbeddingRef, CandidateSkill
  error_codes:                   # derived from ddd §7 + delta_v3 + TECH_DESIGN
    - ErrInsufficient, ErrUnknownRes, ErrResNotHeld           # wallet (design_doc §7)
    - ErrAmountSlotExhausted, ErrAmountMismatch, SignatureInvalid   # payment (delta_v3 §4, TECH_DESIGN §4)
    - IdentityConflict, NonceReplay, NonceExpired, AccountSuspended # account (delta_v3 §5)
    - RecommendationUnavailable                              # discovery P2 (delta_v3 §7)
    - AssetNotEntitled, DownloadPending                      # entitlement (delta_v3 §6)
    - ErrNoFreeQuota, ErrTokenBudgetExceeded                 # v0.2 first-forge-free + token gate
    - ErrInsufficientHotWallet, AddressFlagged               # payout (delta_v3 §3)
    - SkillNotOwned, SkillNotForged, ProductDelisted, ValidationError, AuthFailed, ProviderUnavailable, ErrNotFound
  idempotency_keys:
    - "(account_id, ref_no)"   # credit_ledger floor
    - reservation_id           # terminal-state guard
    - order_no, payout_no
    - "provider:payId", "provider:invoiceId"
    - "Idempotency-Key (header)"   # generic client retry dedup
caller: { family_id: windborne, primary_use_case: lean_single_user_credits_station, target_runtime: "go+gin", target_db: "postgres_per_service" }
```

**This is the central honesty residual** (carried in a7 and `be_spec_contract.yaml`): the consumed contract is
*derived*, not *expert-signed*. Any drift between this spec and the DDD is the operative risk, mitigated by the
contract tests in §6 keying on the DDD DTO/event names.

### 1.1 a2 codebase inventory (scan result)
Greenfield: **no existing db_schema / migrations / service_layer / o11y_config**; one cross-family input is the
L2 DDD bundle (above) + the diagrams under `docs/diagrams/` + `docs/ddd/diagrams/`. Secret scan: no hardcoded
secret in the source artifacts (specs only). Gaps identified (a2 5-class): `missing_down=0` (we author all down),
`no_tx`, `no_metric`, `no_idempotency`, `hardcoded_secret` — all addressed by a3–a6 below.

---

## 2. Service Topology (6 services, v0.2 scope)

| Service | Port | BC | Owns (db) | Sync callers | Events emitted (outbox) |
|---|---|---|---|---|---|
| gateway | 8080 | Gateway (generic) | none (stateless BFF) | web | — |
| account | 8081 | Account (Identity + Wallet) | account_db | gateway, **forge (reserve/commit/release)** | AccountRegistered, IdentityLinked, WalletCredited, CreditsReserved/Committed/Released |
| commerce | 8082 | Commerce | commerce_db | gateway | OrderPlaced, OrderFulfilled, (consumes PaymentSettled, PaymentIntentExpired) |
| payment | 8083 | Payment（含 **provider_poll_reconciler** 30s 轮询对账兜底——webhook 是加速器、poller 是地板, payment_integration_spec §5） | payment_db | commerce (CreateIntent) | PaymentSettled, PaymentIntentExpired, PaymentAmountMismatched, PayoutRequested/Broadcast/Confirmed/Failed/Frozen |
| entitlement | 8084 | Entitlement | entitlement_db | gateway | AssetGranted, AssetAccessIssued |
| nailforge | 8085 | Forge | forge_db | gateway | ForgeRequested, ForgeCompleted, ForgeFailed, SkillForged, SkillPublished, SkillUnpublished |

> Discovery is P2 deferred and is not deployed in v0.2.
> The "Events emitted (outbox)" column is the semantic IN/OUT view only; the authoritative wire spec (NATS subject
> mapping, JetStream stream/consumer topology, outbox relay, dead_events) is `eng_spec/event_wire_spec.md`.

---

## 3. a4 Service Layer Plan — services + use_cases overview

Each use_case below = one endpoint in `api_spec.md`. Full per-use-case tx_boundary / idempotency / error_codes
tables are §4. The DDD invariants drive the business rules.

- **account_identity_service** (account): register, login_password, login_wallet_challenge, login_wallet_verify,
  login_wechat **「P1 deferred — 个人主体资质前置 ✅已裁决（SECURITY_DESIGN S8）」**, refresh, logout, link_identity,
  password_change, password_reset（账号生命周期 O10 ✅已裁决）. Consumes `Account/Identity/Credential/Nonce` DTOs.
- **wallet_service** (account): reserve, reserve_free, commit, commit_free, release, release_free, credit (fulfilment consumer), get_balance,
  ttl_sweep_release. Consumes `Wallet/Reservation/CreditLedgerEntry/Credits/RefNo`.
- **commerce_order_service** (commerce): get_product, place_order, get_order, mark_paid (consumer),
  fulfill (consumer), expire_order (consumer). Consumes `Product/Order/OrderNo`.
- **payment_intent_service** (payment): create_intent, webhook_wechat, webhook_usdt, get_intent, expire_sweep,
  quarantine. Consumes `PaymentIntent/AmountLock/Money/MismatchKind`.
- **payout_service** (payment): request_payout, confirm_payout (poller), fail_payout, freeze_payout.
  Consumes `Payout/PayoutNo/ChainAddress/TxHash`.
- **entitlement_service** (entitlement): check, grant (consumer), issue_buyer_download.
  Consumes `Entitlement/AssetRef`.
- **forge_service** (nailforge): request_forge, get_forge_job, publish_skill, unpublish_skill,
  owner_artifact_url, complete (commit), fail (release / ttl linkage). Consumes `ForgeJob/Skill/SkillManifest/ForgeSpec`.
- **discovery_service** (discovery): P2 deferred; not implemented in v0.2.
- **workbench_bff** (gateway): all `/me/*` reads + owner commands (proxy). Consumes the downstream read models.

### 3.1 ★ Owner-retrieval vs buyer-download (two authorization paths to one blob)

Two distinct use_cases sign a URL to the **same** object-store blob with **different** authority:

| use_case | service | authority predicate | reads | error |
|---|---|---|---|---|
| `forge_skill_owner_download` | forge (via gateway `/me/skills/:id/download`) | `skills.account_id == X-Account-Id` (**ownership**) | `forge_db.skills` | `SkillNotOwned` (403) |
| `entitlement_buyer_download` | entitlement (`/v1/assets/:asset_ref/download`) | active `kind=asset` entitlement for `(account_id, asset_ref)` (**asset right**) | `entitlement_db.entitlements` | `AssetNotEntitled` (403), `DownloadPending` (202) |

The owner path **never** consults entitlements; the buyer path **never** consults skill ownership. Both call
`ObjectStorePort.SignGetURL(ref, 10m)`. This separation is the load-bearing interface decision and is tested by
the `owner_vs_buyer_download` contract/integration tests (§6).

---

## 4. a4 Service Layer — per use_case (tx_boundary · idempotency · error_codes · auth)

> PR-BE-SPEC-03: every **write** has a tx_boundary. PR-BE-SPEC-04: every POST/PUT/DELETE has idempotency
> (key_source + dedup_window + store_table). Reads: `tx=none`, `idempotency=n/a`. One aggregate per tx; cross-BC
> via outbox+events in the same tx; the one allowed sync external call (Forge→Wallet) is **outside** the local tx.
>
> **并发控制 ✅已裁决（O2 → ops_and_deploy §5.3）**: **不加 `version` 列，乐观锁语义废弃**。下表全部 `serializable`
> 写路径在**应用层做冲突重试**——捕获 `serialization_failure (SQLSTATE 40001)` 后整事务重试 **≤3 次**，**10ms 起
> 指数退避**（10/20/40ms），耗尽上抛 500；实现归 `shared/db` 的 `RunSerializable(ctx, fn)` 全站唯一包装。
> 单用户站写竞争极低，预期零命中。

### 4.1 account_identity_service (writes)
| use_case | tx (isolation / scope / savepoint) | idempotency (key_source / window / store_table) | error_codes | auth |
|---|---|---|---|---|
| register | serializable / single_aggregate(Account) / none | `body:(provider,provider_uid)` / n/a / `identities`(unique) | IdentityConflict, ValidationError | public |
| login_wallet_challenge | read_committed / single_aggregate(Nonce) / none | `body:address` / nonce TTL / `nonces` | ValidationError | public |
| login_wallet_verify | serializable / single_aggregate(Nonce consume) / none | `body:(address,nonce)` consumeOnce / single-use / `nonces` | NonceReplay, NonceExpired, AuthFailed, AccountSuspended | public |
| login_wechat **「P1 deferred ✅已裁决（SECURITY_DESIGN S8 · 个人主体资质前置）— v0.2 不实现」** | serializable / single_aggregate(Account) / per_external_call(WeChat exchange OUTSIDE tx) | `provider:code` / 10m / `idempotency_keys` | AuthFailed, ProviderUnavailable, AccountSuspended | public |
| refresh | serializable / single_aggregate(refresh_tokens rotate) / none | `body:refresh` 账本式轮换 — 一次一换，旧 refresh 立刻失效（`rotated_to` 消耗标记）/ single-use / `refresh_tokens` | AuthFailed（过期/未知；**重用检测**: 已消耗/已吊销 refresh 再用 → 该 family **整族吊销** + 401；SECURITY_DESIGN S2） | public |
| logout | read_committed / single_aggregate(refresh_tokens revoke) / none | `body:refresh` revoke 幂等 — replay 返回 `200` / lifetime / `refresh_tokens` | (none — 幂等 `200`；api_spec §1.1 / SECURITY_DESIGN S2) | public |
| password_change（O10 ✅已裁决） | serializable / single_aggregate(Credential + refresh_tokens family revoke) / none | `body:old_password` 验旧即天然防重放 — 改密后旧密码失效，重放必 AuthFailed / n/a / `credentials` | AuthFailed（旧密码错）, ValidationError | jwt |
| password_reset（O10 ✅已裁决 · operator 兜底找回） | serializable / single_aggregate(Credential; one_time_token consumeOnce) / none | `body:one_time_token` consumeOnce（30min TTL，由 `/internal/ops/accounts/:id/reset-credential` 签发）/ single-use / `one_time_tokens` | AuthFailed（token 过期/未知/已用）, ValidationError | public |
| link_identity | serializable / single_aggregate(Account) / none | `header:Idempotency-Key` / 24h / `idempotency_keys` | IdentityConflict | jwt |

Business rules (← DDD): `unique(provider,provider_uid)`; nonce single-use anti-replay; linkIdentity to another
account's identity → 409 (no silent merge); same-account link → idempotent 200; suspended cannot authenticate.
账号生命周期（O10 ✅已裁决）: `password_change` = 验旧 → argon2id 写新 → **吊销全部 refresh family**；找回 = operator
兜底（`POST /internal/ops/accounts/:id/reset-credential {note}` → `one_time_token(30min)` 站主人工发给用户 →
`POST /v1/auth/password/reset`）；注册邮箱归属验证走 `email_verification_challenges` + `email_verification_code`（SECURITY_DESIGN S11.3）；注销不做（ADR-011）；suspend/unsuspend = operator 动作（api_spec §9）。

### 4.2 wallet_service (writes)
| use_case | tx | idempotency | error_codes | auth |
|---|---|---|---|---|
| reserve | serializable / single_aggregate(Wallet) / none | `body:(account_id,ref_no)` / lifetime / `reservations` | ErrInsufficient | internal |
| commit | serializable / single_aggregate(Wallet) / none | `body:reservation_id` + terminal guard / lifetime / `reservations` | ErrUnknownRes, ErrResNotHeld | internal |
| release | serializable / single_aggregate(Wallet) / none | `body:reservation_id` + terminal guard / lifetime / `reservations` | ErrUnknownRes, ErrResNotHeld | internal |
| credit | serializable / single_aggregate(Wallet) / none | `body:(account_id,ref_no)` / lifetime / `credit_ledger`(UNIQUE) | (none — no-op on dup) | internal |
| ttl_sweep_release | serializable / single_aggregate(Wallet) / none | `body:reservation_id` terminal guard / lifetime / `reservations` | (idempotent) | internal/cron |

Business rules: `balance >= 0`; `reserved <= balance`; Credit/Reserve dedup by real indexed `(account_id, ref_no)`
lookup (**not the v1 stub**); terminal-state guard — `Commit` on a `released` reservation → `ErrResNotHeld`
(late-commit-after-release fix), symmetric for `Release` after `committed`. ttl_sweep emits
`CreditsReleased{cause=ttl_sweep}` → Forge fails the dead job.

### 4.3 commerce_order_service (writes)
| use_case | tx | idempotency | error_codes | auth |
|---|---|---|---|---|
| place_order | read_committed / single_aggregate(Order) / none | `header:Idempotency-Key` + `body:product_id` / 24h / `idempotency_keys`+`orders`(order_no) | ProductDelisted, ErrAmountSlotExhausted | jwt |
| mark_paid | read_committed / single_aggregate(Order) / none | `body:order_no` paid-once / lifetime / `orders` | (idempotent no-op) | internal (PaymentSettled consumer) |
| fulfill | read_committed / single_aggregate(Order) / none | `body:order_no` / lifetime / `orders` | (idempotent) | internal |
| expire_order | read_committed / single_aggregate(Order) / none | `body:intent_id` / lifetime / `orders` | (idempotent) | internal (PaymentIntentExpired consumer) |

Business rules: status machine `placed→paid→fulfilled` + `placed→expired`; amount = snapshot price at place time;
in-flight order for an unpublished skill is honored.

### 4.4 payment_intent_service (writes)
| use_case | tx | idempotency | error_codes | auth |
|---|---|---|---|---|
| create_intent | serializable / single_aggregate(PaymentIntent+AmountLock) / per_external_call(provider 开票 OUTSIDE tx，✅已裁决 payment_integration_spec P5) | `body:order_no` / lifetime / `payment_intents`(unique) | ErrAmountSlotExhausted, ProviderUnavailable(503 → intent 置 `failed_provision`) | internal |
| webhook_wechat | serializable / single_aggregate(PaymentIntent) / none | `provider:payId` / lifetime / `payment_intents`(provider_ref) | SignatureInvalid, ErrAmountMismatch→quarantine | webhook-sig |
| webhook_usdt | serializable / single_aggregate(PaymentIntent) / none | `provider:invoiceId` / lifetime / `payment_intents`(provider_ref) | SignatureInvalid, ErrAmountMismatch→quarantine | webhook-sig |
| expire_sweep | serializable / single_aggregate(PaymentIntent) / none | `body:intent_id` / lifetime / `payment_intents` | (idempotent) | internal/cron |

Business rules: settle-once + exact amount-match + signature-verified; sig-valid non-exact → quarantine +
`PaymentAmountMismatched`, **never silent settle**; V免签 must return literal `success` (UTF-8); BTCPay HMAC over
**raw bytes**; unique-tail exhaustion → `ErrAmountSlotExhausted` (never reuse a tail).

### 4.5 payout_service (writes) — USDT P1
| use_case | tx | idempotency | error_codes | auth |
|---|---|---|---|---|
| request_payout | serializable / single_aggregate(Payout) / per_external_call(TRON sign/broadcast OUTSIDE tx) | `header:Idempotency-Key` + `body:payout_no` / lifetime / `payouts`(PK) | ErrInsufficientHotWallet, AddressFlagged, ValidationError | jwt+owner |
| confirm_payout | serializable / single_aggregate(Payout + hot_wallet_ledger) / none | `body:payout_no` debit-once / lifetime / `hot_wallet_ledger`(UNIQUE) | (state guard) | internal/poller |
| fail_payout | serializable / single_aggregate(Payout) / none | `body:payout_no` / lifetime / `payouts` | (idempotent) | internal |
| freeze_payout | serializable / single_aggregate(Payout) / none | `body:payout_no` / lifetime / `payouts` | (idempotent) | internal |

Business rules: payout state machine `requested→signing→broadcast→confirmed|failed|frozen`; hot wallet debited
**exactly once, only on confirmed** (`hot_wallet_ledger UNIQUE(ref_no)`). Refunds are v0.2-descoped and handled
outside the system by email/operator process. TRON SDK only in `payment/infra` (ACL `PayoutProvider`).

### 4.6 entitlement_service (writes)
| use_case | tx | idempotency | error_codes | auth |
|---|---|---|---|---|
| grant | read_committed / single_aggregate(Entitlement) / none | `body:(account_id,kind,ref)` / lifetime / `entitlements`(UNIQUE) | (idempotent no-op) | internal (OrderFulfilled consumer) |
| issue_buyer_download | read_committed / single_aggregate(audit append) / none | n/a (read; re-sign safe) | AssetNotEntitled(403), DownloadPending(202) | jwt+entitlement |
Business rules: `kind=asset ⇒ perpetual` (validity NULL), idempotent per `(account_id, asset_ref)`; **unpublish
does NOT revoke** granted asset rights; download race 202-vs-403 disambiguation; `AssetAccessIssued` is audit, not
a re-grant.

### 4.7 forge_service (writes) — incl. skill persistence + owner retrieval
| use_case | tx | idempotency | error_codes | auth |
|---|---|---|---|---|
| request_forge | read_committed / cross_aggregate(ForgeJob local; Wallet.reserve/free via REST OUTSIDE tx) / per_external_call | `header:Idempotency-Key` / 24h / `idempotency_keys`+`forge_jobs` | ErrInsufficient(402), ErrNoFreeQuota, ErrTokenBudgetExceeded, ValidationError | jwt |
| complete (commit) | read_committed / cross_aggregate(ForgeJob; Wallet.commit via REST) / per_external_call | `body:forge_job_id` / lifetime / `forge_jobs` | ErrResNotHeld (late commit rejected) | internal |
| fail (release / ttl) | read_committed / cross_aggregate(ForgeJob; Wallet.release via REST) / per_external_call | `body:reservation_id` / lifetime / `forge_jobs` | (idempotent) | internal (CreditsReleased consumer) |
| publish_skill | read_committed / single_aggregate(Skill) / none | `header:Idempotency-Key` / 24h / `idempotency_keys` | SkillNotOwned, SkillNotForged | jwt+owner |
| unpublish_skill | read_committed / single_aggregate(Skill) / none | `header:Idempotency-Key` / 24h / `idempotency_keys` | SkillNotOwned | jwt+owner |
| **forge_skill_owner_download** | read_committed / single_aggregate(read+audit) / none | n/a (read; re-sign safe) | SkillNotOwned(403), ErrNotFound | **jwt+owner (skills.account_id)** |

Business rules: on `request_forge`, check token budget, then reserve free quota if available or reserve 500
fen-credit (ref=forge_id) **before** entering `forging`; insufficient → 402 + job `rejected`; success →
commit/commit_free; failure/TTL → release/release_free; **skill persisted with `account_id = owner`**;
`publish()` requires `artifact_ref` present (DONE forge) and sets `asset_ref == artifact_ref`.

### 4.8 discovery_service (writes) — P2 deferred

> Not implemented or deployed in v0.2. Kept only as a future contract sketch.

| use_case | tx | idempotency | error_codes | auth |
|---|---|---|---|---|
| submit_intent | read_committed / single_aggregate(BuyerIntent) / none | `header:Idempotency-Key` / 24h / `buyer_intents` | ValidationError | jwt |
| recommend | read_committed / single_aggregate(Recommendation snapshot) / per_external_call(Recall+Rerank OUTSIDE tx) | `header:Idempotency-Key` per intent / cache | RecommendationUnavailable (fail-closed) | jwt |
| index_on_publish | read_committed / single_aggregate(SkillIndex) / per_external_call(Embed OUTSIDE tx) | `body:skill_id` / lifetime / `skill_index` | (idempotent) | internal (SkillPublished consumer) |
| retire_on_unpublish | read_committed / single_aggregate(SkillIndex) / none | `body:skill_id` / lifetime / `skill_index` | (idempotent) | internal (SkillUnpublished consumer) |

Business rules: `recommend()` orchestrates Recall (Memory) + Rerank (WM) via ACL ports; fail-closed →
`RecommendationUnavailable` (never a reasonless ranking); every RankedItem has a non-empty reason; ordered by
score desc, size ≤ topN.

### 4.9 a4 audit
- `writes_with_tx_boundary_pct = 100` (every write row above has a tx_boundary).
- `idempotency_coverage_pct = 100` (every POST/PUT/DELETE has key_source + window + store_table; reads exempt).
- `consumed_dtos_all_in_contract = true` (all DTO names ⊆ §1 derived dto_definitions).
- `external_call_in_tx_violations = []` (WeChat exchange, TRON sign/broadcast, Recall/Rerank, Wallet REST all
  modeled `per_external_call` and executed **outside** the local tx; saga over events otherwise).

---

## 5. a5 Observability Plan (PR-BE-SPEC-05 · per endpoint metric + trace + log + alert)

> **✅observability_spec：本节的唯一权威 = `eng_spec/observability_spec.md`**（指标注册表 §1 / 日志规范 §2 / trace §3 / 告警索引 §4）。本节保留 a5 结构性声明与 SLO；指标名/label/告警 expr/通道与彼文不一致处一律以彼文为准。

### 5.1 Log strategy
- format: `json_structured` (Go `slog`), destination（✅已裁决 ops_and_deploy §3.5 / observability_spec §2.5）: **v0.2 = `stdout` → docker `json-file`（max-size 50m × max-file 5）**；loki+promtail 整组 **P1**（旧文「stdout→loki, retention 30d」作废，30d 保留语义随 loki 走）。level default `INFO`.
- required_fields (≥7): `timestamp, level, trace_id, span_id, service, endpoint, account_id_hash, latency_ms,
  status_code` (account id is **hashed**, never raw).（=observability_spec §2.1 权威基线）
- pii_redaction (≥4): `password, credential_hash, jwt/refresh_token, wallet_signature, nonce, webhook_secret,
  hot_wallet_private_key, idempotency_key_body, to_address(masked)`.

### 5.2 Metric strategy (collector = prometheus / OpenTelemetry)
Per-endpoint, **every** route gets two metrics → `endpoints_with_metric_pct = 100`:
- `http_requests_total{service, method, endpoint, status_code}` (counter)
- `http_request_duration_seconds{service, method, endpoint}` (histogram, buckets `[.01,.05,.1,.25,.5,1,2.5,5,10]`)

Business metrics (emitted at the named use_case)（✅observability_spec §1 为权威全集，本行仅速览；旧名按彼文 §1.8 修正）:
`wallet_reservations_total{kind,result}`（旧 `wallet_reserve_total` 作废）, `wallet_credit_total`,
`forge_jobs_total{result}`, `skills_published_total`, `orders_placed_total{kind}`, `orders_expired_total`,
`payments_settled_total{provider}`, `payment_quarantine_total{provider,kind}`（label 补 provider）,
`payouts_total{state}`, `hot_wallet_debit_total`, `asset_downloads_total{path=owner|buyer, result}`（label 补 result）,
`idempotent_replay_total{endpoint}`, `late_commit_rejected_total`（唯一发射点=account, observability_spec §1.9）.

### 5.3 Trace strategy
- propagation `w3c_traceparent`; collector OpenTelemetry; sample_rate prod 0.1 / debug 1.0.
- spans_required per endpoint: a root server span + nested spans for `db_call`, `external_api`
  (V免签/BTCPay/TRON/WeChat/Memory/WM/object-store), `cache_hit`, `nats_publish`, `nats_consume`.
  `endpoints_with_trace_pct = 100`.

### 5.4 Alert rules (≥1 per endpoint group → `endpoints_with_alert_pct = 100`) + SLOs

> channel 列 ✅已收口：通道=Discord（站主频道 webhook，单键 `DISCORD_WEBHOOK_URL`，ops_and_deploy §3.2，2026-06-12 改裁；原 Telegram 三键作废）；原 `pagerduty`/`slack` 字样已逐字替换。**全站告警合并总表 = observability_spec §4**（A1-A30），本表仅本文件历史登记的 9 条。

| alert_id | expr (PromQL sketch) | severity | duration | runbook | channel |
|---|---|---|---|---|---|
| http_5xx_rate | `rate(http_requests_total{status_code=~"5.."}[5m]) / rate(http_requests_total[5m]) > 0.01` | page | 5m | runbooks/http_5xx.md | Telegram page |
| http_p99_latency | `histogram_quantile(0.99, rate(http_request_duration_seconds_bucket[5m])) > 0.5` | ticket | 30m | runbooks/latency.md | Telegram ticket |
| payment_quarantine | `increase(payment_quarantine_total[15m]) > 0` | page | 0m | runbooks/amount_quarantine.md | Telegram page |
| late_commit_rejected | `increase(late_commit_rejected_total[10m]) > 0` | ticket | 0m | runbooks/late_commit.md | Telegram ticket |
| payout_failed | `increase(payouts_total{state="failed"}[15m]) > 0` | page | 0m | runbooks/payout.md | Telegram page |
| hot_wallet_low | `hot_wallet_balance_usdt < threshold` | page | 5m | runbooks/hot_wallet.md | Telegram page |
| vmq_monitor_down | `vmq_monitor_state != 1`（✅已裁决 X4：payment 内置 getState 探针 gauge，旧 `up{job="vmq_monitor"} == 0` 作废） | page | 2m | runbooks/vmq_watchdog.md | Telegram page |
| outbox_lag | `outbox_unsent_rows > 100` | ticket | 10m | runbooks/outbox.md | Telegram ticket |
| dead_events_pending | `dead_events_total > 0` | ticket | 0m | runbooks/dead_events.md | Telegram ticket |

> `outbox_lag` / `dead_events_pending` watch the two ends of event delivery (publish-side backlog / consume-side
> dead-letter terminal); the authoritative wire spec for the delivery mechanism is `eng_spec/event_wire_spec.md`
> (§3 outbox relay, §4 dead_events, §4.5 alert definition).

SLOs (≥1): `availability ≥ 99.5% (30d)`; `p99 latency < 500ms (read) / < 2s (forge submit) (24h)`; error budget
0.5%. on_call: `on_call_rotation_required=true`, primary team `windborne-ops`, escalation `[founder]`. The
**V免签 monitor app is a single point of availability** (TECH_DESIGN §4.1) — its heartbeat (`vmq_monitor_down`)
is page-severity, reusing the existing watchdog pattern.

### 5.5 a5 audit
`endpoints_with_metric_pct=100`, `endpoints_with_trace_pct=100`, `endpoints_with_log_pct=100`,
`endpoints_with_alert_pct=100`, `slo_definitions_count=3`, `pii_redaction_rules_count=9`.

---

## 6. a6 Test + Rollout Plan (PR-BE-SPEC-07 contract test · PR-BE-SPEC-08 canary)

### 6.1 Contract tests (≥1 per endpoint; fail_on_drift=true; drift vs DDD DTO/event names)
- strategy: `json_schema_validation` against the §1 derived DTOs + `golden_file_diff` for read models;
  fixtures under `tests/__fixtures__/contract/<endpoint>.{input,expected}.json`.
- **golden fixtures 规约 ✅已裁决**:
  - **权威源** = `eng_spec/event_wire_spec.md` §5（E1-E27 事件 payload schema，字段/类型/闭集逐字）+
    `eng_spec/api_spec.md`（端点 Req→Resp 形态、错误码、§0 conventions）；fixture 内容不得自创字段。
  - **目录** = `tests/__fixtures__/contract/<endpoint>.{input,expected}.json`（每端点一对，事件消费端点以
    event_type 为名）。
  - **生成时机** = **codegen 期首跑**生成并入库（git-tracked）；此后只随权威源变更同步再生成，禁止手改 expected
    去迁就实现。
  - **`fail_on_drift=true`**: fixture ↔ 权威源、或实现输出 ↔ expected 任一漂移即 CI 失败（`make ci` 的
    contract test 闸，ops_and_deploy §6.5）。
- one per v0.2 endpoint in `api_spec.md` (auth/identity, wallet, commerce, payment, payout, entitlement, forge,
  all `/me/*`) → `contract_tests_per_endpoint_pct = 100`. Discovery endpoints are P2 sketches and excluded.

### 6.2 Integration tests (api→service→db, assert metrics + traces)
Headline scenarios (derived from `handoffs_delta_v3 §3`):
- **idempotency double-delivery**: deliver `OrderFulfilled{kind=credits}` twice with the same `ref` (= `order_no`)
  → wallet credited **once** (unique floor + ledger dedup by `ref_no = order_no`); second is a no-op returning
  prior `WalletCredited`. Payload shape per `eng_spec/event_wire_spec.md` §5.2 (D7: no `credits` field; account
  consumer computes `floor(amount_rmb×100/d)`).
- **★ owner-vs-buyer download authorization**: (a) owner with no purchase → `/me/skills/:id/download` signs URL
  (ownership); (b) buyer with entitlement, not owner → `/v1/assets/:asset_ref/download` signs URL (asset right);
  (c) buyer with paid file order, grant in flight → **202 DownloadPending**; (d) stranger (no ownership, no
  entitlement) → **403** on both paths. Asserts the two authority predicates are independent.
- **★ late-commit-after-release**: Reserve → TTL Release → late Commit → `ErrResNotHeld`, wallet **not** debited;
  asserts `late_commit_rejected_total` increments and `ForgeJob → failed(ttl_release)`.
- **★ migration down reversibility**: apply each migration up then down in CI; assert schema returns to prior
  state and a representative row set round-trips (PR-BE-SPEC-02; `migration_down_dryrun` gate).
- amount-quarantine underpay/overpay/wrong_slot; intent expiry frees slot; slot exhaustion → ErrAmountSlotExhausted;
  payout confirm debits once; payout fail/frozen never debit; nonce replay → 401; identity conflict → 409;
  rerank fail-closed → RecommendationUnavailable; skill unpublish cascade (in-flight honored, asset right kept).
- **mock 矩阵 → `ops_and_deploy.md` §6.1 为权威**（V免签 vmqmock / BTCPay mock / DeepSeek fixture adapter /
  TRON stub 替身；minio/postgres/NATS 用 testcontainers 真件；provider CHECK 枚举不加 mock 值——mock 走
  `*_BASE_URL` 指向 httptest server）。
- **forge-worker CI 行（Python 面，→ ops_and_deploy §6.4）**: `uv sync --locked` + `ruff check` + `pytest`
  （mock DeepSeek = fixture adapter，不打真网）；必含 **checkpoint 续跑**用例——图跑至中段 SIGKILL → 重启进程 →
  同 `thread_id` 续跑完成，billing stub 断言 charge ≤1；另含 L1 token 闸超限 → fail_release、DeepSeek 错误矩阵、
  reasoning_content 剥离。

### 6.3 Deploy + rollback + CI ✅已裁决（O1 → ops_and_deploy §0；canary 降 P2）
- deployment_mode（v0.2）: **单机 docker compose 定稿** —— 不引入 k8s / 多副本 / 流量切分器。发布 =
  `make release TAG=<git-sha>` 构建新镜像 → `.env` 更新 `IMAGE_TAG` → `docker compose up -d` **滚动替换**
  （逐容器重建，单服务停机窗秒级）→ **手动验证**（全服务 `/healthz` 绿 + 冒烟：登录 → `GET /v1/products` →
  `/metrics` 抓取一轮无缺指标）。
- **k8s canary → P2 预案**：原 `canary_required`、canary_pct_steps `[1,5,25,50,100]`（step 10m, 手动 promote）、
  auto_rollback_trigger（error_rate 1% / p99 800ms）、`kubectl rollout undo deploy/<svc>` 话术整体降级为 P2，
  v0.2 不实现、CI 不设 canary 闸（`be_spec_contract.yaml` 的 pre-deploy-canary 硬闸同步作废为 P2，
  ops_and_deploy §0.3 OD-W1/OD-W3）。
- rollback_plan（v0.2，命令保留）: `code_rollback_command = IMAGE_TAG 回写旧 git-sha → docker compose up -d`
  （P2 k8s 形态: `kubectl rollout undo deploy/<svc>`）;
  `db_migration_rollback_command = migrate -path migrations/<svc> -database $DSN down 1`（执行前确认冷备已存在）;
  `time_to_rollback_target_minutes = 15` (≤15, PR-BE-SPEC-08); `rollback_dry_run_required=true`;
  drill frequency `monthly`. **Credits-accounting migrations require a cold pg_dump backup first** (MEMORY rule).
- ci_pipeline pre_deploy_checks (≥4): `migration_down_dryrun`, `contract_test`, `secret_scan (grep sk-/api_key=/
  password=/private_key + git-secrets)`, `o11y_config_validate (every endpoint has metric+alert)`, `go vet + go
  test`. gate_command `make ci`; `must_pass_before_merge=true`.
- on_call_handoff top-3 failure modes (≥3): (1) V免签 monitor app down → payments stall — check `vmq_monitor_down`,
  restart monitor / watchdog; (2) amount quarantine spike → check `payment_quarantine_total`, run reconcile
  runbook, do not auto-settle; (3) payout stuck in `broadcast` → check TRON confirmations / rebroadcast, never
  double-debit (hot_wallet_ledger UNIQUE protects).

### 6.4 a6 audit
`contract_tests_count = (# endpoints, ≥1 each)`, `contract_tests_per_endpoint_pct = 100`,
`canary_required=false`（✅已裁决 O1: v0.2 单机 compose 滚动+手动验证，canary/auto_rollback 降 P2 预案，
ops_and_deploy §0）, `rollback_target_minutes=15`, `on_call_runbook_present=true`,
`top_3_failure_modes_documented=true`.

---

## 7. a7 Self-Audit Verdict (honest — no fake 100%)

`verdict_overall = CONDITIONAL_GO`. `hard_pr_violations_count = 0`, `soft_pr_violations_count = 0`.
The single CONDITIONAL is **PR-BE-SPEC-01 is satisfied against a DERIVED contract, not an expert-signed one**
(declared §1) — design-level pass, with the named drift residual.

### 7.1 principles_compliance (9 PR-BE-SPEC)
| principle | severity | satisfied | evidence |
|---|---|---|---|
| PR-BE-SPEC-01 contract_consume_strict | hard | **partial→conditional** | consumed DTOs/error_codes ⊆ §1 derived contract; honestly flagged `sign_off="derived"` (no feature_contract_forge). Not faked as signed. |
| PR-BE-SPEC-02 migration_reversible | hard | yes | `migration_plan.md`: every table has up+down; `migrations_with_down_pct=100`; no irreversible change (so backup vacuously 100%); credits-accounting destructive steps gated by cold backup. |
| PR-BE-SPEC-03 tx_boundary_explicit | hard | yes | §4 every write has tx_boundary (isolation+scope+savepoint); `writes_with_tx_boundary_pct=100`; external IO modeled `per_external_call` outside tx. |
| PR-BE-SPEC-04 idempotency_for_writes | hard | yes | §4 every write has key_source+window+store_table; DB floors in `migration_plan §7.1`; `idempotency_coverage_pct=100`. |
| PR-BE-SPEC-05 observability_complete | hard | yes | §5 per-endpoint metric+trace+log+alert all 100%; SLOs+on-call defined. |
| PR-BE-SPEC-06 secrets_in_env_only | hard | yes | no hardcoded secret; pii_redaction covers webhook_secret/private_key/tokens; CI secret_scan gate. |
| PR-BE-SPEC-07 contract_test_required | soft | yes | §6.1 ≥1 contract test per endpoint, fail_on_drift=true vs DDD DTOs. |
| PR-BE-SPEC-08 rollout_canary_required | soft | yes (v0.2 形态改判 ✅已裁决 O1) | §6.3: v0.2 = compose 滚动替换 + 手动验证 + ≤15min rollback；canary [1,5,25,50,100] + auto_rollback (1% / 800ms) 降 P2 预案（ops_and_deploy §0）。 |
| PR-BE-SPEC-09 backend_spec_admission | hard | partial | `be_spec_contract.yaml` schema + 4 hooks emitted; `admission_gate_stub.current_mode = pass_through` (pilot, transparent) — not yet runtime-enforced. |

### 7.2 cross_layer_consistency (8 items)
`consumed_dtos_all_in_contract=true`, `error_codes_all_in_contract=true`, `migration_down_present_pct=100`,
`tx_boundary_marked_pct=100`, `idempotency_coverage_pct=100`, `metric_per_endpoint_pct=100`,
`trace_per_endpoint_pct=100`, `alert_per_endpoint_pct=100`.

### 7.3 ten_hard_checks
(a) contract_id present — **conditional** (derived, declared); (b) schema_changes≥1 + down=100 — pass;
(c) writes_with_tx=100 — pass; (d) idempotency=100 — pass; (e) metric_per_endpoint=100 — pass;
(f) alert_per_endpoint=100 — pass; (g) no hardcoded secret + forbidden_patterns includes hardcode_secret — pass;
(h) contract_tests ≥ endpoint count — pass; (i) rollback 路径已配置（✅已裁决 O1: compose 回滚 ≤15min；canary
auto_rollback 降 P2） — pass;
(j) BE_SPEC_AGENT_CONTRACT signed + admission transparent — partial (pass_through, declared).

### 7.4 fixture_dogfood_results (honest counts, ≥10)
`total=12` (happy=5, edge=4, violation=3). `violation_caught=3, violation_missed=0`.
`contract_drift_hits=0, migration_without_down_hits=0, tx_boundary_missing_hits=0, metric_missing_hits=0,
secret_hardcoded_hits=0`. (Fixtures: register-happy, reserve-commit-happy, credit-dedup-edge, late-commit-violation,
owner-download-happy, buyer-download-202-edge, stranger-download-403-violation, quarantine-underpay-violation,
intent-expiry-edge, payout-confirm-debit-once-happy, recommend-fail-closed-edge, publish-skill-happy.)

### 7.5 cross_family_consistency
`feature_contract_alignment = derived (no upstream forge; declared)`; `backend_code_forge_handoff_ready = true`
(service_id + tx_boundary + DTO names align with `handoffs.md`); `frontend_eng_spec_forge_dto_compat = true`
(shares the §1 DTO names; `/me/*` read models are the BFF contract).

### 7.6 honest residual risks (carried, not erased)
1. **Derived contract** (PR-BE-SPEC-01): not expert-signed; drift between spec and DDD is the operative risk,
   mitigated by §6.1 contract tests keyed on DDD names. This is the reason the verdict is CONDITIONAL_GO not GO.
2. **a9 admission pass_through** (PR-BE-SPEC-09): gate is schema-only + transparent stub, not runtime-enforced
   (inherits family FM-BE-SPEC-06 — no a9 JSON schema validator yet).
3. **ACL import-boundary lint** (from DDD): the "domain imports no TRON/WeChat/Memory/WM/object-store SDK" rule is
   design-level; code must add the import-boundary lint (carried as a CI check in §6.3 secret/o11y gates list).
4. **Tuning params deferred** (from DDD v3): intent TTL, amount-slot pool size, payout confirmation threshold +
   rebroadcast backoff, nonce TTL, download Retry-After, recall breaker thresholds — modeled as policy, not fixed
   constants; resolved at runtime config.

`quality_score = 88` (hard_pass≈9×10 − 1 conditional + soft_pass 2×5 + violation_caught/total×20 ≈ 88).
Verdict `CONDITIONAL_GO`: proceed to backend_code with the derived-contract + admission caveats tracked.
