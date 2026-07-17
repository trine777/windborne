# Windborne 后端技术方案 · 全语料评审缺口清单 (REVIEW_GAPS)

> **归档状态**：67 项缺口已于 2026-06-11 闭环。本文件保留取证过程，当前漂移以 `docs/audits/architecture_consistency/` 和 `docs/OPEN_ISSUES.md` 为准。
>
> 产出: 2026-06-10 · 方法: 6 簇并行通读 → 11 个后端工程维度审查 → **每个候选缺口由独立怀疑者在全语料(130 文件)中对抗反驳核查**（80+ agent）。
> 评审标准: 「能否拿这套文档直接驱动后端实现/codegen」。
> 结果: 候选 69 → **确认 67**（🔴 blocker 15 / 🟠 major 48 / 🟡 minor 4），反驳为误报 2（见文末）。
> 状态标记: ✅ **全部 67 项已收口**（2026-06-11 终验，B1-B6 六批 + 三轮 must_fix/partial 修复）。
> 终验取证（逐项 file:line）见各批 workflow 记录；现行未决清单=docs/OPEN_ISSUES.md（唯一活台账）。
> 收口载体: FORGE_DOMAIN_RESOLUTION(B1) · event_wire_spec(B2) · SECURITY_DESIGN(B3) · payment_integration_spec(B4) · design_doc_delta_v4+OPEN_ISSUES(B5) · ops_and_deploy+config_reference(B6)。G-67=closed_deferred(微信 OAuth P1, S8)。

---

## 0. 修复批次索引（执行顺序）

| 批次 | 主题 | 缺口 |
|---|---|---|
| **B1** | 锻造域统一裁决（阶段模型/forge_db DDL/请求体/worker 回调/token 闸/重锻） | G-02, G-03, G-07, G-22, G-42, G-48, G-53, G-59 |
| **B2** | 事件接线层（OrderFulfilled 收口/subject 对照表/JetStream 拓扑/outbox relay/DLQ） | G-23, G-24, G-25, G-26, G-27, G-28, G-44, G-54, G-60, G-63 |
| **B3** | 认证安全（JWT/refresh/operator 鉴权/internal mTLS/CORS） | G-13, G-14, G-15, G-16, G-17, G-18 |
| **B4** | 支付与外部集成（CNY 尾数裁决/V免签出站/BTCPay/DeepSeek/微信OAuth/对账与死信） | G-19, G-20, G-21, G-34, G-41, G-46, G-47, G-49, G-50, G-51, G-52, G-67 |
| **B5** | 文档治理债（v0.1 文档标注/handoffs 清残留/ddd 层回写/台账重建/骨架裁决） | G-09, G-12, G-55, G-56, G-57, G-58, G-61, G-62, G-64 |
| **B6** | 运维·测试·业务补漏（部署/.env/备份/operator 契约/me 端点/nail_pack 制备/账号生命周期） | G-01, G-04, G-05, G-06, G-08, G-10, G-11, G-29, G-30, G-31, G-32, G-33, G-35, G-36, G-37, G-38, G-39, G-40, G-43, G-45, G-65, G-66 |

---

## 1. 各维度已覆盖良好的部分（无需补）

- **api契约**: 钱路端点已达可 codegen 级：api_spec.md + 各服务 L3 统一给出 method/path/auth/幂等键/tx 边界/错误码/请求响应表；错误体统一 {error:{code,message,detail}}；钱包六端点、下单/mark-paid、webhook 双轨（V免签参数+md5 公式+字面量 success、BTCPay raw-body HMAC）、payout、grant/下载 200/202/403 三态、JWT claims 最小形均字段级锁定。
- **数据模型**: v0.2 全部 6 库表均有字段级 up/down DDL（migration_plan 与各 L3 tech_design 双份且基本逐字一致）；金额精度（Money=numeric(38,8)、Credits=bigint fen）、uuid_v7 应用生成主键、text+CHECK 枚举、created/updated 默认值全站统一钉死；幂等唯一键地板（credit_ledger UNIQUE(account_id,ref_no)、amount_locks EXCLUDE held、payouts PK、entitlements UNIQUE、hot_wallet_ledger UNIQUE）齐备并有 §7.1 汇总；sweep 用 partial index 已建；跨库禁 FK 规则、expand/contract 分期、冷备份规约明确。审计标 P0 的 GAP-FFQ（wallets.free_forge_quota/reservations.kind）已在 6/10 版 migration_plan+api_spec 回写完成。
- **认证安全**: webhook 双轨验签达逐字公式级（V免签 md5 拼接式+字面量 success、BTCPay raw-bytes HMAC+定时比较），密钥仅 env 不入库不入日志；nonce 单次防重放有 ConsumeOnce SQL；下载签名 URL（ttl=10m、签名失败绝不降级裸链、AssetAccessIssued 审计）；owner-vs-buyer 双授权独立、X-Account-Id strip 防伪造、无 path-level account id、JWT claims 最小形与登录防枚举已锁定。
- **资金正确性**: 支付幂等与假通知防御达实现级：settle-once+重复webhook no-op、V免签md5/BTCPay HMAC raw-bytes验签先行、金额即键+δ尾数EXCLUDE约束、mismatch→quarantine禁静默settle（三层逐字一致，含Go参考代码/SQL/测试）。钱包两阶段reserve/commit/release含serializable单聚合tx、UNIQUE(account_id,ref_no)地板、ErrResNotHeld终态守卫、TTL sweep级联，T1-T9验收测试齐全。首免quota=1+失败不消耗+token闸在account-wallet L3已完整建模（多账号薅免费额为SYSTEM_DESIGN ④B.13显式接受的产品开放决策）。payout debit-once（confirm同tx+hot_wallet_ledger UNIQUE）状态机完整。
- **事件一致性**: outbox 表 DDL+同 tx 纪律六库一致；E1-E25 事件目录含生产者/消费者/幂等键；EventMetadata 与 causation/correlation 规则；消费端幂等 SQL 地板（UNIQUE/终态守卫）；forge.jobs 队列全配置；主 saga 补偿（TTL sweep 级联/quarantine/payout debit-once）；事件版本化治理策略。
- **可观测运维**: 结构化日志(必含字段+9条PII红线)、per-endpoint+业务指标清单、w3c trace与采样率、告警规则(quarantine/V免签心跳/outbox积压/payout失败均带PromQL+severity+runbook路径)、3条SLO、9个runbook名录、canary/回滚参数、CI门、破坏性迁移前冷备规则——L2/L3三层互相印证，达字段/PromQL级。
- **测试验收**: 测试策略三层齐备且少见地扎实：每端点契约测试(fail_on_drift)+headline集成场景+DDD不变量/saga断言+L3各服务测试表（断言到指标级）；资金路径用例（late-commit、双投递、δ并发、debit-once、quarantine、首免复原）完整；验收矩阵具体到数值（¥600→75000）；canary/回滚/CI闸/迁移可逆测试明确。
- **失败降级**: 钱路部分失败恢复体系完整：settle-once+幂等重投+quarantine 禁静默、TTL 级联(intent→order→slot；reservation→CreditsReleased{ttl_sweep}→杀 forge 死态)、ErrResNotHeld 终态守卫、commit 应答 4 类处置矩阵、forge_commit_intents+reconcile-sweeper 危险窗口补偿；forge 五层失败矩阵(L0 退避 2-3 次/重锻≤3/token 闸/escalate/checkpoint 续跑)+forge.jobs WorkQueue AckWait=90s/MaxDeliver=5/DLQ；DeepSeek 多 key relay 429 换 key/5xx 退避/全池耗尽 escalate；gateway /me/* 片级降级、对象存储不可达 503 不降级直链；V免签 monitor 单点心跳 page 级告警+8 条告警/runbook 清单成体系。
- **外部集成**: V免签 notify 验签（md5 拼接公式逐字、返回字面量 success、金额带小数、重投语义）、BTCPay webhook 验签（raw-bytes HMAC、定时比较、只认 InvoiceSettled、metadata.orderId 关联）、TRON 代付端口（Sign/Submit/GetConfirmations/Rebroadcast + 确认前不 debit）、汇率（固定 1:6 常量、无预言机、δ 报价公式与例算）、token→credit（明确为 flat 500 fen-credit 无按量换算）均达可实现级；mismatch→quarantine 财务红线配齐测试断言与告警。
- **codegen就绪**: 权威链有声明（_CONSISTENCY_AUDIT authority_order「L1 v0.2>L2>L3」、context_map 自任跨服务事实源、MICROSERVICE_BACKEND_SCOPE 自任实现入口）；hexagonal 四层布局+cmd/&lt;svc&gt;+monorepo 已定；api_spec 每端点 auth/tx/幂等/错误码、migration_plan SQL 级 up/down、事件目录含幂等键、验收矩阵/实现顺序齐备；钱路（两阶段钱包/验签/UNIQUE 幂等地板，含首免三端点）在 eng_spec+L3 已字段级一致，可直接生成。
- **跨文档一致性**: 钱路核心概念已跨层逐字一致并经抽查证实：订单状态机 placed→paid→fulfilled/expired、payment_intents 五态 CHECK、幂等地板(UNIQUE(account_id,ref_no)/uq_intent_order/uq_entitlement_grant)、ErrResNotHeld 终态守卫、USDT 1:6+δ 在 MBS/api_spec/migration_plan/L3 四处一致。审计 F-01(eng_spec 侧)/F-02/F-03/F-04/F-05/F-08/F-10 已在 6/10 doc-sync 批次实际回写。

---

## 2. 确认缺口（67）


### api契约

#### - [x] G-01 · 🔴 blocker · gateway /me/* BFF 依赖的下游读端点（约 8 个）在任何服务的 API 表里都不存在

**缺什么**: gateway 是无库无状态 BFF，/me/dashboard、/me/wallet/ledger、/me/skills(+/:id)、/me/forge-jobs(列表)、/me/orders(列表)、/me/library、/me/downloads、/me/profile 全部要靠『一跳 REST 投影下游』实现，但下游各服务实际只定义了单条读：account 只有 GET /v1/wallet/balance（无 ledger 分页读、无 profile/identities 读）；commerce 只有 GET /v1/orders/:order_no（无按 account 列表）；nailforge 只有 GET /v1/forge/:id 和 /internal/skills/:id/artifact-url（无 skills/forge_jobs 列表与 skill detail 端点）；entitlement 只有 check/download/grant（无 entitlements 列表、无 AssetAccessIssued 审计读）。api_spec §7.1 的 Composed-from 列写的是 DB 表名（如 account `credit_ledger` (paged)）而非端点。codegen gateway 的每个 /me/* handler 都得现场发明下游路径、查询参数和响应体，等于半个 BFF 无法生成。

**取证**: api_spec.md §7.1（Composed from 列只写表名）；services/gateway/tech_design.md §2.1/§5.2（『一跳 REST → 投影』但未给下游端点）；account-wallet/tech_design.md §2.1-2.3（端点表止于 balance，无 ledger/profile 读）；commerce/tech_design.md §2（仅 :order_no 单读，明示无 list 端点）；nailforge/tech_design.md §2.1/§2.2（§2.2 写『forge 读模型(skills/forge_jobs WHERE account_id=self)』但 API 表无对应端点）；entitlement/tech_design.md §2（仅 check/download/grant）；backend_eng_spec.md §3 仅说 workbench_bff 'Consumes the downstream read models'。

<details><summary>对抗核查记录（confidence=high）</summary>

尽力反驳后确认缺口属实。逐项核查结果：(1) /Users/trine/windborne/docs/eng_spec/api_spec.md §7.1（L197-211）Composed-from 列只有 /me/wallet 给了真端点（account GET /v1/wallet/balance），其余全是 DB 表/查询描述（account `credit_ledger` (paged)、forge `skills WHERE account_id=self`、commerce `orders WHERE account_id=self` (paged)、entitlement `AssetAccessIssued` audit (paged)、account profile + identities），无路径/分页参数/下游响应体。(2) gateway 自身无库（services/gateway/tech_design.md envelope `db: none` + §3「无自有 DB」），§5.2 明说「一跳 REST → 投影」，故这些读必须是下游 REST 端点——但下游各服务 API 表均无：account-wallet/tech_design.md §2.1-2.3（L192-220）唯一读是 GET /v1/wallet/balance，无 ledger 分页读、无 profile/identities GET；commerce/tech_design.md §2（L186-201）仅 GET /v1/orders/:order_no，L193 明示「无 list 端点」；nailforge/tech_design.md §2.1（L166-170）无 skills 列表/detail、无 forge-jobs 列表，且 §2.2（L186-193）自相矛盾——声称 /me/skills 等「代理到 §2.1 端点」但 §2.1 根本没有对应读端点；entitlement/tech_design.md §2（L154-156）仅 check/grant/download，无 entitlements 列表（/me/library）、无 asset_access_log 读（/me/downloads）。(3) MICROSERVICE_BACKEND_SCOPE.md §3.2-3.6 各服务 Required APIs 表同样止于单条读。(4) 修复记录均未覆盖：_CONSISTENCY_AUDIT.md F-01~F-13 不含此项（A6 API 端点维度只提 F-01/F-03/F-13）；MISSING_INTERACTIONS(+v2) 只管事件/saga 缺口；ddd delta_v2/v3 + handoffs_delta_v3 + ddd_contract_delta_v3.yaml 无任何下游读端点定义；repositories/*.yaml 仅 repository_wallet.yaml 有 FindByAccountId（聚合加载），无任何 list/分页查询端口。最接近的反例只有两处，均够不上「可照着实现」：① L1 ENGINEERING_LOGIC.md:49-50 一句话提了 GET /v1/skills 和 GET /v1/skills/:id（仅 2/8 个端点、无参数无响应体，且 L2/L3 反而把它们丢了）；② be_spec_contract.yaml:26 scope_grants 里有 `add_workbench_read_endpoint`——这是允许将来补加此类端点的治理授权项，恰恰旁证作者知道工作台读端点尚待补加。现状说明：缺的不是数据层也不是对前端的 DTO——migration_plan 已为这些读建好专用索引（ix_ledger_account_created 注释即 "/me/wallet/ledger paging"、ix_orders_account_created、ix_entitlements_lib、ix_forge_jobs_account、ix_skills_owner、asset_access_log "powers /me/downloads"），api_spec §7.1 也定义了 gateway→前端的响应形状；缺的正是 gateway→下游这一跳的 REST 契约（路径、cursor/分页参数、下游响应体）。八个 /me/* 读中仅 /me/wallet、/me/orders/:order_no、/me/forge-jobs/:id 三条可复用既有单读端点，其余（ledger、skills 列表+detail、forge-jobs 列表、orders 列表、library、downloads、profile，以及 dashboard 的 recent_jobs/recent_orders/library_count 片）codegen 时需现场发明，评审者所述成立。

</details>

#### - [x] G-02 · 🔴 blocker · /v1/forge 请求体两套并存且 spec 形态 TBD；clarify/SSE/abandon 三端点未并入权威 API 表

**缺什么**: 主营收端点的请求体在簇内分裂：api_spec §5 与 MICROSERVICE_BACKEND_SCOPE §3.6 为 {intent_brief, materials_ref?}，nailforge L3 §2.1 为 {spec} 且 spec schema 明确 TBD（§9 产品 4 项未拍板，『未拍板前不写死实现』）。多轮澄清通道（wind interrupt 的硬依赖）的对外契约只存在于 SYSTEM_DESIGN ④A.2：POST /v1/forge/:id/clarify {clarify_turn_id, answer}、GET /v1/forge/:id/stream（SSE 事件枚举+Last-Event-ID）、POST /v1/forge/:id/abandon、GET /v1/forge/:id 扩展 pending_clarify 字段——但 SYSTEM_DESIGN 自标这是『补 gateway 路由表 + nailforge API 表整块缺口』且回写『待批准并入下批 doc-sync』；api_spec §5、nailforge §2.1、gateway 路由表均无这三端点；MICROSERVICE_BACKEND_SCOPE §3.6 又把 stream/clarify 标 optional/MVP 可禁用。intent_brief 校验（INTENT_TOO_LONG 阈值）也无数值。codegen 前必须先裁决 body 形态与澄清通道是否首发。

**取证**: api_spec.md §5 行141（{intent_brief, materials_ref?}）；nailforge/tech_design.md 行166（{spec}）+ §9.1 四 TBD；SYSTEM_DESIGN.md 行44-50（三端点完整契约+D5 八态）、行269（『[阻塞] enqueue 载荷 + /v1/forge body 回写…待批准』）；MICROSERVICE_BACKEND_SCOPE.md 行239-241（stream/clarify Optional）；gateway/tech_design.md §1.4/§2.3 路由表无 clarify/stream/abandon。

<details><summary>对抗核查记录（confidence=high）</summary>

全语料反驳失败，缺口属实。逐项核查：(1) body 分裂确认——/Users/trine/windborne/docs/eng_spec/api_spec.md §5 行141 与 MICROSERVICE_BACKEND_SCOPE.md §3.6 行237、§4.2 行330-336（enqueue 消息体）均为 {intent_brief, materials_ref?}；而 services/nailforge/tech_design.md §2.1 行166 为 {spec}，且 §9① 明文「spec schema / /v1/forge 请求体 = 待拍板 TBD，未拍板前不写死实现」（行100/207/513-515）。关键反证搜索落空：SYSTEM_DESIGN.md ④A 第2条（行269）自标 [阻塞]「nailforge §2 body {spec}→{intent_brief,...}、specHash→briefHash，是否批准并入下批 doc-sync」——即回写仍处待批准状态，nailforge L3 文件确实未改。(2) 三端点确认未入权威表——全仓 grep clarify/abandon/Last-Event-ID/pending_clarify 仅命中 SYSTEM_DESIGN.md（行44-50 完整契约 + D5）、MICROSERVICE_BACKEND_SCOPE.md（行239-241 仅一行用途且 stream/clarify 标 Optional/MVP 可禁用，无 body/错误码 schema）、forge_runtime/FORGE_RUNTIME.md（行251 仅机制叙述提到 POST /v1/forge/:id/clarify，行254/723 超时与 abandon 策略自标 TBD）。api_spec.md §5、nailforge tech_design §2.1、gateway tech_design §1.4 行133 与命令路由表行190-192 均无这三端点；gateway tech_design 行241/416 甚至写明「SSE v0.2 不做、gateway 不接 NATS」，与 SYSTEM_DESIGN 要求 gateway 做 streaming 反代直接矛盾。(3) 修复记录搜索落空——ddd 的 delta_v2/v3、ddd_contract_delta(_v3).yaml、be_spec_contract.yaml（forge 命中全是 artifact family 名）、MISSING_INTERACTIONS(_v2).md、services/_CONSISTENCY_AUDIT.md（F-01~F-13 清单不含此项）均无该裁决的落地记录。(4) INTENT_TOO_LONG 仅在 SYSTEM_DESIGN 行57 出现一次，无数值阈值（行290 常量清单也不含 intent_brief 长度上限）。现状说明：SYSTEM_DESIGN ④A.2 的三端点契约本身写得相当细（端点/body/错误码/SSE 事件枚举/Last-Event-ID/D5 八态），接近可实现粒度，但它被文档自身定性为「补整块缺口、待批准并入 doc-sync」的悬置提案，与四份权威 API 表互相矛盾（含 SCOPE 把 clarify 标 optional vs SYSTEM_DESIGN 主链⑤⑥把多轮澄清当核心流程的首发范围冲突），codegen 无法确定以哪份为准——缺口成立，需先拍板 body 形态与澄清通道首发与否并执行 doc-sync。

</details>

#### - [x] G-03 · 🔴 blocker · forge-worker↔控制面 3 个 internal 回调端点只有名字没有 schema

**缺什么**: 执行面回吐进度与计费的通道是整条锻造流水线的接线骨架：POST /internal/forge/:id/phase、POST /internal/forge/:id/billing、GET /internal/forge/:id/billing-state。FORGE_RUNTIME §6.2 只给伪文本 {phase, node, forge_state_summary} 和 {action: reserve|commit|release, ...}（字面省略号）；MICROSERVICE_BACKEND_SCOPE §3.6 只列一行用途；nailforge L3 的 API 端点表（§2.1）完全没有这三个端点。请求字段全集、响应体、错误码、幂等键（重入续跑时 phase 重投如何去重）、billing-state 的返回枚举均未定义。SYSTEM_DESIGN 自己把『2 internal 端点 schema』列为土域 W1-W4 回写欠账（不回写则 codegen 缺件）。没有这组契约，Python worker 与 Go 控制面两侧的 handler/client 都无法生成。

**取证**: forge_runtime/FORGE_RUNTIME.md 行563-568（伪文本含『...』占位）；MICROSERVICE_BACKEND_SCOPE.md 行243-245（仅一行 purpose）；nailforge/tech_design.md §2.1 端点表（行160-170，无 phase/billing 端点）；SYSTEM_DESIGN.md ④A 土域 W1-W4 回写清单。

<details><summary>对抗核查记录（confidence=high）</summary>

穷尽搜索后未找到实现级覆盖，缺口属实。全语料中提及这三个端点的只有 3 个文件：MICROSERVICE_BACKEND_SCOPE.md 行245-247（每端点仅一行 purpose）、FORGE_RUNTIME.md 行563-568（伪文本，billing 载荷字面 '...' 省略号）、SYSTEM_DESIGN.md 行106-107/219。决定性反证检验：docs/eng_spec/api_spec.md 是语料中唯一实现级 API 契约源，对所有其他 internal 端点（/v1/wallet/reserve 等六端点、/internal/intents、/internal/entitlements/grant、/internal/skills/:id/artifact-url）都有完整 Method/Auth/幂等/tx/错误码/Req→Resp 表，但 grep 'phase|billing' 在该文件零命中——三个 forge 回调端点整体缺席；be_spec_contract.yaml、nailforge/tech_design.md §2.1 端点表（确认只有 5 个端点+1 个 internal artifact-url，无 phase/billing）、ddd 三版 delta、_CONSISTENCY_AUDIT.md、MISSING_INTERACTIONS(_v2).md 均无覆盖。需修正评审者的一处低估：SYSTEM_DESIGN.md 行106-107 已给出 phase 回吐字段全集草案 {phase, node, phase_seq, terminal, forge_state_summary, skill_payload?, fail_reason?}+终态去重/乱序丢弃策略，billing 幂等键公式 forge_id:action:attempt_group，billing-state 的 REC-3 回查语义——比'只有名字'多，但仍无响应体、无错误码、无 billing 请求字段全集、无 billing-state 返回枚举，达不到'可照着实现/可 codegen'程度。且 SYSTEM_DESIGN.md 行130/271 自己将'两 internal 端点 wire schema'列为土域 W1-W4 [阻塞] 级 doc 回写欠账，明言是 codegen 硬前置——文档自证此契约尚未落盘。

</details>

#### - [x] G-04 · 🟠 major · POST /v1/orders 缺支付通道(provider)字段——下单链路无法选择微信/USDT

**缺什么**: canonical 请求体是 {product_id}（api_spec §2、commerce L3 §2 一致），但 commerce 下单后必须同步调 payment POST /internal/intents{order_no, expected_amount, provider}，且 commerce L3 明言传给 payment 的是『CNY 面额 + provider 选择』——provider（wechat_vmq vs usdt_btcpay）决定返回的 pay_info 是微信收款单还是 USDT expected+δ+二维码，只能来自用户在下单时的选择，但公开 API 没有这个字段。README 数据流写的是 {product, provider}，与 api_spec 漂移。codegen 下单 handler 时必须现场拍板：body 加 provider 字段（含校验枚举）还是其他机制，并同步影响前端契约。

**取证**: api_spec.md 行80（{product_id}）；commerce/tech_design.md 行187（同）、行191/345/348（/internal/intents 需 provider，『expected_amount 传…CNY 面额 + provider 选择』）；README.md 行37（{product, provider}）。三处查毕，无任何文档说明 provider 从何而来。

<details><summary>对抗核查记录（confidence=high）</summary>

反驳失败，缺口属实。全语料核查后：(1) 实现级契约一律缺 provider——api_spec.md:80 与 commerce/tech_design.md:187(endpoint表)、:391(flowchart)、commerce 自己的 seq_fulfilment_saga.mmd:34 的 POST /v1/orders body 均为 {product_id}；gateway/tech_design.md:188 路由表亦无 body 补充。(2) 下游必需——payment_intents.provider 是 NOT NULL CHECK IN ('wechat_vmq','usdt_btcpay')（migration_plan.md:216、payment/tech_design.md:353），commerce L3 :191/:345/:348 明言同步传 'CNY 面额 + provider 选择'。(3) 无替代来源——orders 表 DDL（commerce L3 §3.2、migration_plan §2.2）无 provider 列，通道选择无处持久化；无任何文档定义默认值或推导规则；products.currency 不是代理（commerce L3 §348：订单一律 CNY 面额，USDT 换算在 payment 内部）；README 称'前端按客群分流'恰证明是用户下单时选择。现状说明：provider 在下单请求中确有 5 处出现——README.md:37 {product,provider}、ENGINEERING_LOGIC.md:130 createOrder(credits_pack,provider)、ddd/diagrams/event_flow.mmd:23、trade_flow.mmd:73、diagrams/db_interaction_recharge.mmd:32、services/entitlement/diagrams/seq_asset_purchase.mmd:30——但全是一行速写/图注，无字段名定稿（README 还写 product 而非 product_id）、无枚举校验、无错误码、无持久化设计，且与 canonical api_spec/commerce L3 直接矛盾（连 commerce 与 entitlement 两张 L3 图都互相打架），属'只有图没有字段'不算覆盖。另外 services/_CONSISTENCY_AUDIT.md 的 F-01~F-13 漂移清单未收录此条且结论'L1↔L3 高度一致'，是审计漏网；codegen 下单 handler 时确需现场拍板 body 加 provider（含枚举校验）并同步前端契约。

</details>

#### - [x] G-05 · 🟠 major · entitlement 202 竞态判定依赖的 GET /internal/orders/by-asset 无契约（审计 F-13/T-5 自认）

**缺什么**: buyer 下载 202-vs-403 消歧需要 entitlement 同步读 commerce『该 (account_id, asset_ref) 是否有已支付 file Order』。该端点在 MICROSERVICE_BACKEND_SCOPE §3.3 被列为 Required API（GET /internal/orders/by-asset, 'Entitlement 202 race disambiguation'）但零 schema；commerce L3 的端点表（4 个端点）完全没有它；entitlement L3 自标 T-5 partial：『需与 commerce 约定一个 GET /internal/orders/by-asset?account_id&asset_ref 之类只读端点』。查询参数、响应字段（paid 布尔? order 状态? kind 过滤?）、错误码均未定。不补上，entitlement 下载 handler 的 202 分支只能写桩。

**取证**: MICROSERVICE_BACKEND_SCOPE.md 行152（仅名字+一行用途）；commerce/tech_design.md §2 端点表（行186-189，无此端点，§9 也未提）；entitlement/tech_design.md 行74、行170、行454（T-5 明示契约未约定）；services/_CONSISTENCY_AUDIT.md F-13。

<details><summary>对抗核查记录（confidence=high）</summary>

全语料 grep（by-asset/by_asset/orderState/internal\/orders/202/paid file Order 等）+ 精读所有命中文件，确认 GET /internal/orders/by-asset 无任何实现级契约。仅有碎片：MICROSERVICE_BACKEND_SCOPE.md:152 一行名字+用途；entitlement/tech_design.md:454 T-5 自标 partial（「需与 commerce 约定…之类只读端点」，措辞即未定）；SYSTEM_DESIGN.md:293 仅降级策略（不可达→503）。提供方 commerce/tech_design.md §2 端点表（行186-189）无此端点，且 §5.3（行356-359）明确「下载 race…非 commerce 职责」，连入站读取边都未登记；api_spec.md §3 订单端点只有 place/get/mark-paid（行80-82）；be_spec_contract.yaml、backend_eng_spec.md、ddd_contract_delta_v3.yaml（行91仅行为 rule）、repositories/*.yaml、gateway L3、两张 mermaid 图均无 schema。ADR-013 行38自认「exact read-model source 未定」（confidence 0.80）；MISSING_INTERACTIONS_v2 的 GAP-X RESOLVED 只覆盖 202 语义不覆盖端点契约；_CONSISTENCY_AUDIT.md F-13 + 回写清单第11项状态「否」证明语料自身承认未回填。响应字段、错误码、鉴权、kind 过滤全缺，codegen 无法生成 commerce handler 与 entitlement client，202 分支只能写桩。缺口属实。

</details>

#### - [x] G-06 · 🟠 major · 线协议级约定不全：错误码→HTTP 状态映射只有 payment 一家给齐，分页请求参数全站缺失

**缺什么**: 全站错误体形状统一、每端点有错误码清单，但码→HTTP 状态的完整映射只有 payment L3 §5.4 一张表；其余服务大量错误码无状态码锚定：ErrUnknownRes、ErrResNotHeld（404? 409?）、NonceReplay/NonceExpired、AuthFailed、AccountSuspended、ProductDelisted、SkillNotForged、ErrNoFreeQuota 等需 codegen 自行猜；且已出现漂移——wallet reserve 不足 account-wallet 写 402，nailforge 同一调用写『409/402』。分页：/me/wallet/ledger、/me/forge-jobs、/me/orders、/me/downloads 响应里有 cursor 字段，但请求侧 cursor/limit 参数名、默认页大小、排序方向、cursor 编码在 api_spec、gateway L3、backend_eng_spec 全部缺失（下游对应的列表端点本身也缺，见缺口1）。HTTP API 的版本演进策略也仅有 /v1 前缀，无升版/兼容规则（事件 schema 有版本化治理，HTTP 无）。

**取证**: payment/tech_design.md §5.4（唯一完整 code→HTTP 表）；account-wallet/tech_design.md 行489/555（ErrInsufficient 402）vs nailforge/tech_design.md 行107/140（『409/402』『402/409』）；api_spec.md §0（错误体形状有、无全局状态码表）、§7.1（cursor 仅出现在响应）；grep cursor/limit/page_size 于 MICROSERVICE_BACKEND_SCOPE.md、gateway/tech_design.md、backend_eng_spec.md 均无请求参数定义。

**部分缓解/反例**: /Users/trine/windborne/docs/services/entitlement/tech_design.md §2.3（行172-180，完整 code→HTTP 表）

<details><summary>对抗核查记录（confidence=high）</summary>

缺口属实，仅一处措辞需修正：完整的码→HTTP 表其实有两张而非一张——payment §5.4 之外，entitlement/tech_design.md §2.3 也给齐了本域 5 个码（AssetNotEntitled 403/DownloadPending 202/ErrNotFound 404/ValidationError 400/ObjectStoreUnavailable 503）。但这只覆盖 entitlement 域，无法反驳缺口主体：(1) ErrUnknownRes/ErrResNotHeld（api_spec.md:60-63、account-wallet:209-220）全语料无任何 HTTP 状态；ErrNoFreeQuota（api_spec:141 紧邻 ErrInsufficient(402) 却自己无码）、ProductDelisted（commerce:469）、SkillNotForged（nailforge:478）、NonceExpired 均无锚定；NonceReplay 的 401 只在 account-wallet:552 测试用例表、AuthFailed 的 401 只在 gateway:253 JWT 验证一处，均非契约级。backend_eng_spec §4 的 error_codes 列除 ErrInsufficient(402) 外全无状态码，be_spec_contract.yaml 不含映射。(2) 402/409 漂移确认且比声称的更糟：nailforge:107「409/402」、:140「402/409」不仅与 account-wallet:489/555 和 api_spec:141 的 402 冲突，还与 nailforge 自身 :166/:178/:375/:412/:480 的 402 内部矛盾；_CONSISTENCY_AUDIT.md 与 MISSING_INTERACTIONS*/v2 均未登记、无修复记录。(3) 分页反驳完全失败：grep ?limit/?cursor/page_size/per_page/offset/查询参数/默认页 全语料零命中，cursor 仅在响应形状出现（api_spec:201/204/206/209，gateway:157/160/162/165）；唯一排序线索是 DB 索引注释 created_at DESC（account-wallet:314、commerce:249），属索引设计非 API 契约。(4) HTTP 版本演进确实只有 /v1 前缀；语料中所有版本/兼容规则都是 DB expand-contract（migration_plan:499）或事件 schema_version，HTTP 层无升版规则。codegen 对 wallet 内部端点、auth 端点、commerce/nailforge 大部分错误码及全部列表端点的请求侧分页参数确需自行发明。

</details>


### 数据模型

#### - [x] G-07 · 🔴 blocker · forge_db 已裁决的增量（forge_commit_intents 表、forge_jobs.queued_at、skills.doc_status/bundle_state）无任何 DDL

**缺什么**: SYSTEM_DESIGN 把 engrave 危险窗口补偿钉死在 forge_commit_intents 先行意图表 + reconcile-sweeper（扫 skills_landed=false AND age>grace, FOR UPDATE SKIP LOCKED），并自标 W1–W4 为「codegen 硬前置、先回写再 codegen」；MICROSERVICE_BACKEND_SCOPE §3.6 也把 forge_commit_intents 列为 nailforge 自有表。但该表在全仓库没有一行 CREATE TABLE（列集、唯一键、与 forge_jobs/skills 的关联全靠散文推断）；forge_jobs.queued_at 列、水域要求「落 skills 行」的 doc_status/bundle_state 列同样缺失。不补 DDL 则扣费-落产物原子性（S1 SLO 100%）的核心机制无法实现，nailforge 持久层 codegen 直接缺件。

**取证**: migration_plan.md §6（6/10 最新版）仅 forge_jobs/forge_steps/skills/outbox；services/nailforge/tech_design.md §3.1-3.5 多了 idempotency_keys 仍无 forge_commit_intents/queued_at；skills DDL（两处）均无 doc_status/bundle_state；MICROSERVICE_BACKEND_SCOPE.md:229 仅表名；SYSTEM_DESIGN.md:130/136/149/271 自认未回写；repositories/ 下无对应契约。

<details><summary>对抗核查记录（confidence=high）</summary>

