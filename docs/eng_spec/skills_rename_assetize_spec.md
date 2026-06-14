# 技能重命名 + 技能资产化（owner 自服务）

状态：v0.2 增量。本文是“技能重命名”与“技能资产化”两功能的单源设计，
配合 `api_spec.md §5/§7`、`docs/frontend/INTERACTION_SPEC.md`（M4 裁决）、
`docs/frontend/UX_DESIGN.md §3.7/§3.10`。

站主原话：“`/me/skills` 技能这里加一下重命名，还要一个资产化的功能，
技能资产化转换后进入资产库，（每个资产都要填一下表单，有资产详情）”。

产品默认（已采用，无对外售卖/定价分叉）：资产化产出 = **个人资产库私有条目**，
带一份**描述性元数据表单** + **资产详情**；不引入上架/定价（与 publish/list_price
正交：publish 仍是 P2 范围闸外）。

---

## A. 技能重命名

### 落点（不破坏 manifest 单源约定，M4 裁决）

`skills.name` 是 `manifest.name` 的去规范化投影：列表读模型读 `skills.name` 列，
详情读模型读 `skills.manifest`（M4：名/版本单源 = manifest jsonb）。重命名**同时**
写 `skills.manifest["name"]` 与 `skills.name` 列，保持二者一致；版本不变。
重命名只改 DB 读模型的展示名，不重写对象存储里 bundle 的 `manifest.json`
（bundle 是已交付产物，artifact_ref 仍是单源 key）。

### 端点

- nailforge：`POST /v1/skills/{id}/rename`，body `{ "name": string }`，header `X-Account-Id`。
  - owner 校验（`ErrSkillNotOwned`）；`name` 必填、trim 非空、≤ 80 runes（`ValidationError`）。
  - 设 `skill.Manifest["name"] = name`、`skill.Name = name`、`updated_at = now`，`UpdateSkill`（已有事务方法）。
  - 天然幂等（同名重复=同结果）；不发事件（无下游 BC 关心展示名）。
  - 200 `{ "id", "name", "version" }`。
- gateway BFF：`POST /me/skills/{id}/rename` → 透传 nailforge `/v1/skills/{id}/rename`（沿用 publish/unpublish 的 `proxyMe` 形）。

---

## B. 技能资产化

### 落点（复用 entitlement/asset_ref + 对象存储 bundle）

资产库（`/me/library`）= entitlement BC 的 `/internal/entitlements` 读模型，条目键 = `asset_ref`，
而 `forge.artifact_ref == entitlement.asset_ref == 对象存储 key`（SYSTEM_DESIGN）。
因此“资产化”= 为 owner 在 **entitlement** 里对该技能 bundle 的 `artifact_ref`
**幂等授予一条 asset 权益**（条目进入 `/me/library`，并可经既有 `/v1/assets/:ref/download`
权益校验下载），同时把表单元数据落到 entitlement 新表 `asset_details`，
作为资产详情读模型。无需新建独立资产实体，无需跨 BC 新事件（首次授予复用 `AssetGranted` E18）。

技能本身 owner 早已可下载（owner 路径永不 202），资产化的语义是“**入库为资产条目 + 补充资产详情表单**”。

### 数据：entitlement_db 新表

```sql
CREATE TABLE asset_details (
  account_id      uuid NOT NULL,
  asset_ref       text NOT NULL,
  title           text NOT NULL,
  summary         text NOT NULL DEFAULT '',
  category        text NOT NULL DEFAULT 'skill'
                  CHECK (category IN ('skill','dataset','prompt','doc','other')),
  tags            text[] NOT NULL DEFAULT '{}',
  positioning     text NOT NULL DEFAULT '',
  source_skill_id uuid,
  created_at      timestamptz NOT NULL DEFAULT now(),
  updated_at      timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (account_id, asset_ref)
);
```

表单字段（资产详情）：`title`（必填，≤ 120 runes）、`summary`（≤ 600 runes）、
`category`（闭集）、`tags`（≤ 12 个，每个 ≤ 24 runes）、`positioning`（定位说明，≤ 280 runes）。

### 端点

- entitlement：`POST /internal/assets/assetize`，body
  `{ account_id, asset_ref, source_skill_id?, title, summary?, category?, tags?, positioning? }`。
  - 一个事务内：`Grant`（幂等，首次插入发 `AssetGranted`）+ `asset_details` upsert（ON CONFLICT 更新表单）。
  - 200 = 资产详情（含 `granted_at`）。
- entitlement：`GET /internal/assets?account_id=&asset_ref=` → owner 维度详情读。
  - 无 active 权益 → `403 AssetNotEntitled`；权益存在但无 `asset_details` → 返回最小详情（catalog 兜底标题在前端）。
- entitlement：`/internal/entitlements`（既有 `/me/library` 读）**enrich**：LEFT JOIN `asset_details`，
  条目带上 `title/summary/category/tags/positioning/source_skill_id`（缺省则省略，前端走 catalog 兜底）。
- gateway BFF：
  - `POST /me/skills/{id}/assetize`：先 `ownedSkill(id)` 解析出 `artifact_ref` 与 owner，
    再 `POST` entitlement `/internal/assets/assetize`（注入 `account_id=sub`、`asset_ref=artifact_ref`、`source_skill_id=id`）。
    skill 未锻成（无 artifact_ref）→ `SkillNotForged`。
  - `GET /me/library/detail?asset_ref=<enc>`：透传 entitlement `/internal/assets`（owner=sub）。
    asset_ref 走 query 参数避免对象 key 内 `/` 的路径切分问题。

### 前端

- `/me/skills`：每条已锻成技能行新增「重命名」「资产化」入口（弹窗）。资产化弹窗 = 表单
  （标题/简介/分类/标签/定位）。成功后 toast「已入库到资产库」+ 失效 `['library']`。
- `/library`：列表条目优先用 `asset_details.title/summary`（无则 catalog 兜底）；条目可进详情。
- `/library/[ref]`（ref = `encodeURIComponent(asset_ref)`）：资产详情页，展示表单信息 + asset_ref（资产标识）
  + 下载/使用入口（既有 `useAssetDownload` 7 态）。
- query keys 新增 `assetDetail(ref) = ['library', ref]`。

文案沿用仓储词系：「资产化」「入库」「资产库」「补充资产详情」。
