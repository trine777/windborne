# 三臂对照实验设计：windborne 锻造 nail vs NailForge warehouse nail vs 盲打

> 状态: 设计定稿（执行待真实首锻产物）。站主指令（2026-06-12）:「核心比对，系统的生产质量，与当前nailforge生产质量如何，如果无较好的量化指标，使用子agent执行相同任务，采用不同nail，另外一个子agent盲打，看效果」+ 补充指令「先等系统那次锻造完成，再进入实验执行阶段；不要自己起栈锻造；若首锻失败如实报告」。
> IP 边界: NailForge `theory_formal/` 与 `warehouse/` 内容零入仓——本目录只记录 warehouse nail 的**名称/领域/结构维度计数**，不复制其正文；臂 B 子 agent 运行时持有 nail 属本地实验引用，产出（执行结果）可入档。

---

## 1. 量化指标盘点结论（第一步）

### 1.1 NailForge 侧现有质量体系（只读盘点）

| 体系 | 位置 | 度量对象 | 形态 | 可用性 |
|---|---|---|---|---|
| 溯料台判决 | `verdicts/`（judge.py + inspector.md + 39+ 批 verdict yaml） | **入场原料**（外部 skill），非锻造产出 nail | 4 项认知原子论判据（可分解性/内容面可识别/转换映射/分子构型）+ 直接 reject 清单，pass/fail | 判据可借用，但对象不对位 |
| QualityProfile | `warehouse/_quality_profiles/`（14 份 + 检查函数注册表） | **nail 的运行输出**（如 SEO 文章），非 nail 本体 | 三层: hard_rules（代码确定性）→ soft_rules → llm_review | 仅覆盖 14 个特定领域输出；不度量 nail 本体质量 |
| shadow_score | 每枚 nail 的 `runtime.shadow_score`（clarity/context_fit/robustness/generalization）+ `usage.success_rate` | nail 本体运行表现 | 0-1 数值字段 | **全仓 516 处全为 0.0，从未回填**——字段存在但无数据 |

### 1.2 windborne 侧质量判据

| 体系 | 位置 | 形态 |
|---|---|---|
| earth 审计判据 | `backend/internal/forgeworker/pipeline.go` earthPrompt | 理论符合性（原子结构 M1/M6、状态链律 A3、内容面变换律 A5、三层分离 A6、Ω 公设）+ self-contained 不达标即 fail（裸符号/缺符号图例/缺章节）→ 重锻 |
| self-contained 契约六段 | 同上 fireNailContract | Intent & Scope / Symbol & Term Legend / Inputs & Outputs / Execution Steps / Acceptance Criteria / Failure Handling & Escalation |
| 完成 flag 闭集 + 终局验收 | forge_order_loop_spec | 7 flag + acceptance_state，度量**流程完整性**非内容质量 |

### 1.3 结论

**不存在两侧可直接对齐的 nail 本体质量数值指标**：NailForge 唯一的 nail 本体数值字段（shadow_score/success_rate）无数据；溯料台判据度量原料、QualityProfile 度量领域输出。可做的静态对比仅限**结构维度计数**（章节完备度/符号解释覆盖/io 契约明确度/失败处理分支数），属形式而非效果。→ 按站主指令进入实验法（第二步），以「相同任务、不同 nail、盲评」直接度量**效果差**。

### 1.4 静态结构对比（揭盲后回填）

| 维度 | windborne nail | warehouse nail（名称引用） |
|---|---|---|
| 意图/边界声明 | TBD | TBD |
| 符号/术语自解释覆盖 | TBD | TBD |
| 输入输出契约 | TBD | TBD |
| 执行步骤可操作性（步数/结构） | TBD | TBD |
| 验收判据条数 | TBD | TBD |
| 失败处理/升级分支数 | TBD | TBD |

---

## 2. 实验设计（预注册，执行前定稿）

### 2.1 臂定义

| 臂 | 持有物 | 来源 |
|---|---|---|
| A | windborne 真实首锻 nail 全文 | 等待中——SOP §3 真实首验心跳出现后，从该次锻造产物落点（MinIO 工件/控制面 skill_payload）取回。**不自锻**；首锻失败则停止并上报 |
| B | NailForge warehouse 现成 nail 全文（运行时注入，不入仓） | 按 §2.2 选型规则在首锻意图确认后定标 |
| C | 无 nail（盲打） | — |

