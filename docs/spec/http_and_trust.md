# HTTP 与信任边界（As-built）

事实源：
[gateway.go](../../backend/internal/gateway/gateway.go)、
[bff.go](../../backend/internal/gateway/bff.go)、
[Caddyfile](../../deploy/Caddyfile) 和各服务 HTTP registrar。

## 1. gateway 总规则

请求先经过全局限流；登录路径另有更低的登录限流。gateway 会删除客户端提供的身份与内部头，包括 `X-Account-Id`、`X-User-Id`、`X-Forwarded-User` 和 `X-Internal-Token`。

- `/internal/**`：gateway 固定返回 404。
- `/v1/mcp/releases/**`：公开，由 gateway 自身处理。
- `/me`、`/me/**`：必须验证 JWT，再进入 BFF。
- public：认证注册/登录/刷新/找回、支付 webhook、商品读取、充值预览。
- JWT：改密、wallet balance、orders、payout、assets/entitlements、forge/skills、feedback。

JWT 成功后 gateway 从 token `sub` 注入 `X-Account-Id`；内部调用再注入 `X-Internal-Token`。

## 2. `/me/**` BFF 映射

| 外部 BFF | 下游 |
|---|---|
| `GET /me/dashboard` | 并发读取 wallet、forge jobs、orders、entitlements |
| `/me/wallet` | account `/v1/wallet/balance` |
| `/me/wallet/ledger` | account `/internal/ledger` |
| `/me/orders`、`/me/orders/{id}` | commerce |
| `/me/forge-jobs`、`/me/forge-jobs/{id}` | nailforge |
| `/me/skills`、技能详情/下载/发布/改名/资产化/删除 | nailforge + entitlement |
| `/me/library`、`/me/library/detail` | entitlement |
| `/me/downloads` | entitlement `/internal/access-log` |
| `/me/profile`、`/me/profile/identities` | account |
| `/me/recommendations` | 固定 `{unavailable:true}` |

Dashboard 对每个下游设置 3 秒总超时，四路并发；单路失败时省略对应 key，整体仍返回 200。

## 3. 服务注册面

### Account

- 公开认证：注册、邮箱验证码、密码登录、钱包 challenge/verify、refresh、logout、忘记/重置密码。
- JWT 用户面：改密、绑定 identity、wallet balance。
- 内部资金命令：`/internal/wallet/{reserve,reserve-free,commit,commit-free,release,release-free,credit}`，只接受内部网络与 `X-Internal-Token`；gateway 不代理。
- 内部面：profile、ledger、账户/钱包 operator 动作、outbox。

### Commerce

- 公开：商品详情、充值预览。
- JWT：创建订单、订单详情。
- 内部：mark-paid、按资产查订单、订单列表、operator 列表、outbox。

### Payment

- 公开 webhook：V免签、微信支付、USDT。
- JWT：创建/读取 payout。
- 内部：创建/读取 payment intent、确认 payout、quarantine/intents/payouts operator 动作、outbox。

### Entitlement

- JWT：权益检查、资产下载。
- 内部：grant、资产化、资产详情/软移除、访问日志、重新签名、outbox。

### Nailforge

- JWT：创建/读取/放弃 Forge，回答 clarify，选择 decomposition，附件 CRUD，技能发布/下架/改名/删除。
- 状态更新使用轮询；`GET /v1/forge/{id}/stream` 未注册，当前不声明 SSE 能力。
- 内部：worker phase/billing/acceptance 回调、附件/clarify/decomposition 读取与写入、材料检索与缺口上报、BFF read models、operator 动作、outbox。

### Admin

- JWT 用户面：反馈创建、本人反馈列表和详情。
- admin token 面：反馈管理、LLM key 状态、overview、material requests。

## 4. Admin 访问面

Web 不接入 `internal` 网络，也没有 `/ops` 页面或 `/admin/**` route handler。Caddy 在 Web fallback 前显式对 `/admin`、`/admin/*`、`/ops`、`/ops/*` 返回 404。

Admin 容器只接入 `internal` 网络。当前 operator 入口是 SSH/受控内网请求，并同时要求 `X-Admin-Token`；浏览器静态 token 控制台不属于生产能力。

## 5. 必须保持的不变量

- gateway 对 wallet 只允许精确的 `GET /v1/wallet/balance`；任何 `/v1/wallet/*` 资金命令都必须 404。
- account 的资金命令必须同时位于 `/internal/wallet/*` 并通过共享 internal token guard。
- `/admin*`、`/ops*` 不得重新进入公开 Web route；新增 operator UI 前必须先设计独立管理域、网络入口和短会话认证。
- 未实现的 SSE 不得预注册占位路由；前端继续按 polling 能力消费。

这些问题的状态只在
[实现漂移审计](../audits/architecture_consistency/implementation_spec.audit.md)维护。
