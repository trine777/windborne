# Windborne · 运维与部署规格 (Ops & Deploy Spec) · v0.2

> **地位**：部署/启动/观测/备份/外呼数值/测试编排/nail_pack 制备的**唯一权威**。
> 关闭缺口：**G-29**（观测栈部署）/ **G-30**（部署方式矛盾）/ **G-32**（例行备份）/ **G-35**（外部依赖 mock）/ **G-39**（worker CI）/ **G-40**（E2E 编排）/ **G-43**（外呼数值）/ **G-45**(启动顺序) / **G-65**（nail_pack 制备链）。
> 本波裁决落点：**O1**（部署定稿）→ §0；**O2**（并发控制）→ §5.3；**O11**（nail_pack 制备）→ §7。
> 与既有文档关系：compose 组件清单以本文 §1 为准（TECH_DESIGN §8 的一行清单作废）；JetStream 拓扑/启动 ensure 语义引用 `event_wire_spec.md` §2/§6 不重写；**告警语义/expr/指标名以 `observability_spec.md` §1/§4 为唯一权威（✅本专项收口，原 §3.4 已并入彼文），通道与部署归属以本文 §3 为准**。

---

## §0 部署裁决（O1 · 关 G-30）

### 0.1 裁决全文 ✅已裁决（O1）

- **v0.2 = 单机 docker compose 定稿**。不引入 k8s、不引入多副本、不引入流量切分器。
- **k8s / canary 降 P2**：`backend_eng_spec.md` §6.3 的 canary 步进 `[1,5,25,50,100]`、`auto_rollback_trigger`、`kubectl rollout undo` 话术**全部降级为 P2 预案**，v0.2 不实现、CI 不设 canary 闸（`be_spec_contract.yaml` 的 `pre-deploy-canary.sh` 硬闸同步作废为 P2，见 §0.3 回写指针）。
- **发布流程（v0.2 · ✅R2-5 五步，staging 金线闸前插；✅2026-06-12 脚本化为 `scripts/release.sh`，agent 可执行——见 §9）**：
  1. `make release TAG=$(git rev-parse --short HEAD)` —— 多阶段 Dockerfile（`ARG SERVICE`）构建全部新镜像并打 git-sha tag；
  2. **staging 金线闸（✅R2-5 新增，规格见 §8）**：候选 tag 先滚 staging（`.env.staging` 的 `IMAGE_TAG`），跑 `scripts/staging_goldline.sh` 金线清单（GL-1..GL-5）**全绿**才允许进入第 3 步；任一红 → 修复重打 tag 重入。结果（含逐项明细）推 Discord webhook；
  3. 更新生产 `.env` 中 `IMAGE_TAG` → `docker compose up -d` —— compose 按服务**滚动替换**（逐容器重建，单服务停机窗 = 秒级）；
  4. 发布验证：全服务 `/healthz` 绿 + 冒烟（登录→`GET /v1/products`→`/metrics` 抓取一轮无缺指标）；
  5. **出错回滚**：`IMAGE_TAG` 回写旧 git-sha → `docker compose up -d`（✅脚本化 `scripts/rollback.sh`，旧 tag 自动存于 `.env.image_tag.prev`）；若新版包含 contract 迁移且需回退 schema → `migrate -path migrations/<svc> -database $DSN down 1`（执行前确认 §4 冷备已存在）。回滚时限目标 **≤15min**（维持 backend_eng_spec §6.3 的 PR-BE-SPEC-08 约束，月度演练保留——演练载体见 §9 agent 巡检目录）。
  - 五步的脚本载体与 OPS_STEP/exit-code 契约 = `scripts/release.sh` / `scripts/rollback.sh`；操作剧本 = `docs/ops/runbooks/{release,rollback}.md`。
- **不在 compose 内的必备外部件**（部署归属，关 G-30 第 4 点）：
  - **V免签服务端（vmqphp，自托管 PHP）+ 监控 App**：跑在站主既有独立宿主 + 安卓手机上，对 windborne 而言是外部系统（契约见 payment_integration_spec §1）；存活由 `vmq_monitor_state` 探针监控（§3.2）。
  - **BTCPay Server**：官方 docker 栈，跑在**独立 VPS**（资源重，与业务机隔离）；windborne 只持 URL + API key + webhook secret。
  - 记忆系统 / 世界模型容器：站主既有部署，不归本 compose（数据保护规则见 §4.4）。

### 0.2 镜像与工件

| 工件 | 方案 |
|---|---|
| Go 服务镜像 | 单 Dockerfile 多阶段，`ARG SERVICE` 编出对应二进制；运行层 distroless，二进制内嵌 migrations（embed FS）与 `healthcheck` 子命令（§1.3） |
| forge-worker 镜像 | `python:3.12-slim` + `uv sync --locked`（uv.lock 入库，§6.4） |
| web 镜像 | Next.js standalone 输出，`node:22-alpine` |
| compose 文件 | `deploy/docker-compose.yml`（基底）+ `deploy/compose.prod.yml`（**✅2026-06-12 生产加固 override**：全服务 mem_limit/cpus + postgres 调优，参数按 capacity_assessment §4.1 推荐宿主规格标定；scripts/Makefile 的生产命令已统一叠加）+ `deploy/compose.test.yml`（E2E，§6.3）；`.env` 权限 600（SECURITY_DESIGN S7） |
| 任务入口 | `Makefile`：`up / down / release / migrate-<svc> / backup / ci`（§6.5） |

### 0.3 回写指针（本节作废/降级的既有话术）

| # | 文件·位置 | 旧话术 | 处置 |
|---|---|---|---|
| OD-W1 | `backend_eng_spec.md` §6.3 | canary [1,5,25,50,100] + kubectl rollout undo | 标注「✅已裁决 O1 → ops_and_deploy §0，v0.2 单机 compose，canary 降 P2」 |
| OD-W2 | `eng_spec/handoffs.md` §3 canary_and_rollback | 同上 | 同上 |
| OD-W3 | `eng_spec/be_spec_contract.yaml` pre-deploy-canary 闸 | 强制 deploy/canary.yaml | 闸降 P2（v0.2 改查 §0.1 发布流程四步存在性） |
| OD-W4 | `archive/design/TECH_DESIGN.v0.1.md` §8 编排行 | 「postgres + nats + 5 服务 + web」 | 已归档；以 ops_and_deploy §1 服务清单为准 |
| OD-W5 | `services/payment/tech_design.md` §7.4 等 L3 部署节 | 「compose 起步、k8s-ready」两可 | 标注 O1 指针 |

---

## §1 compose 拓扑（关 G-30 清单面）

### 1.1 双网定义（SECURITY_DESIGN S4 落地）

- `edge`：**front-proxy / web / gateway / minio** 四者。✅已裁决（S4 补正）：S4 原文「edge 仅 front-proxy + gateway」补入 **web**——`/` → web 反代要求同网；web 不入 internal（浏览器与 SSR 均经 front-proxy 同域调 API）。**minio 入 edge 系 2026-06-12 §7.5 修复增补**：front-proxy storage 站点（`STORAGE_HOST` 子域）反代 minio:9000 承载签名下载，可达性仍由 SigV4 presign 短窗签名把门（未签名/过期请求 MinIO 直接拒绝）。
- `internal`：gateway + 全部后端服务 + postgres + nats + minio + 观测栈。**普通 bridge 网络**（「隔离」指无宿主端口映射，不禁出网——payment 要外呼 VMQ/BTCPay、forge-worker 要外呼 DeepSeek）。
- **只有 front-proxy 发布宿主端口（80/443）**；其余服务零宿主映射。`/internal/**` 与 `/metrics` 均不在 front-proxy 路由白名单（主站 `/`、`/v1/*`、`/me/*`、`/webhooks/*`；storage 子域整站 → minio:9000，§7.5）内 → 公网不可达。storage 站点反代**不得改写 path/query/Host**（SigV4 签名三者全覆盖，Caddy reverse_proxy 默认透传即正确）。部署前置：`STORAGE_HOST` 需在 DNS 配 A/CNAME 记录指向同一宿主，并与服务侧 `MINIO_PUBLIC_ENDPOINT` host 保持一致。

