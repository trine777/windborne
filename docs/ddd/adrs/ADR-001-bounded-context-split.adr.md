# ADR-001 · Split windborne into 6 bounded contexts (Account+Wallet / Commerce / Payment / Entitlement / Forge / Gateway)

**Status**: accepted
**Date**: 2026-06-09
**Source Spec**: a3 (bounded_context_spec)
**Decision ID**: ADR-001

## Context

From the locked L1 (`ARCHITECTURE.md §0`, `TECH_DESIGN.md §2`): windborne is a **lean single-user** station — one person = one Account, **no tenant/team/RBAC**, **pure pay-per-count** credits (no plan tiers). Billing collapses three products (SaaS-by-count / course / subscription) into one Entitlement abstraction, and two payment rails (WeChat V免签 + USDT BTCPay) into one Provider plugin. The L1 already fixes **6 services**: gateway, account (incl. wallet), commerce, payment, entitlement, nailforge. The ubiquitous language (`glossary.md`) shows distinct vocabularies per area (Wallet/Credits/Reservation vs Order/Product vs PaymentIntent/AmountLock vs Entitlement/Course vs ForgeJob/Skill).

## Decision

Adopt **6 bounded contexts** = the 6 services, with subdomain classification and Evans 7+1 mappings recorded in `bounded_context_spec` / `diagrams/context_map.mmd`:

- **Account BC** (core) — two subdomains: *Identity* (Account/Identity/Credential) and *Wallet* (core: credits/ledger/reservations). Wallet is kept **inside the account service/db** per L1 (strong tx coupling with the account) but modeled as a **separate aggregate** with its own repository.
- **Commerce BC** (supporting) — Product + Order.
- **Payment BC** (core) — PaymentIntent + AmountLock; amount-matching + webhook verification.
- **Entitlement BC** (supporting) — Entitlement (course/subscription).
- **Forge BC** (core) — ForgeJob + Skill (nailforge thick-shell pipeline).
- **Gateway BC** (generic) — stateless JWT/routing, no aggregates.

Mapping patterns (`context_map.relationships`): Gateway→all = **published_language** (REST+JWT); Forge→Wallet and Commerce→Payment = **customer_supplier** (sync); Payment→Commerce and Commerce→Wallet/Entitlement = **published_language async** (NATS); Payment→external providers = **anticorruption_layer** (Provider adapters translate V免签 md5 / BTCPay HMAC dirty models). `layer_architecture.style = hexagonal_ports_adapters`, Domain layer zero framework deps.

confidence: 0.85.

## Consequences

### Positive
- New product = new event consumer; new payment rail = new Provider adapter; core untouched (the L1 "spine").
- Domain stays clean: external provider quirks are quarantined behind ACL ports.
- Each BC owns its Postgres db; no cross-db FK/join; saga + events give cross-BC consistency.

### Negative
- Wallet-as-separate-aggregate-inside-account-service requires discipline: it must not be written in the same tx as Account; enforced by separate repositories.
- 6 services is operationally heavier than a modular monolith for a single-user MVP (accepted: L1 explicitly locks 6 services and k8s-readiness).

## Alternatives Considered

| Alternative | Reject Reason |
|---|---|
| Single bounded context (modular monolith) | Conflates 5 distinct ubiquitous languages; violates L1's locked 6-service split and event-decoupled spine; payment/forge concurrency concerns would leak everywhere. |
| Split Wallet into its own `wallet-svc` BC now | L1 keeps wallet in account for strong tx coupling and lists wallet-svc only as a *future* fallback ("量大再拆"); premature split = over-engineering for single user. |
| Make Gateway a core domain BC | Gateway is generic (auth/routing); it holds no aggregates and no business invariants → classified generic, not core. |

## References
- ubiquitous_language_glossary.terms: Account, Wallet, Credits, Order, PaymentIntent, AmountLock, Entitlement, ForgeJob, Skill, Provider
- relevant_standards: Evans Blue Book Ch.2 (Ubiquitous Language, do_not_cite), Evans Context Mapping 7+1 (do_not_cite), Vernon Red Book Ch.2 Subdomains (do_not_cite)
- source L1: ARCHITECTURE.md §0/§2/§5, TECH_DESIGN.md §2
