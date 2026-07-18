# Windborne · .env 全量配置权威表 (Config Reference) · v0.2

> 产出: 2026-06-11 · 目的: 关闭 REVIEW_GAPS **B6 G-31**（.env 全量配置清单不存在，TECH_DESIGN §8 悬空引用 §config）。
> **权威声明**: 全站环境变量的**键名、默认值、必填性、属主**一切以本表为准；与既有文档/骨架键名冲突处按 §14 冲突裁决清单收口（✅已裁决 行即终裁）。`ops_and_deploy.md`（同批并行撰写）承载容器清单与双网拓扑（COMMON O1），只引用本表、不另设键。
> 托管裁决（SECURITY_DESIGN S7，✅已裁决）: v0.2 全部配置走单一 compose `.env` 文件（权限 600）+ 异地加密备份；Vault/KMS 列 P2。
> 中文讨论 · 英文键名 · 金额一律 decimal 字符串。

---

## 0. 使用说明

1. **单 `.env` 来源文件**，生产环境固定为生产机 `/home/ops/windborne/.env`；Compose 只通过逐服务 `environment` 白名单映射所需键，禁止把整份文件注入所有容器（`.env` 本体**绝不入 git**）。
2. **模板 `.env.example` 由本表生成**（入 git）：必填键留空值 + 行注释来源指针；有默认键写默认值。本表是模板的唯一上游，改键先改本表。
3. **权限 600**，属主 = 部署用户（生产机为 `ops:ops`，命令见 production_launch §2；SECURITY_DESIGN S7）。
4. 列约定：**必填?** `✓`=无默认、启动时缺失即 fail-fast；空=有默认可省。**属主服务**=真实读取该键的进程（compose 全量注入，但代码只在属主读取）。时长值单位以「默认值」列字面为准（Go `time.ParseDuration` 形如 `15m`/`900s`；纯数字行单位见说明）。
5. **每服务容器内注入约定**（对齐骨架 `platform/internal/shared/config/config.go`，骨架不改）：compose 把本表的 `<SVC>_HTTP_ADDR` / `<SVC>_DB_DSN` 分别注入为各容器内的 `HTTP_ADDR` / `DATABASE_URL`；其余键名容器内外一致。
6. 来源指针缩写：`R3/R4`=FORGE_DOMAIN_RESOLUTION §R3/§R4 · `S1..S7`=SECURITY_DESIGN · `P§n`=eng_spec/payment_integration_spec §n · `EW`=eng_spec/event_wire_spec · `SC§n`=MICROSERVICE_BACKEND_SCOPE · `SD④Cn`=SYSTEM_DESIGN ④C 第 n 条 · `NF§7.1`=services/nailforge/tech_design §7.1 · `BE§5`=eng_spec/backend_eng_spec §5 · `MP§8`=eng_spec/migration_plan §8 · `HF§3`=eng_spec/handoffs §3 · `CFG`=platform/internal/shared/config/config.go 骨架 · `O1..O12`=本波站主授权裁决（任务 COMMON）。

### 0.1 生产凭证存储策略（2026-06-13 裁决）

> **照填入口**：需站主在真实世界取得并写入生产 `.env` 的凭证类配置，已汇成人类可读的「配置符号清单」`docs/eng_spec/credentials_manifest.md`（按符号学三元结构 能指/所指/指称物 组织，标注态/注入点/作用域/激活后果/安全约束 + P0/可选行动清单）。该清单是**索引**，键的权威定义仍以本表为准。

当前单 VPS 架构不引入 Vault/Doppler/1Password/GitHub Environments 作为运行时 secret store。生产凭证只落生产机 `/home/ops/windborne/.env`，文件权限必须是 `0600`、属主必须是 `ops:ops`；Compose 从该文件插值并按服务显式映射，例如 JWT 私钥只进 account、微信商户私钥只进 payment。`.env.example` 只保留键名/空值/注释，不能出现真实值。

证书、私钥等多行材料必须单行化后再写入 `.env`：优先使用 base64 DER（如 `openssl pkcs8 ... -outform DER | base64 | tr -d '\n'`），也可使用代码已支持的单行 PEM/base64 形态。禁止把真实 secret 提交 Git、写进 `.env.example`、暴露给任何 `NEXT_PUBLIC_*`、放入数据库普通业务表、写入日志/指标/截图/PR 描述。备份策略见 §12：普通备份 artifact 不包含 `.env`，如需备份只能做加密离线备份，恢复时人工回填。

以下键统一归类为 `prod-secret`，由站主提供并写入生产 `.env` 后才启用对应通道：

| 类别 | 键 | 未配置/未配齐行为 |
|---|---|---|
| WeChat 官方 CNY | `WECHATPAY_MCHID` / `WECHATPAY_APPID` / `WECHATPAY_MCH_SERIAL` / `WECHATPAY_MCH_PRIVATE_KEY` / `WECHATPAY_APIV3_KEY` / `WECHATPAY_WXPUB_KEY` / `WECHATPAY_WXPUB_KEY_ID` | 七键全空时官方微信通道休眠；任一已填但不全时启动拒绝；当前上线不再把 V免签作为必须前置。 |
| BTCPay / USDT-TRON | `BTCPAY_ENABLED` + `BTCPAY_URL` / `BTCPAY_STORE_ID` / `BTCPAY_API_KEY` / `BTCPAY_WEBHOOK_SECRET` | **暂时停用**；总闸默认 `false`，不再阻断 `ENV=prod`。只有显式开启后才校验四键并允许下单。 |
| SMTP | `SMTP_HOST` / `SMTP_USER` / `SMTP_PASS` / `SMTP_FROM` | 注册邮箱验证与邮件找回共同依赖；dev 可日志降级；prod 任一缺失时 account 启动拒绝，避免健康检查全绿但注册不可用。 |
| Discord 告警 | `DISCORD_WEBHOOK_URL` | 未配置时 alertmanager 不启用，业务服务不因此强停；填入后单独重启 alertmanager 并实测。 |
| Discord 反馈 | `DISCORD_FEEDBACK_WEBHOOK_URL` | admin 服务用户反馈推送通道；**与告警 `DISCORD_WEBHOOK_URL` 不同 webhook/频道**。未配置时反馈仍正常落库/回复，仅跳过推送（debug 日志）；推送失败容错（超时/非 2xx 记 warn 日志，绝不阻断 `POST /v1/feedback`）。 |
| USDT-BSC | `BSC_ENABLED` + `BSC_RPC_URL` / `BSC_USDT_ADDRESSES` / `BSC_USDT_CONTRACT` / `BSC_CONFIRMATIONS` | **暂时停用**；总闸默认 `false`，残留 RPC/地址池不会自动启用，用户选择 BSC 返回 ProviderUnavailable/503。 |

