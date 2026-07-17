# MICROSERVICE_BACKEND_SCOPE.md 实现对照

源文档：`docs/MICROSERVICE_BACKEND_SCOPE.md`

结论：`部分一致`。P1 worker 恢复模型与 payment API 分叉已关闭；其余为 P2 文档入口治理。

## 一致项

- gateway、account、commerce、payment、entitlement、nailforge-control 的端口和职责与实现一致。
- forge-worker 是独立部署单元，通过 `forge.jobs` 消费任务。
- 账户、订单、支付、权益、Forge 控制面均拥有独立数据库。
- Gateway 不签发 JWT，account 签发、gateway 验证。
- OrderFulfilled 分流到 account 与 entitlement 的履约链已经实现。

## 漂移项

| ID | 优先级 | 文档声明 | 当前实现 | 状态 |
|---|---:|---|---|---|
| SCOPE-01 | P1 | forge-worker 恢复模型 | 已改写为 Go worker 无状态；恢复依赖 JetStream redelivery、控制面幂等回调与对象存储 | 已修复 |
| SCOPE-02 | P2 | 运行拓扑未列 admin、embedding | compose 已部署 admin 与可降级 embedding 服务 | 开放 |
| SCOPE-03 | P1 | payment 提供 `GET /internal/intents/:intent_id` | 已实现并通过 internal token 测试 | 已修复 |
| SCOPE-04 | P2 | 本文是后端实现完整入口 | 实现已增加反馈、材料库、蒸馏、附件、澄清、分解计费、资产化和软删除等后续能力 | 开放 |
| SCOPE-05 | P2 | worker pipeline 仍以 wind/fire/earth/water/void 简表描述 | 实际节点包含 materials、clarify、confirm、decompose、reserve、lint、engrave 等 | 开放 |

## 建议

- 继续把新增能力改成扩展索引，具体契约链接到 api_spec 和专项 spec。
