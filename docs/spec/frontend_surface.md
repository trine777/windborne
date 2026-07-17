# 前端表面（As-built）

事实源：
[package.json](../../web/package.json)、
[app routes](../../web/app)、
[i18n config](../../web/lib/i18n/config.ts)。

## 1. 技术栈

- Next.js 15.1、React 19、TypeScript 5.7。
- Tailwind CSS 4。
- TanStack Query 5、Zustand 5。
- React Hook Form + Zod。
- Vitest 3、Testing Library、MSW。

## 2. 页面路由

| 区域 | 页面 |
|---|---|
| marketing/auth | `/`、`/buy/[productId]`、`/login`、`/register`、`/reset` |
| Forge | `/forge`、`/forge/[id]` |
| 资产 | `/library`、`/library/[ref]` |
| 账户 | `/me`、`/me/wallet`、`/me/orders`、`/me/skills`、`/me/mcp`、`/me/feedback`、`/me/settings` |
| 支付 | `/pay/[orderNo]` |

应用区 layout 负责认证保护和账户导航。`/me/**` 页面与 gateway BFF 同名，边缘层依赖 `Accept` 头区分页面导航和 JSON API。

## 3. Admin

生产 Web 不提供 `/ops` 或 `/admin/**`。Caddy 对这些前缀显式返回 404，Web 容器也只接入 edge 网络。Operator 访问通过 SSH/受控内网直接访问 admin service，并要求 admin token。

## 4. i18n 工作树快照

当前工作树已出现双语配置：

- locales：`ar`、`en`
- 默认：`ar`
- 阿拉伯语：RTL
- locale cookie：`locale`
- 服务端 layout 根据 cookie 设置 `html lang/dir`

这部分处于未提交工作树，不应误记为 Git 基线 `2b900e0d` 已发布能力。发布前需要以最终 commit、构建产物和线上页面再次刷新本 Spec。

## 5. 前端与后端契约点

- 所有 JSON BFF 调用必须显式发送 `Accept: application/json`，否则 `/me/**` 可能落到 Next 页面。
- 当前 wallet 充值 UI 只提交 `provider:"wechat_vmq"`；后端仍保留 USDT provider 契约，但本页面不提供 TRON/BSC 切换控件。
- 下载依赖 storage host 的预签名 URL，Web 不应改写签名 query。
- Dashboard 允许部分 key 缺失，前端必须把它视为下游降级而非完整空数据。
- Forge SSE route 未注册，页面以轮询/查询状态为准。
