# windborne web（前端 v0.2 框架）

Next.js 15 App Router + TypeScript strict + Tailwind CSS v4 + TanStack Query v5 + zustand。

## 启动

```bash
cp .env.example .env.local   # dev 填 NEXT_PUBLIC_API_BASE=http://localhost:8080（gateway）
npm install
npm run dev                  # http://localhost:3000
npm run typecheck            # tsc --noEmit
npm test                     # vitest run（lib 核心单测 C1-C6）
NEXT_PUBLIC_MOCK=1 npm run dev   # mock 模式（后端未就绪期间全流程走查，ACCEPTANCE A5）
```

## 与 gateway 的 dev 代理

- 生产为**同源部署**（SECURITY_DESIGN S5）：`NEXT_PUBLIC_API_BASE` 留空，API 直接走相对路径
  `/v1/* /me/*`，无 CORS、无 cookie、无 csrf token，由 front-proxy 分流。
- dev 设置 `NEXT_PUBLIC_API_BASE` 后，`next.config.ts` rewrites 把 `/v1/*`、`/webhooks/*`、
  `/me/*` 代理到 gateway。
- **`/me/*` 路径同时是页面路由与 API 路径**：`apiFetch` 对 API 请求显式携带
  `Accept: application/json`，dev rewrite 以该头分流（浏览器导航 Accept=text/html → 页面）。
  生产 front-proxy 需采用同等分流策略。
- Tailwind v4 为 CSS-first：无 `tailwind.config.ts`，主题在 `app/globals.css` 经 `@theme`
  引用 `--ws-*` token。

## mock 模式（MSW · ACCEPTANCE D 节）

`NEXT_PUBLIC_MOCK=1` 时 `app/providers.tsx` 动态 import `mocks/browser` 启动 Service Worker
（`public/mockServiceWorker.js`，由 `npx msw init public/` 生成）。env 非 `1` 时该分支为
构建期死代码——**生产构建零引入 msw**（D3，可用 `grep -ri msw .next/static` 验证）。

- `mocks/handlers.ts` — 全端点 handlers（错误体 `{error:{code,message}}`、O3 分页
  `{items,cursor?}`、202+Retry-After、pay_info 统一形，字面对齐 `api_spec`）。
- `mocks/scenarios.ts` — 场景注入器 + 模块级内存 store（hard reload 重置，fixture 种子兜底）。
- `mocks/fixtures.ts` — DTO 同形（snake_case）种子数据。

### 场景开关（三入口，优先级递增）

1. 默认：锻造 3s 排队 + 每相 4s → done；支付 8s→paid、再 4s→fulfilled；下载直接 200。
2. `localStorage["wb_mock"]`：JSON（`Scenario` 形，见 scenarios.ts），跨刷新持久。
3. URL 一次性注入：`/forge?mock=forge_outcome:failed:audit_failed,login:fail`
   （`key:value` 逗号分隔；download 序列写法 `download.asset_x:202.202.200`）。

### 编程接口（worker 启动后挂 `window.__wbMock`；mock 控制面板 UI 后置）

```js
__wbMock.get()                                   // 当前场景
__wbMock.set({ forge_outcome: "failed:ttl_release" })  // 合并改写（自动持久化）
__wbMock.set({ quota_exhausted: true })          // 首免配额耗尽（402 演示）
__wbMock.set({ forge_accept: "saturated" })      // POST /v1/forge → 503（同键重放演示）
__wbMock.set({ order_create: "provider" })       // 下单 → 503 ProviderUnavailable（换键重下单）
__wbMock.set({ login: "fail" })                  // 登录 401（"locked"=423 对外同文案）
__wbMock.set({ pay_paid_after_ms: -1 })          // 订单永不 paid → 倒计时归零 → expired
__wbMock.set({ download: { asset_demo_plain: ["503","503","200"] } }) // 下载 7 态注入
__wbMock.set({ dashboard_missing: ["recent_orders","library_count"] }) // dashboard 降级
__wbMock.expireAccess()                          // 下一个请求强制 401（单飞行轮换演示）
__wbMock.reset()                                 // 场景+内存 store 全部复位
```

