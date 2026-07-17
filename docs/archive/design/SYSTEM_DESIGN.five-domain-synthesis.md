# windborne 系统设计（五域注意力合成稿）

> **归档状态**：多轮设计合成中间稿。部分 Python/LangGraph/checkpointer 叙述已被 Go 无状态 worker 实现取代，不作为当前运行事实源。
>
> 本文是用「风火土水空」五注意力域、8 轮逐层产出的 40 个 agent 设计累积的**合成稿**：去重、连贯、引用既有 L1/L2/L3 文档而非重画。中文讨论、英文 code/spec。诚实区分「已设计」与「待用户拍板」。
> 单一事实源仍是各服务 L3 文档 + context_map + FORGE_RUNTIME；本文只承载「五域注意力如何组织整个 SaaS」的合成视角 + 跨域接缝 + 开放决策清单。

---

## ① 一句话系统观：五域注意力如何组织整个 SaaS

windborne 是一个**精益单用户站**（ARCHITECTURE §0，非企业级 SaaS），核心是「客户用自然语言意图 → DeepSeek 驱动的五域 LangGraph 锻造 → 交付 AI 编程工具产物，¥5/锻、首锻免费、¥5000 成套包另售」。**五域注意力**不是五个微服务，而是**一次锻造在 LangGraph 单 thread（`thread_id=forge_id`）内顺序流过的五个认知阶段**，每个阶段对应一个系统设计关注面：

- **风（wind）= 接入与意图域**：把自然语言 `intent_brief` 收敛为结构化 `forge_spec`，全程在 `reserve` 之前**零计费**。承载身份贯穿、澄清往返、受理背压、LLM 出口。
- **火（fire）= 计费与执行金线域**：充值→锻造→交付的端到端金线、计费三触点（reserve/commit/release）、work-queue 投递与崩溃恢复、跨域 wire 契约。
- **土（earth）= 一致性持久化刻录域**：`engrave` 节点的「先 commit 后落 skills」事务、`at_most_one_charge` 守卫、危险窗口补偿、恢复真相源排序。
- **水（water）= 交付物装配与下载域**：deliverable bundle（nail+doc+manifest）装配、buyer/owner 双路下载、签名 URL、降级与 backfill。
- **空（void）= 反哺与可观测域**：per-account 记忆旁路写入、隔代画像反哺 wind、worker 可观测、数据保护。

**贯穿全域的承重轴**：`forge_id = session_id = thread_id`（三位一体）串起一次锻造的状态/计费/trace；`account_id`（uuid_v7）从 `jwt.sub → X-Account-Id → enqueue → ForgeState → reserve/uk_` 五处同值不变形；计费分界线在 `reserve` 节点（之前零计费零补偿，之后两阶段补偿）。当前商业成本基线：DeepSeek 单次执行成本 **¥0.5/次**，售价 **¥5/次**。

**部署拓扑**：控制面（Go nailforge svc，无状态多副本）+ 执行面（Python forge-worker，无状态可横扩，thread_id 隔离 + checkpointer 持状态）+ 两库（forge_db 领域真相 / forge_worker_db checkpointer 进度）+ NATS JetStream（forge.jobs WorkQueue + DLQ）+ 记忆系统（单实例多分区）。所有易封接入点（DeepSeek key / 收款码 / 域名 / 出口）可热切配置，核心数据层（account_db / forge_db / 冷钱包）经冷备份可整体迁移。

---

## ② 五域完成的系统设计

### 风域（wind）— 接入与意图

**完成度**：接入到首锻的 happy-path、拒绝栈、恢复、规模、安全、可观测六维全部钉死且内部自洽；唯余 6 处真 open（JWT 算法/产品深度/policy 初值等）待拍板。

**1. 权威主链（8 段 happy-path，引用既有契约，新增的只是接缝连线）**
```
①进站 web→gateway POST /v1/auth/{register|login/*}(public 透传 account) → account 颁 {jwt,refresh,account_id}
②后续请求带 bearer → gateway 校验 JWT → 注入 X-Account-Id=claims.sub(strip 客户端伪造头) → 下游信任
③web→gateway POST /v1/forge {intent_brief, materials_ref?}(jwt,限流第一道闸) → nailforge 写 forge_jobs(pending)+发 ForgeRequested+enqueue → 202 {forge_id,status:pending}
④worker LangGraph entry=wind, thread_id=forge_id, ForgeState.account_id 来自 enqueue 载荷
⑤wind pre-hook 载 void 用户记忆+Tier1 catalog+Tier0 → 多轮 interrupt() 澄清
⑥每轮澄清经控制面 SSE/poll 出给 web、答复经 POST /v1/forge/:id/clarify 注入 Command(resume=) → wind 收敛产 forge_spec{organ_nail_id,version,a1_inputs}
⑦wind post-hook 全过 → 让出 reserve 节点 → reserve 判 free_forge_quota>0? 首免:付费 → account reserve(_free)
⑧reserve ok → fire(进火=首次计费点；不变量 wind_free_before_fire)
```
本域终点 = `forge_spec` 落 ForgeState + reserve 成功进 fire；fire 之后属其它域。

