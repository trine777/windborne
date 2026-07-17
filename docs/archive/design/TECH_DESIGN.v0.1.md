# Windborne 技术方案 (v0.1 · 已锁定精益范畴)

> **归档状态**：早期技术方案。当前技术栈和运行拓扑以代码、`docs/MICROSERVICE_BACKEND_SCOPE.md`、`docs/eng_spec/` 与 `deploy/` 为准。
>
> 独立站基座：账户/钱包/订单/权益中台 + 可插拔支付（个人微信免签 + USDT 非托管），首发支撑 credits 充值包 / ¥5000 nail 文件包两类商品。视频教程、知识订阅和退款均移出 v0.2 系统范畴。
>
> 架构：**Go 微服务**（Gin + GORM + PostgreSQL 每服务独立库 + NATS JetStream 事件总线）。
>
> **范畴已锁定**：精益**单用户**站、**纯按次数**计费（无套餐）、nailforge **厚壳**自带锻造流水线、**6 服务**。完整 IN/OUT 与依据见 [ARCHITECTURE.md §0 范畴锁定](ARCHITECTURE.md)（经 WM `nailforge_production_gap_v1` 推演确认）。
>
> 重点域：**用户管理** 与 **微信支付**（本文加★标注）。

---

## 0. 目标与硬约束

| 约束 | 说明 | 来源 |
|------|------|------|
| 单用户 | 个人账号即客户，**无多租户/团队/RBAC** | 用户定·WM 推演 |
| 纯按次数计费 | credits 钱包，**无套餐 tier** | 用户定 |
| 免 KYC 开通 | 不提交执照/身份即可收付 | 用户定 |
| 非托管 | 资金直进自有微信收款码 / 自有链上钱包 | 用户定 |
| 客户免 KYC | 付款者不验证身份 | 用户定 |
| 一次性付款 | 按发票/额度，不做周期自动扣款 | 用户定 |
| ⭐ USDT 一等目标 | 收款(P0) + 对外代付(P1) **都要带上**；微信同填一钱包 | 用户定 |
| 首发商品统一 | 充值包走 wallet credits，nail 文件包走 asset 权益 | 设计 |
| 工程体系 + 微服务 | DB/编排/迁移/可观测齐活 | 用户定 |

非目标（descope，详见 ARCHITECTURE §0）：多租户/团队/RBAC、套餐 tier、技能市场/catalog、企业配额/federation/multi-agent/SDK、托管钱包、自动续费、大规模向量召回。

---

## 1. 总体架构

```
                    ┌─────────────┐
   web (Next.js) ───▶│   gateway   │  单一入口/BFF/鉴权(JWT)/限流
                    └──────┬──────┘
        REST(对外)         │ 内部 REST(同步) + NATS(异步)
        ┌──────────┬───────┼───────────┬──────────────┐
        ▼          ▼       ▼           ▼              ▼
   ┌─────────┐ ┌────────┐ ┌─────────┐ ┌──────────────┐
   │ account │ │commerce│ │ payment │ │ entitlement  │
   │用户+钱包★│ │商品+订单│ │支付适配★ │ │asset文件权益 │
   └────┬────┘ └────┬───┘ └────┬────┘ └──────┬───────┘
        │ db        │ db       │ db          │ db
     ┌──▼──┐    ┌──▼──┐    ┌──▼──┐       ┌──▼──┐     每服务独立 Postgres 库
     │acct │    │comm │    │ pay │       │ ent │
     └─────┘    └─────┘    └─────┘       └─────┘
        ▲          ▲          │ publish      ▲ subscribe
        └──────────┴──────────┴──── NATS JetStream ────┘
                       payment.settled → order.fulfilled
   外部：V免签(监控端挂机) / BTCPay(USDt 插件, TRON)
```

**为什么这样拆**（2026 Go 微服务共识）：API 网关是单一入口、集中鉴权（无网关被视为反模式）；服务间默认走**异步事件**解耦，同步只在必要时用；**库随服务走**（database-per-service），跨服务事务用 **saga + 事件**而非分布式事务 — 这正是支付履约要解决的问题。来源见末尾。

---

## 2. 服务边界

