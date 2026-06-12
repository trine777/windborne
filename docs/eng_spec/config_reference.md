# Windborne · .env 全量配置权威表 (Config Reference) · v0.2

> 产出: 2026-06-11 · 目的: 关闭 REVIEW_GAPS **B6 G-31**（.env 全量配置清单不存在，TECH_DESIGN §8 悬空引用 §config）。
> **权威声明**: 全站环境变量的**键名、默认值、必填性、属主**一切以本表为准；与既有文档/骨架键名冲突处按 §14 冲突裁决清单收口（✅已裁决 行即终裁）。`ops_and_deploy.md`（同批并行撰写）承载容器清单与双网拓扑（COMMON O1），只引用本表、不另设键。
> 托管裁决（SECURITY_DESIGN S7，✅已裁决）: v0.2 全部配置走单一 compose `.env` 文件（权限 600）+ 异地加密备份；Vault/KMS 列 P2。
> 中文讨论 · 英文键名 · 金额一律 decimal 字符串。

---

## 0. 使用说明

1. **单 `.env` 文件**，置于项目根，docker compose 经 `env_file`/`environment` 注入各容器（O1 单机 compose 定稿；`.env` 本体**绝不入 git**）。
2. **模板 `.env.example` 由本表生成**（入 git）：必填键留空值 + 行注释来源指针；有默认键写默认值。本表是模板的唯一上游，改键先改本表。
3. **权限 600**，属主 = 部署用户（SECURITY_DESIGN S7）。
4. 列约定：**必填?** `✓`=无默认、启动时缺失即 fail-fast；空=有默认可省。**属主服务**=真实读取该键的进程（compose 全量注入，但代码只在属主读取）。时长值单位以「默认值」列字面为准（Go `time.ParseDuration` 形如 `15m`/`900s`；纯数字行单位见说明）。
5. **每服务容器内注入约定**（对齐骨架 `platform/internal/shared/config/config.go`，骨架不改）：compose 把本表的 `<SVC>_HTTP_ADDR` / `<SVC>_DB_DSN` 分别注入为各容器内的 `HTTP_ADDR` / `DATABASE_URL`；其余键名容器内外一致。
6. 来源指针缩写：`R3/R4`=FORGE_DOMAIN_RESOLUTION §R3/§R4 · `S1..S7`=SECURITY_DESIGN · `P§n`=eng_spec/payment_integration_spec §n · `EW`=eng_spec/event_wire_spec · `SC§n`=MICROSERVICE_BACKEND_SCOPE · `SD④Cn`=SYSTEM_DESIGN ④C 第 n 条 · `NF§7.1`=services/nailforge/tech_design §7.1 · `BE§5`=eng_spec/backend_eng_spec §5 · `MP§8`=eng_spec/migration_plan §8 · `HF§3`=eng_spec/handoffs §3 · `CFG`=platform/internal/shared/config/config.go 骨架 · `O1..O12`=本波站主授权裁决（任务 COMMON）。

---

## 1. 全局 / 横切

| 键 | 默认值 | 必填? | 属主服务 | 说明 | 来源 |
|---|---|---|---|---|---|
| `ENV` | `prod` | | 全部 | `dev \| prod`；影响日志格式细节与 trace 采样档位 | O1 推导 + BE§5.3 |
| `LOG_LEVEL` | `INFO` | | 全部 | slog 级别；json_structured → stdout → docker json-file 50m×5（✅loki 降 P1，observability_spec §2.5 / ops_and_deploy §3.5） | BE§5.1 + observability_spec §2 |
| `INTERNAL_TOKEN` | — | ✓ | 全部（含 forge-worker、gateway BFF 下游读 O8） | 64hex 随机，全服务共享一枚；全部 `/internal/**` 端点校验 `X-Internal-Token`，缺失/不符 403 | S4/S7 |
| `PUBLIC_BASE_URL` | `http://localhost:8080` | ✓(生产) | payment（notifyUrl/webhook 注册）、account（凭据流文案）、front-proxy 域名同源 | 对外可达基址；`{PUBLIC_BASE_URL}/webhooks/wechat\|usdt` 逐单下发/注册 | P§1.0/§2.3 + CFG |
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
| `FORGE_WORKER_DB_DSN` | 同形 `/forge_worker_db` | ✓ | forge-worker | LangGraph checkpointer 库（Python 直读本键） | SC§1 |
| `ADMIN_DB_DSN` | 同形 `/admin_db` | ✓ | admin | 管理台库（feedback + idempotency_keys）；**init.sh 仅首次卷初始化建库，存量部署需手工 `CREATE DATABASE admin_db OWNER windborne;`** | admin_console_spec §1 |
| `MIGRATE_ON_START` | `true` | | 全部持库服务 | 启动时 `migrate up` 至最新；发布回滚=回滚旧镜像 tag + `migrate ... down 1`（rollback 窗 15min） | O1 + NF§7.1 回滚行 |

