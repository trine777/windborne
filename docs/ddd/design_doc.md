---
# ddd_design_forge · ddd_bundle · windborne · medium=h2_sectioned_markdown
# Omega3 frontmatter envelope (full) · Pi6 ground_truth_snapshot embedded (§9)
family: ddd_design_forge
organ_nail: ddd_design_forge.S0.1-E0-A0-L1
session: windborne
envelope:
  producer: claude-opus-4-8
  produced_at: "2026-06-09T00:00:00Z"
  expires_at: "2027-06-09T00:00:00Z"
  recheck_at: "2026-12-09T00:00:00Z"
  audience: [domain_architect, backend_engineer_implementing_ddd, business_expert_glossary_signer, tech_lead_reviewing_aggregate]
  source_intent: "L2 DDD design for windborne (lean single-user station) under locked L1 scope"
  source_kind: design_synthesis
  confidence: 0.80
ddd_pattern_scope: full_strategic_plus_tactical   # lean: full facets, single-user discipline, no over-engineering
medium_assignments:
  ubiquitous_language_glossary: markdown_dl            # glossary/glossary.md
  context_map_diagram: mermaid_flowchart              # diagrams/context_map.mmd
  aggregate_diagram: mermaid_classDiagram             # diagrams/aggregates.mmd
  domain_event_flow: mermaid_sequence                 # diagrams/event_flow.mmd
  entity_value_object_table: markdown_table           # §5 below
  repository_contract: openapi_yaml                    # repositories/repository_*.yaml (6)
  ddd_design_decisions: adr_markdown                   # adrs/ADR-001..004
  anti_pattern_checklist: markdown_table              # §6 below
  design_documentation: h2_sectioned_markdown         # this file
  reference_implementation: fenced_code_block         # §7 below (Go)
  handoff_artifacts.backend_code_handoff: yaml_schema  # handoffs/handoffs.md §1
  handoff_artifacts.database_handoff: markdown_table   # handoffs/handoffs.md §2
  handoff_artifacts.test_handoff: yaml_schema          # handoffs/handoffs.md §3
  omitted_with_declaration: []
  omega10_compliance: "13 outputs all explicit medium; 3 mermaid (.mmd) + 4 ADR (.adr.md) + glossary (.md) really produced"
---

> ⚠️ **v0.1 历史文档（已被 v0.2 修订，2026-06-10 标注）**: 本文系 L2 v1 快照，以下内容已废弃——`products.kind` 旧闭集（credits_pack/course/subscription；现行闭集 = `{credits_pack, nail_pack}`，delta_v4 §2.1）、Skill 作为 ForgeJob 子实体的旧裁决与旧状态机/旧四步 pipeline（`pending→forging→…`、`parse→generate→validate→package`；现行 = `queued` 态 + 9 节点闭集，FORGE_DOMAIN_RESOLUTION R1/R8）、以及全文**无首锻免费（free_forge_quota）建模**（补建模见 delta_v4 §1）。 现行权威: `design_doc_delta_v4.md`（§0 权威链 / §1 FFQ / §2 descope / §3 OrderFulfilled D7）+ L1 v0.2 顶层修订。

# Windborne · L2 Domain-Driven Design Bundle

> Forged with NailForge `ddd_design_forge.S0.1-E0-A0-L1` (a1→a2→(a3∥a4∥a5∥a6)→a7→a8→a9).
> Grounded in the locked L1: `ARCHITECTURE.md §0 SCOPE LOCK`, `TECH_DESIGN.md`, `ENGINEERING_LOGIC.md`.
> **Scope lock honored**: single-user (no multi-tenant/team/RBAC), pure pay-per-count credits (no plan tiers),
> WeChat(V免签) + USDT(BTCPay) with USDT first-class (collect P0 + payout P1), nailforge thick-shell,
> 6 BCs, Go+Gin+GORM+Postgres(per-service)+NATS JetStream.

## 1. Architecture Overview

windborne is a **lean single-user** station. The L1 architectural thesis is *"compress three products × two payment rails into one entitlement model × one payment-plugin framework, and decouple payment from fulfilment with events."* The L2 DDD design realizes that thesis as **6 bounded contexts** mapped 1:1 to the locked 6 services:

