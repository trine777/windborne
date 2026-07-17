# windborne Interaction Diagrams - EDGE-FIDELITY CHECK (v2 batch, NEW mandatory audit)

> **Archive status:** edge-fidelity audit for the June 2026 legacy diagram bundle.
>
> Produced by `technical_diagram_forge.S0.1` (a7 self_audit, edge-fidelity dimension).
> medium = h2_sectioned_markdown + markdown_table.
> **This is the dimension the previous tool run missed.** For every KEY edge in every diagram
> we name the L2 artifact it traces to (design_doc / ADR / event / saga / state), then explicitly
> confirm two things the last round did NOT check:
> 1. **No fictitious edge** — an edge that L2 does NOT contain (the D1 defect class).
> 2. **No missing key interaction** — an interaction L2 clearly specifies but a diagram omits.
>
> Source of truth (L2): `design_doc.md` (v1) + `design_doc_delta_v2.md` (v2) +
> `design_doc_delta_v3.md` (v3) + `ddd_contract*.yaml` + `diagrams/` (v3 mmd) + `adrs/ADR-001..013`.
> L1 anchor: `ARCHITECTURE.md §0` (7 services, payout first-class P1, single-user, no market/video).
>
> Honesty rule: where a system-diagram edge is an **altitude addition** (gateway entry, poll worker,
> outbox seam) that L2 abstracts away, it is labelled `altitude` — it is faithful to L2 *logic*
> even though L2's own diagram does not draw that participant. That is not a fictitious edge.

---

## 1. Method

For each diagram, key edges are listed `source -> target : label` with an L2 trace. Verdict per edge:
- **L2-EXACT** — edge exists in an L2 diagram / contract / saga with the same direction + semantics.
- **L2-LOGIC** — edge follows directly from L2 prose/contract (an interaction L2 specifies) even if L2's
  own picture draws it at a coarser altitude.
- **altitude** — system-level participant (gateway / poll worker / outbox) L2 abstracts; logic preserved.
- **FICTITIOUS** — no L2 basis (must be zero; the D1 class).

---

## 2. container_v2.mmd (and v1 container.mmd as corrected)

| Edge | L2 trace | Verdict |
|---|---|---|
| WEB -> GW REST sync (bearer JWT) | v1 design_doc §gateway; L1 §0 single entry | L2-LOGIC |
| GW -> {ACC,CMM,PAY,ENT,FRG,DSC} REST sync | v1 context_map.mmd gateway routing | L2-EXACT |
| FRG -> ACC wallet reserve/commit/release | v1 SAGA forge; aggregates.mmd Wallet | L2-EXACT |
| CMM -> PAY CreateIntent(order) | v1 recharge saga; aggregates PaymentIntent | L2-EXACT |
| DSC -> CMM recommend -> file purchase | v2 trade_flow.mmd; ADR (discovery delta) | L2-EXACT |
| PAY ==> WECHATPAY ACL (md5 + amount-match) | v1 design_doc §payment providers | L2-EXACT |
| PAY ==> BTCPAY ACL (HMAC raw-bytes) | v1 design_doc §payment providers | L2-EXACT |
| **PAY ==> TRON ACL PayoutProvider** | **v3 §3 + ADR-009 + state_payout.mmd + seq_payout.mmd** | **L2-EXACT (v3)** |
| **ACC ==> WECHATO ACL WeChatProvider** | **v3 §5 + ADR-011 + seq_login.mmd** | **L2-EXACT (v3)** |
| DSC ==> MEM ACL RecallPort | v2 trade_flow; ddd_contract_delta acl_boundary | L2-EXACT |
| DSC ==> WM ACL RerankPort | v2 trade_flow; ddd_contract_delta acl_boundary | L2-EXACT |
| **ENT ==> OBJ ObjectStorePort.SignGetURL (read)** | v2 issueDownload; v3 §6 read-side | L2-EXACT |
| **FRG ==> OBJ ArtifactStorePort.PutObject (write)** | v1 forge pipeline package step | L2-LOGIC (port split is the D6 fix) |
| ACC/CMM/PAY/ENT/FRG/DSC --- own Postgres | v1 design_doc per-service db | L2-EXACT |

