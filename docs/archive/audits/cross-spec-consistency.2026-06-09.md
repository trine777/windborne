# Windborne · L1↔L2↔L3 跨层一致性审查报告 (Cross-Spec Consistency Audit)

> **归档状态**：2026-06-09 快照，已被后续回写和 2026-07-16 实现一致性审计取代。
>
> **锻造/审计工具**：NailForge `architecture_forge.S0.3-E0-A0-L1`（流水线 a1→a10）。
> 本报告 = **a10 cross_spec_consistency_audit** 的三层适配版（源 a10 是 arch↔UX↔contract 三向；此处三源 = **L1 ↔ L2 ↔ L3**）。
> 遵循 **PR-AR-10 grounded_first**（每条 finding 带 `file:line` 取证，优于纯文本断言）+ **PR-AR-11 fair_audit_prompt**（公允基线 + 9-10/7-8/5-6/3-4 rubric，不越审越严）+ **PR-AR-12 双源验证**（grounded code-walk 通读全部三层 + 公允 rubric 复核）。
> **禁伪 100%**；verdict 用 GO / CONDITIONAL_GO / NO_GO + score。

```yaml
audit_envelope:
  producer: claude-opus-4-8[1m]
  produced_at: "2026-06-09T00:00:00Z"
  method: grounded_code_walk (PR-AR-10) + fair_rubric (PR-AR-11)
  authority_order: "L1 v0.2 (ARCHITECTURE §0) + BUSINESS_LOGIC + PRICING > L2 DDD/eng_spec > L3 service designs"
  sources_walked:
    L1: [ARCHITECTURE.md, TECH_DESIGN.md, ENGINEERING_LOGIC.md, BUSINESS_LOGIC.md, PRICING_AND_BILLING.md]
    L2: [ddd/design_doc.md, ddd/design_doc_delta_v2.md, ddd/design_doc_delta_v3.md, ddd/ddd_contract.yaml,
         ddd/ddd_contract_delta_v3.yaml, ddd/diagrams/*.mmd, eng_spec/{api_spec.md, backend_eng_spec.md, migration_plan.md},
         diagrams/deployment_topology.mmd, diagrams/event_flow.mmd]
    L3: [services/{gateway, account-wallet, commerce, payment, entitlement, nailforge}/tech_design.md]
  fairness_note: "公允基线 = v0.2 已是『纯收缩』决策；L2 早于 v0.2 锁定属时序产物,非缺陷。漂移按『是否会导致 codegen 出错或语义不一致』定严重度,不为凑数升级。"
```

---

## ADDENDUM 2026-06-10 状态更新

> **本审计为 2026-06-09 快照**，正文 F-01~F-13 及评分原文不改（历史留痕）。本节仅登记截至 2026-06-10 的销项状态；**现行状态一律以 `docs/OPEN_ISSUES.md`（唯一活台账）为准**，本节此后不再追更。

