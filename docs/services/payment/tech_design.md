---
# windborne · payment 服务 · L3 技术方案（一服务一目录 · 自包含）
# Forged with NailForge design_doc_forge.S0.2-E0-A0-L1 (a1→a10)
# 3×3 矩阵 (construction × engineering × runtime) × (kernel/product/appearance) collapse 进 §0..§9
# kernel = 领域聚合/不变量 · engineering = API/schema/事件/ACL · runtime = poll worker/部署/可观测
service: payment
port: 8083
db: payment_db
forge:
  organ_nail: design_doc_forge.S0.2-E0-A0-L1
  flow: "a1 kernel.construct → a2 kernel.product → a3 kernel.appearance → a4 eng.construct → a5 eng.product → a6 eng.appearance → a7 runtime.construct → a8 runtime.product → a9 audit(禁伪) → a10 contract"
  matrix_cells:
    construction.kernel: "§1 领域模型（PaymentIntent + amount_locks + Payout[P1]）· a1"
    construction.product: "§0 职责边界 · a2"
    construction.appearance: "§6 业务计算（报价+对账 mermaid）· a3"
    engineering.kernel: "§3 DB schema（up/down + 约束 + 索引）· a4"
    engineering.product: "§2 API 端点表 + §4 事件 in/out · a5"
    engineering.appearance: "§5 ACL + 外部协议（错误码 / 验签 / log）· a6"
    runtime.kernel: "§7 可观测 + 测试（实现路径含 poll worker）· a7"
    runtime.product: "§7 部署 / 回滚 / on-call · a8"
    runtime.appearance: "FM-DD-02 已知 gap（v0.1 缺 runtime.appearance）→ §7 可观测+测试近似补全；§9 标 partial"
envelope:
  producer: claude-opus-4-8[1m]
  produced_at: "2026-06-09T00:00:00Z"
  expires_at: "2027-06-09T00:00:00Z"
  recheck_at: "2026-12-09T00:00:00Z"
  confidence: 0.83
  audience: [backend_engineer_implementing_payment, tech_lead_reviewing_money_path, ops_on_call]
authority_chain:   # 冲突裁决顺序（高→低）；以 L1 §0 v0.2 + 业务为准，不臆造
  - "L1 最高: ARCHITECTURE.md §0 v0.2 范畴收缩（固定 1:6 / 无 Refund / payout=P1 / 金额即键 / mismatch→quarantine）"
  - "B4 集成权威 ✅已裁决: eng_spec/payment_integration_spec.md（P1-P9 + X1-X14 修正）——三家外部系统 adapter 出入站契约 / payment-0002 schema 增量 / provider_poll_reconciler / 迟到支付处置，与 TECH_DESIGN §4 及本文旧述冲突处一切以彼为准（本文已按其 §7 W1-W7 回写）"
  - "L1 验签: TECH_DESIGN.md §4（V免签 md5 / BTCPay HMAC raw-bytes / TRON 代付）+ §10 安全红线（X1/X4/X5/X6 修正处以 payment_integration_spec 为准）"
  - "业务计算: BUSINESS_LOGIC.md + PRICING_AND_BILLING.md（¥→USDT 报价 /6+δ + 对账原子流程）"
  - "L2 切片: ddd/{design_doc.md(v1 §5/§7), design_doc_delta_v3.md §3/§4} + ddd/diagrams/state_payout.mmd + ddd/repositories/{repository_paymentintent.yaml,repository_payout.yaml}"
  - "L2 工程: eng_spec/{api_spec.md §3, migration_plan.md §3, backend_eng_spec.md §4.4/§4.5}"
  - "L2 交互图: diagrams/{external_systems.mmd, db_interaction_recharge.mmd}"
invariants_locked:   # 不改名（任务强约束）
  - amount_as_key                    # 金额即键
  - no_silent_settle                 # 禁静默 settle
  - tail_no_reuse                    # tail 不复用
  - payout_no_debit_before_confirm   # payout 确认前不 debit
  - outbox                           # save aggregate + INSERT outbox 同一 tx
---

# windborne · payment 服务技术方案（L3 · 自包含）

> 本文是 payment **一个服务**的全部技术方案。自包含——实现者不必翻阅其它 L2 文档即可落地。
> 锻造自 NailForge `design_doc_forge.S0.2`，按 a1→a10 跑；3×3 矩阵（construction × engineering × runtime）×（kernel/product/appearance）压缩进 §0..§9。
> **逻辑图**后续由 `technical_diagram_forge` 单出；本文 §6 内联两张 mermaid（¥→USDT 报价 + 链上对账）。
> **冲突裁决**：以 L1 `ARCHITECTURE.md §0 v0.2` + 业务为准，不臆造；诚实标 partial/TBD（见 §9）。

---

## 0. 职责边界（construction.product · a2）

### 0.1 一句话职责
payment 是 windborne 的 **收付款适配 + 金额对账核心**：把「微信(V免签) / USDT(BTCPay)」两条**收款**轨、与「USDT(TRON) **代付** P1」一条出款轨，收敛成统一的 `Provider` / `PayoutProvider` ACL 端口；用 **「金额即键」** 完成链下/链上对账，用事件把「钱到账」与「履约（钱包加次 / 发权益）」彻底解耦。

### 0.2 IN（payment 做）
- **PaymentIntent**：收款意图聚合。金额即键；`expected` ✅已裁决（P1）：CNY 轨 = 登记 V免签响应 `reallyPrice`（商户**不预分配**尾数），USDT 轨 = `base + δ`（我方分配）；webhook/poller 按 `provider_ref`（payId/invoiceId）反查 + 验签 + decimal 金额校验 + settle-once（P2）；`expired` TTL sweep；provider 开票失败 → `failed_provision`（P5）；mismatch → quarantine（**禁静默 settle**）。
- **amount_locks**：金额唯一性账本（✅已裁决 P1 双轨语义，payment_integration_spec §4.1）。USDT 轨 = 分配唯一尾数 δ（6dp）；CNY 轨 = 登记 reallyPrice（V免签服务端 tmp_price 错位，非我方分配）。`(currency, locked_amount)` 复合唯一；**tail 不复用**（释放后 24h 宽限期内不复用）；池耗尽 → busy retryable。
- **Payout（P1）**：USDT 对外代付聚合。状态机 `requested→signing→broadcast→confirmed|failed|frozen`；**poll worker** 轮询确认 + 退避 rebroadcast；TTL 未确认 → frozen（operator review，不静默挂起）；`payoutNo` 幂等；`txHash` 链上幂等锚；**余额确认前不 debit**。
- **ACL 端口**：`Provider`（微信 V免签 + BTCPay）+ `PayoutProvider`（TRON 签名广播）。domain 不 import 任何外部 SDK，适配器在 `payment/infra`。
- **webhook 验签**：V免签 `md5(payId+param+type+price+reallyPrice+key)`（query **原始字面量**拼接）+ 成功回执 = **HTTP 200 且 body 精确小写 `success`**（✅X4 措辞更正）；BTCPay `HMAC-SHA256` over **raw bytes** + 定时安全比较，事件矩阵 9 行见 payment_integration_spec §2.4（结算金额**回查 invoice 取 `paidAmount`**，X7——「只认 InvoiceSettled」旧述漏 underpay/迟到分支，作废）。
- **provider_poll_reconciler**（✅已裁决 P3，payment_integration_spec §5）：第 4 个后台 worker，30s 轮询在途 intent（CNY `getOrder` / USDT `GET invoice`），与 webhook **双路汇聚同一 settle-once 入口**——V免签 notify **上游零重试**（X2），poller 是唯一恢复路径。
- **outbox**：save aggregate + INSERT outbox 同一 tx，relay 转发 NATS（解决 dual-write）。

### 0.3 OUT（payment 不做 · 边界硬线）
| 不做 | 归属 | 依据 |
|---|---|---|
| credits 钱包 / reserve-commit-release / 加次 | **account 服务** | TECH_DESIGN §2/§3.3；payment 不碰钱包内部 |
| 订单生命周期 / 履约编排 | **commerce（消费 PaymentSettled）** | 履约 saga 事件驱动 |
| 发 asset 权益 / 签名下载 URL | **entitlement 服务** | api_spec §4 |
| **汇率 / 报价服务** | **不存在**（固定 1 USDT=6 元，常量配置） | ARCHITECTURE §0 v0.2(4)；PRICING §0 |
| **Refund 聚合 / 退款端点 / `refunds` 表** | **移出系统**（退款走邮件人工） | ARCHITECTURE §0 v0.2(3)；BUSINESS_LOGIC §6 |
| 多链 / EVM 代付 | TRON/TRC20 优先（schema 留 EVM 枚举位） | TECH_DESIGN §4.2/§4.3 |
| 托管钱包 / 自动续费 | descope | ARCHITECTURE §6 |

> ⚠️ **去 Refund 裁决（v0.2 与 L2 v3 冲突，以 L1 为准）**：L2 `design_doc_delta_v3.md §10` 曾建 `RefundRequest` 聚合 + `/v1/refund` 端点 + `refunds` 表（USDT 退款复用 payout 轨）。但 **ARCHITECTURE §0 v0.2(3) 明确「退款移出系统、去掉 Refund 聚合/端点」**，该块「优先于下方冲突条目」。故本服务**不建 Refund 聚合、不开 `/v1/refund`、不建 `refunds` 表**；多付/少付一律 → quarantine → 邮件人工。L2 v3 / api_spec §3.2 / migration_plan §3.4 的 refund 段在本服务视为 **被 v0.2 收缩否决**，仅作历史 trace 记于 §9。`hot_wallet_ledger` 因 payout debit-once 仍**保留**（不是退款专属）。

### 0.4 与上下游关系
```
commerce  ──REST sync──▶  payment.CreateIntent(order)            # 下单即建收款意图（customer_supplier）
external  ──webhook────▶  payment(/webhooks/wechat|/usdt)        # 链下/链上到账回调（ACL）
payment   ──PaymentSettled / PaymentIntentExpired──▶ NATS ──▶ commerce（置单 paid/expired）
                                                          └──▶ account（OrderFulfilled→钱包加次，间接）
operator  ──REST──▶  payment.RequestPayout(payoutNo,...)         # P1 对外代付
payment   ──PayoutBroadcast/Confirmed/Failed/Frozen──▶ NATS      # 代付状态外溢（published_language）
```
- 上游 **customer_supplier（同步）**：commerce → payment（建意图）。
- 外部 **anticorruption_layer**：V免签 / BTCPay / TRON 全部在 ACL 适配器后，domain 无 SDK import。
- 下游 **published_language（异步）**：所有结算/过期/代付事实经 outbox→NATS 外溢，下游幂等消费。

---

## 1. 领域模型（construction.kernel · a1）

Payment BC（core）三个聚合，全 `state_based`（GORM/Postgres，非 event-sourced），`collection_oriented` repository、repo 接口在 domain 层（hexagonal port），一聚合一事务、by-id 跨聚合引用。

### 1.1 聚合速览

| 聚合 | 根 / 子 | 业务键（幂等锚） | 状态 | 关键不变量 |
|---|---|---|---|---|
| **PaymentIntent** | root：PaymentIntent · child：AmountLock | `order_no`（`unique`） | `created→processing→settled \| expired \| mismatched \| failed_provision`（✅P5 扩；`expired\|failed_provision→mismatched(late_after_expire)` 新边，X13） | 金额即键、settle-once、禁静默 settle |
| **amount_locks（AmountLock）** | child of PaymentIntent | `(currency, locked_amount)`（pending 内复合唯一，✅P1） | `held→released`（`released_at` 24h 宽限） | **tail 不复用**（`EXCLUDE (currency, locked_amount) WHERE held` + 24h 不复用） |
| **Payout（P1）** | root：Payout | `payout_no`（PK）+ `tx_hash`（链上锚） | `requested→signing→broadcast→confirmed \| failed \| frozen` | **确认前不 debit**、payoutNo 幂等、frozen 非死路 |

