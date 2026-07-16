# 架构与实现一致性审计索引

审计基线：2026-07-16，代码提交 `a7efe54`

## 维护方式

- 一个权威文档对应一个同名 `.audit.md` 文件。
- 审计文件只加载对应源文档及直接实现证据，不依赖完整项目上下文。
- 本索引只记录状态、最高风险和链接，不复制各文件的详细证据。
- 状态：
  - `一致`：核心声明与实现相符。
  - `部分一致`：主干相符，存在可定位漂移。
  - `不一致`：关键契约或安全边界与实现不同。
- 优先级：
  - `P0`：安全、资金或数据完整性风险。
  - `P1`：运行语义、发布或核心契约风险。
  - `P2`：文档陈旧、命名或维护性问题。

## 审计文件

| 源文档 | 状态 | 最高优先级 | 审计文件 |
|---|---|---:|---|
| 核心业务闭环 | 未完全确认 | P0 | [CORE_FUNCTIONS.audit.md](CORE_FUNCTIONS.audit.md) |
| `docs/ARCHITECTURE.md` | 部分一致 | P2 | [ARCHITECTURE.audit.md](ARCHITECTURE.audit.md) |
| `docs/MICROSERVICE_BACKEND_SCOPE.md` | 部分一致 | P1 | [MICROSERVICE_BACKEND_SCOPE.audit.md](MICROSERVICE_BACKEND_SCOPE.audit.md) |
| `docs/SECURITY_DESIGN.md` | 不一致 | P0 | [SECURITY_DESIGN.audit.md](SECURITY_DESIGN.audit.md) |
| `docs/eng_spec/api_spec.md` | 不一致 | P0 | [api_spec.audit.md](api_spec.audit.md) |
| `docs/eng_spec/migration_plan.md` | 部分一致 | P1 | [migration_plan.audit.md](migration_plan.audit.md) |
| `docs/eng_spec/event_wire_spec.md` | 部分一致 | P1 | [event_wire_spec.audit.md](event_wire_spec.audit.md) |
| `docs/eng_spec/ops_and_deploy.md` | 部分一致 | P1 | [ops_and_deploy.audit.md](ops_and_deploy.audit.md) |
| `docs/eng_spec/config_reference.md` | 不一致 | P1 | [config_reference.audit.md](config_reference.audit.md) |
| `docs/eng_spec/admin_console_spec.md` | 不一致 | P0 | [admin_console_spec.audit.md](admin_console_spec.audit.md) |
| `docs/frontend/FRONTEND_TECH_DESIGN.md` | 部分一致 | P1 | [FRONTEND_TECH_DESIGN.audit.md](FRONTEND_TECH_DESIGN.audit.md) |

## 当前最高风险

1. `P0`：文档将钱包 reserve/commit/release/credit 定义为内部接口，但 Gateway 会把全部 `/v1/wallet/**` 作为 JWT 公网接口代理，写接口可被外部调用。
2. `P0`：文档声明 `/admin/**` 仅内网/SSH 使用，但 Next.js 提供公开同源 `/admin/**` 代理及 `/ops` 页面。
3. `P1`：完整 E2E 在 Forge conformance lint 处失败，mock fixture 与生产默认开关不一致。
4. `P1`：outbox relay 没有实现文档声明的组间并行、单行指数退避和 7 天清理任务。
5. `P1`：配置文档与代码在 token budget、重锻次数、默认模型等关键默认值上不一致。
6. `P1`：迁移计划落后于实际迁移，不能作为当前数据库完整重建清单。

## 更新规则

修复代码或文档后，只更新对应 `.audit.md`：

1. 将发现项状态从 `开放` 改为 `已修复`。
2. 记录修复提交与验证命令。
3. 更新本索引的状态和最高优先级。
