# deploy/fly/ · 状态：已归档（T2 水平扩展预案，未验证半成品）

> 处置裁决：2026-06-12 站主部署形态裁决 = 单机 compose 起步（T0）+ 分级预案，
> 见 `docs/ops/capacity_assessment.md` §3/§4 与 OPEN_ISSUES §7.15。
> 本目录与 `scripts/fly_{deploy,migrate,smoke}.sh` 系此前一次中止任务的遗留，
> **按 T2 预案归档入仓，不删除、不维护、不在 v0.2 启用**。

## 当前完成度（诚实登记）

- `edge/`（Caddy 边缘 Dockerfile + Caddyfile）+ `services/{account,gateway}/fly.toml`——
  10 个应用中只有 2 个有配置，**从未部署验证过**。
- 脚本引用的 `services/web` 等 fly.toml 不存在；密钥分发（S7 形态）、staging 形态、
  备份链在 Fly 上均未重新设计。

## 启用条件（何时才值得捡起来）

仅当 capacity_assessment §3 T2 触发画像成立时——T1 垂直扩容 + 异源 key 扩池后仍顶线
（≈数千日活），或宿主单点不可接受（高可用诉求）。届时 Fly 只是无状态 Go 服务层的
候选载体之一（与多机 compose+LB / k8s 平行评估），有状态层另走托管
（Postgres→Neon/Supabase/RDS，MinIO→R2/S3，NATS→3 节点集群）。

启用前必须先清的债（OPEN_ISSUES 在册）：

1. outbox relay 多实例 → pg advisory lock 监听器（OPEN_ISSUES §4 P1）；
2. 密钥分发重做（.env 单文件形态不适配多 app）；
3. 补齐其余 8 个服务的 fly.toml + 全链验证（当前 0 次成功部署记录）。
