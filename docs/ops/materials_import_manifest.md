# NailForge 原料库迁移清单（materials import manifest）

> Status: 站主复核面。机器可读正本为同目录 `materials_import_manifest.yaml`
> （改判 `ip_grade`/`category` 直接改 yaml 后重跑导入即可，幂等覆盖）。
> 执行：2026-06-12，站主指令「把 nailforge 的原料库迁移」。

## 1. 源头清单（NailForge = `/Users/trine/windborneos/NailForge`）

### 1.1 迁入项

| # | 源路径 | 内容性质 | 规模 | source | category | ip_grade |
|---|--------|---------|------|--------|----------|----------|
| 1 | `materials/fulltext/*.md` | SkillsMP 开源 skill 市场采集的 skill 全文（原料场主矿，BLUEPRINT「从外部世界采集钉子原料」的落点） | 46,969 条 / 392,374,828 字符 (~392MB) | `skillsmp` | `domain_reference` | `commercial`（见 §2 注 a） |
| 2 | `materials/batches/*.yaml` | 同矿的批次索引元数据（name/author/description/url/stars/fetched_at），导入时与 fulltext 按 id join，不单独成行 | 771 批 / 52,327 条目 / ~35MB | （并入 #1） | — | — |
| 3 | `theory/substance/frontend_design_substance_lib.md` | 质源库：前端 5 流派真规则 + 反 slop 清单（theory 市场化树，形质二分之「质」） | 11,267 字符 | `nailforge_theory` | `quality_source` | `commercial` 候选 |
| 4 | `warehouse/content_workshop/ppt_bakeoff/design_philosophy_lib.md` | 质源：huashu 5 流派×20 设计哲学真锚 | 1,186 字符 | `nailforge_warehouse` | `quality_source` | `commercial`（见 §2 注 d） |
| 5 | `warehouse/content_workshop/ppt_bakeoff/fengyin_design_lib.md` | 质源：风隐设计学（品牌美学内核，蒸馏自 culture_manifesto） | 4,900 字符 | `nailforge_warehouse` | `quality_source` | `internal_only`（方法论节已抽 #6，见 §2 注 e） |
| 6 | 本仓 `docs/ops/materials/*.md`（经 sync 进 `selfwritten/`） | windborne 自写质源 5 条：fengyin 方法论节抽取、文案语感正面判则、设计流派参数锚、图示构造判则、HTML deck 工艺 rev2 | ~13K 字符 | `selfwritten` | `quality_source` | `commercial` |

### 1.2 探查后排除项（不迁）

| 源路径 | 性质 | 排除理由 |
|--------|------|---------|
| `materials/skill_index.json` (159MB) | 倒排索引 | 派生物，windborne 侧由 Postgres FTS 重建检索 |
| `materials/.rag_chroma/` | chromadb 向量库 | 派生物；向量化是 TBD-C 的 pgvector 演进路径，不搬旧索引 |
| `materials/grounded_workspace/`、`materials/warehouse/saas_builder/` | 公理压测/试点实验产物 | 实验工件，非原料 |
| `materials/tools/`、`fetch_*.py`、`skill_indexer.py`、`rag_index.py` | 采集/索引脚本 | 工具非原料；采集续矿仍在 NailForge 侧进行 |
| `warehouse/content_workshop/ppt_agent_v5_substance/organ.yaml` | organ 钉（成品） | 是成品库制品非原料；其引用的质源即 #4 已入列 |
| `theory_formal/` | 形式化理论 | 站主未明示放开，零进入 |

## 2. IP 分级原则与待复核项

分级原则（站主 2026-06-12 指令）：

- `theory/` 市场化树下的 → `commercial` 候选；
- `warehouse/` 与 `theory_formal/` 来源 → 默认 `internal_only`（站主未明示放开）；
- `commercial` = 可注入商品 nail（锻造检索面 `GET /internal/materials/search` 硬过滤只回 commercial）；`internal_only` = 仅内部参照，永不进入商品 nail。

**复核结论（✅站主拍板 2026-06-12）：**

- (a) **#1 SkillsMP 矿 46,969 条维持 `commercial`**：公开市场来源，风险可接受；后续个别 license 出问题逐条下架（github_url 溯源字段保留在 batch 元数据中，可定位）。
- (b) **#3 frontend_design_substance_lib 维持 `commercial`**：站主裁定文头的 warehouse 同源引用不构成血统问题——「nail 重构后完全不同，不用引用」（转换器范式下质源经蒸馏重组进入 nail，非原文引用，warehouse 出处标注无传染性）。
- (c) #4/#5 按原则默认 internal_only，无争议；放开需站主明示。
- (d) **#4 design_philosophy_lib 整条改 `commercial`**（✅站主裁决 2026-06-12「IP 放开」第①项）：流派参考公域设计史实，无品牌私有内容。
- (e) **#5 fengyin_design_lib 只放方法论节**（✅站主裁决 2026-06-12「IP 放开」第②项）：通用设计方法论（语言风格方法 + 反 AI-slop 工艺）抽成新矿 `selfwritten/fengyin_design_methodology.md` 标 commercial；品牌私有美学（美学内核句/品牌配色铁律/品牌意象/品牌名锚点/内容质源节）不抽，原条维持 internal_only。
- (f) #6 自写质源：windborne 自有 IP，`commercial`；正文随仓走 git（`docs/ops/materials/` 为正本，sync 脚本拷贝到 `data/materials/selfwritten/` 入料），机器蒸馏矿则走 `origin=machine_distilled` + `review_status=pending_review` 复核门（见 forge_order_loop_spec §10）。

