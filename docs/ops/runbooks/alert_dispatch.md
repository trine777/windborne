---
runbook: alert_dispatch
trigger: 任一 A1-A33 告警 firing（Discord 频道收到 `[prod][PAGE]`/`[prod][ticket]` 消息，或 ops_context.sh alerts_firing 非空）
authorization: 按行内「处置」列——只读初检一律 auto；变更动作见各行
risk: 按告警 severity
---

# 告警处置映射表（A1-A33 · observability_spec §4 的处置侧）

> 告警定义（expr/severity/通道）唯一权威 = `eng_spec/observability_spec.md` §4，本文不重复 expr，只给处置。
> 通用初检三件套（任何告警先跑）：
> 1. `scripts/ops_context.sh` —— 全局读数；
> 2. `docker compose --env-file .env -f deploy/docker-compose.yml logs --tail 100 <相关服务>`；
> 3. firing 详情：`docker compose ... exec -T prometheus wget -qO- 'http://alertmanager:9093/api/v2/alerts?active=true'`。
> 处置纪律：同一告警同一动作**最多执行一次**，未 resolved 即升级；page 级处置后无论结果必报站主。

## 平台横切

| id | 告警 | 初检（命令/查询） | 处置 | 升级判据 |
|---|---|---|---|---|
| A1 | http_5xx_rate | logs 看 5xx 集中在哪个 svc/endpoint；`ops_context` 看是否刚发布 | 刚发布（<30min）→ **rollback.md**；单服务 panic 循环 → 重启该容器一次 | 重启后 10min 未降 → 升级，附 endpoint 分布 |
| A2 | http_p99_latency | 同上 + postgres CPU（`docker stats --no-stream`） | 无自动动作（ticket 级，先归因） | 持续 >2h 或伴随 A1 → 升级 |
| A3/A4 | outbox_lag / outbox_stuck | logs 搜 `outbox` ERROR；NATS 健康（ops_context） | nats 容器 unhealthy → 重启 nats 一次（JetStream 落盘卷，安全） | relay 报错非 NATS 连接类 → 升级（代码面） |
| A5 | dead_events_pending | `psql <svc>_db -c 'select * from dead_events limit 5'`（经 compose exec） | 无自动动作——死信需人判语义 | 立即升级，附死信行 |
| A6 | job_silent_death | 对应 job 宿主服务 logs | 重启该服务容器一次 | 重启后 job 时间戳仍不前进 → 升级 |

## 钱与账本（金额域：处置保守，倾向升级）

| id | 告警 | 初检 | 处置 | 升级判据 |
|---|---|---|---|---|
| A7 | ttl_release_spike | account logs `ttl_sweep`；是否锻造链卡住（A25/A27 同火？） | 无自动动作 | 与 forge 告警共火 → 按 forge 行；单独持续 → 升级 |
| A8 | late_commit_rejected | nailforge-control logs 对应 forge_id | 无自动动作（保护机制按设计工作） | 频发（>3/h）→ 升级 |
| A9 | refresh_reuse | account logs 该 account_id_hash | 无自动动作（S2 防护已自动撤销家族） | 同一账户重复 → 升级（疑似凭证泄露） |
| A10 | ledger_invariant_violation | **page** · SQL 复算差额账户 | **禁止任何自动修数** | 立即升级（附违反账户 hash 与差额） |

## 支付

