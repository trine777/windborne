---
# a2 distill_ubiquitous_language · L2 DELTA · output · medium=markdown_dl
# ADDITIVE over glossary/glossary.md (v1, 30 terms). This file adds 10 delta terms.
# v1 terms are UNCHANGED; do not re-read them as superseded.
artifact: ubiquitous_language_glossary_delta
family: ddd_design_forge
session: windborne
envelope:
  producer: claude-opus-4-8
  produced_at: "2026-06-09T00:00:00Z"
  expires_at: "2027-06-09T00:00:00Z"
  recheck_at: "2026-12-09T00:00:00Z"
  source_kind: design_synthesis
  audience: [business_expert_glossary_signer, domain_architect, backend_engineer_implementing_ddd, tech_lead_reviewing_aggregate]
  confidence: 0.78
scope_meta:
  base_glossary: "glossary/glossary.md (30 v1 terms)"
  delta_terms: 10
  total_terms_after_delta: 40
  expert_signed_terms: 0   # ★ still single founder; delta core terms tagged do_not_cite, NOT falsely expert_signed
  drift_risk_terms_delta: 2   # Recommendation, Asset (>=3 synonyms in the wild)
relevant_standards:
  - { name: "Evans Context Mapping (ACL for external systems)", source_kind: llm_inference, do_not_cite: true }
  - { name: "Vernon Red Book Ch.13 Integrating Bounded Contexts", source_kind: llm_inference, do_not_cite: true }
note: >
  Pi3 — single founder = no external business-expert signer. Delta core-domain terms are tagged
  source_kind=user_testimony (cite=do_not_cite, drawn from the updated locked L1 ARCHITECTURE.md §0/§5),
  NOT falsely marked expert_signed. drift_risk delta terms list aliases_forbidden to fight drift.
---

# Windborne · Ubiquitous Language Glossary — L2 DELTA (10 new terms)

Definition list (additive over the 30 v1 terms). Each term: **definition** · context (BC) · synonyms_used_in_wild · aliases_forbidden · source_kind · confidence.

## Discovery BC (supporting · DELTA)

BuyerIntent
: A captured demand from the buyer — natural-language (`IntentText`) and/or structured (`IntentStructured`) — describing what capability they want. Immutable once submitted; it is the input to recommendation. This is *intent-driven trading*, not catalog browsing.
: **context** Discovery · **synonyms_used_in_wild** 需求, 意图, query, request, ask · **aliases_forbidden** SearchQuery (this is intent, NOT a catalog/keyword search — scope-locked OUT 浏览市场), Cart · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.8

SkillIndex
: The Discovery-BC aggregate holding one entry per **published** Skill, carrying an opaque `EmbeddingRef` into the external Memory System (not a stored vector) and a status that tracks publication. Refreshed by `SkillPublished → SkillIndexed`. It is an index *handle*, not a recall engine.
: **context** Discovery · **synonyms_used_in_wild** 索引, skill catalog (internal), embedding index · **aliases_forbidden** VectorDB (the vectors live in the Memory System, not here), Marketplace catalog (no browse market — scope-locked) · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.78

Recommendation
: An immutable, dated result of `recommend(intent)`: an ordered list of `RankedItem`s (skillId + `RelevanceScore` + reason), produced by memory recall then WM rerank. Ordered by score descending; every item carries a WM rationale (no opaque ranking).
: **context** Discovery · **synonyms_used_in_wild** 推荐, 推荐结果, suggestions, ranking, results (DRIFT, >=3) · **aliases_forbidden** SearchResult (not a search — it is intent reasoning), Ad/Sponsored (no paid placement) · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.78

RelevanceScore
: An immutable value object in [0.0, 1.0] expressing how well a candidate skill fits a `BuyerIntent`. A composite of memory recall similarity (initial screen) and WM capability-fit (precision), carried alongside a human-readable reason.
: **context** Discovery · **synonyms_used_in_wild** 相关度, 匹配度, score, fit · **aliases_forbidden** Rating (not a user star-rating), Price (relevance ≠ price) · **source_kind** llm_inference · **confidence** 0.72

Discovery
: The 7th bounded context / service: it ORCHESTRATES intent-driven skill trading (embed → recall → rerank → assemble → explain) by composing the external Memory System (recall) and World-Model (rerank) through ACL ports. It is a ranking/orchestration BC, NOT a from-scratch recommender and NOT a browse marketplace.
: **context** Discovery · **synonyms_used_in_wild** 发现, 推荐服务, discovery-svc · **aliases_forbidden** Marketplace / Catalog / Storefront (no browse market — scope-locked OUT), Search engine · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.8

DirectLinkPurchase
: The secondary trading entry: a buyer who already knows the skill buys it directly via a product page or share link, **bypassing** Discovery's recommendation, and goes straight to the Commerce file-purchase saga. Complements intent recommendation (the primary entry).
: **context** Discovery / Commerce · **synonyms_used_in_wild** 直链购买, 分享链购买, direct buy, deep-link buy · **aliases_forbidden** Browse purchase (there is no browse market to purchase from) · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.8

## Commerce / Entitlement / Forge BC (DELTA — file purchase / asset)

Asset
: A sellable downloadable artifact = a forged **Skill** sold as a file (one-time buy-out → perpetual download right). Same blob as `Forge.Skill.artifactRef` (shared object store, zero extra storage). Surfaced as `Product.kind=file` and `Entitlement.kind=asset`.
: **context** Commerce / Entitlement (artifact owned by Forge) · **synonyms_used_in_wild** 资产, 文件, downloadable, 制品, artifact (DRIFT, >=3) · **aliases_forbidden** Course (a course is content-access, possibly external video — ADR-007; an asset is a downloadable file), Video (out of scope), Skill (a Skill is the forge entity; the Asset is the *sold file view* of it) · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.78

SkillPublished
: The past-tense domain event emitted by Forge when `Skill.publish(price)` makes a forged skill sellable: `{skillId, assetRef, manifest, price}`. Consumed by Commerce (build `Product(kind=file)`) and by Discovery (trigger `SkillIndexed`).
: **context** Forge (emitted) → Commerce, Discovery (consumed) · **synonyms_used_in_wild** 技能发布, 上架(internal) · **aliases_forbidden** SkillForged (that v1 event means *produced*, not *put on sale*), Listed (no marketplace listing UI) · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.8

AssetGranted
: The past-tense domain event emitted by Entitlement when a file `Order` is fulfilled: `{accountId, assetRef}`. Grants a **perpetual** download right; idempotent per `(accountId, assetRef)`. The asset analogue of v1 `CourseGranted` / `SubscriptionGranted`.
: **context** Entitlement · **synonyms_used_in_wild** 资产授权, 文件权益授予 · **aliases_forbidden** CourseGranted (course = content access; asset = downloadable file), Download (granting ≠ downloading) · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.8

AssetAccessIssued
: The past-tense domain event emitted by the Entitlement application-layer `issueDownload(accountId, assetRef)` when, after verifying an active asset entitlement, it signs a time-limited object-store URL: `{accountId, assetRef, expiresAt}`. An **access audit fact**, NOT a re-grant — the entitlement stays perpetual.
: **context** Entitlement (app layer) · **synonyms_used_in_wild** 下载签发, 访问签发, signed-url issued · **aliases_forbidden** AssetGranted (grant happens once at purchase; access is issued per download), Download complete (issuance ≠ completion) · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.78