### 1.2 服务清单表（v0.2 闭集）

| 容器 | 镜像 | 网络 | 容器端口 | healthcheck | depends_on（condition） |
|---|---|---|---|---|---|
| front-proxy | caddy:2 | edge + 宿主 80/443 | 80/443 | 无（进程存活即健康，restart 兜底） | web, gateway, minio（started）；env 注入 `PUBLIC_HOST`/`STORAGE_HOST` |
| web | windborne/web:$TAG | edge | 3000 | `wget -qO- http://localhost:3000/` | — |
| gateway | windborne/gateway:$TAG | edge + internal | 8080 | `/app/gateway healthcheck`（§1.3） | account…nailforge-control（started，尽力序） |
| account | windborne/account:$TAG | internal | 8081 | `/app/account healthcheck` | postgres, nats（healthy） |
| commerce | windborne/commerce:$TAG | internal | 8082 | `/app/commerce healthcheck` | postgres, nats（healthy） |
| payment | windborne/payment:$TAG | internal | 8083 | `/app/payment healthcheck` | postgres, nats（healthy） |
| entitlement | windborne/entitlement:$TAG | internal | 8084 | `/app/entitlement healthcheck` | postgres, nats, minio（healthy） |
| nailforge-control | windborne/nailforge:$TAG | internal | 8085 | `/app/nailforge healthcheck` | postgres, nats（healthy） |
| forge-worker | windborne/forge-worker:$TAG | internal | 8090（healthz+metrics） | `python -m worker.healthcheck` | postgres, nats, minio（healthy） |
| admin | windborne/admin:$TAG | internal | 8087 | `/app/admin healthcheck` | postgres（healthy）——**不接 NATS**（admin_console_spec §1） |
| postgres | pgvector/pgvector:pg17（**✅2026-06-12 换镜**，自 postgres:17，同 17 大版本数据卷直接兼容；pgvector 扩展由 init.sh 在 forge_db 建） | internal | 5432 | `pg_isready -U windborne` | — |
| embedding（**✅2026-06-12 增补**） | ghcr.io/huggingface/text-embeddings-inference:cpu-1.2（BGE-M3，CPU 推理） | internal | 80 | 无（**有意不设**：可选依赖，nailforge-control 不 depends_on 它；不可达=检索/入料降级纯 FTS，见 forge_order_loop_spec §9） | — ；模型权重缓存卷 `embedding-model-cache:/data`（首启拉模型 ~2.3GB，须放行外网） |
| nats | nats:2-alpine（启动参数 `-js`） | internal | 4222 / 8222(monitor) | `wget -qO- http://localhost:8222/healthz` | — |
| minio | minio/minio | internal + edge（§1.1 §7.5 增补） | 9000 / 9001(console) | `curl -f http://localhost:9000/minio/health/live` | — |
| prometheus | prom/prometheus | internal | 9090 | `wget -qO- http://localhost:9090/-/healthy` | — |
| alertmanager | prom/alertmanager | internal | 9093 | `wget -qO- http://localhost:9093/-/healthy` | — |
| grafana（**✅已落地** 2026-06-12） | grafana/grafana:11.4.0 | internal + 宿主回环 `127.0.0.1:3001` | 3000 | `wget -qO- http://localhost:3000/api/health` | prometheus（started）；provisioning 入仓 `deploy/observability/grafana/` |
| loki + promtail（**P1**） | grafana/loki, grafana/promtail | internal | 3100 | — | — |

- **postgres 单实例 7 库**：`account_db / commerce_db / payment_db / entitlement_db / forge_db / forge_worker_db / admin_db`（database-per-service 落在同一实例，init 脚本 `deploy/postgres/init.sh` 建库建角色——用 .sh 而非 .sql 是为注入 `POSTGRES_PASSWORD` 环境变量，**须保持可执行位**）。`admin_db` 系 2026-06-12 增补：init.sh 仅首次卷初始化执行，**存量部署升级须手工** `CREATE DATABASE admin_db OWNER windborne;`。
- **outbox-relay 不是独立容器**：每服务内嵌 goroutine（event_wire_spec §3），SCOPE §2.1 的「One per service or embedded」就此收口为 embedded。✅已裁决
- 全部容器 `restart: unless-stopped`。
- grafana / loki 访问面：grafana 例外地发布**宿主回环端口** `127.0.0.1:3001`（仅本机可达，站主经 SSH 隧道访问；自带登录，口令 `GRAFANA_ADMIN_PASSWORD`）——对「仅 front-proxy 发布端口」的有意偏离，公网仍不可达。loki/prometheus/alertmanager 不发布宿主端口。admin 管理面（`/admin/**`，`X-Admin-Token`）同理走 SSH + 内网 curl，Caddy/gateway 均不路由。

### 1.3 healthcheck 语义 ✅已裁决（关 G-45 ②）

- `/healthz` = **liveness**（进程自检：HTTP 栈活、配置已加载），**不探 DB/NATS 下游**——单机 compose 无流量编排，readiness 不单列；下游故障由运行时错误处理（gateway 即时 503）+ §3 告警暴露。
- payment `/healthz` 响应体**可附** `vmq_state` 字段（payment_integration_spec §1.4 的可选下游探针），但不影响 200。
- Go 镜像为 distroless 无 shell：healthcheck 用二进制自带 `healthcheck` 子命令（对 localhost 自身 `/healthz` 发 GET，非 200 退出 1）。

---

## §2 启动顺序契约（关 G-45）

### 2.1 Go 服务统一启动序

每个 Go 服务 main.go 启动序固定为：

```
1. 加载 env 配置（缺必填键 → exit 1，日志列出缺键名）
2. ping 自库 DSN：1s 间隔重试 ≤30 次 → 仍失败 exit 1
3. golang-migrate up（embed 迁移，golang-migrate 自带 pg advisory lock；单副本无并发竞争）
   → 迁移失败 exit 1（绝不带着半套 schema listen）
4. connect NATS：1s 间隔重试 ≤30 次 → 仍失败 exit 1
5. ensure JetStream 拓扑（shared/bus，event_wire_spec §6）：
   EnsureStream(自有流) → EnsureStream(所订阅流) → EnsureConsumer(自有 durables)
   （全部 CreateOrUpdate 幂等；双方 ensure 消除启动顺序依赖，event_wire_spec §2.1）
6. 启动 outbox relay + durable 消费循环 + 后台 sweeper（周期见 §5.4）
7. listen :port
```

- **失败语义 ✅已裁决**：DB/NATS 在重试窗内不可用 → **启动失败退出（exit 1）**，不退避等待挂起；由 compose `restart: unless-stopped` 兜底重拉。理由：fail-fast 让 compose 状态面如实反映故障，避免「活着但残废」的中间态。
- **migrate down 永不自动执行**：仅人工回滚（§0.1 步骤 4），且受 §4.4 冷备规则约束。
- gateway 例外：无 DB 无 NATS，步骤 2-6 跳过（仅验 `GATEWAY_JWT_PUBLIC_KEYS` 可解析）；下游不可达属运行时 502/503。
- web / front-proxy：无启动依赖。

