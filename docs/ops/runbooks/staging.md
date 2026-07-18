# Runbook · 预发布(staging)环境

与正式**同机、完全隔离**的预发布环境:测全部产品功能而不碰正式数据/真钱。
隔离靠 compose 项目名 `-p windborne-staging`(独立卷/网/容器)+ 独立 `.env.staging` 密钥
+ 端口错开(边缘 8080/8443、Grafana 3002)。运维纪律:**用完即 down**(守 4C8G 内存)。

## 三种用法(任选)

### A. GitHub 按钮(推荐,抗上下文遗忘)—— 一条版本两道闸
- **预发布按钮**:Actions → **预发布 (pre-release)** → 填 `version`（已通过 PR 合入 `main` 的完整 40 位 commit SHA）→ Run。
  在隔离 staging 上构建该版本 + 跑金线,**正式不动**(`release.sh --staging-only`)。
  全绿、失败或取消都会自动拆 staging，避免与同机生产争抢资源。勾 `teardown` = 只拆现有 staging，此时 `version` 可留空。
- **发布按钮**:Actions → **发布 (release)** → 填 `version`(建议=预发布已验的同一版)+
  `confirm=DEPLOY` → Run。同版本经 staging 金线闸晋级正式。
- **回滚**:Actions → **cd-rollback** → `confirm=ROLLBACK`(留空 tag=退上一版)。
- **看版本**:正式机 `make versions`(正式/上一版/预发布各跑什么 tag)。

### B. 正式机命令行
```bash
cd /srv/windborne/current
# 首次在 /srv/windborne/shared/.env.staging 填隔离密钥，workflow 已建立只读路径入口
ops-agent/bin/ops staging-env-check
make staging-up          # 起隔离栈(= staging-config 校验 + compose up -d)
make staging-goldline    # GL-1..5 真实边缘冒烟
make staging-logs SVC=account   # 看某服务日志(ENV=dev 的邮箱验证码在这)
make staging-down        # 用完即 down(留卷);make staging-nuke 连卷清
make staging-ps          # 状态
```

### C. 发布时自动
`scripts/release.sh` 第 3 步金线闸自动起本环境验候选版本,绿了才滚到正式
(`make staging-up` 等价被内嵌)。

## .env.staging 发布必填键
- `INTERNAL_TOKEN` / `ACCOUNT_JWT_PRIVATE_KEY` / `GATEWAY_JWT_PUBLIC_KEYS`(`go run ./cmd/genkeys`)
  / `POSTGRES_PASSWORD` / `ADMIN_TOKEN` —— **务必与正式不同**。
- `DEEPSEEK_KEYS` —— 必须是真实 API；为空直接拒绝预发布。
- 官方 `WECHATPAY_*` 七键 —— 微信没有 testnet，必须是真实 API 配置；金线可用 `GL_SKIP` 跳过实际扣款，但不能用 mock 或测试价格覆盖。
- 公网 staging DNS 尚未切入时，可将 `PUBLIC_BASE_URL/STAGING_BASE_URL` 设为
  `http://localhost:8080`、`MINIO_PUBLIC_ENDPOINT` 设为
  `http://storage.localhost:8080`，并令 Caddy 的 `PUBLIC_HOST/STORAGE_HOST`
  分别为 `http://localhost` / `http://storage.localhost`。契约只允许这组
  明确的回环 HTTP；任意外部明文 HTTP 仍会被拒绝。生产始终强制 HTTPS。
- 金线参数:`STAGING_BASE_URL`、`GL_SKIP=GL-1,GL-3`(默认跳过需真钱的两轨)。

## 隔离铁律(验证过)
- `-p windborne-staging` → 卷 `windborne-staging_*`,与正式 `windborne_*` 零共享。
- 启动命令用 `--env-file .env.staging` 提供插值，基础 Compose 再按服务白名单映射；staging **不读**正式 `.env`，也不会把整份 staging 密钥注入每个容器。
- 实证:11 容器 healthy + gateway `/healthz` 绿 + 独立卷/网。

## 相关
- 起栈定义:`deploy/compose.staging.yml` · 靶子:`Makefile staging-*` · 平台按钮:`.github/workflows/staging.yml`
- 金线脚本:`scripts/staging_goldline.sh`(GL-1..5)
- 模板:`.env.staging.example` · 发布主流程:`release.md` · 迁 Coolify:`../../deploy/coolify/`