### 1.2 PaymentIntent 聚合 + amount_locks（收款 · P0）

**对象**：一笔收款意图。绑一个 `order_no`、一个 `provider`（`wechat_vmq` / `usdt_btcpay`）、一个 `expected_amount`（✅已裁决 P1：**CNY 轨 = createOrder 响应的 `reallyPrice`**——商户传业务**原价**、**不预分配尾数**，并发同价错位由 V免签服务端 tmp_price 表自动 ±0.01 完成；**USDT 轨 = `base + δ`**，我方分配）、一个 child `AmountLock`（登记该唯一金额）。

**状态机**（✅已裁决：含 payment_integration_spec §4.4 增量——`failed_provision` 态 + `late_after_expire` 边；`state_payment_v3.mmd` 待回写）：
```
created ──(provision 成功, tx2 回写 reallyPrice/invoiceId)──▶ processing ──(验签 OK + decimal 金额校验)──▶ settled [终态 · emit PaymentSettled]
created ──(provider 开票失败, P5)──────────────────────────▶ failed_provision [终态* · 释放 lock · 不发 PaymentIntentExpired]
created|processing ──(TTL sweep)───────────────────────────▶ expired    [emit PaymentIntentExpired · 释放 δ]
created|processing ──(验签 OK 但金额不符)──────────────────▶ mismatched [终态 · emit PaymentAmountMismatched · operator 升级]
expired|failed_provision ──(真实到账迟到)──────────────────▶ mismatched(late_after_expire) [✅新边 X13 · 打破「expired 吸收态」 · spec §4.4]
```

**不变量（聚合方法内强制，不改名）**：
1. **`amount_as_key`（金额即键）**：每笔 pending 收款的应付金额全局唯一——USDT 轨叠加唯一微尾数 δ（`expected = base + δ`），CNY 轨由 V免签 tmp_price 错位（登记 `reallyPrice`）。✅已裁决（P2）：回调/轮询**按 `provider_ref`（payId/invoiceId）精确反查**意图，金额唯一性降级为 settle 前 decimal 校验 + 迟到/人工对账的取证键（`wrong_slot` 因此 v0.2 不再产生，枚举保留）。
2. **settle-once**：仅 `created|processing → settled` 一次；已 `settled` 的重复 webhook/poll → 幂等 no-op 返回 `success`（不二次置位、不二次出事件）。`settled/mismatched` 为吸收态。
3. **`no_silent_settle`（禁静默 settle）**：验签通过但 `paid_amount != expected`（underpay/overpay）、或 `expired|failed_provision` 后真实到账（`late_after_expire`）时，**绝不**置 `settled`；置 `mismatched` + `mismatch_kind` + emit `PaymentAmountMismatched` + 升级 operator（邮件人工）。**自动 settle 一个错金额是禁止的**（财务红线）；**过期后绝不静默 settle**（spec §4.4）。
4. **签名先行**：任何置位（settle/quarantine）前必须先验签通过；验签失败不改任何行、不出 outbox（仅 log+alert）。
5. **`outbox`**：UPDATE intent + UPDATE amount_lock + INSERT outbox 在**同一 tx**。

**AmountLock（金额唯一性账本）不变量（✅已裁决 P1 双轨 · payment_integration_spec §4.1）**：
- **`tail_no_reuse`（tail 不复用）**：`EXCLUDE (currency WITH =, locked_amount WITH =) WHERE state='held'`（复合，币种隔离：¥100.01 与 100.01 USDT 不互斥）—— 两个 pending intent 永不共享同一金额；释放后 **24h 宽限期内不复用**（`released_at`；迟到到账在金额取证维度仍唯一，与 BTCPay monitoringExpiration 24h 对齐）。
- **USDT 轨 δ**：`δ ∈ 0.000001 .. 0.000999`（6dp，约 999 槽 / base）；分配查询排除 held + 24h 内 released 槽（SQL 见 §3.2，✅替换旧「SELECT 未占用最小 δ」）。
- **CNY 轨**：`locked_amount` = createOrder 返回的 `reallyPrice`（**非我方分配**；✅X1：旧「商户 +0.01..0.99 预分配」作废）；EXCLUDE 在 CNY 域是 V免签侧唯一性的本地镜像 + fork 漂移防线。
- **池耗尽**：同 base 并发 > 池容量 → `AmountAllocator` 抛 `ErrAmountSlotExhausted`（**retryable busy**，非静默），上游 commerce 返 503/重试，不复用尾数。短 intent TTL 释放槽缓解。
- **释放**：intent 进 `settled` / `expired` / `mismatched` / `failed_provision` → `state='released', released_at=now()`（槽 24h 宽限后回池）。

### 1.3 Payout 聚合（USDT 对外代付 · P1）

**对象**：一笔对外打款（从自有 TRON 热钱包发 USDT 到外部地址）。L1 P1 一等目标（**不在 OUT 列**）。对齐 `ddd/diagrams/state_payout.mmd`。

**状态机**：
```
[*] ──request(payoutNo,toAddress,amount)──▶ requested
requested ──preflight OK(余额足 + 地址干净)──▶ signing ──PayoutProvider 签+广播 TRON──▶ broadcast
requested ──热钱包余额不足──────────────────▶ failed   [终态 · 不 debit]
requested ──地址风险标记 / 超额度上限────────▶ frozen   [operator-pending · 不 debit]
signing   ──签名错 / provider 拒───────────▶ failed   [终态 · 不 debit]
broadcast ──链上确认数达阈值────────────────▶ confirmed[终态 HAPPY · ★唯一 debit 点]
broadcast ──超 max rebroadcast 仍 dropped───▶ failed   [终态 · 不 debit]
broadcast ──poll TTL 内无确认────────────────▶ frozen   [operator 升级 · 不静默挂起]
frozen    ──operator 处置(cancel/write-off)──▶ failed   [终态]
frozen    ──operator 重发干净地址────────────▶ 新 payoutNo（不是回边，是新聚合）
```

**不变量（不改名）**：
1. **`payout_no_debit_before_confirm`（确认前不 debit）**：热钱包**只在 `confirmed` 落账一次**（`hot_wallet_ledger UNIQUE(ref_no)` 兜底 debit-once）。`requested/signing/broadcast/failed/frozen` 任何状态都**不动**热钱包余额。
2. **payoutNo 幂等**：`unique payout_no`；重发同 payoutNo → no-op 返回 prior state（不重复签名/广播/扣款）。
3. **txHash 链上锚**：`broadcast` 起记 `tx_hash`，作链上幂等锚——poll worker 重启后凭 txHash 续查确认，不会重广播出第二笔链上交易（受 rebroadcast 退避约束）。
4. **frozen 非死路**：`frozen` 是 operator-pending（地址风控 / TTL 无确认），可解到 `failed`（cancel/write-off）或重发为**新 payoutNo**；不静默挂起。
5. **debit 与 confirm 同 tx**：`Payout.confirm()` + `INSERT hot_wallet_ledger(delta<0)` + INSERT outbox(PayoutConfirmed) 同一 tx。

### 1.4 值对象（VO · 来自 ddd §5 + delta_v3 §11，本服务相关项）

| VO | 字段 | 约束 |
|---|---|---|
| `Money` | amount(6dp for USDT / 2dp for CNY), currency∈{CNY,USDT} | equals-by-value；ctor 校验；CNY 恰好 2dp 字符串字面量（✅X5 归因更正：坑在「签名必须用与请求/回调完全相同的字面量」，非「整数报错」；验签取 query 原始字面量，比对转 decimal） |
| `ProviderRef` | string（payId / invoiceId） | webhook 关联键 |
| `ChainAddress` | value, chain∈{TRON,EVM} | ctor 地址合法（TRON `T` 开头） |
| `PayoutNo` | string（业务键） | 非空；幂等键 |
| `TxHash` | string（链上） | 链上广播锚 |
| `MismatchKind` | enum{underpay, overpay, wrong_slot, late_after_expire} | quarantine 归因（✅X13 扩 `late_after_expire`；`wrong_slot` v0.2 不再产生，枚举保留免 down 不可逆） |
| `AmountAllocator` | 领域服务（stateless） | USDT 轨分配 pending 内唯一 δ（排除 24h 宽限内 released 槽，✅P1）；池满 → `ErrAmountSlotExhausted` |
| `SignatureVerifier` | 领域服务（stateless） | md5(V免签) / HMAC-SHA256 raw-bytes(BTCPay) 验签 |
| `Provider` | domain port（ACL→V免签+BTCPay） | `CreateIntent` / `VerifyCallback`（impl 在 infra） |
| `PayoutProvider` | domain port（ACL→TRON） | `Sign` / `Submit` / `GetConfirmations` / `Rebroadcast`（impl 在 infra） |

### 1.5 领域层 Go 参考（hexagonal · domain 零 framework import）

