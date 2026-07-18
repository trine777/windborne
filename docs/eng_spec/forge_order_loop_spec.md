# 锻造订单闭环 + 原料场 RAG 检索 · 设计小节（v0.2 增量 + v0.3 转换器范式 + v0.4 混合检索 + v0.5 质源供给闭环 + v0.6 nail 包形态）

> 状态: active。站主指令（2026-06-11）:「原料场，是rag检索的，agent执行时，先创建订单，一个agent确认锻造流程，一个agent执行 上报flag完成字段，最后验收确认流程是完整的」。
> 站主架构裁决（2026-06-12）:「锻造 是引用原料库，然后 转换，重新看逻辑，deepseek只是转换器」+「这里的逻辑 要和操作手册一致，llm可以自动判断执行的路由」→ 本文 §8 转换器范式。
> 站主架构裁决（2026-06-12 第二道）: 数万条规模的混合检索 → 本文 §9 四层架构（pgvector 语义通道 / BGE-M3 embedding 服务 / FTS+向量 RRF 混合召回 / confirm 精排）。
> 站主架构裁决（2026-06-12 第三道）:「不局限ppt，就是如何面对不同的意图，能补充对应的源质」→ 本文 §10 通用质源供给闭环（缺口发现 → 补矿工单 → 蒸馏 → 复核）。
> 本文是该指令到现有架构的映射设计与契约登记，权威链位置 = eng_spec 层（与 api_spec/migration_plan 同级，端点/DDL 已回写彼处，本文承载设计语义）。
> 理论参照（只读）: NailForge `theory/0_atomic_base/BLUEPRINT.md`（七大区域/四台质控/两种 LLM 角色/选矿厂四步）、FORGE_RUNTIME.md §3.6（原 materials 边界）、materials/CLAUDE.md（原料字段形）。

---

## 1. 规格核对结论

| # | 指令要素 | NailForge 理论锚点 | Windborne 现状 | 结论 |
|---|---|---|---|---|
| 1 | 原料场 = RAG 检索 | BLUEPRINT 原料场（采集/溯源/去重）+ 选矿厂四步（分拣/筛选/碾碎/熔炼）+「矿很重要，不能凭空生产」；materials/CLAUDE.md 给出原料字段形（id/name/author/description/全文 md/source/fetched_at） | FORGE_RUNTIME §3.6 原裁决「materials 不加载进锻造」**被本指令推翻**；enqueue 载荷已有 `materials_ref?` 挂点但 worker 未消费 | 新建 forge_db `materials` 表 + 控制面检索端点，worker 锻造前检索注入。**spec 变更登记**: §3.6 该行语义由本文取代 |
| 2 | 先创建订单 | BLUEPRINT 柜台→验令台(订单审核)→交付流水线 | `POST /v1/forge` 受理 = 订单创建已存在: ForgeJob 聚合 + 同步 reserve（billing hold, R2）+ `at_most_one_charge` 三触点 | **复用不重造**: ForgeJob = 锻造订单，reservation = billing hold。commerce orders 是充值/nail_pack 商品订单，与锻造订单分属两域，不混用 |
| 3 | 双 agent（确认者/执行者） | BLUEPRINT 两种 LLM 角色: 流程线LLM（铁匠，只做不判）/ 监工LLM（质检官，只判不做）；验令台=订单审核+交付验收 | 铁匠侧 = wind/fire/water；监工侧 = earth（土审）。**缺**: 开工前的流程确认节点（验令台·订单审核位） | 新增 `confirm` LLM 节点（监工角色，只判不做），位于 wind 之后、fire 之前；执行者 = 现有流水线，phase callback 增设结构化 `flag` 完成字段 |
| 4 | 终局验收 | BLUEPRINT 验令台·交付验收 | done 门槛 = earth pass + commit landing（R6③）；**缺**: 流程完整性终检 | 新增 `accept` 终局验收: 校验 flag 完成字段闭集齐全。两级守卫: ① commit 前（扣钱前）flag 守卫，不齐拒绝 commit → fail_release（可重锻=新 forge_id）; ② done 后终检端点，不齐 → `acceptance_state=failed`（已扣费不回滚，L3 语义）→ 人工介入（ops 面） |

## 2. 角色与状态机

```
POST /v1/forge（订单创建: ForgeJob + reserve billing hold ← 现有, 复用）
  → enqueue → forge-worker:
     wind(铁匠·意图澄清, spec 含所需原料类型清单+交付形态/口径假设登记, §8)
       → materials(确定性·RAG 检索原料场, material_id 结构化注入, flag=materials_retrieved)
       → confirm(监工·确认锻造流程+判原料充分度: spec+原料 → plan_verdict, flag=plan_confirmed)
            ├─ materials_sufficient=false → 自动检索调整内循环(≤AUTO_ADJUST_MAX, 进火前扣 0, §8.3.2)
            │     ├─ 提宽召回(limit→FORGE_MATERIAL_LIMIT) + 按缺口类目感知定向检索 → 并集去重 → 重走 materials→confirm
            │     ├─ 够了 → 继续 reserve（仅扩检索努力, 绝不放宽充分度判据）
            │     └─ 耗尽仍不足 ∧ 无可机读附件 → fail_release(insufficient_materials)  # 缺料驳回, 扣 0 (§8.3)
            ├─ confirmed=false → fail_release(plan_rejected)   # 进火前, release 扣 0
       → reserve(守卫·现有)
       → fire ⇄ earth(现有重锻循环 ≤MAX_REFORGE; earth pass → flag=forged+audited)
       → engrave(现有; 控制面 commit 前校验 pre-commit flag 闭集 → flag=engraved)
       → water(现有, 失败降级不退费; ok → flag=documented)
       → accept(终局验收: POST /internal/forge/:id/acceptance)
            ├─ 必备 flag 全齐 → acceptance_state=accepted, flag=accepted
            └─ 缺失 → acceptance_state=failed + missing 列表 → 人工介入(ops)
```

- 双 agent 映射: `confirm` = 监工LLM（只判不判后不改产物），`fire/water` = 流程线LLM（只做）；earth 仍是质量监工，confirm 是**流程**监工，二者判据不同（confirm 判"该不该按此计划开工"，earth 判"锻出来的东西合不合理论"）。
- phase 闭集（enum6）**不扩**: materials/confirm 映射 phase=`clarifying`（进火前段），accept 不走 phase callback（专用端点）。节点闭集（forge_steps.step CHECK）扩 9→11: +`materials` +`confirm`。这是对 FORGE_RUNTIME §11.2 九节点锚点的受控扩展，登记于 OPEN_ISSUES。
- 计费不变量全部保持: `at_most_one_charge` / `wind_free_before_fire`（materials/confirm 均在 reserve 守卫之前的免费段，confirm 拒绝 → release 扣 0）/ `reserve_commit_release` / `ErrResNotHeld` 不动。

## 3. flag 完成字段表（forge_jobs.flags jsonb · 闭集）

| flag | 置位者 | 置位时机 | 验收必备 |
|---|---|---|---|
| `materials_retrieved` | worker materials 节点 | RAG 检索完成（0 命中也算检索过, summary 记 hits） | ✅ |
| `plan_confirmed` | worker confirm 节点 | 监工 agent 判 `plan_verdict.confirmed=true` | ✅ |
| `forged` | worker fire 节点 | 土审通过那一轮的 fire 产出锁定 | ✅ |
| `audited` | worker earth 节点 | `audit_verdict.passed=true` | ✅ |
| `engraved` | worker engrave 节点 | bundle 上传 + skill_payload 上报完成（commit 之前置位——commit 守卫要查它） | ✅ |
| `documented` | worker water 节点 | 用户文档完成 | ❌（L3 降级语义: 缺它仍可验收, bundle 留 nail_only） |
| `accepted` | 控制面 acceptance | 终局验收通过时由控制面置位 | —（验收自身产物） |

- 落库机制: phase callback（`POST /internal/forge/:id/phase`）body 增可选字段 `flag: string`；控制面在 `state=ok` 时合并进 `forge_jobs.flags`（jsonb `{flag:true}`），与 step 行同 tx。闭集外 flag 拒绝（ValidationError）。
- **commit 前守卫**（验收前置到扣钱前）: `POST /internal/forge/:id/billing {action:commit|commit_free}` 在调 wallet 前校验 `{materials_retrieved, plan_confirmed, forged, audited, engraved}` ⊆ flags，缺失 → 422 `VALIDATION_ERROR`（message 带 missing 列表）→ worker 走 fail_release（释放，重锻=新 forge_id）。

## 4. 端点契约（增量, 已同步 api_spec §5.2/§9）

| 方法 | 路径 | 调用方 | 语义 |
|---|---|---|---|
| GET | `/internal/materials/search?q=&limit=` | forge-worker → nailforge | 原料场 RAG 检索。v0.2 = Postgres FTS（`websearch_to_tsquery('simple')` + ILIKE 关键词兜底），返回 `{items:[{id,source,title,excerpt,score}]}`，limit 默认 5 上限 20 |
| POST | `/internal/forge/:id/acceptance` | forge-worker → nailforge | 终局验收（幂等）。校验 status=done + 必备 flag 闭集 → `{acceptance_state: accepted\|failed, missing_flags?:[]}`；failed 不回滚 billing（L3），落 acceptance_state 供 ops 巡检 |
| POST | `/internal/ops/materials` | operator | 入料（upsert on (source, external_id) 去重——原料场「同一 id 不重复入场」原则）|
| GET | `/internal/ops/materials` | operator | 原料列表（分页） |

`GET /v1/forge/:id` 响应增 `flags` 与 `acceptance_state` 字段（owner 可见流程完整性）。

## 5. materials 表（forge_db · migration forge/0003）

```
materials(id uuid PK, source text, external_id text, title text, description text,
          content text, tags text[], fetched_at timestamptz, created_at timestamptz,
          UNIQUE(source, external_id),
          tsv tsvector GENERATED (simple: title+description+content) + GIN)
```

- **IP 边界**: 表内只入「市场化可入仓」内容。本迁移仅带 3 条自写的通用工程方法种子样例（演示检索形态）；NailForge `materials/warehouse/`、`theory_formal/` 内容**零进入**。真实矿入库走 ops 入料端点，由站主侧筛选后投喂。
- **演进路径登记**（诚实 v0.2 形态）: v0.2 = Postgres FTS 关键词/全文检索（无 embedding）; v0.3 = pgvector + embedding 语义检索（检索端点契约不变，实现替换）; 选矿厂四步（分拣/筛选/碾碎/熔炼）在 v0.2 不自动化——入料即原始形态（「只采集，不加工」），四步工序属后续 ore-dressing 流水线，OPEN_ISSUES 挂账。

