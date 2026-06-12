# ADR-005 · Discovery BC: intent-driven recommendation (memory recall + WM rerank) over a browse-marketplace

**Status**: accepted
**Date**: 2026-06-09
**Source Spec**: a3 (bounded_context_spec) + a4 (aggregate_spec) · L2 DELTA over v1
**Decision ID**: ADR-005

> ADDITIVE delta. Does NOT change v1 ADR-001..004 or the 6 v1 BCs. Adds a **7th BC (Discovery)**.

## Context

The updated L1 (`ARCHITECTURE.md §0`, §5) reclassifies skill trading as **intent-driven recommendation, NOT a browse marketplace**: the station is single-user-as-customer, single-seller, AI-native. The locked OUT list still forbids a *browse market / catalog search / showcase / multi-seller* UI; what is now IN is "**意图推荐交易 + 直链购买**" — a buyer states an intent (NL or structured), the system recommends sellable skills with reasons, and the buyer file-purchases one (or, for a known skill, buys directly via a product/share link, bypassing recommendation).

The L1 also **fixes the recommendation engine**: *memory-system vector recall (initial screen) + World-Model (WM) intent→capability reasoning (precision rerank + rationale)*. The Memory System and WM are **external systems** (per MEMORY rules they are extra-protected, never coupled in-process). Discovery is therefore mainly an **orchestration + ranking** BC, not a from-scratch recommender, and must reach Memory/WM through an **anticorruption_layer** so its domain stays clean and the foreign models are quarantined.

## Decision

Introduce **Discovery BC** (supporting subdomain), the 7th service with its own db (`discovery_db`: `skill_index` + `recommendation_log`). `bounded_context_spec` delta:

- **Aggregates** (`diagrams/discovery_aggregates.mmd`): `SkillIndex` (root — one entry per published Skill, holds an opaque `EmbeddingRef` into Memory, status tracks publish), `Recommendation` (root + `RankedItem` children, immutable dated snapshot ordered by `RelevanceScore`), and `BuyerIntent` (root — captured demand, immutable once submitted). VOs: `RelevanceScore` (0..1), `EmbeddingRef`, `IntentText`, `IntentStructured`, `CandidateSkill`.
- **Engine = orchestration, lean v1** (`recommend()` pseudo-code in `design_doc_delta_v2.md §6`): `memory recall (top-K candidates)` THEN `WM rerank (RelevanceScore + reason)`; Discovery only *embeds → recalls → reranks → assembles → orders → explains*. It does **not** build its own ANN index, training loop, or feature store.
- **External systems behind ACL** (`context_map_v2.mmd`): Domain-layer ports `RecallPort` (→ Memory System) and `RerankPort` (→ WM); infra adapters translate foreign models into `CandidateSkill` / `RelevanceScore` VOs. **The Discovery domain never imports the memory or WM SDK** — `dependency_direction = Inside_to_outside_via_port`.
- **Events** (`domain_event_spec` delta, past-tense): `SkillPublished → SkillIndexed` (publish triggers indexing); `IntentSubmitted → RecommendationsGenerated`.
- **Two entry points**: intent recommendation (primary, through Discovery) and `DirectLinkPurchase` (known skill via product page/share link, bypasses Discovery and goes straight to the Commerce file-purchase saga of ADR-006).

confidence: 0.78 (orchestration shape is solid; exact recall-K / rerank weighting are tuning params deferred to runtime).

## Consequences

### Positive
- No "逛市场" surface to build/maintain: a single `recommend(intent)` endpoint + direct links cover trading; matches scope lock and single-seller reality.
- Reuses existing platform investments (Memory System recall, WM reasoning) instead of a bespoke recommender — lean, and keeps the heavy vector work in the Memory System ("不做大规模向量召回" per L1 §6 is honored — Discovery orchestrates, it does not host the recall index).
- ACL keeps Memory/WM swappable and quarantined; Discovery's invariants (ordering, reason-per-item, by-id refs) are testable without those externals.

### Negative
- Recommendation quality is bounded by Memory recall + WM reasoning; a cold index (few published skills) yields thin results. Mitigation: `SkillPublished → SkillIndexed` keeps the index warm; direct-link purchase always works.
- Two synchronous external hops (recall + rerank) add latency to `recommend()`. Mitigation: top-K kept small; results are an immutable snapshot that can be cached per intent.
- A 7th service is extra operational weight (accepted: L1 locks 7 services).

## Alternatives Considered

| Alternative | Reject Reason |
|---|---|
| **Browse marketplace / catalog search UI** (multi-seller showcase, facet search) | Scope-locked OUT (`ARCHITECTURE.md §0`): single-seller, AI-native, no "逛市场". Heavy UI + catalog infra for a single-user/single-seller station = over-engineering; a7 over_engineering_check would flag it. |
| **Pure pgvector recall in Discovery's own db** (no external memory, no WM) | Duplicates the Memory System's recall (L1 §6 says "不做大规模向量召回 — 那是记忆系统"); loses WM capability-reasoning rationale; rebuilds an embedding/index pipeline windborne deliberately does NOT own. |
| **Pure WM reasoning over all skills** (no recall pre-filter) | WM reasoning over the full skill set per intent does not scale and wastes reasoning budget; the memory recall initial-screen is what makes precision rerank tractable (recall narrows, WM ranks). |
| **Fold Discovery into Commerce** (no new BC) | Discovery has a genuinely distinct ubiquitous language (BuyerIntent/SkillIndex/Recommendation/RelevanceScore) and an external-ACL dependency cluster absent from Commerce; merging would pollute Commerce's order/product language. |

## References
- ubiquitous_language_glossary.terms (delta): BuyerIntent, SkillIndex, Recommendation, RelevanceScore, Discovery, DirectLinkPurchase, SkillPublished
- cross-ADR: ADR-006 (file purchase saga that a recommendation feeds), ADR-001 (BC-split method this extends to a 7th BC)
- relevant_standards: Evans Context Mapping (ACL for foreign-model external systems, do_not_cite), CQRS read-model (recommendation as a read projection, do_not_cite)
- source L1: ARCHITECTURE.md §0 (IN: 意图推荐 = 记忆召回+WM精排; OUT: 浏览市场), §5 (7 服务 · discovery), §6 (不做大规模向量召回)
- MEMORY rule: memory-system + world-model data are extra-protected externals → consumed via ACL, never in-process coupling.
