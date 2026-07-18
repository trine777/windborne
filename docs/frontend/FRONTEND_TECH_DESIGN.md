# Windborne 前端技术方案 (FRONTEND_TECH_DESIGN) · v0.2

> 产出: 2026-06-11 · 前端三件套之一（本文=技术架构；UX 蓝图见 [UX_DESIGN.md](UX_DESIGN.md)；逐流程交互逻辑见 [INTERACTION_SPEC.md](INTERACTION_SPEC.md)）。
> 后端契约权威: `eng_spec/api_spec.md`（端点/错误码/分页 O3/错误映射 O4）+ `SECURITY_DESIGN.md` S5（同源/凭据）+ `eng_spec/event_wire_spec.md`（仅语义参考，前端不直连 NATS）。
> 设计语言权威: 风隐蓝紫纸面（冷月白纸面 + 深冷靛蓝结构 + 静青钢蓝强调；2026-06-11 换肤裁决 K1-K7），见 UX_DESIGN §1。

---

## 1. 技术栈（裁决）

| 层 | 选型 | 理由 |
|---|---|---|
| 框架 | **Next.js 15 (App Router) + TypeScript strict** | TECH_DESIGN 既定 Next.js；App Router 利于 landing SSG + 工作台 CSR 分治 |
| 样式 | **Tailwind CSS v4** + 风隐纸面 CSS 变量 token（`--ws-*` 全套并入 `globals.css`，oklch 定值，UX §1.1） | 设计语言已是 token 化，零转换成本 |
| 组件 | 自绘为主 + **Radix UI primitives**（Dialog/Toast/Tabs 等无样式件） | 风隐气质无现成组件库；Radix 只解决可达性 |
| 数据层 | **TanStack Query v5** | 轮询（forge/order/download）是本站交互主形态，内置 refetchInterval/退避/缓存失效 |
| 全局状态 | 仅 auth 一个 **zustand** store；其余全部 server state 归 Query | 单用户站无复杂客户端状态 |
| 表单 | react-hook-form + zod（schema 与 API 校验同源手写） | intent_brief ≤4000 等约束前置 |
| 图标/动效 | lucide-react + CSS 动效（fadeUp/accent hairline 加载条用纯 CSS，辉光体系已退役 K4） | 克制；不引 framer-motion（P1 可加） |
| 测试 | vitest + Testing Library；Playwright E2E（P1） | 对齐 ops_and_deploy §6 |

**不引入**: Redux / SWR / axios / CSS-in-JS / i18n（v0.2 中文单语）。

## 2. 工程结构

```
web/
├── app/
│   ├── (marketing)/            # SSG 区（无鉴权）
│   │   ├── page.tsx            # / landing
│   │   └── buy/[productId]/page.tsx
│   ├── (auth)/                 # 登录注册（无鉴权布局）
│   │   ├── login/page.tsx
│   │   ├── register/page.tsx
│   │   └── reset/page.tsx      # /reset 重置密码兑换页（✅裁决 M5；规格 UX §3.12 / INTERACTION §1.6）
│   ├── (app)/                  # CSR 鉴权区（AuthGuard layout）
│   │   ├── forge/page.tsx          # 锻造工作台
│   │   ├── forge/[id]/page.tsx     # 锻造进度
│   │   ├── pay/[orderNo]/page.tsx  # 统一收银台
│   │   ├── library/page.tsx        # 买家资产库
│   │   └── me/
│   │       ├── page.tsx            # dashboard
│   │       ├── wallet/page.tsx     # 余额+流水+充值
│   │       ├── skills/page.tsx     # owner 技能库
│   │       ├── orders/page.tsx     # 订单
│   │       └── settings/page.tsx   # 改密/登出
│   ├── layout.tsx / globals.css    # 风隐纸面 token + serif/sans/mono 字体栈
├── lib/
│   ├── api/client.ts           # fetch 包装（§4）
│   ├── api/types.ts            # DTO（api_spec 手写镜像, codegen 后替换）
│   ├── api/endpoints/*.ts      # 按 BC 分组的调用函数
│   ├── auth/store.ts           # zustand: {access, status}; refresh 在 localStorage
│   ├── auth/refresh.ts         # 轮换+401 拦截（§5）
│   └── errors.ts               # O4 错误码→UI 文案表
├── components/
│   ├── ui/*                    # 风隐基础件（Button 五级/Card hairline/Chip…）
│   ├── forge/*                 # PhaseTimeline / IntentInput / EscalateCard
│   ├── pay/*                   # QrPanel / ProviderSwitch / AmountNotice
│   └── download/useAssetDownload.ts   # 7 态 hook（SYSTEM_DESIGN 水域既定）
└── next.config.ts / tailwind.config.ts / .env.example
```

## 3. 渲染与路由策略

- `(marketing)` 静态生成（产品页数据构建时拉 `GET /v1/products/:id`，失败回退占位——单用户站商品固定）。
- `(app)` 全 CSR（`"use client"` 边界在 layout），**不做 SSR 鉴权**——access token 在内存，服务端拿不到，也无 SEO 需求。
- AuthGuard：`(app)/layout.tsx` 挂载时若无 access → 静默 refresh 一次 → 失败跳 `/login?next=`。
- 同源部署（SECURITY_DESIGN S5）：API 路径直接 `/v1/* /me/*`，**无 CORS、无 cookie、无 csrf token**。dev 环境用 Next rewrites 代理到 gateway。