- **Account BC** (core) — two subdomains: *Identity* (Account + Identity + Credential; 3 stackable login providers) and *Wallet* (core: credits balance, ledger, reservations). Wallet stays inside the account service (strong tx coupling) but is a **separate aggregate**.
- **Commerce BC** (supporting) — Product (kind ∈ {credits_pack, course, subscription}) + Order (status machine, paid-once, snapshot).
- **Payment BC** (core) — PaymentIntent + AmountLock; amount-matching (V免签 unique-tail), webhook signature verification, USDT payout (P1).
- **Entitlement BC** (supporting) — Entitlement (course = perpetual, subscription = validity Period).
- **Forge BC** (core) — ForgeJob (pending→forging→done|failed|rejected) + Skill; the nailforge thick-shell pipeline (parse→generate→validate→package) consuming 1 credit per success.
- **Gateway BC** (generic) — stateless JWT auth + routing; no aggregates.

**Strategic shape** (`diagrams/context_map.mmd`): Gateway publishes a stable REST+JWT contract (*published_language*) to all; Forge→Wallet and Commerce→Payment are synchronous *customer_supplier*; settlement and fulfilment fan out as *published_language async* events over NATS; external providers sit behind *anticorruption_layer* adapter ports.

**Tactical shape**: `aggregate_design_strategy = state_based` (GORM/Postgres, not event-sourced), `repository_style = collection_oriented` with **repository interfaces in the Domain layer** (hexagonal port) and adapters in Infrastructure, `cross_aggregate_consistency = eventually_consistent_via_events`, by-id references only, one aggregate per transaction. Events are **past-tense immutable facts** with full EventMetadata, published via **outbox + NATS JetStream**, consumed idempotently.

**Two critical sagas** (`diagrams/event_flow.mmd`):
1. **Recharge/fulfilment**: `OrderPlaced → PaymentIntentCreated → PaymentSettled → OrderFulfilled → {WalletCredited | CourseGranted | SubscriptionGranted}`.
2. **Forge**: `ForgeRequested → CreditsReserved → (pipeline) → CreditsCommitted → ForgeCompleted/SkillForged`, or on failure `→ CreditsReleased → ForgeFailed` (Omega4 cancel-pair; reservation TTL sweep as backstop).

The layer architecture is **hexagonal_ports_adapters**: Domain (zero framework imports) ← Application (handlers/sagas) ← Infrastructure (GORM, NATS, provider adapters) and Interface (Gin). The Domain layer must not import `gorm`, `gin`, or any provider SDK.

## 2. Key Decisions Log

Each entry cross-references an ADR (`adrs/`). See also §3 tradeoff_rationale.

- **KD-1 → ADR-001** (BC split): 6 bounded contexts = 6 services; Wallet as a separate aggregate inside Account BC; subdomain classification core/supporting/generic; Evans 7+1 mappings with ACL on external rails. *Honors scope lock: no tenant/team/RBAC/tier BCs.*
- **KD-2 → ADR-002** (aggregate design): `state_based` aggregates with explicit invariants; **reserve/commit/release** two-phase wallet protocol (no white-charge on forge failure); one-aggregate-per-tx; by-id refs; Omega4 cancel-pair = `wallet.release`.
- **KD-3 → ADR-003** (entity/VO): Money vs Credits as distinct immutable VOs (kills primitive obsession + the 2-decimal V免签 trap); `uuid_v7` ids; semantic behavior methods, no public setters; stateless domain services `AmountAllocator`/`SignatureVerifier`.
- **KD-4 → ADR-004** (events): past-tense immutable events + EventMetadata; **outbox pattern** over NATS JetStream solves the dual-write problem on the state-based stack; idempotent consumers; correlation/causation threading.

## 3. Tradeoff Rationale

Each references the `alternatives_considered` of its ADR.

