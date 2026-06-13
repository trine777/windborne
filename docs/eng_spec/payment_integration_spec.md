# Windborne · 支付与外部集成实现规格 (Payment Integration Spec) · v0.2

> 产出: 2026-06-10 · 目的: 关闭 REVIEW_GAPS **B4 批次** G-19（迟到支付）、G-20/G-34（供应商侧对账）、G-21（热钱包记账）、G-41（provider 外呼失败）、G-46（webhook 失败恢复）、G-47（CNY 尾数收口）、G-49（BTCPay 字段级契约）、G-50（V免签出站契约）、G-51（DeepSeek relay 契约）、G-52（二维码生命周期×intent TTL）。G-67（微信 OAuth）已由 SECURITY_DESIGN S8 裁决砍出 v0.2，本文不含其集成（见 §0.1 P9）。
> **上游事实唯一来源**: 2026-06-10 B4 前置调研（V免签 = szvone/vmqphp d5c8c3f V1.13 + szvone/Vmq f0b0f29 V1.6.1 + VmqApk 2867df1 源码级；BTCPay = v2.3.9 Greenfield v1 + Tether USDt 插件 0.6.0；DeepSeek = api-docs.deepseek.com 2026-06-10 当日）。调研标 uncertain 的项本文以 **⚠️待装机验证** 显式标注，不冒充已证事实。
> **权威声明**: 三家外部系统的 adapter 出入站契约、payment_db schema 增量、provider_poll_reconciler、迟到支付处置，**一切以本文为准**；与 `services/payment/tech_design.md`、`TECH_DESIGN.md §4`、`PRICING_AND_BILLING.md §2/§4`、`ddd/glossary` 旧文冲突处以本文为准（回写清单见 §7，属 B4 后续批次，本文不改任何现有文件）。事件 wire 形态遵循 `eng_spec/event_wire_spec.md` §0/§5（E9-E12 payload 以彼为准；E12 kind 闭集扩展见 §7 回写行）。
> 中文讨论 · 英文 code/spec · 金额一律 decimal 字符串（禁 float）。

---

## 0. 裁决总览（P1-P9 · 站主已授权的默认裁决）

### 0.1 裁决表

| # | 裁决 | 一句话内容 | 落实节 | 关闭 gap |
|---|---|---|---|---|
| **P1** | **CNY 尾数收口（终裁）** | 商户**不预分配** CNY 尾数。createOrder 传业务原价 `price`，以响应的 **`reallyPrice` 作为 `expected_amount`** 登记 amount_lock 并展示给用户（错位由 V免签服务端 tmp_price 表自动 ±0.01 完成，payQf 配置）。TECH_DESIGN §4.1 / glossary AmountLock 旧文「商户 +0.01..0.99 预分配」**作废**。USDT 轨维持我方分配 δ∈0.000001..0.000999（6dp）。`amount_locks` 增 `currency` 列（CHECK IN ('CNY','USDT')），EXCLUDE 约束改 `(currency, locked_amount)` 复合；增 `released_at` 列，δ 槽释放后 **24h 宽限期内不复用**（分配查询排除）。**CNY 金额锁仅 V免签(VMQ) 轨插入**；官方 微信支付/BTCPay/BSC 轨以 out_trade_no/invoice/链上地址 区分订单不加锁（修复 2026-06-13，§4.1） | §1.1/§1.7/§4.1 | G-47 |
| **P2** | **V免签匹配键** | notify 验签 `md5(payId+param+type+price+reallyPrice+key)`（取 query **原始字面量**拼接，绝不 parse 后重格式化）→ **按 `payId` 反查 intent**（`payment_intents.provider_ref` 存我方 payId）→ decimal 比较 `reallyPrice == expected_amount` → settle-once；不等 → mismatched quarantine。`payId = "<intent_id>-<attempt>"`（createOrder 无幂等，重试必须换 payId，attempt 从 1 递增） | §1.5/§1.7 | G-47/G-50 |
| **P3** | **notify 无重试的兜底** | V免签 notify **根本没有自动重试**（调研实锤），webhook 处理失败不再依赖上游重投。payment 新增 **provider_poll_reconciler** 后台任务（30s 周期）：扫 `state∈{created,processing}` 的 intents——CNY 走 `GET /getOrder?orderId=`，state∈{1,2} 即按同一 settle-once 路径入账；USDT 走 GET invoice 查 Settled。webhook 与轮询**双路汇聚同一幂等点**；notify 返回非 success 仅 log+metric | §5 | G-46/G-34/G-20 |
| **P4** | **迟到支付** | CNY: intent TTL = V免签 `timeOut`（createOrder 响应字段，默认 5min，存 `intent.expires_at`）；过期后 V免签订单同步过期（码失效），用户再付款会成为 V免签侧「**无订单转账**」记录、**不会回调**——只能人工对账（runbook §6.1）。closeOrder 为可选降级操作（PHP 版路由缺失，失败仅 log）。USDT: invoice `expirationMinutes` = intent TTL = **30min**；BTCPay 过期后到账（PaidLate）由 poller 识别 → `quarantine(late_after_expire)` | §1.3/§2.4/§4.4/§6 | G-19/G-52 |
| **P5** | **provider 外呼失败** | CreateIntent 链：本地 tx 建 intent(`created`, 无 provider_ref) → **tx 外**调 provider 开票 → 成功回写 provider_ref+pay_info；失败（超时/5xx/code=-1）→ intent 置 **`failed_provision`**（新枚举值）+ 释放 amount_lock + 对 commerce 返回 **503 `ProviderUnavailable`** → 下单接口对客户 503，order 留 placed 由既有 expire sweep 收尾，客户重新下单。V免签「监控端状态异常，请检查」msg 识别为**通道不可用**（同 503），不是参数错。重试纪律：同 intent 重试**不复用 payId** | §1.7/§4.2 | G-41 |
| **P6** | **热钱包记账** | `hot_wallet_ledger` 增 `kind` 列 CHECK IN ('deposit','payout')（入金人工登记 deposit 行）。payout preflight = `SUM(delta) − SUM(in-flight payouts: requested/signing/broadcast 的 amount) >= 请求额`，否则 `ErrInsufficientHotWallet`；preflight SQL 见 §4.3 | §4.3 | G-21 |
| **P7** | **DeepSeek relay 契约** | base `https://api.deepseek.com`、`POST /chat/completions`、Bearer key 池；model id / 价卡 / usage 字段 / 429 语义全部取自 2026-06-10 调研 facts；`cost_usd` = usage 各分段 × 价卡（cache hit/miss 分列），落 `forge_steps.detail`；key 池 v0.2 默认 **2 把异源 key**、`RELAY_MAX_INFLIGHT_PER_KEY=4`（占位可调）；429 换 key / 5xx 同 key 退避 / 全池耗尽 → `escalate(llm_unavailable)`（维持 SYSTEM_DESIGN 既有行为设计） | §3 | G-51 |
| **P8** | **BTCPay 字段级契约** | invoice 创建参数（`currency:"USD"` 字面值、`paymentMethods:["USDT-TRON"]`、`expirationMinutes:30`、`metadata.orderId=order_no`）、webhook 注册 + `BTCPay-Sig` HMAC、事件处理矩阵（Settled→settle；Expired/Invalid→expire；ReceivedPayment/Processing→记 processing；PaidPartial/PaidOver→poller 取实付金额→quarantine(underpay/overpay)）——全部取自调研 facts；facts 标 uncertain 的项标 ⚠️待装机验证 | §2 | G-49 |
| **P9** | **微信 OAuth** | **砍出 v0.2**（SECURITY_DESIGN S8 已裁决：个人主体拿不到网站应用资质；`identities.provider` CHECK 保留 'wechat' 枚举，P1 启用零迁移）。本 spec 不含微信 OAuth 集成 | — | G-67 |

### 0.2 站主可改项（占位参数 · 默认值即本文写入值，改动不破坏契约）

| 参数 | 默认值 | 所在节 | 备注 |
|---|---|---|---|
| `PROVIDER_POLL_INTERVAL` | 30s | §5.1 | 轮询周期 |
| `AMOUNT_LOCK_GRACE` | 24h | §4.1 | δ 槽释放后不复用宽限期；与 BTCPay monitoringExpiration 默认 1440min 对齐 |
| USDT invoice `expirationMinutes` | 30 | §2.2 | = USDT intent TTL |
| BTCPay `speedPolicy` | `LowMediumSpeed`（TRON ≥12 块 ≈36s） | §2.2 | 可改 MediumSpeed（≥6 块） |
| CNY intent TTL | 随 V免签 `timeOut`（后台 close 配置，默认 5min） | §1.1 | 改 V免签后台即生效，payment 侧不另设常量 |
| createOrder 请求内重试次数 | 1（仅 retryable 错误，换 payId） | §1.7 | |
| DeepSeek 默认 model | `deepseek-v4-flash` | §3.2 | |
| DeepSeek key 池 | 2 把**异源**（不同账号）key | §3.4 | 同账号多 key 不扩容（上游账号级并发限制） |
| `RELAY_MAX_INFLIGHT_PER_KEY` | 4 | §3.4 | 本地保守闸，非上游硬限 |
| DeepSeek 5xx 退避 | 1s/2s/4s，cap 30s，同 key 最多 3 次 | §3.5 | |
| DeepSeek 价卡 | §3.2 表（2026-06-10 官方价） | §3.2 | **配置化**（versioned price card），上线前复查 pricing 页 |

### 0.3 本文作废/修正的既有描述（调研事实推翻项 · 与 §7 回写矩阵对应）

