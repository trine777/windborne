# Windborne 前端交互规格 (INTERACTION_SPEC) · v0.2

> 产出: 2026-06-11 · 前端三件套之三（技术架构见 [FRONTEND_TECH_DESIGN.md](FRONTEND_TECH_DESIGN.md)；UX 蓝图见 UX_DESIGN.md）。
> 本文 = **逐流程交互逻辑，状态机级规格，codegen 可直接照写**。
> 契约权威: `eng_spec/api_spec.md`（端点/错误码 O4/分页 O3/202 语义）·
> `eng_spec/payment_integration_spec.md` §1.1/§2.2（reallyPrice/checkoutLink）·
> `PRICING_AND_BILLING.md`（¥5/500c/首免/折扣档）·
> `FORGE_DOMAIN_RESOLUTION.md` R7（fail_reason 闭集）。本文是前端下载状态机与拒绝栈语义的现行落点；
> 其历史设计来源已归档到 `archive/design/SYSTEM_DESIGN.five-domain-synthesis.md`。
> 设计语言权威: 风隐蓝紫纸面（`--ws-*` token 逐字引用，见 UX_DESIGN §1；2026-06-11 换肤裁决 K1-K7，旧深空版已废止）。
> **v0.2 范围闸**（FRONTEND_TECH_DESIGN §9，本文严格遵守）: 不含微信登录、SSE、clarify 多轮澄清 UI、skill publish/unpublish、Discovery/推荐、退款入口。`GET /v1/forge/:id` 的 `pending_clarify?` 字段 v0.2 **忽略不渲染**（wind one-shot，后端不路由 clarify）。
>
> **⚠ v0.7 增量解闸（2026-06-13，forge-0008，本文末 §10 为权威增订）**：附件上传与意图澄清 UI **已落地**——上文 v0.2 范围闸中「附件上传入口」「clarify 澄清 UI / `pending_clarify` 忽略」两条**作废**，以 §10 为准（SSE 仍 deferred，clarify 走 poll）。§2.1 的「无附件入口」、§2.2 的 `UPLOAD_NOT_SUPPORTED` 纯防御、§2.3 的「不渲染提问交互」均被 §10 覆盖。

记法约定：状态机一律给 `状态枚举 / 转移触发 / API 调用 / UI 反馈 / 错误分支全集` 五件；错误分支以 `error.code` 为真相（HTTP 状态仅载体，api_spec §0.1）；DTO 字段 snake_case 透传（FRONTEND_TECH_DESIGN §7）。

---

## §0 横切机制 (Cross-cutting)

### §0.1 401 单飞行轮换重放（FRONTEND_TECH_DESIGN §5 细化为时序）

**参与者**: `SessionBootstrap`（根 Providers，全路由冷启动恢复）· `apiFetch`（lib/api/client.ts）· `refreshOnce()`（模块级单飞行 + Web Locks 跨标签页互斥）· auth store（zustand: `{access, status}`）· `localStorage["wb_refresh"]`。

**时序**（并发请求 A/B 同时撞 401）：

```
请求A ─401─▶ 拦截器 ─┐
请求B ─401─▶ 拦截器 ─┤  共享同一 refreshOnce() promise（模块级变量去重）
                     ▼
        POST /v1/auth/refresh {refresh ← localStorage["wb_refresh"]}
          │ 200 {jwt, refresh'}                  │ 401 AuthFailed（过期/未知/重用检测整族吊销）
          ▼                                      ▼
  ① store.access = jwt（内存）             ① 清 auth store（access=null, status="anon"）
  ② localStorage["wb_refresh"] = refresh'  ② 删 localStorage["wb_refresh"]
     （**立即覆写**——一次一换，旧值作废）   ③ queryClient.clear()
          ▼                                ④ router.replace(`/login?next=${当前路径}`)
  重放 请求A / 请求B（各恰好一次，带新 access）
          │ 重放后仍 401
          ▼
  视同 refresh 失败路径（右列①-④），**绝不二次轮换**
```

**硬规则**：
1. `refreshOnce()` 为模块级 promise 单例：进行中则返回同一 promise；settle 后清空引用。轮换成功的新 refresh **同步立即**写 localStorage（先写 store 后写 storage，两写之间无 await）。
   多标签页不共享模块变量，故另以 `navigator.locks["windborne-auth-refresh"]` 串行化；每个等待者持锁后重新读取最新 refresh，再执行一次轮换。
2. 重放恰好一次：原请求克隆时打标 `_replayed=true`，已标记的 401 不再触发轮换。
3. **白名单不挂拦截器**（防自循环）：`/v1/auth/refresh`、`/v1/auth/login/*`、`/v1/auth/register`、`/v1/auth/logout`、`/v1/auth/password/reset`、`/v1/auth/password/forgot`（✅裁决 M5/R2-3：公开端点，401=AuthFailed 业务分支）。这些请求的 401 直接以 `ApiError` 抛给调用方分支处理。
4. 根 `SessionBootstrap` 在所有路由挂载：`status=unknown` → 调同一个 `refreshOnce()`；401/403 才转 `anon`，网络错/429/5xx 保留 token 并在浏览器 `online` 时重试。`(app)` AuthGuard 只在确定 `anon` 后跳 `/login?next=`，临时网络故障不误登出。
5. 任意响应出现 `AccountSuspended`（403）→ 全局兜底：toast「账号已停用，请联系站主」→ 执行登出清理（§1.4 ②-④ 步，跳 `/`）。

### §0.2 ApiError → 动作建议 分发表（lib/errors.ts，O4 闭集全覆盖 · **文案单源 = UX_DESIGN §5.2**）

> ✅裁决（M7）：本表**不再自带文案列**——全部用户文案以 UX_DESIGN §5.2 定稿表为唯一单源（`lib/errors.ts` 实现源）；本表只维护 `code → 动作建议/重试语义`。

```ts
class ApiError extends Error { code: string; http: number; detail?: unknown }
// 分发函数：UI 统一经此取展示物，禁止散落硬编码文案
errorView(e: ApiError): { message: string; action: Action }  // message 取自 UX_DESIGN §5.2 定稿表（单源）
type Action =
  | { kind: "none" }
  | { kind: "retry"; label: "重试" }                    // 复用原 mutation（同幂等键）
  | { kind: "reorder"; label: "重新下单" }              // reset 后新幂等键（§3.2 例外分支）
  | { kind: "recharge"; label: "去充值"; href: "/me/wallet" }
  | { kind: "login"; label: "去登录"; href: "/login" }
  | { kind: "contact"; label: "联系站主" }
  | { kind: "field"; field: string }                    // 就地表单错，不出 toast
```

