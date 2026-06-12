# Windborne · Handoff Artifacts — L2 gap-fix v3 (idempotency / payout / amount / account / refund)

> ⚠️ **v0.2 前历史 handoff（已被 v0.2 修订，2026-06-11 标注）**: 本文为 ddd 历史层留痕，未删改。refund 域已整体废弃出 v0.2（`ddd/design_doc_delta_v4.md` §2.2）；§3 测试用旧字面量 `OrderFulfilled(kind=credits_pack)` 已被 **D7 锁定形态**取代（`{kind=credits, ref=order_no, amount_rmb}`，无 `credits` 字段——event_wire_spec §5 + delta_v4 §3）。冲突处以权威链为准：delta_v4 ＞ 2026-06-10 实现入口（`MICROSERVICE_BACKEND_SCOPE.md` + `eng_spec/`）。codegen 不得以本文为基。

> ADDITIVE over `handoffs/handoffs.md` (v1) + `handoffs/handoffs_delta.md` (v2). v1/v2 handoffs UNCHANGED.
> Downstream consumers: backend_code_forge / database_engine_forge / test_forge.
> media: backend_code_handoff = yaml_schema · database_handoff = markdown_table · test_handoff = yaml_schema.
> KEY: idempotency is a CONCRETE design (DB unique + ledger dedup + terminal-state guard), NOT a stub.
> External systems (TRON / WeChat / Memory / WM / object-store) are reached ONLY via Domain-layer ACL ports;
> the relevant domain package imports NO SDK.

---

## 1. backend_code_handoff  (target: backend_code_forge · medium=yaml_schema)