| Finding | 2026-06-10 状态 | 落点 / 说明 |
|---|---|---|
| F-01 GAP-FFQ | ✅ 已修复 | eng_spec 半边 6/10 已回写（api_spec §1.2 三 free 端点 + ErrNoFreeQuota；migration_plan §1.4 `wallets.free_forge_quota` + §1.6 `reservations.kind`）；L2 半边 = `ddd/design_doc_delta_v4.md` §1。P0 blocker 销项 |
| F-02 commerce kind | ✅ L2 标注完成 | `ddd/design_doc_delta_v4.md` §2.1 登记收窄 + 各历史文件 banner |
| F-03 Refund | ✅ L2 标注完成 | `ddd/design_doc_delta_v4.md` §2.2 登记废弃 + 各历史文件 banner |
| F-04 course/subscription | ✅ L2 标注完成 | `ddd/design_doc_delta_v4.md` §2.3 登记废弃 + 各历史文件 banner |
| F-05 JWT 颁发 | ⚠️ 本文引用过期 | ARCHITECTURE 现行已改写为「account 颁发 / gateway 校验」，且现行文本无 §9——F-05 结论（account 颁发）正确、文内 `ARCHITECTURE.md:91` 等引证已失效。现行权威 = `docs/SECURITY_DESIGN.md` S1；登记见 OPEN_ISSUES §5 |
| F-06 OrderFulfilled.kind | ✅ 已收口 | D7 锁定形态 `{account_id, kind: credits\|file, ref(=order_no), amount_rmb?, asset_ref?}`（不含 credits 字段），权威 = `eng_spec/event_wire_spec.md` §5.2 E8；L2 登记 = delta_v4 §3 |
| F-07 事件名漂移 | ✅ 已收口 | `eng_spec/event_wire_spec.md` D1（subject 映射规约：dotted subject ↔ Pascal event type 显式对照） |
| F-08 Discovery 残留 | ✅ 标注完成 | 「Discovery=P2，v0.2 首发不部署」标注已落（api_spec §6 同口径；L2 登记 = delta_v4 §2.4） |
| F-09 deployment_topology | ✅ 已刷新 | 图已刷新至 v0.2（6 服务 / entitlement 仅 asset / 去 refunds / Discovery P2） |
| F-10 credentials 约束 | ✅ 已落地 | migration_plan §1.3 已含 `uq_credential_password` partial unique |
| F-11 折扣归算位置 | ✅ 已收口 | 裁决 = account 消费侧自算 `credits = floor(amount_rmb × 100 / d)`，commerce 只传 amount_rmb（D7 不含 credits 字段）；权威 = event_wire_spec，L2 登记 = delta_v4 §3.2 |
| F-12 ACL lint | ⏳ 仍开放 | CI import-boundary lint，codegen 期落地（非文档层动作） |
| F-13 202 只读契约 | ◐ 部分 | by-asset 只读端点契约归 B6 批次（OPEN_ISSUES §3 G-05）跟踪 |

---

## 0. 三层关系与公允基线 (Fair Baseline)

- **L1** = 最高权威。`ARCHITECTURE.md §0 v0.2 范畴收缩` 明确「本块优先于下方冲突条目」，且 `PRICING_AND_BILLING.md §9` / `BUSINESS_LOGIC.md §6` 同源驱动。
- **L2**（DDD design_doc v1/v2/v3 + eng_spec）锻造于 v0.2 **解锁之前**，故含 7 服务 / course/subscription / Refund / 任意 file 商品。这是**时序产物**，不是错误 —— 但既已被 v0.2 收缩，L2 与 L1 之间存在**未回写的源漂移**。
- **L3**（6 服务方案）**已逐项按 v0.2 收口**，并在各自 §0.3 / §8 / §9 **显式记录裁决**（以 L1 为准否决 L2 的越界项），且诚实标 GAP/trace。L3 的处理是健康的；问题在 L2 未回写、且 L3 引入了 L2 没有的补建模（GAP-FFQ）。
- **净结论**：L1↔L3 高度一致（L3 主动对齐 v0.2）；**L2↔L1 与 L2↔L3 是漂移集中区**，外加 L2 内部 + diagrams 的命名/陈旧漂移。绝大多数是**文档源同步债**，无 wire-level codegen blocker（除 GAP-FFQ 需先回写否则 codegen 会缺端点/列）。

---

## 1. Finding 表 (grounded · file:line 取证)

> 列：`# | 层级对 | 项 | 冲突描述 | file:line 取证 | 权威方 | 严重度 | 建议(改哪层)`
> 严重度：**P0_block**（codegen 会缺件/出错）· **P1_pre_ship**（发版前必收口的源漂移/语义裁决）· **P2_doc_sync**（文档同步债，不阻塞）。