| error.code | HTTP | 动作 | 重试语义 / 备注 |
|---|---|---|---|
| `ValidationError` | 400 | field/none | 有子码时按子码（下三行） |
| ├ `INTENT_REQUIRED` | 400 | field:intent_brief | §2.1 |
| ├ `INTENT_TOO_LONG` | 400 | field:intent_brief | §2.1 |
| └ `UPLOAD_NOT_SUPPORTED` | 400 | none | v0.2 无上传入口，防御性保留 |
| `AuthFailed` | 401 | login / field | 423 锁定对外同文案（S6 不泄露锁定）；触发面（登录/改密/reset）分支见 §1.2/§1.5/§1.6 |
| `NonceExpired` | 401 | （§1.3 自动重挑战一次） | |
| `NonceReplay` | 409 | retry（从 challenge 重走） | |
| `ErrInsufficient` | 402 | recharge | §2.2 弹层 |
| `AssetNotEntitled` | 403 | none（附购买入口） | §4.1 denied 态 |
| `SkillNotOwned` | 403 | none | 正常 UI 不可达，出现即工程面 |
| `AccountSuspended` | 403 | contact + 全局登出（§0.1-5） | |
| `ErrNotFound` | 404 | none | |
| `IdentityConflict` | 409 | login | §1.1 |
| `ForgeSessionClosed` | 409 | none | clarify 族，v0.2 不触达（范围闸） |
| `ClarifyTurnStale` | 409 | none | 同上，P1 |
| `Gone` | 410 | none | 同上，P1 |
| `AssetGone` | 410 | contact | §4.1 gone 终态（权益 active 但 blob 下架） |
| `ErrTokenBudgetExceeded` | 422 | field:intent_brief | 零计费（D2 受理闸） |
| `ErrAmountMismatch` | 422 | —（webhook 侧码，前端不触达） | 仅为闭集完整列出 |
| `TooManyActiveSessions` | 429 | none（附「查看进行中」→/me） | |
| （gateway 限流 429，无业务 code） | 429 | 自动退避（有 `Retry-After` 时按秒数提示） | 与 UX_DESIGN §5.2 #14 同源（✅裁决 M7 补行） |
| `ProviderUnavailable` | 503 | reorder（§3.2 例外） | |
| `ForgeQueueSaturated` | 503 | retry（同幂等键重放） | |
| `ObjectStoreUnavailable` | 503 | （§4.1 hook 内退避） | |
| `ErrAmountSlotExhausted` | 503 | reorder | api_spec 注明可能被转译为 ProviderUnavailable，前端两码同 UX |
| `ProductDelisted` | （载体随后端） | none | 按 code 分支，不依赖 HTTP |
| `DownloadPending` | 202 | （§4.1 自动轮询） | **非错误**：唯一以 code 形态出现的非错响应 |
| （HTTP 500 / 解析失败 / 网络层错） | 500/— | retry | message 不透出内部细节（= UX §5.2 #15） |

### §0.3 幂等键生成时机（mutation 创建时一次）

- 携带 `Idempotency-Key` 的 mutation 闭集（v0.2）：`POST /v1/forge`、`POST /v1/orders`。（publish 在范围闸外。）
- **生成时机**：键在 **mutation 实例创建时生成一次**（`crypto.randomUUID()` 存入闭包/ref），而非每次 `mutate` 时：

```ts
function useIdempotentMutation<TIn, TOut>(fn: (v: TIn, key: string) => Promise<TOut>) {
  const keyRef = useRef(crypto.randomUUID());
  const m = useMutation({
    mutationFn: (v: TIn) => fn(v, keyRef.current),
    onSuccess: () => { keyRef.current = crypto.randomUUID(); }, // 成功=意图完结，预备下一个新意图
  });
  const resetIntent = () => { keyRef.current = crypto.randomUUID(); m.reset(); }; // 显式换新意图
  return { ...m, resetIntent };
}
```

- **重试 = 重放**：失败后用户点「重试」复用同键（服务端 `idempotency_keys` 去重 → 不会双下单/双锻造）。
- **例外（必须换键）**：`ProviderUnavailable`/`ErrAmountSlotExhausted` 后的重试 = **重新下单**（payment_integration_spec P5：order 留 placed 由 sweep 收尾，客户重新下单）→ 调 `resetIntent()` 换新键再 `mutate`。`ForgeQueueSaturated` 则相反：**同键重放**（受理重试）。
- 用户修改表单内容后再提交 = 新业务意图 → 提交前调 `resetIntent()`（表单 dirty 即触发）。

### §0.4 轮询暂停/恢复规则

- 全局默认（TanStack Query）：`refetchIntervalInBackground: false`（**失焦/隐藏页即暂停轮询**），`refetchOnWindowFocus: true`（回焦立即 refetch 一次后恢复间隔）。
- **收银台例外**：`/pay/[orderNo]` 页的 order query 设 `refetchIntervalInBackground: true`——用户极可能切去微信/BTCPay 收银台付款，后台必须继续轮询（FRONTEND_TECH_DESIGN §6）。
- `useAssetDownload` 不走 Query 轮询（手写 `setTimeout` 循环，§4.1）：失焦不暂停（总封顶 5min 自带止损），路由卸载时 `AbortController.abort()`。
- 轮询参数总表（FRONTEND_TECH_DESIGN §6 的执行口径，`refetchInterval` 回调式按上次数据动态返回间隔或 `false`）：

| 对象 | 端点 | 间隔 | 终止 |
|---|---|---|---|
| 锻造作业 | `GET /v1/forge/:id` | 2s 起，开始轮询 30s 后退为 5s | `status ∈ {done, failed, rejected}` |
| 订单支付 | `GET /v1/orders/:order_no` | 3s | `status ∈ {fulfilled, expired}`；`paid` 继续轮，自进入 paid 起 10min 封顶（§3.3） |
| 买家下载 | `GET /v1/assets/:asset_ref/download` | 202 按 `Retry-After`，缺省指数 3s→30s | 200/403/410；总封顶 5min 转 timeout |
| 钱包余额 | `GET /me/wallet` | 存在未终态订单（placed/paid）时 5s；平时仅 focus refetch | — |

---

## §1 认证流

### §1.1 注册

**zod 规则**（react-hook-form + zod，与后端 D2/ValidationError 同源手写）：

```ts
const password = z.string()
  .min(10, "密码至少 10 个字符")     // SECURITY_DESIGN：最小 10，NIST 风格无复杂度规则
  .max(256, "密码最长 256 字符");    // 最长 256
// ✅站主裁决 R2-2（2026-06-11）+ 2026-06-13 修订「取消手机号登录」（SECURITY_DESIGN S11.1）：
// 注册标识仅限邮箱（标识即找回通道，v0.2 只有邮件通道）。前端 zod + 后端 Register
// ValidationError 双闸；登录侧同样校验邮箱语法，但绝不探测邮箱是否已注册。
const providerUid = z.string().trim().max(254, "账号最长 254 字符")
  .refine((v) => /^\S+@\S+\.\S+$/.test(v), "邮箱格式不正确");
const registerSchema = z.object({
  provider_uid: providerUid,
  credential: password,
  confirm: z.string(),
}).refine(v => v.confirm === v.credential, { path: ["confirm"], message: "两次输入不一致" });
```

**状态机**：`idle → submitting → authed | error(分支)`

| 转移 | 触发 | API | UI 反馈 |
|---|---|---|---|
| idle→submitting | 表单通过 zod 校验后提交 | `POST /v1/auth/register` body `{provider:"account", provider_uid, credential:{password}}`（2026-06-13 修复：provider 闭集 = account\|wallet，旧值 `"password"` 在真后端必 400） | 按钮 loading，禁重复提交（isPending） |
| submitting→authed | `201 {account_id, jwt, refresh}` | — | **双 token 落地**：①store.access=jwt（内存）②localStorage["wb_refresh"]=refresh ③status="authed" → 跳转 `searchParams.next ?? "/forge"` |
| submitting→error | 非 2xx | — | 见下 |

**错误分支全集**（api_spec §1.1 register 错误码列）：
- `IdentityConflict`(409) → 表单顶部 alert「该账号已注册」+「去登录」链接（携 provider_uid 预填、透传 next）。
- `ValidationError`(400) → 按 `detail` 就地映射字段错；无 detail 时表单顶部「邮箱格式不正确，或密码不符合要求（至少 10 个字符）」（2026-06-13 修订：注册场景不再裸露「请求内容不合法」——该 400 几乎只有标识/密码不合规两类成因）。

### §1.2 密码登录

登录表单对 `provider_uid` 做邮箱语法校验，对密码只查非空：无 `@`/域名等输入在本地提示「邮箱格式不正确」，不发登录请求；邮箱是否存在仍由后端统一 `AuthFailed`，不泄露注册状态。

`idle → submitting → authed | error`；提交 `POST /v1/auth/login/password` body `{provider_uid, password}` → `200 {jwt, refresh}` → 双写 + `next` 跳转（同 §1.1）。

**错误分支全集**：
- `AuthFailed`(401) → 表单顶部「邮箱或密码不正确；如果尚未注册，请先创建账号」。该句提供行动指引但不确认邮箱存在性。**注意**：连续失败 5 次锁 15min 的 423 对外同样返回 `AuthFailed` 文案（SECURITY_DESIGN S6），前端**不做也无法做**锁定区分，不渲染任何「已锁定」暗示。
- `AccountSuspended`(403) → 「账号已停用，请联系站主」。