**Fictitious-edge confirmation**: the v1 container.mmd edge `ENT -- load skill product (price) --> CMM`
is **NOT in L2** — Entitlement never synchronously calls Commerce. **Removed (D1 fix).** Container_v2 does
not reintroduce it. **No fictitious edges remain.**

**D6 confirmation**: v1 mislabelled the Forge write as `ObjectStorePort` (Entitlement's read port). L2 has
Entitlement reading via a signed-GET port and Forge writing artifacts in its package step. The two are now
**distinct ports** (`ObjectStorePort.SignGetURL` read vs `ArtifactStorePort.PutObject` write). Faithful to L2.

---

## 3. event_flow_v2.mmd (and v1 event_flow.mmd D3 patch)

| Edge | L2 trace | Verdict |
|---|---|---|
| PaymentIntentExpired -> Commerce Order.expire (idem intentId) | v3 §4 + ADR-010 + state_payment_v3 + event_flow_v3 | L2-EXACT |
| PaymentAmountMismatched -> quarantine + escalate (idem intentId) | v3 §4 + ADR-010 + state_payment_v3 | L2-EXACT |
| PayoutRequested -> Broadcast -> Confirmed (idem payoutNo, anchor txHash) | v3 §3 + ADR-009 + event_flow_v3 + state_payout | L2-EXACT |
| PayoutRequested/Broadcast -> Failed/Frozen | v3 §3 + state_payout (failed/frozen terminal) | L2-EXACT |
| RefundRequested then Refunded (idem refundNo); usdt reuses payout | v3 §10 + seq_refund | L2-EXACT |
| AccountRegistered (idem accountId) | v3 §5 + ADR-011 + event_flow_v3 | L2-EXACT |
| IdentityLinked (idem (provider, providerUid)); 409 conflict guard | v3 §5 + seq_account_merge | L2-EXACT |
| CreditsReleased{cause=ttl_sweep} -> Forge ForgeJob.fail(ttl_release) | v3 §8 + ddd_contract_delta_v3.sweep_and_cascade | L2-EXACT |
| SubscriptionExpired -> Entitlement active to expired (idem entitlementId) | v3 §9 | L2-EXACT |
| SkillUnpublished -> Commerce delist (in-flight honored) | v3 §9 cascade | L2-EXACT |
| SkillUnpublished -> Discovery SkillIndex.retire | v3 §9 cascade | L2-EXACT |
| (v1) PaymentSettled -> Commerce markPaid (idem orderNo) | v1 recharge saga | L2-EXACT |
| (v1) OrderFulfilled{credits_pack} -> Wallet.credit (idem refNo) | v1 saga | L2-EXACT |
| (v1) OrderFulfilled{course/sub/file} -> Entitlement.grant | v2 trade_flow | L2-EXACT |
| (v1) SkillPublished -> Commerce Product.fromSkill + Discovery index | v2 trade_flow | L2-EXACT |

**Missing-key-interaction confirmation**: v1 event_flow drew `payment.intent.expired` as a GAP (no consumer)
and omitted account topics entirely. **D3 fix** added `account.registered` + `identity.linked` topics and
the `CreditsReleased{ttl_sweep} -> Forge` edge to v1; **event_flow_v2** carries the full v3 set. Cross-checked
against `design_doc_delta_v3.md §1` closure table and `event_flow_v3.mmd`: **every v3 event has a producer and
(where it drives a saga) a consumer edge.** No L2 v3 event is missing from event_flow_v2.

**Fictitious-edge confirmation**: every topic in event_flow_v2 names an event that appears past-tense in
`design_doc_delta_v3.md §13 domain_event_audit` (PaymentIntentExpired / PaymentAmountMismatched / Payout* /
AccountRegistered / IdentityLinked / SubscriptionExpired / SkillUnpublished / RefundRequested / Refunded /
RefundFailed) or in v1/v2 (PaymentSettled / OrderFulfilled / SkillPublished / CreditsReleased). **No invented event.**

---

## 4. seq_payout.mmd (system altitude)

| Edge | L2 trace | Verdict |
|---|---|---|
| Operator -> GW POST /v1/payouts | altitude (gateway entry); op is L1 actor | altitude |
| GW -> PAY requestPayout | v3 seq_payout step 2 | L2-EXACT |
| PAY Payout.request (idem payoutNo) | v3 seq_payout + ADR-009 | L2-EXACT |
| insufficient hot wallet -> PayoutFailed (no debit) | v3 seq_payout alt branch | L2-EXACT |
| address flagged/over-cap -> PayoutFrozen | v3 seq_payout + state_payout | L2-EXACT |
| PAY -> ACLP sign -> TRON submit -> txHash -> PayoutBroadcast | v3 seq_payout signing/submit | L2-EXACT |
| signing/submit reject -> PayoutFailed | v3 seq_payout alt | L2-EXACT |
| **Poll Worker -> ACLP getConfirmations + rebroadcast loop** | v3 state_payout note (poll worker owns it) | L2-LOGIC (altitude: worker drawn) |
| confirmations reached -> Payout.confirm (debit once) -> PayoutConfirmed | v3 seq_payout + state_payout | L2-EXACT |
| max retries exhausted -> PayoutFailed (broadcast_failed) | v3 seq_payout + state_payout | L2-EXACT |
| no-confirm TTL -> PayoutFrozen (operator review) | v3 state_payout broadcast->frozen | L2-EXACT |

The poll worker is an **altitude** participant: L2's seq_payout uses a `loop` and its state_payout note says
"a payout poll worker (scheduler) owns confirmation polling". Drawing it as a participant is faithful, not invented.

---

## 5. seq_login.mmd + seq_account_merge.mmd

| Edge | L2 trace | Verdict |
|---|---|---|
| password login -> 200 JWT / 401 / 403 suspended | v3 seq_login provider-1 alt | L2-EXACT |
| wallet nonce issue (single-use TTL) | v3 seq_login + NonceStore.issue | L2-EXACT |
| wallet verify -> consumeOnce -> signer==address | v3 seq_login provider-2 | L2-EXACT |
| replayed/expired nonce -> 401 replay rejected | v3 seq_login consumeOnce reject | L2-EXACT |
| WeChat OAuth start/callback -> ACLX exchange(code) | v3 seq_login provider-3 | L2-EXACT |
| new WeChat identity -> Account.register -> AccountRegistered | v3 seq_login register branch | L2-EXACT |
| gateway X-Account-Id trust assertion | altitude (MISSING #10 closure); L1 gateway trust | L2-LOGIC |
| linkIdentity -> consumeOnce -> 201 IdentityLinked | v3 seq_account_merge | L2-EXACT |
| target identity owned by another -> 409 IdentityConflict | v3 seq_account_merge conflict alt | L2-EXACT |
| identity already this account -> 200 idempotent no-op | v3 seq_account_merge | L2-EXACT |

**Missing-interaction confirmation**: v3 §5 specifies 3 providers + nonce one-time + 409 conflict + no auto
account-merge. All four are drawn. The "no automatic account-to-account merge (single-user)" is stated as a
Note (L2 §5 explicit OUT). **No login/identity interaction from L2 v3 is omitted.**

---

## 6. seq_refund.mmd

| Edge | L2 trace | Verdict |
|---|---|---|
| Operator -> requestRefund -> RefundRequest.open (idem refundNo) | v3 seq_refund + §10 | L2-EXACT |
| usdt rail -> createPayout(payoutNo=refundNo) -> PayoutConfirmed -> Refunded | v3 seq_refund usdt alt | L2-EXACT |
| payout failed/frozen -> RefundFailed | v3 seq_refund else | L2-EXACT |
| wechat rail -> manual desk -> manual confirm -> Refunded | v3 seq_refund wechat alt | L2-EXACT |
| partial refund for overpay excess; asset rights perpetual | v3 seq_refund notes + v2 asset_invariant | L2-EXACT |

---

## 7. state_payout / state_payment_v2 / state_order_v2 / state_forge_v2

| Transition | L2 trace | Verdict |
|---|---|---|
| Payout requested->signing->broadcast->confirmed/failed/frozen | v3 state_payout.mmd (1:1) | L2-EXACT |
| Payout frozen->failed (operator resolve) | v3 state_payout operator edge | L2-EXACT |
| PaymentIntent created/processing->expired (PaymentIntentExpired) | v3 state_payment_v3.mmd | L2-EXACT |
| PaymentIntent processing/created->mismatched (quarantine) | v3 state_payment_v3.mmd | L2-EXACT |
| mismatched->settled/refunded (operator reconcile) | v3 state_payment_v3.mmd | L2-EXACT |
| Order placed->expired (consume PaymentIntentExpired) | v3 §4 + event_flow_v3 | L2-EXACT |
| Order fulfilled->refunded (refund saga) | v3 §10 seq_refund | L2-EXACT |
| ForgeJob forging->failed (step error) | v1 SAGA forge R1 | L2-EXACT |
| ForgeJob forging->failed (CreditsReleased ttl_sweep) | v3 §8 sweep_and_cascade | L2-EXACT |

---

## 8. seq_recharge_v2 / seq_trade_v2 (gap closures into existing sagas)

| Edge | L2 trace | Verdict |
|---|---|---|
| F0 slot exhaustion -> ErrAmountSlotExhausted (no tail reuse) | v3 §4 AmountAllocator reject | L2-EXACT |
| F2 sig OK + amount mismatch -> quarantine -> PaymentAmountMismatched | v3 §4 + ADR-010 | L2-EXACT |
| F3 intent TTL -> PaymentIntentExpired -> Commerce Order.expire | v3 §4 + event_flow_v3 | L2-EXACT |
| credit dedup = real ledger (not stub) | v3 §2 + ADR-008 idempotency_invariants | L2-EXACT |
| Rerank/Recall error -> RecommendationUnavailable (fail-closed) | v3 §7 + ADR-012 | L2-EXACT |
| degraded output = distinct UnrankedCandidates (no reasonless Recommendation) | v3 §7 invariant | L2-EXACT |
| download race -> 202 DownloadPending vs 403 never-purchased | v3 §6 + ADR-013 | L2-EXACT |
| F1 sig-fail (no dead-letter) | v1 webhook; STILL-OPEN GAP-Q (P2) | L2-EXACT (gap honestly retained) |

**D2 confirmation**: v1 seq_trade said "fallback to direct-link **browse**" / "**browse**". `browse` is a
scope-locked forbidden verb (no market browsing surface). Replaced with "direct-link **purchase** (entry B)".
seq_trade_v2 uses "direct-link purchase (entry B)" / "direct product link (entry B)". The only remaining
"brows" token in the whole set is the `container` node label "browser client" (a client description, not the verb).

---

## 9. Overall edge-fidelity verdict (a7, honest)

```yaml
edge_fidelity_audit:
  fictitious_edges_found: 0            # D1 (ENT->CMM) removed and not reintroduced; every v2/v3 edge traces to an L2 artifact
  fictitious_edges_removed_this_batch: 1   # container.mmd ENT -- load skill product (price) --> CMM
  mislabelled_ports_fixed: 1           # D6: Forge write was tagged ObjectStorePort; now ArtifactStorePort.PutObject vs ENT ObjectStorePort.SignGetURL
  forbidden_verb_fixed: 1              # D2: browse -> purchase (entry B)
  missing_topics_added: 3              # D3: account.registered, identity.linked, CreditsReleased{ttl_sweep}->Forge edge
  missing_key_interactions_found: 0    # cross-checked v3 §1 closure table + design_doc_delta_v3 §13 event list; all v3 events/sagas/states are represented at system altitude
  altitude_additions_declared: 3       # gateway entry, payout poll worker, gateway X-Account-Id trust assertion (faithful to L2 logic, drawn at system altitude)
  verdict: pass
  caveat: "pass for edge-presence + direction + L2-traceability. Exact tuning params (TTLs, confirmation threshold, Retry-After) are policy in L2, not fixed constants here (honest, same as L2 §13 minor_issues)."
```

This edge-fidelity dimension is the artifact the previous run lacked. It is now a standing check:
re-run it whenever L2 changes, before re-publishing the diagram set.
