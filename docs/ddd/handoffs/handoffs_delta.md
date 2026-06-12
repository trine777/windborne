# Windborne · Handoff Artifacts — L2 DELTA (Discovery BC + file-asset)

> ⚠️ **v0.2 前历史 handoff（已被 v0.2 修订，2026-06-11 标注）**: 本文为 ddd 历史层留痕，未删改。Discovery BC 已后置 P2、Product(kind=file) 通用化等与现行设计冲突处一律以权威链为准：`ddd/design_doc_delta_v4.md` ＞ 2026-06-10 实现入口（`MICROSERVICE_BACKEND_SCOPE.md` + `eng_spec/`）。codegen 不得以本文为基。

> ADDITIVE over `handoffs/handoffs.md` (v1). v1 handoffs are UNCHANGED.
> Downstream consumers: backend_code_forge / database_engine_forge / test_forge.
> media: backend_code_handoff = yaml_schema · database_handoff = markdown_table · test_handoff = yaml_schema.
> KEY: Memory System + World-Model are EXTERNAL → reached only via Domain-layer ACL ports
> (RecallPort / RerankPort). The Discovery domain package imports NO memory/WM SDK.

---

## 1. backend_code_handoff  (target: backend_code_forge · medium=yaml_schema)

```yaml
backend_code_handoff_delta:
  language: go
  layering: hexagonal_ports_adapters   # unchanged from v1
  new_service: discovery               # 7th service binary: cmd/discovery/main.go
  layout_delta:
    - platform/internal/discovery/domain/   # SkillIndex, Recommendation, BuyerIntent aggregates; VOs; events;
                                            #   ACL PORT interfaces RecallPort/RerankPort (zero memory/WM SDK import)
    - platform/internal/discovery/app/      # SubmitIntentHandler, RecommendHandler (orchestration), IndexOnPublishHandler
    - platform/internal/discovery/infra/    # gorm repo adapter (discovery_db), nats outbox relay,
                                            #   MemoryRecallAdapter (impl RecallPort), WMRerankAdapter (impl RerankPort)
    - platform/internal/discovery/interface/# gin handlers (/v1/intents, /v1/discover)

  aggregate_code_skeleton:
    skill_index:
      package: discovery/domain
      root: SkillIndex
      behavior_methods:
        - "Index(ref EmbeddingRef) (SkillIndexed, error)    # INV one entry per published skillId; idempotent"
        - "Reindex(ref EmbeddingRef) (SkillIndexed, error)  # refresh on re-publish"
        - "Retire()                                          # source skill unpublished"
      forbidden: [public_setters]
      notes: "EmbeddingRef is an OPAQUE handle into Memory System; vectors are NOT stored here."
    recommendation:
      package: discovery/domain
      root: Recommendation
      children: [RankedItem]
      behavior_methods:
        - "Assemble(items []RankedItem) (RecommendationsGenerated, error)  # INV ordered by RelevanceScore desc; size<=topN; each item has a reason"
      forbidden: [public_setters]
    buyer_intent:
      package: discovery/domain
      root: BuyerIntent
      behavior_methods:
        - "Submit() (IntentSubmitted, error)  # INV needText OR structured present; immutable once submitted"
      forbidden: [public_setters]

  delta_on_existing_aggregates:    # additive methods/fields; v1 invariants preserved
    skill:                          # Forge BC
      package: forge/domain
      root: ForgeJob (child: Skill)
      added_methods:
        - "Skill.Publish(price Money) (SkillPublished, error)  # INV requires artifactRef present (DONE forge); assetRef = artifactRef"
      added_fields: [publishState{unpublished|published}, listPrice Money]
    product:                        # Commerce BC
      package: commerce/domain
      root: Product
      added_methods:
        - "FromSkill(ev SkillPublished) (Product, error)  # build kind=file product; assetRef by-id"
      added_fields: [kind += file, assetRef AssetRef]
      invariant: "kind=file => assetRef present; video kind NOT modeled (ADR-007)"
    entitlement:                    # Entitlement BC
      package: entitlement/domain
      root: Entitlement
      added_methods:
        - "Grant() now also emits AssetGranted for kind=asset  # idempotent per (accountId, assetRef); asset = perpetual"
      added_fields: [kind += asset]
      app_layer:
        - "issueDownload(accountId AccountId, assetRef AssetRef) (SignedURL, error)
             # verify active asset entitlement -> ObjectStorePort.SignGetURL(ttl=10m) -> AssetAccessIssued"

  repository_interface_signature_delta:   # PORTs in domain; impl in infra
    - "type SkillIndexRepository interface { FindBySkillId(ctx, SkillId) (*SkillIndex, error); Save(ctx, *SkillIndex) error; ListActiveCandidates(ctx, limit int) ([]SkillIndex, error) }"
    - "type RecommendationRepository interface { Save(ctx, *Recommendation) error; FindByIntentId(ctx, IntentId) (*Recommendation, error); NextRecommendationId() RecommendationId }"
    - "type BuyerIntentRepository interface { FindById(ctx, IntentId) (*BuyerIntent, error); Save(ctx, *BuyerIntent) error; NextIntentId() IntentId }"
    - "type EntitlementRepository interface { ...v1...; FindActiveAsset(ctx, AccountId, AssetRef) (*Entitlement, error) }  # additive method"

  acl_port_signatures:   # ★ ports DEFINED in domain; adapters in infra. Discovery domain imports NEITHER memory NOR WM SDK.
    RecallPort:          # ANTICORRUPTION_LAYER -> Memory System (external)
      interface_location: discovery/domain
      adapter_location: discovery/infra (MemoryRecallAdapter)
      signatures:
        - "Embed(ctx context.Context, text string) (EmbeddingRef, error)               # upsert embedding; opaque handle back"
        - "Recall(ctx context.Context, ref EmbeddingRef, topK int) ([]CandidateSkill, error)  # memory vector recall; foreign model -> CandidateSkill VOs"
      acl_translation: "memory recall raw {id, distance} -> CandidateSkill{skillId, recallScore}; memory errors -> domain RecallError"
    RerankPort:          # ANTICORRUPTION_LAYER -> World-Model (external)
      interface_location: discovery/domain
      adapter_location: discovery/infra (WMRerankAdapter)
      signatures:
        - "Rerank(ctx context.Context, cands []CandidateSkill, intent BuyerIntent) ([]RelevanceScore, error)  # WM intent->capability reasoning + reason"
      acl_translation: "WM reasoning result {skillId, fit, rationale} -> RelevanceScore{value:0..1} + reason string; WM errors -> domain RerankError"
    ObjectStorePort:     # ANTICORRUPTION_LAYER -> MinIO/S3 (external · SHARED with Forge.artifactRef)
      interface_location: entitlement/domain
      adapter_location: entitlement/infra (S3SignerAdapter)
      signatures:
        - "SignGetURL(ctx context.Context, assetRef AssetRef, ttl time.Duration) (SignedURL, error)"

  orm_mapping_spec_delta:
    discovery_db:
      tables:
        - "skill_index (skill_id PK, embedding_ref text, status, indexed_at)   # embedding_ref = opaque handle, NOT a vector column"
        - "recommendations (id PK, intent_id, account_id, generated_at) + ranked_items (FK recommendation_id, skill_id, score, reason, rank)"
        - "buyer_intents (id PK, account_id, need_text, structured jsonb, status)"
        - "outbox (transactional outbox per service db · same pattern as v1)"
    commerce_db_delta: "products.kind enum += 'file'; products.asset_ref text NULL (by-id ref to forge skill artifact; NO cross-db FK)"
    entitlement_db_delta: "entitlements.kind enum += 'asset'; ref stores assetRef; unique(account_id, kind, ref) covers asset idempotency"
    forge_db_delta: "skills += publish_state, list_price; assetRef == artifactRef (no new blob; SAME object store)"
    cross_service: "Discovery calls Memory/WM via RecallPort/RerankPort adapters (REST/gRPC), NEVER reads their stores; assetRef is a logical id, no cross-db FK."
```