| 服务 | 职责 | 拥有的表(独立库) | 端口 |
|------|------|------------------|------|
| **gateway** | 对外唯一入口、JWT 鉴权、路由、限流；聚合 BFF | 无（无状态） | 8080 |
| **account ★** | 身份(独立/钱包/微信)、登录、credits 钱包(充值体系)、预留/提交/释放、流水 | accounts, identities, credentials, wallets, credit_ledgers, reservations | 8081 |
| **commerce** | 商品目录(含 credits_pack 充值包)、订单生命周期、履约编排 | products, orders | 8082 |
| **payment ★** | 支付适配器(V免签/BTCPay)、金额锁(CNY=登记 reallyPrice / USDT=我方分配 δ ✅已裁决 P1,§4.1)、webhook 验签、对账+poller | payment_intents, amount_locks | 8083 |
| **entitlement** | asset 文件权益发放、校验与签名 URL 交付 | entitlements, asset_access_log | 8084 |
| **nailforge** | ★按次「锻造」SaaS：每次锻造预留并扣 credits | forge_jobs | 8085 |

> 钱包(credits)放在 account 内：它与账户强事务耦合（充值/扣次），同一限界上下文无需分布式事务。未来量大可再拆 wallet-svc。
> nailforge 是第一个**权益消费方**（消费 credit 权益），是"加一个产品 = 加一个 credit 消费服务、核心不改"的范例。

---

## 3. ★用户管理（account 服务）

用户身份做成**多 provider、可叠加**：一个 Account 可绑多个 Identity（同一人钱包登录 + 微信登录 = 同一账号）。

```
Account(id, status, created_at)
 └─ Identity(account_id, provider, provider_uid, union_id, unique(provider,provider_uid))
       provider ∈ { account, wallet, wechat }
 └─ Credential(account_id, kind=password, hash)   # 仅独立账号用, argon2id（✅已裁决 SECURITY_DESIGN S6）
 └─ Wallet(account_id, balance)          # SaaS 次数(credits)
 └─ CreditLedger(account_id, delta, reason, ref_no)   # 流水, ref_no 幂等去重
```

### 3.1 三种登录（Identity provider）

1. **独立账号**（`account`）：邮箱/手机 + 密码（argon2 哈希），自有账号体系，不依赖任何第三方。`provider_uid` = 邮箱/手机。基础兜底，任何客群都能注册。
2. **钱包签名登录**（`wallet`）：Web3 无密码登录，天然免 KYC、契合加密客群（也常与 USDT 付款是同一个钱包）。
   - 流程：前端连钱包 → 后端发 **nonce 挑战** → 钱包对消息签名 → 后端**验签恢复地址** → 地址即身份。
   - EVM 走 **EIP-4361 (Sign-In with Ethereum, SIWE)**，Go 侧用 go-ethereum 恢复地址；Tron 走 **TronLink signMessageV2** + Tron 验签。`provider_uid` = `evm:0x..` / `tron:T..`。
   - nonce 一次性、限时，防重放。
3. **微信登录**（`wechat`）：网页授权 OAuth（公众号 `snsapi_userinfo` / 开放平台扫码）→ `openid`(+ 同主体 `unionid`) → Identity。
   - ⚠️ 微信登录(身份) 与 微信**支付**(收款, §4) 是两件事，解耦：openid 免费易得；收款走 V免签。
   - 个人主体微信身份能力受限（服务号网页授权需企业认证），故它是**增强**而非必需。

### 3.2 鉴权
- 三种 provider 校验通过后，account 统一**颁发自有 JWT**（与登录方式无关）。
- gateway 校验 JWT，向下游注入 `X-Account-Id`，下游信任。短期 access + 刷新 token。
- **账号合并**：已登录用户可再绑其他 Identity（钱包 ↔ 微信 ↔ 邮箱）到同一 Account。
- 这样「用户管理」与身份源彻底解耦：新增登录方式 = 新增一个 Identity provider，核心账户/钱包不变。

### 3.3 钱包 / 充值体系 / 次数（账户自带）

**充值闭环**（充值与消费解耦）：
```
充值: 买 credits_pack(N 次) ──支付(微信/USDT)──▶ payment.settled ──▶ 钱包 +N (事件履约, ref_no=order_no 幂等)
消费: nailforge 锻造 ──reserve→commit──▶ 钱包 −1
```
- 加次**只经事件履约**（不开放外部直接充值），防刷；微信/USDT 两轨都填**同一个钱包**。
- credits 默认不过期（预付锻造次数，用户友好）；过期策略可配。
- 余额不足 → 明确错误码，前端引导充值。

