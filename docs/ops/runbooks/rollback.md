---
runbook: rollback
trigger: release verify 失败；或发布后 page 告警（A1/A12/A23 等）归因新版本
authorization: auto（回 .env.image_tag.prev 或显式已知好 tag）；含 migrate down 时 confirm_required
risk: medium
---

# 回滚（ops_and_deploy §0.1 步骤 5 的脚本化 · 时限目标 ≤15min）

载体：`scripts/rollback.sh [TAG]`（无参 = 读 `.env.image_tag.prev`）。

## Preconditions

| 检查 | 命令 | 通过判据 |
|---|---|---|
| 目标 tag 合法且全套镜像存在 | `scripts/rollback.sh <7–40 位小写 SHA>` | web 与全部应用镜像逐一存在；任一缺失即 exit 2，修改 `.env` 前拒跑 |
| 回滚来源明确 | 无参时 `.env.image_tag.prev` 存在且非空 | 文件存在（否则必须显式给 TAG） |

## Steps

1. `set_tag` — IMAGE_TAG 写回 `<tag>`（当前值先存 `.env.image_tag.prev`，支持回滚的回滚）。
2. `rollout` — `docker compose up -d`。
3. `verify` — 应用、web、核心依赖逐服务最多轮询 120s，再通过 origin TLS 实请求 Web 与 API；可观测组件异常仅记 WARN/升级，避免回滚循环。

## Verify

- `ops_context.sh`：`image_tag == <tag>`、`unhealthy == []`。
- 触发回滚的那条告警在 15min 内转 resolved（Alertmanager API 查询，见 alert_dispatch.md 头部）。

## Rollback / Cancel

回滚本身的取消 = 再跑一次 release.sh（X4 配对）。

## migrate down（仅当新版含 contract 迁移且 schema 必须退）

**confirm_required**。顺序固定：
1. 确认冷备存在：`ls backups/<db>_$(date +%Y%m%d)*.dump.gz`（不存在先 `scripts/backup_pg.sh`）；
2. `make migrate-<svc> DIRECTION=down N=1`；
3. 再跑 rollback.sh 步骤序。

## Escalate

- 回滚后 verify 仍 FAIL → 升级站主（疑似非版本问题：数据/依赖/宿主），附 ops_context JSON + logs。
- 告警未随回滚 resolved → 按 alert_dispatch.md 该告警行继续处置。
