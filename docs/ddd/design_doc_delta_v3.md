---
# ddd_design_forge · ddd_bundle DELTA v3 (gap-fix) · windborne · medium=h2_sectioned_markdown
# ADDITIVE over design_doc.md (v1) + design_doc_delta_v2.md (v2). v1/v2 are NOT rewritten or downgraded.
# Closes the real gaps an adversarial review found. Read v1, then v2, then this.
# Omega3 frontmatter envelope (full) · Pi6 ground_truth_snapshot extended (§13)
family: ddd_design_forge
organ_nail: ddd_design_forge.S0.1-E0-A0-L1
session: windborne
delta: v3
base_bundle: "design_doc.md (v1) + design_doc_delta_v2.md (v2)"
envelope:
  producer: claude-opus-4-8
  produced_at: "2026-06-09T00:00:00Z"
  expires_at: "2027-06-09T00:00:00Z"
  recheck_at: "2026-12-09T00:00:00Z"
  audience: [domain_architect, backend_engineer_implementing_ddd, business_expert_glossary_signer, tech_lead_reviewing_aggregate]
  source_intent: "L2 DDD gap-fix v3 for windborne: close adversarial-review gaps — idempotency stub, payout model, amount loss-cluster, account/identity interactions, download race, rerank degradation, forge TTL linkage, subscription/unpublish sweeps, refund saga. Additive over v1+v2."
  source_kind: design_synthesis
  confidence: 0.81
ddd_pattern_scope: full_strategic_plus_tactical   # lean single-user discipline preserved; v3 adds invariants, not surface
medium_assignments:   # Omega10 — every v3 output explicit medium (additive over v1's 13 + v2's deltas)
  design_documentation_delta_v3: h2_sectioned_markdown        # this file
  ubiquitous_language_glossary_delta_v3: markdown_dl           # glossary/glossary_delta_v3.md (14 terms)
  state_payment_v3: mermaid_stateDiagram                       # diagrams/state_payment_v3.mmd
  state_payout: mermaid_stateDiagram                           # diagrams/state_payout.mmd
  seq_payout: mermaid_sequence                                 # diagrams/seq_payout.mmd
  seq_login: mermaid_sequence                                  # diagrams/seq_login.mmd
  seq_account_merge: mermaid_sequence                          # diagrams/seq_account_merge.mmd
  seq_refund: mermaid_sequence                                 # diagrams/seq_refund.mmd
  event_flow_v3: mermaid_flowchart                             # diagrams/event_flow_v3.mmd
  ddd_design_decisions_delta_v3: adr_markdown                  # adrs/ADR-008..013
  repository_contract_delta_v3: openapi_yaml                   # repositories/repository_payout.yaml + repository_ports_v3.yaml
  handoff_artifacts_delta_v3.backend_code_handoff: yaml_schema  # handoffs/handoffs_delta_v3.md §1
  handoff_artifacts_delta_v3.database_handoff: markdown_table   # handoffs/handoffs_delta_v3.md §2
  handoff_artifacts_delta_v3.test_handoff: yaml_schema          # handoffs/handoffs_delta_v3.md §3
  ddd_contract_delta_v3: yaml_schema                           # ddd_contract_delta_v3.yaml
  entity_value_object_table_delta_v3: markdown_table           # §11 below
  omitted_with_declaration: []
  omega10_compliance: "every v3 output explicit medium; 7 mermaid (.mmd: 2 stateDiagram + 4 sequence + 1 flowchart) + 6 ADR (.adr.md, Alternatives>=2 each) + glossary (.md, 14 terms) + 2 repo (.yaml) + contract (.yaml) really produced. No JSON-only escape."
---

> ⚠️ **v0.1 历史文档（已被 v0.2 修订，2026-06-10 标注）**: 本文系 L2 v3 快照，以下内容已废弃——§10 的 RefundRequest 聚合 / 退款 saga（含 `seq_refund.mmd`、`/v1/refund` 端点、`refunds` 表与 §11 的 RefundRequest/RefundNo 条目；v0.2 退款 descope 为**系统外邮件人工**，delta_v4 §2.2）及 §9 的 `SubscriptionExpired` 到期扫描（entitlement 仅 asset，delta_v4 §2.3）；§10 的 ordering/causation 条款与其余 gap-fix（幂等 ADR-008、payout、202/403 竞态等）**维持有效**。 现行权威: `design_doc_delta_v4.md` §2 + L1 v0.2 顶层修订。

