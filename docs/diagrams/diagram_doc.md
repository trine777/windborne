---
# technical_diagram_forge · diagram_bundle · windborne · medium=h2_sectioned_markdown
family: technical_diagram_forge
organ_nail: technical_diagram_forge.S0.1-E0-A0-L1
session: windborne
caller_family: ddd_design_forge
envelope:
  producer: claude-opus-4-8
  produced_at: "2026-06-09T00:00:00Z"
  expires_at: "2027-06-09T00:00:00Z"
  recheck_at: "2026-12-09T00:00:00Z"
  audience: [architect, engineer, ops, tech_lead_reviewing_interactions]
  source_intent: "Forge a TECHNICAL INTERACTION-LOGIC diagram set for windborne so a reviewer can see whether interaction logic (failure / compensation / timeout paths, cross-service event wiring, state transitions) is MISSING."
  source_kind: design_synthesis
  confidence: 0.78
grammar: mermaid
renderer_verified_with: "@mermaid-js/mermaid-cli@11.15.0 (10/10 render to SVG)"
medium_assignments:
  raw_diagram_source: mermaid            # raw_source/*.mmd (10)
  diagram_documentation: h2_sectioned_markdown   # this file
  diagram_legend: markdown_table         # legend.md
  failure_audit_report: markdown_table   # failure_guard_report.md
  design_decisions: adr_markdown         # adrs/ADR-001..003
  diagram_contract: yaml_schema          # diagram_contract.yaml
  missing_interactions_review: h2_sectioned_markdown   # MISSING_INTERACTIONS.md (v1) + MISSING_INTERACTIONS_v2.md (★ v3 re-audit)
  edge_fidelity_check: h2_sectioned_markdown           # fidelity_check.md (★ NEW mandatory edge-fidelity audit, v2 batch)
  omitted_with_declaration: [svg_offline, png_static]   # see omissions
  omega10_compliance: "all produced outputs carry explicit medium; 22 .mmd really render under mermaid-cli 11.15.0 (10 v1 + 12 v2/new); rendered .svg/.png deferred to consumer runtime (declared)"
batch_v2:
  produced_at: "2026-06-09T00:00:00Z"
  scope: "Refresh to L2 v3 (gap closures) + fix the 4 v1-review diagram errors (D1/D2/D3/D6). Additive, supersede-not-delete."
  new_or_updated:
    - "container.mmd (UPDATED in place: D1 remove fictitious ENT->CMM edge, D6 split Forge ArtifactStorePort vs ENT ObjectStorePort.SignGetURL)"
    - "container_v2.mmd (NEW, SUPERSEDES container.mmd: + payout PAY->TRON, + WeChat OAuth ACC->WeChat, full v3 topology)"
    - "event_flow.mmd (UPDATED in place: D3 add account.registered + identity.linked topics, CreditsReleased{ttl_sweep}->Forge edge, resolve GAP-S marker)"
    - "event_flow_v2.mmd (NEW, SUPERSEDES event_flow.mmd: full v3 event picture - payout/amount-cluster/account/forge-TTL/subscription/unpublish)"
    - "seq_trade.mmd (UPDATED in place: D2 browse->purchase (entry B))"
    - "seq_trade_v2.mmd (NEW, SUPERSEDES seq_trade.mmd: + rerank fail-closed GAP-W, + download 202-pending GAP-X)"
    - "seq_recharge_v2.mmd (NEW, SUPERSEDES seq_recharge.mmd: + amount loss-cluster GAP-S/R/slot-exhaustion)"
    - "seq_payout.mmd (NEW: USDT payout, GAP-Y, system altitude w/ poll worker + TRON)"
    - "seq_login.mmd (NEW: 3 providers + nonce one-time + 401/403 auth-failure paths)"
    - "seq_account_merge.mmd (NEW: linkIdentity + 409 IdentityConflict)"
    - "seq_refund.mmd (NEW: refund saga, USDT reuses payout rail, WeChat manual)"
    - "state_payout.mmd (NEW: requested->signing->broadcast->confirmed|failed|frozen)"
    - "state_payment_v2.mmd (NEW, SUPERSEDES state_payment.mmd: + expired + mismatched/quarantine + refunded)"
    - "state_order_v2.mmd (NEW, SUPERSEDES state_order.mmd: placed->expired consumer wired, fulfilled->refunded)"
    - "state_forge_v2.mmd (NEW, SUPERSEDES state_forge.mmd: forging->failed via ttl_release)"
    - "fidelity_check.md (NEW ★ edge-fidelity audit), MISSING_INTERACTIONS_v2.md (NEW ★ v3 re-audit)"
  superseded_not_deleted:
    - "container.mmd -> container_v2.mmd (kept; carries the D1/D6 in-place fixes for traceability)"
    - "event_flow.mmd -> event_flow_v2.mmd (kept; carries the D3 in-place patch)"
    - "seq_trade.mmd -> seq_trade_v2.mmd (kept; carries the D2 in-place fix)"
    - "seq_recharge.mmd -> seq_recharge_v2.mmd"
    - "state_payment.mmd -> state_payment_v2.mmd"
    - "state_order.mmd -> state_order_v2.mmd"
    - "state_forge.mmd -> state_forge_v2.mmd"
  unchanged_still_current: [seq_forge.mmd, seq_webhook.mmd, state_reservation.mmd]
  render_verified: "22/22 .mmd render to SVG under @mermaid-js/mermaid-cli@11.15.0 (real renderer, not a static scan)"
