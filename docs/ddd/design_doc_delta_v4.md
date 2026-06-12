---
# ddd_design_forge · ddd_bundle DELTA v4 (v0.2 收口) · windborne · medium=h2_sectioned_markdown
# 叠加于 design_doc.md (v1) + design_doc_delta_v2.md (v2) + design_doc_delta_v3.md (v3) 之上。
# 与 v2/v3 的「纯 additive」不同：本 delta 是 **v0.2 收口/裁决 delta** —— 冲突时以本文及其引用的
# 6/10 顶层权威（见 §0 权威链）为准，v1/v2/v3 中被本文点名的条目降级为历史留痕（保留原文，不删改）。
# 关闭 REVIEW_GAPS G-61（_CONSISTENCY_AUDIT §6 回写清单第 1/3/4/5/9 条的 ddd/ 层欠账），
# 并登记 G-09（repositories/*.yaml 勘误）。
family: ddd_design_forge
organ_nail: ddd_design_forge.S0.1-E0-A0-L1
session: windborne
delta: v4
base_bundle: "design_doc.md (v1) + design_doc_delta_v2.md (v2) + design_doc_delta_v3.md (v3)"
envelope:
  producer: claude-fable-5[1m]
  produced_at: "2026-06-10T00:00:00Z"
  audience: [domain_architect, backend_engineer_implementing_ddd, codegen_agent]
  source_intent: >
    L2 DDD v0.2 收口 delta：补 GAP-FFQ 首锻免费的 L2 半边建模（F-01）；登记 v0.2 descope
    （products.kind 收窄 / Refund 废弃 / entitlement 仅 asset / Discovery P2，F-02/03/04/08）；
    登记 OrderFulfilled D7 锁定形态与折扣归算位置（F-06/F-11）；登记锻造域裁决指针（R1-R8）；
    勘误 repositories/*.yaml 历史快照地位（G-09）；增补 5 个 v0.2 词条。
  source_kind: design_synthesis (收口登记，非新设计——全部条目引自已锁定的顶层权威)
  confidence: 0.9
closes:
  - "G-61: _CONSISTENCY_AUDIT §6 回写清单 第1条(F-01)→§1 · 第3条(F-02)→§2.1 · 第4条(F-03)→§2.2 · 第5条(F-04)→§2.3 · 第9条(F-06)→§3"
  - "G-09: repositories/*.yaml 勘误登记 →§5"
---

# Windborne · L2 DDD Bundle — DELTA v4（v0.2 收口）

> 阅读顺序：v1（`design_doc.md`）→ v2（`design_doc_delta_v2.md`）→ v3（`design_doc_delta_v3.md`）→ **本文**。
> 凡 v1/v2/v3 与本文冲突处，**以本文为准**；本文未点名处，v1/v2/v3 维持原效力。

---

## §0. 地位与全语料权威链

### 0.1 本文地位

本文是 L2 DDD 束的 **v0.2 收口 delta**：

1. **叠加于 v1+v2+v3 之上**，但与 v2/v3 的「纯 additive」不同——本文承载 v0.2 范畴收缩的 **L2 回写**，对 v1/v2/v3 中被点名的条目具有**修订效力**（条目降级为历史留痕，原文保留不删）。
2. 本文自身不发明任何新设计：每一条均引自 2026-06-10 已锁定的顶层权威（下方权威链），L2 只做**承认与登记**。
3. 关闭 `_CONSISTENCY_AUDIT.md §6` 回写清单中指向 ddd/ 层的欠账：第 1 条（F-01 GAP-FFQ → §1）、第 3 条（F-02 commerce kind → §2.1）、第 4 条（F-03 Refund → §2.2）、第 5 条（F-04 course/subscription → §2.3）、第 9 条（F-06 OrderFulfilled.kind → §3）；另登记 G-09（repositories yaml → §5）。

### 0.2 全语料权威链（冲突裁决顺序，已锁定）

```text
L1 v0.2（ARCHITECTURE.md §0 + BUSINESS_LOGIC.md + PRICING_AND_BILLING.md）
  > 实现入口（MICROSERVICE_BACKEND_SCOPE.md + eng_spec/{api_spec.md, migration_plan.md, event_wire_spec.md}）
    > 各 services/*/tech_design.md（L3）
      > ddd/ 历史层（design_doc v1 + delta_v2 + delta_v3 + 本 delta_v4 登记）
