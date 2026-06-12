# ADR-004 · Past-tense immutable domain events over NATS JetStream + outbox pattern

**Status**: accepted
**Date**: 2026-06-09
**Source Spec**: a6 (domain_event_spec)
**Decision ID**: ADR-004

## Context

The L1 spine (`ARCHITECTURE.md §2`, `TECH_DESIGN.md §5`) decouples payment from fulfilment with events: `payment.settled → order.fulfilled → N consumers`, on **NATS JetStream** (durable, ack/retry), with **idempotency as the floor** (at-least-once delivery → effectively-once via `order_no`/`ref_no`). The forge saga (`ENGINEERING_LOGIC.md §3.2`) and recharge saga (§3.1) are the two critical workflows. State-based aggregates (ADR-002) mean events must be reliably published *after* the aggregate's own commit — the classic dual-write problem.

## Decision

`domain_event_spec` —

- **Events are past-tense, immutable facts** with full payload (apply without re-reading db) and `EventMetadata{event_id, occurred_at, causation_id, correlation_id, version}`. The 16 events: `AccountRegistered, IdentityLinked, OrderPlaced, PaymentIntentCreated, PaymentSettled, OrderFulfilled, WalletCredited, CreditsReserved, CreditsCommitted, CreditsReleased, CourseGranted, SubscriptionGranted, ForgeRequested, ForgeCompleted, ForgeFailed, SkillForged`. No business logic inside events.
- `domain_event_protocol = message_bus_async (NATS JetStream) + outbox_pattern`. Each service writes the event to an **outbox table in the same local tx** as the aggregate save; a relay publishes to JetStream and marks sent. This makes "save aggregate" and "emit event" atomic without XA.
- `repository_contract.interface_location = "Domain layer (NOT Infrastructure)"`, implementation in Infrastructure (GORM adapters). After `Save`, the repo releases `aggregate.uncommittedEvents` to the outbox.
- `event_dispatch_flow`: `stream_per_aggregate_ordered`, projections/consumers `idempotency = required` (keyed by event_id / ref_no / order_no).
- correlation_id threads a whole saga (e.g. one orderNo); causation_id links each event to the command/event that caused it.

confidence: 0.82.

## Consequences

### Positive
- No lost events on crash between db-commit and broker-publish (outbox = transactional guarantee on the locked stack).
- Past-tense + full payload + metadata makes consumers replay-safe and auditable, recovering much of what we gave up by not event-sourcing (ADR-002).
- New product/notification = new idempotent consumer; payment & account untouched.

### Negative
- Outbox relay is extra moving parts (a poller/CDC per service) and adds publish latency.
- Ordering is only per-aggregate-stream; cross-aggregate global ordering is not guaranteed (acceptable — sagas are idempotent and correlation-keyed).

## Alternatives Considered

| Alternative | Reject Reason |
|---|---|
| Publish to NATS directly inside the handler (no outbox) | Dual-write: a crash after db-commit but before publish silently loses the event; breaks the "idempotency is the floor" guarantee only if events actually arrive. |
| event_sourced_store as the event transport | Pulls in full ES infra rejected in ADR-002; over-engineering for single-user. |
| in_process_dispatch only | Cannot cross service/db boundaries; the whole point is decoupling payment from fulfilment across BCs. |

## References
- ubiquitous_language_glossary.terms: DomainEvent, PaymentIntent, Order, Wallet, Reservation, ForgeJob, Entitlement, RefNo, OrderNo
- relevant_standards: dykyi event-sourcing (EventMetadata + past-tense + immutable + idempotent projection, do_not_cite), dykyi cqrs (CommandHandler dispatch after save, do_not_cite), Outbox/Transactional Messaging pattern (do_not_cite)
- source L1: ARCHITECTURE.md §2, TECH_DESIGN.md §5, ENGINEERING_LOGIC.md §3.1/§3.2
