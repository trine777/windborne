# Windborne · 可观测性规格（Observability Spec · 埋点注册表）· v0.2

> 产出: 2026-06-11 · 后端埋点与日志专项收口产物。
> 中文讨论 · 英文 metric/字段名 · 闭集逐字一致。

---

## §0 地位声明

- **本文是 windborne 全站埋点（metrics）/ 日志（logs）/ 链路（trace）语义的唯一权威**：打什么点、指标名、label 闭集、日志必含字段与 PII 红线、trace 规则、告警表达式——一切以本文为准。
- **与 `ops_and_deploy.md §3` 的分工**：彼文管**栈部署**（Prometheus scrape 表、Alertmanager Discord 路由、规则文件归档位置、日志 driver 落点）；本文管**打什么点**。原 ops_and_deploy **§3.4 指标命名收口表已并入本文 §1.6**，该节改为指针。
- 与既有文档关系：`backend_eng_spec.md §5` 的观测节、`MICROSERVICE_BACKEND_SCOPE.md §7`、六份 `services/*/tech_design.md §7.x` 可观测节、`FORGE_RUNTIME.md §8.3`——凡与本文不一致处**以本文为准**（回写指针已逐处标注 ✅observability_spec）。
- 不变的上游裁决本文**继承不重裁**：通道=Discord page/ticket（ops §3.2；2026-06-12 站主改裁 Discord，Telegram 作废）、`vmq_monitor_state` 探针（payment_integration_spec §1.4 X4）、四组命名裁决（原 ops §3.4）、`forge_token_gate_rejected_total{gate=l0|l1}`（FORGE_DOMAIN_RESOLUTION R4）、outbox/dead_events 指标（event_wire_spec §3/§4.5）、provider_poll_* 全套（payment_integration_spec §5.6）。
- CI 闸 `o11y_config_validate`（backend_eng_spec §6.3 / ops_and_deploy §6.5）的校验对象 = **本文 §1 注册表 + §4 告警索引**。

---

## §1 指标注册表（按服务分表）

> 列约定：**类型** counter / gauge / histogram；**labels** 为闭集（codegen 禁止扩 label 或扩枚举值，扩=先改本文）；**埋点触发位置**=端点/事件/任务级的唯一发射点（重复发射裁决见 §1.7）；**告警**=挂钩 §4 行 id。标 ★新增 = 本专项补定义，此前无文档登记。

### 1.0 shared 横切（全部 Go 服务 + forge-worker）

