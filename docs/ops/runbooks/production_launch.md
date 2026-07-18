---
runbook: production_launch
trigger: 站主上线指令（一次性；重建生产宿主时复用）
authorization: confirm_required   # 涉及生产密钥与 DNS，全程站主在场
risk: high
---

# 生产上线（全新生产机：拿到裸机 SSH → 全栈拉起 → 金线验证）

> **2026-07-18 现行裁决**：Vultr 已弃用；当前上线目标为 Google Compute
> Engine `trine-383507/asia-northeast1-b/instance-20260716-093847`，环境性质为
> greenfield Demo。旧 Vultr 的 PostgreSQL、MinIO、用户、订单与运行态材料数据
> 全部放弃，不恢复、不迁移，也不作为回滚源。本文后部 2026-06 的 Vultr 执行
> 注记只保留为历史审计证据。

> 形态依据：`docs/ops/capacity_assessment.md` §3 T0 + §4 宿主选型（推荐 8C16G 境外亚太 VPS + Cloudflare 入口，站主已认可 CF）。
> **角色界定**：本机 macOS 是开发机（dev/E2E），生产宿主是独立新机器——本文从拿到生产机 root SSH 那一刻开始。
> 复用件：`scripts/release.sh --first-deploy`（构建→staging 闸→拉起→healthz）、`scripts/staging_goldline.sh`（GL-1..5）、`deploy/compose.prod.yml`（资源限额+pg 调优，scripts/Makefile 已自动叠加）。
> 例行发布走 `release.md`；本文是一次性顺序 checklist。

## §0 Preconditions（开工前资产清单）

| 检查 | 判据 |
|---|---|
| 生产宿主已购 | 规格 ≥ capacity_assessment §4.1（最低 4C8G/100G NVMe，推荐 8C16G/160G）；root SSH 可登录；出向可达 api.deepseek.com 与 huggingface.co |
| 域名 + Cloudflare 账号 | 域名 NS 已指向 Cloudflare |
| DeepSeek key 池 | **≥2 把异源（不同账号）key**（OPEN_ISSUES §7.11；单 key 可上线但容量减半且无故障转移） |
| SMTP 凭据 | 发信测试通过（注册邮箱验证 + 找回共同依赖；未配置时注册验证码 start 返回 `503 EmailUnavailable`，开门营业 P0，SECURITY_DESIGN S11.2/S11.3） |
| 微信支付官方凭证（CNY 轨首选，2026-06-13 接入） | 商户平台七件套齐备（获取清单见 §2 注）：`WECHATPAY_MCHID` / `WECHATPAY_APPID`（已绑定商户号）/ `WECHATPAY_MCH_SERIAL` + `WECHATPAY_MCH_PRIVATE_KEY`（商户 API 证书）/ `WECHATPAY_APIV3_KEY` / `WECHATPAY_WXPUB_KEY` + `WECHATPAY_WXPUB_KEY_ID`（微信支付公钥）；Native 支付产品权限已开通 |
| ↳ 历史兜底：V免签 | 不作为当前上线前置；仅在站主明确要求恢复灰色兜底轨时，才另行准备 `VMQ_BASE_URL/VMQ_KEY` 并按 WAF 回调豁免风险复核 |
| BTCPay 实例 | 独立 VPS 上可访问，store/API key/webhook secret 已取得 |
|   ↳ 执行注记 2026-06-12 | **已部署（IPv6-only 实例）**：初报 `100.68.97.243` 系 Vultr v6-only 机的 CGNAT 内网 v4，实际经 IPv6 `2401:c080:1400:1386:5400:06ff:fe3e:5c13` 直连部署完成（windborne-btcpay，Ubuntu 26.04，52G 盘）。BTCPay mainnet 修剪节点（prune 25GB）+ BTC only 全容器已起，链同步进行中。**残留站主操作**：① Cloudflare AAAA `btcpay` → 上述 v6 地址 + **橙云**（v6-only 源站必须套 CF 否则 v4 访客/回调不可达——推翻早前灰云预案）；② Web UI 建 store/API key/webhook（secret 已预生成在小机 `/home/ops/btcpay-webhook-secret`）；③ 主机 .env 落 `BTCPAY_URL/STORE_ID/API_KEY/WEBHOOK_SECRET` 四键。详见 OPEN_ISSUES §7.16 |
| USDT-BSC 地址池（**可选轨**，2026-06-13 多链增补） | 不配则 BSC 轨不开（TRON 轨不受影响）。启用步骤：① 站主自备钱包（MetaMask/硬件钱包均可）生成 **2-3 个专用收款地址**（私钥自持，payment 永不碰键；地址数 = 并发 in-flight BSC 订单上限，单用户站 2-3 个够用）；② `.env` 落 `BSC_USDT_ADDRESSES=<地址1>,<地址2>,…` + `BSC_RPC_URL=https://bsc-dataseed.binance.org`（公共 RPC 即可，只读；不稳可换 dataseed1-4 或自配节点）；③ 重启 payment，日志见 `usdt bsc rail enabled` 即生效；④ 收款后资金归集（转热钱包/冷存）随时手动做，不影响对账。验证：下单选 USDT-BSC → 收银台出池地址 + 钱包直付按钮；详见 payment_integration_spec §2A |
| Discord webhook URL | 告警通道（§3.2，2026-06-12 改裁 Discord，Telegram 作废）：一个频道一条 webhook 即可，page/ticket 靠消息前缀区分；获取步骤见 §7.2；staging 另建独立 webhook（`STAGING_DISCORD_WEBHOOK_URL`） |
| git 远端可达 | 生产机能 `git clone` 仓库（私有远端 + 部署密钥，见 §0.3） |

