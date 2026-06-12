# ADR-012 · Rerank degradation: fail-closed RerankError, self-consistent with reason-per-item invariant

**Status**: accepted
**Date**: 2026-06-09
**Source Spec**: a4 (aggregate_spec) + a6 (domain_event_spec) · L2 gap-fix v3
**Decision ID**: ADR-012

> ADDITIVE gap-fix. Closes GAP-W: v2 defined `RecallError`/`RerankError` as quarantined domain errors but did
> NOT define a **degradation policy** when the WM rerank fails — and a naive "fall back to recall-only" would
> violate the v2 MAJOR invariant "every RankedItem carries a reason (WM rationale) — no opaque ranking".

## Context

In `design_doc_delta_v2.md §6`, `recommend()` calls `RerankPort` (WM) after `RecallPort` (Memory). v2
quarantines a WM error as `RerankError` but returns it raw with no policy. The hard constraint is the
Discovery MAJOR invariant (v2 / ADR-005 / `ddd_contract_delta.new_aggregate_invariant_policy`): a
`Recommendation` must order by `RelevanceScore` AND **every item must carry a reason**. If WM is down, there
are no WM reasons — so silently returning recall-only items would **violate the reason-per-item invariant**
(opaque ranking). The degradation policy must be self-consistent with that invariant.

## Decision

**Fail-closed primary, with an explicit honest fallback that does not lie about reasons:**

- **Primary: fail-closed.** On `RerankError`, `recommend()` does **not** return a reasonless ranking. It
  returns a domain outcome **`RecommendationUnavailable{intentId, cause=rerank_error}`** (an empty/unavailable
  Recommendation), surfaced to the buyer as "recommendation temporarily unavailable, try again or use a direct
  link". `IntentSubmitted` is still recorded; **DirectLinkPurchase always works** (it never touches Discovery).
  This keeps the reason-per-item invariant intact: we emit no ranked items rather than reasonless ones.
- **Optional fallback (explicitly labeled, invariant-safe): recall-only "unranked".** If a degraded result is
  preferred over none, Discovery MAY return recall candidates with an explicit
  **`unranked=true`** flag and **no per-item reason field populated** — but only as a **distinct shape
  (`UnrankedCandidates`), NOT a `Recommendation`**. Because it is not a `Recommendation`, it does not violate
  the reason-per-item invariant (which binds `Recommendation` only). The UI must render it as "closest matches
  (not yet reasoned)". This keeps the type system honest: a `Recommendation` always has reasons; an unranked
  fallback is a different, clearly-labeled object.
- **Recall failure** (`RecallError`): same fail-closed shape — `RecommendationUnavailable{cause=recall_error}`;
  with no candidates there is nothing to rerank, and direct-link still works.

confidence: 0.79 (fail-closed is the safe default that preserves the invariant; whether to ship the optional
unranked fallback is a product call, but its type-separation keeps it invariant-safe either way).

## Consequences

### Positive
- The reason-per-item MAJOR invariant is never violated: a `Recommendation` always has WM reasons; degraded
  output, if any, is a separate `UnrankedCandidates` type that makes its lack-of-reasons explicit.
- WM/Memory outages never hard-fail the buyer's path: DirectLinkPurchase is always available.

### Negative
- Fail-closed means a WM outage yields no recommendations (only direct links) unless the optional unranked
  fallback is enabled; this is an availability/quality tradeoff accepted to protect the no-opaque-ranking rule.
- Two result shapes (`Recommendation` vs `UnrankedCandidates`) is slightly more surface for the UI to handle.

## Alternatives Considered

| Alternative | Reject Reason |
|---|---|
| Silent recall-only fallback returned AS a `Recommendation` | Violates the reason-per-item MAJOR invariant (opaque ranking with fabricated/absent reasons); the exact failure this ADR prevents. |
| Hard 500 on any WM error | Breaks the buyer path entirely even though DirectLinkPurchase could still serve them; fail-closed-with-direct-link is strictly better availability. |
| Fabricate generic reasons ("relevant to your intent") when WM is down | Dishonest (a7 forbids fake rationale); pretends WM reasoned when it did not. Rejected. |
| Cache last good WM reasons and serve stale | Stale reasons may not match the current intent (reasons are intent-specific); risks misleading rationale. The unranked fallback is more honest. |

## References
- ubiquitous_language_glossary.terms (delta v3): RecommendationUnavailable, UnrankedCandidates, RerankError (v2), RecallError (v2)
- cross-ADR: ADR-005 (Discovery + reason-per-item MAJOR invariant this protects), ADR-008 (idempotent IntentSubmitted)
- relevant_standards: graceful degradation with invariant preservation (do_not_cite), fail-closed security/quality default (do_not_cite)
- source L1: ARCHITECTURE.md §0 (意图推荐 = 记忆召回 + WM 精排; 直链购买 always available), §6 (不做大规模向量召回)
- design_doc_delta_v2.md §6 (recommend() orchestration), ddd_contract_delta.new_aggregate_invariant_policy (reason-per-item MAJOR)
