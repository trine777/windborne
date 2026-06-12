# Windborne · Backend Eng-Spec Handoffs (a8 handoff_to_downstream)

> Produced by `backend_eng_spec_forge.S0.1-E0-A0-L1`. Downstream consumers: **backend_code_forge** (implement
> services), **test_forge** (run contract + integration tests), **ops_team** (runbooks + alerts + canary).
> Companions: `api_spec.md`, `migration_plan.md`, `backend_eng_spec.md`, `be_spec_contract.yaml`.
> Contract is DERIVED from L2 DDD (`sign_off=derived`); DTO/event names below are the DDD names.
> **v0.2 对齐（2026-06-10, 关 G-56/G-62）**: 本文与 6/10 三件套冲突处，一律以 `api_spec.md` / `migration_plan.md` / `backend_eng_spec.md` + `event_wire_spec.md` 为准（refund/discovery 已 descope，OrderFulfilled 用 D7 锁定形态；详见 `OPEN_ISSUES.md` §2 B5、`ddd/design_doc_delta_v4.md` §2/§3）。

---

## 1. → backend_code_forge  (services_to_implement)

```yaml
backend_code_handoff:
  consumed_contract_id: windborne-derived-from-ddd-L2     # sign_off=derived (no feature_contract_forge)
  language: go
  framework: gin
  orm: gorm (scaffold) -> golang-migrate (prod)
  bus: nats_jetstream
  layering: hexagonal_ports_adapters    # domain (zero framework) / app / infra / interface
  layout: platform/internal/<svc>/{domain,app,infra,interface}; cmd/<svc>/main.go

  services_to_implement:
    - { service_id: account_identity_service, svc: account,     db: account_db,     port: 8081 }
    - { service_id: wallet_service,           svc: account,     db: account_db,     port: 8081 }
    - { service_id: commerce_order_service,   svc: commerce,    db: commerce_db,    port: 8082 }
    - { service_id: payment_intent_service,   svc: payment,     db: payment_db,     port: 8083 }
    - { service_id: payout_service,           svc: payment,     db: payment_db,     port: 8083 }   # was payout_refund_service — refund descoped in v0.2 (系统外邮件人工; delta_v4 §2.2); payout itself P1 不开放对外触发 (OPEN_ISSUES §4)
    - { service_id: entitlement_service,      svc: entitlement, db: entitlement_db, port: 8084 }
    - { service_id: forge_service,            svc: nailforge,   db: forge_db,       port: 8085 }
    - { service_id: discovery_service,        svc: discovery,   db: discovery_db,   port: 8086 }   # P2 — v0.2 不实现不部署 (delta_v4 §2.4; api_spec §6 仅留契约草图)
    - { service_id: workbench_bff,            svc: gateway,     db: none,           port: 8080 }

  tx_boundaries_inherited:   # from backend_eng_spec.md §4 (writes_with_tx_boundary_pct=100)
    money_writes_isolation: serializable     # wallet, payment_intent, payout, account register/verify (refund descoped v0.2)
    fulfilment_writes_isolation: read_committed   # order, entitlement, forge (discovery P2 不部署)
    one_aggregate_per_tx: true
    external_calls_outside_tx: [wallet_reserve_commit_release_REST, tron_sign_broadcast, wechat_exchange, memory_recall, wm_rerank, objectstore_sign]

  idempotency_inherited:     # PR-BE-SPEC-04 (migration_plan.md §7.1)
    db_floors:
      - "credit_ledger UNIQUE(account_id, ref_no)        # Credit/Reserve dedup; duplicate = no-op (NOT the v1 stub)"
      - "reservations UNIQUE(account_id, ref_no) + terminal-state guard (held->committed|released)"
      - "payment_intents UNIQUE(order_no); amount_locks EXCLUDE locked_amount WHERE held"
      - "payouts PK(payout_no); hot_wallet_ledger UNIQUE(ref_no)  # debit-once-on-confirm"
      - "entitlements UNIQUE(account_id, kind, ref)"   # refunds PK(refund_no) removed — refund descoped v0.2, refunds 表不建 (migration_plan §3; delta_v4 §2.2)
      - "idempotency_keys table per write service (client Idempotency-Key, 24h window)"
    terminal_state_guard: "Commit on a released reservation -> ErrResNotHeld (late-commit-after-release); symmetric Release after committed"

  metrics_to_emit:           # PR-BE-SPEC-05 — ✅唯一权威 = eng_spec/observability_spec.md §1（指标注册表），本块仅速览
    per_endpoint: [http_requests_total, http_request_duration_seconds]
    business: [wallet_reservations_total,  # ✅旧名 wallet_reserve_total 作废（observability_spec §1.8 #2）
               wallet_credit_total, forge_jobs_total, skills_published_total,
               orders_placed_total, payments_settled_total, payment_quarantine_total, payouts_total,
               hot_wallet_debit_total, recommendations_total, asset_downloads_total,
               idempotent_replay_total, late_commit_rejected_total]
    # refunds_total removed — refund descoped v0.2 (delta_v4 §2.2); recommendations_total 随 discovery P2 启用时才接线

  # ★ the interface-gap implementations the code MUST get right
  skill_persistence_and_owner_retrieval:
    persist: "on ForgeJob.Complete: INSERT skills(id, account_id=owner, forge_job_id, name, version, manifest jsonb, artifact_ref, publish_state='unpublished') in the same tx as the job's done transition; artifact bytes already in the shared object store (key=artifact_ref)."
    owner_download: "forge_skill_owner_download authorizes on skills.account_id == X-Account-Id (OWNERSHIP), then ObjectStorePort.SignGetURL(artifact_ref, 10m). NEVER consults entitlements."
    buyer_download: "entitlement_buyer_download authorizes on an active kind=asset entitlement for (account_id, asset_ref) (ASSET RIGHT), with 202-vs-403 disambiguation, then SignGetURL(asset_ref==artifact_ref, 10m). NEVER consults skill ownership."
    invariant: "the two authority predicates are INDEPENDENT and must not be merged (be_spec_contract scope_denial: merge_owner_and_buyer_download_authority)."

  acl_ports_required:        # domain defines the port; infra holds the SDK (import-boundary lint required)
    - "PayoutProvider (payment/domain) -> TronPayoutAdapter (payment/infra)"
    - "PaymentProvider (payment/domain) -> VmqAdapter + BtcpayAdapter (payment/infra)"
    - "WeChatProvider + NonceStore (account/domain) -> WeChatOAuthAdapter + RedisNonceStore (account/infra)"
    - "RecallPort + RerankPort (discovery/domain) -> MemoryRecallAdapter + WMRerankAdapter (discovery/infra)"   # P2 — 随 discovery 启用 (delta_v4 §2.4)
    - "ObjectStorePort (entitlement/domain + forge/domain) -> S3SignerAdapter (infra)"

  workbench_bff_endpoints: "implement /me/* per api_spec.md §7 as read-model composition + owner-command proxy; resolve subject from JWT (no path account_id)."
```

