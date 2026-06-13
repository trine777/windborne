# Windborne · 后端管理系统规格 (Admin Console Spec) · v0.2

> 状态: active。站主指令（2026-06-11）：「缺少一个后端管理系统，如llm池的配置，用户反馈，以及其他重要指标观察」。
> 权威链位置：本文从属 `MICROSERVICE_BACKEND_SCOPE` + `SECURITY_DESIGN S3/S4` + `observability_spec`；与三者冲突时以上游为准。
> 落点：`backend/cmd/admin` + `backend/internal/admin` + `deploy/`（compose/Grafana）。

## §1 服务形态裁决

| 维度 | 裁决 | 依据 |
|---|---|---|
| 进程 | 独立服务 `admin`（`:8087`） | 任务指令；`:8086` 已被 P2 discovery 占坑（config_reference §13） |
| 数据库 | **独立 `admin_db`**（init.sh 增建） | 反馈是新聚合，与 account 钱面无外键耦合；database-per-service（ops_and_deploy §1.2）。**存量卷注意**：init.sh 只在首次初始化执行，已有部署需手工 `CREATE DATABASE admin_db OWNER windborne;` |
| 事件总线 | **不接 NATS/outbox** | admin 是读面 + 反馈落库，不发布领域事件；省去 outbox/dead_events 表与 relay。若未来需要事件（如 FeedbackResolved 通知），按 event_wire_spec 增补 |
| 启动序 | ping DB → migrate up → listen（标准序去掉 NATS 两步） | ops_and_deploy §2 的合法子集；healthcheck 子命令同其余服务 |
| 网络 | 仅 `internal` 网；Caddy/gateway 均不路由 `/admin/*` | SECURITY_DESIGN S3/S4：operator 面不经公网；gateway 只代理 `/v1/feedback*` 用户面端点（A1 提交 + U1/U2 读取） |

## §2 权限模型

延续 S3「单用户站不引入 RBAC」，但管理面用**独立密钥**与服务间令牌隔离：

| 面 | 鉴权 | 说明 |
|---|---|---|
| `POST /v1/feedback`（用户提交）+ `GET /v1/feedback*`（用户读取） | 用户 JWT（gateway 校验后注入 `X-Account-Id`） | 与 commerce `/v1/orders` 同模型；读取面只回本人行（归属即权限）；core 用户 JWT **不能**访问任何 `/admin/*` |
| `/admin/**`（站主管理面） | 头 `X-Admin-Token == env ADMIN_TOKEN`（64hex，独立于 `INTERNAL_TOKEN`） | 缺失/不符 → 403 Forbidden。独立密钥的意义：泄露任一内网服务的共享 `INTERNAL_TOKEN` 不等于拿到管理面 |
| `/internal/**` | `X-Internal-Token`（S4 既有机制） | admin v0.2 无 internal 端点，guard 保留为防御纵深 |
| 操作入口 | 站主 SSH 上服务器后内网 curl（同 S3 wbctl 模式）；Grafana 经 `127.0.0.1:3001` 回环端口 + SSH 隧道 | 不开公网子域；P2 做 Web 后台时再升级 |

写动作（状态流转）请求体带可选 `note`，服务端记审计日志（slog `audit=true`，同 S3 先例）。

## §3 端点表

| # | Method/Path | 鉴权 | 入参 | 出参 | 错误 |
|---|---|---|---|---|---|
| A1 | `POST /v1/feedback` | JWT | body `{category?, content, contact?}`；头 `Idempotency-Key`（可选，24h 窗口） | 201 `{feedback_id, status:"new", created_at}` | 400 ValidationError |
| U1 | `GET /v1/feedback?cursor=&limit=` | JWT | O3 游标分页（默认 20/上限 100） | `{items:[UserFeedback], cursor?}` **仅当前 account_id 本人的反馈**，按 (created_at,id) 降序 | 400 ValidationError |
| U2 | `GET /v1/feedback/{id}` | JWT | — | UserFeedback | 404 ErrNotFound（**非本人与不存在同形**，不泄露存在性） |
| A2 | `GET /admin/feedback?status=&cursor=&limit=` | ADMIN_TOKEN | status ∈ {new,triaged,resolved}（可选）；O3 游标分页（默认 20/上限 100） | `{items:[Feedback], cursor?}` 按 (created_at,id) 降序 | 400 ValidationError |
| A3 | `GET /admin/feedback/{id}` | ADMIN_TOKEN | — | Feedback 全量 | 404 ErrNotFound |
| A4 | `POST /admin/feedback/{id}/status` | ADMIN_TOKEN | `{status, note?}` | 200 Feedback | 404 / 409 IdentityConflict（非法流转）/ 400 |
| A5 | `GET /admin/llm/keys` | ADMIN_TOKEN | — | `{base_url, model, max_inflight_per_key, keys:[{idx, hash, tail4, inflight?, requests_1h?:{code:n}, last_error_code?}], prometheus_ok}`；Prometheus 指标按 `idx+hash` 双键匹配，避免 key 顺序变化后错配；`last_error_code` 为近 1h 非 ok/200 响应的最高处置优先级信号（401/402 > 429 > 5xx/network > 其他 4xx） | — |
| A6 | `GET /admin/overview` | ADMIN_TOKEN | — | 指标分组快照（§5），逐项 `{name, value?|error?}` + `prometheus_ok` | — |
| A7 | `GET /healthz` / `GET /metrics` | —（不出内网） | 标准 | 标准 | — |
| A8 | `GET /admin/material-requests?status=&limit=` | ADMIN_TOKEN | status ∈ {open,fulfilled,dismissed}（可选，缺省 open）；limit 默认 50/上限 200 | 透传 nailforge `GET /internal/ops/material-requests` 的 `{items:[{id, domain, gap_key, gap_label, detail, status, seen_count, last_forge_id, fulfilled_by, created_at, updated_at}]}`，按 seen_count 降序（运营观测面：哪些领域缺矿最严重） | 502 下游不可达 |

