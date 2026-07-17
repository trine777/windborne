# Windborne 文档导航与治理规则

本文是项目文档的统一入口。文档状态分为四类：

- **现行规范**：描述目标行为和对外契约，变更实现时必须同步。
- **实现审计**：记录现行规范与代码、迁移、部署配置之间的漂移。
- **运行证据**：联调、实验、压测、任务和开发日志，只证明某次执行，不定义长期契约。
- **历史归档**：已废弃、已闭环或被后续规范接管的中间文档，不得作为新实现依据。

## 1. 当前事实入口

### 产品与范围

- [ARCHITECTURE.md](ARCHITECTURE.md)：宏观范围、服务边界和核心抽象。
- [BUSINESS_LOGIC.md](BUSINESS_LOGIC.md)：商业模式与产品边界。
- [PRICING_AND_BILLING.md](PRICING_AND_BILLING.md)：价格、credits、折扣和支付计算。
- [OPEN_ISSUES.md](OPEN_ISSUES.md)：当前未决事项唯一活台账。

### 后端契约

- [MICROSERVICE_BACKEND_SCOPE.md](MICROSERVICE_BACKEND_SCOPE.md)：后端实现范围与验收入口。
- [SECURITY_DESIGN.md](SECURITY_DESIGN.md)：认证、内部信道和凭据边界。
- [spec/](spec/)：由代码、迁移与部署文件反向抽取的当前实现实态。
- [实现问题台账](audits/architecture_consistency/ISSUES_BY_MODULE.md)：按模块、P0/P1/P2 去重归类的开放问题。
- [eng_spec/api_spec.md](eng_spec/api_spec.md)：HTTP API 契约。
- [eng_spec/migration_plan.md](eng_spec/migration_plan.md)：数据库设计意图；实际重建以 `backend/migrations/` 为准。
- [eng_spec/event_wire_spec.md](eng_spec/event_wire_spec.md)：事件、JetStream 和 outbox 契约。
- [eng_spec/config_reference.md](eng_spec/config_reference.md)：配置意图；实际默认值以 `backend/internal/shared/config` 为准。
- [eng_spec/ops_and_deploy.md](eng_spec/ops_and_deploy.md)：部署与运维规格。
- [services/](services/)：各服务详细设计。

### Forge、前端与运维

- [FORGE_DOMAIN_RESOLUTION.md](FORGE_DOMAIN_RESOLUTION.md)：Forge 关键决策记录。
- [eng_spec/forge_order_loop_spec.md](eng_spec/forge_order_loop_spec.md)：Forge 当前订单与执行循环。
- [forge/](forge/)：Forge 质量、原子 DAG 与专项设计。
- [frontend/](frontend/)：前端技术、交互、UX 与验收规格。
- [ops/runbooks/](ops/runbooks/)：可执行运维剧本。

## 2. 运行事实与设计意图冲突时

按用途区分，不使用一条混合权威链：

1. **判断线上现在如何运行**：代码、`backend/migrations/`、`deploy/`、运行配置。
2. **快速阅读代码实态**：查 [spec/](spec/)；其源码指纹不通过时必须回到代码核验。
3. **判断系统应该如何运行**：本页列出的现行规范。
4. **发现两者不一致**：查
   [audits/architecture_consistency/](audits/architecture_consistency/)，修复后更新对应审计。
5. **历史原因与决策过程**：查 [archive/](archive/)；历史材料不得覆盖当前代码或现行规范。

## 3. 证据区

以下目录默认不具有规范效力：

- `development/`：阶段开发记录。
- `tasks/`：任务说明和工作清单。
- `integration/`：联调与生产验证证据。
- `experiments/`：实验设计、输出和判定。
- `ops/load_test_*`：压测程序与结果。

证据文件必须带日期；新一轮执行新建目录，不覆盖旧证据。

## 4. 历史语义区

- [ddd/](ddd/)：v1-v4 DDD 设计演进和历史端口快照。只用于理解领域语义。
- [diagrams/](diagrams/)：2026-06 设计图束及其原始源文件。当前运行拓扑优先看 `deploy/` 和服务级图。
- [archive/](archive/)：已经移出的顶层中间文档、闭环审计和过程日志。

## 5. 维护规则

1. 新规范必须进入上述现行目录，不能写入 `archive/`、`integration/` 或 `experiments/`。
2. 规范被替代时，先更新所有现行引用，再移动到 `archive/<类别>/`。
3. 归档文件顶部必须标明归档状态、日期和替代入口。
4. 新的实现漂移写入 `audits/architecture_consistency/`，不再扩写旧 `REVIEW_GAPS`。
5. 根目录 `docs/` 只保留跨域现行入口；过程记录使用带日期的子目录。
6. 删除历史材料前必须确认其已被 Git 保存；默认选择归档，不直接删除。
7. 改动运行表面后执行 `./scripts/implementation_spec_loop.sh check`；更新 `spec/` 与漂移审计后才能刷新指纹。
