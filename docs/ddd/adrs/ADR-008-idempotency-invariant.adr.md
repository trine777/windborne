# ADR-008 · Idempotency as a concrete DB-unique + ledger-dedup design with a terminal-state guard (not a stub)

**Status**: accepted
**Date**: 2026-06-09
**Source Spec**: a4 (aggregate_spec) + a6 (domain_event_spec) · L2 gap-fix v3
**Decision ID**: ADR-008

> ADDITIVE gap-fix over v1 ADR-002/ADR-004. Closes the most critical adversarial-review gap: the v1
> `design_doc.md §7` helpers `seenRef()`/`findByRef()` were **empty stubs** (`return false`/`return nil`),
> so "Credit/Reserve idempotent by refNo" and the reserve/commit/release guarantees were **claimed but
> not implemented**. This ADR specifies the real mechanism. v1 ADR-002/004 are NOT downgraded.

## Context

v1 promised idempotent recharge (`Wallet.Credit`), idempotent reservation (`Wallet.Reserve`), and a safe
reserve/commit/release protocol. But the dedup predicates were stubs returning the no-match value, which
means: a redelivered `OrderFulfilled` would **double-credit**; a redelivered forge `Reserve` would create a
second hold; and there was **no guard against a `Commit` arriving after a TTL-driven `Release`** (the classic
"late commit after release" double-charge / resurrected-reservation bug). On a state-based GORM/Postgres
stack with at-least-once NATS JetStream delivery, idempotency cannot be a stub — it must be a database
constraint plus a real ledger lookup plus explicit terminal-state guards.

## Decision

Idempotency is realized as **DB unique constraint + ledger query + terminal-state guard**, never as an
in-memory stub:

- **Dedup key (Credit + Reserve)**: `unique(account_id, ref_no)` on the `credit_ledger` table. `Wallet.Credit`
  and `Wallet.Reserve` set `aggregate_spec.aggregates[Wallet].invariants += "unique(account_id, ref_no)"`.
  `seenRef(ref)` / `findByRef(ref)` are implemented as a **real indexed lookup** against the ledger (and the
  live reservation set), NOT `return false`/`return nil`. On a duplicate `ref_no` the operation is a **no-op
  that returns the prior fact** (the original event), so replays are exactly-once in effect.
- **Defense in depth**: even if the application-level lookup races, the `Save` tx hits the `unique(account_id,
  ref_no)` constraint and the duplicate insert rolls back (the repository surfaces it as a no-op, not an error
  to the caller). Application check is the fast path; the DB constraint is the truth.
- **Commit / Release idempotency**: keyed by `reservationId` + reservation **terminal state**. `Reservation`
  lifecycle is `held -> committed | released`; `committed` and `released` are **terminal**. `Commit(rid)` and
  `Release(rid)` are no-ops (return the prior fact) if the reservation is already in their own terminal state.
- **★ Terminal-state guard (late-commit-after-release)**: a new explicit invariant —
  `aggregate_spec.aggregates[Wallet].invariants += "a Commit on a reservation that is already 'released' is
  REJECTED (ErrResNotHeld), never silently re-charged"`. A TTL sweep that releases a stale hold puts the
  reservation in `released` (terminal); a `Commit` that arrives afterwards (slow forge finishing past TTL)
  must fail closed, NOT debit the wallet. Symmetrically a `Release` after `committed` is rejected.
- **Payout idempotency** (cross-ref ADR-009): keyed by `unique payout_no`; `Payout.request(payoutNo)` is a
  no-op returning the prior state; the on-chain `txHash` is the broadcast-level idempotency anchor.

confidence: 0.86 (mechanism is standard and L1-stack-native; exact unique-index column set and the TTL/commit
race window timing are tuning params for the implementation, asserted via the late-commit test in handoffs).

## Consequences

### Positive
- Replayed `OrderFulfilled` / `ForgeRequested` / payout webhooks are exactly-once in effect; no double-credit,
  no double-charge, no resurrected reservation.
- The DB unique constraint is a hard floor independent of code correctness; the ledger query gives a fast,
  prior-fact-returning happy path.
- The terminal-state guard kills the late-commit-after-release loss class explicitly, with a named test.

### Negative
- Every credit/reserve write carries a unique-index cost and a pre-write lookup (one extra indexed read).
- The repository must distinguish "duplicate -> no-op return prior" from "real conflict -> error"; this is
  added adapter logic (specified in `repository_wallet` invariants + handoffs).

## Alternatives Considered

| Alternative | Reject Reason |
|---|---|
| Keep the in-memory `seenRef/findByRef` stub | It is the bug: stubs returning false/nil give zero dedup; at-least-once delivery double-credits. Rejected outright (this ADR exists to remove the stub). |
| Application-level lookup only (no DB unique) | A race between two concurrent deliveries both pass the lookup then both insert -> double-credit. The DB unique constraint is required as the floor. |
| DB unique only (no terminal-state guard) | Stops duplicate `ref_no` rows but does NOT stop a late `Commit` after a TTL `Release` (different operation, same reservation). The terminal-state guard is a separate, necessary invariant. |
| Idempotency via dedup table with TTL eviction | Evicting dedup records reopens the replay window after eviction; ledger + reservation terminal state are the durable source of truth, no eviction needed. |

## References
- ubiquitous_language_glossary.terms (delta v3): RefNo (v1), ReservationId (v1), PayoutNo, terminal-state guard
- cross-ADR: ADR-002 (reserve/commit/release this hardens), ADR-004 (outbox + idempotent consumers), ADR-009 (payout idempotency), ADR-010 (amount mismatch quarantine), ADR-013 (forge TTL linkage that produces the late-commit race)
- relevant_standards: dykyi event-sourcing Projection idempotency (do_not_cite), Vernon Effective Aggregate Design terminal-state invariants (do_not_cite), at-least-once messaging dedup (do_not_cite)
- source L1: TECH_DESIGN.md §3.3 (reserve/commit/release), ARCHITECTURE.md §3 (NATS JetStream ack/retry = at-least-once)
- supersedes the stub helpers in design_doc.md §7 (`seenRef`/`findByRef`)