| # | 层级对 | 项 | 冲突描述 | file:line 取证 | 权威方 | 严重度 | 建议(改哪层) |
|---|---|---|---|---|---|---|---|
| **F-01** | L1↔L2 / L2↔L3 | **GAP-FFQ 首锻免费** | `free_forge_quota` + `reserve_free/commit_free/release_free` 在 L1+PRICING+L3 锁定并建模，但 **L2 DDD design_doc / migration_plan / api_spec 完全没有**。L3 account-wallet 已补建模并显式标 GAP，下游 codegen 直接依赖 L3 补件 → 若不回写 L2 则 L2↔L3 源漂移、codegen 缺 `wallets.free_forge_quota` 列 + `reservations.kind` 列 + `/v1/wallet/{reserve,commit,release}-free` 三端点 + `ErrNoFreeQuota` | L1: `ARCHITECTURE.md:21`「首锻免费」; PRICING: `PRICING_AND_BILLING.md:13,69-70,78,145,167`; L3: `services/account-wallet/tech_design.md:30,61,149,212`；L2 缺：`eng_spec/api_spec.md`(§1.2 wallet 表无 free 端点) + `eng_spec/migration_plan.md`(§1.4 wallets 无 free_forge_quota / §1.6 reservations 无 kind) | **L1 + PRICING** | **P0_block** | **回写 L2**：`design_doc_delta_v4` 补 Wallet.freeForgeQuota + reserve_free/commit_free/release_free 方法/事件 kind；`migration_plan` 增量加 `wallets.free_forge_quota int DEFAULT 1` + `reservations.kind`；`api_spec` 加三端点 + `ErrNoFreeQuota` |
| **F-02** | L1↔L2 / L2↔L3 | **commerce 商品种类** | L2 `products.kind` 四值 `{credits_pack, course, subscription, file}` + delta_v2 设「卖任意 forged Skill = Product(kind=file)」通用能力。v0.2 = 仅 `{credits_pack, nail_pack}` 直链单品。L3 commerce 已收窄 CHECK 为两值、用 `nail_pack` 替 `file`，并显式记裁决 | L2: `ddd/design_doc.md:48`; `eng_spec/migration_plan.md:152,172`; L3: `services/commerce/tech_design.md:76`(裁决), §1.1/§3.1 | **L1 v0.2** | P1_pre_ship | **回写 L2**：design_doc + migration_plan products.kind CHECK 收窄为 `{credits_pack, nail_pack}`（保留 expand 路径供 P2 放开 `file`）；标 course/subscription descoped |
| **F-03** | L1↔L2 | **Refund 退款** | L2 delta_v3 §10 建 `RefundRequest` 聚合 + 退款 saga + `/v1/refund` 端点 + `refunds` 表（USDT 退款复用 payout 轨）。v0.2(3) 退款移出系统。L3 payment 已删（不建聚合/端点/表，§0.3/§9.4 trace） | L2: `ddd/design_doc_delta_v3.md:189,197,209`; `eng_spec/api_spec.md:107`; `eng_spec/migration_plan.md`(§3.4 refunds); L3: `services/payment/tech_design.md:77,378,700,779-784` | **L1 v0.2** | P1_pre_ship | **标 L2 descoped**：在 delta_v3 §10 + api_spec §3.2 + migration_plan §3.4 顶部加 v0.2 descope 标注（重建须先回 ARCHITECTURE §0 解锁）；L3 已正确删除，无需改 |
| **F-04** | L1↔L2 | **course / subscription** | L2 entitlement 有 `course=perpetual / subscription=validity Period` + `SubscriptionExpired` 到期扫描 + `ix_entitlements_expiry`。v0.2(2) 课程外置、仅 asset。L3 entitlement 已删（kind CHECK 收紧为 `('asset')`，无到期扫描，§0.3 裁决） | L2: `ddd/design_doc.md:50,59`; `eng_spec/migration_plan.md:314,323-324`; L3: `services/entitlement/tech_design.md:68,195,199,208-211` | **L1 v0.2** | P1_pre_ship | **标 L2 descoped**：entitlement kind CHECK 收紧为 `('asset')`，删 SubscriptionExpired/到期扫描索引；与 F-03 同批回写 |
| **F-05** | L1↔L2(↔L3 已裁) | **JWT 颁发归属** | L1 ARCHITECTURE §3「gateway 颁发/校验 JWT」+ §9「gateway 颁 JWT」 vs L2 api_spec §1.1 / TECH_DESIGN §3.2「account 颁发 / gateway 校验」。L3 gateway 已裁决：account 颁发 + gateway 校验（与 L2 一致），但 L1 内部自相矛盾（ARCHITECTURE vs TECH_DESIGN） | L1: `ARCHITECTURE.md:91`(gateway 颁发/校验) vs `TECH_DESIGN.md:99`(account 颁发)+`TECH_DESIGN.md:245`(gateway 颁); L3 裁决: `services/gateway/tech_design.md:405,114`; `services/account-wallet/tech_design.md:56,444` | **业务/落地一致取 account 颁发 + gateway 校验** | P1_pre_ship | **回写 L1**：改 ARCHITECTURE §3/§9 鉴权行为「account 颁发 JWT / gateway 校验注入 X-Account-Id」，消除 L1 内部矛盾，与 L2/L3 统一 |
| **F-06** | L2↔L3 | **OrderFulfilled.kind 出口名** | L2 event_flow/trade_flow 用 `kind=credits_pack` 与 `kind=file`（含 course/subscription 分支）；L3 commerce 把 Order.kind`{credits_pack,nail_pack}` 映射到事件 `kind∈{credits,file}`。出口枚举值在 L2/L3 不完全逐字一致（`credits` vs `credits_pack`） | L2: `ddd/diagrams/event_flow.mmd:39-49`(kind=credits_pack/course/subscription); L3: `services/commerce/tech_design.md:59,323,326-329` | **需统一（建议取 L3 的 {credits,file} 出口映射）** | P2_doc_sync | **回写 L2 + 锁定**：在 design_doc/event_flow 明确 OrderFulfilled.kind 是履约出口 `{credits, file}`（非商品 kind），并文档化 commerce 的 `credits_pack→credits / nail_pack→file` 映射 |
| **F-07** | L2 内部 / L2↔L3 | **事件名命名漂移 (dotted vs Pascal)** | `diagrams/deployment_topology.mmd` + `ddd/diagrams/context_map_v2.mmd` 用 dotted lowercase（`payment.settled` / `order.fulfilled` / `skill.published / unpublished` / `credits.released` / `intent.expired`），而 design_doc/event_flow/trade_flow + 全部 6 个 L3 用 PascalCase（`PaymentSettled` 等）。同一事件两种 wire-name → codegen/订阅主题易错配 | dotted: `diagrams/deployment_topology.mmd:85-91`; `ddd/diagrams/context_map_v2.mmd:52-54`; Pascal: `ddd/diagrams/event_flow.mmd:36,39`; 全部 L3 §4 | **PascalCase 权威** | P1_pre_ship | **回写 diagrams**：deployment_topology + context_map_v2 的 dotted 事件名统一为 PascalCase（与 design_doc/L3 一致）；或在 ddd_contract 显式声明 NATS subject 命名规约（topic 用 dotted、event type 用 Pascal 也可，但须显式映射） |
| **F-08** | L1↔L2(↔L3 已裁) | **Discovery 后置残留** | L1 v0.2(1) Discovery 后置 P2、首发 6 服务。L2 多处仍假设 7 服务/Discovery 活跃：backend_eng_spec §2「7 services」、api_spec §6「Discovery BC :8086」、context_map_v2 含 Discovery 实边。L3 gateway/commerce 已标后置 P2 | L1: `ARCHITECTURE.md:21,23,33`; L2 残留: `eng_spec/backend_eng_spec.md:30,69`; `eng_spec/api_spec.md:167`; `ddd/diagrams/context_map_v2.mmd:30,45,68`; L3 裁: `services/gateway/tech_design.md:134,196`; `services/commerce/tech_design.md:71` | **L1 v0.2** | P2_doc_sync | **标 L2 deferred**：backend_eng_spec §2 / api_spec §6 顶部加「Discovery = P2，v0.2 首发不部署」标注（设计保留供 P2 解锁），无需删 |
| **F-09** | L1↔L2(diagram) | **deployment_topology 陈旧 (pre-v0.2)** | `diagrams/deployment_topology.mmd` 仍画 **7 services** + Entitlement「course/subscription/asset」+ `payment_db ... payouts - refunds` + `order.fulfilled{course\|sub\|file}` + `discovery_db` + GW→DSC 边。整图未刷新到 v0.2 | `diagrams/deployment_topology.mmd:5,27,32,34,41,61,88` | **L1 v0.2** | P1_pre_ship | **回写 diagram**：刷新 deployment_topology 到 6 服务、entitlement 仅 asset、payment_db 去 refunds、order.fulfilled 去 course/sub、移除 discovery（或标 P2 灰显）；同步 F-07 命名 |
| **F-10** | L2↔L3 | **credentials INV-A2 约束缺失** | design_doc §5「at most one Credential of kind=password」，但 migration_plan §1.3 建表未加约束。L3 account-wallet 补 `uq_credential_password UNIQUE(account_id) WHERE kind='password'`（ALN-1），属纯收紧 | L2: `eng_spec/migration_plan.md`(§1.3 credentials 无 partial unique); L3: `services/account-wallet/tech_design.md:279,284,581` | **L2 design_doc 意图 + L3 落地** | P2_doc_sync | **回写 L2**：migration_plan §1.3 加 `uq_credential_password` partial unique（与 L3 一致） |
| **F-11** | L2↔L3 | **折扣换算归算服务未定 (GAP-DISCOUNT-LOC)** | `floor(N×100/d)` 折扣换算的生产者（commerce 下单算 grant vs payment 结算算 vs account 入账算）跨服务未定。L3 account 接收已算好的 `OrderFulfilled.credits`，commerce L3 说「折扣换算在 account」，但谁产 `credits` 字段未锁 | L3: `services/account-wallet/tech_design.md:419,583,592`(ALN-3/GAP-DISCOUNT-LOC); `services/commerce/tech_design.md:326`(算在 account) | **PRICING §2 公式权威；归算位置待跨服务定** | P2_doc_sync | **跨服务对齐**：codegen 前在 ddd_contract 或 OrderFulfilled 事件 schema 锁定 `credits` 字段生产者（建议 account 在 Credit 时算，commerce 只传 amount_rmb），消除双源风险 |
| **F-12** | 全层 | **ACL import-boundary lint 仅 design-level** | 「domain 不 import 外部 SDK」（TRON/WeChat/MinIO/DeepSeek/Memory/WM）在 L2 + 全部 L3 都是 design-level 声明，无 CI import-boundary lint 强制 | L2: `ddd/design_doc_delta_v3.md:276`; L3: 各服务 §5/§7 + `services/account-wallet/tech_design.md:594`(GAP-LINT) | (一致·共同残留) | P2_doc_sync | **code 期补**：CI 加 import-boundary lint（非文档层 finding，记录为共同残留，backend_eng_spec §6.3 已列入闸） |
| **F-13** | L2↔L3 | **entitlement→commerce 202 只读契约未定** | 下载 race 202 判定需 entitlement by-id 只读查 commerce「是否有已支付 file Order」，但该只读端点契约（路径/字段）L2/L3 均未锁。L3 entitlement 标 T-5 TBD | L3: `services/entitlement/tech_design.md:74,454`(T-5); L2 ADR-013: `ddd/design_doc_delta_v3.md:139-151` | (一致·待补契约) | P2_doc_sync | **回写 L2**：api_spec 补 `GET /internal/orders/by-asset?account_id&asset_ref`（或等价）只读端点供 202 判定 |