### §1.3 钱包签名登录（TronLink）完整时序

**状态机**：

```
idle ──连接──▶ connecting ──▶ challenging ──▶ signing ──▶ verifying ──▶ authed
  │                │               │             │            │
  ▼                ▼               ▼             ▼            ▼
wallet_missing   user_rejected   error        user_rejected  error(分支)
（终态·装导引）  （回 idle）     （回 idle）   （回 idle）    （按分支回 idle 或自动重入）
```

| 步 | 转移 | 触发/调用 | 细节 |
|---|---|---|---|
| 0 | idle→wallet_missing | 挂载时探测 `window.tronLink ?? window.tronWeb` 不存在 | 按钮置灰 + 安装导引卡（TronLink 官网链接）；**TronLink 未装分支** |
| 1 | idle→connecting | 点「TronLink 登录」→ `tronLink.request({method:"tron_requestAccounts"})` | 用户在扩展弹窗拒绝/超时 → toast「已取消连接」→ 回 idle |
| 2 | connecting→challenging | 取 `address = tronWeb.defaultAddress.base58` | `POST /v1/auth/login/wallet/challenge` body `{address, chain:"tron"}` → `200 {nonce, expires_at}` |
| 3 | challenging→signing | 收到 nonce | `signature = await tronWeb.trx.signMessageV2(nonce)`；UI 提示「请在 TronLink 中确认签名」 |
| 4 | signing→verifying | 拿到 signature | `POST /v1/auth/login/wallet/verify` body `{address, chain:"tron", nonce, signature}` |
| 5 | verifying→authed | `200 {jwt, refresh}` | 双写 + next 跳转（同 §1.1） |

**错误分支全集**：
- challenge：`ValidationError`(400) → 「钱包地址格式异常」，回 idle。
- signing：**拒签** → toast「已取消签名」回 idle（nonce 在 `expires_at` 前仍可重签：重入直接从步 3 起）。
- verify：
  - `NonceExpired`(401) → **过期 nonce 分支**：自动重发 challenge **恰好一次**（提示「签名已过期，正在重新发起…」），仍失败 → 回 idle 报错。
  - `NonceReplay`(409)（nonce 单次消耗被重放）→ 「签名请求已失效，请重试」→ 回 idle，从步 2 重走。
  - `AuthFailed`(401) → 「签名验证失败」→ 回 idle。
  - `AccountSuspended`(403) → 同 §1.2。

### §1.4 登出

触发：settings 页「退出登录」。顺序（FRONTEND_TECH_DESIGN §5）：
① `POST /v1/auth/logout` body `{refresh: localStorage["wb_refresh"]}`——fire-and-forget，**无视结果**（revoke 幂等，replay 也返 200）；
② 清 zustand（access=null, status="anon"）；③ 删 `localStorage["wb_refresh"]`；④ `queryClient.clear()`；⑤ `router.replace("/")`。

### §1.5 改密（成功后强制重登）

zod：`{old_password: z.string().min(1), new_password: password, confirm}` + refine（confirm 一致、`new_password !== old_password`「新密码不能与当前密码相同」）。

`idle → submitting → relogin | error`：
- 提交 `POST /v1/auth/password/change` body `{old_password, new_password}` → `200 {}`。
- **成功后强制重登**（后端已吊销该账号全部 refresh family，✅O10；当前 access 至多再活 15min 但前端不续命）：toast「密码已修改，请重新登录」→ 执行 §1.4 的 ②③④ 步 → `router.replace("/login")`（不带 next，安全事件后回登录原点）。
- 错误分支全集：`AuthFailed`(401) → field:old_password「当前密码不正确」；`ValidationError`(400) → 字段就地错。

### §1.6 忘记密码 · 邮箱验证两步找回（`/reset` 公开页 · ✅裁决 M5 + R2-3 改版 2026-06-11）

页面 = UX_DESIGN §3.12（两步卡）；路由 `(auth)/reset/page.tsx`（FRONTEND_TECH_DESIGN §2）；两端点均在 §0.1-3 白名单内（401 = 业务分支，不触发轮换）。入口 = 登录页密码 tab「忘记密码？」文字链（✅R2-1）。

**第一步 · 请求重置码（request 段）**

zod：`{provider_uid: z.string().trim().min(1, "请输入注册邮箱").refine(v => /^\S+@\S+\.\S+$/.test(v), "请输入有效邮箱")}`。

`idle → requesting → sent`：

| 转移 | 触发 | API | UI 反馈 |
|---|---|---|---|
| idle→requesting | 表单通过 zod 校验后提交 | `POST /v1/auth/password/forgot` body `{provider_uid}` | 按钮 loading |
| requesting→sent | 恒 `200 {}`（防枚举，api_spec §1.1） | — | info 条「如果该邮箱已注册，重置码已发送（30 分钟内有效），请查收邮件」→ 自动展开第二步表单并聚焦重置码输入 |
| requesting→idle | 网络层错 | — | `NetworkError` 文案（UX §5.2 #15），可重试 |

防枚举纪律：**成功提示永远同形**，不区分账号存在性；60s 冷却后才可重发（本地计时，防误触多发）。
辅注（页面常驻次级文案）：「收不到邮件或遇到其他问题？请联系站主」（mailto，H1 单源）+「已有重置码？直接填写下方表单」。

**第二步 · 兑换（redeem 段，原 M5 规格不变）**

zod：`{one_time_token: z.string().trim().min(1, "请输入重置码"), new_password: password}`（`password` 同 §1.1：min 10 / max 256）。

`idle → submitting → done | error`：

| 转移 | 触发 | API | UI 反馈 |
|---|---|---|---|
| idle→submitting | 表单通过 zod 校验后提交 | `POST /v1/auth/password/reset` body `{one_time_token, new_password}` | 按钮 loading，禁重复提交 |
| submitting→done | `200 {}` | — | 成功 toast「密码已重置，请用新密码登录」→ `router.replace("/login")`（后端已吊销该账号全部 refresh family，O10；端点不返回 token，**不自动登录**） |
| submitting→error | 非 2xx | — | 见下 |

**错误分支全集**：
- `AuthFailed`(401, token 无效/过期/已用) → 表单顶错误条「重置码无效或已过期，请重新发送或联系站主」（token 由 S11.2 邮箱链或 operator `reset-credential` 签发，TTL 30min 单次有效，api_spec §1.1/§9.2）。
- `ValidationError`(400) → 字段就地错。

---

## §2 锻造流（核心）

### §2.1 提交前置校验（/forge 工作台）

- `intent_brief`：`trim()` 后非空（本地镜像 `INTENT_REQUIRED`）；长度 ≤ 4000（本地镜像 `INTENT_TOO_LONG`，`INTENT_MAX_CHARS=4000`，按 Unicode code point 计）。输入框右下角实时计数 `n / 4000`（超限时计数变 `--ws-error` 且禁提交）。
- v0.2 **无附件上传入口**（`materials_ref` 不出现在 UI；`UPLOAD_NOT_SUPPORTED` 仅作防御映射）。
- 提交按钮（Primary·`--ws-navy` 实底 paper 字，K 裁决按钮体系）旁挂**计价徽章**：`wallet.free_forge_quota > 0` → 「首锻免费」chip（`--ws-info`，✅裁决 C：与 UX §3.3 徽章同色）；否则 → 「本次锻造 ¥5（500 credits）」；`wallet.available < 500 且 quota=0` → 按钮仍可点（由 402 分支接管），徽章转 `--ws-warning`「余额不足」预警。
- 预期管理文案（常驻输入区下方，Caption/`--ws-ink-soft`）：「AI 深度锻造通常需要数分钟，提交后可随时回来查看进度」——**分钟级耗时，不设秒级预期**。

### §2.2 POST /v1/forge 分支全集