omissions:
  - "rendered_diagram_vector (.svg) / raster (.png) are produced transiently for VALIDATION (10 SVGs in /tmp during a7) but not committed - the consumer/runtime renders them on demand from the .mmd source. This matches the organ_nail out_of_scope: 'actual .svg/.png landing -> consumer agent runtime'."
  - "structurizr_dsl / d2 / plantuml variants omitted: caller chose mermaid (markdown-embeddable, the windborne docs are markdown). Omega8 explicit omit."
---

# windborne - Technical Interaction Logic Diagram Set

> 10 mermaid diagrams in `raw_source/`. Purpose: make **every** interaction explicit - especially
> failure / compensation / timeout / cross-service event wiring / state transitions - so that a human
> reviewer can spot **missing interaction logic**. The gaps found are the deliverable: see
> `MISSING_INTERACTIONS.md`. All 10 are renderer-verified (mermaid-cli 11.15.0). No U+00B7 mid-dot in any
> rendered label.

## 1. container.mmd - C4 Container (static interaction topology)
- **medium**: mermaid (flowchart TB). **audience**: architect.
- **Purpose**: one picture of the whole interaction surface - Web + 7 services + 5 external systems +
  Postgres x6 + NATS. Every edge is typed: `REST sync` (solid), `NATS async event` (dotted), `ACL port` (thick),
  `owns db` (plain line).
- **What to review**: are all sync vs async vs ACL boundaries correct? Notably it shows the 6 owned databases
  (gateway is stateless), the 3 sync customer_supplier edges (Forge->Wallet, Commerce->Payment,
  Discovery->Commerce), and the 5 external ACL adapters.
- **Embed**: ` ```mermaid ` fenced block in `ARCHITECTURE.md`, or `<img src="container.svg">` after runtime render.
- **Node budget note**: ~20 nodes (over the 15 default) - accepted; splitting would defeat the "whole topology" purpose.

## 2. seq_recharge.mmd - Recharge saga WITH failure/timeout paths (core review artifact)
- **medium**: mermaid (sequenceDiagram). **audience**: engineer.
- **Purpose**: the credits_pack recharge happy path PLUS five failure paths: F0 no free amount tail, F1 signature
  verify fail, F2 amount mismatch, F3 AmountLock TTL expiry, F4 duplicate webhook (idempotent).
- **What to review**: this is where the most dangerous gaps surface - GAP-Q (dead-letter), GAP-R (mismatch policy),
  GAP-S (expiry has no Order-cancel consumer). The interaction between F0 (slot reuse) and F3 (lock TTL) is the key risk.
- **Embed**: fenced ` ```mermaid ` in a design/runbook doc.

