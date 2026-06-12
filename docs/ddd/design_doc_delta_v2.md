---
# ddd_design_forge · ddd_bundle DELTA v2 · windborne · medium=h2_sectioned_markdown
# ADDITIVE over design_doc.md (v1). v1 is NOT rewritten or downgraded; read both together.
# Omega3 frontmatter envelope (full) · Pi6 ground_truth_snapshot extended (§10)
family: ddd_design_forge
organ_nail: ddd_design_forge.S0.1-E0-A0-L1
session: windborne
delta: v2
base_bundle: design_doc.md (v1)
envelope:
  producer: claude-opus-4-8
  produced_at: "2026-06-09T00:00:00Z"
  expires_at: "2027-06-09T00:00:00Z"
  recheck_at: "2026-12-09T00:00:00Z"
  audience: [domain_architect, backend_engineer_implementing_ddd, business_expert_glossary_signer, tech_lead_reviewing_aggregate]
  source_intent: "L2 DDD DELTA for windborne: drop video (3rd-party), add file-purchase (Skill-as-asset), add Discovery BC (intent recommendation = memory recall + WM rerank). Additive over v1; 6 BC -> 7 BC."
  source_kind: design_synthesis
  confidence: 0.78
ddd_pattern_scope: full_strategic_plus_tactical   # lean: full facets, single-user/single-seller discipline, no over-engineering
medium_assignments:   # Omega10 — every DELTA output explicit medium (additive over v1's 13)
  design_documentation_delta: h2_sectioned_markdown      # this file
  ubiquitous_language_glossary_delta: markdown_dl         # glossary/glossary_delta.md (10 terms)
  context_map_v2: mermaid_flowchart                       # diagrams/context_map_v2.mmd (7 BC)
  discovery_aggregates: mermaid_classDiagram              # diagrams/discovery_aggregates.mmd
  trade_flow: mermaid_sequence                            # diagrams/trade_flow.mmd (intent->reco->file purchase)
  ddd_design_decisions_delta: adr_markdown                # adrs/ADR-005, ADR-006, ADR-007
  repository_contract_delta: openapi_yaml                 # repositories/repository_skillindex.yaml + repository_asset.yaml
  handoff_artifacts_delta.backend_code_handoff: yaml_schema   # handoffs/handoffs_delta.md §1
  handoff_artifacts_delta.database_handoff: markdown_table    # handoffs/handoffs_delta.md §2
  handoff_artifacts_delta.test_handoff: yaml_schema           # handoffs/handoffs_delta.md §3
  ddd_contract_delta: yaml_schema                         # ddd_contract_delta.yaml
  recommend_orchestration_pseudocode: fenced_code_block   # §6 below
  entity_value_object_table_delta: markdown_table         # §4 below
  omitted_with_declaration: []
  omega10_compliance: "every delta output explicit medium; 3 mermaid (.mmd) + 3 ADR (.adr.md, Alternatives>=2 each) + glossary (.md) + 2 repo (.yaml) really produced. No JSON-only escape."
---

> ⚠️ **v0.1 历史文档（已被 v0.2 修订，2026-06-10 标注）**: 本文系 L2 v2 快照，以下内容已废弃——「任意 forged Skill 售卖为通用 `Product(kind=file)`」能力（v0.2 仅单一固定直链商品 `nail_pack`，`grant jsonb = {asset_ref}`，delta_v4 §2.1）与「Discovery BC 活跃部署」（整体后置 P2：不部署服务/不路由端点/不建 discovery_db，本文 Discovery 部分降级为 P2 契约草图，delta_v4 §2.4）；entitlement 交付面（signed URL / 零额外存储 / owner-vs-buyer 双路）**仍有效**。 现行权威: `design_doc_delta_v4.md` §2 + L1 v0.2 顶层修订。

# Windborne · L2 DDD Bundle — DELTA v2 (Discovery + File Purchase, minus Video)

