# Windborne · 配置符号清单（Credentials Manifest · 配置符号场）· v0.1

> 产出：2026-06-13 · 目的：把**需站主在真实世界取得并写入生产 `.env` 的凭证类配置**收成一张人类可读、可照填的单一清单（single source of truth for the human）。
> **地位声明**：本文是**入口/索引**，不是权威键定义。键名、默认值、必填性、属主一切以 `config_reference.md` 为准（本文每个符号末行回指其权威节）。本文只多做一件 `config_reference` 不做的事——**用符号学三元结构把每条凭证讲成「填它=系统多出哪种能力」**，让站主与运维 agent 拿来即填、填完即知后果。
> **安全总则**：本文只放**键名 / 含义 / 来源 / 获取指引 / 占位符**，**绝不含任何真实 secret 值**。真实值只落生产机 `/home/ops/windborne/.env`（`chmod 600` + `chown ops:ops`），不进 Git / `.env.example` / `NEXT_PUBLIC_*` / 数据库普通表 / 普通备份 artifact（裁决见 `config_reference.md` §0.1）。

---

## 0. 理论小引 · 配置即符号场（保持克制，服务实用）

认知原子论里有一条贯穿的判断：**「料/符号决定可生成空间」**——锻造只产**形**（结构、SOP、call_chain），**质**（真实上下文）不能被「执行一步造出来」，只能被**填充（供给）**（见 `ATOMIC_THEORY.md` [SUBSTANCE] 形质二分）。生产 `.env` 正是系统级的那块「质」：

- `.env` 是系统的**符号场**——一组「能指（env 键名）」的在场/缺席编码。
- **某符号在场（已填值）⇒ 它所指的那种能力在场**；**符号缺席（空值）⇒ 对应能力休眠（dormant）或降级（degrade）**。
- 这与信息五态（`A1`：无 → 生 → 构 → 判 → 成）同构：一条凭证未填 = **无**（能力不存在）；填入合法值 = 跃迁到**成**（通道成型、对外可用）。
- 因此「系统现在能做什么」不取决于代码写了什么，而取决于**此刻哪些符号在场**。本清单就是这块符号场的**图例 + 逐符号说明**。

> 守「符号不能裸奔」（借鉴 nail 产出契约：符号与其解释必须并存）：本文每个符号都带**三元结构 + 态 + 后果**，不出现没有解释的裸键名。

---

## 1. 图例（Legend · 先读这张表）

**符号 = 一个能指（env 键名/键组）+ 它的所指（系统能力）+ 它的指称物（真实世界来源）。** 三元结构定义：

| 维 | 名 | 含义 |
|---|---|---|
| 能指 | signifier | env 键名（或一组键）——写进 `.env` 的字面 |
| 所指 | signified | 它在系统里**代表的能力或承诺**（如「收款能力」「邮箱归属证明」「告警触达」） |
| 指称物 | referent | 真实世界凭证来源（微信商户平台 / BTCPay store / SMTP 服务商 / Discord webhook / 站主自持钱包地址 …） |

**态（State）**：
- `○ 休眠 dormant`——符号缺席，对应能力走 fallback / disable，**不阻断主站**（业务服务不因此强停）。
- `● 激活 active`——符号在场且合法，通道开启。
- `◐ 半激活`——键组**部分填入**，多数支付轨为「全配或全空」，部分填会**启动拒绝（fail-fast）**。
- `⊘ 暂停 disabled`——代码保留但总闸关闭；残留凭证不会使能力自动恢复。

**配置符号 ID 命名空间**：本文用 `Σ`（Sigma = 符号场 sign）给凭证编号，**与理论里的 `Ω`（治理公设）/ `Π`（溯源）/ `Δ`（执行主体）正交、不冲突**——`Σ` 只描述「配置符号场」，不进 nail，不参与锻造判域。

