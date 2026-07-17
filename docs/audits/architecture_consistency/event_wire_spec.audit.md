# event_wire_spec.md 实现对照

源文档：`docs/eng_spec/event_wire_spec.md`

结论：`部分一致`。P1 relay 运行语义已实现，只保留 malformed outbox payload 终点的 P2 设计项。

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
| EVT-01 | P1 | aggregate 组间 goroutine 并行 | aggregate claim + 独立 worker；查询排除 in-flight aggregate，活动 publisher 上限 100 | 已修复 |
| EVT-02 | P1 | 发布失败后同一行 1s→30s 指数退避重试 | 原 worker 内重试，context cancel 可中断 | 已修复 |
| EVT-03 | P1 | 已发送 outbox 行保留 7 天后由每小时 job 删除 | 每小时批量删除，1000/批并循环至空 | 已修复 |
| EVT-04 | P2 | malformed outbox payload 有明确终点 | relay 只记录错误并阻塞该 aggregate，未进入 dead_events/operator 处置流 | 开放 |

## 验证

`go test -race ./internal/shared/bus/...` 覆盖跨 aggregate 不阻塞、fetch-window 饥饿、publisher 上限、同一行退避、取消语义和批量清理。
