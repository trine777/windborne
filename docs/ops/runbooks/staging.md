# Runbook · 预发布(staging)环境

与正式**同机、完全隔离**的预发布环境:测全部产品功能而不碰正式数据/真钱。
隔离靠 compose 项目名 `-p windborne-staging`(独立卷/网/容器)+ 独立 `.env.staging` 密钥
+ 端口错开(边缘 8080/8443、Grafana 3002)。运维纪律:**用完即 down**(守 4C8G 内存)。

## 三种用法(任选)

### A. GitHub 按钮(推荐,抗上下文遗忘)—— 一条版本两道闸
- **预发布按钮**:Actions → **预发布 (pre-release)** → 填 `version`(tag/分支/sha)→ Run。
  在隔离 staging 上构建该版本 + 跑金线,**正式不动**(`release.sh --staging-only`)。
  勾 `teardown` = 只拆 staging(用完即 down)。
- **发布按钮**:Actions → **发布 (release)** → 填 `version`(建议=预发布已验的同一版)+
  `confirm=DEPLOY` → Run。同版本经 staging 金线闸晋级正式。
- **回滚**:Actions → **cd-rollback** → `confirm=ROLLBACK`(留空 tag=退上一版)。
- **看版本**:正式机 `make versions`(正式/上一版/预发布各跑什么 tag)。

### B. 正式机命令行
```bash
cd /home/ops/windborne
cp .env.staging.example .env.staging   # 首次:填隔离密钥 + DEEPSEEK_KEYS(GL-2 锻造要)
make staging-up          # 起隔离栈(= staging-config 校验 + compose up -d)
make staging-goldline    # GL-1..5 真实边缘冒烟
make staging-logs SVC=account   # 看某服务日志(ENV=dev 的邮箱验证码在这)
make staging-down        # 用完即 down(留卷);make staging-nuke 连卷清
make staging-ps          # 状态
```

### C. 发布时自动
`scripts/release.sh` 第 3 步金线闸自动起本环境验候选版本,绿了才滚到正式
(`make staging-up` 等价被内嵌)。

## 验收网址:staging.windborneos.com

给预发布一个稳定 URL 做验收。staging 边缘在 Vultr **同机 :8080/:8443**(与正式 :80/:443 错开)。

1. **Cloudflare DNS**(windborneos.com 区 → DNS → 加记录)
   `staging` A(IPv6-only 机用 AAAA)→ Vultr 正式机 IP → **橙云(代理)**。
2. **Cloudflare Origin Rule**(把代理回源端口指到 8443)
   Rules → Origin Rules → Create:When Hostname = `staging.windborneos.com` → Then Rewrite to
   **Destination Port = 8443**。SSL/TLS 模式用 **Full**(staging Caddy 在 8443 跑 HTTPS;
   **别用 Flexible** —— 会和 Caddy 的 HTTP→HTTPS 跳转打成回环)。
3. **`.env.staging`**(生产机,模板已是这些值)
   ```
   PUBLIC_BASE_URL=https://staging.windborneos.com
   PUBLIC_HOST=staging.windborneos.com
   STAGING_BASE_URL=https://staging.windborneos.com
   ```
   改完 `make staging-down && make staging-up` 生效。
4. **验收**:浏览器开 **https://staging.windborneos.com**(Cloudflare 出证、绿锁)+ `make staging-goldline`(GL 打 STAGING_BASE_URL)。

> TLS 唯一需在机上确认一次的点:Full(非 strict)下 Cloudflare 接受源站自签即可;若 8443 握手报错,
> 用 **Cloudflare Origin Certificate**(SSL/TLS → Origin Server → 建 `*.windborneos.com` 证书)挂进 staging Caddy,
> 或内部验收临时灰云直连 `https://staging.windborneos.com:8443`(点过证书告警即可)。

## .env.staging 必填键(其余可空)
- `INTERNAL_TOKEN` / `ACCOUNT_JWT_PRIVATE_KEY` / `GATEWAY_JWT_PUBLIC_KEYS`(`go run ./cmd/genkeys`)
  / `POSTGRES_PASSWORD` / `ADMIN_TOKEN` —— **务必与正式不同**。
- `DEEPSEEK_KEYS` —— 跑 GL-2/GL-3 真实锻造要;留空则只跑 GL-4/GL-5。
- 支付轨默认空(ENV=dev 可起栈);测 web3 才填 BSC **测试网**。
- 金线参数:`STAGING_BASE_URL`、`GL_SKIP=GL-1,GL-3`(默认跳过需真钱的两轨)。

## 隔离铁律(验证过)
- `-p windborne-staging` → 卷 `windborne-staging_*`,与正式 `windborne_*` 零共享。
- `compose.staging.yml` 用 `env_file: !override ../.env.staging` —— staging **不读**正式 `.env`。
- 实证:11 容器 healthy + gateway `/healthz` 绿 + 独立卷/网。

## 相关
- 起栈定义:`deploy/compose.staging.yml` · 靶子:`Makefile staging-*` · 平台按钮:`.github/workflows/staging.yml`
- 金线脚本:`scripts/staging_goldline.sh`(GL-1..5)
- 模板:`.env.staging.example` · 发布主流程:`release.md` · 迁 Coolify:`../../deploy/coolify/`