```

专项裁决源（在各自领域内优先于上链同层条目）：

| 领域 | 权威文件 | 说明 |
|---|---|---|
| 锻造域（状态机/步集/计费锚点/token 闸/DDL 增量） | `docs/FORGE_DOMAIN_RESOLUTION.md`（R1-R8） | 裁决记录 + 回写指令源；回写落地后以权威文件为准 |
| 认证/会话/内部信道 | `docs/SECURITY_DESIGN.md`（S1-S8） | account 颁发 JWT / gateway 校验（F-05 已裁） |
| 事件 wire（subject 映射/JetStream 拓扑/payload schema/dead_events） | `eng_spec/event_wire_spec.md` | 事件 wire 层唯一权威 |

**对 codegen 的指令**：以「实现入口 + L3」为生成源；ddd/ 历史层（含 v1 Go 参考实现、repositories/*.yaml、pre-v0.2 各图）仅作领域语义参考，凡与上链冲突处一律以上链为准。`be_spec_contract.yaml` 中「the DDD bundle is the single source of truth」条款，经本文修订理解为：**DDD 束 = v1+v2+v3+v4 按本节裁决顺序合并后的语义**，而非任一历史快照的字面。

---

## §1. GAP-FFQ · 首锻免费域建模（F-01 的 L2 半边，P0 销项）

> 业务源：PRICING_AND_BILLING §0（首锻免费，每账号 1 次，成功才消耗、失败复原）/ §3（首免分支原子流程）/ §7（首锻失败 release_free 不消耗；首锻仍受 token 闸约束）。
> 实现源（已先行回写，6/10）：api_spec §1.2 三端点 + migration_plan §1.4/§1.6 两列。L3 = `services/account-wallet/tech_design.md` §1.2/§2.3/§3.4/§3.6。
> 本节为 L2 聚合层补建模，与上述各源**逐字对齐**。

### 1.1 Wallet 聚合扩展

- **新字段**：`freeForgeQuota: int`，不变量 `freeForgeQuota ≥ 0`，新账号默认 **1**（每账号 1 次首锻免费）。
- **不属于 balance/reserved**：首免额度不是 credits，不进余额、不进预留、不写 `credit_ledger`。v1 §7 的 `reserved ≤ balance`（INV-W2）**只约束付费预留**；首免预留不占 `reserved`，故不触碰该不变量。
- **对外可见量**追加：`free_forge_quota`（剩余首免次数，见 api_spec §1.2 `GET /v1/wallet/balance` 的 L3 扩展应答）。

### 1.2 Reservation 子实体扩展

- **新字段**：`kind ∈ {paid, free}`，默认 `paid`。
- `kind=free` 的预留 `amount = 0`（不占余额）；生命周期与终态守卫**完全复用** v3 ADR-008：`held → committed | released`，committed/released 为终态。

### 1.3 三个新聚合方法（与付费三方法平行，不混路）

| 方法 | 前置/守卫 | 效果 | 事件 | 失败 |
|---|---|---|---|---|
| `ReserveFree(refNo)` | `freeForgeQuota > 0`，否则拒绝；幂等 by `(account_id, ref_no)`（同 refNo 重入返回先前事实） | 建 `Reservation{kind=free, amount=0, state=held, expiresAt}`；**不动** balance/reserved/quota | `CreditsReserved{kind=free}` | `ErrNoFreeQuota` |
| `CommitFree(reservationId)` | `state ≠ held → ErrResNotHeld`（终态守卫，含 late-commit-after-release） | `freeForgeQuota −= 1`（**恰一次**）；state=committed；**不扣 credits、不写 credit_ledger** | `CreditsCommitted{kind=free}` | `ErrUnknownRes` / `ErrResNotHeld` |
| `ReleaseFree(reservationId)` | `state ≠ held → ErrResNotHeld`（对称守卫） | state=released；**`freeForgeQuota` 不变**（失败不消耗，下次仍免） | `CreditsReleased{kind=free, cause}` | `ErrUnknownRes` / `ErrResNotHeld` |

**终态语义**：committed/released 之后任何 `CommitFree`/`ReleaseFree` 一律 `ErrResNotHeld`，绝不静默重耗额度——与 v3 §2 的 late-commit-after-release 守卫同一条不变量，复用同一张 `reservations` 表与同一个 TTL sweep（sweep 释放 `kind=free` 的过期预留时走 `ReleaseFree` 语义：额度复原）。

**设计决策（采纳 L3 主方案）**：首免**不复用**付费 `Reserve`（避免「免费额度也占余额」的语义混淆）——付费走 `reserve/commit/release`（动 balance/reserved），首免走 `reserve_free/commit_free/release_free`（动 `free_forge_quota`）。Forge 受理时先判 `free_forge_quota > 0` 选路径，`ErrNoFreeQuota` 自动降级为付费 `reserve(500)`（FORGE_DOMAIN_RESOLUTION R2）。

### 1.4 新不变量 INV-W6

> **INV-W6**：`freeForgeQuota ≥ 0`；`commit_free` 成功**恰一次**消耗 1 点额度且**不写 `credit_ledger`**（ledger 保持纯 fen 资金流水）；`release_free` **不消耗**额度。首免审计走 outbox 事件 `CreditsCommitted{kind=free}`，不污染信贷账本。

（编号与 L3 account-wallet §1.2 INV-W6 一致；INV-W1~W5 维持 v1/v3 原文不变。）

### 1.5 错误码

- **`ErrNoFreeQuota`**：`ReserveFree` 在 `freeForgeQuota == 0` 时返回。并入 L2 错误码闭集（v1 §7 的 `ErrInsufficient/ErrUnknownRes/ErrResNotHeld` 之后追加）。调用方（nailforge）收到后自动降级付费 reserve，不上抛用户。

### 1.6 事件扩展（wire 形态以 event_wire_spec §5.1 为准）

`CreditsReserved` / `CreditsCommitted` / `CreditsReleased` 三事件 payload 各扩一个**可选**字段：

```
kind: text enum {paid, free}   # 可选(?)；闭集 = reservations.kind CHECK
```

v1 §7 Go 参考实现中的三个事件 struct 视为**缺 `kind` 字段的历史形态**；codegen 以 `event_wire_spec.md §5.1 E4/E5/E6` 的逐字段 schema 为准（`CreditsReleased` 同时携带 `cause ∈ {forge_fail, ttl_sweep}`，v3 §8 既有）。

### 1.7 与实现入口的逐字对齐（取证锚点）

**api_spec §1.2 三端点**（已存在，本节登记其 L2 对应物）：

| 端点 | 聚合方法 | 错误码 |
|---|---|---|
| `POST /v1/wallet/reserve-free` · internal(Forge→Wallet) · 幂等 `body:(account_id,ref_no)` | `ReserveFree` | `ErrNoFreeQuota`, `ValidationError` |
| `POST /v1/wallet/commit-free` · internal · 幂等 `body:reservation_id`（终态守卫） | `CommitFree` | `ErrUnknownRes`, `ErrResNotHeld` |
| `POST /v1/wallet/release-free` · internal · 幂等 `body:reservation_id`（终态守卫） | `ReleaseFree` | `ErrUnknownRes`, `ErrResNotHeld` |

**migration_plan §1.4 wallets**（逐字）：

```sql
free_forge_quota integer NOT NULL DEFAULT 1 CHECK (free_forge_quota >= 0)
```

**migration_plan §1.6 reservations**（逐字；注意 `amount` CHECK 已放宽到 `>= 0` 以容纳首免 amount=0 预留）：

```sql
amount      bigint NOT NULL CHECK (amount >= 0),
kind        text NOT NULL DEFAULT 'paid' CHECK (kind IN ('paid','free')),
```

至此 F-01 的 L1/L2/L3 三层全部在档：L1=PRICING §0/§3/§7，L2=本节 + api_spec §1.2 + migration_plan §1.4/§1.6，L3=account-wallet tech_design（含 DDL/端点/测试）。**审计 F-01（唯一 P0 blocker）销项。**

---

## §2. v0.2 descope 登记（F-02 / F-03 / F-04 / F-08）

> 统一规则：以下条目在 v1/v2/v3 中的原文**保留不删**（历史留痕），自本文起在 L2 层标记 descoped；**重建任何一项须先回 `ARCHITECTURE.md §0` 解锁**，再按权威链向下回写。

### 2.1 商品种类收窄（F-02）

- **现行闭集**：`products.kind ∈ {credits_pack, nail_pack}`（migration_plan §2.1 CHECK 逐字：`CHECK (kind IN ('credits_pack','nail_pack'))`）。
- **作废条目**：v1 §4/§5 的 `kind ∈ {credits_pack, course, subscription}`；v2 §B 的「卖任意 forged Skill = `Product(kind=file)` 通用能力」。v0.2 的 ¥5000 文件包是**单一固定直链商品 `nail_pack`**（`grant jsonb = {asset_ref}`；✅已裁决 O7：`grant` 为 PostgreSQL 保留字，列名落地为 `grant_spec`），不是通用 file 商品目录。
- **保留 expand 路径**：`kind=file` 通用化与多 skill 上架留待 P2 解锁后按 v2 §B/ADR-006 复活；entitlement 交付面（signed URL/零额外存储/owner-vs-buyer 双路）不受影响，v2/v3 该部分仍有效。

### 2.2 退款废弃（F-03）

- **作废条目**：v3 §10 的 Refund saga、v3 §11 的 `RefundRequest` 聚合与 `RefundNo` VO、`seq_refund.mmd`、`/v1/refund` 端点、`refunds` 表。
- **现行口径**：退款=**系统外**邮件人工（PRICING §6；api_spec §3.2 注「no `/v1/refund` endpoint or `refunds` table is shipped」；migration_plan §3 不建 refunds 表）。mismatch → quarantine + 邮件人工，不自动退补；「锻造失败不扣」是 release（预留未提交），**不是退款**。
- v3 §10 的 **ordering/causation 条款不受影响**（与退款无关，维持原效力）；「USDT 退款复用 payout 轨」的机制设计随 RefundRequest 一并封存（P 后期若解锁退款可复活）。

### 2.3 course / subscription 废弃（F-04）

- **现行闭集**：`entitlements.kind` 仅 `asset`（migration_plan §4.1 CHECK 逐字：`CHECK (kind IN ('asset'))`；perpetual = validity NULL；`uq_entitlement_grant UNIQUE (account_id, kind, ref)` 幂等授予）。
- **作废条目**：v1 §4/§5 的 `Entitlement(course = perpetual, subscription = validity Period)`；v3 §9 的 `SubscriptionExpired{entitlementId}` 事件与到期扫描；`ix_entitlements_expiry` 索引。课程外置第三方平台（PRICING §0）。
- v2 §§ 的 `kind=asset` 永久权益 + `AssetGranted` + 下载双路（owner vs buyer）+ v3 §6 的 202/403 disambiguation **全部维持有效**——asset 是 v0.2 唯一也是承重的权益型。

### 2.4 Discovery 后置 P2（F-08，附带登记）

- v2 §C 的 Discovery BC（BuyerIntent/Recommendation/SkillIndex + RecallPort/RerankPort）整体**后置 P2**：v0.2 不部署服务、不路由端点、不建 discovery_db。v2/v3 该部分设计**保留为 P2 契约草图**（api_spec §6 同口径），DirectLinkPurchase 直链购买路径不依赖 Discovery、v0.2 即有效。

---

## §3. OrderFulfilled D7 锁定形态 + 折扣归算位置（F-06 / F-11 收口记录）

> wire 权威：`eng_spec/event_wire_spec.md §5.2 E8`（D7 锁定形态，全站唯一）。本节在 L2 登记，作废 ddd 层旧形态。

### 3.1 锁定 payload（不含 `credits` 字段）

```yaml
OrderFulfilled:            # producer = commerce · subject commerce.evt.order_fulfilled
  account_id: uuid         # ✓
  kind:       enum {credits, file}   # ✓ 履约出口字面量（不是商品 kind！）
  ref:        text         # ✓ = order_no（消费端幂等键成分）
  amount_rmb: decimal?     # kind=credits 时携带（充值实付 ¥N）
  asset_ref:  text?        # kind=file 时携带
  # 不含 credits 字段 —— D7 锁定，F-06/F-11 收口