> 每库角色拆分（least-privilege per-service role）列 P2；v0.2 单机共享角色可接受（O1）。

## 3. NATS

| 键 | 默认值 | 必填? | 属主服务 | 说明 | 来源 |
|---|---|---|---|---|---|
| `NATS_URL` | `nats://nats:4222` | | 全部 Go 服务 + forge-worker | JetStream；stream/consumer 由各服务启动幂等 ensure（EW D2/D3） | HF§3 + CFG + EW§2 |

> stream 参数（MaxAge 7d / Duplicates 2m / AckWait 30s·90s / MaxDeliver 5 / Backoff [1s,5s,30s,2m]）与 outbox relay 参数（200ms 轮询/批 100/已投保留 7d）是 **event_wire_spec 锁定的 spec 常量，不入 .env**（见 §15）。

## 4. 对象存储

| 键 | 默认值 | 必填? | 属主服务 | 说明 | 来源 |
|---|---|---|---|---|---|
| `MINIO_ENDPOINT` | `http://minio:9000` | | nailforge、entitlement、forge-worker | S3 兼容**内部操作**端点（put/get/head/ensure-bucket）；artifact blob（skill bundle + nail_pack）单 bucket | SC§2.2 + O1 推导 |
| `MINIO_PUBLIC_ENDPOINT` | 空（=回退 `MINIO_ENDPOINT`） | ✓(生产) | nailforge、entitlement（presign 方）；forge-worker 仅透传 | **presign 专用公网端点**（SigV4 签名含 host，浏览器侧 host 必须与签名一致，事后改写不可行）；生产=`https://$STORAGE_HOST`（Caddy storage 站点反代 minio:9000，path/query/Host 原样透传）；空值回退内网端点（dev/test 单端点兼容）。只许 `scheme://host[:port]` 无 path（minio-go 无 base-path 支持，启动校验拒绝） | OPEN_ISSUES §7.5 |
| `MINIO_ACCESS_KEY` | — | ✓ | 同上 | 签发凭证与热钱包私钥同级保护；最小权限（worker: Put；签 URL 方: Get/Head） | SC§2.2 + SD 水域 6 |
| `MINIO_SECRET_KEY` | — | ✓ | 同上 | 同上 | SC§2.2 |
| `MINIO_BUCKET` | `windborne-artifacts` | | 同上 | 逻辑 key 不含 bucket/region/provider（可整体迁移） | SD 水域 1 + O1 推导 |
| `SIGNED_URL_TTL` | `10m` | | entitlement（buyer）、nailforge（owner） | 下载签名 URL 短窗；过期前端静默重签 | NF§7.1 |

## 5. gateway（:8080）

| 键 | 默认值 | 必填? | 属主服务 | 说明 | 来源 |
|---|---|---|---|---|---|
| `GATEWAY_HTTP_ADDR` | `:8080` | | gateway | compose 注入为容器内 `HTTP_ADDR`；仅 front-proxy 发布宿主机端口（edge/internal 双网，S4） | SC§1 + CFG |
| `GATEWAY_JWT_PUBLIC_KEYS` | — | ✓ | gateway | Ed25519 验签公钥列表（PEM，最多 2 把并存供轮换；JWT header `kid` 选钥）。编码=`<kid>:<base64(PEM)>` 逗号分隔（本表裁定，站主可改） | S1/S7 |
| `RATE_LIMIT_GLOBAL` | `100` | | gateway | req/min/IP 全局限流（D0），429+Retry-After | S6 |
| `RATE_LIMIT_LOGIN` | `5` | | gateway | req/min/IP 登录族端点限流 | S6 |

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
| `RESERVATION_TTL` | `15m` | | account | 预留 TTL，sweeper 过期释放并发 `CreditsReleased{cause=ttl_sweep}`；✅④C19 裁决: 不上续约，15m 覆盖 p95，接受偶发 ttl_release | SD④C19 + NF§7.1 |
| `RESET_TOKEN_TTL` | `30m` | | account | 密码找回一次性令牌时效（O10 operator 签发 + S11.2 邮箱自助链共用） | O10/S11 |
| `SMTP_HOST` | — | prod ✅ | account | 邮箱自助找回发信通道（S11.2）；dev 未配置 → 重置码落 INFO 日志（仅 dev，prod 永不落日志） | S11 |
| `SMTP_PORT` | `587` | | account | STARTTLS | S11 |
| `SMTP_USER` | — | prod ✅ | account | 发信账号 | S11 |
| `SMTP_PASS` | — | prod ✅ | account | 发信密码/授权码 | S11 |
| `SMTP_FROM` | — | prod ✅ | account | From 头；缺省取 `SMTP_USER` | S11 |