### 2.2 forge-worker（Python）启动序

> **⚠️ 实现偏离登记（2026-06-11 ✅backend）**：v0.2 实际实现为 **Go 无状态 worker**（`backend/cmd/forge-worker`，与六服务同一 Dockerfile/镜像链）。无 LangGraph checkpointer、**不连 forge_worker_db**（库仍由 init 脚本预建保留 expand 位）；断点恢复 = JetStream redelivery + 控制面 billing-state 预检（commit 已落则跳过，幂等回调兜底 at_most_one_charge）。本节 Python 启动序与 §6.4 Python CI 跑道保留为 P1 升级预案；Go worker 的 CI 并入 Go 跑道（`make ci`）。下文为原 Python 设计：

```
1. 加载 env（DEEPSEEK_KEYS / NATS_URL / FORGE_WORKER_DB_DSN / MINIO 凭据 / 控制面回调地址 + INTERNAL_TOKEN）
2. ping forge_worker_db（checkpointer 库）：1s × ≤30 → 失败 exit 1
3. PostgresSaver.setup()（LangGraph 内置幂等建表 = worker 的"迁移"）
4. connect NATS：1s × ≤30 → 失败 exit 1；ensure FORGE_JOBS stream（与控制面双方幂等 ensure，event_wire_spec §2.1）
5. pull consume `forge-jobs-worker` durable（AckWait 90s，event_wire_spec §2.2）
```

minio 不可达不阻启动（artifact 上传在锻造尾段，失败走 `artifact_upload_failed` 既有路径）。

### 2.3 depends_on 与本契约的关系

compose `depends_on(condition: service_healthy)` 只是**首启加速器**（减少无谓重启循环）；权威语义是 2.1/2.2 的进程内重试+fail-fast。两者并存不冲突。

---

## §3 可观测栈（关 G-29）

### 3.1 Prometheus scrape 配置表

`deploy/observability/prometheus/prometheus.yml`，全局 `scrape_interval: 15s`。**每服务暴露 `GET /metrics`（prometheus 文本格式）于自身主端口**——/metrics 与 /healthz 同属运维端点，**不进 api_spec 业务端点表**，权威登记处即本表。✅已裁决

| job | target（internal 网内 DNS） | 说明 |
|---|---|---|
| gateway | gateway:8080 | front-proxy 路由白名单不含 /metrics → 公网不可达 |
| account | account:8081 | |
| commerce | commerce:8082 | |
| payment | payment:8083 | 含 `vmq_monitor_state` gauge（payment 内置 60s getState 探针，payment_integration_spec §1.4） |
| entitlement | entitlement:8084 | |
| nailforge-control | nailforge-control:8085 | |
| forge-worker | forge-worker:8090 | python prometheus_client，与 /healthz 同端口 |
| minio | minio:9000（`/minio/v2/metrics/cluster`） | `MINIO_PROMETHEUS_AUTH_TYPE=public`（仅 internal 网，可接受） |
| prometheus / alertmanager | 自身 | 自监控 |

- **v0.2 不抓 NATS、不抓 postgres**：事件链路两端已由应用侧 `outbox_*` / `dead_events_total` 覆盖（event_wire_spec §4.5）；`prometheus-nats-exporter` / `postgres_exporter` 列 P1。✅已裁决
- **OTel Collector v0.2 不部署** ✅已裁决：backend_eng_spec §5.3 的 trace 体系保留 traceparent 传播 + `trace_id` 入结构化日志，**export/可视化（Tempo/Jaeger）延 P1**。G-29 所指「collector 部署缺位」以此收口：v0.2 诚实地只做日志关联。

### 3.2 Alertmanager 路由 ✅已裁决（2026-06-12 通道改 **Discord**，作废 Telegram；pagerduty/slack 话术更早作废）

`deploy/observability/alertmanager/alertmanager.yml`，用原生 `discord_configs`（Alertmanager ≥v0.25 支持，compose 钉 `prom/alertmanager:v0.28.1`）：

| severity | 通道 | 参数 |
|---|---|---|
| `page` | Discord webhook，title 前缀 `[prod][PAGE]` | `repeat_interval: 30m`，全天候 |
| `ticket` | Discord webhook（同一 webhook），title 前缀 `[prod][ticket]` | `group_wait: 5m`，`repeat_interval: 24h` |

backend_eng_spec §5.4 channel 列的 `pagerduty`/`slack` **逐字作废**，原 Telegram 三键（`TELEGRAM_BOT_TOKEN`/`TELEGRAM_PAGE_CHAT_ID`/`TELEGRAM_TICKET_CHAT_ID`）**作废**（config_reference §14 #12），severity 分级（page/ticket）原样保留。配置仅单键 `DISCORD_WEBHOOK_URL` 入 `.env`（S7 清单同步）；alertmanager 无原生 env 展开，由 compose entrypoint sed 渲染 `__DISCORD_WEBHOOK_URL__` 占位符（与 staging §8.3 同机制）。消息模板带 alertname / severity / summary（如有）/ runbook / `env: prod` 标识。通道实测命令 = production_launch.md §7.2。

### 3.3 告警规则文件归属

`deploy/observability/prometheus/alerts/*.yml`，规则语义**不在本文重写**——全站告警合并总表（expr/severity/channel/runbook 逐行）= `observability_spec.md` §4（A1-A33，✅本专项收口；A31-A33 relay 系 2026-06-12 增补）；下表为**文件归档位**与历史来源备查：

| 文件 | 规则来源 |
|---|---|
| `core_http.yml` | backend_eng_spec §5.4：http_5xx_rate, http_p99_latency |
| `wallet.yml` | backend_eng_spec §5.4 + SCOPE §7.2：late_commit_rejected, reservation TTL releases spike |
| `payment.yml` | payment_integration_spec §5.6 全套（provider_poll_*, payments_intent_failed_provision_total, `vmq_monitor_state != 1` for 2m → page）+ backend_eng_spec §5.4：payment_quarantine, payout_failed, hot_wallet_low |
| `events.yml` | event_wire_spec §4.5：outbox_lag, dead_events_pending |
| `forge.yml` | SCOPE §7.2：forge cost spike, forge success drop + FORGE_DOMAIN_RESOLUTION R4：token gate 命中率 + payment_integration_spec §3.5：relay key 池（A31 401/402 摘除 page、A32 429 持续、A33 sem_wait 高） |

旧告警 `up{job="vmq_monitor"} == 0` 已由 payment_integration_spec §1.4 改为 `vmq_monitor_state != 1`（X 系修正），本表为部署落点。

### 3.4 指标命名收口表 → ✅已并入 `eng_spec/observability_spec.md` §1（本节留指针）

- 原本节四组命名裁决（`payment_quarantine_total{provider,kind}` / `wallet_reservations_total{kind,result}` / `forge_deepseek_cost_usd_total{phase}` / `forge_token_gate_rejected_total{gate=l0|l1}`）**已整体并入 observability_spec §1.8 别名作废表**（#1-#5），并扩展为全站指标注册表（observability_spec §1）。
- 自此**指标名/label 闭集/埋点位置的唯一权威 = observability_spec**；本文 §3 只管栈部署（scrape 表 §3.1、Discord 路由 §3.2、规则文件归档 §3.3、日志 driver §3.5）。
- CI 闸 `o11y_config_validate`（backend_eng_spec §6.3）的校验对象 = **observability_spec §1 注册表 + §4 告警索引** + 本文 §3.3 来源清单（部署落点）。