---

## 2. 逐项核对清单 (任务指定重点 · grounded 已覆盖)

| 任务点 | 核对结论 | 对应 finding |
|---|---|---|
| 1. GAP-FFQ 首锻免费 | ✅ 覆盖：L1/PRICING/L3 有，L2 DDD/migration/api_spec 缺 → 建议 delta_v4 + migration 增量 | **F-01 (P0)** |
| 2. Refund | ✅ 覆盖：L2 delta_v3 有 RefundRequest/退款 saga，v0.2 退款移出，L3 已删 → L2 需标 descoped | **F-03** |
| 3. commerce 商品种类 | ✅ 覆盖：L2 四值+任意 skill，v0.2 仅 {credits_pack, nail_pack}，L3 已收窄 | **F-02** |
| 4. course/subscription | ✅ 覆盖：L2 有 course/sub + SubscriptionExpired，v0.2 仅 asset，L3 已删 | **F-04** |
| 5. JWT 颁发归属 | ✅ 覆盖：L1 §3「gateway 颁发」vs L2/TECH_DESIGN「account 颁发」，L3 裁决 account 颁发 gateway 校验 → 回写 L1 | **F-05** |
| 6. Discovery 后置 | ✅ 覆盖：L1 后置 P2，L2 backend_eng_spec/api_spec/context_map_v2 仍残留 7 服务/活跃 | **F-08, F-09** |
| 7. 金额/精度/事件名/不变量逐字一致 | ✅ 覆盖：USDT 1:6 / δ 6dp / 金额即键 / reserve-commit-release+ErrResNotHeld / paid-once / asset 永久 / owner-vs-buyer / outbox 全部三层逐字一致 ✅；**事件名 dotted vs Pascal 漂移** + **OrderFulfilled.kind 出口名** 不一致 | **F-07, F-06** |
| 主动找新漂移 | ✅ 发现：credentials 约束缺失(F-10)、折扣归算位置未定(F-11)、ACL lint design-level(F-12)、202 只读契约未定(F-13) | F-10~F-13 |