# Windborne · L2 DDD Bundle — gap-fix v3 (closing real gaps, additive over v1+v2)

> Forged with NailForge `ddd_design_forge.S0.1-E0-A0-L1`. **ADDITIVE** over v1 (`design_doc.md`) and v2
> (`design_doc_delta_v2.md`). v1/v2 are preserved verbatim — this delta only adds and *hardens*.
> Grounded in the locked L1 `ARCHITECTURE.md §0` (7 services; **USDT payout is a first-class P1**;
> single-user; no market/video/multi-tenant).
> This v3 closes the gaps an adversarial review found — most critically, the v1 idempotency **stub**.

## 1. What v3 Closes (per-gap, additive)

v3 touches no v1/v2 happy-path text; it adds the missing interactions, invariants, states, events, and sagas
the review flagged. Each closure is realized in diagrams + an ADR + contract clauses + handoffs/tests:

| Gap | Severity | v3 closure | ADR | Diagram(s) |
|---|---|---|---|---|
| Idempotency stub (`seenRef`/`findByRef` returned false/nil) | S0 critical | DB unique + ledger dedup + terminal-state guard | ADR-008 | event_flow_v3 |
| Payout unmodeled (GAP-Y, L1 P1) | S0 | Payout aggregate + state machine + PayoutProvider ACL | ADR-009 | state_payout, seq_payout |
| Amount loss-cluster (GAP-S+GAP-R+slot) | S0 | expired + mismatched/quarantine + slot-exhaustion | ADR-010 | state_payment_v3, event_flow_v3 |
| Account/Identity interactions | S1 | 3-provider login + nonce anti-replay + link conflict + state | ADR-011 | seq_login, seq_account_merge |
| Download race (GAP-X) | S1 | 202 pending vs 403 never-purchased | ADR-013 | (trade_flow v2 Phase 3 extended) |
| Rerank degradation (GAP-W) | S1 | fail-closed, self-consistent with reason-per-item | ADR-012 | event_flow_v3 |
| Forge TTL linkage (GAP-T) | S1 | CreditsReleased(cause=ttl_sweep) -> ForgeJob failed | (contract + handoff) | event_flow_v3 |
| Subscription expiry / unpublish cascade / recall resilience / ordering / refund | S2 | events + cascade + saga | ADR-012 (rerank) + contract | seq_refund, event_flow_v3 |

## 2. S0-1 · Idempotency — from STUB to concrete (the most critical closure) [ADR-008]

**What was missing**: v1 `design_doc.md §7` shipped `func (w *Wallet) seenRef(RefNo) bool { return false }`
and `func (w *Wallet) findByRef(RefNo) *Reservation { return nil }` — **empty stubs**. So every "idempotent by
refNo" claim (Credit, Reserve, fulfilment saga) was *claimed but not implemented*; a redelivered NATS message
would double-credit, and there was **no guard** against a `Commit` arriving after a TTL `Release`.

**What is now specified** (ADR-008, `ddd_contract_delta_v3.idempotency_invariants`):
- **Invariant** `unique(account_id, ref_no)` on `credit_ledger` — a hard DB floor. `Credit`/`Reserve` dedup by a
  **real indexed lookup** (no stub); a duplicate `ref_no` is a **no-op returning the prior fact**.
- **Defense in depth**: even on a lookup race, the `Save` tx hits the unique constraint and rolls back the
  duplicate; the repository returns the prior event as a no-op, not an error.
- **State**: `Reservation` lifecycle `held -> committed | released`, with `committed`/`released` **terminal**.
  `Commit`/`Release` are keyed by `reservationId` + terminal state (idempotent on replay).
- **★ Terminal-state guard (late-commit-after-release)**: a `Commit` on an **already-released** reservation is
  **rejected** (`ErrResNotHeld`), never silently re-charged. This kills the "slow forge finishes after the TTL
  sweep already released the hold" double-charge class. Symmetric for `Release` after `committed`.
