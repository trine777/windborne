# windborne - MISSING / UNDER-SPECIFIED INTERACTIONS (human-review checklist)

> **Archive status:** superseded interaction-gap review retained for historical evidence.
>
> Produced by `technical_diagram_forge.S0.1` (a6 failure_guard + a7 self_audit), caller_family=ddd_design_forge.
> Source of truth: L1 (`ARCHITECTURE.md` / `TECH_DESIGN.md` / `ENGINEERING_LOGIC.md`) + L2 DDD bundle
> (`design_doc.md` + `design_doc_delta_v2.md` + `diagrams/` + `ddd_contract*.yaml` + `handoffs/`).
> Method: I made **every** interaction explicit in the 10 diagrams - especially failure / compensation /
> timeout / cross-service event wiring - so that gaps become visible by their absence.
> **Honest, not padded.** Each item is grounded in something actually referenced or implied by the inputs;
> where the input already covers a concern I say so. `GAP-x` codes cross-reference the diagrams.

Severity key: **P0** = correctness/financial risk (could double-charge, lose money, or strand a user);
**P1** = robustness gap (degrades or hangs under failure); **P2** = operational/edge polish.

---

## TOP 5 MOST CRITICAL (read these first)

### 1. [P0] `GAP-S` - PaymentIntent/AmountLock expiry has no consumer that cancels the Order
- **Services/events**: Payment -> (NATS) -> Commerce. Event `PaymentIntentExpired` is **implied** (TECH_DESIGN §4.1 "唯一金额超时释放" + ENGINEERING_LOGIC "金额锁超时释放"), but the L2 DDD `event_flow.mmd` / `trade_flow.mmd` only model the happy `PaymentSettled` path. There is **no modeled event and no consumer** that moves `Order: placed -> expired` when the buyer never pays.
- **Why it may be missing**: the DDD sagas were drawn happy-path-first; the AmountLock TTL release was described inside Payment but never wired as a cross-service event.
- **Concrete risk**: an unpaid order stays `placed` forever; its unique amount tail is released by Payment, but Commerce still thinks the order is live -> stale orders, and if the user pays the (now-released) amount late, the amount may already be reassigned to another order -> **mis-credit** (wrong order settled). This is the dangerous coupling between F3 (lock TTL) and F0 (amount-slot reuse) in `seq_recharge.mmd`.
- **Suggested fix**: define `PaymentIntentExpired{orderNo}` as a first-class event; Commerce consumes it -> `Order.expire()`; ensure a released amount tail is NOT reused until a grace window passes OR late webhooks for expired intents are rejected by `intentId` (not by amount alone).

### 2. [P0] `GAP-R` - amount-mismatch (signature OK but paid != expected) has no state and no policy
- **Services/events**: Payment internal + (no) downstream. `seq_recharge.mmd` F2 and `state_payment.mmd` note.
- **Why it may be missing**: V免签 distinguishes payments **by amount** (TECH_DESIGN §4.1). The design specifies sign-verify and "amount-match" but **not what happens when they disagree** (underpay / overpay / paid into a since-reassigned slot). `state_payment.mmd` has no `quarantine`/`mismatch` state.
- **Concrete risk**: a valid signature on a wrong amount could either be dropped silently (customer paid, got nothing -> dispute) or settled anyway (settle an order for the wrong paid amount). With V免签's amount-as-key model, a payment that lands on a reused tail can settle **someone else's** order.
- **Suggested fix**: add a `mismatched`/`quarantined` PaymentIntent state + a manual-reconciliation queue; never auto-settle on amount mismatch; define under/overpay policy (refund vs top-up vs hold).

### 3. [P0] `GAP-U` - reserve/commit/release calls are not stated to be idempotent or retry-safe
- **Services/events**: Forge worker -> (REST sync) -> Account/Wallet. `seq_forge.mmd` R3, `state_reservation.mmd` note.
- **Why it may be missing**: the wallet code (`design_doc.md` §7) makes `Reserve` and `Credit` idempotent (by refNo), but **`Commit` and `Release` are keyed only by `reservationId` and their retry/idempotency behavior is not stated**. The forge worker calls them over sync REST, which can time out or be retried.
- **Concrete risk**: if `commit` succeeds at the wallet but the HTTP response is lost, a worker retry could double-debit (if commit is not idempotent), or - worse - a retry of `commit` after a TTL-sweep `release` could debit a reservation that was already returned. This is real money (credits) on the most frequent operation.
- **Suggested fix**: make `commit(reservationId)` and `release(reservationId)` explicitly idempotent (terminal-state no-op) AND mutually exclusive (a reservation that was TTL-released must reject a late commit with a clear error, not silently debit). Add this invariant to `state_reservation.mmd`.