| # | 旧文 | 旧说法 | 事实/裁决 |
|---|---|---|---|
| X1 | TECH_DESIGN §4.1 / glossary AmountLock / external_systems.mmd / ENGINEERING_LOGIC | 商户为 V免签轨预分配 +0.01..0.99 CNY 尾数 | **作废**。V免签服务端 tmp_price 表自动错位，商户传原价、以 reallyPrice 为准（P1） |
| X2 | payment L3 §2.1/§5.1、TECH_DESIGN §4.1 隐含 | 「不返回 success → V免签 server 会重投」 | **错误**。两版服务端源码均无自动重试；不返 success 仅置订单 state=2，永不再通知。兜底 = §5 poller |
| X3 | payment L3 §2.1 / api_spec §3.1 / SCOPE §3.4 | `POST /webhooks/wechat` | **方法错误**。V免签 notify 是 **GET**（query string 传参）。路由必须接受 GET（见 §1.5） |
| X4 | TECH_DESIGN §4.1 | 「必须返回字面量 success（UTF-8，非 200）」 | 措辞误导。事实：必须 **HTTP 200 且响应体精确等于小写 `success`**（无 BOM/空白/引号/JSON） |
| X5 | TECH_DESIGN §4.1 | 「金额必须带小数，整数会签名错误」 | 调研未证实「整数报错」。真正的坑：**签名必须用与请求/回调完全相同的字符串字面量**。本文保留 2dp 格式纪律（§1.1），但归因更正 |
| X6 | TECH_DESIGN §4.2 | 「InvoiceSettled(达确认数，默认 1)」 | **错误**。TRON 插件 speedPolicy 重映射：HighSpeed≥2 / MediumSpeed≥6 / LowMediumSpeed≥12 / LowSpeed≥20 个 TRON 块；无「默认 1」 |
| X7 | payment L3 §4.2 IN 表 | 「InvoiceSettled{invoiceId, metadata.orderId, amount}」 | **payload 无 amount 字段**，也无发票整体 status。实付金额必须回查 `GET /api/v1/stores/{sid}/invoices/{id}`（§2.5） |
| X8 | payment L3 §6.2 图 | USDT 确认数由 payment 自查阈值判定 | **不可行**。Greenfield payments 输出无数字确认数字段；确认判定信 BTCPay speedPolicy（Settled 即达标），payment 不自查链 |
| X9 | PRICING §4 图 | 「poll TronGrid 监听入账」直连链监听 | **废弃**。USDT 入账统一走 BTCPay invoice webhook + §5 poller 双路；payment 不直连 TronGrid 监听入账（payout 轨除外） |
| X10 | PRICING §2 图 | 微信 settle 条件「金额=N」 | 改为 `reallyPrice == expected_amount`（expected_amount 即登记的 reallyPrice，可能 ≠ N） |
| X11 | FORGE_RUNTIME / agent_wind | model id 「deepseek-chat」（不动 R1） | 旧别名 **2026-07-24 15:59 UTC 停用**。新代码一律用 `deepseek-v4-flash` / `deepseek-v4-pro`（§3.2） |
| X12 | SYSTEM_DESIGN L74 隐含 | 多 key relay 按 per-key 配额调度 | DeepSeek 并发限制是**账号级**（与用哪把 key 无关）。同账号多 key 不扩容；扩容必须**异源**（不同账号）key（§3.4） |
| X13 | payment L3 §1.2/§3.1 | mismatch_kind 闭集 {underpay, overpay, wrong_slot}；expired/mismatched 为吸收终态 | 扩 `late_after_expire`；新增合法边 `expired|failed_provision → mismatched(late_after_expire)`（§4.4）。SYSTEM_DESIGN L116 的一行政策由此落地 |
| X14 | backend_eng_spec §4.4 | create_intent 外部 IO = none | **自相矛盾已裁决**：createOrder/开票为 `per_external_call`（tx 外），失败路径 = P5（§1.7） |

---

## 1. V免签 adapter 完整契约（`wechat_vmq` · WeChatProvider）

> 事实基线：szvone/vmqphp **V1.13**（commit d5c8c3f，ThinkPHP5.1+MySQL，2020 年后停止维护）；Java 版 szvone/Vmq V1.6.1 行为差异处逐条标注。官方 API 文档 = 部署实例的 `/api.html`（与控制器源码一致）。⚠️ 若实际对接的是 vmqphp **fork**（魔改版可能加了通知重试/改签名字段），本节 notify/appPush 部分需重新核对——装机后先打 `/api.html` 比对。

### 1.0 配置与通用约定

| 配置项 | env | 说明 |
|---|---|---|
| 部署地址 | `VMQ_BASE_URL` | 如 `https://vmq.example.com`（已存在于 platform config.go） |
| 通讯密钥 | `VMQ_KEY` | V免签后台「系统设置」生成；唯一共享秘密；绝不入库/日志/前端。⚠️ handoffs.md 用名 `VMQ_COMM_KEY`，以骨架 `VMQ_KEY` 为准（§7 回写） |
| 回调地址 | `PUBLIC_BASE_URL` + `/webhooks/wechat` | 经 createOrder `notifyUrl` 参数逐单下发（覆盖后台配置，不参与签名） |

通用约定（全部接口适用）：
1. **HTTP 状态码恒为 200**，成败看响应体 `code`：`1`=成功，`-1`=失败（`msg` 为中文原因）。
2. 所有 md5 输出为 **32 位小写 hex**；拼接**无分隔符、无 URL 编码**。
3. 响应 `data` 内数值字段类型不稳定（PHP 回显字符串 / Java 出 number）——Go 解码见 §1.6。
4. 金额格式纪律：CNY 金额一律以**恰好两位小数**的字符串构造（`"600.00"`），签名拼接与请求参数用**同一字面量**。

### 1.1 出站 `createOrder`（开单）

- **URL**: `POST {VMQ_BASE_URL}/createOrder`（`application/x-www-form-urlencoded`；GET/POST 均可，锁 POST 以免 sign/price 进反代日志）。
- **参数**：

| 参数 | 必传 | 取值（windborne 锁定） |
|---|---|---|
| `payId` | ✓ | `"<intent_id>-<attempt>"`（P2；attempt 从 1 递增，**重试必须换新 payId**——payId 重复报「商户订单号已存在」且 PHP 版此检查发生在 tmp_price 占位之后**不释放占位**，复用会自我 DoS） |
| `type` | ✓ | `1`（微信）。其余值报错 |
| `price` | ✓ | 业务原价，2dp 字符串字面量（如 `"600.00"`）。**不预加尾数**（P1） |
| `sign` | ✓ | `md5(payId + param + type + price + VMQ_KEY)`——纯字符串顺序拼接；`param` 未传按空串参与 |
| `param` | — | **不传**（空串参与签名；回调会原样带回，匹配键是 payId 不需要它） |
| `isHtml` | — | `0`（固定走 JSON；isHtml=1 返回 HTML 跳转脚本，机器对接不可用） |
| `notifyUrl` | — | `{PUBLIC_BASE_URL}/webhooks/wechat`（逐单覆盖；不参与签名） |
| `returnUrl` | — | 不传（同步跳转仅展示用，业务只信 notify/getOrder） |

- **成功响应** `{"code":1,"msg":"成功","data":{...}}`，data 字段（adapter 必取项加粗）：

| 字段 | 类型（弱） | 说明 |
|---|---|---|
| `payId` | string | 回显商户订单号 |
| **`orderId`** | string | 云端订单号（18 位数字串，按不透明 string 处理，存 `provider_order_id`；getOrder/closeOrder 凭它） |
| `payType` | number\|string | 1/2 |
| `price` | number\|string | 回显原价 |
| **`reallyPrice`** | number\|string | **实际应付金额**——V免签服务端 tmp_price 占位锁对并发同价订单自动 ±0.01 错位（payQf=1 递增/2 递减；PHP 版内部以分整数运算、最多尝试 10 个金额、全占用报「订单超出负荷，请稍后重试」）。**登记为 `expected_amount` + amount_lock(currency='CNY') + 展示给用户**（P1） |
| **`payUrl`** | string | 收款二维码内容字符串（商户自行渲染二维码），入 `pay_info.qr` |
| `isAuto` | number\|string | `0`=固定金额码扫码自动带金额；`1`=通用收款码**需用户手动输金额**（输错 → V免签侧「无订单转账」，不会回调——运营上尽量配固定金额码，残留风险记 §6.1） |
| `state` | number | 恒 0 |
| **`timeOut`** | number\|string | 订单有效期（分钟，后台 close 配置默认 5）。`intent.expires_at = data.date + timeOut*60s`（P4：CNY intent TTL 与 V免签同源，**不另设常量**） |
| `date` | number | 订单创建 10 位 unix 秒 |

- **失败响应** `code=-1`，`msg` 处置矩阵：

| msg | 分类 | 处置 |
|---|---|---|
| `监控端状态异常，请检查` | **通道不可用**（监控 App 掉线，PHP 版 jkstate!=1 直接拒单） | 同 503：不重试，走 P5 失败路径 + 触发 `vmq_monitor_down` 告警面 |
| `订单超出负荷，请稍后重试` | retryable busy（tmp_price 10 槽全占） | 请求内可重试 1 次（换 payId）；仍失败走 P5 |
| `商户订单号已存在` | payId 撞（不应发生） | **绝不原 payId 重试**；attempt+1 换 payId 重试 1 次 |
| `签名错误` / `请传入商户订单号` / `支付方式错误…` | 参数/配置错 | 不重试；P5 失败路径 + page 告警（密钥配错属事故） |
| 网络超时 / 非 200 / 响应不可解析 | retryable | 请求内重试 1 次（换 payId）；注意**超时不代表订单未建成**（V免签侧可能已建单），残留由 §1.7-(d) 兜 |

### 1.2 出站 `getOrder`（轮询首选 · §5 poller 用）

- **URL**: `GET {VMQ_BASE_URL}/getOrder?orderId={provider_order_id}`——参数仅 orderId，**无需签名**。
- 成功 `data` 与 createOrder 同构，其中 `state` 为当前真实状态；订单不存在 → `code=-1, msg="云端订单编号不存在"`。
- **state 枚举（判定铁律）**：`-1`=过期/已关闭，`0`=等待支付，`1`=支付成功且通知成功，`2`=**支付成功但通知失败**。「已收款」判定必须是 `state==1 || state==2`——state=2 不是失败单，是钱已到但 notify 没送达（poller 的主要猎物）。
- （`checkOrder` 接口存在但语义为收银台轮询、data 是 returnUrl 字符串，adapter **不用**。）

### 1.3 出站 `closeOrder`（可选降级 · P4）

- **URL**: `GET/POST {VMQ_BASE_URL}/closeOrder`，参数 `orderId` + `sign = md5(orderId + VMQ_KEY)`。
- 仅 state=0 可关；成功置 state=-1 并释放 tmp_price 占位；已支付/已关 → `订单状态不允许关闭`。
- **重大坑**：PHP 版 V1.13 `route/route.php` **未注册** closeOrder 路由（方法在控制器里存在），直连 `/closeOrder` 预期 404/模块不存在；Java 版正常。⚠️待装机验证（静态分析结论，未实跑）。
- **adapter 行为（锁定）**：best-effort——先试 `/closeOrder`，404 再试 `/index/index/closeOrder`；任何失败**仅 log + metric（`vmq_close_order_fail_total`），绝不影响主流程**（订单反正会被 V免签 timeOut 过期清理：closeEndOrder 例程内联触发 + 官方要求 crontab ≥1min 一次兜底；Java 版 30s 定时自清）。
- 调用时机：intent 过期 sweep（CNY 轨）与 failed_provision（拿到了 orderId 的场景）时各发一次。