| id | 告警 | 初检 | 处置 | 升级判据 |
|---|---|---|---|---|
| A12 | payment_quarantine | payment logs `quarantine` 行（金额错位单） | 禁自动放行 | 立即升级（人工对账面，spec §6） |
| A13 | failed_provision_surge | 按启用通道初检：WeChat 官方查 payment 日志/`WECHATPAY_*` presence；BTCPay `curl -m 5 "$BTCPAY_URL"`；BSC `BSC_RPC_URL` JSON-RPC 探活；未启用通道只确认返回 ProviderUnavailable | 上游宕 → 等待+30min 复查（poller 兜底）；缺凭证/配错 → 按 production_launch §2 回填 `.env` 后重启 payment；非宕 → 升级 | 2h 未恢复 → 升级 |
| A14 | provider_poll_settled | webhook 链路检查：Caddy logs `/webhooks` 是否有到达 | 无自动动作（poller 已兜住结算） | webhook 全静默 >24h → 升级（通道配置疑变） |
| A15/A16 | provider_poll_errors / slow | 同 A13 初检 | 同 A13 | 同 A13 |
| A17 | vmq_monitor_down | 历史兜底轨专用；当前官方微信轨启用时应静默 | 若未启用 V免签则标记为作废告警/配置漂移；若显式启用兜底轨，升级站主检查外部宿主+手机监控 App | 误触发或 30min 未恢复 → 升级 |
| A18 | webhook_sig_invalid | payment logs 失败签名来源 IP | 无自动动作 | 量大（>20/h）→ 升级（疑似探测攻击，考虑封 IP） |
| A19-A21 | payout_* / hot_wallet_low | P1 未启用 | — | 若触发即异常 → 升级 |

## 交付与锻造

| id | 告警 | 初检 | 处置 | 升级判据 |
|---|---|---|---|---|
| A22 | download_202_ratio_high | entitlement logs grant 消费延迟；NATS 健康 | NATS 不健康 → 同 A3 处置 | 30min 未降 → 升级 |
| A23 | sign_url_errors | **page** · minio 健康 + `MINIO_PUBLIC_ENDPOINT` 可达（容器外 curl） | minio 容器 unhealthy → 重启一次 | 重启无效 → 升级（交付中断） |
| A24 | ip_boundary_block | **page** · entitlement logs 拦截详情 | 禁自动动作（IP 硬边界触发） | 立即升级 |
| A25 | forge_success_drop | forge-worker logs 失败 fail_reason 分布；A31/A32 是否同火 | LLM 侧（llm_unavailable）→ 看 relay 行；否则无自动动作 | 1h 未恢复 → 升级附 fail_reason 分布 |
| A26 | forge_token_gate_spike | 命中账户分布（logs） | 无自动动作（闸按设计工作） | 单账户刷量 → 升级（疑似滥用） |
| A27 | orphan_commit_intent | nailforge-control logs reconcile-sweeper | 等一轮 sweeper（30s 周期）后复查 | 仍 >0 持续 15min → 升级 |
| A28 | forge_cost_spike | **page** · 成本分布（phase label）；重锻率（earth 驳回） | 禁自动动作（毛利侵蚀需人判） | 立即升级附 phase 成本拆分 |
| A29 | forge_escalate_rate_high | escalate reason 分布 | 同 A25 路由 | 同 A25 |
| A30 | void_isolation_failed | **page** · logs 串号详情 | 禁自动动作 | 立即升级（潜在串账号 bug） |

## LLM relay 池

| id | 告警 | 初检 | 处置 | 升级判据 |
|---|---|---|---|---|
| A31 | relay_key_removed | **page** · `relay_requests_total{code=~"401\|402"}` 哪个 key_idx | agent 无法换 key（密钥域禁区） | 立即升级（401=key 失效换 key；402=欠费充值——均站主动作） |
| A32 | relay_429_sustained | key 池占用（relay_inflight per key） | 无自动动作 | 持续 → 升级建议加异源 key（§3.5 决策表） |
| A33 | relay_sem_wait_high | 同上 + 429 是否≈0 | 无自动动作 | 持续且 429≈0 → 升级建议加 worker slots |

## changelog

- 2026-06-12 建表（A1-A33 全覆盖；处置经验回写从此积累）。
- 2026-06-12 告警通道 Telegram→Discord（ops_and_deploy §3.2 改裁；通道实测命令 = production_launch.md §7.2 附录）。