缺口属实。全仓库 grep 证实：(1) forge_commit_intents 仅出现于 SYSTEM_DESIGN.md 散文（130/136/149/155/271 行）和 MICROSERVICE_BACKEND_SCOPE.md:229 的裸表名清单，无任何 CREATE TABLE/列集/唯一键/关联定义；(2) 两处权威 forge_db DDL——migration_plan.md §6.1-6.3 与 services/nailforge/tech_design.md §3.1-3.5——的 forge_jobs 均无 queued_at 列，且 status CHECK 枚举无 queued 态；skills 均无 doc_status/bundle_state 列；(3) commit_intent/skills_landed/SKIP LOCKED/reconcile-sweeper 在 ddd delta_v2/v3、ADR-001~013、be_spec_contract.yaml、MISSING_INTERACTIONS*、_CONSISTENCY_AUDIT.md、repositories/*.yaml、platform/ 全部零命中（repository_forgejob.yaml 也无相关字段，无 commit-intent 契约文件）；(4) 唯一疑似反例 forge_runtime/agent_water.md 的 doc_status 是 runtime 内存对象 ForgeState.deliverable 的字段（§313/315），并非 SYSTEM_DESIGN.md:165 要求的「落 skills 行」DB 列，不构成实现级覆盖；(5) SYSTEM_DESIGN.md:271 自标「[阻塞] W1–W4 doc 回写」为 codegen 硬前置，语料中无任何文件完成该回写。现状：机制行为（先行意图先单独提交、30s 扫 skills_landed=false AND age>grace、FOR UPDATE SKIP LOCKED）只存在于 SYSTEM_DESIGN.md 一处散文，达不到「可照着 codegen 持久层」的程度。

</details>

#### - [x] G-08 · 🟠 major · account_db 缺 idempotency_keys 表，与 backend_eng_spec 声明的幂等存储对不上

**缺什么**: backend_eng_spec §4.1 规定 login_wechat（store_table=idempotency_keys, 10m 窗）和 link_identity（idempotency_keys, 24h）都在 account 服务用 idempotency_keys 去重，但 account_db 在 migration_plan 和 account-wallet L3 两份表清单里都没有这张表。migration_plan §2.3 只说『repeated per write service』，显式实例仅 commerce_db/payment_db（forge_db 的仅存在于 L3 tech_design，migration_plan §6 也没提）。按文档实现 account 服务时幂等中间件无落点，必须现场补表。

**取证**: backend_eng_spec.md:134-135 指明 store_table=idempotency_keys；migration_plan.md §1 头部表清单（accounts/identities/credentials/wallets/credit_ledger/reservations/nonces/outbox）及 §1.1-1.8 全读无此表；services/account-wallet/tech_design.md §3.1-3.9（自称逐字对齐 §1.1-1.8）同样没有；migration_plan §6 尾注只补 outbox 不补 idempotency_keys。

<details><summary>对抗核查记录（confidence=high）</summary>

缺口属实，且有三重独立证据：(1) migration_plan.md §1 头部 account_db 表清单（accounts/identities/credentials/wallets/credit_ledger/reservations/nonces/outbox）及 §1.1-1.8 全部 DDL 均无 idempotency_keys；该文档对 payment_db 有显式尾注"idempotency_keys (§2.3 shape) also exist in payment_db"（line 288-289），对 account_db 却无任何对应实例化，按文档自身惯例沉默即"无"。(2) MICROSERVICE_BACKEND_SCOPE.md §3.2 Account 的 Owns 清单同样无此表，而 Commerce/Payment/Nailforge 的 Owns 都显式列出（lines 137/171/230）。(3) services/account-wallet/tech_design.md（自称逐字对齐 migration_plan §1）§2.1 端点表对 login/wechat 只写 `provider:code`、link_identity 只写 `header:Idempotency-Key(24h)`，均无 store_table；§3.1-3.9 无建表、§3.9 幂等汇总无此行、§8 ALN/§9 GAP 清单也未把它登记为已知缺口。同级 L3 反衬更强：commerce §3.3、payment §3.5、nailforge §3.4 都有完整 up/down DDL，entitlement §3 则显式写"无 idempotency_keys 表"并给替代地板——语料惯例是每服务显式决策，account 的沉默不能读作默认有。gateway/tech_design.md:178 还写明 link_identity 去重"落在下游 idempotency_keys 表"，依赖 account 有此表，进一步坐实缺口。修复记录搜索全空：MISSING_INTERACTIONS(.md/_v2)、_CONSISTENCY_AUDIT.md、design_doc_delta_v2/v3、ddd_contract*+delta 对 idempotency_keys 零命中；ADR-008 只覆盖 ledger/reservation/payout 业务键幂等，甚至在 alternatives 中拒绝过"dedup table with TTL"方案，不构成依据。最接近的反例全是泛化一句话——migration_plan §2.3 标题"repeated per write service"、§7.1"per write svc"、eng_spec/handoffs.md:46"table per write service"、api_spec.md:26"per-service table"——没有任何一处把 account_db 点名实例化，login_wechat 的 10m 窗口（区别于模板默认 24h）也无任何落地参数。现状说明：通用 DDL 模板确实存在（migration_plan §2.3 + commerce L3 §3.3 可直接照抄），所以修复成本极低（account_db migration 补一张 §2.3 形状的表 + L3 §3 补节 + 标注 login_wechat 10m 窗口），但按文档现状照做实现 account 服务时幂等中间件确实无落点，评审者判断成立。

</details>

#### - [x] G-09 · 🟠 major · repositories/*.yaml 与 v0.2 表集双向错位：有端口无表、有表无端口、有索引无查询方法

**缺什么**: 三类错位：(a) repository_ports_v3.yaml 的 RefundRepository 给了完整聚合契约（unique(refund_no) 状态机），但 migration_plan §3.4 明确『Refunds are v0.2-descoped』不建表，而 eng_spec/handoffs.md 又向下游交接 refunds PK 地板——三方矛盾需先裁决；(b) products、recommendations/ranked_items、buyer_intents 有 DDL 但无任何仓储端口（无 repository_product.yaml；Discovery 三聚合只有 skillindex 一个仓储），commerce 的 Product 持久化端口 codegen 缺件；(c) DDL 专门为后台任务建了 ix_reservations_sweep/ix_intents_sweep/ix_payouts_state 等 partial index，但所有 yaml 只有 FindById/FindByXxxNo 单键方法，无 ListExpiredHeld/ListByState 类扫描签名，TTL sweep 与 payout poller 无法按契约写。另 repository_entitlement.yaml 的 FindActive 注释仍是 course/subscription 语义（pre-v0.2）。

**取证**: 逐个读完 repositories/ 全部 10 个 yaml：wallet/account/order/paymentintent/entitlement/forgejob/payout/asset/skillindex/ports_v3，方法集均无扫描查询；migration_plan.md:288『Refunds are v0.2-descoped』vs repository_ports_v3.yaml RefundRepository 段 vs eng_spec/handoffs.md db_floors；migration_plan §2.1/§5.2/§5.3 有表无端口。

**部分缓解/反例**: /Users/trine/windborne/docs/services/_CONSISTENCY_AUDIT.md (F-03/F-04); /Users/trine/windborne/docs/ddd/handoffs/handoffs_delta.md:75-77; /Users/trine/windborne/docs/eng_spec/migration_plan.md:331-334

<details><summary>对抗核查记录（confidence=high）</summary>

逐子点核查后：(a) Refund「三方矛盾需先裁决」被反驳——裁决已存在：_CONSISTENCY_AUDIT.md F-03（表行43 + 回写清单#4 行136）明确裁定 L1 v0.2 权威、退款移出系统、L3 payment 已删（services/payment/tech_design.md:347 显式「无 /v1/refund（v0.2 去 Refund，见 §0.3）」），repository_ports_v3.yaml 的 RefundRepository 与 eng_spec/handoffs.md:45「refunds PK」属审计已定性的「L2 时序产物未回写」，codegen 应照 L3 不建——但审计引证未点名这两个文件，descope 标注尚未回写，属已裁决未执行的文档债而非待裁决矛盾。(b) recommendations/buyer_intents 部分被反驳——ddd/handoffs/handoffs_delta.md:76-77 已给出 RecommendationRepository 和 BuyerIntentRepository 完整 Go 接口签名（评审者只读了 repositories/*.yaml 漏看），且 migration_plan §5（行331-334）明确「v0.2 does not create or migrate discovery_db」P2 后置，不在首发 codegen 范围；但 products 缺口属实：全语料（docs+platform）无任何 ProductRepository——design_doc §4 行91 明确 Commerce 含 Product 聚合且 repository style=collection_oriented，v0.2 活跃端点 GET /v1/products/:id（公开读）与 POST /v1/orders 的 place(product,...) 都需加载 Product，而 ddd/handoffs/handoffs.md:76-82 的 6 个端口签名、repositories/ 10 个 yaml、commerce/tech_design.md（无任何 Go 端口代码）均无 Product 持久化端口，seed 只覆盖写入不覆盖读取，确为 codegen 缺件。(c) 扫描方法缺失属实：grep 全部端口契约（repositories/*.yaml、handoffs 三份的 repository_interface_signature、design_doc §7 Go 代码、payment/tech_design.md:319-328 的 Go interface）均只有 FindById/FindByXxxNo/Save/NextId，唯一例外是 SkillIndexRepository.ListActiveCandidates（P2 后置服务）；而 L3 明确要求三个扫描型 worker（payment/tech_design.md:640-644 intent TTL sweep 扫 ix_intents_sweep『state IN (created,processing) AND expires_at < now』+ payout poll worker 扫 ix_payouts_state；account-wallet/tech_design.md:527 TTL sweeper 扫 ix_reservations_sweep 逐条 Release），谓词在 L3 给到了 SQL 级（不是一句话带过），实现者可推断出方法，但端口契约层确实写不出来——『无法按契约写』成立。另 repository_entitlement.yaml:21 FindActive 注释确含 pre-v0.2 的 subscription/course 语义，F-04 已裁方向但 yaml 未回写。综上：(a) 与 (b) 的 Discovery 半边是误报/被覆盖，但 (b) 的 Product 端口与 (c) 的扫描签名两项在任何文档中都未达「可照着实现」的契约级覆盖，缺口整体属实，需补 repository_product.yaml + 三个 List/扫描方法签名并回写 entitlement yaml 注释。

</details>

#### - [x] G-10 · 🟠 major · products 表裸列名 grant 是 PostgreSQL 保留字，两份权威 DDL 照抄即失败

**缺什么**: GRANT 在 PostgreSQL 中是保留关键字，`grant jsonb NOT NULL` 不加引号无法执行。migration_plan 和 commerce L3 两份『权威』DDL 同病（互相逐字对齐把错误也对齐了），且 ProductSnapshot VO、/v1/products 响应体、grant={amount_rmb}/{asset_ref} 语义全链路用这个字段名。codegen 第一条 commerce 迁移就会报语法错，需现场改名（如 grant_spec/grants）或全链路加引号并同步 GORM 标签与 API 字段。

**取证**: migration_plan.md:158 与 services/commerce/tech_design.md:224 均为裸 `grant jsonb`；commerce tech_design §1/§2.1（line 54/108/133/165/186）字段语义全链路引用此名，无任何文档标注保留字风险。

<details><summary>对抗核查记录（confidence=high）</summary>

缺口属实。(1) 技术主张经实证验证：在 postgres:16-alpine 一次性容器中执行 `CREATE TABLE products_t (grant jsonb NOT NULL)` 报 `syntax error at or near "grant"`，加双引号后成功——GRANT 确为 PostgreSQL 完全保留字。(2) 两份权威 DDL 均为裸列名：docs/eng_spec/migration_plan.md:158 与 docs/services/commerce/tech_design.md:222 逐字相同的 `grant jsonb NOT NULL`，无引号、无改名、无任何保留字风险标注。(3) 全语料反驳搜索失败：grep 了 grant_spec/grants/引号化 "grant"/reserved word/保留字/identifier quoting 等关键词，并精读 be_spec_contract.yaml（无 products 字段级 schema，仅无关的 scope_grants）、ddd_contract.yaml 及 delta/delta_v3、repository_order.yaml（Product 仅 by-id 引用无列定义）、design_doc_delta_v2/v3、全部 ADR、MISSING_INTERACTIONS*.md（只覆盖 grant-in-flight 下载竞态 GAP-X，与列名无关）、_CONSISTENCY_AUDIT.md（无此条目）——没有任何文档把该点写到可照着实现的程度。(4) platform/ Go 骨架无 commerce 模型，不存在 GORM column 标签兜底。字段名还全链路扩散（api_spec.md:79 响应体、commerce tech_design line 54/55/57/108/120/133/165/186/222/245/323 的 ProductSnapshot VO 与事件载荷），codegen 第一条 commerce 迁移即失败，且修复需跨 DDL/GORM/API/VO 多处同步，确属实现级缺口。

</details>

#### - [x] G-11 · 🟠 major · 并发控制未收口：全站无 version 列，repository_wallet.yaml 残留『乐观锁』语义，serializable 失败重试策略零字

**缺什么**: 没有任何表定义 version/乐观锁列（唯一的 Version int 是 EventMeta 的事件 schema 版本）。repository_wallet.yaml Save 的 409 写明『optimistic-lock conflict』，按此实现需要 wallets 加 version 列——DDL 没有；backend_eng_spec §4 实际把 wallet/payment 全部写路径钉为 serializable 隔离（另一条路线），但全簇搜不到 40001 serialization_failure 的重试/退避/错误映射规约。实现钱路并发时必然现场拍板：乐观锁加列 vs serializable+重试包装器，以及冲突时对客户端返回什么。

**取证**: grep 全 docs+platform：version 列、FOR UPDATE、乐观锁仅命中 repository_wallet.yaml:52 与 SYSTEM_DESIGN:149（后者是 sweeper 的 SKIP LOCKED）；backend_eng_spec.md §4.1-4.6 每行 use_case 给了 isolation=serializable 但通篇无 retry/40001 处置；migration_plan/各 L3 DDL 全读无 version 列。

<details><summary>对抗核查记录（confidence=high）</summary>

尽力反驳但全语料无实现级覆盖，评审者三个子断言全部核实成立。(1) 无 version 列：/Users/trine/windborne/docs/eng_spec/migration_plan.md §1.4 wallets（L67-75）只有 balance/reserved+CHECK，无 version；全 DDL（§1.1-§7）唯一的 `version text NOT NULL`（migration_plan:443、services/nailforge/tech_design.md:248）是 skills 表的 SkillManifest 版本号，与并发控制无关；其余 version 命中均为 EventMeta 事件 schema 版本或治理合同 schema_version。(2) 乐观锁残留：grep docs/ddd/repositories/ 全部 9 个 yaml，"optimistic" 仅 repository_wallet.yaml:52 一处（409: optimistic-lock conflict / invariant violation → rollback），且聚合/DDL 均无支撑它的 version 字段——与 serializable 路线确属两条未裁决的并行语义。(3) serializable 无重试规约：backend_eng_spec.md §4.1-4.6、api_spec.md、services/account-wallet/tech_design.md §2（L186"所有 wallet 写都 serializable"）、payment/tech_design.md §其余、eng_spec/handoffs.md:34（money_writes_isolation: serializable）把钱路全部钉为 serializable，但全树零命中 40001/serialization_failure/deadlock/事务冲突重试；语料中所有 retry 都在别的层（webhook 重投、JetStream nak 退避、forge commit RPC 有界重试 SYSTEM_DESIGN:145、payout rebroadcast、下载 Retry-After），无一是 DB 串行化失败处置。SYSTEM_DESIGN:149 的 FOR UPDATE SKIP LOCKED 确仅为 reconcile-sweeper 专用。ADR-001~013 无并发控制/隔离策略 ADR；L2 design_doc+delta v2/v3、ddd_contract+deltas 对 serializable/乐观锁零字；be_spec_contract.yaml PR-BE-SPEC-03 只强制声明 tx_boundary 不涉冲突处置；_CONSISTENCY_AUDIT.md 的 P0 是 GAP-FFQ，未登记此项；platform/internal/shared/db/db.go 仅 GORM Open+AutoMigrate 无 tx 包装。现状说明：可辩护的最强反方理由只有「单用户站+one_aggregate_per_tx+幂等地板使冲突概率极低」，但没有任何文档把这写成显式决策（如"冲突直接 5xx 不重试"也算收口），codegen 仍须现场拍板：wallets 是否加 version 列以兑现 409 语义、40001 重试次数/退避、对客户端的错误映射——缺口确凿。

</details>

#### - [x] G-12 · 🟡 minor · migration_plan 6/10 静默更新后，跨文档同步标注集体失效 + entitlement outbox 列名孤例漂移

**缺什么**: 最新 migration_plan/api_spec（6/10）已回写首免 FFQ（free_forge_quota、reservations.kind、reserve-free 三端点、uq_credential_password），但 _CONSISTENCY_AUDIT F-01 仍标 P0_block、account-wallet L3 §3.4/§3.6 和 entitlement L3 §3.1 的『migration_plan 没有此列/此约束』注记全部过期反向——codegen agent 按审计行动会做无用回写或误判权威。另 ddd 层 handoffs.md database_handoff 仍是 pre-v0.2（credit_ledgers 复数、nailforge_db 库名、course/subscription kind）；entitlement L3 的 outbox 用 aggregate_type+published_at，偏离 migration_plan 与其余三个 L3 的 aggregate_id+sent_at 模板，共享 relay 实现前需统一。建议在 docs 顶层声明表结构权威序（migration_plan 6/10 版 > L3 > ddd handoffs）并撤过期注记。

**取证**: stat 比对 mtime：migration_plan 6/10 11:44、api_spec 6/10 11:40 vs 各 L3 与 _CONSISTENCY_AUDIT 6/9；migration_plan.md:59/71/102 已含 L3 自称『补建模』的全部项；_CONSISTENCY_AUDIT.md:41 F-01 仍写 migration_plan 缺列；ddd/handoffs/handoffs.md §2 表名/库名/kind 陈旧；entitlement tech_design:233-242 outbox 列名 vs commerce:274-281、payment:475-482、account-wallet:361-369、migration_plan §1.8。

<details><summary>对抗核查记录（confidence=high）</summary>

穷搜全语料后反驳失败，缺口各分项全部属实且无实现级覆盖。(1) 静默更新证实：migration_plan.md(mtime 6/10 11:44):59/71/102 已含 uq_credential_password、wallets.free_forge_quota、reservations.kind('paid','free')，api_spec.md(6/10 11:40):59/61/63 已含 reserve/commit/release-free 三端点+ErrNoFreeQuota，但两文件均无 changelog/回写标记。(2) 审计过期反向：_CONSISTENCY_AUDIT.md(6/9 19:39):41 F-01 仍称「migration_plan/api_spec 完全没有」标 P0_block，:124 gate 仍要求先回写才能 codegen。(3) 决定性反证缺席：SYSTEM_DESIGN.md 与 migration_plan 同分钟更新(6/10 11:44)，其 :270 仍把 F-01 列为阻塞待办问「是否已完成/排期确认」——全语料找不到任何「F-01 已回写」记录。(4) L3 注记过期反向：account-wallet tech_design.md:299/338/581-582/591 仍写「migration_plan 没有此列/此约束」；entitlement tech_design.md:208-211 所列「与 migration_plan §4.1 的差异」三条在新版 §4.1 中已不存在(kind 已收紧 asset、status 仅 active、索引已改 ix_entitlements_lib)。(5) outbox 孤例漂移：grep 确认 aggregate_type/published_at/ix_outbox_unpublished 全语料仅见于 entitlement/tech_design.md §3.3(约233-242行)，migration_plan §1.8 与 commerce:274-281、payment:475-482、account-wallet:358-371、nailforge:272-278 均用 aggregate_id+sent_at+ix_outbox_unsent；ADR-004 只定 pattern 不定列名，审计逐字基线(:70)只验「outbox 同 tx」未验列名，且 MICROSERVICE_BACKEND_SCOPE:507 要求共享 outbox 库、:400 指标名 outbox_unsent_rows 隐含 sent_at——漂移无任何裁决记录。(6) ddd/handoffs/handoffs.md(6/9 14:59):97 credit_ledgers 复数、:102 nailforge_db、:138-139 course/subscription 均 pre-v0.2 陈旧。(7) 权威序缺席：context_map.md:16 只有泛层级 L1>L2>L3，且 :5/:326 把冲突裁决指向现已反向的审计，反而放大误导；无任何「migration_plan 6/10 版>L3>ddd handoffs」表结构权威声明。唯一部分缓和(不构成反驳)：eng_spec/handoffs.md:29/41 用了正确的 forge_db/credit_ledger 单数，与新 migration_plan 一致，但无文档声明其取代 ddd 层 handoffs，旧件未标弃用。结论：codegen agent 若按审计/L3 注记行动会做无用回写或误判权威源，缺口为真。

</details>


### 认证安全

#### - [x] G-13 · 🔴 blocker · JWT 签发/验签机制未定稿：算法、密钥分发、access TTL 数值、吊销策略全部 TBD

**缺什么**: claims 形已锁（{sub,iat,exp,iss:"account",aud:"windborne-gw",jti,ver:1}），但 HS256 共享 secret vs 非对称（account 签/gateway 验）未拍板，密钥如何分发/轮换未定；access token 的具体 TTL 没有任何数值（只有「短 TTL」）；吊销写的是「(可选)吊销黑名单」——jti 已进 claims 却无黑名单存储设计，账号 suspended 后存量 token 如何被 403（D1 声称 suspended→403）的执行点（gateway 无状态、不回查 account）未定义。SYSTEM_DESIGN 自己把此项标为 8 条阻塞 codegen 之一。不定稿则 gateway 验签中间件和 account issueTokens 都无法生成。

**取证**: docs/SYSTEM_DESIGN.md ④ 开放决策 #1（line 268）自标「[阻塞] JWT 验签算法 + 密钥分发…仅签验机制待拍」、line 51 给出 claims 最小形；docs/services/gateway/tech_design.md §1.2（line 114）「算法与密钥分发方式 = TBD,见 §9」、§5.1 管线第 3 步「(可选)吊销黑名单」、§9-1 把算法+密钥分发+吊销策略列 TBD、§7.5 on-call 已预演「JWT 验签密钥轮换不同步→全量 401」；docs/services/account-wallet/tech_design.md §5.3 写「本服务不自己颁/校 JWT(Gateway 职责)」与其 §2.1 auth 端点返回 {jwt,refresh} 自相矛盾（即审计 F-05 残留）。

<details><summary>对抗核查记录（confidence=high）</summary>

穷尽搜索后无法反驳，缺口属实，且语料自己反复承认未定稿。逐项核查：(1) 算法/密钥分发：/Users/trine/windborne/docs/services/gateway/tech_design.md §1.2(line 114)明文「算法与密钥分发方式 = TBD,见 §9」，§9-1 列 TBD；连配套图 /Users/trine/windborne/docs/services/gateway/diagrams/seq_auth.mmd 头注也写「JWT signing key shared with account (algo TBD S9-1)」、管线步骤只写「verify signature with shared key + optional revocation」；SYSTEM_DESIGN.md ④-A-1(line 268)将其列为阻塞 codegen 开放决策，line 78 仅「倾向非对称 RS256/EdDSA」是倾向非拍板。唯一接近实现的痕迹是 eng_spec/handoffs.md:170 的 env 变量名 JWT_SIGNING_KEY（单数，无分发/轮换设计），不构成覆盖。(2) access TTL：全语料搜 TTL/分钟/15m/7d 等，JWT 相关只有「短 TTL」「短期 access + 刷新 token」(gateway §1.2、TECH_DESIGN §3.2)；SYSTEM_DESIGN §C policy 清单(lines 290-293)给了 reservation TTL 10m、AckWait 90s 等十几个常量，唯独没有 access token TTL——连 policy 默认值清单都没收录它。(3) 吊销：gateway §5.1 第 3 步「(可选)吊销黑名单」、seq_auth.mmd「optional revocation」，无任何黑名单存储设计；account-wallet tech_design §3.1-3.8 的 account_db 全部建表语句中没有 blacklist 也没有 refresh_tokens/sessions 表（migration_plan.md 同样没有），而 gateway §1.3-3 却引用「account 的 refresh 存储」——该存储本身也是悬空的。(4) suspended→403 执行点：handoffs_delta_v3.md 只定义「suspended cannot authenticate」(登录时 403)，对存量 access token 如何被拒无任何机制（gateway 无状态不回查 account），SYSTEM_DESIGN D1 的声称无执行点支撑。(5) 修复记录核查：_CONSISTENCY_AUDIT.md F-05 只裁决了「颁发归属」(account 颁/gateway 校)，明确不含算法/分发/吊销；且 account-wallet tech_design line 444「本服务不自己颁/校 JWT(Gateway 职责)」与其 §2.1(lines 192-197) auth 端点返回 {jwt,refresh} 的措辞矛盾仍残留未改（F-05 标 P1_pre_ship 待回写）。MISSING_INTERACTIONS_v2 C9 只补了 seq_login 的 401/403 边，refresh rotation 仍标「runtime config (minor)」。DDD delta_v2/v3、be_spec_contract.yaml、全部 ADR(001-013) 均无 JWT 机制条目。唯一可补充的现状说明：gateway §9-1 自评「阻塞?否(实现期定)」与 SYSTEM_DESIGN ④ 标[阻塞]存在严重性分歧，但无论按哪个口径，验签中间件和 issueTokens 的算法、密钥来源、TTL 常量、吊销查询都无法从现有文档直接生成——评审者的判断成立。

</details>

#### - [x] G-14 · 🔴 blocker · refresh token 子系统完全没有落地设计：无存储表、无轮换/过期语义、无 logout、无吊销

**缺什么**: 全部 5 个 auth 端点都返回 {jwt, refresh}，/v1/auth/refresh 端点存在但只有 AuthFailed 一个错误码、tx=none、无幂等说明。gateway 文档称会话状态在「JWT 自身 + account 的 refresh 存储里」，但 account_db 的全量建表（两处独立 SQL 源）都没有 refresh_tokens 表；refresh 的有效期、是否轮换、重用检测、suspend/封号后如何吊销均未写；整个文档体系没有 logout/登出端点。codegen account 的 auth 模块时，refresh 这一半（含存储模型：有状态表 vs 无状态长效 JWT）必须现场发明，且直接影响 account_db 迁移脚本。

**取证**: docs/eng_spec/api_spec.md §1.1（lines 47-52）与 docs/services/account-wallet/tech_design.md §2.1（lines 192-198）：register/login/*/refresh 全返回 {jwt,refresh}，refresh 行仅「n/a | none | AuthFailed」；docs/services/gateway/tech_design.md §1.3-3（line 119）「会话状态在 JWT 自身 + account 的 refresh 存储里」；docs/eng_spec/migration_plan.md §1（accounts/identities/credentials/wallets/credit_ledger/reservations/nonces/outbox 八表）与 account-wallet tech_design §3.1-3.8 均无 refresh 相关表；全 docs/ grep logout/登出/signout 零命中。

<details><summary>对抗核查记录（confidence=high）</summary>

全语料核查后无法反驳，缺口属实。逐项核实：(1) 评审者引用的证据全部准确——/Users/trine/windborne/docs/eng_spec/api_spec.md §1.1 行47-52 与 docs/services/account-wallet/tech_design.md §2.1 行192-197 中 5 个 auth 端点均返回 {jwt, refresh}，/v1/auth/refresh 仅一行表项（tx=none、唯一错误码 AuthFailed、无幂等说明）；docs/eng_spec/migration_plan.md §1（行16）account_db 全量 8 表与 account-wallet tech_design §3.1-3.9 的 DDL 完全一致，均无任何 refresh/session 表；全 docs/ + platform/ grep logout/登出/signout 零命中。(2) 试图反驳的所有候选位置均落空：account-wallet tech_design §1.1 Account 聚合无 RefreshToken/Session 实体、无颁发/吊销行为方法；§9 开口清单（GAP-FFQ~GAP-WECHAT-RESOLVE）完全未列 refresh；SYSTEM_DESIGN.md §④「阻塞 codegen」8 项里只有 #1 JWT 验签算法（且自称「claims 字段集已定，仅签验机制待拍」），refresh 存储/轮换/登出不在任何待拍板清单；ddd_contract 三个版本、ADR-001~013、be_spec_contract.yaml、design_doc_delta_v2/v3 中的 refresh/revoke 命中全是无关项（SkillIndex 重建索引、asset 永久权益不撤销、diagram batch "refresh to v3"）；backend_eng_spec.md §3 仅在 account_identity_service 的 use_case 列表里出现 "refresh" 一个词。(3) 反而发现两处加重证据：gateway tech_design 行119 与 services/gateway/diagrams/seq_auth.mmd 末注都引用「account 的 refresh 存储」（"account refresh store"），但该存储在 account 侧任何文档中不存在，属悬空引用；docs/diagrams/MISSING_INTERACTIONS_v2.md C9 行把 "Refresh-token rotation detail" 标为 "runtime config (minor)"——但轮换语义、重用检测、存储模型（有状态表 vs 无状态长效 JWT）是行为与 schema 设计而非配置值，这是一次显式 punt 而非覆盖。另 gateway tech_design 行413 §9-1 把吊销黑名单也标 TBD，suspend 后存量 refresh 如何失效无任何文档回答。现状总结：refresh 仅有「端点存在 + 前端用它换新 + gateway 不存」三句话级描述，达不到「可照着实现」标准；codegen account auth 模块时 refresh 的存储模型、TTL、轮换、吊销、logout 全部需要现场发明，且直接影响 account_db 迁移脚本，与评审者结论一致。

</details>

#### - [x] G-15 · 🟠 major · operator/admin 面有完整动作清单但零鉴权设计：无 operator auth 级别，无法从 token 区分站主与普通买家

**缺什么**: MICROSERVICE_BACKEND_SCOPE §6 把 operator 面列为 v0.2 必需（8 类读面 + 7 个动作，含碰钱的 mark mismatched reviewed / force release reservation / freeze payout / re-sign URL），但形态只说「internal-only endpoints or CLI commands」二选一未定；api_spec §0 的 auth 枚举（public/jwt/jwt+owner/jwt+entitlement/internal/webhook-sig）没有 operator 级；JWT 明确「不含 provider/role」且 RBAC 已 descope——系统里站主账号与买家账号在凭据层无任何区分机制。/v1/payout 标「jwt+owner (operator/self)」更把两者混写：任何持 JWT 的买家按此契约形状都可能触达。实现 operator 动作时必须现场拍板鉴权路径（独立 admin 凭据？固定 account_id 白名单？纯 CLI 直连 DB？），且 quarantine 调解、payout 冻结这些资金安全动作的验收都依赖它。

**取证**: docs/MICROSERVICE_BACKEND_SCOPE.md §6（lines 363-388）动作/守卫表完整但无 auth 列、§9 验收「Operator can inspect and handle…」；docs/eng_spec/api_spec.md §0（lines 19-24）auth 枚举无 operator、§3（line 111）/v1/payout 写「jwt+owner (operator/self)」；docs/SYSTEM_DESIGN.md line 51「不含 provider/role(单用户站无 RBAC)」；docs/services/gateway/tech_design.md §0.2「❌ 多租户/RBAC/角色 descope」。SYSTEM_DESIGN 有 operator 读面/动作叙述但同样无登录/鉴权方式。

<details><summary>对抗核查记录（confidence=high）</summary>

