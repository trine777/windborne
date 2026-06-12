# Windborne · 事件接线规格 (Event Wire Spec) · v0.2

> 产出: 2026-06-10 · 目的: 关闭 REVIEW_GAPS **B2 批次** G-24（subject/流拓扑）、G-25（outbox relay）、G-26/G-44（消费失败终点）、G-27（payload 权威 schema），并承载 G-23/G-54/G-60 的 OrderFulfilled 锁定形态与 G-63 的 E26/E27/E20 登记。
> 中文讨论 · 英文 code/spec · 闭集与字面量逐字一致。

---

## 0. 地位声明 + 接线规约 (D1-D6)

### 0.1 权威分工

- **本文档是 windborne 事件 wire 层的唯一权威**：NATS subject 映射、JetStream stream/consumer 拓扑、outbox relay 机制、消费失败终点（dead_events）、事件 envelope 与逐事件 payload schema，一切以本文为准。
- 与 `docs/context_map.md §2` 的分工：context_map = **语义目录**（谁产谁消、saga 位置、业务不变量）；本文 = **接线规格**（wire 上长什么样、怎么建流建消费者、失败怎么落地）。语义冲突以 context_map（及其上游 L1 v0.2 + BUSINESS + PRICING）为准；**wire 层冲突以本文为准**。
- 各 L3 `services/*/tech_design.md §4` 的事件表保留 IN/OUT 语义视角；其载荷字段与本文 §5 不一致处，**以本文 §5 为准**（已知漂移在 §5 行尾注记来源）。
- 回写指针（doc-sync，不影响本文权威性）：`context_map.md §2.1`（E8/E20 载荷、补 E26/E27）✅已回写(6/10)、`services/account-wallet/tech_design.md §4.2`（OrderFulfilled 旧形态撤销）✅已回写(6/10)、`ddd/diagrams/event_flow.mmd` ✅已回写(6/10)、`ddd/diagrams/trade_flow.mmd` ✅已处置(6/10, SUPERSEDED 历史 banner)、`diagrams/db_interaction_recharge.mmd` ✅已回写(6/10, v0.2 CORRECTED·D7 形态)、`platform/internal/shared/events/events.go` ✅已处置(随 platform v0.1 骨架整体废弃, `platform/DEPRECATED.md`)、`MICROSERVICE_BACKEND_SCOPE.md §4.1` ✅已回写(6/10, 已补 E26/E27)。**doc-sync 清单已全部收口，无未完项。**

### 0.2 D1 · 命名规约（event type ↔ NATS subject）

- **event type = PascalCase**（envelope `event_type` 字段与 `outbox.event_type` 列），如 `PaymentSettled`。
- **NATS subject = 确定性映射** `"<owner_svc>.evt.<snake_case(EventType)>"`，全小写。`snake_case` = 在每个非首位大写字母前插 `_` 后整体转小写。
  示例：`PaymentSettled → payment.evt.payment_settled`、`WalletCredited → account.evt.wallet_credited`、`SkillForged → forge.evt.skill_forged`。
- `owner_svc ∈ {account, commerce, payment, entitlement, forge}`（**nailforge 服务的 svc 段 = `forge`**）。
- 工作队列 `forge.jobs` / `forge.jobs.dlq` **维持原样，不套此规则**（SCOPE §4.2 既有）。
- dotted 旧形（`payment.settled` / `order.fulfilled` 等，deployment_topology / platform events.go 残留）一律废弃（F-07 收口）。

### 0.3 D2 · 流拓扑（stream-per-service）

- 域事件流 5 条：`WB_ACCOUNT / WB_COMMERCE / WB_PAYMENT / WB_ENTITLEMENT / WB_FORGE`，各 capture `"<svc>.evt.>"`。
- 域事件流参数：`retention=limits`、`max_age=7d`、`storage=file`、`replicas=1`（单机 v0.2）。
- `FORGE_JOBS` 流（`retention=workqueue`，subjects `forge.jobs`, `forge.jobs.dlq`）维持 SCOPE §4.2 既有参数。
- **供给归属**：stream 与 durable consumer 由**各服务启动时幂等 ensure**（JetStream `CreateOrUpdateStream` / `CreateOrUpdateConsumer`），实现在共享库 `shared/bus`（见 §6）。发布方 ensure 自己的流；消费方 ensure 自己的 durable。

### 0.4 D3 · 消费者规约

- 每个 **(消费服务 × 事件)** 一个 **durable pull consumer**，命名 `"<consumer_svc>-<snake_case_event>"`（如 `commerce-payment_settled`）。
- 域事件 consumer 配置：`AckPolicy=AckExplicit`；`AckWait=30s`；`MaxDeliver=5`；`Backoff=[1s,5s,30s,2m]`；`DeliverPolicy=All`。（NATS 语义：设置 Backoff 后重投等待以 Backoff 序列为准。服务端要求 MaxDeliver > len(Backoff)，5 次投递配 4 段退避；第 5 次失败即落 dead_events。）
- `forge.jobs` 消费者维持 `AckWait=90s` / `MaxDeliver=5`（SCOPE §4.2 / SYSTEM_DESIGN 既有）。

### 0.5 D4 · 消费失败终点（死信）