多机/多环境扩展时再迁 Vault/Doppler/1Password/GitHub Environments；迁移前不得在 GitHub Actions secrets 与生产机 `.env` 之间建立自动明文同步。

---

## 1. 全局 / 横切

| 键 | 默认值 | 必填? | 属主服务 | 说明 | 来源 |
|---|---|---|---|---|---|
| `ENV` | `prod` | | 全部 | 只接受精确枚举 `dev \| prod`；未知拼写启动失败。生产发布脚本额外强制 `prod` | O1 推导 + BE§5.3 |
| `LOG_LEVEL` | `INFO` | | 全部 | slog 级别；json_structured → stdout → docker json-file 50m×5（✅loki 降 P1，observability_spec §2.5 / ops_and_deploy §3.5） | BE§5.1 + observability_spec §2 |
| `INTERNAL_TOKEN` | — | ✓ | 全部（含 forge-worker、gateway BFF 下游读 O8） | 64hex 随机，全服务共享一枚；全部 `/internal/**` 端点校验 `X-Internal-Token`，缺失/不符 403 | S4/S7 |
| `PUBLIC_BASE_URL` | `http://localhost:8080` | ✓(生产) | payment（notifyUrl/webhook 注册）、account（凭据流文案）、front-proxy 域名同源 | 对外可达基址；生产 account/payment 强制 `https://`；`{PUBLIC_BASE_URL}/webhooks/wechat\|usdt` 逐单下发/注册 | P§1.0/§2.3 + CFG |
| `ACCOUNT_URL` | `http://account:8081` | | gateway、commerce、nailforge | 服务间 REST 基址（compose DNS=服务名） | CFG + O1 |
| `COMMERCE_URL` | `http://commerce:8082` | | gateway、entitlement（by-asset O6） | 同上 | CFG + O1 |
| `PAYMENT_URL` | `http://payment:8083` | | gateway、commerce（CreateIntent） | 同上 | CFG + O1 |
| `ENTITLEMENT_URL` | `http://entitlement:8084` | | gateway、commerce | 同上 | CFG + O1 |
| `NAILFORGE_URL` | `http://nailforge-control:8085` | | gateway、forge-worker（phase/billing 回调） | 默认值对齐 compose 服务名 `nailforge-control`（✅backend 实现回写） | SC§1 + O1 |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | `http://otel-collector:4317` | | 全部 Go 服务 + forge-worker | OTel collector；w3c traceparent 传播 | BE§5.3 + O1 推导 |
| `TRACE_SAMPLE_RATE` | `0.1` | | 全部 | prod 0.1 / debug 1.0 | BE§5.3 |

> web（Next.js）v0.2 无独立 .env 键：同源部署（S5），域名/CSP 落 Caddyfile（见 ops_and_deploy.md），API 基址=同源相对路径。front-proxy（Caddy）有两枚 site 地址键经 compose 注入容器 env：`PUBLIC_HOST`（主站）与 `STORAGE_HOST`（storage 子域 → minio:9000 签名下载反代，OPEN_ISSUES §7.5；须与 `MINIO_PUBLIC_ENDPOINT` host 一致，DNS 记录同宿主）。

## 2. 数据库（6 DSN + 迁移）

| 键 | 默认值 | 必填? | 属主服务 | 说明 | 来源 |
|---|---|---|---|---|---|
| `POSTGRES_PASSWORD` | — | ✓ | postgres 容器（初始化） | 单实例 Postgres 超管口令；六库 database-per-service 建于同实例（v0.2 单机） | SC§2.2 + O1 |
| `ACCOUNT_DB_DSN` | `postgres://windborne:${POSTGRES_PASSWORD}@postgres:5432/account_db?sslmode=disable` | ✓ | account | compose 注入为容器内 `DATABASE_URL`（§0-5） | SC§1 + CFG + HF§3 |
| `COMMERCE_DB_DSN` | 同形 `/commerce_db` | ✓ | commerce | 同上 | SC§1 |
| `PAYMENT_DB_DSN` | 同形 `/payment_db` | ✓ | payment | 同上 | SC§1 |
| `ENTITLEMENT_DB_DSN` | 同形 `/entitlement_db` | ✓ | entitlement | 同上 | SC§1 |
| `FORGE_DB_DSN` | 同形 `/forge_db` | ✓ | nailforge-control | 同上 | SC§1 |
| `FORGE_WORKER_DB_DSN` | — | 已停用 | 无 | `forge_worker_db` 仅保留 forward-compatible 空库；当前 Go worker 无状态，不读取 DSN | implementation spec |
| `ADMIN_DB_DSN` | 同形 `/admin_db` | ✓ | admin | 管理台库（feedback + idempotency_keys）；**init.sh 仅首次卷初始化建库，存量部署需手工 `CREATE DATABASE admin_db OWNER windborne;`** | admin_console_spec §1 |
| `MIGRATE_ON_START` | `true` | | 全部持库服务 | `true` 时启动 migrate up；`false` 时只连接数据库、不执行迁移，适用于由发布流水线预迁移的环境 | O1 + code |

> 每库角色拆分（least-privilege per-service role）列 P2；v0.2 单机共享角色可接受（O1）。

## 3. NATS

| 键 | 默认值 | 必填? | 属主服务 | 说明 | 来源 |
|---|---|---|---|---|---|
| `NATS_URL` | `nats://nats:4222` | | 全部 Go 服务 + forge-worker | JetStream；stream/consumer 由各服务启动幂等 ensure（EW D2/D3） | HF§3 + CFG + EW§2 |

> stream 参数（MaxAge 7d / Duplicates 2m / AckWait 30s·90s / MaxDeliver 5 / Backoff [1s,5s,30s,2m]）与 outbox relay 参数（200ms 轮询/批 100/已投保留 7d）是 **event_wire_spec 锁定的 spec 常量，不入 .env**（见 §15）。

## 4. 对象存储