### 4. [P0/P1] `GAP-T` - worker crash strands the ForgeJob even though the wallet hold is swept
- **Services/events**: Forge Worker crash + Account TTL sweep, with **no** reconciliation back to ForgeJob. `seq_forge.mmd` R2, `state_forge.mmd` note.
- **Why it may be missing**: TECH_DESIGN §3bis / ENGINEERING_LOGIC cover the **wallet** backstop ("预留超时由 account 的预留清扫兜底退回"), but nothing moves the **ForgeJob** out of `forging`. The two TTLs (wallet reservation vs forge job) are not linked.
- **Concrete risk**: credits are correctly returned, but the job sits in `forging` forever - the user's poll/SSE never resolves, and there is no event telling Forge the reservation was swept. UX dead-end + leaked job rows.
- **Suggested fix**: have Account emit `CreditsReleased{cause=ttl_sweep}` (already drawn) and have **Forge consume it** to drive `ForgeJob: forging -> failed(reason=reservation_expired)`. Add that consumer edge to `event_flow.mmd` and the transition to `state_forge.mmd`.

### 5. [P0] `GAP-Q` - no dead-letter / bounded-retry / manual-review path for repeatedly-failing webhooks
- **Services/events**: external Provider -> Payment webhook handlers. `seq_webhook.mmd` rail-A/rail-B failure blocks, `seq_recharge.mmd` F1.
- **Why it may be missing**: the design correctly specifies *signature verification* and the *provider's own* re-notify behavior (V免签 re-notifies if you don't return `success`; BTCPay retries on non-2xx), but windborne has **no own** terminal handling: what happens after the Nth failed verification? TECH_DESIGN §11 lists "限流/重试死信" as **P2**, so this is consciously deferred - but it is invisible in the saga and worth flagging because it sits on the money path.
- **Concrete risk**: a misconfigured key (wrong V免签 通讯密钥 / BTCPay webhookSecret) makes **every** real payment fail verification silently; the provider keeps re-notifying, windborne keeps rejecting, the customer paid and nothing settles, and there is no alert surface or dead-letter to catch it.
- **Suggested fix**: a `webhook_failures` ledger + bounded retry + alert after threshold + a manual settle/replay tool. Even as P2, draw the intended edge so it is a known hole, not a forgotten one.

---

## REMAINING GAPS (still real, lower or narrower)

### 6. [P1] `GAP-V` - ACL RecallPort failure has no retry / circuit-breaker / cache policy
- **Services**: Discovery -> RecallPort -> Memory System. `seq_trade.mmd` T0.
- The delta models `RecallError` as a translated domain error (good - ACL purity), and a cold-index empty result falls back to direct-link (good). But a **transient** Memory outage just returns 503 to the buyer; no retry, no last-good cache, no circuit-breaker. For a single-user station this is acceptable, but the recommendation entry point becomes unavailable whenever Memory blips.
- Fix: bounded retry + short cache of last good recommendations per intent hash; degrade to direct-link explicitly.

### 7. [P1] `GAP-W` - RerankError degradation policy is undecided (fail vs recall-only)
- **Services**: Discovery -> RerankPort -> World-Model. `seq_trade.mmd` T1.
- The DDD says the WM error is quarantined and recall results are "not leaked raw". But it does **not decide** whether to (a) fail the request or (b) fall back to recall-only ordering (which would violate the "reason per item" invariant - `ddd_contract_delta` marks reason-per-item a MAJOR invariant). This is a genuine fork the design leaves open.
- Fix: pick one. If recall-only fallback is allowed, define a `reason="recall-only (WM unavailable)"` placeholder so the invariant still holds; otherwise fail cleanly with a retry-after.

### 8. [P0] `GAP-X` - "paid but not yet granted" download race (saga in-flight) returns 403
- **Services**: Commerce/Payment saga vs Entitlement issueDownload. `seq_trade.mmd` T3.
- `OrderFulfilled -> AssetGranted` is async (NATS). A buyer who pays and immediately hits `GET /v1/assets/{ref}/download` before the grant consumer runs gets a **403** indistinguishable from "never bought". The download path verifies entitlement synchronously but the grant arrives eventually.
- Fix: distinguish `403 not-entitled` from `409 grant-pending (retry shortly)`; optionally let issueDownload check a "paid order exists for this asset" fast-path, or have the UI poll until `AssetGranted`.

### 9. [P1] Event ordering / causation not guaranteed across the fan-out
- **Services/events**: `OrderFulfilled` fans out to Account (credits) and Entitlement (course/sub/asset). `event_flow.mmd`.
- JetStream gives per-subject ordering + at-least-once, but the design relies on **idempotency** (refNo / (accountId,ref)) rather than ordering - which is correct. The gap is that this is **assumed, not asserted** anywhere as a cross-consumer guarantee, and `correlation_id`/`causation_id` threading (defined in EventMetadata) is not shown being *used* for anything (e.g., dedup, tracing). Low risk but worth an explicit note that consumers must be order-independent.
- Fix: state "consumers are commutative + idempotent; no cross-consumer ordering assumed" as a first-class contract clause.