### 5.1 批量入料（NailForge 原料库迁移 · 2026-06-12 站主指令「把 nailforge 的原料库迁移」）

- **正本**: `docs/ops/materials_import_manifest.{md,yaml}`（源头清单 + IP 分级 + 用法 + 持久化形态）。真矿已迁：SkillsMP 主矿 46,969 条（`source=skillsmp`，`domain_reference/commercial`）+ 质源 3 条（`nailforge_theory` 1 条 commercial、`nailforge_warehouse` 2 条 internal_only）。warehouse 来源默认 internal_only——锻造检索面恒过滤，永不进商品 nail。
- **入料链**: `scripts/materials_sync.sh`（NailForge → 本地 git-ignored `data/materials/`，正文不入仓不入镜像）→ `backend/cmd/materials-import`（读 manifest + 本地目录，经 `POST /internal/ops/materials` 批量 upsert；幂等键 (source, external_id)，支持 `--dry-run`/`--limit`/`--concurrency`；正文含 NUL 字节的脏外源矿清洗后入库）。
- **与 §9 混合检索的关系**: 入料走同一 ops 端点，embedding 列由入料钩子按 §9.5 填充；embedding 服务缺位时本批矿落 NULL embedding（FTS 通道照常覆盖），向量补全 = 幂等重跑导入（§9.5 重入料语义）。

## 6. 失败语义汇总

| 失败点 | 语义 | 计费 |
|---|---|---|
| confirm 判 materials_sufficient=false | 先走自动检索调整内循环（≤`AUTO_ADJUST_MAX`，§8.3.2，进火前扣 0）；自调后仍缺料且无可机读附件 → fail_release(`insufficient_materials`)，缺料清单在 confirm step summary（`missing_materials`）与 fail cause 上报——需补矿后新订单重锻（§8.3） | release, 扣 0 |
| confirm 判 confirmed=false | fail_release(`plan_rejected`)，job=failed；重锻 = 新 forge_id 新订单 | release, 扣 0 |
| materials 检索接口错误 | 检索是流程必备（矿不能凭空），接口错 → redeliver 重试，重试耗尽 → DLQ（现有 worker 语义） | 未扣 |
| commit 前 flag 缺失 | 控制面拒绝 commit → worker fail_release(`flags_incomplete`) | release, 扣 0 |
| done 后终检 flag 缺失 | acceptance_state=failed + missing_flags；产物已落、费已扣，不回滚（L3）→ ops 人工介入 | 已扣不退 |

## 7. 开口（诚实登记）

- FORGE_RUNTIME §3.6「materials 不加载进锻造」与本指令冲突——本文按站主新指令取代该行语义，FORGE_RUNTIME 原文未改写（设计文档归档态），以本文为准；FORGE_RUNTIME §11.2 节点锚点 9→11 扩展同此。
- 溯料台（原料有效性质检）v0.2 未实现——入料无 LLM 审查，依赖 ops 人工筛选；挂 OPEN_ISSUES。
- confirm 监工的真实判别质量归 TBD-B 总口（mock 恒过，仅验接线）。

## 8. 转换器范式（v0.3 增量 · 站主 2026-06-12 裁决）

> 裁决原话:「锻造 是引用原料库，然后 转换，重新看逻辑，deepseek只是转换器」「这里的逻辑 要和操作手册一致，llm可以自动判断执行的路由」。
> 统一此前两次裁决（「矿很重要，不能凭空生产」「质源锻造时注入内联」），回应两轮三臂实验病根（nail 内容 = 模型自产常识 → 对盲打负增益，见 `docs/experiments/2026-06-12_nail_quality_three_arm{,_r2}/UNBLIND.md` 与 OPEN_ISSUES §7.12）。

### 8.1 范式定义与职责三分

```
原料库（人工沉淀的质源/领域知识 = 内容的唯一领域来源）
   │ materials 节点按 spec 检索（带 material_id 结构化注入）
   ▼
DeepSeek = 转换器（按手册规则把原料蒸馏/重组成 nail 形态；
                   模型自有常识只准用于组织结构与语言表达）
   ▼
nail（领域断言全部可溯源至注入原料或用户 intent；凭空领域断言 = 缺陷）
```

- **手册是路由规则书，LLM 是路由器，Go 只是执行器**：转换过程中的业务分支（原料充分度、推演路径、蒸馏重组方式、是否需补矿）由 LLM 按 Tier0 内的操作手册在节点内自judge，输出**结构化路由结论**；Go 状态机只消费结论做硬性流转（驳回/放行/重锻/重试），不替 LLM 预判业务分支。具体地：Go **不**以"命中数=0"硬判缺料——intent 自带料是手册认可的路线（见 8.3 confirm 行），充分与否归 confirm 监工判。
- 与 §1 行 1「矿不能凭空生产」的关系：v0.2 只做到"检索并注入"；v0.3 把"不许凭空"升级为四节点强约束（wind 列料单 → confirm 判料 → fire 限转换 → earth 审溯源）。

### 8.2 手册锚定表（每条新契约 ↔ 手册出处；冲突以手册为准）

| 节点新契约 | 手册出处（Tier0 已注入文本） | 锚定说明 |
|---|---|---|
| wind: spec 必含「所需原料类型清单」 | OPERATION_MANUAL_v0_4 §4 Step 2 原料粉碎（按关键词从原料库选真原料、记录 path+role）；BLUEPRINT 物料总流向（原料场→溯料台→锻造间） | 选料以 spec 列出的类型清单为检索依据，Step 2 的"选哪些原料"前移为 wind 的显式产出 |
| wind: 交付形态问询（plan vs 成品）+ 领域口径问询（时间边界/计量口径/受众） | v0.3 §0.16 Ω9 Audience-Conditioned（受众显式）、Ω8 Omission-Declaration（缺省必显式声明+rationale）、Ω6 Ambiguity-Escalation；BLUEPRINT 验令台（订单审核·规格合理性） | v0.2 无交互通道 → 问询降级为「显式假设登记」：不可问则按 Ω6/Ω8 选缺省并在 spec 声明，禁止隐式缺省（第一轮实验改进 c 的落点） |
| materials: 检索结果带 material_id + 类目 + 正文结构化注入 | v0_4 §4 Step 2「记录 path + 行数 + role」；v0.3 §0.16 Ω3 Provenance-Envelope | material_id = path 的库化对应物，是下游溯源标注与 earth 审计的依据 |
| confirm: 增「原料充分度」判定（料不足以锻 → 驳回 + 缺料清单） | BLUEPRINT 四台·溯料台（原料场→锻造间关口，验原料有效性，只判不做）+ 验令台（订单审核）；v0_4 §13「真扎根背书」；手册锻造记录先例：「原料来源：用户需求文档，无需查原料场」（第二次锻造记录）与「无原料时五步推演法可用」（首次锻造记录·经验 4） | 溯料台职能并入 confirm（v0.2 无独立溯料节点，登记为受控合并）。判定规则=手册路线闭集: ① 注入原料覆盖；② 用户 intent 正文自带领域内容；③ 纯通用方法/结构钉（五步推演反向路径）。三路皆不通 → 模型只能凭空编 → insufficient |
| fire: 转换器契约（领域内容必须源自注入原料/intent 的蒸馏重组；自有常识只准做组织与表达；内容段标注 source material_id） | BLUEPRINT 选矿厂四步（分拣/筛选/碾碎/熔炼——"引用原料库→转换"的正本出处）+「选矿厂产出通用原子材料 → 锻造间绑定场景参数」；v0.3 §0.5 修订五步推演法；Ω3（溯源信封） | 四步工序作为转换动词写进 fire 契约：对注入原料分拣（按内容面归堆）/筛选（剔不可用）/碾碎（拆子链）/熔炼（重组成 nail 段落），每段标注来源 |
| fire: 受众分层（agent 协议层与人类交付物层分离，信封做随附元数据） | v0.3 §0.16 Ω9 Audience-Conditioned + Ω3（envelope = 随附元数据而非报告章节）+ Ω7 canonical_skeleton | 第一轮实验改进 a：Ω3/Ω8/Ω5 协议字段泄入人类交付物正文被裁判判噪音——手册本意即元数据随附，非正文 |
| fire: 验收判据对齐任务目标、scope 慎排除 | Ω1 Bridge-Judge（判据须可判真伪）+ Ω8（排除必带 rationale，只排能力边界外的） | 第一轮实验改进 d/e |
| earth: 审计加溯源维度（抽查领域断言能否追溯注入原料/intent；凭空领域断言 → fail） | BLUEPRINT 观火台（锻造间→成品库，验认知纯度）；Ω3 Provenance；v0_4 §13「真审计」 | 「认知纯度」在转换器范式下的含义 = 内容出处纯净：领域断言出处闭集 {material_id, user intent}，结构/表达可出自模型 |
| earth: 审效（领域方法正确性）+ 受众分层检查 | Ω1（judge 原子前置）+ Ω9（受众错层 = 缺陷）+ v0_4 §12 反模式表 | 第一轮实验改进 b：从审形扩到审效 |
| water / acceptance | 不变（§2/§3） | — |

**手册未覆盖、登记为扩展的点**：① material_id 溯源标注的具体记法（`[source: material <id>]`，手册只有 path+role 先例）；② 缺料驳回的计费语义（fail_release 扣 0，属 windborne 订单域，手册无对应物）；③ 溯料台职能合并进 confirm 节点（手册中是独立工台）。

### 8.3 结构化路由结论（LLM 路由器 → Go 执行器的唯一接口）

| 节点 | 路由结论（LLM 输出，JSON） | Go 硬性流转 |
|---|---|---|
| confirm | `{"plan_verdict":{"confirmed":bool,"materials_sufficient":bool,"missing_materials":[string],"reason":string}}` | `materials_sufficient=false` → 先进自动检索调整内循环（≤`AUTO_ADJUST_MAX`，§8.3.2，扣 0）；自调后仍缺料且无可机读附件 → fail_release(`insufficient_materials`)，缺料清单入 step summary 上报（提示需补矿）；`confirmed=false` → fail_release(`plan_rejected`)；双 false 时缺料优先（先补料再谈计划） |
| earth | `{"audit_verdict":{"passed":bool,"critique":string}}`（critique 须含溯源抽查结论） | 不变：fail → 带 critique 回炼 ≤ MAX_REFORGE |
| wind / fire | 自由 markdown（spec / nail），契约约束节内容 | Go 不解析业务语义，仅透传下游 prompt（wind 的 `material_query:` 行例外——供 materials 节点优化检索词，缺失则回退 intent） |