## 3. seq_forge.mmd - Forge saga (reserve / commit / release + crash backstop)
- **medium**: mermaid (sequenceDiagram). **audience**: engineer.
- **Purpose**: two-phase wallet forge flow: R0 insufficient-balance reject, success->commit, R1 pipeline-failure->release
  (Omega4 cancel-pair), R2 worker crash -> reservation TTL sweep release, R3 commit/release REST failure.
- **What to review**: GAP-T (job stranded in `forging` after sweep) and GAP-U (commit/release idempotency on retry).
  These are P0 money/UX risks.
- **Embed**: fenced ` ```mermaid `.

## 4. seq_trade.mmd - Intent trade (recall -> WM rerank -> file purchase -> download)
- **medium**: mermaid (sequenceDiagram). **audience**: engineer.
- **Purpose**: the delta-v2 flow with failure paths: T0 RecallError, T1 RerankError, T2 cold-index empty (fallback to
  direct link), T3 entitlement-not-active -> refuse signed URL. Shows ACL ports (RecallPort/RerankPort/ObjectStorePort)
  as explicit participants.
- **What to review**: GAP-V (recall retry), GAP-W (rerank degradation undecided), GAP-X (paid-but-not-granted race -> 403).
- **Embed**: fenced ` ```mermaid `.

## 5. seq_webhook.mmd - Dual webhook verification (V免签 + BTCPay)
- **medium**: mermaid (sequenceDiagram). **audience**: engineer.
- **Purpose**: both rails side by side - V免签 md5 + literal `success` return; BTCPay HMAC-SHA256 over raw bytes +
  InvoiceSettled-only; plus failure (mismatch) and duplicate-delivery idempotency for each rail.
- **What to review**: GAP-Q (own dead-letter for repeatedly-failing webhooks; e.g. a wrong key fails every real payment).
- **Embed**: fenced ` ```mermaid `.

## 6. event_flow.mmd - Event/data-flow (NATS topics, producers, consumers, idempotency keys)
- **medium**: mermaid (flowchart LR). **audience**: architect/engineer.
- **Purpose**: the outbox seam + 12 topics with producer->topic->consumer wiring; each consumed edge labels its
  **idempotency key** (orderNo / refNo / (accountId,ref) / skillId); marks at-least-once delivery.
- **What to review**: the `payment.intent.expired` topic is drawn as a GAP (who consumes it? -> GAP-S). Confirm every
  consumer is idempotent and order-independent (event-ordering note in MISSING_INTERACTIONS #9).
- **Embed**: fenced ` ```mermaid `.
- **Node budget note**: ~25 nodes - accepted to show the full topic fan-out in one view.

## 7. state_order.mmd - Order state machine
- **medium**: mermaid (stateDiagram-v2). **audience**: engineer.
- **Purpose**: placed -> paid -> fulfilled / expired / canceled. **Review the in/out edges**: `placed->expired` needs a
  PaymentIntentExpired consumer (GAP-S); `canceled` has no trigger in the DDD (GAP); no edge out of `fulfilled` (GAP-Y refund).

## 8. state_payment.mmd - PaymentIntent state machine
- **medium**: mermaid (stateDiagram-v2). **audience**: engineer.
- **Purpose**: created -> processing -> settled / expired. **Review**: there is NO `mismatched`/`quarantine` state for
  sig-ok-but-wrong-amount (GAP-R); `processing->expired` (confirmation timeout) is uncertain.

## 9. state_forge.mmd - ForgeJob state machine
- **medium**: mermaid (stateDiagram-v2). **audience**: engineer.
- **Purpose**: pending -> rejected | forging -> done | failed. **Review**: worker crash has no `forging->failed`
  transition even though the wallet hold is swept (GAP-T). Skill publish is a separate lifecycle.

