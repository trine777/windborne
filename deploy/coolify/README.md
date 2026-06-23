# windborne · Coolify 可视化部署平台(预发布 + 发布)

把 windborne 的部署/预发布从「bash + GitHub Actions SSH」迁到 **Coolify**——一个自
托管的 Vercel 式 PaaS,给出 git-push 自动发布、内建 prod/staging 多环境与 PR
preview、env / 实时日志 / 一键回滚的**全程可视化管理**。

底座不丢:Coolify 部署的就是现有 `deploy/docker-compose.yml`;`.env` / `.env.staging`
变成它两个 Environment 的变量组;`release.sh` 的 staging 金线闸保留为部署后健康门。

---

## A. 为什么 Coolify(不是 Dokploy)

| 维度 | Coolify ✅选用 | Dokploy(轻量备选) |
|---|---|---|
| Docker Compose 资源 | 原生,直接吃多服务 compose | 原生,同样支持 |
| 多环境 + PR preview | 内建 Environments + preview deploy | 有,较新 |
| 反代/证书 | 内建 Traefik + Let's Encrypt | Traefik,需 swarm |
| 备份 | 内建 S3 数据库备份 | 较弱 |
| 社区/成熟度 | 大、文档全、踩坑帖多 | 新、更轻 |
| 控制面内存 | ~1–1.5GB | ~0.5–0.8GB |

结论:**Coolify** 功能/成熟度更稳,适合做长期发布平台。**只有当 4C8G 内存实在
吃紧**(prod+staging+构建+控制面叠加 OOM)时,换 Dokploy 或把控制面挪到独立小机
(见 §B 方案二)——本目录所有 env/域名/compose 适配对两者通用。

---

## B. 控制面放哪(两种拓扑,按预算选)

**方案一 · 单机(默认,零新增成本)** —— Coolify 装在正式 VPS,管本机 Docker。
```
Cloudflare(DNS/WAF)→ VPS:443 Traefik(Coolify)→ windborne front-proxy(Caddy,内网)
                                              → gateway → 6 服务 → pg/nats/minio
                     ↘ VPS:8000 Coolify UI(SSH 隧道 / Access 保护)
```
代价:控制面 +~1.5GB。**必配 4G swap**(bootstrap 脚本已做),`staging 用完即 down`
纪律仍生效。

**方案二 · 控制面分离(推荐,若再开 BTCPay 小机则零额外成本)** —— Coolify 装在你
本就计划的 BTCPay 独立小机(Vultr $6/月级),正式 VPS 作为 **remote server** 经 SSH
纳管。正式机不背控制面内存,Caddy/Traefik 之争也更干净。
```
[控制面小机] Coolify UI + 编排  ──SSH──▶  [正式 VPS] Traefik + windborne 栈
```

切换两方案只是「Coolify 里把目标 server 选本机还是 remote」,compose/env 不变。

---

## C. 接入清单(装完 Coolify 后在 Web UI 做)

前置:在 VPS/小机上跑 `sudo bash scripts/coolify_bootstrap.sh`(装平台 + swap)。

1. 浏览器开 `http://<host>:8000` → 注册首个账号(即 owner)。
2. **Sources** → 连 GitHub(GitHub App)→ 授权 windborne 仓库。
3. **+ New → Project** `windborne`,建两个 **Environment**:`production`、`staging`。
4. **production 环境**
   - **+ New Resource → Docker Compose**(Based on a Git Repository)
   - Repository = windborne,Compose path = `deploy/docker-compose.yml`
   - **Environment Variables** → 粘贴正式 `.env` 全文(密钥不进 git,Coolify 加密存)
   - **Domains** → 给 `web` 服务绑 `windborneos.com`(见 §D 代理)
   - **Deploy** → 构建/拉起/健康检查日志全程可视化
5. **staging 环境** → 同样建 Docker Compose 资源
   - env 粘贴 `.env.staging`(本仓 `.env.staging.example` 是模板;已隔离密钥 + ENV=dev)
   - Domain = `staging.windborneos.com`
   - 这复用了你已做好的 staging 隔离配置,不重造。
6. **自动部署**:Settings → Webhooks 打开 → push main 自动部署 production;
   开 PR 自动起 preview(独立临时域名)。
7. **回滚**:资源 → Deployments → 选历史版本 → Rollback(替掉 `cd-rollback.yml`)。

---

## D. 代理共存:Traefik(Coolify)+ Caddy(windborne)

windborne 的 front-proxy(Caddy)做一件 Traefik 不便做的事:按 `Accept` 头把
`/v1` `/me` `/webhooks` 分流到 gateway、把页面导航留给 Next(FRONTEND_TECH_DESIGN §3)。
所以**保留 Caddy 在内网**,让 Coolify 的 Traefik 按域名把流量交给它:

- 去掉 front-proxy 的宿主端口发布(`80:80/443:443`)——Traefik 接管对外 443。
- 在 Coolify 给 front-proxy 服务设 Domain = `windborneos.com`(Traefik 自动加 label +
  签 Let's Encrypt),内部转发到 Caddy 的 80。
- staging 同理:front-proxy → `staging.windborneos.com`。

> 若想更彻底:也可把 Caddy 的 Accept-头分流逻辑改写成两个 Coolify 服务(web、gateway)
> 各自绑同域不同 path + header 规则,退役 Caddy。**首迁不建议**——先求稳,Caddy 留着。

Cloudflare:DNS 橙云(proxied)指向 VPS;Traefik 出 Let's Encrypt 证书,或用
Cloudflare Origin 证书 + Full(strict)。WAF/CDN 不变(load_test §7 链路保留)。

---

## E. env / 密钥怎么搬(关键:别再硬编码 `../.env`)

现状坑:base compose 的 `x-go-service` 硬编码 `env_file: ../.env`。在 Coolify 里:
- Coolify 部署前会把你在 UI 填的 Environment Variables **写成 `.env`** 放到构建工作目录,
  所以 `env_file: ../.env` 在 production 环境**天然生效**(读到的就是你贴进去的正式密钥)。
- staging 环境贴 `.env.staging` 的内容(Coolify 同样落成 `.env`),配合本仓
  `deploy/compose.staging.yml` 的 `env_file: !override ../.env.staging` 隔离(已做)。
- 真实密钥只存在 Coolify(加密)+ VPS 本地,**永不进 git**(`.gitignore` 已收口 `.env.*`)。

迁移即「把 `.env` / `.env.staging` 的内容粘进 Coolify 两个环境的 env 面板」,一次性。

---

## F. 这套替换/保留了什么

| 现有件 | 迁后处置 |
|---|---|
| `cd-deploy.yml`(SSH+rsync+release.sh) | **替**为 Coolify git-push 部署(保留为破窗回退) |
| `cd-rollback.yml` | **替**为 Coolify 一键 Rollback |
| `make up` / 手动 compose | **替**为 Coolify Deploy 按钮 |
| `.github/workflows/ci.yml`(go/web/secret/compose 校验) | **留**:仍是合并前测试闸 |
| `release.sh` staging 金线闸(GL-1..5) | **留**:接成 Coolify 部署后 Post-deploy command / 健康门 |
| `deploy/docker-compose.yml` + `.env*` | **留**:就是 Coolify 部署的底座 |
| Grafana / Prometheus / Alertmanager | **留**:指标可视面继续用(Coolify 管生命周期) |

---

## G. 蓝绿切换(正式机**已上线且有状态**,零停机、不丢数据)

前提铁律(本节因「正式已在跑」而存在):
- **代理冲突**:Coolify 的 Traefik 要占 80/443,正式机 Caddy 正占着 → **不可**在活的正式机上直接跑 bootstrap(脚本已加端口守卫拦截)。
- **真实数据**:正式 postgres/minio 卷里是真实订单/钱包/账号 → Coolify 新部署默认起**空卷**,必须显式迁数据,不能当无状态切。

因此走标准蓝绿(blue=现网 `make up` 栈;green=Coolify 管的新部署):

1. **控制面**:在小机/绿机跑 `coolify_bootstrap.sh`(§B;**不在**活的正式机上跑)。
2. **green 部署**:Coolify 建 windborne 资源(Docker Compose),env 贴正式 `.env`,**先绑临时域名** `cf-test.windborneos.com`,起栈——此时 green 是空库。
3. **数据迁移(关键一步)**,停机窗口可压到分钟级:
   ```bash
   # 蓝机导出 → 绿机导入(7 个库逐个;或 pg_dumpall)
   blue:  docker exec <blue-postgres> pg_dump -U windborne -Fc <db> > <db>.dump   # 各业务库
   green: docker exec -i <green-postgres> pg_restore -U windborne -d <db> < <db>.dump
   # minio 工件镜像
   mc mirror blue/windborne-artifacts green/windborne-artifacts
   ```
   做法二(同机不换卷):若 green 与 blue **同机**,可让 Coolify 资源直接挂载现有命名卷
   (`external: true` 引用 `windborne_postgres-data` 等)→ 真·零数据迁移,但需先腾 80/443
   给 Traefik(短维护窗停 Caddy)。**跨机蓝绿用做法一,同机原地用做法二。**
4. **冻结增量**:迁移窗口内把 blue 设只读/停新单(或选低峰),迁完做一次增量补差(再跑一遍
   pg_dump 的增量表 / `mc mirror` 幂等补齐)。
5. **green 验收**:`staging.windborneos.com` 或 green 临时域名跑 `staging_goldline.sh` GL-1..5
   (充值/锻造/交付/隔离全绿)+ 抽查迁移后的真实账号能登录、钱包余额正确。
6. **切流**:把 `windborneos.com` 的 Cloudflare DNS / 路由指向 green 的 Traefik。blue 栈**保留**
   (不 down),作分钟级回滚目标。
7. **观察期**:稳定 1–2 个发布周期后再 down blue / 决定是否退役 `cd-deploy.yml`(建议长期保留为破窗)。

> 回滚:DNS 切回 blue(Caddy)。注意——**切流后 green 上产生的新数据需反向补回 blue 才能回滚不丢单**,
> 所以观察期内优先「原地修 green」,DNS 回切是最后手段。这正是切流前金线必须全绿的原因。

---

## H. 一句话

底座(compose + env + 金线闸)全部复用;Coolify 只接管「构建→多环境部署→域名/证书→
回滚」并把它们变成**可视化点点点**。安装在 VPS 上一条命令(`scripts/coolify_bootstrap.sh`),
其余在 Web UI 完成,本文 §C 是逐条清单。
