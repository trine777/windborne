# Windborne · External-System + Database Interaction Layer

> Companion doc for the four interaction diagrams in this directory. This layer is **additive** over the
> code-logic diagrams in `raw_source/` (container_v2 / seq_recharge_v2 / seq_forge / seq_payout / ...). It does
> NOT redraw the inter-service code logic; it adds the **external-system protocols** and the **database +
> outbox** dimension (db lifelines, transaction boundaries, idempotency floors, relay).
>
> - Forged with `technical_diagram_forge.S0.1` · caller_family = ddd_design_forge · audience = engineer + ops.
> - Grammar = mermaid (rendered clean with mermaid-cli, exit 0, see §5). a6 hard checks pass (no U+00B7, no
>   stray semicolons, no arrow glyph in labels). Events are past-tense.
> - Source of facts: `TECH_DESIGN.md` §2/§3/§4/§5/§6 · `ENGINEERING_LOGIC.md` · `ddd/handoffs/handoffs_delta_v3.md`
>   · `ddd/ddd_contract_delta_v3.yaml` · `ddd/design_doc.md` §7 · `ddd/design_doc_delta_v2.md` ·
>   `ddd/repositories/*.yaml`. NOTHING below is invented — see §4 edge-fidelity.

## 1. Files in this layer

| File | Type | Covers |
|---|---|---|
| `deployment_topology.mmd` | deployment_topology (flowchart) | Web to Gateway to 7 services, one Postgres db node per service with key tables + per-service outbox, NATS JetStream with relay, all 7 external systems, edges typed REST sync / NATS async / ACL port / DB conn / outbox relay |
| `db_interaction_recharge.mmd` | data_flow (sequence) | Recharge saga with db lifelines + V免签/BTCPay external lifeline + outbox + relay; explicit UNIQUE(account_id, ref_no) idempotency lookup and BEGIN/COMMIT on the wallet credit |
| `db_interaction_forge.mmd` | data_flow (sequence) | Forge saga with account_db + forge_db lifelines + LLM/Sandbox/Object-Store external lifelines + outbox; reservation held -> committed | released terminal-state guard; TTL sweep cascade |
| `external_systems.mmd` | sequence_uml | One block per external system: protocol + signature/verify + ACL port name + failure handling |
| `data_interaction_doc.md` | h2_sectioned_markdown | This document (DB schema-per-service, external protocol table, transaction+outbox discipline, edge-fidelity, self-audit) |

## 2. Database schema-per-service (database-per-service Postgres)

No cross-database FK and no cross-database join (TECH_DESIGN §6). `order_no` / `ref_no` / `intent_id` /
`payout_no` / `refund_no` are plain id columns reconciled via events. The **outbox** column below is the
transactional-outbox table each service writes in the same transaction as its aggregate save; a relay poller
publishes it to NATS and stamps `sent_at` (design_doc §7).

| Service db | Tables (key columns / constraints) | Source |
|---|---|---|
| `account_db` | `accounts`, `identities` (UNIQUE(provider, provider_uid)), `credentials` (argon2 hash), `wallets` (balance, reserved), `credit_ledgers` (delta, reason, ref_no · **UNIQUE(account_id, ref_no)** hard idempotency floor), `reservations` (state held|committed|released terminal, expires_at), `nonces` (single-use, may be Redis TTL), `outbox` | TECH_DESIGN §2/§3.3 · handoffs_delta_v3 §2 · ddd_contract_delta_v3 idempotency_invariants |
| `commerce_db` | `products` (incl credits_pack / course / subscription / file), `orders` (status placed\|paid/fulfilled\|expired), `outbox` | TECH_DESIGN §2 · handoffs_delta_v3 §2 |
| `payment_db` | `payment_intents` (status created\|settled\|expired\|mismatched, expected_amount, paid_amount, mismatch_kind), `amount_locks` (unique-tail amount-as-key, ttl), `payouts` (payout_no PK/UNIQUE, to_address, state, tx_hash, confirmations), `refunds` (refund_no PK/UNIQUE, rail usdt\|wechat), `outbox` | TECH_DESIGN §2/§4 · handoffs_delta_v3 §2 |
| `entitlement_db` | `entitlements` (course / subscription expiry / asset perpetual), `outbox` | TECH_DESIGN §2 · handoffs_delta_v3 §2 |
| `forge_db` | `forge_jobs` (status pending\|forging\|done\|failed\|rejected, reservation_id, skill_id), `forge_steps` (step intake/parse/generate/validate/package, status, log, ms), `skills` (manifest jsonb, artifact_ref), `outbox` | ENGINEERING_LOGIC §1.2 · TECH_DESIGN §2 |
| `discovery_db` | `skill_index` (status gains retired), `recommendation_log`, `outbox` | design_doc_delta_v2 §(D) · handoffs_delta_v3 §2 |

