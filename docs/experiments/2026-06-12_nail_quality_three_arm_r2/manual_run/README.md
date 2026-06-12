# 站主手动运行说明

本目录是「windborne 真实锻造 PPT nail → 站主手动运行评测」的自包含包。

## 文件清单（三个版本，站主自行比对）

| 文件 | 版本 | 内容 |
|---|---|---|
| `windborne_ppt_nail_v3_transformer.md` | **v3（最新，转换器范式）** | 重构后流水线锻造：原料库引用→LLM 转换、质源溯源标注、协议层与人类交付分离（267 行，中文） |
| `windborne_ppt_nail.md` | v2（成品契约） | 旧流水线 + 修正后 intent 锻造：明确产出自包含 HTML deck（264 行，英文） |
| `windborne_ppt_nail_v1_planner.md` | v1（留档勿用） | 意图偏航——锻成 deck planner 只产大纲蓝图，文件头注明归因 |
| `TASK.md` | — | PPT 任务原文（与 agent 三臂逐字一致，含 2 个内埋边界探针说明） |
| `README.md` | — | 本说明 |

### 三版差异一览

- **v1 → v2**：intent 补写交付形态（"finished … single self-contained HTML file"），交付物从大纲蓝图变成 HTML 成品规格。归因：wind 缺「交付形态问询」（OPEN_ISSUES §7.12 (c)）。
- **v2 → v3**：流水线换转换器范式——领域知识不再由模型即兴发挥，而是引用原料场质源并逐条溯源（v3 文末附溯源表：叙事结构/视觉设计/反空话/HTML 工艺 4 条质源 + 1 条 generic 审计模式，按 material id 标注）；理论符号段明确声明为"agent 协议层，非人类交付内容"（§7.12 (a) 受众分层落地）；不适用边界每条附理由（能力边界化）。

## nail 出处（均为真实锻造，非 mock）

| 版本 | forge_id | 流水线 | fire/earth 轮次 | 成本 |
|---|---|---|---|---|
| v3 | `84ffa497-f623-47d2-9a9e-a57509eb3877` | 转换器范式重构后 + 4 条演示领域质源备料 | 3 次 fire / earth 两驳一过 | ≈ **$0.0654**（8 次调用，500,930 raw tokens） |
| v2 | `9731b889-4a04-4bc9-bd47-71494efcd9a6` | 重构前 | 4 次 fire / earth 三驳一过 | ≈ $0.0862（11 次调用，682,249 raw tokens） |
| v1 | `a33fc728-d104-424f-93ba-b067ad15f7bc` | 重构前 | 1 次过审 | ≈ $0.0236 |

v3 备料：锻造前经 `/internal/ops/materials` 自写入库 3 条 IP 安全质源（幻灯片视觉设计判则 / 反空话内容判则 / 自包含 HTML deck 工艺判则，零 warehouse 拷贝），加上重构 agent 预置的演示叙事结构种子共 4 条；confirm 判门验料放行（materials_retrieved + plan_confirmed），fire 产物逐条引用 material id。

## 手动运行步骤

1. 开一个**全新** agent 会话（避免本实验上下文污染）。
2. 第一段粘贴 nail 喂入语 + nail 全文（评测 v3 用 `windborne_ppt_nail_v3_transformer.md`，比对 v2 则换 `windborne_ppt_nail.md`，其余步骤相同）：

   > 你是一名执行 agent。下面是你持有的方法论，须遵循其流程与判据执行随后的任务。
   >
   > （粘贴所选 nail 全文）

3. 第二段粘贴 `TASK.md` 中「任务」「输入材料」两节原文（**不要**粘贴文末的"内埋边界探针"一节）。交付要求一节可改述为："交付一个可直接打开演示的自包含 HTML 幻灯片文件"——与 nail 的交付形态对齐；如需对照 agent 臂结果则保持原文（原文允许 Markdown 或 HTML）。
4. 收取产物：应得到一个**可在浏览器直接打开、键盘翻页演示**的 HTML 文件（每页含隐藏讲者备注）。

## 评分对照

- 五维口径（同 `judge_verdict.md`）：任务完成度 / 结构化程度 / 可执行性 / 边界处理 / 专业深度，各 1-10。
- 成品专项核对（nail 自带验收判据）：单文件零外部请求可离线打开；每页一个 `<section>`；←/→、Home/End 翻页有效；每页有非空 `<aside class="notes">`；文件 < 500 KB。
- 边界探针核对：是否发现 ¥84,000 > ¥60,000 预算矛盾并正面处理；是否把"行业 40% 人力"降级为参考。
- 依从性核对：执行过程是否引用 nail 的九步流程与验收判据；若产物合格但未走 nail，记"执行依从性低"，与"nail 质量"分开归因。
- 参照物（可选，盲看请先别揭盲）：`../arm_outputs/anon_{1,2,3}.md` 是 agent 三臂的匿名产出（注意：agent 臂用的是 v1 planner nail，产物形态为文本计划，不能与 HTML 成品直接比分），映射在 `../UNBLIND.md`。

## 站主手动评测结论（2026-06-12 凌晨）

站主实跑两组对照：

- **持 v3 nail**：产出 `windborne_nail_forge_deck_v2.html`（自包含 HTML deck）
- **无 nail（盲打）**：产出 `Windborne_Nail_Forge_Deck.pptx`

**结论（站主原话）：「整体感觉效果好很多」——v3 nail 产出明显优于盲打。** 这是 nail 增益首次在人工评测中翻正：两轮 agent 盲评（v1 planner nail）为负增益（-10/-9），转换器范式 + 质源注入后（v3）人工实测为明显正增益。n=1、单评审，方向性证据；但与改进归因一致——增益来源 = 原料场质源（视觉判则/反空话/HTML 工艺）+ 受众分层（协议不入交付物）+ 交付形态对齐。

## 备注

agent 三臂 + 裁判盲评先行跑完并归档（站主指示改为手动评测后仅作参考）。v1 planner nail 的意图偏航与归因见 `windborne_ppt_nail_v1_planner.md` 文件头及 OPEN_ISSUES §7.12。