### 1.4 出站 `getState`（监控端预检/健康检查）

- **URL**: `GET {VMQ_BASE_URL}/getState?t={unix时间戳}&sign={md5(t + VMQ_KEY)}`（t 无新鲜度校验，秒/毫秒均可）。
- 成功 `data`：`lastpay`（最后监控到支付时间戳）、`lastheart`（最后心跳时间戳）、状态字段（`1`=在线 `0`=掉线 `-1`=从未绑定）。
- **坑 1**：状态字段名 PHP 版 = `jkstate`，Java 版及官方文档 = `state`——**两个 key 都要兜**（⚠️待装机验证以目标版本为准）。
- **坑 2**：时间戳单位 PHP=10 位秒 / Java=13 位毫秒——按位数自适应。
- 掉线判定阈值（服务端）：`now - lastheart > 60s`（心跳 30s 一发，连丢 2 个判掉线）。掉线 ⇒ PHP 版 createOrder 直接拒单。
- **用途（锁定）**：(a) payment `/healthz` 的可选下游探针；(b) **`vmq_monitor_down` 告警的数据源**——payment 内置 60s 周期 getState 探测，导出 gauge `vmq_monitor_state`（1/0/-1），告警 `vmq_monitor_state != 1`（替代旧文凭空的 `up{job="vmq_monitor"}` 抓取目标，关 G-50 附带项）；(c) createOrder 前不强制预检（拒单 msg 已可识别，少一次 RTT）。

### 1.5 入站 notify（webhook · **GET**）

- **路由**: `GET {PUBLIC_BASE_URL}/webhooks/wechat`（X3：旧文 POST 作废；gateway 直通 raw query 不重写）。V免签以 curl GET 发起（UA 伪装 iPhone MicroMessenger，超时 60s），参数追加在 query string。
- **参数**: `payId, param, type, price, reallyPrice, sign`。
- **验签（铁律）**: `sign == md5(payId + param + type + price + reallyPrice + VMQ_KEY)`，顺序固定。**直接取 query 原始字面量参与拼接，绝不 parse 成 float 再格式化**（P2）——数值格式陷阱见 §1.6。验签失败：不改任何行、不出 outbox，log + `webhook_sig_invalid_total{provider="wechat_vmq"}`，返回 body `"fail"`。
- **处理链（验签通过后）**：
  1. 按 `payId` 反查 intent：`SELECT ... FROM payment_intents WHERE provider = 'wechat_vmq' AND provider_ref = $payId FOR UPDATE`（P2）。查无 → log+alert（payId 是我方生成，查无属事故级），返 `"fail"`。
  2. `paid := decimal(reallyPrice原始字符串)`，进入 §5.5 **统一 settle-once 汇聚点** `applyProviderPaid(intent, paid, source="webhook")`。
  3. 汇聚点返回 settled（含幂等 no-op）→ **HTTP 200 + 响应体精确小写 `success`**（X4：无 BOM/空白/引号/JSON；Content-Type 随意，正文精确匹配）。返回 quarantine/terminal 异常 → 返 `"fail"` + log + metric——**不依赖重投**（V免签没有重投，X2），恢复路径 = §5 poller。
- **幂等**：notify 可能因后台人工「补单」（`POST /admin/setBd`）重复打到——settle-once 已兜，重复回调返回 `success` 幂等 no-op。
- CNY 轨 quarantine 说明：V免签服务端本就按 `really_price+type+state=0` 匹配到账，理论上 notify 到达即金额相符；`reallyPrice != expected_amount` 只会出现在 V免签侧调价竞态/fork 魔改/我方登记错位——quarantine 是 defense-in-depth，不是常态路径。用户实付金额对不上任何待支付订单时 V免签插入 `pay_id="无订单转账"` 的 state=1 记录、**不触发任何回调**——人工对账见 §6.1。

### 1.6 数值格式陷阱 + Go 解码注意（json.Number）

- **notify 字面量差异（验签必读）**：`price/reallyPrice` 字符串格式两版不一致——PHP 版用 DB double 原值拼接，整数金额丢尾零（`1.00 → "1"`、`0.10 → "0.1"`）；Java 版 `Double.toString`（`1.00 → "1.0"`）。但两版 sign 都用 URL 里那个字面量算——所以验签**只能用原始 query 字符串**；金额比对则一律转 decimal 数值比较（`"0.1" == 0.10`）。
- **同步回调格式再不同**：checkOrder 拼 returnUrl 时 PHP 用 `number_format` 强制 2dp——同一字段三种格式并存，再次证明「字面量验签 + decimal 比对」是唯一正确姿势。
- **createOrder/getOrder 响应解码**：`price/reallyPrice/payType/timeOut` 在 Java 版为 number、PHP 版为 string（reallyPrice 来自 bcdiv 恒为 `"0.10"` 型字符串；⚠️ PHP 回显字段类型为静态分析推断未实跑，官方 api.html 示例疑似取自 Java 输出）。**Go struct 这些字段一律声明 `json.Number`**（或自定义弱类型 Unmarshaler 兼容 string/number 双形）：

```go
type vmqOrderData struct {
    PayId       string      `json:"payId"`
    OrderId     string      `json:"orderId"`
    PayType     json.Number `json:"payType"`
    Price       json.Number `json:"price"`
    ReallyPrice json.Number `json:"reallyPrice"`
    PayUrl      string      `json:"payUrl"`
    IsAuto      json.Number `json:"isAuto"`
    State       json.Number `json:"state"`
    TimeOut     json.Number `json:"timeOut"`
    Date        json.Number `json:"date"`
}
// decoder: json.NewDecoder(r).UseNumber()；金额经 decimal.NewFromString(n.String()) 进 Money VO
```

### 1.7 CNY 轨 CreateIntent 全链路（P1+P2+P5 落地 · 关 G-41/G-47）

```
(a) tx1 [serializable]:
      INSERT payment_intents(state='created', provider='wechat_vmq', order_no,
                             expected_amount=price(2dp 暂值), expires_at=now()+5min(暂值),
                             provider_ref=NULL, provision_attempts=0)
      （CNY 此时不建 amount_lock——expected 由 reallyPrice 决定，见 (c)）
(b) tx 外 [per_external_call · X14]:
      attempt := provision_attempts+1; payId := fmt.Sprintf("%s-%d", intent_id, attempt)
      resp := vmq.createOrder(payId, type=1, price, isHtml=0, notifyUrl)
      retryable 失败（超时/订单超出负荷/payId 已存在）→ attempt+1 换新 payId 原地重试 1 次
(c) 成功 → tx2 [serializable]:
      UPDATE intent SET state='processing', provider_ref=payId,
             provider_order_id=resp.orderId,
             expected_amount=decimal(resp.reallyPrice),
             expires_at=to_timestamptz(resp.date)+resp.timeOut*60s,
             pay_info=jsonb{pay_amount: resp.reallyPrice(2dp 字面量), qr: resp.payUrl,
                            is_auto: resp.isAuto,
                            expires_at: to_timestamptz(resp.date)+resp.timeOut*60s},
             provision_attempts=attempt
      仅 V免签(VMQ) 轨：INSERT amount_locks(intent_id, currency='CNY', locked_amount=reallyPrice,
                          state='held', expires_at=intent.expires_at)
      （官方 微信支付 Native 轨跳过此锁：out_trade_no 已唯一区分订单，无金额尾差消歧需求，
            故同金额并发待支付订单互不冲突；release/sweep 对无锁订单天然幂等）
      INSERT outbox(PaymentIntentCreated{intent_id, order_no, provider, expected_amount, expires_at})
      → 201 {intent_id, provider_ref, pay_info, expires_at}
      （EXCLUDE 冲突＝V免签全局唯一性与本地锁罕见漂移 → 视同 (d) 失败，且 best-effort closeOrder）
(d) 失败（重试耗尽 / 不可重试 msg / tx2 冲突）→ tx2' [serializable]:
      UPDATE intent SET state='failed_provision', provision_attempts=attempt
      （已有 held lock 则 release：state='released', released_at=now()）
      → 对 commerce 503 {error:{code:"ProviderUnavailable"}}
      commerce → 对客户 503；order 留 placed，由 commerce 既有 expire sweep 收尾；客户重新下单
      残留：createOrder 超时但 V免签侧实际建单成功 → 用户不会见到该码（503 已拦），订单由
      V免签 timeOut 自过期；若极端情况下被支付 → notify 按 payId 命中 failed_provision intent
      → 汇聚点转 quarantine(late_after_expire)（§5.5 规则 R3），不静默丢钱
```

- **pay_info 组装（✅已裁决 2026-06-11 前端收口波 B2）**：统一形 `{pay_amount, qr?|checkout_link?, is_auto?, expires_at}`（api_spec §2 B1 同源）。CNY 轨 = `{pay_amount: reallyPrice(2dp 字面量), qr: payUrl, is_auto, expires_at: date+timeOut*60s}`；USDT 轨 = `{pay_amount: expected(base+δ, 6dp), checkout_link, expires_at: invoice expirationTime}`。`pay_amount` 为用户应付精确额单源；**commerce 读端点（`GET /v1/orders/:order_no`）在 order `status=placed` 时透传本 pay_info**（经 `orders.pay_info` jsonb 缓存，commerce L3 §2.1 / migration_plan §2.2）。
- `PaymentIntentCreated` 事件**移至 tx2 发出**（payload 才含最终 expected_amount/expires_at；回写 payment L3 §4.1，见 §7）。
- USDT 轨同链路，差异：(a) tx1 内完成 δ 分配 + `amount_locks(currency='USDT')`（分配查询含 24h 宽限排除，见 §4.1）、expected=base+δ 定稿；(b) 调 BTCPay 开票（§2.2）；(c) 回写 `provider_ref=invoiceId`、`pay_info={pay_amount: expected(base+δ, 6dp), checkout_link, expires_at}`（✅B2）、`expires_at=invoice.expirationTime`；(d) 失败释放 δ 槽（`released_at=now()`，24h 内不复用）。
- **重试纪律（全轨）**：同 intent 任何重试不复用 payId；BTCPay 开票无此问题（可传幂等性自然由 orderId metadata 对账兜底），但同样不在 tx 内重试。
- **USDT 整数取整（✅站主裁决 2026-06-13，关联充值自填金额改造）**：USDT 应付**基数取整为整数 U** = `floor(rmb / FX)`（FX=6；夹 1 U 下限），渲染为 6dp（如 `833.000000`）以便叠加 δ。规则单源 = `backend/internal/shared/pricing.USDTPayableU`，`payment/domain.USDTBase` 委托之；TRON（BTCPay）与 BSC（自建 watcher）两轨共用同一基数函数。**δ 唯一性在整数基数上不变**：`expected = 整数基数 + δ`（δ∈1..999 µU，占 µU 小数位，如 `833.000123`），`amount_locks(currency='USDT')` 池与 24h 宽限纪律（§4.1）完全照旧。整数化后更多不同 ¥ 金额会落到同一整数基数（如 ¥4998/¥4999/¥5000→833 U），碰撞增多但每基数 999 槽足够，且匹配键已是 invoiceId/provider_ref 精确反查（P2/§5），金额仅作 settle 前校验与人工取证；**到账积分按人民币额×折扣算，与 USDT 取整无关**。