> Forged with NailForge `ddd_design_forge.S0.1-E0-A0-L1`. **ADDITIVE** layer over the v1 bundle
> (`design_doc.md`, `glossary/glossary.md`, `diagrams/`, `adrs/ADR-001..004`, `repositories/`, `handoffs/`, `ddd_contract.yaml`).
> v1 is preserved verbatim — this delta only adds. Read v1 first, then this.
> Grounded in the **updated** locked L1: `ARCHITECTURE.md §0` (7 services / Discovery / file purchase / video-out) + §5.

## 1. What This Delta Changes (scope change · additive)

The updated L1 (`ARCHITECTURE.md §0`) makes three changes; this delta realizes each additively, touching **no** account/wallet/payment domain code:

- **(A) Drop video** — video (tutorial + purchase) leaves windborne entirely, delegated to a **3rd-party full service** (hosting/streaming/delivery all external). windborne models **no** video product, BC, or delivery path. → **ADR-007**, `context_map_v2.mmd` outscope node.
- **(B) File purchase = sell a forged Skill** — the same `Skill` produced by a `ForgeJob` can be **published** as a sellable `Product(kind=file)` whose payload is the skill artifact. Dual monetization: self-use (按次扣 credits, v1) **+** sale (一次性买断 → 永久下载, delta). Delivery reuses the **shared object store** (assetRef == `Forge.artifactRef`, *zero extra storage*) via signed URL, folded into the **Entitlement** application layer. → **ADR-006**.
- **(C) New Discovery BC (7th)** — skill trading is **intent-driven recommendation**, *not* a browse marketplace. A buyer states an intent; Discovery recommends top-N skills with reasons; the buyer file-purchases one. The recommendation engine is **fixed**: *memory-system vector recall (initial screen) + World-Model intent→capability reasoning (precision rerank + rationale)*. Discovery is an **orchestration** BC; Memory/WM are **external systems reached only via ACL ports** (the Discovery domain imports neither SDK). → **ADR-005**.
- **(D) Services 6 → 7** — added `discovery` (own db: `skill_index` + `recommendation_log`, ACL to Memory + WM). `account / wallet / payment` are **unchanged**.

Cross-reference map: ADR-005 (Discovery) · ADR-006 (Skill-as-asset) · ADR-007 (drop video); diagrams `context_map_v2.mmd` / `trade_flow.mmd` / `discovery_aggregates.mmd`; glossary `glossary_delta.md`; ports `repository_skillindex.yaml` / `repository_asset.yaml`; governance `ddd_contract_delta.yaml`; handoffs `handoffs_delta.md`.

## 2. New & Extended Aggregates

### 2.1 Discovery BC (new · supporting) — `discovery_aggregates.mmd`

- **SkillIndex** (root) — one entry per **published** Skill; holds an **opaque `EmbeddingRef`** into the external Memory System (NOT a stored vector) + a status tracking publication. *INV*: unique per `skillId`; only published skills index; `embeddingRef` opaque. Refreshed by `SkillPublished → SkillIndexed`.
- **Recommendation** (root + `RankedItem` children) — an immutable, dated result of `recommend(intent)`. *INV*: items ordered by `RelevanceScore` descending; `size ≤ topN`; every item carries a WM **reason** (no opaque ranking); references skills **by-id** only.
- **BuyerIntent** (root) — captured demand (`IntentText` and/or `IntentStructured`). *INV*: at least one of NL/structured present; immutable once submitted.
- **VOs** (immutable, equals-by-value, ctor-validated): `RelevanceScore` (0..1), `EmbeddingRef` (opaque), `IntentText`, `IntentStructured`, `CandidateSkill` (translated recall result).

### 2.2 Skill-as-sellable-asset link (delta fields on v1 aggregates)

- **Skill** (Forge BC, v1 entity) gains `publishState{unpublished|published}`, `listPrice`, and `publish(Money) → SkillPublished`. *INV*: `publish()` requires `artifactRef` present (a DONE forge); the published `assetRef == artifactRef` (same blob).
- **Product** (Commerce BC, v1 root) gains `kind += file` and `assetRef`. *INV*: `kind=file ⇒ assetRef present`; **video kind is NOT modeled** (ADR-007).
- **Entitlement** (Entitlement BC, v1 root) gains `kind += asset`, `grant() → AssetGranted`. *INV*: `kind=asset ⇒ perpetual` (no expiry); idempotent per `(accountId, assetRef)`.
- **New AssetRef VO** (immutable) = object-store key of the skill artifact (shared with `Forge.ArtifactRef`).