| 符号 | 字形 | 能指（键组） | 所指（能力） | 分级 | 当前态 |
|---|---|---|---|---|---|
| **Σ1** | ✉ | `SMTP_*` | 邮箱归属证明 + 邮件触达（注册验证码 / 找回） | **P0 开门营业** | ● 激活（阿里云 DirectMail，2026-06-13） |
| **Σ2** | ¥ | `WECHATPAY_*`（七键） | CNY 法币收款（官方微信 Native 扫码） | **P0 收款（CNY 主轨）** | ○ 待填 |
| **Σ3** | ₿ | `BTCPAY_ENABLED` + `BTCPAY_*` | USDT-TRON 加密收款 | 暂停 | ⊘ 暂停（2026-07-17） |
| **Σ4** | ⚑ | `DISCORD_WEBHOOK_URL` | 告警触达（page/ticket 推站主频道） | **P0 运维护栏**（强烈建议） | ○ 待填（缺时 alertmanager noop 不崩） |
| **Σ5** | ⟠ | `BSC_ENABLED` + `BSC_RPC_URL` + `BSC_USDT_ADDRESSES` | USDT-BSC（币安链）自建直付收款 | 暂停 | ⊘ 暂停（2026-07-17） |
| **Σ6** | ⌥ | `VMQ_BASE_URL` + `VMQ_KEY` | CNY 法币收款（V免签灰色**兜底**轨） | 可选/历史兜底 | ○ 待填（仅站主明确要恢复才配） |
| **Σ7** | ✱ | `DISCORD_FEEDBACK_WEBHOOK_URL` | 用户反馈触达（`POST /v1/feedback` 推站主频道） | 可选（便于第一时间看到反馈） | ○ 待填（缺时反馈仍正常落库/回复，仅不推送） |
| **Ξ** | Ξ | `ENV=prod` | 严格态总闸（开启支付凭证 fail-fast 校验） | 态切换门槛 | 当前 CD 不强切 prod |
| — | ● | 基础设施密钥组（见 §4） | 服务间令牌 / 库口令 / JWT / 对象存储 / LLM 池 | 已在场 | ● 已激活（生产机已生成） |

---

## 2. P0 符号（开门营业 / 收款必需 · 逐符号照填卡）

> 每张卡：能指（占位符）→ 所指 → 指称物 → 态/注入点/作用域/激活后果/安全约束 → 权威指针。占位符里**绝不写真实值**。

### Σ1 ✉ —— 邮箱归属证明 + 邮件触达

```
SMTP_HOST=            # 发信服务器主机（如 smtp.example.com / smtpdm.aliyun.com）
# SMTP_PORT=587       # 默认 587（STARTTLS）；465 走隐式 TLS（SMTPS，如阿里云 DirectMail）
SMTP_USER=            # 发信账号（注意：键名是 SMTP_USER，非 SMTP_USERNAME）
SMTP_PASS=            # 发信密码 / 授权码（键名是 SMTP_PASS，非 SMTP_PASSWORD）
SMTP_FROM=            # From 头；留空则取 SMTP_USER
```

> 端口语义：`SMTP_PORT=465` 时 mailer 直接 `tls.Dial` 建立隐式 TLS（SMTPS）；其余端口
> 走明文连接 + STARTTLS。云主机常封 25 出向，托管邮推（阿里云 DirectMail 等）用 465 最稳。

- **所指（signified）**：用户能证明「这个邮箱是我的」（注册验证码），以及站主能把找回链送达用户。**这是开门营业的身份地基**——没有它，注册流程在 prod 直接断（验证码发不出）。
- **指称物（referent）**：任一 SMTP 服务商（自建邮件服务器 / 阿里云邮推 / SendGrid / Postmark / Gmail 应用专用密码等），拿到 host/账号/密码（授权码）即可。
- **态**：`● 激活`（2026-06-13，阿里云 DirectMail `smtpdm.aliyun.com:465`，发信域 `mail.windborneos.com`）。未配置时 `POST /v1/auth/email/verification/start` 返回 `503 EmailUnavailable`（dev 把验证码落 INFO 日志降级，prod 永不落码日志）；找回链保持防枚举 `200` 但不发信。注：mailer 由 `SMTP_HOST` 存在即启用真实 SMTP，与 `ENV` 解耦——无需切 `ENV=prod` 即可发信。
- **注入点**：生产机 `/home/ops/windborne/.env`（Compose 显式白名单仅映射到 account 容器）。
- **作用域**：`account` 服务。
- **激活后果**：注册验证码可发 → 用户可完成注册；找回邮件可达 → 自助找回成立 →「正式开门营业」前置满足（`SMTP_*` 未填**不能视为正式开门营业**）。
- **安全约束**：密码/授权码不进 Git/前端/DB/日志。
- **权威**：`config_reference.md` §6（`SMTP_*` 行）+ `SECURITY_DESIGN.md` S11.2/S11.3。