---

## 2. database_handoff  (target: database_engine_forge · medium=markdown_table · DELTA tables/columns)

| Service DB | Aggregate | Root table | Child tables (same aggregate) | FK boundary rule (DELTA) |
|---|---|---|---|---|
| discovery_db | SkillIndex | `skill_index`(PK skill_id) | — | `skill_id` by-id ref to Forge Skill (no cross-db FK); `embedding_ref` is an opaque Memory handle, NOT a stored vector |
| discovery_db | Recommendation | `recommendations` | `ranked_items`(FK recommendation_id) | `intent_id`, `skill_id` by-id refs; immutable rows once written |
| discovery_db | BuyerIntent | `buyer_intents` | — | `account_id` by-id; `structured` jsonb |
| discovery_db | — | `outbox` | — | transactional outbox per service db (same as v1) |
| commerce_db | Product (DELTA) | `products` (kind += file) | — | `asset_ref` by-id ref to Forge skill artifact; NO FK across db |
| entitlement_db | Entitlement (DELTA) | `entitlements` (kind += asset) | — | `ref` = assetRef; unique(account_id, kind, ref) = asset idempotency; asset = perpetual (validity NULL) |
| nailforge_db | Skill (DELTA) | `skills` | — | += `publish_state`, `list_price`; artifactRef doubles as assetRef (SAME object store · zero new blob) |