### 3.5 日志落点 ✅已裁决

- v0.2：slog JSON → stdout → docker `json-file` driver（`max-size: 50m, max-file: 5`，compose 全局 logging 配置）；查询用 `docker compose logs`。
- **loki + promtail + grafana 整组 P1**：backend_eng_spec §5.1 「stdout→loki, retention 30d」的 loki 落点降 P1，PII 红线（hash account id 等）不变、v0.2 即生效。

---

## §4 备份与恢复（关 G-32）

### 4.1 例行备份

| 对象 | 方式 | 调度 | 保留 |
|---|---|---|---|
| 6 业务库 | `scripts/backup_pg.sh`：逐库 `docker compose exec -T postgres pg_dump -Fc -U windborne <db> \| gzip > backups/<db>_<YYYYMMDD>.dump.gz` | 宿主 crontab `30 2 * * *`（nightly） | 30d（脚本尾 `find backups/ -name '*.dump.gz' -mtime +30 -delete`） |
| minio 数据目录 | `scripts/backup_minio.sh`：`tar -czf backups/minio_<YYYYMMDD>.tar.gz <minio-volume-path>`（artifact 为 immutable blob，热 tar 可接受） | 宿主 crontab `30 3 * * 0`（每周日） | 4 份滚动 |
| `.env` | **不进入普通 backup artifact**；如需备份，只做离线加密备份（站主掌握解密材料），恢复时人工回填到 `/home/ops/windborne/.env` | 变更即备 | — |

备份成败出口：脚本以 exit code + 最后写 `backups/.last_ok_<job>` 时间戳文件；prometheus `node`-less 环境下由 payment 域外的简单 textfile 方案延 P1，v0.2 失败由 cron Discord 脚本通知（`scripts/notify_discord.sh`，与 alertmanager 共用 `DISCORD_WEBHOOK_URL`）。

- **RPO**：例行 ≤24h；账本/金额类破坏性迁移点 RPO=0（§4.4 迁移前冷备）。
- **RTO 目标**：≤2h（单机重建：装 docker → 拉镜像 → 恢复 dump → 起 compose）。
- **secret 边界**：`backup_pg.sh`/`backup_minio.sh` 产物不得包含 `.env`、微信/BTCPay/SMTP/Discord/BSC 凭证或证书私钥；`.env` 丢失时按 production_launch §2 由站主重新提供并写入生产机，不从普通备份自动恢复。

### 4.2 恢复 runbook（✅2026-06-12 落地：脚本 `scripts/restore_pg.sh` + 剧本 `docs/ops/runbooks/restore_pg.md`；下列骨架保留为语义正本）

```
1. docker compose stop <受影响服务>          # 只停应用面，postgres 保持运行
2. docker compose exec -T postgres dropdb -U windborne <db>
   docker compose exec -T postgres createdb -U windborne <db>
3. gunzip -c backups/<db>_<date>.dump.gz | docker compose exec -T postgres pg_restore -U windborne -d <db>
4. 起服务（启动序自动跑 migrate up 对齐 schema 版本，§2.1）
5. 验证：/healthz 绿；账本不变量查询（credit_ledger 余额 == wallets.balance 重算——✅2026-06-12 脚本化 `scripts/credits_recon.sh`，见 §4.2c）；
   payment 库恢复后必跑一轮人工对账（poller 会自动追 24h 内在途单，更早的迟到单走
   payment_integration_spec §6 人工面）
6. minio 恢复：tar -xzf 回卷数据目录 → 重启 minio → entitlement 试签一个既有 asset_ref 下载验证
```

恢复演练并入 backend_eng_spec §6.3 的 monthly drill（回滚演练 + 恢复演练同窗执行）。

### 4.2c 资金/积分旁路核验（✅2026-06-12 站主指令「资金 积分核验，加个旁路验证」落地）

`scripts/credits_recon.sh [postgres容器名] [宽限分钟=5]`——**主交易路径之外的只读对账器**
（不挂任何写路径、不参与请求处理；docker exec psql 跨库查询），随时可跑、可进 cron。
八项不变量（出处：PRICING §1/§3、account_wallet DDL、forge_order_loop_spec §8）：

| # | 不变量 | 跨库 |
|---|---|---|
| I1 | `wallets.balance == Σ credit_ledger.delta`（逐账户账本守恒） | account |
| I2 | `wallets.reserved == Σ reservations(held,paid).amount` | account |
| I3a | credits_pack 订单(paid/fulfilled,超宽限) → recharge 账本行存在且**金额过折扣表重算** | commerce↔account |
| I3b | 反向：每条 recharge 账本行 → 已支付订单存在 | account↔commerce |
| I4a | committed(paid) 预留 ↔ forge_commit 账本行（同 ref、额=−delta） | account |
| I4b | done 炉次预留必 committed；failed/rejected 炉次不得 committed（多扣检测） | forge↔account |
| I5 | held 预留超 TTL+宽限仍未 sweep（释放器失职检测） | account |
| I6 | balance≥0、reserved≤balance（防绕应用直改库，DB CHECK 同义复核） | account |

输出每项 OK/MISMATCH+明细行，exit 0/1。宽限期参数吸收 paid→入账、终态→释放的异步窗口
（默认 5min，对账误报为零的前提）。restore 后验证（§4.2 第 5 步）与 staging 金线（§8）
均可直接调用。试运行于 R3 真数据（2 充值 + 2 扣费 + 1 缺料释放）全绿。

### 4.2b 原料场批量入料（一次性 + 续矿，2026-06-12 迁移落地）

生产形态：prod compose 起栈（forge_db 命名卷 + 启动序自动 migrate）后，**跑一次**
materials 导入；此后 forge_db 的例行 `backup_pg.sh` 备份即覆盖矿（materials 表随库
走 §4.1/§4.2，本地 `data/materials/` 只是入料中转，可丢弃重建，不单独备份）。

```
1. scripts/materials_sync.sh                 # NailForge 源 → 本地 git-ignored data/materials/
2. cd backend && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 \
     go build -o ../bin/materials-import-linux ./cmd/materials-import
3. docker run --rm --network <prod internal 网> \
     -v .../materials-import-linux:/materials-import:ro \
     -v .../data/materials:/data/materials:ro \
     -v .../docs/ops/materials_import_manifest.yaml:/manifest.yaml:ro \
     golang:1.25-alpine /materials-import --dir /data/materials --manifest /manifest.yaml \
       --endpoint http://nailforge-control:8085 --token "$INTERNAL_TOKEN"
4. 核对：psql forge_db 行数 vs --dry-run 预期；/internal/materials/search 抽查
```

幂等：服务端按 `(source, external_id)` upsert，重跑 = 覆盖更新；续矿（NailForge 侧
新采集）= 重跑 1→3。IP 分级与源头清单正本：`docs/ops/materials_import_manifest.{md,yaml}`。
compose.test 栈的导入只用于验证工具（`down -v` 即抛），不是持久形态。

### 4.3 异地备份（P1 可选）

`rclone` crypt remote（加密后同步 `backups/` → 任一廉价对象存储），`15 4 * * *` 增量。v0.2 最低线：人工定期把 `backups/` 拷至站主另一台机器。