### Σ2 ¥ —— CNY 法币收款（官方微信 Native）

```
WECHATPAY_MCHID=             # 商户号（商户平台「账户中心-商户信息」）
WECHATPAY_APPID=             # 与商户号已绑定的 appid（小程序/公众号/移动应用任一）
WECHATPAY_MCH_SERIAL=        # 商户 API 证书序列号
WECHATPAY_MCH_PRIVATE_KEY=   # 商户 API 证书私钥（base64 扁平化 DER 或单行 PEM）
WECHATPAY_APIV3_KEY=         # APIv3 密钥（恰好 32 字节）
WECHATPAY_WXPUB_KEY=         # 微信支付公钥（base64 DER / PEM）
WECHATPAY_WXPUB_KEY_ID=      # 微信支付公钥 ID（PUB_KEY_ID_ 开头）
# WECHATPAY_BASE_URL=https://api.mch.weixin.qq.com   # 有默认
# WECHATPAY_DESCRIPTION=windborne 数字商品            # 有默认
```

- **所指**：对大陆用户的**人民币收款能力**（站内扫码 → 微信支付 → 回调入账）。当前 CNY 主轨。
- **指称物**：微信支付商户平台 `pay.weixin.qq.com`（站主已持商户资质）。七件套获取的逐步指引见 `production_launch.md` §2「微信支付官方凭证获取清单」（mchid / 开通 Native 权限 / appid 绑定 / 申请 API 证书 / 设 APIv3 密钥 / 下载微信支付公钥 / 回调可达性）。
- **态**：键组**全配或全空**——
  - `○` 七键全空 → 官方微信通道休眠（若同时配了 Σ6 VMQ 两键则回落 V免签）；
  - `◐` 任一已填但不全 → **`ENV=prod` 启动拒绝并列出缺失键**（fail-fast）；
  - `●` 七键齐 → 官方 Native 轨成立，适配器优先级：官方微信 > V免签 > mock(仅 dev/test)。
- **注入点**：生产机 `.env`；多行证书/私钥**必须 base64 单行化**（命令见 `production_launch.md` §2）。
- **作用域**：`payment` 服务（回调 `POST /webhooks/wechatpay`，公钥 RSA-SHA256 验签 + APIv3 AES-256-GCM 解密）。
- **激活后果**：下单选 CNY → 收银台出官方二维码 → 扫码支付 → 回调入账，金额精确无尾差。
- **安全约束**：私钥/APIv3 密钥绝不入库/日志/前端；私钥丢失只能在商户平台重新申请。
- **权威**：`config_reference.md` §8（`WECHATPAY_*` 行 + † CNY 轨必填规则）+ `eng_spec/payment_integration_spec.md` + `OPEN_ISSUES.md` §7.23。

### Σ3 ₿ —— USDT-TRON 加密收款

```
BTCPAY_ENABLED=false      # 暂停总闸；重新评审前保持 false
BTCPAY_URL=               # BTCPay Server 基址
BTCPAY_STORE_ID=          # Greenfield store id
BTCPAY_API_KEY=           # 权限最小集 cancreateinvoice+canviewinvoices(+bootstrap webhooks)
BTCPAY_WEBHOOK_SECRET=    # 创建 webhook 时仅返一次的 secret
# BTCPAY_SPEED_POLICY=LowMediumSpeed   # 有默认
```