```go
// ─────────── payment/domain (Domain layer · 不 import gorm/gin/任何 provider SDK) ───────────
package domain

import (
	"errors"
	"time"

	"github.com/google/uuid" // 纯值库，非 framework
)

var (
	ErrSettleOnce          = errors.New("payment intent already settled (settle-once)")
	ErrAmountMismatch      = errors.New("paid amount does not exactly match expected (quarantine, never silent-settle)")
	ErrAmountSlotExhausted = errors.New("unique-tail pool exhausted for this base (retryable busy; never reuse a tail)")
	ErrIntentTerminal      = errors.New("payment intent is in a terminal state")
	ErrPayoutNotBroadcast  = errors.New("payout not in broadcast state (cannot confirm)")
	ErrInsufficientHotWallet = errors.New("hot wallet balance insufficient (no debit)")
)

// ── PaymentIntent 聚合根 ──
type intentState int

const (
	created intentState = iota
	processing
	settled
	expired
	mismatched
	failedProvision // ✅已裁决 P5：provider 开票失败终态*（唯一出边 = late_after_expire 转 quarantine）
)

type PaymentIntent struct {
	id             uuid.UUID
	orderNo        string      // 业务键 · unique
	provider       string      // wechat_vmq | usdt_btcpay
	providerRef    string      // payId / invoiceId
	expected       Money       // base + δ ★ 金额即键
	paid           *Money      // 仅 mismatched/settled 时有
	mismatchKind   *string
	lock           *AmountLock // child：δ 尾数槽
	state          intentState
	expiresAt      time.Time
	uncommitted    []any       // → outbox（同一 tx 落库）
	now            func() time.Time
}

// Settle: 验签 OK 后调用（webhook 与 poller 双路汇聚同一入口，spec §5.5）。强制 settle-once + decimal 金额校验 + 禁静默 settle。
func (p *PaymentIntent) Settle(paid Money) (PaymentSettled, error) {
	if p.state == settled { // settle-once：重复 webhook/poll → 幂等 no-op
		return PaymentSettled{}, nil
	}
	if p.state == expired || p.state == mismatched || p.state == failedProvision {
		return PaymentSettled{}, ErrIntentTerminal // ✅过期/失败后绝不静默 settle——迟到到账走 Quarantine(late_after_expire)（spec §4.4）
	}
	if !paid.Equals(p.expected) { // ★ no_silent_settle：金额不精确匹配，绝不 settle
		return PaymentSettled{}, ErrAmountMismatch
	}
	p.state = settled
	p.lock.release() // δ 槽回池
	ev := PaymentSettled{Meta: p.meta(), OrderNo: p.orderNo, Amount: paid}
	p.uncommitted = append(p.uncommitted, ev)
	return ev, nil
}

// Quarantine: 验签/轮询 OK 但金额不符，或 expired|failed_provision 后真实到账迟到。置 mismatched，绝不 settle。
// ✅已裁决守卫（X13 · spec §4.4）：放行 expired|failed_provision → mismatched **当且仅当** kind=="late_after_expire"。
func (p *PaymentIntent) Quarantine(paid Money, kind string) (PaymentAmountMismatched, error) {
	if p.state == settled || p.state == mismatched {
		return PaymentAmountMismatched{}, ErrIntentTerminal
	}
	if (p.state == expired || p.state == failedProvision) && kind != "late_after_expire" {
		return PaymentAmountMismatched{}, ErrIntentTerminal
	}
	p.state = mismatched
	p.paid = &paid
	p.mismatchKind = &kind
	p.lock.release()
	ev := PaymentAmountMismatched{Meta: p.meta(), IntentID: p.id, Expected: p.expected, Paid: paid, Kind: kind}
	p.uncommitted = append(p.uncommitted, ev)
	return ev, nil // 调用方升级 operator（邮件人工），系统不自动退补
}

// Expire: TTL sweep（或 V免签 state=-1 / BTCPay InvoiceExpired 镜像，幂等汇聚）。释放槽，发 PaymentIntentExpired（commerce 取消单）。
// 注意：failed_provision **不发** PaymentIntentExpired（order 由 commerce 自身 sweep 收尾，避免双信号，spec §4.4）。
func (p *PaymentIntent) Expire() (PaymentIntentExpired, error) {
	if p.state == settled || p.state == mismatched || p.state == failedProvision {
		return PaymentIntentExpired{}, ErrIntentTerminal
	}
	if p.state == expired {
		return PaymentIntentExpired{}, nil // 幂等
	}
	p.state = expired
	p.lock.release()
	ev := PaymentIntentExpired{Meta: p.meta(), IntentID: p.id, OrderNo: p.orderNo}
	p.uncommitted = append(p.uncommitted, ev)
	return ev, nil
}

func (p *PaymentIntent) PullEvents() []any { ev := p.uncommitted; p.uncommitted = nil; return ev }
func (p *PaymentIntent) meta() EventMeta   { return EventMeta{EventID: uuid.New(), OccurredAt: p.now(), Version: 1} }

// ── AmountLock child：tail 不复用由 DB EXCLUDE 约束 + 此处分配逻辑共同保证 ──
type AmountLock struct {
	id           uuid.UUID
	lockedAmount Money // base + δ；pending 内唯一
	state        string // held | released
}
func (l *AmountLock) release() { l.state = "released" }

// ── Payout 聚合根（P1）──
type payoutState int

const (
	requested payoutState = iota
	signing
	broadcast
	confirmed
	failed
	frozen
)

type Payout struct {
	payoutNo      string // PK · 幂等锚
	toAddress     ChainAddress
	amount        Money
	state         payoutState
	txHash        string // 链上锚；broadcast 起有值
	confirmations int
	reason        string
	uncommitted   []any
	now           func() time.Time
}

// Confirm: ★ 唯一 debit 点。确认前任何状态都不动热钱包。
func (po *Payout) Confirm(confirmations int) (PayoutConfirmed, error) {
	if po.state == confirmed {
		return PayoutConfirmed{}, nil // 幂等
	}
	if po.state != broadcast {
		return PayoutConfirmed{}, ErrPayoutNotBroadcast // 只能从 broadcast 确认
	}
	po.state = confirmed
	po.confirmations = confirmations
	ev := PayoutConfirmed{Meta: po.meta(), PayoutNo: po.payoutNo, TxHash: po.txHash, Confirmations: confirmations}
	po.uncommitted = append(po.uncommitted, ev)
	// 调用方在同一 tx 内 INSERT hot_wallet_ledger(delta<0, ref_no=payoutNo) —— UNIQUE 兜底 debit-once
	return ev, nil
}
func (po *Payout) PullEvents() []any { ev := po.uncommitted; po.uncommitted = nil; return ev }
func (po *Payout) meta() EventMeta   { return EventMeta{EventID: uuid.New(), OccurredAt: po.now(), Version: 1} }

// ── 领域层 repository PORT（impl 在 infra；domain 永不见 gorm/TRON SDK）──
type PaymentIntentRepository interface {
	FindById(id uuid.UUID) (*PaymentIntent, error)
	FindByProviderRef(provider, providerRef string) (*PaymentIntent, error) // webhook 关联
	Save(p *PaymentIntent) error // intent+lock+outbox 同一 tx
	NextIntentId() uuid.UUID
}
type PayoutRepository interface {
	FindByPayoutNo(payoutNo string) (*Payout, error)
	Save(po *Payout) error // payout(+hot_wallet_ledger on confirm)+outbox 同一 tx
}
// ACL ports（impl: WeChatProvider / BTCPayProvider / TronPayoutAdapter，全在 payment/infra）
type Provider interface {
	Name() string
	CreateIntent(orderNo string, expected Money, providerCfg any) (payInfo any, providerRef string, err error)
	VerifyCallback(raw []byte, headers map[string]string) (paid Money, providerRef string, ok bool, err error)
}
type PayoutProvider interface { // ACL → TRON
	Sign(to ChainAddress, amount Money, payoutNo string) (signedTx []byte, err error)
	Submit(signedTx []byte) (txHash string, err error)
	GetConfirmations(txHash string) (int, error)
	Rebroadcast(txHash string) error
}
```

---

## 2. API 端点表（engineering.product · a5）

约定（同 api_spec §0）：`internal` = 服务间调用（不经 Gateway，mTLS/网络策略）；`webhook-sig` = 无 JWT，靠 provider 签名认证；`jwt+owner` = JWT 且调用者拥有目标资源。错误体统一 `{ "error": { "code", "message", "detail" } }`；错误码→HTTP 状态全站映射 ✅已裁决（O4）落 api_spec §0。Money = decimal 字符串 + currency；一聚合一事务，跨 BC 经 outbox+事件；✅已裁决（O2）：不加 version 列，全部 serializable 写路径在应用层做冲突重试（40001 重试 ≤3 次，10ms 起指数退避）。**无 `/v1/refund`（v0.2 去 Refund，见 §0.3）**。

### 2.1 收款 · 意图 + webhook（P0）

| Method | Path | Auth | 幂等键 | tx（isolation / scope） | 错误码 | Req → Resp |
|---|---|---|---|---|---|---|
| POST | `/internal/intents` | internal（commerce→payment 同步） | `body:order_no` → `payment_intents`(unique) | tx1+tx2 serializable / single_aggregate(PaymentIntent+AmountLock)；provider 开票在 **tx 外**（per_external_call，✅X14；链路 = spec §1.7 / 本文 §6.1） | `ErrAmountSlotExhausted`(503 busy)、`ProviderUnavailable`(503，✅P5：intent→`failed_provision`+释放 lock，order 留 placed) | `{order_no, expected_amount, provider}` → `201 {intent_id, provider_ref, pay_info{qr/checkout}, expires_at}` |
| **GET** | `/webhooks/wechat` | webhook-sig（md5） | `provider:payId` → `payment_intents.provider_ref` | serializable / single_aggregate(PaymentIntent) | `SignatureInvalid`、`ErrAmountMismatch`→quarantine | ✅已裁决（X3 方法 POST→GET）V免签 notify query（payId,param,type,price,reallyPrice,sign）→ 成功 = **HTTP 200 且 body 精确小写 `success`**（✅X4，无 BOM/空白/引号/JSON）；失败返 `"fail"` |
| POST | `/webhooks/usdt` | webhook-sig（HMAC-SHA256 raw bytes） | `provider:invoiceId` → `payment_intents.provider_ref` | serializable / single_aggregate(PaymentIntent) | `SignatureInvalid`、`ErrAmountMismatch`→quarantine | BTCPay 事件 raw body（矩阵 9 行 ✅spec §2.4；payload 无 amount，`InvoiceSettled` **回查 invoice 取 paidAmount**，X7）→ `200` |
| GET | `/internal/intents/:intent_id` | internal | n/a（read） | none | `ErrNotFound` | → `200 PaymentIntent{state, expected, paid_amount?, mismatch_kind?}` |

> webhook settle 三不变量：**settle-once + decimal 金额校验 + 验签先行**。验签 OK 但金额不符 → `mismatched(quarantine)` + `PaymentAmountMismatched{kind}` + operator 升级，**禁静默 settle**。webhook 与 §7.1 provider_poll_reconciler **双路汇聚同一幂等入口** `applyProviderPaid`（spec §5.5）。
> ✅已裁决（X2/X3 · payment_integration_spec §1.5）：V免签 notify 为 **GET**，验签 `md5(payId+param+type+price+reallyPrice+VMQ_KEY) == sign`（取 query **原始字面量**拼接），按 `payId` 反查 intent（P2）；**上游零重试**——不返 success 仅置 V免签订单 state=2、永不再通知，旧「server 会重投」表述作废，**provider_poll_reconciler 为唯一恢复路径**。

### 2.2 代付 · USDT（P1）

| Method | Path | Auth | 幂等键 | tx | 错误码 | Req → Resp |
|---|---|---|---|---|---|---|
| POST | `/v1/payout` | jwt+owner（operator/self） | `header:Idempotency-Key` + `body:payout_no` → `payouts`(PK) | serializable / single_aggregate(Payout)；TRON sign/broadcast 在 **tx 外**（per_external_call） | `ErrInsufficientHotWallet`、`AddressFlagged`、`ValidationError` | `{payout_no, to_address, amount}` → `202 Payout{payout_no, state:"requested"}` |
| GET | `/v1/payout/:payout_no` | jwt+owner | n/a（read） | none | `ErrNotFound` | → `200 Payout{state, tx_hash?, confirmations, reason?}` |
| POST | `/internal/payout/:payout_no/confirm` | internal（**poll worker** 调用） | `body:payout_no`（debit-once on confirmed） | serializable / single_aggregate(Payout + hot_wallet_ledger) | 状态守卫（非 broadcast 拒确认） | `{confirmations}` → `200 {state:"confirmed"}` |

> 代付状态机 `requested→signing→broadcast→confirmed|failed|frozen`；热钱包**只在 `confirmed` 落账一次**（`hot_wallet_ledger UNIQUE(ref_no)` 兜底）。signing/fail/freeze 由 poll worker / preflight 内部驱动（无独立公开端点，经 confirm/内部状态推进）。TRON SDK 只在 `payment/infra`（ACL `PayoutProvider`）。
> **去 Refund**：api_spec §3.2 原列 `POST /v1/refund`，v0.2 否决（§0.3）；本表不含。

---

## 3. DB Schema（engineering.kernel · a4 · payment_db）

`golang-migrate` 版本化 SQL；database-per-service，**无跨库 FK/join**（`order_no` 等是普通 id 列，靠事件对账）。Money = `numeric(38,8)`（decimal，禁 float；USDT 6dp 在该精度内）；ids = `uuid`(uuid_v7, app 生成)；status = `text` + `CHECK` 枚举；`created_at/updated_at = timestamptz default now()`。**每个 schema_change 必带 up + down**（PR-BE-SPEC-02，`migrations_with_down_pct=100`）。