- 解析姿态沿用既有 lenient 口径：confirm 输出非 JSON 时按显式 token 判（`PLAN_REJECT`/`MATERIALS_INSUFFICIENT`），缺省放行——与 auditVerdict 同型。
- fail_reason 闭集扩 1: `insufficient_materials`（R3 受控扩展，纯应用层语义，无 DDL CHECK）。

#### 8.3.1 升级场景·附件自带原料豁免（2026-06-13 钉升级实测病根修复）

> 病根（带附件钉升级实测）：母本钉作为文本附件带入，正文 Provenance 段引用了**本料场不存在**的 material id（历史溯源痕迹）；confirm 监工把这种「悬空自引用」当成硬缺料、并按「必须有外部 ore 背书」严格门槛把**已自带充足原料的升级请求**误判 `materials_sufficient=false` → 假性 `insufficient_materials` 驳回。同账号同料场收敛诉求后即通过，证明料够。

- **route 2 显式纳入用户附件**：§8.3 充分度三路线中的「用户 intent 正文自带」**显式包含用户上传的附件**——附件 = 用户带入的原料（§12.1），升级场景下**附带的母本钉本身就是实质原料**，即便料场对该意图零命中也成立。confirm prompt 已显式登记此口径（system 文案含 "user-supplied attachments" / "the attached mother nail/skill IS the substantive ore"）。
- **悬空自引用不算硬 gap**：母本钉正文引用本料场缺失的 material id 是该母本的历史 provenance，不是本次锻造要重取的料——confirm prompt 显式要求「不得仅因附带母本引用了本料场缺失的 id 就判缺料」（"historical provenance notes, not ore this forge must re-fetch"）。
- **Go 兜底豁免（确定性、可单测）**：worker `loadIntake` 记 `run.suppliedOre`（存在至少一条 `kind=text` 且抽取正文非空的可机读附件即真；二进制附件不算——铁匠读不了的内容不能当原料）。confirm 解析后：`materials_sufficient=false && suppliedOre` → 豁免（视为充分，置 `plan_confirmed`，confirm summary 记 `attachment_ore_exempt=true` + `yard_materials_sufficient=false` 供 ops 溯源），**料场缺口仍按 §10.2 上报为质量信号**（不丢补矿需求）。`confirmed=false`（计划不连贯）**不豁免**——监工不形同虚设。
- **底线不破（"矿很重要，不能凭空生产"）**：无可机读附件 + 料场无对口命中 → `suppliedOre=false` → 豁免不触发，仍 `fail_release(insufficient_materials)` 扣 0。即「真凭空」定义 = 无附件 ∧ 料场无命中，与站主底线一致。
- 回归单测（forgeworker/pipeline_test.go）：`TestPipelineAttachmentOreExemptsInsufficientReject`（带附件母本+监工恒判缺料→放行 commit）、`TestPipelineDanglingMotherNailRefNotInsufficient`（附件含悬空引用→不驳料、缺口仍上报）、`TestPipelineNoAttachmentInsufficientStillRejects`（无附件+空料场→仍 insufficient 驳回扣 0、不进火）。

#### 8.3.2 confirm 判缺料后的自动检索调整（阶段0·失败驱动自修正，2026-06-14）

> 病根（短意图召回过窄）：`materials` 节点单 query、`limit=5` 硬编码，短/泛意图常召回过窄，confirm 据此判 `materials_sufficient=false` 误驳回——其实料场有料，只是没检索到。原流程一次 confirm 判缺即 `fail_release`，无任何重试。

阶段0 在「confirm 判 insufficient（且 §8.3.1 附件豁免未命中）」与「fail_release」之间插入一个**自动检索调整内循环**——不打扰用户、全程在 reserve 之前（**扣 0**），只加大检索努力、绝不放宽判据：

- **提宽召回（最便宜的一招）**：`retrieveMaterials` 的 top-N 从 5 提到 `FORGE_MATERIAL_LIMIT`（默认 20，service 端上限本就是 20，§9.4）。配置化、不破坏 `retrieveMaterials` 签名（其它调用方不受影响）。
- **类目感知定向召回**：confirm 的 `plan_verdict` 带 `missing_materials` 与（新形态）`material_gaps[].domain`。自调每轮对每个缺口（上限 `autoAdjustMaxGaps=4`）按 `domain + gap` 组 query，分别在 `category=quality_source` 与 `domain_reference`（§8.4 闭集）上调 `SearchMaterials(query, category, limit)`，把命中与原命中**按 material id 并集去重**后重渲染喂回 confirm。
- **内循环**：`forge()` 把「materials→confirm」从直线一次改成最多 `AUTO_ADJUST_MAX`（默认 2）次额外循环。每个自调轮在 trace 上仍只报 `materials`/`confirm` 节点（**不新增物理节点**），materials step summary 记 `auto_adjust_attempt`、`auto_adjust_new_ore`、`lever=gap_targeted_recall`、`material_limit`；confirm step summary 自调轮记 `auto_adjust_attempt`。够了退出循环继续 reserve/fire。
- **守底线（关键）**：自调**只改检索努力**（query/limit/category/并集），**绝不放宽** confirm 的 `materialsSufficient` 判据——不允许「自调 N 次还不够就当够了放行」。自调耗尽仍 insufficient ∧ 无可机读附件 → 维持 `fail_release(insufficient_materials)` 扣 0（§8.3.1 底线不变）。
- **计费/预算纪律**：整个自调发生在 reserve 之前，**绝不计费**；自调只新增 RAG 检索往返（非 LLM 调用），唯一的额外 LLM 是重走的 confirm 本身——不引入新类型 LLM 调用，不会误触发进火后的 `ForgeTokenBudget` 闸把炉子提前 reject。LLM 扩写/重路由留阶段2。
- **优先级**：§8.3.1 附件豁免在每轮 confirm 解析后、自调判定前生效——自带充足原料的升级请求第一轮即放行，**不空耗自调轮**。
- 回归单测（forgeworker/pipeline_test.go）：`TestPipelineAutoAdjustRecoversInsufficient`（首轮缺料→提宽+类目定向并集新料→次轮充分→放行 commit）、`TestPipelineAutoAdjustExhaustedStillRejects`（自调耗尽仍缺料→扣 0 fail_release、不进火、`plan_confirmed` 不置位——底线回归）、`TestPipelineAttachmentExemptionSkipsAutoAdjust`（附件豁免首轮即放行、不触发任何自调检索）。

### 8.4 materials 表治理增量（forge/0004）

```
ALTER TABLE materials
  ADD COLUMN category text NOT NULL DEFAULT 'generic'
    CHECK (category IN ('quality_source','domain_reference','generic')),
  ADD COLUMN ip_grade text NOT NULL DEFAULT 'commercial'
    CHECK (ip_grade IN ('commercial','internal_only'));
```

- `category='quality_source'` = 质源（人工沉淀的领域判断力/方法论矿，站主裁决「质源锻造时注入内联」的承载类目）；`domain_reference` = 领域事实参考；`generic` = 通用工程方法（v0.2 种子）。
- `ip_grade`：`commercial` = 可进商品 nail；`internal_only` = 仅内部参照——**锻造检索面（`/internal/materials/search`）恒过滤 `ip_grade='commercial'`**（商品 nail 的内容出处必须全部可商用），ops 列表面两级都可见。
- 检索增强：FTS AND 不中时先退 OR-token 召回（websearch `OR` 拼接），再退 ILIKE——保证 smoke intent 这类长句检得到种子矿。
- 种子矿扩充：自写质源样例（笔记蒸馏方法、演示文稿叙事方法等，含 1 条 internal_only 演示分级过滤）；**warehouse/ 与 theory_formal/ 内容零拷贝**（IP 边界不变）。
- 检索响应增字段：`category` + `content`（正文截断注入用）；`excerpt` 保留。

## 9. 混合检索四层架构（v0.4 增量 · 站主 2026-06-12 拍板「数万条规模的混合检索」）

> 收口 TBD-C（FTS 关键词检索的中文分词与语义短板）。检索端点契约外形不变（`GET /internal/materials/search` 返回 `{items:[...]}`），实现升级为四层；
> 每层独立可降级，**embedding 服务不可用时优雅降级为纯 FTS 召回（WARN 日志），绝不阻塞锻造**。

### 9.1 四层总览

```
┌ L4 confirm 精排（监工LLM）: 在充分度判定的同时输出「选用矿清单+理由」（结构化）；
│                            fire/earth 只注入被选中的矿（路由结论归 LLM，Go 执行硬流转）
├ L3 混合召回（nailforge-control 服务层）: 元数据预过滤(ip_grade 恒 commercial + category?)
│        → FTS 通道 top-50（AND→OR-token→ILIKE 三级瀑布，仅父矿行）
│        + 向量通道 top-50（HNSW 余弦近邻，块命中归并到父矿取最优距离）
│        → RRF 融合（k=60, score = Σ 1/(k+rank)）→ top-N（默认 5，上限 20）
├ L2 Embedding 服务（compose 独立小服务）: TEI(text-embeddings-inference) cpu 镜像跑 BAAI/bge-m3，
│        CPU 推理，dense 1024 维；Go 侧 shared/embedclient（HTTP，超时+重试，单测 fake）
└ L1 pgvector 存储（forge_db）: postgres 镜像 → pgvector/pgvector:pg17（drop-in），
         forge-0005: materials + embedding vector(1024) + HNSW(cosine) + 切块列 parent_id/chunk_idx
```

### 9.2 L1 · pgvector 与 forge-0005 迁移

- **镜像路径**：prod/test compose 与 migrate_dryrun.sh 的 `postgres:17` 统一换 `pgvector/pgvector:pg17`（官方 pgvector 镜像 = postgres:17 + 扩展文件，entrypoint/env 完全兼容，**既有数据卷可直接换镜像**）。
- **扩展创建权属**：pgvector **不是 trusted 扩展**（control 文件无 `trusted=true`），`CREATE EXTENSION vector` 需超管。归属：`deploy/postgres/init.sh` 由超管在 forge_db 上建（与 payment btree_gist 同先例）；迁移 up 内保留 `CREATE EXTENSION IF NOT EXISTS vector;` 兜底（dryrun 中 windborne 即超管→真建；prod 中 init.sh 已建→IF NOT EXISTS 空转通过）。**既有 prod 卷**需手工 `psql -d forge_db -c 'CREATE EXTENSION vector;'`（同 admin_db 手工建库先例，ops_and_deploy 登记）。
- **down 可逆性**：down 只删块行/列/索引，**不 DROP EXTENSION**（扩展属超管所有，windborne drop 会失败；留扩展不影响 up→down→up 对称）。
- **DDL（forge-0005）**：