| 键 | 默认值 | 必填? | 属主服务 | 说明 | 来源 |
|---|---|---|---|---|---|
| `MINIO_ENDPOINT` | `http://minio:9000` | | nailforge、entitlement、forge-worker、**gateway（MCP 二进制只读流式回源，mcp_access_spec §9）** | S3 兼容**内部操作**端点（put/get/head/ensure-bucket）；artifact blob（skill bundle + nail_pack + `mcp-releases/current/*`）单 bucket | SC§2.2 + O1 推导 |
| `MINIO_PUBLIC_ENDPOINT` | 空（=回退 `MINIO_ENDPOINT`） | ✓(生产) | nailforge、entitlement（presign 方）；forge-worker 仅透传 | **presign 专用公网端点**（SigV4 签名含 host，浏览器侧 host 必须与签名一致，事后改写不可行）；生产=`https://$STORAGE_HOST`（Caddy storage 站点反代 minio:9000，path/query/Host 原样透传）；空值回退内网端点（dev/test 单端点兼容）。只许 `scheme://host[:port]` 无 path（minio-go 无 base-path 支持，启动校验拒绝） | OPEN_ISSUES §7.5 |
| `MINIO_ACCESS_KEY` | — | ✓ | 同上（gateway **可选**：缺失则退内存 store，`/v1/mcp/releases/*` 404 至配置，不 fail-fast） | 签发凭证与热钱包私钥同级保护；最小权限（worker: Put；签 URL 方: Get/Head；gateway: Get/Head） | SC§2.2 + SD 水域 6 |
| `MINIO_SECRET_KEY` | — | ✓ | 同上 | 同上 | SC§2.2 |
| `MINIO_BUCKET` | `windborne-artifacts` | | 同上 | 逻辑 key 不含 bucket/region/provider（可整体迁移） | SD 水域 1 + O1 推导 |
| `SIGNED_URL_TTL` | `10m` | | entitlement（buyer）、nailforge（owner） | 下载签名 URL 短窗；过期前端静默重签 | NF§7.1 |
| `NAIL_PACK_SHA256` | — | ✓(生产发布) | release host only | 付费理论包 `nail_packs/workshop-theory-pack-v1.tar.gz` 的批准 SHA-256；发布在 rollout 前经公网 presigned URL 完整下载，并同时校验 SHA 与 tar 完整性。不得以运行时现算值覆盖批准值 | paid-asset release gate |
| `NAIL_PACK_SOURCE` | — | 首发必填 | release host only | `--first-deploy` 使用的本地批准归档路径；脚本先校验 `NAIL_PACK_SHA256`/tar，再只启动 MinIO 并入桶，之后才启动应用与公网边缘。普通升级不读取此键 | paid-asset bootstrap gate |

## 5. gateway（:8080）

| 键 | 默认值 | 必填? | 属主服务 | 说明 | 来源 |
|---|---|---|---|---|---|
| `GATEWAY_HTTP_ADDR` | `:8080` | | gateway | compose 注入为容器内 `HTTP_ADDR`；仅 front-proxy 发布宿主机端口（edge/internal 双网，S4） | SC§1 + CFG |
| `GATEWAY_JWT_PUBLIC_KEYS` | — | ✓ | gateway | Ed25519 验签公钥列表（PEM，最多 2 把并存供轮换；JWT header `kid` 选钥）。编码=`<kid>:<base64(PEM)>` 逗号分隔（本表裁定，站主可改） | S1/S7 |
| `RATE_LIMIT_GLOBAL` | `100` | | gateway | req/min/IP 全局限流（D0），429+Retry-After | S6 |
| `RATE_LIMIT_LOGIN` | `5` | | gateway | req/min/IP 登录族端点限流 | S6 |

> gateway 另读 `MINIO_*`（§4，**可选**）以服务公开自托管的 windborne-mcp 二进制下载
> （`GET /v1/mcp/releases/*`，免 JWT、同源流式回源，mcp_access_spec §9）。无凭证时该路由
> 404，不影响 gateway 启动。

## 6. account（:8081）

| 键 | 默认值 | 必填? | 属主服务 | 说明 | 来源 |
|---|---|---|---|---|---|
| `ACCOUNT_HTTP_ADDR` | `:8081` | | account | → 容器内 `HTTP_ADDR` | SC§1 |
| `ACCOUNT_JWT_PRIVATE_KEY` | — | ✓ | account | Ed25519 私钥（PEM, PKCS8），仅 account 持有；签发 access JWT | S1/S7 |
| `JWT_ACCESS_TTL` | `900` | | account | 秒；access 15min，不做吊销 | S1/S7 |
| `REFRESH_TTL` | `720h` | | account | refresh 30d；账本式轮换 + family 重用检测（S2） | S2/S7 |
| `ARGON2_MEMORY` | `65536` | | account | KiB（=64MiB）；argon2id | S6/S7 |
| `ARGON2_TIME` | `3` | | account | 迭代 t | S6/S7 |
| `ARGON2_THREADS` | `2` | | account | 并行 p | S6/S7 |
| `LOGIN_LOCKOUT_THRESHOLD` | `5` | | account | 每 identifier 连续失败次数；锁定后对外仍 AuthFailed 文案（423 语义，O4） | S6/S7 |
| `LOGIN_LOCKOUT_MINUTES` | `15` | | account | 锁定时长（内存表+TTL，不落库） | S6/S7 |
| `NONCE_TTL` | `5m` | | account | 钱包登录 challenge nonce，单次消费（ConsumeOnce）；handoffs 残差 4 deferred 项就此落键 | S6 + HF§4-4 |
| `RESERVATION_TTL` | `40m` | | account | 预留 TTL，sweeper 过期释放并发 `CreditsReleased{cause=ttl_sweep}`；✅④C19 原定 15m（不上续约，覆盖 p95）；2026-06-14 站主上调 40m：fire↔earth 回炉循环（MaxReforge=3，单次进火 2–5min）实测会在 15m 内撞 TTL 被 ttl_release（忠实炉次也中招、escalate 上限够不着），40m 给回炉留足头寸，escalate(10m) 仍 ≤ TTL | SD④C19 + NF§7.1 |
| `RESET_TOKEN_TTL` | `30m` | | account | 密码找回一次性令牌时效（O10 operator 签发 + S11.2 邮箱自助链共用） | O10/S11 |
| `SMTP_HOST` | — | ✓(prod) | account | 邮箱验证码/找回共同发信通道（S11.2/S11.3）；dev 未配置可日志降级；prod 缺失启动拒绝 | S11 |
| `SMTP_PORT` | `587` | | account | STARTTLS | S11 |
| `SMTP_USER` | — | ✓(prod) | account | 发信账号 | S11 |
| `SMTP_PASS` | — | ✓(prod) | account | 发信密码/授权码 | S11 |
| `SMTP_FROM` | — | ✓(prod) | account | From 头；空值先回退 `SMTP_USER`，二者都空则 prod 启动拒绝 | S11 |

