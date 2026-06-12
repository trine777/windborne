# ADR-006 · Skill-as-sellable-asset: file purchase = sell a forged Skill (shared object store + signed URL)

**Status**: accepted
**Date**: 2026-06-09
**Source Spec**: a4 (aggregate_spec) + a6 (domain_event_spec) · L2 DELTA over v1
**Decision ID**: ADR-006

> ADDITIVE delta. v1 aggregates (Product/Order/Entitlement/Skill) gain new fields + events; existing v1 invariants are preserved.

## Context

The updated L1 (`ARCHITECTURE.md §0` IN) adds **文件购买 = 卖 nailforge 锻造出的 Skill**: the same `Skill` produced by a `ForgeJob` (v1 Forge BC) can be **dual-monetized** — self-use (按次扣 credits, v1) AND sale (one-time buy-out → a perpetual download right). The L1 explicitly says delivery is "复用对象存储 + 签名 URL 交付(折进 entitlement BC)" and reuses **the same object store** that already holds `Skill.artifactRef` — *zero extra storage*. Video purchase, by contrast, is OUT (ADR-007).

This requires: a way for a Skill to become sellable, a `file` product kind, an `asset` entitlement kind, and a download-issuance path — all additive on the v1 recharge/fulfilment saga.

## Decision

`aggregate_spec` + `domain_event_spec` delta (`diagrams/discovery_aggregates.mmd`, `diagrams/trade_flow.mmd`):

- **Forge → Commerce mapping (new)**: `Skill` (Forge BC) gains `publish(Money) → SkillPublished{skillId, assetRef, manifest, price}`. INV: `publish()` requires `artifactRef` present (a DONE forge output); the published `assetRef == artifactRef` (the SAME object-store blob). Commerce consumes `SkillPublished` and builds `Product.fromSkill()` with `kind=file`, `assetRef` = skill artifact (by-id ref; Commerce does not own the blob).
- **Commerce**: `Product.kind += file`. INV: `kind=file ⇒ assetRef present`.
- **Entitlement**: `Entitlement.kind += asset`. INV: `kind=asset ⇒ perpetual download right (no expiry)`, `ref = assetRef`; `grant` idempotent per `(accountId, assetRef)`. New event `AssetGranted{accountId, assetRef}`.
- **Delivery folded into Entitlement application layer**: `issueDownload(accountId, assetRef)` → verify the buyer holds an active `asset` entitlement → sign a **time-limited URL** (ttl ≈ 10m) from the **shared object store** → emit `AssetAccessIssued{accountId, assetRef, expiresAt}` (an access audit fact, NOT a re-grant; entitlement stays perpetual).
- **Purchase saga** (additive over v1, same outbox/NATS transport): `OrderPlaced(kind=file) → PaymentSettled → OrderFulfilled(kind=file) → AssetGranted → (on download) AssetAccessIssued`.

confidence: 0.80.

## Consequences

### Positive
- Zero extra storage: file delivery reuses `Forge.artifactRef`'s object store; the asset blob is the artifact already produced — no copy, no second bucket.
- Maximal reuse of v1: the file-purchase saga is the v1 recharge/fulfilment saga with `kind=file`; only the fulfilment fan-out target (Entitlement asset grant) and the lazy download step are new.
- Signed-URL + verify-entitlement keeps the blob private and the download auditable (`AssetAccessIssued`), without streaming infra (that complexity is exactly what video pushes to a 3rd party — ADR-007).

### Negative
- `assetRef` is shared across BCs (Forge owns the blob, Commerce/Entitlement reference it by-id): retiring/replacing a published Skill must not break outstanding asset entitlements — handled by the deprecation/dual-publish rule in `ddd_contract_delta.yaml`.
- A perpetual asset right means the buyer keeps access even if the seller unpublishes; this is intentional (买断), but must be stated in the contract so unpublish does not revoke granted assets.
- Idempotency surface grows: `AssetGranted` (per accountId+assetRef) and `AssetAccessIssued` (per access) both need dedup keys.

## Alternatives Considered

| Alternative | Reject Reason |
|---|---|
| **Separate "Asset/Marketplace" BC** owning its own blob store | Duplicates the object store and the Skill artifact; L1 mandates reuse of `Forge.artifactRef` + folding delivery into Entitlement ("零额外"). A new BC here is over-engineering. |
| **Deliver the artifact bytes inline through the API** (no signed URL) | Streams large blobs through the app tier, no caching/CDN, couples download throughput to the service; signed-URL offloads delivery to the object store and keeps the blob private. |
| **Make Skill a Product directly** (no publish step) | Not every forged Skill is for sale (self-use only is the default); an explicit `publish()` gate + `SkillPublished` event keeps the sale opt-in and gives Discovery a clean indexing trigger (ADR-005). |
| **Expiring/leased asset access** (subscription-style) | L1 says file purchase = 一次性买断 → 永久下载; a leased model contradicts the buy-out semantics and reintroduces renewal complexity that scope-lock removed. |

## References
- ubiquitous_language_glossary.terms (delta): Asset, SkillPublished, AssetGranted, AssetAccessIssued; (v1) Skill, Product, Order, Entitlement, Fulfilment
- cross-ADR: ADR-005 (Discovery recommends these file products), ADR-004 (events/outbox transport reused), ADR-002 (state-based aggregate + idempotent grant pattern reused)
- relevant_standards: Evans aggregate by-id references (do_not_cite), object-store pre-signed URL pattern (do_not_cite)
- source L1: ARCHITECTURE.md §0 (IN: 文件购买 = 卖 Skill, 复用对象存储+签名 URL, 折进 entitlement BC; 同一 Skill 两种变现)