**2. 对外契约钉死**
- **`/v1/forge` 入参 = 自然语言**：客户端只传 `{intent_brief, materials_ref?}`，**不传** organ_nail_id（catalog 是护城河、单用户站无 catalog 浏览，用户无从知道）。`forge_spec` 是 wind 节点的**运行时内部产物**，不是客户端输入。
- **澄清往返三端点 + SSE 进度通道**（补 gateway 路由表 + nailforge API 表整块缺口）：
  - `POST /v1/forge/:id/clarify` jwt+owner, body `{clarify_turn_id, answer}` → 200 | 409 ForgeSessionClosed | 409 ClarifyTurnStale | 410 Gone
  - `GET /v1/forge/:id/stream` jwt+owner SSE, event∈`{clarify,progress,escalation,done,failed}`, 每条带单调 `id:`, 支持 Last-Event-ID 补发
  - `POST /v1/forge/:id/abandon` jwt+owner, body `{}` → 200 `{status:rejected}`（幂等）
  - `GET /v1/forge/:id` 扩展 `pending_clarify?{turn_id,question,options?}`（SSE 失效时 poll fallback）
  - SSE 由 nailforge 控制面直接对外维持长连接，gateway 仅做 JWT 闸 + streaming 反代（不缓冲、透传 Last-Event-ID、原样透传下游 4xx）；gateway 不订阅 NATS，SSE 源是控制面非总线。
- **JWT claims 最小形**：`{sub:account_id(uuid_v7), iat, exp, iss:"account", aud:"windborne-gw", jti, ver:1}`，**不含 provider/role**（单用户站无 RBAC，provider 仅登录时用）。三 provider（密码/钱包签名/微信）校验通过后统一调 `issueTokens(account_id)` 产同形 JWT。
- **首锻免费主链**：register 同 tx 建空 Wallet（`free_forge_quota DEFAULT 1`, balance=0）→ 直接 POST /v1/forge（无需充值）→ reserve 节点查 `free_forge_quota>0` 走 `reserve_free`（不动 balance）→ 成功 `commit_free`（quota−=1，不写 credit_ledger）/失败 `release_free`（quota 不变）。首免仍受 token 闸约束（防薅算力）。

**3. 拒绝栈 D0–D5（六层单一归位法，每层唯一 owner/HTTP 码族/计费态，禁双重拒绝）**
- **D0 网络/限流**（gateway）：429+Retry-After / 413 / 400
- **D1 身份层**（gateway+account）：JWT 失败→401；伪造 X-Account-Id→strip；suspended→403。三 provider 失败统一不泄露账号存在性（防枚举）；可重试（ProviderUnavailable 503/429）与不可重试（AuthFailed/Conflict）码族可区分
- **D2 受理层**（nailforge 控制面）：intent_brief 非法→400 子码（ORGAN_NAIL_UNKNOWN/INTENT_REQUIRED/INTENT_TOO_LONG/UPLOAD_NOT_SUPPORTED）；token 预估闸超限→422 ErrTokenBudgetExceeded（永不进 forging）；prompt-injection 防线归 wind 域护城河（受理层只管形态合法）
- **D3 澄清层**（wind 节点内）：infeasible/out_of_scope/不收敛/价值判断→escalate 或 END，billing 全 false，映射 ForgeJob→rejected。escalation{reason,options} 经 SSE 推给用户渲染为「需你定夺」选项卡（必含 abandon）
- **D4 预留层**（reserve 节点）：余额不足→ErrInsufficient(402)；首免耗尽→ErrNoFreeQuota；首免竞态→自动降级付费；reserve RPC 失败→有界重试，绝不在未确认成功时进火
- **D5 澄清往返通道层**：8 个会话态异常（非 owner→403 ForgeNotOwned、非 interrupt 态注入→409、stale seq→409、答复非法→400、SSE 断线 Last-Event-ID 续传、404、abandon 语义分流、超时→410 Gone）

**4. 恢复（R0 总纲：reserve 之前=零补偿恢复区，之后=两阶段补偿区）**
- 候选不变量 `no_compensation_before_reserve`（与 `wind_free_before_fire` 互为表里）
- work-queue 重投幂等（thread_id=forge_id，重投不新建第二个 LangGraph 运行）
- clarify 注入幂等（`(forge_id, clarify_turn_id)` 去重，弱网重试不污染 add_messages）
- SSE 断线重连（Last-Event-ID 只补发该 id 之后事件，不重放已答轮）
- wind 段崩溃续跑（interrupt 挂起态随 checkpoint 持久化，graph.get_state 恢复到等待第 N 轮的精确点，零补偿）
- late-resume-after-abandon 守卫（迟到答复命中已 END 会话→409 ForgeSessionClosed，绝不复活）
- LLM 瞬态故障有界重试 → 超阈 escalate(llm_unavailable)，不计费不计 reforge

**5. 规模（三轴，目标 100+ 注册、峰值 ~30-50 并发活跃会话）**
- 轴①进站=stateless gateway 水平扩；轴②澄清会话=worker 内存槽（interrupt 后 detach 释放槽，挂起不占槽）；轴③DeepSeek=全局 RPM/TPM 配额（最先打满的瓶颈）（✅事实更正 X12: 上游无 RPM/TPM，实为账号级并发限制，见 payment_integration_spec §3.4）
- 受理双维限流 + 活跃会话配额（TooManyActiveSessions 429）+ work-queue 深度背压（ForgeQueueSaturated 503）
- **DeepSeek 多 key relay**（wind/fire/earth 共享出口）：key 池 + 配额感知调度（least-loaded）（✅事实更正 X12: 账号级并发限制，同账号多 key 不扩容，见 payment_integration_spec §3.4）+ 退避区分（429 换 key / 5xx 同 key退避 / parse_fail L0）+ 全池耗尽→escalate(llm_unavailable)
- 缓存分层：Tier0 蒸馏串进程内常驻 + DeepSeek prompt-cache（护毛利核心）；Tier1 catalog 进程内 TTL 5min；JWT/会话态禁缓存

**6. 安全（4 类存活轴，正交于拒绝栈）**
- T1 上游 LLM 被封：多 key relay 可热切不重启；T2 收款通道被封：首锻免费让 funnel 不依赖任一通道 + 通道是可热切 Provider 插件；T3 去匿名：`no_identity_in_llm_prompt`（account_id/provider_uid 绝不进 wind→DeepSeek prompt）；T4 凭据泄露：分级隔离（gateway 只持 JWT 验签密钥，EdDSA(Ed25519) ✅已裁决 SECURITY_DESIGN S1），`secret_never_persisted_or_logged`