### 4.4 破坏性操作冷备规则（维持，不变）

- 触及 `credit_ledger` / `wallets` / 金额行的 contract 迁移前**必须冷 pg_dump**（migration_plan §8 原样有效，本文不替代）。
- **记忆系统 / 世界模型数据**：任何清理/迁移必须**停容器冷备份**，不接受在线快照（MEMORY 数据保护规则，优先级最高）。

---

## §5 外呼超时 / 重试数值表（关 G-43）

### 5.1 外呼数值表（权威 · 各 L3 的 TBD 以此为准）

| 外呼 | 超时 | 重试 |
|---|---|---|
| VMQ `createOrder` | **10s** | 非幂等：请求内 ≤1 次（仅 retryable 错误，**必换 payId**，payment_integration_spec P5）；再失败 → `failed_provision` |
| VMQ `getOrder` | **5s** | 幂等读 ≤3；poller 语境失败仅 log，留下周期（§5.4） |
| VMQ `getState` | **5s** | 不重试（60s 周期探针，失败记 gauge 0/-1） |
| BTCPay 全部 REST | **15s** | invoice 创建=非幂等不自动重试（失败→`failed_provision`）；GET 查询=幂等读 ≤3 |
| DeepSeek `POST /chat/completions` | **connect 30s + read 900s**（流式长输出） | 全权归 payment_integration_spec §3.5 矩阵（5xx 同 key 1s/2s/4s ≤3；429 换 key；4xx 不重试；耗尽 → escalate(llm_unavailable)） |
| TRON wallet REST（P1 payout） | **5s** | 广播=非幂等不自动重试（payout poller 对账兜底）；查询读 ≤3 |
| 对象存储（minio S3 API） | **30s**（含传输） | PUT 幂等（同 key 覆盖）≤3；presign 为本地运算零外呼 |
| NATS JetStream publish（PubAck） | **5s** | 不在调用点重试——outbox relay 循环天然重发（行未标 sent 即重试，`Nats-Msg-Id` 去重，event_wire_spec §3） |
| 内部同步 REST（wallet reserve/commit/release、commerce→payment CreateIntent、`/internal/*` 读） | **5s** | 读 ≤3；写仅当幂等 by 幂等键（reserve/commit/release by `ref_no`）允许 ≤1 次重试 |
| gateway 反代上游 | read **30s**（兜底） | 不重试（保客户端语义） |

**重试纪律（全站统一）✅已裁决**：幂等读 = ≤3 次指数退避（250ms 起 ×2）；**非幂等写一律不自动重试**——靠幂等键重放或 poller/对账兜底（webhook 是加速器、poller 是地板，payment_integration_spec §5.1）。

### 5.2 DB 数值

- 连接池：每服务 `max_open=10 / max_idle=5 / conn_max_lifetime=30m`；会话 `statement_timeout=10s`。

### 5.3 并发控制 ✅已裁决（O2 · 乐观锁语义废弃）

- **不加 `version` 列**。各文档凡「乐观锁 / version 列」话术按本节作废（回写时标指针）。
- 全部 serializable 写路径在**应用层做冲突重试**：捕获 `serialization_failure (SQLSTATE 40001)` → 整事务重试 **≤3 次**，**10ms 起指数退避**（10/20/40ms）。耗尽 → 上抛 500（单用户站写竞争极低，预期零命中）。
- 实现归 `shared/db` 的 `RunSerializable(ctx, fn)` 包装，全站唯一实现。

### 5.4 后台任务周期汇总表

| 任务 | 宿主服务 | 周期 | 来源 |
|---|---|---|---|
| outbox relay | 每服务内嵌 | **200ms** 轮询 | event_wire_spec §3 |
| provider_poll_reconciler | payment | **30s** | payment_integration_spec §5（P3） |
| intent TTL sweeper | payment | **30s** | 本表定值（旧文无值） |
| reservation TTL sweeper | account | **30s** | 本表定值 |
| ledger_invariant_audit | account 服务内 job | **daily 02:00** | ✅关 G-20：逐账户断言 `wallets.balance==Σcredit_ledger.delta AND wallets.reserved==Σreservations(state=held).amount`；违反→page 告警 `ledger_invariant_violation`（account L3 §7.1/§7.3） |
| engrave reconcile-sweeper | nailforge-control | **30s**（grace 60s） | FORGE_DOMAIN_RESOLUTION R3 |
| 受理看门狗 | nailforge-control | **60s**（ACCEPT 5m / QUEUE 15m 死线） | FORGE_DOMAIN_RESOLUTION R3 |
| vmq getState 探针 | payment | **60s** | payment_integration_spec §1.4 |
| payout poller（P1） | payment | **60s** | 本表定值 |
| pg_dump 备份 | 宿主 cron | **nightly 02:30** | §4.1 |
| minio tar 备份 | 宿主 cron | **weekly 周日 03:30** | §4.1 |

---

## §6 测试编排（关 G-35 / G-39 / G-40）

### 6.1 mock 矩阵表（关 G-35）

| 外部依赖 | 替身 | 形态 / 归属 | 关键可编程行为 |
|---|---|---|---|
| V免签 | **VMQ mock server** | Go `httptest`，`platform/internal/testsupport/vmqmock`；E2E 形态=同包编译的独立小镜像 | 实现 `createOrder`（可注入 reallyPrice 错位/超时/`code=-1`/「监控端状态异常」msg）、`getOrder`（state 0/1/2/-1 可编程）、`getState`；**notify 推送=测试触发器**：mock 主动向被测 payment 发**带真 md5 签名**的 `GET /webhooks/wechat`（用测试 `VMQ_KEY` 实算，验签路径真覆盖；含篡改字段负例） |
| BTCPay | **BTCPay mock** | 同上，`testsupport/btcpaymock` | invoice 创建（返回 id+checkoutLink）、`GET invoice`（status/additionalStatus/paidAmount 可编程，覆盖 §2.4 事件矩阵全行含 PaidLate）、webhook 推送带真 `BTCPay-Sig` HMAC（raw-bytes 签名负例：重序列化必 fail） |
| DeepSeek | **fixture adapter** | worker 侧 Python，`worker/tests/fixtures/deepseek/`，实现同一 LLMPort 接口 | canned 响应按 phase/node 取 fixture；**usage token 计数可控**（L1 token 闸用例注超 `FORGE_TOKEN_BUDGET`）；失败注入：429 / 5xx / parse failure / `insufficient_system_resource` / reasoning_content 回传 400 |
| TRON（payout P1） | **TRON stub** | wallet REST stub（随 payout P1 交付） | broadcast/confirm 状态可编程；never-confirm 卡 broadcast 用例 |
| 对象存储 | **minio 本体** | testcontainers 真件，不 mock | — |
| Postgres / NATS | testcontainers 真件 | — | — |

**✅已裁决（关 G-35 的 schema 矛盾）**：`payment_intents.provider` CHECK 枚举**不加 mock 值**——mock 即把 `VMQ_BASE_URL` / `BTCPAY_BASE_URL` 指向 httptest server，provider 枚举照旧 `wechat_vmq / usdt_btcpay`。BTCPay regtest、TRON 测试网（Shasta/Nile）仅 P1 payout 装机验证用，不入 CI。

### 6.2 E2E 编排（关 G-40）