## 3. New Domain Events (past-tense, immutable, EventMetadata)

Additive over v1's 16 events; all carry `{event_id, occurred_at, causation_id, correlation_id, version}`:

| Event | Source aggregate | Consumed by | Note |
|---|---|---|---|
| `SkillPublished` | Skill (Forge) | Commerce (→ Product kind=file), Discovery (→ index) | publish a forged skill as a sellable asset |
| `SkillIndexed` | SkillIndex (Discovery) | (read model) | publish triggers semantic indexing (embedding refreshed via ACL) |
| `IntentSubmitted` | BuyerIntent (Discovery) | (saga) | a captured demand |
| `RecommendationsGenerated` | Recommendation (Discovery) | buyer (read) | top-N with reasons; ordered by RelevanceScore |
| `AssetGranted` | Entitlement | (read model) | perpetual download right; idempotent per (accountId, assetRef) |
| `AssetAccessIssued` | Entitlement (app layer) | audit | access fact (signed URL issued); NOT a re-grant |

## 4. Entity / Value Object Table — DELTA

medium = markdown_table. Additive over v1 §5.

| Name | Entity or VO | Bounded Context | Key Attributes | Behavior / Equals |
|---|---|---|---|---|
| SkillIndex | Entity (root) | Discovery | skillId, embeddingRef, status | index(), reindex(), retire() |
| Recommendation | Entity (root) | Discovery | id, intentId, accountId, items, generatedAt | assemble() (ordered+reasoned); immutable snapshot |
| RankedItem | Entity (child) | Discovery | skillId, score, reason, rank | managed via Recommendation root |
| BuyerIntent | Entity (root) | Discovery | id, accountId, needText, structured, status | submit(); immutable once submitted |
| RelevanceScore | **VO** | Discovery | value ∈ [0,1] | equals-by-value; ctor 0≤v≤1; carries reason |
| EmbeddingRef | **VO** | Discovery | value (opaque handle) | equals-by-value; handle into external Memory (not a vector) |
| IntentText | **VO** | Discovery | value:string | equals-by-value; ctor non-empty/trimmed |
| IntentStructured | **VO** | Discovery | facets:JSON | equals-by-value; ctor schema-valid |
| CandidateSkill | **VO** | Discovery | skillId, recallScore | equals-by-value; translated recall result (ACL boundary) |
| AssetRef | **VO** | Commerce/Entitlement (blob owned by Forge) | value:string | equals-by-value; == Forge ArtifactRef (shared store) |
| Skill (delta) | Entity (child) | Forge | + publishState, listPrice | + publish(Money) SkillPublished |
| Product (delta) | Entity (root) | Commerce | + kind=file, assetRef | + fromSkill(SkillPublished) |
| Entitlement (delta) | Entity (root) | Entitlement | + kind=asset | + grant() AssetGranted; app issueDownload() AssetAccessIssued |
| RecallPort | Domain port | Discovery | (interface) | ACL → Memory System; embed/recall (impl in infra) |
| RerankPort | Domain port | Discovery | (interface) | ACL → World-Model; rerank → RelevanceScore (impl in infra) |
| ObjectStorePort | Domain port | Entitlement | (interface) | ACL → MinIO/S3; signGetURL (impl in infra) |

## 5. Sagas — Intent → Recommendation → File Purchase

medium reference: `diagrams/trade_flow.mmd` (full sequence). Phases:

- **Phase 0 · Publish → Index**: `Skill.publish() → SkillPublished` → Commerce builds `Product(kind=file)`; Discovery `SkillIndex.index() → SkillIndexed` (embedding refreshed via RecallPort/Memory).
- **Phase 1 · Intent → Recommendation** (primary entry): `BuyerIntent.submit() → IntentSubmitted` → `recommend(intent)` = **memory recall (initial screen) → WM rerank (precision + reason)** → `Recommendation.assemble() → RecommendationsGenerated` (top-N with reasons).
- **Phase 2 · File purchase** (reuses the v1 recharge/fulfilment saga shape): `OrderPlaced(kind=file) → PaymentSettled → OrderFulfilled(kind=file) → AssetGranted`. **Two entry points**: from a recommendation (A), or **DirectLinkPurchase** (B) — a known skill via product page/share link, bypassing Discovery.
- **Phase 3 · Download** (lazy): app-layer `issueDownload(accountId, assetRef)` → verify active asset entitlement → sign time-limited URL from the **shared** object store → `AssetAccessIssued` (audit, not re-grant).

Full purchase saga (Omega4/idempotency unchanged from v1 transport):
`OrderPlaced(file) → PaymentSettled → OrderFulfilled → AssetGranted → (on download) AssetAccessIssued`.

## 6. Recommendation Engine = ACL Orchestration (memory recall → WM rerank)

The engine is **fixed and lean**: Discovery does NOT build an ANN index, a training loop, or a feature store. It **orchestrates** two external systems through Domain-layer ACL ports (`RecallPort` → Memory System, `RerankPort` → World-Model). The Discovery domain **imports neither SDK**; adapters live in `discovery/infra`. Memory recall narrows the candidate set (cheap, scalable); WM reasoning ranks and explains (precise, bounded by the small candidate set). This honors L1 §6 ("不做大规模向量召回 — 那是记忆系统").

medium = fenced_code_block (Go-ish pseudo-code; domain layer, no framework, no memory/WM SDK):

```go
// discovery/domain · orchestration of recommend(intent).
// RecallPort  -> ANTICORRUPTION_LAYER to the external Memory System (vector recall, initial screen).
// RerankPort  -> ANTICORRUPTION_LAYER to the external World-Model (intent->capability reasoning, precision).
// Neither port's adapter (memory/WM SDK) is imported here; the domain depends only on these interfaces.

type RecallPort interface {
    Embed(ctx context.Context, text string) (EmbeddingRef, error)
    Recall(ctx context.Context, ref EmbeddingRef, topK int) ([]CandidateSkill, error) // memory model -> CandidateSkill VOs
}
type RerankPort interface {
    Rerank(ctx context.Context, cands []CandidateSkill, intent BuyerIntent) ([]RelevanceScore, error) // WM reasoning -> score+reason
}

// RecommendationService is a stateless domain service: it ORCHESTRATES, it does not own a recsys.
func (s RecommendationService) Recommend(
    ctx context.Context, intent BuyerIntent, topK, topN int,
) (Recommendation, error) {

    // 1) memory recall = INITIAL SCREEN. Embed the intent, recall top-K candidate skills.
    ref, err := s.recall.Embed(ctx, intent.Text())            // ACL out -> Memory System
    if err != nil { return Recommendation{}, RecallError(err) } // foreign error quarantined as domain error
    cands, err := s.recall.Recall(ctx, ref, topK)              // ACL out -> Memory vector recall
    if err != nil { return Recommendation{}, RecallError(err) }
    if len(cands) == 0 { return EmptyRecommendation(intent.ID()), nil } // cold index -> empty (direct-link still works)

    // 2) WM rerank = PRECISION + RATIONALE. Reason intent->capability over the small candidate set.
    scores, err := s.rerank.Rerank(ctx, cands, intent)        // ACL out -> World-Model
    if err != nil { return Recommendation{}, RerankError(err) } // WM error quarantined; recall result not leaked raw

    // 3) assemble = pure domain. Order by RelevanceScore desc, cap at topN, attach reasons (INV: reason per item).
    items := buildRankedItems(cands, scores)                  // pairs candidate <-> {score, reason}
    sortByScoreDesc(items)                                    // INV: ordered
    if len(items) > topN { items = items[:topN] }             // INV: size <= topN

    rec, err := NewRecommendation(intent.ID(), intent.AccountID(), items) // INV: every item has a reason
    if err != nil { return Recommendation{}, err }
    // rec.Assemble() emits RecommendationsGenerated (released to outbox after Save)
    return rec, nil
}
```