- **State-based vs event-sourced** (ADR-002 alternatives): full event sourcing was rejected as over-engineering for a single-user MVP on GORM/Postgres; we recover audit/replay value via the append-only CreditLedger + forge_steps + emitted events, accepting the loss of free temporal replay. *(a7 over_engineering_check would flag full ES here.)*
- **reserve/commit/release vs single debit** (ADR-002 alternatives): single `debit` white-charges on forge failure; the two-phase protocol is the L1-mandated answer (§3.3). Cost: more wallet states + a TTL sweeper.
- **Money/Credits VOs vs primitives** (ADR-003 alternatives): primitives invite Money+Credits mixups and lose the V免签 2-decimal guarantee; the cost is VO↔column mapping boilerplate, accepted for safety.
- **uuid_v7 vs uuid_v4/db_sequence** (ADR-003 alternatives): v7 gives time-ordered index locality + per-service generation; v4 fragments indexes, db_sequence couples to one db.
- **Outbox vs direct publish** (ADR-004 alternatives): direct publish risks losing events on a crash between db-commit and broker-publish; outbox makes save+emit atomic at the cost of a relay/poller and a little latency.
- **6 services vs modular monolith** (ADR-001 alternatives): a monolith would conflate 5 ubiquitous languages and contradict the locked spine; the cost is operational weight, accepted because L1 locks 6 services and k8s-readiness.

## 4. Bounded Contexts & Subdomains

| BC | Subdomain | Aggregates | Mapping (upstream→this) | Repository style |
|---|---|---|---|---|
| Gateway | generic | (none) | — (publishes PL to all) | no_repository |
| Account · Identity | core | Account | Gateway→Account: published_language | collection_oriented |
| Account · Wallet | core | Wallet | Forge→Wallet: customer_supplier (sync); Commerce→Wallet: published_language async | collection_oriented |
| Commerce | supporting | Product, Order | Payment→Commerce: published_language async | collection_oriented |
| Payment | core | PaymentIntent | Commerce→Payment: customer_supplier (sync); external→Payment: anticorruption_layer | collection_oriented |
| Entitlement | supporting | Entitlement | Commerce→Entitlement: published_language async | collection_oriented |
| Forge | core | ForgeJob | Forge→Wallet: customer_supplier (sync) | collection_oriented |

## 5. Entity / Value Object Table

medium = markdown_table.

| Name | Entity or VO | Bounded Context | Key Attributes | Behavior / Equals |
|---|---|---|---|---|
| Account | Entity (root) | Account/Identity | id(uuid_v7), status | register(), linkIdentity(), suspend() |
| Identity | Entity (child) | Account/Identity | provider, providerUid, unionId | — (managed via Account root) |
| Credential | Entity (child) | Account/Identity | kind=password, hash | verified via Account root |
| Wallet | Entity (root) | Account/Wallet | accountId, balance, reserved | credit(), reserve(), commit(), release(), available() |
| Reservation | Entity (child) | Account/Wallet | id, amount, refNo, state, expiresAt | lifecycle held→committed/released |
| CreditLedgerEntry | Entity (child) | Account/Wallet | id, delta, reason, refNo | append-only |
| Product | Entity (root) | Commerce | id, kind, price, grant | isPurchasable() |
| Order | Entity (root) | Commerce | orderNo, accountId, productId, status, snapshot | place(), markPaid(), fulfill() |
| PaymentIntent | Entity (root) | Payment | id, orderNo, providerRef, expectedAmount, status | create(), settle() |
| AmountLock | Entity (child) | Payment | id, lockedAmount, expiresAt | unique among pending |
| Entitlement | Entity (root) | Entitlement | id, accountId, kind, ref, validity, status | grant(), isActive(now), expire() |
| ForgeJob | Entity (root) | Forge | id, accountId, spec, status, reservationId, skillId | request(), attachReservation(), advance(), complete(), fail() |
| Skill | Entity (child) | Forge | id, manifest, artifactRef | produced by ForgeJob |
| Money | **VO** | cross (Payment/Commerce) | amount(2dp), currency∈{CNY,USDT} | equals-by-value; add(); ctor-validated |
| Credits | **VO** | Account/Wallet | value:int≥0 | equals-by-value; ctor value≥0 |
| AccountId | **VO** | Account | uuid_v7 | equals-by-value; ctor valid uuid_v7 |
| OrderNo | **VO** | Commerce | string (business key) | equals-by-value; ctor non-empty/unique |
| ProviderRef | **VO** | Payment | string (payId/invoiceId) | equals-by-value |
| ChainAddress | **VO** | Payment/Account | value, chain (TRON/EVM) | equals-by-value; ctor address-valid |
| Period | **VO** | Entitlement | from, to | equals-by-value; ctor from≤to; contains(now) |
| SkillManifest | **VO** | Forge | name, version, spec | equals-by-value; immutable snapshot |
| ForgeSpec | **VO** | Forge | inputSpec | equals-by-value; ctor schema-valid |
| RefNo | **VO** | Account/Wallet | string | equals-by-value (idempotency dedup) |
| AmountAllocator | Domain Service | Payment | (stateless) | assigns unique fiat tail across pending intents |
| SignatureVerifier | Domain Service | Payment | (stateless) | md5 (V免签) / HMAC-SHA256 (BTCPay) verify |

