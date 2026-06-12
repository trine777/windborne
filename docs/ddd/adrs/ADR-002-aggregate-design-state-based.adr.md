# ADR-002 · State-based aggregates with explicit invariants; two-phase wallet via reserve/commit/release

**Status**: accepted
**Date**: 2026-06-09
**Source Spec**: a4 (aggregate_spec)
**Decision ID**: ADR-002

## Context

The hard part of windborne is **complex_rules** (per a1 intake): wallet reserve/commit/release, idempotent fulfilment saga, payment amount-matching, and a forge state machine. These demand protected invariants, but the L1 stack is **GORM + Postgres state tables** (`wallets`, `orders`, `payment_intents`, `forge_jobs`, ...), not an event store. The team is a single founder (over-engineering must be avoided per Omega over_engineering_check).

## Decision

Set `aggregate_spec.aggregate_design_strategy = state_based` (NOT event_sourced), `repository_style = collection_oriented`, `cross_aggregate_consistency = eventually_consistent_via_events`, `reference_strategy = by_id_only`, `transaction_protocol = one_aggregate_per_transaction`. Seven aggregates, each ≤ ~3 entities (size_metric within budget):

- **Wallet** (`aggregate_spec.aggregates[Wallet]`): root Wallet + child Reservation + child CreditLedgerEntry. Invariants: `balance>=0`, `reserved<=balance`, reservation lifecycle `held→committed|released`, `refNo` idempotent, `commit` decrements both balance and reserved. **Reserve/commit/release** is the two-phase protocol that prevents charging for failed forges (L1 §3.3).
- **Account**: root Account + Identity + Credential; invariant `unique(provider, providerUid)`.
- **Order**: paid-once idempotent, status machine created→paid→fulfilled, frozen ProductSnapshot.
- **PaymentIntent**: settle-once, amount-match, sig-verified, child AmountLock (unique among pending).
- **Entitlement**: active/expiry per validity Period, grant idempotent per (accountId, ref).
- **ForgeJob**: status machine pending→forging→done|failed|rejected, child Skill, one reservation per job.
- **Product**: kind ∈ {credits_pack, course, subscription} with kind-specific grant invariant.

Omega4 cancel-pair: every invariant-violating tx rolls back; the forge saga's compensating action is `wallet.release` on failure/timeout (see `diagrams/event_flow.mmd` SAGA 2). Cross-aggregate writes (e.g. Forge→Wallet) are **separate transactions** coordinated by sync ports + events, never one big tx.

confidence: 0.82.

## Consequences

### Positive
- Matches the locked GORM/Postgres stack with no event-store infrastructure burden.
- Invariants live in aggregate behavior methods, not scattered in services → guards against anemic model.
- by-id-only + one-aggregate-per-tx makes the database-per-service boundary natural.

### Negative
- No free audit timeline / temporal replay that event sourcing would give; mitigated by CreditLedgerEntry (wallet) and forge_steps (forge) append logs + emitted domain events via outbox.
- Eventual consistency means a brief window where Order=paid but Wallet not yet credited; acceptable (idempotent, JetStream durable retry).

## Alternatives Considered

| Alternative | Reject Reason |
|---|---|
| event_sourced (full ES) for Wallet/Payment | Requires event store + projections + snapshotting; over-engineering for single-user MVP on a GORM/Postgres stack; a7 over_engineering_check would flag it. |
| Single-shot `debit` instead of reserve/commit/release | Charges credits even when a forge fails ("白扣"); L1 §3.3 explicitly rejects this. |
| two_phase_commit across BCs for fulfilment | Distributed XA is brittle and contra the database-per-service + saga decision in L1 §1/§5. |

## References
- ubiquitous_language_glossary.terms: Wallet, Credits, Reservation, Reserve/Commit/Release, RefNo, Order, PaymentIntent, AmountLock, ForgeJob, Entitlement
- relevant_standards: dykyi create-aggregate (Root + Invariant + Size + 5 anti-patterns, do_not_cite), Vernon Effective Aggregate Design (do_not_cite)
- source L1: TECH_DESIGN.md §3.3, §5; ENGINEERING_LOGIC.md §1.1
