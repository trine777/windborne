# 运行拓扑（As-built）

事实源：
[docker-compose.yml](../../deploy/docker-compose.yml)、
[compose.prod.yml](../../deploy/compose.prod.yml)、
[Caddyfile](../../deploy/Caddyfile)。

## 1. 容器与端口

| 组件 | 容器内端口 | 网络 | 对公网方式 | 健康面 |
|---|---:|---|---|---|
| `front-proxy` / Caddy | 80, 443 | `edge` | 宿主 80/443 | Caddy 进程 |
| `web` / Next.js | 3000 | `edge` | 经 Caddy | HTTP 3000 healthcheck |
| `gateway` | 8080 | `edge`, `internal` | `/v1/**`、`/webhooks/**`、JSON `/me/**` | `/healthz` |
| `account` | 8081 | `internal` | 经 gateway/BFF | `/healthz` |
| `commerce` | 8082 | `internal` | 经 gateway/BFF | `/healthz` |
| `payment` | 8083 | `internal` | 经 gateway | `/healthz` |
| `entitlement` | 8084 | `internal` | 经 gateway/BFF | `/healthz` |
| `nailforge-control` | 8085 | `internal` | 经 gateway/BFF | `/healthz` |
| `admin` | 8087 | `internal` | 仅 SSH/受控内网 + admin token | `/healthz` |
| `forge-worker` | 8090 | `internal` | 不经公网；消费 `forge.jobs` | `/healthz`、`/metrics` |
| `embedding` / TEI BGE-M3 | 服务镜像默认端口 | `internal` | 仅内部 | 无 compose healthcheck；可降级 |
| PostgreSQL + pgvector | 5432 | `internal` | 不发布宿主端口 | `pg_isready` |
| NATS JetStream | 4222, 8222 | `internal` | 不发布宿主端口 | NATS health |
| MinIO | 9000, 9001 | `edge`, `internal` | 下载域经 Caddy 到 9000 | MinIO health |
| Prometheus | 9090 | `internal` | 默认不公开 | HTTP health |
| Grafana | 3000 | `internal` | 仅宿主回环 `127.0.0.1:3001` | HTTP health |
| Alertmanager | 9093 | `internal` | 默认不公开 | HTTP health |

所有 Go HTTP 服务由共享 runtime 安装 `/healthz` 与 `/metrics`。`/metrics` 不在 Caddy 白名单中。

## 2. 公网入口

Caddy 只做两类站点：

- `PUBLIC_HOST`：`/v1/**`、`/webhooks/**` 到 gateway；带 `Accept: application/json` 的 `/me/**` 到 gateway；其余到 Web。
- `STORAGE_HOST`：请求不改写地转发到 MinIO，用于 SigV4 预签名下载。

`/me/**` 同时是页面命名空间和 BFF API 命名空间，当前通过 `Accept` 头分流。浏览器 HTML/RSC 导航进入 Web，`apiFetch` 的 JSON 请求进入 gateway。

`/admin*` 与 `/ops*` 在 Caddy 的 Web fallback 前显式 404；Web 没有内部网络连接，不能作为 operator 跨网桥。

## 3. 数据与状态组件

- PostgreSQL 承载 account、commerce、payment、entitlement、forge、admin 六个活动逻辑数据库；初始化脚本还创建当前无进程使用的 `forge_worker_db` 预留库。
- NATS 开启 JetStream，承载领域事件和 Forge 工作队列。
- MinIO 承载锻造产物、manifest 和下载对象。
- embedding 是 Nailforge 的语义检索增强通道；缺少配置或运行失败时退化为 PostgreSQL FTS。
- forge-worker 无独立数据库，以 JetStream redelivery、control-plane 状态和对象存储作为恢复面。

## 4. 生产资源上限

| 类别 | 内存 / CPU |
|---|---|
| Caddy | 256 MiB / 1 |
| Web | 768 MiB / 1 |
| 每个 Go API 服务 | 512 MiB / 1 |
| Embedding | 4 GiB / 2 |
| PostgreSQL | 2 GiB / 2 |
| NATS | 512 MiB / 1 |
| MinIO | 1 GiB / 1 |
| Prometheus | 768 MiB / 1 |
| Grafana | 512 MiB / 1 |
| Alertmanager | 256 MiB / 0.5 |

PostgreSQL 生产参数包括 `max_connections=200`、`shared_buffers=512MB`、`effective_cache_size=1536MB`、`work_mem=8MB`。

## 5. 当前运行约束

- Admin 没有公网 UI；operator 操作依赖 SSH/受控内网。若恢复浏览器管理面，必须先提供独立入口与短会话认证，不能复用公开 Web。
- embedding 没有 compose healthcheck，主业务依赖其自身的熔断与 FTS 降级，不应把 embedding 存活等同于 Forge 整体存活。
- forge-worker 的 HTTP heartbeat 只能证明进程存活；队列消费健康还要结合 `forge.jobs` consumer、任务静默指标和 DLQ。

对应漂移见
[implementation_spec.audit.md](../audits/architecture_consistency/implementation_spec.audit.md)。