### 0.3 发布通道裁定（开发机 → 生产机）

**推荐并采用：git 推送 + 生产宿主本地构建**（capacity_assessment §4.3）：

```
开发机: git push <远端>
生产机: git pull && scripts/release.sh        # ci→build→staging 闸→滚动→healthz
```

理由：release.sh/staging 闸/rollback 全链假设仓库与栈同宿主，零改造；规避 macOS/arm64 交叉构建；不引入 registry 凭据。registry 推镜像路线 = P1 升级（CI 落地或构建干扰生产时再切）。

## §1 系统初始化（root SSH 起步）

```
1.1 系统更新 + 基线：
    apt-get update && apt-get -y upgrade && apt-get -y install git curl ufw
1.2 运维用户（不裸跑 root）：
    adduser --disabled-password ops && usermod -aG sudo ops
    install -d -m 700 /home/ops/.ssh && cp /root/.ssh/authorized_keys /home/ops/.ssh/ \
      && chown -R ops:ops /home/ops/.ssh
    # 判据：ssh ops@<宿主> 免密可登录、sudo -v 通过
1.3 SSH 加固：/etc/ssh/sshd_config 设 PasswordAuthentication no + PermitRootLogin no
    → systemctl reload sshd（判据：密码登录被拒，ops 密钥登录正常）
1.4 防火墙：
    ufw default deny incoming && ufw allow 22,80,443/tcp && ufw enable
    # 判据：ufw status = active，仅 22/80/443
1.5 docker + compose v2（以 ops 身份继续）：
    curl -fsSL https://get.docker.com | sudo sh && sudo usermod -aG docker ops
    # 重新登录后判据：docker compose version 输出 v2.x
1.6 swap（8GB 宿主必做，16GB 也建议兜底）：
    sudo fallocate -l 4G /swapfile && sudo chmod 600 /swapfile \
      && sudo mkswap /swapfile && sudo swapon /swapfile
    echo '/swapfile none swap sw 0 0' | sudo tee -a /etc/fstab
    echo 'vm.swappiness=10' | sudo tee /etc/sysctl.d/99-windborne.conf && sudo sysctl --system
    # 判据：free -h 显示 Swap 4G
1.7 时区/时间同步：timedatectl set-timezone Asia/Shanghai；timedatectl 显示 NTP active
1.8 拉代码：git clone <远端> ~/windborne && cd ~/windborne
```

## §2 `.env` 生产配置（权威清单 = config_reference.md；权限 600）

> **照填入口**：需站主提供的凭证类配置（SMTP / 微信官方 / BTCPay / Discord / 可选 BSC、VMQ）已按符号学三元结构汇成 `docs/eng_spec/credentials_manifest.md`（每条凭证 = 能指/所指/指称物 + 态/注入点/激活后果 + P0/可选行动清单），可直接照填；本节命令与获取清单为权威操作步骤。

```
sudo install -d -m 0750 -o ops -g ops /srv/windborne/shared
sudo install -m 600 -o ops -g ops /srv/windborne/current/.env.example /srv/windborne/shared/.env
sudo install -m 600 -o ops -g ops /srv/windborne/current/.env.staging.example /srv/windborne/shared/.env.staging
ls -l /srv/windborne/shared/.env /srv/windborne/shared/.env.staging
```

逐键填写，生成命令与判据：