## 7. commerce（:8082）

| 键 | 默认值 | 必填? | 属主服务 | 说明 | 来源 |
|---|---|---|---|---|---|
| `COMMERCE_HTTP_ADDR` | `:8082` | | commerce | → 容器内 `HTTP_ADDR` | SC§1 |
| `PAYMENT_TEST_NAILPACK_PRICE_RMB` | 空 | 仅 dev | commerce | 本地真实支付验收临时价；`ENV=prod` 时配置层与发布脚本双重拒绝，绝不可进入生产 | payment acceptance hook |

> commerce 无其它专属键：下单 provider 由请求体传入（O5），placed 兜底 expire sweep 周期为代码常量（P§1.7-d 注）。
>
> **充值定价（✅站主裁决 2026-06-13，自填金额）**：折扣阶梯表、充值额上下限（¥5–¥50000）、USDT 整数取整规则均为**代码常量单源** = `backend/internal/shared/pricing`（`Ladder` / `MinRechargeFen` / `MaxRechargeFen` / `USDTPayableU`），非 env——站主改档/改边界改这一处即可，account（结算入账）与 commerce（`/v1/recharge/preview` 预览 + 下单定价）共用同一函数。`FX_USDT_CNY`（§8）仍是 payment 侧汇率权威；`pricing.FXUSDTCNY` 常量镜像其默认值 6，仅供预览展示。

## 8. payment（:8083）

| 键 | 默认值 | 必填? | 属主服务 | 说明 | 来源 |
|---|---|---|---|---|---|
| `PAYMENT_HTTP_ADDR` | `:8083` | | payment | → 容器内 `HTTP_ADDR`；webhook 公网入口走 front-proxy→gateway raw 反代（S4），`/webhooks/wechat` 为 **GET**（O12/P§1.5 X3），`/webhooks/wechatpay` 为 **POST**（官方 APIv3 notify） | SC§1 |
| `WECHATPAY_MCHID` | — | CNY 轨二选一† | payment | 官方微信支付商户号（直连模式）；WECHATPAY_* 七键配齐时 CNY 轨优先走官方 Native 适配器（2026-06-13 官方接入） | 微信 APIv3 + CFG |
| `WECHATPAY_APPID` | — | 同上† | payment | 与商户号完成绑定的 appid（已认证小程序/服务号/移动应用任一）；Native 下单必填 | 同上 |
| `WECHATPAY_MCH_SERIAL` | — | 同上† | payment | 商户 API 证书序列号（请求签名 serial_no） | 同上 |
| `WECHATPAY_MCH_PRIVATE_KEY` | — | 同上† | payment | 商户 API 证书私钥；env 单行限制 → base64 扁平化 DER（PKCS#8/PKCS#1）或 PEM；绝不入库/日志/前端 | 同上 |
| `WECHATPAY_APIV3_KEY` | — | 同上† | payment | APIv3 密钥（恰好 32 字节）；notify resource AES-256-GCM 解密 | 同上 |
| `WECHATPAY_WXPUB_KEY` | — | 同上† | payment | 微信支付公钥（base64 DER / PEM）；响应/回调 RSA-SHA256 验签（公钥模式，免平台证书轮换） | 同上 |
| `WECHATPAY_WXPUB_KEY_ID` | — | 同上† | payment | 微信支付公钥 ID（`PUB_KEY_ID_` 开头）；与 `Wechatpay-Serial` 头比对 | 同上 |
| `WECHATPAY_BASE_URL` | `https://api.mch.weixin.qq.com` | | payment | 官方 API 基址（测试/mock 时可覆写） | 同上 |
| `WECHATPAY_DESCRIPTION` | `windborne 数字商品` | | payment | Native 下单 `description`（用户账单可见的商品描述） | 同上 |
| `VMQ_BASE_URL` | — | CNY 轨二选一† | payment | V免签部署地址（vmqphp 自托管，部署归属见 ops_and_deploy.md）；**兜底轨**：WECHATPAY_* 未配齐时回落至此 | P§1.0 + CFG |
| `VMQ_KEY` | — | 同上† | payment | V免签通讯密钥（md5 验签共享秘密）；绝不入库/日志/前端。✅已裁决 旧名 `VMQ_COMM_KEY` 作废（§14-1） | P§1.0 + CFG |
| `BTCPAY_ENABLED` | `false` | | payment | **2026-07-17 暂停总闸**；仅重新评审后显式开启。`false` 时凭证即使残留也不接单 | 当前裁决 + CFG |
| `BTCPAY_URL` | — | 启用时必填 | payment | BTCPay Server 基址。✅已裁决 以骨架键名为准，P§2.1 行文 `BTCPAY_BASE_URL` 归一至此（§14-2） | CFG + P§2.1 |
| `BTCPAY_STORE_ID` | — | 启用时必填 | payment | Greenfield store id | P§2.1 + CFG |
| `BTCPAY_API_KEY` | — | 启用时必填 | payment | 权限最小集 cancreateinvoice+canviewinvoices（+bootstrap webhooks）；鉴权头 `Authorization: token …` | P§2.1 + CFG |
| `BTCPAY_WEBHOOK_SECRET` | — | 启用时必填 | payment | webhook 创建仅返一次的 secret；`BTCPay-Sig` HMAC-SHA256 raw-body 验签 | P§2.1/§2.3 + CFG |
| `BTCPAY_SPEED_POLICY` | `LowMediumSpeed` | | payment | TRON 重映射 ≥12 块（≈36s）；可改 `MediumSpeed`（≥6 块） | P§0.2/§2.2 |
| `BSC_ENABLED` | `false` | | payment | **2026-07-17 暂停总闸**；`false` 时 RPC/地址池不会被装载为支付轨 | 当前裁决 + CFG |
| `BSC_RPC_URL` | — | 启用时必填‡ | payment | BSC JSON-RPC 端点（公共 `https://bsc-dataseed.binance.org` 即可，只读） | P§2A.4 |
| `BSC_USDT_ADDRESSES` | — | ‡ | payment | BEP-20 USDT 静态收款地址池（逗号分隔 0x 地址，站主自持私钥）；USDT-BSC 轨开关之二 | P§2A.4 |
| `BSC_USDT_CONTRACT` | `0x55d398326f99059fF775485246999027B3197955` | | payment | 主网 BEP-20 USDT 合约（**18 decimals**；TRON USDT 是 6）；测试网覆写用 | P§2A.2 |
| `BSC_CONFIRMATIONS` | `15` | | payment | BSC watcher 终局确认块数（~45s） | P§2A.1 |
| `FX_USDT_CNY` | `6` | | payment | 固定汇率 1 USDT = ¥6；USDT expected = `floor(rmb/6) U + δ`（✅2026-06-13 整数取整：基数为整数 U,δ 叠加在 µU 位;TRON/BSC 两轨同率同 δ 池;规则单源 `shared/pricing.USDTPayableU`） | SC§3.4 |
| `INTENT_TTL_CNY` | `5m` | | payment | **仅 tx1 暂值/回退**：CNY 轨权威 TTL 跟随 createOrder 响应 `timeOut`（V免签后台配置，默认 5min），tx2 以 `date+timeOut*60s` 覆写，payment 不另设权威常量（P4） | P§0.2/§1.1/§1.7 |
| `INTENT_TTL_USDT` | `30m` | | payment | = invoice `expirationMinutes:30`（逐票覆盖店铺默认）；USDT intent TTL | P§0.2/§2.2 |
| `PROVIDER_POLL_INTERVAL` | `30s` | | payment | provider_poll_reconciler 周期（webhook 是加速器，poller 是地板，P3） | P§0.2/§5.1 |
| `AMOUNT_LOCK_GRACE` | `24h` | | payment | δ 槽释放后不复用宽限期；与 BTCPay monitoringExpiration 1440min 对齐 | P§0.2/§4.1 |