---

## 2. BTCPay adapter（`usdt_btcpay` · BTCPayProvider）

> 事实基线：BTCPay Server **v2.3.9**（2026-04-24）+ Greenfield API v1 + Tether 官方插件 **BTCPayServer.Plugins.USDt 0.6.0**（2026-04-28，'Tether USDt'，要求 BTCPay 2.x 新 PaymentMethodId 体系；⚠️ 0.6.x 兼容的 BTCPay 版本边界官方未明示，装机按 2.3.x 线）。

### 2.1 前置与配置

| 项 | 值 | 备注 |
|---|---|---|
| 插件 | Server Settings → Plugins 安装 'Tether USDt' 后重启 | 支持 TRON/Ethereum/Polygon 三链 |
| PaymentMethodId | **`"USDT-TRON"`**（全大写连字符；构造规则 `{CURRENCY}-{CHAIN}` ToUpperInvariant） | 不要用 `USDT_TRC20`/`TRON_USDT` 等写法 |
| 收款模型 | **静态地址池**（非 HD 派生）：店铺配 `Addresses: string[]`，每张 New/Processing 发票独占一个地址；**池耗尽时新发票拿不到 USDT-TRON 支付方式** | 运维：预配足量 T 地址 + 监控占用率（`GET /api/v1/stores/{sid}/tronUSDtlike/USDT-TRON` 插件自带端点）。地址池走 **UI 配置**（⚠️ 经 `PUT .../payment-methods/USDT-TRON` 写 config 的 JSON 字段名未在官方 schema 中找到，待装机验证，UI 可绕开） |
| 链参数 | TRON 主网 USDT 合约 `TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t`；JSON-RPC `https://api.trongrid.io/jsonrpc`；Nile 测试网合约 `TXLAQ63Xg1NAzckPwKHvzw7CSEmLMEqcdj` | 测试环境用 Nile |
| env | `BTCPAY_URL`（✅键名终裁 config_reference §14 #2，旧名 `BTCPAY_BASE_URL` 作废） / `BTCPAY_STORE_ID` / `BTCPAY_API_KEY` / `BTCPAY_WEBHOOK_SECRET` | API key 权限最小集：`btcpay.store.cancreateinvoice` + `btcpay.store.canviewinvoices`（回查）+（bootstrap 一次性）`btcpay.store.webhooks.canmodifywebhooks` |
| 鉴权头 | `Authorization: token {BTCPAY_API_KEY}` | 注意是 `token` 不是 `Bearer` |

### 2.2 invoice 创建（开票）

`POST {BTCPAY_URL}/api/v1/stores/{BTCPAY_STORE_ID}/invoices`（✅键名终裁 config_reference §14 #2）

```json
{
  "amount": "<expected_amount, 6dp decimal string, 如 \"100.000123\">",
  "currency": "USD",
  "metadata": { "orderId": "<order_no>", "intentId": "<intent_id>" },
  "checkout": {
    "paymentMethods": ["USDT-TRON"],
    "defaultPaymentMethod": "USDT-TRON",
    "expirationMinutes": 30,
    "speedPolicy": "LowMediumSpeed"
  }
}
```

- **`currency: "USD"`（锁定）**：插件 TRON 主网汇率规则硬编码 `USDt_USD = 1`——USD 计价发票 1:1 折算应付 USDT 数量，**无外部汇率源介入**，金额即键成立。⚠️ 直接传 `"USDT"`/`"USDt"` 理论可行（插件注册了货币代码 USDt, divisibility=6）但官方未演示——**待装机验证**，验证通过可切换；v0.2 锁 USD。
- `amount` **必传**（缺省会变 top-up 发票，任何到账都算全额——绝对禁止）。
- `expirationMinutes: 30` = USDT intent TTL（P4；店铺级默认 15min/900s 被逐票覆盖，不依赖店铺设置）。`monitoringMinutes` 不传（店铺默认 1440min=24h，与 §4.1 δ 宽限期对齐）。
- `speedPolicy`：TRON 插件重映射（X6）`HighSpeed≥2 / MediumSpeed≥6 / LowMediumSpeed≥12 / LowSpeed≥20` 块（3s/块 ≈ 6s/18s/36s/60s）。锁 `LowMediumSpeed`（站主可改 §0.2）。`paymentTolerance` 不传（默认 0，精确匹配铁律）。
- 响应必取：`id`（→`provider_ref`）、`checkoutLink`（→`pay_info.checkout_link`，直接跳给用户的托管收银台）、`expirationTime`（Unix 秒 →`expires_at`）。
- **pay_info 组装（✅已裁决 B2，与 §1.7 同源）**：USDT 轨 `pay_info = {pay_amount: expected_amount(base+δ, 6dp 字符串), checkout_link: checkoutLink, expires_at: expirationTime}`——`pay_amount` 为用户应付精确额单源（前端不得以 `order.amount` 标价付款，否则少付 δ）；commerce 读端点在 order placed 态透传（api_spec §2 B1）。
- 失败语义：400 ValidationProblemDetails / 403 权限——全部按 P5 失败路径（`failed_provision` + 释放 δ + 503）。

### 2.3 webhook 注册与验签

- **注册（bootstrap 一次性，脚本或手工）**：`POST /api/v1/stores/{sid}/webhooks`，body `{"url":"{PUBLIC_BASE_URL}/webhooks/usdt","automaticRedelivery":true,"authorizedEvents":{"everything":true}}`。
  - `everything:true` 的理由：`InvoicePaidAfterExpiration`/`InvoiceExpiredPaidPartial` 两事件存在于 master 源码但 **swagger specificEvents 枚举未列**（⚠️ v2.3.9 是否已含待装机验证）——全订阅避免漏接，无关事件 handler 忽略。
  - 响应中的 `secret` **仅创建时返回一次**→ 立即落 `BTCPAY_WEBHOOK_SECRET`。
  - BTCPay 侧自动重投：失败后 10s、1min，之后每 10min 最多再 6 次（与 V免签零重试形成对照；但**仍以 §5 poller 为最终兜底**，不赌重投窗口）。
  - 调试面：`GET /api/v1/webhooks/{id}/deliveries`、`.../deliveries/{did}/request`（原始 payload）、`POST .../redeliver`——写入 §6.3 runbook。
- **验签（Go 实现依据，源码 WebhookSender.cs L162-164）**：头 `BTCPay-Sig`，值 `sha256=<hex小写>`；HMAC-SHA256，key=UTF8(secret)，message=**HTTP 请求 raw body 字节**（先验签后 json.Unmarshal，重新序列化必验签失败）：

```go
mac := hmac.New(sha256.New, []byte(secret))
mac.Write(rawBody)
expect := "sha256=" + hex.EncodeToString(mac.Sum(nil))
ok := hmac.Equal([]byte(expect), []byte(r.Header.Get("BTCPay-Sig"))) // constant-time
```

验签失败 → `400` + log + `webhook_sig_invalid_total{provider="usdt_btcpay"}`，不改行。

### 2.4 事件处理矩阵（P8 · 关 G-49 underpay/expired 触发源）

公共 payload 字段：`deliveryId / webhookId / originalDeliveryId / isRedelivery / type / timestamp(Unix秒) / storeId / invoiceId / metadata(含 orderId,intentId)`。**payload 不含发票整体 status，也不含 paid 金额（X7）**——下表「回查」即 §2.5。intent 定位：`provider_ref == invoiceId`（metadata.intentId 作交叉校验）。幂等锚 = 聚合 settle-once（`deliveryId` 仅入日志；`isRedelivery=true` 会重放）。

| webhook type | 附加字段 | 动作 |
|---|---|---|
| `InvoiceCreated` | — | 忽略 |
| `InvoiceReceivedPayment` | `afterExpiration`, `paymentMethodId`, `payment{value,status,destination,...}` | `afterExpiration=false` → intent 记 `processing`（仅状态展示，不结算）。`afterExpiration=true` → 触发 §5.4 迟到路径（等价 poller 提前发现） |
| `InvoiceProcessing` | `overPaid` | intent 记 `processing`；`overPaid=true` 仅 log（结算判定在 Settled） |
| `InvoicePaymentSettled` | 同 ReceivedPayment | 忽略（单笔支付确认，不等于发票结清） |
| `InvoiceSettled` | `manuallyMarked`, `overPaid` | **回查发票** → `paid := paidAmount` → §5.5 汇聚点。`manuallyMarked=true`（operator 在 BTCPay 手工标记，§6.2 流程）同样走汇聚点但 log 标注 |
| `InvoiceExpired` | `partiallyPaid` | `partiallyPaid=false` → intent `Expire()`（幂等，与 TTL sweep 汇聚）。`partiallyPaid=true` → 回查实付 → `Quarantine(paid, "underpay")` |
| `InvoiceExpiredPaidPartial` | — | 同上 underpay 分支（与 InvoiceExpired{partiallyPaid:true} 同时发出，幂等去重）⚠️事件存在性待装机验证 |
| `InvoicePaidAfterExpiration` | — | 回查 → `Quarantine(paid, "late_after_expire")`（§5.4 双路之一）⚠️同上 |
| `InvoiceInvalid` | `manuallyMarked` | 回查实付：`paidAmount>0` → `Quarantine(paid, "underpay")`（确认超时，钱可能部分在途）；`=0` → `Expire()` + alert |

状态机对应（事实）：少付 → status 停 New + additionalStatus=PaidPartial，到期才 Expired（**少付不会发 InvoiceSettled**——这就是 USDT underpay 的真实触发源，旧文「只认 InvoiceSettled」漏掉的整个分支）；超付 → Processing/Settled + PaidOver；过期后足额 → status **保持 Expired** + PaidLate，**不会自动 Settled**，须人工裁决（§6.2）。

### 2.5 invoice 回查（paid 金额与状态的唯一权威来源）