| 键 | 来源/生成 |
|---|---|
| `POSTGRES_PASSWORD` `INTERNAL_TOKEN` `ADMIN_TOKEN` `OBS_HASH_SALT` `GRAFANA_ADMIN_PASSWORD` | `openssl rand -hex 32` 各自独立生成（ADMIN_TOKEN ≠ INTERNAL_TOKEN，64hex） |
| `ACCOUNT_JWT_PRIVATE_KEY` / `GATEWAY_JWT_PUBLIC_KEYS` | 生产机上 `cd backend && go run ./cmd/genkeys`（或开发机生成后安全信道传入；**不复用 dev/staging 密钥**） |
| `MINIO_ACCESS_KEY` / `MINIO_SECRET_KEY` | `openssl rand -hex 16` / `openssl rand -hex 32` |
| `PUBLIC_HOST` / `PUBLIC_BASE_URL` | 主域名 / `https://<主域名>` |
| `STORAGE_HOST` / `MINIO_PUBLIC_ENDPOINT` | 存储子域 / `https://<存储子域>`（**两者 host 必须一致**，OPEN_ISSUES §7.5） |
| `DEEPSEEK_KEYS` | 逗号分隔异源 key 池（明文只在 .env，不入 git/日志/指标） |
| `SMTP_HOST/USER/PASS/FROM` | 发信服务商。凭证到位前注册验证码 start fail-closed 为 `503 EmailUnavailable`，找回链保持防枚举 200 但不发信；开门营业前必须补齐。 |
| `WECHATPAY_*` 七键 | CNY 官方微信通道。七键配齐后启用；任一已填但不全会拒启 payment。多行证书先转 base64 单行：`openssl pkcs8 -topk8 -nocrypt -in apiclient_key.pem -outform DER \| base64 \| tr -d '\n'`，公钥同理 `openssl rsa -pubin -in wechatpay_pub.pem -outform DER \| base64 \| tr -d '\n'`。 |
| `BTCPAY_URL/STORE_ID/API_KEY/WEBHOOK_SECRET` | USDT-TRON 通道。四键配齐后启用；凭证齐前该通道休眠。 |
| `BSC_RPC_URL/BSC_USDT_ADDRESSES` | USDT-BSC 可选通道。两键同时配置才启用；地址池为站主自持私钥的 0x 收款地址。 |
| `DISCORD_WEBHOOK_URL` | 告警通道（Discord 频道 webhook，获取步骤见 §7.2）；填入后单独重启 alertmanager 并实测。 |
| `IMAGE_TAG` | 留 dev 占位，release.sh 会写入 |

执行 checklist：

- [ ] 两个环境文件位于 `/srv/windborne/shared/`，`ls -l` 均显示 `-rw------- ops ops`。
- [ ] 真实值只写 `.env`，不写 `.env.example`、Git、数据库普通表、`NEXT_PUBLIC_*`、日志、截图。
- [ ] 多行证书/私钥已 base64 单行化，粘贴后无换行断裂。
- [ ] 生产与 staging 均已填写真实 `DEEPSEEK_KEYS` 和官方 `WECHATPAY_*` 七键；生产另有 `SMTP_*` 与 `DISCORD_WEBHOOK_URL`。不填 mock 或假值。
- [ ] `ENV=prod`，`BTCPAY_ENABLED=false`、`BSC_ENABLED=false`；暂停通道的残留凭证不会构成启用授权。

验证命令（生产机执行）：

```
cd /srv/windborne/current
ops-agent/bin/ops env-check
ops-agent/bin/ops staging-env-check
git status --porcelain -- .env .env.staging .env.example
```

判据：两个检查均输出 `OPS_RESULT OK` 且只报告键名；Git 不显示 `.env`/`.env.staging`，`.env.example` 不含真实值。

