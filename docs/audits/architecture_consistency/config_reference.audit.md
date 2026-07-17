# config_reference.md 实现对照

源文档：`docs/eng_spec/config_reference.md`

结论：`一致`。本轮关键默认值、启动行为和新开关已与代码对齐。

## 一致项

- 服务 URL、数据库、NATS、JWT、支付 Provider、MinIO、SMTP、admin 和观测键名总体与 `config.Config` 对齐。
- payment prod fail-fast 的微信/VMQ 二选一与 BTCPay 必填逻辑已实现。
- BSC 轨按 RPC URL + 地址池同时存在时启用。
- DeepSeek key 在 prod worker 中必填。

## 漂移项

| ID | 优先级 | 配置键 | 文档默认 | 代码默认 | 状态 |
|---|---:|---|---:|---:|---|
| CFG-01 | P1 | `FORGE_TOKEN_BUDGET` | 1000000 | 1000000 | 已修复 |
| CFG-02 | P1 | `FREE_FORGE_TOKEN_BUDGET` | 1000000 | 1000000 | 已修复 |
| CFG-03 | P1 | `MAX_REFORGE` | 5 | 5 | 已修复 |
| CFG-04 | P1 | `DEEPSEEK_MODEL` | deepseek-v4-pro | deepseek-v4-pro | 已修复 |
| CFG-05 | P1 | `CLARIFY_MAX_ROUNDS` | 1 | 1 | 已修复 |
| CFG-06 | P1 | `MIGRATE_ON_START` | false 时不自动迁移 | shared runtime、legacy startup、admin main 均尊重 | 已修复 |
| CFG-07 | P1 | Forge 新开关 | 已完整登记 | 与代码一致 | 已修复 |

`.env.example` 已同步，并补齐 lint/fire/DAG/decomposition/attachment/clarify 开关。

DeepSeek 成本改为响应 model 驱动的 Flash/Pro 价卡，未知模型按 Pro 保守计费；真实 `deepseek-v4-pro` 最小 completion 已返回正确 model 与 usage。