- `GET /api/v1/stores/{sid}/invoices/{invoiceId}` → `status`（New/Processing/Expired/Invalid/Settled）、`additionalStatus`（None/PaidLate/PaidPartial/Marked/Invalid/PaidOver）、**`paidAmount`**（string decimal，发票货币计——currency=USD 且 1:1 即 USDT 数量）、`availableStatusesForManualMarking`。
- 细粒度（quarantine 取证/对账用）：`GET .../invoices/{invoiceId}/payment-methods?onlyAccountedPayments=true` → `due`（**超付为负**）、`totalPaid`、`payments[]{value,status,destination,receivedDate}`、`destination`（本发票独占 T 地址）。
- **确认数**：Greenfield payments 输出无数字确认数字段，插件以 `payment.status` 二值化（达 speedPolicy 阈值→Settled）。「x/19 确认」展示 v0.2 **不做**（⚠️需自查 TRON RPC，descope）。

---

## 2A. 多链 USDT · 自建 BSC 轨（`usdt_bsc` · 2026-06-13 增补）

> 背景：站主需求「USDT 收款支持多链，优先加币安链」。钱包调研实锤（OPEN_ISSUES §7.22 ③）：MetaMask/币安钱包扩展走 EIP-1193 只覆盖 EVM 链，到不了 TRON——「MetaMask 直发 USDT 充值」在 TRON 轨不可行。BTCPay USDt 插件支持 TRON/Ethereum/Polygon，**不支持 BSC**，故 BSC 轨为**自建**：静态地址池 + 链上 watcher（eth_getLogs 轮询），无外部开票系统。TRON 轨（§2）维持 BTCPay 形态不变。

### 2A.1 形态与链抽象

| 维度 | `usdt_btcpay`（TRON，既有） | `usdt_bsc`（本节新增） |
|---|---|---|
| provider 枚举 | `usdt_btcpay` | `usdt_bsc`（DB CHECK 扩枚举，migration payment-0003；未来 ethereum/polygon 沿 `usdt_<chain>` 形扩展） |
| 开票 | BTCPay invoice（外部系统） | **无**——本地分配池地址，唯一外呼 = `eth_blockNumber` 钉 watcher 扫描下界（失败走 P5 failed_provision） |
| 地址 | BTCPay 店铺静态池，每发票独占 | **payment 自管静态池**（env `BSC_USDT_ADDRESSES`），tx1 内独占分配给 in-flight intent（pay_info->>'address' 排除查询 + serializable 隔离）；intent 离开 created/processing 即释放复用；池耗尽 → 同 δ 耗尽 503 busy |
| 金额 | base+δ 6dp，金额即键 | **同一 δ 纪律、同一 amount_locks(currency='USDT') 池**——两轨金额全局互斥，24h 宽限同 §4.1 |
| 入账判定 | BTCPay webhook + poller 双路 | **纯 poller**（provider_poll_reconciler 第三分支）：BEP-20 USDT 合约 `0x55d398…7955`（**18 decimals！TRON USDT 是 6**）Transfer 事件 `eth_getLogs`（topics=[Transfer, *, 池地址]，公共 RPC 分片 ≤2000 块/次），确认数 **15 块**（~45s，`BSC_CONFIRMATIONS` 可调）后计入 |
| 匹配容差 | 0（精确匹配铁律） | 同：地址内确认转账**求和** == expected → settle；> → quarantine(overpay)；< → 等补款至 TTL，过期后由 late watch 收口 quarantine(late_after_expire)，资金不静默丢失 |
| provider_ref | invoiceId | **intent_id**（无供应商侧 id；settle-once 反查键不变形） |
| pay_info | `{pay_amount, checkout_link, expires_at}` | `{pay_amount, address, chain:"bsc", from_block, expires_at}`（from_block = 开单时 tip−10 缓冲，watcher 扫描下界） |
| late watch | §5.2 副面 | 同一副面（谓词扩 `provider IN ('usdt_btcpay','usdt_bsc')`） |
| PaymentSettled 链路 | E10 不变 | **完全复用**——settle-once 汇聚点 §5.5 零改动 |

### 2A.2 金额换算纪律（18 decimals）

- 链上 Transfer `value` 为 18-decimals 原始整数；Go 侧 `FormatUnits(value, 18)` 经 big.Rat 精确转 decimal 字符串（无舍入可能），与 expected（6dp）做 decimal 数值比较（`AmountsEqual`）。**全程禁 float**。
- 前端直付 calldata 反向：`pay_amount`（6dp 字符串）→ `usdtToWei` BigInt 放大 10^18，`transfer(address,uint256)` 手工编码（selector `a9059cbb`）。

### 2A.3 前端收银台（BSC 面板）

- 下单时链选择：USDT → TRON（`usdt_btcpay`）/ BSC（`usdt_bsc`），provider 下单锁定（O5 既有纪律）。
- 收银台 `pay_info.chain == "bsc"` 分支：
  - 检测到 EIP-1193 注入钱包（EIP-6963 发现，复用 `lib/wallet/eip1193.ts`）→「用钱包直接支付」：`wallet_switchEthereumChain(0x38)`（4902 → `wallet_addEthereumChain` 补链再切）→ `eth_sendTransaction{to: USDT 合约, data: transfer(池地址, wei)}`；上链后由既有 3s 订单轮询闭环，前端不等确认。
  - 无钱包 → 池地址 + EIP-681 二维码（`ethereum:<合约>@56/transfer?address=<池地址>&uint256=<wei>`）人工转账兜底。
- 文案警示：仅 BEP-20 网络、精确金额（尾数识别订单）、确认约 45s。

### 2A.4 配置（config_reference §8 同步）

| env | 默认 | 说明 |
|---|---|---|
| `BSC_RPC_URL` | —（**可选**：与地址池都配齐才启用 BSC 轨，prod 不强制） | BSC JSON-RPC 端点（公共 `https://bsc-dataseed.binance.org` 即可，只读 eth_blockNumber/eth_getLogs） |
| `BSC_USDT_ADDRESSES` | — | 静态收款地址池，逗号分隔；**站主自持私钥**，payment 永不碰键 |
| `BSC_USDT_CONTRACT` | `0x55d398326f99059fF775485246999027B3197955` | 主网 BEP-20 USDT；测试网覆写用 |
| `BSC_CONFIRMATIONS` | `15` | 终局确认块数（~45s） |

### 2A.5 运维注记

- 池容量 = 并发 in-flight BSC 订单上限（独占分配）；单用户站 2-3 个地址起步即可，耗尽表现为下单 503 busy（与 δ 耗尽同形）。
- 资金归集：池地址收款后由站主手动转热钱包/冷存，转出**不影响**对账（watcher 只看入账 Transfer 的 to + 区块窗口）。
- 公共 RPC 不可用 → 开单 503（P5）/ watcher 跳过本轮（`provider_poll_error_total{provider="usdt_bsc"}` 既有指标面）；可随时换 `BSC_RPC_URL` 重启。
- 迟到/部分支付收口语义：BSC 轨 underpay 不在 TTL 内单独定性（无发票实体），过期后统一 quarantine(late_after_expire) 由 §6.2 人工裁决——决策矩阵复用，取证数据源改为 bscscan 地址页。

---

## 3. DeepSeek relay 契约（关 G-51）

> 事实基线：api-docs.deepseek.com，**查询日 2026-06-10**。relay 归属 nailforge 执行面（SYSTEM_DESIGN「DeepSeek 多 key relay，wind/fire/earth 共享出口」），本节给 codegen 级契约；行为设计（429 换 key/5xx 退避/耗尽 escalate）维持 SYSTEM_DESIGN 既有，不重裁。

### 3.1 API 契约

- **base_url**: `https://api.deepseek.com`（确定安全；⚠️ `/v1` 路径别名 V3 时代支持、本次未验证，不用）。
- **endpoint**: `POST /chat/completions`，OpenAI ChatCompletions 兼容（可用 OpenAI SDK 改 base_url；另有 Anthropic 兼容端点 `/anthropic`，relay 不用）。
- **鉴权**: `Authorization: Bearer <DEEPSEEK_KEYS 池中一把>`（✅键名终裁 config_reference §14 #9：旧单数名 `DEEPSEEK_API_KEY` 作废，配置键为 `DEEPSEEK_KEYS` 池（§3.4）；单请求鉴权头取池中一把 key）。
- 请求体关键参数：`model`（必）、`messages`（必）、`max_tokens`（**总是显式传**——⚠️缺省默认值官方未明示，仅知上限 384K）、`temperature`(0-2 默认1)、`stream` + `stream_options:{include_usage:true}`（流式要 usage 必传，usage 在末块）、`response_format:{type:"json_object"}`（JSON 模式；防御性约定：prompt 含 "json" 字样 + 足额 max_tokens，⚠️该历史要求 V4 文档未重申，保留）、`thinking:{type:"enabled"|"disabled", reasoning_effort:"high"|"max"}`（V4 双模开关，**默认 enabled**；要确定性快出显式 disabled）、`tools`（≤128）、`stop`（≤16）。`frequency_penalty/presence_penalty` 已 deprecated 传入不生效。
- 响应：thinking 模式下 message 含 **`reasoning_content`**（与 content 同级）——**多轮回传历史必须剥离，否则 400**（worker 拼 messages 时过滤）。`finish_reason ∈ {stop, length, content_filter, tool_calls, insufficient_system_resource}`（最后者按 503 类重试）。流式 SSE 以 `data: [DONE]` 结尾。

### 3.2 模型与价卡（查询日 2026-06-10 · 配置化，上线前复查 pricing 页）

| model id | 规格 | 输入·cache 命中 /M | 输入·cache 未命中 /M | 输出 /M |
|---|---|---|---|---|
| **`deepseek-v4-flash`**（v0.2 默认） | 284B MoE/13B 激活 · 1M ctx · 输出≤384K · 双模式 | $0.0028 / ¥0.02 | $0.14 / ¥1 | $0.28 / ¥2 |
| `deepseek-v4-pro` | 1.6T MoE/49B 激活 · 同上 | $0.003625 / ¥0.025 | ⚠️$0.435 / ¥3 | ⚠️$0.87 / ¥6 |

- ⚠️ pro 价格性质有分歧（第三方称为 75% off 促销价、或已转正）；2026-06-10 官方页实价如上且无促销脚注，OpenRouter 同步——**按当前官方价写入，价卡参数化**（`PRICE_CARD` 配置含 `as_of` 日期），上线前复查。
- 旧别名 `deepseek-chat`→v4-flash 非思考、`deepseek-reasoner`→v4-flash 思考，**2026-07-24 15:59 UTC 彻底停用**——windborne 新代码一律用 v4 id（X11）。
- 上下文硬盘缓存全自动默认开启（命中价 = 未命中 1/50，flash）；缓存 TTL「几小时到几天」⚠️粒度/TTL 模糊。优化纪律：固定 system prompt/few-shot 放消息前缀。