> **微信支付官方凭证获取清单（站主照做，商户平台 pay.weixin.qq.com，2026-06-13 接入）**：
>
> 1. **mchid**：登录商户平台 →「账户中心 → 商户信息」抄商户号 → `WECHATPAY_MCHID`。
> 2. **Native 支付权限**：「产品中心 → Native 支付」确认已开通；未开通点申请（小微商户支持 Native，**不支持 H5**；信用卡限额单日 ¥1000/单月 ¥10000）。
> 3. **appid + 绑定**：Native 下单必填一个与商户号有绑定关系的 appid（已认证服务号/小程序/移动应用任一）。没有现成的就注册一个**小程序**（mp.weixin.qq.com，个人主体可注册）；然后商户平台「产品中心 → APPID 授权管理 → 关联 AppID → 新增授权」发起绑定，再到公众平台「微信支付-商户号管理」确认授权 → `WECHATPAY_APPID`。
> 4. **商户 API 证书**：「账户中心 → API 安全 → 申请 API 证书」（需安装证书工具，过程中生成 `apiclient_key.pem` 私钥与证书序列号）→ `WECHATPAY_MCH_SERIAL` + `WECHATPAY_MCH_PRIVATE_KEY`（base64 扁平化命令见上表）。**私钥只此一份，丢失只能重新申请**。
> 5. **APIv3 密钥**：「账户中心 → API 安全 → 设置 APIv3 密钥」，自定义恰好 32 字符（`openssl rand -hex 16` 可生成）→ `WECHATPAY_APIV3_KEY`。
> 6. **微信支付公钥**：「账户中心 → API 安全 → 微信支付公钥」下载公钥文件并抄公钥 ID（`PUB_KEY_ID_` 开头）→ `WECHATPAY_WXPUB_KEY` + `WECHATPAY_WXPUB_KEY_ID`（2024 年后新商户默认公钥模式；若只有「平台证书」入口则属老商户，需另议平台证书模式，先报回）。
> 7. **回调可达性**：无需在商户平台配置回调白名单——notify_url 随下单接口逐单传入（`https://<PUBLIC_HOST>/webhooks/wechatpay`），但要求 **HTTPS 且公网可达**（本栈 Caddy 已满足）。
> 8. 七键落 `.env` 后按本节「通道启用顺序」重启 payment，日志见 `cny rail: official wechatpay adapter` 即切换成功；用 ¥0.01 测试商品（staging 先行）真扫码验证 下单→支付→回调入账。

### §2.1 通道启用顺序（凭证到位后执行）

```
# 1) 先重启 payment，启用/刷新支付通道
docker compose --env-file .env -f deploy/docker-compose.yml -f deploy/compose.prod.yml \
  up -d payment
docker compose --env-file .env -f deploy/docker-compose.yml -f deploy/compose.prod.yml \
  logs --tail 80 payment

# 2) 再重启 alertmanager，启用 Discord 告警
docker compose --env-file .env -f deploy/docker-compose.yml -f deploy/compose.prod.yml \
  up -d alertmanager

# 3) 最后按 release.md 发布/滚动其它服务；已在跑的业务服务不因单个通道凭证缺失强停
scripts/ops_context.sh
```

判据：payment 无缺键 fatal；未配置通道在日志中表现为 disabled/ProviderUnavailable，不影响其它通道；alertmanager health 通过，Discord 实测见 §7.2。

## §3 Cloudflare DNS/TLS（Full Strict）

```
3.1 DNS 记录（先灰云 DNS only，让 Caddy 直接拿 Let's Encrypt 证书）：
    A  <PUBLIC_HOST>   -> 生产机 IP   （灰云）
    A  <STORAGE_HOST>  -> 生产机 IP   （灰云）
3.2 等步骤 §5 拉起全栈后验证源站证书：
    curl -sSI https://<PUBLIC_HOST>/v1/products | head -1      # HTTP/2 200
    curl -sSI https://<STORAGE_HOST>/ | head -1                 # 403/404 即可（未签名请求被 MinIO 拒，通道通）
3.3 源站证书 OK 后切 CF 代理：两条记录改橙云（Proxied）；
    SSL/TLS 模式 = Full (strict)；开启 Always Use HTTPS。
3.4 复验同 3.2 两条 curl（此时流量经 CF）。
    证书续期注脚：Caddy HTTP-01 经 CF 代理通常可续期；若 Caddy 日志出现
    obtain certificate error → 回退方案 = CF Origin CA 证书装入 Caddy（tls 指令显式指定），
    或临时灰云续期。首次续期（~60 天后）列入巡检留意项。
3.5 不改 Caddyfile：路由白名单与 storage 站点已就绪（deploy/Caddyfile）。
```

## §4 staging 闸准备（release.sh 第 3 步依赖，同宿主第二组容器）

```
4.1 cp .env .env.staging 后按 config_reference §16 改差异键（端口 8080/8443/3002、
    独立 JWT/INTERNAL_TOKEN/ADMIN_TOKEN/MINIO 凭据、低额度 DeepSeek key、
    BTCPay testnet、STAGING_DISCORD_WEBHOOK_URL）；chmod 600
4.2 staging-only ¥0.01 测试商品制备（GL-1 微信真单用，OPEN_ISSUES §7.10 首跑前置）
4.3 资源纪律（capacity_assessment §4.1）：4C8G 最低线宿主上 staging 用完即
    docker compose -p windborne-staging ... down；8C16G 推荐规格可并行常驻
```