- **Payout** is idempotent by `unique payout_no` with `txHash` as the on-chain anchor (ADR-009).

This is explicitly **DB unique constraint + ledger query**, not a stub. See `handoffs_delta_v3 §1
idempotency_concrete` (with the exact stub-replacement) and the `late-commit-after-release` test in §3.

## 3. S0-2 · Payout — aggregate + state machine + ACL (GAP-Y, L1 first-class P1) [ADR-009]

**What was missing**: L1 lists USDT payout (对外代付) as a **first-class P1, explicitly NOT in OUT**, yet
v1/v2 had **zero** payout model.

**What is now specified** (`diagrams/state_payout.mmd`, `diagrams/seq_payout.mmd`,
`repositories/repository_payout.yaml`):
- **Payout aggregate** (Payment BC) with state machine `requested -> signing -> broadcast -> confirmed |
  failed | frozen` (confirmed/failed/frozen terminal). **Hot wallet debited only on `confirmed`.**
- **Events**: `PayoutRequested`, `PayoutBroadcast{txHash}`, `PayoutConfirmed{txHash, confirmations}`,
  `PayoutFailed{reason}`, `PayoutFrozen{reason}` (past-tense, EventMetadata).
- **Failure paths**: hot-wallet **balance insufficient** -> `failed` (no debit); **broadcast failure** ->
  bounded rebroadcast + backoff, then `failed`; **Tether/USDT address frozen / over cap** -> `frozen`
  (operator review); signing/submit reject -> `failed`.
- **`PayoutProvider` ACL port** (TRON sign + broadcast + confirmations). The Payment **domain imports no TRON
  SDK**; `TronPayoutAdapter` lives in `payment/infra`.
- **Idempotent** by `payout_no` (ADR-008).

## 4. S0-3 · Amount loss-cluster — expired + quarantine + slot-exhaustion (GAP-S+GAP-R) [ADR-010]

**What was missing**: v1 `PaymentIntent` only reached `settled`; no expiry, no mismatch policy, no slot-pool
behavior. Risks: stuck orders holding slots, and silent settle of a wrong amount.

**What is now specified** (`diagrams/state_payment_v3.mmd`, `ddd_contract_delta_v3.amount_mismatch_policy`):
- **State**: `PaymentIntent` adds `expired` + `mismatched (quarantine)`.
- **Expiry**: TTL sweep `created|processing -> expired`, emits **`PaymentIntentExpired{intentId}`**; **Commerce
  consumes** it and moves `Order placed -> expired`, **releasing the amount slot**. Idempotent by `intentId`.
- **Mismatch = quarantine, never silent**: a sig-valid but non-exact-match payment goes to `mismatched` +
  **`PaymentAmountMismatched{intentId, expected, paid, kind}`** + operator escalation. Policy: **underpay** ->
  quarantine + escalate (top-up or refund); **overpay** -> quarantine + escalate (refund excess via §10, matched
  part may settle); **wrong slot** -> quarantine + manual reconcile. **Silent settle is forbidden.**
- **Slot exhaustion**: a full unique-tail pool **rejects** the new order with `ErrAmountSlotExhausted`
  (retryable busy) rather than reusing a tail (which would make two payments indistinguishable).

## 5. S1-4 · Account/Identity interactions — login, nonce, link-conflict, state [ADR-011]

**What was missing**: v1 had `Account` + `unique(provider, providerUid)` but no login sequences, no replay
protection, no link-conflict path, no account state.

**What is now specified** (`diagrams/seq_login.mmd`, `diagrams/seq_account_merge.mmd`):
- **Login (3 providers)**: password (constant-time compare); **wallet signature** (nonce challenge then verify);
  WeChat OAuth (code exchange via the `WeChatProvider` ACL port).
- **★ Nonce challenge + one-time anti-replay**: `NonceStore.issue` (single-use, short TTL) + `consumeOnce`
  (rejects used/expired). Invariant: a wallet signature is accepted **at most once per nonce** — captured
  signatures cannot be replayed.