调用：`POST /v1/forge` body `{intent_brief}` + `Idempotency-Key`（§0.3）。提交态 `submitting`（按钮 loading）。

| 响应 | 分支处置 |
|---|---|
| `202 {forge_id, status:"queued"}` | ① invalidate `['wallet']`（余额徽章刷新：付费路径 reserved+500；首免路径配额尚未消耗，见 §2.6）② invalidate `['forge','jobs']` ③ `router.push(/forge/${forge_id})` |
| `400 ValidationError` 子码 `INTENT_REQUIRED` | 就地表单错「请先描述你的锻造意图」 |
| `400` 子码 `INTENT_TOO_LONG` | 就地表单错「意图描述超过 4000 字，请精简」 |
| `400` 子码 `UPLOAD_NOT_SUPPORTED` | toast「当前版本暂不支持附件」（防御分支） |
| `422 ErrTokenBudgetExceeded` | 输入区上方 inline alert（`--ws-warning`）「意图过大，请精简描述」+ 说明「本次未扣费」。表单保留原文供精简 |
| `402 ErrInsufficient` | **充值 CTA 弹层**（Dialog·`--ws-paper` 底 + hairline 边 + `--ws-shadow-lg`）：「余额不足——锻造一次 ¥5，当前可用 ¥{available/100}」+ Primary「去充值」→ `/me/wallet`（携 `?intent=keep`，工作台草稿存 sessionStorage 返回恢复）+ Ghost「再想想」 |
| `429 TooManyActiveSessions` | inline alert「同时进行的锻造已达上限，请等待现有锻造完成」+ 链接「查看进行中的锻造」→ `/me`（recent_jobs） |
| `503 ForgeQueueSaturated` | inline alert「锻造队列已满，请稍后再试」+「重试」按钮（**同幂等键重放**，§0.3） |
| 401 | §0.1 全局拦截器透明处理 |

### §2.3 进度页轮询状态机（/forge/[id]）

数据源：`GET /v1/forge/:id` → `ForgeJob{id, status, phase?, steps[], skill_id?, fail_reason?, estimated_wait?}`。轮询 2s 起、30s 后 5s，终态停（§0.4）。`ErrNotFound`(404) → 空态「锻造不存在」+「返回工作台」。

**状态机**（status 为主轴，forging 内以 phase 分子态；pending 按 queued 同等处理 ✅裁决 C）：

```
pending ──▶ queued ──▶ forging[clarifying → forging → auditing → documenting] ──▶ done
   │           │                │
   │           │                ├──────────────────────────────▶ failed(fail_reason)
   └──abandon──┴──abandon──▶ rejected ◀──abandon/D3──┘
```

**时间轴六节点映射**（✅裁决 M1·全站唯一版，与 UX_DESIGN §1.5 同源；PhaseTimeline 组件）：

节点不再按器官着色（K5·2026-06-11 换肤裁决，五器官色退役）——一律按**状态**着色：已完成 = `--ws-navy` 实心、当前 = `--ws-accent` 实心 + opacity 脉动、未到 = `--ws-line` 空心；节点名 mono kicker（`.ws-kicker`）。

| 时间轴节点 | 对应 status/phase | 锻造域 | 节点文案 |
|---|---|---|---|
| 1 排队 | `status ∈ {pending, queued}` | —（未入域） | 「排队中」+ `estimated_wait` 有值时「预计等待 ~N 分钟」 |
| 2 解析 | `phase=clarifying` | wind | 「解析意图」（v0.2 one-shot，**不渲染任何提问交互**） |
| 3 锻造 | `phase=forging` | fire | 「锻造中」 |
| 4 审查 | `phase=auditing` | earth | 「质量审查」 |
| 5 成文 | `phase=documenting` | water | 「生成文档」 |
| 6 沉淀 | （void 旁路，无对外 phase） | void | 「沉淀」 |

> ✅裁决（M1）：沉淀（void）节点出现在时间轴末位但属旁路收尾——**`status=done` 即解锁下载 CTA**，沉淀节点只播放收尾补完动画，**不阻塞交付**。

**节点视觉规则**（K5 单色态射，辉光体系退役 K4）：当前活跃节点 = `--ws-accent` 实心圆点 + opacity 脉动（排队节点活跃时同此，不再单设中性灰）；已完成 = `--ws-navy` 实心点；未到达 = `--ws-line` 空心点（1px line 边）；节点间连线 = 已完成段 navy 1px hairline、活跃段 accent hairline 流动（`ws-windbar`）、未到段 line 1px。页面常驻副文案：「锻造为分钟级过程，可离开本页，进度不会丢失」。

**步骤流水 StepLog**（✅R2-4 · 2026-06-12 升级，nail：`interaction_design_orchestrator`，GitHub Actions job steps 模式；`components/forge/StepLog`）：

- `steps[]` 不再是节点下挂裸文本行，升级为时间轴下方独立流水卡（hairline 边框 + 行分隔）。
- 每行 = 状态符（`ok`→`✓` navy / `error`→`✕` error / 进行中→`●` accent）+ 节点中文 label（timeline.ts 单源映射，未知 node/phase 行跳过——M7 同律）+ mono 本地时戳 `HH:mm:ss` + **步间耗时**（`steps[i].at - steps[i-1].at`，首行基准 = `created_at`；紧凑形 `42s`/`3m12s`/`1h02m`，工具 `stepDuration` 单源）。
- `confirm` 因缺料触发自动扩大检索时，后台会产生 `confirm → materials → confirm` 内循环；StepLog 将其折叠为**一条**「确认范围」逻辑行（最终状态/总耗时），并隐藏嵌套补料 trace，避免让用户误以为存在两个人机确认门。原始尝试仍保留在后端 trace。`clarify` 的常态文案为「检查需求完整性 / 无关键信息缺失时自动继续」；只有 `pending_clarify` 存在时才出现澄清问答面板。
- 进行中行：wire 末尾 `state=started` 行升级为 live 行；wire 未给则按 `activeNodeIndex` 合成（label = 节点 activeText）。live 行 = accent 实心点 + **秒级跳动计时**（`elapsedClock`，起点 = 上一步 `at` ?? `created_at`）。**K4 动效纪律不破**：跳动数字非动画源，页面唯一动画源仍是 PhaseTimeline 脉动/流动。
- 头部右侧总计时：进行中 = `已进行 mm:ss`（now − `created_at` 跳动）；终态 = `共 mm:ss`（末步 at − `created_at` 静止）；`created_at` 缺失（旧 mock 历史兜底）→ 不显示。
- `ForgeJob.created_at`（JobView wire 实有）补入前端类型，为计时基准。

**轮询错误子状态**（✅R2-4 修复：此前非 404 查询错误永远骨架屏 = dead-end，违 PR-ID-02/03）：`q.isError && !job` 且非 404 → 错误文案（errorView 单源）+ Secondary「重试」（refetch）+ 文字链「返回工作台」。已有数据时轮询失败 → 保持 stale 数据照常渲染（TanStack 默认）。

**标签页 title 随状态**（✅R2-4，GitHub PR tab 模式）：job 加载后 `document.title = "{statusChip.label} · 炉次 {短码} · windborne"`，卸载还原——「可以离开此页」承诺的补完，挂后台标签也能感知锻成。

**炉次号复制**（✅R2-4，GitHub copy-SHA 模式）：头部炉次短码为按钮，点击复制完整 id，`✓ 已复制` 反馈 2s 还原 + `aria-live` 播报；剪贴板不可用静默忽略。

### §2.4 终态渲染