> gateway has **no database** (stateless: JWT verify, route, rate-limit).

## 3. External systems — protocol / direction / signature / failure

All external hops cross a **Domain-layer ACL port**; the domain package imports no SDK (adapter lives in
`<svc>/infra`). Direction: `out` = windborne calls out, `in` = external calls in (callback/webhook).

| External system | ACL port | Direction | Protocol | Signature / verify | Failure handling |
|---|---|---|---|---|---|
| V免签 (WeChat collect) | `Provider` (Payment) | out + in | `createOrder(payId, type, price decimal, param, notifyUrl, returnUrl, sign)`; `notify` GET callback | `md5(payId + param + type + price + reallyPrice + key)` == `sign`; **must return literal `success`** (UTF-8, not HTTP 200); **amount-as-key** (unique tail in `amount_locks`) | sign mismatch -> do NOT return success (server re-notifies) + log/alert; amount mismatch -> quarantine (never settle); monitor App availability single point -> watchdog heartbeat; NO refund API (WeChat refund = manual desk) |
| BTCPay (USDt TRC20 collect) | `Provider` (Payment) | out + in | `POST /api/v1/stores/{storeId}/invoices {amount, currency, metadata.orderId}`; webhook | `BTCPAY-SIG = sha256=HMAC_SHA256(rawBody, webhookSecret)` computed on **raw bytes**, constant-time compare; act only on `InvoiceSettled` | HMAC mismatch -> 400; ignore `InvoiceCreated`; find order by `metadata.orderId` |
| TRON (USDT payout) | `PayoutProvider` (Payment) | out | sign + broadcast TRC20 transfer; poll worker `GetConfirmations`; `Rebroadcast` on drop | `tx_hash` is the on-chain idempotency anchor; preflight hot-wallet balance + address risk | insufficient -> Fail(insufficient_hot_wallet); flagged/cap -> Freeze(address_flagged); dropped past max rebroadcast -> Fail(broadcast_failed); **hot wallet debited exactly once, only on confirmed** |
| WeChat OAuth (login) | `WeChatProvider` (Account) | out | web authorize (snsapi_userinfo) then `Exchange(code)` | returns `openid` (+ `unionId`); identity decoupled from collect | `linkIdentity` to a (provider, provider_uid) owned by another account -> 409 IdentityConflict |
| Memory System (recall) | `RecallPort` (Discovery) | out | embed + vector recall -> CandidateSkill set | adapter has retry + circuit-breaker + per-intent cache | open breaker / RecallError -> fail-closed (RecommendationUnavailable) |
| World-Model (rerank) | `RerankPort` (Discovery) | out | intent to capability reasoning -> ranked + reason per item | reason-per-item invariant preserved | RerankError -> fail-closed (RecommendationUnavailable, NOT a reasonless ranking) |
| Object Store (MinIO/S3) | `ArtifactStorePort` (Forge write) + `ObjectStorePort` (Entitlement read) | out | `PutObject(artifact)` -> artifact_ref; `SignGetURL(assetRef)` -> presigned GET | distinct ports per direction | download race: grant in flight -> 202 + Retry-After; never purchased -> 403 |

## 4. Transaction + outbox discipline (the dual-write fix)

State-based aggregates on Postgres face the dual-write problem (a crash between db-commit and broker-publish
loses the event). The design (ddd `design_doc.md` §7 ADR-004) solves it with the **transactional outbox**:

1. **Save aggregate + INSERT outbox in ONE transaction.** Each service repo `Save()` upserts the aggregate
   row(s) AND inserts the pulled domain events into its `outbox` table, then COMMITs atomically. Drawn in the
   diagrams as `BEGIN ... INSERT outbox (...) ... COMMIT`.
2. **A separate relay polls the outbox** (`WHERE sent_at IS NULL`), publishes each row to NATS JetStream, and
   stamps `sent_at`. Drawn as the `Outbox Relay` lifeline / the `outbox relay` dotted edges.
3. **Consumers are idempotent** (at-least-once delivery): effectively-once via id dedup.

Two idempotency floors are drawn **explicitly** (not narrated):

- **Recharge credit** — `account_db`: `SELECT 1 FROM credit_ledgers WHERE account_id AND ref_no` (fast path) +
  the hard floor `UNIQUE(account_id, ref_no)` on `credit_ledgers`. A duplicate `OrderFulfilled` re-delivery hits
  the unique constraint -> no double-credit (handoffs_delta_v3 idempotency_tests "DUPLICATE DELIVERY
  DOUBLE-CREDIT").
- **Forge reserve/commit/release** — terminal-state guard: `reservations.state` held -> committed | released
  (both terminal). A `Commit` on an already-released reservation is **REJECTED (ErrResNotHeld), never debits**
  (the late-commit-after-release fix); symmetric for `Release` after committed. Drawn as the `SELECT
  reservations WHERE id [guard]` note before each transaction.

## 5. Edge-fidelity (key edges traced to L2, confirm nothing invented)

| Diagram edge / fact | L2 source | Verdict |
|---|---|---|
| Web to Gateway REST sync (bearer JWT), Gateway injects X-Account-Id | TECH_DESIGN §1/§3.2, ENGINEERING_LOGIC §2.gateway | faithful |
| Forge to Account REST sync wallet reserve/commit/release | TECH_DESIGN §3bis, ENGINEERING_LOGIC §1.1 | faithful |
| Commerce to Payment REST sync CreateIntent(order) | TECH_DESIGN §4 Provider, ENGINEERING_LOGIC §2.commerce | faithful |
| Discovery to Commerce REST sync (recommend top-N to file purchase) | design_doc_delta_v2, container_v2.mmd | faithful |
| Per-service db nodes + table lists | TECH_DESIGN §2 table, ENGINEERING_LOGIC §1.2/§2, handoffs_delta_v3 §2 | faithful |
| `UNIQUE(account_id, ref_no)` on credit_ledgers | handoffs_delta_v3 §2 + idempotency_concrete (ADR-008) | faithful (verbatim) |
| `amount_locks` unique-tail amount-as-key | TECH_DESIGN §4.1, handoffs_delta_v3 §2 | faithful |
| `payment_intents` states created\|settled\|expired\|mismatched; paid_amount, mismatch_kind | handoffs_delta_v3 §2 payment_intent_v3 (ADR-010) | faithful |
| `payouts` (payout_no UNIQUE, tx_hash, confirmations), confirm-once debit | handoffs_delta_v3 §2 + payout (ADR-009) | faithful |
| reservations terminal-state guard (Commit on released -> ErrResNotHeld) | handoffs_delta_v3 idempotency_concrete.terminal_state_guard | faithful |
| Save aggregate + INSERT outbox same tx; relay marks sent_at | design_doc.md §7 (GormWalletRepository comment) + ADR-004 | faithful |
| V免签 md5 sign + return literal success + decimal price + amount-as-key | TECH_DESIGN §4.1 | faithful (verbatim契约) |
| BTCPAY-SIG = HMAC_SHA256(raw bytes, secret), act on InvoiceSettled | TECH_DESIGN §4.2 | faithful (verbatim契约) |
| TRON sign/broadcast/poll confirmations, PayoutProvider port | TECH_DESIGN §4.3, handoffs_delta_v3 payout, ddd_contract_delta_v3 payout_governance.acl | faithful |
| WeChatProvider Exchange(code) -> openid+unionId; 409 IdentityConflict | TECH_DESIGN §3.1, handoffs_delta_v3 account_identity | faithful |
| RecallPort (Memory) + RerankPort (World-Model), fail-closed | design_doc_delta_v2, ddd_contract_delta_v3 rerank_degradation_policy | faithful |
| ArtifactStorePort.PutObject (Forge write) + ObjectStorePort.SignGetURL (Entitlement read) | design_doc_delta_v2, container_v2.mmd D6 | faithful |
| nonces table / NonceStore single-use anti-replay (may be Redis TTL) | handoffs_delta_v3 §2 nonces + account_identity ports | faithful |

**Honest caveats (no fabrication, but derived not verbatim):**
- The literal table name `outbox` is **derived from the documented outbox pattern** (design_doc §7 describes
  "INSERT outbox rows" and a relay that "marks sent_at" but does NOT give a per-service table name). It is drawn
  as `<svc>_db.outbox` consistently; this is a naming choice over a real, documented mechanism, not an invented
  interaction.
- `recommendation_log` is named per design_doc_delta_v2 §(D) "own db: skill_index + recommendation_log".
- Column lists are abbreviated to key columns for legibility; exact column sets are owned by
  `database_engine_forge` (handoffs_delta_v3 database_handoff). No table or external protocol outside the L2
  facts above was introduced.
- Tuning constants (intent TTL, amount-slot pool size, payout confirmation threshold, nonce TTL, download
  Retry-After) are modeled as policy, not drawn as fixed numbers (design_doc_delta_v3 omissions).

## 6. a7 Self-audit (honest per-group pass / partial / fail — no fake 100%)

| Audit group | Check | Verdict | Note |
|---|---|---|---|
| semantic | diagram_type matches intent (deployment_topology + data_flow + sequence) | pass | matches the three requested types |
| semantic | abstraction level coherent for ops/engineer | pass | topology = ops altitude, db sequences = engineer altitude |
| visual | node/edge count within budget | partial | deployment_topology ~20 nodes (Web+GW+6 svc+6 db+1 bus+7 ext) exceeds the 15-node default budget; intentional — it is the single whole-system view the brief asked for, kept legible by subgraph + classDef grouping |
| visual | shape assignments consistent | pass | cylinder=db, hexagon=bus, dashed=external, rect=service |
| visual | color not the only semantic carrier | pass | every edge also carries a text label (REST sync / NATS async / ACL port / DB conn / outbox relay) |
| renderer | grammar syntax valid | pass | mermaid-cli rendered all 4 to SVG, exit 0 (deployment 77 KB, recharge 72 KB, forge 76 KB, external 74 KB) |
| renderer | fallback chain documented | partial | mermaid is primary; ascii/plantuml fallback noted in skill contract, not separately produced here |
| failure_mode | mid_dot_in_label absent (U+00B7 ★) | pass | grep -P scan = 0 across all 4 files |
| failure_mode | unescaped_special_chars / stray semicolon absent | pass | flowchart has no semicolon outside classDef; sequence labels clean |
| failure_mode | arrow glyph (U+2192) in label absent | pass | grep scan = 0 |
| failure_mode | cyclic_dependency | pass | recharge/forge are acyclic sequences; topology bus fan-out is pub/sub, not a logic cycle |
| failure_mode | orphan_node absent | pass | every node has at least one edge |
| metadata | legend provided | pass | embedded legend block in every .mmd + this doc |
| metadata | title block provided | pass | header comment block (file, caller, grammar, audience) in every .mmd |
| accessibility | AAA contrast proof | partial | reused the v2 palette; no external contrast verifier run here (do_not_cite per Pi3) |
| fidelity | edges traced to L2, no fabrication | pass | §5 maps every key edge; 3 derived-not-verbatim items disclosed honestly |

**Overall verdict: partial** — diagrams render clean and are faithful to L2, with two honest `partial` items
(deployment node-count over the default budget by design, and accessibility contrast not externally verified).
This is a real partial, not a disguised 100%.