`payment_db` 表：`payment_intents / amount_locks / payouts / hot_wallet_ledger / idempotency_keys / outbox`。**无 `refunds` 表**（v0.2 去 Refund，§0.3）。
> ✅已裁决（W3）：本节 DDL 为 **payment-0001 基线 + payment-0002 增量（payment_integration_spec §4）合并后的最终形态**；增量迁移的 up/down 原文以 spec §4 / migration_plan §3 为准，本节 down 为整表 DROP（合并视图）。

### 3.1 payment_intents（states 含 expired/mismatched/**failed_provision**；+paid_amount/mismatch_kind/provider_order_id/provision_attempts/pay_info）
```sql
-- up（0001+0002 合并形态）
CREATE TABLE payment_intents (
  id                 uuid PRIMARY KEY,
  order_no           text NOT NULL,                      -- by-id ref（无跨库 FK）
  provider           text NOT NULL CHECK (provider IN ('wechat_vmq','usdt_btcpay')),
  provider_ref       text,                               -- ✅语义锁定（P2）：wechat_vmq=我方 payId("<intent_id>-<attempt>") / usdt_btcpay=invoiceId（反查键）
  provider_order_id  text,                               -- 0002：V免签云端 orderId（getOrder/closeOrder 凭据）；BTCPay 轨 NULL
  provision_attempts integer NOT NULL DEFAULT 0,         -- 0002：createOrder/开票尝试数；payId attempt 来源
  pay_info           jsonb,                              -- 0002：{qr,is_auto,really_price} | {checkout_link}（P5 成功回写）
  expected_amount    numeric(38,8) NOT NULL,             -- CNY=reallyPrice / USDT=base+δ ★ 金额即键
  paid_amount        numeric(38,8),                      -- 仅 settled/mismatched 有值
  mismatch_kind      text CHECK (mismatch_kind IN ('underpay','overpay','wrong_slot','late_after_expire')),  -- 0002/X13 扩
  state              text NOT NULL DEFAULT 'created'
                     CHECK (state IN ('created','processing','settled','expired','mismatched','failed_provision')),  -- 0002/P5 扩
  expires_at         timestamptz NOT NULL,
  created_at         timestamptz NOT NULL DEFAULT now(),
  updated_at         timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_intent_order UNIQUE (order_no)           -- 一单一意图
);
CREATE INDEX ix_intents_provider_ref ON payment_intents (provider, provider_ref);  -- webhook/poll 反查
CREATE INDEX ix_intents_sweep ON payment_intents (state, expires_at)
  WHERE state IN ('created','processing');               -- TTL expiry sweep
CREATE INDEX ix_intents_poll ON payment_intents (provider, state)
  WHERE state IN ('created','processing') AND provider_ref IS NOT NULL;  -- 0002：poller 主扫描面（spec §5.2）
CREATE INDEX ix_intents_late_watch ON payment_intents (provider, state, expires_at)
  WHERE state = 'expired';                               -- 0002：USDT 迟到监视面（24h 窗口谓词在查询侧）
-- down
DROP TABLE payment_intents;
```

### 3.2 amount_locks（★ tail 不复用 · 金额唯一性账本 · ✅P1 复合唯一 + 24h 宽限）
```sql
-- up（0001+0002 合并形态）
CREATE TABLE amount_locks (
  id            uuid PRIMARY KEY,
  intent_id     uuid NOT NULL REFERENCES payment_intents(id) ON DELETE CASCADE,  -- 聚合内 FK 允许
  currency      text NOT NULL CHECK (currency IN ('CNY','USDT')),  -- 0002：币种隔离（¥100.01 与 100.01 USDT 不互斥）
  locked_amount numeric(38,8) NOT NULL,                  -- USDT=base+δ / CNY=reallyPrice（非我方分配，P1）
  state         text NOT NULL DEFAULT 'held' CHECK (state IN ('held','released')),
  released_at   timestamptz,                             -- 0002：释放时刻；held 行 NULL；24h 宽限期键
  expires_at    timestamptz NOT NULL,
  CONSTRAINT uq_amount_lock_pending
    EXCLUDE USING gist (currency WITH =, locked_amount WITH =) WHERE (state = 'held')  -- ★ 0002：复合——同币种同金额永不两个 held
);
CREATE INDEX ix_amount_locks_grace ON amount_locks (currency, locked_amount, released_at)
  WHERE state = 'released';                              -- 0002：宽限期排除查询面
-- down
DROP TABLE amount_locks;
```
> `EXCLUDE ... WHERE state='held'` 强制「两个 pending intent 永不共享金额」（需 `btree_gist` 扩展；若不可用退化为 `CREATE UNIQUE INDEX uq_amount_lock_held ON amount_locks(currency, locked_amount) WHERE state='held'`——等价保证）。down 都是 DROP TABLE。这是 `tail_no_reuse` 的 DB 硬地板。
> **USDT 轨 δ 分配查询（✅已裁决 P1，替换旧「SELECT 未占用最小 δ」；释放后 24h 内不复用）**：
```sql
SELECT d.delta FROM generate_series(1, 999) AS g(n),
       LATERAL (SELECT (g.n * 0.000001)::numeric(38,8) AS delta) d
WHERE NOT EXISTS (
  SELECT 1 FROM amount_locks al
  WHERE al.currency = 'USDT' AND al.locked_amount = $base + d.delta
    AND (al.state = 'held'
         OR (al.state = 'released' AND al.released_at > now() - interval '24 hours')))
ORDER BY d.delta LIMIT 1;   -- 空集 → ErrAmountSlotExhausted (503 busy)
```

### 3.3 payouts（★ USDT P1 · payout_no 幂等 · debit-once-on-confirm）
```sql
-- up
CREATE TABLE payouts (
  payout_no     text PRIMARY KEY,                        -- 业务键 = 幂等锚
  account_id    uuid NOT NULL,
  to_address    text NOT NULL,
  chain         text NOT NULL DEFAULT 'TRON' CHECK (chain IN ('TRON','EVM')),  -- 留 EVM 枚举位
  amount        numeric(38,8) NOT NULL CHECK (amount > 0),
  state         text NOT NULL DEFAULT 'requested'
                CHECK (state IN ('requested','signing','broadcast','confirmed','failed','frozen')),
  tx_hash       text,                                    -- 链上锚；broadcast 前 NULL
  confirmations integer NOT NULL DEFAULT 0,
  reason        text,                                    -- insufficient_hot_wallet | signing_error | broadcast_failed | address_flagged | no_confirm_ttl
  created_at    timestamptz NOT NULL DEFAULT now(),
  updated_at    timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ix_payouts_state ON payouts (state) WHERE state IN ('signing','broadcast');  -- poll worker 扫描面
-- down
DROP TABLE payouts;
```

### 3.4 hot_wallet_ledger（★ debit 恰好一次，只在 confirm · ✅P6 +kind）
```sql
-- up（0001+0002 合并形态）
CREATE TABLE hot_wallet_ledger (
  id          uuid PRIMARY KEY,
  ref_no      text NOT NULL,                             -- payout_no | 'deposit-<YYYYMMDD>-<n>'（入金人工登记）
  delta       numeric(38,8) NOT NULL,                    -- payout 负 / deposit 正
  kind        text NOT NULL CHECK (kind IN ('deposit','payout')),  -- 0002/P6
  created_at  timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_hotwallet_ref UNIQUE (ref_no),           -- ★ debit-once 地板（payout_no_debit_before_confirm 的兜底）
  CONSTRAINT ck_hotwallet_kind_sign
    CHECK ((kind = 'payout' AND delta < 0) OR (kind = 'deposit' AND delta > 0))  -- 0002/P6
);
-- down
DROP TABLE hot_wallet_ledger;
```
> 保留 `hot_wallet_ledger`：它服务 payout debit-once，**不是 refund 专属**（migration_plan §3.4 注「ref_no = payout_no / refund_no」中的 refund 分支随 §0.3 去除，仅留 payout_no）。入金（站主向热钱包转 USDT）后**人工登记** deposit 行（✅P6；v0.2 无自动链上入金监听，operator runbook 项见 spec §6.3）。
> **payout preflight SQL（✅已裁决 P6 · 与 INSERT payouts 同一 serializable tx 内执行，防并发双付超额）**：
```sql
SELECT
  COALESCE((SELECT SUM(delta) FROM hot_wallet_ledger), 0)              -- 已确认账面余额（deposit 正 / payout 负）
- COALESCE((SELECT SUM(amount) FROM payouts
              WHERE state IN ('requested','signing','broadcast')), 0)  -- in-flight 预留（确认前不 debit，故显式扣减）
  >= $1 AS sufficient;    -- $1 = 本次请求 amount；false → ErrInsufficientHotWallet（不建 payout 行）
```
> 指标 `hot_wallet_balance_usdt` 数据源 = 同式（不带 `>= $1`）的可用余额，60s 周期刷新（关 G-21）。

### 3.5 idempotency_keys + outbox（每写服务一份；payment_db 也有）
```sql
-- up · idempotency_keys（通用 client Idempotency-Key 去重，24h 窗口）
CREATE TABLE idempotency_keys (
  key          text PRIMARY KEY,                         -- client UUID（Idempotency-Key header）
  endpoint     text NOT NULL,
  account_id   uuid NOT NULL,
  request_hash text NOT NULL,
  response     jsonb,                                    -- 缓存 prior response 供重放
  created_at   timestamptz NOT NULL DEFAULT now(),
  expires_at   timestamptz NOT NULL
);
CREATE INDEX ix_idem_keys_expiry ON idempotency_keys (expires_at);
-- down
DROP TABLE idempotency_keys;

-- up · outbox（save aggregate + INSERT outbox 同一 tx；relay 扫描转发 NATS）
CREATE TABLE outbox (
  id            uuid PRIMARY KEY,
  aggregate_id  uuid NOT NULL,
  event_type    text NOT NULL,
  payload       jsonb NOT NULL,
  occurred_at   timestamptz NOT NULL DEFAULT now(),
  sent_at       timestamptz
);
CREATE INDEX ix_outbox_unsent ON outbox (occurred_at) WHERE sent_at IS NULL;  -- relay 扫描未发
-- down
DROP TABLE outbox;
```

### 3.6 约束 / 幂等地板汇总
| 约束 | 表 | 保证的不变量 |
|---|---|---|
| `uq_intent_order UNIQUE(order_no)` | payment_intents | 一单一意图 |
| `ix_intents_provider_ref` | payment_intents | webhook 凭 (provider, providerRef) 定位意图 |
| `EXCLUDE (currency, locked_amount) WHERE state='held'`（✅0002 复合）+ released 24h 宽限（应用层分配查询） | amount_locks | **tail 不复用**（金额即键的前提；币种隔离） |
| `payout_no PRIMARY KEY` | payouts | **payoutNo 幂等** |
| `uq_hotwallet_ref UNIQUE(ref_no)` | hot_wallet_ledger | **热钱包 debit 恰好一次**（确认前不 debit 的兜底） |
| `ck_hotwallet_kind_sign`（✅0002/P6） | hot_wallet_ledger | deposit 恒正 / payout 恒负，账面余额可直接 SUM |
| `key PRIMARY KEY` | idempotency_keys | client 重试去重 |

> 可逆性：以上全 expand 集，`migrations_with_down_pct=100`、无不可逆变更。未来若有删列等破坏性 contract 步触及金额行——按 MEMORY 规则需先冷 `pg_dump` payment_db 再迁。`rollback_command = migrate -path migrations/payment -database $DSN down 1`；窗口 15min。

---

## 4. 事件 in / out（engineering.product · a5）