## 6. Anti-Pattern Checklist

medium = markdown_table. Covers the dykyi 7 + framework-in-domain. `found_count` is from the **a7 self-audit** of this design (honest; not pretending 0 everywhere).

| Anti-pattern | Severity | Detection rule | Found count | Remediation |
|---|---|---|---|---|
| Large Aggregate | critical | aggregate entity_count > ~5 cap | 0 | Largest is Wallet (root + 2 child types) and ForgeJob (root + Skill + step log); all within budget. |
| Entity References (cross-aggregate full entity) | critical | aggregate holds another aggregate's entity instead of its id | 0 | by_id_only enforced: Order holds productId + snapshot; ForgeJob holds reservationId; no cross-aggregate entity pointers. |
| Public Setters | warning | setter mutates state bypassing behavior method | 0 | All mutation via semantic methods (markPaid/reserve/commit/settle); forbidden_patterns declared per entity. |
| Missing Events | warning | state change with no domain event recorded | 0 (partial risk) | Every modeled state change emits an event (16 events). *Risk*: internal forge step transitions log to forge_steps but do not all emit bus events (intentional — not all are domain-significant). |
| No Root | critical | aggregate has multiple entry points | 0 | Each aggregate has exactly one root; children mutated only through the root. |
| Anemic Domain Model | warning | aggregate is getter/setter only, logic in services | 0 | Invariants live in aggregate methods; only genuinely cross-entity stateless logic (AmountAllocator, SignatureVerifier) is a domain service. |
| Framework in Domain | critical | domain package imports gorm/gin/provider SDK | 0 (design-level) | Hexagonal: repository ports + events in domain (zero framework); GORM/NATS/provider adapters in infra. *Verified at design level only; a real lint must enforce import boundaries in code.* |

## 7. Reference Implementation (Go · hexagonal ports/adapters)

medium = fenced_code_block. Wallet aggregate (reserve/commit/release) + Money/Credits VOs + domain-layer repository port. Idiomatic Go; the domain package imports **no** framework.