反驳失败，缺口属实。全库（含 delta_v2/v3、全部 services/*/tech_design.md、13 个 ADR、be_spec_contract.yaml、MISSING_INTERACTIONS*、_CONSISTENCY_AUDIT.md、platform Go 骨架）逐项排查：(1) api_spec.md §0 auth 枚举确为六值无 operator 级，line 111 /v1/payout 标 "jwt+owner (operator/self)"；(2) gateway tech_design.md line 130/195 把 /v1/payout 列为公网路由 "透传(jwt+owner)"，POST 创建新 Payout 时无既有资源可校验 ownership，契约形状上任何持 JWT 买家可达，§0.2/line 399 确认 RBAC descope；(3) SYSTEM_DESIGN.md line 51 JWT claims 明确不含 role，account-wallet tech_design line 570 "无 tenant/role 列"；(4) MICROSERVICE_BACKEND_SCOPE §6 的 8 类读面+7 动作无 auth 列且形态未定（endpoints or CLI 二选一），这 7 个动作在 api_spec 和任何 L3 tech_design 中均无端点定义；(5) delta_v3/ADR-009/010 只描述 operator 作为动作主体，从未定义其凭据；(6) 机制级关键词（ADMIN_TOKEN/X-Admin/basic auth/白名单/OWNER_ACCOUNT_ID/bastion/仅内网）全库零命中；(7) _CONSISTENCY_AUDIT 与 MISSING_INTERACTIONS_v2 修复记录均未触及此点（GAP-Y 只补了 payout 状态机 operator 出边）。现状的部分缓解仅有两处且不构成覆盖：quarantine 升级多处写"邮件人工"（系统外流程），/internal/** 有 mTLS/网络策略护栏（context_map.md line 295）但 §6 未承诺 operator 动作走 internal 形态。结论：codegen 时 operator 鉴权路径（独立凭据/账号白名单/CLI 直连）必须现场拍板，资金安全动作（quarantine 调解、payout 冻结、force release）的验收依赖缺失的这一设计。

</details>

#### - [x] G-16 · 🟠 major · internal 服务间端点的认证只有一句「mTLS/网络策略」，payment 双面暴露（webhook 对外+internal 对内）无端口拓扑方案

**缺什么**: 受 internal 级保护的全是资金链路端点（/v1/wallet/reserve|commit|release|credit(+free 三件)、/internal/intents、/internal/payout/:no/confirm、/internal/skills/:id/artifact-url），但「internal」的实现机制全文档只有一句话：mTLS 还是网络策略未选、无证书签发/轮换设计、无共享 secret header 备选、docker compose（TECH_DESIGN §8 起步形态）下的网络隔离配置无任何描述。更具体的矛盾：/webhooks/* 不经 gateway、payment「直接对外」，则 payment 进程必须同时有公网可达面和仅内网面——同一服务如何只暴露 /webhooks/* 而让 /internal/* 不可达（双端口？反代规则？），没有任何文档给方案。codegen 时每个 internal 端点的鉴权中间件无规格可依，错配即裸奔资金接口。

**取证**: docs/eng_spec/api_spec.md §0 line 23「internal — service-to-service only (not exposed through the Gateway), mTLS / network policy」为全部内容；docs/services/payment/tech_design.md §2.1（line 347）、nailforge/tech_design.md §2.1（line 160）、account-wallet/tech_design.md（line 185）逐字重复同句无展开；docs/services/gateway/tech_design.md §0.2「支付签名校验/webhook 接收 = payment 直接对外…不经 gateway JWT 闸」；docs/TECH_DESIGN.md §8 compose 部署无网络分段；docs/diagrams/deployment_topology.mmd 只有边类型标注无端口暴露策略。

<details><summary>对抗核查记录（confidence=high）</summary>

穷尽反驳搜索后确认缺口属实。全语料中「internal」鉴权机制的唯一内容就是那句一行话，逐字重复出现在 8 处：docs/eng_spec/api_spec.md:23、docs/context_map.md:295、docs/services/{commerce:179, account-wallet:185, nailforge:160, payment:347, entitlement:148}/tech_design.md、docs/services/gateway/tech_design.md:118/136/198——全部是「mTLS/网络策略」二选一未决，零展开。反向证据链：(1) ADR-001~013 无一篇涉及服务间认证选型；(2) be_spec_contract.yaml 无 internal 鉴权条目；(3) docs/diagrams/MISSING_INTERACTIONS.md:74 反而自认「If a downstream is ever reachable not-through-the-gateway, the trust model breaks silently」，v2 的 C9 修复仅补了 login 401/403 时序和 seq_login.mmd 一条 Note，机制仍空；(4) gateway/diagrams/seq_auth.mmd R2（约 line 56-59）画了「header arrived NOT via gateway (network policy / mTLS check)」拒绝场景，但只有图无机制——属「只有图没有字段」不算覆盖；(5) docs/TECH_DESIGN.md §8 compose 编排和 payment tech_design §7.4 部署节（compose+canary+回滚）均无网络分段、无双端口/bind 地址方案；deployment_topology.mmd 全文（已通读）无任何端口暴露/网络边界标注；(6) payment 双面暴露矛盾确凿：gateway tech_design line 73/137 明确「payment 直接对外」收 /webhooks/*，而 api_spec §3.1/§3.2 同一服务(:8083)又有 internal 级 /internal/intents、/internal/payout/:no/confirm，无任何文档说明同进程如何只暴露 webhook 面；(7) platform/internal/shared/config/config.go 的服务间地址是裸 http://localhost:8081-8084，Config 结构无 internal token/cert 字段，httpx.go 无鉴权中间件；MICROSERVICE_BACKEND_SCOPE.md §10 的「auth middleware」只是实现顺序清单里的一个词。现状：意识到了信任边界（seq_auth R2、gateway §1.3 INV 把 X-Account-Id 信任崩塌列为风险），但机制选型、证书/secret 方案、compose 网络隔离、payment 双端口拓扑四项全部缺失，codegen 确实无规格可依。

</details>

#### - [x] G-17 · 🟠 major · CORS/CSRF/浏览器端 token 存放零覆盖：Next.js SPA + bearer JWT 的跨域与前端凭据策略完全未写

**缺什么**: web 是 Next.js SPA，对 gateway 走 HTTPS bearer JWT；但全文档无任何 CORS 配置（允许的 origin、preflight 处理、是否带凭据）、无 SPA 与 gateway 同源部署还是跨域的决定、无 CSRF 立场说明（纯 bearer header 可豁免 CSRF，但需要显式声明并禁用 cookie 鉴权）、无 token 在浏览器端的存放建议（localStorage 的 XSS 面 vs cookie 的 CSRF 面）。gateway §5.1 请求管线从「terminate TLS + parse bearer token」开始，第 0 步的 CORS 中间件不存在。gateway HTTP 层 codegen 时必须现场拍板，否则浏览器端首个跨域请求即失败或裸奔。

**取证**: 全 docs/ grep -i cors|csrf|origin|cookie|localStorage：除支付词表/无关词外鉴权语境零命中；docs/services/gateway/tech_design.md §5.1 管线（lines 250-258）无 CORS 步骤、§7.1 部署配置项（下游 URL/JWT 密钥/限流参数/Redis）不含 origin 白名单；docs/SYSTEM_DESIGN.md ①②（lines 32-34）只写「web→gateway bearer」；docs/ARCHITECTURE.md §1 接入层同样未提。

<details><summary>对抗核查记录（confidence=high）</summary>

穷尽搜索后无法反驳，缺口属实。(1) 全 docs/ grep cors|csrf|preflight|localStorage|cookie|sameSite|同源|跨站：鉴权语境零命中，所有 preflight 命中均为 payment 域 USDT 代付预检（docs/services/payment/tech_design.md、seq_payout.mmd），与 HTTP CORS 无关。(2) docs/services/gateway/tech_design.md §5.1 管线（line 251）第 1 步即 terminate TLS + parse bearer，无 CORS 第 0 步；§7.1（line 352）部署配置项不含 origin 白名单；尤其关键的是 §9 开口/TBD 清单列了 7 项残留（JWT 算法、限流、Redis 等）却完全没登记 CORS/CSRF——连"已知待定"都不是。(3) docs/eng_spec/api_spec.md auth 端点返回 200 {jwt, refresh} 在 JSON body，refresh token 直接进浏览器 JS，存放策略零覆盖，全文无 cookie；这使缺口比评审描述更重。(4) SPA 与 gateway 同源/跨域部署决定不存在：deployment_topology.mmd 只有一条 WEB→GW HTTPS 边，无 nginx/caddy/静态托管/反代决策。(5) 最接近的"覆盖"是 docs/services/gateway/diagrams/seq_auth.mmd line 61 图注 "stateless - no server session table"，隐含纯 bearer 无 cookie，但从未显式声明 CSRF 豁免或禁用 cookie 鉴权，属"只有图注一句话"，不构成可照着实现的覆盖。ADR-001~013、ddd delta_v2/v3、be_spec_contract.yaml、MISSING_INTERACTIONS_v2 均无修复记录。codegen gateway HTTP 层时 CORS 中间件、origin 配置、token 存放策略均需现场拍板。

</details>

#### - [x] G-18 · 🟡 minor · 登录防爆破与凭据细节未到数值级：限流阈值、失败锁定、密码策略、argon2/bcrypt 二选一均未钉死

**缺什么**: 限流只有维度（per X-Account-Id / per IP）和「令牌桶/滑窗」候选，阈值显式留为运行期配置且全簇无默认值；auth 公开端点的防爆破只靠这层限流，无失败计数锁定/验证码/退避策略；密码哈希一处写「argon2」另几处写「argon2/bcrypt」未二选一，且无参数（argon2id 的 memory/time/parallelism）；auth 输入的字段级校验规则（密码最小强度、provider_uid 格式、address/chain 合法值）只有 ValidationError 错误码无规则定义。这些都是实现时必然要现场取值的小决策，属已声明残差但 codegen 需自配占位。

**取证**: docs/services/gateway/tech_design.md §7.2「具体阈值=运行期配置,TBD」+ §9-2/9-3；docs/eng_spec/backend_eng_spec.md §7.6 调参清单无默认值（eng_spec 簇自认）；docs/TECH_DESIGN.md §3.1 写「argon2」而 docs/eng_spec/migration_plan.md §1.3（line 55）、account-wallet tech_design §3.3（line 274）、ddd/glossary.md（line 47）写「argon2/bcrypt」；account-wallet §5.1 nonce TTL 同样 TBD（有声明）；防枚举（SYSTEM_DESIGN D1「统一不泄露账号存在性」）已覆盖，是该面少数定稿点。

<details><summary>对抗核查记录（confidence=high）</summary>

逐项核查后无法反驳，四个子点全部属实，且全语料（含 delta_v2/v3、ADR、be_spec_contract.yaml、MISSING_INTERACTIONS、platform/ Go 骨架）均无实现级覆盖：

1) 限流阈值：/Users/trine/windborne/docs/services/gateway/tech_design.md §7.2(line 359)明文「令牌桶/滑窗(具体阈值=运行期配置,TBD)」，§9 残差表第2/3条(lines 414-415)再次标 TBD；backend_eng_spec.md §7.6 第4条自认 tuning params deferred。全语料 grep r/s、rps、burst、次/分等数值形态，gateway/auth 面零命中（唯一数值是 SYSTEM_DESIGN §SCALE 的「30-50 并发会话」容量目标和 202 Retry-After 3s/30s/5min，均非 auth 限流阈值）。

2) 失败锁定/验证码/退避：全语料搜 lockout、失败计数、captcha、登录退避，零命中。auth 公开端点防爆破仅 gateway tech_design line 186「仅透传+限流(防爆破)」一句话，依赖的正是上面那个无阈值的限流。SYSTEM_DESIGN.md D1(line 56)只钉死了防枚举（统一不泄露账号存在性），与评审者所述一致——这是该面唯一定稿点。MISSING_INTERACTIONS 的限流相关条目（GAP-Q）只涉及 webhook 死信，与登录防爆破无关。

3) argon2 二选一：分裂确凿。写「argon2」的：TECH_DESIGN.md §3.1(line 89)、context_map.md(line 285)、ENGINEERING_LOGIC.md(line 90)；写「argon2/bcrypt」未二选一的：TECH_DESIGN.md line 82（同一文件内自相矛盾）、ddd/glossary/glossary.md(line 47)、eng_spec/migration_plan.md(line 55)、services/account-wallet/tech_design.md(lines 98, 274)、diagrams/data_interaction_doc.md(line 34)。grep argon2id/memory_cost/time_cost/parallelism 零命中，无任何参数。唯一实现级细节是常数时间比较（account-wallet §1 line 104、design_doc_delta_v3 line 128）。更严重的是：这项二选一甚至不在任何 TBD/残差清单里（gateway §9、backend_eng_spec §7.6、account-wallet GAP-TUNING 列举的调参项均不含哈希算法选择），属未声明的不一致而非已声明残差。

4) 字段级校验：api_spec.md/account-wallet §2 的 auth 端点只有 ValidationError 错误码，无密码强度、provider_uid 格式（邮箱/手机正则）、address 格式规则；account-wallet tech_design line 433 连 chain 合法值集合（EVM/TRON）都标「TBD——runtime 配置」，nonce TTL 同标 TBD(line 433, 及 §8 GAP-TUNING line 595)。

现状说明：语料对这些残差是「诚实声明」的（gateway §9、backend_eng_spec §7.6、design_doc_delta_v3 line 280、MISSING_INTERACTIONS_v2 tuning params 行均登记为 policy not constant），评审者也已承认这点。但「声明为 TBD」不等于「可照着实现」——codegen 时限流中间件、密码哈希函数、请求校验器都必须现场发明数值/做选择，且 argon2 vs bcrypt 的分裂会导致不同文档驱动出不同实现。缺口成立。

</details>


### 资金正确性

#### - [x] G-19 · 🟠 major · 过期意图的迟到支付（真钱已收、意图已 expired）处理路径完全未定义，δ 槽释放宽限期未建模

**缺什么**: ADR-010 只覆盖『金额不对』，不覆盖『金额对但太迟』：TTL sweep 把 intent 置 expired（终态）后，验签合法的迟到 webhook 调 Settle() 只会得到 ErrIntentTerminal——handler 此时返回什么（不返 success 则 V免签无限重投）、是否转 quarantine、是否出事件/告警面，全部未写；用户已付真钱但系统零记录、零 operator 队列。另外 seq_recharge_v2.mmd 明确要求『released tail not reused until grace window』，但 L3 amount_locks 的 schema（无 grace 字段）与分配算法（SELECT 未占用最小 δ，会优先复用刚释放的最小尾数）都没有宽限期，expired/释放即回池。实现者在钱路最危险的竞态点上必须现场拍板。

**取证**: docs/services/payment/tech_design.md §1.2 L113（expired 终态）、L251-263 Expire()、L223-224 Settle 对终态返回 ErrIntentTerminal、§6.2 mermaid（无 expired-late 分支、回执未定义）、§3.2 amount_locks（无 grace 字段，§1.2 L126 分配=SELECT 最小 δ）；docs/diagrams/raw_source/seq_recharge_v2.mmd L87（grace window 仅图注）；docs/ddd/adrs/ADR-010（只列 underpay/overpay/wrong_slot 三类）

**部分缓解/反例**: /Users/trine/windborne/docs/SYSTEM_DESIGN.md (L116); /Users/trine/windborne/docs/diagrams/raw_source/seq_recharge_v2.mmd (L87)

<details><summary>对抗核查记录（confidence=high）</summary>

缺口属实。全语料穷尽搜索后，最接近覆盖的只有两处，均不到「可照着实现」程度：(1) SYSTEM_DESIGN.md L116 一行政策「settle-after-expire→payment mismatched(late_after_expire)→operator 人工」——late_after_expire 全语料仅此一处，且与 L3 直接冲突：payment/tech_design.md §3.1 的 mismatch_kind CHECK 只允许 underpay/overpay/wrong_slot，§1.2 L223-224/L238-239 的 Settle() 与 Quarantine() 对 expired 均返回 ErrIntentTerminal，state_payment_intent.mmd 明示三终态 absorbing、无 expired→mismatched 边，即这行政策按现有 L3 schema/状态机根本无法落地；(2) seq_recharge_v2.mmd L87 的 grace window 仅为图注，§3.2 amount_locks schema 无 grace/released_at 字段，EXCLUDE 约束只限 state='held'，§1.2 分配算法「SELECT 未占用最小 δ」会优先复用刚释放尾数，全语料其余 grace 命中均为 Pi4 契约演进宽限期或 gateway 降级，与 δ 槽无关。此外 webhook 回执未定义得到确证：seq_webhook_reconcile.mmd 与 tech_design §6.2 流程图的 reconcile 核心只有 settle/dup-no-op/三类 mismatch 三个出口，success 回执只接 settle 与 dup 两支；api_spec.md §3.1 webhook 错误列仅 SignatureInvalid/ErrAmountMismatch；ADR-010 与 ddd_contract_delta_v3.amount_mismatch_policy 均只列三类 mismatch。MISSING_INTERACTIONS_v2.md L78 声称该危险簇已被 v3 §4 'closed together'，但 v3 §4/ADR-010 实际未含宽限期与迟到回执路径，该 closure 声明存在过度覆盖。现状总结：作者明显意识到此问题（一行政策+一条图注+v1 suggested fix），但 L3 实现层（聚合代码、DB schema、分配算法、webhook 分支、事件/告警面、mismatch_kind 枚举）全部缺失且与该政策矛盾，codegen 时实现者必须现场拍板，评审者指控成立。

</details>

#### - [x] G-20 · 🟠 major · 对账（reconcile）任务整套缺失：无算法无周期；V免签丢单兜底=仅告警，无补单/replay 工具；内部账本审计 job 也无

**缺什么**: 全部文档没有任何主动对账设计：(1) 对外——无周期任务拉取 V免签订单列表/BTCPay invoice 列表/TRON 链上转账记录与 payment_intents 比对；BTCPay webhook 丢失无 invoice 主动 poll 兜底；V免签监控 App down 期间的真实付款永久不可见（V免签侧根本不产生 notify），唯一面是 vmq_monitor_down page 告警，事后无人工 settle/补单 endpoint（钱包 credit 仅 internal 事件可达）。GAP-Q（webhook_failures 账本/有界重试/manual replay 工具）自标 P2 STILL-OPEN，MISSING_INTERACTIONS 自己承认『错配密钥会令全部真实支付静默失败』。(2) 对内——wallets.balance 是派生列，无周期校验 balance==Σcredit_ledger.delta、reserved==Σheld reservations 的审计任务。backend_eng_spec 告警 runbook 写『run reconcile』但 reconcile 本身无任何定义。评审维度直接问的『对账算法与周期』在文档中为空集。

**取证**: docs/diagrams/MISSING_INTERACTIONS.md §5 GAP-Q（P0-surface，建议 fix 未做）、MISSING_INTERACTIONS_v2.md L29/L59（STILL-OPEN，consciously deferred L1 P2）；docs/TECH_DESIGN.md L267（限流/重试死信=P2）；docs/services/payment/tech_design.md §7.1（后台 worker 仅 intent TTL sweep+payout poll+outbox relay，无对账 worker）、§7.2（仅 vmq_monitor_down/webhook_sig_invalid 告警）；docs/eng_spec/backend_eng_spec.md L323（runbook 引用 reconcile 但无定义）；全仓 grep 'reconcil|对账' 无任何周期任务/算法条目

<details><summary>对抗核查记录（confidence=high）</summary>

全仓 grep（reconcil/对账/审计/audit/replay/补单/poll/cron/周期）+ 精读后确认缺口属实，且语料多处自认。逐条反驳尝试均失败：(1) 语料中所有「对账」均指 webhook 到达时的内联金额匹配（docs/services/payment/tech_design.md §5/§6.2、diagrams/seq_webhook_reconcile.mmd），是被动响应式，不是周期拉取比对；§7.1 后台 worker 明列仅 3 个——intent TTL sweep、payout poll worker（仅出款轨）、outbox relay——无任何入账侧对账 worker，无 V免签订单列表拉取、无 BTCPay invoice 主动 poll。唯一疑似反例 PRICING_AND_BILLING.md §4 mermaid 里一个节点「poll TronGrid 监听入账」，但 L3 payment 设计已用 BTCPay webhook 轨取代（§6.2 入口只写 "webhook 入账"），且该节点无 worker 定义/周期/游标/API，远不到可实现程度。(2) SYSTEM_DESIGN.md 的 reconcile-sweeper（30s 周期）是 forge_commit_intents→skills 落库补偿，属锻造履约域，与资金无关。(3) 人工补单：ddd/diagrams/state_payment_v3.mmd 有 "mismatched --> settled : operator reconciles" 边、ADR-010 也只说 quarantine+manual reconcile 且明言 "operator reconcile UX 是 tuning/operational params"（即有意不定义）；eng_spec/api_spec.md payment 全部端点中无任何 operator settle/replay 端点，settled 唯一入口是 webhook。且该 operator 边只覆盖 mismatched（验签过但金额不符）；V免签监控端 down 期间的真实付款连 webhook 都不产生，intent 只会 TTL expired，无任何恢复面。(4) GAP-Q：diagrams/MISSING_INTERACTIONS_v2.md L29/L59 明文 "STILL-OPEN (consciously deferred, L1 P2)"、"v3 does NOT add a webhook_failures ledger / bounded-retry / alert-after-threshold / manual replay tool"。(5) 内部账本：account-wallet tech_design 只有行级 DB CHECK（INV-W1/W2）+ UNIQUE(account_id,ref_no)，无周期校验 balance==Σcredit_ledger.delta / reserved==Σheld 的审计 job。(6) backend_eng_spec.md §6.3 on-call 写 "run reconcile runbook"，但 eng_spec/handoffs.md L131 该 runbook 在 "runbooks_to_author"（待编写）清单里，仅一行注释 "reconcile then operator decision"，无算法无周期；be_spec_contract.yaml 无 reconcile 条目。现状说明：文档对此缺口是「诚实标记 + 有意延期」（quarantine 状态机、runbook 名字、GAP-Q 标注都在），但「提到 + 延期」不等于可照着实现——对账算法、周期、数据源、补单端点在全部语料中均为空集，无法驱动 codegen。

</details>

#### - [x] G-21 · 🟠 major · 热钱包余额记账模型缺失：payout preflight 判定依据、入金流水、并发 in-flight 预留均未定义

**缺什么**: payout（P1）preflight 要求『余额足』否则 failed(insufficient_hot_wallet)，但余额从哪来无模型：hot_wallet_ledger 只在 confirmed 写 debit 行（无充值/入金行，Σdelta 永远为负，不能当余额）；无 hot_wallet 余额表；PayoutProvider 端口只有 Sign/Submit/GetConfirmations/Rebroadcast 四方法，无 GetBalance；指标 hot_wallet_balance_usdt 的数据源未说明。且 in-flight payout（requested→broadcast 期间）无任何预留机制——确认前不 debit 的设计下，并发多笔 payout 都能通过 preflight，链上实际超付热钱包余额。TRON 能量手续费 gross/net 归属也标 TBD，直接影响 debit 金额与对账。P1 范畴可后置，但按现有契约 payout preflight 无法实现。

**取证**: docs/services/payment/tech_design.md L137-139/L568（preflight 余额判定）、§3.4 hot_wallet_ledger（仅 debit 行）、§5.3 PayoutProvider 四方法签名（无余额查询）、§9.3 #3（手续费 TBD）；docs/ddd/adrs/ADR-009（仅 'debit ledger row only on confirm'，无余额模型）；docs/ddd/repositories/repository_payout.yaml（无 hot wallet 查询方法）

<details><summary>对抗核查记录（confidence=high）</summary>

穷尽搜索后无法反驳，缺口属实。(1) preflight 余额判定无数据源：/Users/trine/windborne/docs/services/payment/tech_design.md L137/L529/L568、ddd/handoffs/handoffs_delta_v3.md L48、seq_payout.mmd 都要求 preflight 查热钱包余额，但 seq 图中该检查是 PAY->>PAY 内部自环，无 DB/链上查询参与者。(2) PayoutProvider 在三处定义（tech_design §1.6 L335-340 与 §5.3、ddd/repositories/repository_payout.yaml、ADR-009）一致只有 Sign/Submit/GetConfirmations/Rebroadcast 四方法，全语料 grep GetBalance/balanceOf/链上余额查询零命中。(3) hot_wallet_ledger（tech_design §3.4 L446-452、migration_plan §3.4）schema 注释明确 delta '代付为负'，ref_no=payout_no UNIQUE，无任何入金/credit 行定义，payment_db 表清单亦无余额表——Σdelta 恒非正确不能当余额。(4) 指标 hot_wallet_balance_usdt（tech_design L651/L661、backend_eng_spec L271 hot_wallet_low 告警）数据源全文未说明，引用的 runbooks/hot_wallet.md 文件不存在。(5) in-flight 预留：不变量 payout_no_debit_before_confirm（tech_design L149）明文 requested/signing/broadcast 不动热钱包余额，ADR-009 只否决 debit-at-requested 而未给预留替代；全语料 reserve/in-flight 均属 account credits 钱包或 forge 并发——并发多笔 payout 超付指控成立。(6) 手续费 TBD 由 tech_design §9.3 #3 与 PRICING_AND_BILLING.md §8 #9 双重确认。MISSING_INTERACTIONS_v2 虽标 GAP-Y RESOLVED-in-v3，但其解决范围仅状态机/失败分类/ACL/幂等，不含余额模型。最接近的两处反例均不构成覆盖：repository_payout.yaml acl_translation 暗示 insufficient_hot_wallet 可由 provider 错误翻译（与 preflight 先于 signing 的状态机顺序矛盾，且未定义 preflight 判据）；glossary_delta_v3 把 HotWallet 定义为链上余额（暗示查链，但端口无方法）。均为一句话级别提及，无法照着实现。现状：余额来源、入金记账、并发预留三项在 codegen 视角下全部缺失，按现有契约 payout preflight 无法实现；唯一可商榷处是严重度（P1 可后置 + 热钱包只放小额的运营缓解），而非缺口真实性。

</details>

#### - [x] G-22 · 🟠 major · 锻造扣费 commit↔产物落库一致性机制（at_most_one_charge 跨服务窗口）自标未回写，且 commit 锚点两套并存

**缺什么**: 『扣了 500 credits 但 skills 没落库 / 落了库但没扣费』这一资金一致性窗口的完整机制——forge_commit_intents 先行意图表、危险窗口 reconcile-sweeper（30s 周期、FOR UPDATE SKIP LOCKED 幂等补落）、崩溃点 P1-P7 恢复矩阵、真相源排序（account reservation 终态最高位）——只存在于 SYSTEM_DESIGN 叙事，其自己把 W1-W4（表 DDL/queued_at 列/2 个 internal 端点 schema/2 个 daemon）列为『codegen 硬前置、先回写再 codegen』；forge_commit_intents 在 MICROSERVICE_BACKEND_SCOPE 仅出现表名一行，全仓无 DDL，nailforge L3 schema 不含此表。同时计费 commit 锚点漂移：nailforge L3 画『pipeline 全步 ok→wallet.commit→落 skills』，FORGE_RUNTIME/agent_earth 锚到 engrave（土审通过即 commit），扣费触发点两说。另 reforge ≤3 轮 vs reservation TTL 的续约策略未拍板（agent_earth E5）：长锻造被 sweep 释放后成功 commit 撞 ErrResNotHeld，成功锻造不收钱还判失败。

**取证**: docs/SYSTEM_DESIGN.md L130（『W1–W4 doc 回写为 codegen 硬前置』）、L136/L147/L149（机制叙事）、L271（阻塞清单第4条）；docs/MICROSERVICE_BACKEND_SCOPE.md L229（仅表名）；docs/services/nailforge/tech_design.md L142（commit 在 pipeline 末）、L179（ErrResNotHeld→failed(ttl_release)）；docs/services/nailforge/forge_runtime/agent_earth.md（commit@engrave、E5 reforge×TTL 未拍板）

**部分缓解/反例**: /Users/trine/windborne/docs/services/nailforge/forge_runtime/agent_earth.md（§6.1 锚点迁移声明，仅部分反驳锚点子项）

<details><summary>对抗核查记录（confidence=high）</summary>

缺口属实，三个子点逐一核查均未找到实现级覆盖。(1) forge_commit_intents 机制：全仓 grep 仅 SYSTEM_DESIGN.md（叙事 L130-155）与 MICROSERVICE_BACKEND_SCOPE.md L229（ownership 清单一行表名）命中；migration_plan.md §6 forge_db 专章（L392-460）与 nailforge/tech_design.md §3 L3 schema（L204-306）均只有 forge_jobs/forge_steps/skills/outbox/idempotency_keys，无 forge_commit_intents DDL、无 skills_landed、forge_jobs 无 queued_at（该列全仓仅 SYSTEM_DESIGN 出现）；两 internal 端点（/internal/forge/:id/billing 与 /billing-state）仅在 MICROSERVICE_BACKEND_SCOPE L246-247 各一行用途（还带 "if billing is centralized here" 未定语气）、api_spec.md 与 nailforge tech_design §2.1 端点表均缺、无请求/响应 schema；P1-P7 矩阵本体全仓不存在仅两处引用；reconcile-sweeper 与 queued 放行器两 daemon 仅 SYSTEM_DESIGN 叙事。SYSTEM_DESIGN 自身 L130+L271 把 W1-W4 回写标为「codegen 硬前置/[阻塞]」，而最接近修复记录的 _CONSISTENCY_AUDIT.md（2026-06-09，F-01~F-13）完全未涉及此项（其 sources_walked 不含 forge_runtime 与 SYSTEM_DESIGN），MISSING_INTERACTIONS*/delta_v2/v3/be_spec_contract.yaml 亦无覆盖——回写确未发生。(2) commit 锚点：需一处 nuance——锚点归属并非全无裁决，agent_earth.md §6.1 明确文档化「锚点迁移 pipeline-commit→engrave-commit」、FORGE_RUNTIME.md L38 将 at_most_one_charge(commit@engrave) 列为 CANONICAL、SYSTEM_DESIGN 承重链亦锚 engrave；但 L3 codegen 主源 nailforge/tech_design.md L142/L179 未回写未标 superseded，仍写「pipeline 全步 ok→wallet.commit」，且 engrave 内定序两文档相反：agent_earth §2.3 写「①落 forge_db 定稿 ②触发 commit」而 SYSTEM_DESIGN L141 §2 硬钉「先 commit 后落 skills」并否决反序——按这两份文档 codegen 会生成相反的扣费/落库次序，漂移实质成立。(3) E5 reforge×TTL 续约：agent_earth L363/L428 标「待拍板」，SYSTEM_DESIGN L292 第 19 条仍为开放 [policy]（续约 vs 接受偶发 ttl_release 二选一未决，仅建议实测 p95 后 TTL 配 15-20m），account-wallet tech_design 无 renew 端点——未拍板属实。现状总结：机制设计本身在 SYSTEM_DESIGN 叙事层相当完整（事务形状/真相源排序/4 类应答处置矩阵都有），但表 DDL、列、端点 schema、daemon 规格、P1-P7 矩阵本体这些 codegen 直接依赖的工件确实全部缺位，属「叙事完成、工件未回写」的真缺口。

</details>


### 事件一致性

#### - [x] G-23 · 🔴 blocker · OrderFulfilled 载荷契约生产端与消费端直接冲突（F-06/F-11 未收口），钱路 codegen 无法两端对齐

**缺什么**: commerce 发 OrderFulfilled{kind=credits, amount_rmb}（折扣换算归 account），account-wallet 却声明消费 OrderFulfilled{kind=credits_pack, credits}（接收已算好的 credits）——kind 字面量与金额字段双重不一致。context_map E8 写 `credits?/amount_rmb?` 两可，ENGINEERING_LOGIC 还是第三种 `order.fulfilled[credits_pack, credits=N]`，platform 代码 events.go 是第四种（ProductKind 含 course/subscription_plan、无 kind=file/asset_ref，¥5000 nail_pack 履约根本无法表达）。SYSTEM_DESIGN ④ 第 6 条自标【阻塞】。不锁定单一 payload，充值入账消费者与 nail_pack 履约消费者无法生成。

**取证**: docs/services/commerce/tech_design.md §4.2/L326-329（发 kind=credits+amount_rmb、标'待 account 对齐'）；docs/services/account-wallet/tech_design.md L415（消费 kind=credits_pack+credits）；docs/context_map.md §2.1 E8（credits?/amount_rmb? 两可+F-06 注记）；docs/ENGINEERING_LOGIC.md L133；platform/internal/shared/events/events.go（旧 4 字段契约）；docs/SYSTEM_DESIGN.md L273（自标阻塞）。

<details><summary>对抗核查记录（confidence=high）</summary>

反驳失败，缺口属实。逐项核实：(1) 生产端 /Users/trine/windborne/docs/services/commerce/tech_design.md §4.2（L326-329 ★块）确实锁定 OrderFulfilled{kind=credits, account_id, amount_rmb}（credits 由 account 算）/{kind=file, asset_ref}，且表格行内还有"credits 由 account 算 或携 amount_rmb"的两可措辞；(2) 消费端 /Users/trine/windborne/docs/services/account-wallet/tech_design.md §4.2 IN（L415）声明消费 OrderFulfilled{kind=credits_pack, account_id, ref_no, credits}"接收已算好的 credits"，并在 ALN-3/§9 GAP-DISCOUNT-LOC 自承"归算位置 codegen 前待定"——kind 字面量与金额字段与生产端直接冲突，属实；(3) context_map.md §2.1 E8 为 credits?/amount_rmb? 双可选字段，未收口；(4) ENGINEERING_LOGIC.md L133 是第三种写法 order.fulfilled[credits_pack, credits=N]；(5) platform/internal/shared/events/events.go 是第四种（ProductKind=credits_pack/course/subscription_plan + Credits + DurationDays，无 kind=file/asset_ref，nail_pack 履约无法表达），属实。最强反例候选是 docs/eng_spec/api_spec.md §2 末注（L86-88，mtime Jun 10 11:40 为语料最新批次）：给出了单一 schema OrderFulfilled{account_id, kind, ref, amount_rmb?, asset_ref?} + credits_pack→kind=credits（account 按 amount_rmb 算）/ nail_pack→kind=file 的扇出映射，与 commerce 生产端及审计建议一致——生产端单看此处可实现。但它不足以反驳"两端对齐"缺口：a) 消费端 account-wallet tech_design 未回写，仍声明相反契约（接收已算好 credits + kind=credits_pack）；b) 同批次最新的 SYSTEM_DESIGN.md §④ A.6（L273 附近）仍把"OrderFulfilled{kind=credits} 的 credits 由 account 算、commerce 只传 amount_rmb（F-11）"列为【阻塞】级待用户拍板项，即语料自身最新状态承认未锁定；c) /Users/trine/windborne/docs/services/_CONSISTENCY_AUDIT.md F-06/F-11 行动表"是否已修"列均为"否"，且 be_spec_contract.yaml 与 ddd_contract*（含 delta_v3）均无 OrderFulfilled 事件 schema，MISSING_INTERACTIONS_v2.md 的 RESOLVED 记录不含此项；d) eng_spec 层内部也仍有漂移（backend_eng_spec.md L296、eng_spec/handoffs.md L86 写 OrderFulfilled(credits_pack)，handoffs.md L117 还残留 CourseGranted|SubscriptionGranted 消费方）。现状评价：收口方向已在三处一致写明（审计 F-11 建议、commerce ★块、api_spec 注），方案本身不缺设计，缺的是把这一裁定回写到消费端 tech_design / context_map / ENGINEERING_LOGIC / events.go 并在某个单一权威 schema（ddd_contract 或 be_spec_contract）中锁定——在此之前，充值入账消费者与 nail_pack 履约消费者的 codegen 两端无法保证对齐，评审者判断成立。

</details>

#### - [x] G-24 · 🔴 blocker · 域事件的 NATS subject 映射与 JetStream 流/consumer 拓扑完全未定义，事件接线层无法开写

**缺什么**: 全套文档没有任何一处给出：①E1-E25 每个事件的 wire subject（SYSTEM_DESIGN 给了规约 type=PascalCase + subject=dotted svc.aggregate.event 并要求'显式映射'收口 F-07，但映射表从未登记；全库唯一具体 subject 只有遗留的 payment.settled/order.fulfilled 和 forge.jobs(.dlq)）；②JetStream stream 定义（stream 名、subject 绑定、retention/storage/replicas 一个都没有，ADR-004 声称 stream_per_aggregate_ordered 却无 stream-per-aggregate 的命名与建流规约）；③约 10 条域事件消费边（commerce←PaymentSettled/PaymentIntentExpired、account←OrderFulfilled、entitlement←OrderFulfilled、nailforge←CreditsReleased 等）的 durable name、AckPolicy、AckWait、MaxDeliver、重投退避——只有 forge.jobs 工作队列有完整配置（durable pull/AckExplicit/AckWait=90s/MaxDeliver=5/DLQ）。6 个服务各自 codegen 若各拍各的，subject/stream 必然对不上。

**取证**: 查过 docs/SYSTEM_DESIGN.md L109/L233（仅规约句，无映射表）；docs/context_map.md §2.1 注记（F-07 漂移自认）；docs/MICROSERVICE_BACKEND_SCOPE.md §4.2（仅 forge.jobs 有 consumer 配置）；docs/TECH_DESIGN.md L195（域事件仅一句'ack/nak/退避重试'）；docs/ddd/adrs/ADR-004（stream_per_aggregate_ordered 声明无机制）；全 docs grep 'stream name/streams:/durable' 无域事件流定义；6 个 services/*/tech_design.md §4 事件表均只列 IN/OUT 不给 subject/consumer 配置。

<details><summary>对抗核查记录（confidence=high）</summary>

反驳失败，缺口属实。全语料检索（subject/stream/durable/AckWait/MaxDeliver/retention/replicas/映射等关键词 + 精读全部候选修复点）确认三个子缺口均无实现级覆盖：① E1-E25 的 wire subject 映射表不存在——docs/context_map.md §2.1 事件目录五列（事件/生产者/载荷/消费者/幂等键）唯独无 subject 列且自认 F-07 漂移"需统一"；docs/SYSTEM_DESIGN.md L109/L233 仅给命名规约句和唯一例子"forge.skill.forged 等"，承诺的"显式映射"从未登记；全库具体 subject 只有遗留 payment.settled/order.fulfilled 和 forge.jobs(.dlq)。② JetStream stream 定义为零——ADR-004 L19 与 ddd/ddd_contract_delta_v3.yaml L114 的 stream_per_aggregate(_ordered) 均为语义断言，无 stream 名/subject 绑定/retention/storage/replicas/建流规约；SYSTEM_DESIGN L294 的 retention 是 outbox 表行保留，与流无关。③ 约 10 条域事件消费边无 consumer 配置——durable/AckWait/MaxDeliver 全库实配仅 forge.jobs 工作队列（MICROSERVICE_BACKEND_SCOPE.md §4.2 + SYSTEM_DESIGN L112/L290）；TECH_DESIGN.md §5 确为一句"ack/nak/退避重试"；6 个 services/*/tech_design.md §4 与 backend_eng_spec.md 操作表只到"internal (PaymentSettled consumer)"语义层。MISSING_INTERACTIONS_v2.md C8 的 RESOLVED-in-v3 仅收口 ordering/causation 语义，非接线拓扑；eng_spec/handoffs.md 仅"bus: nats_jetstream"一行。旁证：platform/internal/shared/events/events.go 只有 payment.settled/order.fulfilled 两个常量（恰是 F-07 判为漂移的 dotted 旧形），platform/internal/shared/bus/bus.go 用 core NATS QueueSubscribe 而非 JetStream durable consumer——骨架代码与 ADR-004/SYSTEM_DESIGN 声明已经实际错配，印证 6 服务各自 codegen 必然对不上。现状说明：语料并非一无所有——事件目录、命名规约、各边幂等语义、ordering 断言、forge.jobs 全配置都齐，缺的恰好是把这些落到 NATS 线上的那一层（subject 注册表、stream 拓扑、per-edge consumer 配置），该层无任何文档可照抄实现。

</details>

#### - [x] G-25 · 🟠 major · outbox relay 只有一句话规格：轮询/批量/失败退避/多实例并发/发布顺序机制全缺，per-aggregate 有序声明无落地路径

**缺什么**: 所有文档对 relay 的描述都止于'扫 sent_at IS NULL → 发 NATS → 标 sent_at'。缺：轮询间隔、批量大小、NATS 发布失败的退避与是否阻塞后续行（若失败跳行，ADR-004 承诺的 per-aggregate 有序即被破坏——而 ix_outbox_unsent 索引只按 occurred_at，无 (aggregate_id, occurred_at)）、多副本 relay 的并发控制（FOR UPDATE SKIP LOCKED?）、发布-标记两步崩溃窗口的 JetStream 去重约定（Nats-Msg-Id=event_id 只在 forge.jobs 写明，域事件未写）。MICROSERVICE_BACKEND_SCOPE 还留'one per service or embedded in each service'两可。实现时每个服务都要现场拍板这套语义，且拍错会无声破坏有序承诺。

**取证**: docs/eng_spec/migration_plan.md §1.8（仅表 DDL+索引）；docs/services/{commerce,payment,nailforge,account-wallet}/tech_design.md（各一句 relay 描述，commerce §4.3/payment L644/nailforge L453）；docs/MICROSERVICE_BACKEND_SCOPE.md L52（部署形态两可）+L341（Nats-Msg-Id 仅 forge_id）；docs/diagrams/data_interaction_doc.md §4（同样三步话术）；docs/ddd/ddd_contract_delta_v3.yaml L114（有序声明）。监控面（outbox_lag>100、oldest>5min 告警、operator retry）有，机制面没有。

<details><summary>对抗核查记录（confidence=high）</summary>

反驳失败，缺口属实。全语料 grep（SKIP LOCKED/FOR UPDATE/interval/batch/backoff/轮询/退避/Nats-Msg-Id/dedup/stream_per_aggregate）+ 精读后确认：(1) relay 规格在所有出现点均为同一句三步话术——commerce tech_design §4.3 L332、payment L644、nailforge L453、account-wallet L373、entitlement L127、data_interaction_doc §4、deployment_topology.mmd——轮询间隔/批量/退避/跳行语义/多副本并发全部缺失；(2) 全语料唯一 FOR UPDATE SKIP LOCKED（SYSTEM_DESIGN.md L149）属 forge_commit_intents sweeper 与 relay 无关；(3) 三处"运行期 policy 待定参数"清单（design_doc_delta_v3 L280、eng_spec/handoffs.md L189、MISSING_INTERACTIONS_v2 L61）均不含 relay 参数，连诚实推迟都没覆盖它；(4) 有序声明（ddd_contract_delta_v3 L114、ADR-004 L33）确无落地路径：无域事件 subject/stream 设计，六库 ix_outbox_unsent 均只按 (occurred_at)；Nats-Msg-Id 全语料仅 MICROSERVICE_BACKEND_SCOPE L341 的 forge.jobs（=forge_id），域事件发布端去重约定缺失；(5) 语料自证：entitlement/tech_design.md T-4 (L453) 明写 outbox relay "design-level only，需 relay/poller 实装"并列入 top_3_fixes；(6) platform Go 骨架零 relay 代码；(7) 附加实证：entitlement outbox 用 published_at/ix_outbox_unpublished，其余服务用 sent_at/ix_outbox_unsent，表结构已发生评审者预言的"每服务各自拍板"漂移。现状说明：监控面（outbox_lag>100 告警、operator retry 幂等 by event id）和消费端幂等键体系确实完备且三层一致（_CONSISTENCY_AUDIT A5），但发布端机制面（relay 语义本体）无任何文件达到可照着实现的程度。

</details>

#### - [x] G-26 · 🟠 major · 域事件消费失败无终点：重投上限耗尽后的 DLQ/毒丸处理/告警面完全未定义

**缺什么**: 仅 forge.jobs 工作队列定义了 DLQ subject（forge.jobs.dlq, MaxDeliver=5）；webhook 死信 GAP-Q 被显式 defer 到 P2（且那是 HTTP 回调侧）。但域事件消费者（如 commerce 消费 PaymentSettled、account 消费 OrderFulfilled）遇到毒丸载荷（schema 不符/反序列化失败/非幂等冲突报错）时：MaxDeliver 本身未定义→默认无限重投堵塞 durable consumer；也没有任何 dlq subject、dead-letter 表、advisory 监听或'消费失败'告警指标（现有 8 条告警只有 outbox_lag，覆盖生产侧积压不覆盖消费侧卡死）。一条坏 OrderFulfilled 会无声卡死整条履约 saga 且无告警面。codegen 时必须现场发明这一层。

**取证**: docs/MICROSERVICE_BACKEND_SCOPE.md §4.2（DLQ 仅 forge.jobs）；docs/SYSTEM_DESIGN.md L112/L290（MaxDeliver=5 只锚 work-queue）；docs/eng_spec/backend_eng_spec.md §5.4 告警表（grep 仅 outbox_lag，无 consumer 失败项）；docs/diagrams/MISSING_INTERACTIONS_v2.md GAP-Q（明确只覆盖 webhook 且 STILL-OPEN/P2）；全 docs grep 'nak|MaxDeliver|dead-letter' 域事件侧零命中；platform/internal/shared/bus/bus.go（handler 出错仅记日志即丢，注释指向的 README 不存在）。

<details><summary>对抗核查记录（confidence=high）</summary>

全语料多轮 grep（dlq/dead-letter/MaxDeliver/毒丸/poison/死信/nak/redeliver/消费失败/对账/看门狗）+ 精读命中文件后反驳失败，缺口属实。评审者证据逐条核实：(1) MICROSERVICE_BACKEND_SCOPE.md §4.2 L339-345 的 MaxDeliver=5+forge.jobs.dlq 仅锚工作队列，§4.1 域事件表无消费失败策略列；(2) SYSTEM_DESIGN.md L112/L115/L290 的 MaxDeliver/DLQ/poison 全在 forge work-queue 恢复矩阵语境，L171 的毒丸→dead-letter 属记忆系统 backfill；(3) backend_eng_spec.md §5.4 告警表 8 条中事件链路仅 outbox_lag（生产侧积压），§5.3 只要求 nats_consume 追踪 span，无任何消费失败指标/告警；(4) MISSING_INTERACTIONS_v2.md GAP-Q 确为 webhook(HTTP 回调)侧且 STILL-OPEN/P2；(5) platform/internal/shared/bus/bus.go L43-52 handler 出错仅记日志即丢消息，注释指向的 README 不存在，且用 core NATS QueueSubscribe 连 JetStream durable consumer 都未建。最接近的反例均不够实现级：TECH_DESIGN.md L195 仅一句「ack/nak/退避重试，处理失败重投」（无上限、无 DLQ subject、无终点），且同文 L267 把「限流/重试死信」显式列为 P2；ddd_contract_delta_v3.yaml L112-117 的 out_of_order_guard 只解乱序竞态（前置未到→not-ready/202），不解毒丸/重投耗尽；ADR-004 与各 L3 tech_design 的重投幂等 no-op 只解重复投递不解持续失败；_CONSISTENCY_AUDIT.md F-01~F-11 也未覆盖此项。履约 saga 无 paid-but-unfulfilled 对账 sweep，坏 OrderFulfilled 确会无声卡死且无告警，codegen 时需现场发明域事件消费侧的 MaxDeliver/DLQ/告警层。

</details>

#### - [x] G-27 · 🟠 major · 事件 payload 无权威 schema：字段命名风格不统一、可选字段两可、E26/E27 与 SkillForged 扩展未登记

**缺什么**: 事件契约的最细粒度就是 context_map §2.1 的'关键载荷'列（如 `{accountId, reservationId, amount, refNo, kind?}`），没有任何 per-event 的字段名/类型/必选性权威定义（JSON 字段是 camelCase 还是 snake_case 也无规约：文档混用 orderNo/order_no，platform events.go 用 snake_case）。SYSTEM_DESIGN 水域宣布的 DeliverableUpgraded(E26)/BackfillExhausted(E27) 及 SkillForged payload 扩 doc_status/bundle_state，自标'补登 context_map §2.1'但 context_map 止于 E25、MICROSERVICE_BACKEND_SCOPE §4.1 也无。EventMetadata 五字段和版本化策略（加字段兼容/改语义升 version 双发）倒是定义清楚了——但没有 schema 就没有可校验的版本基线，契约测试 fail_on_drift 无 golden 可比。

**取证**: docs/context_map.md §2.1（载荷仅关键字段+? 标记）；docs/MICROSERVICE_BACKEND_SCOPE.md §4.1（同粒度，无 E26/E27）；docs/SYSTEM_DESIGN.md L177/L297（E26/E27 登记欠账自认）；docs/ddd/ddd_contract.yaml L23-25（版本化策略已有）；docs/eng_spec/handoffs.md L115（metadata_required 五字段）；platform/internal/shared/events/events.go（snake_case + 过期字段集）。

<details><summary>对抗核查记录（confidence=high）</summary>