**预留/提交/释放（reserve/commit/release）—— 高频消费的关键**：
直接 debit 在"锻造失败"时会白扣次，故用两段式：
| API | 作用 |
|-----|------|
| `POST /v1/wallet/reserve {amount, ref_no}` → reservation_id | 冻结 N 次（余额可用量 −N），限时 |
| `POST /v1/wallet/commit {reservation_id}` | 锻造成功 → 落账+写流水 |
| `POST /v1/wallet/release {reservation_id}` | 锻造失败/超时 → 退回冻结 |
- `ref_no` 幂等去重；预留超时自动释放（防泄漏）。
- 这是**唯一允许同步调用钱包**的场景（用户在等锻造结果），其余加次走事件。

---

## 3bis. ★nailforge（按次锻造 SaaS）

第一个嵌入的「权益消费方」。每次锻造 = 一次 credit 消费。

```
web ──JWT──▶ gateway ──▶ nailforge.Forge(params)
  1. account.wallet.reserve(500, ref=forge_id)    # 预留 500 fen-credit=¥5（✅PRICING §0 现行计费单位）
  2. 执行锻造(forge_jobs 记录状态: pending→done/failed)
  3. 成功 → account.wallet.commit(reservation)    # commit 扣 500
     失败 → account.wallet.release(reservation)   # 退回, 不扣
```
- nailforge 持有自己的库 `forge_jobs`（锻造任务/结果/状态），**不碰钱包内部**，只调 account 的 reserve/commit/release（同步 REST，必要的同步调用）。
- 锻造可能耗时 → forge_job 异步化：先返回 job_id，前端轮询/SSE 取结果；reserve 在提交锻造时冻结，结果出来再 commit/release。
- 与首发商品的关系：nailforge 是 credits 的消费方；¥5000 nail 文件包是 asset 权益的交付方。课程/订阅不在 v0.2 系统内。

---

## 4. ★支付（payment 服务）

支付适配器统一接口，两条轨各自有坑，分别设计。

```go
type Provider interface {
    Name() string
    CreateIntent(order Order, product Product) (PayInfo, error) // 返回 二维码/跳转 + provider_ref
    VerifyCallback(raw []byte, headers Header) (Settled, error) // 验签 + 解析
}
```

### 4.1 微信 · V免签（监控型，资金直进你收款码）
来源：V免签源码级核验（vmqphp V1.13 / Vmq V1.6.1）。本节为架构级摘要，**逐字段出入站契约一切以 [payment_integration_spec §1](eng_spec/payment_integration_spec.md) 为准**：

- **下单**：`POST {VMQ_BASE_URL}/createOrder`，参数 `payId, type=1(微信), price(业务原价·2dp 字符串字面量), param, isHtml=0, notifyUrl`，**`sign = md5(payId + param + type + price + 通讯密钥)`**（param 未传按空串参与签名）→ 返回收款二维码内容 `payUrl` 与实际应付 **`reallyPrice`**（字段级契约见 spec §1.1）。
- **按金额区分订单（核心约束）**：V免签靠**金额**辨别是哪笔付款，并发数 = 不同金额的二维码数。
  ✅已裁决（P1，payment_integration_spec §0.1/§1.7）：**商户不预分配尾数**——createOrder 传业务原价，并发同价的 ±0.01 错位由 V免签服务端 tmp_price 表自动完成，商户以响应的 **`reallyPrice`** 作为 `expected_amount` 登记 `amount_locks(currency='CNY')` 并展示给用户。旧表述「`amount_locks` 为每笔 pending 订单在基准价上叠加未占用微小尾数 +0.01..+0.99 预分配」**作废**（X1）；我方分配尾数仅保留于 USDT 轨（δ，见 §4.2）。