**新增/钉死出口码**（并入 context_map §6 闭集，owner=nailforge，均 forge_db 域内不碰钱包族）：ForgeSessionClosed(409)、ClarifyTurnStale(409)、TooManyActiveSessions(429)、ForgeQueueSaturated(503)。

---

### 火域（fire）— 计费与执行金线

**完成度**：两条金线（充值/交易）+ 产品定义 4 项 DEC + wire 契约 XD-1..10 + 恢复矩阵 REC-1..8 + 规模 SCALE + opsec + ops 全部钉死；唯余 DEC-1..4 产品拍板确认、F-01（首免 L2 回写）依赖、earth 模型选型/理论蒸馏形态两大 PoC TBD。

**1. GT-1 金线（充值→锻造→交付，单线权威叙事，引用而非重复）**
```
充值: commerce.PlaceOrder→payment.CreateIntent→微信/USDT settle→OrderFulfilled{kind=credits}→account.WalletCredited
锻造: nailforge.POST /v1/forge→token闸→reserve/首免→forge-worker 五域 StateGraph→commit→SkillForged
交付: owner 经 /me/skills/:id/download 取回
```
correlation/幂等键传递链：`order_no`（充值幂等锚）→ 钱包余额 → `forge_id=session_id=thread_id`（锻造幂等锚）→ `reservation_id`（TTL link）→ `skill_id/artifact_ref`（==buyer asset_ref 同 blob）。「至多扣一次」三态恰一命中：首锻=commit_free / 付费=commit(扣500) / 失败=release(扣0)。

**2. TRADE-1 卖侧金线**：owner 锻出 Skill → publish → buyer 下单 ¥5000 nail_pack → 支付 → entitlement 授权 → buyer 下载。**owner-vs-buyer 双路独立硬线**：owner 取回查 `skills.account_id` 所有权（不查权益），buyer 下载查 entitlements 资产权（不查所有权），同一 blob 零额外存储，禁合并。

**3. 产品定义 4 项裁定（DEC-1..4，原文标「产品决策非技术决策」，本域基于已跑通 PoC 给写实拍板）**
- DEC-1：spec = `{organ_nail_id, version, a1_inputs:{intent_text, optional_fields}}`（与 wind 域 intent_brief 裁决闭合：对外 intent_brief，对内 wind 产 forge_spec）
- DEC-2：流水线深度 = family 的 organ_nail call_chain 数据驱动（几步就几步），token 闸守成本，不另砍轻量子流水线。成本隔离硬线：客户线只走 FORGE_MODEL(DeepSeek)，内部 Opus meta-forge 绝不经此路由
- DEC-3：成功唯一门槛 = 土 earth `audit_verdict.passed==true`（validate=earth 一致性审查，二者同一判据）
- DEC-4：同 forge_id 内火↔土重锻（≤3）不另计费；再炼=新 forge_id=新计费。不引入 parent_job_id

**4. wire 契约（XD-1..10，全部入/出 edge 收敛成单表）**
- work-queue `forge.jobs`：`{forge_id, account_id, intent_brief, materials_ref?, idempotency_key}`（**修正 FORGE_RUNTIME 旧载荷去 forge_spec**），Msg-Id=forge_id 去重
- phase 回吐 `POST /internal/forge/:id/phase`：`{phase∈6 phase, node∈9 节点, phase_seq, terminal, forge_state_summary, skill_payload?, fail_reason?}`，终态去重+乱序丢弃
- billing 回调 `POST /internal/forge/:id/billing` + `GET .../billing-state`（REC-3 回查而非盲重发），idempotency_key=`forge_id:action:attempt_group`
- 钱包同步 6 端点（reserve/commit/release + free 三端点，**正式选定 account 独立端点主方案**），ref_no=forge_id 幂等
- 事件命名规约：event type=PascalCase（SkillForged/ForgeCompleted/ForgeFailed/CreditsReleased），NATS subject=dotted（forge.skill.forged 等），显式映射（收口 F-07）

**5. 恢复矩阵（REC-1..8，崩溃发生在哪一跳→兜底者/幂等锚/终态）**
- work-queue=JetStream WorkQueue + durable pull + AckExplicit + AckWait=90s（心跳续 InProgress）+ MaxDeliver=5 + DLQ
- 崩溃续跑 resolve_or_resume(forge_id)：无 checkpoint→新建；有且未中断→续；interrupt 挂起→等 clarify
- reserve 前卡死=控制面 forge_jobs 看门狗（TTL sweep 盲区补全：stuck_pre_reserve/enqueue_lost 零计费）；reserve 后假死=account TTL sweep + ttl_link
- poison/checkpoint 损坏→DLQ + billing 回查补偿（reserved-not-committed→release 保护客户）
- settle-after-expire→payment mismatched(late_after_expire)→operator 人工

**6. 规模（SCALE-0..9，瓶颈=DeepSeek token 吞吐 + 并发 in-flight，非 QPS）**
- 并发单位=in-flight forge 数（分钟级 wall-clock，非秒级 QPS）；C_max ≈ min(worker 槽, DeepSeek 聚合配额)
- 受理背压闸（进 reserve 前免费层拒绝）+ MaxAckPending 天然背压 + worker 两级并发控制（锻造槽 + DeepSeek 全局信号量约束 parallel_block）
- worker 横扩共消同一 durable consumer（WorkQueue 无双跑），δ 尾数池是交易侧唯一不可横扩瓶颈
- 一张「瓶颈信号→扩什么」决策表：relay_sem_wait 高+429≈0→加 worker；+429 频发→加 key