> **逐字一致已验证通过的不变量基线**（grounded 三层比对，无漂移）：USDT 固定 1:6 + `base=round(rmb/6,6dp)` + `δ∈0.000001..0.000999`；`amount_as_key` / `tail_no_reuse`（EXCLUDE）；`reserve/commit/release` + `ErrResNotHeld` 终态守卫 + late-commit-after-release；`paid-once`（order_no）；`asset perpetual + 不随 unpublish 撤销`；`owner-vs-buyer 双路独立禁合并`；`outbox` 同 tx；`hot_wallet debit-once`（payout confirm）；幂等键 `(account_id, ref_no)` / `reservation_id` / `order_no` / `payout_no`。错误码集合三层一致（唯 `ErrNoFreeQuota` 仅 L3，随 F-01 回写）。

---

## 3. 严重度统计

| 严重度 | 数量 | 编号 |
|---|---|---|
| **P0_block**（codegen 缺件/出错） | **1** | F-01 |
| **P1_pre_ship**（发版前必收口） | **5** | F-02, F-03, F-04, F-05, F-09 |
| **P2_doc_sync**（文档同步债，不阻塞 codegen） | **7** | F-06, F-07, F-08, F-10, F-11, F-12, F-13 |
| **合计** | **13** | F-01 ~ F-13 |

