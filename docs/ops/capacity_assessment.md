# Windborne · 高并发容量判断与生产宿主选型（capacity assessment）· v1.1

> 建立: 2026-06-12 · 触发: 站主裁决问句「生产环境，存在高并发，本机可能无法保证稳定性，判断下」+ 澄清「当前机器是开发机，不是生产机器」。
> **角色界定**：当前 macOS 本机只承担 dev/E2E 角色；生产宿主是待选购的独立机器——本文容量判断不以本机为基准，输出为**生产宿主选型建议**（§4）。
> 结论先行：**windborne 的并发硬上限在 DeepSeek key 池（外部 API 限制），不在宿主算力——加机器不解决锻造吞吐，加异源 key 才解决**。T0 推荐 8C16G 单机 compose，支撑到约 300–700 日活锻造用户；升级由 §3 触发条件决定，不预先过度建设。
> 数据来源：payment_integration_spec §3.4/§3.5（key 池决策表）、config_reference（WORKER_SLOTS_PER_PROC/RELAY_MAX_INFLIGHT_PER_KEY）、SOP §3 真实锻造实测（2026-06-12 三次真 key 运行）、ops_and_deploy §5（连接池/外呼数值）。

---

## §1 真瓶颈识别：锻造链 = key 池上限，非算力上限

### 1.1 并发链路核算

```
并发炉次上限 = min( WORKER_SLOTS_PER_PROC , Σ key × RELAY_MAX_INFLIGHT_PER_KEY )
            = min( 8 , 2 key × 4 ) = 8 路并发炉次
```

- 每炉次四域流水线**串行**调 LLM（wind→confirm→fire⇄earth→water），任一时刻一炉至多占 1 路 LLM 并发——8 slots 恰好被 2 key×4 inflight 满载（OPEN_ISSUES §7.7 容量核算原文；生产池规划 = ≥2 异源 key，§7.11）。
- 这是 **DeepSeek 账号级并发限制（X12）**：同账号多 key 只给故障转移不给容量；**扩容唯一路径 = 加异源（不同账号）key**，每 +1 异源 key = +4 路并发炉次。加 CPU/内存/机器对此零增益。
- 宿主侧 worker 是无状态 Go 进程，8 路并发的本机开销 ≈ 8 个挂起的 HTTP 长连接 + 字符串处理，**单核都用不满**。

### 1.2 锻造吞吐量化（实测锚定）

单锻耗时实测：一次过审 5 calls ≈ 3–4 min（forge run3）；带重锻 8–11 calls ≈ 6–10+ min（v2/v3）。取典型区间 **3–8 min/锻**：

| 单锻均时 | 8 路并发吞吐 | 24h 饱和上限 | 12h 活跃窗（现实形态） |
|---|---|---|---|
| 4 min | 120 锻/h | ~2,900 锻/日 | ~1,400 锻/日 |
| 6 min | 80 锻/h | ~1,900 锻/日 | ~960 锻/日 |
| 8 min | 60 锻/h | ~1,400 锻/日 | ~720 锻/日 |

**对应用户量**：按付费用户日均 2–5 锻估算，2-key 池顶满 ≈ **300–700 日活锻造用户**；超出后用户表现为排队（sem_wait 升高、A33 告警），不是宕机。成本面互证：$0.023–0.09/锻（cache 命中 ~95%），¥5 定价毛利充足，扩 key 的钱不是问题。

**诚实声明**：v0.2 单用户站起步，真实并发预计 **< 上限的 1%**（日个位数到两位数锻）。以上是「何时该担心」的刻度，不是「现在要建设」的依据。

## §2 逐层余量与风险（与宿主规格解耦的部分）