**7. opsec + ops**：密钥三级托管（HOT env/WARM 热钱包小额/COLD 冷钱包离线 watch-only）、支付通道可用性池可热切、被冻/被封安全降级人工处置（绝不静默丢钱）、SLO 四象限（正确性/资金安全/不丢锻/毛利护栏，刻意不设延迟 SLO）、告警三级分级。

---

### 土域（earth）— 一致性持久化刻录

**完成度**：engrave 事务形状 + 幂等 + 崩溃覆盖矩阵 P1–P7 + 恢复真相源排序 + 跨域 wire + 规模 + opsec + ops 全部钉死；唯余 W1–W4 doc 回写（forge_commit_intents 表/queued_at 列/2 端点 schema/2 daemon）为 codegen 硬前置，及 commit↔skills 定序等若干 policy 拍板。

**1. 承重链（单一权威叙述）**
```
earth audit_verdict.passed=true → engrave 节点过四道前置闸(finalized_nail 完整性 → 持久化最小化/redact → artifact_ref 存在性/格式 → pre_commit 时效自检)
→ POST 控制面 /internal/forge/:id/billing{action:commit} → 控制面调 account commit/-free(终态守卫)
→ 收成功应答后控制面单个 forge_db 本地 tx: {forge_commit_intents(先行意图,可单独先提交) → skills 行 + forge_jobs.status=done + skill_id 回指 + INSERT outbox(ForgeCompleted,SkillForged)}
→ relay 投 NATS
```
本域只对「engrave 之后的持久化真相一致性」负责，单 forge wall-clock 不在本域 SLO。

**2. 定序硬钉「先 commit 后落 skills」**：commit 是不可逆终态扣费（唯一可能合法失败的一步：撞 ErrResNotHeld），放最前让「扣费前置守卫」先决定锻造是否成立。反序会制造「有产物无扣费」套利窗口，故否决。窗口处置：commit 成功后 forge_db 写崩溃→checkpoint L4 续跑重入 engrave，billing.committed 守卫跳过重复 commit，仅重放 forge_db 写（uq_skills_artifact 幂等兜底）。

**3. 三层幂等守卫**：计费层（billing.committed 镜像 + reservation 终态）+ skills 落库层（uq_skills_artifact UNIQUE no-op）+ 事件层（EventMeta.event_id 由 forge_id 派生）。artifact_ref 由 `forge_id + finalized_nail 内容哈希` 确定性派生（保重入幂等）。

**4. commit 应答 4 类终态处置矩阵**：①200 committed→落 skills ②ErrResNotHeld(被 TTL sweep 抢先)→维持 failed(ttl_release) 不落 skills ③ErrUnknownRes(契约违例)→维持 forging+page ④超时/5xx(不确定态)→有界重试（account 终态幂等保证不双扣），N 次不确定→维持 forging+page。

**5. 恢复真相源排序**：`account.reservation 终态 > forge_db.commit_intent + forge_jobs.status > skills 行 > forge_worker_db checkpoint`。任何续跑先读高位真相再修低位，绝不用低位覆盖高位。billing 镜像是最低位（崩溃后以 account 终态重建，不信任崩前 checkpoint）。

**6. 危险窗口补偿（commit 成功→skills 未落）**：`forge_commit_intents` 表（先行意图日志，commit 成功后先单独提交）+ reconcile-sweeper（周期 30s 扫 skills_landed=false AND age>grace，FOR UPDATE SKIP LOCKED 幂等补落）。崩溃点 P1–P7 各有确定恢复结果，扣费次数恒 ∈ {0,1}。

**7. 字段映射契约**：`finalized_nail.{name,version,manifest,artifact_ref}` → `skills.*`；`audit_verdict 摘要 + conformance(normal|best_effort)` → `skills.manifest.engrave_seal`（土盖章审计留痕）。best_effort 必须诚实标注（a9 禁伪硬闸），贯穿到 owner 读模型 + buyer 可见。

**8. 跨域 wire**：engrave 零出站决策权（只发 ForgeCompleted/SkillForged，**不触发 entitlement 授权**，buyer 权益只由 OrderFulfilled{kind=file} 驱动）；CreditsReleased{cause=ttl_sweep} 是唯一异步入边（只消费 ttl_sweep）。

**9. opsec + ops**：forge_db 四表（skills/forge_commit_intents/outbox/forge_jobs）冷备份+冷迁存活；engrave 落库前 redact 闸（skills.manifest/forge_jobs.spec 脱敏，资金信息禁入）；SLO（S1 扣费-落产物原子性 100% 硬目标、S2 危险窗口 P99<60s、S3 outbox P99<30s、S4 死态杀链 P99<90s）；告警目录（orphan_commit_intent/各 daemon last_sweep 静默死亡哨兵）。

---

### 水域（water）— 交付物装配与下载

**完成度**：deliverable bundle 归一 + buyer 7 态/owner 6 态下载判定 + 前端路由地图 + 崩溃恢复 + 规模 + opsec + ops 全部钉死；唯余 WC-2（water 节点去 download_url 回写）、202 SLO 目标值、缓存落点等拍板。

**1. deliverable bundle 归一**：buyer 下载 / owner 取回 / forge-runtime 装配三方共享同一 blob = `{nail + 用户文档(water 四要素) + manifest}`。`forge.artifact_ref == entitlement.asset_ref == 对象存储 key`，逻辑 key 不含 bucket/region/provider（可整体迁移）。engrave 阶段先 PutObject 裸 nail 占位（bundle_state=nail_only），water 出场以同一 key 覆写为 full/degraded（key 不变 → 已发签名 URL/权益无需变更）。**water 节点不签 URL**（WC-2 收敛：URL 由 entitlement/nailforge 在下载时惰性签，签 URL 必须与权益判定同地发生）。

