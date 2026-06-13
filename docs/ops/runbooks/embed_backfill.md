# Runbook · 材料向量批量回填（embed-backfill）

> 适用场景：47k 初矿向量回填、未来续矿后补向量、换 embedding 模型后全量重算。
> 纪律（capacity_assessment）：**批量 embedding 绝不在生产宿主跑**——生产 TEI 只服务查询路径。

## 架构

```
Mac（开发机, MPS）                          生产机 139.180.146.142
┌──────────────────────────┐               ┌─────────────────────────┐
│ embed_backfill_server.py │← R 8089 隧道 ←│ embed-backfill-linux    │
│ (BGE-M3, TEI 兼容 /embed)│               │ （直连 PG 容器 IP 写库）│
└──────────────────────────┘               └─────────────────────────┘
```

三条腿由 `scripts/embed_backfill_orchestrate.sh` 一个进程树统一拉起/退出。

## 用法

```bash
# 标定（先跑 100 条得到吞吐与 ETA，决定并发）
EMBED_SERVER_FLAGS=--fp16 scripts/embed_backfill_orchestrate.sh ops@<prod-ip> --calibrate 100 --concurrency 8

# 全量（长任务，挂后台；nohup/tmux 看环境）
EMBED_SERVER_FLAGS=--fp16 scripts/embed_backfill_orchestrate.sh ops@<prod-ip> --concurrency 8
```

- `--concurrency` 必须压在标定值以内（Mac 端模型推理有互斥锁天然背压，并发只用于隐藏 WAN/DB 延迟；2026-06-12 实测 fp16+并发 8 ≈ 36-48 条/分钟，并发 16 无增益）。
- `--fp16` 半精度 ≈2x 吞吐，对 bge-m3 余弦漂移 <1e-3，可忽略。
- 维度契约：bge-m3 = 1024 = forge-0005 `vector(1024)` = `EMBEDDING_DIM`，换模型必须新迁移重建列与索引。

## 鲁棒性契约（2026-06-12 破坏性实测通过）

- **逐父事务原子**：父行 embedding UPDATE + 全部 chunk 行落库在**同一事务**——任意时刻 kill，要么整父落齐、要么保持 NULL，不存在"父有向量无块"的脏态。
- **幂等续跑**：只选 `embedding IS NULL` 的父行，重启即从断点继续，无重复无丢失。
- **失败 skip 清单**：embed 调用经 embedclient 3 次退避重试后仍失败 → 记 SKIP 日志、游标继续推进，不卡死全量；SKIP 行保持 NULL，由收尾补扫捞回。
- **隧道断线自动重连**：编排器内 while 循环 3 秒重连；断线窗口内的在途行按 SKIP 处理。
- **进程被 kill**：编排器外层重试循环（≤5 次）自动重启远端二进制续跑。

### Mac 中途休眠/崩溃的最坏后果

**= 无损。** 远端二进制失去 embed 端点后在途行 SKIP/退出，库内不会留半行（逐父事务保证）；Mac 恢复后重跑编排器即从断点继续。长跑期间建议 `caffeinate -is` 防休眠。

### 收尾必做：补扫 + 核对 + 索引

```bash
# 1) 再跑一遍编排器（只处理 SKIP 留下的 NULL 行，几分钟内收敛）
# 2) 核对：父行 embedding 非空数 = 父行总数；无重复块、无孤儿块
docker compose ... exec -T postgres psql -U windborne -d forge_db -c "
  SELECT count(*) FILTER (WHERE parent_id IS NULL AND embedding IS NULL) AS still_null,
         (SELECT count(*) FROM (SELECT parent_id, chunk_idx FROM materials
            WHERE parent_id IS NOT NULL GROUP BY 1,2 HAVING count(*)>1) d) AS dup_chunks,
         (SELECT count(*) FROM materials c JOIN materials p ON c.parent_id=p.id
            WHERE p.embedding IS NULL) AS orphan_chunks
  FROM materials LIMIT 1"
# 3) HNSW 已建（forge-0005），全量灌入后夜间低峰 REINDEX 收紧图结构（注意 maintenance_work_mem）：
#    REINDEX INDEX CONCURRENTLY ix_materials_embedding;
# 4) 混合检索实查 3 条语义 query 对比纯 FTS，确认向量通道激活
```