```sql
CREATE EXTENSION IF NOT EXISTS vector;
ALTER TABLE materials
  ADD COLUMN embedding vector(1024),          -- BGE-M3 dense 维度，迁移定死；换模型/换维 = 新迁移重建索引
  ADD COLUMN embedding_model text NOT NULL DEFAULT '',
  ADD COLUMN content_hash text NOT NULL DEFAULT '',   -- sha256(title|description|content)，入库幂等依据
  ADD COLUMN parent_id uuid REFERENCES materials(id) ON DELETE CASCADE,  -- NULL=父矿；非 NULL=块行
  ADD COLUMN chunk_idx int NOT NULL DEFAULT 0;
CREATE INDEX ix_materials_embedding ON materials USING hnsw (embedding vector_cosine_ops);
CREATE INDEX ix_materials_parent ON materials (parent_id) WHERE parent_id IS NOT NULL;
```

- **切块即行**：长矿的块作为 materials 附加行存（`parent_id` 指父矿、`chunk_idx` 递增、`external_id = <父external_id>#<idx>` 保 UNIQUE 不破），category/ip_grade 随父复制；**FTS 通道、ops 列表、检索响应只见父矿行**（`parent_id IS NULL`），向量通道可命中块行、命中后归并返回父矿信息。
- 迁移种子矿 embedding 为 NULL（迁移内无法调用 embedding 服务）——FTS 通道照常覆盖；向量通道补全走 ops 重入料（§9.5），诚实登记。

### 9.3 L2 · Embedding 服务与 embedclient

- **选型**：TEI `ghcr.io/huggingface/text-embeddings-inference:cpu-1.2` + `--model-id BAAI/bge-m3`。理由：(a) cpu-1.5/1.8 对 bge-m3 有已知 ONNX 加载缺陷（TEI #417），cpu-1.2 走 candle 后端是社区在产锚点（trieve 同款钉法）；(b) 镜像体积远小于 ollama 全家桶；(c) CPU 推理即可（查询单条 ~几十 ms，入料批量秒级）。模型权重（~2.3GB）首次启动从 HF 拉取，缓存进 `embedding-model-cache` 卷。
- **接口**：TEI 原生 `POST /embed {"inputs":[...]} → [[f32;1024],...]`（cpu-1.2 的 OpenAI 兼容路由不齐，钉原生路由）。
- **Go 客户端**：`backend/internal/shared/embedclient`——`Client` 接口 `Embed(ctx, texts) ([][]float32, error)`；HTTP 实现带超时（按调用方 ctx：查询侧 3s、入料侧 60s）与重试（网络/5xx 重试 2 次，500ms/1s 退避）、维度校验（返回维 ≠ EMBEDDING_DIM → 错误，防 HNSW 索引写坏）；`Fake` 供单测（确定性向量）。
- **配置键**（config.go / .env.example / config_reference）：`EMBEDDING_URL`（**空 = 语义通道关闭**，默认空；prod 设 `http://embedding:80`）、`EMBEDDING_MODEL`（默认 `BAAI/bge-m3`，记账入 embedding_model 列）、`EMBEDDING_DIM`（默认 1024，必须与迁移列维一致）。消费方 = nailforge-control（查询侧 + 入料侧）。
- **降级语义（硬要求）**：`EMBEDDING_URL` 未设 → 语义通道静默关闭（启动 INFO）；已设但调用失败 → 该次检索 WARN 日志 + `forge_materials_search_total{result="degraded"}` 计数 + 纯 FTS 结果返回——检索永不因 embedding 服务 5xx/超时而报错，锻造不被阻塞。compose.test **不带 embedding 服务**（smoke 走「未设=关闭」降级路径，9.4c 检索步骤兼容由 FTS 通道保证；避免 smoke 依赖 2.3GB 模型下载）。

### 9.4 L3 · 混合召回流程（服务层）

1. 入参：`q`（必填）、`limit`（端点默认 5、上限 20；worker 锻造路径恒传 `FORGE_MATERIAL_LIMIT`，默认 20，§8.3.2）、`category?`（闭集校验，预过滤）；`ip_grade='commercial'` 恒过滤（§8.4 不变）。
2. FTS 通道：现有三级瀑布（websearch AND → OR-token → ILIKE）加 `parent_id IS NULL` 与 category 过滤，取 top-50。
3. 向量通道（embedder 可用时）：query embed → `embedding <=> $vec` HNSW 余弦近邻 top-50（父+块行同查，`COALESCE(parent_id,id)` 归并父矿、取每父最优距离；块命中返回父矿 id/title/content）。HNSW 过滤为后过滤（ef_search 默认 40，数万行规模 + 50 倍超采样足够；不够时 pgvector 0.8 `hnsw.iterative_scan` 是登记的调优旋钮）。
4. RRF 融合：`score(d) = Σ_channel 1/(60 + rank_channel(d))`，按融合分降序取 top-N。响应外形不变（score 字段语义从 ts_rank 变为 RRF 融合分——纯排序用途，下游无人消费绝对值）。
5. 中文 FTS：`simple` 配置保留（zhparser/jieba 需自编译镜像，非「顺手」路径）——中文语义召回主短板由向量通道补足，登记于 OPEN_ISSUES。

### 9.5 入库侧 embedding（ops 入料钩子）

- `POST /internal/ops/materials` upsert 时：算 `content_hash = sha256(title|description|content)`；**hash 不变 → 不重算 embedding、不重切块**（幂等，SQL 侧 `CASE WHEN content_hash 不变 THEN 保留旧 embedding` 双保险）；hash 变 → 重 embed + 删旧块行重建。
- **切块策略**：正文 ≤ 2400 rune → 不切，仅父矿行整体 embed（embed 文本 = title+description+正文前 6000 rune，对齐注入 cap）；> 2400 rune → 按段落边界切 ~1600 rune/块（硬上限 2000），块数上限 32（超出截断登记 WARN）；块行只存所属正文片段，检索命中块返回父信息（§9.2）。
- embedding 服务不可用时入料**不失败**：WARN + 落 NULL embedding（FTS 仍覆盖该矿），向量通道待重入料补全——与检索侧同一降级哲学。

### 9.6 L4 · confirm 精排契约（§8.3 路由结论增量）

- confirm 监工在充分度判定同时输出**选用矿清单**：`plan_verdict` 增 `selected_materials: [{"id": string, "reason": string}]`——从检索注入的 top-N 中按 spec 需求挑选实际要用的矿并给一行理由。
- Go 硬流转：fire 与 earth 的 materials 块**只注入被选中的矿**（earth 溯源审计与 fire 所见同份）；选中清单与理由落 confirm step summary（`selected_material_ids`）。lenient 兜底：字段缺失/空/id 全不匹配 → 回退注入全部检索结果（旧 verdict 形态不挡道）。
- 计费/失败语义不变：confirm 仍在免费段，insufficient/reject 路径同 §8.3。

### 9.7 降级矩阵（诚实登记）

| 故障点 | 行为 | 可观测 |
|---|---|---|
| EMBEDDING_URL 未设 | 语义通道关闭，纯 FTS | 启动 INFO |
| embedding 服务超时/5xx（查询侧） | 该次检索纯 FTS | WARN + `forge_materials_search_total{result=degraded}` |
| embedding 服务超时/5xx（入料侧） | 入料成功、embedding=NULL | WARN（入料响应不变） |
| 返回维度 ≠ EMBEDDING_DIM | 同服务失败处理（防索引写坏） | WARN |
| confirm 不出 selected_materials | fire/earth 注入全部检索结果 | confirm summary 无 selected 字段 |

## 10. 通用质源供给闭环（v0.5 增量 · 站主 2026-06-12 裁决「不局限ppt，就是如何面对不同的意图，能补充对应的源质」）

> 回应 `docs/experiments/2026-06-12_nail_quality_three_arm_r2/v3_vs_ppt_v5_diff.md` 的根因 A（质源缺矿）——但解的是**通用机制**，PPT 只是首个用例：任意领域意图进来，系统能发现该域缺哪类质源、聚合成补矿工单、并能从既有矿蒸馏出候选质源（站主复核后入检索面）。

### 10.1 闭环总览

```
锻造订单（任意领域 intent）
   │ confirm 监工（已有充分度判定，扩缺口发现职责）
   ├─ 料不够锻 → insufficient_materials 驳回（§8.3 不变）────┐
   └─ 料够锻、放行 → 额外输出 material_gaps[]（限质量的缺口）─┤
                                                            ▼
                        material_requests 补矿工单表（聚合去重：同域同类缺口合并计数，
                        count 越高 = 该域缺矿越严重 → admin 只读观测面排序依据）
                                                            │ 站主/运营挑工单
                                                            ▼
                        蒸馏 job（forge-worker /internal/distill）：
                        检索同域 domain_reference 矿 top-N + 缺口描述
                        → LLM 按手册蒸馏成判则形态 quality_source 矿
                        → 标 origin=machine_distilled + review_status=pending_review
                        → 带 distilled_from 源矿 id 溯源（不凭空生产：蒸馏自真矿）
                                                            │
                                                            ▼
                        站主复核（review 端点 approve/reject）
                        → approved 才进锻造检索面（§9 混合检索恒过滤 review_status='approved'）
                        → 该域下一次锻造即检得到 → 缺口闭合
```

- **职责三分不变**（§8.1）：缺口判定（本域缺哪类质源会限制质量）是业务判断 → LLM 路由器按手册判；Go 只做落库/聚合/状态机。
- **「不凭空生产」在蒸馏环节的体现**：蒸馏输入 = 同域 domain_reference 真矿（46,969 条 SkillsMP 是主原料池）+ 缺口描述；输出质源的每条判则蒸馏自源矿，`distilled_from` 字段携带源矿 material id 闭集；检索 0 命中 → 蒸馏拒绝执行（蒸不出 → 自写路线，矿体注明自写）。

### 10.2 缺口发现（confirm 契约增量）