**done**（`skill_id` 必有值；**status=done 即解锁下载 CTA**——时间轴沉淀节点收尾补完动画不阻塞，✅裁决 M1）：
- 成功面板（`--ws-success` 指示灯）：「锻造完成」。
- 补拉 `GET /me/skills/:skill_id` 取 `Skill{manifest, doc_status, ...}`；技能名/版本 = `skill.manifest.name` / `skill.manifest.version`（✅裁决 M4：manifest jsonb 为单源——/me 详情读模型无顶层 name/version；`/me/skills` 列表缓存命中时以列表项兜底先行展示）。
- **owner 下载 CTA**（Primary）：走 §4.2 owner hook（`GET /me/skills/:id/download`）。
- `doc_status === "pending"` → CTA 旁挂 chip「文档补充中」（`--ws-warning`，radius-sm 4px）+ tooltip「说明文档稍后自动补全，不影响现在下载使用」（水铁律：**下载从不因 doc 缺失受阻**）。chip 刷新依赖 focus refetch（DeliverableUpgraded 后端事件就绪后读模型自然翻转，前端不加专门轮询）。
- 次级链接「前往我的技能库」→ `/me/skills`。
- 终态时 invalidate：`['wallet']`（commit/commit_free 已生效）、`['skills']`、`['forge','jobs']`、`['dashboard']`。

**failed**：错误面板（`--ws-error`）+ **fail_reason 8 值文案表**（FORGE_DOMAIN_RESOLUTION 闭集：开放 text 收窄为应用层枚举，前端对未知值走兜底行）：

| fail_reason | 用户文案 |
|---|---|
| `ttl_release` | 「锻造超时已终止」 |
| `pipeline_error` | 「锻造执行出现异常」 |
| `audit_failed` | 「质量审查未通过，本次锻造未达交付标准」 |
| `token_budget_exceeded` | 「锻造规模超出预算被终止」 |
| `accept_timeout` | 「受理超时，任务未能开始」 |
| `enqueue_lost` | 「任务投递失败」 |
| `escalate_abort` | 「锻造需要人工裁夺而中止」 |
| `artifact_upload_failed` | 「产物保存失败」 |
| （未知/缺省） | 「锻造未能完成」 |

每个 failed 面板**必带不扣费说明**（Body/`--ws-ink-soft`）：「本次锻造未扣费——预留的 credits 已自动退回；若为首锻，免费额度不消耗」+ Primary「重新锻造」→ 回 `/forge` 预填原 `intent_brief`（**新 forge = 新幂等键 = 新计费**，DEC-4）。

**rejected**：中性终态面板：「该锻造已取消，未扣费」+「返回工作台」。

### §2.5 abandon 交互

- 入口：进度页右上 Danger Ghost 按钮「放弃本次锻造」，仅 `status ∈ {pending, queued, forging, clarifying}` 时渲染（✅裁决 C：补 pending 态，按 queued 同等；v0.7：`clarifying` 等待澄清时亦可放弃，零扣费）。
- 确认弹窗以 **UX_DESIGN §4.4 为准**（✅裁决 C：Radix **AlertDialog**，`--ws-paper` 底 + hairline 边 + `--ws-shadow-lg` + `--ws-radius-md`）：标题「放弃这一炉？」· 正文「锻造将立即终止。进行中的炉次放弃后不会扣费。」· [继续锻造]（Secondary，默认焦点）· [放弃]（Danger）。
- 确认 → `POST /v1/forge/:id/abandon` body `{}`：
  - **乐观更新**：立即 `setQueryData(['forge','job',id], …status:"rejected")` 并停轮询、按钮转禁用。
  - `200 {status:"rejected"|"failed"}` → 以**响应实际终态**覆写缓存（forging 段 abandon 走 fail_release 可能返 `failed`，R7）；两种返回 UI 文案统一「已取消，未扣费」。invalidate `['forge','job',id]`、`['forge','jobs']`、`['wallet']`。
  - `ErrNotFound`(404) → 回滚乐观更新 + toast「锻造不存在」。
  - 网络失败 → 回滚乐观更新 + toast retry（abandon 天然幂等，可放心重发；终态重放返当前态，幂等吸收）。

### §2.6 free_forge_quota 的 UI 反馈

- 真相源：`GET /me/wallet` 透传 `free_forge_quota`（O8）。
- 工作台计价徽章逻辑见 §2.1。**口径必须诚实**（api_spec §1.2：reserve-free 不动 quota，commit-free 才消耗，release-free 复原）：
  - 提交后（202）：invalidate `['wallet']` → 首免路径下徽章显示「首锻免费·进行中」（quota 仍为 1，不预扣显示）。
  - 终态 done：invalidate `['wallet']` → quota 翻 0，工作台徽章自然切换为「¥5/次」；进度页 done 面板若检测到 quota 0→（本次为首免）toast「已使用首锻免费额度」。
  - 终态 failed/rejected：invalidate `['wallet']` → quota 复原为 1，徽章回「首锻免费」（与 §2.4 不扣费说明呼应）。

---

## §3 充值 / 购买流

### §3.1 档位选择与下单

- 充值入口 `/me/wallet`（✅裁决 M8：本节为胜出版——credits 充值全流程「三档卡 + provider 双卡 + 下单」在钱包页就地完成；`/buy` 不再有 credits_pack 变体，UX §3.5/§3.9 已对齐）：三档卡片（PRICING §1：¥100=20 次 / **¥600 八折**=150 次·等效 ¥4 / **¥1000 六五折**=307 次·等效 ¥3.25），展示「到账 credits / 等效单价 / 可锻次数」；`product_id` 来自构建时商品配置（单用户站商品固定，seed 由站主制备 O11）。¥5000 nail_pack 走 `(marketing)/buy/[productId]` 产品页（构建时拉 `GET /v1/products/:id`，错误 `ErrNotFound`/`ProductDelisted` → 构建回退占位）。
- **provider 选择 UI（微信/USDT 双卡）**：两张可选卡（选中态只用 `--ws-accent` 边框，**不加任何辉光**——辉光体系已退役 K4 ✅裁决 C）——「微信支付」(`wechat_vmq`，扫码) /「USDT-TRON」(`usdt_btcpay`，链上转账)。默认选中微信；必选其一（provider 必传，O5）。
- 下单：`POST /v1/orders` body `{product_id, provider}` + `Idempotency-Key`（§0.3）。

**状态机**：`idle → placing → redirecting | error`

| 响应 | 处置 |
|---|---|
| `201 Order{order_no, status:"placed", amount, currency, pay_info}` | invalidate `['orders']` → `router.push(/pay/${order_no})` |
| `ValidationError`(400) | toast 通用文案（UI 已强制 provider，必传缺失属工程面） |
| `ProductDelisted` | 卡片置灰 + 「商品已下架」 |
| `503 ProviderUnavailable` | **下单失败分支**：inline alert「支付通道暂不可用，请稍后重试或换一种支付方式」+「重新下单」（**`resetIntent()` 换新幂等键**，P5：旧 order 留 placed 由 sweep 收尾）+ 建议切另一 provider 卡 |
| `503 ErrAmountSlotExhausted` | 同上 UX：「同价订单过多，请稍后重试」+ reorder（USDT δ 池耗尽；若被后端转译为 ProviderUnavailable 则自然落上行） |
| 401 | §0.1 透明处理 |

### §3.2 收银台状态机（/pay/[orderNo]）

数据源：`GET /v1/orders/:order_no`（jwt+owner）→ `Order{order_no, status, amount, currency, snapshot, pay_info?}`——`status=placed` 时含 `pay_info` 透传（✅裁决 B1：形 `{pay_amount, qr?|checkout_link?, is_auto?, expires_at}`，与下单 201 响应同形；硬刷新可恢复 QR/checkout_link，不再依赖路由 state/Query 缓存兜底）。轮询 3s，**后台不暂停**（§0.4 收银台例外）。`ErrNotFound`(404) → 空态「订单不存在」。

```
placed ──(webhook/poller settle)──▶ paid ──(履约 saga)──▶ fulfilled
   │                                                        ├─ credits_pack → 余额动效 → /me/wallet
   └──(TTL 过期)──▶ expired                                  └─ nail_pack   → /library
```

