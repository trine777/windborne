# Windborne 中台 · 工程逻辑图 (v0.1)

> **归档状态**：历史工程视图，仅用于追溯早期方案，不作为实现或运维依据。
>
> ⚠️ **v0.1 历史文档（已被 v0.2 修订，2026-06-10 标注）**: 本文未同步 v0.2，以下内容已废弃——按次扣 1 credit（现行=每次锻造 500 fen-credit=¥5，PRICING_AND_BILLING §0）、course/subscription_plan 商品与课程/订阅权益（已 descope，entitlement 仅 asset）、order.fulfilled[course] 履约分支与订阅到期扫描（已 descope）、四步流水线 parse→generate→validate→package（现行=9 节点五域步集，FORGE_DOMAIN_RESOLUTION R1）。现行权威: ARCHITECTURE §0 + PRICING_AND_BILLING + MICROSERVICE_BACKEND_SCOPE + services/*/tech_design.md。

> 按模块划分；每模块区分 **【计算/交互】**（运行时处理：handler/业务/适配器/worker/事件）与 **【数据库存储】**（该模块独占的表）。
> 连线：`──▶ 同步REST`，`╌╌▶ 异步事件(NATS)`，`==▶ 外部系统`。
> 图例：★=本期重点；🗄=存储；⚙=计算。

---

## 0. 总览（6 模块，计算 vs 存储一眼分）

```
                         ┌───────────────────────────────┐
   web ──▶ ⚙ gateway ──▶ │  鉴权/路由/限流  (无存储)        │
                         └───┬───────┬────────┬───────┬───┘
              ┌──────────────┘       │        │       └──────────────┐
              ▼                      ▼        ▼                      ▼
   ┌────────────────────┐ ┌──────────────┐ ┌──────────────┐ ┌──────────────────┐
   │ ★account           │ │ commerce     │ │ ★payment     │ │ entitlement      │
   │ ⚙ 鉴权/钱包/预留     │ │ ⚙ 商品/订单   │ │ ⚙ 适配器/验签 │ │ ⚙ 权益发放/校验   │
   │ 🗄 accounts         │ │ 🗄 products   │ │ 🗄 payment_   │ │ 🗄 entitlements  │
   │   identities        │ │   orders     │ │   intents     │ │                  │
   │   credentials       │ │              │ │   amount_locks│ │                  │
   │   wallets           │ └──────┬───────┘ └──────┬───────┘ └────────┬─────────┘
   │   credit_ledgers    │        ▲ ╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌┘ payment.settled  │
   │   reservations      │        │ order.fulfilled ╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌┤
   └─────────▲──────────┘        ╌╧╌╌╌╌╌╌╌╌╌╌╌╌╌╌▶ (account 消费 credits_pack 分支)
             │ reserve/commit/release (同步, 唯一允许同步调钱包处)
   ┌─────────┴──────────┐
   │ ★nailforge         │   ==▶ LLM / 沙箱 / 对象存储
   │ ⚙ 锻造流水线(worker) │
   │ 🗄 forge_jobs/skills │
   └────────────────────┘

   基础设施： 🗄 Postgres(每服务独立库)   ·   ╌ NATS JetStream(事件总线/持久化)   ·   ==对象存储(技能产物)
```

---

## 1. ★nailforge — 技能锻造服务（先详）

「按次锻造」= 每成功锻造一个技能，扣 1 credit。锻造是 LLM 多步流水线、耗时 → **异步 job**。

### 1.1 计算/交互 ⚙

```
HTTP(被 gateway 注入 X-Account-Id):
  POST /v1/forge            受理锻造请求 → 建 job + 预留1次 + 入队 → 返回 job_id
  GET  /v1/forge/:id        查 job 状态/结果 (前端轮询 或 SSE)
  GET  /v1/skills            我的技能列表
  GET  /v1/skills/:id        技能详情/产物

Forge Worker(消费内部工作队列 / NATS work-queue, 可水平扩):
  ┌─ ① 受理 intake      校验 spec;account.wallet.reserve(1, ref=forge_id) ──▶ account
  │                     (预留失败=余额不足 → job=rejected, 返回引导充值)
  ├─ ② 解析意图 parse   LLM 结构化理解"要造什么技能"        ==▶ LLM
  ├─ ③ 生成 generate    产出技能产物(manifest + 实现/prompt)  ==▶ LLM
  ├─ ④ 校验 validate    沙箱 lint/dry-run 技能可用性          ==▶ 沙箱
  ├─ ⑤ 打包登记 package 存产物 + 登记 skill                  ==▶ 对象存储
  └─ ⑥ 收尾
        成功 → account.wallet.commit(reservation)  扣1次 ──▶ account
               job=done; 可发 forge.completed ╌╌▶ NATS(供通知/记忆沉淀)
        失败(任意步) → account.wallet.release(reservation) 退回 ──▶ account
               job=failed(带错误与失败步)
```

要点：
- nailforge **不碰钱包内部**，只调 account 的 `reserve/commit/release`（同步 REST）。锻造失败→release→不白扣。
- 预留有 TTL；worker 崩溃/超时由 account 的预留清扫兜底退回。
- 每步状态落 `forge_steps`，便于排查与给前端进度。

### 1.2 数据库存储 🗄（nailforge_db）

| 表 | 字段(要点) | 作用 |
|----|-----------|------|
| `forge_jobs` | id, account_id, status(pending/forging/done/failed/rejected), input_spec(jsonb), reservation_id, skill_id, error, created_at, updated_at | 锻造任务/状态机 |
| `forge_steps` | id, job_id, step(intake/parse/generate/validate/package), status, log, ms | 流水线每步留痕(可观测) |
| `skills` | id, account_id, forge_job_id, name, version, manifest(jsonb), artifact_ref, created_at | 锻造出的技能(元数据;大产物放对象存储) |

> 产物本体(代码/包)走**对象存储**(或玄武)，库里只存 `artifact_ref`，避免大字段。

### 1.3 待你一句话定准
"技能"具体是什么形态？(① agent 可调用的能力 manifest+prompt ② 一段可执行代码/插件 ③ 工作流定义)——决定 ③生成 与 ④校验 的实现 + `skills.manifest` schema。先按"manifest+实现"占位。

---

## 2. 各模块 计算/交互 vs 数据库存储

### ★account（用户 + 钱包 + 充值体系）
- ⚙ 计算/交互：
  - 鉴权 3 provider：`account`(密码 argon2 验) / `wallet`(SIWE+TronLink 验签) / `wechat`(OAuth) → 颁 JWT
  - 钱包：`reserve / commit / release`(给 nailforge)、`debit`、`balance`(事务保证)
  - 事件消费：`order.fulfilled[credits_pack]` ╌╌▶ 钱包 +N（ref_no=order_no 幂等）
  - 调度：预留(reservation)超时清扫 → 自动 release
- 🗄 存储(account_db)：`accounts` `identities` `credentials` `wallets` `credit_ledgers` `reservations`

### commerce（商品目录 + 订单）
- ⚙ 计算/交互：
  - 商品目录 API（含 `credits_pack` 充值包、course、subscription_plan）
  - 下单：create order → ──▶ `payment.CreateIntent` → 返回二维码/跳转
  - 事件消费：`payment.settled` ╌╌▶ 订单置 paid(幂等) → 载入产品快照 → 发 `order.fulfilled` ╌╌▶
  - 订单状态查询
- 🗄 存储(commerce_db)：`products` `orders`

### ★payment（支付适配 + 对账）
- ⚙ 计算/交互：
  - Provider 插件：`vmq`(微信) / `btcpay`(USDT) 实现 `CreateIntent`
  - 微信唯一金额分配器（并发关键：每单基准价叠加未占用尾数）
  - Webhook：`/webhooks/wechat`(notify, md5 验签, 回 `success`) `/webhooks/usdt`(BTCPay, 原始字节 HMAC 验签)
  - 验签通过 → 发 `payment.settled` ╌╌▶
  - 调度：金额锁超时释放
- 🗄 存储(payment_db)：`payment_intents` `amount_locks`

### entitlement（课程/订阅权益）
- ⚙ 计算/交互：
  - 事件消费：`order.fulfilled[course]` → 发课程权益；`[subscription]` → 发订阅权益(expires=now+days)
  - 访问校验 API：`/entitlements/check?kind=&ref=`
  - 调度：订阅到期扫描
- 🗄 存储(entitlement_db)：`entitlements`

### gateway（入口，无存储）
- ⚙ 计算/交互：JWT 校验 → 注入 `X-Account-Id`；路由到各服务；限流；BFF 聚合。
- 🗄 无（无状态）。

---

## 3. 两条主干交互流（时序）

### 3.1 充值（钱包加次）
```
web → gateway → commerce.createOrder(credits_pack, provider)
     commerce → payment.createIntent ==▶ V免签/BTCPay → 返回 二维码/跳转 → web 展示
     用户支付 ==▶ 外部回调 → payment.webhook(验签) → 发 payment.settled
     commerce 消费 → 置 paid → 发 order.fulfilled[credits_pack, credits=N]
     account 消费 → 钱包 +N (幂等)            ✅ 充值到账
```

### 3.2 锻造（钱包扣次）
```
web → gateway → nailforge.forge(spec)
     nailforge → account.wallet.reserve(1)          预留
     worker: parse ==▶LLM → generate ==▶LLM → validate ==▶沙箱 → package ==▶对象存储
     成功 → account.wallet.commit  (扣1)  → job=done   ✅ 出技能
     失败 → account.wallet.release (退回) → job=failed  ✅ 不白扣
```

---

## 4. 计算 / 存储 速查表

| 模块 | 计算/交互 重点 | 数据库存储 |
|------|----------------|-----------|
| gateway | 鉴权·路由·限流 | —（无状态） |
| account | 3-provider 验证·钱包预留/扣减·事件加次 | accounts/identities/credentials/wallets/credit_ledgers/reservations |
| commerce | 下单·调支付·履约编排 | products/orders |
| payment | 适配器·唯一金额·webhook 验签 | payment_intents/amount_locks |
| entitlement | 权益发放/校验·到期扫描 | entitlements |
| nailforge | 锻造流水线 worker·钱包预留/提交 | forge_jobs/forge_steps/skills(+对象存储) |
| 基础设施 | NATS 事件路由 | Postgres×6 库 · 对象存储(技能产物) |