校验：`content` trim 后 1..4000 字符；`category` ∈ {general,bug,billing,feature,abuse}（缺省 general）；`contact` ≤ 200 字符。

### §3.1 用户侧读取视图（UserFeedback · 2026-06-12 补「用户收不到回复」缺口）

U1/U2 与 A1 同一鉴权模型（信任 gateway JWT 校验后注入的 `X-Account-Id`），返回投影 `UserFeedback`：

```json
{ "id", "category", "content", "status", "reply?", "created_at", "updated_at" }
```

字段口径：
- `reply` 映射自 `admin_note`（站主在 A4 流转时填写的 note）；**`admin_note` 为空时整个 `reply` 字段省略**（JSON omitempty），不输出空串。
- **不暴露** `account_id`、`contact`、`admin_note` 原始字段名——用户视图只含上表七字段。
- 归属即权限：U1 查询恒带 `account_id = 本人` 谓词；U2 以 `WHERE id AND account_id` 单查，非本人行与不存在的 id 同样返回 404 ErrNotFound（不泄露他人反馈的存在性）。
- 回复触达限读取面：无站内/邮件通知（若未来需要 FeedbackResolved 通知事件，按 §1 事件总线预留升级）；Web 前端入口已落地（`web/app/(app)/me/feedback`，头像菜单「意见反馈」项——提交表单 + 本人列表 + 详情/回复展示，R3-G⑦ 已收口 2026-06-12）。

反馈状态机（前向 + 重开）：`new→triaged`、`new→resolved`、`triaged→resolved`、`resolved→triaged`（重开）。其余流转 409。

## §4 数据表（admin_db · migration 0001_admin_core）

```sql
CREATE TABLE feedback (
  id          uuid PRIMARY KEY,                 -- 应用层 uuid（同 commerce 先例）
  account_id  uuid NOT NULL,
  category    text NOT NULL DEFAULT 'general'
              CHECK (category IN ('general','bug','billing','feature','abuse')),
  content     text NOT NULL CHECK (char_length(content) BETWEEN 1 AND 4000),
  contact     text CHECK (char_length(contact) <= 200),
  status      text NOT NULL DEFAULT 'new'
              CHECK (status IN ('new','triaged','resolved')),
  admin_note  text,
  created_at  timestamptz NOT NULL DEFAULT now(),
  updated_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ix_feedback_cursor ON feedback (created_at DESC, id DESC);
CREATE INDEX ix_feedback_status ON feedback (status, created_at DESC);

-- 幂等层与各服务同构（api_spec §0 / 24h 窗口，复用 shared idem.Store）
CREATE TABLE idempotency_keys ( ... 与 commerce 0001 同形 ... );
```

PII 注意：`content/contact` 是用户自由文本，**不入日志**（observability_spec PII 红线）；日志只落 feedback_id/account hash。

## §5 指标观察（A6 overview 查询目录）

数据源裁决：**拉 Prometheus HTTP API（`/api/v1/query` instant query）**，不逐服务聚合统计端点——Prometheus 已拉全所有 `/metrics`（含 minio），单数据源、单跳、查询语言现成；test compose 无 Prometheus 时逐项降级为 `error` 字段，端点恒 200。