| 状态 | UI 渲染 |
|---|---|
| `placed` | **按 provider 分轨**（下两小节）+ 倒计时（自 `pay_info.expires_at`，mm:ss，`--ws-font-mono` 等宽 ✅裁决 C）+ 金额区 + 「订单号 {order_no}」Caption |
| `paid` | 收起支付面板 → 状态指示灯 opacity 脉动（`--ws-info`）+ accent hairline 加载条：「**已收款，入账中…**」；继续 3s 轮询，自进入 paid 起 **10min 封顶**——超时停轮询，转「入账处理中，请稍后在钱包查看」+「手动刷新」按钮 |
| `fulfilled` | `snapshot.kind === "credits_pack"`：invalidate `['wallet']`、`['wallet','ledger']`、`['orders']`、`['dashboard']` → 余额数字滚动动效 + `--ws-success` 状态点（静止，辉光退役 K4）→ `router.replace("/me/wallet")`。`snapshot.kind === "nail_pack"`：invalidate `['library']`、`['orders']`、`['dashboard']` → 「已入库」→ `router.replace("/library")` |
| `expired` | 过期面板：「支付窗口已结束」+ Primary「重新下单」→ 返回档位/产品页重新 `POST /v1/orders`（**新幂等键**） |

**本地倒计时到 0 的安全规则**（先于服务端 expired 翻转时）：立即以遮罩盖住 QR/支付按钮（防止用户在 V免签订单过期后继续付款形成「无订单转账」，payment_integration_spec P4），文案「支付窗口已结束，请勿再付款；如已付款请联系站主」；继续轮询至服务端 `expired` 落定后切换为重新下单 CTA。**服务端状态是唯一真相，本地倒计时只做防护遮罩，不做状态翻转。**

### §3.3 微信轨（wechat_vmq）：QR + reallyPrice 展示逻辑

- 渲染 `pay_info.qr`（V免签 `payUrl` 字符串）为二维码（本地 QR 组件绘制）。
- **应付额 ≠ 标价的展示与文案（必须显著）**——payment_integration_spec §1.1/P1：应付金额单源 = `pay_info.pay_amount`（✅裁决 B1；CNY 轨 = V免签 `reallyPrice`，服务端对并发同价单错位最大约 ±0.09），可能 ≠ 商品标价 `amount`：
  - 金额主位**只展示 `pay_info.pay_amount`**（Display 32px mono，`--ws-ink`）：「请支付 **¥{pay_amount}**」。
  - `pay_amount !== amount` 时追加醒目行（`--ws-warning`）：「实付金额与标价（¥{amount}）可能相差几分钱（并发错位最大约 ±0.09 ✅裁决 C），属正常的订单识别尾差——**请务必按上方金额原样支付**，到账权益按标价计算（折扣档按业务额取档，尾差不影响）」。
  - `pay_info.is_auto === 1`（通用收款码需手动输金额）时再加一条警告：「扫码后请**手动输入与上方完全一致的金额**，金额不符将无法自动到账」。
- 倒计时基准 = `pay_info.expires_at`（V免签 timeOut，默认约 5min）。

### §3.4 USDT 轨（usdt_btcpay）：checkoutLink 新窗口 + 返回检测

- 不在本站渲染链上支付细节：金额行展示应付 USDT = `pay_info.pay_amount`（base+δ，6dp；✅裁决 B1：**不取 `order.amount`**——amount 是不含尾差的标价，照付会少付 δ）+ 复制按钮 + Primary 按钮「前往支付（BTCPay 收银台）」→ `window.open(pay_info.checkout_link, "_blank", "noopener")`（payment_integration_spec §2.2 `checkoutLink` = 托管收银台，含独占 T 地址与精确金额）。
- 辅助文案：「将在新窗口打开收银台，请按页面金额**精确转账**（TRON 网络）；确认约需 36 秒链上确认」。
- **返回检测**：`visibilitychange`/`window focus` → 立即 `refetchQueries(['orders', orderNo])`（不等下一个 3s tick）；后台轮询本就不暂停（§0.4 例外），双保险。
- 倒计时 30min（`pay_info.expires_at` = invoice `expirationTime`）。

---

## §4 下载流

### §4.1 买家下载 `useAssetDownload(asset_ref)`（7 态，SYSTEM_DESIGN 水域 §3-4 / J2）

端点：`GET /v1/assets/:asset_ref/download`（jwt+entitlement）。无状态可重入 hook，**手写定时循环非 Query**（§0.4）。

**hook 接口（伪代码级）**：

```ts
type DownloadState =
  | { phase: "idle" }
  | { phase: "requesting" }                                    // 首调在途
  | { phase: "preparing"; retryAfterSec: number; elapsedSec: number }  // 202 轮询中
  | { phase: "downloading" }                                   // 已拿 signed_url，触发浏览器下载
  | { phase: "done"; expiresAt: string }
  | { phase: "denied" }                                        // 403 AssetNotEntitled
  | { phase: "gone" }                                          // 410 AssetGone（终态，不重试）
  | { phase: "unavailable"; nextRetryInSec: number }           // 503 退避中
  | { phase: "timeout" };                                      // 5min 封顶

function useAssetDownload(assetRef: string): {
  state: DownloadState;
  trigger: () => void;   // idle/done/denied/gone/unavailable/timeout 态可（重）入
  retry: () => void;     // === trigger（语义别名，错误态 CTA 用）
}
```

**循环伪代码**（202 按 `Retry-After` 指数 3s→30s，总封顶 5min；J2/O 政策已裁决）：

```ts
async function run(startedAt: number, attempt: number) {
  const res = await rawFetch(`/v1/assets/${assetRef}/download`, { signal });
  switch (true) {
    case res.status === 200: {                       // {signed_url, expires_at}
      set({ phase: "downloading" });
      window.location.assign(body.signed_url);       // 触发浏览器下载（同窗导航，不开新页）
      set({ phase: "done", expiresAt: body.expires_at });
      return;
    }
    case res.status === 202: {                       // code=DownloadPending（非错，grant 在途）
      const ra = parseInt(res.headers.get("Retry-After") ?? "") 
                 || Math.min(3 * 2 ** attempt, 30);  // 头缺省→本地指数：3,6,12,24,30,30…
      if (elapsed(startedAt) + ra > 300) return set({ phase: "timeout" });   // 5min 封顶
      set({ phase: "preparing", retryAfterSec: ra, elapsedSec: elapsed(startedAt) });
      schedule(() => run(startedAt, attempt + 1), ra * 1000);
      return;
    }
    case code === "AssetNotEntitled": return set({ phase: "denied" });        // 403
    case code === "AssetGone":        return set({ phase: "gone" });          // 410·终态
    case code === "ObjectStoreUnavailable": {                                 // 503·退避重试
      const ra = Math.min(3 * 2 ** attempt, 30);
      if (elapsed(startedAt) + ra > 300) return set({ phase: "timeout" });
      set({ phase: "unavailable", nextRetryInSec: ra });
      schedule(() => run(startedAt, attempt + 1), ra * 1000);
      return;
    }
    // 401 → §0.1 拦截器透明轮换重放；400 ValidationError → 通用错误 toast（工程面）
  }
}
```

**UI 反馈映射**（library 列表行内按钮 + 状态文案）：

| phase | 按钮/文案 |
|---|---|
| idle | 「下载」（Wind=accent 变体按钮：透明底 `--ws-accent` 边字） |
| requesting / downloading | 按钮 loading |
| preparing | accent hairline 加载条 + 「正在为你准备下载…（自动重试中）」 |
| done | 「已开始下载」（2s 后自动回 idle 允许重下） |
| denied | 「你还没有该资产的下载权益」+ 购买入口 |
| gone | 「下载已停止——该文件已不可用，你的权益仍在，请联系站主恢复」（文案 = UX §5.2 #10 ✅裁决 M7；**不渲染重试**） |
| unavailable | 「存储服务暂不可用，{n}s 后自动重试」 |
| timeout | 「准备超时，请稍后再试」+「重试」（重入 trigger，重置计时窗） |

**过期 URL 静默重签 = 重调一次**：hook 不缓存 `signed_url` 超过 `expires_at`；任何重入 `trigger()` 都重新调用端点（端点为幂等读，重调即重签 10min 新 URL），对用户无感——不渲染「链接已过期」中间态。

