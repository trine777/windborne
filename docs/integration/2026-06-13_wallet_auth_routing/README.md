# 2026-06-13 · /me/wallet 登录态仍报 AuthFailed 裸 JSON（P0 边缘路由回归）

## 现象

站主在**已登录**状态下访问 `https://windborneos.com/me/wallet`（直接输地址 / 刷新 / 收藏夹打开），
页面直接渲染后端裸 JSON：

```json
{"error":{"code":"AuthFailed","message":"authentication required"}}
```

## 根因（确认的真实 bug，非"未登录正常 401"）

`/me/*` 是**两套东西共用同一路径**：

- 后端 gateway BFF 命名空间（`api_spec §7.1`）：`/me/wallet`、`/me/wallet/ledger`、
  `/me/profile`、`/me/profile/identities`（新加的链上钱包绑定）等，`gateway.serveMe` 顶部
  无条件 `verify()`，无合法 `Authorization: Bearer` 即返回裸 `AuthFailed` 401。
- 前端 Next.js SPA 页面路由：`/me`、`/me/wallet`、`/me/orders`、`/me/settings` …（CSR 鉴权区）。

二者**在 URL 上完全冲突**。区分二者的唯一依据是 `Accept` 头：

- `web/next.config.ts` 的 dev rewrites **正确**地用 `has: Accept ~ application/json` 分流：
  `apiFetch` 显式带 `Accept: application/json` → gateway；浏览器导航（`Accept: text/html`）
  → 页面。
- **生产边缘 `deploy/Caddyfile`（front-proxy = caddy:2）却只按路径前缀分流**：
  `@api path /v1/* /me/* /webhooks/*` 把**所有** `/me/*` 不分 Accept 一律送 gateway。

于是浏览器对 `/me/wallet` 的**整页导航/刷新**（`Accept: text/html`，且**浏览器顶层导航根本不会带
localStorage 里的 JWT** —— Bearer 只由 JS `apiFetch` 注入）被边缘送进 gateway，gateway 无 token →
裸 `AuthFailed` 401。**与是否登录无关**，完全吻合站主"已登录仍报错"的描述。

> 这不是钱包绑定功能本身的 bug，而是**所有 `/me/*` 账户页**在生产被直接导航/刷新时都会触发；
> 钱包页只是站主恰好刷新到的那一页。前端 `/me/wallet` 是 `○` 静态页（`next build` 证），无 SSR
> 凭证拉取，进一步排除 SSR 鉴权回归。

## 修复

`deploy/Caddyfile`（生产实跑边缘）：把 `/me/*` 从 path-only 改为**按 Accept 分流**，与 dev rewrites 完全一致：

- `/v1/*`、`/webhooks/*` 无页面冲突 → 仍恒走 gateway；
- `/me/*` 仅当 `Accept` 含 `application/json`（即 `apiFetch` 的 XHR）→ gateway；
- 其余 `/me/*`（浏览器导航 `text/html`、Next RSC `text/x-component`、`*/*`）→ web SPA，
  由 `(app)/layout.tsx` 的 `AuthGuard` 统一处理：有 token 渲染，无 token `refreshOnce()` 失败 →
  `router.replace('/login?next=...')`。**永不再把裸 error JSON 暴露给用户。**

同步修了归档中的 `deploy/fly/edge/Caddyfile`（T2 预案，未启用，但同源缺陷，顺手对齐防再引入）。

未登录缺口一并闭合：未鉴权导航 `/me/*` 任意页（wallet/orders/feedback/settings/skills）现在都落到
web → AuthGuard → 跳登录（见证据矩阵 AFTER 段全部 200 落 web SPA）。

## 验证

- `caddy validate` 真配置：Valid configuration。
- **真 `deploy/Caddyfile` 逐字 + stub gateway/web** 端到端路由矩阵：见
  `evidence/routing_matrix.txt`（before 段复现裸 JSON；after 段所有 `/me/*` text/html/RSC → web SPA，
  JSON XHR → gateway 401，钱包绑定端点 `/me/profile/identities` 走 gateway 不变）。
- 前端 `npm run test`：9 files / **70 tests passed**。
- 前端 `npm run build`：成功，`/me/wallet` = 静态页，16/16 页生成。

## 部署注意（关键，CD 有缺口）

本修复只改 `deploy/Caddyfile`（front-proxy 的 bind-mount 配置），**不需要重建任何镜像**。
但 `scripts/release.sh` 第 5 步是 `docker compose up -d`——**bind-mount 文件内容变化不会触发
front-proxy 容器重建**，跑完 CD 仍是旧配置在内存里。故必须在 rsync 新配置后**显式 reload**：

```bash
# 生产机 /home/ops/windborne，二选一（reload 零停机，优先）：
docker compose --env-file .env -f deploy/docker-compose.yml -f deploy/compose.prod.yml \
  exec front-proxy caddy reload --config /etc/caddy/Caddyfile
# 或：
docker compose --env-file .env -f deploy/docker-compose.yml -f deploy/compose.prod.yml \
  restart front-proxy
```

最轻量路径（推荐，避免整轮 release 重建+staging 金线）：把新 `deploy/Caddyfile` 同步到生产机后，
重建 front-proxy 容器使其重挂当前文件。

> **2026-06-13 实战修正（重要）**：`caddy reload` **不足以**让本次改动生效。front-proxy 以
> 单文件 `./Caddyfile:/etc/caddy/Caddyfile:ro` bind-mount，Docker 在容器启动时把挂载钉死到源文件
> **inode**；上一次 CD 的 `rsync` 以「写临时文件 + rename」替换了 `Caddyfile`，源 inode 已变，
> 运行中的容器仍钉旧 inode。于是 `caddy reload` 读到的是容器内被钉住的旧文件——reload 退出 0、
> `caddy validate` 通过，但路由仍是旧的（实测直连 front-proxy `Accept: text/html` 仍 401 裸 JSON；
> host inode=4197893 新内容 vs 容器可见 inode=4249847 旧内容）。**正确做法 = 同步新文件后
> `docker compose ... up -d --force-recreate front-proxy`**（重建容器→重挂当前 inode），随后
> 容器可见新配置、路由生效。即：改 front-proxy bind-mount 配置后必须 force-recreate（或 restart
> 重建挂载），不能只 `reload`。证据见 `evidence/live_verification_prod.txt`。

本次生产实际生效路径 = 同步 `deploy/Caddyfile` → `up -d --force-recreate front-proxy` → 直连 + 经 CF
路由矩阵复验通过（见 `evidence/live_verification_prod.txt`）。

## 站主验证（部署+reload 后）

1. 浏览器**已登录**，地址栏直接打开 `https://windborneos.com/me/wallet` 并刷新 → 正常渲染钱包页
   （余额卡 + 充值区 + 链上钱包绑定区 + 流水），**不再出现裸 JSON**。
2. 退出登录（或隐身窗口）直接打开 `https://windborneos.com/me/wallet` → 自动跳 `/login?next=/me/wallet`。
3. 其余账户页同理：`/me/orders`、`/me/feedback`、`/me/settings`、`/me/skills`。