- **linkIdentity + conflict**: attaching a new provider identity; if the target `(provider, providerUid)` is
  **already owned by another account** -> **409 IdentityConflict** (no silent merge/steal); same-account link is
  an idempotent 200 no-op. **No automatic account-to-account merge** (single-user scope).
- **Account state**: `active -> suspended` (suspended cannot authenticate, 403; no delete — audit history
  persists). **Events**: `AccountRegistered`, `IdentityLinked`.

## 6. S1-5 · Download race — 202 pending vs 403 never-purchased (GAP-X) [ADR-013]

**What was missing**: v2 `issueDownload` returned **403** even during the eventual-consistency window where the
order is **paid** but `AssetGranted` has not landed — conflating "paid, grant in flight" with "never purchased".

**Decision (chosen and written down)**: read-side disambiguation, three outcomes:
- active asset entitlement -> sign URL + `AssetAccessIssued` (v2 fast path, unchanged);
- **paid file Order with grant in flight -> 202 `DownloadPending` + `Retry-After`** (client retries, succeeds
  when the grant lands);
- no entitlement and no paid order -> **403** (genuinely never purchased).

We **rejected** synchronous grant-at-fulfill to avoid coupling fulfilment latency into the settle path (keeps
ADR-002/004 eventual consistency). This extends `trade_flow.mmd` Phase 3.

## 7. S1-6 · Rerank degradation — fail-closed, invariant-self-consistent (GAP-W) [ADR-012]

**What was missing**: v2 had `RecallError`/`RerankError` but **no degradation policy**; a naive recall-only
fallback would violate the v2 MAJOR invariant "every RankedItem carries a reason — no opaque ranking".

**What is now specified**:
- **Primary fail-closed**: on `RerankError`/`RecallError`, `recommend()` returns
  **`RecommendationUnavailable`** (not a reasonless ranking); `IntentSubmitted` is still recorded;
  **DirectLinkPurchase always works**.
- **Invariant self-consistency**: a `Recommendation` **always** has WM reasons; any degraded output is a
  **distinct `UnrankedCandidates` type** (`unranked=true`, no reason field) that does **not** bind the
  reason-per-item invariant. Returning a reasonless ranking *as a `Recommendation`* is **forbidden**.

## 8. S1-7 · Forge TTL linkage — kill the dead forging state (GAP-T)

**What was missing**: a Wallet reservation TTL sweep released a stale hold, but the corresponding `ForgeJob`
could stay stuck in `forging` forever (dead state).

**What is now specified** (`diagrams/event_flow_v3.mmd`, `ddd_contract_delta_v3.sweep_and_cascade_governance`):
- The TTL sweep emits **`CreditsReleased{cause=ttl_sweep}`**; **Forge consumes** it and moves `ForgeJob forging
  -> failed` (`reason=ttl_release`), killing the dead state. Idempotent by `reservationId`.
- This composes with the ADR-008 terminal-state guard: the now-released reservation will **reject** any late
  `Commit` if the slow forge finishes after the sweep.

## 9. S2-8a · Subscription expiry + skill-unpublish cascade + recall resilience

- **Subscription expiry scan**: an Entitlement expiry scan moves `active -> expired` and emits
  **`SubscriptionExpired{entitlementId}`**, consistent with the other TTL sweeps (one event, idempotent
  consumption by the owning aggregate).
- **Skill unpublish cascade**: `Skill.unpublish() -> SkillUnpublished{skillId}` -> **Commerce** delists the
  `Product(kind=file)` (not purchasable) + **Discovery** `SkillIndex.retire()` (drop from the recall set).
  **In-flight orders are honored** (buyer already committed); only new purchases are blocked; **granted asset
  entitlements are NOT revoked** (perpetual right preserved, carried from the v2 contract).
- **RecallPort resilience (lean)**: the Memory-ACL adapter gets **retry + circuit-breaker + per-intent cache**;
  an open breaker fails closed per §7. Kept minimal (no bespoke recsys infra).

## 10. S2-8b · Cross-consumer ordering / causation + Refund saga