### 10. [P1] Gateway auth-failure path is entirely absent from every saga
- **Services**: Gateway JWT verify. Not drawn in any DDD sequence; only the happy "X-Account-Id injected" is shown.
- Every sequence starts *after* a successful JWT check. Expired/invalid/missing token, refresh-token flow, and the downstream's trust assumption ("下游信任 gateway claims") have no failure edge. If a downstream is ever reachable not-through-the-gateway, the trust model breaks silently.
- Fix: one small `seq_auth` (401 on bad/expired JWT, 403 on valid-but-unauthorized, refresh flow) + an assertion that downstreams reject requests lacking a gateway-signed `X-Account-Id`.

### 11. [P1] `GAP-Y` - no refund / chargeback / dispute / payout-failure compensation edges
- **Services**: Payment (collect + the P1 USDT payout), Commerce, Entitlement.
- `state_order.mmd` has no edge out of `fulfilled`; there is no refund saga, no entitlement revocation-on-refund, and - notably - the **USDT payout (`Payout`, a first-class P1 goal in ARCHITECTURE/TECH_DESIGN §4.3)** has **no interaction model at all**: no states, no failure path (insufficient hot-wallet, broadcast failure, stuck tx, Tether freeze). Collect is modeled; payout is a named goal with zero interaction design.
- Fix: a `seq_payout` + `state_payout` (requested -> signing -> broadcast -> confirmed | failed | frozen) and a refund saga (`Refunded -> entitlement.revoke?` - noting asset rights are perpetual per `ddd_contract_delta`, so define whether a refunded asset is revoked).

### 12. [P2] F0 - amount-slot exhaustion (no free tail) surfaced but unspecified upstream
- **Services**: Payment AmountAllocator -> Commerce -> user. `seq_recharge.mmd` F0.
- TECH_DESIGN says concurrency = number of distinct amounts (+0.01..+0.99 => ~99 concurrent pending CNY orders). The design notes the constraint but never says what the user/Commerce sees when the pool is exhausted. Drawn here as a 503 retry-after; needs a product decision (queue? widen tail? per-user limit?).
- Fix: define the back-pressure response + whether USDT (no amount-key constraint) is offered as the overflow rail.

### 13. [P2] `skill.published -> SkillIndexed` indexing failure (Memory upsert fails) has no retry
- **Services**: Discovery IndexOnPublish -> RecallPort.embed -> Memory. `seq_trade.mmd` Phase 0.
- If the embedding upsert to Memory fails, the Skill is sold-able (Commerce built the Product) but **unrecommendable** (not indexed). No retry/backfill edge. Low risk (direct-link still works) but creates silent recommendation blind spots.
- Fix: outbox-retry the index step; a periodic reconcile of published-but-unindexed skills.

---

## Concerns the inputs ALREADY cover (so NOT gaps - stated for honesty)

- **Idempotent recharge credit** (refNo=orderNo): covered (`design_doc.md` Wallet.Credit, F4 dup-callback). Good.
- **reserve/release on forge failure** (no white-charge): covered (Omega4 cancel-pair, R1). Good.
- **Wallet reservation TTL sweep returns credits**: covered (R2 wallet side). The *ForgeJob* side is the gap (GAP-T).
- **Signature verification both rails** (md5 / HMAC raw-bytes, constant-time, return `success`): covered (`seq_webhook.mmd`). Good.
- **ACL purity** (Discovery never imports Memory/WM SDK; Entitlement never imports MinIO SDK): covered + lint-mandated (`handoffs_delta` acl_boundary_tests). Good.
- **Perpetual asset right not revoked on unpublish**: covered (`ddd_contract_delta` asset_invariant_policy). The open question is only refund (GAP-Y).
- **Duplicate event delivery idempotency** (skillId / orderNo / (accountId,ref) keys): covered (`event_flow.mmd` edge labels, test_handoff_delta). Good.

---

## Summary count

| Severity | Count | Items |
|---|---|---|
| P0 | 6 | GAP-S, GAP-R, GAP-U, GAP-T, GAP-Q, GAP-X |
| P1 | 5 | GAP-V, GAP-W, event-ordering note, gateway-auth, GAP-Y (payout/refund) |
| P2 | 2 | amount-slot exhaustion (F0), index-on-publish retry |

The single most dangerous cluster is the **money path under V免签's amount-as-key model**: GAP-S (expiry) + GAP-R (mismatch) + F0 (slot reuse) interact, and a late payment on a reused amount tail can settle the wrong order. Recommend designing these three together, not separately.
