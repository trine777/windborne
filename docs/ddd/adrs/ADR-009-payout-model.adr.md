# ADR-009 · Payout aggregate + state machine + PayoutProvider ACL (USDT first-class P1)

**Status**: accepted
**Date**: 2026-06-09
**Source Spec**: a4 (aggregate_spec) + a5 (entity_vo_spec) + a6 (domain_event_spec) · L2 gap-fix v3
**Decision ID**: ADR-009

> ADDITIVE gap-fix. Closes GAP-Y: L1 makes USDT payout a **first-class P1 target** ("USDT 代付不在 OUT 列
> ... 一等目标(P1)"), yet v1/v2 modeled it with **zero aggregate**. This ADR adds the Payout model. No change to
> the collect-side PaymentIntent of v1.

## Context

L1 (`ARCHITECTURE.md §0`) lists USDT payout (对外代付) as a first-class P1 goal, explicitly NOT in the OUT
list. v1 modeled only inbound collection (`PaymentIntent` + `AmountLock`); paying USDT **out** to a TRON
address has its own lifecycle, failure modes, and external dependency (signing + broadcast on TRON) that the
collect model does not cover. Without a Payout aggregate, the most valuable P1 capability had no invariants,
no state machine, no failure path, and no idempotency.

## Decision

Add a **Payout aggregate** to the Payment BC with a state machine and a dedicated ACL port:

- **State machine** (`diagrams/state_payout.mmd`): `requested -> signing -> broadcast -> confirmed | failed |
  frozen`. `confirmed` / `failed` / `frozen` are terminal. The hot wallet is **debited only on `confirmed`**
  (never speculatively), so a failed/frozen payout costs nothing.
- **Failure paths** (`diagrams/seq_payout.mmd`): (1) **hot-wallet balance insufficient** -> `failed`
  (`reason=insufficient_hot_wallet`), no debit; (2) **broadcast failure** -> bounded rebroadcast with backoff,
  then `failed` (`reason=broadcast_failed`); (3) **Tether/USDT address frozen or over policy cap** -> `frozen`
  (`reason=address_flagged`) for operator review. Signing/submit rejection -> `failed`
  (`reason=signing_error`).
- **Events** (past-tense, EventMetadata): `PayoutRequested`, `PayoutBroadcast{txHash}`,
  `PayoutConfirmed{txHash, confirmations}`, `PayoutFailed{reason}`, `PayoutFrozen{reason}`.
- **`PayoutProvider` ACL port** (Domain layer): `Sign(toAddress, amount, payoutNo)`,
  `Submit(signedTx) -> txHash`, `GetConfirmations(txHash)`, `Rebroadcast(txHash)`. The Payment **domain never
  imports the TRON SDK**; the adapter (`TronPayoutAdapter`) lives in `payment/infra`. `dependency_direction =
  Inside_to_outside_via_port`.
- **Idempotency** (cross-ref ADR-008): `unique payout_no`; `request(payoutNo)` is a no-op returning prior
  state on replay; `txHash` is the on-chain broadcast-level anchor so a re-poll/rebroadcast never doubles a
  transfer.

confidence: 0.80 (lifecycle and failure taxonomy are solid and L1-mandated; exact confirmation threshold,
rebroadcast backoff, and the operator unfreeze workflow are runtime tuning params).

## Consequences

### Positive
- The L1 first-class P1 capability now has a real model: invariants, terminal states, failure taxonomy,
  idempotency, and an audit event stream.
- Debit-on-confirm means failed/frozen payouts never lose funds; rebroadcast handles transient chain issues.
- The TRON dependency is quarantined behind one swappable adapter; the domain is testable with a fake provider.

### Negative
- A new aggregate + state machine + poller is real operational weight for a single-user station (accepted:
  L1 locks payout as P1, not optional).
- Confirmation polling adds latency between `broadcast` and `confirmed`; the funds-safety guarantee depends on
  the debit-on-confirm discipline being implemented exactly as specified.

## Alternatives Considered

| Alternative | Reject Reason |
|---|---|
| No payout model (defer entirely) | Contradicts L1: payout is a first-class P1, explicitly NOT in OUT. Leaving it unmodeled is the gap this ADR closes. |
| Reuse `PaymentIntent` for payout | Inbound collection and outbound transfer have opposite money direction, different external calls (verify webhook vs sign+broadcast), and different failure modes (amount-match vs insufficient-hot-wallet/broadcast/freeze). Overloading one aggregate would muddle both state machines. |
| Debit hot wallet at `requested` (optimistic) | A failed/frozen broadcast would then strand or lose funds; debit-on-confirm is the only funds-safe choice. |
| Call the TRON SDK directly from the domain | Violates the hexagonal/ACL boundary (domain importing an SDK), couples the domain to TRON specifics, and breaks the swap/test seam. Rejected by the layer architecture (ADR-001). |

## References
- ubiquitous_language_glossary.terms (delta v3): Payout, PayoutProvider, PayoutNo, HotWallet, PayoutFrozen
- cross-ADR: ADR-008 (payout_no idempotency + txHash anchor), ADR-002 (Payment BC it extends), ADR-012 (refund saga reuses this payout rail for USDT)
- relevant_standards: TRON TRC20 transfer lifecycle (do_not_cite), hot-wallet payout funds-safety patterns (do_not_cite), Evans ACL for foreign systems (do_not_cite)
- source L1: ARCHITECTURE.md §0 (USDT 一等目标 收 P0 + 代付 P1; 代付不在 OUT 列), §5 (首发支付轨 USDT BTCPay), §1 ⑤ (Tron 索引)
- repositories/repository_payout.yaml (PayoutRepository port + PayoutProvider ACL)