> ‡ **USDT-BSC 暂停规则（2026-07-17）**：默认 `BSC_ENABLED=false`。恢复时必须同时显式设为 `true` 并配置 `BSC_RPC_URL`、`BSC_USDT_ADDRESSES`；否则下单返回 503 ProviderUnavailable。
>
> † **CNY 轨必填规则（ENV=prod fail-fast，2026-06-13 官方接入）**：`WECHATPAY_*` 七个无默认键全配 → 官方轨成立，`VMQ_BASE_URL`/`VMQ_KEY` 可省；任一 `WECHATPAY_*` 已设但不全 → 启动失败并列出缺失键；`WECHATPAY_*` 全空 → 回落要求 VMQ 两键。适配器选择优先级：官方微信支付 > V免签 > mock（仅 dev/test）。官方轨回调为 `POST /webhooks/wechatpay`（验签=微信支付公钥 RSA-SHA256，解密=APIv3 密钥 AES-256-GCM）；官方轨金额精确无尾差（`is_auto=0`、reallyPrice=标价），CNY 金额锁仍按 reallyPrice 落锁，语义不变。

## 9. nailforge-control（:8085）

| 键 | 默认值 | 必填? | 属主服务 | 说明 | 来源 |
|---|---|---|---|---|---|
| `NAILFORGE_HTTP_ADDR` | `:8085` | | nailforge-control | → 容器内 `HTTP_ADDR` | SC§1 |
| `FORGE_TOKEN_BUDGET` | `1000000` | | nailforge（L0 粗闸）+ forge-worker（L1 累计硬闸） | 单锻全程累计 token 上限 | R4 + code |
| `ATOM_MAX_TOKENS` | `32000` | | forge-worker | 单原子 max_tokens 截断 | R4 |
| `TOKEN_GATE_BASE_TOKENS` | `150000` | | nailforge | L0 粗闸固定开销估值（实测后校准） | R4 |
| `TOKEN_GATE_INPUT_FACTOR` | `50` | | nailforge | L0 粗闸输入放大系数：`est = BASE + ceil(chars/2)×FACTOR` | R4 |
| `INTENT_MAX_CHARS` | `4000` | | nailforge | D2 形态闸，超 → 400 INTENT_TOO_LONG | R4 |
| `FREE_FORGE_TOKEN_BUDGET` | `1000000` | | nailforge + forge-worker | 首免线累计上限（≤ 付费线；v0.2 同值） | R4 + code |
| `MAX_REFORGE` | `2` | | forge-worker | 初次 fire 后最多 2 次回炼（共 3 次）；相同硬错误连续出现则提前 non-convergent escalate | R4/R5 + code |
| `FORGE_MATERIAL_LIMIT` | `20` | | forge-worker | materials 节点单 query 召回 top-N（service 端上限 20）；提宽缓解短意图召回过窄 | forge_order_loop_spec §8.3.2/§9.4 |
| `AUTO_ADJUST_MAX` | `2` | | forge-worker | confirm 判缺料后的自动检索调整内循环最大额外轮次（进火前扣 0；只扩检索努力、不放宽充分度判据）；用尽仍缺料且无可机读附件 → fail_release(insufficient_materials) | forge_order_loop_spec §8.3.2 |
| `FORGE_GRANULARITY_LINT` | `true` | | forge-worker | 开启执行步骤粒度建议扫描（非阻断）；A2/A3/A5 theory-conformance 硬门独立、不可被本开关关闭 | forge_order_loop_spec §13 |
| `FORGE_FIRE_ATOMIC` | `false` | | forge-worker | 多步原子 fire 实验开关；关闭时使用稳定单次 fire | forge_order_loop_spec §13 |
| `FIRE_PLAN_RETRY` | `2` | | forge-worker | atomic fire 计划重规划上限 | forge_order_loop_spec §13 |
| `FORGE_DAG_LINT` | `false` | | forge-worker | `dag.yaml` composition lint 实验开关 | forge_order_loop_spec §13 |
| `FORGE_DECOMP_ENABLED` | `false` | | nailforge + forge-worker | decomposition 分档计费预览开关；N 个计费包尚未映射为 N 个独立产物，生产环境强制拒绝 `true` | forge_order_loop_spec §13.4 |
| `FORGE_DECOMP_PACKAGES_PER_UNIT` | `5` | | nailforge + forge-worker | 每 500 credits 计费单元包含的独立包数 | forge_order_loop_spec §13.4 |
| `FORGE_DECOMP_MAX_UNITS` | `3` | | nailforge + forge-worker | 最大计费单元数，默认最多 15 包 | forge_order_loop_spec §13.4 |
| `ENGRAVE_GRACE` | `60s` | | nailforge | reconcile-sweeper 补偿宽限（skills_landed=false 扫描谓词） | R3 |
| `ACCEPT_DEADLINE` | `5m` | | nailforge | 受理看门狗：pending 超时 → billing-state 回查 → rejected/release | R3 |
| `QUEUE_DEADLINE` | `15m` | | nailforge | 受理看门狗：queued 超时（enqueue 丢失）→ failed(enqueue_lost) | R3 |
| `MAX_ACTIVE_SESSIONS_PER_ACCOUNT` | `3` | | nailforge | 活跃会话配额，超 → 429 TooManyActiveSessions | SD④C18 |
| `EMBEDDING_URL` | 空 | | nailforge-control | embedding 服务基址（compose 服务名 `http://embedding:80`，TEI `/embed` 协议）；**空=语义通道禁用**，检索/入料走纯 FTS（启动 INFO 登记） | forge_order_loop_spec §9 |
| `EMBEDDING_MODEL` | `BAAI/bge-m3` | | nailforge-control | embedding 模型标识（落库 `materials.embedding_model` 供模型升级重算判定） | forge_order_loop_spec §9 |
| `EMBEDDING_DIM` | `1024` | | nailforge-control | 向量维度，须与 forge-0005 `vector(1024)` 列一致；服务返回维度不符 → 该次调用判错并降级 | forge_order_loop_spec §9 |
| `FORGE_ATTACHMENT_MAX_BYTES` | `5242880`（5 MiB） | | nailforge | 单个进件附件字节上限；超 → 400 UPLOAD_NOT_SUPPORTED | forge_order_loop_spec §12 |
| `FORGE_ATTACHMENT_MAX_COUNT` | `5` | | nailforge | 每 draft 附件数上限；超 → 400 | forge_order_loop_spec §12 |
| `CLARIFY_ENABLED` | `true` | | nailforge + forge-worker | 意图澄清总开关；false → 路由直通不提问（「一把过」） | forge_order_loop_spec §12 |
| `CLARIFY_MAX_ROUNDS` | `1` | | nailforge + forge-worker | 单炉最大澄清轮次；用尽 → 直通 confirm。后续如提升轮数必须同时改代码、容量评估和交互测试 | forge_order_loop_spec §12 + code |
| `CLARIFY_DEADLINE` | `24h` | | nailforge | 单轮澄清未答超时；clarify sweeper 释放预留 + rejected(clarify_timeout)，零扣费 | forge_order_loop_spec §12 |

