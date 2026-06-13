# Windborne · 业务闭环设计（business loop）· v0.1

> 建立: 2026-06-12 · 来源: 站主指令「运维方案重新调研……最后要形成业务闭环 技术闭环」。
> 理论锚: NailForge `theory/0_atomic_base/BLUEPRINT.md`（物料总流向 + 四台质控 + 五器官反馈回路）——业务闭环的理论正本在彼，本文是 windborne 商业站对该闭环的映射与断点台账。
> 技术闭环（agent 运维）= 姊妹篇 `docs/ops/agent_ops_loop.md`。
> 维护规则: 断点清单状态变化在本文打勾并注记落点；新断点先登记再修。

---

## §1 理论锚定：NailForge 闭环 → windborne 映射

NailForge BLUEPRINT 的物料总流向（原文）：

```
外部世界 ──▶ 原料场 ──溯料台──▶ 锻造间 ──观火台──▶ 成品库 ──鉴铸台──▶ 上架
Agent ──▶ 柜台 ──▶ 验令台(订单审核) ──▶ 交付流水线 ──▶ 验令台(交付验收) ──▶ 五器官
五器官使用数据回传冶坊 → 反馈回路
```

windborne 已落地的映射（实现状态见 OPEN_ISSUES §7）：

| BLUEPRINT 区域/工台 | windborne 落地 | 状态 |
|---|---|---|
| 原料场 | `materials` 表 + FTS/向量混合检索 + 入料链（materials_sync/import） | ✅ §7.8/§7.13 |
| 溯料台 | `confirm` 节点兼任（原料充分度判定 + 缺料驳回）——受控偏差（手册中为独立工台） | ✅ 受控偏差登记 |
| 锻造间 | fire⇄earth 转换器流水线（DeepSeek=转换器，手册=路由规则书） | ✅ §7.13 |
| 观火台 | earth 审计（+symbollint 确定性兜底） | ✅ §7.12 |
| 鉴铸台 | acceptance 七项 flag 终局验收 | ✅ §7.8 |
| 柜台/验令台/交付流水线 | commerce 订单 → entitlement 权益 → 签名下载 | ✅ |
| 五器官回传（反馈回路） | `POST /v1/feedback` + `material_requests` 缺口工单 + 蒸馏补矿 | ✅ 管道在 · **运营消费断（见 §3）** |

---

## §2 业务闭环全图

```mermaid
flowchart TB
  subgraph 获客与付费
    R[注册] --> T[充值 credits / 下单 nail_pack]
    T --> P[支付 微信VMQ / USDT BTCPay]
    P --> W[钱包入账 OrderFulfilled]
  end

  subgraph 锻造交付
    W --> F0[锻造订单 ForgeJob + reserve]
    F0 --> M[materials 原料检索<br/>FTS+向量 RRF]
    M --> C{confirm 溯料判门<br/>原料充分?}
    C -- 缺料驳回 ¥0 --> MR[material_requests<br/>缺口工单 +missing清单]
    C -- 放行 --> FE[fire ⇄ earth<br/>转换+审计 ≤3轮]
    FE --> EN[engrave 计费 commit]
    EN --> WA[water 文档]
    WA --> AC{acceptance<br/>7 flag 验收}
    AC -- accepted --> D[交付: skill 落地 +<br/>签名 URL 下载]
    AC -- failed --> HI[人工介入面<br/>站主拍板 v0.2]
  end

  subgraph 反馈与补矿回路
    D --> FB[用户反馈<br/>POST /v1/feedback]
    FB --> TR[admin triage<br/>new→triaged→resolved]
    C -. 放行但有 gaps .-> MR
    MR --> DI[蒸馏 /internal/distill<br/>machine_distilled]
    DI --> RV{站主复核<br/>review_status}
    RV -- approved --> M
    RV -- rejected --> X[弃]
    TR -. 断点 BL-1 .-> IMP[质量改进:<br/>prompt 契约 / 补矿 / 重锻]
    IMP -.-> FE
  end

  subgraph 复购与经营
    D --> RE[复购/再充值]
    RE -.断点 BL-3.-> T
    OV[admin overview 17 项<br/>+ material-requests 视图] --> DEC[站主经营决策]
    DEC -.-> IMP
  end
```

实线 = 已落地管道；虚线 = 断点（编号见 §3）。

---

## §3 断点清单（已修 / 待修 / 待拍板）