```go
// ───────────────────────── account/domain (Domain layer · zero framework) ─────────────────────────
package domain

import (
	"errors"
	"time"

	"github.com/google/uuid" // uuid_v7; pure value lib, not a framework
)

// ── Value Objects (immutable, equals-by-value, ctor-validated, no setters) ──

type Credits struct{ v int64 }

func NewCredits(v int64) (Credits, error) {
	if v < 0 {
		return Credits{}, errors.New("credits must be >= 0")
	}
	return Credits{v}, nil
}
func (c Credits) Value() int64         { return c.v }
func (c Credits) Equals(o Credits) bool { return c.v == o.v }
func (c Credits) add(o Credits) Credits { return Credits{c.v + o.v} }
func (c Credits) sub(o Credits) Credits { return Credits{c.v - o.v} }
func (c Credits) lt(o Credits) bool      { return c.v < o.v }

type RefNo struct{ v string }

func NewRefNo(s string) (RefNo, error) {
	if s == "" {
		return RefNo{}, errors.New("refNo must be non-empty")
	}
	return RefNo{s}, nil
}
func (r RefNo) Equals(o RefNo) bool { return r.v == o.v }

type AccountId struct{ v uuid.UUID }

func NewAccountId(u uuid.UUID) AccountId { return AccountId{u} }
func (a AccountId) String() string       { return a.v.String() }

type ReservationId struct{ v uuid.UUID }

func (r ReservationId) Equals(o ReservationId) bool { return r.v == o.v }

// ── Reservation (child entity) ──

type resState int

const (
	held resState = iota
	committed
	released
)

type Reservation struct {
	id        ReservationId
	amount    Credits
	refNo     RefNo
	state     resState
	expiresAt time.Time
}

// ── Domain events (past-tense, immutable, carry metadata) ──

type EventMeta struct {
	EventID       uuid.UUID
	OccurredAt    time.Time
	CausationID   uuid.UUID
	CorrelationID uuid.UUID
	Version       int
}

type CreditsReserved struct {
	Meta          EventMeta
	AccountID     AccountId
	ReservationID ReservationId
	Amount        Credits
	RefNo         RefNo
}
type CreditsCommitted struct {
	Meta          EventMeta
	AccountID     AccountId
	ReservationID ReservationId
}
type CreditsReleased struct {
	Meta          EventMeta
	AccountID     AccountId
	ReservationID ReservationId
}
type WalletCredited struct {
	Meta      EventMeta
	AccountID AccountId
	Amount    Credits
}

// ── Wallet aggregate root ──

var (
	ErrInsufficient   = errors.New("insufficient available credits")
	ErrUnknownRes     = errors.New("unknown reservation")
	ErrResNotHeld     = errors.New("reservation not in held state")
)

type Wallet struct {
	accountID    AccountId
	balance      Credits
	reserved     Credits
	reservations map[ReservationId]*Reservation
	uncommitted  []any // released after Save -> outbox
	now          func() time.Time
	newID        func() uuid.UUID
}

func NewWallet(id AccountId, clock func() time.Time, idgen func() uuid.UUID) *Wallet {
	return &Wallet{accountID: id, reservations: map[ReservationId]*Reservation{}, now: clock, newID: idgen}
}

func (w *Wallet) available() Credits { return w.balance.sub(w.reserved) } // INV reserved <= balance => available >= 0

// Credit: idempotent by refNo (recharge fulfilment).
func (w *Wallet) Credit(amount Credits, ref RefNo) (WalletCredited, error) {
	if w.seenRef(ref) { // dedup: same refNo => no-op (return prior fact)
		return WalletCredited{}, nil
	}
	w.balance = w.balance.add(amount) // INV balance >= 0 preserved (amount >= 0)
	ev := WalletCredited{Meta: w.meta(), AccountID: w.accountID, Amount: amount}
	w.record(ev, ref)
	return ev, nil
}

// Reserve: hold N credits; idempotent by refNo.
func (w *Wallet) Reserve(amount Credits, ref RefNo) (CreditsReserved, error) {
	if r := w.findByRef(ref); r != nil { // idempotent
		return CreditsReserved{Meta: w.meta(), AccountID: w.accountID, ReservationID: r.id, Amount: r.amount, RefNo: ref}, nil
	}
	if w.available().lt(amount) {
		return CreditsReserved{}, ErrInsufficient // INV: cannot reserve beyond available
	}
	rid := ReservationId{w.newID()}
	w.reservations[rid] = &Reservation{id: rid, amount: amount, refNo: ref, state: held, expiresAt: w.now().Add(10 * time.Minute)}
	w.reserved = w.reserved.add(amount) // INV reserved <= balance still holds (checked above)
	ev := CreditsReserved{Meta: w.meta(), AccountID: w.accountID, ReservationID: rid, Amount: amount, RefNo: ref}
	w.uncommitted = append(w.uncommitted, ev)
	return ev, nil
}

// Commit: finalize debit (forge success).
func (w *Wallet) Commit(rid ReservationId) (CreditsCommitted, error) {
	r, ok := w.reservations[rid]
	if !ok {
		return CreditsCommitted{}, ErrUnknownRes
	}
	if r.state != held {
		return CreditsCommitted{}, ErrResNotHeld
	}
	w.balance = w.balance.sub(r.amount)   // debit
	w.reserved = w.reserved.sub(r.amount) // release the hold
	r.state = committed                   // terminal
	ev := CreditsCommitted{Meta: w.meta(), AccountID: w.accountID, ReservationID: rid}
	w.uncommitted = append(w.uncommitted, ev)
	return ev, nil
}

// Release: return the hold (forge failure / timeout) — Omega4 cancel-pair.
func (w *Wallet) Release(rid ReservationId) (CreditsReleased, error) {
	r, ok := w.reservations[rid]
	if !ok {
		return CreditsReleased{}, ErrUnknownRes
	}
	if r.state != held {
		return CreditsReleased{}, ErrResNotHeld
	}
	w.reserved = w.reserved.sub(r.amount) // balance unchanged, hold returned
	r.state = released                    // terminal
	ev := CreditsReleased{Meta: w.meta(), AccountID: w.accountID, ReservationID: rid}
	w.uncommitted = append(w.uncommitted, ev)
	return ev, nil
}

func (w *Wallet) PullEvents() []any { ev := w.uncommitted; w.uncommitted = nil; return ev }

// helpers (omitted: seenRef/findByRef scan ledger+reservations by refNo; meta() fills EventMeta; record() appends ledger+event)
func (w *Wallet) seenRef(RefNo) bool          { return false }
func (w *Wallet) findByRef(RefNo) *Reservation { return nil }
func (w *Wallet) meta() EventMeta              { return EventMeta{EventID: w.newID(), OccurredAt: w.now(), Version: 1} }
func (w *Wallet) record(ev any, _ RefNo)       { w.uncommitted = append(w.uncommitted, ev) }

// ── Repository PORT lives in the Domain layer (hexagonal). Impl is in infrastructure. ──
type WalletRepository interface {
	FindByAccountId(accountID AccountId) (*Wallet, error)
	Save(w *Wallet) error // persists root+children in one tx, then releases PullEvents() to the outbox
	NextReservationId() ReservationId
}
```

