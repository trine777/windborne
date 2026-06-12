# Windborne · OPEN_ISSUES（当前未决清单 · 唯一活台账）

> 建立: 2026-06-10 · 来源: REVIEW_GAPS B5 / **G-57 收口产物**。
> 缺口编号 G-xx 的「缺什么/取证/对抗核查」详情见 `docs/REVIEW_GAPS.md` §2；F-xx 详情见 `services/_CONSISTENCY_AUDIT.md` §1。本文只维护**状态**。

---

## §0 本文地位与维护规则

**本文是全项目唯一活的「当前未决清单」。** 以下三处历史登记**不再更新、状态一律以本文为准**：

| 历史登记 | 性质 | 失真点（为何不再可信） |
|---|---|---|
| `services/_CONSISTENCY_AUDIT.md`（F-01~F-13） | 2026-06-09 快照 | F-01 声称 api_spec/migration_plan 无 free 端点/列——6/10 已补，未销项；F-05 引证 ARCHITECTURE:91 已被改写（见 §5） |
| `context_map.md` 内嵌审计索引（行 315 等「见审计 F-xx」注记） | 跨服务事实源的旁注 | 与 audit 同步于 6/9，同样未随 6/10 回写销项 |
| `SYSTEM_DESIGN.md` ④ 开放决策清单（A/B/C/D） | 五域合成稿的待拍板登记 | ④A.3 仍把已回写的 F-01 标为「待确认」；部分 ✅ 注记与 REVIEW_GAPS 批次状态错位 |

