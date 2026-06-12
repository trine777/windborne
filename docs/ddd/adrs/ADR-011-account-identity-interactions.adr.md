# ADR-011 · Account/Identity interactions: 3-provider login, nonce anti-replay, linkIdentity conflict

**Status**: accepted
**Date**: 2026-06-09
**Source Spec**: a4 (aggregate_spec) + a6 (domain_event_spec) · L2 gap-fix v3
**Decision ID**: ADR-011

> ADDITIVE gap-fix. Closes the S1 Account/Identity interaction gap. v1 modeled the Account aggregate
> (`unique(provider, providerUid)`) but specified **no login sequences, no replay protection, no
> link-conflict path, and no account state machine**. This ADR fills the interactions.

## Context

L1 (`ARCHITECTURE.md §5`) fixes three login providers — **independent account+password / wallet signature /
WeChat OAuth** — and states "一账号可绑多身份". v1 had the invariant but not the behavior: how each provider
authenticates, how wallet-signature login resists replay, what happens when `linkIdentity` targets an
identity already owned by another account, and how an account is suspended.

## Decision

- **Login sequences** (`diagrams/seq_login.mmd`): (1) **password** -> constant-time hash compare on the
  `Credential`; (2) **wallet signature** -> nonce challenge then signature verify (below); (3) **WeChat OAuth**
  -> code exchange via a `WeChatProvider` **ACL port** (`account/infra` adapter; domain never imports the
  WeChat SDK) yielding `{openid, unionId}`.
- **★ Nonce challenge + one-time anti-replay** (wallet login & wallet link): a `NonceStore` **domain port** with
  `issue(address) -> nonce` (single-use, short TTL) and `consumeOnce(address, nonce)` that **rejects an
  already-consumed or expired nonce**. Invariant: `a wallet signature is accepted at most once per issued
  nonce` — a captured signature cannot be replayed because the nonce is burned on first use.
- **linkIdentity + conflict** (`diagrams/seq_account_merge.mmd`): `Account.linkIdentity(identity)` attaches a
  new provider identity to the signed-in account. Conflict guard: if the target `(provider, providerUid)` is
  **already owned by another account**, return **409 IdentityConflict** — no silent merge, no cross-account
  steal. If already linked to this account, idempotent 200 no-op. Invariant `unique(provider, providerUid)`
  stays global.
- **Account state machine**: `active -> suspended`. A `suspended` account cannot authenticate (login returns
  403). Events (past-tense, EventMetadata): **`AccountRegistered{accountId, provider}`**,
  **`IdentityLinked{accountId, provider, providerUid}`**.

confidence: 0.82 (the nonce/conflict/state design is standard and L1-aligned; exact nonce TTL, suspension
triggers, and the WeChat unionId-vs-openid account-resolution policy are tuning params).

## Consequences

### Positive
- Wallet login is replay-safe by construction (burned nonce), not by hoping signatures are fresh.
- linkIdentity cannot silently merge or hijack a taken identity; 409 makes the conflict explicit and auditable.
- Account suspension gives a kill-switch without deleting data.

### Negative
- The nonce challenge adds a round-trip to wallet login and a `NonceStore` (Redis/db) dependency.
- WeChat account-resolution (openid per-app vs unionId cross-app) is a known subtlety deferred to runtime
  config; modeled as Identity fields, not a fixed rule here.

## Alternatives Considered

| Alternative | Reject Reason |
|---|---|
| Wallet login with no nonce (sign a static message) | A captured signature replays forever -> account takeover. A one-time nonce is the minimum bar for signature auth. |
| Timestamp-window instead of one-time nonce | A signature is still replayable within the window and requires clock-sync assumptions; one-time consumption is strictly safer for a security boundary. |
| Auto-merge two accounts when an identity is shared | Silent cross-account merge is a data-safety and security hazard (whose wallet/credits win?) and is out of scope for a single-user station; 409 IdentityConflict is the correct, explicit answer. |
| Delete account instead of suspend | Loses ledger/audit history (financial records must persist); a reversible `suspended` state preserves the append-only trail. |

## References
- ubiquitous_language_glossary.terms (delta v3): Nonce, IdentityConflict, AccountRegistered, IdentityLinked, AccountSuspended
- cross-ADR: ADR-001 (Account BC + 3-provider Identity it extends), ADR-002 (Account aggregate invariant unique(provider, providerUid))
- relevant_standards: SIWE-style nonce challenge for wallet auth (do_not_cite), OAuth code exchange via ACL (do_not_cite), Evans Entity identity (do_not_cite)
- source L1: ARCHITECTURE.md §5 (身份 三 provider 一账号可绑多身份), §2 (Identity provider 扩展点)
- diagrams/seq_login.mmd, diagrams/seq_account_merge.mmd; repositories NonceStore + WeChatProvider ports