```go
// ───────── account/infra (Infrastructure layer · adapter; the ONLY place gorm appears) ─────────
package infra

// import "gorm.io/gorm"  // framework confined to infrastructure, never imported by domain
//
// type GormWalletRepository struct{ db *gorm.DB }
// func (r *GormWalletRepository) Save(w *domain.Wallet) error {
//   // tx: upsert wallet row + reservation rows + ledger rows + INSERT outbox rows from w.PullEvents()
//   // commit; a separate relay publishes outbox -> NATS JetStream and marks sent_at.
// }
// var _ domain.WalletRepository = (*GormWalletRepository)(nil) // compile-time port conformance
```

## 8. Self-Audit Summary (a7)

Honest verdict — see §9 ground_truth_snapshot for the full `audit_report`. `overall_verdict = partial` (a strong design with named residual risks, NOT a fake 100%):
- Ubiquitous language: **partial** — no external business-expert signer (single founder); core terms `do_not_cite` rather than falsely `expert_signed`; drift already 13% (>5% threshold), watched via `aliases_forbidden`.
- Bounded context / aggregate / entity-VO / event audits: **pass** at design level.
- Anti-pattern detection: **pass** at design level; framework-in-domain and missing-events carry a code-level enforcement caveat (a lint/AST check must back the design intent).
- Over-engineering check: **pass** — full DDD facets but lean (state-based not ES, 7 small aggregates, no tenant/RBAC), proportional to `complexity_signal=complex_rules`.

## 9. Pi6 · Ground Truth Snapshot (a1 intent + a7 audit embedded)