## §5 全栈拉起（复用 release.sh）

```
5.0 首发资产前置（替代下文历史 §6.2 的“上线后再上传”顺序）：
    cp /安全来源/workshop-theory-pack-v1.tar.gz /srv/windborne/shared/workshop-theory-pack-v1.tar.gz
    sha256sum /srv/windborne/shared/workshop-theory-pack-v1.tar.gz   # 与批准清单核对后，将值写 NAIL_PACK_SHA256
    # .env: NAIL_PACK_SOURCE=/srv/windborne/shared/workshop-theory-pack-v1.tar.gz
5.1 scripts/release.sh --first-deploy            # 校验本地 SHA/tar→只启 MinIO 入桶→rollout→公网签名下载复验
    判据：末行 OPS_RESULT OK；任一步 FAIL 按行内提示处置后重跑
    注①：生产命令已自动叠加 deploy/compose.prod.yml（资源限额+pg 调优）
    注②：全新 postgres 卷由 init.sh 自动建 7 库 + pgvector，无需手工建库
    注③：普通升级不使用 NAIL_PACK_SOURCE；rollout 前直接对现网 storage 做 presigned GET+SHA+tar 闸
5.2 embedding 首启拉模型 ~2.3GB（出向放行已在 §0 验证）：
    docker compose --env-file .env -f deploy/docker-compose.yml -f deploy/compose.prod.yml \
      logs embedding | tail -5                   # "Ready" 即过
5.3 scripts/ops_context.sh                       # unhealthy == []，image_tag == 发布 tag
```

## §6 数据制备（一次性）

```
6.1 原料场入料：ops_and_deploy §4.2b 四步（materials_sync.sh 在开发机跑 → data/materials/
    打包传生产机（rsync/scp，正文不入 git）→ 生产机编译 importer → 一次性容器跑 import →
    psql 行数核对 + /internal/materials/search 抽查）
    注：向量回填靠 embedding 在线时的入料钩子；~47k 行 CPU embedding 属小时级，错峰跑
6.2 nail_pack 制备与上架：ops_and_deploy §7.2/§7.3（pack_nail → asset_ref → UPDATE products）
    判据：mc stat 对象存在；entitlement 试签 URL 下载 sha256 与 manifest 一致
```

## §7 上线后例行化

```
7.1 宿主 crontab（ops 用户）：
    30 2 * * *  /srv/windborne/current/ops-agent/bin/ops backup-pg
    30 3 * * 0  /srv/windborne/current/ops-agent/bin/ops backup-minio
    判据：手工跑一次各脚本，backups/.last_ok_pg / .last_ok_minio 时间戳落盘
7.2 告警通道实测（Discord）：amtool 发一条测试告警 → Discord 频道收到 → 5 分钟内自动 resolved
    命令与 webhook 获取步骤见本文下方「§7.2 附录」
7.3 Grafana：开发机 ssh -L 3001:127.0.0.1:3001 ops@<生产机> → windborne-overview 盘有数据
7.4 .env / .env.staging 异地加密备份（S7）；backups/ 定期拷离宿主（ops_and_deploy §4.3 最低线）
7.5 【预留·站主已裁决暂缓】Hermes agent 接线：agent_ops_loop §2.2 三步
    （runbooks 注册为 skill / cron 巡检 / bot 进告警 Discord 频道）——SSH backend 指向生产机即可，
    windborne 侧三件套已就绪；启用时机由站主另行拍板
```

### §7.2 附录：Discord 告警通道（webhook 获取 + 实测命令）

**站主拿 webhook URL（一次性，约 1 分钟）**：

1. Discord 桌面/网页端，进入（或新建）自己的服务器，建一个频道如 `#windborne-alerts`；
2. 频道旁齿轮（编辑频道）→ **整合（Integrations）** → **Webhook** → **新建 Webhook**；
3. 点 **复制 Webhook URL**（形如 `https://discord.com/api/webhooks/<id>/<token>`）；
4. 填入生产机 `.env` 的 `DISCORD_WEBHOOK_URL=`，然后重启 alertmanager：

```
docker compose --env-file .env -f deploy/docker-compose.yml -f deploy/compose.prod.yml \
  up -d alertmanager
```

**通道实测（生产机执行；page 路由约 30s 内送达，发完 ~5min 自动 resolved）**：

