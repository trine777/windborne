---
runbook: feedback_triage
trigger: daily 巡检发现 admin feedback 列表存在 status=new；或站主指令
authorization: auto（只读 + 归类建议；状态流转由站主在 admin 面执行或确认后由 agent 调用）
risk: low
---

# 用户反馈分诊（业务闭环 BL-1 的消费 SOP）

> 管道：`POST /v1/feedback`（用户）→ admin_db → `GET /admin/feedback`（X-Admin-Token）→ new→triaged→resolved。
> 本剧本回答「triaged 之后做什么」——每条反馈必须归入闭集出口，归类即闭环。

## Steps

1. 拉取 new 反馈：`curl -fsS -H "X-Admin-Token: $ADMIN_TOKEN" http://127.0.0.1:8087/admin/feedback?status=new`（SSH/宿主内网，admin 不经公网）。
2. 逐条按闭集归类（agent 给建议 + 证据，站主确认）：

| 归类 | 判据 | 出口动作 |
|---|---|---|
| 锻造质量 | 指向某次 forge 产物（nail 不好用/判据错/符号噪音） | 登记 `eng_spec/forge_order_loop_spec.md` 开口（prompt 契约层）；若属质源缺失 → 转下行 |
| 质源缺口 | 反馈实质 =「某领域产出浅/无据」 | 手工建缺口工单：`POST /internal/ops/material-requests` 语义（经 nailforge-control ops 面）→ 进 material_review.md 流程 |
| 产品缺陷 | 功能性 bug（支付/下载/账户） | 登记 OPEN_ISSUES（REVIEW_GAPS 编号续排规则） |
| 商业诉求 | 定价/套餐/续费类 | 汇总报站主（涉 PRICING 拍板域） |
| 无效 | 垃圾/无法理解 | 直接 resolved |

3. 状态流转：归类完成 → triaged（备注归类+出口落点）；出口动作完成 → resolved。

## Verify

new 计数归零；每条 resolved 反馈的备注含出口落点（可追溯）。

## Escalate

- 同主题反馈 ≥3 条（聚类判断）→ 单独报站主（系统性问题信号）。
- 涉金额/安全类反馈 → 跳过分诊直接升级。
