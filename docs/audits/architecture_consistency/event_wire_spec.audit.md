# event_wire_spec.md 实现对照

源文档：`docs/eng_spec/event_wire_spec.md`

结论：`部分一致`。事件命名、stream、consumer 与 envelope 高度一致，但 outbox relay 的运行语义未完全实现。

## 一致项

- E1-E27 事件常量存在于 `backend/internal/shared/events/events.go`。
- subject 使用 `<owner>.evt.<snake_case(event_type)>`。
- 五个域 stream 与 FORGE_JOBS 的名称、subject、retention、7 天 MaxAge、2 分钟去重窗一致。
- durable consumer 名称、AckWait、MaxDeliver 和 domain Backoff 一致。
- PubAck 成功后才标记 `sent_at`。
- `Nats-Msg-Id` 使用 outbox row id。

## 漂移项

| ID | 优先级 | 文档语义 | 当前实现 | 状态 |
|---|---:|---|---|---|
| EVT-01 | P1 | aggregate 组间 goroutine 并行 | relay 逐组顺序遍历 | 开放 |
| EVT-02 | P1 | 发布失败后同一行 1s→30s 指数退避重试 | 当前 Tick 直接结束该组，等待下一次 200ms tick；退避常量未使用 | 开放 |
| EVT-03 | P1 | 已发送 outbox 行保留 7 天后由每小时 job 删除 | 只有 `OutboxRetention` 常量，没有清理查询或后台任务 | 开放 |
| EVT-04 | P2 | malformed outbox payload 有明确终点 | relay 只记录错误并阻塞该 aggregate，未进入 dead_events/operator 处置流 | 开放 |

## 建议

- 若实现不准备支持组间并行和指数退避，应下调文档承诺；否则补齐 relay。
- 增加 relay 行为测试：跨 aggregate 不互相阻塞、失败退避、已投行清理。
- 对永久坏 outbox 行定义隔离或人工修复流程，避免同 aggregate 永久停摆。