> 注：F-07（事件名漂移）置 P1 而非 P0，因 L3 + design_doc 已统一为 PascalCase 且 L3 是 codegen 主源；漂移仅存在于两张 diagram，刷新即可，不阻塞服务实现。

---

## 4. 维度评分 (a10 rubric · PR-AR-11 公允基线)

> rubric：9-10 完美闭集 0 漂移 / 7-8 主要闭集匹配 1-2 处表述不同(语义同) / 5-6 ≥3 漂移需 sync / 3-4 闭集不一致 codegen 会失败。
> 三层适配的 8 维（A1-A8 重映射为 L1↔L2↔L3 闭集）。

| 维度 | 内容 | 分(0-10) | 依据 |
|---|---|---|---|
| A1 服务/BC 闭集 | 6 vs 7 服务 | 7 | L1=6/L3=6 一致；L2/diagram 残留 7（F-08/F-09），设计保留非冲突 |
| A2 商品/权益 kind 闭集 | products.kind / entitlement.kind | 6 | L1/L3 收窄，L2 四值未回写（F-02/F-04），≥2 处需 sync |
| A3 事件闭集 + 命名 | 25 活跃事件 + dotted/Pascal | 7 | 事件集合三层一致，但命名 dotted vs Pascal 漂移(F-07) + kind 出口名(F-06) |
| A4 错误码闭集 | 错误码集合 | 9 | 三层逐字一致，唯 ErrNoFreeQuota 随 F-01；snake/Pascal 命名一致 |
| 小计 闭集对齐 (A1-A4, /40) | | **29/40** | |
| A5 不变量 | 金额即键/两阶段/终态守卫/paid-once/asset 永久/outbox/debit-once | 9 | 三层逐字一致，最强信号（L3 各 invariants_locked 与 L2 ddd_contract 收敛） |
| A6 API 端点 | wallet/commerce/payment/entitlement/forge/gateway 端点 | 7 | 主体一致；缺首免三端点(F-01)、refund 端点 L2 多余(F-03)、202 只读端点未定(F-13) |
| 小计 不变量+API (A5-A6, /30) | | **24/30** | |
| A7 NFR/时序/金额精度 | USDT 1:6 / δ 6dp / TTL / Retry-After | 9 | 精度/时序三层一致；调参为 policy(诚实标 TBD)非冲突 |
| A8 saga/状态机/外部协议 | 4 saga + 状态机 + ACL 验签协议 | 8 | saga/状态机/验签三层一致；折扣归算位置(F-11) + 202 契约(F-13)待补；deployment_topology 陈旧(F-09) |
| 小计 跨层语义 (A7-A8, /30) | | **25.5/30** | |
| **总分** | | **78.5/100** | |