事件 = 过去式不可变事实，带 `EventMetadata{event_id, occurred_at, causation_id, correlation_id, version}`，经 **outbox + NATS JetStream** 投递（at-least-once），下游幂等消费。`correlation_id` 串 saga（`order_no` / `intent_id` / `payout_no`）；`stream_per_aggregate` 内有序，无跨聚合全序。

### 4.1 OUT（payment 发布 · 任务指定 7 个 + quarantine）

| 事件 | 触发 | 关键 payload | 下游消费方 |
|---|---|---|---|
| `PaymentIntentCreated` | ✅已裁决（W4·spec §1.7）：**provision 成功回写 tx2 发出**（payload 此时才含最终 expected_amount=reallyPrice/expires_at；失败走 failed_provision 不发） | `{intent_id, order_no, provider, expected_amount, expires_at}` | （审计/可观测；commerce 已自有 order，无强消费） |
| `PaymentSettled` | 验签 OK + 精确金额匹配 → settled | `{order_no, amount}` | **commerce**（置单 paid，幂等 by order_no）→ 继而 OrderFulfilled → account 钱包加次 |
| `PaymentIntentExpired` | TTL sweep → expired（释放 δ） | `{intent_id, order_no}` | **commerce**（`order placed→expired`，释放槽，幂等 by intent_id） |
| `PaymentAmountMismatched` | 验签/轮询 OK 但金额不符，或 expired\|failed_provision 后迟到到账 → quarantine | `{intent_id, expected, paid, kind∈{underpay,overpay,wrong_slot,late_after_expire}}`（✅X13 扩闭集；event_wire_spec §5.3 同步） | **operator**（邮件人工核对；告警 `payment_quarantine_total`）；系统不自动退补 |
| `PayoutRequested` | `/v1/payout` 受理 → requested | `{payout_no, to_address, amount}` | （审计；poll worker 据 state 拾取） |
| `PayoutBroadcast` | signing→broadcast（签名提交得 txHash） | `{payout_no, tx_hash}` | （审计；poll worker 据 txHash 续查确认） |
| `PayoutConfirmed` | broadcast→confirmed（达确认阈值，★唯一 debit 点） | `{payout_no, tx_hash, confirmations}` | （审计；财务核账 `hot_wallet_debit_total`） |
| `PayoutFailed` | →failed | `{payout_no, reason∈{insufficient_hot_wallet,signing_error,broadcast_failed}}` | **operator**（告警 `payouts_total{state="failed"}`）；不 debit |
| `PayoutFrozen` | →frozen（地址风控 / no-confirm-TTL） | `{payout_no, reason∈{address_flagged,no_confirm_ttl}}` | **operator**（处置：cancel→failed 或重发新 payoutNo）；不 debit |

> 任务点名外溢集合 = `PaymentIntentCreated / PaymentSettled / PaymentIntentExpired / PayoutBroadcast / PayoutConfirmed / PayoutFailed / PayoutFrozen`，全部覆盖；额外补 `PaymentAmountMismatched`（禁静默 settle 的外溢面）+ `PayoutRequested`（与 backend_eng_spec §2 一致）。**无 `RefundRequested/Refunded/RefundFailed`**（v0.2 去 Refund，§0.3）。

### 4.2 IN（payment 接收）

| 来源 | 通道 | 内容 | 处理 |
|---|---|---|---|
| commerce | **REST sync**（customer_supplier） | `CreateIntent(order_no, expected_amount, provider)` | ✅P5 链路（spec §1.7）：tx1 建 intent（USDT 轨并分配 δ）→ tx 外开票 → tx2 回写 reallyPrice/invoiceId + emit PaymentIntentCreated；失败 → `failed_provision` + 释放 lock + 503 `ProviderUnavailable`；池满 → `ErrAmountSlotExhausted` |
| V免签 server | **webhook GET**（ACL `Provider`，✅X3） | `notify{payId,param,type,price,reallyPrice,sign}`（query 原始字面量） | md5 验签 → 按 payId 反查 intent（P2）→ decimal 校验 `reallyPrice==expected` → 汇聚点 settle / quarantine；成功 = HTTP 200 + body 精确 `success`（X4） |
| BTCPay server | **webhook POST**（ACL `Provider`） | 事件 raw body（公共字段含 invoiceId/metadata；**payload 无 amount/status**，✅X7） | HMAC raw-bytes 验签 → 按 invoiceId 反查 → `InvoiceSettled` **回查 GET invoice 取 paidAmount** → 汇聚点；完整事件矩阵 9 行 ✅spec §2.4（Expired/Invalid/PaidPartial/PaidAfterExpiration 各有动作，「只认 Settled」旧述作废） |
| V免签 / BTCPay | **provider_poll_reconciler 轮询**（✅P3，30s） | CNY `getOrder.state∈{1,2}` / USDT invoice `status+additionalStatus+paidAmount` | 与 webhook **同一幂等汇聚点** `applyProviderPaid`（spec §5.5）；上游零重试下的唯一恢复路径（state=2 = 主要猎物） |
| operator / self | **REST**（jwt+owner） | `RequestPayout(payout_no, to_address, amount)` | preflight（余额 + 地址）→ requested → poll worker 推进 |
| poll worker（内部调度） | **internal REST / 自调度** | `confirm(payout_no, confirmations)` | broadcast→confirmed + debit-once（hot_wallet_ledger）|

> payment **不消费** PaymentSettled/OrderFulfilled（那是 commerce/account 的事）；payment 只发布、不回流。webhook、poller 与 sync CreateIntent 是 IN 的三个主面，payout 请求是第四个。

---

## 5. ACL + 外部协议（engineering.appearance · a6）

三个外部系统全在 **anticorruption_layer** 后：domain 仅依赖 port，**不 import 任何外部 SDK**；适配器（`WeChatProvider` / `BTCPayProvider` / `TronPayoutAdapter`）在 `payment/infra`，是唯一持 SDK 的地方。源 = TECH_DESIGN §4 + §10 + `diagrams/external_systems.mmd`。

### 5.1 微信 · V免签（ACL `Provider` → `WeChatProvider`adapter · 收款 P0）

> ✅已裁决（B4/W5）：本节为摘要，**出入站字段级契约一切以 `eng_spec/payment_integration_spec.md` §1 为准**（createOrder msg 处置矩阵 / json.Number 弱类型解码 / closeOrder 路由坑 / getState 双 key 兜底等详规不在此重复）。

监控型免签：资金直进自有收款码，需一台手机/模拟器常驻跑监控端 App（**可用性单点** → §7.2 `vmq_monitor_state` 探针告警）。
- **下单（✅P1/X1）**：`POST {VMQ_BASE_URL}/createOrder`，传业务**原价** `price`（2dp 字符串字面量）——**商户不预分配尾数**，旧「+0.01..0.99 预分配」作废；并发同价错位由 V免签**服务端 tmp_price 表自动 ±0.01** 完成（payQf 配置，最多尝试 10 个金额）。响应 **`reallyPrice` = 实际应付金额** → 登记为 `expected_amount` + `amount_locks(currency='CNY')` 并展示给用户；`orderId` 存 `provider_order_id`（轮询/关单凭据，非匹配键）；`timeOut` → `expires_at`（✅P4：CNY intent TTL 与 V免签同源，不另设常量）。
- **payId 重试纪律（硬约束 ✅spec §1.1）**：`payId = "<intent_id>-<attempt>"`（attempt 从 1 递增）；createOrder **无幂等**，任何重试**必须换新 payId**——payId 重复报「商户订单号已存在」，且 PHP 版该检查发生在 tmp_price 占位之后**不释放占位**，复用 payId 会自我 DoS。
- **匹配键（✅P2）**：notify/轮询按 `payId` 反查 intent（`provider_ref`），金额降级为 settle 前 decimal 校验（`reallyPrice == expected_amount`）——不再「按金额定位订单」。
- **回调 notify（GET，✅X3）**：参数 `payId, param, type, price, reallyPrice, sign`；验签 `md5(payId + param + type + price + reallyPrice + VMQ_KEY) == sign`——**取 query 原始字面量拼接，绝不 parse 后重格式化**（两版服务端金额字面量格式不一致，spec §1.6）；密钥来自 env（绝不入库/前端）。
- **回执（✅X4 措辞更正）**：处理成功（含幂等 no-op）→ **HTTP 200 且响应体精确等于小写 `success`**（无 BOM/空白/引号/JSON）；否则返 `"fail"` + log + alert——✅已裁决（X2）：**上游零重试**（不返 success 仅置 V免签订单 state=2、永不再通知），「server 会重投」旧述作废，**provider_poll_reconciler（§7.1）为唯一恢复路径**（state=2 正是其主要猎物）。
- **金额格式纪律（✅X5 归因更正）**：CNY 金额一律以恰好 2dp 字符串构造（`"600.00"`），签名拼接与请求参数用**同一字面量**——「整数会签名错」旧归因未证实，真正的坑是字面量一致性。
- **辅助出站**：`getOrder`（无签名，state `1|2` = 已收款，poller 用）/ `closeOrder`（best-effort 降级，PHP 版路由缺失 ⚠️待装机验证，失败仅 log + `vmq_close_order_fail_total`）/ `getState`（60s 探针 → `vmq_monitor_state` gauge）——详见 spec §1.2-§1.4。
- **无 refund API**：V免签没有退款接口；退款一律邮件人工（§0.3）。

### 5.2 USDT · BTCPay（ACL `Provider` → `BTCPayProvider`adapter · 收款 P0）

> ✅已裁决（B4/P8/W5）：字段级契约以 `payment_integration_spec.md` §2 为准（webhook 注册 bootstrap / deliveries 调试面 / 静态地址池运维等详规不在此重复）。

非托管：装官方 'Tether USDt' 插件（主力 **TRON/TRC20**，PaymentMethodId=`"USDT-TRON"`，静态地址池，地址 `T` 开头），资金直入自有地址，BTCPay 不持币。
- **开票（✅P8）**：`POST /api/v1/stores/{storeId}/invoices`，头 `Authorization: token <APIKEY>`（是 `token` 不是 `Bearer`）。体：`amount` = expected 6dp decimal string（**必传**——缺省变 top-up 发票、任何到账都算全额，绝对禁止）；**`currency: "USD"`（✅锁定 X6 附带）**——插件 TRON 主网汇率硬编码 `USDt_USD = 1`，1:1 折算应付 USDT，**无外部汇率源介入**，金额即键成立；`metadata: {orderId: order_no, intentId}`；`checkout: {paymentMethods:["USDT-TRON"], defaultPaymentMethod:"USDT-TRON", expirationMinutes:30（= USDT intent TTL，✅P4）, speedPolicy:"LowMediumSpeed"}`；`paymentTolerance` 不传（默认 0，精确匹配铁律）。响应取 `id`→`provider_ref`、`checkoutLink`→`pay_info.checkout`、`expirationTime`→`expires_at`。
- **webhook 验签（务必照做）**：头 `BTCPay-Sig = "sha256=" + HMAC_SHA256(rawBody, webhookSecret)`；**必须用原始字节 body 计算**（重新序列化会验签失败），用**定时安全比较**（constant-time）；失败 → `400`（log + alert，不改行）。
- **确认数（✅X6/X8 已裁决）**：无「默认 1 确认」——TRON 插件 speedPolicy 重映射 `HighSpeed≥2 / MediumSpeed≥6 / LowMediumSpeed≥12 / LowSpeed≥20` 个 TRON 块（3s/块）；Greenfield payments 输出**无数字确认数字段**，确认判定**二值化信 BTCPay**（`Settled` 即达标），**payment 不自查链**。
- **事件处理（✅X7 已裁决）**：webhook payload **不含发票整体 status，也不含 paid 金额**——`InvoiceSettled` 必须**回查 `GET /api/v1/stores/{sid}/invoices/{id}` 取 `paidAmount`** 再进 §5.5 汇聚点。完整**事件矩阵 9 行**（`InvoiceCreated` 忽略 / `InvoiceReceivedPayment` / `InvoiceProcessing` / `InvoicePaymentSettled` 忽略 / `InvoiceSettled`→回查+settle / `InvoiceExpired{partiallyPaid}`→expire \| underpay / `InvoiceExpiredPaidPartial` / `InvoicePaidAfterExpiration`→late_after_expire / `InvoiceInvalid`）以 **payment_integration_spec §2.4 为准**——旧「只认 InvoiceSettled」漏掉 underpay/迟到整支分支，作废。
- **迟到（✅P4）**：过期后足额到账 status 保持 `Expired` + `PaidLate`、**不会自动 Settled** → `quarantine(late_after_expire)`，operator 人工裁决（spec §6.2）。

