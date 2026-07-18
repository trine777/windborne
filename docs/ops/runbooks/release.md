---
runbook: release
trigger: 站主发布指令，或 agent 收到「候选 tag 已通过 ci」上下文
authorization: auto（staging 金线闸全绿为准入；跳过 staging 闸 = confirm_required）
risk: medium
---

# 发布（ops_and_deploy §0.1 五步的脚本化）

载体：`scripts/release.sh <TAG>`（TAG 默认 `git rev-parse --short HEAD`）。

> **CI/CD 关系注记（2026-06-12）**：GitHub Actions `cd-deploy.yml`（手动 workflow_dispatch + Environment `production` 审批闸）即「SSH 到生产机跑本脚本」的触发器化——闸门单源在 release.sh，CD 不复制任何闸；GitHub 不可用时 SSH 手跑本 runbook 完全等价。回滚对应 `cd-rollback.yml` → `rollback.md`。CI（push/PR 自动）覆盖 make ci + web 测试 + compose validate + migrate dryrun，详见 ops_and_deploy §11。

> **2026-07-18 GCP Demo 修订**：GitHub 通过 OIDC/WIF 获取短期身份，再经
> IAP SSH 进入 GCP；公网 22 保持关闭。代码按完整 commit 同步到
> `/srv/windborne/releases/<commit>`，成功后才更新 `current`。Vultr 已弃用，
> 旧数据与旧主机均不参与发布或回滚。

## 两个按钮 + 版本控制（日常操作主入口）

地址：**https://github.com/trine777/windborne/actions**（按钮在左栏，须工作流文件已在 main）。

**版本模型**：Actions 的 `version` 只接受已经通过 PR 合入 `main` 的**完整 40 位 commit SHA**；镜像 tag = 该提交的 12 位短 SHA（不可变、可追溯）。工作流自身也必须从 `main` 触发，拒绝任意分支代码进入部署链。
**核心保证**：预发布按钮验证的那一版 sha，**就是**发布按钮晋级正式的那一版 sha —— 两按钮共用同一条 `release.sh` 带闸流水线。

| 动作 | 入口 | 填什么 | 效果 |
|---|---|---|---|
| **预发布** | Actions → **预发布 (pre-release)** | `version`（main 历史中的完整 40 位 SHA） | 构建该版本 → staging 跑 GL-1..5 金线，成功后自动拆 staging，**正式不动**（`release.sh --staging-only`）。勾 `teardown`=只拆 staging |
| **发布** | Actions → **发布 (release)** | `version` + `confirm=DEPLOY` | 同版本经 staging 金线闸 → set_tag（存上一版）→ rollout 正式 → verify |
| **回滚** | Actions → **cd-rollback** | `confirm=ROLLBACK`（留空 tag=退上一版） | 退回 `.env.image_tag.prev` 的版本 |
| **看版本** | 生产机 `make versions` | — | 正式/上一版(回滚目标)/预发布 各自 IMAGE_TAG + 正式实跑镜像 + git HEAD |

**典型流程**：
```bash
SHA=$(git rev-parse origin/main)            # 1. 取已合入 main 的完整 SHA
# 2. Actions → 预发布 (pre-release) → version=$SHA → 看金线全绿
# 3. Actions → 发布 (release) → version=$SHA + confirm=DEPLOY
# 4.（如异常）Actions → cd-rollback → confirm=ROLLBACK
```
GitHub 不可用时全部等价于生产机 SSH 手跑：预发布 `scripts/release.sh <sha> --staging-only`、发布 `scripts/release.sh <sha>`、回滚 `scripts/rollback.sh`。预发布环境用法详见 `staging.md`。

## Preconditions（脚本内置，列出供 agent 预判）