**已知 mock 局限（R1-2）**：下载 200 返回的 `signed_url` 为假路径，浏览器顶层导航
不经 MSW（Service Worker 不拦截 document 请求）→ 会落到站内 404 页。真实环境对象存储
URL 带 Content-Disposition 直接触发下载不离开页面；mock 模式验收下载流时以「状态机走到
200 并发起导航」为通过判据。

固定触发位：注册 `provider_uid="taken@example.com"` → 409（R2-2 后标识必须邮箱/手机形）；改密旧密码 `wrong-old!!` → 401；
重置码 `invalid`/`expired`/`used` → 401；TronLink verify signature 传
`expired`/`replay`/`bad` → 对应错误分支。下载默认序列：`asset_demo_pending` 为
202×2 → 200（grant 在途演示），其余资产直接 200。

## 单测（vitest + Testing Library + jsdom）

`npm test`（= `vitest run`，配置 `vitest.config.ts`）。`tests/` 对应 ACCEPTANCE C 节：
C1 `refresh.test.ts`（单飞行轮换重放）· C2 `errors.test.ts`（O4 全码快照）·
C3 `idempotent.test.tsx`（幂等键语义）· C4 `useAssetDownload.test.tsx`（7 态状态机，
fake timers）· C5 `timeline.test.ts`（六节点映射快照）· C6 `format.test.ts`（纯函数）。

## 规格指针（实现严格遵循）

| 文件 | 规格 |
|---|---|
| 技术栈/目录/渲染策略/轮询参数 | `docs/frontend/FRONTEND_TECH_DESIGN.md` §1-§9 |
| 设计 token（globals.css `--ws-*` 全表）/六节点映射/错误文案定稿表 | `docs/frontend/UX_DESIGN.md` §1.1/§1.5/§5.2 |
| 401 单飞行轮换/幂等键/轮询规则/锻造流/支付流/下载 7 态/query keys 与失效矩阵 | `docs/frontend/INTERACTION_SPEC.md` §0/§2/§3/§4/§6 |
| 端点与 DTO 字面（snake_case 透传） | `docs/eng_spec/api_spec.md` |

## 关键落点

- `lib/api/client.ts` — `apiFetch<T>`（Bearer 注入/ApiError/202 正常返回/Idempotency-Key）
  + `apiFetchRaw`（下载 hook 用，含 401 单飞行轮换重放）
- `lib/auth/refresh.ts` — `refreshOnce()` 模块级单飞行 + `wb_refresh` 管理 + logout
- `lib/errors.ts` — UX §5.2 错误文案定稿表（全站文案单源）
- `lib/query/keys.ts` / `invalidation.ts` — INTERACTION §6 key 表与失效矩阵
- `lib/forge/timeline.ts` — 六节点常量表（✅裁决 M1 全站唯一版）
- `components/download/useAssetDownload.ts` — 买家下载 7 态 hook（Retry-After/指数退避/5min 封顶）
- `app/(app)/layout.tsx` — AuthGuard（挂载静默 refresh → 失败跳 /login?next=）

## 已知开口（与 INTERACTION 附录 B / UX 文末清单一致；R2 联调 2026-06-11 收口注记）

1. `doc_status` wire（开口#1）**部分落地**：skill 详情已带；`/me/skills` 列表项与
   `/me/library` 项不带 → 列表位 chip 维持「缺字段不显示」。
2. 历史炉次无 `brief_excerpt`（开口#2）：短码为主标识（wire 实测确认无此字段）。
3. dashboard degraded 形（开口#4）：按数据键缺失分区灰显。
4. ~~`lib/catalog.ts` 商品 id 为占位~~ **已收口**：与后端启动 seed 固定 UUID 对齐
   （backend/internal/commerce/usecase/seed.go；¥100/¥600/¥1000/¥5000 四商品）。
5. ~~ledger `reason` wire 枚举未定稿~~ **已收口**：定稿 = `recharge | forge_commit`
   （首免/release 不落 ledger 行）；词表保留前向兼容键，未知值显示原值。
6. steps[] `node` wire 词表实测 = `wind|reserve|fire|earth|engrave|water|void|escalate`：
   五域名经 `timeline.ts` domain 对位映射，辅助节点回落 `step.phase`。