- `MaxDeliver` 耗尽 → 消费服务**本地 `dead_events` 表**落地（主推消费侧第 5 次失败时主动落，备选监听 `$JS.EVENT.ADVISORY.CONSUMER.MAX_DELIVERIES.>`，见 §4）+ 告警 `dead_events_total > 0`（ticket）。
- **毒丸**（envelope/payload schema 解析失败）**不重试**，直接落 `dead_events` 并 Ack。
- 人工重放 = operator CLI 按 id 重发原 subject 并标 `replayed_at`（幂等由消费端既有键保证）。
- DDL 与流程详见 §4。

### 0.6 D5 · outbox relay

- 每服务**内嵌 goroutine**（v0.2 单实例，无多实例竞争）；poll `SELECT ... WHERE sent_at IS NULL ORDER BY occurred_at LIMIT 100` every **200ms**。
- 按 `aggregate_id` 分组：**组内串行**发布（per-aggregate 有序），**组间并行**。
- subject 由 D1 映射；`Nats-Msg-Id = outbox.id`（JetStream 去重窗口 **2m**）；**PubAck 成功才标 `sent_at`**；发布失败指数退避（1s 起，上限 30s），不标记不丢行。
- 指标 `outbox_unsent_rows` / `outbox_oldest_unsent_age_seconds`（既有告警阈维持：`outbox_unsent_rows > 100` ticket、oldest unsent age > 5min「Outbox stuck」）。
- 已投行保留 **7d**，由清理 job 删除。详见 §3。

### 0.7 D6 · 事件 envelope

```json
{
  "event_id": "<uuid>",            // = outbox.id（发布去重锚 Nats-Msg-Id 同源）
  "event_type": "PaymentSettled",  // PascalCase（D1）
  "occurred_at": "2026-06-10T12:00:00Z",
  "version": 1,
  "correlation_id": "<order_no | forge_id | payout_no | intent_id>",
  "causation_id": "<源事件 event_id>",   // 可选
  "payload": { ... }               // 字段命名统一 snake_case（见 §5）
}
```

- envelope = ADR-004 `EventMetadata{event_id, occurred_at, causation_id, correlation_id, version}` 平铺 + `payload`。
- **payload 字段命名统一 snake_case**（终结 camelCase/snake_case 混用；context_map §2.1 的 camelCase 写法视为语义目录速记）。
- 版本化策略维持 ddd_contract.yaml 既有：加字段=兼容不升 version；改语义=升 version 双发。

---

## 1. 全事件 subject 对照表（E1-E27）

> 底表 = context_map §2.1（E1-E25）；E8 用 D7 锁定形态（F-06/F-11 收口）、E20 用 D8（brief_hash）、E26/E27 按 D9 新登记。
> 「consumers (durable)」只列**真实 NATS durable consumer**；括注的「审计/读模型」走 gateway 同步 REST 聚合（gateway 不接事件总线，gateway L3 §4.1），不建 consumer。operator 走告警面/quarantine 表，不建 consumer。