## 云 GPU 形态（迁移 path A1，2026-06-13 站主拍板）

> 背景：本机 Mac 回填停滞在 16.4%（8921/54515），且站主决定把**同一个 BGE-M3 + TEI**搬到阿里云 GPU，
> 生产 `EMBEDDING_URL` 指过去——**代码零改、向量零重嵌**，并用它把剩余 ~4.56 万行补到 100%。
> 关键：云端只是换了 embedding 的**算力位置**，模型/维度/normalize 不变 → 旧 16% 向量与新回填向量同空间。

### 拓扑（替代 Mac+反向隧道）

```
阿里云 GPU ECS (TEI /embed, BGE-M3)  ←HTTPS─  生产宿主  ─→  生产 PG（容器本地）
```

云端 GPU 承担 embedding 推理；生产宿主只跑轻量 `embed-backfill-linux`（DB 本地写 + 出向 HTTP），
**仍不在生产 CPU 上做批量 embedding**（capacity_assessment 纪律不破）。

### 选型：GPU ECS 原生 TEI（首选，零代码改动）

- `docker run ghcr.io/huggingface/text-embeddings-inference:turing-1.x --model-id BAAI/bge-m3`
  暴露**原生 TEI `POST /embed`**（`{"inputs":[...]}` → `[[f32…]]`，默认 normalize=true）——
  与 `embedclient.HTTP`（client.go）**逐字节兼容**，`EMBEDDING_URL` 指过去即可，**embedclient/embed-backfill 零改**。
- 鉴权：用**安全组只放行生产宿主公网 IP**（无需 token）。embedclient 只发 `Content-Type`，不发 `Authorization`。
- **PAI-EAS 托管**：更省运维，但端点带 `Authorization: <token>` 头、路径可能非 `/embed`。要用它必须先给
  `embedclient.HTTP` 加一个可选鉴权头（`EMBEDDING_AUTH` env → `req.Header.Set("Authorization", …)`，约 10 行 +
  config 一键 + 回填工具透传）。**为守住 A1「零代码改动」初衷，首选 GPU ECS 原生 TEI**；PAI-EAS 仅在站主明确要托管时再走改动面。

### 站主开通步骤（照做清单）

1. 阿里云控制台 → ECS → 创建实例：
   - 地域：与延迟无关（回填是离线批量），就近/便宜即可（如华东）；查询侧延迟由 §9.3 熔断+缓存兜底。
   - 规格：**入门 GPU 足够**跑 bge-m3（如 `ecs.gn6i`/`ecs.gn7i` T4 一卡，或同档 A10）；**按量付费/抢占式**省钱，回填完即可释放或缩容。
   - 镜像：Ubuntu 22.04 + 安装 NVIDIA 驱动 + Docker + nvidia-container-toolkit（或直接选阿里云 GPU 驱动预装镜像）。
   - 系统盘 ≥ 60G（bge-m3 权重 + 镜像）。
2. 安全组：入方向**只放行生产宿主 `139.180.146.142/32` 到 TEI 端口（如 8080）**；其余拒绝。**不要对公网全开**。
3. 起 TEI（GPU）：
   ```bash
   docker run -d --gpus all -p 8080:80 \
     -v $PWD/tei-data:/data \
     ghcr.io/huggingface/text-embeddings-inference:turing-1.5 \
     --model-id BAAI/bge-m3 --max-client-batch-size 64
   # 自检：返回 1024 维向量
   curl -s -X POST http://127.0.0.1:8080/embed -H 'content-type: application/json' \
     -d '{"inputs":["你好"]}' | python3 -c 'import sys,json;print(len(json.load(sys.stdin)[0]))'
   ```
   （镜像 tag 按卡架构选：T4/A10=`turing-*`/`ampere-*`，以官方 README 为准。）