```
docker compose --env-file .env -f deploy/docker-compose.yml -f deploy/compose.prod.yml \
  exec -T alertmanager amtool alert add test_discord_channel \
    severity=page \
    --annotation=summary='"告警通道实测：Discord 收到此消息即通路 OK，可忽略"' \
    --alertmanager.url=http://localhost:9093
```

判据：Discord 频道收到 `[prod][PAGE] test_discord_channel` 消息（带 severity/env/summary）。
注：改 `severity=ticket` 可验 ticket 路由，但该路由 `group_wait: 5m`，要等 ~5 分钟才送达。
无需恢复任何阈值——测试告警不经 Prometheus 规则，到期自动消失。

### §7.2b 附录：Discord 用户反馈通道（webhook 获取 + 实测）

> 这是「**用户反馈** → Discord」通道，让站主在 Discord 直接看到用户通过反馈功能提交的内容，
> **与 §7.2 的告警 webhook 是两个不同的 webhook/频道，不要复用**（告警 = 系统出事；反馈 = 用户说话）。
> 可选项：不配也不影响反馈正常落库与 ops 后台读取/回复，只是少了即时推送。

**站主拿 webhook URL（一次性，约 1 分钟）**：

1. Discord 服务器里**单建一个反馈频道**，如 `#windborne-feedback`（与告警频道分开）；
2. 频道旁齿轮（编辑频道）→ **整合（Integrations）** → **Webhook** → **新建 Webhook**；
3. 点 **复制 Webhook URL**（形如 `https://discord.com/api/webhooks/<id>/<token>`）；
4. 填入生产机 `.env` 的 `DISCORD_FEEDBACK_WEBHOOK_URL=`（**注意不是** `DISCORD_WEBHOOK_URL`），然后只重启 admin：

```
docker compose --env-file .env -f deploy/docker-compose.yml -f deploy/compose.prod.yml \
  up -d admin
```

启用判据：admin 启动日志出现 `feedback discord relay enabled`。

**通道实测**：在站点 `/me` 提交一条测试反馈（或对 `POST /v1/feedback` 发一条带 JWT 的请求）→ Discord
反馈频道收到一条 `🗳️ 新用户反馈 [general]`（含内容、掩码联系方式、掩码用户标识、时间、反馈 ID、ops 后台指引）。

容错说明：webhook 不可达/超时/非 2xx 时 admin 仅记 `feedback notify push failed (non-blocking)` warn 日志并做 1 次轻量重试，
**反馈本身已落库、`POST /v1/feedback` 仍返回 201**；完整未脱敏内容始终只在 ops 后台可见。

## 执行注记 2026-06-12（主机 139.180.146.142 · Vultr 新加坡 4C8G）

> 全栈已上线 windborneos.com。与本文的偏离与现场实况：
>
> - **§1**：ops 用户 + sshd 加固 + ufw(22/80/443) + fail2ban + docker + 4G swap + UTC 全部落位；web healthcheck 改 `127.0.0.1:3000`（容器内 localhost 解析 IPv6 与 Next 绑 IPv4 冲突，已回写 compose）。
> - **§2**：`.env` 生产档生成（JWT 新钥 / INTERNAL+ADMIN openssl 随机 / DeepSeek 沿用站主真 key）。当前 CD 发布代码不强切 `ENV=prod`；生产凭证类配置统一等待站主提供并写入 `/home/ops/windborne/.env` 后逐通道启用。pending：`SMTP_*`、`WECHATPAY_*` 七键、`BTCPAY_*` 四键、`DISCORD_WEBHOOK_URL`、可选 `BSC_RPC_URL/BSC_USDT_ADDRESSES`。
> - **§3**：apex 实测直连 LE 证书（YE2，站主原计划橙云——当前灰云形态，是否切回橙云待站主确认 SSL=Full Strict 后操作）；storage 灰云 LE 正常（notAfter 2026-09-10）。
> - **§4-5**：staging 闸跳过（一次性首发，4C8G 起双栈内存吃紧）；镜像宿主机直构 + compose.prod 4C8G 降档参数（pg 2g/512MB shared_buffers）。
> - **§6**：47k 矿 FTS 导入完成（46,969+9 行，failed=0）；**向量回填走开发机离线通道**（纪律与流程 = `embed_backfill.md`，生产机绝不跑批量 embedding）。
> - **§7**：备份 cron 已挂（pg 日 02:30 / minio 周日 03:30，.last_ok_pg 已落盘）；7.2 告警通道待 `DISCORD_WEBHOOK_URL`；Grafana 内网可达（api/health 200）。
> - 金线：注册→JWT→/v1/me 链路、/v1/feedback 200、admin healthz 200（内网 8087）、签名 URL host 契约由 storage TLS + §7.5 修复链路保障。测试账号 `goldline-prod*@windborne.local` 两枚（无支付数据，可后续清理）。

