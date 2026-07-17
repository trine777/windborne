# Windborne 架构框架 (大框架 · v0.1 · 已锁定)

> 这是**锁定的宏观框架**。后端微服务实现入口与验收矩阵见
> [MICROSERVICE_BACKEND_SCOPE.md](MICROSERVICE_BACKEND_SCOPE.md)，字段级契约见
> [`eng_spec/`](eng_spec/)，当前文档与实现漂移见
> [`audits/architecture_consistency/`](audits/architecture_consistency/)。
>
> 架构主张：**把「两类首发商品 × 两种支付」压缩成「asset/credits 权益模型 × 一个支付插件框架」，用事件把支付与履约解耦。**

---

## 0. 范畴锁定 (SCOPE LOCK · 经 WM 推演确认)

**精益单用户站，不是企业级 SaaS。** 经 world-model `nailforge_production_gap_v1` 推演（意图收敛：expansion 0.5→0.05，C-Language `〽️⚓⬒· ↟` 锚定·稳定·深入），锁定如下：

### ⬇ v0.2 范畴收缩(已解锁 · 业务决策驱动 · **本块优先于下方冲突条目**)

> 解锁理由:`docs/BUSINESS_LOGIC.md` + `docs/PRICING_AND_BILLING.md` 的业务决策落定。**纯收缩(降复杂度),不新增能力。**
> 1. **Discovery / 意图推荐交易 → 后置 P2**(个体成品 à la carte 销售后置,首发无多技能匹配场景);首发服务 7 → **6**。
> 2. **课程 → 移出系统(第三方平台)**(同视频外包);entitlement 仅剩 `asset` 型(去 course/subscription)。
> 3. **退款 → 移出系统**(邮件人工酌情;mismatch→quarantine);去掉 Refund 聚合/端点。
> 4. **USDT 汇率 → 固定 1:6**(常量配置,无汇率/报价服务)。
> 5. **文件购买首发 = 单个 ¥5000 成套包 = 认知原子论 md 文档集**(数份 .md;`warehouse/` nail 文件与 `theory_formal/` 均不入包);直链购买。<!-- ✅站主澄清 2026-06-11: 包内容物=认知原子论 md 文档集 -->
> 6. **锻造 = DeepSeek 驱动 + 首锻免费 + 充值折扣(600→8折 / 1000→6.5折)+ 单次 token 上限(成本闸)**。
>
> **首发精简栈(6 服务)**:`gateway` / `account+wallet`(充值折扣+首免) / `commerce+payment`(充值+¥5000 · USDT固定1:6+δ · 微信 · mismatch→quarantine · 无退款) / `entitlement`(仅 asset) / `nailforge`(DeepSeek+token闸)。Discovery 后置 P2、课程外置、退款外置、payout P1。

**IN（做）**
- 客户单位 = **单用户**（个人账号即客户）；身份 3 登录：独立账号 / 钱包签名 / 微信
- 计费 = **纯按次数**（credits 钱包，充值→扣次，**首锻免费**，**充值折扣** 600→8折/1000→6.5折）；**文件购买**为一次性买断（→`asset`）。〔v0.2:课程移第三方平台见 OUT;订阅不做〕
- ⭐ **文件购买**：售卖 nailforge 锻造出的 **skill 文件**（一次性买断 → `asset` 权益/永久下载）。同一个 **Skill 两种变现**：自用(按次扣 credits) + 售卖(文件)。复用**对象存储 + 签名 URL 交付**（折进 entitlement BC）
- 〔**v0.2:意图推荐 / Discovery → 后置 P2**,首发只保留**直链购买**(¥5000 包走商品页/分享链直接买)〕**技能交易 = 意图推荐**（不是浏览市场,后置）:买家说意图 → Discovery BC 推荐 → 文件购买。引擎 = 记忆召回初筛 + WM 精排。
- 支付 = **微信(V免签) + USDT(BTCPay)** 两轨填同一钱包
- ⭐ **USDT 是一等目标**：收款(P0) + 对外代付(P1) **都要带上**，非可选项
- nailforge = **厚壳**，自带锻造流水线（parse→generate→validate→轻 sandbox）
- 首发 **6 服务**(Discovery 后置 P2,见 v0.2 + §5)

**OUT（明确不做，防 scope creep — WM 推演里属 goal_paid_tenant 企业级扩展，已 descope）**
- ❌ 多租户 / workspace 隔离 / 团队 / 组织（单用户，不要）
- ❌ RBAC 角色权限（单用户，不要）
- ❌ 订阅 **套餐 tier** 分层（不做套餐）
- ❌ **视频**（教程 + 购买）：太复杂，**借第三方完整服务**，托管/流媒体/交付都出 windborne 范畴
- ❌ 技能**浏览市场 / catalog 搜索 / showcase / 多卖家**（不做"逛市场"）—— 但「**意图推荐交易**」+「**直链卖单个 skill 文件**」是 IN（单卖家、AI 原生，非浏览市场，见 IN.技能交易/文件购买）
- ❌ 企业级配额限流 / federation / multi-agent 协议 / SDK·CLI·IDE 插件
- ⏸ 自进化闭环(experience_ledger)、锻造深水 runtime(secret注入/env抽象/中断恢复/依赖解析) → P2+

> 注：**USDT 代付不在 OUT 列**——它是一等目标(P1)，见 IN。

> 任何要加上述 OUT 项的改动，必须先回到本节解锁并说明理由。

---

## 1. 分层框架（5 层 + 横切）