### 5.3 USDT 代付 · TRON（ACL `PayoutProvider` → `TronPayoutAdapter` · P1）
从自有热钱包发起；用 Tron 节点/索引（TronGrid/Tatum）签名广播。port 签名（domain 侧）：
```go
PayoutProvider interface {
  Sign(to ChainAddress, amount Money, payoutNo string) (SignedTx, error) // 离线/HSM 签
  Submit(SignedTx) (TxHash, error)                                       // 广播，返 pending txHash
  GetConfirmations(TxHash) (int, error)                                  // 确认轮询
  Rebroadcast(TxHash) error                                              // dropped tx 重投（有界 + 退避）
}
```
- **ACL 翻译**：链/provider 结果 → domain VO（`TxHash`、confirmations）；provider 错误 → domain `PayoutError{insufficient_hot_wallet | signing_error | broadcast_failed | address_flagged}`。
- **preflight**：余额不足 → `failed(insufficient_hot_wallet)`（不 debit）；地址命中风控/超额度 → `frozen(address_flagged)`（不 debit）。
- **冻结现实**：USDT 受 Tether 链上黑名单约束（任何链可被官方冻结），地址风控命中 → `frozen`，operator 处置。

### 5.4 错误码（appearance · 对外契约）

> ✅已裁决（O4）：全站错误码→HTTP 状态映射表落 api_spec §0；本表为 payment 子集，与之一致。

| code | HTTP | 含义 | 出处 |
|---|---|---|---|
| `ErrAmountSlotExhausted` | 503（retryable busy） | δ 池满，拒新单（**不复用尾数**） | TECH_DESIGN §4.1 / delta_v3 §4 |
| `ProviderUnavailable` | 503 | provider 开票失败（✅P5：intent→`failed_provision`，order 留 placed 由 commerce sweep 收尾，客户重新下单） | payment_integration_spec §1.7 |
| `SignatureInvalid` | 400 / 返 `"fail"` | webhook 验签失败 | TECH_DESIGN §4.1/§4.2 + spec §1.5/§2.3 |
| `ErrAmountMismatch` | →quarantine（非用户错误码，内部置 mismatched） | 金额不精确匹配 | delta_v3 §4 |
| `ErrInsufficientHotWallet` | 422 / 内部 failed | 热钱包余额不足 | delta_v3 §3 |
| `AddressFlagged` | 422 / 内部 frozen | 地址风控命中 | delta_v3 §3 |
| `ErrNotFound` | 404 | intent/payout 不存在 | — |
| `ValidationError` | 400 | 入参非法 | — |

### 5.5 日志 / PII 红线（appearance）
- 结构化 `slog(JSON)` → stdout；必含字段 `timestamp, level, trace_id, span_id, service, endpoint, account_id_hash, latency_ms, status_code`（account id **hash**，不落原值）。
- **PII / 密钥脱敏（绝不入日志）**：`webhook_secret`(V免签通讯密钥 / BTCPay webhookSecret)、`hot_wallet_private_key`、`jwt/refresh`、`to_address`(掩码)、`wallet_signature`。
- **密钥管理**（TECH_DESIGN §10）：V免签通讯密钥 / BTCPay APIKey+webhookSecret / 代付热钱包私钥 —— 用 env/secret manager，**绝不入库不进前端**；热钱包只放小额手续费。

---

## 6. 业务计算（construction.appearance · a3 · 内联 mermaid）

> 逻辑图后续由 `technical_diagram_forge` 出权威版；本节内联两张工作 mermaid，落定 payment 的核心计算：**¥→USDT 报价（/6 + δ）** 与 **对账（webhook+poller 双路汇聚 + mismatch/expired/late 分支）**。源 = PRICING_AND_BILLING §4 + ✅payment_integration_spec §1.7/§5。
> 锁定参数（USDT 轨）：`1 USDT = 6 元`（固定常量，无汇率服务）；`base = round(price_rmb / 6, 6dp)`；`δ ∈ 0.000001 .. 0.000999`（amount_locks 未占用且非 24h 宽限内 released）；`expected = base + δ`。例：¥600 → base 100.000000；¥5000 → base 833.333333。CNY 轨 ✅已裁决（P1）：**不预分配尾数**，`expected =` createOrder 响应 `reallyPrice`（V免签服务端错位，spec §1.7）。

### 6.1 ¥→USDT 报价（/6 + δ · 唯一尾数分配 · ✅含 P5 失败分支）

```mermaid
flowchart TD
  A["需 USDT 收款 price_rmb 例 600"] --> B["base = round(price_rmb / 6, 6dp) 例 100.000000"]
  B --> C{"amount_locks 取未占用 δ in 0.000001..0.000999 排除 held 与 24h 宽限内 released"}
  C -->|"有空槽"| D["expected = base + δ 例 100.000123"]
  C -->|"同 base 并发占满池 tail_no_reuse 禁复用"| X["ErrAmountSlotExhausted 503 busy retryable 记 log 不静默"]
  D --> E["tx1 建 PaymentIntent(created) + amount_lock(currency=USDT locked_amount=expected held) 复合 EXCLUDE 保证唯一"]
  E --> F["tx 外 BTCPay 开票 currency=USD amount=expected expirationMinutes=30"]
  F -->|"成功"| G["tx2 置 processing 回写 provider_ref=invoiceId pay_info=checkout expires_at emit PaymentIntentCreated"]
  F -->|"失败 P5"| H["tx2' 置 failed_provision 释放 δ released_at=now 对 commerce 503 ProviderUnavailable"]
  G --> I["展示 checkout 链接 + expected USDT"]
```

> **为什么要 δ**：固定 1:6 下同价订单 USDT 金额相同（两笔 ¥600 都是 100.000000），无法用金额对账。给每单加唯一微尾数 → 「金额即键」成立。δ 池耗尽（同 base 并发过多）暂拒该 base 新单并记 log，**不静默、不复用尾数**（释放后 24h 宽限内同样不复用，✅P1）。
> **CNY 轨不走本图**（✅P1/X1）：tx1 建 intent（暂值原价、不建 lock）→ tx 外 `createOrder(payId="<intent_id>-<attempt>", price=原价)` → tx2 以响应 `reallyPrice` 登记 `expected_amount` + `amount_locks(currency='CNY')`、`expires_at = date + timeOut*60s`——全链路见 spec §1.7。

### 6.2 对账（✅双路汇聚：webhook + provider_poll_reconciler · decimal 校验 · mismatch / expired / late 分支）

```mermaid
flowchart TD
  S["webhook 入账 V免签 notify GET 或 BTCPay 事件 raw body"] --> V{"验签 md5 原始字面量 或 HMAC-SHA256 raw-bytes 定时比较"}
  P["provider_poll_reconciler 30s 扫在途单 CNY getOrder state 1|2 USDT GET invoice"] --> L
  V -->|"验签 FAIL"| VF["不改任何行 不出 outbox 仅 log + alert V免签返 fail BTCPay 返 400 上游零重试 恢复靠 poller"]
  V -->|"验签 OK"| L["按 provider_ref 反查 intent CNY=payId USDT=invoiceId P2"]
  L --> RQ["USDT 轨回查 GET invoice 取 paidAmount X7 确认判定信 BTCPay Settled 即达标 X8 payment 不自查链 微信轨直接取 reallyPrice"]
  RQ --> M{"applyProviderPaid 汇聚点 按 state 分发 + decimal 校验 paid == expected spec 5.5"}
  M -->|"created/processing 且金额相等"| OK["PaymentIntent.settle() 释放槽 released_at=now INSERT outbox(PaymentSettled) 同一 tx settle-once"]
  M -->|"已 settled 重复回调或轮询"| DUP["幂等 no-op 返回 success 不二次出事件"]
  M -->|"created/processing 金额不等"| Q["quarantine 置 mismatched kind=underpay 或 overpay emit PaymentAmountMismatched 升级 operator no_silent_settle 禁自动退补"]
  M -->|"expired 或 failed_provision 真实到账"| LATE["quarantine kind=late_after_expire X13 新边 operator 裁决 spec 6.2"]
  OK --> ACK["回执 V免签 HTTP200 body=success BTCPay 200"]
  DUP --> ACK
  T["scheduler TTL sweep 用户始终未付"] --> EXP["PaymentIntent.expire() 释放槽 emit PaymentIntentExpired commerce 取消单 placed to expired"]
```

> 不变量在此图全显形：**金额即键**（pending 内金额唯一，settle 前 decimal 校验 + 取证键）、**settle-once**（已 settled → no-op；webhook 与 poller **双路汇聚同一幂等入口**，source 仅入指标维度）、**禁静默 settle**（金额不等 → quarantine；过期后到账 → `late_after_expire`，绝不 settle）。`expired` 是 TTL sweep 出边；`mismatch`/`expired`/`failed_provision` 都释放槽（`released_at=now()`，24h 宽限后回池）。
> ✅已裁决（X9）：旧「poll TronGrid 监听入账」叙事**废弃**——USDT 入账统一走 BTCPay invoice webhook + provider_poll_reconciler 双路，payment **不直连 TronGrid 监听入账**（payout 出款轨的链上确认轮询除外，§5.3）。PRICING §4 同步回写（W9）。

---

## 7. 实现路径 + 可观测 + 测试（runtime.kernel + runtime.product · a7+a8）

> FM-DD-02：3×3 矩阵 v0.1 缺 `runtime.appearance` cell（独立的「运行时呈现」doc）。本服务把它**近似补全**进本节的可观测（指标/告警/trace 是运行时的"呈现面"）+ 测试，§9 诚实标 partial。

### 7.1 实现路径（runtime.kernel）

**分层（hexagonal）**：`payment/domain`（§1 聚合 + port，零 framework）← `payment/app`（handler + sweep/poll 调度）← `payment/infra`（GORM repo、NATS relay、`WeChatProvider`/`BTCPayProvider`/`TronPayoutAdapter`）+ `payment/interface`（Gin）。domain **禁** import `gorm`/`gin`/TRON·BTCPay·V免签 SDK——靠 CI import-boundary lint 强制（残留风险，§9）。

