# migration_plan.md 实现对照

源文档：`docs/eng_spec/migration_plan.md`

结论：`部分一致`。初始核心表大体一致，但计划已落后于实际版本化迁移，不能独立重建当前 schema。

## 一致项

- account、commerce、payment、entitlement、forge 的 0001 核心表结构大体与文档一致。
- database-per-service、无跨库 FK、outbox 与幂等约束原则一致。
- 核心 migration 均有 up/down 文件。

## 漂移项

| ID | 优先级 | 缺失或漂移 | 实际迁移 | 状态 |
|---|---:|---|---|---|
| MIG-01 | P1 | 没有 `admin_db` 章节 | `admin/0001_admin_core` 创建 feedback、idempotency_keys | 开放 |
| MIG-02 | P1 | account 章节缺 email verification 与 dead_events | `account/0002_email_verification`，0001 含 dead_events | 开放 |
| MIG-03 | P1 | entitlement 缺 asset_details、removed_at、live index 与 dead_events | `entitlement/0002`、`0003` 及 0001 | 开放 |
| MIG-04 | P1 | commerce 缺 paid_at、fulfilled_at、intent_id | `commerce/0002_order_lifecycle` | 开放 |
| MIG-05 | P1 | payment 缺 ops 列与 `usdt_bsc` provider | `payment/0002_intent_ops`、`0003_bsc_rail` | 开放 |
| MIG-06 | P1 | forge 仅部分以补充说明登记，缺少当前完整 schema | 实际已有 `0002` 至 `0010`，含 billing、材料治理、review、lint、附件、澄清、分解计费和软删除 | 开放 |
| MIG-07 | P2 | P2 discovery 草案占据正式迁移计划较大篇幅 | v0.2 不创建 discovery_db | 开放 |

## 建议

- 不再复制全量 SQL 到 migration_plan；改为“迁移目录索引 + 不变量 + 版本摘要”。
- 当前 schema 的唯一执行真相设为 `backend/migrations/**`。
- CI 增加迁移目录与计划版本索引一致性检查。