> ⚠️ **v0.2 descope（2026-06-10 标注）**: 本节 Refund saga / RefundRequest 已废弃——v0.2 退款为系统外邮件人工（PRICING §6；不建 `/v1/refund` 端点与 `refunds` 表，delta_v4 §2.2）；「USDT 退款复用 payout 轨」机制随之封存（解锁退款后可复活）。本节 **ordering/causation 条款不受影响，维持原效力**。

- **Ordering / causation** (`ddd_contract_delta_v3.event_ordering_and_causation`): `stream_per_aggregate`
  ordered; **no global cross-aggregate order**. Every consumed-then-emitted event sets `causation_id = source
  event_id`; `correlation_id` threads the saga (`orderNo`/`intentId`/`payoutNo`). A consumer **must not** assume
  a sibling consumer processed the same source event (independent fan-out, e.g. `SkillPublished` to Commerce vs
  Discovery). Out-of-order (a later-causal event before its prerequisite) is treated as **not-ready** (e.g.
  download race 202), never an error.
- **Refund saga** (`diagrams/seq_refund.mmd`): `RefundRequested -> ... -> Refunded`. **USDT refunds reuse the
  Payout rail** (a refund == a payout to the payer, `payoutNo = refundNo`); **WeChat refunds are manual** (V免签
  has no refund API). Idempotent by `refund_no`; refund settle-once; triggered by an operator decision on a
  settled order or by an overpay/unrecoverable `AmountQuarantine`.

## 11. Entity / Value Object Table — DELTA v3

medium = markdown_table. Additive over v1 §5 and v2 §4.

| Name | Entity or VO | Bounded Context | Key Attributes | Behavior / Equals |
|---|---|---|---|---|
| Payout | Entity (root) | Payment | payoutNo, toAddress, amount, state, txHash, confirmations | request(), markSigning(), markBroadcast(txHash), confirm(), fail(reason), freeze(reason) |
| RefundRequest | Entity (root) | Payment | refundNo, orderNo, amount, rail, state | open(), settle(), fail(reason) |
| PaymentIntent (delta) | Entity (root) | Payment | + state{expired, mismatched}, paidAmount, mismatchKind | + expire() PaymentIntentExpired, + quarantine(paid, kind) PaymentAmountMismatched |
| Account (delta) | Entity (root) | Account/Identity | + status{active, suspended} | + register() AccountRegistered, + linkIdentity() IdentityLinked, + suspend() |
| Reservation (delta) | Entity (child) | Account/Wallet | state held->committed/released (terminal) | terminal-state guard: Commit on released rejected (ErrResNotHeld) |
| PayoutNo | **VO** | Payment | string (business key) | equals-by-value; ctor non-empty; idempotency key |
| RefundNo | **VO** | Payment | string (business key) | equals-by-value; idempotency key |
| TxHash | **VO** | Payment | string (on-chain) | equals-by-value; on-chain broadcast anchor |
| ChainAddress | **VO** | Payment/Account | value, chain (v1 VO, reused for payout toAddress) | equals-by-value; ctor address-valid |
| Nonce | **VO** | Account/Identity | value, expiresAt | equals-by-value; single-use challenge |
| MismatchKind | **VO** | Payment | enum {underpay, overpay, wrong_slot} | equals-by-value |
| PayoutProvider | Domain port | Payment | (interface) | ACL -> TRON; Sign/Submit/GetConfirmations/Rebroadcast (impl in infra) |
| NonceStore | Domain port | Account/Identity | (interface) | Issue/ConsumeOnce (impl in infra; Redis or db) |
| WeChatProvider | Domain port | Account/Identity | (interface) | ACL -> WeChat OAuth; Exchange(code) (impl in infra) |
| AmountAllocator (delta) | Domain Service | Payment | (stateless, v1 service) | + reject ErrAmountSlotExhausted when tail pool full |

## 12. Lean Discipline + Scope Lock (a7 over_engineering_check)

- **Scope lock honored**: still single-user (no multi-tenant/team/RBAC); **payout is in scope** (L1 P1, modeled
  here); no market/video/federation/SDK. v3 adds **invariants and safety states**, not user-facing surface.
