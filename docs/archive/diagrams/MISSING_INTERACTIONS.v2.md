# windborne - MISSING / UNDER-SPECIFIED INTERACTIONS v2 (gap re-audit against L2 v3)

> **Archive status:** closed design-stage re-audit. Current drift is tracked under `docs/audits/architecture_consistency/`.
>
> Produced by `technical_diagram_forge.S0.1` (a6 + a7), caller_family=ddd_design_forge.
> medium = h2_sectioned_markdown + markdown_table.
> **SUPERSEDES the verdict section of `MISSING_INTERACTIONS.md` (v1)** — v1 is kept verbatim for the
> original prose per gap; this v2 re-judges each gap against L2 **v3** (`design_doc_delta_v3.md` +
> `ddd_contract_delta_v3.yaml` + v3 `diagrams/` + `adrs/ADR-008..013`).
>
> Each item is marked **RESOLVED-in-v3** (with the exact v3 artifact that closes it) or **STILL-OPEN**
> (with the honest reason). Honest, not padded: where the closure is design-level only (needs code/lint),
> that residual is stated. Where a gap is consciously deferred (L1 P2), it stays STILL-OPEN.

Severity key: **P0** = correctness/financial, **P1** = robustness, **P2** = operational polish.

---

## 1. Gap-by-gap re-audit

| Gap | v1 severity | Status vs v3 | v3 artifact that closes it (or reason still open) |
|---|---|---|---|
| **GAP-S** PaymentIntent expiry had no Order-cancel consumer | P0 | **RESOLVED-in-v3** | `design_doc_delta_v3 §4` + `ADR-010` + `state_payment_v3.mmd` (created/processing -> expired emits `PaymentIntentExpired`) + `event_flow_v3.mmd` (Commerce consumes idem by intentId -> `Order placed->expired`, frees slot). Mirrored here in `state_payment_v2.mmd`, `state_order_v2.mmd`, `event_flow_v2.mmd`, `seq_recharge_v2.mmd` F3. |
| **GAP-R** amount-mismatch had no state/policy | P0 | **RESOLVED-in-v3** | `design_doc_delta_v3 §4` + `ADR-010` + `state_payment_v3.mmd` (`mismatched` quarantine terminal, emits `PaymentAmountMismatched`, never silent settle; under/over/wrong_slot policy). Mirrored: `state_payment_v2.mmd`, `seq_recharge_v2.mmd` F2, `event_flow_v2.mmd`. |
| **GAP-U** reserve/commit/release idempotency unstated | P0 | **RESOLVED-in-v3 (design+DB-constraint level)** | `design_doc_delta_v3 §2` + `ADR-008` + `ddd_contract_delta_v3.idempotency_invariants`: `unique(account_id, ref_no)`, real ledger dedup (the v1 `seenRef`/`findByRef` were **empty stubs**), terminal-state guard `ErrResNotHeld` on late-commit-after-release. **Residual**: only real once the code adds the unique index + replaces the stub + the `late-commit-after-release` test passes (named in v3 §13 major_issues). Mirrored: `state_forge_v2.mmd` note, `seq_recharge_v2.mmd` credit-dedup note. |
| **GAP-T** worker crash strands ForgeJob despite wallet sweep | P0/P1 | **RESOLVED-in-v3** | `design_doc_delta_v3 §8` + `ddd_contract_delta_v3.sweep_and_cascade_governance`: `CreditsReleased{cause=ttl_sweep}` -> **Forge consumes** -> `ForgeJob forging->failed(reason=ttl_release)`. Mirrored: `state_forge_v2.mmd` (forging->failed second trigger), `event_flow_v2.mmd`, `event_flow.mmd` (D3 patch edge). |
| **GAP-X** paid-but-not-granted download race returned 403 | P0 | **RESOLVED-in-v3** | `design_doc_delta_v3 §6` + `ADR-013`: read-side disambiguation -> active=302 / paid-grant-in-flight=**202 DownloadPending + Retry-After** / never-purchased=403. Mirrored: `seq_trade_v2.mmd` download-race block. |
| **GAP-W** rerank degradation undecided (fail vs recall-only) | P1 | **RESOLVED-in-v3** | `design_doc_delta_v3 §7` + `ADR-012`: **fail-closed** -> `RecommendationUnavailable`; degraded output is a distinct `UnrankedCandidates` type (no reasonless ranking as a `Recommendation`); `IntentSubmitted` still recorded; DirectLinkPurchase always works. Mirrored: `seq_trade_v2.mmd` fail-closed block. |
| **GAP-Y** no payout / refund / dispute compensation | P1 (payout is L1 P0-class goal) | **RESOLVED-in-v3** | Payout: `design_doc_delta_v3 §3` + `ADR-009` + `state_payout.mmd` + `seq_payout.mmd` + `repository_payout.yaml`. Refund: `§10` + `seq_refund.mmd`. Mirrored: `state_payout.mmd`, `seq_payout.mmd`, `seq_refund.mmd`, `state_order_v2.mmd` (fulfilled->refunded), `container_v2.mmd` (PAY->TRON), `event_flow_v2.mmd`. **Note**: the v1 review specifically flagged "frozen has no operator out-edge" + "broadcast has no poll TTL" — both are now present (`state_payout.mmd`: `frozen->failed` operator edge + `broadcast->frozen` no-confirm-TTL). |
| **GAP-V** RecallPort failure no retry/breaker/cache | P1 | **RESOLVED-in-v3 (lean)** | `design_doc_delta_v3 §9` RecallPort resilience: retry + circuit-breaker + per-intent cache in the Memory-ACL adapter; an open breaker fails closed per §7. Adapter-level concern (no new infra). Reflected in `seq_trade_v2.mmd` fail-closed note ("OR recall breaker open"). |
| **GAP-Q** no dead-letter / bounded-retry for repeatedly-failing webhooks | P0-surface but L1 **P2** | **STILL-OPEN (consciously deferred, L1 P2)** | v3 does NOT add a `webhook_failures` ledger / bounded-retry / alert-after-threshold / manual replay tool. L1 `TECH_DESIGN §11` lists 限流/重试死信 as **P2**. Drawn as a known hole, not silently dropped: `seq_recharge_v2.mmd` F1 + `seq_webhook.mmd` rail-A/B failure blocks carry an explicit `GAP-Q (P2, STILL-OPEN)` note. **Risk if ignored**: a misconfigured provider key fails every real payment silently with no alert surface. **2026-06-10 加注**: 域事件侧已由 `event_wire_spec` §4 dead_events 收口; webhook 侧兜底由 `payment_integration_spec`(B4) 的 provider 轮询对账收口。 |

