# config_reference.md 实现对照

源文档：`docs/eng_spec/config_reference.md`

结论：`不一致`。大多数键名正确，但多个会直接影响 Forge 成本与质量的默认值已经漂移。

## 一致项

- 服务 URL、数据库、NATS、JWT、支付 Provider、MinIO、SMTP、admin 和观测键名总体与 `config.Config` 对齐。
- payment prod fail-fast 的微信/VMQ 二选一与 BTCPay 必填逻辑已实现。
- BSC 轨按 RPC URL + 地址池同时存在时启用。
- DeepSeek key 在 prod worker 中必填。

## 漂移项

| ID | 优先级 | 配置键 | 文档默认 | 代码默认 | 状态 |
|---|---:|---|---:|---:|---|
| CFG-01 | P1 | `FORGE_TOKEN_BUDGET` | 400000 | 1000000 | 开放 |
| CFG-02 | P1 | `FREE_FORGE_TOKEN_BUDGET` | 400000 | 1000000 | 开放 |
| CFG-03 | P1 | `MAX_REFORGE` | 3 | 5 | 开放 |
| CFG-04 | P1 | `DEEPSEEK_MODEL` | deepseek-v4-flash | deepseek-v4-pro | 开放 |
| CFG-05 | P1 | `CLARIFY_MAX_ROUNDS` | 2，并登记未来 3 | 1 | 已登记未裁决 |
| CFG-06 | P1 | `MIGRATE_ON_START` | false 时应不自动迁移 | Config 会读取，但 runtime/admin main 始终执行 migrate up | 开放 |
| CFG-07 | P1 | Forge 新开关 | 未完整登记 | `FORGE_FIRE_ATOMIC`、`FIRE_PLAN_RETRY`、`FORGE_DAG_LINT`、decomposition 多键已进入代码 | 开放 |

`.env.example` 也仍保留 400000、3、deepseek-v4-flash 等旧默认。

## 建议

- 默认值只保留一个代码单源，文档和 `.env.example` 由生成脚本输出。
- `MIGRATE_ON_START` 若不再支持关闭，应从配置、compose 和文档一并删除。
- token budget 和 MaxReforge 属成本/时延安全参数，变更必须记录决策日期与压测证据。