反驳失败，缺口属实。全语料核查结论：(1) 事件 payload 的最细粒度确实只有「关键载荷」花括号清单——docs/context_map.md §2.1（E1-E25, camelCase）和各 services/*/tech_design.md §4 事件表（payment/nailforge/commerce 用 snake_case，account-wallet 用 camelCase），无类型、无必选性定义，且同一事件在不同文档字段风格冲突（如 SkillForged: context_map E23 camelCase vs nailforge tech_design L321 snake_case；OrderFulfilled.kind: context_map 的 {credits,file} vs account-wallet §4.2 的 credits_pack）。(2) 全语料无任何 JSON 字段命名规约；_CONSISTENCY_AUDIT.md F-07 只裁决事件名 dotted vs PascalCase（且回写未执行），未触及 payload 字段命名。(3) E26/E27 仅存在于 SYSTEM_DESIGN.md L163-177/L224/L297，自认「补登 context_map §2.1」未执行；context_map §2.1 止于 E25，MICROSERVICE_BACKEND_SCOPE.md §4.1 止于 SkillForged 且无 payload 列；SkillForged 的 doc_status/bundle_state 扩展未回填到 nailforge tech_design 或 context_map。(4) 契约测试侧 backend_eng_spec §6.1 的 json_schema_validation 仅针对 REST DTO，handoffs 的 domain_event_assertion_fixture 只断言 metadata 五字段+saga 顺序+过去式命名，无 per-event payload golden。(5) platform/internal/shared/events/events.go 确为 snake_case + dotted subject + 已 descope 的 course/subscription 字段，与文档三方互斥。现状说明：服务 tech_design §4 表比 context_map 略细（含触发条件、枚举约束如 reason∈{...}、消费方），版本化策略(ddd_contract.yaml L23-25)和 EventMetadata 五字段已定义清楚，但这些都不构成可校验的 per-event schema 基线——codegen 时每个事件的字段名大小写、类型、必选性都需要人为裁决，缺口成立。

</details>

#### - [x] G-28 · 🟠 major · saga 补偿两处残洞：建意图失败的悬挂 placed 单补偿未拍板；intent 过期后迟到付款的 grace window 机制未落到 schema/用例

**缺什么**: ① commerce 下单链：本地 tx 落 Order+OrderPlaced 后、tx 外同步调 payment 建意图失败时，文档写'补偿置 expired 或交 TTL sweep'（两可），§7 把该补偿 sweep 标'（可选）'且无 TTL 值——此时 payment 侧根本没有 intent，永远不会发 PaymentIntentExpired，placed 单将永久悬挂，无人拍板谁来收尸。② 过期后迟到付款：diagrams 注记'released tail 在 grace window 内不复用、迟到 webhook 按 intentId 拒绝而非按金额'，但 payment L3 参考实现 Expire() 立即 p.lock.release() 回池、amount_locks 表无 grace 状态/列、Settle/Quarantine 对 expired 一律 ErrIntentTerminal——真钱已付却无入账也无 quarantine 行，机制只存在于图注，未落任何表结构或用例行。

**取证**: docs/services/commerce/tech_design.md L191（'建意图失败则补偿置 expired 或交 TTL sweep'两可）/L397/L440/L457（sweep 标可选）；docs/diagrams/raw_source/state_order_v2.mmd L26 与 seq_recharge_v2.mmd L87（grace window 仅图注）；docs/services/payment/tech_design.md L250-264（Expire 立即 release 槽）/L238-248（Quarantine 在 expired 态返回 ErrIntentTerminal）/§3 amount_locks DDL（无 grace 字段）；docs/eng_spec/backend_eng_spec.md §4（payment_intent_service 用例表无迟到回调用例）。

**部分缓解/反例**: docs/services/payment/tech_design.md §2.1/§6.2（webhook 凭 provider+provider_ref 定位 intent 而非纯金额，部分缓解②的错单结算风险，但不构成完整覆盖）

<details><summary>对抗核查记录（confidence=high）</summary>

两个子缺口经全语料 grep + 精读均无实现级覆盖，缺口属实。① 建意图失败的悬挂 placed 单：commerce/tech_design.md §2.1(L191)与§6.3 均为「补偿 expire 或 TTL sweep」两可，§7.1④ sweep 标（可选）且无 TTL 值；决定性证据是同文件 §9.1 TBD 表(L523)自己承认「靠 TTL sweep 还是同步补偿 expire？具体 TTL/sweep 周期 = 运维调参 TBD（P1）」——文档自认未拍板。migration_plan.md orders 表无 expires_at 列、无 placed 状态 sweep 索引；backend_eng_spec §4.3 commerce 用例表只有 PaymentIntentExpired 驱动的 expire_order，无补偿用例。GAP-S 修复（ADR-010/delta_v3 §4/MISSING_INTERACTIONS_v2）只覆盖 intent 已存在的 TTL 过期链，建意图失败时无 intent，PaymentIntentExpired 永不发出，placed 单确实永久悬挂。② grace window 仅存于 state_order_v2.mmd L23-27 与 seq_recharge_v2.mmd L87 两处图注：payment §3.2 amount_locks DDL 仅 held|released 无 grace 态/列；§1.2 分配规则「SELECT 未占用最小 δ」使刚释放尾数可立即复用；ADR-010 反而写明「Expired intents free slots, keeping the pool flowing」，与图注矛盾。§6.2 webhook 对账流程图无 expired 分支；L3 参考实现 Settle/Quarantine 对 expired 一律 ErrIntentTerminal，handler 对此返回什么未定义（V免签不返 success 会无限重投，返 success 则真钱静默无记录无 quarantine 行）；backend_eng_spec §4.4 与 payment §7.3 测试表均无迟到回调用例；intent TTL 值被 ADR-010/backend_eng_spec §384/eng_spec/handoffs §188 一致推迟为运行时调参。唯一找到的部分缓解是 webhook 按 provider_ref 而非纯金额定位 intent（实现了图注 OR 的「按 intentId 拒绝」半边，结构上防止迟到款错结到复用尾数的新 intent），但拒绝后的资金处置完全空白，且该缓解依赖 V免签服务端自身按金额匹配的状态，文档未论证——不足以推翻缺口。现状：两点都「提到了」但停留在两可句/图注层面，未落到可照着实现的 schema、用例行或测试规格。

</details>


### 可观测运维

#### - [x] G-29 · 🟠 major · 可观测后端栈（Prometheus/Loki/Alertmanager/OTel Collector）与 /metrics 暴露通道完全没有部署设计

**缺什么**: 全部告警规则是 PromQL、日志去向写 stdout→loki、collector 写 prometheus/OpenTelemetry、告警通道写 pagerduty/slack，但没有任何文档定义：各服务 GET /metrics 端点（api_spec 全量端点表里没有）、Prometheus 抓取配置、Loki/Alertmanager/OTel Collector 这些组件部署在哪（compose 清单和基础设施表都不含它们）、OTLP/Loki 端点的环境变量名。`up{job="vmq_monitor"}==0` 这条 page 级告警隐含手机上监控 App 要有 exporter/心跳上报机制，但该机制只写'复用你已有的 watchdog 模式'一句。SYSTEM_DESIGN 空域写'告警复用控制面 Alertmanager 不新建'，可控制面 Alertmanager 本身从未被规划。另有指标命名跨文档漂移需收口：payment_quarantine_total(backend_eng_spec §5.2) vs payment_mismatches_total(MICROSERVICE_BACKEND_SCOPE §7.1)、forge_deepseek_cost_yuan_total(同§7.1) vs forge_deepseek_cost_usd(nailforge §7.2)、wallet_reserve_total vs wallet_reservations_total{kind,result}——CI 门 o11y_config_validate 要求'每端点有 metric+alert'，没有唯一权威清单无法实现。codegen 写出的指标/告警将无处落地、无从校验。

**取证**: 查过 backend_eng_spec.md §5.1-5.5(L237-282，写到 PromQL 草图+channel 为止)、§6.3(L319-321 o11y_config_validate)；TECH_DESIGN.md §8(L222-228，compose 仅 postgres+nats+5服务+web)；MICROSERVICE_BACKEND_SCOPE.md §2.2 基础设施表(L54-62 无观测组件)、§7(L393-431)；api_spec.md 全文 grep 无 /metrics、/healthz；services/payment/tech_design.md L651/L662；nailforge/tech_design.md §7.2；SYSTEM_DESIGN.md L203；全仓 grep '/metrics' 零命中。

<details><summary>对抗核查记录（confidence=high）</summary>

反驳失败，缺口属实。系统性核查全部语料后：(1) /metrics 路径全仓零命中，api_spec.md 无观测端点，仅 TECH_DESIGN.md L226 与 gateway tech_design L353 各一句 /healthz；(2) TECH_DESIGN §8 L222 compose 清单确仅 postgres+nats+5服务+web，MICROSERVICE_BACKEND_SCOPE §2.1/2.2 进程表与基础设施表、deployment_topology.mmd（ops 受众部署图）均无 Prometheus/Loki/Alertmanager/OTel Collector 节点，backend_eng_spec §5.2/5.3 的 'collector = prometheus / OpenTelemetry' 仅为意图短语；(3) Alertmanager 全仓唯一命中是 SYSTEM_DESIGN.md L203 '告警复用控制面 Alertmanager 不新建'，而该控制面 Alertmanager 从未被任何文档规划，L205 还声明'不新建告警系统/监控'，引用悬空坐实；(4) platform/internal/shared/config/config.go 全部 env 仅 HTTP/DB/NATS/服务URL/VMQ/BTCPay，无任何 OTLP/Loki/metrics 环境变量，文档侧亦无；(5) up{job="vmq_monitor"}==0 隐含的手机监控 App exporter 机制全仓只有 TECH_DESIGN L227 '复用你已有的 watchdog 模式'一句，SYSTEM_DESIGN L203 的 watchdog/heartbeat 是记忆系统容器看护（文件 mtime 派生），属另一套机制不能覆盖；(6) 指标漂移确认且更多：payment_quarantine_total{kind} vs payment_mismatches_total{provider,mismatch_kind}(SCOPE L406)、forge_deepseek_cost_yuan_total counter(SCOPE L409) vs forge_deepseek_cost_usd histogram(nailforge L465/agent_fire L306，连币种和指标类型都不一致)、wallet_reserve_total vs wallet_reservations_total{kind,result}(SCOPE L402)，另发现 forge_token_gate_rejected_total(nailforge L476) vs forge_token_gate_rejections_total{reason}(SCOPE)，_CONSISTENCY_AUDIT.md 无观测条目未收口；(7) 修复记录排查：MISSING_INTERACTIONS/_v2、design_doc_delta_v2/v3、ddd_contract_delta*、migration_plan 观测关键词零命中，be_spec_contract.yaml L212-213 的 check_o11y_complete.py 仅是 CI 门引用且无权威指标清单可校验。现状说明：'发什么'（指标名/PromQL草图/severity/runbook路径/channel/SLO/PII红线）写得相当完整，缺的是整条落地通道（暴露端点、抓取配置、组件部署、env 配置、指标权威清单），codegen 确实无处落地。

</details>

#### - [x] G-30 · 🟠 major · 部署方式自相矛盾且 compose 内容清单不完整：单机 compose 与 k8s canary 两套话术并存

**缺什么**: TECH_DESIGN §8 compose 一行写'postgres + nats + 5 服务 + web'（与 6 服务+forge-worker+outbox-relay 共 8 个进程的权威清单不符，也不含观测栈）；backend_eng_spec §6.3 与 handoffs §3 的回滚命令是 `kubectl rollout undo deploy/<svc>`，括号补'(compose: re-tag prior image)'，payment tech_design §7.4 同样两可（'compose 起步、k8s-ready'）。canary [1,5,25,50,100] 百分比流量步进 + auto_rollback 需要流量切分器/LB/多副本，单机 docker-compose 下没有任何实现路径设计（gateway 前是否有 nginx/caddy、TLS 终结在哪也全文未提）。V免签服务端(vmqphp 自托管 PHP)与 BTCPay Server(自托管)本身是必须部署的组件，文档只有 API 契约没有部署归属。仓库无 docker-compose.yml/Dockerfile/Makefile（TECH_DESIGN §8 引用它们但全是待生成），README 快速开始还是单二进制 `go run ./cmd/server`。codegen 部署工件前必须先裁决：单机 compose 究竟跑哪些容器、canary 是否降级为'停机换镜像+15min 回滚窗'。

**取证**: 查过 TECH_DESIGN.md §8(L218-229)、§11(L265)；MICROSERVICE_BACKEND_SCOPE.md §2.1-2.2(L41-62，8进程+5基础件，最完整)；backend_eng_spec.md §6.3(L310-321)；handoffs.md §3 canary_and_rollback(L151-160)；payment/tech_design.md §7.4(L682-686)；nailforge/tech_design.md §7.1(L450-456)；find 全仓无 compose/Dockerfile/Makefile/.env 文件；README.md 快速开始与之冲突（簇地图已标）。

<details><summary>对抗核查记录（confidence=high）</summary>

反驳失败，缺口属实。逐点核查：(1) compose 清单矛盾实锤——TECH_DESIGN.md L222 写"postgres+nats+5 服务+web"，与 MICROSERVICE_BACKEND_SCOPE.md §2.1 L43-52 的 8 进程权威清单(含 forge-worker、outbox-relay)及 §2.2 基础件(Object store/Secret store/DeepSeek relay)不符，全语料无第三处裁决。(2) canary 无 compose 实现路径——backend_eng_spec §6.3、handoffs §3、account-wallet/payment/gateway 三个 L3 共五处要求 [1,5,25,50,100] 步进+auto_rollback，be_spec_contract.yaml L199-215 的 pre-deploy-canary.sh 硬闸还强制 deploy/canary.yaml 含该步进否则 BLOCK，但 grep 蓝绿/replica/traffic split/weight 全仓无任何流量切分/多副本/降级裁决设计。(3) 部署工件零存在——find 全仓无 docker-compose.yml/Dockerfile/Makefile/.env，ARCHITECTURE L107-111 引用的 deploy//Makefile/Dockerfile 全是待生成；README L57 快速开始 `cd platform && go run ./cmd/server` 与微服务模型冲突，且 platform/ 骨架连 cmd/ 目录都没有。(4) V免签/BTCPay 部署归属缺失——external_systems.mmd L23-24 承认 "V免签 monitor App + server"/"BTCPay server" 存在，但 deployment_topology.mmd 把它们画成外部虚线系统，MICROSERVICE_BACKEND_SCOPE §2.2 只列密钥不列部署单元，vmqphp PHP 服务端与 BTCPay Server 跑在哪全语料零设计。(5) 修复记录未触及——_CONSISTENCY_AUDIT F-01~F-13 全是领域/契约漂移，最接近的 F-09 只关于拓扑图陈旧；MISSING_INTERACTIONS v1/v2、ddd delta_v2/v3、全部 ADR 均无部署维度修复；观测栈(prometheus/loki/Alertmanager/OTel)只作为采集器名出现于 backend_eng_spec §5，从未进入任何部署清单。两处微小修正不改变结论：(a) TLS 终结并非"全文未提"——services/gateway/tech_design.md §5.1 L251 有一行 "terminate TLS + parse bearer token"，即 gateway 自终结 TLS，但无证书管理/ACME/前置代理设计，属"只有一句话"不算覆盖；(b) deployment_topology.mmd header 已标 "v0.2 CORRECTED"(评审者引 context_map L64 称其陈旧略过时)，但该图仍无 forge-worker/outbox-relay 独立节点、无 forge_worker_db、无观测栈，是示意图非部署清单。codegen 部署工件前确需先裁决 compose 容器闭集与 canary 降级策略。

</details>

#### - [x] G-31 · 🟠 major · .env 全量配置清单不存在：TECH_DESIGN 引用了不存在的 §config，调参项全部 deferred 且无键名无默认值

**缺什么**: TECH_DESIGN §8 配置行写'环境变量 + .env（§config）'，但全文（§0-§12）没有 §config 章节。最接近清单的是 handoffs §3 secrets_to_provision（约10项，仅密钥类）和骨架 config.go（仅 4 服务 URL+V免签/BTCPay 键），两者变量名还不一致（VMQ_COMM_KEY vs VMQ_KEY）。缺失：DeepSeek key 池（MICROSERVICE_BACKEND_SCOPE §2.2 把 'DeepSeek relay key pool' 列为必需基础件，但无任何变量命名/池结构/轮换配置）、forge/nailforge/discovery 服务地址、JWT 算法与密钥分发（gateway 标 TBD）、OTel/Loki 端点、日志级别、trace 采样率。更要命的是 handoffs §4 残差4明示一批运行时调参（intent TTL、δ 槽池大小、payout 确认阈值+重广播退避、nonce TTL、download Retry-After、recall 熔断阈值）全部 deferred，'本簇没给任何默认值'——codegen 必须现场发明配置键名+占位默认值，每个服务都会撞到。

**取证**: 查过 TECH_DESIGN.md L225 引用 §config + 全文标题清单(L1-280)确认无该节；handoffs.md §3 secrets_to_provision(L166-170)、§4(L188-189)；platform/internal/shared/config/config.go 全文(60行，4服务+支付键，无 JWT/对象存储/DeepSeek/OTel)；MICROSERVICE_BACKEND_SCOPE.md §2.2(L61)；nailforge/tech_design.md §7.1 运行期配置行(L456，'TBD 项见 §9')；payment/tech_design.md L771。

<details><summary>对抗核查记录（confidence=high）</summary>

逐项核实，缺口属实，无任何文档达到「可照着实现」的覆盖度：(1) /Users/trine/windborne/docs/TECH_DESIGN.md L225 确实写「环境变量 + .env（§config）」，但全文标题清单（§0-§12+来源）无 §config 节，是悬空引用。(2) 最接近清单的两处确认且互相矛盾：docs/eng_spec/handoffs.md §3 secrets_to_provision（L166-170，仅 10 项密钥类：VMQ_COMM_KEY/BTCPAY_*/TRON_HOT_WALLET_PRIVATE_KEY/JWT_SIGNING_KEY/DB_DSN_<svc>/NATS_URL/OBJECT_STORE_CREDS/MEMORY_ENDPOINT/WM_ENDPOINT）与 platform/internal/shared/config/config.go（VMQ_KEY、4 服务 URL、BTCPay 键）变量名确实不一致（VMQ_COMM_KEY vs VMQ_KEY），config.go 也无 JWT/对象存储/DeepSeek/OTel/nailforge/forge-worker/discovery 任何键。(3) DeepSeek key pool 全语料仅 MICROSERVICE_BACKEND_SCOPE.md L61 一行「key pool, rate limits, retry/backoff, cost accounting」，grep DEEPSEEK_API/DEEPSEEK_KEY/key_pool/轮换 无任何变量命名、池结构或轮换配置。(4) JWT 算法+密钥分发确认 TBD：services/gateway/tech_design.md §9 #1 标 TBD，SYSTEM_DESIGN.md 待决项 1 标 [阻塞]。(5) handoffs.md §4 残差 4 原文确认「Tuning params deferred to runtime config — intent TTL, amount-slot pool size, payout confirmation threshold + rebroadcast backoff, nonce TTL, download Retry-After, recall breaker thresholds」，各服务 L3 同步确认无默认值（account-wallet §8「nonce TTL 具体值 runtime 配置」、entitlement §4「Retry-After 秒数 policy 非常量见 §9 TBD」、payment §9.3 #2「运行时调参未定」、gateway §9 #2 限流阈值 TBD）。(6) 额外佐证：根 README.md 快速开始写 `cp .env.example .env`，但 find 全仓无任何 .env* 文件，也无 docker-compose/Makefile——连 README 引用的配置模板都不存在。需如实说明的现状（不构成反驳）：少量散点默认值确实存在——backend_eng_spec.md §7.5 给了 log level 默认 INFO、stdout→loki、OTel collector、sample_rate prod 0.1/debug 1.0；nailforge/tech_design.md §7.1 L456 与 FORGE_RUNTIME.md §7.3 给了 reservation TTL 10m、首免 1 次、签名 URL TTL 10m、L0 重试 2-3（但 token 闸值/earth 模型仍 TBD）。故评审者「日志级别、采样率缺失」「调参项全部无默认值」两个子句轻微夸大；但这些散点均为 spec 级叙述，无一处给出环境变量键名，更无全量 .env 清单，codegen 仍须现场发明配置键名——核心缺口成立。

</details>

#### - [x] G-32 · 🟠 major · 数据库备份只有'破坏性迁移前冷备'一条规则，例行备份与恢复流程完全缺失

**缺什么**: 现有备份设计只覆盖两个场景：(1) migration_plan §8/account-wallet §534/payment §498——触及 credit_ledger/wallets/金额行的破坏性 contract 迁移前冷 pg_dump 到 backups/<db>_<ts>.dump 留 30 天；(2) agent_void §4——记忆系统存量操作前停容器冷备份。但作为单机收款站点，没有任何文档定义：6 个业务库的例行备份计划（每日 pg_dump 或 WAL 归档、cron/调度归属）、备份的异地/外部介质存放（'异地+加密'仅在 SYSTEM_DESIGN L201 为记忆库设计，业务库无）、恢复流程 runbook（handoffs §3 的 9 个 runbook 没有 backup/restore 一项）、RPO/RTO 目标、恢复演练（月度演练只针对回滚命令）。磁盘损坏=credits 账本与 payment_intents 全失，当前文档下无兜底。这不阻塞代码生成，但属于上线前必然要现场拍板的运维件，且与 MEMORY 数据保护规则的精神（账本数据额外保护）直接相关。

**取证**: 查过 migration_plan.md §8(L500-511，止于迁移前冷备+30天保留)；services/account-wallet/tech_design.md L534/L679；payment/tech_design.md L498/L685；handoffs.md §3 runbooks_to_author(L131-140，9个无备份恢复)与 data_protection_rule(L162-164，仅迁移场景)；agent_void.md L271-305(记忆库冷备 runbook 详尽但只管记忆库)；SYSTEM_DESIGN.md L201/L298；全仓 grep 'daily|cron|定时备份|WAL|异地' 与备份交集仅记忆库命中。

<details><summary>对抗核查记录（confidence=high）</summary>

反驳失败，缺口属实。全仓穷尽搜索（备份/backup/pg_dump/WAL/RPO/RTO/异地/灾备/容灾/snapshot/daily/cron/定时/restic/borg/rclone/retention 等关键词 + 精读全部可疑文件）后，备份相关内容只有评审者已指出的两类：(1) 破坏性迁移前冷备——migration_plan.md §8 (L500-511)、services/account-wallet/tech_design.md L534、payment/tech_design.md L498、nailforge/tech_design.md L307、_CONSISTENCY_AUDIT.md L147、be_spec_contract.yaml L144-157（irreversible_needs_backup/credits_table_needs_cold_backup 三个 hook 检查）、backend_eng_spec.md L318/L344、eng_spec/handoffs.md L163-164、ddd_contract.yaml L76——全部仅在「contract step 删除有数据的列」时触发，不是例行计划；(2) 记忆库专属——agent_void.md §4 (L271-305，runbook 详尽但只覆盖记忆系统容器)、SYSTEM_DESIGN.md L201（异地+加密+可销毁三性冷备份，明确限定记忆库）、L203（冷流程 runbook 与恢复演练四剧本均为 forge/记忆场景，无 DB restore 剧本）。最接近反例的三处均不构成覆盖：(a) SYSTEM_DESIGN.md L20「核心数据层（account_db/forge_db/冷钱包）经冷备份可整体迁移」与 L155「forge_db 四表冷备份+冷迁存活」——纯能力宣称一句话，无调度/存放/恢复步骤，按「只有一句话不算覆盖」标准不成立；(b) SYSTEM_DESIGN.md L286 待拍板项 #16 给出了「封禁迁移 RTO 建议 ≤ 数小时（冷备份 restore + 改 DNS）」——这恰是开放问题清单中明确等待现场拍板的条目，反而佐证缺口（且 RPO 全仓零提及）；(c) eng_spec/handoffs.md §3 L131-140 的 9 个 runbook（http_5xx/latency/amount_quarantine/late_commit/payout/hot_wallet/vmq_watchdog/reco_degrade/outbox）确实无 backup/restore；backend_eng_spec §6.3 的 monthly drill 仅针对 migration rollback 命令。另确认仓内无任何脚本/Makefile/docker-compose/cron 文件，platform/ Go 骨架也无备份代码。结论：6 个业务库的例行备份计划、外部介质存放、恢复 runbook、RPO 目标、备份恢复演练在「可照着实现」级别上完全缺失；唯一细微修正是 RTO 并非零提及，而是以建议值形式挂在待拍板清单（SYSTEM_DESIGN L286），属「已知未决」而非「已设计」。

</details>

#### - [x] G-33 · 🟠 major · Operator 后台有需求级清单（8 读面+7 动作）但零接口契约，无 operator 鉴权模型

**缺什么**: MICROSERVICE_BACKEND_SCOPE §6 明确'v0.2 needs operator surfaces…Without these, money and forge failures cannot be run safely'，并给出 8 个读面（quarantine 列表、intent 详情、钱包视图、outbox 等，含最小字段）和 7 个动作（标记 mismatch 已审、重试 outbox、强制释放 reservation、冻结 payout 等，含 guard）；§10 DoD 也把'Operator can inspect and handle…'列为完成条件。但 api_spec.md 的全量端点表（auth/wallet/commerce/payment/entitlement/forge/me）里没有任何 /admin 或 operator 端点；鉴权模型只有 public/jwt/jwt+owner/internal/webhook-sig 五类，没有 operator/admin 角色如何认证（独立 admin 账号？JWT claim？仅内网 CLI 直连 DB？）；'internal-only endpoints or CLI commands' 二选一也未裁决。这些动作全是钱面高危操作（违规即资损），codegen 时必须现场发明路由、角色、审计日志方案——对照各动作的 guard（'requires note'、'must preserve billing state'）还需要请求体/状态机校验设计。

**取证**: 查过 MICROSERVICE_BACKEND_SCOPE.md §6(L363-391 需求清单止于字段/guard 级)、§10 DoD(L526)；api_spec.md 全文 grep operator/admin 仅 L111 payout 端点旁注 '(operator/self)' 一处，无独立端点；backend_eng_spec.md §3-4 use_case 表无 operator 写操作；gateway/tech_design.md 路由表无 /admin 前缀；be_spec_contract.yaml 鉴权类目无 operator 角色。

<details><summary>对抗核查记录（confidence=high）</summary>

穷尽式反驳搜索后确认缺口属实。需求侧成立：/Users/trine/windborne/docs/MICROSERVICE_BACKEND_SCOPE.md §6（L363-391）确有 8 读面+7 动作的字段/guard 级清单，§10 实现顺序第 9 步为 "Operator reads/actions"，§11 DoD（L526）含 "Operator can inspect and handle…"（评审者引为 §10，实为 §11，内容无误）。供给侧全部落空：(1) api_spec.md §0 鉴权枚举仅 public/jwt/jwt+owner/jwt+entitlement/internal/webhook-sig，全量端点表无任何 /admin 或 operator 端点，且开篇明言 "Single-user station (no multi-tenant / team / RBAC)"；(2) gateway/tech_design.md L76 明确把 "多租户/RBAC/角色" 列为 descope，L102 AuthLevel 枚举同样无 operator 类；(3) 最接近的部分覆盖是 backend_eng_spec.md §4.5 的 fail_payout/freeze_payout use_case（L182-183），但 auth=internal，且 services/payment/tech_design.md L369 明文 "signing/fail/freeze 由 poll worker / preflight 内部驱动（无独立公开端点）"——即 §6.2 的 Freeze payout / Mark payout failed 两个动作恰好没有 operator 可调用的契约；POST /v1/payout 的 "(operator/self)" 只是单用户站下 operator 坍缩为 self 的旁注；(4) §6.2 其余动作（mark mismatch reviewed、retry outbox、force release stale reservation、retry/abandon forge job、operator re-sign URL）在 backend_eng_spec use_case 表、api_spec、各 service tech_design 中均无对应 use_case/端点；§6.1 的 8 个读面（quarantine 列表、outbox 视图、operator 钱包视图等）无任何端点定义；(5) ADR-009（L43 "operator unfreeze workflow are runtime tuning params"）与 ADR-010（L42 "operator reconcile UX are tuning/operational params"）是显式推迟而非覆盖；(6) eng_spec/handoffs.md L127-140 ops_team 交付的是人读 runbook（amount_quarantine.md 等待撰写），非 API/CLI 契约；(7) v3 图（seq_payout.mmd L35、seq_refund.mmd、state_payment_v3.mmd 的 mismatched→settled/refunded operator reconcile 边）只有 actor 箭头与状态出边，无路由/字段；(8) "internal-only endpoints or CLI commands" 的二选一在任何文档（含 MISSING_INTERACTIONS_v2 修复记录、_CONSISTENCY_AUDIT、migration_plan）中均未裁决；platform/ Go 骨架也无相关代码。现状：operator 在语料中始终是状态机里的人肉升级 actor（邮件/告警/手工），其操作面从未被契约化，codegen 时确需现场发明路由、鉴权与审计方案。

</details>

#### - [x] G-34 · 🟠 major · 支付丢单的最后兜底缺失：webhook 死信/人工重放明确延期 P2，且无周期性供应商侧对账任务

**缺什么**: 在途对账（金额即键精确匹配、mismatch→quarantine page 告警、验签失败计数 webhook_sig_invalid_total、V免签监控端心跳 page）覆盖得好，但'用户已付而回调彻底没到/反复失败'这条丢单路径没有机制兜底：(1) GAP-Q（webhook 死信账本/有界重试/超阈值告警/人工重放工具）被 MISSING_INTERACTIONS_v2 标 'STILL-OPEN (consciously deferred, L1 P2)'，其自述风险即'a misconfigured provider key fails every real payment silently'——v0.2 范围内只有 sig_invalid 计数指标，没有重放工具，丢的回调无法补；(2) 全部文档中 payment 的后台任务只有 intent TTL sweep 和 payout poll worker，没有任何周期性拉取供应商侧记录（V免签服务端订单列表 / BTCPay invoice 列表 GET /api/v1/stores/{id}/invoices）与 payment_intents 比对的对账 job——回调丢失时 intent 静默过期，客户付了钱订单却 expired，当前唯一发现渠道是客户投诉。operator 读面有 'webhook attempts' 字段但无数据来源设计（webhook_failures 账本 v3 明确未建）。建议 codegen 前至少拍板：是否把'每日供应商侧拉单对账'列入 v0.2，或显式接受该风险并写进 runbook。

**取证**: 查过 MISSING_INTERACTIONS_v2.md L29/L59(GAP-Q 状态与风险自述)；TECH_DESIGN.md §11 P2(L267 限流/重试死信)；payment/tech_design.md 后台任务面(L399-400 sweep 索引、L438 poll worker 索引、L651 指标、L687 on-call，无对账 job)；MICROSERVICE_BACKEND_SCOPE.md §6.1(L373 'webhook attempts' 字段)与 §7.2 告警表(L420-428)；backend_eng_spec.md §5.4/§6.3；grep '对账' 全仓命中均为金额即键在途匹配或 quarantine 人工调解，无定时任务。

<details><summary>对抗核查记录（confidence=high）</summary>

反驳失败，缺口属实。穷尽搜索后确认：(1) GAP-Q 在 docs/diagrams/MISSING_INTERACTIONS_v2.md L29/L59 明确标 STILL-OPEN (consciously deferred, L1 P2)，原文写明 v3 未加 webhook_failures 账本/有界重试/超阈值告警/人工重放工具；docs/diagrams/diagram_contract.yaml L85 的 still_open_after_v3 同样确认；docs/TECH_DESIGN.md §11 将限流/重试死信列 P2。(2) 全语料无任何周期性供应商侧拉单对账设计：docs/eng_spec/backend_eng_spec.md §2 的 payment_intent_service 操作全集为 create_intent/webhook_wechat/webhook_usdt/get_intent/expire_sweep；docs/services/payment/tech_design.md §7 运行时 worker 只有 outbox relay、payout poll worker、intent TTL sweep；BTCPay 全仓只出现 POST /invoices 开票，无 GET invoices 列表拉取；§6.2 流程图的"等下次回调或 poll"仅指回调已到达后的确认数等待，无 intent 侧 poller 的任何 worker/接口/调度设计。(3) docs/MICROSERVICE_BACKEND_SCOPE.md §6.1 L373 的 operator 读面 "webhook attempts" 字段确无数据来源（payment schema 无对应表）。排除的疑似反例：SYSTEM_DESIGN.md L149 的 reconcile-sweeper 是 forge 域 commit_intents→skills 落库补偿，与支付无关；V免签 server 重投是供应商自身行为，密钥配错时每次重投均失败（正是 GAP-Q 自述风险）；vmq_monitor_down 心跳只覆盖监控端进程死亡；SCOPE §7.2 "BTCPay webhook failures" 告警仅在回调到达且失败时有信号，回调彻底丢失时无任何发现机制。现状说明：GAP-Q 的延期决策本身在 diagrams 层有诚实记录（seq_recharge_v2.mmd F1、seq_webhook.mmd、failure_guard_report.md），但 payment/tech_design.md §9.3 的 8 条 TBD 残留清单未收录此风险，且"供应商侧周期对账"连 GAP 编号都没有——属完全未提出而非有意延期，回调丢失时 intent 经 expire_sweep 静默过期，唯一发现渠道确为客户投诉。评审者建议（codegen 前拍板：列入 v0.2 或写入 runbook 显式接受）成立。

</details>


### 测试验收

#### - [x] G-35 · 🟠 major · 外部依赖(V免签/BTCPay/TRON/DeepSeek)的 mock/沙箱只有一句话，无任何契约级规格

**缺什么**: 实现验收矩阵 9.3/9.4 必须有可控的外部依赖替身，但全套文档对此只有口号级表述：payment 的 mock provider 接口/行为（自动 settle？如何在集成测试中触发带签名的 webhook 回调——fake VMQ server 还是签名 fixture 生成器？）未定义；BTCPay 是否用 regtest/testnet 实例、V免签（自托管）有无本地/staging 实例方案、TRON 测试网（Shasta/Nile）用于 payout 测试——全仓 grep 零命中；mock DeepSeek adapter 的 canned 响应、可控 token 计数（token 闸测试 9.4 需要）、失败注入方式（'DeepSeek parse failure' 行）均无规格。codegen 测试套件时这一整层 test double 要现场设计。唯一缓解：md5/HMAC 验签公式逐字可查（TECH_DESIGN §8、payment tech_design §7.3），测试可自行构造签名载荷。

**取证**: MICROSERVICE_BACKEND_SCOPE.md §10 仅一行 'Payment mock provider, then BTCPay, then VMQ'、§11 DoD 仅一行 'mock DeepSeek adapter and a real DeepSeek adapter'；TECH_DESIGN.md §11 P0 仅 '(payment) mock 模式可无凭证跑' 一句；eng_spec/handoffs.md §2 仅 'every use_case unit-testable with fake ports'；FORGE_RUNTIME.md §8.1 M0 仅 'mock LLM' 三字；全 docs/ grep testnet/shasta/nile/regtest/sandbox/沙箱（支付语境）无结果。

<details><summary>对抗核查记录（confidence=high）</summary>

全语料系统搜索后无法反驳，缺口属实。核查路径与结果：(1) mock payment provider——全仓 grep "mock" 仅命中评审者已引用的同几处一句话表述（/Users/trine/windborne/docs/MICROSERVICE_BACKEND_SCOPE.md §10 第509-512行、§11 第524行；TECH_DESIGN.md §11 第265行；ARCHITECTURE.md 第130行"可 mock 跑通"），无任何行为规格。更糟的是 payment tech_design §3 的 payment_intents 表 CHECK 约束（第386行）只允许 provider IN ('wechat_vmq','usdt_btcpay')，schema 层面根本没给 mock provider 留枚举值，文档从未处理这个矛盾。(2) BTCPay regtest/testnet、V免签本地/staging 实例、TRON 测试网——grep testnet|shasta|nile|regtest|sandbox（支付语境）全仓零命中，确认无任何环境方案。(3) mock DeepSeek——FORGE_RUNTIME.md §8.1 M0 仅"mock LLM"加一条"计费触点用 stub（断言 at_most_one_charge）"，nailforge tech_design §7.3 的 token 闸测试（"spec 预估超闸→rejected"）预设了可控的 token 预估但全无 canned 响应/可控计数/失败注入规格；LLMForgePort 仅有方法名（ParseIntent/GenerateArtifact/Validate + token 预估，nailforge tech_design 第394行）。(4) 集成测试如何触发带签名 webhook——handoffs_delta_v3.md §3 test_handoff_v3 和 payment tech_design §7.3 枚举了丰富的测试场景（underpay/overpay/wrong_slot、篡改字段验签 fail、重序列化 HMAC 必 fail 等），但只定义"期望行为"，从未定义 fake VMQ server 还是签名 fixture 生成器。(5) MISSING_INTERACTIONS v1/v2 与 _CONSISTENCY_AUDIT 均无 test double/沙箱的修复记录；platform/ Go 骨架 6 个文件无任何测试代码。需在 reasoning 中如实记录的部分缓解（不构成覆盖）：a) Provider/PayoutProvider 端口接口签名已定义（payment tech_design 第330-336行 CreateIntent/VerifyCallback、Sign/Submit/GetConfirmations/Rebroadcast），mock 该实现什么方法是确定的；b) 验签公式逐字可查（TECH_DESIGN §8 第163/174行、payment tech_design §5/§7.3），测试可自行构造签名载荷——这正是评审者已承认的唯一缓解；c) 测试场景清单本身极详尽（handoffs_delta_v3 §3 约50条断言、backend_eng_spec §6.2），codegen 时"测什么"清楚，但"用什么替身测"整层需现场设计。结论：评审属实，且 provider CHECK 约束排斥 mock 值是文档未察觉的额外摩擦点。

</details>

#### - [x] G-36 · 🟠 major · 契约测试的回归基线（golden/fixture）不存在，且其对标的事件 schema 本身自相冲突

**缺什么**: 契约测试是全套文档自认的首要漂移闸（CONDITIONAL_GO 的核心缓解项），要求 fail_on_drift=true 对标 'DDD DTO/event 名'+golden_file_diff，fixtures 路径给到 tests/__fixtures__/contract/，但仓库无一个 fixture/golden 文件，也无生成与批准流程；更关键的是基准源在打架：OrderFulfilled 的 kind（credits vs credits_pack）与金额字段（amount_rmb vs credits）在 L2/L3 间不一致（审计 F-06/F-11 自证'codegen 前必须锁定'），事件名 dotted vs PascalCase 漂移（F-07），且没有任何一份 pinned JSON schema 文件可作 json_schema_validation 的输入——handoffs 自己承认 'no a9 JSON schema validator yet'(FM-BE-SPEC-06)。生成契约测试前必须先裁决事件 payload 权威版本并产出 schema/golden 文件。