---

## 2. Cross-cutting concerns C1-C5 (v1 "already-covered" + ordering/auth) re-audited

The v1 doc listed concerns it judged already-covered and two non-coded notes (event-ordering, gateway-auth).
v3 changes the verdict on some of these — most importantly, the v1 "idempotency is covered" claim was
**actually a stub** (the single most important honesty correction in this batch).

| # | Concern | v1 verdict | v3 re-verdict |
|---|---|---|---|
| **C1** | Idempotent recharge credit (refNo=orderNo) | "covered" | **CORRECTED -> RESOLVED-in-v3**: v1 claimed covered but shipped `seenRef(){return false}` / `findByRef(){return nil}` **stubs** (`design_doc_delta_v3 §2`). Now `unique(account_id, ref_no)` + real ledger dedup (`ADR-008`). The claim is only real once coded (residual, see GAP-U). |
| **C2** | reserve/release on forge failure (no white-charge) | "covered" | **RESOLVED-in-v3 (hardened)**: still covered for the happy cancel-pair; v3 ADDS the terminal-state guard so a late commit after a TTL release is rejected (`ErrResNotHeld`), closing the double-debit window v1 did not guard. |
| **C3** | Wallet reservation TTL sweep returns credits | "covered (wallet side)" | **RESOLVED-in-v3**: wallet side still covered; the **ForgeJob side** (the actual v1 gap, GAP-T) is now wired via `CreditsReleased{ttl_sweep} -> Forge`. |
| **C4** | Signature verification both rails (md5 / HMAC raw-bytes) | "covered" | **STILL covered (unchanged)**: `seq_webhook.mmd` unchanged. v3 did not touch verify logic. Only the post-verify amount-mismatch path changed (GAP-R). |
| **C5** | ACL purity (no foreign SDK in domain) | "covered + lint-mandated" | **PARTIAL (design-level)**: v3 extends ACL purity to `PayoutProvider` (TRON) + `WeChatProvider` (WeChat) + `NonceStore`. `design_doc_delta_v3 §13` flags this as the **central residual risk**: purity is design-level only; an **import-boundary lint MUST enforce it in code** (handoffs_delta_v3 §3). STILL-OPEN at the code-enforcement level. |
| C6 | Perpetual asset right not revoked on unpublish/refund | "covered" | **RESOLVED/affirmed**: v3 §9 + seq_refund explicitly keep granted asset rights perpetual; a refund/unpublish does NOT auto-revoke. Drawn in `state_order_v2.mmd` + `seq_refund.mmd` notes. |
| C7 | Duplicate event delivery idempotency (keys) | "covered" | **RESOLVED (hardened)**: every v3 consumed edge in `event_flow_v2.mmd` names its idempotency key; now backed by the real-ledger dedup (C1) instead of a claim. |
| C8 | Event ordering / causation across fan-out | "assumed, not asserted" | **RESOLVED-in-v3**: `ddd_contract_delta_v3.event_ordering_and_causation` asserts stream-per-aggregate ordered, no global cross-aggregate order, consumers commutative+idempotent, `causation_id`/`correlation_id` threaded; out-of-order = not-ready (e.g. 202), not error. Noted in `event_flow_v2.mmd` legend. |
| C9 | Gateway auth-failure path absent from every saga | "P1, absent" | **RESOLVED-in-v3 (login) + altitude assertion**: `seq_login.mmd` now draws 401 (bad cred / replay / sig-mismatch) + 403 (suspended); the "downstream rejects a request lacking a gateway-signed X-Account-Id" trust assertion is a Note in `seq_login.mmd`. Refresh-token rotation detail remains runtime config (minor). |