| 层 | 单机容量估计 | 顶到上限需要的流量 | 真实风险点 |
|---|---|---|---|
| **锻造链**（worker+key 池） | 8 并发炉次 / 60–120 锻/h | ~300–700 日活锻造用户 | **DeepSeek 配额/封禁（外部）**；A31/A32/A33 已接线 |
| **Web/API**（gateway+5 服务，无状态 Go） | 单机数千 RPS 常规水平；本站请求画像 = 低频写 + 锻造轮询读（1 炉 ≈ 1 poll/3s） | 1,000 日活 ≈ 峰值 <50 RPS → **余量 >20×**；先顶 key 池再轮到这层 | 几乎无——gateway 全局限流 100 req/s 反而先于容量触发，放大流量时记得同步调 `RATE_LIMIT_GLOBAL` |
| **Postgres**（7 库单实例） | 写负载 <1 wps（一炉 ≈ 20 来次回调写）；连接 = 8 服务×max_open 10 = 80 | 并发面永远顶不到；**风险全在稳定性**：默认 max_connections=100 对 80 常驻偏紧（override 调 200）；单点无副本，RPO≤24h 靠 nightly dump | 磁盘损坏/卷满 → restore_pg RTO≤2h；这是单机形态的真实代价 |
| **NATS JetStream**（单节点 file store） | 消息量 = 锻造+订单事件，<10 msg/s | 不可能顶到 | 单点：卷损坏丢未消费事件（outbox 已 sent 标记不重发）——登记在案，v0.2 接受 |
| **MinIO**（单节点） | 一炉一个 KB–MB 级 bundle | 不可能顶到 | 单点磁盘；weekly tar 备份覆盖 |
| **embedding TEI**（CPU 推理） | 检索 embed 一次几十 ms–秒级 | 与锻造同频，远低于上限 | 完全可降级（纯 FTS），不参与稳定性核算 |

> **运维纪律（2026-06-12 实测后定死）：材料批量 embedding 回填绝不在生产宿主上跑。** 4C8G CPU 跑 BGE-M3 批量入料实测 ≈ 2 条/分钟（47k 矿 ≈ 16 天，不可接受）；生产 TEI 只服务查询路径（单条百毫秒级）。批量回填走开发机 GPU/MPS 经 SSH 隧道写生产 PG，流程见 `runbooks/embed_backfill.md`。
| **宿主** | 规格建议见 §4 | — | **单点故障是主风险**：靠备份+RTO 兜底，非高可用；这是「稳定性」问句的真实答案 |

**结论**：「高并发会不会压垮生产机」——按 §4 规格选机则不会先压垮宿主；会先顶到 key 池（用户排队，优雅降级）。「能否保证稳定性」——并发不是威胁，**单点故障才是**，对策是备份纪律 + 快速重建（RTO≤2h 已有载体）+ 分级升级预案（§3），而不是首发就上多机。

## §3 分级推荐：T0 起步 / T1 信号触发 / T2 真高并发

### T0（现在）：单机 compose + 加固 + Cloudflare 入口

- 单机 docker compose（O1 裁决不变），生产命令叠加 **`deploy/compose.prod.yml` 加固 override**（2026-06-12 落地：全服务 mem_limit/cpus 上限 + postgres 调优 max_connections=200/shared_buffers=1GB 等，参数按 §4.1 推荐规格标定；scripts/Makefile 已全部叠加该文件）+ 日志轮转（json-file 50m×5，base compose 既有）+ 宿主 swap（上线 checklist 步骤）。
- 监控告警 A1–A33 + Grafana + Telegram 已接线；备份 nightly/weekly + restore 脚本已落地。
- 入口层 = Cloudflare DNS/TLS（Full Strict）+ 免费层 CDN/抗 DDoS——agent_ops_loop §5 的 C 路线，站主已认可。
- **支撑量级：~300–700 日活锻造用户 / 1,400–2,900 锻/日上限**（瓶颈在 key 池，见 §1.2）。

### T1（信号触发·逐项升级，不整体迁移）