```yaml
backend_code_handoff_v3:
  language: go
  layering: hexagonal_ports_adapters   # unchanged

  # ── GAP-1 idempotency: REPLACE the v1 stubs with concrete dedup (ADR-008) ──
  idempotency_concrete:
    replace_stubs:
      file: "design_doc.md §7 Wallet"
      remove: ["func (w *Wallet) seenRef(RefNo) bool { return false }", "func (w *Wallet) findByRef(RefNo) *Reservation { return nil }"]
      implement_as:
        seenRef: "indexed lookup: SELECT 1 FROM credit_ledger WHERE account_id=$1 AND ref_no=$2 (loaded into the hydrated Wallet by the repo, checked in-memory on the loaded set)"
        findByRef: "lookup the live reservation whose ref_no=$ref (hydrated set + ledger); return it for the idempotent Reserve no-op"
    db_unique: "ALTER TABLE credit_ledger ADD CONSTRAINT uq_ledger_acct_ref UNIQUE(account_id, ref_no)  # hard floor"
    repo_behavior: "on duplicate (account_id, ref_no) insert -> catch unique violation, return the PRIOR event as a no-op (NOT an error to the caller)"
    terminal_state_guard:   # ★ the late-commit-after-release fix
      reservation_states: "held -> committed | released (committed/released terminal)"
      commit_guard: "Commit(rid): if reservation.state == released -> return ErrResNotHeld (REJECT, never debit). if committed -> idempotent no-op (return prior CreditsCommitted)."
      release_guard: "Release(rid): if reservation.state == committed -> return ErrResNotHeld. if released -> idempotent no-op."
    payout_idempotency: "unique(payout_no); Payout.request(payoutNo) returns prior state on replay; txHash = broadcast anchor"

  # ── GAP-Y payout aggregate (ADR-009) ──
  payout:
    package: payment/domain
    root: Payout
    state_machine: "requested -> signing -> broadcast -> confirmed | failed | frozen"
    behavior_methods:
      - "Request(payoutNo PayoutNo, to ChainAddress, amt Money) (PayoutRequested, error)  # INV idempotent by payoutNo"
      - "MarkSigning() ; MarkBroadcast(tx TxHash) (PayoutBroadcast, error)"
      - "Confirm(confirmations int) (PayoutConfirmed, error)  # INV debit hot wallet exactly once HERE"
      - "Fail(reason PayoutFailReason) (PayoutFailed, error)  # reason in {insufficient_hot_wallet, signing_error, broadcast_failed}"
      - "Freeze(reason) (PayoutFrozen, error)                 # reason=address_flagged"
    forbidden: [public_setters]
    acl_port: "PayoutProvider (payment/domain) -> TronPayoutAdapter (payment/infra). Domain imports NO TRON SDK."
    preflight: "before signing: check hot-wallet balance (else Fail insufficient_hot_wallet) + address risk/cap (else Freeze)"
    confirm_poll: "GetConfirmations loop with Rebroadcast(backoff); on max retries -> Fail broadcast_failed"

  # ── GAP-S + GAP-R amount loss-cluster (ADR-010) ──
  payment_intent_v3:
    package: payment/domain
    root: PaymentIntent
    added_states: [expired, mismatched]
    added_methods:
      - "Expire() (PaymentIntentExpired, error)               # TTL sweep; releases AmountLock"
      - "Quarantine(paid Money, kind MismatchKind) (PaymentAmountMismatched, error)  # underpay|overpay|wrong_slot; NEVER settle"
    allocator: "AmountAllocator.Assign(): if tail pool full -> return ErrAmountSlotExhausted (do NOT reuse a tail)"
    consumer_commerce: "on PaymentIntentExpired -> Order.expire() (placed -> expired), free slot; idempotent by intentId"

  # ── S1 account/identity interactions (ADR-011) ──
  account_identity:
    package: account/domain
    login_flows:
      - "password: Account.verifyPassword(constant-time)"
      - "wallet: issueChallenge -> NonceStore.issue ; verify -> NonceStore.consumeOnce + recover signer == address"
      - "wechat: WeChatProvider.Exchange(code) -> Identity{wechat, openid, unionId}"
    added_methods:
      - "Account.register(identity) (AccountRegistered, error)  # INV unique(provider, providerUid)"
      - "Account.linkIdentity(identity) (IdentityLinked, error) # INV global unique; 409 IdentityConflict if owned by another account; idempotent if same account"
      - "Account.suspend()  # active -> suspended; suspended cannot authenticate"
    ports:
      - "NonceStore (account/domain): Issue(address)->Nonce ; ConsumeOnce(address, nonce)->error  # single-use anti-replay"
      - "WeChatProvider (account/domain): Exchange(code)->WeChatIdentity  # ACL; account/infra adapter holds the SDK"

  # ── S2 refund saga (ADR-012 contract) ──
  refund:
    package: payment/domain
    root: RefundRequest
    state_machine: "requested -> (usdt: via Payout | wechat: manual) -> settled(Refunded) | failed(RefundFailed)"
    methods:
      - "Open(refundNo, orderNo, reason) (RefundRequested, error)  # INV idempotent by refundNo; order settled|quarantined"
      - "Settle() (Refunded, error)  # INV settle-once"
      - "Fail(reason) (RefundFailed, error)"
    rail_usdt: "createPayout(payoutNo=refundNo, ...) -> on PayoutConfirmed -> RefundRequest.settle()"
    rail_wechat: "emit manual desk task; on operator confirmation -> RefundRequest.settle()"

  # ── GAP-X download race (ADR-013) ──
  download_race:
    package: entitlement/app
    issue_download: |
      issueDownload(accountId, assetRef):
        if activeAssetEntitlement(accountId, assetRef): sign URL + emit AssetAccessIssued       -> 200/302
        elif paidFileOrderInFlight(accountId, assetRef): return DownloadPending + Retry-After    -> 202
        else: 403
    note: "paidFileOrderInFlight = a settled file Order whose AssetGranted has not yet been observed (by-id read, no entity coupling)"

  # ── S2 sweeps + cascade ──
  sweeps_and_cascade:
    forge_ttl_linkage: "Wallet TTL sweep emits CreditsReleased(cause=ttl_sweep); Forge consumes -> ForgeJob.fail(reason=ttl_release) (forging -> failed); idempotent by reservationId"
    subscription_expiry: "Entitlement expiry scan -> Entitlement.expire() (active -> expired) -> SubscriptionExpired{entitlementId}; consistent with other TTL sweeps"
    skill_unpublish: "Skill.unpublish() -> SkillUnpublished{skillId}; Commerce delists Product(kind=file); Discovery SkillIndex.retire(); in-flight orders honored; granted asset entitlements NOT revoked"
    recall_resilience: "RecallPort adapter: retry + circuit-breaker + per-intent cache; open breaker -> fail-closed (RecommendationUnavailable)"

  repository_interface_signature_v3:
    - "type PayoutRepository interface { FindByPayoutNo(ctx, PayoutNo) (*Payout, error); Save(ctx, *Payout) error; NextPayoutId() PayoutId }"
    - "type PayoutProvider interface { Sign(ctx, ChainAddress, Money, PayoutNo) (SignedTx, error); Submit(ctx, SignedTx) (TxHash, error); GetConfirmations(ctx, TxHash) (int, error); Rebroadcast(ctx, TxHash) error }"
    - "type NonceStore interface { Issue(ctx, ChainAddress) (Nonce, error); ConsumeOnce(ctx, ChainAddress, Nonce) error }"
    - "type WeChatProvider interface { Exchange(ctx, code string) (WeChatIdentity, error) }"
    - "type RefundRepository interface { FindByRefundNo(ctx, RefundNo) (*RefundRequest, error); Save(ctx, *RefundRequest) error; NextRefundId() RefundId }"
```