**取证**: backend_eng_spec.md §6.1(L288-292) 给策略与 fixtures_root 但无 fixture 内容；eng_spec/handoffs.md L80-82(策略)、L185(FM-BE-SPEC-06 无 schema validator)；be_spec_contract.yaml L88-92；_CONSISTENCY_AUDIT.md F-06(L46)/F-11(L51) 证明对标的 DTO 基准未锁；MICROSERVICE_BACKEND_SCOPE.md L128/157 写 kind=credits+amount_rmb，account-wallet tech_design §4.2 收 kind=credits_pack+credits。

<details><summary>对抗核查记录（confidence=high）</summary>

反驳失败，缺口属实。(1) 全仓库 find/grep 无任何 fixture/golden/*.schema.json 文件，tests/ 目录不存在；backend_eng_spec.md §7.4 的 12 个 fixture_dogfood 仅是名字计数，docs/ddd/handoffs/* 的 domain_event_assertion_fixture(_delta/_v3) 仅是断言清单（metadata 必填项+saga 顺序+命名 regex），均无 payload 字段级内容，不构成可执行的 golden 基线。(2) 无 pinned JSON schema：ddd_contract_delta.yaml 只有版本策略；eng_spec/handoffs.md §4 残留项2 与 backend_eng_spec.md §7.6 残留项2 均自认 "no a9 JSON schema validator yet"(FM-BE-SPEC-06)。(3) OrderFulfilled payload 冲突未被任何 delta/审计回写裁决，实际存在至少四个变体：MICROSERVICE_BACKEND_SCOPE L128/157 与 commerce/tech_design §4.2(L323-329) 用 kind=credits+amount_rmb（commerce L524 还自留 P1 待对齐项）；account-wallet/tech_design L415 收 kind=credits_pack+credits（其 L459 流程图又写 amount_rmb，文内自矛盾）；eng_spec/handoffs L86 与 backend_eng_spec L296 写 OrderFulfilled(credits_pack)；platform/internal/shared/events/events.go 是第三个陈旧变体（product_kind 含已移出系统的 course/subscription_plan + dotted subject "order.fulfilled"）。_CONSISTENCY_AUDIT.md F-06/F-07/F-11 全部为 open 修复建议（F-11 明写"codegen 前…锁定 credits 字段生产者"），MISSING_INTERACTIONS_v2 的 RESOLVED-in-v3 清单不含本项。需说明的现状：审计 L80 将 F-06/F-11 分诊为 P2_doc_sync"不阻塞 codegen"、F-07 注明 L3+design_doc 已统一 PascalCase（评审者措辞比审计自身分诊略重），但这不改变结论——契约测试 fail_on_drift=true 所需的单一权威事件 schema 与 golden/fixture 产物及其生成批准流程在语料中完全缺失。

</details>

#### - [x] G-37 · 🟠 major · 两份测试交接件残留已 descope 的 refund/discovery/course/subscription 测试，照单 codegen 会生成断言不存在端点/事件的测试

**缺什么**: v0.2 DoD 明确 'No active route/table/event implements course, subscription, refund, or discovery'，但下游测试工件未同步：eng_spec/handoffs.md §2 的契约测试覆盖清单含 refund/discovery 端点、payment_payout 集成测试含 'refund usdt reuses payout rail (payout_no==refund_no)'、独立 discovery 测试组、saga 断言写 OrderFulfilled→{WalletCredited|CourseGranted|SubscriptionGranted}、correlation_anchors 含 refund:refundNo；ddd/handoffs.md §3 的 entitlement 不变量场景含 subscription active/expired 与 course perpetual。测试 codegen 必须先裁决'测试清单以 backend_eng_spec §6 + 各 L3 §7 为准'并清理两份 handoffs，否则生成一批必红的测试或把已删范围测回来。

**取证**: eng_spec/handoffs.md L82(coverage 含 refund/discovery)、L101('refund usdt reuses payout rail')、L105-107(discovery 测试组)、L119(saga 含 CourseGranted/SubscriptionGranted)、L124(correlation_anchors 含 refund)；ddd/handoffs/handoffs.md §3 L137-139(subscription/course 场景)、L146(同样的 saga 断言)；对照 MICROSERVICE_BACKEND_SCOPE.md §11 最后一条 DoD 与 api_spec.md §3.2/migration_plan §3.4 的 refund descope 声明。

<details><summary>对抗核查记录（confidence=high）</summary>

缺口属实，反驳失败。(1) 评审者引用逐条验证为真：eng_spec/handoffs.md L30 仍把 discovery_service 列入 services_to_implement，L82 contract 覆盖含 refund/discovery，L102 refund-usdt-复用-payout 测试，L105-106 discovery 测试组，L117 saga 断言含 CourseGranted|SubscriptionGranted，L122 correlation_anchors 含 refund:refundNo；ddd/handoffs/handoffs.md L72/L137-139/L144 含 subscription active/expired、course perpetual 场景和同款 saga 断言；handoffs_delta_v3.md L185-192 还有整组 refund_tests 且声明 ADDITIVE 无 descope 标记。(2) 与权威 scope 直接冲突：MICROSERVICE_BACKEND_SCOPE.md §0 L20-21、§3.4 L193、§11 L528 DoD（"No active route/table/event implements course, subscription, refund, or discovery"），§4.1 事件目录无 CourseGranted/SubscriptionGranted。(3) 全语料搜不到反例：无任何文件裁决"测试清单以 backend_eng_spec §6 + L3 §7 为准"或宣布 handoffs 废止；_CONSISTENCY_AUDIT.md 全文 0 次提及 handoff，其 F-03/F-04 回写清单只覆盖 design_doc/delta_v3/api_spec/migration_plan；文件时间戳佐证 6月10日的 descope 回写（api_spec/migration_plan/backend_eng_spec/SCOPE 11:40-11:50）未触及两份 handoffs（停在 6月9日）。(4) 加重证据：backend_eng_spec.md §7.5（6月10日）仍声明 handoff_ready=true align with handoffs.md，反向背书过期工件；且 eng_spec/handoffs.md §2 的收件人就是 test_forge，是测试 codegen 的直接输入。现状说明：干净版测试清单确实存在（backend_eng_spec §6.1 L291-292 排除 discovery、L27/L186 refund descoped），但缺少裁决指向它；另 backend_eng_spec §6.2 L308 自身也残留 rerank fail-closed/unpublish cascade（P2 相关），残留面比评审者所述略大，进一步坐实缺口。

</details>

#### - [x] G-38 · 🟠 major · 验收矩阵多行的期望结果引用未拍板 policy 或冲突参数，无法落成确定断言

**缺什么**: 验收矩阵是 DoD 的硬条件（'§9 在自动化集成测试中通过'），但若干行期望结果本身待定：§9.2 并发首免 'others fall back to paid or reject by policy'——fallback 策略未定（且首免端点形态 GAP-FREE-ENDPOINT 未与 nailforge 对齐）；§9.4 'Artifact upload failure → failed or degraded per policy'——降级 policy 只在 FORGE_RUNTIME water 域有语义，控制面未锁；重锻口径两套（scope §8 'Max reforge = 0 MVP' vs SYSTEM_DESIGN DEC-4/FORGE_RUNTIME reforge≤3，M0 PoC 还要求验 reforge≤3 循环），同一验收对象两个预期；测试要断言的 TTL/Retry-After/槽池大小/payout 确认阈值全部显式 deferred 无默认值（backend_eng_spec 自标），断言阈值需现场拍板占位。

**取证**: MICROSERVICE_BACKEND_SCOPE.md §9.2(L470 'or reject by policy')、§9.4(L489 'degraded per policy')、§8(L441 'Max reforge = 0 MVP')；FORGE_RUNTIME.md §8.1 M0('验火↔土循环 reforge_count≤3')与 SYSTEM_DESIGN DEC-4 冲突；backend_eng_spec.md §7.6/handoffs §4 自列调参无默认值；_CONSISTENCY_AUDIT GAP-FREE-ENDPOINT。

**部分缓解/反例**: /Users/trine/windborne/docs/SYSTEM_DESIGN.md (L59 D4「首免竞态→自动降级付费」、L102 DEC-4、L290 §C17 建议 MAX_REFORGE=3); /Users/trine/windborne/docs/services/nailforge/forge_runtime/FORGE_RUNTIME.md (L478 水域 degraded 降级语义)

<details><summary>对抗核查记录（confidence=high）</summary>

缺口属实，四个子点逐一核查后均无实现级覆盖，且部分反例反而加深矛盾。(1) §9.2 并发首免 fallback：最接近的反例是 SYSTEM_DESIGN.md D4 (L59)「首免竞态→自动降级付费」——确有方向性拍板，但仅一句话，且该文档自declare「单一事实源仍是各服务 L3 文档」并把首免端点形态列为阻塞项#6（需 nailforge/account 共同锁定）；机制层面无法落地：account-wallet/tech_design.md §1.3/INV-W6 规定 quota 只在 commit_free 时 -1、reserve_free 仅查 quota>0，故并发时两个 reserve_free 都会成功，竞态实际落在 commit_free（CHECK free_forge_quota>=0 兜底），此时「降级付费」的回退路径（重新 reserve 付费？需用户同意扣 ¥5？）任何文档均未设计；GAP-FREE-ENDPOINT (account-wallet/tech_design.md L593) 仍标开放。(2) §9.4 artifact 失败降级：FORGE_RUNTIME.md L478 + agent_water.md §121/262 确有 water 域 degraded 语义（commit 后文档失败→降级交付不回滚），但控制面零承载：nailforge/tech_design.md L209 forge_jobs.status CHECK 枚举仅 pending/forging/done/failed/rejected 无 degraded；grep 证实 migration_plan/api_spec/be_spec_contract/context_map 全无 doc_status/bundle_state/degraded 字段，DeliverableUpgraded(E26) 未登记 context_map——SYSTEM_DESIGN 自己把这些回写列为待拍板 policy #24/WC-2。断言无可观测落点。(3) 重锻口径冲突属实且无任何调和记录：MICROSERVICE_BACKend_SCOPE.md L441「Max reforge inside same paid forge = 0 MVP」（mtime 最新、自称 implementation entrypoint、DoD §11 绑定 §9）vs SYSTEM_DESIGN DEC-4 (L102)「同 forge_id 内火↔土重锻≤3不另计费」+ §C17 MAX_REFORGE=3 + FORGE_RUNTIME reforge_bounded_3 承重不变量 + §8.1 M0 PoC「验火↔土循环 reforge_count≤3」；grep 证实 _CONSISTENCY_AUDIT/context_map/be_spec_contract/handoffs 对 reforge 零提及，SCOPE 也未定义自己的 reforge 术语，无法用「用户级再炼 vs 内部质量循环」两义解读自洽化。(4) 调参无默认值：backend_eng_spec.md §7.6.4 自标 intent TTL/slot 池/payout 确认阈值等 deferred；ADR-009 自认 exact confirmation threshold 未定；payment/tech_design.md 仅写「达确认阈值」无数值；_CONSISTENCY_AUDIT A7 确认「调参为 policy(诚实标 TBD)」。SYSTEM_DESIGN §C17-21 对部分参数给了建议值但全部位于「开放决策清单(需用户拍板)」。此子点是评审中最弱的一条——TTL 类行为断言本可经测试注入 config 参数化（ADR-013 L39 即此思路），但语料中无任何文档把「测试以 config 注入定值」作为验收矩阵的正式解法写下，payout 确认阈值更是连建议值都没有。综上：四点中 (2)(3) 完全成立，(1) 有一句话方向但远未到可照着实现，(4) 部分成立——验收矩阵作为 DoD 硬条件确实无法全部落成确定断言。

</details>

#### - [x] G-39 · 🟠 major · Python forge-worker 无自动化回归测试与 CI 规格，验收矩阵 9.4 整组缺执行载体

**缺什么**: 全套测试体系是 Go/HTTP 端点向（契约测试按 api_spec 端点、CI 闸为 go vet+go test、gate_command 'make ci'），而 forge-worker 是 Python LangGraph 进程、消费 NATS work-queue、无 HTTP 端点——契约测试框架天然不覆盖它。FORGE_RUNTIME §8.1 的 M0-M3 是一次性 PoC 里程碑（mock LLM、计费 stub 断言 at_most_one_charge），不是可回归的 pytest 套件：checkpoint 崩溃续跑、MaxDeliver/DLQ、phase/billing 回调、at_most_one_charge 的自动化断言均无测试规格，CI 中无任何 Python 测试项。验收 9.4 的 'Worker crashes after reserve'/'Duplicate work queue delivery → resumes same checkpoint' 横跨 Go 控制面+Python worker+NATS+Postgres checkpointer，如何注入崩溃、模拟重复投递、断言无双 commit 的编排完全没写。

**取证**: backend_eng_spec.md §6.3 ci_pipeline 仅 go vet+go test（无 pytest）；§6.1 契约测试按 api_spec 端点枚举（worker 无端点不在册）；FORGE_RUNTIME.md §8.1 仅 M0-M3 PoC 里程碑、§8.2 部署说明无测试节；nailforge tech_design §7.3 九条测试全是控制面视角（'worker 假死'仅作为条件出现，未给注入手段）；MICROSERVICE_BACKEND_SCOPE.md §9.4 三行 worker 相关场景无配套 harness 描述。

<details><summary>对抗核查记录（confidence=high）</summary>

反驳失败，缺口属实。系统性搜索全语料后：(1) 全仓库零 pytest/unittest/tox/chaos/fault-injection 命中，无任何 .py 测试文件；唯一 Python 引用是 be_spec_contract.yaml L213 的 check_o11y_complete.py（o11y 配置 lint，非 worker 测试）。(2) backend_eng_spec.md §6.3（L319-321）CI 确为 go vet + go test + 契约/迁移/secret/o11y 四闸，gate_command 'make ci'，无 Python 项；TECH_DESIGN.md L228 同，且 L267 将 CI 加固推到 P2。(3) 最接近的反例——docs/ddd/handoffs/{handoffs,handoffs_delta,handoffs_delta_v3}.md §3 三版 test_handoff yaml——全部是 Go 域层/控制面不变量场景（wallet/forge_job 状态机/幂等/payout 等），无 checkpoint 续跑、无 NATS 重复投递注入、无 LangGraph 测试。(4) FORGE_RUNTIME.md §8.1 确为 M0-M3 一次性 PoC（mock LLM + 计费 stub 断言 at_most_one_charge），§8.2 无测试节，全文无测试章节。(5) design_doc_delta_v2/v3、_CONSISTENCY_AUDIT.md、ADR-001~013、MISSING_INTERACTIONS v1/v2 修复记录均无 worker 测试规格（GAP-U 的 gate 'late-commit-after-release test' 仍是 Go 控制面测试）。(6) 两处擦边不够格：nailforge tech_design §7.3 测试 1 的 'worker 假死' 仅为前置条件、断言控制面状态、未给注入手段；SYSTEM_DESIGN.md L203 '恢复演练四剧本' 是 ops 人工演练 runbook，且 L298 第 25 条把'是否 v0.2 跑续跑演练'列为未拍板 policy，反而佐证自动化载体不存在。现状说明：语料对 worker 可靠性的设计规则相当完整（SYSTEM_DESIGN REC-1..8 恢复真相源排序、checkpointer 节点级原子续跑、MaxDeliver/DLQ、§8.3 可观测指标），即'被测行为'定义清楚，但'如何测'——崩溃注入、重复投递模拟、跨 Go+Python+NATS+Postgres 的 e2e 编排、Python CI 入口——完全缺失，MICROSERVICE_BACKEND_SCOPE §9.4 的 worker 三行场景与 §10 第 8 步 'End-to-end acceptance tests' 均无配套 harness 描述，不足以驱动 codegen 产出可回归测试。

</details>

#### - [x] G-40 · 🟡 minor · 集成/E2E 测试环境编排与 'assert metrics + traces' 执行细节未定义

**缺什么**: backend_eng_spec §6.2 对集成测试环境只有 'api→service→db, assert metrics + traces' 一句：6 服务+Postgres×6+NATS JetStream+MinIO 如何为验收矩阵拉起（testcontainers vs compose test profile）、指标/trace 断言怎么做（抓 /metrics 文本？in-memory exporter？）没有写；DoD 的 cross-account isolation tests（订单/钱包/任务/技能/资产/下载六面隔离）只有一句话、无场景表。缓解：seed 数据已有规格（commerce §7.2 nail_pack/credits_pack 部署期 seed），docker-compose 拓扑在部署节有；codegen 可自行选型，但 E2E 是 DoD 硬条件，环境层属必然现场决策。

**取证**: backend_eng_spec.md §6.2 首行（环境与断言机制无展开）；MICROSERVICE_BACKEND_SCOPE.md §11 L527（cross-account 测试仅一句）；全 docs/ grep testcontainer/test compose profile 无命中；commerce/tech_design.md §7.2(L461-465 seed 已覆盖) 与各服务 §7.5 部署节仅生产编排。

<details><summary>对抗核查记录（confidence=high）</summary>

缺口属实但需限定范围。已彻查全语料未找到实现级覆盖：(1) 测试环境编排——grep testcontainer/test compose profile 全 docs/ 零命中；所有 compose 提及（TECH_DESIGN.md L222「postgres+nats+5服务+web」、ARCHITECTURE.md §3/§4、各 services/*/tech_design.md §7 部署节、diagrams/deployment_topology.mmd）均为生产部署拓扑，无一说明集成/E2E 测试如何为验收矩阵拉起 6 服务+Postgres×6+NATS JetStream+MinIO；CI 闸（backend_eng_spec §6.3、eng_spec/be_spec_contract.yaml）只列 go vet/go test/migration_down_dryrun/contract_test 等检查名，无环境拉起方式。(2) metrics/traces 断言机制——测试规格写了指标断言期望（services/account-wallet/tech_design.md §7.4 T1 断言 late_commit_rejected_total+=1、T3 断言 idempotent_replay_total+=1；backend_eng_spec §6.2 late-commit 场景同），但抓 /metrics 文本、prometheus testutil、in-memory OTel exporter 等机制选型全语料零命中。(3) cross-account 六面隔离——MICROSERVICE_BACKEND_SCOPE.md §11 L527 仅一句 DoD；六面中仅 assets/downloads 有具体场景（gateway tech_design §7.4 owner-vs-buyer 四象限含 stranger 403、handoffs_delta_v3 §3 download_race_tests），identity 面有 account-wallet §7.4 T6 IdentityConflict；orders/wallet/forge jobs/skills 四面的跨账户越权场景表不存在。但须修正评审者表述：backend_eng_spec §6.2 并非「只有一句」，它含 4 个 headline 集成场景+补充清单约 15 行，且 eng_spec/handoffs.md §2 test_handoff 与 ddd/handoffs(_delta/_delta_v3).md §3 的 yaml 把集成测试场景写到了场景+断言级，mock 适配器（mock payment provider/mock DeepSeek/mock worker，MICROSERVICE_BACKEND_SCOPE §10）和 seed（commerce §7.2）也有规格——场景层基本完备，真正缺的是环境编排选型与指标/trace 断言机制这一「测试 harness 层」，以及六面隔离中四面的场景表。

</details>


### 失败降级

#### - [x] G-41 · 🔴 blocker · 建意图链路的 provider 外呼(V免签 createOrder/BTCPay 开票)失败路径完全缺失，且与事务模型自相矛盾

**缺什么**: POST /internal/intents 的 201 响应必须返回 pay_info{qr/checkout}，这要求在请求路径内同步调 V免签 createOrder 或 BTCPay POST /api/v1/stores/{storeId}/invoices。但 backend_eng_spec §4.3 把 create_intent 的事务边界写成 serializable/single_aggregate/none（外部 IO 列为 none，对比 login_wechat 明确标 per_external_call），错误码只有 ErrAmountSlotExhausted——provider 超时/5xx/不可达没有任何错误码（无 ProviderUnavailable）、没有「先锁 δ 还是先外呼」的定序、没有外呼失败后 AmountLock 是否立即释放的补偿。commerce 侧承接的清理是 §7.1「④（可选）TTL 补偿 sweep（清理建意图失败的悬挂 placed 单）」——标 optional 且无扫描条件/周期；此时 intent 根本没建成，PaymentIntentExpired 永不会发，挂单只能靠这个未定义的 sweep。codegen 写下单主链路时必须现场发明这整段语义，且涉及钱路。

**取证**: 查 docs/eng_spec/backend_eng_spec.md §4.3 L168（create_intent 行外部 IO=none、唯一错误 ErrAmountSlotExhausted）、§4.1 L134（login_wechat 有 per_external_call 对照）；docs/eng_spec/api_spec.md L98（/internal/intents 错误码仅 ErrAmountSlotExhausted）；docs/services/payment/tech_design.md §2.1 L351（同样只列 ErrAmountSlotExhausted）、§5.1 L543（V免签 createOrder 返二维码）、§5.2 L552（BTCPay 开票 API）——两个 adapter 契约证明外呼存在但失败分支只字未提；docs/services/commerce/tech_design.md L191/§6.3 L440（slot 池满有处置，provider 外呼失败无）、§7.1 L457（补偿 sweep 标「可选」无规格）。

<details><summary>对抗核查记录（confidence=high）</summary>

反驳失败，缺口属实。穷尽搜索后确认：(1) docs/eng_spec/backend_eng_spec.md §4.4 L168 create_intent 外部IO=none、错误码仅 ErrAmountSlotExhausted，且 L232-233 的 external_call_in_tx_violations 审计清单（WeChat exchange/TRON/Recall+Rerank/Wallet REST）根本未枚举 V免签 createOrder/BTCPay 开票——eng_spec 体系把该外呼建模为不存在，而 api_spec L98 的 201 契约又要求 provider_ref+pay_info{qr/checkout}（只能来自外呼），自相矛盾坐实。(2) docs/services/payment/tech_design.md §5.4 错误码表无任何 provider 外呼失败码（ProviderUnavailable 全语料只存在于 account login_wechat 语境）；§6.1 报价流程图无 provider 外呼节点更无失败分支；唯一相关语句是 §7.1 L646 一句"createOrder 在 tx 外（per_external_call），结果落库再出 outbox"——给了方向且与 eng_spec 的 none 直接冲突，但无错误码/无失败后 AmountLock 释放补偿/无定序/无重试超时语义，不足以驱动 codegen。(3) docs/services/commerce/tech_design.md L459"payment 不可达→503/降级（见 §7.3）"是断裂引用（§7.3 只是可观测节）；§9.1 L523 自己把"建意图失败补偿"列为 P1 TBD（sweep 周期=运维调参），§7.1 ④ sweep 标可选无规格。(4) 修复登记册全核对：MISSING_INTERACTIONS(_v2).md 的 GAP-Q~Y 无一覆盖建意图出站外呼失败（GAP-Q 是 webhook 入站死信且 STILL-OPEN）；seq_recharge_v2.mmd（v3 修复版）失败轨 F0-F4 不含此场景，建意图段甚至没画 provider 被调用；external_systems.mmd L121 Failure summary 六项不含 createOrder 失败；_CONSISTENCY_AUDIT.md 未提及。语料对同类外呼均有实现级失败规格（login_wechat ProviderUnavailable、payout 有界重试+退避+frozen、Recall/Rerank retry+breaker+fail-closed），唯独钱路入口空白，证明是真漏非文风简略。评审者仅两处细节可修正：create_intent 实际在 backend_eng_spec §4.4 而非 §4.3（行号 L168 正确）；"PaymentIntentExpired 永不会发"取决于先落库还是先外呼的定序——该定序本身未定义（§7.1 暗示先外呼后落库，则推断成立），这属于缺口的一部分而非反驳点。

</details>

#### - [x] G-42 · 🔴 blocker · SYSTEM_DESIGN 自列的恢复机制(看门狗/forge_commit_intents/billing 回查/两 daemon)未回写 L2/L3，文档自认 codegen 阻塞

**缺什么**: 僵尸任务回收的关键补件只存在于 SYSTEM_DESIGN 叙述层：①reserve 前卡死的 forge_jobs 看门狗（stuck_pre_reserve/enqueue_lost 零计费，依赖 forge_jobs.queued_at 列+enqueue_deadline 5m/reserve_deadline 15m）；②commit 成功→skills 未落的危险窗口补偿（forge_commit_intents 表+30s reconcile-sweeper+queued 放行器两 daemon）；③commit 应答超时/5xx 的有界重试+billing-state 回查端点（GET /internal/forge/:id/billing-state）。这些在 nailforge/tech_design.md（无 queued_at、无 forge_commit_intents、状态机只有 TTL link 一条死态回收路径）和 eng_spec/migration_plan.md（forge_db 表清单无 forge_commit_intents）中全部缺席。SYSTEM_DESIGN ④A.4 自标「[阻塞]…建议先回写再 codegen」。不回写则按 L3 生成的 nailforge 缺整套崩溃恢复 daemon，pre-reserve 卡死的 job 将永久 pending。

**取证**: 查 docs/SYSTEM_DESIGN.md L114（看门狗+poison→DLQ+billing 回查补偿）、L136-155（forge_commit_intents/4 类处置矩阵/30s sweeper/W1-W4）、L271（「[阻塞] 土域 W1–W4 doc 回写…codegen 硬前置」）、L290（enqueue/reserve_deadline 仅为待拍板 policy）；docs/services/nailforge/tech_design.md §1.3/L209（forge_jobs DDL 无 queued_at）、§3（表清单无 forge_commit_intents）、§4.2 L330（仅 TTL link 一条恢复边）；docs/eng_spec/migration_plan.md（forge 相关表无此二者）。

**部分缓解/反例**: /Users/trine/windborne/docs/MICROSERVICE_BACKEND_SCOPE.md (L229 表名一行 + L247 端点一行，未达实现级)

<details><summary>对抗核查记录（confidence=high）</summary>

缺口属实。全仓 grep 证实：①forge_commit_intents 仅存在于 SYSTEM_DESIGN.md 叙述层（L136/149/155/271）和 MICROSERVICE_BACKEND_SCOPE.md L229 的 Owns 清单一行表名——无 DDL、无 skills_landed/grace 字段、无 30s reconcile-sweeper 与 queued 放行器两 daemon 的任何行为定义；migration_plan.md §6 forge_db 表清单（forge_jobs/forge_steps/skills/outbox）确无此表。②forge_jobs.queued_at 与 enqueue_deadline 5m/reserve_deadline 15m 看门狗全仓仅 SYSTEM_DESIGN L114/130/271/290 提及（L290 还明示 deadline 仅为待拍板 policy）；migration_plan.md L401-417 与 nailforge/tech_design.md L204-221 两份 forge_jobs DDL 均无 queued_at，nailforge §6 常驻进程清单（L454）只有 TTL link 消费者，§4.2 状态机 L144-151 唯一恢复边是 forging→failed(ttl_release)，pending 态无超时出边——按 L3 codegen 则 pre-reserve 卡死的 job 确实永久 pending。③GET /internal/forge/:id/billing-state 仅 SYSTEM_DESIGN L107 + MICROSERVICE_BACKEND_SCOPE L247 各一行，无 wire schema；api_spec.md/be_spec_contract.yaml/nailforge tech_design 对 internal/forge 计费端点零命中。ddd delta_v2/v3、ADR-001~013、MISSING_INTERACTIONS*.md、_CONSISTENCY_AUDIT.md 均无修复记录。SYSTEM_DESIGN.md L271 自标「[阻塞] W1–W4 doc 回写…建议先回写再 codegen」，与评审者判断一致。现状说明：MICROSERVICE_BACKEND_SCOPE.md 确实把表名和端点列入了 nailforge 控制面的 Owns/API 清单，说明设计意图已下沉一层，但按「提到了但只有一句话不算覆盖」标准仍属缺口。

</details>

#### - [x] G-43 · 🟠 major · 全部外呼与后台任务的超时/重试/退避数值留白，文档自认「codegen 需自行定占位配置」

**缺什么**: intent TTL、δ 槽池容量、payout 确认阈值+rebroadcast 退避、nonce TTL、download Retry-After、recall 熔断阈值——backend_eng_spec §7.6 与 handoffs §4 明确声明全部 modeled as policy 不给默认值。此外：gateway fan-out 对下游的超时值标 TBD；commerce→payment、nailforge→account reserve/commit/release 这两条用户等待中的同步 REST 无任何超时/重试次数；DeepSeek 单次调用的 HTTP 超时无值（L0「退避重试 2-3 次」有次数无退避曲线/超时）；TTL sweeper 的扫描周期无值；大量写路径声明 serializable 隔离但无 40001 序列化冲突重试策略；DB 连接池/statement_timeout 全簇无一字。SYSTEM_DESIGN ④ policy 17/20 给了建议值（AckWait=90s、Retry-After 3s→30s 封顶 5min、idle 10m/hard 30m 等）但明确标「待拍板、未回写」。实现每个外呼时都要现场拍板。

**取证**: 查 docs/eng_spec/backend_eng_spec.md L385（调参清单显式 deferred）、handoffs.md L189；docs/services/gateway/tech_design.md §5.4（降级策略有、阈值全 TBD L359）；docs/services/nailforge/tech_design.md §2.2 L179（reserve/commit 同步 REST 无超时参数）；docs/services/nailforge/forge_runtime/FORGE_RUNTIME.md §7.3 L637（L0 重试 2-3=运行配置，无退避/超时值）；docs/SYSTEM_DESIGN.md L290/L293（建议值存在但属 25 条开放决策）；grep 全 docs 无 statement_timeout/连接池/serialization failure 重试。