## 4. API client 约定

```ts
apiFetch<T>(path, { method, body, idempotencyKey?, signal? }): Promise<T>
```
- 自动注入 `Authorization: Bearer <access>`（auth store 读取）；`Content-Type: application/json`。
- **统一错误形**：非 2xx 解析 `{error:{code,message,detail}}` → 抛 `ApiError{code, http, message, detail}`；`lib/errors.ts` 按 O4 映射表给 UI 文案与动作建议（如 `ErrInsufficient` → "余额不足" + 充值 CTA；`ErrTokenBudgetExceeded` → "意图过大，请精简描述"）。
- **幂等键**：所有会重试的 POST（下单/锻造/publish）由调用方生成 UUID 传 `Idempotency-Key` 头，挂在 mutation 的闭包里使「重试=重放」。
- **分页**（O3）：列表函数签名 `(cursor?) → {items, cursor?}`，配 `useInfiniteQuery`。
- `202` 不是错误：`/v1/forge`(202 受理)、`/v1/assets/:ref/download`(202 DownloadPending+Retry-After) 按正常返回处理，由交互层决定轮询。

## 5. 认证与会话（对齐 SECURITY_DESIGN S2/S5）

- access（15min）只存内存（zustand，不持久化）；refresh（30d）存 `localStorage["wb_refresh"]`。
- **全局恢复**：根 `Providers` 挂 `SessionBootstrap`，任意路由（含首页）冷启动都会用持久 refresh 恢复内存 access；营销顶栏按 `unknown/authed/anon` 呈现恢复骨架/进入工作台/登录注册，不再只在 `(app)` AuthGuard 内恢复。
- **单飞行轮换**：401 → 全局拦截器触发 `refreshOnce()`；同标签页由模块级 promise 去重，跨标签页由 Web Locks 串行化（持锁后重读 localStorage，避免一次性 refresh 并发重用导致整族吊销）→ 成功重放原请求一次；refresh 401/403 → 清 store → 跳登录，429/5xx/网络错保留持久会话。
- 轮换响应的新 refresh **立即覆写** localStorage（一次一换，旧值作废）。
- 登出：`POST /v1/auth/logout {refresh}`（无视结果）→ 清两处 → 跳 `/`。
- 注册/登录成功 → `{jwt, refresh}` 双写 → `next` 跳转。
- 钱包签名登录（TronLink）：challenge→signMessage→verify，v0.2 实装；微信登录 **P1 不渲染入口**（S8）。

## 6. 轮询策略（本站核心交互形态，无 SSE——stream P1 禁用）

| 对象 | 端点 | 间隔 | 终止条件 |
|---|---|---|---|
| 锻造作业 | `GET /v1/forge/:id` | 2s 起，30s 后退 5s | status ∈ {done, failed, rejected} |
| 订单支付 | `GET /v1/orders/:order_no` | 3s | status ∈ {paid, fulfilled, expired}（paid 后继续轮到 fulfilled，10min 封顶） |
| 买家下载 | `GET /v1/assets/:ref/download` | 202 时按 `Retry-After`（初 3s 指数至 30s） | 200/403/410，总封顶 5min 转 timeout（水域 J2 既定） |
| 钱包余额 | `GET /me/wallet` | 充值轮询期间 5s，平时 focus refetch | — |

实现：TanStack Query `refetchInterval` 回调式（依据上次数据动态返回间隔/false）。页面失焦自动暂停（`refetchIntervalInBackground: false`），收银台页例外（保持轮询）。

## 7. 关键 DTO 镜像（lib/api/types.ts 起始集）

`ForgeJob{id,status,phase?,steps[],skill_id?,fail_reason?,estimated_wait?}` · `Order{order_no,status,amount,currency,snapshot,pay_info?}`（placed 态含 pay_info ✅裁决 B1） · `PayInfo{pay_amount,qr?|checkout_link?,is_auto?,expires_at}`（✅裁决 B1：应付额单源=pay_amount；order.amount=不含尾差的标价） · `Wallet{balance,reserved,available,free_forge_quota}` · `LedgerEntry{delta,reason,ref_no,at}` · `Skill{id,name,version,publish_state,doc_status,created_at}` · `LibraryItem{asset_ref,granted_at}` · 错误码联合类型 = api_spec §8 闭集。
字段一律 snake_case 透传（不做 camel 转换，少一层漂移面）。

## 8. 环境与构建

- `.env.example`: `NEXT_PUBLIC_API_BASE=`（留空=同源；dev 填 `http://localhost:8080`）。仅此一键——前端不持有任何 secret。
- 构建产物 standalone，容器化进 compose `web` 服务（ops_and_deploy §1 已留位，edge 网）。
- lint/format: eslint + prettier；CI 进 `make ci`（P1 接入）。

## 9. v0.2 范围闸（与后端 scope 对齐）

**不做**: 微信登录入口、SSE、clarify 多轮澄清 UI（wind one-shot）、skill publish/unpublish 入口（P2）、Discovery/推荐、退款入口（系统外）、移动端深度适配（响应式到 768px 即可）、暗/亮主题切换（只有冷月白纸面亮色；旧深空暗色 P2 备选）。
**做**: §2 全部页面 + 六节点单色锻造时间轴（K5：navy/accent/line）+ 双轨收银台 + 7 态下载 + 首免提示 + 改密。