- confirm `plan_verdict` 增字段：`material_gaps: [{"domain": string, "gap": string, "detail": string}]`——**即便放行也输出**：本域缺哪类质源会限制 nail 质量（例 domain=presentation, gap=正面语感范式）。`domain` 是 LLM 给的领域 slug（小写短词）；材料表无 domain 列，「同域」由 LLM 判 + 蒸馏检索相关性近似（诚实登记 §10.7）。
- 落库路径：worker confirm 节点解析后调 `POST /internal/forge/:id/material-gaps {items:[...]}`（新内部端点）；**上报失败只 WARN 不阻塞锻造**（缺口登记是旁路观测，不是流程必备）。insufficient 驳回路径同样把 `missing_materials` 作为 gaps 上报（domain 同 verdict、detail=缺料描述），让驳回缺料与放行缺口汇入同一工单池。
- lenient 解析姿态沿用 §8.3：字段缺失 = 无缺口，旧 verdict 形态不挡道。

### 10.3 material_requests 补矿工单表（forge-0006）

```sql
CREATE TABLE material_requests (
  id uuid PRIMARY KEY,
  domain text NOT NULL,                 -- LLM 报的领域 slug（规范化小写）
  gap_key text NOT NULL,                -- gap 规范化键（小写、空白折叠）——聚合去重依据
  gap_label text NOT NULL DEFAULT '',   -- 首次上报的原始 gap 文本
  detail text NOT NULL DEFAULT '',      -- 最近一次上报的描述
  status text NOT NULL DEFAULT 'open' CHECK (status IN ('open','fulfilled','dismissed')),
  seen_count int NOT NULL DEFAULT 1,    -- 同域同类缺口出现次数（优先级信号）
  last_forge_id uuid,                   -- 最近触发的 forge
  fulfilled_by uuid,                    -- 蒸馏/自写补上的 material id
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX uq_material_requests_open ON material_requests (domain, gap_key) WHERE status = 'open';
```

- **聚合去重**：上报时若存在同 (domain, gap_key) 的 open 行 → `seen_count+1` + 更新 detail/last_forge_id/updated_at；否则插新行。fulfilled/dismissed 后同类缺口再现 → 开新行（旧工单是历史，复现是新信号）。
- 端点：`GET /internal/ops/material-requests?status=&limit=`（nailforge，按 seen_count DESC 排序——观测面要的是"哪缺得最狠"，非游标分页，limit 默认 50 上限 200）；`POST /internal/ops/material-requests/{id}/status {status: fulfilled|dismissed, fulfilled_by?, note?}`（人工处置 + 蒸馏回写）。
- admin 观测面：`GET /admin/material-requests`（X-Admin-Token）= admin 服务以 INTERNAL_TOKEN 代理 nailforge 上述只读端点（admin 不直连 forge_db，沿用 admin 不重造数据面的先例——LLM keys 同型）。

### 10.4 蒸馏管线（转换器范式的自举应用）

- **架构选型**：独立轻管线落 **forge-worker** 新内部端点 `POST /internal/distill`（同步，一次 LLM 调用）。理由：LLM 客户端/key 池/Tier0 常驻全在 worker 进程；不走 forge 流水线（蒸馏是运营侧补矿，无订单/计费/审计循环语义，复用 ForgeJob 反而引入钱不变量噪音）；nailforge 不引 LLM 依赖。
- 请求：`{request_id?, domain, gap, detail?, query?}`——`request_id` 给了则成功后回写工单 fulfilled；`query` 缺省由 domain+gap 拼接。
- 流程：① 检索 `category=domain_reference` 的同域矿 top-8（走既有混合检索端点，category 过滤为既有契约能力）；**0 命中 → 422 拒绝**（蒸不出，走自写路线）；② LLM 单次调用：system = Tier0 + 蒸馏契约（输出判则形态质源、每条判则须可溯源至注入矿、JSON 外形 `{title, description, content, tags}`，`phase=distill` 标记供 mock 判路由）；③ 产物经 `POST /internal/ops/materials` 入库：`source=machine_distilled`、`external_id=distilled-<domain>-<gap_key>`（幂等：同缺口重蒸=覆盖旧候选）、`category=quality_source`、`ip_grade=commercial`、`origin=machine_distilled`、`review_status=pending_review`、`distilled_from=[检索注入的全部源矿 id]`、`origin_request_id`；④ 回写工单 fulfilled（带 material id）。
- 失败语义：LLM 输出非 JSON/缺必填字段 → 502 上抛（运营侧端点，严格姿态；无 lenient 必要）；蒸馏不触碰计费面（零 reserve/commit）。

### 10.5 复核门（materials 治理增量 · forge-0006）

```sql
ALTER TABLE materials
  ADD COLUMN review_status text NOT NULL DEFAULT 'approved'
    CHECK (review_status IN ('approved','pending_review','rejected')),
  ADD COLUMN origin text NOT NULL DEFAULT 'human'
    CHECK (origin IN ('human','machine_distilled')),
  ADD COLUMN distilled_from uuid[],
  ADD COLUMN origin_request_id uuid;
```

- **锻造检索面双重硬过滤**：`ip_grade='commercial' AND review_status='approved'`（FTS 与向量两通道同钉）——机器蒸馏矿在站主复核前**永不**进商品 nail；存量矿默认 approved（人工沉淀即复核过）。
- 复核端点：`POST /internal/ops/materials/{id}/review {action: approve|reject, note?}`；ops 列表带 review_status/origin 字段供筛查。
- 蒸馏矿持久化：test 栈即抛（§5.1 同理）——蒸馏产出经站主复核后，若要长期保留应导出矿体文件 + manifest `files` 组登记（importer 支持 review_status/origin 字段），重入料幂等恢复；生产栈则随 forge_db 备份走。

### 10.6 契约通用修复（diff 报告 B 类 · prompt 契约层 · 全域生效）

| # | 修改 | 锚定 |
|---|---|---|
| B-1 | fire 加**表现工艺豁免**：图示/版式/图型选择属表现形式（presentation craft），允许以质源规则+通用工艺为已有数据构造可视化；禁的是无源**数据/领域断言**，不是图示构造本身；scope 把图示构造排除在外视为能力边界误划 | 修 V4「溯源纪律过度泛化成不构造图示」；Ω8（排除只准排能力边界外项） |
| B-2 | fireNailContract 六段扩 **Style & Voice 段位**：从语感/视觉质源蒸馏正面范式+负面清单；检索面无此类矿时显式声明降级（缺矿可见而非沉默） | 修 W3；与 §10 闭环联动——该声明同时是 material_gaps 的自然证据 |
| B-3 | wind 必需原料清单显式含**表现工艺质源类型**：交付物为人读媒介（deck/报告/页面）时强制追加 [yard] 行（视觉判则/语感判则/图示构造矿） | 修 W1/V2 检索侧缺口；检索不到 → confirm 走 §10.2 缺口上报 |
| B-4 | earth 加**审美/反 slop 维度**：人读交付物模板违反质源负面清单（AI 惯用视觉痕迹/空话风格）→ fail | 修 W4/V3 审计侧缺口 |

- **slop lint 确定性化判定（歧义登记）**：词表扫描（中英空话词）对 nail 文本**不可确定性判定**——nail 的质源段会"提及"禁词作为负面清单（use-mention 不可分），symbollint 模式的硬 lint 会对教反 slop 的矿本身假阳性。裁定：slop 审查**归 earth LLM 维度**（B-4 已含），不做确定性 lint；若后续 nail 形态把负面清单段结构化隔离（可机读跳过），再评估硬 lint。

### 10.7 诚实登记（v0.5 开口）

- materials 表无 domain 列：「同域」由 confirm LLM 报 slug + 蒸馏检索按相关性近似。若工单量大到 slug 漂移成噪音（同域多 slug），升级路径 = materials 加 domain 列 + 入料时 LLM 判域（挂 OPEN_ISSUES，不预做）。
- 蒸馏质量真验归 TBD-B 总口：mock E2E 只证接线；真 LLM 蒸馏的判则形态/溯源忠实度需站主复核首批矿后回签。
- gap 上报为旁路（fire-and-forget）：control 面不可达时缺口丢失，不重试——缺口会在后续同域锻造中再现，聚合计数天然补偿。
- 蒸馏端点无并发防重：同一工单并发蒸馏后写胜（幂等 external_id 兜底）；运营单人操作面，不加锁。

## 11. nail 包形态（v0.6 增量 · 站主 2026-06-12 两道裁决）

> 裁决一原话：「data-pipeline-forge@/Users/trine/agent_course/data-pipeline-forge 最后要生产这种文件夹，agent来运维」——锻造产物从单文件 nail 升级为完整项目包。
> 裁决二澄清原话：「agent 运维，指的是 hermesagent根据环境上下文，来执行对应操作，不是内嵌」——包不是给人看的 runbook 集合，而是给执行 agent 消费的**环境上下文**：包内给判断规则 + 环境状态读取方式，操作由 agent 临场路由（与本文 §8.1「手册是规则书、LLM 是路由器」同构，降到产物层）。

### 11.1 Hermes agent 调研结论（诚实登记）

- 全量检索（`rg -i hermes`）：`/Users/trine/agent_course/` 0 命中；NailForge 与 windborneos 的命中全部位于 SkillsMP 市场矿数据（第三方 GitHub repo 名巧合，非定义）；windborne 仓内第一方出处 = `windborne_nail_forge_deck_plan.json`（产品叙事 deck）：「Nail（技能）是 Hermes Agent 的可复用扩展包……包含完整的意图声明、执行步骤、输入输出定义和 SKILL.md」「输出可以直接导入 Hermes Agent 的完整 skill 包」「零配置」。
- **实体确认**（与并发「运维双闭环」agent 调研交叉印证，OPEN_ISSUES §7.15）：Hermes agent = NousResearch agent，本机 `/Users/trine/hermes-agent`（`~/.hermes` 已配置实例）。其技能消费约定实读源码确认：`agent/skill_utils.py` 等在 skills 目录 rglob `SKILL.md`，按 **YAML frontmatter（`name`/`description`，可选 `platforms`）** 注册技能；技能 = 文件夹（SKILL.md + 可选 scripts/ 等附件，文中以 `SKILL_DIR` 指代技能目录）。即：**nail 包解包扔进 `~/.hermes/skills/` 即零配置可发现**，前提是 SKILL.md 带 frontmatter——已落入 fire 包契约（必产 frontmatter）。
- 包形态按「通用 agent 执行器 + 环境上下文驱动」设计：`SKILL.md` frontmatter = agent-skills 生态约定（Hermes/Claude/Cursor 通用），`AGENTS.md` = 通用 agent 执行上下文约定。Hermes 对 AGENTS.md 无特殊消费协议（按普通包内文件由 LLM 临场读取），运维语义完全由内容承载——正合「不内嵌、按环境路由」的澄清。剩余 TBD：Hermes 沙箱/工具面差异对 AGENTS.md 判据可执行性的影响，待真实运维回路验证。

