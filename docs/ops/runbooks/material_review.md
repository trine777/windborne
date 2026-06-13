---
runbook: material_review
trigger: daily 巡检 open 缺矿工单；蒸馏矿 pending_review 积压；站主指令
authorization: 巡检/蒸馏触发 auto；复核 approve/reject **confirm_required**（站主是唯一复核人）
risk: medium（approve 即进商品锻造检索面）
---

# 缺矿工单消费与蒸馏矿复核（业务闭环 BL-4 + §7.14 复核闸的运营 SOP）

> 管道：confirm 产 material_gaps → `material_requests`（seen_count 聚合）→ 蒸馏 `POST /internal/distill` → `review_status=pending_review` → 站主复核 approve → 入检索面 → 工单 fulfilled。

## Steps

1. **巡检工单**：`GET /internal/ops/material-requests?status=open`（或 admin 只读代理 `GET /admin/material-requests`），按 seen_count 降序取 top 5。
2. **蒸馏建议**：对 top 工单，先查同域 domain_reference 矿是否存在（`GET /internal/materials/search?q=<domain>`）：
   - 有源矿 → 可触发蒸馏：`POST /internal/distill`（输入=缺口描述+域）；422 = 源矿不足，**不得绕过**（不凭空生产，BLUEPRINT 铁律），转「补外源矿」建议报站主。
   - 无源矿 → 报站主：需先经 materials_sync/import 链补外源矿（ops_and_deploy §4.2b）。
3. **复核队列**：列出 pending_review 蒸馏矿，agent 预审给建议（判则形态完整性/是否泄 internal_only 内容/与缺口的对应度），**最终 approve/reject 由站主执行**：`POST /internal/ops/materials/:id/review`。
4. approve 后验证：该矿在 `/internal/materials/search` 可检（review+ip 双闸都过）；对应工单转 fulfilled。

## Verify

- open 工单 top 5 均有处置记录（蒸馏中/待外源矿/已 fulfilled/dismissed）。
- pending_review 队列深度趋零；approve 的矿可检。

## Rollback / Cancel

误 approve → 站主再 review 为 rejected（检索面即时剔除）。

## Escalate

- 同一 gap_key 的 seen_count 周增 >10 → 单独报站主（该域需求强烈，补矿优先级提升）。
- 蒸馏产物疑似含 `theory_formal/`、`warehouse/` 内容 → 立即 reject 并升级（IP 边界）。