### 3.3 usage 结构与 cost_usd 计算（落 `forge_steps.detail`）

usage 精确结构（**DeepSeek 字段名，非 OpenAI 的 `prompt_tokens_details.cached_tokens`**）：

```json
{
  "prompt_tokens": 0, "completion_tokens": 0, "total_tokens": 0,
  "prompt_cache_hit_tokens": 0, "prompt_cache_miss_tokens": 0,
  "completion_tokens_details": { "reasoning_tokens": 0 }
}
// 不变量: prompt_tokens == prompt_cache_hit_tokens + prompt_cache_miss_tokens
// reasoning_tokens 计入 completion_tokens 按输出价计费
```

**cost_usd 公式（锁定）**：

```
cost_usd = ( prompt_cache_hit_tokens  × P_hit
           + prompt_cache_miss_tokens × P_miss
           + completion_tokens        × P_out ) / 1_000_000
// P_* 取 §3.2 价卡（按请求实际 model id 查表；价卡配置带 as_of 日期）
```

落库形态——`forge_steps.detail.tokens` 由 `{prompt_tokens, completion_tokens, model, cost_usd}` **扩展为**（jsonb 加字段免迁移；回写 nailforge L3 §3.2 / api_spec §5 R7 tokens 形状，见 §7）：

```json
{ "prompt_tokens": 0, "prompt_cache_hit_tokens": 0, "prompt_cache_miss_tokens": 0,
  "completion_tokens": 0, "reasoning_tokens": 0, "model": "deepseek-v4-flash",
  "cost_usd": 0.0, "price_card_as_of": "2026-06-10" }
```

> 毛利核算注：PRICING §0 的「¥0.5/次」是聚合假设；真实成本以本字段累计为准（flash 价卡下典型单锻成本预期显著低于 ¥0.5，留待实测校正 PRICING §8）。

### 3.4 key 池与限流（P7）

- **上游事实**：无 RPM/TPM，按**账号级并发连接数**限流——flash 2500 并发 / pro 500 并发，**与用哪把 key 无关**（"Concurrency limits are calculated at the account level"）。⇒ 同账号多 key **不扩容**（X12）；扩容必须**异源 key**（不同账号），异源同时满足 SYSTEM_DESIGN T1 抗封诉求。429 = 并发超限。可免费申请扩容；请求体可传 `user_id` 做账号内隔离（v0.2 不用）。
- **v0.2 锁定**：key 池 = **2 把异源 key**（不同账号注册）；`RELAY_MAX_INFLIGHT_PER_KEY = 4`（占位可调——这是**本地保守闸**防雪崩，远低于上游 2500，不是上游限制的镜像）；relay 内每 key 一个信号量，调度 least-loaded（在途数最少的 key）。
- 配置：`DEEPSEEK_KEYS`（逗号分隔，序即 key#0,key#1）、`DEEPSEEK_BASE_URL`、`DEEPSEEK_MODEL`（默认 `deepseek-v4-flash`）、`RELAY_MAX_INFLIGHT_PER_KEY`、`PRICE_CARD`。

### 3.5 错误处理矩阵（维持 SYSTEM_DESIGN 行为设计）

| 上游响应 | 含义 | relay 行为 |
|---|---|---|
| 400 Invalid Format | 请求体错（含历史消息带 reasoning_content） | **不重试**，上抛（工程 bug 面） |
| 401 Authentication Fails | key 错 | 不重试；该 key 标记不可用 + page 告警 |
| 402 Insufficient Balance | 该账号余额耗尽 | 不重试；该 key 摘除 + page 告警（充值后恢复） |
| 422 Invalid Parameters | 参数非法 | 不重试，上抛 |
| 429 Rate Limit Reached | 账号并发超限 | **换 key**（least-loaded 另一异源 key）重试；全池都 429 → 排队至本地信号量空闲或超时 |
| 500 Server Error / 503 Server Overloaded / 网络超时 / `finish_reason=insufficient_system_resource` | 上游瞬态 | **同 key 指数退避**重试：1s/2s/4s，cap 30s，最多 3 次 |
| 重试耗尽 / 全池不可用 | — | `escalate(llm_unavailable)`——不计费、不计 reforge（SYSTEM_DESIGN 既有；维持） |

指标：`relay_requests_total{key_idx,code}`、`relay_inflight{key_idx}`、`relay_key_switch_total`、`relay_sem_wait_seconds`、`forge_deepseek_cost_usd`（既有）。扩缩决策表维持 SYSTEM_DESIGN：relay_sem_wait 高 + 429≈0 → 加 worker；429 频发 → 加（异源）key。

---

## 4. payment_db schema 增量（migration `payment-0002` · 全部 up/down）

> 基线 = migration_plan §3（payment-0001：payment_intents/amount_locks/payouts/hot_wallet_ledger/idempotency_keys/outbox）。本节为**增量** DDL，B4 后续批次合并进 migration_plan §3（§7 回写行）。约束名假定 Postgres 对匿名列 CHECK 的默认命名（`<table>_<col>_check`）；若实际名不同以 `\d` 查出的为准。

### 4.1 amount_locks：+currency +released_at，EXCLUDE 改复合（P1 · 关 G-47/G-19 宽限期）

```sql
-- up
ALTER TABLE amount_locks
  ADD COLUMN currency    text NOT NULL DEFAULT 'USDT' CHECK (currency IN ('CNY','USDT')),
  ADD COLUMN released_at timestamptz;                  -- 释放时刻；held 行为 NULL
ALTER TABLE amount_locks ALTER COLUMN currency DROP DEFAULT;  -- DEFAULT 仅为既有行回填
ALTER TABLE amount_locks DROP CONSTRAINT uq_amount_lock_pending;
ALTER TABLE amount_locks ADD CONSTRAINT uq_amount_lock_pending
  EXCLUDE USING gist (currency WITH =, locked_amount WITH =) WHERE (state = 'held');
  -- 需 btree_gist；不可用时退化: CREATE UNIQUE INDEX uq_amount_lock_held
  --   ON amount_locks(currency, locked_amount) WHERE state='held';
CREATE INDEX ix_amount_locks_grace ON amount_locks (currency, locked_amount, released_at)
  WHERE state = 'released';                            -- 宽限期排除查询面
-- down
DROP INDEX ix_amount_locks_grace;
ALTER TABLE amount_locks DROP CONSTRAINT uq_amount_lock_pending;
ALTER TABLE amount_locks ADD CONSTRAINT uq_amount_lock_pending
  EXCLUDE (locked_amount WITH =) WHERE (state = 'held');
ALTER TABLE amount_locks DROP COLUMN released_at, DROP COLUMN currency;
```

- **币种隔离**：¥100.01 与 100.01 USDT 不再互斥（G-47 第二子点）。
- **释放纪律**：任何 release（settled/expired/mismatched/failed_provision）必须 `SET state='released', released_at=now()`。
- **δ 分配查询（USDT 轨，替换 L3「SELECT 未占用最小 δ」）**——宽限期 24h 内释放的槽**不复用**（迟到链上到账在金额取证维度仍唯一；与 BTCPay monitoringExpiration 默认 24h 对齐）：

```sql
SELECT d.delta FROM generate_series(1, 999) AS g(n),
       LATERAL (SELECT (g.n * 0.000001)::numeric(38,8) AS delta) d
WHERE NOT EXISTS (
  SELECT 1 FROM amount_locks al
  WHERE al.currency = 'USDT' AND al.locked_amount = $base + d.delta
    AND (al.state = 'held'
         OR (al.state = 'released' AND al.released_at > now() - interval '24 hours')))
ORDER BY d.delta LIMIT 1;   -- 空集 → ErrAmountSlotExhausted (503 busy)
```

- CNY 行的 `locked_amount` = createOrder 返回的 reallyPrice（**非我方分配**）；EXCLUDE 在 CNY 域是对 V免签侧唯一性的本地镜像 + fork 漂移防线。
- **金额锁仅适用于 V免签(VMQ) 轨**（✅站主修复 2026-06-13）：CNY 金额锁的存在意义是 V免签 靠金额尾差区分付款人。**官方 微信支付 Native 轨（`wechat_vmq` 行但适配器为 WechatPay）与 BTCPay/BSC 轨以 `out_trade_no` / 发票 invoiceId / 链上地址 区分订单，不加 CNY 金额锁** → 同金额并发待支付订单互不冲突（此前官方轨复用 V免签 锁导致第二笔虽拿到 code_url 仍因插锁冲突整笔 503）。轨别由 CNY 适配器经 `provider.CNYAmountLocker.NeedsCNYAmountLock()` 声明（VMQ=true / WechatPay=false）；无锁订单的 release/sweep 天然幂等（按 intent_id 释放 0 行，不报错）。

### 4.2 payment_intents：+failed_provision、+late_after_expire、provider 列说明（P2/P4/P5）

```sql
-- up
ALTER TABLE payment_intents DROP CONSTRAINT payment_intents_state_check;
ALTER TABLE payment_intents ADD CONSTRAINT payment_intents_state_check
  CHECK (state IN ('created','processing','settled','expired','mismatched','failed_provision'));
ALTER TABLE payment_intents DROP CONSTRAINT payment_intents_mismatch_kind_check;
ALTER TABLE payment_intents ADD CONSTRAINT payment_intents_mismatch_kind_check
  CHECK (mismatch_kind IN ('underpay','overpay','wrong_slot','late_after_expire'));
ALTER TABLE payment_intents
  ADD COLUMN provider_order_id  text,                          -- V免签云端 orderId（getOrder/closeOrder 凭据）；BTCPay 轨 NULL
  ADD COLUMN provision_attempts integer NOT NULL DEFAULT 0,    -- createOrder/开票尝试数；payId attempt 来源
  ADD COLUMN pay_info           jsonb;                         -- 统一形 {pay_amount, qr?|checkout_link?, is_auto?, expires_at}（P5 成功回写；✅B2 对齐 api_spec §2 B1） 
CREATE INDEX ix_intents_poll ON payment_intents (provider, state)
  WHERE state IN ('created','processing') AND provider_ref IS NOT NULL;  -- §5 poller 扫描面
CREATE INDEX ix_intents_late_watch ON payment_intents (provider, state, expires_at)
  WHERE state = 'expired';                                     -- §5.4 USDT 迟到监视面（24h 窗口谓词在查询侧）
-- down
DROP INDEX ix_intents_late_watch;
DROP INDEX ix_intents_poll;
ALTER TABLE payment_intents DROP COLUMN pay_info, DROP COLUMN provision_attempts, DROP COLUMN provider_order_id;
ALTER TABLE payment_intents DROP CONSTRAINT payment_intents_mismatch_kind_check;
ALTER TABLE payment_intents ADD CONSTRAINT payment_intents_mismatch_kind_check
  CHECK (mismatch_kind IN ('underpay','overpay','wrong_slot'));
ALTER TABLE payment_intents DROP CONSTRAINT payment_intents_state_check;
ALTER TABLE payment_intents ADD CONSTRAINT payment_intents_state_check
  CHECK (state IN ('created','processing','settled','expired','mismatched'));
```