## 执行注记 2026-06-13（入口层切橙云 + 源站锁 CF 回源段）

> 起因：站主手机端（大陆移动网络、无代理）打不开 windborneos.com——灰云直指 Vultr 源站 IP 被运营商网络阻断；开发机经透明代理访问正常掩盖了问题。域名**无法备案**（站主拍板），入口层回归 capacity_assessment 原裁决 = Cloudflare 代理。
>
> - **DNS（站主操作，已生效）**：apex + `storage` 切橙云（解析已是 104.21.x/172.67.x）；新增 `www` CNAME→apex 橙云 + CF Redirect Rule 301 到主域（`https://www.windborneos.com/*` → `https://windborneos.com/${1}`）。SSL 模式 Full (Strict)（源站 LE 证书 notAfter 2026-09-10）。
> - **源站防火墙收紧（agent 执行）**：80/443 仅放行 Cloudflare 回源段（v4 15 段 + v6 7 段，取自 cloudflare.com/ips-*），其余 DROP；22 不动。双层覆盖 Docker 旁路：① ufw 按段 allow + 删除原 80/443 全网放行（覆盖 docker-proxy INPUT 路径）；② `DOCKER-USER` 链规则（覆盖 iptables DNAT FORWARD 路径），持久化在 `/etc/ufw/after.rules`/`after6.rules` 尾部「windborne cf-only origin lock」块（ufw-docker 模式，重启/ufw reload 自恢复；改前备份 `*.bak-cf`）。**坑注记**：CF ip 列表文件无尾换行，`while read` 会丢最后一段（131.0.72.0/22 / 2c0f:f248::/32），须 `read -r r || [ -n "$r" ]`。
> - **验证**：绕 CF 直连 `139.180.146.142:443` 超时 ✓；经 CF 主站 200 ✓；storage 未签名 403（MinIO 签名闸正常）✓；SSH 正常 ✓。
> - **后续注意**：① Caddy 证书 9 月续期走 HTTP-01 穿 CF——若 zone 开了 Always Use HTTPS 需对 `/.well-known/acme-challenge/*` 放行或转 DNS-01；② CF 回源段若变更需刷新 ufw 规则与 after.rules 块（来源 cloudflare.com/ips）；③ 大陆无备案站点经 CF 的可达性存在被 SNI 阻断的固有风险，登记接受。
> - **合规姿态（站主拍板 2026-06-13，同晚生效）**：域名无法备案 → **CF WAF Custom rule 封锁 CN 来源**（`ip.src.country eq "CN"` → Block，zone 级），大陆 IP 不挂代理不可达（CF 1020 拦截页），境外出口正常——「不向境内直接提供服务」姿态。站主手机双向实测确认（无 VPN 拦截 / 挂 VPN 正常）；www 301、storage 签名闸境外复核通过。**历史兜底风险**：若将来重新启用 V免签且回调源部署在大陆设备/IP，POST `/webhooks/wechat` 会被该规则拦截——届时需在 WAF 加更高优先级的路径豁免规则（按 path + 密钥参数放行），或将回调源放境外。btcpay 子域同被 zone 级规则覆盖（大陆买家须挂代理才能见 USDT 收银台），站主已接受。
> - CD：github-cd 公钥已入 ops authorized_keys；部署目录 /home/ops/windborne 与 workflow 约定一致。
> - **追记 2026-06-12（告警通道改裁）**：站主裁决告警通道 Telegram→**Discord**（仓库已切：`discord_configs` + 单键 `DISCORD_WEBHOOK_URL`，镜像钉 v0.28.1）。上文 §2/§7 执行注记中的「Telegram 告警 pending」相应失效——现状 = alertmanager 等 `DISCORD_WEBHOOK_URL` 落 `.env` 后 `up -d` + §7.2 附录实测，Telegram 三键不再需要。

## 执行注记 2026-06-13（GitHub CD 首次真实联调 + 积压代码发布）