| 信号（越线即动） | 升级动作 | 备注 |
|---|---|---|
| **A32** `relay_429_sustained` firing | **加异源 DeepSeek key**（改 `.env` DEEPSEEK_KEYS + 重启 worker） | 每 +1 key = +4 并发炉次 ≈ +30–60 锻/h；§3.5 决策表原文 |
| **A33** `relay_sem_wait_high` 且 429≈0 | `WORKER_SLOTS_PER_PROC` 调大 + 核对池容量 ≥ slots | slots > key×4 无意义，两者同步调 |
| 宿主 CPU >70% 持续 15m / mem >85% / load 高 | **垂直扩容**（VPS 升配 16G→32G，compose 不变；override 限额随规格同步调） | 单机形态下最便宜的一跳 |
| `pg_stat_activity` 常驻连接 >160（max_connections 200 的 80%） | 接 pgbouncer 或下调各服务 max_open | 先查泄漏再扩 |
| 磁盘 >80%（巡检目录已有） | 清旧镜像/旧备份/扩盘 | |
| gateway RPS 持续逼近 `RATE_LIMIT_GLOBAL` | 调大限流 + 复核 web 层 p99（A2） | 限流先于容量触发是设计内行为 |
| embedding 队列拖慢检索（检索 WARN 降级频发） | embedding 容器迁独立小宿主（compose 拆一个服务，零代码改动） | 可选，不阻塞锻造 |

### T2（真高并发·水平扩展形态——预案，不实施）

触发画像：T1 垂直扩容 + key 池扩容后仍然顶线（≈数千日活、多机才有意义时），**或单点故障不可接受（高可用诉求）**。

| 层 | T2 形态 | 前置债（已登记） |
|---|---|---|
| 无状态 Go 服务 | 多实例 + LB：多机 compose+LB / Fly.io（`deploy/fly/` 半成品已归档为本预案起点，见彼 README）/ k8s——按当时运维人力选 | outbox relay 多实例需 pg advisory lock 监听器（OPEN_ISSUES §4 P1 在册）；密钥分发重做（S7 形态不适配多机） |
| Postgres | 托管（Neon/Supabase/RDS 类，**需确认 pgvector 支持**——Neon/Supabase 原生有） | DSN 切换即可（database-per-service 本就分库）；迁移用 dump/restore 走 restore_pg 同路径 |
| NATS | 3 节点集群（JetStream R3 副本） | 服务端 NATS_URL 多地址，shared/bus 不用改 |
| MinIO | → Cloudflare R2 / S3（objectstore 走 S3 API，原生兼容） | presign 公网端点换 R2 域名（MINIO_PUBLIC_ENDPOINT 机制照用） |
| forge-worker | 多副本随意横扩（无状态，JetStream pull 天然分片） | **容量仍由 key 池决定**——横扩 worker 不等于横扩吞吐 |

**T2 的诚实注脚**：按本站请求画像，web 层多实例可能永远轮不到——锻造经济学（key 池成本/配额）会先成为约束。T2 预案的真实价值在「宿主单点不可接受时」（高可用诉求，而非吞吐诉求）。

## §4 生产宿主选型建议（待选购·选型留站主）

> 购买执行载体：`docs/ops/vps_purchase_guide.md`（2026-06-12 厂商横评 + 价格核实 + step-by-step 下单步骤；推荐首选 Vultr 东京/新加坡）。

### 4.1 规格建议（按分级）

资源核算依据（compose.prod.yml 限额 vs 实际常驻）：

```
常驻内存实测画像（caps 是上限不是占用）：
  8 个 Go 服务 ≈ 0.5–1G 合计 · web(Next.js) ≈ 0.2G · caddy ≈ 0.05G
  embedding(bge-m3) ≈ 3G（最大头，可降级） · postgres ≈ 0.6G+页缓存
  nats/minio/prometheus/grafana/alertmanager ≈ 1G 合计
  → 生产项目常驻 ≈ 6–7G；release 闸期间 staging 第二组容器并行 → 翻倍
```

| 级别 | 规格 | 依据 | 大致月价 |
|---|---|---|---|
| **T0 最低线** | **4 vCPU / 8GB / 100GB NVMe** | 常驻 6–7G 贴顶——必须配 4G swap，staging **用完即 down**（不常驻并行），postgres 限额降回 2g（override 注释给了参数） | ~$20–40 |
| **T0 推荐 ✅** | **8 vCPU / 16GB / 160GB NVMe** | 常驻 6–7G + staging 并行翻倍 + embedding 裕量 + HNSW 建索引峰值，全部有余量；CPU 8 核覆盖「生产+staging 并行 + 宿主构建镜像」三件事叠加 | ~$40–80 |
| T1 垂直顶配 | 16 vCPU / 32GB | T1 触发后的升配终点；再往上钱应花在异源 key 与 T2 拆分 | ~$80–160 |

