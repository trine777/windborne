# 架构与实现一致性审计索引

审计基线：代码提交 `ced5cb2` + 当前 P0/P1 修复工作树

## 维护方式

- 一个权威文档对应一个同名 `.audit.md` 文件。
- 审计文件只加载对应源文档及直接实现证据，不依赖完整项目上下文。
- 本索引只记录状态、最高风险和链接，不复制各文件的详细证据。
- `implementation_spec.audit.md` 是代码反向抽取的汇总入口；同一问题的详细状态仍由对应权威文档审计维护。
- [ISSUES_BY_MODULE.md](ISSUES_BY_MODULE.md) 是按模块、级别去重后的统一问题台账。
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
| 按模块问题台账 | P0=0 open；P1=1 verification gap | P1 | [ISSUES_BY_MODULE.md](ISSUES_BY_MODULE.md) |
| Implementation Spec 汇总 | P0/P1 漂移已销项 | INFO | [implementation_spec.audit.md](implementation_spec.audit.md) |
| 核心业务闭环 | mock provider 全链通过 | P1 | [CORE_FUNCTIONS.audit.md](CORE_FUNCTIONS.audit.md) |
| `docs/ARCHITECTURE.md` | 部分一致 | P2 | [ARCHITECTURE.audit.md](ARCHITECTURE.audit.md) |
| `docs/MICROSERVICE_BACKEND_SCOPE.md` | 部分一致（仅 P2） | P2 | [MICROSERVICE_BACKEND_SCOPE.audit.md](MICROSERVICE_BACKEND_SCOPE.audit.md) |
| `docs/SECURITY_DESIGN.md` | 一致 | INFO | [SECURITY_DESIGN.audit.md](SECURITY_DESIGN.audit.md) |
| `docs/eng_spec/api_spec.md` | 部分一致（仅 P2） | P2 | [api_spec.audit.md](api_spec.audit.md) |
| `docs/eng_spec/migration_plan.md` | 部分一致（仅 P2） | P2 | [migration_plan.audit.md](migration_plan.audit.md) |
| `docs/eng_spec/event_wire_spec.md` | 部分一致（仅 P2） | P2 | [event_wire_spec.audit.md](event_wire_spec.audit.md) |
| `docs/eng_spec/ops_and_deploy.md` | 部分一致（仅 P2） | P2 | [ops_and_deploy.audit.md](ops_and_deploy.audit.md) |
| `docs/eng_spec/config_reference.md` | 一致 | INFO | [config_reference.audit.md](config_reference.audit.md) |
| `docs/eng_spec/admin_console_spec.md` | 一致 | INFO | [admin_console_spec.audit.md](admin_console_spec.audit.md) |
| `docs/frontend/FRONTEND_TECH_DESIGN.md` | 部分一致（仅 P2） | P2 | [FRONTEND_TECH_DESIGN.audit.md](FRONTEND_TECH_DESIGN.audit.md) |

## 当前最高风险

1. `P1 verification_gap`：真实微信、BTCPay/BSC 商户轨没有可用本地凭证，需在 staging 补发布证据；真实 DeepSeek Pro API 已通过。
2. `P2`：部分历史设计/运行文档仍有旧 Python worker、完整 API 清单维护方式等治理债。

本轮对抗性审查见 [ADVERSARIAL_REVIEW_2026-07-16.md](ADVERSARIAL_REVIEW_2026-07-16.md)。

## 更新规则

修复代码或文档后，先更新对应 `.audit.md`，再同步模块台账：

1. 将发现项状态从 `开放` 改为 `已修复`。
2. 记录修复提交与验证命令。
3. 更新本索引的状态和最高优先级。
4. 如果变更触及代码实态面，同时更新 `docs/spec/` 并刷新源码指纹。