**DELTA cross-service rules**: NO cross-database FK/join (unchanged). `skill_id` / `asset_ref` / `intent_id` are plain id columns reconciled via events. `embedding_ref` and the embedding vectors themselves live in the **external Memory System** — discovery_db stores only the handle. The skill artifact blob lives in the **shared object store** (assetRef == artifactRef); no second bucket.

---

## 3. test_handoff  (target: test_forge · medium=yaml_schema)

```yaml
test_handoff_delta:
  invariant_test_scenarios:
    skill_index:
      - "index same skillId twice          => idempotent (one entry; reindex updates embedding_ref)"
      - "index a skill that was not SkillPublished => rejected (only published skills index)"
      - "embedding_ref is opaque: no raw vector ever stored in discovery_db"
    recommendation:
      - "assemble => items strictly ordered by RelevanceScore desc"
      - "assemble => size(items) <= topN limit (default 10)"
      - "every RankedItem carries a non-empty reason (WM rationale) — no opaque ranking"
      - "recommendation row is immutable once written (dated fact)"
    buyer_intent:
      - "submit with neither needText nor structured => rejected"
      - "intent immutable once submitted; status submitted -> recommended only"
    skill_as_asset:
      - "Skill.publish() without artifactRef (not DONE) => rejected"
      - "published Skill exposes assetRef == artifactRef (same blob; no copy)"
      - "Product.fromSkill => kind=file, asset_ref present; video kind never produced"
    asset_entitlement:
      - "grant kind=asset twice for same (accountId, assetRef) => idempotent (one entitlement)"
      - "asset entitlement is perpetual (isActive always true once granted; no expiry)"
      - "issueDownload without active asset entitlement => 403, no URL signed, no AssetAccessIssued"
      - "issueDownload with active entitlement => signs ttl=10m URL, emits AssetAccessIssued; entitlement unchanged (not a re-grant)"
  acl_boundary_tests:    # ★ the ACL discipline is itself under test
    - "discovery/domain package has ZERO import of the memory client or WM client (import-boundary lint)"
    - "RecallPort/RerankPort are interfaces in discovery/domain; only discovery/infra adapters import the SDKs"
    - "recommend() can be unit-tested with fake RecallPort + fake RerankPort (no external systems)"
    - "memory/WM failure => domain RecallError/RerankError surfaced, NOT a leaked SDK error type"
    - "entitlement/domain has ZERO import of the MinIO/S3 SDK; only S3SignerAdapter (infra) does"
  domain_event_assertion_fixture_delta:
    metadata_required: [event_id, occurred_at, causation_id, correlation_id, version]   # same as v1
    assertions:
      - "publish->index path: SkillPublished -> SkillIndexed (correlation_id == skillId)"
      - "trade path: IntentSubmitted -> RecommendationsGenerated (correlation_id == intentId)"
      - "file purchase saga: OrderPlaced(kind=file) -> PaymentSettled -> OrderFulfilled(kind=file) -> AssetGranted -> AssetAccessIssued"
      - "all delta events past-tense named (SkillPublished/SkillIndexed/IntentSubmitted/RecommendationsGenerated/AssetGranted/AssetAccessIssued) and immutable"
      - "AssetAccessIssued is replay-safe (re-sign on demand); does NOT re-grant the entitlement"
      - "consumers idempotent: replaying SkillPublished/OrderFulfilled yields no duplicate index/grant"
```