---

## 2. → test_forge  (contract_tests_to_run + integration_tests_to_run)

```yaml
test_handoff:
  contract_tests:            # PR-BE-SPEC-07; ≥1 per endpoint; fail_on_drift=true vs DDD DTOs
    strategy: [json_schema_validation, golden_file_diff]
    fixtures_root: tests/__fixtures__/contract/
    coverage: "one per endpoint in api_spec.md (auth/wallet/commerce/payment/payout/entitlement/forge + all /me/*)"
    # refund removed — descoped v0.2, api_spec §3.2 无 /v1/refund 端点; discovery removed — P2 不部署, 启用时随 api_spec §6 契约草图补 coverage (delta_v4 §2.2/§2.4)

  headline_integration_tests:    # backend_eng_spec.md §6.2 + handoffs_delta_v3 §3
    idempotency:
      - "DUPLICATE DELIVERY DOUBLE-CREDIT: OrderFulfilled{kind=credits} x2 same ref(=order_no) => credited once; second no-op returns prior WalletCredited"   # D7 锁定形态, event_wire_spec §5.2 E8 / delta_v4 §3
      - "★ LATE-COMMIT-AFTER-RELEASE: Reserve -> TTL Release -> late Commit => ErrResNotHeld, wallet NOT debited; ForgeJob forging->failed(ttl_release); late_commit_rejected_total++"
      - "DB FLOOR: direct duplicate INSERT (account_id, ref_no) => unique violation rolls back"
    owner_vs_buyer_download:       # ★ the interface-gap test
      - "OWNER no purchase: /me/skills/:id/download => signed URL (skills.account_id==self)"
      - "BUYER entitled not owner: /v1/assets/:asset_ref/download => signed URL (active asset entitlement)"
      - "BUYER paid, grant in flight: => 202 DownloadPending + Retry-After (NOT 403)"
      - "STRANGER (no ownership, no entitlement): => 403 on both paths"
      - "INDEPENDENCE: owner path ignores entitlements; buyer path ignores skill ownership"
    migration_reversibility:
      - "★ each migration up then down in CI => schema returns to prior state; representative rows round-trip (PR-BE-SPEC-02)"
    payment_payout:
      - "amount quarantine underpay/overpay/wrong_slot => mismatched, never silent settle"
      - "intent expiry => PaymentIntentExpired, Order placed->expired, slot freed"
      - "slot exhaustion => ErrAmountSlotExhausted (no tail reuse)"
      - "payout confirm debits hot wallet EXACTLY once; fail/frozen never debit; idempotent by payout_no"
      # "refund usdt reuses payout rail" removed — refund descoped v0.2 (机制随 RefundRequest 封存, delta_v4 §2.2; 解锁须先回 ARCHITECTURE §0)
    account_identity:
      - "nonce replay => 401; nonce expiry => rejected; identity conflict => 409; same-account link => 200 no-op; suspended login => 403"
    discovery:                 # P2 — v0.2 不部署 discovery, 本组随 P2 启用再跑; direct-link 购买路径不依赖 discovery、v0.2 即有效 (delta_v4 §2.4)
      - "rerank fail-closed => RecommendationUnavailable (not a reasonless ranking); IntentSubmitted recorded; direct-link works"
    cascade:
      - "skill unpublish => Commerce delists + Discovery retires; in-flight order honored; granted asset right NOT revoked"

  acl_boundary_tests:        # design-level rule made testable (carried from DDD)
    - "payment/domain ZERO import of TRON SDK; account/domain ZERO import of WeChat SDK; discovery/domain ZERO import of Memory/WM SDK; entitlement+forge/domain ZERO import of object-store SDK (import-boundary lint)"
    - "every use_case unit-testable with fake ports (no external systems running)"

  domain_event_assertions:
    metadata_required: [event_id, occurred_at, causation_id, correlation_id, version]
    sagas:
      - "recharge: OrderPlaced -> PaymentIntentCreated -> PaymentSettled -> OrderFulfilled -> {kind=credits→WalletCredited | kind=file→AssetGranted}"   # CourseGranted/SubscriptionGranted descoped v0.2 (entitlement 仅 asset, delta_v4 §2.3); kind 闭集见 event_wire_spec §5.2 E8
      - "forge success: ForgeRequested -> CreditsReserved -> CreditsCommitted -> ForgeCompleted -> SkillForged"
      - "forge failure/ttl: ForgeRequested -> CreditsReserved -> CreditsReleased(cause=ttl_sweep) -> ForgeFailed(ttl_release)"
      - "file purchase: OrderPlaced(file) -> PaymentSettled -> OrderFulfilled(file) -> AssetGranted -> (on download) AssetAccessIssued"
      - "payout: PayoutRequested -> PayoutBroadcast -> PayoutConfirmed (hot wallet debited here, once)"
    correlation_anchors: { recharge: orderNo, forge: forgeJobId, forge_ttl: reservationId, payout: payoutNo }   # refund: refundNo removed — refund descoped v0.2 (delta_v4 §2.2)
```

