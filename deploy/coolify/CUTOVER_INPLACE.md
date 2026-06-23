# 做法二 · 原地同机蓝绿切换(卷收养,分钟级维护窗)

正式机已上线、postgres/minio 卷里是真实数据。本法**不搬数据**:Coolify 部署的 green 栈
用 `external` 收养 blue 的现有命名卷(`deploy/coolify/docker-compose.coolify.yml`)。

- **blue** = 现网 `make up` 栈(Caddy 占 80/443)
- **green** = Coolify 管的部署(Traefik 接管 80/443,挂同一批 `windborne_*` 卷)
- 仓库 `/home/ops/windborne`,compose 项目名 `windborne` → 卷名 `windborne_postgres-data` 等。

> 铁律:**blue 与 green 的 postgres/minio 绝不可同时挂同一卷**(数据损坏)。
> 维护窗 = `make down` blue → Coolify 起 green。两阶段把停机压到分钟级。

---

## §1 备份(必做,在窗口前,零停机)

```bash
cd /home/ops/windborne
set -a; . ./.env; set +a
TS=$(date +%Y%m%d-%H%M%S); B="$HOME/wb-backup-$TS"; mkdir -p "$B"

# postgres 全库逻辑备份(超级用户)
docker exec -e PGPASSWORD="$POSTGRES_PASSWORD" "$(docker compose ps -q postgres)" \
  pg_dumpall -U postgres > "$B/pg_all.sql"
test -s "$B/pg_all.sql" && echo "pg dump ok: $(wc -c < "$B/pg_all.sql") bytes"

# minio 工件镜像到本地
docker run --rm --network windborne_internal -v "$B:/bk" --entrypoint sh minio/mc -c \
  "mc alias set s http://minio:9000 $MINIO_ACCESS_KEY $MINIO_SECRET_KEY >/dev/null && \
   mc mirror --overwrite s/windborne-artifacts /bk/artifacts && mc ls -r /bk/artifacts | wc -l"

echo "备份落在 $B —— 强烈建议再 scp 到异机/对象存储"
```
**没有这步成功,不进窗口。** 卷收养虽不搬数据,但 down→up 任何意外都靠它兜底。

---

## §2 Phase 0 · 预装 Coolify(窗口前,blue 仍在服务,零停机)

目标:把耗时的「装平台 + 配资源」放到停机窗之外。

1. 装 Coolify,但让它的 Traefik **先用备用端口**(不抢 blue 的 80/443):
   - 跑 `sudo COOLIFY_FORCE=1 bash scripts/coolify_bootstrap.sh`(端口守卫会因 80/443 被
     blue 占用而拦,`COOLIFY_FORCE=1` 放行;装完**立刻**去 Coolify Settings → 把代理
     入口改成 8090/8453,避免 Traefik 与 Caddy 抢端口崩溃)。
   - 若你愿意接受十几分钟窗,可跳过改端口,直接在 §3 里「down blue 后再装」。
2. Coolify UI:**+ New → Project `windborne` → Environment `production`**。
3. **+ New Resource → Docker Compose**(Git Repository):
   - Compose 文件填两个(base + 叠加层):`deploy/docker-compose.yml` 与
     `deploy/coolify/docker-compose.coolify.yml`(后者带 external 卷)。
   - **Environment Variables** → 粘贴正式 `.env` 全文(密钥,Coolify 加密存)。
   - **Domains** → 见 §4 代理。
   - **先不点 Deploy**(green 的 postgres 会撞 blue 的卷)。

---

## §3 Phase 1 · 维护窗(分钟级,从这里开始停机)

```bash
cd /home/ops/windborne
# 1. 停 blue(释放 80/443 + 卷)。down 不带 -v,卷保留给 green 收养。
make down

# 2.(若 Phase 0 用了备用端口)把 Coolify Traefik 切回 80/443:Settings → Proxy → 80/443 → 重启代理
```
3. Coolify UI → 那个 Docker Compose 资源 → **Deploy**。green 起栈,7 个卷收养成功即读到真实数据。
4. 看 Coolify 实时日志:各服务 healthy + gateway `/healthz`。
5. 立刻做 §5 验收。窗口在「green 正常服务 windborneos.com」时结束。

