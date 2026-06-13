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

## 查询路径的降级（与本回填解耦）

生产 nailforge-control 的 embedclient 带熔断器（连续 3 失败跳闸 → 冷却期毫秒级 FTS fallback → 30s 半开探测自动恢复）+ 查询向量 LRU 缓存，指标见 observability_spec §1.6（`embed_requests_total{outcome}` / `embed_breaker_state` / `embed_cache_*`）。回填期间停/启生产 embedding 容器不影响锻造可用性。