| 指标 | 类型 | labels（闭集） | 埋点触发位置 | 告警 |
|---|---|---|---|---|
| `http_requests_total` | counter | `service, method, endpoint, status_code` | HTTP 中间件，**每条路由**（含 /internal/**；/metrics /healthz 除外） | A1 |
| `http_request_duration_seconds` | histogram（buckets `[.01,.05,.1,.25,.5,1,2.5,5,10]`） | `service, method, endpoint` | 同上 | A2 |
| `outbox_unsent_rows` | gauge | `service` | outbox relay 每轮 tick（event_wire_spec §3） | A3 |
| `outbox_oldest_unsent_age_seconds` | gauge | `service` | 同上 | A4 |
| `dead_events_total` | gauge（统计 `replayed_at IS NULL` 行数） | `service, event_type` | 消费循环落 dead_events 时 + 周期刷新（event_wire_spec §4.5） | A5 |
| `idempotent_replay_total` | counter | `service, endpoint` | 幂等键命中重放返回先前结果时 | — |
| ★新增 `job_last_run_timestamp_seconds` | gauge | `service, job`（闭集：`outbox_relay, reservation_ttl_sweep, ledger_invariant_audit, intent_ttl_sweep, provider_poll, payout_poll, vmq_getstate_probe, engrave_reconcile, accept_watchdog, order_expire_sweep, outbox_cleanup`） | 每个后台任务**每轮结束**置 `time()`（SYSTEM_DESIGN「daemon 静默死亡哨兵」的数据面） | A6 |

> label 裁决注：`http_requests_total` 取 backend_eng_spec §5.2 的含 `method` 形（SCOPE §7.1 缺 method 为旧形，标 ✅本文）。

### 1.1 gateway

| 指标 | 类型 | labels | 埋点触发位置 | 告警 |
|---|---|---|---|---|
| `me_dashboard_degraded_total` | counter | `svc`（降级片对应下游服务名） | `/me/dashboard` 聚合任一片降级时 | — |

> gateway **不发** `asset_downloads_total`——该指标埋点在 nailforge-control（owner 路）与 entitlement（buyer 路），gateway 仅代理（§1.7 重复发射裁决 #2）。

### 1.2 account

| 指标 | 类型 | labels | 埋点触发位置 | 告警 |
|---|---|---|---|---|
| `wallet_reservations_total` | counter | `kind=paid\|free`, `result=reserved\|insufficient\|no_free_quota` | reserve / reserve-free 端点（成败均计） | — |
| `wallet_commits_total` | counter | `kind=paid\|free`, `result=committed\|not_held\|unknown` | commit / commit-free 端点 | — |
| `wallet_releases_total` | counter | `kind=paid\|free`, `cause=forge_fail\|ttl_sweep\|abandon\|operator` | release / release-free 端点 + TTL sweeper 每条释放 | A7 |
| `wallet_credit_total` | counter | —（dedup 重放计入 `idempotent_replay_total`） | `OrderFulfilled{kind=credits}` 消费入账成功 | — |
| `late_commit_rejected_total` | counter | — | wallet commit 路径返回 `ErrResNotHeld` 时（**唯一发射点=account**，§1.7 #1） | A8 |
| `refresh_reuse_total` | counter | — | refresh 重用检测命中（family 整族吊销，SECURITY_DESIGN S2） | A9 |
| ★新增 `auth_login_failures_total` | counter | `reason=bad_credentials\|locked\|suspended\|nonce_replay` | 登录族端点失败分支（password / wallet verify） | — |
| ★新增 `auth_lockouts_total` | counter | — | per-identifier 连续失败达 `LOGIN_LOCKOUT_THRESHOLD` 触发锁定时 | — |
| ★新增 `auth_registrations_total` | counter | `provider=account\|wallet` | 注册成功（注册转化漏斗顶） | — |
| ★新增 `ledger_invariant_violations` | gauge | — | `ledger_invariant_audit` job（daily 02:00）每轮置违反账户数（0=健康） | A10 |

### 1.3 commerce

| 指标 | 类型 | labels | 埋点触发位置 | 告警 |
|---|---|---|---|---|
| `orders_placed_total` | counter | `kind=credits_pack\|nail_pack` | `POST /v1/orders` 落单成功（订单→支付转化漏斗顶） | — |
| `orders_paid_total` | counter | — | `PaymentSettled` 消费 mark-paid 首次生效 | — |
| `orders_fulfilled_total` | counter | `kind=credits\|file` | fulfill 出口（漏斗底） | — |
| `orders_expired_total` | counter | — | `PaymentIntentExpired` 消费 + 本服务 expire sweep 置 expired（任务点名补入注册表；源=commerce L3 §7.3） | — |
| `fulfill_lag_seconds` | histogram | — | fulfill 时观测 `fulfilled_at - paid_at` | A11 |
| `intent_create_errors_total` | counter | `reason=slot_exhausted\|provider_unavailable` | 下单链调 payment CreateIntent 失败分支（`provider_unavailable` 为 P5 503 路径，本文扩入闭集） | — |

### 1.4 payment

| 指标 | 类型 | labels | 埋点触发位置 | 告警 |
|---|---|---|---|---|
| `payments_settled_total` | counter | `provider=wechat_vmq\|usdt_btcpay` | §5.5 汇聚点 `applyProviderPaid` settle 成功（webhook 与 poller 同点） | — |
| `payment_quarantine_total` | counter | `provider`, `kind=underpay\|overpay\|wrong_slot\|late_after_expire` | 汇聚点 Quarantine 分支 | A12 |
| `payments_intent_created_total` | counter | `provider` | CreateIntent tx2 成功 | — |
| `payments_intent_expired_total` | counter | — | intent TTL sweep / provider 过期镜像 | — |
| `payments_intent_failed_provision_total` | counter | `provider` | P5 失败路径置 `failed_provision` | A13 |
| `provider_poll_settled_total` | counter | `provider` | poller（非 webhook）完成 settle | A14 |
| `provider_poll_quarantined_total` | counter | `provider, kind` | poller 触发 quarantine | — |
| `provider_poll_error_total` | counter | `provider` | poller 上游查询失败 | A15 |
| `provider_poll_lag_seconds` | gauge | — | 每轮扫描耗时 | A16 |
| `vmq_monitor_state` | gauge（1/0/-1） | — | 60s getState 探针（payment_integration_spec §1.4） | A17 |
| `vmq_close_order_fail_total` | counter | — | best-effort closeOrder 失败（仅观测） | — |
| `webhook_sig_invalid_total` | counter | `provider` | webhook 验签失败 | A18 |
| `amount_slot_exhausted_total` | counter | — | δ 槽分配空集 → `ErrAmountSlotExhausted` | — |
| `payouts_total` | counter | `state=requested\|signing\|broadcast\|confirmed\|failed\|frozen` | payout 状态机每次转移（P1） | A19/A20 |
| `hot_wallet_debit_total` | counter | — | confirmed 同 tx 写 debit 行 | — |
| `hot_wallet_balance_usdt` | gauge | — | preflight 同式可用余额，60s 刷新 | A21 |

### 1.5 entitlement

| 指标 | 类型 | labels | 埋点触发位置 | 告警 |
|---|---|---|---|---|
| `asset_downloads_total` | counter | `path=buyer`, `result=signed\|pending_202\|denied_403` | `GET /v1/assets/:asset_ref/download` 三结局（权威 label 集；吸收旧 `entitlement_download_outcome_total`） | A22 |
| `entitlement_grant_total` | counter | `result=granted\|idempotent_noop` | `OrderFulfilled{kind=file}` 消费 grant | — |
| `entitlement_sign_url_duration_seconds` | histogram | — | `SignGetURL` 对象存储调用（旧名 `entitlement_sign_url_latency` 作废，补单位后缀） | — |
| `entitlement_sign_url_errors_total` | counter | `code=object_store_unavailable` | 签 URL 失败 | A23 |
| `entitlement_ip_boundary_block_total` | counter | — | manifest 含 `theory_formal/` 拒签（应恒 0） | A24 |

> 202 占比不再单设 gauge（旧 `entitlement_download_202_ratio` 作废）：PromQL 派生 `rate(asset_downloads_total{path="buyer",result="pending_202"}[15m]) / rate(asset_downloads_total{path="buyer"}[15m])`（A22）。

### 1.6 nailforge-control

| 指标 | 类型 | labels | 埋点触发位置 | 告警 |
|---|---|---|---|---|
| `forge_jobs_total` | counter | `result=done\|failed\|rejected` | job 抵达终态时 | A25 |
| ★新增 `forge_jobs_rejected_total` | counter | `reason=token_gate_l0\|insufficient_credits\|intent_too_long\|too_many_sessions\|queue_saturated\|accept_timeout` | 受理拒绝分类细分（漏斗诊断；与 `forge_jobs_total{result=rejected}` 同步增） | — |
| `forge_token_gate_rejected_total` | counter | `gate=l0\|l1` | `gate=l0` 在受理粗闸（本服务）；`gate=l1` 在 worker 累计硬闸（§1.7 #3） | A26 |
| `asset_downloads_total` | counter | `path=owner`, `result=signed\|denied_403` | owner 取回签 URL 路径（owner 路无 202） | — |
| `skills_forged_total` | counter | — | engrave 落 skills 行 | — |
| `skills_published_total` | counter | — | publish 成功（v0.2 UI 禁用，端点存在即埋） | — |
| ★新增 `forge_orphan_commit_intents` | gauge | — | engrave reconcile-sweeper 每轮置未落地 intent 数（R3；告警名 `orphan_commit_intent` 的数据面） | A27 |
| ★新增 `embed_requests_total` | counter | `outcome=ok\|error\|breaker_open\|cache_hit` | embedclient Resilient 装饰器每次 Embed 调用（2026-06-12 鲁棒性收口：熔断+查询向量缓存） | — |
| ★新增 `embed_breaker_state` | gauge | —（值 0=closed/1=open/2=half-open） | embedding 熔断器状态翻转时置位（连续 3 失败跳闸，30s 冷却半开探测） | — |
| ★新增 `embed_cache_hits_total` / `embed_cache_misses_total` | counter | — | 查询向量进程内 LRU（key=sha256(model\|text)，容量 1024，仅单文本请求参与） | — |

### 1.7 forge-worker（Python · prometheus_client，:8090）

| 指标 | 类型 | labels | 埋点触发位置 | 告警 |
|---|---|---|---|---|
| `forge_phase_total` | counter | `phase=wind\|fire\|earth\|engrave\|water\|void` | 各 phase 节点进入 | — |
| `forge_phase_duration_seconds` | histogram | `phase` | 各 phase 节点退出时观测（SCOPE §7.1 既有；phase 时长分布） | — |
| `forge_deepseek_cost_usd_total` | counter | `phase` | 每次 LLM 调用按 §3.3 公式累加（权威名=原 ops §3.4 裁决；USD 计，¥ 阈值在规则文件换算） | — |
| `forge_deepseek_tokens_total` | counter | `phase, direction=input\|output` | 每次 LLM 调用 usage | — |
| ★新增 `forge_cost_per_forge_usd` | histogram | — | job 终态时观测单锻全程 cost（承接旧 nailforge L3 histogram 语义，支撑 P95 成本告警） | A28 |
| `forge_tokens_spent` | histogram | — | job 终态时观测单锻累计 token（旧名 `forge_token_spent_histogram` 作废） | — |
| `forge_reforge_count` | histogram（buckets 0..3） | — | job 终态时观测重锻次数（旧名 `reforge_count_histogram` 作废） | — |
| `forge_escalate_total` | counter | `reason=max_reforge\|audit_error\|llm_unavailable\|value_judgment` | escalate 节点进入 | A29 |
| `forge_token_gate_rejected_total` | counter | `gate=l1` | L1 累计硬闸命中 → fail_release（旧名 `forge_token_gate_fail_release_total` 作废） | A26 |
| `billing_action_total` | counter | `action=reserve\|commit\|release`, `result=ok\|not_held\|error` | 每次计费回调（控制面应答归类） | — |
| `earth_audit_pass_rate` | gauge | — | 土域审查首轮通过率（滑窗） | — |
| `atom_l0_retry_total` | counter | `atom` | 火内层原子 L0 瞬态重试 | — |
| `artifact_upload_failures_total` | counter | `reason` | water/engrave 上传对象存储失败 | — |
| `relay_requests_total` | counter | `key_idx, key_hash, code`（✅backend 实装加 `key_hash`=SHA-256 前 8 hex，不泄 key 明文） | DeepSeek relay 每请求 | A31/A32 |
| `relay_inflight` | gauge | `key_idx, key_hash`（同上） | relay 信号量在途数 | — |
| `relay_key_switch_total` | counter | — | 429 换 key | — |
| `relay_sem_wait_seconds` | histogram | — | relay 信号量等待 | A33 |
| `wind_sessions_total` | counter | `exit=reserve\|escalate\|end` | 风域出口分布 | — |
| `wind_nail_match_confidence` | histogram | — | 风域匹配置信 | — |
| `wind_no_pick_total` | counter | `reason` | 风域不硬选退出 | — |
| `wind_dedup_hit_total` | counter | `kind=catalog\|owner_skill` | 风域去重命中 | — |
| `wind_escalate_total` | counter | `reason` | 风域升级原因 | — |
| `void_writeback_failed_total` | counter | — | 空域写记忆失败（fail-open） | — |
| `void_isolation_assert_failed_total` | counter | `iso` | 空域 ISO 断言失败（fail-closed 不写） | A30 |
| `void_prehook_failed_total` | counter | — | wind.pre-hook memory_match 失败 | — |
| `void_skip_total` | counter | — | 空域旁路跳过 | — |

### 1.8 别名作废表（历史名 → 权威名 · 含原 ops_and_deploy §3.4 四组裁决）

| # | 作废名 | 权威名 | 原出处 | 裁决依据 |
|---|---|---|---|---|
| 1 | `payment_mismatches_total{provider,mismatch_kind}` | `payment_quarantine_total{provider,kind}` | SCOPE §7.1 | 原 ops §3.4 #1（名取 backend_eng_spec + label 取 SCOPE 合并） |
| 2 | `wallet_reserve_total` | `wallet_reservations_total{kind,result}` | backend_eng_spec §5.2 / account·nailforge L3 / handoffs §3 | 原 ops §3.4 #2（SCOPE label 更全） |
| 3 | `forge_deepseek_cost_yuan_total{phase}` | `forge_deepseek_cost_usd_total{phase}` | SCOPE §7.1 | 原 ops §3.4 #3（价卡 USD 计，¥ 在规则文件换算） |
| 4 | `forge_deepseek_cost_usd`（histogram） | counter=`forge_deepseek_cost_usd_total{phase}`；单锻分布=★`forge_cost_per_forge_usd` | nailforge L3 §7.2 / payment_integration_spec §3.5 | 原 ops §3.4 #3 + 本文拆分（counter 与分布两用途分名） |
| 5 | `forge_token_gate_rejections_total{reason}` | `forge_token_gate_rejected_total{gate=l0\|l1}` | 旧 SCOPE 行文 | 原 ops §3.4 #4（R4 为准） |
| 6 | `forge_token_gate_fail_release_total` | `forge_token_gate_rejected_total{gate=l1}` | FORGE_RUNTIME §8.3 | R4：闸只有 L0/L1 两级，无「L2 闸」 |
| 7 | `free_forge_commit_total` | `wallet_commits_total{kind=free}` | account L3 §7.3 | 顶层 SCOPE label 已覆盖，去重 |
| 8 | `ttl_sweep_released_total` | `wallet_releases_total{cause=ttl_sweep}` | account L3 §7.3 | 同上 |
| 9 | `entitlement_download_outcome_total{outcome}` | `asset_downloads_total{path=buyer,result}` | entitlement L3 §7.2 | 顶层 SCOPE 名 + 本文锁 result 闭集 |
| 10 | `entitlement_download_202_ratio` | PromQL 派生（§1.5 注） | entitlement L3 §7.2 | 可推导指标不单设 |
| 11 | `entitlement_sign_url_latency` | `entitlement_sign_url_duration_seconds` | entitlement L3 §7.2 | Prometheus 单位后缀惯例 |
| 12 | `outbox_unsent_gauge` | `outbox_unsent_rows` | commerce L3 §7.3 | event_wire_spec §3 既有名 |
| 13 | `reforge_count_histogram` | `forge_reforge_count` | FORGE_RUNTIME §8.3 | histogram 不带 `_histogram` 后缀惯例 |
| 14 | `forge_token_spent_histogram` | `forge_tokens_spent` | FORGE_RUNTIME §8.3 | 同上 |
| 15 | `up{job="vmq_monitor"} == 0` | `vmq_monitor_state != 1` | 旧 TECH_DESIGN/backend_eng_spec | payment_integration_spec §1.4（X4）既裁，登记备查 |
| 16 | `refunds_total` / `recommendations_total` | 不存在（refund descope）/ P2 | handoffs §3 | delta_v4 §2.2 已注释，登记备查 |

### 1.9 重复发射裁决（同一指标多处定义 → 唯一发射点）

1. `late_commit_rejected_total`：**唯一发射点 = account**（commit 路径产生 `ErrResNotHeld` 处）；nailforge 收到错误**不重复计**（旧 nailforge L3 §7.2 并列登记作废）。
2. `asset_downloads_total`：`path=owner` 发射于 nailforge-control，`path=buyer` 发射于 entitlement；**gateway 不发**（旧 gateway L3 §7.3 并列登记作废）。
3. `forge_token_gate_rejected_total`：`gate=l0` 发射于 nailforge-control 受理路径，`gate=l1` 发射于 forge-worker。
4. `idempotent_replay_total` / http 双指标 / outbox 双指标：每服务各自发射自己的 `service` label 维度，非重复。

---

## §2 日志规范（修复版）

### 2.1 统一 slog schema（必含字段 9 项 · 全站收口）

格式 `json_structured`（Go `slog` / Python `structlog`），**每条请求级日志必含**：

```
timestamp, level, trace_id, span_id, service, endpoint, account_id_hash, latency_ms, status_code
```

- `account_id_hash` = account_id 的哈希（全站统一 salt+sha256 截断，shared/obs 唯一实现），**绝不落原值**；无主体的日志（后台任务）该字段省略。
- 非请求级日志（任务/消费循环）必含 `timestamp, level, trace_id?, service` + 任务名字段 `job`。
- 收口注：backend_eng_spec §5.1 的 9 字段为权威基线；account/nailforge L3 行文少列 `timestamp, level` 系速记非裁剪（两文回写已标指针）；gateway L3 与基线一致。

### 2.2 级别使用规则

| 级别 | 用途 | 反例（禁止） |
|---|---|---|
| `INFO` | 业务事实：状态转移、settle/grant/commit、任务每轮**汇总** | 高频循环逐条打（poller 每行 intent、relay 每行 outbox） |
| `WARN` | 可恢复异常：重试中、降级、幂等重放、单次外呼失败（有兜底路径） | 把预期内幂等 no-op 打 WARN 刷屏 |
| `ERROR` | 需要人看：终态失败、不变量违反、验签失败成规模、dead_events 落地 | 用 ERROR 记录正常业务拒绝（403/402 是 INFO 事实） |

**禁刷屏铁律**：watchdog/sweeper/poller/relay 等周期任务**每轮一条汇总**（`job, scanned, acted, errors, duration_ms`），不逐条；逐条仅在该条进入 WARN/ERROR 语义时打。

### 2.3 PII / 敏感红线（唯一清单 · 合并 SCOPE §7.2 末段 + backend_eng_spec pii_redaction 9 条 + payment 红线）

以下内容**绝不落日志**（shared/obs PII redactor 强制）：

1. `password` / `credential_hash`（argon2 哈希也不落）
2. JWT access token / refresh token
3. `one_time_token`（password reset）与 `INTERNAL_TOKEN`
4. 钱包签名 `wallet_signature` 与 `nonce`
5. provider 秘密：`VMQ_KEY`、`BTCPAY_API_KEY` / `BTCPAY_WEBHOOK_SECRET`、`DEEPSEEK_KEYS`、raw webhook secret（webhook raw body 仅落 hash）
6. 私钥类：`ACCOUNT_JWT_PRIVATE_KEY`、`TRON_HOT_WALLET_PRIVATE_KEY`、`MINIO_SECRET_KEY`
7. `Idempotency-Key` 请求体值（`idempotency_key_body`）
8. 链上地址 `to_address` **脱敏落**（前 6 后 4）
9. 用户内容面：prompt / `intent_brief` 全文（仅 `brief_hash`）、transcript、记忆正文、artifact 内容/全文（产物只落 ref 与 sha256）
10. `account_id` 原值（只落 hash，§2.1）

### 2.4 关键路径强制日志点清单（INFO 级业务事实，codegen 必埋）

| 路径 | 强制点 |
|---|---|
| webhook（双轨） | 收到（provider, provider_ref, source ip）→ 验签结果（ok/fail）→ 汇聚点结局（settled / quarantine{kind} / noop）各一条 |
| billing 回调 | 收到（forge_id, action）+ 4 类应答各一条（ok / not_held / unknown / error） |
| 钱包 | reserve / commit / release(-free) 每次成功转移一条（reservation_id, kind, ref_no） |
| dead_events | 每次落地一条 ERROR（event_id, event_type, deliveries, reason 前缀 poison?:） |
| 后台任务 | watchdog / sweeper / poller / relay **每轮一条汇总**（§2.2 铁律），零工作量轮可降 DEBUG |
| operator 动作 | 全部 `/internal/ops/*` POST 写 `audit=true` 日志，必含 `note`、操作对象 id、结果（SCOPE §6 既有，schema 归本文） |

### 2.5 落地形态（修复 backend_eng_spec §5.1 过期话术）

- **v0.2 = stdout → docker `json-file` driver（`max-size: 50m, max-file: 5`，compose 全局 logging）**；查询 `docker compose logs`。✅已裁决 ops_and_deploy §3.5。
- **loki + promtail + grafana 整组 P1**——backend_eng_spec §5.1 旧文「stdout→loki, retention 30d」**作废**（loki 落点降 P1；30d 保留语义随 loki 走，v0.2 实际保留 = 50m×5 滚动）。
- PII 红线（§2.3）与字段 schema（§2.1）不随落地形态变化，v0.2 即生效。

---

## §3 trace 规范

- **传播**：`w3c_traceparent`；采样 prod `0.1` / debug `1.0`（`TRACE_SAMPLE_RATE`）。维持 backend_eng_spec §5.3。
- **span 集**：每端点 root server span + 子 span `db_call`、`external_api`（V免签/BTCPay/TRON/DeepSeek/object-store/内部 REST）、`cache_hit`、`nats_publish`、`nats_consume`。
- **worker 侧 trace_id 派生规则（SYSTEM_DESIGN 空域落档）**：`trace_id = forge_id 派生`（forge_id 的 128bit 确定性映射，shared/obs 与 worker ObsPort 同一实现）；四层 span = forge → 五域节点 → action_nail → LLM 调用；traceparent 跨 worker→控制面回调传播；**void 是 trace 叶子**（零出站 traceparent）。
- **trace 不含 PII**：span attributes 受 §2.3 同一红线约束——可带 forge_id/order_no/intent_id 等业务 id 与 `account_id_hash`，禁带 §2.3 清单任何项。
- **v0.2 落地诚实声明**：OTel Collector/Tempo/Jaeger **不部署**（ops §3.1 已裁决），v0.2 trace 面 = traceparent 传播 + `trace_id` 入结构化日志做关联；export/可视化延 P1（`OTEL_EXPORTER_OTLP_ENDPOINT` 键为 P1 预留）。

---

## §4 告警索引（全站唯一合并表）

> 通道裁决（2026-06-12 站主改裁 **Discord**，Telegram 作废）：page/ticket 均经 Alertmanager 原生 `discord_configs` 推送站主 Discord 频道（单键 `DISCORD_WEBHOOK_URL`，消息 title 前缀 `[prod][PAGE]` / `[prod][ticket]` 区分；ops §3.2）。**pagerduty / slack / telegram / `up{job=...}` 话术全站作废**。规则文件部署归档 = ops_and_deploy §3.3。expr 中阈值常数为规则文件可调项。

| id | 告警名 | expr（PromQL） | severity | channel | runbook | 来源 |
|---|---|---|---|---|---|---|
| A1 | `http_5xx_rate` | `rate(http_requests_total{status_code=~"5.."}[5m]) / rate(http_requests_total[5m]) > 0.01`（for 5m） | page | Discord page | runbooks/http_5xx.md | backend_eng_spec §5.4 |
| A2 | `http_p99_latency` | `histogram_quantile(0.99, rate(http_request_duration_seconds_bucket[5m])) > 0.5`（for 30m） | ticket | Discord ticket | runbooks/latency.md | backend_eng_spec §5.4 |
| A3 | `outbox_lag` | `outbox_unsent_rows > 100`（for 10m） | ticket | Discord ticket | runbooks/outbox.md | event_wire_spec §4.5 |
| A4 | `outbox_stuck` | `outbox_oldest_unsent_age_seconds > 300` | ticket | Discord ticket | runbooks/outbox.md | SCOPE §7.2 |
| A5 | `dead_events_pending` | `dead_events_total > 0` | ticket | Discord ticket | runbooks/dead_events.md | event_wire_spec §4.5 |
| A6 | ★`job_silent_death` | `time() - job_last_run_timestamp_seconds > 10 * <job 周期>`（按 job 分行展开） | ticket | Discord ticket | runbooks/daemons.md | SYSTEM_DESIGN 哨兵 |
| A7 | `ttl_release_spike` | `increase(wallet_releases_total{cause="ttl_sweep"}[30m]) > 3` | ticket | Discord ticket | runbooks/reservations.md | SCOPE §7.2 |
| A8 | `late_commit_rejected` | `increase(late_commit_rejected_total[10m]) > 0` | ticket | Discord ticket | runbooks/late_commit.md | backend_eng_spec §5.4 |
| A9 | `refresh_reuse` | `increase(refresh_reuse_total[10m]) > 0` | ticket | Discord ticket | runbooks/refresh_reuse.md | account L3（S2） |
| A10 | `ledger_invariant_violation` | `ledger_invariant_violations > 0` | **page** | Discord page | runbooks/ledger_invariant.md | account L3 / ops §5.4（G-20） |
| A11 | `fulfill_saga_stuck` | `histogram_quantile(0.99, rate(fulfill_lag_seconds_bucket[30m])) > 300` 或 paid-未-fulfilled 行存在（语义兜底，commerce L3） | ticket | Discord ticket | runbooks/fulfill_saga.md | commerce L3 §7.3 |
| A12 | `payment_quarantine` | `increase(payment_quarantine_total[15m]) > 0` | page | Discord page | runbooks/amount_quarantine.md | backend_eng_spec §5.4 + SCOPE §7.2 |
| A13 | `failed_provision_surge` | `increase(payments_intent_failed_provision_total[15m]) > 5` | page | Discord page | runbooks/provider_outage.md | payment_integration_spec §5.6 |
| A14 | `provider_poll_settled` | `increase(provider_poll_settled_total[1h]) > 3` | ticket | Discord ticket | runbooks/webhook_chain.md | payment_integration_spec §5.6 |
| A15 | `provider_poll_errors` | `increase(provider_poll_error_total[15m]) > 10` | ticket | Discord ticket | runbooks/provider_poll.md | payment_integration_spec §5.6 |
| A16 | `provider_poll_slow` | `provider_poll_lag_seconds > 30` | ticket | Discord ticket | runbooks/provider_poll.md | payment_integration_spec §5.6 |
| A17 | `vmq_monitor_down` | `vmq_monitor_state != 1`（for 2m） | page | Discord page | runbooks/vmq_watchdog.md | payment_integration_spec §1.4（X4；旧 `up{job="vmq_monitor"}` 作废） |
| A18 | `webhook_sig_invalid` | `increase(webhook_sig_invalid_total[10m]) > 5` | ticket | Discord ticket | runbooks/webhook_sig.md | payment L3 §7.2（BTCPay/VMQ 验签失败面，覆盖 SCOPE「BTCPay webhook failures」） |
| A19 | `payout_failed` | `increase(payouts_total{state="failed"}[15m]) > 0`（P1） | page | Discord page | runbooks/payout.md | backend_eng_spec §5.4 |
| A20 | `payout_frozen` | `increase(payouts_total{state="frozen"}[15m]) > 0`（P1） | page | Discord page | runbooks/payout.md | payment L3 §7.2 + SCOPE §7.2 |
| A21 | `hot_wallet_low` | `hot_wallet_balance_usdt < <threshold>`（for 5m，P1） | page | Discord page | runbooks/hot_wallet.md | backend_eng_spec §5.4 |
| A22 | `download_202_ratio_high` | `rate(asset_downloads_total{path="buyer",result="pending_202"}[15m]) / rate(asset_downloads_total{path="buyer"}[15m]) > 0.2`（for 15m） | ticket | Discord ticket | runbooks/grant_lag.md | entitlement L3 §7.3 |
| A23 | `sign_url_errors` | `increase(entitlement_sign_url_errors_total[10m]) > 3` | page | Discord page | runbooks/object_store.md | entitlement L3 §7.3（交付中断） |
| A24 | `ip_boundary_block` | `increase(entitlement_ip_boundary_block_total[5m]) > 0` | **page** | Discord page | runbooks/ip_boundary.md | entitlement L3 §7.3（critical→page 收口） |
| A25 | `forge_success_drop` | `rate(forge_jobs_total{result="done"}[1h]) / rate(forge_jobs_total[1h]) < <threshold>`（for 1h） | ticket | Discord ticket | runbooks/forge_fail.md | SCOPE §7.2（=nailforge L3 `forge_failed_rate`） |
| A26 | `forge_token_gate_spike` | `increase(forge_token_gate_rejected_total[1h]) > <threshold>` | ticket | Discord ticket | runbooks/token_gate.md | nailforge L3 §7.2 + R4 |
| A27 | `orphan_commit_intent` | `forge_orphan_commit_intents > 0`（for 5m） | ticket | Discord ticket | runbooks/engrave_reconcile.md | nailforge L3 §7.1 / SYSTEM_DESIGN |
| A28 | `forge_cost_spike` | `histogram_quantile(0.95, rate(forge_cost_per_forge_usd_bucket[1h])) > <USD 阈>`（¥0.5 基线 × 倍数 ÷ 汇率，规则文件换算常数） | page | Discord page | runbooks/forge_cost.md | SCOPE §7.2（毛利侵蚀） |
| A29 | `forge_escalate_rate_high` | `rate(forge_escalate_total[1h]) / rate(forge_jobs_total[1h]) > <threshold>` | ticket | Discord ticket | runbooks/escalate.md | FORGE_RUNTIME §8.3（escalate 率） |
| A30 | `void_isolation_failed` | `increase(void_isolation_assert_failed_total[5m]) > 0` | **page** | Discord page | runbooks/void_isolation.md | SYSTEM_DESIGN 空域（潜在串账号 bug） |
| A31 | `relay_key_removed` | `increase(relay_requests_total{code=~"401\|402"}[5m]) > 0` | **page** | Discord page | runbooks/relay_keys.md | payment_integration_spec §3.5（401 key 失效 / 402 欠费 → 摘除，需立即人工处置：换 key / 充值） |
| A32 | `relay_429_sustained` | `increase(relay_requests_total{code="429"}[15m]) > <threshold>` | ticket | Discord ticket | runbooks/relay_capacity.md | payment_integration_spec §3.5 决策表（429 频发 → 加异源 key） |
| A33 | `relay_sem_wait_high` | `histogram_quantile(0.95, rate(relay_sem_wait_seconds_bucket[15m])) > <threshold>`（for 15m） | ticket | Discord ticket | runbooks/relay_capacity.md | payment_integration_spec §3.5 决策表（sem_wait 高 + 429≈0 → 加 worker） |

> 核对声明：本表全部 expr 中的指标名与 §1 注册表**逐字一致**（含 label）；§1 中无对应行的指标名不得出现在任何规则文件。SLO 维持 backend_eng_spec §5.4：availability ≥ 99.5%/30d、p99 < 500ms(read) / < 2s(forge submit)、error budget 0.5%。

---

## §5 codegen 指引（shared/obs 库职责）

`platform/internal/shared/obs`（Go）+ worker `ObsPort`（Python，对齐同名语义）。职责闭集：

1. **metrics 注册单例**：全部指标名 / label 名 / label 枚举值常量从**本文 §1 单源生成**（一表一 Go const 块 + Python 常量模块，禁手写漂移）；注册即校验 label 闭集；`/metrics` 暴露于各服务主端口（scrape 表 = ops §3.1）。
2. **slog 初始化**：JSON handler + §2.1 必含字段注入（中间件填 trace_id/span_id/endpoint/latency/status）+ level 从 `LOG_LEVEL`。
3. **PII redactor**：§2.3 清单的键名黑名单 + 值模式（token/key/signature 形态）双重兜底；`account_id_hash` 唯一哈希实现；redactor 同时供 slog attr 与 trace span attr 使用。
4. **HTTP 中间件**：每路由自动埋 §1.0 双指标 + 请求级访问日志 + traceparent 解析/续传 + `X-Account-Id` → hash。
5. **trace 中间件/工具**：w3c 传播、采样、§3 span 命名常量；worker 侧 `trace_id=forge_id` 派生函数与 Go 实现逐位一致。
6. **后台任务包装器**：`RunPeriodic(job, interval, fn)` 自动埋 `job_last_run_timestamp_seconds` + 每轮汇总日志（§2.2/§2.4），各服务 sweeper/poller/relay 必须经它启动。
7. **audit 日志助手**：`AuditLog(ctx, action, note, target)` 强制 `audit=true` + note 非空校验（operator 面）。
8. CI 闸 `o11y_config_validate`：校验 ① 每端点有双指标+≥1 告警挂钩（§1+§4）；② 规则文件中指标名 ⊆ §1 注册表；③ 别名作废表（§1.8）任何旧名在代码/规则中出现即 fail。

---

> **DoD（本文验收）**：① codegen 仅凭 §1 可生成全站指标常量与埋点位置注释，无需再读任何其它文档的指标行；② §4 每条告警的 expr 指标名在 §1 有且仅有一行对应；③ §2.3 红线清单覆盖 SCOPE §7.2 末段、backend_eng_spec pii_redaction 9 条、payment 双 provider 秘密的并集且无重复；④ 六份 L3 + FORGE_RUNTIME + SCOPE + backend_eng_spec 的观测节均已标 ✅observability_spec 指针且无与本文冲突的指标名残留。