- **Payout is the one genuinely new aggregate cluster** (Payout + RefundRequest) — justified by an explicit L1
  P1 goal, not gold-plating. Refund reuses the Payout rail (one TRON adapter), not a second mechanism.
- **No new infra for resilience**: RecallPort retry/breaker/cache is a lean adapter concern, not a new service.
- **All external systems stay behind ACL ports** (TRON/WeChat/Memory/WM/object-store); no domain SDK import.

## 13. Self-Audit (a7) — Honest v3 Verdict (no fake 100%)

`overall_verdict (v3) = partial` — the real gaps are closed at the design level; the residual risks are named
honestly (code-level enforcement + single-founder drift). Per-group honest self-assessment:

```yaml
audit_report_v3:
  checklist_scores:
    ubiquitous_language_audit:
      glossary_signed_by_business_expert: partial   # still single founder; v3 core terms do_not_cite, NOT falsely expert_signed
      drift_risk_detected: partial                  # v3 adds Payout, Refund -> 8/54 = ~15% > 5%; aliases_forbidden enforced
      context_scoped_terms_consistent: pass          # 14 v3 terms scoped to Payment/Account/Entitlement; aliases_forbidden vs withdrawal/merge/auto-credit
    bounded_context_audit:
      contexts_explicit_boundary: pass               # no new BC; Payout + RefundRequest live inside Payment BC (correct home)
      context_map_complete: pass                     # v3 adds aggregates within BCs; PayoutProvider/WeChat/TRON edges are ACL (consistent with v1/v2)
      layer_dependency_correct: partial              # design-level pass; ACL purity (no TRON/WeChat SDK in domain) NEEDS an import-boundary lint to enforce in code
    aggregate_audit:
      root_entity_only_entry_point: pass             # Payout, RefundRequest each one root; PaymentIntent/Account deltas keep single root
      invariants_protected: pass                     # idempotency keys, terminal-state guard, debit-on-confirm, quarantine-not-silent, link-conflict-409 all stated as invariants
      size_within_budget: pass                       # Payout/RefundRequest small (root only); no large aggregate introduced
      transaction_boundary_one_per: pass             # one aggregate per tx; payout confirm + hot-wallet debit ledger in one tx; cross-BC via events
      reference_by_id_only: pass                     # payoutNo/refundNo/intentId/reservationId by-id; no cross-aggregate entity held
    entity_vo_audit:
      vo_immutable: pass                             # PayoutNo/RefundNo/TxHash/Nonce/MismatchKind immutable, equals-by-value, ctor-validated
      vo_equals_implemented: pass
      entity_no_public_setter: pass                  # semantic methods (request/confirm/fail/freeze/expire/quarantine/register/linkIdentity/suspend); forbidden_patterns declared
      entity_semantic_method: pass
    domain_event_audit:
      event_past_tense: pass                         # PaymentIntentExpired/PaymentAmountMismatched/PayoutRequested/Broadcast/Confirmed/Failed/Frozen/AccountRegistered/IdentityLinked/SubscriptionExpired/SkillUnpublished/RefundRequested/Refunded/RefundFailed
      event_immutable: pass
      event_metadata_complete: pass                  # same EventMetadata (event_id/occurred_at/causation_id/correlation_id/version)
      no_business_logic_in_event: pass
    anti_pattern_detection:
      framework_in_domain: partial                   # ★ the central v3 risk (same as v2): PayoutProvider/WeChatProvider/NonceStore keep TRON/WeChat/Redis SDKs out of domain BY DESIGN; an import-boundary lint MUST enforce it
      business_logic_in_repository: pass             # dedup is a domain invariant + DB constraint, NOT logic buried in the repo; the repo only surfaces the unique-violation no-op
      anemic_domain_model: pass                      # invariants live in aggregate methods (Payout.confirm debits; Wallet.Commit guards terminal state)
      feature_envy_across_aggregates: pass           # download-race reads Order state by-id only; refund delegates to Payout by payoutNo
    over_engineering_check:
      ddd_pattern_scope_fit_complexity: pass         # v3 adds safety invariants + the L1-mandated payout, not surface; refund reuses payout rail; resilience is a lean adapter concern
      aggregates_count_reasonable: pass              # +2 aggregates (Payout, RefundRequest) for a first-class P1 + its refund use-case; justified
      events_count_proportional: pass                # +14 events for payout/amount/account/sweeps/refund (each closes a named gap)
  critical_issues: []
  major_issues:
    - "ACL purity (payment/domain must not import the TRON SDK; account/domain must not import the WeChat SDK) is DESIGN-level only; code MUST add the import-boundary lint (handoffs_delta_v3 §3 ACL purity tests)."
    - "The idempotency closure is a DESIGN + DB-constraint spec; it is only real once the code (a) adds unique(account_id, ref_no), (b) implements the real ledger lookup replacing the stubs, and (c) enforces the terminal-state guard. The late-commit-after-release test is the gate."
    - "No external business-expert signer (single founder): v3 drift now ~15% (Payout/Refund added); do_not_cite + aliases_forbidden + monthly self-review (contract_delta_v3 deprecation)."
  minor_issues:
    - "Exact tuning params deferred to runtime: intent TTL, amount-slot pool size, payout confirmation threshold + rebroadcast backoff, nonce TTL, download Retry-After, recall breaker thresholds. Modeled as policy, not fixed constants (honest)."
    - "WeChat account-resolution (openid per-app vs unionId cross-app) is modeled as Identity fields, not a fixed rule; deferred to runtime config."
    - "Slot-exhaustion surfaces as a transient user-facing busy error under load; mitigated by short intent TTL freeing slots."
  overall_verdict: partial
  audit_verdict:
    omega_1_judge_at_bridge_check: pass   # K->D (glossary_v3 -> aggregates/states) and D->M (specs -> 7 mmd + 6 adr + 2 repo + contract) judged
    omega_2_K_monotonic_check: pass       # residual risks (ACL-lint, idempotency-only-real-in-code, drift) written back, not erased
    omega_3_envelope_check: pass          # every v3 artifact carries an envelope
    omega_5_confidence_check: pass        # v3 confidences explicit (0.78-0.86 per ADR/term); no fake 100%
    omega_6_ambiguity_check: pass         # over-engineering risk (payout/refund scope) + no-expert + tuning-params-deferred recorded
    omega_7_skeleton_check: pass          # canonical fields present for new aggregates + delta states/events
    omega_8_omission_check: pass          # account-merge OUT (single-user), tail-reuse forbidden, silent-settle forbidden, synchronous-grant rejected — all explicit
    omega_9_audience_check: pass          # 4 audiences + 3 v3 handoffs (backend_code/database/test)
    omega_10_medium_check: pass           # every v3 output explicit medium; 7 mmd + 6 adr + glossary + 2 repo + contract produced
```