- **`provider_ref` 语义（provider_payid 说明 · 锁定）**：`wechat_vmq` 轨存**我方 payId**（`"<intent_id>-<attempt>"`，notify 反查键，P2）；`usdt_btcpay` 轨存 **invoiceId**。V免签云端 orderId 另存 `provider_order_id`（轮询/关单用，**不是**匹配键）。`ix_intents_provider_ref (provider, provider_ref)` 既有索引继续服务两轨反查。
- `wrong_slot` 枚举值**保留但 v0.2 实际不再产生**（匹配键已从「金额定位」改为「payId/invoiceId 精确反查」，金额比对降级为 settle 前校验）；不删枚举以免 down 不可逆。

### 4.3 hot_wallet_ledger：+kind 与 payout preflight（P6 · 关 G-21）

```sql
-- up
ALTER TABLE hot_wallet_ledger
  ADD COLUMN kind text NOT NULL DEFAULT 'payout' CHECK (kind IN ('deposit','payout'));
ALTER TABLE hot_wallet_ledger ALTER COLUMN kind DROP DEFAULT;
ALTER TABLE hot_wallet_ledger ADD CONSTRAINT ck_hotwallet_kind_sign
  CHECK ((kind = 'payout' AND delta < 0) OR (kind = 'deposit' AND delta > 0));
-- down
ALTER TABLE hot_wallet_ledger DROP CONSTRAINT ck_hotwallet_kind_sign;
ALTER TABLE hot_wallet_ledger DROP COLUMN kind;
```

- **入金登记**：热钱包充值（站主向热钱包转 USDT）后**人工登记** deposit 行：`INSERT hot_wallet_ledger(id, ref_no, delta, kind) VALUES (uuid, 'deposit-<YYYYMMDD>-<n>', <正数>, 'deposit')`——`UNIQUE(ref_no)` 继续全局成立（payout 行 ref_no=payout_no 不冲突）。v0.2 无自动链上入金监听（operator runbook 项，§6.3）。
- **payout preflight SQL（锁定 · 与 INSERT payouts 同一 serializable tx 内执行，防并发双付超额）**：

```sql
SELECT
  COALESCE((SELECT SUM(delta) FROM hot_wallet_ledger), 0)              -- 已确认账面余额（deposit 正 / payout 负）
- COALESCE((SELECT SUM(amount) FROM payouts
              WHERE state IN ('requested','signing','broadcast')), 0)  -- in-flight 预留（确认前不 debit，故显式扣减）
  >= $1 AS sufficient;    -- $1 = 本次请求 amount；false → ErrInsufficientHotWallet（不建 payout 行）
```

- 指标 `hot_wallet_balance_usdt` 数据源 = 同式（不带 `>= $1`）的可用余额，60s 周期刷新（G-21 数据源补全）。`payout_no_debit_before_confirm` 不变量不动：debit 行仍只在 confirmed 同 tx 写入。TRON 能量手续费 gross/net 归属维持 P1 TBD（PRICING §8 #9），不在本批裁决。

### 4.4 状态机增量（P4/P5 · 关 G-19）

```
created ──(provision 成功, tx2)──▶ processing                      [既有边，明确锚点]
created ──(provision 失败, tx2')──▶ failed_provision               [新终态*；释放 lock；不出 PaymentIntentExpired]
expired ──(验签OK/poller 确认的真实到账)──▶ mismatched(late_after_expire)   [新边！打破「expired 吸收态」，X13]
failed_provision ──(同上, 残留支付)──▶ mismatched(late_after_expire)        [新边]
```

- `failed_provision` 是 operator 可见的终态\*（\*唯一出边 = 迟到支付转 quarantine）；**不发 PaymentIntentExpired**（order 由 commerce 自身 sweep 收尾，避免双信号）；不发新事件类型（`payments_intent_failed_provision_total` 指标可观测即可，v0.2 不扩 E 表）。
- `Quarantine()` 聚合守卫修改：放行 `expired|failed_provision → mismatched` **当且仅当** `kind == "late_after_expire"`；`Settle()` 对 expired 维持 `ErrIntentTerminal`（**过期后绝不静默 settle**，钱进 quarantine 由人裁决）。`mismatched/settled` 仍为吸收态。
- E12 `PaymentAmountMismatched.kind` 闭集随之扩为 `{underpay, overpay, wrong_slot, late_after_expire}`——event_wire_spec §5.3 回写行见 §7。

---

## 5. provider_poll_reconciler 规格（P3 · 关 G-20/G-34/G-46）

### 5.1 任务定义

- payment 服务**第 4 个后台 worker**（与 intent TTL sweep / payout poll worker / outbox relay 并列；回写 L3 §7.1）。
- 周期 **30s**（`PROVIDER_POLL_INTERVAL`）；单实例 v0.2 无竞争，仍以 `FOR UPDATE SKIP LOCKED` 取行防与 webhook handler 互锁。
- 职责一句话：**webhook 是加速器，poller 是地板**——任何「回调丢失/处理失败/V免签无重试/监控 App 补单后 state=2」场景，至多一个轮询周期后由 poller 走同一幂等路径入账。

### 5.2 扫描谓词

```sql
-- 主面（双轨在途单）：ix_intents_poll
SELECT * FROM payment_intents
WHERE state IN ('created','processing') AND provider_ref IS NOT NULL
FOR UPDATE SKIP LOCKED LIMIT 50;
-- 副面（USDT 迟到监视，P4/G-19）：ix_intents_late_watch
SELECT * FROM payment_intents
WHERE provider = 'usdt_btcpay' AND state = 'expired'
  AND expires_at > now() - interval '24 hours'        -- BTCPay monitoringExpiration 窗口
FOR UPDATE SKIP LOCKED LIMIT 50;
```

（`created` 且有 provider_ref = tx2 回写半途崩溃的残留，照常轮询自愈；`failed_provision` 不轮询——无 orderId 可查的居多，残留靠 notify 兜 + §6.1 人工。）

### 5.3 CNY 轨处理（每行）

1. `GET /getOrder?orderId={provider_order_id}`（无签名，§1.2）。
2. 按 `data.state` 分发：
   - `1 | 2` → `paid := decimal(data.reallyPrice)` → §5.5 汇聚点 `applyProviderPaid(intent, paid, source="poll")`。**state=2（支付成功但通知失败）正是 V免签无重试的主要丢单形态**，此处即恢复路径。
   - `-1` → `intent.Expire()`（幂等；与 TTL sweep 汇聚——V免签先过期时本地同步镜像）。
   - `0` → no-op。
   - `code=-1`（云端订单编号不存在 等）→ log + `provider_poll_error_total{provider="wechat_vmq"}`，**仅 log+metric 不改行**（P3）。

### 5.4 USDT 轨处理（每行）

1. `GET /api/v1/stores/{sid}/invoices/{provider_ref}` → `status` / `additionalStatus` / `paidAmount`（§2.5）。
2. 分发：

| status | additionalStatus | 动作 |
|---|---|---|
| `Settled` | 任意（含 PaidOver/Marked） | `paid := paidAmount` → §5.5 汇聚点 |
| `Processing` | — | intent 记 processing（幂等） |
| `New` | `PaidPartial` | no-op（未到期，等补款或到期转 underpay） |
| `Expired` | `None` | `Expire()`（幂等） |
| `Expired` | `PaidPartial` | `Quarantine(paidAmount, "underpay")` |
| `Expired` | `PaidLate` | **`Quarantine(paidAmount, "late_after_expire")`**（P4；§4.4 新边允许从 expired 转入）→ operator 处置见 §6.2 |
| `Invalid` | 任意 | `paidAmount>0` → `Quarantine(paid,"underpay")`；否则 `Expire()` + alert |

3. 副面（已 expired 的监视行）只关心 `PaidLate/PaidPartial` 出现 → 转 quarantine；24h 窗口走完无变化 → 不再扫描（自然出窗）。
4. API 失败 → log + `provider_poll_error_total{provider="usdt_btcpay"}`，下周期重试。

### 5.5 幂等汇聚点（webhook 与 poller 的同一 settle-once 入口）

```
applyProviderPaid(intent, paid Money, source):       // 单 tx：serializable，row 已 FOR UPDATE
  R0 if intent.state == settled:            return SETTLED_NOOP    // settle-once；webhook 回 "success"/200
  R1 if intent.state in {created, processing}:
        if paid == intent.expected_amount (decimal): // 金额即键最后校验
            intent.Settle(paid)             // 释放 lock(released_at=now) + outbox(PaymentSettled{order_no, paid_amount})
        else:
            intent.Quarantine(paid, underpay|overpay by sign)   // 释放 lock + outbox(PaymentAmountMismatched)
  R2 if intent.state == expired:            intent.Quarantine(paid, "late_after_expire")
  R3 if intent.state == failed_provision:   intent.Quarantine(paid, "late_after_expire")
  R4 if intent.state == mismatched:         return TERMINAL_NOOP  // 已隔离，不二次出事件
  // 全部分支同 tx 落库 + outbox；事件 payload 按 event_wire_spec §5.3
  // source 仅入指标/日志维度，不影响行为 —— 双路汇聚的全部意义所在
```

### 5.6 指标与告警

| 指标 | 含义 |
|---|---|
| **`provider_poll_settled_total{provider}`** | 由 poller（而非 webhook）完成 settle 的笔数——**>0 即说明 webhook 链路在丢**，ticket 级告警阈 `increase(...[1h]) > 3` |
| `provider_poll_quarantined_total{provider, kind}` | poller 触发的 quarantine（含 late_after_expire） |
| `provider_poll_error_total{provider}` | 上游查询失败；`increase(...[15m]) > 10` ticket |
| `provider_poll_lag_seconds` | 本轮扫描耗时；> 周期 告警 |
| `payments_intent_failed_provision_total{provider}` | P5 失败路径计数；`increase(...[15m]) > 5` page（通道大概率不可用） |
| `vmq_monitor_state` | §1.4 getState 探针 gauge；`!= 1` 持续 2m → page（替代 `up{job="vmq_monitor"}`） |
| `vmq_close_order_fail_total` | §1.3 降级关单失败（仅观测） |