## 7. commerce（:8082）

| 键 | 默认值 | 必填? | 属主服务 | 说明 | 来源 |
|---|---|---|---|---|---|
| `COMMERCE_HTTP_ADDR` | `:8082` | | commerce | → 容器内 `HTTP_ADDR` | SC§1 |

> commerce 无其它专属键：下单 provider 由请求体传入（O5），价格/折扣档在 products seed（含 `grant_spec` 列，O7），placed 兜底 expire sweep 周期为代码常量（P§1.7-d 注）。

## 8. payment（:8083）

| 键 | 默认值 | 必填? | 属主服务 | 说明 | 来源 |
|---|---|---|---|---|---|
| `PAYMENT_HTTP_ADDR` | `:8083` | | payment | → 容器内 `HTTP_ADDR`；webhook 公网入口走 front-proxy→gateway raw 反代（S4），`/webhooks/wechat` 为 **GET**（O12/P§1.5 X3） | SC§1 |
| `VMQ_BASE_URL` | — | ✓ | payment | V免签部署地址（vmqphp 自托管，部署归属见 ops_and_deploy.md） | P§1.0 + CFG |
| `VMQ_KEY` | — | ✓ | payment | V免签通讯密钥（md5 验签共享秘密）；绝不入库/日志/前端。✅已裁决 旧名 `VMQ_COMM_KEY` 作废（§14-1） | P§1.0 + CFG |
| `BTCPAY_URL` | — | ✓ | payment | BTCPay Server 基址。✅已裁决 以骨架键名为准，P§2.1 行文 `BTCPAY_BASE_URL` 归一至此（§14-2） | CFG + P§2.1 |
| `BTCPAY_STORE_ID` | — | ✓ | payment | Greenfield store id | P§2.1 + CFG |
| `BTCPAY_API_KEY` | — | ✓ | payment | 权限最小集 cancreateinvoice+canviewinvoices（+bootstrap webhooks）；鉴权头 `Authorization: token …` | P§2.1 + CFG |
| `BTCPAY_WEBHOOK_SECRET` | — | ✓ | payment | webhook 创建仅返一次的 secret；`BTCPay-Sig` HMAC-SHA256 raw-body 验签 | P§2.1/§2.3 + CFG |
| `BTCPAY_SPEED_POLICY` | `LowMediumSpeed` | | payment | TRON 重映射 ≥12 块（≈36s）；可改 `MediumSpeed`（≥6 块） | P§0.2/§2.2 |
| `FX_USDT_CNY` | `6` | | payment | 固定汇率 1 USDT = ¥6；USDT expected = `round(rmb/6, 6dp) + δ` | SC§3.4 |
| `INTENT_TTL_CNY` | `5m` | | payment | **仅 tx1 暂值/回退**：CNY 轨权威 TTL 跟随 createOrder 响应 `timeOut`（V免签后台配置，默认 5min），tx2 以 `date+timeOut*60s` 覆写，payment 不另设权威常量（P4） | P§0.2/§1.1/§1.7 |
| `INTENT_TTL_USDT` | `30m` | | payment | = invoice `expirationMinutes:30`（逐票覆盖店铺默认）；USDT intent TTL | P§0.2/§2.2 |
| `PROVIDER_POLL_INTERVAL` | `30s` | | payment | provider_poll_reconciler 周期（webhook 是加速器，poller 是地板，P3） | P§0.2/§5.1 |
| `AMOUNT_LOCK_GRACE` | `24h` | | payment | δ 槽释放后不复用宽限期；与 BTCPay monitoringExpiration 1440min 对齐 | P§0.2/§4.1 |