## 14. Cross-References (v3 artifacts <-> ADRs)

- **§2 idempotency** -> ADR-008 · `event_flow_v3.mmd` · `handoffs_delta_v3 §1 idempotency_concrete` + late-commit test.
- **§3 payout** -> ADR-009 · `state_payout.mmd` · `seq_payout.mmd` · `repository_payout.yaml`.
- **§4 amount loss-cluster** -> ADR-010 · `state_payment_v3.mmd` · `event_flow_v3.mmd`.
- **§5 account/identity** -> ADR-011 · `seq_login.mmd` · `seq_account_merge.mmd` · `repository_ports_v3.yaml` (NonceStore/WeChatProvider).
- **§6 download race** -> ADR-013 · extends `trade_flow.mmd` Phase 3.
- **§7 rerank degradation** -> ADR-012 · `event_flow_v3.mmd`.
- **§8 forge TTL linkage** -> `ddd_contract_delta_v3.sweep_and_cascade_governance` · `event_flow_v3.mmd`.
- **§9-§10 sweeps / ordering / refund** -> `seq_refund.mmd` · `event_flow_v3.mmd` · `ddd_contract_delta_v3` (refund_saga, event_ordering, sweep_and_cascade).
- **Governance** -> `ddd_contract_delta_v3.yaml` (all v3 MAJOR invariants + deprecation).
- **Glossary** -> `glossary/glossary_delta_v3.md` (14 terms).
