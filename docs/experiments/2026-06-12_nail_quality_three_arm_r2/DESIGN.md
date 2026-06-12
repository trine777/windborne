# 三臂对照实验 · 第二轮（PPT 领域，新理论 warehouse nail）

> **偏差纠正（2026-06-12，站主裁定）**：本轮核心交付改为**站主手动评测**——把 windborne 真实锻造的 PPT nail 完整交给站主手动运行（自包含包见 `manual_run/`：nail 全文 + 任务原文 + 运行说明）。已跑完的 agent 三臂产出与裁判盲评**保留归档仅作参考**（`arm_outputs/`、`judge_verdict.md`、`UNBLIND.md` 均已标注）。任务 T2 经核对本就是 PPT 制作任务（大纲+逐页内容+讲者备注），未偏离，无需修正。
>
> **偏差纠正 ②（2026-06-12，站主裁定）**：v1 锻出的 nail 是 deck **planner**（产大纲蓝图），意图偏航——站主要的是**直接生产可演示成品**（自包含 HTML deck）的 nail。已重锻（forge `9731b889`，intent 明确写清交付形态，earth 三驳后过审，$0.0862）并替换 `manual_run/windborne_ppt_nail.md`，v1 移至 `windborne_ppt_nail_v1_planner.md` 留档。归因：intent 未写明交付形态 + wind 无「交付形态问询」（plan vs 成品），与 R1 "口径问询"改进同源，已壮大 OPEN_ISSUES §7.12 开口 (c) 证据。注意：agent 三臂用的是 v1 planner nail，其参考结果不能外推到 v2 成品 nail。

> 站主对第一轮（`../2026-06-12_nail_quality_three_arm/`）的裁定：臂 B 所用 `data_report_builder` 为 Kimi 2.5 时代老理论产物，不可代表 NailForge 产线 → 第二轮换用 warehouse **最新** PPT nail，臂 A 授权真实锻造同领域 nail，并增加**站主人工盲评**通道。
> 方法学（三臂隔离、prompt 冻结模板、五维裁判 rubric、IP 边界、n=1 声明）全部沿用第一轮 DESIGN §2，不重复登记；本文只记录第二轮差异。

## 1. 臂 B 选型（warehouse 最新 PPT nail）

候选盘点（`warehouse/content_workshop/`，按目录修改时间）：

| 候选 | 修改时间 | 判定 |
|---|---|---|
| `ppt_agent` | 2026-04-20 | 旧版 |
| `ppt_agent_v4_omega_pi` | 2026-05-23 | 旧版 |
| **`ppt_agent_v5_substance`** | **2026-06-11 21:58**（version `S0.1-E0-A0-L1-Q3`，Q3 质源更新即昨日） | **选定** |
| `ppt_bakeoff` | 2026-06-01 | 非 nail（对比实验档案，且其 `design_philosophy_lib.md` 是 v5 的质源引用件） |

选型依据：`ppt_agent_v5_substance` 是「形质二分」新理论的第 1 个真案例（9 atom 生成结构 + 反 slop 自检门 + substance 块执行时拉质源），Q3 版 2026-06-11 更新——warehouse 中最新的 PPT 领域 nail，直接回应第一轮"理论代差混杂"局限。正文不入仓；运行时注入 = organ.yaml + 其 required 质源 `design_philosophy_lib.md`（nail 自身声明缺它"裸生成易 AI-slop"，不带质源等于残臂）。

## 2. 臂 A（windborne 真实锻造）

- 栈：`compose.test.yml` + `compose.test.realllm.yml` override + 根 `.env` 真 key（站主授权）；起栈前 `docker ps` 确认无并行 E2E 栈（实查无冲突）。
- intent（小型，与臂 B 领域对齐）：`Forge a nail that turns a presentation brief (topic, audience, desired length, tone) into a complete slide deck plan: a structured outline, one key message per slide, per-slide body content, and speaker notes.`
- forge_id: `a33fc728-d104-424f-93ba-b067ad15f7bc`（免费首锻额度，注册新测试账号 exp2@example.com）。
- 结果与成本（回填）：全链通过（7/7 flag，earth 一次过审，acceptance accepted），成本 ≈ **$0.0236**（5 次 LLM 调用，292,451 raw tokens）；产出 200 行英文 markdown nail（Presentation Deck Planner，自包含六段契约全过），已归档 `manual_run/windborne_ppt_nail.md`。

## 3. 任务 T2 与人工评审通道

- T2 = PPT 领域具体执行任务（见 `TASK.md`，冻结版）：给定提案素材（内含 2 处互相矛盾的成本数据 + 1 条来源不明的行业统计，作为边界处理探针），产出幻灯片大纲 + 逐页内容 + 讲者备注。
- 三臂产出匿名乱序为 1/2/3 落 `arm_outputs/`；裁判（第四隔离子 agent）盲评同第一轮 rubric。
- **新增**：`HUMAN_REVIEW.md` = 站主人工盲评档案（任务原文 + 三份产出并排 + 空白五维评分表），不含任何来源信息；乱序映射只在 `UNBLIND.md`，站主可先盲看再揭盲。

## 4. 与第一轮的可比性声明

- 臂 B 理论版本：第一轮 = 老理论（Kimi 2.5 五步推演法），第二轮 = 形质二分新理论（Q3）——两轮纵比可部分分离"理论代差"变量，但任务领域不同（数据报告 vs PPT），不能直接比分数。
- 臂 A 两轮均为 deepseek-v4-flash + 当前 Tier0 四文件 + 当前 fire/earth 契约——第一轮发现的 prompt 层缺陷（受众分层/审效/口径问询）**尚未修复**，第二轮同时是这些缺陷的复现性检验。
- 其余局限同第一轮 DESIGN §2.6。
