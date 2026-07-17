# migration_plan.md 实现对照

源文档：`docs/eng_spec/migration_plan.md`

结论：`部分一致`。P1 版本索引缺口已关闭；P2 discovery 草案治理仍待后续。

## 一致项

- account、commerce、payment、entitlement、forge 的 0001 核心表结构大体与文档一致。
- database-per-service、无跨库 FK、outbox 与幂等约束原则一致。
- 核心 migration 均有 up/down 文件。

## 漂移项

| ID | 优先级 | 缺失或漂移 | 实际迁移 | 状态 |
|---|---:|---|---|---|
| MIG-01 | P1 | admin 索引 | 已加入当前迁移索引 | 已修复 |
| MIG-02 | P1 | account 增量索引 | 已加入当前迁移索引 | 已修复 |
| MIG-03 | P1 | entitlement 增量索引 | 已加入当前迁移索引 | 已修复 |
| MIG-04 | P1 | commerce 增量索引 | 已加入当前迁移索引 | 已修复 |
| MIG-05 | P1 | payment 增量索引 | 已加入当前迁移索引 | 已修复 |
| MIG-06 | P1 | forge 0002-0010 | 已加入当前迁移索引 | 已修复 |
| MIG-07 | P2 | P2 discovery 草案占据正式迁移计划较大篇幅 | v0.2 不创建 discovery_db | 开放 |

当前 schema 的唯一执行真相已明确为 `backend/migrations/**`；migration plan 只维护索引、不变量与历史设计说明。