---

## 3. Honest STILL-OPEN summary (what is NOT closed)

Only genuinely-unclosed items remain here. Everything else above is RESOLVED-in-v3.

| Item | Severity | Why still open | Where it is visible (not hidden) |
|---|---|---|---|
| **GAP-Q** webhook dead-letter / bounded-retry / alert / manual-replay | L1 **P2** (deferred) | v3 did not model a `webhook_failures` ledger; L1 ranks it P2. Conscious deferral, real money-path risk under a misconfigured key. **2026-06-10 加注**: 域事件侧已由 `event_wire_spec` §4 dead_events 收口; webhook 侧兜底由 `payment_integration_spec`(B4) 的 provider 轮询对账收口。 | `seq_recharge_v2.mmd` F1 + `seq_webhook.mmd` failure blocks (explicit GAP-Q note). |
| **GAP-U / C1 / C5 code-enforcement residual** | P0 (until coded) | The idempotency closure + ACL purity are **design + DB-constraint + lint spec**, real only once code (a) adds `unique(account_id, ref_no)`, (b) replaces the `seenRef`/`findByRef` stubs with the real ledger lookup, (c) enforces the terminal-state guard, (d) adds the import-boundary lint. The `late-commit-after-release` test is the gate. | `design_doc_delta_v3 §13` major_issues; `state_forge_v2.mmd` note; this table. |
| Tuning params (intent TTL, slot-pool size, payout confirmation threshold + backoff, nonce TTL, download Retry-After, recall breaker thresholds) | P2 | Modeled as **policy**, not fixed constants (honest; same as v3 §13 minor_issues). | Diagram notes say "TTL"/"threshold" without a number, by design. |
| No external business-expert glossary signer (single founder); v3 drift ~15% | P2 | Single-founder station; v3 added Payout/Refund terms -> 8/54 ~15% > 5%. Mitigated by `do_not_cite` + `aliases_forbidden` + monthly self-review. Not a diagram defect; carried for honesty. | `design_doc_delta_v3 §13`. |

**No P0/P1 interaction-logic gap is left undrawn.** The remaining P0-flavoured item (GAP-U/C1/C5) is a
**code-enforcement** residual of a design that is now fully specified, not a missing interaction. The one
remaining truly-undrawn-by-choice hole is **GAP-Q (P2)**, kept visible on the money path.

---

## 4. Count delta (v1 -> v2)

| Severity | v1 open | v2 open | Closed by v3 |
|---|---|---|---|
| P0 | 6 (S,R,U,T,Q,X) | 1 code-residual (U/C1/C5) | S, R, T, X fully; U at design+DB level |
| P1 | 5 (V,W,ordering,auth,Y) | 0 | V, W, ordering, auth, Y all resolved |
| P2 | 2 (slot-exhaustion, index-retry) + Q | Q + tuning/drift | slot-exhaustion resolved (reject, no reuse) |

The dangerous v1 cluster (GAP-S expiry + GAP-R mismatch + slot reuse) is **closed together** as v3 §4
designed it: expiry frees the slot, mismatch quarantines instead of settling, and slot exhaustion rejects
rather than reusing a tail — so a late payment can no longer settle the wrong order.