**部分缓解/反例**: /Users/trine/windborne/docs/SYSTEM_DESIGN.md (④C #17-21 给出建议默认值并声明“以默认值落地…不阻塞 codegen”); /Users/trine/windborne/platform/internal/shared/httpx/httpx.go (L35 全局 10s HTTP client timeout)

<details><summary>对抗核查记录（confidence=high）</summary>

缺口属实，且是语料中多层文档自认的、跨版本一致的留白，不是误报。正向证据链完整：(1) L2 权威层 docs/ddd/design_doc_delta_v3.md L280 §13 minor_issues 原文 "Exact tuning params deferred to runtime: intent TTL, amount-slot pool size, payout confirmation threshold + rebroadcast backoff, nonce TTL, download Retry-After, recall breaker thresholds. Modeled as policy, not fixed constants"；(2) eng_spec 层 backend_eng_spec.md §7.6.4 (L384-386) 与 handoffs.md §4.4 (L188-189) 原样转抄该 deferred 清单；(3) L3 各服务文档逐一确认而非修复：payment/tech_design.md §9.3 L771 "运行时调参未定…intent TTL、δ 池容量、payout 确认阈值+rebroadcast 退避、poll TTL——modeled as policy"；account-wallet/tech_design.md L433 "TBD: nonce TTL 具体值"且 §5 TTL sweeper 只写 "cron/内部 ticker" 无周期；entitlement/tech_design.md L170 "Retry-After 的具体秒数是 policy 非常量"；gateway/tech_design.md L359 限流阈值 TBD、§5.4 降级表只有行为无超时值、§5.2 fan-out 无下游超时；commerce/tech_design.md §9.1 L523/526 "具体 TTL/sweep 周期 = 运维调参 TBD"，§4 L191 commerce→payment 同步 REST 无超时/重试次数；nailforge/tech_design.md §2.2 L176-181 reserve/commit/release 同步 REST 只有错误码语义无超时参数；FORGE_RUNTIME.md §7.3 配置表 L0 重试 "2-3 次=运行配置" 无退避曲线无单次 HTTP 超时；(4) 审计层 MISSING_INTERACTIONS_v2.md L61 与 _CONSISTENCY_AUDIT.md A7 行均把调参定性为 "policy(诚实标 TBD)"；(5) grep 全 docs+platform 证实 statement_timeout/连接池仅 1 处命中（gateway 声明自己无库），40001/serialization failure 重试零覆盖（而 api_spec/backend_eng_spec 大量端点声明 serializable 隔离），db.go 骨架无任何池配置。反例只有两处且不足以推翻：①SYSTEM_DESIGN.md ④C #17-21 确实给了一批具体建议值（AckWait=90s/MaxDeliver=5、idle 10m/hard 30m、enqueue 5m/reserve 15m、Retry-After 3s→30s 封顶 5min、retention 7d/24h/30d、reconcile-sweeper 30s 在②土域、LLM_TIMEOUT_S=900s 在 #19 提及），且 C 类标注 "以默认值落地…可热调，不阻塞 codegen"——这缓解了部分锻造域常量的留白，但该清单整体标题是「开放决策清单（需用户拍板）」、值未回写 L3 单一事实源（SYSTEM_DESIGN 自述"单一事实源仍是各服务 L3 文档"），覆盖面也只及锻造域+Retry-After，不覆盖 gateway fan-out 超时、commerce→payment/nailforge→account 同步调用超时与重试次数（SYSTEM_DESIGN L145 commit 矩阵也只写"有界重试 N 次"N 未定）、DeepSeek 退避曲线、各 TTL sweeper 周期、DB 池/statement_timeout、40001 重试；②platform httpx.go 的 10s 是骨架代码里一刀切的 client timeout，无重试/退避/分端点差异，不构成"可照着实现"的文档级覆盖。结论：评审者所列各点均核实成立，按「能否直接驱动后端实现」标准，实现每条外呼仍需现场拍板，isReal=true。

</details>

#### - [x] G-44 · 🟠 major · 域事件消费者(非 forge.jobs)无 MaxDeliver/AckWait/DLQ/毒丸处置——「支付成功但履约失败」的最后一段恢复未闭合

**缺什么**: MaxDeliver=5+DLQ 只对 forge.jobs work-queue 定义。承载履约的域事件消费者——commerce 消费 PaymentSettled/PaymentIntentExpired、account 消费 OrderFulfilled(credit 入账)、entitlement 消费 OrderFulfilled(grant)、nailforge 消费 CreditsReleased——的 JetStream consumer 配置(durable 名、AckWait、MaxDeliver、重投退避)与重投耗尽后的去向(DLQ subject? 丢弃? 无限重投阻塞 stream?)全簇未定义。若 grant 因 bug/坏数据持续失败(毒丸)，只有 commerce 的「paid 但长时间未 fulfilled」告警可见，无死信落点、无 operator 重放消费侧消息的动作(operator actions 只有 Retry outbox relay，是发布侧)。这是 at-least-once+幂等之外，「支付成功履约失败」唯一没写死的恢复段，codegen 写 consumer 骨架时必须现场拍板。

**取证**: 查 docs/MICROSERVICE_BACKEND_SCOPE.md §4.2 L340-346（MaxDeliver/DLQ 仅 forge.jobs）、§6.2（operator 动作无消费侧重放）；docs/SYSTEM_DESIGN.md L112（同样仅 work-queue）；docs/services/commerce/tech_design.md §7.1/§7.3（consumer 只写「常驻订阅」+saga 断告警，无 consumer 配置）；docs/services/account-wallet/tech_design.md L417（事件消费表无重投耗尽处置）；docs/eng_spec/backend_eng_spec.md §5.4/handoffs.md（告警与 runbook 均无 consumer DLQ 项）；grep 全 docs「MaxDeliver|DLQ|redeliver」仅命中 forge.jobs 语境。

<details><summary>对抗核查记录（confidence=high）</summary>

尽全力反驳后未找到任何实现级覆盖，缺口属实。全语料 grep「MaxDeliver|AckWait|DLQ|dead-letter|redeliver|死信」后逐一精读所有命中文件，结论：(1) 消费者投递配置只存在于 forge.jobs work-queue 语境——docs/MICROSERVICE_BACKEND_SCOPE.md §4.2 L340-346（Durable pull/AckExplicit/MaxDeliver=5/forge.jobs.dlq）与 docs/SYSTEM_DESIGN.md L112/L290（AckWait=90s/MaxDeliver=5/DLQ 均在 forge 恢复矩阵 REC 条目下）；§4.1 域事件目录只有 Producer/Consumer/幂等键三列，无任何 consumer 投递配置。(2) 各 L3 服务文档均止步于「订阅+幂等」：commerce tech_design L457 仅列「NATS consumer(PaymentSettled/PaymentIntentExpired)」为进程内组件、L471 告警仅「paid 但长时间未 fulfilled」、L522 还把「fulfill 失败重试二段编排」显式推迟到 P1；account-wallet §4.2(L411-419) 消费表只有幂等键；entitlement L404 仅「grant 消费滞后 lag」warning；nailforge L454 仅「常驻订阅 CreditsReleased{ttl_sweep}」。(3) 运维面无消费侧动作：MICROSERVICE_BACKEND_SCOPE §6.2 operator actions 只有「Retry outbox relay」（发布侧）；backend_eng_spec.md §5.4 告警表与 eng_spec/handoffs.md runbook 清单只有 outbox_lag/runbooks/outbox.md，无任何 consumer DLQ/redeliver 项；be_spec_contract.yaml 对 consumer/NATS 零命中。(4) 近似覆盖均不达标：docs/TECH_DESIGN.md L195「JetStream 持久化+ack/nak/退避重试」是一句话原则，无 durable 名/重投上限/耗尽去向；ADR-004 与 delta_v3 §10/ddd_contract_delta_v3 只定义幂等+causation/ordering 语义，明确不含投递配置；MISSING_INTERACTIONS_v2 的 GAP-Q(STILL-OPEN, P2) 是 HTTP webhook 的 provider re-notify 死信，不是 NATS 域事件消费者——即该缺口连「已知 open gap 登记册」都未收录。(5) 骨架代码反向坐实：platform/internal/shared/bus/bus.go L44-50 用的是 core NATS QueueSubscribe（甚至非 JetStream durable consumer），handler 出错仅 slog 记日志，注释自承「生产应接入重试/死信，见 README」而 platform/ 下并无该 README。综上，「支付成功但履约失败」链路上 commerce/account/entitlement/nailforge 四个域事件消费者的 durable 名、AckWait、MaxDeliver、重投退避、耗尽后去向（DLQ subject 或无限重投）以及消费侧重放动作确实全簇未定义，codegen 写 consumer 骨架时无据可依。

</details>

#### - [x] G-45 · 🟠 major · 服务启动顺序、依赖(DB/NATS)不可用时的启动行为、JetStream stream/consumer 供给归属无定义

**缺什么**: 任务点名的「服务启动顺序与依赖不可用时的行为」全簇没有承接文档：①docker-compose 只有组件清单(postgres+nats+服务)，无 depends_on/healthcheck 顺序；②/healthz 只有一行存在性要求，liveness 与 readiness 是否探 DB/NATS 未定义；③服务启动时 DB/NATS 不可达是 crash-loop 退出还是退避等待，无一字；④JetStream 的 stream(事件流+forge.jobs)与 durable consumer 由谁创建(每服务启动时幂等 ensure? 独立 bootstrap 脚本? 手工?)无任何归属——这直接决定每个 main.go 的启动骨架和 compose/k8s 清单怎么生成；⑤迁移执行(golang-migrate)与服务启动的先后/由谁触发也未写。每项都是 codegen 启动代码时的现场决定。

**取证**: 查 docs/TECH_DESIGN.md §8 L222-226（compose 组件清单+「每服务 /healthz」一行，无顺序/探活语义）、L204（AutoMigrate→golang-migrate 切换但无执行时机归属）；docs/MICROSERVICE_BACKEND_SCOPE.md L523（DoD「health endpoint」一行）；docs/eng_spec/handoffs.md §1（六服务 layout/端口/库，无启动依赖）；grep 全 docs「depends_on|readiness|AddStream|provision|启动顺序」无命中（仅 SYSTEM_DESIGN 空域 watchdog 与 gateway 占位 503 是别的语境）。

<details><summary>对抗核查记录（confidence=high）</summary>

反驳失败，缺口属实。逐项核查结果（含最接近覆盖的现状，均不足"可照着实现"）：① compose 启动顺序：/Users/trine/windborne/docs/TECH_DESIGN.md §8 L222 仅组件清单，/Users/trine/windborne/docs/ARCHITECTURE.md L95/L109/L114 仅"compose 起步、deploy/ 含 postgres init"；全语料 grep depends_on/healthcheck/service_healthy 零命中。② /healthz 语义：TECH_DESIGN L226 与 MICROSERVICE_BACKEND_SCOPE.md L523 各一行；唯一展开处是 /Users/trine/windborne/docs/services/gateway/tech_design.md L353（healthz=进程存活、readyz 可选探下游），但其遗留问题表 L419 把"readyz 是否探下游"明确标 TBD——且该 TBD 只针对 gateway 探下游服务，liveness/readiness 是否探 DB/NATS 全六服务无一定义，其余五个 tech_design 连 health 小节都没有。③ DB/NATS 启动期不可达行为：docs 零字（各 tech_design 只写运行期降级如"payment 不可达→下单 503"）；骨架 /Users/trine/windborne/platform/internal/shared/bus/bus.go 的 nats.Connect 未设 RetryOnFailedConnect（首连失败直接返 error，进程行为未定），db.go Open 即 AutoMigrate 无重试——骨架本身就是现场决定的产物而非规格。④ JetStream 供给归属：SYSTEM_DESIGN.md L112 钉死了 consumer 配置参数（WorkQueue+durable pull+AckExplicit+AckWait=90s+MaxDeliver=5+DLQ），L20 提及 forge.jobs 流存在，但 stream/durable consumer 由谁创建（启动幂等 ensure / bootstrap 脚本 / 手工）全语料 AddStream/CreateStream/provision/bootstrap 零命中；骨架 bus.go 甚至还是 core NATS QueueSubscribe 而非 JetStream。⑤ 迁移执行归属：TECH_DESIGN L204 只说"生产切 golang-migrate、CI 跑迁移校验"（校验≠执行）；migration_plan.md §8 有"Deploy schema before code"的 expand/contract 时序原则（最接近的覆盖），但 up-migration 由谁触发（CI job/Makefile 手工/init container/服务 entrypoint）无归属，backend_eng_spec.md L315-316 只定义了回滚命令；commerce/tech_design.md L462 甚至把种子写入留成"部署期 seed migration / 启动 ensure"二选一未裁决。另外两份兜底清单也不收此项：_CONSISTENCY_AUDIT.md F-01~F-13 全是领域层漂移，MISSING_INTERACTIONS_v2.md §3 STILL-OPEN 表只覆盖交互逻辑（GAP-Q/调参等）——即此缺口连"已知未决"都没挂号。结论：评审者五个子点全部成立，每项都会成为 codegen 生成 main.go 启动骨架与 compose 清单时的现场决定。

</details>

#### - [x] G-46 · 🟠 major · webhook 处理持续失败无死信/有界重试/人工重放(GAP-Q 有意延期 P2)，恢复依赖第三方未文档化的重投行为

**缺什么**: payment 把「webhook 验签通过但本地处理失败(DB 写失败/settle 异常)」的恢复完全押在「不返回 success → V免签 server 会重投」上，但 V免签重投的频率/时长/放弃条件无契约(第三方挂机 App)，BTCPay 侧返 400 后的重投策略同样未引用；无 webhook_failures 台账、无重试阈值告警、无人工重放工具。MISSING_INTERACTIONS_v2 自认：配错密钥时「每一笔真实支付都静默失败且无告警面」是已声明风险(webhook_sig_invalid 告警与 vmq 心跳只覆盖验签失败与监控端死亡，覆盖不到验签通过但落库持续失败的情形)。L1 把它定级 P2 有意延期——是诚实的，但这是钱路 P0 入口，实现 webhook handler 时「处理失败返回什么、重投多久后放弃、放弃后落哪」仍需现场拍板。

**取证**: 查 docs/diagrams/MISSING_INTERACTIONS_v2.md L29/L59（GAP-Q STILL-OPEN，conscious deferral，风险声明原文）；docs/services/payment/tech_design.md L359/L546（「否则不返回 success（V免签 server 重投）→ log + alert」为全部处置）、§7 L663（仅 webhook_sig_invalid 告警）；docs/eng_spec/backend_eng_spec.md §5.4（vmq_monitor_down 心跳，无 webhook 处理失败类告警）；docs/eng_spec/handoffs.md L131-140（runbook 清单无 webhook 重放工具）；docs/TECH_DESIGN.md §11（限流/重试死信列 P2）。

<details><summary>对抗核查记录（confidence=high）</summary>

穷尽搜索后无法反驳，缺口属实。逐个排查反驳候选：(1) /Users/trine/windborne/docs/services/payment/tech_design.md：处理失败的全部处置确为「不返回 success（V免签 server 重投）→ log + alert」（§2.1 L359、§5.1 L546）；§3 schema 明列 payment_db 仅 6 张表（payment_intents/amount_locks/payouts/hot_wallet_ledger/idempotency_keys/outbox，L378），无 webhook_failures 台账；§7.2 告警表只有 webhook_sig_invalid/vmq_monitor_down/quarantine/outbox_lag 等，无「验签通过但落库失败」类告警；§7.1 runtime worker 仅 3 个（intent TTL sweep / payout poll worker / outbox relay），无 paid-but-unsettled 的兜底对账 worker；更关键的是 §9.3「开口/TBD 诚实残留」8 条里根本没列 GAP-Q——该缺口连本服务自己的残留清单都没进。(2) docs/eng_spec/backend_eng_spec.md §5.4：告警全表无 webhook 处理失败项（http_5xx_rate 是通用兜底，但 V免签轨语义是「HTTP 200 + 非 success body」可不触发 5xx，且 handler 内部失败返回什么状态码全语料未规定）。(3) docs/eng_spec/handoffs.md §3 runbooks_to_author 共 9 个 runbook（L131-140），无 webhook 重放/补单工具。(4) docs/eng_spec/api_spec.md §3.1 与 tech_design 同源，无重试契约。(5) ddd 侧：ADR-008 幂等只覆盖「成功 settle 后的重复回调」，ADR-010 quarantine 只覆盖「金额不符」——都是另一个失败类别，不覆盖「验签+金额都对但 DB COMMIT 失败」。(6) L3 权威图 docs/services/payment/diagrams/seq_webhook_reconcile.mmd 三条 rail（settle/quarantine/expire）没有任何「settle 事务失败」分支。(7) 修复记录侧反而正面坐实：docs/diagrams/MISSING_INTERACTIONS_v2.md L29/L59 明写 GAP-Q「STILL-OPEN (consciously deferred, L1 P2)」「v3 does NOT add a webhook_failures ledger / bounded-retry / alert-after-threshold / manual replay tool」；diagram_contract.yaml L85 still_open_after_v3 含 GAP-Q；raw_source/seq_recharge_v2.mmd L69 与 seq_webhook.mmd L35/L55 均带 GAP-Q STILL-OPEN 注记；failure_guard_report.md L135-139 也确认残留；TECH_DESIGN.md §11 L267 将「限流/重试死信」列 P2。V免签重投的频率/时长/放弃条件全语料无契约（仅一句「server 会重投」），BTCPay 收到 400 后的重试策略也未引用任何文档。唯一可指出的细微缓解（非反驳）：配错密钥场景会触发 webhook_sig_invalid ticket 告警（tech_design §7.2 L663），故「错密钥完全无告警面」略有夸大——但评审者详情里已自行澄清此点，且其核心主张「验签通过但落库持续失败无告警/无死信/无有界重试/无人工重放，实现 handler 时返回语义与放弃路径需现场拍板」完全成立。

</details>


### 外部集成

#### - [x] G-47 · 🔴 blocker · 微信(V免签)轨的「金额尾数」机制跨文档自相矛盾，amount_locks 表无 currency/provider 列

**缺什么**: CNY 轨到底加不加唯一尾数、settle 时精确匹配哪个金额，三套说法并存：(a) TECH_DESIGN §4.1 与 glossary『AmountLock』词条、external_systems.mmd 都说 V免签轨用 amount_locks 叠加 +0.01..0.99 CNY 尾数（『payment 必须实现的并发关键件』）；(b) PRICING_AND_BILLING §2 流程图写微信收款『金额=N 元』、settle 条件『金额=N』（无尾数）；(c) payment L3（codegen 权威）§6.1 只定义 δ∈0.000001..0.000999（6dp，仅 USDT 语义），微信轨仅一句『用 price_rmb 带 2dp』，未说是否分配尾数。叠加两个实现级缺口：payment L3 §3.2 的 amount_locks DDL（id/intent_id/locked_amount/state/expires_at）没有 currency 或 provider 列，CNY 与 USDT 金额共用同一个 EXCLUDE 唯一空间（¥100.01 与 100.01 USDT 会互斥）；notify 回调里 price 与 reallyPrice 两个金额字段的语义差异（V免签服务端自己会调价产生 reallyPrice）从未解释，exact-match 应比对哪个字段、与我方预分配尾数是否冲突，无任何文档裁决。不裁决则微信轨对账逻辑无法写。

**取证**: 查过 docs/TECH_DESIGN.md §4.1（行 159-165，尾数『如 +0.01..+0.99』写在 V免签节内）；docs/PRICING_AND_BILLING.md §2（行 42/49，微信金额=N 无尾数）；docs/services/payment/tech_design.md §1.2/§3.2/§6.1（δ 只定义 6dp USDT 域；amount_locks DDL 无 currency 列；mermaid 注『微信轨用 price_rmb 带 2dp』）；docs/ddd/glossary/glossary.md 行 109（AmountLock=V免签轨 +0.01..0.99）；docs/diagrams/external_systems.mmd 行 35（VMQ 块内分配 0.01..0.99 尾数）；docs/diagrams/raw_source/seq_webhook.mmd 行 24（匹配 reallyPrice）——price vs reallyPrice 语义全簇无一处解释。

**部分缓解/反例**: /Users/trine/windborne/docs/ddd/glossary/glossary.md (行122 AmountMatch 例 "reallyPrice == expectedAmount → settle")、/Users/trine/windborne/docs/diagrams/raw_source/seq_webhook.mmd (行24)、/Users/trine/windborne/docs/diagrams/raw_source/seq_recharge.mmd (行46) —— 三处图注/词条例句指向用 reallyPrice 做精确匹配，但仅此一句、且不在 codegen 权威 L3 中，不构成实现级覆盖

<details><summary>对抗核查记录（confidence=high）</summary>

反驳失败，缺口属实，且全部三个子点逐一核实成立。(1) CNY 尾数三套说法并存且无任何文档裁决：说法A（V免签轨加 0.01..0.99 尾数）见 TECH_DESIGN.md:159-166(§4.1)、glossary.md:109(AmountLock 词条明写 "used by the V免签 rail...+0.01..+0.99")、external_systems.mmd:35(VMQ 块内分配 0.01..0.99)、ENGINEERING_LOGIC.md:107(微信唯一金额分配器)、data_interaction_doc.md:50/91(标注 faithful verbatim)、seq_recharge.mmd:35(F0="all 0.01..0.99 in use")、MISSING_INTERACTIONS.md:84(~99 concurrent CNY orders)、ADR-010 Context("V免签 rail matches by unique fiat tail")；说法B（微信金额=N 无尾数）见 PRICING_AND_BILLING.md:42(W1 微信收款单 金额=N 元)、:49(settle 条件"微信成功回调 且 金额=N")、§4/§7 δ 仅出现在 USDT 语境；说法C（codegen 权威 payment L3）自身内部也矛盾：§1.2(行108)称每个 intent（含 wechat_vmq）都有 expected=base+δ 和 child AmountLock，但 §1.2 行126 和 §6.1 行592-604 只定义 δ∈0.000001..0.000999（6dp，¥→USDT 报价流程内），微信轨仅一句 mermaid 节点注"微信轨用 price_rmb 带 2dp"，从未说微信 intent 是否分配尾数、尾数域多大、AmountLock 是否落行。MICROSERVICE_BACKEND_SCOPE.md:188-190 同样只给 USDT 公式。更糟的是 context_map.md:311 与 _CONSISTENCY_AUDIT.md:70 声称"δ∈0.000001..0.000999 L1/L2/L3 逐字一致✅"——该断言本身与 TECH_DESIGN:161/glossary:109 相悖，审计 F-01~F-13 无一条覆盖此矛盾，即官方一致性审计漏检了这一点（是掩盖而非裁决）。(2) amount_locks 无 currency/provider 列：payment L3 §3.2(tech_design.md:405-418) 与 migration_plan.md:235-251 两份 DDL 完全一致，列仅 id/intent_id/locked_amount/state/expires_at，EXCLUDE (locked_amount WITH =) WHERE state='held' 使 CNY 与 USDT 共用同一唯一空间；repository_paymentintent.yaml:29 同样只写 unique(locked_amount) where pending。无任何 delta/回写文档补 currency 列。若按说法A微信也建锁，两笔同价微信单（无尾数时）会直接互斥 503，跨币种数值碰撞（如 100.01）也无隔离——均无文档处理。(3) price vs reallyPrice：两字段在全语料只出现在验签拼串公式与 notify 参数列表中（TECH_DESIGN:162-163、payment L3 §0.2/§2.1/§5.1、external_systems.mmd:40-41）；唯一指向匹配字段的是 glossary:122 例句和 seq_webhook.mmd:24/seq_recharge.mmd:46 两张 v1 原始图（expectedAmount == reallyPrice），但 codegen 权威 payment L3 的 §6.2 reconcile(paid_amount) 与 Provider.VerifyCallback 返回值从未指明 paid 取自哪个字段，且全语料无一处解释 price 与 reallyPrice 为何会不同（V免签服务端自行调价机制）、该调价与我方预分配尾数是否冲突。结论：三个实现级问题（CNY 轨尾数有无及取值域、amount_locks 币种隔离、reallyPrice 语义与匹配字段）在可照着写代码的层面均未被任何文档覆盖，微信轨对账逻辑确实无法直接实现。

</details>

#### - [x] G-48 · 🔴 blocker · token 成本闸（锁定不变量 token_cost_gate）的预估算法与阈值完全未定，依赖未拍板的产品决策

**缺什么**: 『进 forging 前对 spec 预估 DeepSeek token、超单次上限→rejected 连 reserve 都不发』被三层文档（ARCHITECTURE v0.2、PRICING §3、nailforge L3 不变量表）锁为硬不变量，但『预估』怎么算（按 spec 字数？按 wind 澄清产出的 organ-nail 链长？）没有任何算法描述；闸值常量被 nailforge L3 §9④ 明确标 TBD，且依赖 §9② 流水线深度（完整 9 原子 vs 轻量）的产品拍板——文档自己写『未拍板前不写死实现』『轻量线闸低、9 原子线闸高』。运行中累计闸有建议值（SYSTEM_DESIGN #17：FORGE_TOKEN_BUDGET=400000/ATOM_MAX_TOKENS=32000），但进 forging 前的预估闸（rejected 路径，/v1/forge 受理逻辑的第一道分支）没有可实现的输入→输出定义。codegen 只能放一个永真/永假的占位谓词，意味着 rejected 状态、forge_token_gate_rejected_total 指标、『首免超闸仍 reject』测试全部悬空。

**取证**: docs/services/nailforge/tech_design.md §1.1 inv2/§5.3/§6/§9（行 108/380/406/516-520：『闸值+预估算法=运行期配置，具体常量 TBD §9④』，依赖 §9② 拍板）；docs/services/nailforge/forge_runtime/FORGE_RUNTIME.md §6.2（行 585-589 双闸澄清，预估闸归控制面但无算法）、§7（『全局 token 成本闸 L2=TBD 依 §9② 拍板』）；docs/SYSTEM_DESIGN.md 开放决策 #9（行 279，流水线深度直接决定闸常量）、#17（行 290，仅给运行中累计闸建议值）；docs/PRICING_AND_BILLING.md §3（行 69-70 只有流程框，无算法）。

<details><summary>对抗核查记录（confidence=high）</summary>

穷尽搜索后未找到任何实现级覆盖，缺口属实。逐处核查结果：(1) docs/services/nailforge/tech_design.md 自己在 §1.1 inv2（L108）、§5.3（L380）、§6 注7（L442）、§7（L456）、§9④（L520）五处反复声明「闸值 + 预估算法 = 运行期配置，具体常量 TBD §9④」且依赖 §9②（轻量 vs 9 原子）拍板——这是有意识的延期，但延的恰是 /v1/forge 受理逻辑第一道分支的输入→输出定义。(2) forge_runtime/FORGE_RUNTIME.md §6.2（L585-589 双闸澄清）和 agent_fire.md §9 第2条（L458「闸值、cost_usd 换算、预估算法 = 运行期配置，待拍板」）只澄清了双闸归属（预估闸归控制面、累计闸归执行面），没给预估算法；agent_wind.md L76 还明确「风不预估生成 token（产 a1_inputs 时可标注预估规模供 reserve 参考）」——连预估输入来源都只是一句可选标注。(3) SYSTEM_DESIGN.md #17（L290）的 FORGE_TOKEN_BUDGET=400000/ATOM_MAX_TOKENS=32000 属于 C 类 policy（运行中累计闸，config.py），而预估闸常量被归在 B 类 #9 产品决策（L279「机器不能代决」），两者文档自己就区分了，不构成覆盖。(4) eng_spec 三件套（api_spec.md L141/147、backend_eng_spec.md L46/201/208、be_spec_contract.yaml）只定义了错误码 ErrTokenBudgetExceeded 和「check token budget, then reserve」的顺序，无算法无阈值。(5) MICROSERVICE_BACKEND_SCOPE.md §8 成本控制表只有「Pre-reserve token estimate gate | Required」「Free forge token cap | Same or lower than paid cap」——纯需求标记。(6) context_map.md L272 写明「token 预估闸（步集/语义 TBD）」。(7) ddd/design_doc.md 及 delta_v2/v3、ddd_contract 三版 yaml、repositories/*.yaml（forge_jobs 无 estimated_tokens 字段）、两套 ADR、MISSING_INTERACTIONS v1/v2、handoffs、platform/ Go 骨架对该预估闸零提及。现状评估：累计闸（L2 执行面）有完整可实现定义（token_spent 累加 + 400000 预算 + fail_release），但进 forging 前的预估闸只有「存在性 + 时序位置 + 错误码 + 指标名」，预估函数 f(intent_brief)→estimated_tokens 的算法、输入字段、阈值常量在全语料中无任何候选定义，codegen 确实只能放占位谓词，rejected 路径/forge_token_gate_rejected_total/「首免超闸仍 reject」测试（tech_design §8④ L476）全部不可验证。评审者描述准确。

</details>

#### - [x] G-49 · 🟠 major · BTCPay 集成停在叙述级：invoice 创建关键参数未定值、webhook 完整 payload 与 paid 金额/确认数的数据来源缺失、underpay/expired 事件路径未建模

**缺什么**: 开票只写到 {amount, currency, metadata:{orderId}}：currency 字面值传什么（USD？USDT？决定 BTCPay 是否再做一次汇率换算、直接破坏金额即键）未指明；USDt-TRC20 的 payment method id 被 TECH_DESIGN 明示『落地前核对』；intent TTL 与 invoice expiration 的映射未提。webhook 侧只声称 InvoiceSettled{invoiceId, metadata.orderId, amount}，但完整 payload schema（deliveryId/type/timestamp 等）没有；payment L3 §6.2 对账图有『USDT confirmations 达阈值』判定，而 InvoiceSettled payload 里确认数从何而来、是否需要回查 GET /invoices/{id} 取 paid 金额，无文档回答——quarantine 的 underpay/overpay 判定恰恰需要 paid 金额。且 BTCPay 少付不会发 InvoiceSettled（发的是 InvoiceExpired/ReceivedPayment 类事件），全簇 grep 无任何文档提及这些事件，USDT 轨的 underpay→quarantine 路径实际上没有触发源。另 PRICING §4 的 USDT 对账画的是『poll TronGrid 监听入账、金额==某 expected』直连链监听，与 payment L3 的 BTCPay invoice+webhook 模型是两套叙事，未声明谁废弃谁。

**取证**: docs/TECH_DESIGN.md §4.2（行 169-177：currency 未定值、『多链以插件版本为准，落地前核对 payment method id』）；docs/services/payment/tech_design.md §4.2/§5.2/§6.2（行 528/550-555/616-618：payload 仅三字段、CONF 阈值判定无数据来源）；docs/diagrams/external_systems.mmd BTCPay 块（仅 invoiceId+checkout link）；grep 全 docs 无 InvoiceExpired/InvoiceReceivedPayment/partial-payment 任何提及；docs/PRICING_AND_BILLING.md §4（行 97『poll TronGrid 监听入账』与 BTCPay webhook 模型并存未收口）。

<details><summary>对抗核查记录（confidence=high）</summary>

缺口属实，且评审者的每个子点均经全语料 grep + 精读核验无反例。(1) currency 定值：仅 {amount, currency, metadata:{orderId}} 模板在 docs/TECH_DESIGN.md:173、docs/services/payment/tech_design.md:552、docs/diagrams/data_interaction_doc.md:51、docs/diagrams/external_systems.mmd:54 四处复读，无处写明传 USDT 还是法币（传法币会触发 BTCPay 汇率换算、直接破坏金额即键）。(2) payment method id：TECH_DESIGN.md:172 明示「落地前核对」，payment L3 §5.2 未补，L3 §9.3 的 TBD 清单也未继承此 TODO。(3) intent TTL↔invoice expiration 映射：grep expiration/monitoringMinutes 零命中。(4) webhook payload：最详仅 L3 §4.2 行528 的三字段叙述 InvoiceSettled{invoiceId, metadata.orderId, amount}，无完整 schema；且真实 BTCPay InvoiceSettled payload 不带 paid 金额，全语料无 GET /invoices/{id} 回查建模（grep 零命中），quarantine 所需 paid 金额获取路径悬空。(5) confirmations 来源：L3 §5.2(行554) 说 InvoiceSettled 即达确认数（BTCPay 判定），但 §6.2(行616-618) 和 seq_webhook_reconcile.mmd 又把「确认数达阈值」画成 payment 自身判定步骤且无数据输入，两图矛盾未收口。(6) underpay 触发源：grep InvoiceExpired/ReceivedPayment/partial payment 全语料零命中；seq_webhook_reconcile.mmd:44 明确只认 InvoiceSettled、skip 其余——BTCPay 少付不发 InvoiceSettled，USDT 轨 underpay→quarantine 确无触发源；ADR-010 mismatch 政策语境是 V免签轨，未覆盖 BTCPay partial。(7) 双叙事：PRICING_AND_BILLING.md:97 的「poll TronGrid 监听入账」与 payment L3 webhook 模型并存，无废弃声明，且 L3 §9.1 自检声称「跨 doc 矛盾仅 Refund 1 处已裁决、无其它」，明示否认此矛盾；_CONSISTENCY_AUDIT.md 和 MISSING_INTERACTIONS_v2.md 均无相关 finding 或修复记录。现状定性：BTCPay 集成在验签（HMAC raw-bytes + 定时比较）和 happy path（InvoiceSettled→精确匹配→settle-once）上是实现级的，但开票参数定值、完整 payload 契约、paid 金额/确认数数据来源、非 Settled 事件路径、与 PRICING 旧 poll 模型的收口五项确实停在叙述级，无法直接驱动 codegen。

</details>

#### - [x] G-50 · 🟠 major · V免签 createOrder 出站半边契约不到字段级：请求签名公式、URL、响应 schema 全缺，靠 GitHub 源码指针兜底

**缺什么**: 入站 notify 验签是逐字契约（可直接实现），但出站下单只有参数名清单 createOrder(payId, type, price, param, notifyUrl, returnUrl, sign)：(1) createOrder 自己的 sign 计算公式（与 notify 的 md5 拼接不同序/不同字段）任何文档都没给；(2) 请求的 URL path、HTTP method、部署地址配置项未写；(3) 响应 schema 完全缺失——二维码/payUrl/订单超时/V免签侧 reallyPrice 从哪个字段取，external_systems.mmd 只画了一句『QR for that exact amount』；(4) payId 取值与我方 order_no/intent_id 的映射、param 字段装什么未定。TECH_DESIGN §13 把 vmqphp/Vmq 两个 GitHub 仓库列为来源，等于要求实现者读上游 PHP 源码反推——与 payment L3 自称『自包含、实现者不必翻阅其它文档即可落地』不符。附带：vmq_monitor_down 告警用 up{job="vmq_monitor"}，但监控 App 的存活如何变成 Prometheus 抓取目标（V免签 server 有无状态接口、还是自建 exporter）无机制描述。V免签为 P1，不阻塞 P0 BTCPay 先行，但 adapter codegen 无法照写。

**取证**: docs/TECH_DESIGN.md §4.1（行 159 仅参数名）与行 284（指向 github.com/szvone/vmqphp、Vmq 源码）；docs/services/payment/tech_design.md §5.1（行 542-548 复述同一参数清单，无 sign 公式/URL/响应）；docs/diagrams/external_systems.mmd 行 37-39（响应仅『QR for that exact amount』）；docs/diagrams/data_interaction_doc.md §3 表（同级粒度）；docs/eng_spec/backend_eng_spec.md 行 272-277（vmq_monitor_down 告警存在但无心跳采集机制）。

**部分缓解/反例**: /Users/trine/windborne/platform/internal/shared/config/config.go

<details><summary>对抗核查记录（confidence=high）</summary>

缺口属实。全语料 grep+精读后：(1) createOrder 请求侧 sign 公式无任何文档给出，唯一 md5 公式是 notify 验签的 md5(payId+param+type+price+reallyPrice+key)；(2) createOrder 的 URL path/HTTP method/参数编码全缺——唯一部分反证是 platform/internal/shared/config/config.go 行 22-23/53-54 已定义 VMQ_BASE_URL/VMQ_KEY 配置项（"部署地址配置项未写"这半句不成立），但该反证反而暴露新不一致：骨架代码用 VMQ_KEY 而 docs/eng_spec/handoffs.md 行 167 用 VMQ_COMM_KEY；(3) 响应 schema 字段级完全缺失，仅"返回收款二维码"一句话（TECH_DESIGN.md:159、services/payment/tech_design.md:542）、external_systems.mmd:38 的"QR for that exact amount"、抽象 PayInfo {qr/redirect, providerRef}（仅出现在图中），payment L3 行 332 的 Provider port 甚至把返回值写成 payInfo any（无类型）；(4) payId 与 order_no/intent_id 的映射、param 内容无一处定义，ProviderRef VO（design_doc.md:119）只规定回调侧关联，不规定下单侧取值；(5) TECH_DESIGN.md:284 确以 GitHub 仓库指针兜底，与 services/payment/tech_design.md 行 46"自包含——实现者不必翻阅其它 L2 文档即可落地"自相矛盾；(6) vmq_monitor_down 用 up{job="vmq_monitor"}（backend_eng_spec.md:272、payment tech_design:662）但监控 App 如何成为 Prometheus 抓取目标无机制描述，TECH_DESIGN.md:227 仅"复用 watchdog 模式"一句，handoffs.md:138 引用的 runbooks/vmq_watchdog.md 是待产出物且不存在，SYSTEM_DESIGN.md:203 的 heartbeat 机制属记忆系统容器而非 vmq。修复记录核查：MISSING_INTERACTIONS.md/v2 仅覆盖 mismatch/quarantine、验签失败死信、ACL purity，未触及出站契约；_CONSISTENCY_AUDIT.md 无 vmq 条目；ddd delta_v2/v3 与全部 ADR 亦未补。入站 notify 契约确实可照写，出站 createOrder 的 adapter 无法从语料 codegen。

</details>

#### - [x] G-51 · 🟠 major · DeepSeek API 调用契约零文档化，LLMForgePort 新旧两套形态未收口，cost_usd 换算价卡与 key 池参数缺失

**缺什么**: 作为唯一的核心生产外部依赖，DeepSeek 没有任何 API 级契约：endpoint/base_url、model id（仅 agent_wind 顺带一句『DeepSeek-chat（不动 R1）』、earth『更强模型』选型明示 TBD）、鉴权头、请求/响应 schema、usage 字段如何映射到 forge_steps.detail 的 {prompt_tokens, completion_tokens, model, cost_usd} 全未写；FORGE_RUNTIME §4 的 _call_deepseek(system,user,temperature,max_tokens) 是伪代码，且自注『←call_gemma（换 DeepSeek 端点）』——现有实证脚本 run_*.py 跑的是本地 Gemma(127.0.0.1:11435)。cost_usd 要落库供毛利核算（PRICING §8），但 DeepSeek 价卡（输入/输出/cache-hit 每百万 token 单价）任何文档都没有，¥0.5/次只是聚合假设，cost_usd 字段无法计算。端口形态冲突未裁决：nailforge L3/context_map 是 ParseIntent/GenerateArtifact/Validate 三方法（自标『步集/语义 TBD』），FORGE_RUNTIME 是五域 LangGraph 按域路由（水/空另需文档端口、记忆端口）。多 key relay 在 SYSTEM_DESIGN 有好的行为设计（429 换 key/5xx 同 key 退避/耗尽→escalate llm_unavailable），但 key 池规模、各 key RPM/TPM 是开放决策 #15，relay 容量与 C_max 无法定。文档自身把 DeepSeek 能否撑理论推理列为 TBD-B（PoC 验证项），属诚实 deferred，但 adapter+relay 的 codegen 仍需现场拍板大量接口细节。

**取证**: docs/services/nailforge/tech_design.md §5.3（行 377-382：端口仅三方法名，『模型选型/prompt 工程不在本服务设计范围』）；docs/services/nailforge/forge_runtime/FORGE_RUNTIME.md §4（行 388-457：_call_deepseek 伪代码、run_*.py 实证为本地 Gemma、TBD-B）、§7 模型路由表（行 601-609，earth 选型 TBD）；docs/SYSTEM_DESIGN.md 行 74（relay 行为设计）、行 285（开放决策 #15 key 池来源/规模/RPM/TPM 未定）；grep 全 docs 无 api.deepseek/chat-completions/价卡数字；docs/services/nailforge/tech_design.md §3.2（行 231-238：forge_steps.detail 要记 cost_usd 但无单价来源）。

<details><summary>对抗核查记录（confidence=high）</summary>

穷尽搜索后无法反驳，缺口属实。逐点核查：(1) API 契约零文档化——全语料 grep api.deepseek/chat/completions/鉴权头/请求响应 schema 零命中；对比之下 docs/services/payment/tech_design.md:552 给 BTCPay 写了完整 API 级契约（POST /api/v1/stores/{storeId}/invoices + Authorization: token <APIKEY> + body schema），证明语料对其他外部系统有 API 级文档能力，唯独 DeepSeek 没有；platform/internal/shared/config/config.go 也无任何 DEEPSEEK/LLM 环境变量。(2) cost_usd 价卡缺失——全语料无任何每百万 token 单价数字（grep 百万/per million/价卡/0.27/1.10 等零命中）；更严重的是 agent_fire.md:299/304 写 cost_usd 来源为「DeepSeek usage」（token_spent.cost_usd += usage.cost_usd），但 DeepSeek API 的 usage 对象并不返回美元成本，该字段必须本地按价卡换算，而 agent_fire.md:458 自己承认「cost_usd 换算、预估算法 = 运行期配置，待拍板」——换算逻辑明示未决。(3) 端口形态未收口——nailforge/tech_design.md:379/394 与 context_map.md:272 固定三方法 ParseIntent/GenerateArtifact/Validate（自标步集/语义 TBD §9②），而 FORGE_RUNTIME.md:601-605 五域路由表中 water 标「（文档生成端口）」、void 标「（记忆端口）」均无名无 spec，earth 选型 TBD-B（行 603/609），两套形态无任何 ADR 或 delta 裁决（ADR-001~013 全部与 LLM 无关，delta_v2/v3 只补 Discovery/Payout 等）。(4) key 池参数缺失——SYSTEM_DESIGN.md:285 开放决策 #15（key 池来源/规模/RPM/TPM）与 :291 #18（RELAY_MAX_INFLIGHT_PER_KEY）均明示未定；relay 仅有行 74 一行行为设计，无接口/数据结构/配置 schema。(5) MISSING_INTERACTIONS.md 与 _v2 中 deepseek/llm/relay 零命中，无修复记录。部分缓解项需说明现状：relay 退避行为设计（429 换 key/5xx 退避/耗尽 escalate）质量不错，agent_fire.md:249 给了 call_deepseek_with_retry 复用 call_gemma 的 curl 重试模式，agent_water.md:203 给了 temperature 建议值，agent_wind.md:210/341 点名 DeepSeek-chat 不动 R1——但这些都是行为/伪代码层，距「codegen 可照着实现 adapter」缺 endpoint、model id 常量、鉴权、请求/响应 schema、usage→cost_usd 换算价卡、key 池配置 schema 全部要素。文档把 TBD-B/决策 #15 列为 deferred 属诚实标注，但不改变「外部集成契约缺口存在」的事实。

</details>

#### - [x] G-52 · 🟡 minor · V免签 monitor App 二维码生命周期与 intent TTL 的耦合未定义

**缺什么**: V免签订单在其服务端有自己的超时（createOrder 后二维码有效期），payment 侧 PaymentIntent 也有自己的 TTL sweep（expired→释放尾数）。两个超时谁长谁短、payment expire 后 V免签侧订单是否需要主动关闭（有无 closeOrder 类接口）、V免签超时后迟到付款（用户付了但单已 expired）落到哪个分支（wrong_slot quarantine 还是丢失），无文档讨论。USDT 侧同样存在 intent expired 后链上迟到入账的归宿问题，仅能从『金额≠任何 expected→quarantine』间接推断。不阻塞主链路 codegen，但上线后必然遇到的对账边角。

**取证**: docs/services/payment/tech_design.md §1.2/§7.1（intent TTL sweep 只写本侧 expire+释放 δ，无 provider 侧关单动作）；docs/TECH_DESIGN.md §4.1（无二维码有效期/关单接口描述）；docs/PRICING_AND_BILLING.md §4（『TTL 内无入账→expired』，迟到入账未提）；docs/diagrams/raw_source/seq_recharge_v2.mmd F3（intent 过期路径同样未画 provider 侧动作）。

**部分缓解/反例**: /Users/trine/windborne/docs/diagrams/MISSING_INTERACTIONS_v2.md (GAP-S RESOLVED-in-v3, 行21/78-80); /Users/trine/windborne/docs/diagrams/raw_source/seq_recharge_v2.mmd:87; /Users/trine/windborne/docs/diagrams/raw_source/state_order_v2.mmd:26; /Users/trine/windborne/docs/services/payment/tech_design.md §1.2 Settle() 的 ErrIntentTerminal 终态守卫

<details><summary>对抗核查记录（confidence=high）</summary>

反驳失败，缺口属实，但需区分四个子项的覆盖程度。【已部分覆盖的子项：迟到付款防错单】GAP-S 在 MISSING_INTERACTIONS.md 提出、MISSING_INTERACTIONS_v2.md 标记 RESOLVED-in-v3，并明确写了'a late payment can no longer settle the wrong order'；seq_recharge_v2.mmd F3 注记和 state_order_v2.mmd 注记写了'released tail not reused until grace window - a late webhook for an expired intent is rejected by intentId, not by amount alone'；payment/tech_design.md §1.2 的 Settle() 对 expired 状态返回 ErrIntentTerminal（终态不可迁移）。即「迟到付款误结算到复用尾数的别人订单」这一风险在设计上有防线。但这恰是任务定义的'只有图注一句话没有字段'：(a) grace window 从未落入 L3 schema——amount_locks 只有 held/released 两态、EXCLUDE 约束仅限 WHERE state='held'，released 尾数立即可复用，schema 与 v2 图注直接矛盾，且 ddd_contract_delta_v3.yaml:65 'NEVER reuse a tail; expired intents free slots' 语义含混；(b) handler 层无 expired 分支——seq_webhook_reconcile.mmd 的 reconcile core 只有三分支（已 settled 幂等/精确匹配 settle/mismatch quarantine），验签 OK 但 intent 已 expired 的 webhook 落在哪里完全未画：返不返 success（不返则 V免签无限重投）、真金白银是否记录为 quarantine 还是凭空丢失、是否升级 operator，全部未定义——评审者问的'落到哪个分支'确实无答案。【完全未覆盖的子项】(1) V免签二维码有效期与 intent TTL 谁长谁短：全语料 grep 无任何 V免签服务端超时/二维码生命周期描述，payment/tech_design.md §5.1 只写 createOrder 返回二维码；delta_v3 §13 明示'exact intent TTL...deferred to runtime' 但只是参数值，耦合关系无人讨论。(2) closeOrder 类主动关单：全语料零命中（closeOrder/关单/主动关/cancelOrder 均无），TTL sweep（§7.1 worker 1 + seq_webhook_reconcile.mmd 灰区）只做 DB 内 expire+释放δ+outbox，无任何 provider 侧动作，连'V免签无关单接口故不做'这样的显式裁决都没有（对比 refund 有显式裁决'无 refund API'）。(3) USDT 侧：BTCPay invoice 自身有效期及 InvoiceExpired/InvoiceInvalid 事件全语料无提及，只写'只认 InvoiceSettled、忽略 InvoiceCreated/InvoiceProcessing'；若链上确认慢于 intent TTL、InvoiceSettled 迟到，同样落入上述未定义的 ErrIntentTerminal 黑洞。综上：评审者声称的耦合/关单/迟到归宿三点中，仅'防错单'有设计级（非实现级）防线，其余均为真实缺口；按'可照着实现'标准 isReal=true。同意评审者的severity判断：不阻塞主链路 codegen（终态守卫保证不会错结算），但 webhook handler 的 expired 分支行为（回执语义+迟到款记录）在 codegen 时就必须做出决定，目前无文档可依。

</details>


### codegen就绪

#### - [x] G-53 · 🔴 blocker · 锻造域没有单一权威模型：/v1/forge 请求体、forge_jobs/forge_steps schema、流水线步集、计费锚点、重锻次数五处互相矛盾，且产品定义 4 项 TBD 明令「未拍板前不写死实现」

**缺什么**: nailforge 服务和 forge-worker 是首发主营，但 codegen 无法确定：①请求体是 {spec}（nailforge L3、migration_plan forge_jobs.spec jsonb）还是 {intent_brief, materials_ref?}（api_spec §5、MICROSERVICE_BACKEND_SCOPE §3.6）——forge_jobs 表没有 intent_brief 列；②forge_steps.step 枚举是 parse|generate|validate|package（migration_plan §6.2）还是 wind/fire/earth/water/void 五域 phase（SCOPE §3.7、FORGE_RUNTIME §2）；③计费 commit 触发点是「pipeline 全步 ok」（nailforge L3 §6）还是 engrave/土审通过（FORGE_RUNTIME §5.3/agent_earth），nailforge L3 §9.1 把成功判定列为 TBD③；④同一 paid forge 内重锻次数 SCOPE §8 写 0（MVP），FORGE_RUNTIME §2.4 写 reforge_count≤3，SYSTEM_DESIGN policy17 给 MAX_REFORGE=3——两份都自称权威；⑤SCOPE 含 forge_commit_intents 表与 3 个 internal billing 端点，migration_plan 无此表、api_spec 无此端点（SYSTEM_DESIGN ④A.4 自认 W1-W4 未回写）。nailforge L3 §9.1 明文 4 项产品决策（spec 形态/流水线深度/成功判定/重试计费）「未拍板前不写死实现」，直接卡死 /v1/forge DTO、forge_db DDL、计费钩子的生成。

**取证**: 查 /Users/trine/windborne/docs/services/nailforge/tech_design.md §9.1（4 项 TBD 表，写到「待用户拍板」为止）；/Users/trine/windborne/docs/eng_spec/migration_plan.md §6.1-6.2（forge_jobs.spec jsonb、step 注释 parse|generate|validate|package，无 forge_commit_intents/queued_at/forge_worker_db）；/Users/trine/windborne/docs/eng_spec/api_spec.md §5 行141（body {intent_brief, materials_ref?}）；/Users/trine/windborne/docs/MICROSERVICE_BACKEND_SCOPE.md §3.6/3.7/§8（intent_brief + wind..void phase 表 + reforge=0 MVP）；/Users/trine/windborne/docs/services/nailforge/forge_runtime/FORGE_RUNTIME.md §1.2/§2.4/§5.3（五域、reforge≤3、commit@engrave）；/Users/trine/windborne/docs/SYSTEM_DESIGN.md ④A.2/A.4（回写「待批准」未执行）。

<details><summary>对抗核查记录（confidence=high）</summary>

缺口属实。最强反例候选是 SYSTEM_DESIGN.md（6/10）：火域 DEC-1..4 对 4 项 TBD 给出了裁定（DEC-1 spec={organ_nail_id,version,a1_inputs}、DEC-3 成功=earth audit passed、DEC-4 同 forge 内重锻≤3 不另计费），土域 §2 给出了 engrave 事务链 + forge_commit_intents 机制叙述；api_spec.md:141 与 MICROSERVICE_BACKEND_SCOPE.md §3.6 也已把请求体改成 {intent_brief, materials_ref?}。但反驳不成立，因为：(a) SYSTEM_DESIGN 自己宣布非权威——末行「各域设计的完整 spec 仍以各服务 L3 文档 + context_map + FORGE_RUNTIME 为单一事实源」，火域完成度自注「唯余 DEC-1..4 产品拍板确认」，④ 标题即「开放决策清单（需用户拍板）」；(b) 其 ④A.2/A.4 把 /v1/forge body 回写和 forge_commit_intents 表/queued_at 列/两 internal 端点 schema 明文标为「[阻塞]…codegen 硬前置…建议先回写再 codegen」——即语料自认未回写；(c) 被钦定为权威的 L3 仍是旧值：services/nailforge/tech_design.md §2.1 body 仍为 {spec}、§9.1 四项 TBD「未拍板前不写死实现」原封未动、§10 tbd_must_not_fabricate 禁止 codegen 臆造；(d) eng_spec/migration_plan.md §6.1-6.2（6/10 更新后）forge_jobs 仍只有 spec jsonb（无 intent_brief 落点）、forge_steps.step 仍注 parse|generate|validate|package，全语料无 forge_commit_intents DDL、无 forge_worker_db DDL，api_spec 无 /internal/forge/:id/{phase,billing,billing-state}；(e) 最新两份文档间还有新矛盾：SCOPE §8「Max reforge 0 MVP」vs FORGE_RUNTIME 不变量 reforge_bounded_3/SYSTEM_DESIGN MAX_REFORGE=3，SCOPE §9.4「no commit unless deliverable exists」（暗示 commit 在 water 后）vs agent_earth 不变量 commit_at_engrave（water 失败不退费），且 ARCHITECTURE.md:33（全语料最新，6/10 11:51）又出现第三个步集变体「parse→generate→validate→轻 sandbox」；(f) _CONSISTENCY_AUDIT.md（6/9，早于 FORGE_RUNTIME/SYSTEM_DESIGN）的 F-01..F-13 未覆盖这五点，ddd delta_v2/v3、be_spec_contract.yaml、MISSING_INTERACTIONS*、repository_forgejob.yaml 均无修复记录。现状说明：五处矛盾中仅「请求体」一项在三份最新文档（api_spec/SCOPE/SYSTEM_DESIGN）实现了表层收敛，但 DDL 与 L3 权威文档未同步且回写被标为待批准，其余四项要么仍互相矛盾、要么只有机制叙述/表名而无可照抄的 schema/枚举/钩子定义，codegen 仍无单一权威模型可依。

</details>

#### - [x] G-54 · 🔴 blocker · OrderFulfilled 载荷在生产者/消费者两端文档互相矛盾（kind 字面量 + credits vs amount_rmb + 折扣归算方），消费端明文「codegen 前再定」

**缺什么**: 充值履约这条钱路的核心事件无法生成：commerce L3 §4.2 与 SCOPE §3.3 规定发 OrderFulfilled{kind=credits, amount_rmb}、折扣换算 floor(N×100/d) 在 account 做；但 account-wallet L3 §4.2 写消费 OrderFulfilled{kind=credits_pack, credits}「本服务接收已算好的 credits 数」，并在 ALN-3 对齐注里明文「实际归算位置（commerce 下单 grant vs payment 结算）在 codegen 前与 commerce/payment 服务定」；eng_spec/handoffs.md §2 saga 又写第三种 OrderFulfilled -> {WalletCredited|CourseGranted|SubscriptionGranted}。事件 schema（kind 枚举、金额字段名、谁算折扣）三个版本并存，audit F-06/F-11 登记了漂移但只给「建议」未锁定，SYSTEM_DESIGN ④A.6 把它列为阻塞 codegen 项待确认。生成充值消费者时必须现场拍板，且拍错会双算/漏算 credits。

**取证**: 查 /Users/trine/windborne/docs/services/commerce/tech_design.md 行320-329（kind=credits+amount_rmb，「折扣换算在 account」）；/Users/trine/windborne/docs/services/account-wallet/tech_design.md 行67、415、419（kind=credits_pack+credits，「接收已算好的 credits」「实际归算位置…codegen 前定」）；/Users/trine/windborne/docs/MICROSERVICE_BACKEND_SCOPE.md §3.2 行128-129（account 按 amount_rmb 算）；/Users/trine/windborne/docs/eng_spec/handoffs.md 行117（CourseGranted/SubscriptionGranted 旧 saga）；/Users/trine/windborne/docs/services/_CONSISTENCY_AUDIT.md F-06/F-11（仅记录+建议）；/Users/trine/windborne/docs/SYSTEM_DESIGN.md ④A.6（列为阻塞待拍板）。

<details><summary>对抗核查记录（confidence=high）</summary>

缺口属实，且实际比评审者描述更严重（语料中并存四种载荷变体而非三种）。穷尽搜索后无任何文档将 OrderFulfilled schema 锁定到可实现程度：(1) ddd_contract.yaml + delta + delta_v3 和 be_spec_contract.yaml 中完全没有 OrderFulfilled 事件 schema 定义（仅 ddd_contract_delta.yaml:57 一行 kind=file 提及），事件契约权威源缺位；(2) 生产端 commerce L3 §4.2（tech_design.md:323/326/329）+ SCOPE:128-129/157 + TECH_DESIGN:190-191 + api_spec.md:86-88 说 kind=credits + amount_rmb、account 算折扣；(3) 消费端 account-wallet L3:415 写 kind=credits_pack + 已算好的 credits，ALN-3（行419/583）明文「实际归算位置在 codegen 前与 commerce/payment 定」，GAP-DISCOUNT-LOC（行592）登记为开放项——且该文档自身内部矛盾：其 §6.1 mermaid（行459）画的是 account 收 amount_rmb 自己算折扣，与本文 §4.2 事件表相反；(4) L2 图 seq_recharge_v2.mmd:56 / db_interaction_recharge.mmd:65,68 是第四变体：commerce 算好 credits=N 发出；(5) eng_spec/handoffs.md:117 旧 saga 含已 descope 的 CourseGranted/SubscriptionGranted 出口，无修订记录。反驳尝试全部落空：_CONSISTENCY_AUDIT F-06/F-11 仅给「建议」，修复表行141-142 回写状态为「否」；MISSING_INTERACTIONS_v2 的 RESOLVED 条目不涉及此事件；SYSTEM_DESIGN:273 把它列在「④A.6 [阻塞] 需用户拍板」清单中，是待决项非裁决；PRICING 只锁公式不锁归算方。另有元层矛盾：审计将 F-11 归类 P2_doc_sync「不阻塞 codegen」（_CONSISTENCY_AUDIT.md:80），与 SYSTEM_DESIGN 标 [阻塞] 直接冲突。现状说明：虽存在多数派方案（kind=credits + amount_rmb + account 算，被 4 份文档支持且 SYSTEM_DESIGN ④A.6 倾向采纳），codegen 时可据此推断，但直接消费方 account-wallet 的 L3 与 L2 全部时序图站在对立面（kind 字面量不同、字段名不同、归算方不同），生成充值消费者时仍须现场拍板 kind 枚举值与字段契约，拍错即双算/漏算 credits——确属阻塞级缺口。

</details>

#### - [x] G-55 · 🟠 major · v1/v2/v3 delta 无「最终合并版」，且层内冲突（yaml vs md、SCOPE vs FORGE_RUNTIME）没有可执行的优先级规则

**缺什么**: 权威声明只覆盖层间（audit authority_order「L1>L2>L3」、context_map「冲突以 L1 v0.2+BUSINESS+PRICING 为最高权威」、SYSTEM_DESIGN「SSOT=各 L3+context_map+FORGE_RUNTIME」），三者大体兼容但：①MICROSERVICE_BACKEND_SCOPE（最新、自任实现入口）不在任何权威序中，它与 FORGE_RUNTIME（自称 canonical）的 reforge/worker 语言冲突无规则可裁；②ddd_contract v1+delta+delta_v3 是 additive 叠加，v3 头部声明「v1/v2 clauses UNCHANGED」却在 idempotency 条款明文「Replaces the v1 design_doc.md §7 stub helpers」——按字面合并会得到自相矛盾的契约，且无人产出 merged 版；③v2 工件未随 v3 同步：repository_asset.yaml issueDownload 仍只有 302/403 两个响应，未吸收 ADR-013 的 202 DownloadPending，按 yaml 生成会重新引入竞态 bug；④yaml 契约 vs md 文档谁为准全库无一处声明；⑤仓储端口集不完整：repositories/ 无 ProductRepository、无 Skill 持久化端口，PaymentIntent/Wallet/Payout 仓储只有单键 Find，TTL sweeper/payout poller 需要的 ListExpired/ListByStatus 扫描方法全部缺失。结论：codegen 必须自带一份「消费顺序+合并规则」，文档没有提供。

**取证**: 查 /Users/trine/windborne/docs/services/_CONSISTENCY_AUDIT.md 行13（authority_order 只到层级）；/Users/trine/windborne/docs/context_map.md 行3-5；/Users/trine/windborne/docs/SYSTEM_DESIGN.md 行4/307；/Users/trine/windborne/docs/ddd/ddd_contract_delta_v3.yaml 行3（ADDITIVE…UNCHANGED）与 idempotency_invariants.note（Replaces v1 stub）；/Users/trine/windborne/docs/ddd/repositories/repository_asset.yaml 行55-60（仅302/403）；/Users/trine/windborne/docs/ddd/handoffs/handoffs.md 行76-82（6 个仓储签名，无 Product/Skill、无扫描方法）；repositories/ 目录清单（10 yaml 无 repository_product.yaml）。

**部分缓解/反例**: /Users/trine/windborne/docs/ddd/design_doc_delta_v3.md (头部行4 "Read v1, then v2, then this"); /Users/trine/windborne/docs/ddd/adrs/ADR-013-download-race.adr.md; /Users/trine/windborne/docs/eng_spec/handoffs.md (§1 skill_persistence + §2 202测试); /Users/trine/windborne/docs/services/account-wallet/tech_design.md:334,417 与 /Users/trine/windborne/docs/services/payment/tech_design.md:399-400 (sweep SQL+索引); /Users/trine/windborne/docs/services/commerce/tech_design.md:214-232 (products DDL+seed)

<details><summary>对抗核查记录（confidence=high）</summary>

核心缺口属实但需缩窄。属实部分（搜遍全库无覆盖）：(a) MICROSERVICE_BACKEND_SCOPE.md（最新、自称 implementation entrypoint）不在任何权威序——audit:13 authority_order 与 sources_walked(行15-19)、SYSTEM_DESIGN:4/307 SSOT、context_map:5 均不含它，且与 FORGE_RUNTIME/SYSTEM_DESIGN 存在实锤无裁决冲突（SCOPE §8 reforge "0 MVP" vs FORGE_RUNTIME invariants_locked reforge_bounded_3≤3 vs SYSTEM_DESIGN:290 MAX_REFORGE=3）；(b) yaml-vs-md 全局优先级全库无一处声明，只有逐例裁决；(c) 确无 merged 最终版，SYSTEM_DESIGN §266-272 自己列了多项「先回写再 codegen」的[阻塞]项，语料自认未收口。但评审者三个论据被部分反驳，强度需修正：② 「按字面合并自相矛盾」不成立——design_doc_delta_v3.md 头部明文给出消费顺序"Read v1, then v2, then this"，且 ddd_contract.yaml v1 无幂等 stub 条款（"Replaces"指向 design_doc.md:329-331 的显式 stub 代码，注记本身即逐条覆盖规则），契约栈按 ADDITIVE 合并无矛盾；③ repository_asset.yaml 仅302/403属实，但 ADR-013(accepted)明文宣告 v2 行为是被关闭的 bug + delta_v3 download_race_policy + entitlement L3/flow_download_authz_202.mmd + eng_spec/handoffs.md §2 测试均到实现级，按读序消费不会重引竞态，仅是 v2 工件回写债；⑤ Product/Skill/扫描大部分有实现级覆盖——commerce L3 §3.1 products DDL+§7.4 seed（v0.2 单商品设计上不需 ProductRepository）、repository_forgejob.yaml:21 "Skill persisted as child"+eng_spec/handoffs.md 同事务 INSERT 列级规格、account-wallet L3:334/417 与 payment L3:399-400 的 sweep 部分索引+SQL；缺的只是 L2 端口签名，非不可实现。净结论：①④及「无统一消费顺序覆盖 SCOPE/FORGE_RUNTIME」的主张确实无任何文档覆盖到可执行程度，缺口成立；但若修复，范围比评审者声称的小——主要补 SCOPE 入权威序+reforge 默认值裁决+yaml/md 规则一句话+v2 yaml 回写即可。

</details>

#### - [x] G-56 · 🟠 major · 名义上的 codegen 交接件 eng_spec/handoffs.md 残留 refund/discovery/course-subscription 工件，ENGINEERING_LOGIC/TECH_DESIGN 整体停在 v0.1 且未标 superseded

**缺什么**: handoffs.md 是写给 backend_code_forge 的施工单，但其 services_to_implement 列 payout_refund_service 和 discovery_service(:8086, discovery_db, 无 P2 标注)、db_floors 含「refunds PK(refund_no)」、metrics 含 refunds_total、集成测试含 refund payout 轨复用、saga 含 CourseGranted/SubscriptionGranted——与同簇 api_spec §3（「no /v1/refund endpoint or refunds table is shipped」）、migration_plan §3.4/§5（不建 refunds/discovery_db）、SCOPE DoD（no refund/discovery route）直接冲突。同时 ENGINEERING_LOGIC.md 全文仍是 v0.1（钱包按次 reserve(1)/扣1、intake/parse/generate/validate/package、commerce 含 course/subscription_plan、order.fulfilled[course] 发课程权益），TECH_DESIGN §3bis 也仍写 reserve(1,…)「扣 1 次」、§8 写「5 服务」——两份 L1 文档与 PRICING 的 500 fen-credit、SCOPE 的 6 服务直接矛盾，且文件内无任何 deprecated/superseded 标注。codegen 工具若把 handoffs 或这两份 L1 当输入，会生成被其余文档否定的服务/表/事件。

**取证**: 查 /Users/trine/windborne/docs/eng_spec/handoffs.md 行27/30/45/53/82/102/117（refund/discovery/Course 工件逐条在）；/Users/trine/windborne/docs/eng_spec/api_spec.md 行116-117 与 migration_plan.md 行288/331-333（三处 descope 声明）；/Users/trine/windborne/docs/ENGINEERING_LOGIC.md 行41/53-58/98/115（v0.1 计费与 course/subscription，文件 mtime 6/9 12:10 最旧）；/Users/trine/windborne/docs/TECH_DESIGN.md §3bis 行127-140（reserve(1) 扣1次）与 §8（compose 5 服务）——两文件头部均无 superseded 标注。

**部分缓解/反例**: /Users/trine/windborne/docs/TECH_DESIGN.md（行3/7/§5：已含 v0.2 descope 声明、6 服务、fen-credit 履约，反驳“TECH_DESIGN 整体停在 v0.1”的表述）；/Users/trine/windborne/docs/eng_spec/backend_eng_spec.md（§2/行104/行186/行292：同簇已标 6 services + discovery P2 + refund descoped）

<details><summary>对抗核查记录（confidence=high）</summary>

缺口核心属实。(1) eng_spec/handoffs.md 残留逐行验证全部存在（行27 payout_refund_service、行30 discovery_service 无 P2 标注、行45 refunds PK、行53 refunds_total、行82/102/117/122 refund/discovery/Course 工件），全文无任何 v0.2/descope/superseded 标注；(2) 全语料反证搜索失败：services/_CONSISTENCY_AUDIT.md 的 sources_walked（行16-18）根本未走读 eng_spec/handoffs.md，F-03/F-04/F-08 及 §6 回写清单均不含该文件；SYSTEM_DESIGN §A codegen 阻塞清单也不含它；backend_eng_spec.md 行374 反而仍要求 codegen「align with handoffs.md」，而其自身 §2 已改为「6 services, v0.2 scope」——同簇 6/10 更新的 api_spec（行116-117）、migration_plan（行288/331-333）、backend_eng_spec 与 6/9 未动的 handoffs.md 形成活冲突且无废止声明；(3) ENGINEERING_LOGIC.md 确认整体 v0.1（行41/60 扣1 credit、行98 course/subscription_plan、行115-117 course/subscription 权益），无标注，且被 diagrams/data_interaction_doc.md 行11/38 列为 Source of facts、被 context_map 行18 列为 L1 源，审计回写清单无针对它的动作。缓解链存在但不达「可照着实现」：ARCHITECTURE §0「本块优先于下方冲突条目」、context_map 行5 权威序+「诚实声明」承认 L2 未回写、审计注明「L3 是 codegen 主源」、MICROSERVICE_BACKEND_SCOPE 为正确的 v0.2 实现入口——这些是隐式优先级规则，没有任何文档点名 eng_spec/handoffs.md 或 ENGINEERING_LOGIC.md 为 superseded/排除出 codegen 输入。局部反驳成立一点：评审者称「TECH_DESIGN 整体停在 v0.1 且与 PRICING/SCOPE 直接矛盾」过度——TECH_DESIGN 6/10 已实质更新（行3 明确退款/课程/订阅移出 v0.2、行7「6 服务」、§5 仅 credits/file 出口+fen-credit 折扣），真实残留仅标题 v0.1、§3bis 行133-136 reserve(1)/扣1次、§8 行222「5 服务」三处（这三处确与 PRICING 500 fen-credit 权威冲突且无人记录——审计 F 表未覆盖 §3bis 计费单位漂移）。综合：handoffs.md 与 ENGINEERING_LOGIC.md 两件是审计盲区中的真缺口，TECH_DESIGN 部分为夸大但残留点真实，isReal=true。

</details>

#### - [x] G-57 · 🟠 major · 漂移登记台账（_CONSISTENCY_AUDIT/context_map/SYSTEM_DESIGN ④A）彼此不同步且已失真，codegen 前没有可信的「当前未决清单」；首免在整个 ddd 层仍零建模

**缺什么**: 项目用 F-01~F-13 审计索引管理冲突收口，但台账本身过期：①audit 唯一 P0（F-01 首免）声称「eng_spec/api_spec §1.2 无 free 端点、migration_plan 无 free_forge_quota/kind」，实测 api_spec 行59-63 已有 reserve-free/commit-free/release-free 三端点、migration_plan 行71/102 已有 free_forge_quota 列和 reservations.kind——该 P0 在 eng_spec 已修而台账未销项；但 docs/ddd 整层（design_doc 三版、ddd_contract 三版、repository_wallet.yaml、glossary）grep 仍零提及 free_forge/ErrNoFreeQuota，DDD 层缺口真实存在；②audit F-05 引证「ARCHITECTURE:91 gateway 颁发 JWT」，当前 ARCHITECTURE 行92 已改为「account 颁发、gateway 不签发」并反向引用 F-05——引证失效；③SYSTEM_DESIGN ④A.3 还在问 F-01「是否已完成/排期确认」。后果：以任一台账为「待办清单」启动 codegen 都会修已修的、漏真缺的，必须先人工重盘一遍冲突现状。

**取证**: 查 /Users/trine/windborne/docs/services/_CONSISTENCY_AUDIT.md F-01 行（声称 L2 完全没有）vs /Users/trine/windborne/docs/eng_spec/api_spec.md 行59-63、/Users/trine/windborne/docs/eng_spec/migration_plan.md 行71/102（实已存在）；grep docs/ddd 全层 free_forge|reserve_free|ErrNoFreeQuota 零命中；audit F-05 引证 vs /Users/trine/windborne/docs/ARCHITECTURE.md 行92（已改写，mtime 6/10）；/Users/trine/windborne/docs/SYSTEM_DESIGN.md ④A.3（仍标阻塞待确认）。

<details><summary>对抗核查记录（confidence=high）</summary>

缺口属实，评审者四个证据点全部验证通过，反驳失败。①台账失真：_CONSISTENCY_AUDIT.md:41 (F-01) 声称 api_spec §1.2 无 free 端点、migration_plan 无 free_forge_quota/kind，但 docs/eng_spec/api_spec.md 行59-63 已有 reserve-free/commit-free/release-free + ErrNoFreeQuota（行70-72 还有 quota 消耗语义注释），migration_plan.md 行71 有 free_forge_quota DEFAULT 1、行102 有 reservations.kind CHECK('paid','free')，backend_eng_spec.md 行46/92/201 也已覆盖——audit (mtime 6/9 19:39) 早于修复 (6/10 11:40-11:44) 且无销项记录。②DDD 层零建模：free_forge|reserve_free|ErrNoFreeQuota|首免 在 docs/ddd 全层（design_doc×3、ddd_contract×3、repositories/*.yaml、glossary、adrs、diagrams）零命中，宽泛词（免费/quota/赠送/首次/trial）复查亦无相关命中；repository_wallet.yaml invariants 仅 balance>=0/reserved<=balance/refNo幂等，无 quota；audit 要求的 design_doc_delta_v4 不存在。③F-05 引证失效：audit 行45 引 ARCHITECTURE.md:91「gateway 颁发」，当前 ARCHITECTURE.md:92 已改为「account 颁发、gateway 校验不签发」并反向引用 F-05。④SYSTEM_DESIGN.md:270 (④A.3) 仍问 F-01「是否已完成/排期确认」，其列举项恰是 eng_spec 已修部分。反驳路径全部排除：MISSING_INTERACTIONS_v2.md 有 RESOLVED-in-v3 销项机制但只覆盖图层 GAP-S/R/U/T/X/W/Y/V，不含首免；context_map.md:315 反而是第三本失真台账（仍称 migration/api_spec 缺，mtime 6/9 19:36）；be_spec_contract.yaml 无 free 条目；全语料无任何回写完成/changelog 记录。唯一减轻情节（需在结论中说明现状）：首免的实现级细节在 eng_spec 三件套 + L3 services/account-wallet/tech_design.md 实已齐备，codegen 若直接以 eng_spec+L3 为输入可产出首免功能；真实缺口是 (a) DDD 层（Wallet 聚合方法/事件 kind/repository/glossary）未回写、(b) 三本台账（audit/context_map/SYSTEM_DESIGN ④A）互相不同步且与现状脱节，启动 codegen 前确无可信的「当前未决清单」，与评审者表述一致。

</details>

#### - [x] G-58 · 🟠 major · 事件 wire 契约（subject 映射/JetStream 拓扑）未登记成可生成件；platform/ 骨架与全部文档约定冲突且无「重写 vs 沿用」裁决

**缺什么**: ①事件总线落地件缺失：context_map 定 PascalCase 为事件名权威，SYSTEM_DESIGN 给出「type=PascalCase + NATS subject=dotted(svc.aggregate.event) 显式映射」收口方案但自标「登记未执行」（④A.6/F-07）；全库没有 23 个事件的逐一 subject 对照表，JetStream stream 名/durable consumer 名/stream-per-aggregate 配置无任何文档（仅 forge.jobs 工作队列在 SCOPE §4.2 有完整参数）——生成 outbox relay 和消费者订阅时 subject 只能现编。②骨架处置无裁决：platform/internal 现状是 flat 包（无 domain/app/infra/interface 四层）、无 cmd/、uint 自增主键（文档定 uuid_v7）、core NATS 非 JetStream、events.go 仅 payment.settled/order.fulfilled 两个 dotted subject 且 ProductKind 含 course/subscription_plan 无 file/asset_ref（¥5000 主力商品无法表达）、无 outbox/无 reservations 两阶段/credit_ledger 无 UNIQUE(account_id,ref_no)、config 仅 4 服务地址；而 backend_eng_spec §1.1 a2 扫描声明「Greenfield: no existing service_layer」当作没有代码，README 快速开始还指向不存在的 cmd/server 与 web/。没有任何文档说明骨架是废弃重写还是增量演进——codegen 以现有代码为锚会全面跑偏。

**取证**: 查 /Users/trine/windborne/docs/context_map.md 行160-161/321（PascalCase 权威+漂移登记）；/Users/trine/windborne/docs/SYSTEM_DESIGN.md 行109/233/273（映射方案「收口F-07」未登记）；/Users/trine/windborne/docs/MICROSERVICE_BACKEND_SCOPE.md §4（事件表无 subject 列，仅 forge.jobs 有队列参数）；/Users/trine/windborne/platform/internal/account/model.go（uint PK、无 UNIQUE、无 reservations、Adjust 空 tx.Clauses()）、shared/events/events.go（2 个 dotted subject、course/subscription kind）、shared/bus/bus.go、shared/config/config.go（4 服务）；/Users/trine/windborne/docs/eng_spec/backend_eng_spec.md §1.1（自称 greenfield）；/Users/trine/windborne/docs/eng_spec/handoffs.md 行19-20（四层 layout，与 ARCHITECTURE §4「domain+repo+handler」三层表述也有轻微出入）；/Users/trine/windborne/README.md 行57（cd platform && go run ./cmd/server，路径不存在）。

<details><summary>对抗核查记录（confidence=high）</summary>

遍历全语料后无法反驳，两个子缺口均属实。①事件 wire 契约：全库 grep "subject/topic" 在 ddd 三层（design_doc + delta_v2/v3、ddd_contract.yaml + delta + delta_v3、ADR-004、handoffs）零命中；be_spec_contract.yaml 与 backend_eng_spec.md 无任何 subject/stream/consumer 命名；MICROSERVICE_BACKEND_SCOPE.md §4.1 的 23 事件表只有 Event/Producer/Consumer/幂等键四列、无 subject 列；六个 L3 tech_design 的事件章节（如 account-wallet §4 行393-419、commerce §4 行303-333）全部只用 PascalCase 事件名，无 NATS subject、无 stream 名、无 durable consumer 名；migration_plan §1.8 outbox 表只有 event_type 列。全库唯一有完整 JetStream 参数的是 forge.jobs 工作队列（SCOPE §4.2：Nats-Msg-Id=forge_id、durable pull、AckExplicit、MaxDeliver=5、DLQ=forge.jobs.dlq；SYSTEM_DESIGN 行112 补 AckWait=90s）——但这是工作队列，不是 23 个领域事件的发布/订阅拓扑。SYSTEM_DESIGN 行109/233 确实给出了收口方案（type=PascalCase + subject=dotted svc.aggregate.event + 显式映射），但其 ④A.6（行273）自己把「事件 PascalCase↔subject dotted 全站规约登记（F-07）」列为【阻塞 codegen】的未拍板项——方案存在但登记未执行，逐事件对照表全库不存在，outbox relay 发布 subject 与消费者订阅 subject 在 codegen 时只能现编。唯一接近反例的是 _CONSISTENCY_AUDIT.md 行83：将 F-07 降为 P1/P2_doc_sync「不阻塞 codegen」，理由是 L3+design_doc 已统一 PascalCase 且 L3 是 codegen 主源——但该判定只覆盖「命名漂移」本身，且被更晚的 SYSTEM_DESIGN「subject 必须 dotted + 显式映射」规约推翻（两文档对 F-07 是否阻塞 codegen 的判定还互相矛盾，本身又是一处冲突）；它同样不提供 subject 对照表或 stream/durable 拓扑，不构成实现级覆盖。stream_per_aggregate 仅作为 ordering 语义出现（ddd_contract_delta_v3.yaml 行114、ADR-004），无任何 stream 配置。②骨架处置：platform/internal 现状逐项核实与评审者描述一致——flat 包无 domain/app/infra/interface 四层、无 cmd/、account/model.go 用 uint 自增 PK（migration_plan 行9 明定 uuid_v7）、无 reservations 表/无 outbox、CreditLedger 无 UNIQUE(account_id,ref_no)（仅普通 index，Adjust 用 Count 查重防双花有竞态、行87 还有空 tx.Clauses()）、shared/bus/bus.go 用 core NATS Publish/QueueSubscribe 非 JetStream、shared/events/events.go 仅 payment.settled/order.fulfilled 两个 dotted subject 且 OrderFulfilled.ProductKind 注释为 credits_pack/course/subscription_plan（无 file/asset_ref，¥5000 nail_pack 无法表达）、config.go 仅 4 服务 URL（缺 nailforge）。而 backend_eng_spec.md 行63 §1.1 a2 扫描声明「Greenfield: no existing db_schema / migrations / service_layer」——与磁盘事实直接矛盾；README.md 行57 快速开始指向不存在的 platform/cmd/server 与 web/。全库 grep「沿用/废弃/重写/legacy/现有代码/model.go/bus.go」无任何文档对这份骨架做「重写 vs 增量」裁决（payment tech_design 行726 的「骨架沿用」指 PR-DD 审计骨架，非代码；ARCHITECTURE 行139 只说「下一步：仓库骨架与服务模板」）。另核实 ARCHITECTURE §4 行105 写「每服务: domain+repo+handler」与 eng_spec/handoffs.md 行19-20 四层 hexagonal layout 确有表述出入。现状说明：评审者所有引证行号均核实无误；缺口的「方案层」已存在（SYSTEM_DESIGN 规约 + handoffs 目标 layout + 23 事件闭集），缺的是登记成可生成件的逐事件 subject 表、JetStream stream/durable 拓扑、以及一句对现有 platform/ 代码的显式废弃/沿用裁决。

</details>


### 跨文档一致性

#### - [x] G-59 · 🔴 blocker · forge_db 表结构与锻造阶段模型在同批权威文档间仍未收口（W1-W4 回写未执行）

**缺什么**: codegen 的 DDL 唯一来源 migration_plan §6 没有 forge_commit_intents 表和 forge_jobs.queued_at 列，forge_steps.step 仍是旧四步 parse|generate|validate|package；而同日更新的 MICROSERVICE_BACKEND_SCOPE 把 forge_commit_intents 列入 forge 表清单，SYSTEM_DESIGN 的 engrave 一致性设计（先行意图+reconcile-sweeper+P1-P7 崩溃矩阵）整体依赖该表，且其 §271 自标『W1-W4 doc 回写为 codegen 硬前置、建议先回写再 codegen』——未执行。nailforge L3 §9② 又把步集留为 TBD 开放 text。生成 forge_db migration 和 phase 枚举时无可依据的单一真相，无法开始实现 nailforge/engrave 部分。

**取证**: migration_plan.md(6/10 11:44) §6.2:419-432 仅 forge_jobs/forge_steps/skills，step 注释 parse|generate|validate|package，全文 grep 无 forge_commit_intents/queued_at；MICROSERVICE_BACKEND_SCOPE.md:229 列 forge_commit_intents；SYSTEM_DESIGN.md:130,136,149,271（自标阻塞）；services/nailforge/tech_design.md:223-238,516（step 不锁 CHECK、TBD）

<details><summary>对抗核查记录（confidence=high）</summary>

反驳失败，缺口属实。全语料 grep 确认：(1) forge_commit_intents 仅出现于 SYSTEM_DESIGN.md（:130,136,149,155,271，叙事级设计且 §271 自标「[阻塞] W1-W4 doc 回写未执行」）和 MICROSERVICE_BACKEND_SCOPE.md:229（仅表名列入清单，无列定义），全语料无任何 CREATE TABLE/字段级 DDL；queued_at 全语料仅 SYSTEM_DESIGN 两处阻塞项自述。(2) codegen DDL 唯一来源 migration_plan.md §6（:398-443）确认只有 forge_jobs/forge_steps/skills，status CHECK 无 queued，step 注释仍为旧四步 parse|generate|validate|package。(3) 排查全部可能覆盖点均空：api_spec.md 无 /internal/forge/:id/{phase,billing,billing-state} 三端点；be_spec_contract.yaml、repository_forgejob.yaml（invariants 仍旧粗粒度状态机）、design_doc_delta_v2/v3、ddd_contract_delta*、_CONSISTENCY_AUDIT.md（其 P0 仅 GAP-FFQ）、MISSING_INTERACTIONS*.md、nailforge diagrams/*.mmd 均无 commit intent/reconcile-sweeper/queued 痕迹。(4) forge_runtime 五文档（6/9，早于 6/10 的 SYSTEM_DESIGN）定义五域 phase 事件但明言细粒度 phase 是 forging 子态、不定义表结构；nailforge tech_design.md §9②（:229,238,516）明确把步集留为 TBD 开放 text 不锁 CHECK。现状：SYSTEM_DESIGN 有语义叙事（先行意图日志/skills_landed/30s 扫描/FOR UPDATE SKIP LOCKED/orphan_commit_intent 告警）但属「提到了无字段」级别，不构成实现级覆盖；生成 forge_db migration 与 step/phase 枚举确无单一真相。

</details>

#### - [x] G-60 · 🟠 major · OrderFulfilled 载荷裁决已在顶层锁定但未传导到消费方 L3 与 ddd 图（F-06/F-11 半修复）

**缺什么**: 顶层已锁定单一形态：OrderFulfilled{kind=credits, amount_rmb}，credits 由 account 按 floor(N×100/d) 算（MBS §3.2/§3.3、api_spec §2、context_map E8 注、commerce L3 §4.2 四处一致）。但消费方 account-wallet L3 §4.2 仍写消费 {kind=credits_pack, …, credits}（接收已算好的 credits），其 §6 mermaid 又写 kind=credits_pack+amount_rmb（同文档内自相矛盾），并把 GAP-DISCOUNT-LOC/ALN-3 标为『codegen 前待定』——裁决其实已下但该文档未撤。ddd/diagrams/event_flow.mmd 仍是 v1 的 {kind, ref, credits, days}；deployment_topology 还路由 order.fulfilled{credits_pack}。按 L3（最接近 codegen 的层）生成 account 消费者会期待 commerce 永远不发的 credits 字段，wire 直接断。

**取证**: MICROSERVICE_BACKEND_SCOPE.md:128-129,157-158（锁定）；api_spec.md:86-88；context_map.md:175,194；commerce tech_design.md:322-329（已对齐）；account-wallet tech_design.md:415,419,459,583,592（仍旧形态+待定标注，文件停在 6/9）；ddd/diagrams/event_flow.mmd:39；diagrams/deployment_topology.mmd:88

<details><summary>对抗核查记录（confidence=high）</summary>

反驳失败，缺口属实且评审者所有 file:line 引证逐条核实无误。裁决确已锁定：MICROSERVICE_BACKEND_SCOPE.md:128-129/157-158、api_spec.md:86-88、TECH_DESIGN.md:190-191、migration_plan.md:158(grant jsonb={amount_rmb})、context_map.md E8 注、commerce tech_design.md:322-329 六处一致为 OrderFulfilled{kind=credits, amount_rmb}+account 算 floor。但消费方未传导：account-wallet tech_design.md:415 仍消费 {kind=credits_pack,…,credits}（接收已算好 credits），:459 §6.1 mermaid 又写 kind=credits_pack+amount_rmb 本地算（同文档自相矛盾），:583/:592 仍把 ALN-3/GAP-DISCOUNT-LOC 标「codegen 前待定」；文件 mtime 停在 6/9 19:20，而锁定批次是 6/10（find -newermt 证实当天只改了顶层+eng_spec，services/ 和 ddd/diagrams/ 未动）。ddd/diagrams/event_flow.mmd:39 仍 v1 {kind,ref,credits,days} 含 course/sub 分支；deployment_topology.mmd:88 仍路由 order.fulfilled{credits_pack}（6/9 19:43 为 F-09 刷新过但 F-06 出口名未统一，确系半修复）。_CONSISTENCY_AUDIT.md:141-142 的 F-06/F-11 回写动作仍待办，全语料无 delta_v4/修复记录，ddd_contract*.yaml/be_spec_contract.yaml/repositories/*.yaml/ADR-004 均无 OrderFulfilled 载荷 schema。最接近的反例 account-wallet/diagrams/flow_recharge_credits.mmd 虽画出消费方从 amount_rmb 算 credits（方向与裁决一致），但节点仍标 kind=credits_pack 且 INTRO 注释反向声明「wallet only lands the already-computed credits」，自相矛盾，不构成可照着实现的覆盖。加重证据：6/10 刚更新的 backend_eng_spec.md:296 测试场景仍写 OrderFulfilled(credits_pack)；Go 骨架 platform/internal/shared/events/events.go:24-29 的 struct 仍为 v1 形态（ProductKind=credits_pack/course/subscription_plan + Credits 字段）。按 L3 驱动 codegen 的评审标准，account 消费者会期待 commerce 永远不发的 credits 字段，wire 断裂风险成立。现状缓解仅在于：顶层 MBS/TECH_DESIGN 已含消费方计算规则全量信息，若 codegen 以顶层为准可绕过，但这正是跨文档不一致缺口本身。

</details>

#### - [x] G-61 · 🟠 major · 审计要求的 ddd/ 层回写一项未执行：design_doc_delta_v4、repositories、glossary、ddd 图全部停在 pre-v0.2

**缺什么**: _CONSISTENCY_AUDIT §6 回写清单第 1 条要求建 design_doc_delta_v4 补 Wallet.freeForgeQuota+三 free 方法，第 3/4/5/9 条要求 design_doc/event_flow 标注 descope——ddd/ 目录所有文件 mtime 停在 6/9 14:59，零执行。后果：repository_wallet.yaml 与 design_doc Go 参考实现无任何 free-forge 建模（grep 'free' 零命中）；state_payment_v3.mmd 保留 mismatched→settled/refunded 出边和 refunded 态（与 migration_plan 五态 CHECK、payment L3『mismatched 终态』冲突）；state_order_v2.mmd 保留 fulfilled→refunded；trade_flow.mmd/repository_asset.yaml 仍只有 302/403 无 202；products.kind 仍四值。若 codegen 以 repositories/*.yaml 为 Go 端口源、以 ddd 图为状态机源，会缺首免件、多退款件。

**取证**: ls -la docs/ddd/* 全部 6/9 14:59；_CONSISTENCY_AUDIT.md:133-141 回写清单；repository_wallet.yaml 全文无 free；state_payment_v3.mmd:22-24（refunded 出边）vs migration_plan.md:221-222（无 refunded）vs payment tech_design.md:112-116（mismatched 终态）；raw_source/state_order_v2.mmd:17-20

**部分缓解/反例**: /Users/trine/windborne/docs/eng_spec/migration_plan.md, /Users/trine/windborne/docs/eng_spec/api_spec.md, /Users/trine/windborne/docs/eng_spec/backend_eng_spec.md, /Users/trine/windborne/docs/services/account-wallet/tech_design.md（仅部分削弱"codegen 会缺首免件"的后果推断，不构成对"ddd/ 层回写未执行"本体的反例）

<details><summary>对抗核查记录（confidence=high）</summary>

核心事实全部验证属实，无反例可反驳：(1) docs/ddd/ 全目录 mtime 停在 6/9 14:59（审计 6/9 19:39 产出之后零变动），design_doc_delta_v4 不存在，且整个 ddd/ 目录 grep 'v0.2' 零命中——审计 §6 回写清单第 1 条的 ddd 半边和第 3/4/5/9 条的 design_doc/delta_v3/event_flow descope 标注确实全部未执行。(2) 评审者引用的冲突逐一坐实：state_payment_v3.mmd:22-25 保留 mismatched→settled/refunded 出边和 refunded 态，与 migration_plan.md:222 五态 CHECK（created/processing/settled/expired/mismatched，无 refunded）及 payment L3 'mismatched 终态' 直接矛盾；ddd/diagrams/event_flow.mmd:40-48 仍按 kind=credits_pack/course/subscription 分支；design_doc.md:48 products.kind 仍含 course/subscription；trade_flow.mmd 仅 403/302 无 202；repository_wallet.yaml 全文无 free、invariants 缺 INV-W6；raw_source/state_order_v2.mmd:17 保留 fulfilled→refunded。(3) 反驳失败的决定性证据：be_spec_contract.yaml:45 明文 'the DDD bundle is the single source of truth'（PR-BE-SPEC-01，DTO 不得自造），使陈旧 DDD 束在契约上仍承重；context_map.md:327 诚实声明确认 'L2 design_doc 仍是 pre-v0.2...需按审计回写清单收口'；SYSTEM_DESIGN.md:270（6/10）仍把 F-01 L2 回写列为阻塞待确认；且语料中无任何文件把 ddd/ 标为 superseded/历史快照（对比 deployment_topology.mmd 已原地刷新并标 'v0.2 CORRECTED'）。——但需说明现状以校准严重度：回写动作在 6/10 已对 eng_spec 层和 L1 执行完毕（migration_plan.md:71 free_forge_quota、:101-104 reservations.kind+amount>=0、:155 products.kind 两值、:176 orders 无 refunded、:222 payment 五态、:288 refunds descope、:301 entitlements 仅 asset；api_spec.md:59-70 三个 free 端点+ErrNoFreeQuota、:116-117 refund descope、:128-131 202 DownloadPending；backend_eng_spec.md:92 reserve_free/commit_free/release_free 端口），L3 account-wallet 含实现级建模（聚合字段/方法/INV-W6/DDL/端点/测试 T2/T7），OrderFulfilled {credits,file} 映射在 commerce L3 §4.2 已文档化。故审计唯一 P0（F-01）的'缺列/缺端点'实质已在 eng_spec 闭合，缺口收窄为：ddd/ 层（design_doc Go 参考实现、delta_v3 §10、ddd 三张图、repositories invariants、glossary）与 eng_spec/L3 的活冲突未消、且无任何 in-file 标注引导读者以 v0.2 为准——若 codegen 按 be_spec_contract 字面以 DDD 束为 DTO/状态机源、或 agent 走读 ddd/ 时无审计上下文，仍会缺首免件、多退款件。另指出评审者一处过度主张：free 三方法是 Wallet 聚合方法而非 repository 端口方法，repository_wallet.yaml 的端口签名（FindByAccountId/Save/NextReservationId）本就不需新增方法，真正缺的是 design_doc 聚合参考实现与 invariants 注记。

</details>

#### - [x] G-62 · 🟠 major · eng_spec 簇内 handoffs.md 与 be_spec_contract.yaml 未随 6/10 三件套同步，仍交接 refund/discovery 工件

**缺什么**: api_spec/backend_eng_spec/migration_plan 三件已在 6/10 统一声明 refund descope（无 /v1/refund 端点、无 refunds 表）、Discovery P2 不部署；但作为下游交接入口的 handoffs.md 仍列 payout_refund_service、discovery_service(:8086 无 P2 标注)、db_floors 含 refunds PK(refund_no)、metrics 含 refunds_total、集成测试含 refund usdt 复用 payout 轨、契约测试 coverage 含 discovery。codegen 若以 handoffs 为 services_to_implement 清单，会生成被同簇另三个文件明确否定的服务/表/测试，必须现场裁决以哪份为准（文档未声明）。

**取证**: handoffs.md(6/9 15:38):27,30,45,53,82,102,105 残留；api_spec.md:116-117（refund descoped）；migration_plan.md:288；api_spec.md:174-182（Discovery P2 deferred）；be_spec_contract.yaml(6/9 15:36) PR-BE-SPEC-04 仍写 payout_no/refund_no PK

<details><summary>对抗核查记录（confidence=high）</summary>

缺口属实。核实：handoffs.md(6/9 15:38) L27/30/45/53/82/102/105/122 确实残留 payout_refund_service、discovery_service:8086(无P2标注)、refunds PK(refund_no)、refunds_total、refund/discovery 测试与覆盖；be_spec_contract.yaml(6/9 15:36) L68 仍写 payout_no/refund_no PK。而 6/10 三件套已收口（api_spec.md:116-117/174-182、migration_plan.md:288/331-333、backend_eng_spec.md:70-104）。反驳尝试找到的最接近反例均不达「可照着实现」：(1) context_map.md:5 有全局裁决规则「冲突以 L1 v0.2 为最高权威」+ L1(ARCHITECTURE.md:17-24, MICROSERVICE_BACKEND_SCOPE.md:193/528)明确无退款/Discovery P2——这部分削弱「文档未声明以哪份为准」，细心的实现者可全局裁决；(2) services/_CONSISTENCY_AUDIT.md F-03/F-08 记录了 refund/Discovery 漂移，但其取证和回写清单只点名 api_spec/migration_plan/backend_eng_spec/delta_v3/deployment_topology，从未提及 handoffs.md 与 be_spec_contract.yaml（grep 零命中），6/10 回写恰好只改了清单点名处，这两份被漏掉——审计反而解释了缺口成因。加重情节：6/10 更新后的 backend_eng_spec.md:373-374 仍断言 backend_code_forge_handoff_ready=true 且 service_id 与 handoffs.md 对齐（实际 handoffs 列 payout_refund_service，backend_eng_spec §3 列 payout_service），主动引导 codegen 信任过期 handoff 清单。全语料 grep payout_refund_service 仅命中 handoffs.md:27，无任何文档给出修正后的 services_to_implement/db_floors/metrics/测试覆盖清单。

</details>

#### - [x] G-63 · 🟠 major · 事件注册表与契约登记债未执行：E26/E27、F-07 命名规约、E20 载荷、by-asset 端点 schema 均悬空

**缺什么**: context_map.md 自称事件逐字权威，但：①SYSTEM_DESIGN 宣布的 DeliverableUpgraded(E26)/BackfillExhausted(E27) 及 SkillForged payload 扩 doc_status/bundle_state『补登 context_map §2.1』未执行，context_map 止于 E25，MBS §4.1 事件表也无；②F-07 收口方案（event type=PascalCase + NATS subject=dotted 显式映射）只写在 SYSTEM_DESIGN:109/233，未登记进 ddd_contract/context_map，deployment_topology 仍 dotted；③context_map E20 仍 {specHash} 而 api_spec /v1/forge 已改 {intent_brief}；④F-13 的 GET /internal/orders/by-asset 只在 MBS 路由表有名字，api_spec §2 无该端点的请求/响应契约，entitlement T-5 仍 partial；⑤context_map:315 还在说『api_spec/migration 缺 FFQ』（已修，注记过期）。订阅主题、202 判定端点的实现需现场拍板。

**取证**: context_map.md:187(specHash),175-192(止于 E25),315(过期注记)；SYSTEM_DESIGN.md:177(补登未执行),109,233,273(F-07 待登记)；MICROSERVICE_BACKEND_SCOPE.md §4.1 事件表无 E26/E27、:152(by-asset 仅名字)；api_spec.md:141(intent_brief)、§2 无 by-asset；ddd_contract*.yaml grep subject/naming 零命中；entitlement tech_design.md:454(T-5)

<details><summary>对抗核查记录（confidence=high）</summary>

五个子点全部证实，无反例。①E26/E27/SkillForged扩展仅存在于 SYSTEM_DESIGN.md:177（原文即"补登 context_map §2.1"待办）与 :297（开放问题#24 还在问"是否登记 E27"）；context_map.md 事件表止于 E25(:192)，MICROSERVICE_BACKEND_SCOPE.md §4.1 与 nailforge/tech_design.md:321（SkillForged payload 无 doc_status/bundle_state）均零覆盖。②F-07：ddd_contract*.yaml/be_spec_contract.yaml 对 subject/Pascal/dotted 零命中；context_map.md:161/321 现行裁决"PascalCase 权威、dotted 需统一"与 SYSTEM_DESIGN:109/233"双名显式映射"两案并存未收口；deployment_topology.mmd:86-92 仍 dotted；骨架代码 platform/internal/shared/events/events.go:7,11 已硬编码 dotted subject 无映射，漂移渗入代码。③context_map.md:187 与 nailforge/tech_design.md:319 仍 specHash/spec_hash，api_spec.md:141 已 intent_brief；SYSTEM_DESIGN.md:269 自标"[阻塞]…是否批准并入下批 doc-sync"。④by-asset：仅 MBS:152 一行名字；api_spec §2(:58-145) 无该端点；ADR-013:38 自承读模型来源是 tuning param；entitlement/tech_design.md:454 T-5 partial；_CONSISTENCY_AUDIT.md:53,143 回写标"否"。⑤context_map.md:315 注记"migration/api_spec 缺 FFQ"已过期——migration_plan.md:71 有 free_forge_quota 列、api_spec.md:59-63,141,243 已有 reserve-free 全套+ErrNoFreeQuota。最接近覆盖的 ADR-013 只定了 202/403 语义决策，明确未给端点契约，不达"可照着实现"标准。codegen 若以 context_map/ddd_contract 为事件权威源将漏 E26/E27、用错 E20 载荷、无订阅主题规约、缺 202 判定端点 schema。

</details>

#### - [x] G-64 · 🟠 major · ENGINEERING_LOGIC.md 整体停在 v0.1 且无任何过期/descope 标注，与 v0.2 钱路口径直接冲突

**缺什么**: 该顶层文档仍写：锻造按次扣 1 credit（v0.2 是 500 fen-credit）、商品目录含 course/subscription_plan、order.fulfilled[course]→课程权益+订阅到期扫描、reserve(1)/commit 扣 1——计费单位这一资金核心口径与 PRICING/MBS/L3 全面冲突。文件无 v0.2 banner、无 descope 注记（grep v0.2/descope/过期零命中），6/10 doc-sync 批次唯独跳过它；_CONSISTENCY_AUDIT 把它列入 sources_walked 的 L1 权威源却没有给它任何 finding。它又是唯一含模块内部工程视图的顶层文档，codegen 若将其作为 L1 输入会把已删范围和错误计费单位带进实现。

**取证**: ENGINEERING_LOGIC.md(6/9 12:10，全 docs 最旧):1(标题 v0.1),41(扣 1 credit),60,98(course/subscription_plan),115(order.fulfilled[course]),140-142(reserve(1)/扣1)；grep -i 'v0.2|descope' 零命中；_CONSISTENCY_AUDIT.md:15 列为 L1 源但 F-01~F-13 无一指向它

<details><summary>对抗核查记录（confidence=high）</summary>

缺口属实，反驳失败。核实：docs/ENGINEERING_LOGIC.md 确为 v0.1（L1 标题），L41 扣1 credit、L98 含 course/subscription_plan、L115 order.fulfilled[course]+订阅到期扫描、L140-142 reserve(1)/扣1，全文无任何 v0.2/descope/过期标注；mtime 6/9 12:10，而 6/10 11:41-11:51 的 doc-sync 批次更新了 ARCHITECTURE/BUSINESS_LOGIC/PRICING/TECH_DESIGN/SYSTEM_DESIGN/MBS 全部兄弟文档（TECH_DESIGN:3 有明确 v0.2 banner），唯独跳过它。反驳尝试全失败：(1) 全语料对 ENGINEERING_LOGIC 的全部引用（context_map.md:18、ddd/design_doc.md:38、ADR-002:50、ADR-004:46、diagrams/data_interaction_doc.md:11/85-89 还把其内容标 faithful、services/gateway/tech_design.md:10）均把它当活的 L1 权威源，无一标 stale；对照 context_map.md:64 对 deployment_topology.mmd 明确标「pre-v0.2 需刷新见 F-09」，证明语料有标注惯例而它被遗漏。(2) 优先级规则化解不了：ARCHITECTURE.md:14「本块优先于下方冲突条目」仅限 ARCHITECTURE 内部；context_map/audit 的 authority 行把 ENGINEERING_LOGIC 与 PRICING 放同一 L1 顶层，同层冲突无裁决；且 ARCHITECTURE §0 的 v0.2 六条收缩项不含计费单位变更（500 fen-credit 仅在 PRICING §0/§1 与 L3），无法推导出 reserve(1) 应为 reserve(500)。(3) _CONSISTENCY_AUDIT.md:15 把它列入 sources_walked 但 F-01~F-13 零 finding，且审计 L67/L70 断言「reserve/commit/release 三层逐字一致、L1↔L3 高度一致」被其 reserve(1) 直接证伪；审计 §6 回写清单与 SYSTEM_DESIGN §④ 阻塞项均无它的回写条目。现状说明：v0.2 正确口径在 PRICING_AND_BILLING.md §0/§1、services/account-wallet/tech_design.md:169/487、services/nailforge/tech_design.md:46/51/410/437、commerce/entitlement L3 已写到可实现级，codegen 若只用 L3+PRICING+MBS 不会出错——但这是「别处写对了」而非「该缺口被覆盖」：只要按文档自己声明的 L1 输入集（context_map:18/design_doc:38/audit:15）走，v0.1 计费单位与已删范围就会被当权威带入。修复成本极低（加 descope banner 或并入下批 doc-sync），但缺口本身真实存在。

</details>


### 补漏

#### - [x] G-65 · 🟠 major · 旗舰商品 ¥5000 nail_pack 的内容制备与上架供给链完全无规格（卖的东西本身没有生产路径）

**缺什么**: commerce 的 seed migration 需要写入 products.asset_ref=<成套 nail 包 blob key>，但这个 blob 怎么产生、谁打包、怎么上传对象存储、key 怎么进 seed，全链路无任何可执行规格：BUSINESS_LOGIC 只有一句『冷启动用内部 Opus meta-forge 锻一批种子 nail 填 warehouse/』；commerce 说『打包脚本归 entitlement/forge 侧』，entitlement 说『打包发生在 nailforge package step，本服务不打包』，而 nailforge tech_design 与 FORGE_RUNTIME 全文零处提及 nail_pack/成套包——nailforge 的 package step 是单 skill 锻造产物步，成套 theory/+warehouse/ 打包没有归属。叠加 SYSTEM_DESIGN ④ #14 自列产品 TBD『nail_pack 粒度=单 skill 还是成套包、asset_ref 单 ref 还是多 ref』未拍板（多 ref 直接动摇 entitlements 单 ref 模型），以及 entitlement T-2 要求的 manifest 路径明细约定悬空（无明细则 IP 边界二次断言降级为信任打包）。codegen 可以先写服务，但实现 seed、IP 断言与交付时必然现场拍板；不补上则站点首发没有可交付的主商品。

**取证**: 查证：/Users/trine/windborne/docs/services/commerce/tech_design.md §7.2（seed 行需要 blob key，注明『打包脚本归 entitlement/forge 侧，commerce 仅持 key』为止）；/Users/trine/windborne/docs/services/entitlement/tech_design.md §5.4 与 T-2（『谁打包：nailforge 侧』+ manifest 路径明细依赖标 partial 为止）；/Users/trine/windborne/docs/services/nailforge/tech_design.md 与 forge_runtime/FORGE_RUNTIME.md grep nail_pack/成套/warehouse 仅命中 family_map 路径一处，无打包规格；/Users/trine/windborne/docs/BUSINESS_LOGIC.md §5/§冷启动（仅过滤硬规则+一句冷启动）；/Users/trine/windborne/docs/SYSTEM_DESIGN.md ④ #14（粒度 TBD 未拍板）。全语料无打包脚本、无上传通道、无 seed key 来源。

<details><summary>对抗核查记录（confidence=high）</summary>

全语料反驳搜索失败，缺口属实且三方循环指派闭环成立：(1) commerce/tech_design.md §7.2 seed 需要 <成套 nail 包 blob key> 占位符，明文「打包脚本归 entitlement/forge 侧」；(2) entitlement/tech_design.md §0.3/§5.2/§5.4 三处声明打包归 nailforge package step、本服务不打包，T-2 标 partial 承认 manifest 路径明细「需与 nailforge 约定」尚未约定；(3) nailforge/tech_design.md 与 forge_runtime/ 全文 grep nail_pack 为零命中，其 package step 仅是单 forge job 产物写入（§5.3 line 386，步语义本身还是 TBD §9②），成套 theory/+warehouse/ 打包无人认领。最接近的反例 entitlement/diagrams/seq_asset_purchase.mmd lines 50-54（NF package nail_pack → write blob）只是 entitlement 视角图的职责归属断言，与 nailforge 自身文档矛盾，无触发时机/脚本/manifest 格式/key 流入 seed 通道，不构成可执行规格。上游 BUSINESS_LOGIC §5 仅过滤硬规则表 + §8 冷启动一句话（Opus meta-forge 在全语料其它处只以「绝不入 ¥5 客户线」禁令出现，自身无生产规格）。SYSTEM_DESIGN ④ #14 粒度 TBD 确未拍板，且 SYSTEM_DESIGN line 229 键链与 ddd/handoffs/handoffs_delta.md line 107 隐含单 skill artifact 解释，与 ARCHITECTURE line 21「成套包」存在隐性矛盾，多 ref 风险成立。api_spec 无 admin/上架端点，repo 无任何脚本文件，migration_plan §6 是单 skill 持久化，_CONSISTENCY_AUDIT 未覆盖此项。结论：blob 生产、打包归属、上传通道、seed key 来源四环全断，评审者陈述成立。

</details>

#### - [x] G-66 · 🟠 major · 账号生命周期运营面整体缺失：无改密/找回、无邮箱验证、无注销，suspended 有状态无触发面

**缺什么**: 买家用 provider=account（email/phone+密码）注册后支付 ¥5000 获得『永久可重下』权益，但全语料零处定义密码修改、密码找回/重置、邮箱验证、账号注销端点或流程——付费用户丢密码即永久失去已购资产，无任何恢复路径（系统也不发邮件，无出站邮件基础设施）。同时 AccountSuspended 错误码与 active↔suspended 状态机已建模并出现在所有登录端点错误列表里，但全站没有任何把账号置为 suspended/恢复 active 的接口：MICROSERVICE_BACKEND_SCOPE §6.2 的 7 个 operator 动作里没有 suspend/unsuspend，也没有代用户重置凭据——即状态机的进入边在系统中不可达。既有清单的认证安全维度只覆盖 JWT/refresh/防爆破/密码哈希选型，operator 维度只指『清单有但零契约』，而这里是需求清单本身就缺整块；实现登录/账号模块时必然现场拍板。

**取证**: 查证：全 docs/ grep reset/找回/修改密码/忘记 零命中；/Users/trine/windborne/docs/eng_spec/api_spec.md §1.1 auth 端点止于 register/login×3/refresh（无 credential 变更端点）；/Users/trine/windborne/docs/services/account-wallet/tech_design.md §2.1 同（/v1/account/identities 仅 linkIdentity）；/Users/trine/windborne/docs/MICROSERVICE_BACKEND_SCOPE.md §6.2 七动作（mismatch 复核/outbox 重试/forge 重试/释放预留/重签 URL/payout 冻结与失败）无 suspend/凭据重置；AccountSuspended 出现在 api_spec §1.1 各登录端点错误列与 account-wallet §0 状态机，但无置入接口。

<details><summary>对抗核查记录（confidence=high）</summary>

怀疑论核查未能反驳，缺口属实。逐项验证：(1) 密码修改/找回：全语料 grep reset/找回/忘记/改密/change password 零实现级命中；所有 "recover" 命中均为钱包签名 ecrecover（seq_login.mmd、account-wallet tech_design §6）或退款语境的 unrecoverable，与凭据恢复无关。api_spec.md §1.1（L45-52）auth 端点确止于 register/login×3/refresh；account-wallet tech_design §2.1（L188-198）完全一致，/v1/account/identities 仅 linkIdentity（且需已登录 JWT，丢密码且仅有 password 身份的用户无法借此自救）。(2) 出站邮件基础设施：全部 "邮件" 命中（PRICING_AND_BILLING、payment tech_design 等）均为「退款/mismatch 走邮件人工、系统外」，恰好反证系统自身不发邮件。(3) 邮箱验证：验证码/OTP/SMS/激活零命中；glossary_delta_v3.md L79 甚至明确 Nonce 的 aliases_forbidden 包含 OTP（"not a user-entered code"）。(4) suspended 触发面：Account.suspend() 域方法已建模（design_doc.md L102、account-wallet tech_design L105、handoffs_delta_v3 L72），AccountSuspended 出现在三个登录端点错误列，但 MICROSERVICE_BACKEND_SCOPE.md §6.2（L381-391）的 7 个 operator 动作确无 suspend/unsuspend/凭据重置；全站无任何置入/恢复接口。决定性自认证据：ADR-011（docs/ddd/adrs/ADR-011-account-identity-interactions.adr.md L38-39）confidence 段明文承认 "suspension triggers ... are tuning params"——设计者自己标注触发面未定义。另 account-wallet tech_design L54 写 "active↔suspended"（双向）、L105 写 suspend() "可逆"，但连 unsuspend()/reactivate() 域方法都未建模，恢复边在域层也不存在。Go 骨架 platform/internal/account/model.go 亦无 password/status 字段。唯一细微修正：「无注销」子项不算意外遗漏——ADR-011 L60 明确否决 delete（保审计留痕）是有据可查的设计决策；但这不影响主缺口（改密/找回/邮箱验证/suspend 触发面整体缺失）成立，codegen 时登录/账号模块必然现场拍板。

</details>

#### - [x] G-67 · 🟠 major · 微信 OAuth 登录是第 5 个外部依赖，集成契约零字段级且首发 scope 两份权威文档不一致

**缺什么**: 登录三通道之一的微信 OAuth 在文档间存废不一：eng_spec/api_spec、account-wallet tech_design、backend_eng_spec 均含 POST /v1/auth/login/wechat 与 login_wechat 服务，而 MICROSERVICE_BACKEND_SCOPE §account 端点表（v0.2 范围权威）只列 register/password/wallet×2/refresh，不含 wechat——codegen 先要拍板做不做。若做，集成停在端口签名一行：Exchange(code)→{openid,unionId}，无微信侧 API URL、无 access_token 换取请求/响应 schema、无 appid/secret 配置键（.env 清单缺口里也未点名）、无错误码映射表、无前端 redirect_uri/state 流程；既有『外部依赖 mock/沙箱』缺口明确只点了 V免签/BTCPay/TRON/DeepSeek 四家，微信 OAuth 的 mock 同样零规格。另有未论证的可行性前提：网站应用微信扫码登录需开放平台企业资质，与本项目『个人主体、免签收款』前提冲突，文档未做任何论证或降级方案（如去掉该通道），GAP-WECHAT-RESOLVE 只登记了 openid vs unionId 解析策略。

**取证**: 查证：/Users/trine/windborne/docs/MICROSERVICE_BACKEND_SCOPE.md L107-111（auth 端点表无 wechat）vs /Users/trine/windborne/docs/eng_spec/api_spec.md L51、/Users/trine/windborne/docs/eng_spec/backend_eng_spec.md L91/L134（均含 login_wechat）；/Users/trine/windborne/docs/services/account-wallet/tech_design.md §5.2（仅 Exchange(code) 端口+ACL 翻译+tx 外约定，止于此，无外部 API 契约）、§9 GAP-WECHAT-RESOLVE（仅 openid/unionId）；TECH_DESIGN.md 参考链接段只给 V免签/BTCPay 链接，无微信 OAuth 文档指针。

**部分缓解/反例**: /Users/trine/windborne/docs/TECH_DESIGN.md (L96 个人主体资质受限→"增强而非必需"; L265-266 §11 分期表微信OAuth登录=P1; L273 §12 待决项#1 降级"拿不到就先邮箱/手机"); /Users/trine/windborne/docs/context_map.md L268 (WeChatProvider 标 P1); /Users/trine/windborne/docs/ARCHITECTURE.md L128 (身份三 provider 回退"任意子集")——仅部分覆盖"可行性未论证/无降级"这一子论断，不覆盖主缺口

<details><summary>对抗核查记录（confidence=high）</summary>

缺口主体属实。(1) scope 存废不一致确凿且无裁决：MICROSERVICE_BACKEND_SCOPE.md §3.2 L103-119 account 端点表无 wechat，§0 L20-21 Out-of-v0.2 清单也未将其排除；同文档对同为 P1 的 payout 是显式列出并标注（L30/L183/L516），故 wechat 的完全缺席不是隐式 P1；而 api_spec.md L51、backend_eng_spec.md L91/L134、account-wallet/tech_design.md L196 均无标注地包含 login_wechat。语料自己的裁决文档 services/_CONSISTENCY_AUDIT.md（F-01~F-13）没有任何一条涉及此冲突，且该审计明言 L3 是 codegen 主源——主源与 v0.2 权威表直接矛盾、未回写。(2) 字段级集成契约为零确凿：全语料无 api.weixin URL/sns 接口 schema、无 appid/secret 配置键（platform/internal/shared/config/config.go 仅 VMQ_*/BTCPAY_* 四组）、无 errcode 映射（account-wallet §5.2 与 repository_ports_v3.yaml 止于 Exchange(code)→{openid,unionId}+泛化 AuthProviderError）、无 redirect_uri/state 流程（data_interaction_doc.md L53 仅一句 web authorize）、无微信 OAuth mock（mock 仅 payment/DeepSeek/worker）。(3) 唯一需修正处：'可行性未做任何论证或降级方案'过强——TECH_DESIGN L96/L273 已意识到个人主体资质限制并给出"增强非必需、拿不到先邮箱/手机"的降级，L265-266 与 context_map L268 已把微信登录定为 P1；但该分期/降级结论未回写到三处无标注端点定义，且 L273 仍是显式待决项，反而坐实"codegen 前必须先拍板"。故整体判定缺口属实，仅一处子表述需弱化。

</details>


---

## 3. 被反驳的候选（误报，2 条——证明权威链可用）

### ✗ [资金正确性] 充值入账事件契约（OrderFulfilled credits）生产者/字段/kind字面量三处未锁，两份L3互斥

**反驳依据**: /Users/trine/windborne/docs/MICROSERVICE_BACKEND_SCOPE.md (§3.2 L128-129, §3.3 L157); /Users/trine/windborne/docs/eng_spec/api_spec.md (§2 L86-88); /Users/trine/windborne/README.md (「后端实现入口」段); /Users/trine/windborne/docs/services/commerce/tech_design.md (§4.2 ★注 L326-329); /Users/trine/windborne/docs/TECH_DESIGN.md (L191); /Users/trine/windborne/docs/context_map.md (L194, L214); /Users/trine/windborne/docs/PRICING_AND_BILLING.md (§1/§2)

<details><summary>反驳理由</summary>

评审者引用的 L3 漂移与审计 F-06/F-11 均属实，但其结论基于 6/9 的审计快照，漏看了 6/10 上午晚于审计的顶层回写。README（全语料最新，6/10 11:51）明确指定 MICROSERVICE_BACKEND_SCOPE.md 与 api_spec.md 为「后端实现入口」，而这两份恰好把争议三要素全部锁死且互相咬合：SCOPE §3.3 commerce 规则「credits_pack fulfilment emits OrderFulfilled{kind=credits, amount_rmb}」锁生产者与载荷字段；§3.2 account 规则「Credit calculation for recharge is done here from OrderFulfilled{kind=credits, amount_rmb}: credits = floor(amount_rmb*100/discount)」锁归算位置（account 消费侧）与公式；api_spec §2 给出完整事件字段 schema {account_id, kind, ref, amount_rmb?, asset_ref?} 及「credits computed from amount_rmb by account」消费语义；折扣档权威在 PRICING §1/§2（同批 6/10 更新）。这正是审计 F-11 建议方案（account 算、commerce 只传 amount_rmb、kind=credits）的实现级落笔，覆盖接缝两端，远超「一句话/只有图」。commerce L3 表格行的『或』也被其紧随的 ★ 注（L326-329：载荷 {kind=credits, account_id, amount_rmb}，折扣换算在 account 不在 commerce）在同文档内解消。故「三处未锁、未回写任何契约、分别 codegen 必然不兼容」不成立。置信度取 medium 而非 high 的原因（残留现状，如实记录）：account-wallet L3 文字部分（L67/L415 kind=credits_pack+credits 字段/L419 ALN-3/L592 GAP-DISCOUNT-LOC）至今未同步，仍写「接收已算好的 credits、归算待定」，backend_eng_spec L296 与旧 L2 图仍用 credits_pack 字面量，SYSTEM_DESIGN ④A.6 仍挂[阻塞]清单——这是已被审计编目为 P2_doc_sync 的文档同步债（审计 L80 自判「不阻塞 codegen」）；若 codegen 流程无视 README 入口声明、严格只读各服务 L3，account 消费端仍可能被旧文带偏。建议 codegen 前把 SCOPE §3.2/3.3 结论回写 account-wallet L3 §4.2/ALN-3 以彻底消债。

</details>

### ✗ [资金正确性] quarantine 隔离资金无系统处置闭环：mismatched 终态与 operator 出边三层互相矛盾

**反驳依据**: /Users/trine/windborne/docs/services/payment/tech_design.md; /Users/trine/windborne/docs/services/payment/diagrams/state_payment_intent.mmd; /Users/trine/windborne/docs/services/_CONSISTENCY_AUDIT.md; /Users/trine/windborne/docs/MICROSERVICE_BACKEND_SCOPE.md; /Users/trine/windborne/docs/services/commerce/tech_design.md

<details><summary>反驳理由</summary>

评审者声称的核心缺口——「三层互相矛盾、codegen 必须现场裁决隔离单是否允许人工 settle/走什么 API/订单侧如何联动」——在语料中已有显式、可照着实现的裁决，不是未决问题。逐点反驳：(1) 矛盾已裁决而非悬置：services/payment/tech_design.md §0.3 有专门的「去 Refund 裁决（v0.2 与 L2 v3 冲突，以 L1 为准）」框：不建 Refund 聚合/不开 /v1/refund/不建 refunds 表，多付少付一律 quarantine→邮件人工，L2 v3/api_spec §3.2/migration_plan §3.4 的 refund 段「被 v0.2 收缩否决，仅作历史 trace 记于 §9.4」；§8 标注「唯一实质裁决」，§9.1 声明「跨 doc 矛盾 1 处已显式裁决，无其它未决矛盾」，§9.2 治理合约把 no_refund_aggregate 列为硬不变量（重建须先回 ARCHITECTURE §0 解锁）。(2) 评审者引的 state_payment_v3.mmd L22-23 出边是 L2 历史版本：L3 权威图 services/payment/diagrams/state_payment_intent.mmd L52 明确写「v0.2 note: there is NO refunded state and NO mismatched->settled recovery edge - Refund is out of system, mismatch is email-manual」，即「是否允许人工 settle」的答案是裁决过的『不允许』。(3) 该三层漂移本身已被审计在案：services/_CONSISTENCY_AUDIT.md F-03 完整记录此冲突（含评审者说的全部 L2 出处），裁决「L1 v0.2 权威；L3 已正确删除，无需改」，残留动作仅是给 L2 文档加 descope 标注（P1_pre_ship 文档同步项）。ADR-010 错引 ADR-012 属于这段已被否决的 L2 历史分支的瑕疵，不影响实现。(4) operator 处置面有设计：MICROSERVICE_BACKEND_SCOPE.md §6.1 规定「Payment quarantine list」必备字段（intent_id/order_no/provider/expected/paid/mismatch_kind/created_at）+「Payment intent detail」；§6.2 规定唯一系统内动作「Mark mismatched payment reviewed」及守卫「Never auto-fulfil; requires note」（明确允许 internal-only endpoint 或 CLI 形态）；§10 实现顺序第 9 步、§11 DoD 均覆盖。payment L3 §2.1 已有 GET /internal/intents/:intent_id 详情读端点；USDT 侧系统外退款可由 operator 手工走已设计的 POST /v1/payout（jwt+owner、幂等）。(5) 订单侧联动：commerce/tech_design.md L316 显式裁决「不消费 PaymentAmountMismatched，金额不符不进 commerce（INV no_silent_fulfill）」——即设计答案是『无联动恢复』，订单按 TTL expired，资金问题邮件人工解决，这与 L1（ARCHITECTURE §0 v0.2(3)、BUSINESS_LOGIC §6、PRICING_AND_BILLING §6、context_map E12）全链一致。综上，「隔离资金出路」是一个被反复书面化的刻意决策（系统内硬终态+只读/标记核对，资金处置移出系统），codegen 可直接照 L3+SCOPE §6 实现，无需现场裁决。诚实残留（远小于评审者声称的缺口，属文档同步债而非设计缺口）：a) L2 文档（state_payment_v3.mmd/ADR-010/seq_refund 等）的 descope 标注尚未回写（F-03 列为 P1_pre_ship 待办）；b) SCOPE §6.2 的 mark-reviewed 动作未下沉到 payment L3 端点表，payment_intents schema 也无 reviewed_at/operator_note 列；c) runbooks/amount_quarantine.md 确实只有文件名+一行策略注释。这些是收尾级补漏，不构成「资金正确性无可实现路径」。

</details>