## 10. forge-worker

| 键 | 默认值 | 必填? | 属主服务 | 说明 | 来源 |
|---|---|---|---|---|---|
| `DEEPSEEK_BASE_URL` | `https://api.deepseek.com` | | forge-worker | 不带 `/v1`（别名未验证不用） | P§3.1 |
| `DEEPSEEK_KEYS` | — | ✓ | forge-worker | **逗号分隔 key 池**（序即 key#0,key#1）；v0.2 = 2 把**异源**（不同账号）key——同账号多 key 不扩容（账号级并发限制，X12） | P§3.4/P7 |
| `DEEPSEEK_MODEL` | `deepseek-v4-pro` | | forge-worker | 当前默认模型；变更需同步价卡、成本与时延验收 | P§3.2/§3.4 + code |
| `RELAY_MAX_INFLIGHT_PER_KEY` | `4` | | forge-worker | 每 key 本地信号量（保守闸非上游镜像）；调度 least-loaded；429 换 key / 5xx 同 key 退避 | P§3.4/P7 + SD④C18 |
| `LLM_TIMEOUT_S` | `900` | | forge-worker | 单原子 LLM 调用 wall-clock 上限（秒） | SD④C19 |
| `LLM_CONTEXT_WINDOW_TOKENS` | `1000000` | | forge-worker | DeepSeek V4 公布的总上下文长度（输入+输出） | provider contract + code |
| `LLM_CONTEXT_SAFETY_PERCENT` | `75` | | forge-worker | 本地调用前安全窗；估算输入 + `ATOM_MAX_TOKENS` 超过 750K 时不请求真实 API | current decision + code |
| `PRICE_CARD` | — | 已停用 | 无 | 当前价卡为 forge-worker 内置的 model-aware 常量（Flash/Pro 分开，`as_of=2026-07-16`）；模型或价格变化必须改代码并跑成本单测 | P§0.2/§3.2/§3.3 + code |
| `WORKER_SLOTS_PER_PROC` | `8` | | forge-worker | 单进程锻造槽（并发 in-flight 上限的本地轴） | SD④C18 |
| `BACKFILL_MAX_CONCURRENT` | `2` | | forge-worker | water 文档 backfill 并发上限（④C18 建议 2-3，取 2） | SD④C18 |
| `ESCALATE_DEADLINE` | `10m` | | forge-worker | escalate 等待用户定夺时限（对齐 RESERVATION_TTL），超时 → abort 路由 fail_release | SD④C17 |
| `THEORY_SOP_MAX_CHARS` | `600000` | | forge-worker | Tier0 理论全文常驻上限（PoC 现值；蒸馏形态待 ④B11 拍板，站主可改） ✅backend 已接线（按字符截断+WARN） | SD④B11 |
| `THEORY_DIR` | 空 | | forge-worker | Tier0 运行时覆盖目录：存在同名 `ATOMIC_THEORY.md`/`OPERATION_MANUAL.md` 时优先于 go:embed 快照（站主热更新理论免重建镜像）；缺失/空文件回退 embed 并 WARN ✅backend 已接线 | FORGE_RUNTIME §3 |
| `MEMORY_ENDPOINT` | 空 | | forge-worker | 记忆系统地址（void 反哺旁路）；**空=禁用反哺**，void fail-open 不阻塞主链 | HF§3 + SD 空域 |

## 10b. admin（:8087 · 管理台，admin_console_spec）