- **所指**：USDT（TRON 网络）收款能力。
- **指称物**：BTCPay Server store。**实例已由部署 agent 在独立小机部署完成**（IPv6-only，见 `production_launch.md` §0 执行注记 + `OPEN_ISSUES.md` §7.16）；**残留站主操作** = 在 BTCPay Web UI 建 store / API key（最小权限三件）/ webhook（URL=`{PUBLIC_BASE_URL}/webhooks/usdt`，secret 用小机预生成的 `/home/ops/btcpay-webhook-secret`），再把四键落主机 `.env`。另需 Cloudflare AAAA `btcpay` 橙云。
- **态**：`⊘` 当前总闸固定为 `false`，不作为生产必填项，残留四键也不会接单。恢复时先重新评审，再设 `BTCPAY_ENABLED=true`；此时四键缺一即启动拒绝。
- **注入点**：生产机 `.env`。
- **作用域**：`payment` 服务（webhook `BTCPay-Sig` HMAC-SHA256 raw-body 验签）。
- **激活后果**：下单选 USDT-TRON → 出 invoice 收款地址 → 链上确认 → 入账。
- **安全约束**：API key / webhook secret 不入 Git/前端/DB/日志。
- **权威**：`config_reference.md` §8（`BTCPAY_*` 行）+ `payment_integration_spec.md` §2.1/§2.3。

### Σ4 ⚑ —— 告警触达

```
DISCORD_WEBHOOK_URL=      # Discord 频道 webhook URL（discord.com/api/webhooks/<id>/<token>）
```

- **所指**：单用户站无 on-call → page/ticket 一律推站主 Discord 频道的**告警触达能力**（系统出事你能第一时间知道）。
- **指称物**：站主自己的 Discord 服务器某频道的 Webhook（服务器设置 → 整合 Integrations → Webhook → 新建 → 复制 URL；步骤见 `production_launch.md` §7.2）。
- **态**：`○` 未配置 → alertmanager 渲染 no-op receiver，**容器保持 healthy 但不发告警**（早期「空 URL 起不来」已改裁为 noop 降级，业务不受影响）；`●` 填入后单独 `up -d alertmanager` 并实测。
- **注入点**：生产机 `.env`。
- **作用域**：`alertmanager` 容器（compose entrypoint 渲染）。
- **激活后果**：page 约 30s 内送达频道，消息 title 前缀 `[prod][PAGE]`/`[prod][ticket]` 区分级别。
- **安全约束**：webhook URL 等同发信凭证，不入 Git/前端。
- **权威**：`config_reference.md` §11 + `production_launch.md` §7.2。

---

## 3. 可选符号（按需激活 · 不填不影响开门营业）

### Σ5 ⟠ —— USDT-BSC（币安链）自建直付

```
BSC_ENABLED=false         # 暂停总闸；重新评审前保持 false
BSC_RPC_URL=             # 如 https://bsc-dataseed.binance.org（任意 BSC JSON-RPC，只读）
BSC_USDT_ADDRESSES=      # 静态收款地址池，逗号分隔（0x… 地址，站主自持私钥）
# BSC_USDT_CONTRACT=0x55d398326f99059fF775485246999027B3197955   # 有默认（主网 BEP-20 USDT，18 decimals）
# BSC_CONFIRMATIONS=15    # 有默认
```

- **所指**：USDT（BSC/BEP-20）直付收款（MetaMask / 币安钱包可直发）。
- **指称物**：站主自备钱包（MetaMask/硬件钱包）生成的 **2–3 个专用收款地址**（私钥自持，payment 永不碰私钥；地址数 = 并发 in-flight BSC 订单上限）+ 任一公共 BSC RPC 端点。
- **态**：`⊘` 当前总闸固定为 `false`，即使两键残留也返回 `503 ProviderUnavailable`。恢复时需重新评审后同时开启 `BSC_ENABLED=true` 并配置 RPC 与地址池。
- **注入点 / 作用域**：生产机 `.env` / `payment` 服务（纯 poller `eth_getLogs`，15 块确认）。
- **激活后果**：下单选 USDT-BSC → 收银台出池地址 + 钱包直付按钮。
- **安全约束**：私钥永不入系统；收款资金归集由站主手动做。
- **权威**：`config_reference.md` §8（`BSC_*` 行 + ‡ 可选规则）+ `payment_integration_spec.md` §2A + `OPEN_ISSUES.md` §7.24。