**四个后台 worker（runtime 关键件 · ✅已裁决 W7：+provider_poll_reconciler）**：
1. **intent TTL sweep**（scheduler）：扫 `ix_intents_sweep`（`state IN (created,processing) AND expires_at < now`）→ `expire()` → 释放槽 + emit `PaymentIntentExpired`（CNY 轨同时 best-effort `closeOrder`）。幂等 by intent_id。
2. **★ payout poll worker**（scheduler，对齐 `state_payout.mmd` 的 "poll worker owns confirmation polling + rebroadcast"）：扫 `ix_payouts_state`（`state IN (signing,broadcast)`）：
   - `broadcast`：`PayoutProvider.GetConfirmations(txHash)` → 达阈值则 `confirm()`（debit-once）；dropped 则 `Rebroadcast`（**有界次数 + 退避**），超 max → `failed(broadcast_failed)`；**poll TTL 内无确认 → `frozen(no_confirm_ttl)`**（升级 operator，**不静默挂起**）。
   - 凭 `tx_hash` 续查 → worker 重启不重广播第二笔链上交易（txHash 链上幂等锚）。
3. **★ provider_poll_reconciler**（✅已裁决 P3 · 规格全文以 payment_integration_spec §5 为准）：**30s** 周期（`PROVIDER_POLL_INTERVAL`），`FOR UPDATE SKIP LOCKED` 扫 `ix_intents_poll`（双轨在途单）+ `ix_intents_late_watch`（USDT 已 expired 的 24h 迟到监视面）；CNY 走 `getOrder`（state `1|2` → 入账，state=2「支付成功但通知失败」= V免签零重试的主要丢单形态）、USDT 走 `GET invoice`（status/additionalStatus/paidAmount）→ 与 webhook **同一幂等汇聚点 `applyProviderPaid`**（spec §5.5）。**webhook 是加速器，poller 是地板**——notify 丢失/handler 失败/补单/迟到到账至多一个周期后由 poller 收口。
4. **outbox relay**（per-DB）：扫 `ix_outbox_unsent` → 发 NATS → 标 `sent_at`。

**事务规则**：一聚合一 tx；`save aggregate + INSERT outbox` 同一 tx（解决 dual-write）。外部 IO（V免签/BTCPay createOrder、TRON sign/broadcast）一律在 **tx 外**（`per_external_call`），结果落库再出 outbox。

### 7.2 可观测（runtime.appearance 近似补全 · a5 源）

> ✅observability_spec：指标/日志/告警唯一权威 = `eng_spec/observability_spec.md` §1.4（payment 表）/§2/§4（A12-A21）；本节为速览。

**业务指标**（在对应 use_case 埋点）：
`payments_settled_total{provider}`、`payment_quarantine_total{provider,kind}`（✅label 补 provider——原 ops_and_deploy §3.4 #1 裁决形，observability_spec §1.4）、`payments_intent_created_total{provider}`、`payments_intent_expired_total`、`payouts_total{state}`、`hot_wallet_debit_total`、`hot_wallet_balance_usdt`（数据源 = §3.4 preflight 同式可用余额，60s 刷新）、`amount_slot_exhausted_total`、`idempotent_replay_total{endpoint}`、`webhook_sig_invalid_total{provider}`。
✅新增（W7 · spec §5.6 全套）：`provider_poll_settled_total{provider}`（**>0 即说明 webhook 链路在丢**）、`provider_poll_quarantined_total{provider,kind}`、`provider_poll_error_total{provider}`、`provider_poll_lag_seconds`、`payments_intent_failed_provision_total{provider}`、`vmq_monitor_state`（gauge 1/0/-1，payment 内置 60s getState 探针）、`vmq_close_order_fail_total`。
通用：`http_requests_total{endpoint,status_code}` + `http_request_duration_seconds`（每端点 100% 覆盖）。
**Trace**：`w3c_traceparent`；每端点 root span + `db_call` / `external_api`(V免签/BTCPay/TRON) / `nats_publish` 子 span。

**告警 + SLO**（与 backend_eng_spec §5.4 一致）：
| alert | 表达式（PromQL 草图） | 严重度 | runbook |
|---|---|---|---|
| `payment_quarantine` | `increase(payment_quarantine_total[15m]) > 0` | page | 对账，**不自动 settle** |
| `payout_failed` | `increase(payouts_total{state="failed"}[15m]) > 0` | page | 查 TRON / 余额 |
| `payout_frozen` | `increase(payouts_total{state="frozen"}[15m]) > 0` | page | operator 处置（cancel 或重发新 payoutNo） |
| `hot_wallet_low` | `hot_wallet_balance_usdt < threshold` | page | 补热钱包（只放小额） |
| `vmq_monitor_down` | `vmq_monitor_state != 1`（for 2m）✅已裁决：替代旧凭空的 `up{job="vmq_monitor"}`（数据源 = payment 内置 60s getState 探针，spec §1.4） | page | **V免签监控端是可用性单点**，重拉监控 App（复用 watchdog 模式）；监控 App 推送失败无重试，死亡窗口压到分钟级 |
| `provider_poll_settled` | `increase(provider_poll_settled_total[1h]) > 3`（✅W7） | ticket | webhook 链路在丢——查 V免签 notify 链 / BTCPay deliveries（spec §6.3） |
| `failed_provision_surge` | `increase(payments_intent_failed_provision_total[15m]) > 5`（✅P5） | page | 通道大概率不可用——查 V免签监控端 / BTCPay 可达性 |
| `webhook_sig_invalid` | `increase(webhook_sig_invalid_total[10m]) > 5` | ticket | 查密钥/重放攻击 |
| `outbox_lag` | `outbox_unsent_rows > 100` | ticket | 查 relay |

SLO：read p99 < 500ms；webhook 处理 p99 < 2s；可用性 ≥ 99.5%/30d；error budget 0.5%。

### 7.3 测试（任务点名 4 类 + 边界）

| 测试 | 验证的不变量 | 断言 |
|---|---|---|
| **mismatch quarantine**（underpay / overpay / late_after_expire；✅X13——wrong_slot v0.2 不再产生，枚举保留） | `no_silent_settle` | 验签 OK 但金额不符 → 置 `mismatched` + `mismatch_kind` + emit `PaymentAmountMismatched`；expired\|failed_provision 后真实到账 → 仅 `late_after_expire` 可转 mismatched（守卫放行规则）；**intent 绝不 settled**、热钱包/钱包无任何变动；`payment_quarantine_total` 自增；不自动退补 |
| **poller 双路汇聚**（✅B4 DoD ③④） | P3 地板 + settle-once | 注入「notify 丢失 / webhook handler 持续 5xx / BTCPay 过期后到账 / createOrder 超时」四类故障：资金终点必达 `settled` 或 `mismatched(对应 kind)`，**无静默丢失**；webhook 断链下 `provider_poll_settled_total > 0` 且金额对平；webhook 与 poller 同单并发 → 恰好一次 settle（同一 `applyProviderPaid` 入口） |
| **δ 并发**（同 base 多笔并发下单） | `tail_no_reuse` + 金额即键 | 并发 N 笔同 base → 各拿**不同 δ**（`EXCLUDE` 约束保证 held 内金额唯一）；池满第 N+1 笔 → `ErrAmountSlotExhausted`(503 busy)，**不复用任何已占用尾数** |
| **payout 状态机** | 确认前不 debit + payoutNo 幂等 + frozen 非死路 | `requested→signing→broadcast→confirmed` 仅在 `confirmed` 写 `hot_wallet_ledger`（一行，`UNIQUE(ref_no)` 兜底 debit-once）；`failed`/`frozen` **零 debit**；重发同 payoutNo → no-op 返回 prior state；poll TTL 无确认 → `frozen` 升级（非挂起）；`frozen→failed` operator 出边可达 |
| **验签** | 签名先行 + 协议正确 | V免签 `md5(payId+param+type+price+reallyPrice+key)`（query 原始字面量拼接）：篡改任一字段或错密钥 → 验签 fail → 返 `"fail"`、不改行（✅X2：上游零重试，恢复走 poller）；字面量差异用例（`"1"`/`"1.0"`/`"1.00"`）验签过、decimal 比对相等；BTCPay `HMAC-SHA256` over **raw bytes**：重序列化 body 后验签必 fail（证明用原始字节）；HMAC OK 的事件按 ✅spec §2.4 矩阵分发（`InvoiceCreated` 忽略、`InvoiceExpired{partiallyPaid:true}` → underpay 等） |
| settle-once / 重复 webhook | settle-once | 已 `settled` 的重复 notify → 幂等 no-op、返回 `success`、不二次出 `PaymentSettled` |
| intent TTL expiry | outbox + 释放 δ | sweep → `expired` + 释放 amount_lock + emit `PaymentIntentExpired`；commerce 消费置单 expired |
| migration up/down 可逆 | PR-BE-SPEC-02 | CI 每个 migration up 后 down，schema 回原态，代表性行 round-trip |

合约测试：每端点 ≥1，`fail_on_drift=true`，键于 DDD DTO/event 名（drift vs L2 是首要风险）。

### 7.4 部署 / 回滚 / on-call（runtime.product · a8）
- **编排** ✅已裁决（O1 · ops_and_deploy.md §0/§1）：v0.2 = **单机 docker compose 定稿**（服务清单/双网拓扑以 ops_and_deploy §1 为准）；多阶段 `Dockerfile`（`ARG SERVICE=payment`）；12-factor 无状态、独立 payment_db。「k8s-ready」仅为代码形态约束，**k8s 编排降 P2**。
- **发布/canary** ✅已裁决（O1）：发布 = 构建新镜像 → `compose up -d` 滚动替换；**canary 降 P2**（单机 compose 无金丝雀面，「步进 [1,5,25,50,100]」旧述作废）；money 面上线前置闸改为 §7.3 故障注入四类 + 对账脚本通过；error_rate > 1% 或 p99 > 800ms 保留为人工回滚判据。
- **回滚**：`code` = 回滚旧 tag + `compose up -d`（✅O1，`kubectl rollout undo` 随 k8s 降 P2 删除）；`db` = `migrate -path migrations/payment -database $DSN down 1`；目标 ≤15min；月度演练。**触及金额行（hot_wallet_ledger / payment_intents）的破坏性迁移**先冷 `pg_dump payment_db`（MEMORY 规则）。
- **CI 闸**：`migration_down_dryrun` + `contract_test` + `secret_scan`（grep `sk-`/`api_key=`/`password=`/`private_key` + git-secrets）+ `import-boundary lint`（domain 无外部 SDK）+ `o11y_config_validate`（每端点有 metric+alert）+ `go vet/test`。
- **on-call top-3**：(1) V免签监控端 down → 收款停滞 → 查 `vmq_monitor_down`、重拉监控/watchdog；(2) quarantine 飙升 → 查 `payment_quarantine_total`、跑对账 runbook、**绝不自动 settle**；(3) payout 卡 `broadcast` → 查 TRON 确认 / rebroadcast，**绝不二次 debit**（`hot_wallet_ledger UNIQUE` 兜底）。

---

## 8. L1 / v0.2 / pricing 对齐