### §4.2 owner 下载（无 202 态）

端点：`GET /me/skills/:id/download`（BFF 经 owner check 代理 artifact-url；**owner 永不返 202**——artifact_ref 在 engrave 已落定，无 grant 在途；owner 用 404 而非 403 表达不存在，水域 6 态）。

```ts
type OwnerDownloadState =
  | { phase: "idle" } | { phase: "requesting" } | { phase: "downloading" }
  | { phase: "done"; expiresAt: string }
  | { phase: "notfound" }                       // 404 ErrNotFound
  | { phase: "denied" }                         // 403 SkillNotOwned（正常 UI 不可达，工程面）
  | { phase: "unavailable"; nextRetryInSec: number }   // 503，退避同 §4.1
  | { phase: "timeout" };

function useOwnerSkillDownload(skillId: string): { state; trigger; retry }
```

分支：200 `{signed_url, expires_at}` → 同 §4.1 触发下载；`ErrNotFound`(404) → 「技能不存在」；`SkillNotOwned`(403) → 通用错误（出现即异常，上报日志）；503 → 退避重试同 §4.1（封顶 5min）；401 → §0.1。过期重签规则与 §4.1 相同。done/failed 之外**没有 preparing 态**——UI 不渲染任何「准备中」文案。

---

## §5 列表与分页

### §5.1 统一模式（ledger / orders / skills / library 四列表）

全部走 `useInfiniteQuery` + cursor（O3：`?cursor=<不透明令牌>&limit=20`，响应 `{items, cursor?}`，cursor 缺省 = 无下一页，**客户端不得解析 cursor**）：

| 列表 | 端点 | queryKey |
|---|---|---|
| 流水 | `GET /me/wallet/ledger` | `['wallet','ledger']` |
| 订单 | `GET /me/orders` | `['orders']` |
| 我的技能 | `GET /me/skills` | `['skills']` |
| 资产库 | `GET /me/library` | `['library']` |

```ts
useInfiniteQuery({
  queryKey, 
  queryFn: ({ pageParam }) => listFn(pageParam),        // (cursor?) → {items, cursor?}
  initialPageParam: undefined as string | undefined,
  getNextPageParam: (last) => last.cursor ?? undefined, // undefined = 到底
});
```

（`/me/downloads`、`/me/forge-jobs` 若入 UI，复用同一模式，不另立规格。）

### §5.2 滚动加载触发

列表尾部放 sentinel 空元素，`IntersectionObserver`（`rootMargin: "200px"`）进入视口且 `hasNextPage && !isFetchingNextPage` 时调 `fetchNextPage()`；加载中在尾部渲染 1 行 skeleton + accent hairline 加载条；`hasNextPage === false` 且总数 > 0 → 尾部 Caption「已经到底了」（`--ws-ink-faint`）。

### §5.3 三件套（每列表必备）

| 态 | 渲染 |
|---|---|
| **加载态**（首页加载） | 3 行 skeleton（`--ws-paper-2` 底、line-soft 微光扫过），布局与真实行同构防跳动 |
| **错误态** | inline 错误卡：`errorView(e).message`（§0.2）+「重试」（`refetch()`）；**不清空已加载页**（追加页失败只在尾部就地报错） |
| **空态** | 居中插画位 + 文案 + CTA（协作式语气，设计禁区：忌命令式）：ledger「还没有流水——充值或完成首次锻造后，这里会记录每一笔变动」；orders「还没有订单」；skills「还没有锻成的技能——去工作台开始第一次锻造（首锻免费）」+ CTA→`/forge`；library「还没有资产——锻造或购买后会出现在这里」+ CTA→`/forge` |

---

## §6 数据失效矩阵

### §6.1 query key 命名表（lib/api/keys.ts，唯一来源，禁散写字面量）

| key | 端点 | 形态 |
|---|---|---|
| `['wallet']` | `GET /me/wallet` | query（含 `free_forge_quota`） |
| `['wallet','ledger']` | `GET /me/wallet/ledger` | infinite |
| `['forge','job', id]` | `GET /v1/forge/:id` | query（轮询） |
| `['forge','jobs']` | `GET /me/forge-jobs` | infinite |
| `['orders']` | `GET /me/orders` | infinite |
| `['orders', orderNo]` | `GET /v1/orders/:order_no` | query（收银台轮询） |
| `['skills']` | `GET /me/skills` | infinite |
| `['skills', id]` | `GET /me/skills/:id` | query |
| `['library']` | `GET /me/library` | infinite |
| `['dashboard']` | `GET /me/dashboard` | query |
| `['profile']` | `GET /me/profile` | query |
| `['products', id]` | `GET /v1/products/:id` | query（marketing 构建时为主） |

### §6.2 失效矩阵（mutation/事件 → invalidate）

| 触发（mutation / 观测到的事件） | invalidate | 依据 |
|---|---|---|
| `POST /v1/forge` 成功 202 | `['forge','jobs']` `['wallet']` `['dashboard']` | 新 job + reserve 占用（jobs+wallet） |
| 进度轮询观测到 `status=done` | `['wallet']` `['skills']` `['forge','jobs']` `['dashboard']` | commit/commit_free 扣费、新 skill 行 |
| 进度轮询观测到 `status=failed/rejected` | `['wallet']` `['forge','jobs']` `['dashboard']` | release 复原（含首免配额复原） |
| `POST /v1/forge/:id/abandon` 成功 | `['forge','job', id]`（乐观后校正）`['forge','jobs']` `['wallet']` | abandon→job 终态 + release |
| `POST /v1/orders` 成功 201 | `['orders']` | 新订单行 |
| 收银台观测到 `status=fulfilled` 且 kind=credits_pack | `['wallet']` `['wallet','ledger']` `['orders']` `['orders',orderNo]` `['dashboard']` | 支付 fulfilled→wallet+orders |
| 收银台观测到 `status=fulfilled` 且 kind=nail_pack | `['library']` `['orders']` `['orders',orderNo]` `['dashboard']` | 支付 fulfilled→library+orders |
| 收银台观测到 `status=expired` | `['orders']` `['orders',orderNo]` | 终态落列表 |
| `POST /v1/auth/password/change` 成功 | **`queryClient.clear()` 全清 + 强制重登**（§1.5） | 改密→吊销全 family |
| 登出（§1.4） | `queryClient.clear()` | 会话边界 |
| 登录/注册成功 | 无需失效（全新缓存按需拉取） | — |
| refresh 终败 / 任意 `AccountSuspended` | `queryClient.clear()` + 登出清理（§0.1） | 会话失效 |
| 窗口回焦（全局） | 默认 `refetchOnWindowFocus` 覆盖活跃 query（含 done 页的 `['skills',id]` → doc_status chip 刷新） | §0.4 / §2.4 |

---

## 附录 A · api_spec 错误码覆盖核对表（前端可触达端点 × 处置落点）

