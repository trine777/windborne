# 配置与后台任务（As-built）

事实源：
[config.go](../../backend/internal/shared/config/config.go) 和各服务启动装配代码。

## 1. 通用默认值

| 配置 | 代码默认 |
|---|---|
| `ENV` | `prod` |
| `LOG_LEVEL` | `INFO` |
| `NATS_URL` | `nats://nats:4222` |
| `PUBLIC_BASE_URL` | `http://localhost:8080` |
| `MIGRATE_ON_START` | `true` |
| account / commerce / payment / entitlement / nailforge / admin URL | 8081 / 8082 / 8083 / 8084 / 8085 / 8087 |
| gateway / forge-worker bind | 8080 / 8090 |
| JWT access / refresh | 900s / 720h |
| reservation / nonce / reset token | 40m / 5m / 30m |
| gateway rate limit | 100 req/min/IP |
| login rate limit | 5 req/min/IP |
| MinIO bucket / signed URL | `windborne-artifacts` / 10m |
| trace sample | 0.1 |

Argon2 默认参数为 memory 65536、time 3、threads 2；登录失败阈值 5 次，锁定 15 分钟。

`MIGRATE_ON_START=true` 时持库服务在启动阶段执行 migrate up；设为 `false` 时只连接数据库，不调用迁移 hook，供发布流水线预迁移模式使用。

## 2. 支付默认值

- CNY intent TTL 5m；USDT intent TTL 30m。
- provider poll 30s；amount lock grace 24h。
- BTCPay speed policy `LowMediumSpeed`。
- `FX_USDT_CNY=6`。
- BSC confirmations 15；默认 USDT 合约为 BSC 上的
  `0x55d398326f99059fF775485246999027B3197955`。
- CNY adapter 优先级：完整微信支付 APIv3 配置 > V免签 > 非生产 mock。
- USDT adapter：BTCPay；非生产缺配置时使用 mock。
- 自托管 BSC rail 仅在 RPC URL 与地址池同时存在时启用。

## 3. Forge 默认值

| 配置组 | 代码默认 |
|---|---|
| token budget | paid/free 各 1,000,000；atom max 32,000 |
| token gate | base 150,000；input factor 50 |
| intent / active session | 4000 chars / 每账户 3 |
| material retrieval | limit 20；auto adjust 2 |
| lint | granularity 开；atomic fire 关；DAG lint 关 |
| reforge / fire plan retry | 5 / 2 |
| decomposition | 开；每 5 包一个计费单元；最多 3 单元 |
| accept / queue / engrave | 5m / 15m / 1m |
| attachment | 单个 5 MiB；最多 5 个 |
| clarify | 开；最大 1 轮；deadline 24h |
| DeepSeek | `deepseek-v4-pro`；单 key inflight 4；timeout 900s |
| worker | 每进程 8 slots；theory cap 600,000 chars |
| embedding | `BAAI/bge-m3`，1024 维 |

## 4. 生产启动硬门槛

所有服务都要求 `INTERNAL_TOKEN`。

| 服务 | 额外必填 |
|---|---|
| gateway | `GATEWAY_JWT_PUBLIC_KEYS` |
| account | `DATABASE_URL`、`ACCOUNT_JWT_PRIVATE_KEY`、`SMTP_HOST/USER/PASS/FROM` |
| commerce / entitlement / nailforge | `DATABASE_URL` |
| payment | `DATABASE_URL`；生产必须有完整微信支付或 VMQ 两键，同时必须有 BTCPay 四键 |
| forge-worker | 生产必须有 `DEEPSEEK_KEYS` |
| admin | `DATABASE_URL`、`ADMIN_TOKEN` |

生产环境 SMTP 是 account 的启动硬门槛；`SMTP_FROM` 先回退到 `SMTP_USER`，回退后仍缺值则拒绝启动。开发环境可使用日志 mailer。

MinIO 凭据未配置时 nailforge-control 使用内存对象存储。embedding URL 未配置时只使用 FTS。

## 5. 周期任务

| 服务 | Job | 周期 / 条件 |
|---|---|---|
| account | reservation TTL sweep | `RESERVATION_TTL/15`，夹在 30s 与 1m |
| account | ledger invariant audit | 启动时一次，之后每 24h |
| account | `OrderFulfilled` consumer | 常驻 |
| commerce | payment settled / expired consumers | 常驻 |
| commerce | order expire backstop | 1m |
| payment | intent TTL sweep | 30s |
| payment | provider poll reconciler | 默认 30s |
| payment | hot wallet gauge | 60s |
| entitlement | `OrderFulfilled` consumer | 常驻 |
| nailforge | acceptance watchdog | 1m |
| nailforge | engrave reconcile | 30s |
| nailforge | clarify + decomposition timeout sweep | 同一 1m loop |
| nailforge | `CreditsReleased` consumer | 常驻 |
| forge-worker | `forge.jobs` consumer | 常驻，ack wait 90s |
| 各持 outbox 服务 | outbox sent-row cleanup | 每小时；删除 7 天前已发送行，单批 1000，循环至本轮无可删行 |

运行时“心跳正常”至少要同时观察 HTTP `/healthz`、周期任务 `job_last_success` 类指标、consumer lag/redelivery 和 outbox backlog。只看容器存活不足以证明后端工作循环正常。
