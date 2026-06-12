# ADR-010 · Amount loss-cluster: PaymentIntent expired + mismatched/quarantine + slot-exhaustion policy

**Status**: accepted
**Date**: 2026-06-09
**Source Spec**: a4 (aggregate_spec) + a6 (domain_event_spec) · L2 gap-fix v3
**Decision ID**: ADR-010

> ADDITIVE gap-fix. Closes the merged loss-cluster GAP-S (intent expiry / order stuck) + GAP-R (amount does
> not match) + amount-slot exhaustion. v1 had a PaymentIntent that only ever went to `settled`; there was no
> expiry path, no mismatch policy, and no behavior when the unique-tail amount slot pool is exhausted.

## Context

The V免签 rail matches an inbound payment by a **unique fiat tail** (the `AmountAllocator` assigns a unique
amount among pending intents). Three real loss modes were unmodeled in v1:

- **GAP-S (expiry)**: a payer who never pays leaves the `Order` and `PaymentIntent` stuck forever, and the
  reserved amount-slot is never freed.
- **GAP-R (mismatch)**: a sig-valid webhook whose amount is **under** (underpay), **over** (overpay), or lands
  on the **wrong slot** had no policy — the danger is a silent settle of the wrong amount.
- **Slot exhaustion**: the unique-tail pool is finite; if all tails are taken by pending intents, a new order
  has no slot.

## Decision

- **PaymentIntent state machine v3** (`diagrams/state_payment_v3.mmd`): add terminals `expired` and
  `mismatched` (quarantine). `aggregate_spec.aggregates[PaymentIntent].status += {expired, mismatched}`.
- **Expiry**: a TTL sweep moves an unpaid intent `created|processing -> expired` and emits
  **`PaymentIntentExpired{intentId}`**. **Commerce consumes it** and moves `Order placed -> expired`, which
  **releases the amount slot** back to the pool (`AmountLock` released). Idempotent by `intentId`.
- **Mismatch = quarantine, never silent** (`ddd_contract_delta_v3.amount_mismatch_policy`): a sig-valid
  payment whose amount/slot does not exact-match moves the intent to `mismatched` and emits
  **`PaymentAmountMismatched{intentId, expected, paid, kind}`**. The amount is **never auto-credited**. Policy
  by kind: **underpay** -> quarantine + escalate (operator can request a top-up or refund); **overpay** ->
  quarantine + escalate (operator refunds the excess via ADR-012, the matched part may settle); **wrong slot**
  -> quarantine + escalate (manual reconcile). **Silent settle of a mismatched amount is forbidden.**
- **Slot exhaustion**: when the unique-tail pool is full, `AmountAllocator` **rejects the new order** with an
  explicit error (`ErrAmountSlotExhausted` -> 503-style "busy, retry shortly"), rather than reusing a tail
  (which would make two payments indistinguishable). Expired intents free slots, keeping the pool flowing.

confidence: 0.81 (the quarantine-not-silent rule and the expiry-frees-slot loop are firm; exact intent TTL,
slot-pool size, and the operator reconcile UX are tuning/operational params).

## Consequences

### Positive
- No stuck orders (expiry sweep frees them and the slot); no silent wrong-amount credit (quarantine + escalate
  is mandatory); no tail-reuse ambiguity (exhaustion is an explicit, retryable rejection).
- The mismatch path feeds the refund saga (ADR-012) cleanly for overpay/unrecoverable cases.

### Negative
- Adds two terminal states + a sweep job + an operator escalation queue (accepted: these are loss-prevention,
  not features to skip).
- Slot exhaustion surfaces as a transient user-facing busy error under load; mitigated by short intent TTL.

## Alternatives Considered

| Alternative | Reject Reason |
|---|---|
| Silently settle whatever amount arrives | Direct fund loss / accounting corruption: an underpay would over-credit, an overpay would under-refund; the founder cannot reconcile silent mismatches. Explicitly forbidden. |
| Auto-refund every mismatch immediately (no quarantine) | Underpay is often recoverable by a top-up; auto-refunding loses that recovery path and burns payout fees; quarantine + operator decision is safer and cheaper. |
| Never expire intents (rely on user retry) | Stuck orders accumulate and permanently hold amount slots, eventually exhausting the pool with dead intents; expiry is required to keep slots flowing. |
| Grow the tail pool unbounded / reuse tails | Reusing a tail makes two concurrent payments indistinguishable (the core V免签 matching key collapses); explicit exhaustion rejection preserves match integrity. |

## References
- ubiquitous_language_glossary.terms (delta v3): PaymentIntentExpired, AmountQuarantine, PaymentAmountMismatched, AmountSlotExhausted
- cross-ADR: ADR-002 (PaymentIntent + AmountLock it extends), ADR-012 (refund saga for overpay/unrecoverable quarantine), ADR-008 (idempotent consumption by intentId)
- relevant_standards: V免签 unique-tail amount matching (do_not_cite), quarantine-on-mismatch financial control (do_not_cite)
- source L1: TECH_DESIGN.md (V免签 unique-tail amount-match), ARCHITECTURE.md §1 ⑤ (V免签 微信监控端)
- diagrams/state_payment_v3.mmd, diagrams/event_flow_v3.mmd