---

## 2. database_handoff  (target: database_engine_forge · medium=markdown_table · DELTA v3 tables/columns/constraints)

| Service DB | Object | Change (v3) | Constraint / FK rule |
|---|---|---|---|
| account_db | `credit_ledger` | ADD `UNIQUE(account_id, ref_no)` | ★ hard idempotency floor (ADR-008); replaces v1 stub dedup |
| account_db | `reservations` | state enum `held|committed|released` (committed/released terminal) | terminal-state guard enforced in domain; a Commit on `released` rejected |
| account_db | `nonces` (or Redis) | NEW: `address, nonce, issued_at, consumed_at, expires_at` | single-use: `consumed_at` set on first ConsumeOnce; `UNIQUE(address, nonce)` |
| payment_db | `payouts` | NEW table: `payout_no PK/UNIQUE, to_address, amount, state, tx_hash NULL, confirmations, reason NULL` | ★ `UNIQUE(payout_no)` idempotency; hot-wallet debit ledger row only on confirm |
| payment_db | `payment_intents` | state enum += `expired, mismatched`; ADD `paid_amount NULL, mismatch_kind NULL` | quarantine row never settled; expiry frees AmountLock |
| payment_db | `amount_locks` | released on intent expire | exhaustion = no free tail -> ErrAmountSlotExhausted (no tail reuse) |
| payment_db | `refunds` | NEW table: `refund_no PK/UNIQUE, order_no, amount, rail(usdt|wechat), state, reason NULL` | `UNIQUE(refund_no)`; usdt refund FK-less link to a `payouts` row via payout_no=refund_no |
| commerce_db | `orders` | status enum += `expired` | on PaymentIntentExpired -> Order placed -> expired; in-flight unpublished-skill orders still honored |
| entitlement_db | `entitlements` | subscription rows get expiry scan | SubscriptionExpired moves active -> expired; asset rows stay perpetual |
| discovery_db | `skill_index` | `status` gains `retired` | SkillUnpublished -> retire (drop from recall candidate set) |

**DELTA v3 cross-service rules**: NO cross-database FK/join (unchanged). `payout_no` / `refund_no` / `ref_no` /
`intent_id` are plain id columns reconciled via events. The TRON `tx_hash` and on-chain state live on the
external chain — `payouts.tx_hash` stores only the anchor handle. NonceStore may be Redis (TTL-native) or a db
table; either way single-use is enforced.

---

## 3. test_handoff  (target: test_forge · medium=yaml_schema)