## 10. state_reservation.mmd - Reservation state machine (two-phase wallet core)
- **medium**: mermaid (stateDiagram-v2). **audience**: engineer.
- **Purpose**: held -> committed | released | expired. **Review**: commit/release idempotency on retry, and the
  mutual exclusion between a TTL-expired reservation and a late commit (GAP-U) - the most frequent money operation.

## How to read this set for a gap review
1. Start with `MISSING_INTERACTIONS.md` (the curated checklist, top-5 first).
2. Open the relevant diagram; every `GAP-x` note in the diagram cross-references that file.
3. Red blocks in sequences = failure/timeout paths (the point of this set). If a concern has no red block
   and no GAP note, it is genuinely covered by the inputs (see the "already covered" section in MISSING_INTERACTIONS).

## v2 batch (refresh to L2 v3 + fix the 4 review errors)

> Read `MISSING_INTERACTIONS_v2.md` (v3 re-audit) and `fidelity_check.md` (edge-fidelity) for the v2 verdict.
> v1 diagrams are kept; **superseded** ones point to their `_v2` successor (never silently deleted).

### Diagram errors fixed (precise)
- **D1** (fictitious edge): removed `Entitlement -- load skill product (price) --> Commerce` from
  `container.mmd` — L2 has no such edge (Entitlement never sync-calls Commerce). `container_v2.mmd` omits it.
- **D2** (forbidden verb): `seq_trade.mmd` "direct-link browse" / "fallback to direct-link browse" ->
  "direct-link purchase (entry B)". `browse` is scope-locked (no market browsing surface). Carried into `seq_trade_v2.mmd`.
- **D3** (missing topics/edge): `event_flow.mmd` gained `account.registered` + `identity.linked` topics and the
  `CreditsReleased{cause=ttl_sweep} -> Forge -> ForgeJob forging->failed` edge; `event_flow_v2.mmd` has the full v3 set.
- **D6** (port attribution): `container.mmd` no longer tags the Forge write as Entitlement's `ObjectStorePort`.
  Forge writes via `ArtifactStorePort.PutObject` (package step); Entitlement reads via `ObjectStorePort.SignGetURL`.

### New / superseded
| New diagram | Closes | Supersedes |
|---|---|---|
| container_v2.mmd | payout PAY<->TRON, WeChat OAuth ACC<->WeChat | container.mmd |
| event_flow_v2.mmd | full v3 events (payout/amount/account/forge-TTL/subscription/unpublish) | event_flow.mmd |
| seq_recharge_v2.mmd | GAP-S expiry, GAP-R quarantine, slot-exhaustion reject | seq_recharge.mmd |
| seq_trade_v2.mmd | GAP-W rerank fail-closed, GAP-X download 202-pending | seq_trade.mmd |
| seq_payout.mmd | GAP-Y payout (poll worker, frozen operator edge, no-confirm TTL) | (new) |
| seq_login.mmd | 3 providers, nonce one-time, 401/403 auth-failure (MISSING #10) | (new) |
| seq_account_merge.mmd | linkIdentity + 409 IdentityConflict, no auto-merge | (new) |
| seq_refund.mmd | GAP-Y refund saga (USDT reuses payout, WeChat manual) | (new) |
| state_payout.mmd | payout lifecycle + operator out-edge + poll TTL | (new) |
| state_payment_v2.mmd | + expired + mismatched/quarantine + refunded | state_payment.mmd |
| state_order_v2.mmd | placed->expired consumer wired, fulfilled->refunded | state_order.mmd |
| state_forge_v2.mmd | forging->failed via ttl_release (GAP-T) | state_forge.mmd |

Unchanged + still current: `seq_forge.mmd`, `seq_webhook.mmd`, `state_reservation.mmd`.
All 22 .mmd render to SVG under mermaid-cli 11.15.0 (real renderer pass). See `failure_guard_report.md` §6.