### Σ6 ⌥ —— CNY 法币收款（V免签兜底轨）

```
VMQ_BASE_URL=            # V免签部署地址（vmqphp 自托管）
VMQ_KEY=                 # V免签通讯密钥（md5 验签共享秘密）
```

- **所指**：CNY 收款的**灰色兜底**通道（无需官方商户资质）。
- **指称物**：站主自托管的 V免签（vmqphp）实例。
- **态**：当前**不作为上线前置**——仅在 Σ2（官方微信七键）未配齐、且站主**明确要求恢复灰色兜底轨**时才配。注意合规姿态：CF 已封 CN 来源，若 V免签回调源在大陆 IP 会被 WAF 拦（需路径豁免或回调源出境，见 `production_launch.md` 执行注记 2026-06-13）。
- **作用域 / 安全 / 权威**：`payment` 服务；`VMQ_KEY` 绝不入库/日志/前端；`config_reference.md` §8（`VMQ_*` 行；旧名 `VMQ_COMM_KEY` 已作废）。

### Σ7 ✱ —— 用户反馈触达（Discord 反馈通道）

```
DISCORD_FEEDBACK_WEBHOOK_URL=    # Discord 频道 webhook URL（discord.com/api/webhooks/<id>/<token>）
```

- **所指**：用户通过反馈功能（`POST /v1/feedback`）提交的内容，**实时推站主 Discord 频道**——站主不必盯 ops 后台也能第一时间看到反馈。
- **指称物**：站主自己的 Discord 服务器某频道的 Webhook（服务器/频道设置 → 整合 Integrations → Webhook → 新建 → 复制 URL）。**与告警通道 Σ4 `DISCORD_WEBHOOK_URL` 是不同的 webhook/频道**，建议单建一个如 `#windborne-feedback`，别复用告警频道。
- **态**：`○` 未配置 → admin 服务跳过推送（debug 日志），反馈**照常落库 + 用户照常能在 /me 看回复**，主流程零影响；`●` 填入后反馈创建成功即异步推送一条结构化消息（分类/内容/掩码联系方式/掩码用户标识/时间/反馈 ID/ops 后台指引）。
- **注入点 / 作用域**：生产机 `.env` / `admin` 服务（`:8087`）。改这一键只需重启 admin 单个容器。
- **容错**：推送走后台 goroutine，超时/非 2xx 仅记 `warn` 日志并做 1 次轻量重试，**绝不阻断或拖慢 `POST /v1/feedback`，绝不丢反馈数据**。
- **安全约束**：webhook URL 等同发信凭证，不入 Git/前端/日志；消息对 account_id 与联系方式做**部分掩码**、抑制 `@everyone`/role mention、遵守 Discord 2000 字上限做截断（完整未脱敏内容仍只在 ops 后台可见）。
- **权威**：`config_reference.md` §10b（`DISCORD_FEEDBACK_WEBHOOK_URL` 行）+ `production_launch.md` §7.2b。

### Ξ —— 严格态总闸（ENV）

```
ENV=prod                 # dev|prod；prod 开启支付凭证 fail-fast 校验
```

- **所指**：系统的**态切换主符号**——`ENV=prod` 把支付轨从「缺则休眠」收紧为「按配置严格校验、缺失即拒启」（CNY 二选一、USDT 轨校验等）。
- **当前态**：CD 发布**不强切 `ENV=prod`**，让主站、payment/account/web/gateway 维持上线，缺凭证的外部通道按代码 fallback/disable 单轨运行，不阻断发布。
- **跃迁条件**：待 Σ1–Σ4 对应凭证齐备并逐通道验证通过后，再由站主决定切 `ENV=prod` 严格模式。
- **权威**：`config_reference.md` §1（`ENV` 行）+ §8 †/‡ 规则 + `production_launch.md` §2 checklist。

---