---

## 5. 总 Verdict + Score

```yaml
verdict: CONDITIONAL_GO
score: 78.5
threshold_ref: "STRONG_GO>=90 / GO>=85 / CONDITIONAL_GO>=75 / NO_GO<75"
rationale: >
  三层在承重不变量/金额精度/saga/错误码上逐字一致(A4=9,A5=9,A7=9,最强信号),
  L3 已主动按 v0.2 收口并诚实记录裁决。扣分集中在『L2 早于 v0.2 锁定、未回写』的
  源漂移(F-02/F-03/F-04/F-08)+ 两张 diagram 陈旧/命名漂移(F-07/F-09)+ 一个真正会
  阻塞 codegen 的 GAP-FFQ(F-01)。这些是文档源同步债 + 一处必补回写,非架构性缺陷。
  达 CONDITIONAL_GO(>=75): 可进 codegen,但 F-01(P0) 必须先回写 L2,否则 account 服务
  codegen 会缺首免端点/列。其余 P1 在发版前收口。
blockers_for_GO:
  - "F-01 GAP-FFQ 回写 L2 (P0, 唯一硬阻塞)"
gate_to_proceed_codegen: "回写 F-01 后即可启动 codegen; F-02~F-05/F-09 与首批 codegen 并行收口"
```

---

## 6. 必须回写清单 (按严重度排序)