- **异步回调 notify 为 GET**（X3，query string 传参）：参数 `payId, param, type, price, reallyPrice, sign`；
  **验签** = `md5(payId+param+type+price+reallyPrice+通讯密钥)` 与 `sign` 比对，且**必须取 query 原始字面量拼接，绝不 parse 后重格式化**——✅已裁决（X5 归因更正）：旧「金额必须带小数，整数会签名错误」说法不成立（调研未证实整数报错），真正的坑是**签名必须用与请求/回调完全相同的字符串字面量**（两版服务端金额字面量格式不一致）；出站 2dp 格式纪律保留（spec §1.1/§1.6）。
  匹配键 = 按 `payId` 反查 intent（P2），`reallyPrice == expected_amount` decimal 比对后 settle-once；
  成功响应 = **HTTP 200 且响应体精确等于小写 `success`**（无 BOM/空白/引号/JSON；X4 措辞更正，旧「UTF-8，非 200」误导）。
- **notify 无自动重试**——✅已裁决（X2 实锤，两版服务端源码均无重投）：不返 `success` 仅置 V免签订单 state=2、永不再通知；兜底不是上游重投，而是 payment 的 **provider_poll_reconciler**（30s 轮询 `getOrder`，webhook 与轮询双路汇聚同一幂等点，spec §5）。
- **运营依赖**：需一台手机/模拟器常驻运行监控端 App 盯收款码通知栏 → 这是**可用性单点**，纳入 §8 监控与 watchdog（探针 = `getState` → `vmq_monitor_state` gauge，spec §1.4）。
- 验签通过 → 发布 `payment.settled`。

### 4.2 USDT · BTCPay（非托管，资金直进你 TRON 钱包）
来源：BTCPay v2.3.9 Greenfield v1 + Tether USDt 插件 0.6.0。本节为架构级摘要，**逐字段契约/事件处理矩阵一切以 [payment_integration_spec §2](eng_spec/payment_integration_spec.md) 为准**：

- **前置**：BTCPay 装官方 **'Tether USDt' 插件**（主力 **TRON/TRC20**，静态地址池配在 store，地址以 `T` 开头；资金直入你地址，BTCPay 不持币 → 非托管）。PaymentMethodId = **`"USDT-TRON"`**（构造规则 `{CURRENCY}-{CHAIN}` 全大写，spec §2.1）；插件 0.6.x 与 BTCPay 版本兼容边界、地址池 API config schema 等项 **⚠️待装机验证**（spec 装机验证清单）。
- **开票**：`POST /api/v1/stores/{storeId}/invoices`，头 `Authorization: token <APIKEY>`，体 `{amount(6dp 字符串·必传防 top-up), currency:"USD", metadata:{orderId,intentId}, checkout:{paymentMethods:["USDT-TRON"], expirationMinutes:30, speedPolicy:"LowMediumSpeed"}}` — **用 metadata.orderId 关联你的订单**，别在 invoice 存冗余数据。✅已裁决（P8）：**`currency` 锁 `"USD"`**——插件 TRON 汇率规则硬编码 USDt_USD=1，1:1 折算应付 USDT、无外部汇率源介入，金额即键成立；直接传 `"USDT"` 理论可行但 ⚠️待装机验证通过后才可切换（spec §2.2）。
- **webhook 验签（务必照做）**：头 `BTCPay-Sig = "sha256=" + HMAC_SHA256(rawBody, webhookSecret)`；
  **必须用原始字节 body 计算**（重新序列化会验签失败），用**定时安全比较**。
- **支付生命周期事件**：**在 `InvoiceSettled` 上履约**；✅已裁决（X6 更正）：确认数**没有「默认 1」**——TRON 插件按 `speedPolicy` 重映射 TRON 块数 `HighSpeed≥2 / MediumSpeed≥6 / LowMediumSpeed≥12(锁定值,≈36s) / LowSpeed≥20`，确认判定信 BTCPay（Settled 即达标），payment 不自查链（X8）。webhook payload **不含金额**（X7），实付一律回查 `GET .../invoices/{id}` 取 `paidAmount`；underpay/overpay/过期后到账（PaidLate→quarantine）各分支处置矩阵见 spec §2.4/§5.4。`InvoiceCreated` 忽略。
- 验签通过 → 发布 `payment.settled`；webhook 之外 **provider_poll_reconciler**（30s 轮询 GET invoice）双路兜底（spec §5）。

### 4.3 代付（对外 USDT 打款）
- 收款已非托管；代付从你自有钱包发起。BTCPay 的 Pull Payments 以 BTC/闪电为主，**USDT 批量代付另做**：用 Tron 节点/索引(TronGrid/Tatum)签名发送，或评估 Bitcart/BitHide（见此前调研，注意 BitHide「免合规」话术存疑）。
- ⭐ **代付是一等目标，列 P1**（不是 P2）：作为 payment 服务的 `Payout` 能力（provider 适配器对称扩展，复用热钱包/索引）。先收款(P0)、紧接代付(P1)。