| E# | event_type | owner_svc | subject | producer | consumers (durable) | 幂等键 |
|---|---|---|---|---|---|---|
| E1 | `AccountRegistered` | account | `account.evt.account_registered` | account | —（审计/读模型） | `account_id` |
| E2 | `IdentityLinked` | account | `account.evt.identity_linked` | account | —（审计） | `(provider, provider_uid)` |
| E3 | `WalletCredited` | account | `account.evt.wallet_credited` | account | —（读模型/审计） | `(account_id, ref_no)` |
| E4 | `CreditsReserved` | account | `account.evt.credits_reserved` | account | —（读模型/审计；nailforge 经同步 REST 应答关联 job，**不走事件消费**，nailforge L3 §4.2） | `reservation_id` / `ref_no` |
| E5 | `CreditsCommitted` | account | `account.evt.credits_committed` | account | —（读模型/毛利核算；同上不走事件消费） | `reservation_id` |
| E6 | `CreditsReleased{cause}` | account | `account.evt.credits_released` | account | **`forge-credits_released`**（只处理 `cause=ttl_sweep`，其余 cause Ack no-op） | `reservation_id` |
| E7 | `OrderPlaced` | commerce | `commerce.evt.order_placed` | commerce | —（读模型/审计） | `order_no` |
| E8 | `OrderFulfilled` | commerce | `commerce.evt.order_fulfilled` | commerce | **`account-order_fulfilled`**（只处理 `kind=credits`）+ **`entitlement-order_fulfilled`**（只处理 `kind=file`） | `order_no`（account 侧落地键 `(account_id, ref_no)`；entitlement 侧 `(account_id, kind=asset, ref)`） |
| E9 | `PaymentIntentCreated` | payment | `payment.evt.payment_intent_created` | payment | —（审计） | `intent_id` / `order_no` |
| E10 | `PaymentSettled` | payment | `payment.evt.payment_settled` | payment | **`commerce-payment_settled`** | `order_no` |
| E11 | `PaymentIntentExpired` | payment | `payment.evt.payment_intent_expired` | payment | **`commerce-payment_intent_expired`** | `intent_id` |
| E12 | `PaymentAmountMismatched` | payment | `payment.evt.payment_amount_mismatched` | payment | —（operator 告警面 + quarantine 表，非 NATS 消费） | `intent_id` |
| E13 | `PayoutRequested` | payment | `payment.evt.payout_requested` | payment | —（审计；poll worker 据 DB state 拾取，非事件驱动） | `payout_no` |
| E14 | `PayoutBroadcast` | payment | `payment.evt.payout_broadcast` | payment | —（审计） | `payout_no`（锚 `tx_hash`） |
| E15 | `PayoutConfirmed` | payment | `payment.evt.payout_confirmed` | payment | —（财务核账） | `payout_no` |
| E16 | `PayoutFailed` | payment | `payment.evt.payout_failed` | payment | —（operator 告警面） | `payout_no` |
| E17 | `PayoutFrozen` | payment | `payment.evt.payout_frozen` | payment | —（operator 告警面） | `payout_no` |
| E18 | `AssetGranted` | entitlement | `entitlement.evt.asset_granted` | entitlement | —（读模型 /me/library） | `(account_id, kind=asset, ref)` |
| E19 | `AssetAccessIssued` | entitlement | `entitlement.evt.asset_access_issued` | entitlement | —（审计 /me/downloads） | 本次下载 trace（非 re-grant） |
| E20 | `ForgeRequested` | forge | `forge.evt.forge_requested` | nailforge | —（读模型/审计） | `forge_id` |
| E21 | `ForgeCompleted` | forge | `forge.evt.forge_completed` | nailforge | —（读模型，经 /me/* REST） | `forge_id` |
| E22 | `ForgeFailed` | forge | `forge.evt.forge_failed` | nailforge | —（读模型/告警） | `forge_id` |
| E23 | `SkillForged` | forge | `forge.evt.skill_forged` | nailforge | —（读模型） | `skill_id` |
| E24 | `SkillPublished` | forge | `forge.evt.skill_published` | nailforge | **P2**：`commerce-skill_published` + `discovery-skill_published`（v0.2 不创建 durable；事件照常入 WB_FORGE 流） | `skill_id` |
| E25 | `SkillUnpublished` | forge | `forge.evt.skill_unpublished` | nailforge | **P2**：`commerce-skill_unpublished` + `discovery-skill_unpublished`（同上） | `skill_id` |
| E26 | `DeliverableUpgraded` | forge | `forge.evt.deliverable_upgraded` | nailforge | —（读模型刷新 doc_status chip，经 /me/* REST；审计）（D9 新登记，SYSTEM_DESIGN 水域） | `(skill_id, bundle_state)` ?:（D9 未定，本 spec 裁定：同一 skill 同一目标态重发 no-op） |
| E27 | `BackfillExhausted` | forge | `forge.evt.backfill_exhausted` | nailforge | —（operator 告警面）（D9 新登记，SYSTEM_DESIGN 水域） | `skill_id` ?:（D9 未定，本 spec 裁定） |

> **Discovery 相关事件不入流**：`IntentSubmitted` / `RecommendationsGenerated` / `SkillIndexed`（context_map §2.2 已 descope，producer=discovery 后置 **P2**）——v0.2 无 discovery 服务即无 producer，不分配 subject、不建流；P2 启用时按 D1 规则补登（owner_svc 届时另议）。
> **E24/E25 的特殊性**：v0.2 有 producer（publish/unpublish 端点存在）而无 consumer，事件正常发布入 `WB_FORGE`（7d 后过期），P2 上线 commerce/discovery 消费者时以 `DeliverPolicy=All` 从当时流内容起步（7d 之前的历史不可重放，P2 需对账 init 而非依赖流回放）。
> **工作队列**（非域事件，登记备查）：`forge.jobs` 消息 `{forge_id, account_id, intent_brief, materials_ref?, idempotency_key}`，`Nats-Msg-Id=forge_id`（SCOPE §4.2 维持原样）。

---

## 2. JetStream 拓扑

### 2.1 Stream 定义（D2 · 启动时幂等 ensure）

| Stream | Subjects | Retention | MaxAge | Storage | Replicas | ensure 归属 |
|---|---|---|---|---|---|---|
| `WB_ACCOUNT` | `account.evt.>` | `limits` | 7d | file | 1 | account 启动时 |
| `WB_COMMERCE` | `commerce.evt.>` | `limits` | 7d | file | 1 | commerce 启动时 |
| `WB_PAYMENT` | `payment.evt.>` | `limits` | 7d | file | 1 | payment 启动时 |
| `WB_ENTITLEMENT` | `entitlement.evt.>` | `limits` | 7d | file | 1 | entitlement 启动时 |
| `WB_FORGE` | `forge.evt.>` | `limits` | 7d | file | 1 | nailforge 启动时 |
| `FORGE_JOBS` | `forge.jobs`, `forge.jobs.dlq` | `workqueue` | —（消费即删） | file | 1 | nailforge 启动时（控制面与 worker 均 ensure，幂等） |

- 所有流 `Duplicates`（去重窗口）= **2m**（D5 的 `Nats-Msg-Id` 发布去重依赖此值）。
- 消费方服务启动时对**所订阅流**亦做幂等 ensure（CreateOrUpdate 同配置即 no-op），避免启动顺序依赖。

### 2.2 Durable consumer 配置表（D3 · 从 §1 consumers 列推导）

v0.2 实际创建的 durable（全部 **pull** + `AckExplicit`）：

| Durable | 消费服务 | Stream | FilterSubject | 事件 | AckWait | MaxDeliver | Backoff | DeliverPolicy | 处理语义 |
|---|---|---|---|---|---|---|---|---|---|
| `commerce-payment_settled` | commerce | `WB_PAYMENT` | `payment.evt.payment_settled` | E10 | 30s | 5 | [1s,5s,30s,2m] | All | `Order.markPaid()`（paid-once）→ `fulfill()` |
| `commerce-payment_intent_expired` | commerce | `WB_PAYMENT` | `payment.evt.payment_intent_expired` | E11 | 30s | 5 | [1s,5s,30s,2m] | All | `Order.expire()`（placed→expired） |
| `account-order_fulfilled` | account | `WB_COMMERCE` | `commerce.evt.order_fulfilled` | E8 | 30s | 5 | [1s,5s,30s,2m] | All | 仅 `kind=credits`：`floor(amount_rmb×100/d)` 算 credits → `Wallet.Credit(credits, ref_no=ref)`；其它 kind Ack no-op |
| `entitlement-order_fulfilled` | entitlement | `WB_COMMERCE` | `commerce.evt.order_fulfilled` | E8 | 30s | 5 | [1s,5s,30s,2m] | All | 仅 `kind=file`：`grant(kind=asset, ref=asset_ref)`；其它 kind Ack no-op |
| `forge-credits_released` | nailforge | `WB_ACCOUNT` | `account.evt.credits_released` | E6 | 30s | 5 | [1s,5s,30s,2m] | All | 仅 `cause=ttl_sweep`：ForgeJob `forging→failed(ttl_release)`；其余 cause Ack no-op |
| `forge-jobs-worker` | forge worker | `FORGE_JOBS` | `forge.jobs` | （工作队列） | **90s** | 5 | —（SCOPE §4.2 未定义 Backoff，维持原样） | All | DeepSeek pipeline；耗尽 → 发 `forge.jobs.dlq`（既有 DLQ 路径） |

- durable 名 `forge-jobs-worker` 为本 spec 登记（SCOPE §4.2 只定参数未命名）；其余全部按 D3 命名规则确定性生成。
- **P2 预留名**（v0.2 不创建）：`commerce-skill_published`、`commerce-skill_unpublished`、`discovery-skill_published`、`discovery-skill_unpublished`。
- 同一事件多消费者 = 多个独立 durable（E8 两条互不影响投递进度）；**消费端按 kind/cause 过滤是应用层语义**（filter subject 粒度只到事件）。
- payment 无任何 durable（只发布不回流，payment L3 §4.2）；gateway 无 durable（无状态 BFF，gateway L3 §4.1）。

---

## 3. outbox relay 实现规格（D5）

### 3.1 机制全文

- **部署形态**：每服务**内嵌 relay goroutine**（与 HTTP server 同进程；终结 SCOPE「one per service or embedded」两可）。v0.2 单实例部署，**无多实例竞争**，不需要 `FOR UPDATE SKIP LOCKED`；若未来多副本，须先给 relay 加 leader 选举或行级 claim，本 spec 不预设。
- **轮询**：every **200ms** 执行 `SELECT id, aggregate_id, event_type, payload, occurred_at FROM outbox WHERE sent_at IS NULL ORDER BY occurred_at LIMIT 100`（命中既有部分索引 `ix_outbox_unsent (occurred_at) WHERE sent_at IS NULL`，migration_plan §1.8）。
- **有序**：批内按 `aggregate_id` 分组；**组内按 occurred_at 串行发布**（per-aggregate 有序，落实 ADR-004 / ddd_contract_delta_v3 的 `stream_per_aggregate_ordered` 声明），**组间并行**（goroutine per group）。无跨聚合全序承诺（与 L3 各文档一致）。
- **subject**：由 D1 确定性映射（`owner_svc` = 本服务 svc 段 + `snake_case(outbox.event_type)`）。
- **去重**：发布头 `Nats-Msg-Id = outbox.id`；JetStream 流去重窗口 2m 吸收「发布成功但标记 sent_at 前崩溃」的重发窗口。崩溃后停机 >2m 的重发由消费端幂等键兜底（at-least-once 本就要求）。
- **确认**：**收到 PubAck 才** `UPDATE outbox SET sent_at = now() WHERE id = $1`。发布失败（无 PubAck/出错）：指数退避重试同一行（1s 起 ×2，上限 30s），**不标记、不跳行、不丢行**——该聚合组阻塞在失败行上（保有序），其它组不受影响。
- **清理**：`sent_at IS NOT NULL AND sent_at < now() - interval '7 days'` 的行由每服务清理 job（每小时）删除。
- **指标/告警（既有阈维持）**：`outbox_unsent_rows`（gauge）、`outbox_oldest_unsent_age_seconds`（gauge）；告警 `outbox_lag: outbox_unsent_rows > 100`（ticket，backend_eng_spec §5.4）、`Outbox stuck: oldest unsent age > 5min`（SCOPE §7.2）。
- **列名基线**：`outbox(id, aggregate_id, event_type, payload, occurred_at, sent_at)` + `ix_outbox_unsent`（migration_plan §1.8，六库同构）。entitlement L3 §3.3 的 `published_at`/`ix_outbox_unpublished` 为漂移，**以 `sent_at`/`ix_outbox_unsent` 为准**（回写 entitlement tech_design）。

### 3.2 轮询循环（伪代码）

```go
// shared/bus.OutboxRelay — embedded goroutine, one per service process (v0.2 single instance)
func (r *Relay) Run(ctx context.Context) {
    tick := time.NewTicker(200 * time.Millisecond)
    for {
        select {
        case <-ctx.Done():
            return
        case <-tick.C:
            rows := r.db.Query(`SELECT id, aggregate_id, event_type, payload, occurred_at
                                  FROM outbox WHERE sent_at IS NULL
                                  ORDER BY occurred_at LIMIT 100`)
            groups := groupByAggregateID(rows) // preserves occurred_at order inside each group
            var wg sync.WaitGroup
            for _, g := range groups { // groups publish in parallel
                wg.Add(1)
                go func(g []OutboxRow) {
                    defer wg.Done()
                    for _, row := range g { // rows inside a group publish serially (per-aggregate order)
                        env := Envelope{ // D6
                            EventID:       row.ID, // event_id = outbox.id
                            EventType:     row.EventType,
                            OccurredAt:    row.OccurredAt,
                            Version:       1,
                            CorrelationID: correlationFrom(row.Payload),
                            CausationID:   causationFrom(row.Payload), // optional
                            Payload:       row.Payload,
                        }
                        subject := SubjectFor(r.svc, row.EventType) // D1: "<svc>.evt.<snake_case(type)>"
                        backoff := time.Second
                        for { // retry same row until PubAck; never skip, never mark on failure
                            _, err := r.js.PublishMsg(msg(subject, env, natsMsgID(row.ID)))
                            if err == nil {
                                break
                            }
                            r.log.Warn("outbox publish failed", "id", row.ID, "err", err)
                            sleepCtx(ctx, backoff)
                            backoff = min(backoff*2, 30*time.Second) // 1s -> 30s cap
                        }
                        r.db.Exec(`UPDATE outbox SET sent_at = now() WHERE id = $1`, row.ID)
                    }
                }(g)
            }
            wg.Wait() // next poll re-selects anything still unsent (crash-safe)
            r.metrics.SetUnsentRows(...)      // outbox_unsent_rows
            r.metrics.SetOldestUnsentAge(...) // outbox_oldest_unsent_age_seconds
        }
    }
}
```

> 崩溃语义：任何点崩溃后重启，未标 `sent_at` 的行被重新选出重发；2m 内的重复发布被 `Nats-Msg-Id` 去重，之外由消费端幂等键吸收。**failed row 阻塞同聚合后续行**是特性而非缺陷（per-aggregate 有序的代价），跨聚合不互相阻塞。

---

## 4. 消费失败终点（D4 · 关闭 G-26/G-44）

### 4.1 dead_events 表（每个有 durable consumer 的服务库各一张）

落地库：`account_db`、`commerce_db`、`entitlement_db`、`forge_db`（payment 无 consumer 不建；gateway 无库）。

```sql
-- up (pattern repeated in account_db / commerce_db / entitlement_db / forge_db)
CREATE TABLE dead_events (
  id          uuid PRIMARY KEY,
  stream      text,
  subject     text,
  event_id    uuid,
  event_type  text,
  payload     jsonb,
  error       text,
  deliveries  int,
  dead_at     timestamptz DEFAULT now(),
  replayed_at timestamptz
);
-- down
DROP TABLE dead_events;
```

### 4.2 两条实现路线（主推：消费侧主动落地）

| 路线 | 机制 | 评价 |
|---|---|---|
| **A（主推）消费侧主动落地** | handler 失败时读 msg metadata `NumDelivered`；若 `NumDelivered >= MaxDeliver(5)`（最后一次机会仍失败）→ 在**本地库事务**写 `dead_events` 行，成功后 **Ack**（终止重投）。 | 与消费服务同进程同库，落地与 Ack 间窗口由 `dead_events.id = event_id` 幂等吸收；无额外基础设施。**v0.2 采用。** |
| B（备选/补强）advisory 监听 | 订阅 `$JS.EVENT.ADVISORY.CONSUMER.MAX_DELIVERIES.>`，收 advisory 后按 `stream_seq` 取原消息落 `dead_events`。 | 解耦但 advisory 本身非持久（监听进程宕机即漏）；需独立监听器与跨服务路由。可作 P1 对账补强，不作主路径。 |

**消费循环骨架（shared/bus.Subscribe 内置，见 §6）**：

```
msg := fetch(durable)
env, err := decodeEnvelope(msg)
if err != nil {                       // 毒丸: envelope/payload schema 解析失败
    insertDeadEvent(reason="poison: "+err)  // 不重试
    msg.Ack()
    return
}
err = handler(env)                    // 业务处理（消费端幂等键内置在 handler）
if err == nil { msg.Ack(); return }
if msg.Metadata().NumDelivered >= 5 { // MaxDeliver 耗尽（第 5 次仍失败）
    insertDeadEvent(reason=err)       // 主动落地（路线 A）
    msg.Ack()                         // 终止重投
    return
}
msg.Nak()                             // 余量内交给 Backoff=[1s,5s,30s,2m] 重投
```

### 4.3 毒丸处置

- **定义**：envelope 反序列化失败、`event_type` 未注册、payload 不过 §5 schema 校验。
- **处置**：**不重试**（重投不可能自愈），直接落 `dead_events`（`error` 前缀 `poison:`）+ Ack。区别于业务失败（DB 暂不可用等）走 Nak/Backoff 重投。

### 4.4 operator 重放流程

1. 告警触发 → 查表：`SELECT id, event_type, error, deliveries, dead_at FROM dead_events WHERE replayed_at IS NULL`。
2. 修复根因（bug 修复/数据修复）后，operator CLI：`wb-events replay --service <svc> --id <dead_events.id>` —— 按行内 `subject` **重发原 envelope**（原 `event_id` 不变），成功后 `UPDATE dead_events SET replayed_at = now() WHERE id = $1`。
3. 重放幂等由消费端既有键保证（`(account_id, ref_no)` / `(account_id, kind, ref)` / `reservation_id` / `order_no` 等）；重复重放 = 消费端 no-op。
4. 毒丸行若 schema 本身有误，不重放原样 payload；以新事件（新 `event_id`）经正常 outbox 通道补发，`dead_events` 行标 `replayed_at` 并在 `error` 追注处置说明。

### 4.5 告警面

| 告警 | 条件 | 级别 |
|---|---|---|
| `dead_events_pending` | `dead_events_total > 0`（新增 gauge，labels: service, event_type；统计 `replayed_at IS NULL` 行数） | **ticket** |

> 与既有面的关系：`outbox_lag`/`Outbox stuck` 盯发布侧积压（§3），`dead_events_total` 盯消费侧终点——「支付成功但履约失败」链路自此两端都有告警（关闭 G-44 的恢复缺段）。commerce 既有「paid 但长时间未 fulfilled」saga 断链告警维持不变，作为语义级兜底。

---

## 5. 事件 payload 权威 schema（E1-E27）

> envelope 见 §0.7（D6）。下表只列 `payload` 内字段；**全部 snake_case**。类型记法：`uuid` / `text` / `int` / `decimal-string`（金额，api_spec §0「Money = decimal string」）/ `timestamptz`（RFC3339）/ `jsonb`。闭集逐字锁定。冲突裁决以 6/10 顶层（SCOPE/api_spec）为准，行尾注记来源。

### 5.1 account（E1-E6）

| E# | event_type | 字段 | 类型 | 必选 | 说明/来源 |
|---|---|---|---|---|---|
| E1 | `AccountRegistered` | `account_id` | uuid | ✓ | account L3 §4.1 |
| | | `provider` | text enum `{account, wallet, wechat}` | ✓ | 闭集=identities.provider CHECK（migration_plan §1） |
| E2 | `IdentityLinked` | `account_id` | uuid | ✓ | |
| | | `provider` | text enum `{account, wallet, wechat}` | ✓ | |
| | | `provider_uid` | text | ✓ | 幂等键成分 |
| E3 | `WalletCredited` | `account_id` | uuid | ✓ | |
| | | `amount` | int | ✓ | 入账 credits（fen-credit 整数，api_spec §0「Credits = integer」） |
| | | `ref_no` | text | ✓ | = order_no（充值履约） |
| E4 | `CreditsReserved` | `account_id` | uuid | ✓ | |
| | | `reservation_id` | uuid | ✓ | |
| | | `amount` | int | ✓ | 预留 credits（标准锻造=500） |
| | | `ref_no` | text | ✓ | = forge_id |
| | | `kind` | text enum `{paid, free}` | ? | 可选；闭集=reservations.kind CHECK（account L3 §4.1 / migration_plan） |
| E5 | `CreditsCommitted` | `account_id` | uuid | ✓ | |
| | | `reservation_id` | uuid | ✓ | |
| | | `kind` | text enum `{paid, free}` | ? | |
| E6 | `CreditsReleased` | `account_id` | uuid | ✓ | |
| | | `reservation_id` | uuid | ✓ | 消费端幂等键 |
| | | `cause` | text enum `{forge_fail, ttl_sweep}` | ✓ | 闭集（context_map E6 / account L3 §4.1） |
| | | `kind` | text enum `{paid, free}` | ? | |

### 5.2 commerce（E7-E8）

| E# | event_type | 字段 | 类型 | 必选 | 说明/来源 |
|---|---|---|---|---|---|
| E7 | `OrderPlaced` | `order_no` | text | ✓ | |
| | | `account_id` | uuid | ✓ | |
| | | `product_id` | uuid | ✓ | |
| | | `kind` | text enum `{credits_pack, nail_pack}` | ✓ | **商品维度**（products.kind CHECK，migration_plan §2.1）——区别于 E8 的履约出口 kind |
| | | `amount` | decimal-string | ✓ | |
| | | `currency` | text enum `{CNY, USDT}` | ✓ | products.currency CHECK |
| E8 | `OrderFulfilled` | `account_id` | uuid | ✓ | **D7 锁定形态（F-06/F-11 收口，全站唯一）**：producer=commerce；**不含 `credits` 字段**——credits 由 account 消费侧按 `floor(amount_rmb×100/d)` 算（PRICING §1 折扣档）。与 api_spec §2 注一致；account-wallet L3 §4.2 旧形态 `{kind=credits_pack, credits}` 已作废 ✅已回写(6/10)（G-60） |
| | | `kind` | text enum `{credits, file}` | ✓ | **履约出口**字面量（不是 credits_pack/nail_pack）；commerce `fulfill()` 映射 `credits_pack→credits`、`nail_pack→file` |
| | | `ref` | text | ✓ | = `order_no`（消费端幂等锚） |
| | | `amount_rmb` | decimal-string | kind=credits 时必有 | |
| | | `asset_ref` | text | kind=file 时必有 | |

### 5.3 payment（E9-E17）

| E# | event_type | 字段 | 类型 | 必选 | 说明/来源 |
|---|---|---|---|---|---|
| E9 | `PaymentIntentCreated` | `intent_id` | uuid | ✓ | ✅发出时机=tx2（provider 开票成功回写后），payload 才含最终 `expected`/`expires_at`（P5） |
| | | `order_no` | text | ✓ | |
| | | `provider` | text enum `{wechat_vmq, usdt_btcpay}` | ✓ | 闭集=payment_intents.provider CHECK（migration_plan §3.1） |
| | | `expected_amount` | decimal-string | ✓ | = base + δ |
| | | `expires_at` | timestamptz | ✓ | |
| E10 | `PaymentSettled` | `order_no` | text | ✓ | 消费端幂等键（paid-once） |
| | | `paid_amount` | decimal-string | ✓ | 字段名取 6/10 顶层 api_spec §2 mark-paid body `{paid_amount}` + context_map E10 `paidAmount`；payment L3 §4.1 写 `amount`，以 `paid_amount` 为准（注记来源） |
| E11 | `PaymentIntentExpired` | `intent_id` | uuid | ✓ | |
| | | `order_no` | text | ✓ | |
| E12 | `PaymentAmountMismatched` | `intent_id` | uuid | ✓ | |
| | | `expected` | decimal-string | ✓ | |
| | | `paid` | decimal-string | ✓ | |
| | | `kind` | text enum `{underpay, overpay, wrong_slot, late_after_expire}` | ✓ | 闭集（payment L3 §4.1 / context_map E12；✅扩 `late_after_expire`；注: `wrong_slot` v0.2 实际不产生，payment_integration_spec §4.2） |
| E13 | `PayoutRequested` | `payout_no` | text | ✓ | |
| | | `to_address` | text | ✓ | TRON 地址 |
| | | `amount` | decimal-string | ✓ | USDT |
| E14 | `PayoutBroadcast` | `payout_no` | text | ✓ | |
| | | `tx_hash` | text | ✓ | 链上锚（worker 重启不重广播） |
| E15 | `PayoutConfirmed` | `payout_no` | text | ✓ | |
| | | `tx_hash` | text | ✓ | |
| | | `confirmations` | int | ✓ | |
| E16 | `PayoutFailed` | `payout_no` | text | ✓ | |
| | | `reason` | text enum `{insufficient_hot_wallet, signing_error, broadcast_failed}` | ✓ | 闭集（payment L3 §4.1） |
| E17 | `PayoutFrozen` | `payout_no` | text | ✓ | |
| | | `reason` | text enum `{address_flagged, no_confirm_ttl}` | ✓ | 闭集（payment L3 §4.1 / context_map E17） |

### 5.4 entitlement（E18-E19）

| E# | event_type | 字段 | 类型 | 必选 | 说明/来源 |
|---|---|---|---|---|---|
| E18 | `AssetGranted` | `entitlement_id` | uuid | ✓ | entitlement L3 §4.2 |
| | | `account_id` | uuid | ✓ | |
| | | `asset_ref` | text | ✓ | = Forge.artifact_ref（同一 blob） |
| E19 | `AssetAccessIssued` | `account_id` | uuid | ✓ | |
| | | `asset_ref` | text | ✓ | |
| | | `issued_at` | timestamptz | ✓ | 访问事实，NOT a re-grant |

### 5.5 forge（E20-E27）

| E# | event_type | 字段 | 类型 | 必选 | 说明/来源 |
|---|---|---|---|---|---|
| E20 | `ForgeRequested` | `forge_id` | uuid | ✓ | **D8 锁定**：`spec_hash` 废弃（FORGE_DOMAIN_RESOLUTION R6）；context_map E20 `{specHash}` 待回写（G-63③） |
| | | `account_id` | uuid | ✓ | |
| | | `brief_hash` | text | ✓ | intent_brief 的哈希（R6）；?: 哈希算法语料未锁定，codegen 默认 sha256 hex 并回写 R6 |
| E21 | `ForgeCompleted` | `forge_id` | uuid | ✓ | |
| | | `account_id` | uuid | ✓ | |
| | | `skill_id` | uuid | ✓ | 与 SkillForged 同 tx 发（engrave tx-main，FORGE_DOMAIN_RESOLUTION R2） |
| E22 | `ForgeFailed` | `forge_id` | uuid | ✓ | |
| | | `account_id` | uuid | ✓ | |
| | | `fail_reason` | text | ✓ | 含 `ttl_release`（E6 链路） |
| | | `failed_step` | text enum 9 节点闭集 `{wind, reserve, fire, earth, engrave, water, void, escalate, fail_release}` | ? | 可选；闭集=forge_steps.step CHECK（FORGE_DOMAIN_RESOLUTION R1） |
| E23 | `SkillForged` | `skill_id` | uuid | ✓ | |
| | | `account_id` | uuid | ✓ | owner |
| | | `forge_job_id` | uuid | ✓ | |
| | | `manifest` | jsonb | ✓ | SkillManifest |
| | | `artifact_ref` | text | ✓ | = entitlement.asset_ref（共享 blob） |
| | | `doc_status` | text enum `{complete, pending}` | ✓ | **D9 扩展**（SYSTEM_DESIGN 水域 #2） |
| | | `bundle_state` | text enum `{nail_only, full, degraded}` | ✓ | **D9 扩展**（SYSTEM_DESIGN 水域 #1） |
| E24 | `SkillPublished` | `skill_id` | uuid | ✓ | 消费者 P2（§1） |
| | | `account_id` | uuid | ✓ | |
| | | `list_price` | decimal-string | ✓ | |
| | | `list_currency` | text | ✓ | ?: 枚举语料未锁定（nailforge L3 §4.1 无闭集；v0.2 实际仅 CNY） |
| | | `artifact_ref` | text | ✓ | = asset_ref |
| E25 | `SkillUnpublished` | `skill_id` | uuid | ✓ | 不撤已售 asset 权益 |
| | | `account_id` | uuid | ✓ | |
| E26 | `DeliverableUpgraded` | `skill_id` | uuid | ✓ | **D9 新登记**（producer=forge；water backfill 就地升级，key 不变原子覆写） |
| | | `account_id` | uuid | ✓ | |
| | | `artifact_ref` | text | ✓ | |
| | | `doc_status` | text enum `{complete, pending}` | ✓ | |
| | | `bundle_state` | text enum `{nail_only, full, degraded}` | ✓ | |
| E27 | `BackfillExhausted` | `skill_id` | uuid | ✓ | **D9 新登记**（producer=forge；backfill 重试耗尽，operator 告警面） |
| | | `account_id` | uuid | ✓ | |
| | | `artifact_ref` | text | ✓ | |
| | | `attempts` | int | ✓ | |

> **schema 校验基线**：本表即契约测试的 golden（fail_on_drift 有比对基线，关闭 G-27）。codegen 应从本表生成各服务的事件 struct + JSON schema 校验器（毒丸判定用，§4.3）。

---

## 6. codegen 指引：`shared/bus` 库职责

`platform/internal/shared/bus`（现有骨架 core-NATS QueueSubscribe 版**废弃重写**为 JetStream 版）。职责闭集：

1. **ensure 拓扑**（启动时调用，幂等）
   - `EnsureStream(js, StreamSpec)` —— `CreateOrUpdateStream`；StreamSpec 常量表 = §2.1（含 `Duplicates=2m`）。
   - `EnsureConsumer(js, stream, ConsumerSpec)` —— `CreateOrUpdateConsumer`；ConsumerSpec 默认值 = D3（AckExplicit/30s/5/[1s,5s,30s,2m]/All），forge.jobs 覆写 AckWait=90s。
   - 每服务 main.go 启动序：connect NATS → EnsureStream(自有流) → EnsureStream(所订阅流) → EnsureConsumer(自有 durables) → 启动 relay 与消费循环。
2. **publish**
   - `SubjectFor(svc, eventType) string` —— D1 确定性映射（含 snake_case 转换），全站唯一实现。
   - `PublishEnvelope(js, subject, Envelope, msgID)` —— 设 `Nats-Msg-Id`，返回 PubAck/err；只被 relay 调用（**业务代码不得绕过 outbox 直发**）。
   - `OutboxRelay` —— §3.2 伪代码的实现；构造参数：db、js、svc 名、metrics。
3. **subscribe**
   - `Subscribe(ctx, durable, handler func(Envelope) error)` —— pull 消费循环，内置：envelope 解码 + schema 校验（§5 golden）→ 毒丸落 dead_events+Ack；handler 错误 → NumDelivered<5 则 Nak、=5 则 dead_events+Ack（§4.2 路线 A）；指标埋点。
4. **dead_events 落地**
   - `DeadEventStore` 接口（`Insert(DeadEvent)` / `MarkReplayed(id)`），每服务注入自库实现；DDL = §4.1。
   - `wb-events` operator CLI（重放，§4.4）以 `shared/bus` 的 `PublishEnvelope` + `DeadEventStore` 组装。
5. **指标**：`outbox_unsent_rows`、`outbox_oldest_unsent_age_seconds`、`dead_events_total{service, event_type}`（新增，§4.5）。事件名/Subject 常量与 §1 对照表逐字一致，由 codegen 从本文生成（单一来源，禁手写漂移）。

---

> **DoD（B2 批次验收）**：①任一服务的 codegen 仅凭本文 §1/§2 即可写出建流/建消费者/订阅代码；②relay 凭 §3 伪代码可逐行实现且 per-aggregate 有序可测试断言；③消费失败注入测试（坏 payload / handler 恒错）终点必达 dead_events + 告警；④E1-E27 任意事件两端 struct 由 §5 同源生成，契约测试以 §5 为 golden。