---

## 6. 迟到支付与人工对账 runbook 要点（P4 · 关 G-19/G-52/G-34 人工面）

### 6.1 CNY 迟到支付 = V免签「无订单转账」（系统**不可见**，唯一人工面）

- **形态**：intent 过期（= V免签订单同步过期、码失效/占位释放）后用户仍付款 → 监控 App 推送的 (type,金额) 匹配不到任何 state=0 订单 → V免签服务端插入 `pay_id/order_id/param = "无订单转账"` 的 state=1 记录，**不触发任何回调**——windborne 侧零信号。同源形态：isAuto=1 通用码下用户手输错金额、用户重复支付。
- **operator 核对流程（人工周期：与 §6.3 同步，建议每日）**：
  1. 登录 V免签管理后台 → 订单列表筛 `无订单转账` + 时间窗（上次核对以来）。
  2. 对每条：取金额+时间 → 查 `payment_intents WHERE provider='wechat_vmq' AND state IN ('expired','failed_provision') AND expected_amount = <金额> AND expires_at BETWEEN <时间±timeOut>` 定位疑似订单（amount_locks 的 CNY 行 + 24h 宽限让金额在窗口内可作取证键）。
  3. 处置二选一（**系统不自动退补**，PRICING §6 红线）：
     - **补单履约**：与用户核实后走 commerce `POST /internal/orders/:order_no/mark-paid {paid_amount}`（api_spec §2 既有内部端点；操作必须留 note 审计——operator 面契约属 G-33/B 后续批次，此前用内网 curl + 操作日志）。intent 行同时人工补 `mismatched(late_after_expire)` 记录留痕（SQL runbook 化）。
     - **退款**：邮件人工（系统外，BUSINESS_LOGIC §6）。
  4. 双轨核对：V免签后台「无订单转账」金额合计 ↔ 微信收款记录 ↔ `payment_intents settled` 合计，三方对平。
- **残留风险声明（站主已接受）**：监控 App 推送失败**无重试无本地队列**（调研实锤）——掉的到账连「无订单转账」记录都没有，只能靠微信收款流水 ↔ V免签订单全量对差额；`vmq_monitor_state` page 告警把 App 死亡窗口压到分钟级。

### 6.2 USDT 迟到支付 = Expired+PaidLate → quarantine（系统可见）

- poller/webhook 自动转 `mismatched(late_after_expire)` + `PaymentAmountMismatched` 事件 + `payment_quarantine` page（既有告警）。**BTCPay 不会自动把 PaidLate 转 Settled**，须人工裁决。
- **operator 决策矩阵**：
  | 情形 | 处置 |
  |---|---|
  | 足额迟到（PaidLate），用户仍要货 | BTCPay 后台（或 `POST /api/v1/invoices/{sid}/{id}/status {"status":"Settled"}`）手工标 Settled → 发出 `InvoiceSettled{manuallyMarked:true}`；**但 intent 已 mismatched（吸收态），webhook 走到 R4 no-op**——履约动作 = commerce mark-paid（同 §6.1），intent 留 quarantine 记录作审计 |
  | 足额迟到，用户要退 | TRON 链上原路退回（payout 轨 P1 可用后走 payout；此前手工热钱包转账 + hot_wallet_ledger 人工 deposit/负向修正行登记）+ 邮件确认 |
  | 部分迟到（underpay） | 既有 quarantine 流程：邮件人工，协商补/退 |
- 取证数据源：§2.5 payment-methods 明细（payments[]、destination、receivedDate）。

### 6.3 人工对账周期与清单（v0.2 最小集 · 替代「无对账」现状）

| 频率 | 动作 | 数据源 |
|---|---|---|
| 自动·30s | provider_poll_reconciler（§5） | getOrder / GET invoice |
| 自动·page | `payment_quarantine` / `vmq_monitor_state!=1` / `payments_intent_failed_provision_total` 突增 | 既有+新增指标 |
| 人工·每日 | §6.1 无订单转账核对；BTCPay 后台 Expired+Paid* 复核（漏网检查）；`provider_poll_settled_total` 非零归因（webhook 链路病灶） | V免签后台 / BTCPay 后台 / Grafana |
| 人工·每周 | 微信收款流水 ↔ V免签订单全量对差额；TRON 热钱包链上余额 ↔ `SUM(hot_wallet_ledger.delta)` 对账（差额 = 未登记入金或手续费，人工补 deposit/修正行）；BTCPay webhook deliveries 失败率抽查 | 微信账单 / tronscan / deliveries API |
| 人工·入金时 | hot_wallet_ledger 登记 deposit 行（§4.3） | 转账凭据 |

---

## 7. 回写矩阵（B4 后续批次执行 · 本文不改任何现有文件）

| # | 目标文件·节 | 回写内容 | 源 |
|---|---|---|---|
| W1 | `services/payment/tech_design.md` §1.2/§1.4 | Money VO CNY 语义（expected=reallyPrice 非预分配）；AmountLock 增 currency/released_at/宽限期；状态机加 `failed_provision` 态与 `expired|failed_provision→mismatched(late_after_expire)` 边；`Quarantine()` 守卫放行规则；`Settle()`/`Expire()` 注释更新 | §1.7/§4.1/§4.4 |
| W2 | `services/payment/tech_design.md` §2.1 | `/webhooks/wechat` 改 **GET**；createIntent 错误码增 `ProviderUnavailable`(503)；删「V免签 server 会重投」注 | §0.3 X2/X3、§1.5 |
| W3 | `services/payment/tech_design.md` §3.1-§3.4 | 合并 §4 全部 DDL 增量（payment-0002） | §4 |
| W4 | `services/payment/tech_design.md` §4.1/§4.2 | `PaymentIntentCreated` 改 tx2 发出；IN 表 BTCPay 行删 payload `amount` 字段（改回查）；notify 行改 GET | §1.7/§2.4 |
| W5 | `services/payment/tech_design.md` §5.1/§5.2 | adapter 契约整节替换为指向本文 §1/§2（或逐字内联）；§5.4 错误码表加 ProviderUnavailable | §1/§2 |
| W6 | `services/payment/tech_design.md` §6.1/§6.2 | CNY 报价流改 reallyPrice；对账图加 poller 双路汇聚 + late_after_expire 分支 | §1.7/§5 |
| W7 | `services/payment/tech_design.md` §7.1/§7.2 | 后台 worker 增 provider_poll_reconciler（第 4 个）；指标表加 §5.6 全套；`vmq_monitor_down` 告警表达式改 `vmq_monitor_state != 1` | §5/§1.4 |
| W8 | `TECH_DESIGN.md` §4.1/§4.2 | 删「商户 +0.01..0.99 预分配」（X1）→ reallyPrice 机制；「非 200」措辞更正（X4）；「整数会签名错」归因更正（X5）；§4.2「默认 1 确认」改 speedPolicy TRON 重映射（X6）；currency=USD、USDT-TRON id 落定 | §0.3/§1/§2 |
| W9 | `PRICING_AND_BILLING.md` §2/§4 | §2 微信 settle 条件改 `reallyPrice==expected`（X10）；§4「poll TronGrid 监听入账」节点废弃 → BTCPay webhook+poller（X9）；§0 注 DeepSeek 真实成本以 forge_steps.detail 为准 | §0.3/§3.3 |
| W10 | `eng_spec/migration_plan.md` §3 | 增 payment-0002 迁移（§4 up/down 全量）；§7.1 约束汇总表加复合 EXCLUDE/ck_hotwallet_kind_sign | §4 |
| W11 | `ddd/glossary/glossary.md` AmountLock 词条 | 重写：CNY=登记 V免签 reallyPrice（服务端错位，商户不分配）；USDT=我方 δ 6dp；(currency, locked_amount) 复合唯一；released 24h 宽限 | §0.1 P1 |
| W12 | `eng_spec/event_wire_spec.md` §5.3 | E12 `kind` 闭集扩 `late_after_expire`；E9 注 PaymentIntentCreated 发出时机=provision 回写 tx | §4.4/§1.7 |
| W13 | `MICROSERVICE_BACKEND_SCOPE.md` §3.4 | Rules 区：VMQ 匹配键=payId+reallyPrice；poller worker 列入；hot_wallet preflight 一行 | §1/§4.3/§5 |
| W14 | `eng_spec/backend_eng_spec.md` §4.4 | create_intent 行外部 IO 改 `per_external_call`，错误码加 ProviderUnavailable；§5.4 告警表加 §5.6 项 | §1.7/§5.6 |
| W15 | `eng_spec/api_spec.md` §3 | `/webhooks/wechat` 方法 GET；`/internal/intents` 错误码补 503 ProviderUnavailable | §1.5/§1.7 |
| W16 | `SYSTEM_DESIGN.md` ④ #15/#18 | #15 关闭：key 池=2 异源（账号级并发事实注记）；#18 RELAY_MAX_INFLIGHT_PER_KEY=4 占位落定 | §3.4 |
| W17 | `services/nailforge/tech_design.md` §3.2 + `eng_spec/api_spec.md` §5(R7 tokens) + `FORGE_RUNTIME.md` §4/§7 | tokens 形状扩 cache hit/miss/reasoning/price_card_as_of；model id 常量改 `deepseek-v4-flash`（旧别名 7/24 停用注记）；`_call_deepseek` 伪代码指向本文 §3 | §3 |
| W18 | `eng_spec/handoffs.md` | env 名 `VMQ_COMM_KEY` → `VMQ_KEY`（对齐骨架）；runbooks_to_author 增 §6 两份（vmq_orphan_payment / usdt_paid_late） | §1.0/§6 |

---

> **DoD（B4 批次验收）**：① 两个 adapter（§1/§2）与 relay（§3）可仅凭本文逐字段写出 Go 实现（不再需要读上游源码）；② payment-0002 迁移 up/down 可逆，CI dryrun 过；③ 注入「notify 丢失」「webhook handler 持续 5xx」「BTCPay 过期后到账」「createOrder 超时」四类故障，资金终点必达 settled 或 mismatched(对应 kind)，无静默丢失；④ `provider_poll_settled_total` 在 webhook 断链注入下 >0 且金额对平；⑤ ⚠️ 标注项各有装机验证清单条目（closeOrder 路由 / PHP 响应类型 / getState 字段名 / currency="USDT" / InvoicePaidAfterExpiration 存在性 / 插件 config schema / pro 价卡），上线 checklist 引用本文。