```
┌─────────────────────────────────────────────────────────────┐
│ ① 接入层    Web(Next.js)  │  Gateway(鉴权/路由/限流, 单一入口)  │
├─────────────────────────────────────────────────────────────┤
│ ② 领域服务层 account★ commerce payment★ entitlement nailforge │ ← 独立部署
│   用户+钱包★ 商品+订单 支付 asset文件交付 按次锻造 │ Discovery后置P2 │
├─────────────────────────────────────────────────────────────┤
│ ③ 能力框架层(扩展点)  支付Provider插件 │ 权益类型 │ 身份Provider │  ← 框架"长大"的地方
├─────────────────────────────────────────────────────────────┤
│ ④ 数据 & 消息层   PostgreSQL(每服务独立库)  │  NATS JetStream  │
├─────────────────────────────────────────────────────────────┤
│ ⑤ 集成层    V免签(微信监控端) │ BTCPay(USDt/TRON) │ Tron 索引   │
├─────────────────────────────────────────────────────────────┤
│ 横切：鉴权(JWT) · 可观测(slog+OpenTelemetry) · 配置/密钥 · 健康/看护 │
└─────────────────────────────────────────────────────────────┘
```

## 2. 四个「框架级」抽象（系统靠它们扩展，核心不改）

| 扩展点 | 抽象 | 当前实例 | 加新东西 = |
|--------|------|----------|------------|
| **产品** | `Entitlement` / wallet 权益 | credits / asset | 加一种权益类型 |
| **支付** | `Provider` 插件 | wechat_vmq / usdt_btcpay | 加一个支付插件 |
| **履约** | 事件 saga | payment.settled → order.fulfilled → N 消费方 | 加一个事件消费方 |
| **身份** | Identity provider | 独立账号(邮箱/手机) / 钱包签名 / 微信 | 加一种登录方式 |

> 首发两类商品（充值包 / ¥5000 nail 包）→ 收敛成 wallet credits + asset 权益；两条支付轨 → 收敛成一个插件接口。这是整个框架的"脊柱"。

**充值体系 = 账户自带（钱包就是充值体系）**：充值=买 `credits_pack`（微信/USDT 都填同一钱包）→ 钱包 +N；消费=`wallet.debit`。充值(偶发/走支付) 与 消费(高频/走钱包) 解耦。
**nailforge = 第一个「权益消费方」**：按次锻造，每次从钱包扣 credits，用 **预留→提交→释放**（reserve→commit→release）避免锻造失败白扣。它是"加一个产品=加一个 credit 消费服务、核心不改"的范例。

## 3. 技术框架（一套连贯的栈）

| 维度 | 选型 |
|------|------|
| 语言/HTTP | Go + Gin |
| 数据 | PostgreSQL（database-per-service）+ GORM（起步）→ golang-migrate（生产） |
| 事件总线 | NATS JetStream（持久化、ack/重试） |
| 通信 | 对外 REST(Gateway)；内部 REST→按需 gRPC；异步默认事件 |
| 鉴权 | **account 颁发** JWT、**Gateway 校验**（下游信任，gateway 不签发）；当前契约见 [SECURITY_DESIGN.md](SECURITY_DESIGN.md) S1 |
| 前端 | Next.js (React) |
| 可观测 | slog(JSON) + OpenTelemetry |
| 编排 | docker-compose（现在）→ k8s-ready（结构上预留） |

## 4. 工程框架（monorepo）

```
windborne/
├── platform/              # 后端：单 go.mod，多服务二进制（独立部署）
│   ├── cmd/<svc>/main.go  #   gateway/account/commerce/payment/entitlement/nailforge
│   ├── internal/
│   │   ├── shared/        #   config / db / bus(NATS) / events / httpx
│   │   └── <svc>/         #   每服务: domain+repo+handler
│   ├── migrations/<svc>/  #   版本化 SQL（生产）
│   └── Dockerfile (ARG SERVICE)
├── web/                   # 前端 Next.js
├── deploy/               # docker-compose / postgres init / (k8s 预留)
├── docs/                 # ARCHITECTURE(本文) / TECH_DESIGN
└── Makefile
```

**部署框架**：每服务无状态、12-factor、独立镜像、独立库 → compose 起步，可平滑迁 k8s。

## 5. 大框架决策（已定 + 回退）

| 决策 | 定 | 回退 |
|------|----|----|
| 客户单位 | **单用户**（个人账号即客户，无多租户/团队） | 后期要企业再开多租户 |
| 计费模型 | **纯按次数 credits**（无套餐 tier） | — |
| 拆分粒度 | 首发 **6 服务**：gateway/account(含钱包)/commerce/payment/entitlement(仅asset文件交付)/nailforge;**discovery(意图推荐)后置 P2** | 量大再拆 wallet-svc |
| 技能交易 | **意图推荐**(记忆召回初筛 + WM 精排) + 直链购买 | 纯直链(无推荐) |
| 视频 | **借第三方完整服务**，出范畴 | — |
| 代码组织 | monorepo 单 go.mod 多二进制 | go.work 多模块 |
| 服务间默认 | 异步事件优先，同步 REST 兜底 | 全 gRPC |
| 部署 | compose 起步，结构 k8s-ready | 直接 k8s |
| 身份 | 三 provider：独立账号 + 钱包签名 + 微信，一账号可绑多身份 | 任意子集 |
| nailforge | **厚壳**：windborne 内自带锻造流水线 | 后期抽成独立引擎 |
| 首发支付轨 | 先 USDT(BTCPay, 可 mock 跑通) | 先微信 |

## 6. 不在大框架内（边界）

- 见 **§0 范畴锁定 OUT 清单**（多租户/团队/RBAC/套餐/技能市场/企业配额/代付 等，均 descope）。
- 不做托管钱包、不做自动续费/订阅周期扣款、不做大规模向量召回（那是记忆系统）。

---

**框架已锁定。下一步：① 仓库骨架与服务模板（account/nailforge 作样板）② 各服务模块级设计 ③ 编码。**
