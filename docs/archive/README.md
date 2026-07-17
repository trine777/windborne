# 历史文档归档

本目录保存被现行规范接管的设计中间稿、闭环审计、图审计和实现过程日志。

归档内容具有以下共同约束：

- 不作为代码生成、接口实现、数据库迁移或生产运维依据。
- 文件内的相对链接和行号可能保持原始快照形态，不保证持续维护。
- 需要恢复历史决策时，应先阅读文件顶部的归档说明，再回到
  [文档总入口](../README.md) 查找现行替代物。

## 目录

| 目录 | 内容 |
|---|---|
| `design/` | v0.1 技术方案、五域合成稿和旧 Context Map |
| `audits/` | 2026-06 已闭环的缺口与跨层一致性审计 |
| `diagrams/` | 旧图束的缺口、渲染与 fidelity 审计 |
| `worklogs/` | 实现过程和阶段性工程日志 |

## 本轮归档映射

| 原路径 | 归档路径 | 当前替代入口 |
|---|---|---|
| `docs/ENGINEERING_LOGIC.md` | `design/ENGINEERING_LOGIC.v0.1.md` | `ARCHITECTURE.md`、`MICROSERVICE_BACKEND_SCOPE.md` |
| `docs/TECH_DESIGN.md` | `design/TECH_DESIGN.v0.1.md` | `eng_spec/`、`services/`、代码 |
| `docs/SYSTEM_DESIGN.md` | `design/SYSTEM_DESIGN.five-domain-synthesis.md` | Forge/前端/运维各现行规格 |
| `docs/context_map.md` | `design/context_map.2026-06-09.md` | `MICROSERVICE_BACKEND_SCOPE.md`、`event_wire_spec.md` |
| `docs/REVIEW_GAPS.md` | `audits/REVIEW_GAPS.2026-06-10.md` | `OPEN_ISSUES.md`、`audits/architecture_consistency/` |
| `docs/services/_CONSISTENCY_AUDIT.md` | `audits/cross-spec-consistency.2026-06-09.md` | `audits/architecture_consistency/` |
| `docs/backend_implementation_sop.md` | `worklogs/backend_implementation_sop.2026-06.md` | 代码、测试与 runbooks |
| `docs/diagrams/*audit*` | `diagrams/` | 服务级图、`deploy/` 和当前审计 |
