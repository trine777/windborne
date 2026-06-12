---
# a2 distill_ubiquitous_language · L2 gap-fix v3 · output · medium=markdown_dl
# ADDITIVE over glossary/glossary.md (v1, 30 terms) + glossary/glossary_delta.md (v2, 10 terms).
# v1 + v2 terms are UNCHANGED. This file adds the v3 gap-fix terms.
artifact: ubiquitous_language_glossary_delta_v3
family: ddd_design_forge
session: windborne
envelope:
  producer: claude-opus-4-8
  produced_at: "2026-06-09T00:00:00Z"
  expires_at: "2027-06-09T00:00:00Z"
  recheck_at: "2026-12-09T00:00:00Z"
  source_kind: design_synthesis
  audience: [business_expert_glossary_signer, domain_architect, backend_engineer_implementing_ddd, tech_lead_reviewing_aggregate]
  confidence: 0.80
scope_meta:
  base_glossary: "glossary/glossary.md (30 v1) + glossary/glossary_delta.md (10 v2)"
  delta_terms: 14
  total_terms_after_delta_v3: 54
  expert_signed_terms: 0   # still single founder; v3 core terms tagged do_not_cite, NOT falsely expert_signed
  drift_risk_terms_delta_v3: 2   # Payout, Refund (>=3 synonyms in the wild)
relevant_standards:
  - { name: "Evans Context Mapping (ACL for external systems)", source_kind: llm_inference, do_not_cite: true }
  - { name: "Vernon Effective Aggregate Design (terminal-state invariants)", source_kind: llm_inference, do_not_cite: true }
note: >
  Pi3 — single founder = no external business-expert signer. v3 core-domain terms are tagged
  source_kind=user_testimony (cite=do_not_cite, drawn from the locked L1 ARCHITECTURE.md §0/§5),
  NOT falsely expert_signed. drift_risk delta terms list aliases_forbidden to fight drift.
---

# Windborne · Ubiquitous Language Glossary — L2 gap-fix v3 (14 new terms)

Definition list (additive over the 30 v1 + 10 v2 terms). Each term: **definition** · context (BC) · synonyms_used_in_wild · aliases_forbidden · source_kind · confidence.

## Payment BC — Payout (DELTA v3 · GAP-Y)

Payout
: An outbound USDT transfer from the station hot wallet to an external TRON address — a first-class L1 P1 capability (对外代付). Modeled as an aggregate with state machine `requested -> signing -> broadcast -> confirmed | failed | frozen`. The hot wallet is debited only on `confirmed`. Idempotent by `PayoutNo`.
: **context** Payment · **synonyms_used_in_wild** 代付, 提现, 转出, withdrawal, send-out (DRIFT, >=3) · **aliases_forbidden** Refund (a refund is a Payout USE-CASE but the concept is the return of a payment, not the rail), Withdrawal (no user-initiated withdrawal balance product in scope), PaymentIntent (that is inbound collection, opposite direction) · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.8

PayoutProvider
: The Domain-layer ACL port abstracting TRON signing + broadcast + confirmation polling for a Payout. Methods: `Sign / Submit -> txHash / GetConfirmations / Rebroadcast`. The Payment domain NEVER imports the TRON SDK; the `TronPayoutAdapter` lives in `payment/infra`.
: **context** Payment · **synonyms_used_in_wild** TRON 适配器, 链上代付端口, payout adapter · **aliases_forbidden** TronClient/SDK (the SDK is the adapter detail, not the domain port), Wallet (the on-chain hot wallet is operated through this port, it is not this port) · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.8

PayoutNo
: The business idempotency key of a Payout (`unique payout_no`). A re-request with the same PayoutNo is a no-op returning the prior payout state; the on-chain `txHash` is the broadcast-level idempotency anchor.
: **context** Payment · **synonyms_used_in_wild** 代付单号, payout id · **aliases_forbidden** TxHash (txHash is the chain anchor, distinct from the business key; one PayoutNo maps to at most one confirmed txHash) · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.82

HotWallet
: The station-operated on-chain balance from which Payouts are sent. A Payout to `failed` (insufficient HotWallet) or `frozen` never debits it; debit happens only at `confirmed`.
: **context** Payment · **synonyms_used_in_wild** 热钱包, 出款钱包, payout wallet · **aliases_forbidden** Wallet (the in-domain credits Wallet is a different aggregate in Account BC; HotWallet is the on-chain USDT balance) · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.78

PayoutFrozen
: The terminal-pending Payout state (and its event) when the destination address is risk-flagged or over a policy cap (Tether/USDT address freeze). Awaits an operator decision; funds are not debited.
: **context** Payment · **synonyms_used_in_wild** 冻结, 地址冻结, frozen payout · **aliases_forbidden** PayoutFailed (failed = no debit due to balance/broadcast/signing; frozen = held due to address risk, operator-resolvable) · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.78

## Payment BC — Amount loss-cluster (DELTA v3 · GAP-S + GAP-R)