| 优先 | Finding | 改哪层 | 具体动作 | 阻塞 codegen? |
|---|---|---|---|---|
| **1** | **F-01 GAP-FFQ** | **L2**(design_doc_delta_v4 + migration_plan + api_spec) | 加 `Wallet.freeForgeQuota` + `reserve_free/commit_free/release_free` + 事件 `kind`；`wallets.free_forge_quota int DEFAULT 1 CHECK(>=0)` + `reservations.kind text CHECK('paid','free')` + amount CHECK 放宽 `>=0`；`/v1/wallet/{reserve,commit,release}-free` 三端点 + `ErrNoFreeQuota` | **是** |
| 2 | F-05 JWT 颁发 | **L1**(ARCHITECTURE §3/§9) | 改鉴权行为「account 颁发 JWT / gateway 校验注入 X-Account-Id」，消除 L1 内部矛盾 | 否(L3 已裁) |
| 3 | F-02 commerce kind | **L2**(design_doc + migration_plan) | products.kind CHECK 收窄 `{credits_pack, nail_pack}`，标 course/sub/file descoped(保留 expand) | 否(L3 已收窄) |
| 4 | F-03 Refund | **L2**(delta_v3 §10 + api_spec §3.2 + migration_plan §3.4) | 顶部加 v0.2 descope 标注(重建须回 §0 解锁) | 否(L3 已删) |
| 5 | F-04 course/subscription | **L2**(design_doc §5 + migration_plan §4.1) | entitlement kind 收紧 `('asset')`，删 SubscriptionExpired/到期扫描索引，标 descoped | 否(L3 已删) |
| 6 | F-09 deployment_topology | **diagram** | 刷新到 6 服务 / entitlement 仅 asset / payment_db 去 refunds / order.fulfilled 去 course-sub / Discovery 标 P2 灰显 | 否 |
| 7 | F-07 事件名漂移 | **diagram + ddd_contract** | deployment_topology + context_map_v2 的 dotted 事件名统一 PascalCase；或在 ddd_contract 显式声明 NATS subject 命名规约 | 否 |
| 8 | F-08 Discovery 残留 | **L2**(backend_eng_spec §2 + api_spec §6) | 加「Discovery=P2，v0.2 首发不部署」标注(设计保留) | 否 |
| 9 | F-06 OrderFulfilled.kind | **L2**(design_doc + event_flow) | 明确出口 kind `{credits, file}` + 文档化 commerce 映射 | 否 |
| 10 | F-11 折扣归算位置 | **跨服务**(ddd_contract / 事件 schema) | 锁 `OrderFulfilled.credits` 生产者(建议 account 算) | 否 |
| 11 | F-13 202 只读契约 | **L2**(api_spec) | 补 entitlement→commerce by-asset 只读端点 | 否 |
| 12 | F-10 credentials 约束 | **L2**(migration_plan §1.3) | 加 `uq_credential_password` partial unique | 否 |
| 13 | F-12 ACL lint | **code**(CI) | 加 import-boundary lint(非文档层) | 否 |

> **回写纪律**：F-01 涉及 `wallets` / `reservations`（credits 记账相关 schema）。按 MEMORY 规则，**生产环境若已有数据，破坏性 contract step 须先冷 `pg_dump account_db` 再迁**；greenfield 直接建表无此约束（F-01 的列均为 expand 加可空/带默认列，向后兼容 `data_loss_risk=none`）。记忆系统/世界模型耦合数据同此冷备份纪律。

---

## 7. 诚实残留 (Honest Residuals · 禁伪)

1. **本审计是文档层 grounded code-walk**：所有 finding 带 file:line 取证，但「不变量真成立」仍待 codegen 落地（import-boundary lint + late-commit-after-release / δ 并发 / debit-once 实测）。本报告不假装代码已写。
2. **单 reviewer**：PR-AR-12 要求 ≥2 独立源（grounded + DS-fair）。本次为单 agent 通读全部 11 份 L1 + 9 份 L2 + 6 份 L3 的 grounded code-walk + 公允 rubric 自审；**未跑第二独立 DeepSeek-fair 源**（环境无该调用）。score 78.5 取自 grounded 单源，按公允 rubric 评分(不越审越严)；若需 doc-lock 级闭环，建议补一次独立 reviewer 复核(FM-AR-05)。
3. **L2 的 derived-contract 残留**：backend_eng_spec `sign_off="derived"`（非专家签署），本审计继承该残留——L2↔L3 漂移是 derived 链的固有风险，由 F-01~F-13 回写 + 契约测试(fail_on_drift)兜底。
4. **diagrams 层未全审**：本次重点审 L1/L2(ddd+eng_spec)/L3 三层文本 + deployment_topology + 2 张 event_flow；`diagrams/raw_source/*` 的 v1/v2 历史图、`ddd/diagrams/seq_*.mmd` 未逐张比对（多为 v1/v2 时序图，与本审计的 v0.2 收口关系不大，列为低优先残留）。
5. **score 边界诚实**：78.5 落在 CONDITIONAL_GO 区间下半（75-85），主要被 F-01(P0) + 4 项 L2 未回写(P1) 拉低；若仅看 L1↔L3（L3 已对齐），实际一致性远高（≈90），扣分几乎全在「L2 未回写 v0.2」这一债务。
```
