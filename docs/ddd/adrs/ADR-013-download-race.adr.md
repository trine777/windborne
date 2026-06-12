# ADR-013 · Download race: paid-but-not-yet-granted returns 202 pending, distinct from never-purchased 403

**Status**: accepted
**Date**: 2026-06-09
**Source Spec**: a4 (aggregate_spec) + a6 (domain_event_spec) · L2 gap-fix v3
**Decision ID**: ADR-013

> ADDITIVE gap-fix. Closes GAP-X: in v2 `issueDownload` returned **403** when there was no active asset
> entitlement — but on the eventually-consistent file-purchase saga there is a window where the order is
> **paid** yet `AssetGranted` has not been consumed yet. v2 conflated that transient window with
> "never purchased", so a paying buyer could see a wrong 403.

## Context

The v2 file-purchase saga is `OrderPlaced(file) -> PaymentSettled -> OrderFulfilled -> AssetGranted`, all
eventually consistent over NATS JetStream. A buyer who just paid may hit `GET /v1/assets/{ref}/download`
**before** the Entitlement service has consumed `OrderFulfilled` and emitted `AssetGranted`. v2's
`issueDownload` only checked "is there an active asset entitlement?" and returned 403 otherwise — which is
correct for "never purchased" but **wrong** for "paid, grant in flight".

## Decision

**Distinguish the transient window with 202 pending; keep 403 only for genuinely-unentitled.** Choose the
**read-side disambiguation** option (not synchronous grant-at-fulfill):

- `issueDownload(accountId, assetRef)` resolves to one of three outcomes:
  - **active asset entitlement exists** -> sign URL + `AssetAccessIssued` (v2 happy path, unchanged).
  - **no entitlement, but a paid/settled file Order for this `(accountId, assetRef)` exists and grant is in
    flight** -> **202 Accepted `pending`** with a `Retry-After` hint. The client retries; the grant lands
    shortly and the next call signs the URL.
  - **no entitlement and no paid order** -> **403** (genuinely never purchased) — unchanged.
- The disambiguation reads the Order/payment state (a paid file Order whose `AssetGranted` has not yet been
  observed) to tell "in flight" from "never bought". This is a read-model check folded into the Entitlement
  app layer; the perpetual-asset invariant and idempotency (ADR-008) are untouched.
- Rejected the alternative of synchronous grant-at-fulfill (see below) to avoid coupling fulfilment latency
  into the payment-settle path; the eventual-consistency transport (ADR-004) is preserved.

confidence: 0.80 (the 202-vs-403 split is the right semantics; the exact read-model source for "paid order
in flight" and the `Retry-After` value are tuning params asserted via the download-race test).

## Consequences

### Positive
- A paying buyer never sees a misleading 403 during the normal sub-second grant window; they get 202 + retry
  and succeed once the grant lands.
- 403 now means exactly "not entitled and no paid order", which is honest and auditable.
- Keeps the eventual-consistency saga (no synchronous grant coupling into settle).

### Negative
- `issueDownload` must read a little Order/payment state to disambiguate (a cross-aggregate read on the app
  layer, by-id only, no entity coupling).
- A client that does not honor 202/Retry-After will need one extra poll; mitigated by a short retry hint.

## Alternatives Considered

| Alternative | Reject Reason |
|---|---|
| Keep v2 behavior (403 for the in-flight window too) | The reported bug: a paying buyer sees 403 during the normal grant window and thinks the purchase failed. |
| Synchronous grant at fulfilment (grant inside the settle/fulfill tx) | Couples fulfilment latency and a cross-BC write into the payment-settle path, contradicting the eventual-consistency + one-aggregate-per-tx decisions (ADR-002/004); a transient broker hiccup would then stall settlement. |
| Always 202 then poll (never sign on first call) | Penalizes the common already-entitled case (perpetual asset, repeat download) with an unnecessary round-trip. The three-way split serves the fast path directly. |
| Long-poll / block until grant lands | Holds a request open on an eventually-consistent dependency; 202 + client retry is simpler and avoids server-side blocking. |

## References
- ubiquitous_language_glossary.terms (delta v3): DownloadPending, AssetGranted (v2), AssetAccessIssued (v2)
- cross-ADR: ADR-006 (Skill-as-asset + issueDownload it fixes), ADR-004 (eventual consistency this preserves), ADR-008 (idempotent grant by (accountId, assetRef))
- relevant_standards: 202 Accepted for async-not-ready resources (do_not_cite), read-model disambiguation of in-flight saga state (do_not_cite)
- source L1: ARCHITECTURE.md §0 (file purchase = perpetual asset/download), §2 (履约 事件 saga)
- design_doc_delta_v2.md §5 Phase 3 (download), diagrams/trade_flow.mmd Phase 3