PaymentIntentExpired
: The past-tense event emitted when a TTL sweep moves an unpaid PaymentIntent `created|processing -> expired`. Consumed by Commerce to move `Order placed -> expired`, which releases the amount slot back to the pool. Idempotent by `intentId`.
: **context** Payment (emitted) -> Commerce (consumed) · **synonyms_used_in_wild** 支付超时, 订单过期, intent timeout · **aliases_forbidden** PaymentFailed (expiry = nobody paid in time, NOT a failed payment), Cancelled (no user cancel action implied) · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.8

AmountQuarantine
: The handling state for a sig-valid payment whose amount does not exact-match (underpay / overpay / wrong slot): the PaymentIntent goes to `mismatched (quarantine)` and is escalated to an operator. The amount is NEVER silently credited. The matched part may settle; the excess may be refunded (ADR-012).
: **context** Payment · **synonyms_used_in_wild** 隔离, 待核对, 异常金额, manual review · **aliases_forbidden** Settled (a quarantined amount is explicitly NOT settled), Auto-credit (silent crediting is forbidden) · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.8

PaymentAmountMismatched
: The past-tense event emitted when verification finds amount/slot mismatch: `{intentId, expected, paid, kind}` where `kind ∈ {underpay, overpay, wrong_slot}`. Drives AmountQuarantine + operator escalation. Idempotent by `intentId`.
: **context** Payment · **synonyms_used_in_wild** 金额不符, 对不上, amount mismatch · **aliases_forbidden** PaymentSettled (the opposite outcome), Overpayment (overpay is one kind of mismatch, not the whole concept) · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.8

AmountSlotExhausted
: The explicit rejection when the V免签 unique-tail amount-slot pool is full (all tails taken by pending intents). A new order is rejected with a retryable busy error rather than reusing a tail (which would make two payments indistinguishable). Expired intents free slots.
: **context** Payment · **synonyms_used_in_wild** 槽位耗尽, 尾号用尽, slot full · **aliases_forbidden** RateLimited (this is slot supply exhaustion, not a rate limit policy), Sold out (no inventory concept) · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.78

## Account BC — Identity interactions (DELTA v3 · S1)

Nonce
: A single-use, short-TTL random challenge issued for wallet-signature login/link. `NonceStore.consumeOnce(address, nonce)` burns it on first use and rejects any reuse or expired value, defeating signature replay.
: **context** Account/Identity · **synonyms_used_in_wild** 挑战值, 随机数, challenge · **aliases_forbidden** Token (a nonce is a one-time challenge, not a session/access token), OTP (not a user-entered code) · **source_kind** llm_inference · **confidence** 0.82

IdentityConflict
: The 409 outcome when `linkIdentity` targets a `(provider, providerUid)` already owned by ANOTHER account. windborne does NOT silently merge or steal identities; the conflict is explicit and auditable. Linking an identity already on THIS account is an idempotent 200 no-op.
: **context** Account/Identity · **synonyms_used_in_wild** 身份冲突, 已被占用, link conflict · **aliases_forbidden** Merge (there is no automatic account merge in scope), Duplicate (it is an ownership conflict, not a duplicate row) · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.8

AccountRegistered
: The past-tense event emitted when a new Account is created via any provider (`{accountId, provider}`). Idempotent by `accountId`.
: **context** Account/Identity · **synonyms_used_in_wild** 注册, 开户, signup · **aliases_forbidden** IdentityLinked (registration creates the account; linking adds a second identity to an existing one) · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.82

IdentityLinked
: The past-tense event emitted when an additional provider identity is attached to an existing Account (`{accountId, provider, providerUid}`). Guarded by global `unique(provider, providerUid)`; conflict yields IdentityConflict.
: **context** Account/Identity · **synonyms_used_in_wild** 绑定, 关联身份, bind · **aliases_forbidden** AccountRegistered (linking is not creating), Merge (linking adds an identity, it does not merge two accounts) · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.82

## Payment BC — Refund (DELTA v3 · S2)

> ⚠️ descope 注（2026-06-11）: Refund 域已整体废弃出 v0.2（退款人工/链外处理，`ddd/design_doc_delta_v4.md` §2.2）。以下 RefundRequest 词条为 v3 历史留痕，不进 v0.2 codegen。

RefundRequest
: An operator-or-quarantine-triggered request to return a settled-or-quarantined payment (`RefundRequested -> ... -> Refunded`). Idempotent by `RefundNo`. USDT refunds REUSE the Payout rail (a refund == a payout to the payer); WeChat refunds are manual (V免签 has no refund API).
: **context** Payment · **synonyms_used_in_wild** 退款, 退回, 退还, chargeback (DRIFT, >=3) · **aliases_forbidden** Payout (a USDT refund is implemented via a Payout, but the concept is the return of a specific payment; not every payout is a refund), Cancel (cancel stops an order; refund returns money already paid) · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.78

DownloadPending
: The 202 outcome of `issueDownload` when the buyer has a paid file Order but `AssetGranted` is still in flight (eventual-consistency window). Distinct from 403 (never purchased). The client retries and succeeds once the grant lands.
: **context** Entitlement (app layer) · **synonyms_used_in_wild** 待授权, 处理中, grant in flight · **aliases_forbidden** Forbidden/403 (403 = never purchased; 202 = paid, grant pending), AssetGranted (the grant has not landed yet) · **source_kind** user_testimony (cite=do_not_cite) · **confidence** 0.8
