# MICROSERVICE_BACKEND_SCOPE.md 实现对照

源文档：`docs/MICROSERVICE_BACKEND_SCOPE.md`

结论：`部分一致`。六个核心服务的边界基本落地，但 worker 持久化模型和部分 API 已与实现分叉。

## 一致项

- gateway、account、commerce、payment、entitlement、nailforge-control 的端口和职责与实现一致。
- forge-worker 是独立部署单元，通过 `forge.jobs` 消费任务。
- 账户、订单、支付、权益、Forge 控制面均拥有独立数据库。
- Gateway 不签发 JWT，account 签发、gateway 验证。
- OrderFulfilled 分流到 account 与 entitlement 的履约链已经实现。

## 漂移项

| ID | 优先级 | 文档声明 | 当前实现 | 状态 |
|---|---:|---|---|---|
| SCOPE-01 | P1 | forge-worker 使用 `forge_worker_db` checkpoint | Go worker 无状态，不连接数据库；恢复依赖 JetStream redelivery 与控制面幂等回调 | 开放 |
| SCOPE-02 | P2 | 运行拓扑未列 admin、embedding | compose 已部署 admin 与可降级 embedding 服务 | 开放 |
| SCOPE-03 | P1 | payment 提供 `GET /internal/intents/:intent_id` | payment 路由没有该端点，仅有 `/internal/ops/intents/{intent_id}` | 开放 |
| SCOPE-04 | P2 | 本文是后端实现完整入口 | 实现已增加反馈、材料库、蒸馏、附件、澄清、分解计费、资产化和软删除等后续能力 | 开放 |
| SCOPE-05 | P2 | worker pipeline 仍以 wind/fire/earth/water/void 简表描述 | 实际节点包含 materials、clarify、confirm、decompose、reserve、lint、engrave 等 | 开放 |

## 建议

- 将 worker 数据库章节改为明确的“保留库、当前未使用”。
- 把新增能力改成扩展索引，具体契约继续链接到 api_spec 和专项 spec。
- 对 `GET /internal/intents/:intent_id` 做明确裁决：补实现或从契约删除。