- **磁盘**：镜像 ~10G + pg（47k 矿 + 业务数据）~10–20G + minio + prometheus 15d + 备份 30d 滚动 ≈ 60–80G → 100G 起步，160G 舒适；必须 NVMe/SSD（pg 与 HNSW 对 IO 敏感）。
- **带宽**：业务流量极小（API JSON + KB–MB 级产物下载，且经 CF 缓存静态面）；5Mbps 保底即可，主流 VPS 默认带宽均富余。**出向必须可达** api.deepseek.com 与 huggingface（embedding 首启拉 2.3G 模型）。
- 架构：x86_64 或 arm64 均可（Go 多阶段构建在宿主本地构建，天然匹配宿主架构——见发布通道，production_launch §0.3）。

### 4.2 厂商路线利弊（诚实列举，选型留站主）

前提：站主已认可 Cloudflare 作入口层（DNS/TLS/CDN）。

| 路线 | 利 | 弊 |
|---|---|---|
| **境外 VPS·亚太节点**（阿里云国际/腾讯云国际 香港、Vultr/DigitalOcean/Linode 东京·新加坡） | **免 ICP 备案**（80/443 直接开服）；CF 橙云全功能；对国内用户 RTT 经香港/日本节点尚可（50–100ms）；DeepSeek 为国内服务商但国际出口可达 | 国内用户经 CF 免费层默认走海外 PoP，TLS 握手 RTT 增加（页面级影响，API 轮询不敏感）；VMQ 回调跨境 +100–300ms（**poller 30s 地板兜底，webhook 只是加速器——延迟不破正确性**，payment_integration_spec §5.1） |
| **境外 VPS·欧美高性价比**（Hetzner、RackNerd 等） | 同上免备案；同规格价格最低（Hetzner 8C16G ≈ €30+） | 国内 RTT 200ms+，CF 缓解有限；VMQ/用户双向延迟最大——适合预算优先 |
| **国内云**（阿里云/腾讯云 轻量或 CVM） | 国内用户延迟最优；VMQ 回调同域毫秒级 | **域名必须 ICP 备案**（周级流程+主体要求）；CF 橙云对国内源站反而绕远（海外 PoP 回源），CF 中国网络需企业版——与既定 CF 入口层方案半冲突；DeepSeek 访问最优 |
| 物理机/裸金属托管 | 性能/价格比最高 | 运维负担（硬件故障自理）与 T0 体量不匹配，不推荐首发 |

**倾向性意见**（非裁决）：T0 取**境外亚太节点 8C16G**（香港/东京/新加坡），与 CF 前提最契合、免备案、支付延迟由 poller 兜底；预算敏感则 Hetzner。若站主已有 ICP 备案主体且重视国内体验，国内云 + CF 仅 DNS（灰云）也是合理形态——但损失 CF 的 CDN/抗 DDoS 面。

### 4.3 开发机 → 生产机发布通道（推荐）

- **推荐 = git 推送 + 生产宿主本地构建**：开发机 push 到 git 远端 → 生产宿主 `git pull` → `scripts/release.sh`（内含 ci→build→staging 闸→滚动→验证）。理由：① 现有 release.sh/staging 闸/rollback 全部假设「仓库与栈同宿主」，零改造即用；② 规避跨架构问题（开发机是 macOS/arm64，registry 路线需 buildx 交叉构建）；③ 不引入 registry 凭据与推拉链路。Go 多阶段构建在 8C16G 上分钟级，构建发生在发布窗口、有 staging 闸隔离，对生产容器干扰可忽略。
- registry 路线（开发机/CI buildx 构建 → 私有 registry → 宿主 pull）登记为 **P1 升级**：当构建干扰生产成为实际问题、或 GitHub CI 落地（agent_ops_loop §3 T-1）时再切，release.sh 改 build 步为 pull 即可。

---

> 回写指针：ops_and_deploy §10（容量分级登记 + 上线 checklist 指针）；OPEN_ISSUES §7.15（形态裁决销项）；上线执行载体 = `docs/ops/runbooks/production_launch.md`（从裸机 SSH 开始）。