```

- **`kind` 是履约出口，不是商品 kind**：commerce `fulfill()` 做映射 `credits_pack → credits`、`nail_pack → file`。`OrderPlaced.kind` 仍是商品维度 `{credits_pack, nail_pack}`，两个 kind 字段闭集不同、不可混用。
- **作废条目**：v1 event flow 的 `OrderFulfilled{kind, ref, credits, days}` 旧形态及 course/subscription 履约分支；account-wallet L3 §4.2 曾消费的 `{kind=credits_pack, …, credits}` 形态（✅已回写 6/10，G-60）。

### 3.2 折扣归算在 account 消费侧（F-11 / GAP-DISCOUNT-LOC 裁决）

- **commerce 只传 `amount_rmb`，不算 credits**。
- **account 消费 `kind=credits` 时自算**：`credits = floor(amount_rmb × 100 / d)`，折扣档 `d`（1.0 / 0.8 / 0.65，边界含下限）按 PRICING §1；随后 `Credit(ref_no = order_no)` 入账，幂等地板 `credit_ledger UNIQUE(account_id, ref_no)`。
- **entitlement 消费 `kind=file`**：按 `(account_id, kind=asset, ref)` 幂等授予，与 credits 无关。
- 该裁决消除了「credits 字段双源生产」风险（commerce 算 vs account 算）；PRICING §1/§2 公式是唯一计算权威，account 是唯一计算位置。

---

## §4. 锻造域指针（L2 层承认登记 · 细节以 FORGE_DOMAIN_RESOLUTION R1-R8 为准）

> 本节**只登记 L2 层承认**，不复述设计。任何字段/参数/时序细节，以 `docs/FORGE_DOMAIN_RESOLUTION.md`（R1-R8）及其回写后的权威文件（migration_plan §6 / api_spec §5 / nailforge tech_design / SCOPE / SYSTEM_DESIGN）为准。

| # | L2 承认条目 | 修订对象 | 权威 |
|---|---|---|---|
| 1 | **ForgeJob 状态机加 `queued`**：`pending → queued → forging → done \| failed \| rejected`（queued = 受理完成「闸+reserve+enqueue 成功」后、worker 首个 phase 回调前） | v1 §5 ForgeJob 行的旧状态集 | R1 |
| 2 | **forge_steps 9 节点闭集**：`wind · reserve · fire · earth · engrave · water · void · escalate · fail_release`；旧四步 `parse\|generate\|validate\|package` 全面废弃（v0.1 残留） | v1 §5 Skill/ForgeJob 注记、各旧图步集 | R1 |
| 3 | **`forge_commit_intents`**：engrave 先行意图日志表（`skill_payload` + `skills_landed`），危险窗口补偿的真相载体，reconcile-sweeper 30s 扫描幂等补落 skills | v1/v2 无此建模（新增承认） | R8（DDL）/ R2-R3（时序与 sweeper） |
| 4 | **token 两级闸**：L0 受理粗闸（reserve 之前，`est > FORGE_TOKEN_BUDGET → 422 ErrTokenBudgetExceeded`，零计费）+ L1 运行累计硬闸（worker 内 `token_spent` 累加超限 → fail_release）；首免线同受闸约束（防免费滥用，PRICING §7） | v1/v2 无此建模（新增承认） | R4 |
| 5 | **计费锚点**：v0.2 受理时同步 reserve（free 优先、`ErrNoFreeQuota` 自动降级付费）；commit/release 由控制面在 `/internal/forge/:id/billing` 执行，worker 永不直连 account | v1 §5 ForgeJob 行为序 | R2 |
| 6 | **`brief_hash`**：`ForgeRequested` 载荷 `spec_hash → brief_hash`；`forge_jobs.spec` 列存 `{intent_brief, materials_ref?, brief_hash}` 受理快照（列名不改，注释改） | v2 forge 相关载荷 | R6 |

---

## §5. repositories/*.yaml 勘误登记（G-09）

### 5.1 勘误事实

1. **`repository_wallet.yaml` 缺 free 建模**：`invariants_enforced_by_aggregate_not_repo` 仅列 `balance >= 0 / reserved <= balance / refNo idempotency`，缺 **INV-W6**（§1.4）；Reservation 无 `kind` 概念。注：`ReserveFree/CommitFree/ReleaseFree` 是**聚合方法**而非仓储端口方法，端口签名（`FindByAccountId / Save / NextReservationId`）本身无需新增——缺的是不变量注记与聚合语义，不是端口。
2. **端口集与 v0.2 表集双向错位**：无 `repository_product.yaml`（products 表在档）；`repository_asset.yaml` 的 `issueDownload` 仅 302/403 两响应，未吸收 v3 ADR-013 的 202 `DownloadPending`；`repository_skillindex.yaml` 属 Discovery（P2 不部署）；`repository_payout.yaml` 的 refund 语境随 §2.2 封存；TTL sweeper / payout 确认 poller 所需的 `ListExpired / ListByStatus` 扫描方法在各 yaml 中全部缺位（实现级覆盖在 L3 的 sweep SQL + 部分索引）。
3. `repository_forgejob.yaml` 的状态机注记停留在 pre-R1 粗粒度（无 queued / 无 9 节点）。

### 5.2 裁决声明（不逐个回写）

> **repositories/*.yaml 自本文起定性为 v1/v2/v3 历史快照**（设计期端口意向），不再逐个回写维护。
> **codegen 的端口签名与查询方法**，一律以 **各 L3 `services/*/tech_design.md`（ports/仓储/sweep SQL 章节）+ `eng_spec/migration_plan.md` DDL（表/索引/约束即查询能力的地板）** 为准；事件 payload 以 `event_wire_spec.md` 为准。
> repositories yaml 仅在「L3 未覆盖的领域语义注记」上保留参考价值；凡与 L3/migration_plan 冲突处，yaml 一律让位。

---

## §6. Glossary 增补（5 词条 · additive over 既有 54 词条 = v1 30 + v2 10 + v3 14；增补后共 59）

格式沿 glossary_delta_v3：**definition** · context (BC) · aliases_forbidden · source · confidence。

free_forge_quota (FreeForgeQuota)
: Wallet 聚合字段 / `wallets.free_forge_quota` 列：每账号剩余首锻免费次数，默认 1（`integer NOT NULL DEFAULT 1 CHECK (>= 0)`）。`commit_free` 成功**恰一次** −1 且不写 credit_ledger；`release_free` 不消耗（失败复原）。不是 credits：不进 balance/reserved，不参与 `reserved <= balance` 约束（INV-W6，§1）。
: **context** Account/Wallet · **aliases_forbidden** 赠送 credits（首免不是 credits 入账，零 ledger 流水）、trial/试用期（无时间维度，是次数额度）、coupon（不可叠加/转让/购买） · **source** PRICING §0/§3/§7 + migration_plan §1.4 · **confidence** 0.9

queued
: ForgeJob 的受理完成态：闸（D2 形态闸 + L0 token 闸）+ reserve（free 或 paid）+ enqueue 全部成功后、worker 第一个 phase 回调到达前。`pending → queued → forging → …`（R1 闭集）；`queued_at` 驱动受理看门狗（`QUEUE_DEADLINE` 超时 → release → failed(enqueue_lost)）。对外 `202 {forge_id, status:"queued"}`。
: **context** Forge · **aliases_forbidden** pending（受理中，闸/reserve 未完成）、forging（worker 已开工）、waiting（非闭集词） · **source** FORGE_DOMAIN_RESOLUTION R1/R2 + SYSTEM_DESIGN 土域 W2 · **confidence** 0.9

forge_commit_intents (ForgeCommitIntent)
: engrave 先行意图日志（forge_db 表，R8 DDL）：控制面在 commit 计费成功后、skills 落库前，先单独事务写入 `{forge_id, reservation_id, action, skill_payload, skills_landed=false}`——危险窗口（已扣费但 skill 未落地）补偿的**真相载体**。reconcile-sweeper 每 30s 扫 `skills_landed=false AND committed_at < now()-ENGRAVE_GRACE` 行，从 `skill_payload` 幂等补落 skills + 补 outbox。已收敛行保留 30d。
: **context** Forge · **aliases_forbidden** outbox（outbox 是事件发布缓冲，本表是补偿真相源）、saga log（无多步编排，单一补落动作） · **source** FORGE_DOMAIN_RESOLUTION R3/R8 + SYSTEM_DESIGN 土域 §4-§6 · **confidence** 0.88

dead_events
: 域事件消费失败的**终点表**（每个有 durable consumer 的服务库各一张，event_wire_spec §4）：`MaxDeliver=5` 耗尽（第 5 次投递仍失败）→ 消费侧在本地库事务落 `dead_events` 行后 Ack 终止重投；毒丸（envelope/payload 解析失败）**不重试**直接落表（error 前缀 `poison:`）+ Ack。`id = event_id` 幂等。告警 `dead_events_total > 0`（ticket）；operator 修复根因后 `wb-events replay` 按行重发原 envelope 并标 `replayed_at`。
: **context** 全服务（事件 wire 层） · **aliases_forbidden** DLQ stream（v0.2 主路径是本地表落地，不是 NATS 死信流；forge.jobs.dlq 是工作队列的另一机制）、retry queue（落表即终止重投） · **source** event_wire_spec §1/§4 · **confidence** 0.9

brief_hash
: `intent_brief` 的哈希（codegen 默认 sha256 hex，待回写 R6 锁定算法），随 `ForgeRequested{forge_id, account_id, brief_hash}` 发出，并作为 `forge_jobs.spec` 受理快照 `{intent_brief, materials_ref?, brief_hash}` 的成分。**替代 v1/v2 的 `spec_hash`**——`forge_spec` 是 wind 节点的运行时产物，受理时不存在，故受理期幂等/溯源锚只能基于 intent_brief。
: **context** Forge · **aliases_forbidden** spec_hash（已废弃改名，R6）、Idempotency-Key（受理幂等键是 header + forge_jobs 约束，brief_hash 是载荷溯源字段） · **source** FORGE_DOMAIN_RESOLUTION R6 + event_wire_spec E20 注 · **confidence** 0.85

---

## §7. 销项对照（本文关闭了什么）

| 审计 §6 序号 | Finding | 本文章节 | 状态 |
|---|---|---|---|
| 1 | F-01 GAP-FFQ（P0，唯一硬阻塞） | §1 | ✅ L2 半边补齐（eng_spec 半边 6/10 已先行） |
| 3 | F-02 commerce kind | §2.1 | ✅ L2 登记收窄 |
| 4 | F-03 Refund | §2.2 | ✅ L2 登记废弃 |
| 5 | F-04 course/subscription | §2.3 | ✅ L2 登记废弃 |
| 9 | F-06 OrderFulfilled.kind（含 F-11 归算位置） | §3 | ✅ L2 登记 D7 锁定形态 |
| — | F-08 Discovery 残留 | §2.4 | ✅ 附带登记 P2 |
| — | G-09 repositories yaml 勘误 | §5 | ✅ 定性历史快照 + 裁决 codegen 源 |
| — | 词汇缺口（首免/queued/commit intents/dead_events/brief_hash） | §6 | ✅ 5 词条增补 |

**诚实残留（不在本文范围）**：ddd/diagrams 各 .mmd（event_flow v1 旧分支、trade_flow 无 202、state_payment_v3 的 refunded 出边、raw_source/state_order_v2 等）与 glossary v3 的 RefundRequest 词条原文**未加 banner**——属 G-61 同批的其它分派文件，按「历史文档加 banner 标注」规则另行处理；本文 §2/§3 的登记已在语义层覆盖其作废效力。