```yaml
ground_truth_snapshot:
  produced_at: "2026-06-09T00:00:00Z"

  business_intent_record:    # a1
    raw_brief: "windborne 锂益单用户站: 6 BC (gateway/account+wallet/commerce/payment/entitlement/nailforge), 纯按次 credits, 微信V免签+USDT BTCPay(USDT 一等: 收 P0+代付 P1), nailforge 厚壳锻造流水线, Go+Gin+GORM+Postgres(每服务库)+NATS JetStream. 锁定: 单用户(无多租户/团队/RBAC), 无套餐tier, 无技能市场/federation/SDK."
    business_domain: saas
    complexity_signal: { qualitative: complex_rules, business_rule_count_estimate: "~25 (wallet reserve/commit/release, idempotent saga, Money, amount-match, forge state machine)", cross_aggregate_workflow_count: 2 }
    team_profile: { size: 1, ddd_experience: intermediate, business_expert_available: false }
    context_count_estimate: 6
    ddd_pattern_scope_hint: full_strategic_plus_tactical
    ddd_pattern_scope_recommended: full_strategic_plus_tactical   # complex_rules -> full, but LEAN (single-user discipline)
    layered_views:
      for_architect: "6 BC, hexagonal, events over NATS+outbox, ACL on external rails"
      for_backend_engineer: "7 state-based aggregates, domain-layer repo ports, Go ports/adapters"
      for_business_expert: "30-term glossary; Wallet/Credits/Reservation/Forge drift-watched"
      for_tech_lead: "anti-pattern checklist + invariant tests + saga assertions"
    escalations:
      - { field: team_profile.business_expert_available, reason: ambiguity, user_excerpt: "single founder", note: "no expert signer -> ubiquitous_language drift risk; core terms do_not_cite" }
      - { field: ddd_pattern_scope_hint, reason: over_engineering_risk, user_excerpt: "single user", note: "full facets allowed ONLY in lean form; a7 must scan over-engineering" }

  audit_report:    # a7
    checklist_scores:
      ubiquitous_language_audit:
        glossary_signed_by_business_expert: partial   # no external expert; do_not_cite used honestly
        drift_risk_detected: partial                  # 4/30 = 13% > 5% threshold; mitigated by aliases_forbidden
        context_scoped_terms_consistent: pass
      bounded_context_audit:
        contexts_explicit_boundary: pass
        context_map_complete: pass                    # 7+1 covered; unused patterns explicitly omitted (Omega8)
        layer_dependency_correct: pass                # design-level; needs import-lint to enforce
      aggregate_audit:
        root_entity_only_entry_point: pass
        invariants_protected: pass
        size_within_budget: pass
        transaction_boundary_one_per: pass
        reference_by_id_only: pass
      entity_vo_audit:
        vo_immutable: pass
        vo_equals_implemented: pass
        entity_no_public_setter: pass
        entity_semantic_method: pass
      domain_event_audit:
        event_past_tense: pass
        event_immutable: pass
        event_metadata_complete: pass
        no_business_logic_in_event: pass
      anti_pattern_detection:
        framework_in_domain: pass                     # design-level; enforce with import boundary lint
        business_logic_in_repository: pass
        anemic_domain_model: pass
        feature_envy_across_aggregates: pass
      over_engineering_check:
        ddd_pattern_scope_fit_complexity: pass        # full facets justified by complex_rules, kept lean
        aggregates_count_reasonable: pass             # 7 aggregates for 1-person team
        events_count_proportional: pass               # 16 events for 2 sagas
    critical_issues: []
    major_issues:
      - "No external business-expert signer (single founder): ubiquitous_language drift risk; core terms do_not_cite, monthly self-review (a9 contract)."
    minor_issues:
      - "framework_in_domain + missing-events are verified at DESIGN level only; code must add an import-boundary lint and an event-on-state-change check."
      - "drift_risk_terms 13% > 5% threshold at birth; aliases_forbidden + code review enforce, but watch."
    overall_verdict: partial
    audit_verdict:
      omega_1_judge_at_bridge_check: pass   # a2 L->K, a3 K->D, a8 D->M judged
      omega_2_K_monotonic_check: pass       # issues written back, not erased
      omega_3_envelope_check: pass          # every artifact has envelope
      omega_5_confidence_check: pass        # confidences explicit, no fake 100%
      omega_6_ambiguity_check: pass         # escalations recorded (no expert; over-eng risk)
      omega_7_skeleton_check: pass          # canonical fields present per spec
      omega_8_omission_check: pass          # unused mapping patterns / strategies explicitly omitted
      omega_9_audience_check: pass          # 4 audiences + 4 handoffs
      omega_10_medium_check: pass           # 13 outputs explicit medium; 3 mmd + 4 adr + glossary produced

  spec_refs:
    bounded_context_spec: "see §1, §4 + diagrams/context_map.mmd + ADR-001"
    aggregate_spec: "see §5 + diagrams/aggregates.mmd + ADR-002"
    entity_vo_spec: "see §5 + ADR-003"
    domain_event_spec: "see diagrams/event_flow.mmd + ADR-004 + repositories/*.yaml"
    glossary: "glossary/glossary.md (30 terms)"
```
