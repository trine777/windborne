# 数据与事件（As-built）

事实源：
[migrations](../../backend/migrations)、
[events.go](../../backend/internal/shared/events/events.go)、
[topology.go](../../backend/internal/shared/bus/topology.go)。

## 1. 数据库实体

| 数据库 | 当前表 |
|---|---|
| account | `accounts`、`identities`、`credentials`、`wallets`、`credit_ledger`、`reservations`、`nonces`、`refresh_tokens`、`one_time_tokens`、`email_verification_challenges`、`idempotency_keys`、`outbox`、`dead_events` |
| commerce | `products`、`orders`、`idempotency_keys`、`outbox`、`dead_events` |
| payment | `payment_intents`、`amount_locks`、`payouts`、`hot_wallet_ledger`、`idempotency_keys`、`outbox` |
| entitlement | `entitlements`、`asset_access_log`、`asset_details`、`outbox`、`dead_events` |
| forge | `forge_jobs`、`forge_steps`、`skills`、`forge_commit_intents`、`materials`、`material_requests`、`forge_attachments`、`forge_clarify_turns`、`idempotency_keys`、`outbox`、`dead_events` |
| admin | `feedback`、`idempotency_keys` |

Forge 当前迁移序列到 `0010_skill_soft_delete`；其间加入 billing、materials、embedding、material review、lint node、附件/clarify、decomposition 分档计费和技能软删除。

数据库重建以 `backend/migrations/**/**.up.sql` 为唯一执行事实。设计 DDL 只用于解释意图。

## 2. 领域事件

事件信封字段：

```text
event_id, event_type, occurred_at, version,
correlation_id, causation_id?, payload
```

subject 由代码计算为 `<owner>.evt.<event_type_snake_case>`。

| Owner | 事件 |
|---|---|
| account | E1 `AccountRegistered`、E2 `IdentityLinked`、E3 `WalletCredited`、E4 `CreditsReserved`、E5 `CreditsCommitted`、E6 `CreditsReleased` |
| commerce | E7 `OrderPlaced`、E8 `OrderFulfilled` |
| payment | E9 `PaymentIntentCreated`、E10 `PaymentSettled`、E11 `PaymentIntentExpired`、E12 `PaymentAmountMismatched`、E13-E17 payout 生命周期 |
| entitlement | E18 `AssetGranted`、E19 `AssetAccessIssued` |
| forge | E20 `ForgeRequested`、E21 `ForgeCompleted`、E22 `ForgeFailed`、E23 `SkillForged`、E24 `SkillPublished`、E25 `SkillUnpublished`、E26 `DeliverableUpgraded`、E27 `BackfillExhausted` |

`forge.jobs` 不是领域事件。工作消息包含 `forge_id`、`account_id`、`intent_brief`、可选 `materials_ref`、`idempotency_key`、可选 `clarify_round`，并以 forge id 体系参与 NATS 去重。

## 3. JetStream

领域流：

- `WB_ACCOUNT`：`account.evt.>`
- `WB_COMMERCE`：`commerce.evt.>`
- `WB_PAYMENT`：`payment.evt.>`
- `WB_ENTITLEMENT`：`entitlement.evt.>`
- `WB_FORGE`：`forge.evt.>`

它们使用 limits retention、file storage、7 天最大年龄、1 replica、2 分钟 duplicate window。

工作流 `FORGE_JOBS` 使用 workqueue retention，subjects 为 `forge.jobs` 和 `forge.jobs.dlq`。worker 对无法解码或第 5 次仍失败的消息显式发布到 DLQ 后 ack 原消息。

## 4. 消费者

| Durable | 输入 | Ack / 最大投递 |
|---|---|---|
| `commerce-payment_settled` | `payment.evt.payment_settled` | 30s / 5 |
| `commerce-payment_intent_expired` | `payment.evt.payment_intent_expired` | 30s / 5 |
| `account-order_fulfilled` | `commerce.evt.order_fulfilled` | 30s / 5 |
| `entitlement-order_fulfilled` | `commerce.evt.order_fulfilled` | 30s / 5 |
| `forge-credits_released` | `account.evt.credits_released` | 30s / 5 |
| `forge-jobs-worker` | `forge.jobs` | 90s / 5 |

领域消费者退避为 1s、5s、30s、2m。Forge worker 依赖 redelivery，超过投递上限进入 DLQ 处置链。

## 5. Outbox

account、commerce、payment、entitlement、forge 都在业务事务内写 outbox。relay 参数：

- poll：200ms
- batch：100
- aggregate 内严格按 outbox id 串行；不同 aggregate 由独立 dispatcher 并行推进，活动 publisher 默认上限 100
- 同一行发布失败后在原 goroutine 内按 1s 起、最大 30s 指数退避；context 取消会立即停止等待
- 已发送行保留 7 天；每小时按 1000 行一批循环清理

服务同时暴露内部 outbox 统计面，供 unsent 数量与最老事件年龄监控。事件已被 NATS 接受后才标记 sent。

dispatcher 查询时排除已 in-flight aggregate，再 claim 并启动长生命周期 worker；因此失败 aggregate 即使有足够多的行占满普通 SQL limit，也不会遮住后续 aggregate。全局 publisher 上限提供 NATS 整体故障时的背压，sent-row cleanup 不依赖 publisher 完成。