**维护规则**：
1. **收口一项勾一项**——任一缺口收口后，在本文对应行打 `[x]` 并注记落点文档；不改历史登记。
2. 新发现缺口：先在 `REVIEW_GAPS.md` §2 登记详情（编号续排），再在本文挂状态行。
3. 状态冲突时（本文 vs REVIEW_GAPS 复选框 vs 任何历史登记），**以本文为准**；REVIEW_GAPS 复选框尽量同步勾选，但不作为权威。
4. 权威链不变：L1 v0.2（ARCHITECTURE §0 + BUSINESS_LOGIC + PRICING）> 实现入口（MICROSERVICE_BACKEND_SCOPE + eng_spec/{api_spec, migration_plan, event_wire_spec}）> services/*/tech_design.md > ddd/ 历史层。

---

## §1 已收口（截至 2026-06-10 深夜）

- [x] **B1 锻造域统一裁决** → `docs/FORGE_DOMAIN_RESOLUTION.md`（R1–R8）
  覆盖: G-02, G-03, G-07, G-22, G-42, G-48, G-53, G-59（阶段模型/forge_db DDL/请求体/worker 回调/token 闸/重锻/W1–W4 回写）。
- [x] **B2 事件接线层** → `eng_spec/event_wire_spec.md`
  覆盖: G-23, G-24, G-25, G-26, G-27, G-44, G-54, G-60, G-63（OrderFulfilled D7 锁定形态 `{account_id, kind: credits|file, ref(=order_no), amount_rmb?, asset_ref?}`、subject 对照表、JetStream 拓扑、outbox relay、DLQ、E26/E27 登记）。
  残留回写: account-wallet L3 消费端对齐 D7（doc-sync 跟进，不改裁决）。
- [x] **B3 认证安全** → `docs/SECURITY_DESIGN.md`（S1–S9）
  覆盖: G-13, G-14, G-15, G-16, G-17, G-18（EdDSA/refresh 子系统/operator 鉴权/X-Internal-Token 端口拓扑/CORS/防爆破参数）。**回写矩阵（S9）执行中**——api_spec/migration_plan/account-wallet L3 的回写完成前，设计以 SECURITY_DESIGN 为准。
- [x] **后端埋点与日志专项（2026-06-11）** → `eng_spec/observability_spec.md`（埋点/日志/trace/告警唯一权威：§1 指标注册表+别名作废表 16 组、§2 日志规范修复版（9 字段 schema + PII 唯一清单 + loki 话术修正）、§3 trace（补 trace_id=forge_id 派生）、§4 告警合并索引 A1-A30、§5 codegen 指引）。回写：FORGE_RUNTIME §8.3 三处旧名、backend_eng_spec §5（loki/§5.2 旧名/§5.4 pagerduty/slack 残留）、SCOPE §7 两处旧名、六份 L3 §7.x 对齐、ops_and_deploy §3.4 改指针，均标 ✅observability_spec。
- [x] **F-01 首锻免费（FFQ）eng_spec 侧**
  `api_spec.md`（reserve-free/commit-free/release-free 三端点 + ErrNoFreeQuota）与 `migration_plan.md`（wallets.free_forge_quota、reservations.kind）已补齐；ddd 层回写载体 = `ddd/design_doc_delta_v4`（归 G-61，见 §2 B5）。

---

## §2 进行中

（无——B1-B6 全部批次已于 2026-06-11 终验收口，见 §1。）

**已完成归档**:
- [x] **B4 支付与外部集成** → `eng_spec/payment_integration_spec.md`（P1-P9 裁决 + X1-X14 现有设计修正 + 回写 payment L3/TECH_DESIGN/PRICING/migration_plan）。覆盖 G-19/20/21/28/34/41/46/47/49/50/51/52；G-67=closed_deferred（微信 OAuth P1, SECURITY_DESIGN S8）。
- [x] **B5 文档治理债** → `ddd/design_doc_delta_v4.md` + 本文 + 各历史文件 banner + `platform/DEPRECATED.md`。覆盖 G-09/12/55/56/57/58/61/62/64。

## §3 B6 · 运维/测试/业务补漏（22 项 · ✅全部收口 2026-06-11）

> 载体: `eng_spec/ops_and_deploy.md`（部署/启动/观测/备份/数值/测试编排/nail_pack 制备）+ `eng_spec/config_reference.md`（.env 全量）+ api_spec §0/§2/§9 与各 L3 回写。终验逐项取证见 workflow 记录。

- [x] G-01 · 🔴 · gateway /me/* BFF 依赖的下游读端点（约 8 个）在任何服务的 API 表里都不存在
- [x] G-04 · 🟠 · POST /v1/orders 缺支付通道(provider)字段——下单链路无法选择微信/USDT
- [x] G-05 · 🟠 · entitlement 202 竞态判定依赖的 GET /internal/orders/by-asset 无契约
- [x] G-06 · 🟠 · 线协议级约定不全：错误码→HTTP 状态映射仅 payment 给齐，分页参数全站缺失
- [x] G-08 · 🟠 · account_db 缺 idempotency_keys 表，与 backend_eng_spec 声明的幂等存储对不上
- [x] G-10 · 🟠 · products 表裸列名 grant 是 PostgreSQL 保留字，两份权威 DDL 照抄即失败
- [x] G-11 · 🟠 · 并发控制未收口：无 version 列、repository_wallet.yaml 残留乐观锁语义、serializable 重试策略零字
- [x] G-29 · 🟠 · 可观测后端栈（Prometheus/Loki/Alertmanager/OTel Collector）与 /metrics 暴露通道无部署设计
- [x] G-30 · 🟠 · 部署方式自相矛盾且 compose 内容清单不完整：单机 compose 与 k8s canary 两套话术并存
- [x] G-31 · 🟠 · .env 全量配置清单不存在：TECH_DESIGN 引用不存在的 §config，调参项无键名无默认值（SECURITY_DESIGN S7 已起头）
- [x] G-32 · 🟠 · 数据库备份只有「破坏性迁移前冷备」一条规则，例行备份与恢复流程缺失
- [x] G-33 · 🟠 · Operator 后台有需求级清单（8 读面+7 动作）但零接口契约（鉴权半边已由 SECURITY_DESIGN S3 收口）
- [x] G-35 · 🟠 · 外部依赖(V免签/BTCPay/TRON/DeepSeek)的 mock/沙箱无契约级规格
- [x] G-36 · 🟠 · 契约测试的回归基线（golden/fixture）不存在
- [x] G-37 · 🟠 · 两份测试交接件残留已 descope 的 refund/discovery/course/subscription 测试
- [x] G-38 · 🟠 · 验收矩阵多行期望结果引用未拍板 policy 或冲突参数，无法落成确定断言
- [x] G-39 · 🟠 · Python forge-worker 无自动化回归测试与 CI 规格，验收矩阵 9.4 整组缺执行载体
- [x] G-40 · 🟡 · 集成/E2E 测试环境编排与「assert metrics + traces」执行细节未定义
- [x] G-43 · 🟠 · 全部外呼与后台任务的超时/重试/退避数值留白
- [x] G-45 · 🟠 · 服务启动顺序、依赖(DB/NATS)不可用时的启动行为、JetStream 供给归属无定义
- [x] G-65 · 🟠 · 旗舰商品 ¥5000 nail_pack 的内容制备与上架供给链无规格
- [x] G-66 · 🟠 · 账号生命周期运营面缺失：无改密/找回、无邮箱验证、无注销，suspended 无触发面

---
## §4 刻意 deferred（P1/P2 · 设计决策，非缺陷，勿当缺口重提）

| 项 | 级别 | 现状与权威指针 |
|---|---|---|
| 锻造 clarify/SSE 澄清交互 | P1 | v0.2 不发；FORGE_DOMAIN_RESOLUTION 裁决 |
| 微信 OAuth 登录 | P1 | v0.2 不集成，identities 表保留 expand 位；SECURITY_DESIGN S8 |
| payout（USDT 出金） | P1 | **设计已完成**（debit-once 状态机/TRON 端口），首发不开放对外触发 |
| Discovery 服务 | P2 | 首发不部署，SkillPublished 事件保留；audit F-08 标注 |
| Vault/KMS | P2 | v0.2 落点=env 文件+异地加密备份（SECURITY_DESIGN S7） |
| pg advisory lock 监听器 | P1 | outbox relay 多实例并发的升级项，v0.2 单实例轮询即可（event_wire_spec） |
| internal mTLS | P2 | v0.2 用 X-Internal-Token + 网络隔离（SECURITY_DESIGN S4） |

---

## §5 已知上游残留（登记在案，不阻塞，禁伪装已修）

1. **be_spec_contract.yaml `sign_off="derived"`** —— L2 契约系从 DDD 推导、非 feature_contract_forge 专家签署；漂移风险由 F-01~F-13 回写 + 契约测试(fail_on_drift)兜底。诚实声明保留，不洗白。
2. **TBD-A 待 PoC / TBD-B 主体已收口（2026-06-12）**（SYSTEM_DESIGN ④D）—— TBD-A（认知原子论蒸馏形态三选一）仍开放。TBD-B（DeepSeek 能否撑 Tier0 理论推理）首验通过：deepseek-v4-flash 在 121,673 字符 Tier0 常驻下完成真实锻造（confirm 判门合理放行、earth 按 A3/Ω 真实审计且 critique 具体可执行、nail 六段自包含契约达标），prompt-cache 命中 ~95% 使单锻成本 ≈$0.023——¥5 线毛利无忧，无需重算。剩余：单样本首验，规模化质量统计待真实流量。
3. **_CONSISTENCY_AUDIT F-05 引证过期** —— audit 引「ARCHITECTURE:91 gateway 颁发 JWT」，该行已改为「account 颁发、gateway 校验不签发」。结论（account 签发）正确且已落 SECURITY_DESIGN S1，仅 audit 文内引证失效——audit 系 6/9 快照不回改，以本文登记为准。

---

## §6 前端阶段开口（2026-06-11）

> 来源: 前端三件套（FRONTEND_TECH_DESIGN / UX_DESIGN / INTERACTION_SPEC）统一收口波。详情同步登记于 UX_DESIGN 文末「已识别开口」与 INTERACTION_SPEC 附录 B。

- [x] §6.1 · `/me/*` 读模型补 `doc_status` 字段（api_spec §7.1）——**已落 ✅backend**：nailforge `/internal/forge-jobs`/`/internal/skills` 视图含 `doc_status`（`backend/internal/nailforge/http.go`），经 gateway BFF 透传。
- [ ] §6.2 · `/internal/forge-jobs` items 补 `brief_excerpt` 字段（**P1 建议**）——历史炉次卡片意图摘要；当前前端以炉次短码（forge_id 前 8 位）为主标识（✅裁决 M3）。
- [x] §6.3 · 收银台刷新后 `pay_info` 来源 —— **已由本批 B1-B3 收口 ✅**：api_spec §2（placed 态响应含 `pay_info`，统一形 `{pay_amount, qr?|checkout_link?, is_auto?, expires_at}`，应付额单源=pay_amount）+ payment_integration_spec §1.7/§2.2（组装含 pay_amount/expires_at）+ commerce L3 §2.1 / migration_plan §2.2（orders.pay_info jsonb 列透传）。
- [x] §6.4 · dashboard `degraded` 字段形 —— **已落 ✅backend**：wire 形=「数据键缺失即降级」（无显式 degraded 字段），失败分片从响应中省略并计 `me_dashboard_degraded_total{svc}`（`backend/internal/gateway/bff.go`）。

---

## §7 后端实现状态（2026-06-11 · backend/ 全量落地）

> 落点: `backend/`（Go 微服务）+ `deploy/` + `scripts/` + `Makefile`。过程记录见 `docs/backend_implementation_sop.md` §3「2026-06-11 completion pass」。

**已完成并通过验收**：
- 六服务（account/commerce/payment/entitlement/nailforge-control/gateway）+ forge-worker（无状态 Go 实现，JetStream redelivery 即检查点，**不用 forge_worker_db**——与 ops_and_deploy §1.2 的 Python checkpointer 话术有意偏离，库仍预建保留 expand 位）。
- 验收证据：五套迁移 up→down→up 可逆；`go vet`+`go test ./...` 全绿；`make e2e` 全链路冒烟通过（注册→下单→签名 webhook→结算→OrderFulfilled→钱包入账→免费锻造→mock DeepSeek 五域流水线→commit→skill 落地→nail_pack 权益→签名下载→跨账户隔离）。
- Tier0 护城河层全文常驻形态已接线（2026-06-11）：ATOMIC_THEORY.md + OPERATION_MANUAL.md 快照 `backend/internal/forgeworker/tier0/`（go:embed，103,944 字符，未触发 `THEORY_SOP_MAX_CHARS=600000` 截断），四域 system = Tier0 稳定前缀 + 域指令（FORGE_RUNTIME §3.1 契约），`THEORY_DIR` 支持运行时热覆盖。**注意**：TBD-A（蒸馏形态三选一，§5 第 2 条）仍开放——本次只落「全文常驻」PoC 形态；TBD-B（DeepSeek 真实推理质量）仍待真 key 联调，mock E2E 仅证接线正确。
- Tier0 完备性审计 + nail 产出契约（2026-06-11 晚）：审计确认快照即 FORGE_RUNTIME 行 25 指定正本（`theory/0_atomic_base/` 两文件；OPERATION_MANUAL 取 v0.3 因契约章节 §0.2/§0.15/§0.16.8 只在该版）。fire/earth/water 域指令已落「self-contained nail」产出契约（符号解释段/意图/步骤/判据/失败处理齐全，裸符号审计不通过触发重锻），属 prompt 契约层——真实产出质量仍归 TBD-B。
- 两项疑义已裁决并落地（站主拍板 2026-06-11）：① OPERATION_MANUAL **两版都注入**——v0.3 维持正本，v0_4 作工作流补充层一并入 Tier0；② **BLUEPRINT.md 纳入 Tier0**（「矿很重要，不能凭空生产」——闭合 FORGE_RUNTIME §3.1 选矿厂四步缺口）。Tier0 快照现为四文件定序（theory→manual v0.3→manual v0_4→blueprint，常量定序保 prompt-cache 前缀稳定），合计 **121,673 字符**仍未触发截断；mock 判域同步加固为 `phase=<node>` 标记匹配（理论文本含 wind 等裸域词不再可能污染判域，单测覆盖）。

**P1 残留（非阻塞）**：
- [ ] §7.1 · testcontainers-go 程序化 E2E 替换 shell 冒烟驱动（`scripts/e2e_smoke.sh`）。
- [ ] §7.2 · `*_integration_test.go`（需活 DB）接入 CI 跑道。
- [ ] §7.3 · ~~真 DeepSeek key~~ + V免签/BTCPay 沙箱联调（上线前）——**真实 LLM 首验已过（2026-06-12，TBD-B 主体收口）**：站主供单 key（尾 28a6，明文只在根 `.env`，已建 `.gitignore` 覆盖），`deploy/compose.test.realllm.yml` override（DEEPSEEK 三键经 .env 插值 + 控制面 deadline 回调生产默认）跑通真实锻造全链：受理→materials→confirm（真实放行）→reserve→fire→earth（真实审计一次过）→engrave→water→acceptance accepted，7/7 flag，billing committed，产出 nail 六段契约齐全（符号图例 25 项全注释、无裸符号、自包含可下游执行），单次成本 ≈$0.023（cache 命中率 ~95%，Tier0 前缀缓存生效）。首验暴露并已修复 4 个真实接线 bug（AckWait 重投双跑 / R4 预算把 cache-hit 全额计数 / R5 critique 回炼缺失 / fail_reason 被 release 先行吞噬），详见 SOP §3 心跳 2026-06-12。**剩余开口**：V免签/BTCPay 支付沙箱联调（本条保持开放）；ForgeFailed 事件仍带 release 时刻的占位 reason（DB 真相已修正，事件消费方如需精确 reason 待 v0.3）。
- [x] §7.7 · **DeepSeek key 池（站主问「agent锻造时 llm 是否要 api 池」）——要，且已落地（2026-06-12）**：规格本就要求池化（payment_integration_spec §3.4/§3.5、config_reference `DEEPSEEK_KEYS`/`RELAY_MAX_INFLIGHT_PER_KEY`，旧单数名 `DEEPSEEK_API_KEY` 已被 §14 #9 作废）。原实现已有「429 换 key / 5xx 同 key 1s/2s/4s 退避」，本次补齐缺口：每 key 信号量（`RELAY_MAX_INFLIGHT_PER_KEY`，原配置键悬空未接线）+ least-loaded 调度（`keypool.go`）；401/402 坏 key 冷却摘除（15min/10min）+ 到期自动恢复，全池摘除→`ErrAllKeysUnavailable`（escalate llm_unavailable 语义，炉次正常走失败释放）；网络瞬态按 5xx 同 key 退避；400/422 不重试上抛（带上游 body 摘要）；全池 429 周期退避排队；§3.5 指标四件套 `relay_requests_total{key_idx,key_hash,code}`/`relay_inflight`/`relay_key_switch_total`/`relay_sem_wait_seconds`（label 只含池序号+SHA-256 前缀，不泄 key）。单测覆盖轮换/摘除/恢复/全坏/信号量阻塞/ctx 取消/网络重试（含 -race）；E2E PASSED。**容量核算**：WORKER_SLOTS_PER_PROC=8 并发炉次×四域串行 ≤8 路并发 LLM = 2 key×4 inflight 恰好满载，扩容按 §3.5 决策表（sem_wait 高加 worker / 429 频发加异源 key）。**演进 TBD**：~~401/402 摘除尚无 page 告警接线~~ **已收口（2026-06-12）**：A31 `relay_key_removed`（page，`increase(relay_requests_total{code=~"401|402"}[5m]) > 0`）+ A32 `relay_429_sustained`（ticket，决策表「429 频发→加异源 key」）+ A33 `relay_sem_wait_high`（ticket，决策表「sem_wait 高→加 worker」）落 `deploy/observability/prometheus/alerts/forge.yml`，promtool check rules/config 通过，observability_spec §1.7/§4 与 ops_and_deploy §3.3 同步。残留：429 换 key 对账号级并发限制的实际增益依赖异源 key（X12），同账号双 key 仅故障转移不扩容；「全池摘除」无专用指标（Go worker 未发射 `forge_escalate_total{reason=llm_unavailable}`，§1.7 该行系 Python worker 时代登记），由 A31 前导信号 + A25 forge_success_drop 兜底。
- [x] §7.8 · **订单闭环 + 原料场 RAG（站主指令「原料场是rag检索的，agent执行时先创建订单，一个agent确认锻造流程，一个agent执行上报flag完成字段，最后验收确认流程是完整的」）——已落地（2026-06-12）**：设计正本 `eng_spec/forge_order_loop_spec.md`。映射裁定：「订单」= 现有 ForgeJob+reserve hold（复用不重造，commerce.orders 属购买域）；「确认 agent」= 新 `confirm` 监工 LLM 节点（只判不产，落免费 clarifying 段、reserve 之前——驳回零成本）；「执行 agent」= 现有 fire/water；「原料场」= forge_db 新 `materials` 表 + Postgres FTS（v0.2 形态）。节点闭集 9→11（+materials/confirm，forge-0003 迁移）；完成 flag 闭集 7 项（materials_retrieved/plan_confirmed/forged/audited/engraved/documented/accepted）经 phase 回调 `flag?` 字段合并入 `forge_jobs.flags jsonb`；终局验收双层——commit 前守卫（5 项 pre-commit flag 缺失→拒绝 commit 并 `flags_incomplete` 失败释放，钱不变量不破）+ water 后 `POST /internal/forge/:id/acceptance` 校验 7 项落 `acceptance_state∈pending|accepted|failed`（failed=人工介入面，L3 降级交付不回滚）。新端点：acceptance / `GET /internal/materials/search` / `POST+GET /internal/ops/materials`。质量门：build/vet/test 全绿、migrate dryrun 过、镜像重建、e2e_smoke 扩 9.4b/9.4c（flag 齐全+验收 accepted+种子矿可检）PASSED。**演进 TBD（TBD-C）**：~~FTS 关键词检索中文分词受限（simple config），pgvector/embedding 升级路径已登记 spec~~ → **混合检索已落地（2026-06-12，站主拍板「数万条规模的混合检索」，设计 `forge_order_loop_spec` §9）**：pgvector/pgvector:pg17 + forge-0005（`embedding vector(1024)` + HNSW + 切块 parent_id/chunk_idx）+ TEI(cpu-1.2) 跑 BGE-M3 + Go embedclient（超时重试/fake）+ 检索端点升级（category/ip_grade 预过滤 → FTS top-50 + 向量 top-50 → RRF 融合）+ 入料 embedding 钩子（内容 hash 幂等）+ confirm 精排（selected_materials 结构化清单，fire/earth 只注入被选矿）；embedding 不可用全链优雅降级纯 FTS（WARN，不阻塞锻造）。**TBD-C 残留收窄为**：中文 FTS 仍 simple config（zhparser/jieba 需自编扩展镜像，向量通道已补语义短板，登记不升）；存量矿 embedding 回填靠重入料触发（hash 幂等保证安全），未做批量回填工具；验收失败处置已裁决（✅站主拍板 2026-06-12）：**v0.2 维持人工介入**（ops 面 + `forge_acceptance_total{verdict}` 指标即现状，验收 failed 应极罕见，先观察真实发生率再决定是否自动化重锻——自动重锻语义保留为 v0.3 候选）；真实 LLM confirm/flag 质量归 TBD-B。
- [x] §7.9 · **后端管理系统（站主指令「缺少一个后端管理系统，如llm池的配置，用户反馈，以及其他重要指标观察」）——已落地（2026-06-12）**：设计正本 `eng_spec/admin_console_spec.md`。新 `admin` 服务（`backend/cmd/admin` + `internal/admin`，`:8087`，独立 `admin_db`——init.sh 增至 7 库，**存量卷需手工建库**；不接 NATS/outbox）。三块能力：① 用户反馈链路——gateway 新路由 `POST /v1/feedback`（JWT + 可选 Idempotency-Key）落库，admin 面游标分页列表/筛选/`new→triaged→resolved`（+重开）流转 + 审计日志；② LLM 池观察——**对接 §7.7 落地形态（env 静态池 + 自动冷却恢复），不重造池**：`GET /admin/llm/keys` 只展示掩码（idx/sha256 前 8 hex/尾 4 位，明文绝不出响应/日志，单测钉死）+ Prometheus relay 系列每 key 健康/用量；③ 指标总览——`GET /admin/overview` 固定 17 查询目录拉 Prometheus HTTP API（服务存活/HTTP 错误率与 p99/注册-下单-支付漏斗/forge 吞吐-token-成本/事件积压/relay per-key），逐项降级恒 200；Grafana 入 compose（`127.0.0.1:3001` 回环 + SSH 隧道，provisioning JSON 入仓 `deploy/observability/grafana/`）。鉴权：`/admin/**` 用独立 `ADMIN_TOKEN`（`X-Admin-Token`，与 INTERNAL_TOKEN 隔离，承 S3 单用户无 RBAC 裁决）；Caddy/gateway 均不路由 `/admin/**`，用户 JWT 不可达（单测 + smoke 403 断言）。质量门：build/vet/test 全绿、admin+gateway 镜像重建、e2e_smoke 扩 admin 链（healthz→提交→403→列表→流转→llm/keys→overview）PASSED。**演进预留**：运行时 key 增删/启停不在 v0.2（池在 forge-worker 进程内 env 驱动，改 key=改 .env+重启 worker）——若升级，落点=forge-worker 暴露 `/internal/llm/keys` 管理端点 + admin 代理；反馈无独立配额（仅 gateway 全局限流）；Grafana 盘为基础总览，未做 A1-A30 告警面板对齐。
- [x] §7.4 · ~~web/ 前端尚未建仓~~ 已建仓并过 R1/R1.5 验收（见 `docs/frontend/ACCEPTANCE.md`）；Caddyfile `web:3000` 上游对应 `web/` Next.js。
- [x] §7.10 · **staging 预发布环境 + 金线验证闸（✅R2-5，2026-06-12）**：设计正本 `ops_and_deploy.md` §8（发布流程 4→5 步，staging 金线闸前插）。落地件：`deploy/compose.staging.yml`（同 compose + project 隔离，端口 8080/8443/3002）+ `alertmanager.staging.yml`（**消息通道=Discord webhook**，生产 Telegram 路由不动）+ `scripts/staging_goldline.sh`（GL-1 充值半自动真单 / GL-2 首免真 DeepSeek / GL-3 付费扣费 / GL-4 签名 URL 公网视角探针 / GL-5 隔离抽查；结果推 Discord，非 0 退出即闸断）+ config_reference §16 `.env.staging` 差异键。**注意**：~~GL-4 在 §7.5 修复前必红~~（§7.5 已修复 2026-06-12，staging 配好 `STORAGE_HOST`/`MINIO_PUBLIC_ENDPOINT` 后 GL-4 应转绿，差异键见 config_reference §16）；首跑前需制备 staging-only 低价测试商品（¥0.01，GL-1 微信真单用）。
- [ ] §7.11 · **生产 LLM 池配置（站主 2026-06-12「后续考虑生产环境的池配置」）**：首验用单 key；上线前按 payment_integration_spec §3.4/X12 配 **≥2 把异源（不同账号）key**（同账号多 key 仅故障转移不扩容）+ 确认各 key 账号配额/余额告警（A31/A32 已接线）+ 生产 `.env` 落 `DEEPSEEK_KEYS` 逗号池。容量基线见 §7.7（8 slots = 2 key×4 inflight 满载）。
- [ ] §7.12 · **nail 质量三臂盲评实验结论与后续（站主 2026-06-12「核心比对…使用子agent执行相同任务，采用不同nail，另外一个子agent盲打，看效果」——实验已执行，留档 `docs/experiments/2026-06-12_nail_quality_three_arm/`）**：量化指标盘点 = 两侧无可对齐的 nail 本体数值指标（NailForge shadow_score 全仓 516 处恒 0 未回填）→ 实验法。结果（50 分制盲评）：**warehouse 46 > 盲打 45 > windborne 首锻 nail 35**——warehouse 增益 +1 在噪声内；windborne nail 对盲打为 **-10 负增益**（且任务-钉同源占优条件下）。定责在 prompt 契约层非接线层（接线 E2E + $0.023/锻已另证）：① nail 验收判据把"全量求和"固化为口径错误；② Ω3/Ω8/Ω5 理论协议泄入人类交付物正文（约 1/4 篇幅被裁判判噪音）；③ scope 排除项过窄锁死深度低于模型无 nail 基线。**后续开口**：(a) fire 契约加「受众分层」段（agent 协议层与人类交付物模板层分离，信封做随附元数据）；(b) earth 从审形扩到审效（领域方法正确性维度 / 无理论预载下游试用 dry-run 轮）；(c) wind 强制领域口径问询（时间边界/计量口径/受众）；(d) 扩样 ≥5 任务×3 领域×3 裁判再下统计结论（n=1 仅方向性）。五条改进细节见实验 UNBLIND §5。
  - **R2 追加（2026-06-12，PPT 领域，留档 `docs/experiments/2026-06-12_nail_quality_three_arm_r2/`）**：① agent 臂参考结果（站主改裁手动评测后降级为参考件）：盲打 47 > NailForge 新理论 ppt_agent_v5（Q3）44 > windborne 38——Ω3 envelope 元数据泄入客户交付物的缺陷在 R2 **复现**（上条开口 (a) 证据 +1）；trace 合规核对证明两 nail 臂均忠实执行，差距归因 nail 质量本身；新理论 B 仍胜 A，排除 R1 理论代差混杂。② **意图偏航案例（开口 (c) 证据 +1，外延扩大）**：第一次锻 PPT nail 时 intent 未写明交付形态，锻成 deck *planner*（大纲蓝图）而非站主要的**成品生产器**（自包含 HTML deck）——wind 澄清阶段无「交付形态问询」（plan vs 成品），与 (c) 的"口径问询"缺陷同源：wind 需要一张强制澄清清单（时间边界/计量口径/受众/**交付形态**）。重锻（forge `9731b889`，intent 明确写"finished, presentation-ready … single self-contained HTML file"）后 nail 正确产出 HTML 成品规格，但 earth 三驳 fire（4 次尝试），成本 $0.0862 ≈ 单过审锻的 3.7 倍——多轮重锻成本放大也是 (b) 审效改进的间接证据。
  - **earth 审形假阴性实证 + 硬校验兜底（2026-06-12，站主审阅 v3 nail 发现）**：转换器范式 v3 锻件（forge `84ffa497`）图例表缺 `Ω3`/`Π1` 条目，正文/信封三处使用且一处写"参见上游契约"（契约明令禁止的外部引用）——earth 真实 LLM 审计三轮均未抓到（审形漏检假阴性案例；事后用确定性 lint 复检还揪出 A1/A9 同样未覆盖）。**兜底已落地**：forgeworker 流水线在 fire 产物后、earth 审计前加确定性符号覆盖 lint（`symbollint.go`：提取 `Ω\d+/Π\d+/A\d+/M\d+/X\d+` 与孤立排版的生/構/判/変/保 记号，逐一核对图例段覆盖；版本串 S0.1-E0-… 豁免），未覆盖→消耗一次重锻轮、critique 注明缺哪些符号回喂 fire，不花 earth token；fire/earth prompt 双保险同步钉死"图例须覆盖含信封行的全部符号、禁外部引用"。单测 8 项全绿（缺符号驳回/全覆盖放行/图例缺失驳回/版本串豁免/流水线重锻语义等）。v3 交付件已锻后人工修复并注记。启示：审形类判据凡可确定性化的都不应依赖 LLM 自觉——后续可沿此模式扩展（如六段结构存在性、Provenance 段 material id 实存核验）。
  - **✅ 五条改进已落地（2026-06-12，随 §7.13 转换器范式重构一并落 prompt 契约层，设计正本 forge_order_loop_spec §8.2）**：(a) 受众分层 → fire 契约 Audience layering 段（协议字段=元数据节，人类交付物模板禁协议词，锚 Ω9/Ω3）+ earth 加受众错层 fail 维度；(b) 审效 → earth 加 Effectiveness audit（判据验任务结果而非实现便利、领域方法与注入原料矛盾即 fail，锚 Ω1）；(c) 口径问询+交付形态问询 → wind 强制澄清清单（交付形态 plan vs 成品/受众/时间边界/计量口径——v0.2 无交互通道降级为显式假设登记，锚 Ω6/Ω8/Ω9）；(d′ 判据对齐目标) → fire 契约 Acceptance Criteria 条款（验声明口径下的任务结果，例「正确期间过滤」而非「输入求和」）；(e′ scope 慎排除) → fire 契约 Intent & Scope 条款（只排能力边界外项且带 rationale）。单测钉契约词（TestPipelineTransformerContractPins）。残留开口：(d) 扩样 ≥5 任务×3 领域×3 裁判仍未执行（n=1/n=2 仅方向性）。
  - **✅ R2 diff 报告改进项落地（2026-06-12 深夜，随 §7.14 质源供给闭环一并落地）**：补矿 A-1～A-4 全落——A-1 文案语感正面判则（`copy_voice_positive_paradigm.md` 自写，含中英空话扩展清单）、A-2 设计方向锚点库（`design_direction_anchors.md` 自写，公域流派+数字参数锚）、A-3 图示构造判则（`chart_diagram_construction.md` 自写，判定表+零依赖 HTML 构造工艺）、A-4 修订 `eae74168` 字体误绑（rev 2：零外部请求工程约束 ≠ 系统栈唯一美学，允许精选本地/内嵌子集字体），正本入仓 `docs/ops/materials_import_manifest.{md,yaml}` selfwritten 组（commercial）；A-5 站主已拍板（见 §7.14 A 项）。契约 B-1～B-4 全落 `pipeline.go`：B-1 fire 表现工艺豁免（禁无源数据，不禁图示构造）、B-2 fireNailContract 扩 Style & Voice 段位（无语感矿显式降级声明）、B-3 wind 料单人读交付物强制追加视觉/语感/图示三类质源行、B-4 earth 审美/反 slop fail 维度（slop 词表确定性化部分评估后维持 earth LLM 审计——空话判定语境相关，硬正则误伤率高，不入 symbollint）。：站主手动运行 v3 转换器 nail（forge `84ffa497`）vs 无 nail 盲打，同一 PPT 任务——v3 产出 `windborne_nail_forge_deck_v2.html`，盲打产出 pptx，站主结论「整体感觉效果好很多」（v3 明显优于盲打）。nail 增益从两轮 agent 盲评的负增益（-10/-9，v1 planner nail）翻为人工评测正增益；归因与改进方向一致：原料场质源注入 + 受众分层 + 交付形态对齐。n=1 单评审，方向性证据，扩样开口 (d) 仍保留。
- [x] §7.13 · **转换器范式重构（站主 2026-06-12 裁决「锻造 是引用原料库，然后 转换，重新看逻辑，deepseek只是转换器」+「这里的逻辑 要和操作手册一致，llm可以自动判断执行的路由」）——已落地（2026-06-12），设计正本 forge_order_loop_spec §8（含手册锚定表）**：锻造本质 = 原料库检索矿石 → LLM 按手册规则转换成 nail；DeepSeek 不是内容作者。职责三分：**手册是路由规则书，LLM 是路由器，Go 只是执行器**——业务分支（原料充分度/推演路径/蒸馏重组）由 LLM 在节点内按 Tier0 手册自judge 输出结构化路由结论（`plan_verdict{confirmed, materials_sufficient, missing_materials}` / `audit_verdict`），Go 只消费结论做硬流转。落地件：① wind spec 强制「所需原料类型清单 [yard]/[intent] + 交付形态/口径假设登记 + material_query 检索词行」（锚 v0_4 §4 Step 2 / Ω6/Ω8/Ω9）；② materials 检索结果带 material_id+category+正文（6k cap）结构化注入 confirm/fire/earth 三节点，检索三级召回（AND→OR-token→ILIKE）；③ confirm 兼任溯料台：按手册三路线闭集（注入原料/intent 自带/纯通用方法五步推演）判原料充分度，缺料 → fail_release(`insufficient_materials`) 扣 0 + 缺料清单上报提示补矿（fail_reason 闭集 R3 受控扩 1）；④ fire 转换器契约：领域内容仅准源自注入原料+intent 的选矿四步蒸馏重组（分拣/筛选/碾碎/熔炼，锚 BLUEPRINT），自有常识只准做组织结构与表达，Provenance 元数据节逐段标 `[source: material <id>|user intent|structural]`；⑤ earth 审计加溯源维度（领域断言追溯不到出处闭集 = 凭空矿 → fail，earth 输入带同份原料块）；⑥ 原料库治理：materials 表 +`category`（质源/领域参考/通用闭集）+`ip_grade`（commercial/internal_only 闭集，锻造检索面恒过滤 commercial），自写质源种子 4 条（forge-0004 迁移，零 warehouse 拷贝）；⑦ §7.12 五条实验改进同批落入对应节点契约。质量门：build/vet/test 全绿（缺料驳回/契约词/溯源注入/IP 分级过滤单测），镜像重建 + e2e_smoke PASSED。**遗留 TBD**：~~质源策展规模化（4 条种子仅演示形态，真矿入库走 ops 端点由站主侧投喂）~~ → **已落地（2026-06-12 站主指令「把 nailforge 的原料库迁移」）**：NailForge 原料库整体迁入——SkillsMP 主矿 46,969 条（domain_reference/commercial）+ 质源 3 条（theory 1 条 commercial、warehouse 2 条 internal_only，warehouse 默认不放开），manifest 正本 `docs/ops/materials_import_manifest.{md,yaml}` 供站主复核改判（SkillsMP 外源 license 未逐条核验为待复核项）；入料链 = `scripts/materials_sync.sh` + `backend/cmd/materials-import`（幂等 upsert/dry-run/NUL 清洗），原料正文不入 git 不入镜像（`data/` gitignored）；compose.test 实测 count 核对 + 检索抽查通过后清栈，生产形态见 ops_and_deploy §4.2b；真实 LLM 下路由判别质量（confirm 充分度判定/earth 溯源抽查的真验）归 TBD-B；溯料台仍是合并进 confirm 的受控偏差（手册中为独立工台）。
- [x] §7.14 · **质源供给闭环 + IP 放开（站主 2026-06-12 裁决「不局限ppt，就是如何面对不同的意图，能补充对应的源质」）——已落地（2026-06-12 深夜），设计正本 forge_order_loop_spec §10**：任意领域意图 → 发现质源缺口 → 补矿的通用闭环，四环：① **缺口发现**——confirm 即便放行也输出 `material_gaps[]`（LLM 路由器按手册判本域缺哪类质源限制质量），insufficient_materials 驳回的 missing_materials 同步折入；worker fire-and-forget 上报 `POST /internal/forge/:id/material-gaps`，上报失败不阻断锻造。② **补矿工单**——forge-0006 迁移新表 `material_requests`（domain/gap_key/status open→fulfilled/dismissed），同域同类缺口部分唯一索引合并 `seen_count++`（出现越多优先级越高）；ops 端点 `GET /internal/ops/material-requests` + admin 只读代理 `GET /admin/material-requests`（A8，运营观测哪些领域缺矿最严重）。③ **质源蒸馏**——转换器范式自举：forge-worker 新轻管线 `POST /internal/distill`（复用 LLM client/key pool/Tier0，无计费语义），输入=同域 domain_reference 矿检索 top-N + 缺口描述，输出=判则形态 quality_source 矿，带 `distilled_from` 源矿 id 溯源 + `origin=machine_distilled` + `review_status=pending_review`；检索不到源矿 → 422 拒蒸（不凭空生产）。④ **复核闸**——materials 表 +`review_status`（approved/pending_review/rejected 闭集）+`origin`（human/machine_distilled）列，锻造检索面恒过滤 `review_status='approved'`（与 ip_grade 双闸），站主 `POST /internal/ops/materials/:id/review` 复核通过才进商品检索面；子 chunk 同步承继。**A 项 IP 放开同批执行**：`design_philosophy_lib` 整条改 commercial；`fengyin_design_lib` 原条维持 internal_only、通用方法论节抽出自写新矿 `fengyin_design_methodology.md`（commercial，品牌私有美学/品牌名锚点不抽），manifest 双文件登记裁决。质量门：build/vet/test 全绿、forge-0006 迁移 dryrun 可逆、e2e_smoke 扩 9.4d（缺口上报→工单聚合 seen_count=2→admin 代理可见→蒸馏落 pending_review→复核前检索不可见→approve 后可检→工单 fulfilled）PASSED。**待站主复核**：蒸馏矿按 pending_review 落库后逐条人审（首批 PPT 域蒸馏矿见任务报告）；**演进 TBD**：工单驱动的批量蒸馏调度（当前手动逐单触发）、distill 的 token 用量未入计费面（内部运营成本，量大再核算）。
- [x] §7.5 · ~~🔴 签名下载 URL 公网不可达~~（R2 联调发现 2026-06-11，**已修复 2026-06-12**）：presign 曾以 `MINIO_ENDPOINT`（compose 内网 DNS）为 host，浏览器不可达。
  **设计裁定（方案 1 双端点 + Caddy storage 子域）**：SigV4 签名覆盖 host+path+query，只能在签名时就用浏览器可达 host → objectstore 增 `MINIO_PUBLIC_ENDPOINT` 专供 presign（空值回退内网端点，dev/test 零破坏），内部 put/get/head 恒走 `MINIO_ENDPOINT`。公网入口取**子域**（`STORAGE_HOST` Caddy 站点反代 minio:9000）而非主站路径前缀：minio-go 不支持 base-path（签名 path 固定 `/<bucket>/<key>`），子域反代 Host/path/query 三者原样透传签名天然有效，且不触碰主站 `/v1|/me|/webhooks` 白名单。
  **落地**：`objectstore.NewMinIO` 双 client（公网 signer 固定 region=us-east-1 免向公网端点发 GetBucketLocation；带 path 端点启动即拒）；entitlement/nailforge/forge-worker 三调用点接线；Caddyfile storage 站点 + minio 入 edge 网 + front-proxy env 注入 `PUBLIC_HOST`/`STORAGE_HOST`；config_reference §1/§4/§16、.env.example、ops_and_deploy §1.1/§1.2 同步。单测钉双端点契约（公网 host 签名 / 内部端点不变 / 回退 / fake 不回归）；e2e_smoke 增 9.5b 断言签名 URL host=`MINIO_PUBLIC_ENDPOINT` → PASSED。**生产部署前置**：站主需配 `STORAGE_HOST` DNS 记录 + `.env` 落 `STORAGE_HOST`/`MINIO_PUBLIC_ENDPOINT` 两键（§7.10 GL-4 探针应转绿）。
- [x] §7.6 · **账号标识收紧 + 邮箱自助找回**（✅站主裁决 R2-2/R2-3，2026-06-11；设计正本 SECURITY_DESIGN S11，文档五处已回写：api_spec §1.1 / INTERACTION §0.1+§1.1+§1.6 / UX §3.2+§3.12 / config_reference §6 / .env.example）。**已实现（2026-06-12 凌晨）**：
  - 后端：`Register` 形校验（`auth_service.go` emailUIDPattern/phoneUIDPattern，钱包标识豁免）；`POST /v1/auth/password/forgot`（恒 200 防枚举，复用 one_time_tokens purpose=password_reset，发信失败仅 ERROR 日志 + `account_reset_mail_failures_total`）；SMTP mailer（`app/mailer.go`：SMTPMailer/LogMailer(dev)/disabledMailer 兜底；config prod 必填 SMTP_HOST/USER/PASS）；gateway `isLoginFamily` 纳入 forgot。单测覆盖（含防枚举同形 + 邮寄失败仍 200）。
  - 前端：`schemas.ts` providerUid 改邮箱/手机 union + forgotSchema；`/reset` 两步卡（发码 + 60s 冷却 + 自动聚焦兑换段）；登录/注册 label「邮箱 / 手机号」；MSW forgot handler + 注册形校验（taken 哨兵改 `taken@example.com`）；54 测试全绿。
  - 手机号账号找回 = 联系站主（operator `reset-credential` 兜底）；短信通道 P1。**部署注意**：prod `.env` 需补 SMTP 五键后 account 才能启动。

---

*维护人: 站主。每完成一批回写，更新 §1–§3、§6–§7 复选框并在行尾注记落点；本文不承载设计内容，只承载状态。*
