# 实现问题台账（按模块 / 级别）

更新时间：2026-07-16

本台账把各专项审计中的开放问题按运行模块归类，并按最高严重级别去重。专项审计仍保存完整证据；同一底层问题即使有多个审计 ID，在这里也只计算一次。

## 1. 级别与处置规则

| 级别 | 定义 | 处置要求 |
|---|---|---|
| P0 | 安全、资金或管理权限边界风险 | 上线前必须修复或由负责人书面接受风险 |
| P1 | 核心金线、运行语义、数据恢复或发布风险 | 进入最近修复批次，必须有 owner 和验收证据 |
| P2 | 文档、拓扑描述、维护性或 deferred 能力漂移 | 排入治理批次，不得继续扩散 |
| INFO | 尚未形成缺陷的工作树或发布状态跟踪 | 合入、部署或状态变化后更新 |

状态闭集：`open`、`verification_gap`、`accepted_deferred`、`tracking`、`closed`。

## 2. 汇总

| 状态 | P0 | P1 | P2 | INFO |
|---|---:|---:|---:|---:|
| open / verification_gap / accepted_deferred | 0 | 1 | 9 | 1 |
| closed | 2 | 13 | 0 | 0 |
| **历史去重合计** | **2** | **14** | **9** | **1** |

本轮 P0 已清零；P1 只剩 `WB-FORGE-002` 的真实支付 provider 发布验证缺口。DeepSeek `deepseek-v4-pro` 已完成一条真实 9 prompt / 1 completion token 调用；但本地没有微信/BTCPay/BSC 商户凭证，不能把 mock E2E 记作真实资金轨证据。

## 3. 钱包与安全边界

| 主问题 ID | 级别 | 状态 | 问题 | 关联审计 ID |
|---|---:|---|---|---|
| WB-SEC-001 | P0 | closed | Gateway 只代理精确的 `/v1/wallet/balance`；资金命令迁至 `/internal/wallet/*` 并要求 internal token。负向测试覆盖所有旧公网 mutation 路径。 | CORE-01、SEC-01、API-01、ASB-001 |

专项证据：
[SECURITY_DESIGN.audit.md](SECURITY_DESIGN.audit.md)、
[api_spec.audit.md](api_spec.audit.md)。

## 4. Admin 与运营面

| 主问题 ID | 级别 | 状态 | 问题 | 关联审计 ID |
|---|---:|---|---|---|
| WB-ADM-001 | P0 | closed | 删除 Web `/ops` 与 `/admin/**` bridge；Caddy 显式 404；Web 只接 edge，admin 只接 internal。 | CORE-02、SEC-02、ADMIN-01、FE-02、OPS-01、ASB-002 |
| WB-ADM-002 | P1 | closed | 生产浏览器静态 token 管理台已移除；当前 operator 入口为 SSH/受控内网 + admin token。 | ADMIN-02、FE-01、OPS-02 |

专项证据：
[admin_console_spec.audit.md](admin_console_spec.audit.md)、
[ops_and_deploy.audit.md](ops_and_deploy.audit.md)、
[FRONTEND_TECH_DESIGN.audit.md](FRONTEND_TECH_DESIGN.audit.md)。

## 5. Forge 与交付金线

| 主问题 ID | 级别 | 状态 | 问题 | 关联审计 ID |
|---|---:|---|---|---|
| WB-FORGE-001 | P1 | closed | MockDeepSeek 输出 canonical atom tag，success-path 单测使用生产等价 lint 开关；完整 E2E 已通过 Forge→技能包→下载。 | CORE-03 |
| WB-FORGE-002 | P1 | verification_gap | Mock provider 全链与真实 DeepSeek Pro 最小 completion 已通过。真实微信、BTCPay/BSC 商户轨仍缺凭证与发布证据。 | CORE-04 |
| WB-FORGE-003 | P1 | closed | 未实现 SSE 的占位 route 已移除；API、前端和 Spec 明确使用 polling，调用该路径为 404。 | ASB-003 |
| WB-FORGE-004 | P2 | open | worker pipeline 文档仍是旧的五节点简表，未反映 materials、clarify、confirm、decompose、reserve、lint、engrave 等当前节点。 | SCOPE-05 |

专项证据：
[CORE_FUNCTIONS.audit.md](CORE_FUNCTIONS.audit.md)、
[MICROSERVICE_BACKEND_SCOPE.audit.md](MICROSERVICE_BACKEND_SCOPE.audit.md)、
[implementation_spec.audit.md](implementation_spec.audit.md)。

## 6. API 与支付

| 主问题 ID | 级别 | 状态 | 问题 | 关联审计 ID |
|---|---:|---|---|---|
| WB-API-001 | P1 | closed | 已实现 `GET /internal/intents/{intent_id}`，要求 internal token，并限制为业务读取字段，不泄露 ops-only 字段。 | API-02、SCOPE-03 |
| WB-API-002 | P2 | open | 主 API 表已无法独立覆盖软删除、管理面和演进能力，完整路由索引的维护方式需要改为生成或分层引用。 | API-03、SCOPE-04 |

专项证据：
[api_spec.audit.md](api_spec.audit.md)、
[MICROSERVICE_BACKEND_SCOPE.audit.md](MICROSERVICE_BACKEND_SCOPE.audit.md)。

## 7. 事件与 Outbox