## 9. nailforge-control（:8085）

| 键 | 默认值 | 必填? | 属主服务 | 说明 | 来源 |
|---|---|---|---|---|---|
| `NAILFORGE_HTTP_ADDR` | `:8085` | | nailforge-control | → 容器内 `HTTP_ADDR` | SC§1 |
| `FORGE_TOKEN_BUDGET` | `400000` | | nailforge（L0 粗闸）+ forge-worker（L1 累计硬闸） | 单锻全程累计 token 上限 | R4 |
| `ATOM_MAX_TOKENS` | `32000` | | forge-worker | 单原子 max_tokens 截断 | R4 |
| `TOKEN_GATE_BASE_TOKENS` | `150000` | | nailforge | L0 粗闸固定开销估值（实测后校准） | R4 |
| `TOKEN_GATE_INPUT_FACTOR` | `50` | | nailforge | L0 粗闸输入放大系数：`est = BASE + ceil(chars/2)×FACTOR` | R4 |
| `INTENT_MAX_CHARS` | `4000` | | nailforge | D2 形态闸，超 → 400 INTENT_TOO_LONG | R4 |
| `FREE_FORGE_TOKEN_BUDGET` | `400000` | | nailforge + forge-worker | 首免线累计上限（≤ 付费线；v0.2 同值） | R4 |
| `MAX_REFORGE` | `3` | | forge-worker | fire⇄earth 质量回炼上限；==上限 → escalate | R4/R5 |
| `ENGRAVE_GRACE` | `60s` | | nailforge | reconcile-sweeper 补偿宽限（skills_landed=false 扫描谓词） | R3 |
| `ACCEPT_DEADLINE` | `5m` | | nailforge | 受理看门狗：pending 超时 → billing-state 回查 → rejected/release | R3 |
| `QUEUE_DEADLINE` | `15m` | | nailforge | 受理看门狗：queued 超时（enqueue 丢失）→ failed(enqueue_lost) | R3 |
| `MAX_ACTIVE_SESSIONS_PER_ACCOUNT` | `3` | | nailforge | 活跃会话配额，超 → 429 TooManyActiveSessions | SD④C18 |
| `EMBEDDING_URL` | 空 | | nailforge-control | embedding 服务基址（compose 服务名 `http://embedding:80`，TEI `/embed` 协议）；**空=语义通道禁用**，检索/入料走纯 FTS（启动 INFO 登记） | forge_order_loop_spec §9 |
| `EMBEDDING_MODEL` | `BAAI/bge-m3` | | nailforge-control | embedding 模型标识（落库 `materials.embedding_model` 供模型升级重算判定） | forge_order_loop_spec §9 |
| `EMBEDDING_DIM` | `1024` | | nailforge-control | 向量维度，须与 forge-0005 `vector(1024)` 列一致；服务返回维度不符 → 该次调用判错并降级 | forge_order_loop_spec §9 |

## 10. forge-worker

| 键 | 默认值 | 必填? | 属主服务 | 说明 | 来源 |
|---|---|---|---|---|---|
| `DEEPSEEK_BASE_URL` | `https://api.deepseek.com` | | forge-worker | 不带 `/v1`（别名未验证不用） | P§3.1 |
| `DEEPSEEK_KEYS` | — | ✓ | forge-worker | **逗号分隔 key 池**（序即 key#0,key#1）；v0.2 = 2 把**异源**（不同账号）key——同账号多 key 不扩容（账号级并发限制，X12） | P§3.4/P7 |
| `DEEPSEEK_MODEL` | `deepseek-v4-flash` | | forge-worker | v0.2 默认模型；旧别名 `deepseek-chat/deepseek-reasoner` 2026-07-24 停用（X11），新代码禁用 | P§3.2/§3.4 |
| `RELAY_MAX_INFLIGHT_PER_KEY` | `4` | | forge-worker | 每 key 本地信号量（保守闸非上游镜像）；调度 least-loaded；429 换 key / 5xx 同 key 退避 | P§3.4/P7 + SD④C18 |
| `LLM_TIMEOUT_S` | `900` | | forge-worker | 单原子 LLM 调用 wall-clock 上限（秒） | SD④C19 |
| `PRICE_CARD` | 内置 §3.2 价卡（`as_of=2026-06-10`） | | forge-worker | versioned price card（JSON 路径或内联）；cost_usd = cache hit/miss/输出分段×价卡，落 forge_steps.detail；上线前复查 pricing 页 | P§0.2/§3.2/§3.3 |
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
| `ADMIN_URL` | `http://admin:8087` | | gateway | mesh 路由 `/v1/feedback` 目标；gateway 永不路由 `/admin/**` | admin_console_spec §3 |
| `GRAFANA_ADMIN_PASSWORD` | — | ✓(部署层) | grafana 容器 | Grafana 登录口令；宿主仅回环发布 `127.0.0.1:3001`，SSH 隧道访问 | admin_console_spec §5 |