- 环境 = `deploy/compose.test.yml`：生产 compose 子集（6 库 postgres / nats -js / minio / 全服务）+ vmq-mock + btcpay-mock 容器；由 **testcontainers-go ComposeStack** 在 Go 测试进程内拉起/销毁。
- **用例源 = SCOPE §9 验收矩阵**（9.1 钱与钱包 / 9.2 首免 / 9.3 支付 / 9.4 锻造 / 9.5 资产交付）：每行至少一条 E2E 用例，用例 ID 即矩阵行号。
- 断言三面：HTTP 响应 + DB 终态 + **`/metrics` 文本抓取**（`prometheus/common/expfmt` 解析，断言如 `provider_poll_settled_total > 0`（webhook 断链注入下）、`late_commit_rejected_total` 增量、`forge_token_gate_rejected_total{gate="l1"}`）。
- **trace 断言延 P1**（OTel export 本身 P1，§3.1）；v0.2 trace 面只断言日志含 `trace_id` 贯穿。✅已裁决（G-40 的「assert metrics + traces」就此收口为 metrics 必断、traces P1）。
- cross-account isolation（DoD 硬条件）：固定六面场景表（订单/钱包/任务/技能/资产/下载，A 户造数 B 户访问全 403/404），归 E2E 套件 `isolation_test.go`。
- CI 内跑冒烟子集（9.1/9.3 关键行 + isolation）；全矩阵 nightly。

### 6.3 跨运行时编排用例（G-39 的 9.4 载体）

横跨 Go 控制面 + Python worker + NATS + checkpointer 的三个验收行的注入手段：

| 用例 | 注入 | 断言 |
|---|---|---|
| worker crash after reserve | E2E 内 `docker compose kill forge-worker`（fire 节点 fixture 设慢响应制造窗口）→ compose 重启 | 同 `thread_id` checkpoint 续跑完成；billing 回调计数 `at_most_one_charge` |
| duplicate work-queue delivery | NATS 管理 API 对同消息二次投递（或 AckWait 超时自然重投） | 第二投在同 checkpoint 上 no-op，无双 commit |
| MaxDeliver 耗尽 | fixture 注 handler 恒错 | 第 5 投后消息落 `forge.jobs.dlq`；控制面看门狗按 R3 收尾 |

### 6.4 forge-worker CI（关 G-39）

- 工具链：**uv**（`uv.lock` 入库，CI `uv sync --locked` 锁验）+ **ruff check** + **pytest**。
- pytest 套件（mock DeepSeek = §6.1 fixture adapter，不打真网）：
  1. 节点纯函数单测（五域各节点 ForgeState in/out）；
  2. **checkpoint 续跑**：图跑至中段 SIGKILL → 重启进程 → 同 `thread_id` 续跑完成，billing stub 断言 charge ≤1；
  3. L1 token 闸：fixture usage 注超预算 → fail_release 路由；
  4. DeepSeek 错误矩阵：429 换 key / 5xx 退避 ≤3 / parse failure → escalate；
  5. reasoning_content 剥离（多轮回传不带 → 无 400）。
- testcontainers-python 提供 postgres（checkpointer）+ nats。

### 6.5 CI 流水线 = `make ci` ✅已裁决（关 G-39 的 CI 缺位）

```
make ci = go vet ./... && go test ./...                # Go 单测+静态检查
        + migration down 试跑                           # 每迁移 up→down→up（dockerized postgres）
        + contract test                                 # api_spec 端点逐一，golden fixtures
        + secret scan                                   # git-secrets + grep(sk-/api_key=/password=/private_key)
        + (cd worker && uv sync --locked && ruff check && pytest)   # ← Python 面新增
        + o11y_config_validate                          # 每端点 metric+alert，校验对象=§3.3/§3.4
```

`must_pass_before_merge=true` 维持；E2E 冒烟子集（§6.2）作为 merge 后/部署前闸。

---

## §7 nail_pack 制备链（O11 · 关 G-65）

### 7.1 裁决全文 ✅已裁决（O11）

- **粒度 = 成套单 ref**：**认知原子论 md 文档集（数份 .md，成套=一包多份 md）**整包打成一个 tar.gz、一个 `asset_ref`——SYSTEM_DESIGN ④B.14 的「单 skill vs 成套、单 ref vs 多 ref」TBD 就此裁决为**成套 + 单 ref**（entitlements 单 ref 模型不动）。<!-- ✅站主澄清 2026-06-11: 包内容物=认知原子论 md 文档集；warehouse/ nail 文件不入包 -->
- **制备 = 站主离线工具链**，流程：站主整理认知原子论 md 文档目录 → `scripts/pack_nail`（打包+manifest+IP 出口扫描）→ 上传对象存储 → 输出 `asset_ref` → 写入 commerce seed。（无需 warehouse 汇集步——warehouse/ nail 文件不入包）
- **打包不属于任何在线服务**——commerce 说「归 entitlement/forge 侧」、entitlement 说「归 nailforge package step」、nailforge 无文的**三方循环指派就此终结**：归属 = 站主离线脚本 `scripts/pack_nail`，与 nailforge 的单 skill package step（锻造产物）无关。
- **buyer manifest 路径明细 = `manifest.json` 随包分发**（包内根部）——entitlement T-2 的「无明细则 IP 二次断言降级为信任打包」悬空项就此关闭：买方可对包内每文件校验 sha256，且 `ip_assertion` 字段显式声明 `theory_formal/` 与 `warehouse/` 均已排除。

### 7.2 `scripts/pack_nail` IO 规格

**输入目录约定**（✅站主澄清 2026-06-11: 包内容物=认知原子论 md 文档集）：

```
build/nail_pack/<name>-<version>/
├── <doc_1>.md     # 认知原子论 md 文档（数份 .md，成套=一包多份）
├── <doc_2>.md
└── ...
# 禁止出现 theory_formal/ 或 warehouse/ 路径 —— 出口扫描命中任一即拒（exit 2），IP 硬边界
```

**调用**：`scripts/pack_nail --src build/nail_pack/<name>-<version> --name <name> --version <version>`

**步骤（确定性打包）**：

1. 出口扫描：路径含 `theory_formal/` **或** `warehouse/`（目录或文件名命中，双前缀均拒）→ stderr 报路径清单，**exit 2**；
2. 遍历全部文件算 sha256 → 生成 `manifest.json`（schema 见下）；
3. tar.gz：条目按路径排序、mtime 归零、owner/group=0（同输入必出同 sha256，可复核）；`manifest.json` 在包内根部；
4. 产出 `dist/<name>-<version>.tar.gz` + `dist/<name>-<version>.tar.gz.sha256`；
5. 上传：`mc cp dist/<name>-<version>.tar.gz wb/artifacts/nail_packs/<name>-<version>.tar.gz`（`wb` = mc alias → 本机 minio，bucket `artifacts`）；
6. stdout 输出 `asset_ref=nail_packs/<name>-<version>.tar.gz`。

**manifest schema**：

```json
{
  "name": "windborne_nail_pack",
  "version": "1.0.0",
  "files": [
    {"path": "<doc_1>.md", "sha256": "<hex64>"},
    {"path": "<doc_2>.md", "sha256": "<hex64>"}
  ],
  "ip_assertion": {"theory_formal_excluded": true, "warehouse_excluded": true},
  "packed_at": "2026-06-11T00:00:00Z"
}
```

（`files[].path` 为包内相对路径（认知原子论 md 文档），不含 `manifest.json` 自身；`ip_assertion.theory_formal_excluded` 与 `ip_assertion.warehouse_excluded` 恒为 true——任一为 false 的包根本打不出来，字段存在的意义是随包分发的显式声明。）

