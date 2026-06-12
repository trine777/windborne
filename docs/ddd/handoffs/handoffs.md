# Windborne · Handoff Artifacts (a8 handoff_artifacts)

> ⚠️ **v0.1 历史 handoff（已被 v0.2 修订，2026-06-11 标注）**: 本文为 ddd 历史层留痕，未删改。商品闭集 / 事件形态 / course·subscription·refund 等与现行设计冲突处一律以权威链为准：`ddd/design_doc_delta_v4.md`（descope 登记 + OrderFulfilled D7 锁定）＞ 2026-06-10 实现入口（`MICROSERVICE_BACKEND_SCOPE.md` + `eng_spec/`）。codegen 不得以本文为基。

> Downstream consumers: backend_code_forge / database_engine_forge / test_forge.
> media: backend_code_handoff = yaml_schema · database_handoff = markdown_table · test_handoff = yaml_schema.

---

## 1. backend_code_handoff  (target: backend_code_forge · medium=yaml_schema)

```yaml
backend_code_handoff:
  language: go
  layering: hexagonal_ports_adapters   # domain (zero framework) / application / infrastructure / interface
  layout:
    - platform/internal/<svc>/domain/      # aggregates, VOs, events, repository PORT interfaces (zero gorm/gin)
    - platform/internal/<svc>/app/         # command handlers, saga orchestration
    - platform/internal/<svc>/infra/       # gorm repo adapters, nats outbox relay, provider adapters
    - platform/internal/<svc>/interface/   # gin handlers (rest)

  aggregate_code_skeleton:
    wallet:
      package: account/domain
      root: Wallet
      children: [Reservation, CreditLedgerEntry]
      behavior_methods:
        - "Credit(amount Credits, ref RefNo) (WalletCredited, error)   # INV balance>=0"
        - "Reserve(amount Credits, ref RefNo) (CreditsReserved, error) # INV reserved<=balance; dedup by ref"
        - "Commit(rid ReservationId) (CreditsCommitted, error)         # balance-=amt, reserved-=amt; ledger append"
        - "Release(rid ReservationId) (CreditsReleased, error)         # reserved-=amt"
        - "Available() Credits"
      forbidden: [public_setters, getter_setter_only]
    order:
      package: commerce/domain
      root: Order
      behavior_methods:
        - "Place() (OrderPlaced, error)            # freeze ProductSnapshot, amount from snapshot"
        - "MarkPaid() (OrderFulfilled, error)      # INV paid-once idempotent; status created->paid"
        - "Fulfill() (OrderFulfilled, error)       # status paid->fulfilled"
      forbidden: [public_setters]
    payment_intent:
      package: payment/domain
      root: PaymentIntent
      children: [AmountLock]
      behavior_methods:
        - "Create() (PaymentIntentCreated, error)"
        - "Settle(paid Money, sig Signature) (PaymentSettled, error)  # INV settle-once + amount-match + sig-verified"
      domain_services: [AmountAllocator, SignatureVerifier]
      forbidden: [public_setters]
    forge_job:
      package: forge/domain
      root: ForgeJob
      children: [Skill]
      behavior_methods:
        - "Request(spec ForgeSpec) (ForgeRequested, error)"
        - "AttachReservation(rid ReservationId) (CreditsReserved, error)  # -> forging"
        - "Advance(step Step)"
        - "Complete(sid SkillId) (ForgeCompleted, error)   # -> done (requires committed reservation)"
        - "Fail(reason string) (ForgeFailed, error)        # -> failed (requires released reservation)"
      forbidden: [public_setters]
    account:
      package: account/domain
      root: Account
      children: [Identity, Credential]
      behavior_methods:
        - "Register() (AccountRegistered, error)"
        - "LinkIdentity(i Identity) (IdentityLinked, error)  # INV unique(provider,providerUid)"
        - "Suspend()"
    entitlement:
      package: entitlement/domain
      root: Entitlement
      behavior_methods:
        - "Grant() (CourseGranted|SubscriptionGranted, error)  # idempotent per (accountId,ref)"
        - "IsActive(now time.Time) bool"
        - "Expire()"

  repository_interface_signature:   # PORT in domain package; impl in infra
    - "type WalletRepository interface { FindByAccountId(ctx, AccountId) (*Wallet, error); Save(ctx, *Wallet) error; NextReservationId() ReservationId }"
    - "type OrderRepository interface { FindByOrderNo(ctx, OrderNo) (*Order, error); Save(ctx, *Order) error; NextOrderNo() OrderNo }"
    - "type PaymentIntentRepository interface { FindById(ctx, IntentId) (*PaymentIntent, error); FindByProviderRef(ctx, ProviderRef) (*PaymentIntent, error); Save(ctx, *PaymentIntent) error; NextIntentId() IntentId }"
    - "type ForgeJobRepository interface { FindById(ctx, ForgeJobId) (*ForgeJob, error); Save(ctx, *ForgeJob) error; NextForgeJobId() ForgeJobId }"
    - "type EntitlementRepository interface { FindById(ctx, EntitlementId) (*Entitlement, error); FindActive(ctx, AccountId, kind, ref) (*Entitlement, error); Save(ctx, *Entitlement) error; NextEntitlementId() EntitlementId }"
    - "type AccountRepository interface { FindById(ctx, AccountId) (*Account, error); FindByProviderUid(ctx, Provider, ProviderUid) (*Account, error); Save(ctx, *Account) error; NextAccountId() AccountId }"

  orm_mapping_spec:
    note: "GORM adapters in infra/ map VO <-> columns; events go to an outbox table written in the SAME tx as Save."
    outbox: "each svc db has an `outbox` table (id, aggregate_id, event_type, payload jsonb, occurred_at, sent_at); relay -> NATS JetStream."
    cross_aggregate: "Forge calls Wallet via WalletPort (sync REST adapter), NEVER writes wallet tables directly."
```