| 约束 | 来源 | 本服务落地 | 对齐 |
|---|---|---|---|
| USDT 汇率固定 1:6（无汇率服务） | ARCHITECTURE §0 v0.2(4) · PRICING §0 | `base = round(rmb/6, 6dp)`，常量；§0.3 OUT「汇率服务=不存在」 | ✅ |
| 金额即键 | ARCHITECTURE §0 v0.2 · PRICING §4 | `expected = base + δ`；webhook/链上凭金额精确匹配定位 invoice | ✅ |
| 唯一尾数 δ + tail 不复用 | PRICING §4/§7 | amount_locks `EXCLUDE locked_amount WHERE held`；池满 `ErrAmountSlotExhausted` | ✅ |
| mismatch → quarantine（禁静默 settle） | ARCHITECTURE §0 v0.2(3) · PRICING §6 | `Quarantine()` 置 mismatched + emit；绝不 settle 错金额 | ✅ |
| expired TTL sweep | PRICING §4 · delta_v3 §4 | intent TTL sweep → `PaymentIntentExpired` → commerce 取消单 + 释放 δ | ✅ |
| 无 Refund（退款移出系统） | ARCHITECTURE §0 v0.2(3) · BUSINESS_LOGIC §6 | **不建 Refund 聚合/`/v1/refund`/`refunds` 表**；否决 L2 v3 §10 | ✅（v0.2 优先于 L2 v3） |
| 课程移出 / entitlement 仅 asset | ARCHITECTURE §0 v0.2(2) | payment 不涉权益；intent provider 仍走 credits_pack/¥5000 file 订单 | ✅（不在 payment 范围内） |
| payout = P1（一等目标，不在 OUT） | ARCHITECTURE §0 · TECH_DESIGN §4.3/§11 | Payout 聚合 + poll worker + 确认前不 debit；标注 P1 | ✅ |
| 验签：V免签 md5 / BTCPay HMAC raw-bytes | TECH_DESIGN §4.1/§4.2/§10（X1/X4/X5/X6 修正处以 spec 为准） | §5.1/§5.2 摘要落地 + spec §1/§2 权威；HTTP 200 + body 精确 `success`（X4）；raw-bytes 定时比较 | ✅ |
| **B4 外部集成契约**（adapter 出入站 / payment-0002 / poller / 迟到支付） | ✅payment_integration_spec（P1-P9 + X1-X14） | 本文已按 W1-W7 回写：§1 reallyPrice 双轨+failed_provision+late_after_expire、§2 GET webhook+零重试、§3 DDL 合并 0002+preflight、§4 事件矩阵指针、§5 adapter 摘要+权威指针、§6 双路汇聚图、§7 第 4 worker+指标告警 | ✅（冲突一切以 spec 为准） |
| 非托管 + 免 KYC + 单用户 | TECH_DESIGN §0 | 资金直进自有码/链上钱包；无多租户/RBAC | ✅ |
| outbox（save+emit 同一 tx） | ddd ADR-004 | 每聚合 Save + INSERT outbox 同 tx + relay | ✅ |
| Money decimal 不用 float | migration_plan | `numeric(38,8)`；Money VO | ✅ |

**唯一实质裁决**：L2 `design_doc_delta_v3.md §10` + `api_spec §3.2` + `migration_plan §3.4` 建有 Refund（聚合/端点/表，USDT 退款复用 payout 轨）。本服务依 ARCHITECTURE §0 v0.2(3)「该块优先于下方冲突条目」**否决**之——L1 v0.2 高于 L2 v3。详见 §0.3 + §9 trace。

---

## 9. a9 自检（禁伪） + a10 治理合约 + 开口/TBD

### 9.1 a9 设计文档质量自审（诚实 · 非伪 100%）

**矩阵完整性（matrix_completeness · PR-DD-01）**：本服务把 3×3 矩阵 9 cell 压缩进单文档：construction.kernel=§1、construction.product=§0、construction.appearance=§6、engineering.kernel=§3、engineering.product=§2+§4、engineering.appearance=§5、runtime.kernel=§7.1、runtime.product=§7.4。**runtime.appearance（第 9 cell）= partial**：无独立"运行时呈现"doc，用 §7.2 可观测（指标/告警/trace 是运行时呈现面）近似补全（FM-DD-02 已知 gap，本服务不伪报 100%）。`matrix_coverage = 8.5/9`。

**追踪链（traceability_check · PR-DD-02）**：
- feature→kernel：**traced**（§1 聚合/不变量 ← ddd §5/§7 + delta_v3 §3/§4 + state_payout.mmd）。
- feature→engineering：**traced**（§2/§3/§4/§5 ← api_spec §3 + migration_plan §3 + backend_eng_spec §4.4/§4.5 + external_systems.mmd）。
- feature→runtime：**traced**（§7 ← backend_eng_spec §5/§6 + state_payout poll worker）。
- 跨 doc 矛盾：**Refund 1 处显式裁决**（L2 v3 有 vs L1 v0.2 无 → 取 L1，§0.3/§8）；**B4 调研推翻项 X1-X14**（预分配尾数/重投/POST/默认 1 确认/payload amount 等）已按 payment_integration_spec §7 W1-W7 回写本文（✅已裁决标注逐处可循）；无其它未决矛盾。

**三 facet（three_facet_coverage · PR-DD-03）**：technical（API/schema/Go/验签，全节）+ business（金额即键/折扣前提/quarantine 邮件人工/payout P1，§0/§6/§8）+ agent（不变量锁/CI lint/合约 §9.2）。`technical≈100% / business≈80% / agent≈60%`（agent facet 偏轻——单文档非每节都展开 agent 接入约束，诚实记为 partial-but-present）。

**principle_audit（9 PR-DD · v0.2 多数 deferred，骨架沿用）**：PR-DD-01 partial（runtime.appearance 8.5/9）、PR-DD-02 pass、PR-DD-03 partial（agent facet 偏轻）、PR-DD-04 见 §9.2、PR-DD-05~09 deferred（待 v0.3 原料粉碎，组织级占位，非本服务问题）。

**overall_score**：`82 / CONDITIONAL_GO`。verdict 依据：无 BLOCK 级缺口（矩阵 >80%、三层皆 traced），但 runtime.appearance partial + agent facet 偏轻 + 单一 derived（非 expert-signed）契约链 → 不给 GO 而给 CONDITIONAL_GO。**禁伪声明**：本服务的 idempotency/验签/不变量是 **DESIGN + DB 约束 + 测试规格**，"真正成立"仍待编码落地（import-boundary lint + 实测 late-commit-after-release/δ 并发/debit-once）——不假装代码已写。

### 9.2 a10 DD 治理合约（forge_dd_contract · 仿 PR-DD-04 admission）

```yaml
dd_agent_contract:
  schema_version: "0.2"
  scope:
    doc_paths: ["docs/services/payment/tech_design.md"]
    task_types: [dd_authoring, dd_review, dd_extension, dd_consistency_check]
    permission_levels: [read, write]
    expires_default: P30D
  identity_required: [framework, model, version, caller_id, attestation, dd_role]  # dd_role ∈ tech_lead/backend_engineer
  bound_invariants:        # 本服务硬不变量（改名/弱化 → block_and_revert）
    - { id: amount_as_key,                  severity: hard, triggers_on: [dd_extension, schema_change] }
    - { id: no_silent_settle,               severity: hard, triggers_on: [dd_extension] }
    - { id: tail_no_reuse,                  severity: hard, triggers_on: [schema_change, dd_extension] }
    - { id: payout_no_debit_before_confirm, severity: hard, triggers_on: [dd_extension] }
    - { id: outbox,                         severity: hard, triggers_on: [dd_extension] }
    - { id: no_refund_aggregate,            severity: hard, triggers_on: [dd_extension], note: "v0.2 去 Refund，重建需先解锁 ARCHITECTURE §0" }
  bound_principles:        # 9 PR-DD（v0.2 多数占位，待 v0.3）
    - { pr_id: PR-DD-01, severity: hard, agent_facet_summary: "改矩阵 cell 漏补 → block；runtime.appearance partial 已声明" }
    - { pr_id: PR-DD-02, severity: hard, agent_facet_summary: "加段不映射 L1/L2 源 → reject" }
    - { pr_id: PR-DD-03, severity: soft, agent_facet_summary: "缺 facet → warn" }
    - { pr_id: PR-DD-04, severity: hard, agent_facet_summary: "未签合约不能改本 doc" }
    - { pr_id: PR-DD-05~09, severity: advisory, agent_facet_summary: "deferred to v0.3 origin extraction" }
  runtime_enforcement:
    pre_authoring_hooks: [".dd-harness/hooks/pre-authoring.sh"]
    pre_extension_hooks: [".dd-harness/hooks/pre-extension.sh"]
    pre_handoff_hooks:   [".dd-harness/hooks/pre-handoff.sh"]   # chain_to: backend_code_forge（payment 实现）
    violation_callback: "saas_room.checkDDAdmissionGate"
  violation_policy: { hard_violation: block_and_revert, soft_violation: warn_and_log, cognitive_uncertainty: escalate_human }
  observability: { trace_id_propagation: required, event_format: jsonl, audit_log_path_template: ".dd-harness/audit/{caller_id}/" }
admission_doc_summary: >
  payment 服务 L3 技术方案治理合约。改 payment/tech_design.md 的 agent 须先签身份(framework/model/version/caller_id/attestation/dd_role)。
  六条硬不变量不可改名或弱化：金额即键、禁静默 settle、tail 不复用、payout 确认前不 debit、outbox、无 Refund(v0.2)。
  扩文档须映射 L1(ARCHITECTURE/TECH_DESIGN)或 L2(ddd/eng_spec)源，禁臆造；矩阵 cell 漏补或追踪链断 → block。
  Refund 重建、汇率服务引入属范畴外，须先回 ARCHITECTURE §0 解锁。runtime gate 当前 pass_through(pilot)，待 v0.3 实装。
```
> 注：`emit_dd_hooks.py` 未实装（家族 a10 partial-30）；`saas_room.checkDDAdmissionGate` 当前 `pass_through`（pilot 透明），与 backend_eng_spec a9 同栈，不伪称已 runtime 强制。

### 9.3 开口 / TBD（诚实残留）
1. **runtime.appearance partial**（FM-DD-02）：无独立运行时呈现 doc，§7.2 可观测近似补全；v0.3 家族加 `a8b write_runtime_appearance` 后回补。
2. **运行时调参**：✅部分已裁决（P4 + spec §0.2）：CNY intent TTL = V免签 `timeOut` 同源（默认 5min）、USDT = 30min（invoice expirationMinutes）、δ 宽限 = 24h、poller 周期 = 30s——均为站主可改占位参数。仍未定：payout 确认阈值 + rebroadcast 退避参数、poll TTL（→frozen 的阈值）——modeled as policy，运行时配。
3. **payout 手续费**（PRICING §8 #9 · P1 待定）：TRON 能量 gross/net 谁承担未定；`amount` 当前为打款额，手续费核算 TBD。
4. **固定 1:6 汇率漂移**：平台承担价差（套利风险）；漂移显著时运维监控项再议（无系统内对冲）。
5. **ACL import-boundary lint 未实装**：domain 无 TRON/BTCPay/V免签 SDK 是 design-level；CI lint 待加（§7.4 已列为闸，但未跑）。
6. **idempotency/不变量"真成立"待编码**：DB 约束 + 测试规格已定，late-commit-after-release（payout）/ δ 并发 / debit-once 的实测是落地 gate。
7. **多链 EVM 代付**：schema 留 `chain∈{TRON,EVM}` 枚举位，首发只跑 TRON；EVM 适配器 TBD。
8. **a10 治理 runtime gate** `pass_through`：未真拦截（家族 PR-DD-04 partial-30）。

### 9.4 历史 trace（被 v0.2 收缩否决的 L2 v3 内容 · 仅记录不实现）
- `RefundRequest` 聚合（root：refundNo/orderNo/amount/rail/state；open/settle/fail）— delta_v3 §10/§11。
- `POST /v1/refund` 端点 — api_spec §3.2。
- `refunds` 表（UNIQUE refund_no；usdt rail 链 payouts via refund_no=payout_no）— migration_plan §3.4。
- 事件 `RefundRequested/Refunded/RefundFailed`、`seq_refund.mmd` — delta_v3 §10。
> 以上随 ARCHITECTURE §0 v0.2(3) 去除。重建须先回 §0 解锁说明理由（合约 §9.2 `no_refund_aggregate` 硬约束）。