```yaml
test_handoff_v3:
  idempotency_tests:   # ★ the headline closures
    - "DUPLICATE DELIVERY DOUBLE-CREDIT: deliver OrderFulfilled(kind=credits_pack) TWICE with same ref_no => wallet credited ONCE (unique(account_id, ref_no) + ledger dedup); second is a no-op returning prior WalletCredited"
    - "DUPLICATE RESERVE: Reserve TWICE with same ref_no(jobId) => one reservation; second returns the prior CreditsReserved"
    - "★ LATE-COMMIT-AFTER-RELEASE: Reserve -> TTL sweep Release (reservation=released) -> later Commit(rid) => REJECTED ErrResNotHeld, wallet NOT debited (terminal-state guard)"
    - "COMMIT TWICE: Commit(rid) twice => debit once; second is idempotent no-op"
    - "RELEASE-AFTER-COMMIT: Release(rid) after committed => ErrResNotHeld (rejected)"
    - "DB FLOOR: bypass the app lookup, insert duplicate (account_id, ref_no) directly => unique violation rolls back (no double row)"
  payout_tests:   # ADR-009
    - "PAYOUT FAIL insufficient hot wallet: request with balance < amount => failed(insufficient_hot_wallet), hot wallet NOT debited"
    - "PAYOUT FAIL broadcast: provider drops tx past max rebroadcast retries => failed(broadcast_failed), not debited"
    - "PAYOUT FROZEN: flagged/over-cap address => frozen(address_flagged), operator review, not debited"
    - "PAYOUT CONFIRM debits once: broadcast -> confirmations>=threshold => confirmed, hot wallet debited EXACTLY once"
    - "PAYOUT IDEMPOTENT: request same payout_no twice => one payout; second returns prior state"
    - "ACL purity: payment/domain has ZERO import of the TRON SDK (import-boundary lint); only TronPayoutAdapter (infra) imports it; recoverable via fake PayoutProvider"
  amount_quarantine_tests:   # ADR-010
    - "★ AMOUNT QUARANTINE underpay: sig-valid webhook paying less than expected => mismatched(quarantine) + PaymentAmountMismatched(underpay); NOT settled, NOT credited"
    - "AMOUNT QUARANTINE overpay: pay more => quarantine(overpay); operator may refund excess (refund saga); matched part may settle; never silent"
    - "AMOUNT QUARANTINE wrong_slot: payment on a tail not owned by this intent => quarantine(wrong_slot)"
    - "INTENT EXPIRY: unpaid intent past TTL => expired + PaymentIntentExpired; Order placed -> expired; amount slot freed"
    - "SLOT EXHAUSTION: fill the unique-tail pool with pending intents => new order rejected ErrAmountSlotExhausted (retryable), no tail reuse"
  account_identity_tests:   # ADR-011
    - "★ NONCE REPLAY: replay a wallet signature with an already-consumed nonce => 401 replay rejected (NonceStore.consumeOnce burns it)"
    - "NONCE EXPIRY: verify with an expired nonce => rejected"
    - "★ IDENTITY CONFLICT: linkIdentity to a (provider, providerUid) owned by another account => 409 IdentityConflict (no merge)"
    - "LINK IDEMPOTENT: link an identity already on this account => 200 no-op"
    - "SUSPENDED LOGIN: suspended account login => 403 (cannot authenticate)"
    - "WECHAT ACL purity: account/domain has ZERO import of the WeChat SDK; only WeChatOAuthAdapter (infra)"
  rerank_degradation_tests:   # ADR-012
    - "RERANK FAIL fail-closed: RerankPort errors => recommend() returns RecommendationUnavailable (NOT a reasonless ranking); IntentSubmitted still recorded; DirectLinkPurchase still works"
    - "INVARIANT SELF-CONSISTENCY: a returned Recommendation ALWAYS has a reason per item; a degraded result is the distinct UnrankedCandidates type (unranked=true), never a reasonless Recommendation"
    - "RECALL FAIL: RecallPort errors => RecommendationUnavailable(recall_error); direct-link unaffected"
  download_race_tests:   # ADR-013
    - "★ DOWNLOAD RACE: paid file Order, AssetGranted not yet observed => issueDownload returns 202 DownloadPending + Retry-After (NOT 403)"
    - "NEVER PURCHASED: no entitlement and no paid order => 403"
    - "ENTITLED: active asset entitlement => sign URL + AssetAccessIssued (fast path, no 202)"
  sweep_cascade_tests:   # S2
    - "★ FORGE TTL LINKAGE (GAP-T): CreditsReleased(cause=ttl_sweep) => Forge consumes => ForgeJob forging -> failed (dead state killed); idempotent by reservationId"
    - "SUBSCRIPTION EXPIRY: expiry scan => SubscriptionExpired => Entitlement active -> expired"
    - "SKILL UNPUBLISH CASCADE: SkillUnpublished => Commerce Product not purchasable + Discovery SkillIndex retired; in-flight order honored; granted asset entitlement NOT revoked"
  cross_consumer_ordering_tests:   # S2
    - "CAUSATION: a consumed-then-emitted event sets causation_id = source event_id; correlation_id threads the saga"
    - "INDEPENDENT FAN-OUT: SkillPublished reaching Commerce and Discovery are independent; neither blocks the other; both idempotent"
    - "OUT-OF-ORDER: AssetAccessIssued attempted before AssetGranted observed => treated as not-ready (202), never an error"
  refund_tests:   # S2
    - "REFUND USDT: RefundRequested(rail=usdt) => Payout(payoutNo=refundNo) => PayoutConfirmed => Refunded; idempotent by refund_no"
    - "REFUND WECHAT: RefundRequested(rail=wechat) => manual desk => operator confirm => Refunded"
    - "REFUND IDEMPOTENT: open same refund_no twice => one refund; settle-once"
  domain_event_assertion_fixture_v3:
    metadata_required: [event_id, occurred_at, causation_id, correlation_id, version]   # same as v1
    new_events_past_tense: [PaymentIntentExpired, PaymentAmountMismatched, PayoutRequested, PayoutBroadcast, PayoutConfirmed, PayoutFailed, PayoutFrozen, AccountRegistered, IdentityLinked, SubscriptionExpired, SkillUnpublished, RefundRequested, Refunded, RefundFailed]
    correlation_anchors: { payout: payoutNo, refund: refundNo, intent_expiry: intentId, forge_ttl: reservationId }
```