### 7.3 seed 写入指引 ✅已裁决

- commerce seed 迁移（commerce tech_design §7.2）建 nail_pack 商品行时 `asset_ref` 写占位 `nail_packs/PENDING`（blob 制备晚于 schema 迁移，时序上必然）；`grant_spec` 列（**O7：原 `grant` 列因 PostgreSQL 保留字改名 `grant_spec`** ✅已裁决）照常 seed。
- 上架 runbook（`runbooks/nail_pack_release.md` 骨架）：
  1. 跑 §7.2 全链拿到 `asset_ref`；
  2. `psql commerce_db`：`UPDATE products SET asset_ref='nail_packs/<name>-<version>.tar.gz' WHERE sku='nail_pack';`
  3. 验证三步：`mc stat` 对象存在；本地 tar sha256 == `.sha256` 文件；entitlement 侧试签 URL 下载并比对 manifest 内任一文件 sha256。
- 换版本 = 重跑制备链 + UPDATE 新 ref（旧 blob 保留，已购用户 entitlement 指旧 ref 继续可下，符合 AssetGone 仅在显式下架时出现的既有语义）。

---

## §8 staging 预发布环境与金线验证（✅R2-5 · 2026-06-12）

> 动机：发布链原本从「E2E（全 mock）」直跳「生产发布后冒烟」，中间无任何准生产形态验证——§7.5（签名 URL 公网不可达）类 bug、真实支付通道、真 DeepSeek 质量（TBD-B）在 mock E2E 永远测不出。本节补这一环。
> **精益不变量**：不新建编排/不新建观测栈/不引入新系统——staging = **同一份 `docker-compose.yml` + 一份 override + 一份独立 env**，靠 compose project 隔离。

### 8.1 形态裁决

- **同宿主第二组容器**（v0.2 默认；独立小 VPS 为可选升级，命令不变只换机器）：
  ```
  docker compose -p windborne-staging \
    -f deploy/docker-compose.yml -f deploy/compose.staging.yml \
    --env-file .env.staging up -d
  ```
- 隔离机制 = compose **project name**（`-p windborne-staging`）：networks/volumes/containers 全部前缀隔离，与生产 `windborne` 项目零共享；数据卷天然独立。
- override（`deploy/compose.staging.yml`）只改四件：① front-proxy 宿主端口 80/443 → **8080/8443**；② Grafana 回环口 3001 → **3002**；③ Alertmanager 换 **Discord** 模板（§8.3）；④ web 构建产物同镜像不变。
- `.env.staging` 与生产 `.env` 的差异键见 `config_reference.md` §16；**密钥隔离硬规则**：JWT 密钥对/INTERNAL_TOKEN/ADMIN_TOKEN/MINIO 凭据必须与生产不同源；DeepSeek 用**低额度独立 key**；BTCPay 指 **testnet** 实例；V免签用测试收款通道（¥0.01 真单）。

### 8.2 金线验证清单（GL-1..GL-5 · 载体 `scripts/staging_goldline.sh`）

> 用例源 = SCOPE §9 验收矩阵金线行的**真实化子集**（mock E2E 已覆盖逻辑面，本清单只验 mock 测不到的真实世界面）。全绿 = 候选 tag 可进生产；任一红 = 阻断。

| # | 金线 | 验证内容 | 自动化程度 |
|---|---|---|---|
| GL-1 | 充值金线 | ¥0.01 微信真单（扫码）或 testnet USDT invoice → webhook/轮询结算 → 钱包入账 | **半自动**（脚本下单+轮询入账，付款动作人工） |
| GL-2 | 首免锻造金线 | 注册新户 → 首免锻造 → **真 DeepSeek** 五域流水线 → done + 验收 accepted + flags 7 项齐 | 全自动 |
| GL-3 | 付费锻造金线 | 同户二次锻造 → reserve→commit 扣费 → 钱包余额变动正确 | 全自动 |
| GL-4 | 交付金线 | nail_pack 权益户 → 签名下载 URL → **从公网视角**（容器外 curl 该 URL）200 + sha256 比对 manifest | 全自动（**§7.5 未修复前此项必红——这正是闸的意义**） |
| GL-5 | 隔离抽查 | A 户造数 B 户访问（订单/技能/下载三面）全 403/404 | 全自动 |

- 脚本逐项输出 `PASS/FAIL/SKIP(人工待办)`，汇总推 **Discord webhook**（`STAGING_DISCORD_WEBHOOK_URL`）；exit code 非 0 = 闸不过。
- GL-2/GL-3 消耗真 DeepSeek 配额（每轮 2 炉），属可接受验证成本（约 ¥1/轮）。
- 数据卫生：staging 库允许周期性 `compose down -v` 重置（无真实用户资产）；重置后 GL 全套重跑。

### 8.3 staging 消息通道 = Discord（✅R2-5 裁决）

- staging 告警与金线结果走 **Discord webhook**（站主选定，单频道即可）。注：2026-06-12 起**生产也改走 Discord**（§3.2 改裁），生产/staging 各用独立 webhook 键（`DISCORD_WEBHOOK_URL` vs `STAGING_DISCORD_WEBHOOK_URL`）。
- Alertmanager staging 模板 = `observability/alertmanager/alertmanager.staging.yml`：`discord_configs`（Alertmanager ≥v0.25 原生支持），page/ticket 同进一个频道（staging 无 page 语义，全部只读消息）；占位符 `__DISCORD_WEBHOOK_URL__` 由 entrypoint sed 渲染（同生产渲染机制）。
- 金线脚本结果同样 POST 到该 webhook（curl JSON，独立于 Alertmanager）。
- 所需配置仅一键：Discord 服务器 → 频道设置 → Integrations → Webhooks → New Webhook → 复制 URL 填 `.env.staging` 的 `STAGING_DISCORD_WEBHOOK_URL`（Alertmanager 与脚本共用）。

### 8.4 staging 不做的事（防 scope creep）

- 不做独立域名/HTTPS 证书（`PUBLIC_HOST=staging 宿主 IP 或 hosts 别名`，8080 明文即可——金线验证不依赖 TLS；若要真 TLS 用 8443 自签）；
- 不做数据脱敏同步（staging 永不导入生产数据）；
- 不做独立观测栈告警分级（全消息进 Discord 单频道）；
- 不做 CI 自动触发（v0.2 人工跑闸，升级为 CI job 是 P1 候选）。

---

## §9 agent 运维闭环（✅2026-06-12 新增 · 指针节）

> 站主裁决：「agent 运维，指的是 hermes agent 根据环境上下文，来执行对应操作，不是内嵌」。
> **设计正本 = `docs/ops/agent_ops_loop.md`**（Hermes 调研结论 / 三条契约 / 授权边界 / 巡检目录 / 部署形态评估）；业务闭环 = `docs/ops/business_loop.md`。本节只登记部署侧落点：