---

## 3. → ops_team  (runbook_path + alert_rules_to_register + slo_definitions_to_register)

```yaml
ops_handoff:
  runbooks_to_author:        # referenced by alert runbook_url (backend_eng_spec.md §5.4)
    - runbooks/http_5xx.md
    - runbooks/latency.md
    - runbooks/amount_quarantine.md      # DO NOT auto-settle a quarantined amount; reconcile then operator decision
    - runbooks/late_commit.md            # terminal-state guard fired; verify no double-charge intent
    - runbooks/payout.md                 # payout stuck in broadcast; check confirmations/rebroadcast; never double-debit
    - runbooks/hot_wallet.md             # hot wallet low balance; top up small float only
    - runbooks/vmq_watchdog.md           # ★ V免签 monitor app is a single point of availability; restart + watchdog
    - runbooks/reco_degrade.md           # recommendation fail-closed; check Memory/WM ACL breaker (P2 — 随 discovery 启用再撰写)
    - runbooks/outbox.md                 # outbox relay lag; check NATS connectivity
    - runbooks/dead_events.md            # dead_events_total > 0 (ticket): 修复根因后 wb-events replay 按行重发原 envelope 并标 replayed_at; 毒丸 error 前缀 poison: 不重试 (event_wire_spec §4)

  alert_rules_to_register:   # PromQL sketches in backend_eng_spec.md §5.4
    page: [http_5xx_rate, payment_quarantine, payout_failed, hot_wallet_low, vmq_monitor_down]
    ticket: [http_p99_latency, late_commit_rejected, recommendation_unavailable, outbox_lag]

  slo_definitions_to_register:
    - { slo: availability, objective: ">= 99.5%", window: 30d, error_budget_pct: 0.5 }
    - { slo: read_latency_p99, objective: "< 500ms", window: 24h }
    - { slo: forge_submit_latency_p99, objective: "< 2s", window: 24h }

  canary_and_rollback:       # PR-BE-SPEC-08
    deployment_mode: canary_required   # ✅已裁决 O1: v0.2=单机 compose 滚动, canary 降 P2（ops_and_deploy §0）
    canary_pct_steps: [1, 5, 25, 50, 100]
    step_duration_minutes: 10
    auto_rollback_trigger: { error_rate_threshold: 0.01, p99_latency_threshold_ms: 800 }
    manual_promote_required: true
    code_rollback_command: "kubectl rollout undo deploy/<svc>  (compose: re-tag prior image)"
    db_rollback_command: "migrate -path migrations/<svc> -database $DSN down 1"
    time_to_rollback_target_minutes: 15
    rollback_drill_frequency: monthly

  data_protection_rule:      # ★ MEMORY rule — extra-protected data
    credits_accounting: "any change to credit_ledger / wallets / hot_wallet_ledger requires a COLD pg_dump backup of the db (container stopped) BEFORE migration; never an online-only mutation."
    memory_world_model: "Memory-System and World-Model are reached only via ACL ports (RecallPort/RerankPort); a cleanup/migration of those services cannot break Discovery's domain — but their own data follows the cold-backup-before-cleanup rule."

  secrets_to_provision:      # PR-BE-SPEC-06 — env / secret-manager ONLY, never in git
    - VMQ_KEY                    # V免签 通讯密钥 (md5 sign)；✅已裁决(W18): 旧名 VMQ_COMM_KEY 作废，以 config_reference.md 为准
    - BTCPAY_API_KEY, BTCPAY_WEBHOOK_SECRET   # HMAC-SHA256 raw-bytes verify
    - TRON_HOT_WALLET_PRIVATE_KEY   # payout signing; small float only
    - ACCOUNT_JWT_PRIVATE_KEY + GATEWAY_JWT_PUBLIC_KEYS   # ✅config_reference §14-3 终裁: 旧名 JWT_SIGNING_KEY 作废 (S1 EdDSA 非对称拆分)
    - <SVC>_DB_DSN (六键)        # ✅config_reference §14-4 终裁: 旧名 DB_DSN_<svc> 作废; compose 注入容器内 DATABASE_URL
    - MINIO_ENDPOINT, MINIO_ACCESS_KEY, MINIO_SECRET_KEY, MINIO_BUCKET   # ✅config_reference §14-5 终裁: 旧聚合名 OBJECT_STORE_CREDS 拆为可注入四键
    - NATS_URL, MEMORY_ENDPOINT, WM_ENDPOINT

  admission:                 # PR-BE-SPEC-09
    contract: be_spec_contract.yaml
    gate: matrix-stub/checkBackendSpecAdmissionGate.go (current_mode=pass_through, pilot; target real_block)
    sign_off_matrix: { add_migration: dual, modify_service_tx: dual, change_canary_pct: dual, bypass_idempotency: triple }
```

---

## 4. Open residuals handed forward (honest)

1. **Derived contract** — DTO/error-code contract is derived from L2 DDD, not feature_contract_forge-signed
   (`sign_off=derived`). backend_code must keep DTO names aligned to the DDD; contract tests (§2) are the drift gate.
2. **a9 admission pass_through** — the admission gate is a transparent stub (not runtime-enforced); inherits family
   FM-BE-SPEC-06 (no a9 JSON schema validator yet).
3. **ACL import-boundary lint** — the "no provider SDK in domain" rule is design-level; code must add the lint
   (listed in CI pre_deploy_checks and §2 acl_boundary_tests).
4. **Tuning params deferred to runtime config** — intent TTL, amount-slot pool size, payout confirmation threshold
   + rebroadcast backoff, nonce TTL, download Retry-After, recall breaker thresholds.