Note the discipline: every external hop is a port call; errors are translated to domain errors; `recommend()` is unit-testable with **fake** RecallPort + RerankPort (no Memory/WM running). See `handoffs_delta.md#3.acl_boundary_tests`.

## 7. Bounded Context Count: 6 → 7

| # | BC | Subdomain | Status | Aggregates |
|---|---|---|---|---|
| 1 | Gateway | generic | v1 (unchanged) | (none) |
| 2 | Account · Identity | core | v1 (unchanged) | Account |
| 3 | Account · Wallet | core | v1 (unchanged) | Wallet |
| 4 | Commerce | supporting | v1 + delta (kind=file, assetRef) | Product, Order |
| 5 | Payment | core | v1 (unchanged) | PaymentIntent |
| 6 | Entitlement | supporting | v1 + delta (kind=asset, issueDownload) | Entitlement |
| 7 | Forge | core | v1 + delta (Skill.publish) | ForgeJob (+Skill) |
| **8** | **Discovery** | **supporting** | **DELTA (new 7th service)** | **SkillIndex, Recommendation, BuyerIntent** |

(7 services; the table has 8 rows because Account is one service with two subdomains, as in v1.) `account / wallet / payment` aggregates and invariants: **zero change**.

## 8. Cross-References (delta artifacts ↔ ADRs)

- **§1 (A) drop video** → ADR-007 · `context_map_v2.mmd` (outscope node).
- **§2.2 / §5 file purchase (Skill-as-asset)** → ADR-006 · `discovery_aggregates.mmd` · `trade_flow.mmd` · `repository_asset.yaml`.
- **§2.1 / §6 Discovery + recommend()** → ADR-005 · `context_map_v2.mmd` · `discovery_aggregates.mmd` · `repository_skillindex.yaml` · `glossary_delta.md`.
- **Governance** → `ddd_contract_delta.yaml` (Discovery BC evolution, asset perpetual-right protection, Memory/WM ACL, deprecation).
- **Handoffs** → `handoffs_delta.md` (discovery service skeleton + ACL port signatures + delta DB tables + asset/recsys tests).

## 9. Lean Discipline (over-engineering guard · a7 over_engineering_check)

- **Single-seller, no browse market**: one `recommend(intent)` endpoint + direct links; NO catalog/showcase UI (scope-locked OUT). No multi-tenant/RBAC.
- **Recommendation v1 = orchestration, not a full recsys**: memory recall + WM rerank, both external; Discovery owns only the orchestration + the SkillIndex handle + the Recommendation snapshot. No ANN index, no training, no feature store.
- **Zero extra storage**: file delivery reuses `Forge.artifactRef`'s object store; no second bucket, no streaming stack (video pushed to 3rd party).
- **No new payment work**: file purchase reuses the v1 recharge/fulfilment saga with `kind=file`.

## 10. Self-Audit (a7) — Honest Delta Verdict (no fake 100%)

`overall_verdict (delta) = partial` — a clean additive delta with named residual risks. Per-group honest self-assessment:

