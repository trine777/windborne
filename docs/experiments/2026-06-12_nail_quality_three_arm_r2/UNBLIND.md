# R2 揭盲（agent 臂参考件）

> **状态标注**：站主指示本轮改为**手动评测**（见 `manual_run/`），agent 三臂与裁判盲评结果保留归档、仅作参考，不作为本轮结论主依据。
> 站主若要先盲看 `arm_outputs/anon_{1,2,3}.md`，请勿先读本文件。

## 揭盲映射

| 匿名编号 | 实验臂 | 所持方法论 | 裁判总分 | 名次 |
|---|---|---|---|---|
| anon_1 | **臂 B** | NailForge `ppt_agent_v5_substance`（S0.1-E0-A0-L1-Q3，2026-06-11，新理论形质二分）+ required 质源 design_philosophy_lib | 44 / 50 | 第 2 |
| anon_2 | **臂 A** | windborne 真实锻造 PPT nail（forge a33fc728，DeepSeek，$0.0236） | 38 / 50 | 第 3 |
| anon_3 | **臂 C** | 无 nail（盲打） | 47 / 50 | 第 1 |

## 参考性结论（n=1，agent 臂）

- **排序：盲打 C > NailForge B > windborne A**，与第一轮方向一致（windborne nail 仍拖后腿，盲打仍最强）。
- **臂 A 主要扣分点与第一轮同型**：nail 强制要求的 Ω3 envelope（produced_by/confidence/TTL 等内部元数据表）泄入面向客户的交付物正文，被裁判判为"交付卫生缺陷"；预算方案 B1 出现与自述原则矛盾的无谓让利。即：**windborne nail 的契约把"过程治理产物"误写成"交付物组成部分"**，这是锻造 prompt 层（fire 契约）缺陷，不是模型执行力缺陷。
- **执行依从性（trace 初步核对）**：臂 A trace 逐步引用 nail 九步流程与 Ω/Π 判据（高依从）；臂 B trace 逐原子引用 a1→a9 与反 slop 清单（高依从）。两臂均忠实执行了各自 nail——名次差异可归因于 **nail 质量本身**而非执行依从性。
- **理论代差已消除**：本轮 B 为 2026-06-11 新理论产物，B（44）仍胜 A（38），回应了第一轮"理论代差混杂"的局限；但盲打 47 居首提示：对强基模而言，两套 nail 在此类任务上均未提供净增益，nail 的价值需在更弱执行模型或更专门领域上验证。
- 局限：n=1、单任务、单裁判；裁判与三臂同属一个基模家族，可能存在风格亲和偏置。

## 手动评测衔接

站主手动运行 windborne PPT nail 的包在 `manual_run/`（nail 全文 + 任务原文 + 运行说明），评分可对照 `judge_verdict.md` 的五维口径与本文件的参考结论。