### 11.2 参照样本契约表（data-pipeline-forge 解剖 · 按「agent 环境上下文」主轴）

| 参照样本文件 | 受众 | 职责（什么使它 agent 可运维） | nail 包对应物 |
|---|---|---|---|
| `操作手册.md`（自标「本手册面向 agent」） | **agent** | 总契约（user 给什么→agent 交付什么）+ **路由判据而非死步骤**（数据形态→stream/batch/reuse 自动判定、澄清决策算法、门控条件不过不落地、自检铁律、进化触发器） | `AGENTS.md`（运维上下文核心） |
| `init/init.sh` + `init/状态.yaml` | **agent** | 环境探测器 + 机读环境状态（机器上限/当前占用/端口/依赖/就绪结论 绿黄红）——agent 每次执行前刷新，按当时状态决定能不能跑、跑多大 | `AGENTS.md` §Context Probe（v0.6 以判据文本形态承载；可执行探测脚本登记演进 TBD） |
| `NAIL.yaml`（数据源注册表 available/unavailable 闭集）、`指标字典.yaml`（口径唯一定义） | **agent** | 意图约束 + 口径锚——agent 操作字典 | `SKILL.md` IO/Acceptance 段（口径与边界内联） |
| `clarify_config.yaml`、`模版/SOP` | **agent** | 解译/澄清规则书 | `SKILL.md` Execution Steps + `AGENTS.md` 路由表 |
| `执行日志.yaml`（agent 写 agent 读） | **agent** | 执行痕迹 + 进化数据 | `AGENTS.md` §State 约定（运行痕迹读写协议，见 11.3） |
| 可执行工具（gen_dashboard/元数据扫描/聚合模板） | agent 调用 | 确定性工具 + 内建门控（--check/--audit） | v0.6 不强制（执行 agent 自带工具面）；演进 TBD |
| `README.md`、用户指南 html、分发 docx、课件 | **人** | 三步快速上手 / FAQ / 目录表 | `README.md`（water 产，人类层） |
| `requirements.txt`、`CHANGELOG.md` | 双 | 依赖清单 / 演进记录 | `manifest.json`（机读包描述）承载依赖声明位 |

提炼：「agent 可运维」= ① 自描述双入口（人/agent 分层）② 环境探测约定 ③ **情形→判据→操作**路由表（操作临场判，不内嵌死序列）④ 验收自检判据 ⑤ 故障分级处置（何时自修/何时升级报告人）⑥ 执行痕迹协议。

### 11.3 包结构契约

```
skills/<forge_id>/            ← MinIO 前缀（= 解包后的项目文件夹）
├── SKILL.md        必备·fire 产   入口 + 任务契约本体（六段契约全保留，见 11.6）
├── AGENTS.md       必备·fire 产   agent 运维上下文（执行 agent 进入文件夹后的规则书）
├── README.md       可选·water 产  人类层说明（water 失败→包降级 nail_only，缺它仍可验收）
├── <附加文件>      可选·LLM 产    reference/examples 等（路径安全校验内）
├── manifest.json   必备·Go 产     机读包清单
└── nail_pack.zip   必备·Go 产     整包归档（= artifact_ref 指向的交付对象）
```

**AGENTS.md 内容契约**（prompt 契约层强制，earth 审计维度）——面向"打开此文件夹、无任何其他上下文"的执行 agent：

1. **Context Probe**：动手前必读的环境上下文清单——输入在哪、假设何种依赖/工具面、如何探测当前状态（产物存在性、格式有效性、上次运行痕迹）。
2. **Situation Routing**：「环境情形 → 探测判据 → 对应操作」路由表，**禁止写死固定步骤序列**——首次运行/重复运行/输入缺失/部分完成/上次失败残留等情形必须各有判据行，具体操作由执行 agent 按当时环境状态临场决定（§8.1 路由器范式在产物层的同构）。
3. **Acceptance Self-Check**：执行后如何自证成功（SKILL.md Acceptance 段的可操作化）。
4. **Failure Handling & Escalation**：何种故障按何判据自修、何种情形停下升级给人并带什么报告。
5. **State 约定**：建议执行 agent 在工作目录维护运行痕迹（何处记、记什么），供下次 Situation Routing 探测。

**manifest.json 形**（Go 生成，LLM 不产）：`{name, version, forge_id, entry:"SKILL.md", agent_context:"AGENTS.md", files:[{path, bytes, sha256}], spec:<wind 产 spec>, generated_at}`。

### 11.4 生产方式（最小改动路径：节点闭集不扩新 LLM 节点）