---

## 5. 权益与履约 saga（事件驱动，幂等）

```
payment ──payment.settled{order_no}──▶ commerce
commerce: 订单置 paid(幂等) + 载入产品快照
commerce ──OrderFulfilled{account_id, kind, ref, amount_rmb?, asset_ref?}──▶ NATS
    ├─▶ account     : kind=credits → 按 amount_rmb 和折扣档计算 fen-credit 后入账(ref_no=order_no 幂等)
    └─▶ entitlement : kind=file    → 发 asset 权益(ref=nail_pack asset_ref)
```

- **JetStream 持久化** + ack/nak/退避重试：消费者宕机不丢事件，处理失败重投。
- **幂等是底线**：所有消费者用 `order_no`/`ref_no` 去重（at-least-once 投递 → 业务侧做 effectively-once）。
- 首发履约出口只有 `credits` 与 `file`。新增产品时只加消费方或扩展 entitlement kind，不动支付与账户。

---

## 6. 数据库方案

- **每服务一个 Postgres 库**（acct/comm/pay/ent），无跨库外键、无跨库 join；跨服务一致性靠事件最终一致。
- **迁移**：脚手架期用 GORM AutoMigrate（启动即建表，便于起步）；生产切 **golang-migrate** 的版本化 SQL（`migrations/` per service），CI 跑迁移校验。
- 金额一律 `decimal/字符串`，credits 用 `bigint`；状态枚举用字符串常量。
- 一个 Postgres 实例 + init 脚本建多库（开发）；生产可拆实例。

---

## 7. 服务间通信

- **对外**：REST（gateway 暴露，给 web/三方），JSON 人类可读、调试方便。
- **内部同步**：先 REST（起步简单），高频热点再按需上 gRPC（Protobuf 契约、HTTP/2、快 ~数倍）。
- **内部异步**：NATS JetStream（履约 saga、解耦、削峰）。**默认事件，必要才同步**。

---

## 8. 工程体系

| 件 | 方案 |
|----|------|
| 编排 | `docker-compose.yml`：postgres + nats(jetstream) + 6 服务（gateway/account/commerce/payment/entitlement/nailforge）+ web。✅已裁决 O1: v0.2 单机 compose（ops_and_deploy §0；容器清单以 ops_and_deploy §1 为准） |
| 镜像 | 多阶段 `Dockerfile`（`ARG SERVICE` 编出对应二进制，复用层） |
| 任务 | `Makefile`：`up/down/build/run-<svc>/migrate/test/fmt/vet` |
| 配置 | 环境变量 + `.env`（eng_spec/config_reference.md）；密钥永不入库/yaml |
| 可观测 | **slog(JSON 结构化)** + **OpenTelemetry 链路追踪**（2026 硬要求）；每服务 `/healthz` |
| V免签挂机 | 监控端存活纳入心跳；复用你已有的 watchdog 模式（失败告警/重拉） |
| CI | `go vet` + `go test` + 迁移校验 + docker build（GitHub Actions 雏形） |
| 单实例并发 | payment 金额锁(CNY=reallyPrice 登记 / USDT=δ 分配 ✅已裁决 P1,§4.1) + 订单超时释放 |

---

## 9. 技术选型决策（人给方向 / AI 决策 + 回退）

| 选择 | 决定 | 理由 | 回退 |
|------|------|------|------|
| 语言 | Go | 用户定；微服务主流、编译快、并发好 | — |
| HTTP 框架 | Gin | 最主流、轻、生态足 | Echo/Fiber |
| ORM | GORM | 起步快、AutoMigrate | sqlc(类型安全) |
| DB | PostgreSQL 每服务库 | 微服务标准、事务强 | 单库多 schema(过渡) |
| 事件总线 | NATS JetStream | Go 首选、轻、持久 | Kafka(超大规模才上) |
| 内部通信 | REST→按需 gRPC | 起步简单 | 全 gRPC |
| 代码模块 | 单 go.mod 多 cmd 二进制 | 减摩擦、仍独立部署 | go.work 多模块 |
| 鉴权 | account 颁 JWT，gateway 校验并注入 X-Account-Id | 下游信任网关注入头 | OIDC/第三方 |
| 身份 provider | 独立账号 + 钱包签名 + 微信(可叠加) | 覆盖加密/国内/通用三客群 | 任选子集 |
| 钱包登录 | SIWE(EVM) + TronLink(Tron) | 免 KYC、与付款同钱包 | 仅 EVM |
| 微信收款 | V免签(监控型) | 资金自控、不绑假执照 | 虎皮椒(慎，可能绑伪造执照) |
| USDT 收款 | BTCPay USDt 插件(TRON) | 非托管、免 KYC、成熟 | Bitcart / 自建 TRON 监听 |
| 前端 | Next.js | React 框架、SSR/SEO | Nuxt |