| 键 | 默认值 | 必填? | 属主服务 | 说明 | 来源 |
|---|---|---|---|---|---|
| `ADMIN_HTTP_ADDR` | `:8087` | | admin | compose 注入容器内 `HTTP_ADDR`（§14#10 模式）；`:8086` 已被 P2 discovery 占坑 | admin_console_spec §1 |
| `ADMIN_TOKEN` | — | ✓ | admin | `/admin/**` 鉴权头 `X-Admin-Token`；64hex，**独立于 `INTERNAL_TOKEN`**（管理面与服务间令牌隔离） | admin_console_spec §2 |
| `PROMETHEUS_URL` | `http://prometheus:9090` | | admin | A5/A6 指标聚合数据源（instant query）；不可达时端点逐项降级仍 200 | admin_console_spec §5 |
| `DISCORD_FEEDBACK_WEBHOOK_URL` | — | | admin | 用户反馈（`POST /v1/feedback`）创建成功后异步推送到站主 Discord 频道；**休眠态**：留空则跳过推送（debug 日志），反馈仍正常落库/回复；推送脱敏（account_id/联系方式部分掩码）+ 2000 字截断 + 抑制 @mention，失败容错（超时/非 2xx 记 warn 不阻断主流程，1 次重试）。**与告警 `DISCORD_WEBHOOK_URL`（alertmanager 容器）是不同 webhook/频道，不复用** | admin（feedback→Discord 中继） |
| `ADMIN_URL` | `http://admin:8087` | | gateway | mesh 路由 `/v1/feedback*` 目标（A1 提交 + U1/U2 用户读取，均 JWT 门）；gateway 永不路由 `/admin/**` | admin_console_spec §3 |
| `GRAFANA_ADMIN_PASSWORD` | — | ✓(部署层) | grafana 容器 | Grafana 登录口令；宿主仅回环发布 `127.0.0.1:3001`，SSH 隧道访问 | admin_console_spec §5 |

> admin 进程同时读取既有键 `DEEPSEEK_KEYS`（仅做掩码展示：idx/sha256 前 8 hex/尾 4 位，明文绝不出响应/日志）与全局 `INTERNAL_TOKEN`。

## 11. 告警

| 键 | 默认值 | 必填? | 属主服务 | 说明 | 来源 |
|---|---|---|---|---|---|
| `DISCORD_WEBHOOK_URL` | — | ✓(prod 必填) | alertmanager 容器（compose entrypoint sed 渲染，容器清单见 ops_and_deploy.md） | 单用户站无 on-call：page/ticket 一律推送站主 Discord 频道（④C22 降级裁决延续）；单键单 webhook，消息 title 前缀 `[prod][PAGE]`/`[prod][ticket]` 区分；空值时 alertmanager 起不来（配置校验拒绝空 URL） | ops_and_deploy §3.2（2026-06-12 Discord 改裁） |

> 旧 `TELEGRAM_BOT_TOKEN` / `TELEGRAM_PAGE_CHAT_ID` / `TELEGRAM_TICKET_CHAT_ID` 三键 **作废**（§14 #12）。

## 12. 备份

| 键 | 默认值 | 必填? | 属主服务 | 说明 | 来源 |
|---|---|---|---|---|---|
| `BACKUP_DIR` | `./backups` | | 备份 job（cron 容器/宿主 cron，归 ops_and_deploy.md；G-32 例行备份引用本键） | pg_dump 落点 `backups/<db>_<ts>.dump`；credits/钱面表破坏性迁移前必须**停容器冷备**（MEMORY 数据保护规则） | MP§8 + HF§3 data_protection |
| `BACKUP_RETENTION_DAYS` | `30` | | 同上 | 备份保留期；与 forge_commit_intents 收敛行保留 30d「冷备期」对齐 | MP§8 + R8/SD④C21 |

## 13. P1/P2 预留键（v0.2 不读取，列名先占坑防漂移）

| 键 | 阶段 | 说明 | 来源 |
|---|---|---|---|
| `TRON_HOT_WALLET_PRIVATE_KEY` | P1 | payout 签名；小额热钱包 only；与 MINIO 凭证同级保护 | SC§2.2 + HF§3 |
| `WIND_IDLE_TIMEOUT` / `WIND_HARD_TIMEOUT` | P1 | `10m` / `30m`；**SSE 多轮交互**启用后生效（clarify 本体已落地走 poll，见 §9/§10 `CLARIFY_*`） | SD④C17 |
| ~~`CLARIFY_MAX_TURNS`~~ | ~~P1~~ | **已落地（forge-0008）**——实键为 `CLARIFY_MAX_ROUNDS`（§9/§10，默认 1），本占位行作废 | SD④C17 |
| `WM_ENDPOINT` | P2 | World-Model 地址（discovery rerank）；v0.2 无 discovery 不配 | HF§3 |
| `DISCOVERY_HTTP_ADDR` | P2 | `:8086` | SC§1 |

## 14. 键名冲突裁决清单（G-31 附带收口）

| # | 旧名（出处） | 终裁键名 | 裁决依据 |
|---|---|---|---|
| 1 | `VMQ_COMM_KEY`（handoffs §3） | **`VMQ_KEY`** | ✅已裁决 P§1.0「以骨架为准」+ W18 回写行 |
| 2 | `BTCPAY_BASE_URL`（P§2.1/§2.2 行文） | **`BTCPAY_URL`** | ✅已裁决 同 #1 先例「env 键名以骨架 config.go 为准」（CFG 既有 `BTCPAY_URL`）；P§2.1 键名行待 B4 回写批次同步 |
| 3 | `JWT_SIGNING_KEY`（handoffs §3） | **`ACCOUNT_JWT_PRIVATE_KEY` + `GATEWAY_JWT_PUBLIC_KEYS`** | ✅已裁决 S1 EdDSA 非对称拆分（S7/S9 回写矩阵已含 handoffs 对齐） |
| 4 | `DB_DSN_<svc>`（handoffs §3）/ `DATABASE_URL`（CFG 容器内） | **`<SVC>_DB_DSN` 六键**（§2） | 单 .env 扁平命名空间消歧；compose 注入容器内 `DATABASE_URL`，骨架不改 |
| 5 | `OBJECT_STORE_CREDS`（handoffs §3） | **`MINIO_ENDPOINT` / `MINIO_ACCESS_KEY` / `MINIO_SECRET_KEY` / `MINIO_BUCKET`**（§4） | 模糊聚合名拆为可注入四键（B6 任务裁决） |
| 6 | `POLL_INTERVAL`（B6 任务速记） | **`PROVIDER_POLL_INTERVAL`** | P§0.2 既有名为准 |
| 7 | `TAIL_GRACE`（B6 任务速记） | **`AMOUNT_LOCK_GRACE`** | P§0.2 既有名为准 |
| 8 | `RETENTION_DAYS`（B6 任务速记） | **`BACKUP_RETENTION_DAYS`** | 扁平命名空间消歧（裸名易撞 outbox/idempotency 保留期语义） |
| 9 | `DEEPSEEK_API_KEY`（P§3.1 行文，单数） | **`DEEPSEEK_KEYS`**（池） | P§3.4 池化配置为准；§3.1 仅描述单请求鉴权头取池中一把 |
| 10 | `HTTP_ADDR`（CFG 容器内单键） | **`<SVC>_HTTP_ADDR` 六键**（各服务节） | 同 #4 模式：.env 全局键 → compose 注入容器内 `HTTP_ADDR` |
| 11 | `TELEGRAM_CHAT_ID`（§11 旧单键） | ~~`TELEGRAM_PAGE_CHAT_ID` + `TELEGRAM_TICKET_CHAT_ID`~~（已被 #12 二次作废） | 历史裁决 ops_and_deploy §3.2 旧版（page/ticket 双 channel 收口） |
| 12 | `TELEGRAM_BOT_TOKEN` / `TELEGRAM_PAGE_CHAT_ID` / `TELEGRAM_TICKET_CHAT_ID`（§11 旧三键） | **`DISCORD_WEBHOOK_URL`**（单键） | ✅已裁决 2026-06-12 站主改裁告警通道 Telegram→Discord（ops_and_deploy §3.2；page/ticket 分级保留，靠消息 title 区分） |