---

## 2. database_handoff  (target: database_engine_forge · medium=markdown_table · table-per-aggregate + FK boundary)

| Service DB | Aggregate | Root table | Child tables (same aggregate, FK allowed) | FK boundary rule |
|---|---|---|---|---|
| account_db | Account | `accounts` | `identities`(FK account_id), `credentials`(FK account_id) | FK only within Account aggregate; unique(provider, provider_uid) |
| account_db | Wallet | `wallets`(PK account_id) | `reservations`(FK account_id), `credit_ledgers`(FK account_id) | Separate aggregate — by-id only; no FK from wallet to accounts (logical ref); unique(account_id, ref_no) on ledger/reservation |
| commerce_db | Order | `orders` | — (ProductSnapshot embedded jsonb) | `product_id` is by-id ref, NO FK to products across aggregate; unique(order_no) |
| commerce_db | Product | `products` | — | referenced by-id from Order; no inbound FK |
| payment_db | PaymentIntent | `payment_intents` | `amount_locks`(FK intent_id) | `order_no` by-id ref (no cross-db FK); unique(locked_amount) where status=pending |
| entitlement_db | Entitlement | `entitlements` | — | `account_id`, `ref` by-id; unique(account_id, kind, ref) for idempotent grant |
| nailforge_db | ForgeJob | `forge_jobs` | `forge_steps`(FK job_id), `skills`(FK forge_job_id) | `account_id`, `reservation_id` by-id refs to other services (no cross-db FK) |
| (every db) | — | `outbox` | — | transactional outbox per service db |

**Cross-service FK rule**: NO cross-database foreign keys, NO cross-db joins (database-per-service). Cross-BC references (`account_id`, `order_no`, `product_id`, `reservation_id`) are stored as plain id columns and reconciled via events. Money = `decimal`/string columns; Credits = `bigint`; status = string enum constants.

---

## 3. test_handoff  (target: test_forge · medium=yaml_schema)

```yaml
test_handoff:
  invariant_test_scenarios:
    wallet:
      - "reserve N when available<N  => error, no state change"
      - "reserve then commit         => balance-=N, reserved back to 0, ledger has -N entry"
      - "reserve then release        => reserved back to 0, balance unchanged, no ledger debit"
      - "reserve twice same refNo    => second is no-op, returns same reservationId (idempotent)"
      - "credit same refNo twice      => second is no-op (idempotent), balance credited once"
      - "balance never goes < 0 under any sequence"
      - "reserved never exceeds balance (property test over random op sequences)"
    order:
      - "markPaid twice              => second no-op, single OrderFulfilled emitted"
      - "fulfill before paid         => rejected (status machine)"
      - "amount equals product snapshot price at place time, not current catalog price"
    payment_intent:
      - "settle with wrong amount    => rejected (amount-match)"
      - "settle with bad signature   => rejected before any state change"
      - "settle twice                => second no-op (settle-once)"
      - "two pending intents never share the same locked_amount (AmountLock uniqueness)"
    forge_job:
      - "reserve fails (no credits)  => job=rejected, never enters forging, user gets 402"
      - "pipeline success            => commit reservation, job=done, SkillForged emitted"
      - "pipeline failure            => release reservation, job=failed, credits not charged"
      - "status machine rejects illegal transitions (done->forging etc.)"
    entitlement:
      - "grant same (accountId,ref) twice => idempotent (one entitlement)"
      - "subscription active iff now within validity Period; expired => isActive=false"
      - "course is perpetual (isActive always true once granted)"
  domain_event_assertion_fixture:
    metadata_required: [event_id, occurred_at, causation_id, correlation_id, version]
    assertions:
      - "every emitted event is past-tense named (regex: ^[A-Z][A-Za-z]+(ed|d)$ family) and immutable"
      - "recharge saga emits in order: OrderPlaced -> PaymentIntentCreated -> PaymentSettled -> OrderFulfilled -> {WalletCredited|CourseGranted|SubscriptionGranted}"
      - "forge saga (success): ForgeRequested -> CreditsReserved -> CreditsCommitted -> ForgeCompleted -> SkillForged"
      - "forge saga (failure): ForgeRequested -> CreditsReserved -> CreditsReleased -> ForgeFailed"
      - "correlation_id constant across one saga (== orderNo or forgeJobId); causation_id chains cause->effect"
      - "consumers are idempotent: replaying any event yields no duplicate side effect (keyed by event_id/ref_no)"
      - "outbox row written in same tx as aggregate Save; relay marks sent_at after JetStream ack"
```