| 组 | 项 | PromQL |
|---|---|---|
| services | 各 job 存活 | `up` |
| http | 5xx 比率 (15m) | `sum by (service)(rate(http_requests_total{status_code=~"5.."}[15m]))` |
| http | p99 延迟 (15m) | `histogram_quantile(0.99, sum by (le,service)(rate(http_request_duration_seconds_bucket[15m])))` |
| business | 注册 24h | `increase(auth_registrations_total[24h])` |
| business | 下单/支付/履约 24h | `increase(orders_placed_total[24h])` 等三联 |
| business | 支付成功率 24h | `increase(payments_settled_total[24h]) / increase(payments_intent_created_total[24h])` |
| forge | 任务终态 24h | `sum by (status)(increase(forge_jobs_total[24h]))` |
| forge | token 用量 24h | `sum by (direction)(increase(forge_deepseek_tokens_total[24h]))` |
| forge | 成本 24h (USD) | `sum(increase(forge_deepseek_cost_usd_total[24h]))` |
| events | outbox 积压 / 死信 | `sum by (service)(outbox_unsent_rows)` / `sum by (service)(dead_events_total)` |
| llm_relay | 每 key 回应码 1h | `sum by (key_idx,key_hash,code)(increase(relay_requests_total[1h]))` |
| llm_relay | 在飞 / 换 key 1h | `sum by (key_idx,key_hash)(relay_inflight)` / `increase(relay_key_switch_total[1h])` |

### Grafana

补 `grafana` 服务（compose `internal` 网 + `127.0.0.1:3001:3000` 回环发布，SSH 隧道访问）；provisioning 入仓：
`deploy/observability/grafana/provisioning/datasources/prometheus.yml`（指 `http://prometheus:9090`）、
`provisioning/dashboards/dashboards.yml` + `dashboards/windborne-overview.json`（基础总览盘：服务存活/HTTP 错误率与延迟/业务漏斗/forge 吞吐与 token/事件积压/relay per-key）。
管理密码 `GRAFANA_ADMIN_PASSWORD`（.env，不入 Go config）。

## §6 LLM 池对接（与「LLM API 池审计与加固」任务的边界）

该任务已在 forge-worker 落地（`backend/internal/forgeworker/keypool.go`）：**池形态 = `DEEPSEEK_KEYS` env 静态配置** + 每 key 信号量（`RELAY_MAX_INFLIGHT_PER_KEY`）+ 401/402 冷却自动摘除/恢复 + 429 换 key，per-key 指标 `relay_*{key_idx,key_hash}`（hash = SHA-256 前 4 字节 hex，无明文）。

admin 侧据此裁决：
- **v0.2 = 配置查看 + 指标观察**（A5）：key 清单来自 admin 自身 env `DEEPSEEK_KEYS`（与 forge-worker 同 .env 注入，单机单源不漂移），仅展示 `idx / sha256 前 8 hex / 尾 4 位`；健康与用量来自 Prometheus relay 系列。**key 明文绝不出现在响应、日志、指标**。
- **运行时增删/启停 = 演进预留**（OPEN_ISSUES 登记）：池在 forge-worker 进程内、env 驱动，改 key = 改 `.env` + 重启 forge-worker（单机站可接受）。若升级为运行时管理，落点应是 forge-worker 暴露 `/internal/llm/keys` 管理端点 + admin 代理，**不在 admin 重造池**。

## §7 配置键（config_reference 增补，admin 节）

| 键 | 默认 | 必填? | 说明 |
|---|---|---|---|
| `ADMIN_HTTP_ADDR` | `:8087` | | compose 注入容器内 `HTTP_ADDR`（§14#10 模式） |
| `ADMIN_DB_DSN` | — | ✓ | compose 注入容器内 `DATABASE_URL`（§14#4 模式） |
| `ADMIN_TOKEN` | — | ✓ | `/admin/**` 鉴权，64hex，独立于 INTERNAL_TOKEN |
| `PROMETHEUS_URL` | `http://prometheus:9090` | | A5/A6 数据源 |
| `ADMIN_URL` | `http://admin:8087` | | gateway mesh 路由 `/v1/feedback*`（A1/U1/U2）目标 |
| `GRAFANA_ADMIN_PASSWORD` | — | ✓(部署层) | Grafana 初始管理密码，不入 Go config |

admin 进程额外读取既有键：`DEEPSEEK_KEYS`（仅做掩码展示）、`INTERNAL_TOKEN`（全局必填）、
`NAILFORGE_URL`（默认 `http://nailforge-control:8085`，A8 补矿工单只读代理目标——admin 不直连 forge_db，跨服务读走内部 HTTP，database-per-service 不破）。

## §8 验收

- `cd backend && go build ./... && go vet ./... && go test ./...` 全绿（admin 单测：鉴权 403、反馈校验/幂等/流转、游标分页、key 掩码不泄明文、overview 降级；U1/U2 用户读取：列表归属隔离、详情越权 404 同形、本人分页游走、reply 映射与字段不泄露）。
- compose（prod + test 两份）入 admin + grafana（healthcheck 齐全）。
- `SMOKE_SKIP_BUILD=1 ./scripts/e2e_smoke.sh` → `E2E SMOKE PASSED`，新增链路：admin healthz → JWT 提交反馈 → ADMIN_TOKEN 列表可见 → 状态流转 new→triaged → resolved 带 note → 用户 GET 读到 `reply`（列表+详情）→ B 户读 A 反馈 404。