## 15. 锁定常量备忘（**不入 .env**，防「找不到键」误判）

| 常量 | 值 | 锁定处 |
|---|---|---|
| NATS stream MaxAge / Duplicates | 7d / 2m | EW §2.1（spec 常量） |
| consumer AckWait / MaxDeliver / Backoff | 30s（forge.jobs 90s）/ 5 / [1s,5s,30s,2m] | EW §0.4 |
| outbox relay 轮询/批量/重试/已投保留 | 200ms / 100 行 / 1s→30s 指数 / 7d | EW §0.6/§3 |
| idempotency_keys 保留 | 24h | SD④C21 |
| forge_commit_intents 收敛行保留 | 30d | R8 |
| refresh_tokens 清理 | `expires_at < now()-7d` | S2 |
| 密码策略 | 最小 10 / 最长 256，无复杂度规则 | S6 |
| createOrder 请求内重试 | 1 次（换 payId） | P§0.2/§1.7 |
| DeepSeek 5xx 退避 | 1s/2s/4s，cap 30s，同 key ≤3 次 | P§0.2/§3.5 |
| δ 槽池 | `0.000001..0.000999`（generate_series 1..999，6dp） | P§4.1 + SC§3.4 |
| 下载 202 Retry-After | 初始 3s，指数退避 cap 30s，总封顶 5min | SD④C20（policy 默认采纳） |
| 冲突重试（O2） | 40001 重试 ≤3 次，10ms 起指数退避 | O2（应用层常量，无 version 列） |
| cursor 分页 | `base64(created_at,id)`，limit 默认 20 / max 100 | O3 |
| forge.jobs 队列饱和阈（503 ForgeQueueSaturated） | **未裁决**，暂代码常量，实测后若需调参再升 .env 键 | SD④C18（诚实残留） |

## 16. staging 差异键（✅R2-5 · ops_and_deploy §8）

> staging 用独立 `.env.staging`（与生产 `.env` 同目录，权限 600）。**除下表差异键外其余键同生产表逐行配置**；硬规则：密钥类（JWT 密钥对 / `INTERNAL_TOKEN` / `ADMIN_TOKEN` / MinIO 凭据）必须与生产**不同源**。

| 键 | staging 取值要求 | 说明 |
|---|---|---|
| `IMAGE_TAG` | 候选发布 git-sha | 金线闸验证对象；与生产 `.env` 的 `IMAGE_TAG` 独立推进 |
| `PUBLIC_HOST` | staging 宿主 IP / hosts 别名 | Caddy site 地址；8080 明文即可（§8.4 不做独立证书） |
| `STORAGE_HOST` / `MINIO_PUBLIC_ENDPOINT` | `http://<storage hosts 别名>` / `http://<storage hosts 别名>:8080` | GL-4 公网视角签名下载探针依赖；storage 别名与 PUBLIC_HOST 别名须不同名同 IP（Caddy 按 Host 分流），`STORAGE_HOST` 带 `http://` 前缀关掉该站点的 auto-HTTPS |
| `STAGING_DISCORD_WEBHOOK_URL` | Discord 频道 webhook URL | **staging 专用键**：Alertmanager 渲染（compose.staging.yml sed）+ `staging_goldline.sh` 结果推送共用 |
| `DEEPSEEK_KEYS` | 低额度独立 key | GL-2/GL-3 真实推理；与生产 key 池隔离 |
| `BTCPAY_BASE_URL` / `BTCPAY_API_KEY` / `BTCPAY_WEBHOOK_SECRET` | **testnet** 实例 | GL-1/GL-4 USDT 轨 |
| `VMQ_BASE_URL` / `VMQ_KEY` | 测试收款通道 | GL-1 微信轨（配合 staging-only 低价测试商品，§8.2） |
| `SMTP_*` 五键 | 可指生产同源或测试邮箱 | 注册验证码 + 找回邮件链路验证 |
| `STAGING_BASE_URL` | `http://<host>:8080` | 仅 `staging_goldline.sh` 读取（shell env，不进服务容器） |
| `DISCORD_WEBHOOK_URL` | **不配**（staging 用 `STAGING_DISCORD_WEBHOOK_URL` 独立键/频道） | staging 通道 = Discord（§8.3）；生产模板不挂载，挂 alertmanager.staging.yml |

---

> **DoD（G-31 验收）**：① `.env.example` 可由本表逐行生成且每键有来源指针；② 骨架 `config.go` 扩展时键名只允许取自本表（CI grep 漂移闸可选）；③ TECH_DESIGN §8 的 `§config` 悬空引用改指本文（回写归 B6 文档对齐行）；④ handoffs §3 secrets_to_provision 与 §14 冲突清单对齐（W18 已含 VMQ 行，其余随 B6 回写）。
