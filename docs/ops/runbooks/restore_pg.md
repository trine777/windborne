---
runbook: restore_pg
trigger: 数据损坏/误删；月度恢复演练 cron（staging project 上执行）
authorization: confirm_required（生产）；staging 演练 auto
risk: high
---

# 单库恢复（ops_and_deploy §4.2 的脚本化）

载体：`scripts/restore_pg.sh <db> <dump.gz> --yes [--project <name>]`
（无 `--yes` 一律 exit 2 不执行——破坏性双闸；`--project windborne-staging` 即演练形态。）

## Preconditions（脚本内置）

| 检查 | 判据 |
|---|---|
| `<db>` ∈ 7 库闭集 | account_db/commerce_db/payment_db/entitlement_db/forge_db/forge_worker_db/admin_db |
| dump 文件完整 | `gunzip -t <dump.gz>` exit 0 |
| postgres 容器健康 | compose ps 该 project 的 postgres 为 running |
| （生产）当日冷备已存在 | 恢复前脚本自动先做一份当前态 pg_dump（`backups/<db>_prerestore_<ts>.dump.gz`），失败即终止——保证误恢复可逆 |
| secret 文件独立存在 | `test "$(stat -c '%a %U:%G' /home/ops/windborne/.env)" = "600 ops:ops"` | DB dump 不包含 `.env`；恢复前确认生产 secret 仍由 `/home/ops/windborne/.env` 人工维护 |

## Steps（脚本内部序）

1. `prerestore_backup` — 当前态冷备（见上）。
2. `stop_apps` — 只停依赖该库的应用容器（postgres 不停）：

| db | 停的服务 |
|---|---|
| account_db | account |
| commerce_db | commerce |
| payment_db | payment |
| entitlement_db | entitlement |
| forge_db | nailforge-control, forge-worker |
| forge_worker_db | forge-worker |
| admin_db | admin |

3. `drop_create` — `dropdb` + `createdb`（owner windborne）。
4. `restore` — `gunzip -c <dump> | pg_restore -U windborne -d <db>`。
5. `start_apps` — 起服务（启动序自动 migrate up 对齐 schema，ops §2.1）。
6. `verify` — 服务 healthz 绿。

**secret 恢复纪律**：本剧本只恢复 Postgres 数据，不恢复 `.env`。`WECHATPAY_*`、`BTCPAY_*`、`SMTP_*`、`DISCORD_WEBHOOK_URL`、`BSC_*` 等凭证不得进入 dump 或 `prerestore` artifact；若重建新宿主，先按 `production_launch.md` §2 人工回填 `/home/ops/windborne/.env`，再启动服务。

## Verify（脚本外，按库追加——agent 必做）

- account_db：账本不变量——`ledger_invariant_violations` 指标为 0（或 SQL: wallets.balance == Σcredit_ledger.delta）。
- payment_db：恢复后必跑一轮人工对账提示（poller 自动追 24h 内在途单；更早迟到单走 payment_integration_spec §6 人工面）——**升级站主告知**。
- forge_db：`/internal/materials/search` 抽查一条返回非空。

## Rollback / Cancel

误恢复 → 用步骤 1 的 `prerestore` dump 再跑一次本剧本（X4 配对内置）。

## Escalate

- 步骤 4 pg_restore 非零 → 不要重试不同 dump，升级站主（dump 可能系统性损坏，需翻更早备份）。
- 生产 payment_db/account_db 恢复 → 无论成败必报站主（金额域）。

## 月度演练（agent cron 形态）

在 staging project 上：取最新生产 dump → `restore_pg.sh <db> <dump> --yes --project windborne-staging` → Verify 全过 → 报告 RTO 实测值。FAIL = RTO 承诺失效，page 级升级。