```yaml
audit_report_delta:
  checklist_scores:
    ubiquitous_language_audit:
      glossary_signed_by_business_expert: partial   # still single founder; delta core terms do_not_cite, NOT falsely expert_signed
      drift_risk_detected: partial                  # delta adds Recommendation, Asset -> 6/40 = 15% > 5% threshold; aliases_forbidden enforced
      context_scoped_terms_consistent: pass          # 10 delta terms scoped to Discovery/Commerce/Entitlement/Forge; aliases_forbidden vs browse-market/video set
    bounded_context_audit:
      contexts_explicit_boundary: pass               # Discovery has own db + distinct language + ACL cluster
      context_map_complete: pass                     # 7-BC map; delta edges labelled with mapping pattern + rationale; unused patterns omitted (Omega8)
      layer_dependency_correct: partial              # design-level pass; the ACL purity (no memory/WM SDK in domain) NEEDS an import-boundary lint to enforce in code
    aggregate_audit:
      root_entity_only_entry_point: pass             # SkillIndex/Recommendation/BuyerIntent each one root; RankedItem via root
      invariants_protected: pass                     # ordering+reason+by-id+perpetual-asset+publish-requires-artifact invariants stated
      size_within_budget: pass                       # Recommendation root + RankedItem child only; all small
      transaction_boundary_one_per: pass             # one aggregate per tx; cross-BC via events
      reference_by_id_only: pass                     # skillId/intentId/assetRef are by-id refs; no cross-aggregate entity held
    entity_vo_audit:
      vo_immutable: pass                             # RelevanceScore/EmbeddingRef/IntentText/IntentStructured/CandidateSkill/AssetRef immutable, equals-by-value, ctor-validated
      vo_equals_implemented: pass
      entity_no_public_setter: pass                  # semantic methods (index/assemble/submit/publish/grant); forbidden_patterns declared
      entity_semantic_method: pass
    domain_event_audit:
      event_past_tense: pass                         # SkillPublished/SkillIndexed/IntentSubmitted/RecommendationsGenerated/AssetGranted/AssetAccessIssued
      event_immutable: pass
      event_metadata_complete: pass                  # same EventMetadata as v1
      no_business_logic_in_event: pass
    anti_pattern_detection:
      framework_in_domain: partial                   # ★ the central delta risk: ACL ports keep memory/WM/MinIO SDKs out of domain BY DESIGN; a real import-boundary lint MUST enforce it
      business_logic_in_repository: pass             # recall/rerank is in a domain service via ports, not in the repository
      anemic_domain_model: pass                      # invariants live in aggregate/service methods, not getters/setters
      feature_envy_across_aggregates: pass           # Recommendation references skills by-id; no reaching into Skill internals
    over_engineering_check:
      ddd_pattern_scope_fit_complexity: pass         # full facets but LEAN: orchestration recsys (not full), no browse market, no video stack, zero extra storage
      aggregates_count_reasonable: pass              # +3 small aggregates for a 1-person team; justified by a distinct BC
      events_count_proportional: pass                # +6 events for the 2 new flows (publish->index, intent->reco) + file-purchase fulfilment
  critical_issues: []
  major_issues:
    - "ACL purity (Discovery domain must not import Memory/WM SDK; Entitlement domain must not import MinIO SDK) is DESIGN-level only; code MUST add an import-boundary lint (acl_boundary_tests in handoffs_delta)."
    - "No external business-expert signer (single founder): delta drift now 15% (Recommendation/Asset added); do_not_cite + aliases_forbidden + monthly self-review (contract_delta)."
  minor_issues:
    - "RelevanceScore composition (recall similarity vs WM fit weighting) and recall top-K are tuning params deferred to runtime; modeled as a VO + reason, not a fixed formula."
    - "Cold SkillIndex (few published skills) yields thin recommendations; mitigated by SkillPublished->SkillIndexed and by direct-link purchase always working."
  overall_verdict: partial
  audit_verdict:
    omega_1_judge_at_bridge_check: pass   # K->D (glossary_delta -> BCs/aggregates) and D->M (specs -> 3 mmd + 3 adr + 2 repo) judged
    omega_2_K_monotonic_check: pass       # residual risks written back (ACL-lint, drift), not erased
    omega_3_envelope_check: pass          # every delta artifact carries an envelope
    omega_5_confidence_check: pass        # delta confidences explicit (0.72-0.90 per ADR/term); no fake 100%
    omega_6_ambiguity_check: pass         # over-engineering risk (recsys scope) + no-expert recorded; recommend() kept lean
    omega_7_skeleton_check: pass          # canonical fields present per spec for new BC + delta aggregates
    omega_8_omission_check: pass          # video kind, browse-market mapping, multi-seller catalog explicitly omitted
    omega_9_audience_check: pass          # 4 audiences + 3 delta handoffs (backend_code/database/test)
    omega_10_medium_check: pass           # every delta output explicit medium; 3 mmd + 3 adr + glossary + 2 repo produced
```