> 判定标准：管道（API/表/事件）存在 ≠ 闭环成立；**有人或 agent 在消费且消费有 SOP** 才算闭环。

### 3.1 已修（管道 + 消费载体齐）

- [x] **缺料 → 工单 → 蒸馏 → 复核 → 回到原料场**：material_requests（seen_count 聚合）+ /internal/distill + review 闸 + approve 后入检索面（OPEN_ISSUES §7.14）。消费 SOP = `docs/ops/runbooks/material_review.md`（本波新增，agent 巡检 + 站主复核）。
- [x] **锻造质量回路（机内）**：earth 审计 critique 回炼 fire、symbollint 确定性兜底、acceptance 七项 flag（§7.8/§7.12）。
- [x] **支付对账回路**：webhook 加速器 + poller 地板 + 人工对账面（payment_integration_spec §5/§6）。

### 3.2 待修（明确缺口，已有落点方案）

- [ ] **BL-1 · 反馈 → 质量改进无回流 SOP**（🟠 运营 SOP，非代码）
  现状：feedback 落库、admin 可 triage，但「triaged 之后做什么」无定义——反馈不会自动变成 prompt 契约改进项 / 补矿项 / 重锻触发。
  修补：运营 SOP 落 `docs/ops/runbooks/feedback_triage.md`（本波给骨架）：每条 triaged 反馈必须归入闭集 {prompt 契约改进 → forge_order_loop_spec 开口登记, 质源缺口 → 手工建 material_requests, 产品缺陷 → OPEN_ISSUES, 无效}，归类即 resolved。agent 可执行巡检（未 triage 数量超阈提醒）。
- [ ] **BL-2 · acceptance failed 无主动暴露面**（🟡 半代码）
  现状：站主已拍板 v0.2 人工介入 + 观察发生率（§7.8），但 `forge_acceptance_total{verdict=failed}` 无告警行——失败发生时无人知道，「人工介入面」实际上是「无人介入面」。
  修补：A34 告警行（ticket 级，`increase(forge_acceptance_total{verdict="failed"}[1h]) > 0`）登记入 observability_spec §4 候补；在告警接线前由 agent 巡检 `ops_context` 顶替（见 agent_ops_loop §4）。**改 prometheus 规则文件可做（不动 Go 代码）；指标本身已有。**
- [ ] **BL-4 · 蒸馏工单消费靠手动逐单**（🟡 运营 + P1 代码）
  现状：§7.14 已登记「批量蒸馏调度」为演进 TBD；open 工单堆积无巡检。
  修补：v0.2 = agent 周期巡检 open 工单（seen_count 降序）→ 提示站主选单触发蒸馏（runbook material_review.md §3）；批量调度维持 P1。

### 3.3 待拍板（涉及商业策略，站主裁决）

- [x] **BL-3 · 复购/续费动线为零**（✅站主拍板 2026-06-12：**选 b+c 入 P1**）
  现状：credits 余额耗尽后无任何触达（无低余额提醒、无复购召回）；subscription 已 descope（OPEN_ISSUES §4）。admin overview 漏斗只到「支付」，无复购率/留存指标。
  裁决落点：b（前端低余额提示，纯 web 改动）已登记 OPEN_ISSUES §4 P1 清单（BL-3b 行）；实现另派，当前现状维持 a。
- [x] **BL-5 · 经营指标决策面够不够**（✅站主拍板 2026-06-12：**选 c 入 P1**，随 BL-3 同批）
  现状：admin overview 17 项覆盖存活/错误率/漏斗/锻造吞吐-成本/事件积压/relay 池；material-requests 视图覆盖缺矿热度。缺：复购/留存（BL-3）、反馈量与分类分布、蒸馏矿复核积压数。
  裁决落点：复购/留存两查询入 overview 目录已登记 OPEN_ISSUES §4 P1 清单（BL-5c 行）；feedback/复核积压两项维持 agent 巡检顶替（agent_ops_loop §4），不改代码。

---

## §4 NailForge 经营侧沉淀调研结论（诚实声明）

NailForge 仓内**没有**定价/续费/复购/客户交付流程的运营沉淀——docs/ 以锻造方法论、shipping_verdict、dogfood 记录为主；ROADMAP 是工程需求清单（repo/CI/linter/manifest）。windborne 的 PRICING_AND_BILLING.md 即定价正本，无可迁用的上游运营文档。可迁用的是**闭环理念**（§1 映射表）与**质控范式**（四台/只判不做/失败回写），不是现成运营 SOP。