> - `ci` push 跑道全绿：run `27457001578`（Go build/vet/test、web typecheck/vitest、secret scan、compose config、migrate dryrun）。
> - `cd-deploy` 手动发布跑通：最终 run `27457001997` success，`confirm=DEPLOY`，`skip_staging=true`（凭证类通道未齐，避免 staging 真单闸阻断主站热发布），生产 tag `1034a30efd7207c8c8455b0d8e39cf7156f28d5c`。
> - 首联调修复：`PROD_SSH_KEY` 改为专用 `github-cd` 私钥；CD 改 runner checkout + rsync 同步（不再要求生产机从私库 fetch）；`release.sh --skip-ci` 以 GitHub CI 为发布闸；`make release` 补 web 镜像构建；缺 `DISCORD_WEBHOOK_URL` 时 alertmanager 渲染 no-op receiver，容器保持 healthy。
> - 发布后验证：邮箱注册 `provider=account` → 201（JWT/refresh 证据已脱敏）；旧 `provider=password` → 400；手机号注册 → 400；gateway/account/payment/web health 均 200；alertmanager 在无 webhook 时 running+healthy 但不发 Discord。证据目录：`docs/integration/2026-06-13_cd/`。
> - 凭证口径：不强切 `ENV=prod`；主站、payment/account/web/gateway/alertmanager 均保持上线。官方 WeChat Pay / BSC / Discord / SMTP / BTCPay 缺 env 时按代码 fallback/disable 单轨，不阻断发布。

## 执行注记 2026-06-13（生产 SMTP 配置 + 邮箱验证码注册上线）

> - 站主提供阿里云邮件推送 DirectMail 凭证（发信域 `mail.windborneos.com` 已验证），写入生产 `/home/ops/windborne/.env`（`SMTP_HOST/PORT/USER/PASS/FROM`，权限 600 ops:ops，未入 Git，临时备份已清理）。
> - **键名坑**：`config.Load` 实读 `SMTP_USER`/`SMTP_PASS`（**不是** `SMTP_USERNAME`/`SMTP_PASSWORD`）；按真实键名写入。
> - **迁移坑**：`email_verification_challenges` 原被追加进已应用的 `0001` 迁移，prod 不重跑 0001 → 表缺失 → `start` 端点 500。拆出独立 `0002_email_verification` 迁移修复，部署后 `schema_migrations` version=2、表已建。
> - **TLS 坑**：阿里云仅 465（隐式 TLS）可用（生产机实测 25 出向被封、80 明文）；原 `SMTPMailer` 走 STARTTLS 无法对接 465。改为 465 直接 `tls.Dial` 隐式 TLS、其余端口保留 STARTTLS。
> - 发布：CI run（`f915b65`）全绿 → `cd-deploy` run `27460000851` success（`confirm=DEPLOY`，`skip_staging=true`），生产 `IMAGE_TAG=f915b65911b2c018337700a71091e3e44860799f`。
> - 线上实测：`POST /v1/auth/email/verification/start`（自有域测试邮箱）→ 200，真实发信成功（latency 764ms，无 mail/smtp error；发信失败应 503 EmailUnavailable）；无验证码注册 → 400 `EmailVerificationRequired`；错码注册 → 401 `EmailVerificationInvalid`；account/gateway/web 容器 healthy；公网 `/register` 页 200。
> - 未做项：完整「收码→注册 201」——`mail.windborneos.com` 仅配发信、无可读收件箱，以 start 200 + 投递延迟 + 无错误日志作为发信成功证据（符合任务「拿不到收件箱」口径）。未切 `ENV=prod`（`SMTPMailer` 由 `SMTP_HOST` 存在即启用，与 `ENV` 解耦）。证据：`docs/integration/2026-06-13_cd/evidence/smtp_email_verification.txt`。

## Verify（金线终验）

- `scripts/staging_goldline.sh` GL-1..GL-5 全绿（§5.1 已含；若跳过需补跑）。
- 生产侧冒烟：公网注册 → 登录 → `GET /v1/products` → 首免锻造 done+accepted → 签名下载 200。
- `/internal/**`、`/metrics`、`/admin/**` 公网均不可达（curl 404/超时）。
- `ops_context.sh`：`alerts_firing` 无 page；磁盘 <50%。

## Rollback / Cancel

一次性上线无「回滚到旧版」语义；失败处置 = 修复对应步骤重跑（release.sh exit 2 路径无副作用可安全重试）。需要清栈重来：`docker compose --env-file .env -f deploy/docker-compose.yml -f deploy/compose.prod.yml down -v`（**confirm_required**，清空数据卷——仅在未产生真实用户数据前允许）。

## Escalate

- staging 闸同一 GL 项连续 2 次红 → 按 release.md 升级判据处理（疑似环境性问题）。
- CF 切橙云后主站 5xx/521 → 临时切回灰云（直连可用即定位在 CF 层），再查 SSL 模式与源站 443。
- 容量信号与升级动作 → `docs/ops/capacity_assessment.md` §3 T1 触发表。