| 检查 | 命令 | 通过判据 |
|---|---|---|
| 工作树干净 | `git -C /Users/trine/windborne status --porcelain` | 输出为空（脏树发布 = tag 与代码不对应；可 `--allow-dirty` 显式越过，记录原因） |
| `.env` 存在且有 IMAGE_TAG 行 | `grep -q '^IMAGE_TAG=' .env` | exit 0 |
| 生产栈在跑 | `docker compose --env-file .env -f deploy/docker-compose.yml ps --status running -q` | 输出非空（首次部署用 `--first-deploy` 越过） |
| ci 绿 | release.sh 步骤 1 内置 `make ci` | exit 0 |
| secret 文件权限正确 | `test "$(stat -c '%a %U:%G' /home/ops/windborne/.env)" = "600 ops:ops"` | exit 0；若非生产机路径，先切到 production_launch §2 修正 |
| 真实 secret 未入仓 | `git status --porcelain -- .env .env.example && git diff -- .env.example` | `.env` 不应被 Git 跟踪；`.env.example` 只允许键名/空值/注释，不得有真实 token/key/私钥 |
| 发布前凭证清单复核 | `grep -nE '^(WECHATPAY_|BTCPAY_|SMTP_|DISCORD_WEBHOOK_URL|BSC_)' .env \| sed 's/=.*/=<redacted>/'` | 只做 presence 复核，不把值复制到日志/issue/PR；未取得的通道保持休眠，不填假值 |

**secret 闸（硬规则）**：发布只移动代码和镜像 tag，不把真实 secret 写入 Git、`.env.example`、PR 描述、GitHub workflow 日志或数据库普通表。若 `git diff` 中出现真实 `WECHATPAY_*`、`BTCPAY_*`、`SMTP_PASS`、`DISCORD_WEBHOOK_URL`、`BSC_*` 地址私钥/密钥材料，立即停止发布，先移回生产机 `/home/ops/windborne/.env` 并重跑 secret scan。

当前 CD 不负责把 `ENV` 强切到 `prod`；支付、邮件、告警、BSC 等通道按 production_launch §2.1 在凭证齐备后逐个启用。

## Steps（release.sh 内部序，OPS_STEP 名一致）

1. `ci` — `make ci`；FAIL → 终止（exit 1），无副作用。
2. `build` — `make release TAG=<tag>`；FAIL → 终止，无副作用。
3. `staging_gate` — 滚 staging + `scripts/staging_goldline.sh`（GL-1..5）；FAIL → 终止（候选 tag 不准入生产）。
   仅当显式 `--skip-staging` 时跳过（输出 `OPS_STEP staging_gate SKIP`），此时整次发布按 confirm_required 处理。
   所有退出路径（全绿、失败、取消）均自动 `staging_cleanup`，避免同机资源挤压。**`--staging-only`（预发布按钮）随后停止**：不执行 4-6 步，正式分毫未动。
4. `set_tag` — `.env` 的 IMAGE_TAG 写为 `<tag>`，旧值存 `.env.image_tag.prev`（回滚读这里）。
5. `rollout` — `docker compose up -d`（逐容器滚动替换，单服务停机窗秒级）。
6. `verify` — 应用、web、Postgres、NATS、MinIO 逐服务最多轮询 120s；再通过 origin TLS 实请求 `/` 与固定种子商品读取（覆盖 gateway → commerce → PostgreSQL）。可观测组件异常记 WARN 并升级，不触发健康应用的回滚循环。
   FAIL → **立即按 `rollback.md` 执行**（回 `.env.image_tag.prev` 的 tag）。

## Verify

- `scripts/ops_context.sh` 输出中 `image_tag == <tag>`、`unhealthy == []`、`alerts_firing` 无新增 page。
- 发布后 30min 内 A1（http_5xx_rate）未触发。

## Rollback / Cancel

`scripts/rollback.sh`（无参 = 自动回 `.env.image_tag.prev`）。若新版含 contract 迁移且需退 schema：先确认 §4 冷备存在，再 `make migrate-<svc> DIRECTION=down N=1`——此步 confirm_required。

## Escalate

- verify 失败且 rollback 后仍有 unhealthy → 升级站主，附 `ops_context.sh` JSON + 受影响服务 `docker compose logs --tail 100 <svc>`。
- staging_gate 连续 2 个候选 tag 同一 GL 项红 → 升级（疑似环境性问题而非代码问题）。