- **fire 单次 LLM 调用产多文件**：输出按哨兵行分隔——`=== FILE: <path> ===` 起、`=== END FILE ===` 止（选哨兵行而非 fenced block：nail 正文自带 ``` 围栏，嵌套即破）。Go 侧 `parsePackage` 解析；块外散落文本忽略（容 LLM 前后缀闲话）。
- **包结构确定性 lint**（与 symbollint 同语义层）：必备文件缺失 / 无任何文件块 / 路径不安全（绝对路径、`..`、`\`、保留名 manifest.json/nail_pack.zip）/ 重复路径 / 超限（文件数、单文件字节）→ 驳回该 fire attempt，critique 回炼，trace node=`lint`，不耗 earth tokens——「必备文件缺失→驳回」的落点。
- **协议级确定性修复（2026-07-18）**：真实 provider 偶发连续遗漏 `AGENTS.md` 的 `Acceptance Self-Check`，即使 critique 明示也会重复同一缺陷并耗尽回炼预算。Go 在 package lint 前仅对“该章节整体不存在”的情形插入通用自检脚手架：逐项执行 `SKILL.md` 已定义的验收判据、记录观测证据与 pass/fail、存在未验证或失败项时不得报完成。该脚手架不生成领域内容、不改变 SKILL 判据；已有但空洞/过浅的同名章节绝不覆盖，仍由硬闸拒绝。修复计入 `agent_contract_repairs` 并写 worker 日志，不增加 LLM 调用或 `MAX_REFORGE`。
- **symbol lint 升级为全包扫描**：legend 在 SKILL.md，覆盖判定跑在全包拼接文本上（AGENTS.md 用到的符号同样必须有 legend 条目）。
- **earth 审包**：输入 = fire 原始输出（带文件结构），审计维度增——AGENTS.md 写死固定步骤序列而非情形路由判据 = fail；缺 Context Probe / Acceptance Self-Check / Escalation = fail。
- **water 产 README.md**：同哨兵格式（可附加文件，不得覆写 fire 产文件与 Go 保留名）；lenient——无哨兵块时整输出视为 README.md（water 是降级容忍段，不驳回）。失败语义不变：documented 非验收必备，包缺 README 仍 accepted（L3）。
- **附带修复（诚实登记）**：trace node `lint` 自 symbollint 落地起即在 worker 上报，但 nailforge `validNodes` 与 forge_steps DDL CHECK 闭集均未含它——真实 LLM 触发 lint 驳回时 phase 回调会被 422 拒绝→worker 报错→redelivery 循环（mock 恒过故 E2E 未暴露）。本次 forge-0007 扩 CHECK + validNodes 收口（节点闭集 11→12，受控扩展同 §2 先例）。

### 11.5 存储与交付

- **逐文件落对象** `skills/<id>/<path>`（按扩展名 content-type）+ `manifest.json` + **`nail_pack.zip`**（archive/zip，固定时间戳保证可重放，含 manifest + 全部文件）。
- **artifact_ref 改指 zip**：`skills/<id>/bundle.json` → `skills/<id>/nail_pack.zip`；bundle.json 退役不再写。entitlement 买家下载与 owner 下载契约**外形不变**（单 URL = 整包 zip，最贴现状）；water 成功后重打 zip（含 README）+ manifest 更新，同 key 覆盖，artifact_ref 不变。
- 兼容：既有已落 bundle.json 的 skill 行不迁移（artifact_ref 仍指旧对象，Head/签名照常）；新锻一律包形态。单文件↔包兼容策略登记 OPEN_ISSUES 演进 TBD。
- **manifest.files[] 读取路径（资产库内容物清单读面）**：`manifest.json` 既随 zip 内嵌，也**独立落对象** `skills/<id>/manifest.json`（§11.5 首条），且其 `files[]` 完整随 `skills.manifest` jsonb 入 nailforge 库（控制面 engrave 上报 SkillPayload.Manifest）。资产库详情页要展示**逐文件真实清单**时，**entitlement `/internal/assets` 直接读对象存储的 `manifest.json` sibling**（由 `asset_ref` = `skills/<id>/nail_pack.zip` 派生 `skills/<id>/manifest.json` key），解析 `files[]` 透出——复用锻造时已生成的清单，**不重算 sha256、不解 zip**。选此路（对象存储读）而非读 nailforge `skills.manifest`：entitlement 与 nailforge 跨域、entitlement 已持有对象存储句柄，零跨服务调用、零迁移；owner/buyer 同源（artifact_ref 即 canonical asset_ref，二者 sibling 对象都在）。无 manifest 对象（非 nail 包 / 旧 bundle.json 包）→ 优雅省略，不报错。

### 11.6 既有契约在包内的落点

| 既有契约 | 包内落点 |
|---|---|
| 六段契约（Intent/Legend/IO/Steps/Acceptance/Failure）+ Style & Voice + Provenance 溯源表 | `SKILL.md`（一字不丢，自包含契约原样） |
| 符号 lint | 全包拼接扫描（legend 居 SKILL.md） |
| 受众分层（Ω9/Ω3） | SKILL.md + AGENTS.md = agent 协议层（可用符号，须有 legend）；README.md = 人类层（零协议词汇——water 契约已含） |
| 验收 flag 闭集 / 计费不变量 / fire⇄earth 回炼 | 全部不变（包结构 lint 复用 attempt 语义） |
| Failure Handling 段 | SKILL.md 保留 + AGENTS.md §4 升维成环境驱动处置判据 |

### 11.7 演进 TBD（诚实登记）

- Hermes agent 具体接口（加载协议/工具面/沙箱）待站主补充；现按双约定（SKILL.md frontmatter + AGENTS.md）兜底任意通用执行器。
- 包内可执行探测脚本（参照样本 init.sh 位）v0.6 不强制——执行 agent 自带工具面，探测以 AGENTS.md 判据文本承载；真实运维回路反馈后再评估脚本化。
- AGENTS.md 路由判据的真实质量（真 LLM 是否产出可路由判据而非套话步骤）归 TBD-B 总口。
- 单文件旧产物与包形态长期共存策略（是否补锻迁移）待站主。

## 12. 进件补全：附件上传 + 意图澄清（v0.7 增量 · 站主 2026-06-13 指令「锻造，缺少附件的上传，用户意图的澄清」· migration forge-0008）

> 两项给锻造**进件**（intake）补能力，理论锚定不变：附件 = 用户带入的额外原料（转换器只转换、不凭空造，§8.1）；澄清 = 补全意图本身，与 confirm 的「原料是否充分」正交（澄清补 intent，confirm 判 yard）。

### 12.1 附件上传（§A）

- **存储与命名空间**：复用 §11.5 的 MinIO 对象层，前缀 `forge_attachments/<draft_id 或 forge_id>/<sanitized_filename>`；每次锻造一个附件聚合（draft）。预上传形态——用户在提交 `POST /v1/forge` **之前**经 `POST /v1/forge/attachments`（multipart）逐个上传，后端首传生成 `draft_id`，后续同 draft 聚合。
- **限制（合理默认，可配）**：单文件 `FORGE_ATTACHMENT_MAX_BYTES`（默认 5 MiB）、每 draft `FORGE_ATTACHMENT_MAX_COUNT`（默认 5）；类型闭集——文本类（`text/*`、md/txt/json/csv/yaml/markdown 等）走 `kind=text`，二进制类（pdf/png/jpeg/webp/gif 等）走 `kind=binary`，闭集外 `400 UPLOAD_NOT_SUPPORTED`。
- **绑定**：`POST /v1/forge` 带 `attachment_draft_id`，受理（job 落 pending/queued）后**原子绑定**该 `account_id` 该 draft 名下**未绑定**附件到本 `forge_id`（`BindAttachments`，跨账户/跨 draft 不绑）；绑定失败非致命（记日志、无附件续锻——不阻断进件）。
- **进入流水线**（forge-worker `loadIntake`，materials 之后、confirm 之前组装 intake 上下文）：
  - `kind=text` → 上传时抽取正文存 `forge_attachments.extracted_text`（上限 `attachmentTextCap` 截断），worker 读取后注入 **wind / materials / confirm / fire** 的 prompt 上下文（标「用户附件原料」段，供意图解析、检索词扩展、转换引用）。
  - `kind=binary` → **不假装机读**（当前 LLM 不解析）；仅携元信息（filename/content_type/size），prompt 中登记「用户提供二进制附件 <name>（未机读）」。
- **provenance（不无声吞掉）**：nail `manifest.json` 增 `user_attachments` 段，逐项 `{filename, content_type, kind, size_bytes, machine_read:true|false}`——`kind=text` 标 `machine_read=true`、`kind=binary` 标 `false`。fire 转换若引用附件内容，Provenance 溯源表（§8.4）记 `[source: user_attachment <filename>]`，与原料矿 `[source: material <id>]` 并列。
- **附件即原料、计入充分度**：可机读（`kind=text` 且正文非空）附件在 confirm 充分度判定中算「用户自带原料」（§8.3 route 2 / §8.3.1）——升级场景母本钉自带即足，confirm 不得因「料场无外部 ore」对自带料的请求假性驳回；二进制附件读不了不计入。
- **鉴权/隔离**：附件归属上传账户；`GET/DELETE /v1/forge/attachments` 与 worker 读取均按 `account_id` 软隔离，越权统一 `404`（不泄存在性）；仅未绑定附件可删（已绑定附件随炉次留痕）。

### 12.2 意图澄清（§B · 复活 OPEN_ISSUES §4 deferred 的 clarify，poll 形态）

- **状态机扩位**：`forge_jobs.status` 闭集 +`clarifying`（pre-charge 等待态，位于 reserve 守卫之前的免费段，与 `pending/queued` 同属未扣费区）。phase 闭集（enum6）不扩——`clarifying` status 复用既有 `clarifying` phase 段语义。

```
wind → materials → [澄清路由 LLM 判定]
                      ├─ need=false → confirm → reserve → fire …（一把过, 体验不变）
                      └─ need=true  → POST /internal/forge/:id/clarify-request
                                        → job: queued/forging → clarifying（预留不释放, 扣 0）
                                        → ack 当前消息（worker 退出本次处理）
                                      用户 POST /v1/forge/:id/clarify {turn_id, answer?|skip?}
                                        → job: clarifying → queued, clarify_round++
                                        → 以 Nats-Msg-Id=<forge_id>:r<round> 去重重投
                                        → worker 从 wind 重跑, 折叠历史 turn 答案入上下文
                                      超时(CLARIFY_DEADLINE, 默认 24h)未答
                                        → clarify sweeper: 释放预留 + rejected(clarify_timeout)
```

- **触发判定**：worker 在 wind+materials 后调澄清路由 LLM，输出结构化 `clarify_verdict{need:bool, questions:[string]}`（Tier0 手册自judge，符合「LLM 是路由器」口径）。`need=true` 且未超 `CLARIFY_MAX_ROUNDS`（默认 2）才提问；意图清晰（`need=false`）直通 confirm。`CLARIFY_ENABLED=false` 全局直通。
- **回传端点**：`POST /v1/forge/:id/clarify {turn_id, answer?, skip?}`——`turn_id` stale-turn guard（非最新 pending turn → `409 ClarifyTurnStale`）；非 `clarifying` 态/终态 → `409 ForgeSessionClosed`。回答与跳过均使 job 回 `queued`（skip = 空答案续锻）。
- **计费纪律（零扣费）**：澄清全程在 reserve 之前的免费段——raise clarify 时**预留保持不释放**（避免用户答题期间额度被他炉抢占），但**不 commit、不计费**；超时由 sweeper 走 release（释放预留，扣 0），与零扣费驳回（plan_rejected / insufficient_materials）同纪律。澄清完成进 confirm→reserve→fire 才按现有计费扣 500（或 free quota）。
- **JetStream 去重**：clarify 重投复用同 `forge_id`，2 分钟 dedup 窗口会吞掉重投 → `ForgeJobMessage.ClarifyRound` 拼入 `Nats-Msg-Id`（`<forge_id>:r<N>`）保证每轮重投唯一。
- **与既有机制正交**：clarify 轮次（`clarify_round`）独立于 reforge 轮次（fire⇄earth）——前者进火前补意图，后者进火后回炼质量；acceptance flag 闭集、material-gaps 上报均不受影响。

### 12.3 端点契约（增量，已同步 api_spec §5/§5.2）

| 方法 | 路径 | 调用方 | 语义 |
|---|---|---|---|
| POST | `/v1/forge/attachments` | 前端 → nailforge | multipart 预上传附件，draft 聚合，返 `{draft_id, attachment{...}}` |
| GET | `/v1/forge/attachments?draft_id=` | 前端 → nailforge | 列本人该 draft 附件 |
| DELETE | `/v1/forge/attachments/:id` | 前端 → nailforge | 删未绑定附件（幂等，越权 404）|
| POST | `/v1/forge/:id/clarify` | 前端 → nailforge | 回答/跳过澄清，job 回 queued 重投（零扣费）|
| GET | `/internal/forge/:id/attachments` | forge-worker → nailforge | 读本炉附件（text 携 extracted_text）|
| POST | `/internal/forge/:id/clarify-request` | forge-worker → nailforge | 落 pending turn + job→clarifying（预留不释放）|
| GET | `/internal/forge/:id/clarify-turns` | forge-worker → nailforge | 澄清历史（折叠答案 + 计已用轮次）|

### 12.4 数据结构（migration forge-0008）

- `forge_attachments(id, draft_id, account_id, forge_id?, filename, content_type, size_bytes, object_key, kind, extracted_text?, created_at)`——`forge_id` NULL=未绑定 draft；`kind ∈ {text, binary}`。
- `forge_clarify_turns(id, forge_id, turn_seq, questions jsonb, answer?, status, created_at, answered_at?)`——`status ∈ {pending, answered, skipped, expired}`，`(forge_id, turn_seq)` 单调。
- `forge_jobs.status_check` 扩 `clarifying`。

### 12.5 配置（config_reference 同步）

| 键 | 默认 | 含义 |
|---|---|---|
| `FORGE_ATTACHMENT_MAX_BYTES` | 5 MiB | 单附件字节上限 |
| `FORGE_ATTACHMENT_MAX_COUNT` | 5 | 每 draft 附件数上限 |
| `CLARIFY_ENABLED` | true | 澄清路由总开关（false 直通）|
| `CLARIFY_MAX_ROUNDS` | 2 | 单炉最大澄清轮次 |
| `CLARIFY_DEADLINE` | 24h | 单轮未答超时（sweeper 释放+rejected）|

### 12.6 前端交互（INTERACTION_SPEC 同步）

- 提交页 `/forge`：`AttachmentUploader` 组件——选文件→`uploadForgeAttachment`（FormData）→列表展示（filename/size/kind）+ 删除；客户端预校验数量/大小；提交时携 `attachment_draft_id`。
- 详情页 `/forge/[id]`：`status=clarifying` 渲染 `ClarifyPanel`（展示 `pending_clarify.questions`，文本框回答 / 跳过按钮 → `answerForgeClarify`），并可放弃（abandon 走 rejected 零扣费）；已绑定附件经 `AttachmentDigest` 展示。
- 进度页/timeline：`clarifying` 态 chip「待澄清」（warning tone）、`activeNodeIndex` 映射 parse 节点；`clarify_timeout` 失败原因文案。

### 12.7 演进 TBD（诚实登记）

- SSE 推流仍 P1 deferred，且当前 route 未注册；clarify 走 poll，详情页轮询 `GET /v1/forge/:id` 取 `pending_clarify`。
- 二进制附件机读（pdf 文本层抽取 / 图片多模态）待 LLM 工具面支持，现仅元信息标注 `machine_read=false`。
- 附件正文抽取仅纯文本/轻结构（md/json/csv）；富文档（docx/xlsx）解析未做，归类型闭集外 `UPLOAD_NOT_SUPPORTED`。

---

## 13. 认知粒度修复 + clarify 收紧 + escalate 反馈（v0.8 增量 · 站主 2026-06-14 拍板）

> 背景诊断：2026-06 产品形态从 `organ_nail.yaml`+`action_nail.yaml` 改成 markdown `SKILL.md` 包（§11）后，**原子分解载体丢失**——execution steps 退化成"大框架下的散文步骤切分"（伪原子/粗切分）；fire prompt 未传达原子判据，earth/lint/acceptance 质量门没拦。本节为路线 `hidden_atomic`（范围 A+B）的落点。

### 13.1 §A-atomism · 隐藏式原子分解

- **A（prompt 侧，wind/fire/earth）**：在 `windPrompt` / fire nail contract / `earthPrompt` 文案里强制"隐藏式原子分解"——即便输出是散文 markdown，也在结构里隐式贯彻：①**状态链**（每个 execution step 推进且仅推进一个明确状态转移）②**内容面**（每个原子覆盖一个独立认知面，不混合）③**原子签名**（每个 step 对应且仅对应一个原子动作/判断）。规则：一个 execution step = 一个原子；某步信息熵/复杂度过高（H1 超阈，会捆绑多动作/多面）必须继续拆碎。fire 文案给出负面反例（用 `然后/接着/并/and/then` 串多动词、决策+动作+检查混于一气、整段子阶段当一步、需多条独立验收）令模型自检。引用 Tier0 `ATOMIC_THEORY/OPERATION_MANUAL`；纪律隐于散文，**不**要求把 atom/state/H1 术语暴露到交付物。
- **B（质量门侧，新 lint + earth 维度）**：
  - **确定性粒度 lint（Go 侧，非 LLM；`granularitylint.go`）**：抽取 `SKILL.md` 的 Execution Steps 小节（英文契约头 `Execution Steps` + 中文 `执行步骤/操作步骤/步骤`），按编号标记切步，对每步算可计算启发式——子动作标记数（`然后/接着/再/并/and/then/；`…）、句子终止符数、字数——判粗粒度：单步 ≥ `80` rune 且子动作数 ≥ `4` 命中、或单步 > `800` rune（超大）命中。命中则**驳回该 fire attempt + critique 回炼**，trace `node=lint`，**不耗 earth tokens**，与 symbol/package lint 同 attempt 语义（§11.4）。无 Execution Steps 小节/无编号步 → 放过（只判可确定的）。
  - **earth critique 增"粒度 fail"维度**：earth audit prompt 增加原子分解判据——步骤粗粒度/伪原子（welds 多动作、混多认知面、整段子阶段一步、需多条独立验收）判 fail 并在 critique 点名粗步，触发既有 fire⇄earth 回炼，受 `MAX_REFORGE` 约束。
- **闸门**：lint 受 `FORGE_GRANULARITY_LINT`（默认 true）开关；单测 double 零值 false 以不扰动既有轨迹。**未动原料层（C）**。

### 13.2 §A-1 · 收紧 clarify 路由（确定性兜底）

- 在 LLM 路由器 `maybeClarify` 之外加 **Go 侧确定性兜底** `deterministicClarifyNeeded`：空意图、占位/纯测试意图（`test`/`测试`/`asdf`/`你好`… 归一化后命中占位集）、过短意图（字母/数字"有效 rune"数 < `6`）**强制进 clarify**，即便 LLM 判"无需澄清"也拦下。已澄清过一轮（`clarifyRounds>0`）或带了可机读附件（`suppliedOre`）则跳过（已有实质）。路由 LLM 调用失败时确定性兜底仍生效（thin 意图也提问）。受 `CLARIFY_ENABLED`/`CLARIFY_MAX_ROUNDS` 约束、不会死循环。

### 13.3 §A-2 · escalate 反馈透出

- `MAX_REFORGE` 耗尽走 escalate→abort 时，把**最后一次 earth critique** 摘要（clip 800）写入 escalate report summary 的 `last_critique`、并经 run 的 `failDetail` 落到终态 `fail_release` step summary 的 `detail`。控制面 `Job()` 扫终态 step summary 提取 `detail` → `JobView.fail_detail`，前端 `FailedPanel` 以"本次未通过的审查意见（供参考）"呈现，替代只显示"锻造需要人工裁夺"。

### 13.4 §A-nailcount · 分解数量阶梯计费 + 选择闸（v0.9 增量 · 站主 2026-06-14 拍板 · migration forge-0009）

> 站主拍板的核心语义：**nail = 可独立交付的「SKILL 包」数量**，不是 §13.1 `hidden_atomic` 的"原子步"。两个概念分层、互不冲突：分解计划数 N 决定**计费档位**；hidden_atomic 只管**每个 SKILL 包内部**的原子粒度。本节是 OPEN_ISSUES §7.32 勘明的"可行默认路径"的落点（用既有 wallet 多预留原语承载，不改造成可变额度单预留）。

#### 节点：分解计划（decompose，fire 之前）

- `confirm` 通过后、`reserve`/`fire` 之前新增 `decompose` 节点（`pipeline.go` → `forgeworker/decompose.go::maybeDecompose`）。LLM（`phase=decompose`）分析用户意图，提出该意图应拆成 N 个**独立 SKILL 包**，每个包给 `{title, responsibilities[]}`。
- worker 回调 `POST /internal/forge/:id/decompose` 落库（`forge_jobs.decomposition` jsonb），控制面按 N 算档位：
  - **N ≤ PackagesPerUnit（默认 5）**：单档，主预留（500）已覆盖 → **自动决策**（`status=decided, billed_units=1`），worker 直通 fire，无交互。
  - **N > PackagesPerUnit**：开**选择闸** → `status=clarifying` + `decomposition.status=pending`，worker ack 当前消息暂停（与 §12.2 clarify 同机制，零扣费）。
- 闸门 `FORGE_DECOMP_ENABLED`（默认 true）。关 = 退回旧单 500 流程（不跑 decompose 节点）。

#### 计费阶梯（配置化）

| 独立包数 N | 锻造次数（500 预留单元） | credits |
|---|---|---|
| 1–5 | 1 | 500 |
| 6–10 | 2 | 1000 |
| 11–15 | 3 | 1500 |
| >15 | — | **拒绝**：必须裁到 ≤15，否则提示"意图过大" |

- `units = ceil(N / FORGE_DECOMP_PACKAGES_PER_UNIT)`，封顶 `FORGE_DECOMP_MAX_UNITS`（默认 3）；`N > PackagesPerUnit*MaxUnits` 标 `over_limit`。单源 = `nailforge/domain.go::DecompUnits`（前端 `web/lib/forge/decomposition.ts::decompTier` 逐字镜像，仅预览，最终以后端为准）。

#### 选择闸交互（复用 clarify 回合机制）

- 选择闸打开时 `JobView.pending_decomposition` 携带全部 N 包 + 两个操作的档位数学（`current_tier` / `packages_per_unit` / `max_units` / `max_packages` / `unit_credits`）。
- 用户经 `POST /v1/forge/:id/decomposition` 二选一（契约见 api_spec §5）：
  - **continue**：对全部 N 计费（`over_limit` 时后端拒 `DECOMP_OVER_LIMIT`，须先裁剪）。
  - **subset** + `keep_indices[]`：保留 ≤max_packages 个包，按裁后档位计费（如裁到 ≤5 → 1 次/500）。
- 决策落库 → 置 `decomposition.status=decided` → job 回 `queued`、以 `clarify_round+1` 去重重投 JetStream（worker 从 wind 折叠续锻，resume 时读 `GET /internal/forge/:id/decomposition` 拿已决计划，**不再重新提案**，N 不漂移）。**计费 commit 仍在 engrave**——预留此刻持有、彼时提交。幂等。
- 超时（`CLARIFY_DEADLINE` 默认 24h）未操作 → `DecompositionSweepOnce`（挂在 clarify sweep 同周期）释放全部预留 + `rejected(decompose_timeout)`，零扣费。

#### 钱包/多预留模型（复用既有原语，未扩展）

- 一个 job 持有 **1..3 个独立的 500 预留单元**：主预留（`forge_jobs.reservation_id/kind`，§3 既有路径，**免费额度只抵这 1 个**）+ 额外单元（`forge_jobs.extra_reservations` jsonb，`seq=2..units`，**全付费**）。
- 额外单元在 `DecideDecomposition` 时按 `ExtraRefNo(forge_id, seq)`（`<forge_id>:unit<seq>`）逐个 `wallet.Reserve(500)`，**全有或全无**（中途失败回滚本次已放单元，闸保持打开）。付费不足 → `ErrInsufficient`，闸不关，引导用户裁到 ≤5 用满免费额度或充值。
- `commitExtras`/`releaseExtras` 对每个 500 单元分别 commit/release，按 state（reserved→committed/released）幂等；commit 接在 `billCommit`（engrave）后，release 接在 `billRelease`/`abandonJob`/各看门狗（clarify/decompose sweep、stale pending/queued、credits-released）。**未新增 wallet 原语**——`Reserve/Commit/Release` 原子粒度天然支持多笔独立预留。

#### 落地件

- migration **forge-0009**：`forge_jobs` 增 `decomposition jsonb` + `extra_reservations jsonb`；`forge_steps` CHECK 节点集增 `decompose`（13→14）。
- nailforge：域类型（`Decomposition`/`DecompositionPackage`/`ExtraReservation` + `DecompUnits`/`ExtraRefNo`）、repo（pg+memory 列 + `PendingDecompositionJobs`）、service（`RecordDecomposition`/`GetDecomposition`/`DecideDecomposition`/多预留/sweeper/JobView）、HTTP（1 客户端 + 2 internal 端点）、metrics（`forge_decomposition_gate_total{event}`）。
- forge-worker：control_client（`RecordDecomposition`/`Decomposition`）+ `decompose.go`（节点 + `renderDecompScope` 注入 fire 上下文）+ pipeline 接线。
- config 三键（`FORGE_DECOMP_ENABLED`/`_PACKAGES_PER_UNIT`/`_MAX_UNITS`）+ `.env.example`。
- 前端：`api/types`（`PendingDecomposition`/`DecompositionView`/`DecompTier`）+ `endpoints/forge.ts::decideForgeDecomposition` + 详情页 `DecompositionGatePanel`（N 包清单 + 勾选降档 + 两操作 + 实时档位）+ timeline（`decompose` 节点文案 + `decompose_timeout` 失败文案）。
- 新错误码：`DECOMP_OVER_LIMIT`(400)。