| 端点 | 错误码（api_spec 原文） | 落点 |
|---|---|---|
| `POST /v1/auth/register` | IdentityConflict / ValidationError | §1.1 |
| `POST /v1/auth/login/password` | AuthFailed / AccountSuspended | §1.2 |
| `POST /v1/auth/login/wallet/challenge` | ValidationError | §1.3 |
| `POST /v1/auth/login/wallet/verify` | NonceReplay / NonceExpired / AuthFailed / AccountSuspended | §1.3 |
| `POST /v1/auth/refresh` | AuthFailed（含重用整族吊销） | §0.1 |
| `POST /v1/auth/logout` | （none，幂等 200） | §1.4 |
| `POST /v1/auth/password/change` | AuthFailed / ValidationError | §1.5 |
| `POST /v1/auth/password/reset` | AuthFailed（token 无效/过期/已用）/ ValidationError | §1.6（✅裁决 M5） |
| `POST /v1/auth/password/forgot` | （恒 200 防枚举；ValidationError 仅缺字段） | §1.6（✅裁决 R2-3） |
| `POST /v1/forge` | 400 子码×3 / ErrTokenBudgetExceeded / ErrInsufficient / TooManyActiveSessions / ForgeQueueSaturated | §2.2 |
| `GET /v1/forge/:id` | ErrNotFound | §2.3 |
| `POST /v1/forge/:id/abandon` | ErrNotFound | §2.5 |
| `GET /v1/products/:id` | ErrNotFound / ProductDelisted | §3.1 |
| `POST /v1/orders` | ProductDelisted / ErrAmountSlotExhausted / ValidationError / ProviderUnavailable | §3.1 |
| `GET /v1/orders/:order_no` | ErrNotFound | §3.2 |
| `GET /v1/assets/:asset_ref/download` | AssetNotEntitled(403) / DownloadPending(202) / AssetGone(410) / ObjectStoreUnavailable(503) / ValidationError(400) | §4.1（7 态） |
| `GET /me/skills/:id/download` | SkillNotOwned(403) / ErrNotFound(404) | §4.2（6 态） |
| `/me/*` 列表读 | （分页读，无业务错误码） | §5.3 错误态兜底 |
| 范围闸外不触达 | ForgeSessionClosed / ClarifyTurnStale / Gone（clarify 族，P1）、ErrAmountMismatch（webhook 侧）、RecommendationUnavailable（P2 不部署） | §0.2 仅列闭集 |

---

## §10 锻造进件补全（v0.7 增量 · 2026-06-13 forge-0008 · 附件上传 + 意图澄清 UI）

> 解 §0 v0.2 范围闸两条（附件入口、clarify UI）。SSE 仍 deferred——clarify 走既有进度轮询（§2.3）。契约权威 api_spec §5（`/v1/forge/attachments` 族 + `/v1/forge/:id/clarify`）。

### §10.1 附件上传（提交页 /forge · 组件 `components/forge/AttachmentUploader`）

- **状态枚举**：`idle / uploading / listed / deleting`；组件内部持 `draftId`（首次上传由 `201` 响应回种，后续复用）。
- **转移触发**：选文件 → 客户端预校验（数量 ≤ `FORGE_ATTACHMENT_MAX_COUNT`=5、单文件 ≤ `FORGE_ATTACHMENT_MAX_BYTES`=5MiB、类型在闭集内）→ `uploadForgeAttachment(FormData{file, draft_id?})`。
- **API 调用**：`POST /v1/forge/attachments`（multipart，**不手设 Content-Type**，由浏览器带 boundary）→ `201 {draft_id, attachment{id, filename, content_type, kind, size_bytes}}`；列表 `GET /v1/forge/attachments?draft_id`；删除 `DELETE /v1/forge/attachments/:id`。
- **UI 反馈**：上传中 spinner；列表逐项 chip（filename + size + `kind` 标签：text=「可解析」/ binary=「仅登记」）+ 删除按钮；提交锻造时把 `draftId` 作为 `attachment_draft_id` 并入 `POST /v1/forge` body（§2.2 扩字段）。
- **错误分支全集**：

| error.code | HTTP | UI 反馈 |
|---|---|---|
| `UPLOAD_NOT_SUPPORTED` | 400 | toast「不支持的文件类型」（类型闭集外）/「文件过大」（>5MiB）——客户端预校验先拦，此为后端兜底 |
| `ValidationError` | 400 | inline「附件无效，请重试」 |
| `ObjectStoreUnavailable` | 503 | toast「附件服务暂不可用，可不带附件直接锻造」（**附件非阻断**——可空提交）|
| 数量超限（客户端） | — | 选择被拒 + caption「最多 5 个附件」 |

- **provenance 提示**（输入区 caption）：「附件作为本次锻造的参考原料，文本类会被解析引用，图片/PDF 仅登记来源，产物会标注引用出处」——对齐转换器范式不无声吞掉。

### §10.2 意图澄清（进度页 /forge/[id] · 组件 `components/forge/ClarifyPanel`）

- **状态枚举**（扩 §2.3 status 闭集）：+`clarifying`——pre-charge 等待态，位于进度时间轴「解析」节点（`activeNodeIndex=2`）。
- **触发**：轮询 `GET /v1/forge/:id` 返 `status="clarifying"` 且带 `pending_clarify:{turn_id, questions:[], asked_at}` → 渲染 `ClarifyPanel`（取代通用进度展示）。
- **API 调用**：用户填答 → `answerForgeClarify(forgeId, {turn_id, answer})`；或点跳过 → `{turn_id, skip:true}`。`POST /v1/forge/:id/clarify` → `200 ForgeJob`（job 回 `queued`，轮询续接）。
- **UI 反馈**：`ClarifyPanel` 列出 `questions[]`（逐条），单文本域回答 + [提交回答]（Primary）/ [跳过澄清]（Ghost）/ [放弃本次锻造]（Danger，走 §2.5 abandon，`clarifying` 纳入 abandonable 闭集——零扣费）。提交后面板转 loading，轮询见 `queued/forging` 切回进度时间轴。
- **错误分支全集**：

| error.code | HTTP | UI 反馈 |
|---|---|---|
| `ClarifyTurnStale` | 409 | toast「该澄清已更新，正在刷新」+ refetch（拿最新 turn）|
| `ForgeSessionClosed` | 409 | toast「锻造状态已变更」+ refetch（多为已超时/已终态）|
| `ValidationError` | 400 | inline「请填写回答或选择跳过」|
| `ErrNotFound` | 404 | §2.3 空态 |

- **计费提示**（面板 caption / `--ws-ink-soft`）：「澄清阶段不扣费——回答或跳过后才进入正式锻造计费」——对齐零扣费纪律。
- **超时**：单轮 `CLARIFY_DEADLINE`（默认 24h）未答，后端 sweeper 置 `rejected(clarify_timeout)`；轮询见终态 → §2.4 失败面板，`clarify_timeout` 文案「澄清超时未回答，本次锻造已取消（未扣费）」。
- **「一把过」不破**：意图清晰时后端路由判定不澄清，进度页**永不进 `clarifying`**——澄清是例外路径，非常态打断。

### §10.3 时间轴/失败原因增订（`lib/forge/timeline.ts`）

- `statusChip`：+`clarifying` → 「待澄清」（warning tone）。
- `activeNodeIndex`：`clarifying` → 2（解析节点）。
- `FAIL_REASON_TEXT`：+`clarify_timeout` →「澄清超时未回答，本次锻造已取消（未扣费）」。

---

## 附录 B · 已识别开口（与 UX_DESIGN 文末清单、OPEN_ISSUES §6 同步维护）

1. **/me/* 读模型 `doc_status` 字段 wire 未落**（api_spec §7.1）——水域语义已定（SYSTEM_DESIGN 水域 §2），**后端 codegen 时落**；落前 doc_status chip 隐藏（缺字段 = 不显示）。
2. **后端 P1 建议：`/internal/forge-jobs` items 补 `brief_excerpt` 字段**（✅裁决 M3 登记）：历史炉次卡片当前以炉次短码（forge_id 末 8 位（R1-1 修订: uuid_v7 前缀同日趋同，取随机尾段））为主标识 + done 时 `/me/skills` 缓存命中显示 skill 名；补齐后可显示意图摘要。
3. ~~收银台 `pay_info` 刷新恢复~~ **已收口 ✅**（2026-06-11 B1-B3）：`GET /v1/orders/:order_no` placed 态含 `pay_info` 透传（api_spec §2 统一形 `{pay_amount, qr?|checkout_link?, is_auto?, expires_at}`；orders.pay_info jsonb 列，migration_plan §2.2）。
4. **dashboard `degraded` 字段形** codegen 时定（语义 = SYSTEM_DESIGN 水域 §4；前端按「数据键缺失/标记降级」分区灰显）。

---

*本文与 FRONTEND_TECH_DESIGN.md / UX_DESIGN.md 构成前端三件套；契约漂移以 api_spec 为准回写本文。*
