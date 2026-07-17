# Implementation Spec 漂移审计

审计日期：2026-07-16

状态：P0 清零；P1 仅剩真实 provider 发布验证缺口。

## 本轮销项

| ID | 级别 | 状态 | 当前事实 |
|---|---:|---|---|
| ASB-001 | P0 | closed | wallet mutation 已迁至 `/internal/wallet/*`；Gateway 只公开 balance；负向测试覆盖旧路径。 |
| ASB-002 | P0 | closed | 删除 `/ops` 与 Next `/admin/**`；Web 只接 edge；Caddy 对 operator 前缀显式 404。 |
| ASB-003 | P1 | closed | 未实现 SSE 的占位 route 已删除；Spec/前端明确 polling。 |
| ASB-004 | P1 | closed | prod account 缺 SMTP 时配置校验拒绝启动。 |
| ASB-005 | P1 | closed | `CLARIFY_MAX_ROUNDS=1` 已统一到配置参考与 Forge 文档。 |
| ASB-006 | INFO | tracking | ar/en i18n 仍属于当前工作树，是否上线以最终 commit 与部署证据为准。 |

## 新增对抗发现

| ID | 级别 | 状态 | 发现与处置 |
|---|---:|---|---|
| ASB-007 | P1 | closed | E2E 固定 `windborne-test` 项目名和固定端口，可能与既有测试栈冲突并被 `down -v` 误清理。现支持独立 `TEST_COMPOSE_PROJECT`、全端口覆盖与动态 network 名。 |
| ASB-008 | P1 | closed | 默认模型已为 Pro，但成本仍使用旧单一价卡。现按响应 model 选择 Flash/Pro 价卡，未知模型按 Pro 保守计费，并记录 `price_card_as_of=2026-07-16`。 |
| ASB-009 | P1 | closed | 失败 aggregate 的大量行可占满 fetch limit，遮住后续 aggregate；NATS 全故障时 publisher goroutine 还会无界增长。现查询排除 in-flight aggregate，并将活动 publisher 封顶 100。 |

## 反向 Spec 覆盖

- `runtime_topology.md`：Web/admin 网络边界、worker 恢复模型。
- `http_and_trust.md`：wallet internal-only、payment intent read、SSE 未注册。
- `config_and_jobs.md`：SMTP prod gate、`MIGRATE_ON_START`、outbox cleanup。
- `data_and_events.md`：aggregate 并行、同一行退避、批量 retention cleanup。
- `frontend_surface.md`：移除公开 operator/admin route。

源码指纹由 `scripts/implementation_spec_loop.sh` 维护；它已纳入测试 Compose 与 Forge 成本代码，并移除已删除的 Web admin route。
