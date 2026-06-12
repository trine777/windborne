# ADR-007 · Drop video (tutorial + purchase) from scope — delegate to a 3rd-party full service

**Status**: accepted
**Date**: 2026-06-09
**Source Spec**: a1 (business_intent) + a3 (bounded_context_spec) · L2 DELTA over v1
**Decision ID**: ADR-007

> ADDITIVE delta: a SCOPE narrowing. It removes video as a windborne product/delivery concern. No new BC; it marks an explicit OUT boundary that the other delta ADRs (005/006) rely on.

## Context

The updated L1 (`ARCHITECTURE.md §0` OUT) moves **视频(教程 + 购买)** out of windborne entirely: "太复杂，借第三方完整服务，托管/流媒体/交付都出 windborne 范畴." Video hosting, transcoding, adaptive streaming, DRM, CDN and bandwidth are a deep vertical that does not fit a lean single-user station and shares almost nothing with the credits/payment/forge spine. The v1 glossary already hints at this tension (`Course.synonyms_used_in_wild` included 视频教程); this ADR resolves it by saying windborne does **not** model a video product or video delivery.

## Decision

- **No video Product kind, no video delivery, no video BC.** `Product.kind` stays `{credits_pack, course, subscription, file}` (file added by ADR-006); **video is explicitly NOT a kind** (Omega8 explicit omission, see `context_map_v2.mmd` outscope node).
- **Tutorial and purchasable video are delegated to a 3rd-party full service** that owns hosting / streaming / delivery end-to-end. windborne does not store, transcode, stream, or sign-URL video.
- A pre-existing `course` Entitlement remains a *content-access* grant abstraction, but its **payload delivery for video is external**: if a course's content is video, the bytes/stream live in the 3rd-party service; windborne at most records the grant, never the media pipeline. (Contrast ADR-006: *file* assets — skill artifacts — ARE delivered by windborne via signed URL, because they reuse the existing object store and need no streaming.)
- The context map (`context_map_v2.mmd`) shows Video as an out-of-scope node with **no windborne BC consuming or producing it**.

confidence: 0.90 (a clear scope decision; the only open question is whether a future `course` grant needs a thin link record to the 3rd-party, deferred).

## Consequences

### Positive
- Removes the single heaviest vertical (streaming/transcoding/DRM/CDN) from a lean station; keeps the spine focused on credits/payment/forge/file-assets.
- Sharpens the file-asset story (ADR-006): windborne delivers only what it already stores (skill artifacts via object store + signed URL), and offloads media.
- Prevents scope creep: any future "host video ourselves" must re-open `ARCHITECTURE.md §0` and supersede this ADR.

### Negative
- A 3rd-party dependency for video tutorials/purchases (vendor lock-in, separate billing/auth surface). Mitigation: if/when course content is video, integrate the 3rd party behind an ACL-style link record, not in-process.
- The `course` Entitlement's content-delivery path is now bimodal (file = windborne, video = external); this must be documented so implementers do not build a video pipeline by default.

## Alternatives Considered

| Alternative | Reject Reason |
|---|---|
| **Host & stream video inside windborne** (own a Video BC + object store + transcode + CDN) | Exactly the complexity L1 descoped ("太复杂"); streaming/DRM/CDN dwarf the rest of the station and don't share the credits/payment spine; over-engineering for a single-user MVP. |
| **Reuse the file-asset signed-URL path for video** (treat video as a big file) | Naive object-store download has no adaptive streaming, no DRM, poor seek/bandwidth behavior; a usable video product needs a streaming stack windborne deliberately won't own. |
| **Keep video "TBD / partially in"** (no decision) | Leaves an ambiguous scope edge that invites creep; Omega8 requires the omission be explicit. A clear OUT with a 3rd-party delegation is the honest boundary. |

## References
- ubiquitous_language_glossary.terms: Course, Subscription, Entitlement (v1); the delta glossary adds no video term (intentional)
- cross-ADR: ADR-006 (file assets ARE delivered by windborne — the deliberate contrast), ADR-005 (Discovery indexes skill file assets, not video)
- relevant_standards: Evans subdomain classification — video = generic vertical best bought, not built (do_not_cite)
- source L1: ARCHITECTURE.md §0 (OUT: 视频(教程+购买) 借第三方完整服务, 出范畴), §5 (视频: 借第三方完整服务, 出范畴)