> admin 进程同时读取既有键 `DEEPSEEK_KEYS`（仅做掩码展示：idx/sha256 前 8 hex/尾 4 位，明文绝不出响应/日志）与全局 `INTERNAL_TOKEN`。

## 11. 告警

| 键 | 默认值 | 必填? | 属主服务 | 说明 | 来源 |
|---|---|---|---|---|---|
| `TELEGRAM_BOT_TOKEN` | — | ✓ | alert 转发器（Alertmanager webhook，容器清单见 ops_and_deploy.md） | 单用户站无 on-call：page/ticket 一律推送站主本人 Telegram（④C22 降级裁决落地） | SD④C22 + ops_and_deploy §3.2 |
| `TELEGRAM_PAGE_CHAT_ID` | — | ✓ | 同上 | page 级告警目标会话 id（默认可与 `TELEGRAM_TICKET_CHAT_ID` 同值） | ops_and_deploy §3.2 |
| `TELEGRAM_TICKET_CHAT_ID` | — | ✓ | 同上 | ticket 级告警目标会话 id（默认可与 `TELEGRAM_PAGE_CHAT_ID` 同值） | ops_and_deploy §3.2 |

## 12. 备份

| 键 | 默认值 | 必填? | 属主服务 | 说明 | 来源 |
|---|---|---|---|---|---|
| `BACKUP_DIR` | `./backups` | | 备份 job（cron 容器/宿主 cron，归 ops_and_deploy.md；G-32 例行备份引用本键） | pg_dump 落点 `backups/<db>_<ts>.dump`；credits/钱面表破坏性迁移前必须**停容器冷备**（MEMORY 数据保护规则） | MP§8 + HF§3 data_protection |
| `BACKUP_RETENTION_DAYS` | `30` | | 同上 | 备份保留期；与 forge_commit_intents 收敛行保留 30d「冷备期」对齐 | MP§8 + R8/SD④C21 |

## 13. P1/P2 预留键（v0.2 不读取，列名先占坑防漂移）

| 键 | 阶段 | 说明 | 来源 |
|---|---|---|---|
| `TRON_HOT_WALLET_PRIVATE_KEY` | P1 | payout 签名；小额热钱包 only；与 MINIO 凭证同级保护 | SC§2.2 + HF§3 |
| `WIND_IDLE_TIMEOUT` / `WIND_HARD_TIMEOUT` | P1 | `10m` / `30m`；多轮澄清启用后生效（v0.2 wind one-shot） | SD④C17 |
| `CLARIFY_MAX_TURNS` | P1 | `8`；澄清轮数上限 | SD④C17 |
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
| 11 | `TELEGRAM_CHAT_ID`（§11 旧单键） | **`TELEGRAM_PAGE_CHAT_ID` + `TELEGRAM_TICKET_CHAT_ID`**（双键，默认可同值） | ✅已裁决 ops_and_deploy §3.2（page/ticket 双 channel 收口） |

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
| `SMTP_*` 五键 | 可指生产同源或测试邮箱 | 找回邮件链路验证 |
| `STAGING_BASE_URL` | `http://<host>:8080` | 仅 `staging_goldline.sh` 读取（shell env，不进服务容器） |
| `TELEGRAM_*` 三键 | **不配** | staging 通道 = Discord（§8.3），Telegram 模板不挂载 |

---

> **DoD（G-31 验收）**：① `.env.example` 可由本表逐行生成且每键有来源指针；② 骨架 `config.go` 扩展时键名只允许取自本表（CI grep 漂移闸可选）；③ TECH_DESIGN §8 的 `§config` 悬空引用改指本文（回写归 B6 文档对齐行）；④ handoffs §3 secrets_to_provision 与 §14 冲突清单对齐（W18 已含 VMQ 行，其余随 B6 回写）。