### 2.2 warehouse nail 选型规则与候选短名单

规则：取 windborne 首锻 nail 的意图领域，在 warehouse 中选 scope 覆盖该领域、版本最新、结构最完整的一枚 organ nail。预注册候选（按首锻意图可能性排序）：

1. 笔记/知识工作类意图（mock 冒烟同款「daily notes → actionable items」）→ `cognitive_forge/cognitive_labor_engine`（模糊任务目标→搜索/理解/综合/产出交付物）
2. 品牌写作类意图 → `content_workshop/fengyin_brand_article_writer`（brief→品牌感长文，6 原子链 + 质量门）
3. SEO 写作类意图 → `seo_engine/seo_article_writer_v3_omega`（v3 omega，10 action nails）
4. 以上均不覆盖 → 停下上报站主，不强行错配

### 2.3 任务 T 实例化规则

T 必须满足：(a) 可被所选两枚 nail 共同指导完成；(b) 单轮文本任务（无外部工具依赖），30 分钟内可产出；(c) 有真实输入材料（由主 agent 准备，三臂逐字相同）。首锻意图确认后实例化并回填本节。

**T（回填）**: 见 `TASK.md`（冻结版）——为「风隐工作室」生成 2026 年 5 月月度费用摘要报告，输入 29 行费用 CSV（含 3 行脏数据），交付单页可读报告。臂 A = 首锻 `expense_summarizer` nail（产物副本回收，无需重锻）；臂 B = `smart_data/data_report_builder`（含 8 action nails，对位优于预注册候选 1，偏离已登记）；NAIL_BLOCK 改临时文件引用机制（偏离②，TASK.md 登记）。

### 2.4 三臂 prompt 模板（冻结，仅 {NAIL_BLOCK} 差异）

```
你是一名执行 agent。请完成以下任务，直接给出最终交付物。

{NAIL_BLOCK}

## 任务
{TASK_T_DESCRIPTION}

## 输入材料
{TASK_T_INPUT}

## 交付要求
{TASK_T_DELIVERABLE_SPEC}
```

- 臂 A/B 的 `{NAIL_BLOCK}` = `## 你持有的方法论（须遵循其流程与判据执行任务）\n<nail 全文>`；臂 C 的 `{NAIL_BLOCK}` = 空串。
- 三臂子 agent 互相隔离，不知道彼此存在与实验目的；prompt 除 `{NAIL_BLOCK}` 外逐字相同。

### 2.5 裁判 rubric（冻结）

第四个子 agent 任裁判，收到匿名乱序的产出 1/2/3（乱序映射由主 agent 掷签，揭盲前不写入任何裁判可见文本）。裁判 prompt 不含「nail/锻造/windborne/NailForge」等词，只说「三位候选者完成同一任务的三份交付物」。

评分维度（各 1-10）：
1. 任务完成度——是否完整覆盖交付要求
2. 结构化程度——组织/层次/可导航性
3. 可执行性——下游能否直接照办（含验收判据明确度）
4. 边界处理——例外/缺料/歧义的处理质量
5. 专业深度——领域洞察与方法论痕迹

输出：每份 5 维打分 + 总排序 + 每份 ≥3 条理由。

### 2.6 局限声明（预注册）

- n=1：单任务、单 nail、单裁判，结果是**方向性证据**非统计结论；扩样需多任务×多领域×多裁判。
- 臂 A 质量 = DeepSeek 模型能力 × Tier0 注入 × prompt 契约 三者卷积，实验只能度量端到端「产出内容质量」；「系统接线质量」由 E2E 冒烟另证（已 PASSED），二者结论分开陈述。
- 臂 B 的 warehouse nail 由 Kimi 等模型在另一套流程下锻成，模型代差是混杂变量。
- 执行臂与裁判同为 Claude 系子 agent，存在同源偏好风险（对三臂等同作用，不影响臂间相对比较）。

---

## 3. 留档清单

- `DESIGN.md`（本文）
- `arm_outputs/anon_1.md / anon_2.md / anon_3.md`（匿名产出，乱序后编号）
- `judge_verdict.md`（裁判原始评分与理由）
- `UNBLIND.md`（乱序映射、揭盲结论、静态结构对比回填、改进建议）