> 预估:Phase 0 做足时,Phase 1 停机 ≈ `make down` + green 起栈 + 健康 ≈ **3–8 分钟**。
> 没做 Phase 0(窗口内现装 Coolify):≈ **15–20 分钟**。

---

## §4 代理 / TLS(做法二唯一需机上定夺 + 实测的点 —— 不硬造)

Traefik 接管 80/443 后,windborneos.com 的入口二选一:

- **选项 A(推荐,改动最小):Caddy 退到 HTTP-only 内网,Traefik 在前。**
  Caddy 的 Accept 头 `/v1` vs 页面分流逻辑保留。但现网 Caddyfile 站点地址是
  `{$PUBLIC_HOST}` → 会自动签 Let's Encrypt(blue 灰云下正确,**不能改全局 Caddyfile**)。
  做法:给 green 用一份 **HTTP-only 的 Caddyfile**(站点写 `http://{$PUBLIC_HOST}`,或加全局
  `auto_https off`),只在 Coolify 部署里挂载它;Traefik 终止 TLS、转发到 front-proxy:80。
  → 需在机上准备这份 green 专用 Caddyfile 并实测一次。

- **选项 B(退役 Caddy,Traefik 直连):** 用 Traefik 路由复刻 Accept 分流(label 草案,**须按你
  Coolify 版本验证、并关掉 Coolify 对这些服务的自动 label**):
  ```
  # gateway:/v1 与 /webhooks
  traefik.http.routers.wb-api.rule=Host(`windborneos.com`) && (PathPrefix(`/v1`) || PathPrefix(`/webhooks`))
  traefik.http.routers.wb-api.priority=100
  traefik.http.routers.wb-api.service=gateway
  # gateway:/me 仅当 Accept: application/json
  traefik.http.routers.wb-meapi.rule=Host(`windborneos.com`) && PathPrefix(`/me`) && HeadersRegexp(`Accept`, `application/json`)
  traefik.http.routers.wb-meapi.priority=90
  traefik.http.routers.wb-meapi.service=gateway
  # 兜底 → web
  traefik.http.routers.wb-web.rule=Host(`windborneos.com`)
  traefik.http.routers.wb-web.priority=10
  traefik.http.routers.wb-web.service=web
  # storage 站 → minio(MINIO_PUBLIC_ENDPOINT 的 host)
  traefik.http.routers.wb-storage.rule=Host(`storage.windborneos.com`)
  traefik.http.routers.wb-storage.service=minio
  ```
  TLS 由 Traefik 的 Let's Encrypt 出证(Coolify 默认开)。

首切**建议选项 A**(少动逻辑);稳定后想减一跳再考虑 B。无论哪个,切流前务必在 green 临时
域名上把 §5 金线跑绿。

---

## §5 验收(切 windborneos.com DNS 之前)

```bash
cd /home/ops/windborne
# green 临时域名或本机边缘上跑金线(GL-1..5:充值/锻造/交付/隔离)
STAGING_BASE_URL=https://<green-临时域名> bash scripts/staging_goldline.sh
```
外加人工抽查:迁移后真实账号能登录、钱包余额与 blue 一致、历史订单/技能可见、下载签名 URL 公网 200。
全绿后,把 `windborneos.com` 的 Cloudflare 记录指向本机 Traefik(green)。**blue 不要 down**,留作回滚。

---

## §6 回滚

- **切流前/中失败**:Coolify 停 green 资源 → `make up` 拉回 blue(Caddy 重占 80/443)→ DNS 不动。分钟级。
- **切流后短期内**:DNS 切回 blue。⚠ 切流后 green 上新产生的订单/钱包变更**需反向补回 blue**才不丢单
  (§1 备份 + green 增量 dump)。故观察期内优先「原地修 green」,DNS 回切是最后手段——这正是切流前金线必须全绿的原因。
- 稳定 1–2 个发布周期后再 `make down` blue / 决定是否退役 `cd-deploy.yml`(建议长期保留为破窗)。