**2. doc_status 贯通**：deliverable.doc_status∈{complete,pending} 提升为贯穿 buyer/owner 下载侧的一等字段，落 skills 行 + 事件 payload + /me/* 读模型。**水铁律：水失败/在途≠交易失败**——degraded（文档待补）下载到的是合格 nail bundle + 「说明文档补充中」chip，**下载从不因 doc 缺失而 403**。backfill 就地升级（key 不变原子覆写）→ DeliverableUpgraded 事件刷新 chip。

**3. buyer 下载 7 态判定**（固定优先级短路：鉴权→权益→物理可达）：400 ValidationError → 401 AuthFailed → 200 signed_url → 202 DownloadPending+Retry-After（grant 在途）→ 403 AssetNotEntitled → 410 AssetGone（权益 active 但 blob 没了）→ 503 ObjectStoreUnavailable。`download_no_existence_oracle`（无权益者结局不随 blob 真伪变化）。**owner 6 态**对称但不对：owner 用 404（自己资源存在性可知）而非 403，**owner 永不返 202**（artifact_ref 在 engrave 落定无 grant 在途）。

**4. 前端路由地图（Next.js，read model 即 BFF 契约，只对 gateway /me/* + /v1/* 说话）**：`/buy/[productId]`、`/orders/[orderNo]`（轮询 fulfilled 跳资产库）、`/library`（每项带 doc_status chip）、`/forge`（锻造工作台）、`/me`（dashboard 降级 degraded:[svc] 不阻塞）。`useAssetDownload(asset_ref)` 无状态可重入 hook，覆盖 7 态：200 触发下载 / 202 preparing 自动轮询（5min 封顶转 timeout）/ 410 stopped / 503 退避重试 / 过期静默重签。

**5. 崩溃恢复（WR-1..8）**：water 节点续跑入口幂等闸（deliverable 已终态→no-op）；blob-first event-via-outbox 两步崩溃补偿（blob 是事实源，事件可补发可重放）；backfill 失败恢复机（有界重试 N 次→degraded-terminal 不退费，毒丸→dead-letter）；升级与下载并发靠对象存储 put 原子覆写（manifest-as-commit-point，永不下到半包）。

**6. opsec**：签发凭证与热钱包私钥同级保护（最小权限只授 GetObject+HeadObject）；签名 URL 短窗 TTL+不绑 IP（加密客群友好，匿名不可关联）；交付出口多后端可迁移（被封=切备后端/换域名重签，绝不误报 410）；deliverable bundle IP 边界四道闸（装配不引用→存储隔离→出口扫描拒签 theory_formal/→缓存不绕断言）。

**7. ops**：SLO 三类（J1 下载可用性≥99.5% 只计 200/202、J2 grant 最终一致 P95 反向驱动 Retry-After、J3 完整性恒 0）；监控看板四区（交易健康硬/体验质量软/容量背压/完整性恒0）；失败分层 WL0–WL6（与火域 commit 前 L0–L5 正交，commit 后一切不退款）。

**新增事件**：DeliverableUpgraded(E26)、BackfillExhausted(E27) 补登 context_map §2.1；SkillForged payload expand 增 doc_status/bundle_state。

---

### 空域（void）— 反哺与可观测

**完成度**：反哺闭环 + 可观测落点 + 异常分诊台 + 恢复 + 规模 + 灰产安全 + ops 全部钉死；唯余「~50 条 VOID-* 设计零回写 docs」（已 grounded 核实）+ Vault 就绪/记忆系统 upsert 原子性/runtime ISO 强制时机等拍板。**关键诚实标注**：本域全部设计当前只活在 agent 记忆，未回写任何文档——回写矩阵已定（agent_void §11-§15 + FORGE_RUNTIME §11.7 + context_map 双用途补丁），但本轮是收敛规约不执行回写。

**1. 反哺闭环 happy-path（异步跨会话，不经 NATS）**：forge 抵达终态 → void 节点入场（admission=三终态边，不依赖控制面事件）→ DeepSeek 蒸馏 forge_memory_entry → ISO-1..5 fail-closed 断言 → `memory_store(partition=acct:<account_id>, domain=forge, dedup_key=forge_id)` → 发指标 → END；隔代下次 wind.pre-hook `memory_match` 读画像降澄清轮数。**void 是旁路无补偿节点**：失败一律 fail-open（唯 ISO/PII/跨账号关联 fail-closed 但仍不抛错不阻塞），零出站领域事件（不进 E1-E25、不写 outbox、不发 NATS）。

**2. 可观测落点（ObsPort 六边形端口，domain/graph 零 SDK import）**：worker 侧 OTel+structlog，`trace_id=forge_id` 派生，四层 span（forge→五域节点→action_nail→LLM调用）。w3c traceparent 跨 worker→控制面传播（但 void 是 trace 叶子，零出站 traceparent）。slog PII 红线：account_id 只发 hash，绝不发 transcript/prompt/content/记忆正文。

**3. 异常分诊台 + 唯一失败裁决树**（`void_fail_open_except_isolation` 不变量）：
```
admission(soft降级/hard拒写/poison吞) → 蒸馏闸(parse/schema/oversize/empty fail-open；PII越界 page) 
→ 隔离闸(ISO 不过 fail-closed+page；key账号不匹配 page) → 维护窗口(flag置位主动拒写终结丢弃) 
→ 写库(timeout 短重试1次；quota/auth fail-open) → 背压(信号量满直接跳过)
```
高优 page 仅三类：ISO 断言失败、PII 越界、跨账号关联/key 不匹配征兆，其余 ticket/看板。

**4. 恢复（REC-1..8）**：checkpointer 节点级原子续跑（整节点重跑，靠 upsert by forge_id 收敛单条）；超时三级预算硬截（不拖 worker 回收，本地部署 wall-clock 是首要成本）；无补偿硬禁令（不回滚/不退费/不发反向写）；并发重放靠记忆系统 dedup_key upsert 原子性（first-writer-wins 保画像稳定）；v1 锁定同步无队列（异步 v2 后置）。

**5. 规模（SCALE-1..8）**：DeepSeek 多 key relay 池（void 用 role=void 子集，与主链配额软隔离）；void 蒸馏并发闸 + 主链优先让路（背压=丢画像非排队）；per-account 密钥有界 LRU+TTL 缓存；记忆系统单实例不 sharding（v0.2）；指标基数治理（account_id 绝不作 metrics label）。

**6. 灰产安全（SEC-1..8）**：资金面零触碰（SEC-NO-FUND 闸）；记忆库查封韧性（异地+加密+可销毁三性冷备份 + panic-wipe 顺序）；可观测三层去关联（metrics 无 ID / trace 短保留 / 审计 audit_pseudonym=HMAC）；反哺画像反指纹（SEC-DEID 去主体品类抽象）；防封禁可迁移（记忆存量+Vault 整体迁移，密钥-存量解耦不破隔离）；匿名不可关联（SEC-NO-XACCT-INDEX 无跨账号召回通道）。

**7. ops（OPS-1..7）**：SLI 三类（隔离正确性硬=0/30d 唯一硬 page、反哺新鲜度 hit_rate≥80% 软、蒸馏成本软），不背可用性 SLO；看板四区只读 metrics 禁 join trace/审计；告警复用控制面 Alertmanager 不新建；watchdog 单实例（记忆容器存活看护，与 worker 副本数解耦）+ heartbeat（文件 mtime 派生，维护窗口 flag 置位时抑制告警）；冷流程 runbook（先置 flag→kill watchdog→down 容器→三性冷备份）；恢复演练四剧本（续跑/超时硬截/维护窗口/容器不可达）。

**精益不变量声明**（对齐 L1 防过度工程）：不新建存储/队列/告警系统/监控/运维进程/跨服务调用，不给 account 加职责，不给记忆系统加 OTel 依赖。

---

## ③ 跨域集成总览

### 事件 / 数据流

```
[充值轨] commerce → payment → (PaymentSettled) → commerce.markPaid → (OrderFulfilled{kind=credits}) → account.Credit → (WalletCredited)
         correlation=order_no 全跳；account.Credit 幂等 ref_no=order_no（非 forge_id）；credits 由 account 按折扣档算

[锻造轨] gateway → nailforge 控制面 → (forge.jobs work-queue) → forge-worker
         风(wind) → 火(reserve→fire) → 土(earth→engrave) → 水(water) → 空(void) → END
         correlation=forge_id 全跳；wallet reserve/commit/release 幂等 ref_no=forge_id；billing 回调幂等 idempotency_key=forge_id:action:attempt_group

[交付轨] engrave → (SkillForged/ForgeCompleted via outbox→NATS) → gateway 读模型
         buyer: OrderFulfilled{kind=file} → entitlement.grant → (AssetGranted) → GET /v1/assets/:asset_ref/download
         owner: GET /me/skills/:id/download（凭 skills.account_id）
         两路签同一 blob，禁合并；water backfill → (DeliverableUpgraded) → 读模型刷新 doc_status

[反哺轨] void → memory_store(per-account) →（异步跨会话，不经 NATS）→ wind.pre-hook memory_match
```

**共享 blob 键链**（四处同一字符串，零额外存储）：`skills.artifact_ref == entitlements.ref == nail_pack.asset_ref == 对象存储 blob key`。

**两条 correlation 键不同源**（有意分野，禁合并）：充值轨=order_no，锻造轨=forge_id。

**事件命名规约**：event type=PascalCase（payload + outbox.event_type 列），NATS subject=dotted（svc.aggregate.event），显式映射（消费者按 subject 订阅、按 event type 字段分发），收口 F-07 漂移。

### 授权链（account_id 五处同源）

```
gateway 验 JWT → 取 claims.sub → strip 客户端伪造头 → 注入 X-Account-Id=sub
→ nailforge 控制面信任下游 → work-queue enqueue {forge_id, account_id, ...}
→ ForgeState.account_id → wind/void/reserve 用此 account_id
→ reserve: account.reserve(account_id) ; void: lookup_account_key(account_id)→uk_<account>
```
不变量：`no_path_level_account_id`（路径里永不含 account_id，owner 靠 X-Account-Id 比对持表服务的行）、`header_trust_boundary`（X-Account-Id 只 gateway 注入）、`owner_vs_buyer_independent`（两路授权真相源物理隔离）。clarify/SSE/abandon 三路 owner predicate `forge_jobs.account_id==X-Account-Id` 判定在 nailforge 控制面（gateway 无 forge_db 不本地判 owner）。

### 计费分界线（贯穿全域的承重轴）

```
reserve 节点 ───────────────────────────────────────────
  之前（风域全程 + 澄清）: 零计费、零补偿恢复区 (no_compensation_before_reserve)
  reserve@reserve / commit@engrave(土) / release@fail_release : at_most_one_charge（每 forge_id 至多扣一次）
  之后: 两阶段补偿区（TTL sweep / ttl_link_kills_dead_forging / ErrResNotHeld 终态守卫）
```

### 承重不变量全集（跨域引用一致）

`wind_free_before_fire` · `at_most_one_charge` · `reserve_commit_release` · `ErrResNotHeld` · `ttl_link_kills_dead_forging` · `token_cost_gate` · `first_forge_free` · `single_session_single_forge` · `outbox` · `owner_vs_buyer_independent` · `private_theory_not_shipped` · `amount_as_key` · `no_silent_settle` · `asset_perpetual_never_revoked` · `no_path_level_account_id` · `header_trust_boundary` · `stateless`（gateway）

**候选新不变量**（待用户拍板提级）：`no_compensation_before_reserve`、`no_identity_in_llm_prompt`、`secret_never_persisted_or_logged`。

---

## ④ 开放决策清单（需用户拍板）

> 分三类：**[阻塞]** 不拍板/不回写则 codegen 缺件或语义矛盾；**[policy]** 以默认值落地的运营策略待确认；**[PoC]** 待工程验证，非用户拍板项（仅提请知悉）。

### A. 阻塞 codegen / 跨服务契约（必须先定）

1. ✅已裁决(EdDSA/Ed25519, SECURITY_DESIGN S1; refresh 子系统 S2) **[阻塞] JWT 验签算法 + 密钥分发**：对称 HS256 vs 非对称（account 私钥签/gateway 公钥验）。各域倾向非对称（泄露不可伪造、双公钥并存平滑轮换），需驱动 account 文档对齐。claims 字段集已定，仅签验机制待拍。
2. ✅已回写(2026-06-10, FORGE_DOMAIN_RESOLUTION R2/R6, FORGE_RUNTIME 已同步) **[阻塞] enqueue 载荷 + /v1/forge body 回写**：FORGE_RUNTIME §1.2/1.4/2.1 旧载荷去 forge_spec→intent_brief；nailforge §2 body `{spec}`→`{intent_brief, materials_ref?}`、specHash→briefHash。是否批准并入下批 doc-sync。
3. ✅已完成(2026-06-10 api_spec/migration_plan 回写 + ddd/design_doc_delta_v4 §1) **[阻塞] F-01 首免 L2 回写**：account_db 加 `wallets.free_forge_quota` + `reservations.kind` + reserve/commit/release-free 三端点 + ErrNoFreeQuota（唯一 P0 codegen 阻塞）。本域只触发，account 域回写。是否已完成 / 排期确认。
4. ✅已回写(R3/R8, migration_plan §6 + api_spec §5 + nailforge tech_design) **[阻塞] 土域 W1–W4 doc 回写**：`forge_commit_intents` 表、`forge_jobs.queued_at` 列、两 internal 端点 wire schema、reconcile-sweeper + queued 放行器两 daemon。全 expand-only / data_loss_risk=none。建议「先回写再 codegen」（保 doc 为主源）。
5. **[阻塞] 空域 VOID-* 回写**：~50 条设计零回写 docs（已核实）。至少先回写 FORGE_RUNTIME §11.7（MemorySystemPort 跨域接口锚）+ context_map 记忆双用途补丁（否则 codegen 以为记忆系统 v0.2 不部署 / 字段无权威源）。
6. **[阻塞] 跨域归算确认**：首免端点形态（已选 account 独立端点主方案，需 nailforge/account 共同锁定）；OrderFulfilled{kind=credits} 的 credits 由 account 按 floor(N×100/d) 算 commerce 只传 amount_rmb（F-11）；事件 PascalCase↔subject dotted 全站规约登记（F-07）。
7. **[阻塞] 记忆系统 upsert 原子性**：void 半写恢复/并发重放收敛完全外包给 `dedup_key=forge_id` 原子 upsert（INSERT..ON CONFLICT）。需确认记忆系统 MCP store 是否保证单 key 原子写 + 默认是 overwrite 还是 keep-first（影响 first-writer-wins 画像稳定性）。
8. ✅v0.2 落点=env 文件+异地加密备份(SECURITY_DESIGN S7), Vault P2 **[阻塞] Vault/KMS 就绪**：uk_ 记忆分区密钥 + audit_salt + 备份加密密钥的保管基建是否已有。无 Vault 则 per-account 隔离闸门（ISO-2）+ 加密/假名/迁移的密钥根基悬空。v0.2 临时落点（age/sops 加密文件？）需定。

### B. 产品 / 成本策略（影响商业语义，机器不能代决）

9. ✅已裁决(维持 DEC-2 数据驱动, R6②) **[产品] 客户 ¥5 线流水线深度**：完整 9 原子（贵/慢/高质）vs 轻量单次（便宜/快）。直接决定 Tier1 catalog 暴露给客户线的 organ_nail 子集（wind 只能从暴露子集选）+ token 闸常量 + 毛利。当前成本基线为 DeepSeek **¥0.5/次**，建议首发轻量线 + 少量精选家族，PoC 实测后放开。**首免线建议强制轻量 + token 闸硬上限**（防脚本薅成成本黑洞）。
10. **[产品] earth 独立更强模型选型**：更强 DeepSeek-R1 档 / 外部模型 / 同模型独立 prompt。影响每锻毛利与质量门。建议同家族更强档跑 PoC，毛利实测后定档。
11. **[产品] Tier0 理论蒸馏形态**：实现现取全文常驻（THEORY_SOP_MAX_CHARS=600000 + prompt-cache）vs 设计原意「蒸馏成最小符号系统」。能跑（PoC 已证），但护城河厚度/成本/土判据稳定性最优形态需确认。
12. **[产品] 锻造 wall-clock 对外措辞**：不设端到端延迟 SLO（分钟级是设计常量），poll 返 estimated_wait。下单页是否明示「AI 深度锻造通常 N 分钟」及 N 的对外口径。
13. **[产品] 首锻免费滥用防线强度**：v0.2 仅 quota=1 + token 闸（不加绑身份/IP 限频，SEC-4 去关联反而弱化按 IP 关联防薅能力）。是否接受此风险敞口（薅算力上限被 token 闸封住，损失可控）。
14. ✅已裁决(成套单 ref, O11 / eng_spec/ops_and_deploy §7) **[产品] ¥5000 nail_pack 粒度**：buyer 拿到的是成套包，asset_ref 指向**单 ref**（tar.gz + manifest.json，站主离线工具链制备，打包不属任何在线服务）。✅站主澄清 2026-06-11: 包内容物=认知原子论 md 文档集——成套 = 认知原子论 md 文档集（一包多份 .md），`warehouse/` nail 文件**不入包**（原「theory/+warehouse/ 成套」口径作废）。
15. **[产品] DeepSeek key 池来源与规模**：P0 准备几个 key、各自归属（异质来源使单账户被封不连带）、每 key RPM/TPM。同账号多 key vs 多账号多 key（后者抗封更强但更灰）。直接定 relay 容量 + C_max。✅事实更正: DeepSeek 并发限制为**账号级**，同账号多 key 不扩容（payment_integration_spec §3.4/X12）；v0.2=2 把**异源**（不同账号）key。
16. **[产品] 资金/迁移策略**：USDT COLD 归集频率（日级窗口=最大失血面）、收款实例首发单实例还是双并行、封禁迁移 RTO 目标（建议 ≤ 数小时，冷备份 restore + 改 DNS）、加密密钥是否离线保管（查封保护强度 vs 运维复杂度）。

### C. Policy 默认值确认（以默认值落地，可热调，不阻塞 codegen）

17. ✅token 闸/重锻常量已落 FORGE_DOMAIN_RESOLUTION R4/R5, 其余维持默认 **[policy] 超时/配额常量**：wind 软超时（建议 idle 10min/hard 30min）、澄清轮数上限 N（建议 8）、escalate_deadline（对齐 reservation TTL 10m）、enqueue_deadline 5m / reserve_deadline 15m（看门狗）、FORGE_TOKEN_BUDGET=400000 / ATOM_MAX_TOKENS=32000 / MAX_REFORGE=3（config.py 落地）、AckWait=90s / MaxDeliver=5。建议全部采纳现值，按 OPS 信号调。
18. **[policy] 并发/规模初值**：C_max（并发 in-flight 锻造，估 10-20 覆盖 100+ 用户峰值）、MAX_ACTIVE_SESSIONS_PER_ACCOUNT=3、WORKER_SLOTS_PER_PROC=8、RELAY_MAX_INFLIGHT_PER_KEY=4（payment_integration_spec §3.4 锁定）、catalog TTL 5min、BACKFILL_MAX_CONCURRENT 2-3、各缓存 TTL。需确认峰值假设或授权压测后定。
19. ✅已裁决: 不上续约，RESERVATION_TTL=15m，接受偶发 ttl_release。 **[policy] reservation TTL vs forge wall-clock 张力**：当前 10m，但 R1 高 reasoning + 3 reforge 的 p95 可能超（单原子 LLM_TIMEOUT_S=900s）。建议先实测 duration 直方图，TTL 配为 ≥ p95（初判 15-20m），需 account-wallet 侧同步。是否上 TTL 续约机制（更精确但增端点）还是接受偶发 ttl_release。
20. **[policy] 202 Retry-After + J2 SLO 目标**：建议 Retry-After 初始 3s、指数退避上限 30s、总封顶 5min 转 timeout；J2 grant 最终一致 P95<30s。上线后按实测调。by-asset 端点不可达时降级倾向 503（可恢复退避）而非误判 403/202。
21. **[policy] retention + 缓存落点**：outbox 已投行保留 7d、idempotency_keys 24h、commit_intent 已收敛保留 30d（对齐冷备期）；缓存层 v0.2 进程内 LRU（横扩需求时上 Redis，同 gateway §3.3 取舍）。
22. **[policy] 值守模型 + 告警通道**：单用户站是否有 7×24 on-call？无人值守则 page 降级为推送站主本人（Telegram/邮件，复用既有通道）。page/ticket/operator 三级接收端与响应 SLA。
23. ✅已锁(R2: 先 commit 后落 skills, fail_reason 应用层枚举) **[policy] commit↔skills 定序 / artifact_ref head check / first_forge_free ledger 口径 / fail_reason 是否收窄 CHECK 枚举**：土域若干默认取「钱安全优先 / 默认开 head check / commit_free 不写 ledger 走事件 / 先开放 text + 应用层校验」，需确认。
24. **[policy] backfill 后台成本预算 / BackfillExhausted 是否登记 E27 / skills 增列迁移时机（greenfield 确认）/ water 节点去 download_url 回写**：水域若干默认取「只观测不设硬预算闸 / 登记 E27 / greenfield 直建 / 回写去 download_url」。
25. **[policy] 空域规模/安全演练**：异步升级量化触发线、trace 采样率、单主机 vs 跨主机 flag 同步（v1 建议锁单主机）、runtime ISO 何时从设计接真 hook（v0.2 靠物理密钥隔断 + 语义断言 v0.3？）、panic-wipe 是否 v1 落地（建议仅 offsite 加密备份 + panic-wipe 列 P2 双人确认）、是否 v0.2 跑续跑/panic-wipe 演练验证剧本。

### D. PoC 工程验证（非用户拍板，提请知悉风险）

- **TBD-A 认知原子论蒸馏形态**（紧凑符号表/few-shot/JSON schema 三选一，影响护城河厚度）+ **TBD-B DeepSeek 能否撑 Tier0 理论推理 + organ-nail 多原子链**（现有 run_*.py 仅本地 Gemma 验过，DeepSeek 质量未实测）。归 PoC M0-M3，是 codegen 后/上线前验证项。**若 PoC 证 DeepSeek 撑不住理论推理，需回到模型路由或降流水线深度；成本基线按 ¥0.5/次计，任何模型升级都必须重算 ¥5 线毛利。**
- 反指纹蒸馏 prompt 实测有效性、LangGraph interrupt 是否真释放 worker 槽、checkpointer 跨版本兼容性、记忆系统单实例分区上限红线——均待实现期实测。

---

*合成稿完。各域设计的完整 spec 仍以各服务 L3 文档 + context_map + FORGE_RUNTIME 为单一事实源；本文承载五域注意力组织视角 + 跨域接缝 + 开放决策。*