分级统计（当前判定）：`commercial` 46,976 条（46,969 外源矿 + 2 库质源 + 5 自写质源），`internal_only` 1 条（fengyin_design_lib）。

## 3. 关键约束：原料正文不入 git 仓

- 本仓只进：本 manifest（.md + .yaml，路径+元数据）、同步脚本 `scripts/materials_sync.sh`、导入工具 `backend/cmd/materials-import`。
- 原料正文落在本地 `data/materials/`（已加 `.gitignore`），由 `scripts/materials_sync.sh` 从 NailForge 源重建，可随时删除重同步。
- 镜像同样不打包原料：`backend/Dockerfile` 构建上下文是 `backend/`，`data/` 在仓根之下、上下文之外，天然隔离。

## 4. 导入工具用法

```bash
# 1) 同步原料到本地目录（可重复执行，rsync --delete 对齐）
scripts/materials_sync.sh [NAILFORGE_ROOT=/Users/trine/windborneos/NailForge]

# 2) 预览（不发任何请求；输出每组条数/字符数/缺元数据数/样例）
cd backend && go run ./cmd/materials-import \
  --dir ../data/materials \
  --manifest ../docs/ops/materials_import_manifest.yaml \
  --dry-run

# 3) 实导（幂等：服务端按 (source, external_id) upsert，重跑=覆盖更新）
go run ./cmd/materials-import \
  --dir ../data/materials \
  --manifest ../docs/ops/materials_import_manifest.yaml \
  --endpoint http://127.0.0.1:<nailforge端口> \
  --token "$INTERNAL_TOKEN" \
  [--concurrency 8] [--limit N]   # --limit 每组截断，冒烟用
```

nailforge-control 的 `/internal/**` 在 compose 网内不暴露宿主端口时，用一次性容器在栈网内跑（test 与 prod 同形）：

```bash
cd backend && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o ../bin/materials-import-linux ./cmd/materials-import
docker run --rm --network <栈网名> \
  -v "$PWD/../bin/materials-import-linux:/materials-import:ro" \
  -v "$PWD/../data/materials:/data/materials:ro" \
  -v "$PWD/../docs/ops/materials_import_manifest.yaml:/manifest.yaml:ro" \
  golang:1.25-alpine /materials-import \
    --dir /data/materials --manifest /manifest.yaml \
    --endpoint http://nailforge-control:8085 --token "$INTERNAL_TOKEN"
```

## 5. 持久化形态（生产）

- **test 栈即抛**：`deploy/compose.test.yml` 的 `down -v` 会丢库，导入实测仅验证工具与端到端链路，不是持久形态。
- **生产形态**：`deploy/docker-compose.yml` 起栈（forge_db 在命名卷 + 迁移自动跑）后，**执行一次**上面的一次性容器导入（网名为生产栈 internal 网）。导入是幂等 upsert，矿增量后重跑 `materials_sync.sh` + 导入即可续矿。
- **备份即覆盖矿**：`scripts/backup_pg.sh` 已含 forge_db，materials 表随库走备份/恢复，无需单独备份原料目录（本地 `data/materials/` 只是入料中转，可丢弃重建）。
- FTS 注意：`materials.tsv` 是生成列，恢复/导入后自动重建，无运维动作。

## 6. 导入实测记录（2026-06-12，compose.test 栈，一次性，已清栈）

- 错峰：起栈前 `docker ps` 确认无并行 windborne 测试栈；最小子集 postgres+nats+minio+nailforge-control。
- dry-run 预期 46,972 条 / 392,392,181 字符（skillsmp 46,969 + 质源 3；missing_meta=3，即无批次索引行、以 frontmatter/文件名兜底命名的矿）。
- 首轮发现脏矿：2 份外源 skill 正文含 NUL 字节（0x00）→ Postgres text 拒收 500。导入工具加 NUL 清洗后重跑：**upserted 46,972 / failed 0**（重跑同时验证了幂等覆盖路径）。
- count 核对：`SELECT count(*) FROM materials` = **46,979** = 46,972 迁入 + 7 既有迁移种子，分组（source×category×ip_grade）与本清单一致。
- 检索抽查 3 条：`react best practices` / `frontend design substance library` / `kubernetes deployment automation` 均命中相关矿（含 nailforge_theory 质源）。
- IP 边界探针：检索「风隐设计学」返回空——internal_only 不出现在锻造检索面。
- 实测后 `docker compose -f deploy/compose.test.yml down -v` 清栈，`docker ps` 复核无残留。