4. （建议）前面挂一层 TLS：直接 `https://<gpu-ip-or-domain>:8080`，或用 Caddy/nginx 自签/LE。回填可走明文 http（安全组已锁源 IP），查询侧切 `EMBEDDING_URL` 建议用 https。

**站主需要回传给我**：① TEI endpoint URL（如 `http://<gpu-ip>:8080` 或 `https://embed.windborneos.com`）；
② 若用 PAI-EAS：endpoint + token（并接受 embedclient 加鉴权头的小改动）。

### 一致性校验（硬门，切换/回填前必须过）

`scripts/embed_consistency_check.py`（stdlib，任意机器可跑）：抽样**已嵌入**的父行，按
`parentText = title+"\n"+description+"\n"+content[:6000 runes]`（= nailforge `parentEmbedContentCap`）重建原文，
打云端 `/embed`，与**库里存量向量**比余弦。`min cosine ≥ 0.999` 才算同空间、才允许混排与切换。

```bash
# 1) 在生产机导样本（200 条已嵌入父行）
docker exec deploy-postgres-1 psql -U postgres -d forge_db -t -A -c "
  SELECT json_agg(r) FROM (
    SELECT id, title, description, content, embedding::text AS embedding
    FROM materials WHERE parent_id IS NULL AND embedding IS NOT NULL
    ORDER BY random() LIMIT 200) r" > /tmp/sample.json
# 2) 校验（可选 --reference-url 指本机旧 BGE-M3 做云-vs-本机双重比对）
python3 scripts/embed_consistency_check.py --sample /tmp/sample.json \
  --cloud-url http://<gpu-host>:8080 --dim 1024 --threshold 0.999
# 退出码 0=PASS 才继续；1=FAIL 则禁止切 EMBEDDING_URL（旧/新向量空间不一致会污染检索）
```

### 回填（校验通过后）

`scripts/embed_backfill_cloud.sh`（无 Mac/隧道腿；生产宿主直连云端，复用 embed-backfill 二进制 + 续跑重试 + 收尾核对）：

```bash
# 标定（吞吐+ETA，GPU 并发可远高于 Mac MPS）
scripts/embed_backfill_cloud.sh ops@139.180.146.142 http://<gpu-host>:8080 \
  --i-ran-consistency-check --calibrate 200 --concurrency 16
# 全量（长任务，nohup/tmux）
scripts/embed_backfill_cloud.sh ops@139.180.146.142 http://<gpu-host>:8080 \
  --i-ran-consistency-check --concurrency 16
```

脚本带**硬门**：不传 `--i-ran-consistency-check` 直接拒跑（exit 2）；先探活端点 vector 形状，再确保
`embed-backfill-linux` 存在（缺则用 golang 容器从 CD 同步的源码现编），续跑重试 ≤5 次，收尾打印 still_null 计数。

### 收尾（同本机形态）：补扫 + 核对 + REINDEX + 混合检索复算

回填到 0 NULL 后，按下文「收尾必做」核对父行/块行一致；夜间 `REINDEX INDEX CONCURRENTLY ix_materials_embedding`；
再用同一 brief（`一个ppt 生产的nail`）复算检索，确认 `pptx-skill`/`slides-generator`/`slidev` 进命中集、confirm 翻 materials_sufficient（即 OPEN_ISSUES §7.x「原料不足」误判修复，forge `c73b9092`）。

### 切 EMBEDDING_URL（查询侧，校验通过后才切，留回滚）

生产 `/home/ops/windborne/.env` 把 `EMBEDDING_URL` 指云端 TEI（不回显 secret；保留旧值便于回滚）；
重启 nailforge-control 生效。切换前后看 `embed_breaker_state`/`embed_requests_total{outcome}` 确认健康。

## 查询路径的降级（与本回填解耦）

生产 nailforge-control 的 embedclient 带熔断器（连续 3 失败跳闸 → 冷却期毫秒级 FTS fallback → 30s 半开探测自动恢复）+ 查询向量 LRU 缓存，指标见 observability_spec §1.6（`embed_requests_total{outcome}` / `embed_breaker_state` / `embed_cache_*`）。回填期间停/启生产 embedding 容器不影响锻造可用性。