---

## 10. 安全与合规（红线）

- **webhook 验签**：BTCPay 用原始字节 HMAC-SHA256 定时安全比较；V免签 MD5 按序拼密钥；两者都做。
- **密钥**：V免签通讯密钥 / BTCPay APIKey+webhookSecret / 代付热钱包私钥 — 用 env/secret manager，绝不入库不进前端。代付热钱包只放小额手续费。
- **非托管 ≠ 免冻结**：USDT 受 Tether 链上黑名单约束（任何链都可能被官方冻结）；收到即兑换/分散。
- **合规**：个人微信免签为灰色、微信对个人收款持续收紧（监控端可能被风控）；USDT 无 KYC 面向欧盟客户在 MiCA 下需 CASP 牌照。两轨面向不同客群（国内微信 / 海外加密），前端按客群分流。
- **风控**：加次只经事件履约、不开放直充；订单金额+时效双校验防重放。

---

## 11. 分期落地

- **P0（跑通主干）**：account(邮箱/钱包登录+首锻免费钱包) + commerce(credits_pack+nail_pack) + payment(先 BTCPay/USDT，mock 模式可无凭证跑) + entitlement(asset-only) + nailforge(DeepSeek+token闸) + gateway + 事件 saga + docker-compose。
- **P1（微信 + ⭐USDT 代付 + 可观测）**：★微信 OAuth 登录、★V免签接入(唯一金额分配+notify 验签+监控端心跳)、⭐**USDT 对外代付**(payment.Payout)、slog+OTel、golang-migrate。
- **P2（加固/扩展）**：Discovery 意图推荐、个体成品 à la carte、限流/重试死信、CI、gRPC 热点、自进化/深水 runtime。

---

## 12. 待决项（需你拍板）

1. **微信身份主体**：能拿到什么级别的微信账号？(个人订阅号 / 服务号(需企业认证) / 开放平台) — 决定微信登录能做到多深；拿不到就先邮箱/手机。
2. **DeepSeek 成本闸默认值**：当前成本基线为 ¥0.5/次；上线前需用真实调用确认 token budget、并发和毛利告警阈值。
3. **链**：USDT 默认 TRON（普及度，但冻结暴露面最高）还是默认 Polygon（费低）？还是多链都开默认 TRON？
4. **代付优先级**：P2 够吗，还是收款一上线就要代付？

---

## 来源（2026-06 核验，外部契约落地前再对一遍各仓库最新版）

- BTCPay Greenfield API（开票/webhook BTCPAY-SIG HMAC-SHA256/原始字节验签/InvoiceSettled）：<https://docs.btcpayserver.org/API/Greenfield/v1/> · <https://docs.btcpayserver.org/Development/GreenFieldExample-NodeJS/>
- BTCPay USDt 插件（TRON/TRC20、非托管、按地址结算）：<https://github.com/btcpayserver-tether/BTCPayServer.Plugins.USDt/> · <https://coincharge.io/en/accept-usdt-payments-with-the-btcpay-server/>
- V免签（createOrder/notify GET/`md5(payId+param+type+price+reallyPrice+key)`/返回 `success`/金额带小数/按金额并发）：<https://github.com/szvone/vmqphp> · <https://github.com/szvone/Vmq>
- Go 微服务 2026（网关/database-per-service/NATS JetStream/默认事件/slog+OTel）：<https://reintech.io/blog/go-microservices-architecture-patterns-best-practices-2026> · <https://github.com/shijuvar/go-distributed-sys> · <https://encore.dev/resources/go-frameworks>
</content>
