# ADR-003 · Money/Credits/Period and friends as immutable Value Objects; uuid_v7 entity ids

**Status**: accepted
**Date**: 2026-06-09
**Source Spec**: a5 (entity_vo_spec)
**Decision ID**: ADR-003

## Context

windborne mixes two count-like concepts that must not be confused: **Money** (fiat/USDT amounts, V免签 needs 2-decimal formatting or signatures break) and **Credits** (prepaid usage count). The L1 also has subscription validity windows, on-chain addresses, and provider correlation handles. These are descriptive concepts without lifecycle identity — classic Value Objects. Entities (Account/Order/PaymentIntent/ForgeJob/Entitlement) need ids that are unique, time-sortable, and safe to generate in a distributed (per-service-db) setup.

## Decision

`entity_vo_spec` —

**Value Objects** (immutable, `equals`-by-value, validation in constructor, NO setters):
`Money{amount, currency∈{CNY,USDT}}` (ctor: 2 decimals), `Credits{value:int>=0}`, `AccountId/OrderNo/IntentId/...` id-wrappers, `ProviderRef`, `ChainAddress{value, chain}` (ctor: TRON `T..` / EVM `0x..` valid), `Period{from,to}` (ctor: from<=to, `contains(now)`), `SkillManifest`, `ForgeSpec`, `RefNo`. Each ships a value-equality method and constructs only through a validating factory.

**Entities** use semantic behavior methods, never public setters (e.g. `order.markPaid()` not `order.setStatus("paid")`, `wallet.reserve()` not `wallet.setReserved()`), `entity_id_strategy = uuid_v7` for all roots.

**Domain services** (stateless, cross-entity): `AmountAllocator` (assigns the unique fiat tail for V免签 across pending PaymentIntents), `SignatureVerifier` (md5 / HMAC-SHA256). Single-entity logic stays on the entity, not a service.

confidence: 0.8.

## Consequences

### Positive
- Money vs Credits can never be accidentally added/compared (different types, different equals) — kills a whole bug class.
- uuid_v7 is time-ordered → good index locality in Postgres, generatable per-service without coordination (Pi3 distributed verifier satisfied).
- Constructor validation means an invalid Money/Period/ChainAddress can never exist in the domain.

### Negative
- More small types and mapping code between VO and GORM columns (boilerplate); accepted for safety.
- uuid_v7 support is newer than uuid_v4; needs a maintained Go lib (mitigated: widely available by 2026).

## Alternatives Considered

| Alternative | Reject Reason |
|---|---|
| Represent money/credits as raw int/decimal primitives | "Primitive obsession": loses currency, loses 2-decimal V免签 guarantee, allows Money+Credits mixups. |
| uuid_v4 for ids | Random ordering → index fragmentation; loses the free time-sort uuid_v7 gives for paging jobs/orders. |
| db_sequence ids | Couples id generation to a single db; breaks the database-per-service + distributed generation goal (Pi3). |

## References
- ubiquitous_language_glossary.terms: Money, Credits, Period, ChainAddress, ProviderRef, OrderNo, AccountId, SkillManifest, ForgeSpec, RefNo
- relevant_standards: diangogav ddd-implementation (VO equals + Entity semantic method, do_not_cite), Evans Blue Book Ch.5 (Entities/Value Objects, do_not_cite)
- source L1: TECH_DESIGN.md §4.1 (decimal/sign), §6 (decimal money / bigint credits)