- **环境上下文入口**：`scripts/ops_context.sh`（只读 JSON 采样：栈状态/健康/firing 告警/IMAGE_TAG/备份新鲜度/磁盘；栈未起时优雅降级）。
- **操作脚本契约**：`release.sh` / `rollback.sh` / `restore_pg.sh` 统一输出 `OPS_STEP <name> OK|FAIL` + 末行 `OPS_RESULT`；exit 0=成功 / 1=步骤失败 / 2=前置不满足（无副作用）。
- **runbook 正本**：`docs/ops/runbooks/`（release / rollback / restore_pg / alert_dispatch(A1-A33 处置映射) / feedback_triage / material_review），格式规范见彼目录 README。observability_spec §4 各行 `runbooks/*.md` 的处置语义由 `alert_dispatch.md` 合并承载（单告警深度剧本按需增补）。
- **授权边界**（agent_ops_loop §2.1）：只读自主；可逆变更自主+事后报告；破坏性（restore/migrate down/down -v/密钥）必须站主确认（脚本 `--yes` 双闸）；记忆系统/世界模型/`theory_formal/`/`warehouse/`/支付配置为禁区。
- **部署形态**：v0.2 维持单机 compose（O1 不变）；Fly+Cloudflare 评估结论与待拍板项见 agent_ops_loop §5 + OPEN_ISSUES §7.15。

---

## §10 容量分级与生产上线（✅2026-06-12 新增 · 指针节）

> 站主裁决链：「生产环境，存在高并发，本机可能无法保证稳定性，判断下」+「当前机器是开发机，不是生产机器」+「暂时不用（Hermes 接线），先完成部署」。
> **容量判断与宿主选型正本 = `docs/ops/capacity_assessment.md`**；本节只登记结论与部署侧落点：

- **真瓶颈 = DeepSeek key 池**（2 异源 key×4 inflight = 8 并发炉次 ≈ 60–120 锻/h ≈ 300–700 日活锻造用户上限），不在宿主算力——扩容加异源 key，不加机器（payment_integration_spec §3.5 决策表）。Web/API 层余量 >20×；有状态层风险在单点故障不在并发。
- **分级**：T0 = 单机 compose + `compose.prod.yml` 加固 + Cloudflare 入口（现在）；T1 = 信号触发逐项升级（A32→加 key / A33→加 slots / 宿主水位→垂直升配，触发表见 capacity_assessment §3）；T2 = 水平扩展预案（无状态多实例 + PG 托管 + NATS 集群 + MinIO→R2，不实施）。
- **生产宿主**：待选购独立机器（本机仅 dev/E2E）。推荐 8C16G/160G NVMe 境外亚太 VPS（最低线 4C8G+swap+staging 错峰），厂商利弊与发布通道（git pull + 宿主本地构建，registry 路线 P1）见 capacity_assessment §4。
- **上线执行载体 = `docs/ops/runbooks/production_launch.md`**（裸机 SSH → 系统初始化 → .env → Cloudflare Full Strict → release.sh --first-deploy → 数据制备 → 金线终验 → 备份 cron；Hermes 接线步骤预留、站主暂缓）。
- `deploy/fly/` 半成品已按 T2 预案归档（彼目录 README 注明完成度与启用条件）。

---

## §11 GitHub CI/CD（✅2026-06-12 新增）

> 站主指令「部署搭建好cicd 生产级」。远端 = `github.com/trine777/windborne`（私有，已存在）。2026-07-18 起目标切换为 GCP greenfield Demo：GitHub OIDC → Google WIF → IAP SSH → 主机本地构建；公网 22 不开放。CI/CD 不引入 registry（registry 通道仍 P1，见 OPEN_ISSUES §4）。

### 11.1 三条 workflow（`.github/workflows/`）

| workflow | 触发 | 内容 |
|---|---|---|
| `ci.yml` | push(main) / PR 自动 | 五 lane 并行：① Go build/vet/test（= `make ci` Go 段 + build）② web typecheck + vitest ③ `secret_scan.sh` ④ compose config validate（prod/staging 两套叠加，`.env.example` 渲染）⑤ `migrate_dryrun.sh`（runner 原生 docker 起一次性 pgvector 容器，up→down→up 全 schema） |
| `cd-deploy.yml` | **手动** workflow_dispatch（单人站节奏，生产发布必须人工触发） | OIDC/WIF 鉴权并经 IAP SSH，将 main 中已审查 commit 同步到 `/srv/windborne/releases/<commit>` 后执行 `scripts/release.sh`；成功才更新 `current` |
| `cd-rollback.yml` | **手动** workflow_dispatch | 经同一 IAP 通道在 GCP `current` 执行 `scripts/rollback.sh [tag]`（无参 = 回 `.env.image_tag.prev`） |

设计要点：
- **闸门单源**：CD 不复制任何闸——`release.sh` 是唯一发布载体，GitHub 只是触发器 + 审计日志；本地手跑 `release.sh` 与 CD 触发完全等价（生产机断网/GitHub 故障时 SSH 手跑即逃生通道）。
- **审批闸（2026-06-12 修订：Free 私库现实）**：GitHub Free 私库**无 Deployment protection rules**（required reviewers 不可用）——替代闸 = CD 两条 workflow 的必填 `confirm` 输入（deploy 须手输 `DEPLOY`、rollback 须手输 `ROLLBACK`，job 第一步校验不匹配即 exit 1，误触发零成本失败）。Environment `production` 引用保持不变：main 分支限制仍生效（站主已配），将来升 Pro 勾上 required reviewers 即自动叠加原生审批形成双闸，workflow 无需改动。
- **并发互斥**：deploy 与 rollback 共用 concurrency group `production-release`，不会同时跑两个生产动作。
- **GL-1 半自动注意**：staging 金线含人工真单付款（§8.2），CD 触发后需留意 Discord 通知完成付款，或生产机 `.env.staging` 配 `GL_SKIP` 调整。
- **敏感信息零入仓**：workflow 仅引用 secrets（见 11.2）；`.env`/`data/`/`*.key` 由 .gitignore 拦截，secret_scan lane 双保险。

### 11.2 Environment `production` 配置清单（2026-07-18 GCP Demo）

| secret | 内容 |
|---|---|
| `PROD_SSH_KEY` | 部署专用 ed25519 私钥（公钥进入 GCP 用户 `authorized_keys`） |
| `PROD_USER` / `PROD_APP_DIR` | `trine` / `/srv/windborne` |
| `PROD_KNOWN_HOSTS` | 必填；以 `windborne-gcp` 为 HostKeyAlias 的固定 ED25519 host key，禁止 accept-new |
| Variables | `GCP_PROJECT`、`GCP_ZONE`、`GCP_INSTANCE`、`GCP_WORKLOAD_IDENTITY_PROVIDER`、`GCP_DEPLOY_SERVICE_ACCOUNT` |

### 11.3 状态（2026-07-18）

- CI：已推送即生效；本地等价证据全绿（make ci + web 61 测试 + compose 两套 config + migrate dryrun）。
- Vultr 已弃用且历史数据不迁移；GCP WIF/IAP 与 `/srv/windborne` release 目录已初始化。
- CD 待 GitHub Environment 配置更新、PR 合入 main 后做真实 staging 联调。

---

> **DoD（本文验收）**：① codegen 仅凭 §1/§2 可写出 compose 文件与每个 main.go 启动骨架；② §3 配齐后 backend_eng_spec §5.4 + payment §5.6 + event_wire §4.5 的每条告警都有部署落点与 Discord 通道；③ 模拟磁盘损坏按 §4.2 恢复后账本不变量成立；④ 任一外呼/后台任务在 §5 都能查到数值，codegen 无需现场发明；⑤ SCOPE §9 每行验收在 §6 有 mock/编排载体；⑥ 按 §7 走完一遍可让 `products.asset_ref` 指向一个买方可校验的真实 blob；⑦ 按 §8 走完一遍可让一个候选 IMAGE_TAG 在 staging 拿到 GL-1..GL-5 全绿结论并推送 Discord。