| 主问题 ID | 级别 | 状态 | 问题 | 关联审计 ID |
|---|---:|---|---|---|
| WB-EVT-001 | P1 | closed | relay 以 aggregate claim + 独立 worker 并行，不同 aggregate 不互相阻塞，组内仍有序。 | EVT-01 |
| WB-EVT-002 | P1 | closed | 同一失败行在原 worker 内按 1s→30s 指数退避，context 取消可中断。 | EVT-02 |
| WB-EVT-003 | P1 | closed | 每小时按批删除 7 天前 sent rows，单批 1000 并循环至空。 | EVT-03 |
| WB-EVT-004 | P2 | open | malformed outbox payload 只记录错误并阻塞 aggregate，没有进入 dead_events 或明确 operator 处置终点。 | EVT-04 |

专项证据：[event_wire_spec.audit.md](event_wire_spec.audit.md)。

## 8. 配置与启动就绪

| 主问题 ID | 级别 | 状态 | 问题 | 关联审计 ID |
|---|---:|---|---|---|
| WB-CFG-001 | P1 | closed | `.env.example`、配置参考和 Forge 规范已对齐代码默认；DeepSeek 成本改为按响应模型选择 2026-07-16 价卡。 | CFG-01～CFG-05、ASB-005 |
| WB-CFG-002 | P1 | closed | shared runtime、legacy startup 与 admin main 均尊重 `MIGRATE_ON_START=false`，并有测试。 | CFG-06 |
| WB-CFG-003 | P1 | closed | lint、atomic fire、retry、DAG、decomposition、attachment、clarify 开关均进入配置规范。 | CFG-07 |
| WB-CFG-004 | P1 | closed | prod account 缺完整 SMTP 时启动拒绝；dev/test 仍允许 LogMailer 降级。 | ASB-004 |

专项证据：
[config_reference.audit.md](config_reference.audit.md)、
[implementation_spec.audit.md](implementation_spec.audit.md)。

## 9. 数据库与迁移

| 主问题 ID | 级别 | 状态 | 问题 | 关联审计 ID |
|---|---:|---|---|---|
| WB-DATA-001 | P1 | closed | migration plan 增加当前可执行迁移索引，并声明 `backend/migrations/**` 为 schema 唯一执行事实，覆盖 admin 与各域增量。 | MIG-01～MIG-06 |
| WB-DATA-002 | P2 | open | 已 deferred 的 discovery_db 草案仍占据正式迁移计划较大篇幅。 | MIG-07 |

专项证据：[migration_plan.audit.md](migration_plan.audit.md)。

## 10. 运行拓扑与部署

| 主问题 ID | 级别 | 状态 | 问题 | 关联审计 ID |
|---|---:|---|---|---|
| WB-RUN-001 | P1 | closed | scope/config 明确 Go worker 无状态、不读取 DSN；恢复依赖 JetStream redelivery、控制面幂等回调与对象存储。 | SCOPE-01 |
| WB-RUN-002 | P2 | open | 拓扑文档没有稳定表达“六个核心服务 + forge-worker/admin/embedding 支撑单元”，部分网络表仍漏掉 Web→admin 桥接。 | ARCH-03、SCOPE-02、ADMIN-03 |
| WB-RUN-003 | P2 | open | 运维文档仍保留 Python worker 镜像、fixture、uv/pytest CI 作为当前运行描述，实际生产链已全部使用 Go。 | OPS-03、OPS-04 |

专项证据：
[MICROSERVICE_BACKEND_SCOPE.audit.md](MICROSERVICE_BACKEND_SCOPE.audit.md)、
[ops_and_deploy.audit.md](ops_and_deploy.audit.md)。

## 11. 架构总览文档

| 主问题 ID | 级别 | 状态 | 问题 | 关联审计 ID |
|---|---:|---|---|---|
| WB-ARCH-001 | P2 | open | ARCHITECTURE 仍残留 `platform/`、Gin/GORM、微信登录 IN、六服务和“下一步编码”等 v0.1 实现描述。 | ARCH-01、ARCH-02、ARCH-04、ARCH-05 |

专项证据：[ARCHITECTURE.audit.md](ARCHITECTURE.audit.md)。

## 12. 前端与国际化

| 主问题 ID | 级别 | 状态 | 问题 | 关联审计 ID |
|---|---:|---|---|---|
| WB-FE-001 | P2 | open | 商品服务端构建读取仍依赖 `NEXT_PUBLIC_API_BASE`，缺失时退回静态占位；生产读取边界未正式裁决。 | FE-03 |
| WB-FE-002 | P2 | open | 正式前端设计未覆盖 Arabic 默认、RTL、locale cookie 以及 SSR/CSR locale 一致性。 | FE-04 |
| WB-FE-003 | INFO | tracking | `ar/en` i18n 当前属于未提交工作树，不能据此声明已经合入或上线。 | ASB-006 |

专项证据：
[FRONTEND_TECH_DESIGN.audit.md](FRONTEND_TECH_DESIGN.audit.md)、
[implementation_spec.audit.md](implementation_spec.audit.md)。

## 13. 建议处理顺序

1. 在具备真实商户凭证的 staging 补 `WB-FORGE-002`：微信、BTCPay/BSC 与真实 DeepSeek 的发布证据。
2. 集中清理 P2 文档漂移。
3. 每次代码表面变化后运行 Implementation Spec loop 与负向边界测试。

## 14. 更新规则

1. 新问题先在对应专项 audit 落完整证据，再在本台账增加或合并主问题。
2. 同一底层问题不得因多个文档漂移重复计数；关联 ID 追加到原主问题。
3. 级别冲突时取最高级别。
4. 关闭问题时，先更新专项 audit，再把本台账状态改为 `closed`。
5. 代码运行表面发生变化时，同时更新 `docs/spec/` 并刷新源码指纹。