## 4. 已在场符号（基础设施密钥 · 生产机已生成，无需站主再提供）

> 这些是「质」里已经填满的格子——由部署 agent 在生产机用 `openssl`/`genkeys` 生成并落 `.env`（生成命令见 `production_launch.md` §2）。列在此处只为**符号场完整**，站主除非要轮换否则**无需动作**；它们不对应外部「指称物」，故不展开三元卡。

| 符号组（能指） | 所指 | 态 | 生成方式 |
|---|---|---|---|
| `POSTGRES_PASSWORD` | 库超管口令 | ● | `openssl rand -hex 32` |
| `INTERNAL_TOKEN` | 服务间 `X-Internal-Token` 共享秘密 | ● | `openssl rand -hex 32` |
| `ADMIN_TOKEN` | 管理台 `X-Admin-Token`（独立于 INTERNAL_TOKEN） | ● | `openssl rand -hex 32` |
| `ACCOUNT_JWT_PRIVATE_KEY` / `GATEWAY_JWT_PUBLIC_KEYS` | JWT 签发/验签（Ed25519） | ● | `go run ./cmd/genkeys`（不复用 dev/staging） |
| `MINIO_ACCESS_KEY` / `MINIO_SECRET_KEY` | 对象存储凭证 | ● | `openssl rand -hex 16` / `-hex 32` |
| `OBS_HASH_SALT` | 日志 account-id 散列盐 | ● | `openssl rand -hex 32` |
| `GRAFANA_ADMIN_PASSWORD` | Grafana 登录（回环 :3001 + SSH 隧道） | ● | `openssl rand -hex 32` |
| `DEEPSEEK_KEYS` | forge-worker LLM 池（**站主已供 key**；上线前建议 ≥2 把异源） | ● | 站主提供，逗号分隔 |

---

## 5. 站主行动清单（TL;DR · 按优先级）

**P0（开门营业 / 收款，建议依次补齐）**
- [x] **Σ1 ✉ SMTP** 四键（`SMTP_HOST/USER/PASS/FROM`）—— 已激活（阿里云 DirectMail，2026-06-13，465 隐式 TLS）；注册验证码线上可用。
- [ ] **Σ2 ¥ 微信官方** 七键（`WECHATPAY_*`）—— CNY 收款主轨；商户平台七步获取见 `production_launch.md` §2。
- [x] **Σ3 ₿ BTCPay** —— 2026-07-17 裁决暂时停用，保持 `BTCPAY_ENABLED=false`。
- [ ] **Σ4 ⚑ Discord** 一键（`DISCORD_WEBHOOK_URL`）—— 告警触达，强烈建议（缺时系统不崩但你看不到告警）。

**可选（按需）**
- [x] **Σ5 ⟠ BSC** —— 2026-07-17 裁决暂时停用，保持 `BSC_ENABLED=false`。
- [ ] **Σ6 ⌥ V免签** 两键（`VMQ_*`）—— 仅在不走官方微信、要灰色兜底时配。
- [ ] **Σ7 ✱ Discord 反馈** 一键（`DISCORD_FEEDBACK_WEBHOOK_URL`）—— 想在 Discord 直接看到用户反馈再配；与告警 webhook 分开建频道。获取步骤见 `production_launch.md` §7.2b。
- [ ] **Ξ 切 `ENV=prod`** —— 上述凭证齐备并验证后由站主拍板。

**通用纪律（每次填值都遵守）**
- 真实值只写生产机 `/home/ops/windborne/.env`（`600` + `ops:ops`），不写 `.env.example`/Git/DB/前端/日志/截图。
- 多行证书/私钥先 base64 单行化（命令见 `production_launch.md` §2）。
- 填完按 `production_launch.md` §2.1「通道启用顺序」逐通道重启验证（payment → alertmanager → 其它服务）。

---

> **维护**：本文是凭证符号的索引与照填卡；键的权威定义恒以 `config_reference.md` 为准，二者冲突时以 `config_reference.md` 为准并回写本文。新增/作废凭证类键时，先改 `config_reference.md`，再同步本文符号卡与 §1 图例。
