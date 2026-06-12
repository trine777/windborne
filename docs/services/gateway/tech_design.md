# Windborne · Service Tech Design — `gateway` (接入层 BFF · L3 技术方案 · 自包含)

> **本文档是 `gateway` 服务的自包含 L3 技术方案。** 一服务一目录、一文档；读完此文即可实现 gateway,无需翻其他服务文档(下游契约以**引用**方式给出,不复制其内部实现)。
>
> **锻造工具**:NailForge `design_doc_forge.S0.2-E0-A0-L1`(流水线 `a1→…→a8` 写 3×3 内容矩阵 → `a9` audit 自检禁伪 → `a10` contract 治理合约)。
> 3×3 内容矩阵 = {construction 构造 × engineering 工程 × runtime 运行} × {kernel 域核 / product 产物 / appearance 界面}。
> 本服务映射:**kernel = 领域/会话/路由模型**(§0–§1);**engineering = BFF 聚合 + JWT + API**(§2–§5);**runtime = 单入口部署/限流/可观测**(§6–§7)。
>
> **事实源(逐字遵循,冲突以 L1 + 业务为准,不臆造)**:
> - L1:`docs/ARCHITECTURE.md`(§0 **v0.2 范畴收缩**最高优先 / §1 ①接入层 / §3 鉴权 / §5 拆分粒度)+ `TECH_DESIGN.md`(§3.2 鉴权 / §2 服务边界)+ `ENGINEERING_LOGIC.md`(gateway 段)
> - 业务:`docs/BUSINESS_LOGIC.md` + `docs/PRICING_AND_BILLING.md`
> - L2 横切(抽 gateway 切片):`docs/eng_spec/api_spec.md` **§7 Gateway BFF**(逐字) + `§0 Conventions` + `§5.1 owner-vs-buyer`;`docs/eng_spec/backend_eng_spec.md` **§2 拓扑 / §3.1 owner-vs-buyer / §4.7 / §5 / §6**;`docs/ddd/design_doc_delta_v3.md §6`(download race ADR-013);`docs/diagrams/deployment_topology.mmd`
>
> **v0.2 范畴(强约束)**:首发 **6 服务**;Discovery 后置 **P2**(`/me/recommendations` / `/v1/intents` / `/v1/discover` 标后置);课程移出系统;退款移出系统;USDT 固定 1:6;payout P1。
>
> 中文讨论 · 英文 code/spec。诚实标 `partial` / `TBD`,**禁伪 100%**。

```yaml
# --- forge envelope ---
service: gateway
port: 8080
db: none                  # 无状态 BFF,无自有库
forge:
  organ_nail: design_doc_forge.S0.2-E0-A0-L1
  flow: "a1 kernel.construct → a2 kernel.product → a3 kernel.appearance → a4 eng.construct → a5 eng.product → a6 eng.appearance → a7 runtime.construct → a8 runtime.product → a9 audit(禁伪) → a10 contract"
  matrix_map:
    kernel:      "领域/会话/路由模型 (§1)"          # gateway 无业务领域聚合,核=会话/身份核+路由表+读模型组合核
    engineering: "BFF 聚合 + JWT + API (§2 §3 §4 §5)"
    runtime:     "单入口部署/限流/可观测 (§6 §7)"
  matrix_note: "FM-DD-02 已知 gap(v0.1 矩阵缺 runtime.appearance 第 9 cell);本文用 §6 授权判定(内联 mermaid)+ §7 可观测/测试(owner-vs-buyer 四象限)覆盖近似补全 runtime 层 product/appearance"
envelope:
  producer: claude-opus-4-8[1m]
  produced_at: "2026-06-09T00:00:00Z"
  confidence: 0.83
  audience: [backend_engineer_implementing_gateway, frontend_engineer_consuming_me_readmodels, tech_lead_reviewing_auth_boundary, ops_on_call]
authority_chain:
  - "L1 最高优先: ARCHITECTURE.md §0 v0.2 范畴收缩(6 服务 / Discovery 后置 P2 / 单用户无 RBAC)"
  - "L1 鉴权: ARCHITECTURE.md §3(gateway 校验 JWT 下游信任) + TECH_DESIGN.md §3.2(account 颁发 / gateway 校验注入 X-Account-Id)"
  - "L2 切片(逐字): eng_spec/api_spec.md §7(/me/* 读模型 + owner 命令) + §0(Auth/Idempotency conventions) + §5.1(owner-vs-buyer)"
  - "L2 工程: eng_spec/backend_eng_spec.md §2(拓扑 gateway owns=none) + §3.1/§4.7(owner download) + §5(o11y) + §6(测试 owner_vs_buyer)"
  - "L2 DDD: ddd/design_doc_delta_v3.md §6 ADR-013(download race 202/403)"
  - "L2 交互图: diagrams/deployment_topology.mmd(WEB → GW → 6 svc + 外部 ACL)"
invariants_locked:   # 不改名(承重不变式,见 §1.3)
  - no_path_level_account_id    # /me/* 主体永远取自 JWT sub,路径无 account id
  - header_trust_boundary       # X-Account-Id 只能 gateway 注入,下游拒公网绕过
  - stateless                   # 无自有持久化,重启不丢会话
  - owner_vs_buyer_independent   # 下载两路授权判定独立,禁合并禁互相回退
```

---

## 0. 职责边界 (Responsibility Boundary · construction.kernel + construction.product · a1+a2)

**gateway = 对外唯一入口的无状态接入层 BFF(Backend-for-Frontend),无自有领域聚合、无自有数据库。**(ARCHITECTURE §1 ①接入层 / §5 拆分粒度;backend_eng_spec §2「gateway … Owns(db)=none (stateless BFF)」;TECH_DESIGN §2「gateway 无(无状态)」)

### 0.1 IN — gateway 做什么
1. **单一入口**:web(Next.js SPA)只对 gateway 说话(`:8080`;公网侧由 front-proxy 单域同源收口,`/v1|/me|/webhooks` 转 gateway,见 §7.1,✅已裁决 见 SECURITY_DESIGN S5);所有 `/v1/**` 与 `/me/**` 对外路由都经 gateway(deployment_topology `WEB --REST sync: HTTPS bearer JWT--> GW`)。
2. **JWT 校验**:校验 access token,解析 subject 注入 `X-Account-Id` 给下游;下游**信任**该头(TECH_DESIGN §3.2 / api_spec §0 Auth)。**注**:JWT **颁发**(register/login/refresh)的领域逻辑在 `account` 服务;gateway 仅**透传**这些 public 端点并**校验**后续请求的 token(诚实边界见 §1.2)。
3. **路由 / 反代**:把请求转发到 6 个下游服务(account / commerce / payment / entitlement / nailforge / discovery[后置])。
4. **限流**:对外入口限流(单用户站,防滥用 + 护毛利 token 闸的第一道闸;锻造成本受 R1 侵蚀风险见 BUSINESS_LOGIC §4/§7)。
5. **`/me/*` 读模型聚合(BFF)**:把多个下游读拼成前端工作台所需的读模型(dashboard / wallet+ledger / skills(+:id) / forge-jobs(+:id) / orders(+:no) / library / downloads / profile(+identities) / recommendations[后置];api_spec §7.1)。
6. **owner 命令代理**:owner-scoped 写命令(skills publish/unpublish、profile/identities)透传到下游 + owner 前置校验(api_spec §7.2)。
7. **★ owner-vs-buyer 下载授权两条独立路径**(本服务的承重设计,见 §6):
   - **owner 路径**:`GET /me/skills/:id/download` → 下游 `GET /internal/skills/:id/artifact-url`;凭 `skills.account_id == self` **所有权**判定,**不查权益**;
   - **buyer 路径**:`GET /v1/assets/:asset_ref/download`(透传到 entitlement);凭 active `kind=asset` **权益**判定(202/403);
   - 两路判定**独立、禁合并**。

### 0.2 OUT — gateway 不做什么(边界硬线)
| 不做 | 归属 | 依据 |
|---|---|---|
| ❌ 自有领域聚合 / 自有 DB | 各下游 BC | ARCHITECTURE §5;backend_eng_spec §2(owns=none);§3 详述 |
| ❌ 直接产 / 消领域事件(不接 NATS) | 各下游服务经 outbox→NATS | backend_eng_spec §2(gateway events=—);一般情况见 §4 |
| ❌ 支付签名校验(V免签 md5 / BTCPay HMAC) | **payment** | `/webhooks/*` 公网入口经 gateway **streaming raw 反代**(不做 JWT、不缓冲、保原始字节);验签仍在 payment(✅已裁决 见 SECURITY_DESIGN S4,原「不经 gateway / payment 直接对外」作废) |
| ❌ token reserve/commit/release | **forge → account 内部同步** | api_spec §1.2;与 gateway 无关 |
| ❌ JWT 颁发(register/login/refresh 的领域逻辑) | **account 服务** | TECH_DESIGN §3.2;gateway 仅透传 + 后续校验(§1.2) |
| ❌ 多租户 / RBAC / 角色 | descope(单用户站) | ARCHITECTURE §0 OUT;api_spec §7(`jwt+owner` 隐式) |

### 0.3 上下游一句话(construction.product)
```
web (Next.js) ──HTTPS bearer JWT──▶ [gateway :8080] ──REST sync──▶ account / commerce / payment / entitlement / nailforge / (discovery 后置 P2)
                                          │
                            JWT 校验 → 注入 X-Account-Id → 路由/限流 → /me/* 读模型聚合 + owner 命令代理
```
- 上游 **customer(同步)**:web → gateway(唯一对外入口)。
- 下游 **6 个 BC(同步 REST)**:gateway 只发 REST,**不订阅事件**;下游领域事实归各 BC 所有,gateway 只读取/拼装。
- 外部系统(V免签/BTCPay/TRON/WeChat OAuth[⏸ P1 deferred,SECURITY_DESIGN S8]/Memory/WM/Object Store)的**出站**调用均不经 gateway——它们经各下游服务的 ACL 端口(deployment_topology);**入站 webhook ✅已裁决**改走 `front-proxy → gateway(/webhooks/* raw 反代,不做 JWT)→ payment`(SECURITY_DESIGN S4)。

---

## 1. 领域 / 会话 / 路由模型 (Kernel · construction.kernel — what the gateway IS · a1)

> 内容面:**construction × kernel** = 核心对象 + 法则。gateway 无业务领域聚合,它的「核」是**会话/身份核**(JWT 与 X-Account-Id 的转换法则)、**路由表**(对外路径 → 下游服务)、**读模型组合核**(BFF 拼装规则)。下面是 gateway 自己持有的模型对象;下游领域对象(Account / Skill / Order …)只**引用**不复制。

### 1.1 核心对象 (gateway 持有的)

| 对象 | 性质 | 持有处 | 法则 |
|---|---|---|---|
| `AccessClaims` | JWT access token 解出的声明(短期) | 请求生命周期内,无持久化 | 必含 `sub`(=account_id)、`exp`、`iat`;校验 Ed25519 签名(header `kid` 从 `GATEWAY_JWT_PUBLIC_KEYS` 选验签钥)+ 未过期;access **不做吊销**(15min 自然过期,✅已裁决 见 SECURITY_DESIGN S1)→ 取 `sub` 注入 `X-Account-Id` |
| `Subject` / `X-Account-Id` | 当前请求主体(单用户站即「自己」) | 注入下游 HTTP 头 | **唯一真相源 = JWT 的 `sub`**;**路径里永远没有 account id** → 用户只能触达自己的资源(`jwt+owner` 隐式) |
| `RouteTable` | 对外 path → 下游 svc + auth 等级 的静态映射 | 配置(无状态) | 见 §1.4;新增下游 = 加一条路由,核心不改(对齐 ARCHITECTURE 框架级抽象「核心不改」) |
| `ReadModel` (`/me/*`) | 多下游读的组合视图 | 内存拼装,无持久化 | 组合而非拥有;下游某片不可用 → 该片降级(见 §5.4),不阻塞整页 |
| `AuthLevel` | 端点鉴权等级枚举 | 路由元数据 | `public` / `jwt` / `jwt+owner` / `jwt+entitlement` / `internal`(gateway **永不代理**,含 `/internal/ops/*`,SECURITY_DESIGN S3/S4)/ `webhook-sig`(gateway **raw streaming 反代、不做 JWT**,验签在 payment,S4) |

### 1.2 会话 / 身份模型 (Session & Identity) — 核心法则

(来源:TECH_DESIGN §3.2、ARCHITECTURE §2 身份抽象、ENGINEERING_LOGIC gateway 段、api_spec §1.1)

- **三 provider 登录,统一颁 JWT**:独立账号(邮箱/手机,argon2id)/ 钱包签名(SIWE / TronLink,nonce 一次性)/ 微信(OAuth,⏸ **P1 deferred** 资质前置,✅已裁决 见 SECURITY_DESIGN S8)。校验通过后,**`account` 服务统一颁发自有 JWT**(与登录方式无关)。
- **gateway 的会话职责 = 校验,不颁发**:
  - 颁发(`POST /v1/auth/register|login/*|refresh`)的领域逻辑归 `account`(api_spec §1.1);gateway 对这些 **public** 端点只做**透传 + 限流**,不校验 token(尚无 token)。
  - 颁发后,后续每个 `jwt` / `jwt+owner` / `jwt+entitlement` 请求,gateway **校验 access token** → 注入 `X-Account-Id` → 下游信任。
- **短期 access + 刷新 token**:access TTL **15min**(env `JWT_ACCESS_TTL`,默认 900s);过期由前端用 refresh token(**30d**,账本式轮换+重用检测,归 account,SECURITY_DESIGN S2)走 `POST /v1/auth/refresh`(account)换新。gateway 不存 refresh token、不维护服务端会话表(无状态)。
- **账号合并**:已登录用户可再绑其他 Identity(钱包↔微信↔邮箱)到同一 Account → `POST /me/profile/identities`(gateway 代理到 account `linkIdentity`)。冲突(绑到别人的身份)→ `409 IdentityConflict`(api_spec §7.2 / §4.1 business rule「no silent merge」)。
- **签名算法/密钥分发(✅已裁决 见 SECURITY_DESIGN S1)**:原「HS256 共享 secret vs 非对称 = TBD/倾向非对称」已落定——**EdDSA (Ed25519)**。account 持私钥签(env `ACCOUNT_JWT_PRIVATE_KEY`,PEM/PKCS8);gateway 持公钥验:env `GATEWAY_JWT_PUBLIC_KEYS`(PEM 列表,**最多 2 把并存**),按 JWT header `kid` 选择验签钥。**轮换流程**:新私钥上线前,新公钥**先行加入** gateway 列表 → account 切新私钥 → 旧 access 全过期后移除旧公钥。吊销策略:access **不做吊销**(15min 自然过期,无黑名单);验签失败统一 401 AuthFailed,**不区分过期/伪造**(防探测)。JWT 颁发归属仍按 L2 落地:account 生成 token、gateway 校验(归属裁决见 §8)。

### 1.3 单用户站的承重不变式 (Invariants · 不改名)
1. **No path-level account id** — `/me/*` 一律从 JWT `sub` 取主体;路径不含 account id → 越权读他人资源在结构上不可能(api_spec §7)。
2. **Header trust boundary** — `X-Account-Id` 只能由 gateway 注入;下游必须拒绝来自公网、绕过 gateway 的该头(edge/internal 双网隔离 + `X-Internal-Token`,✅已裁决 见 SECURITY_DESIGN S4;v0.2 **不上 mTLS**),否则信任模型崩(api_spec §0:`internal` 路由不经 gateway 暴露)。
3. **Stateless** — gateway 不持久化任何东西;重启不丢会话(会话状态在 JWT 自身 + account 的 refresh 存储里)。12-factor,可平滑迁 k8s(ARCHITECTURE §4 部署框架)。
4. **owner-vs-buyer 双路独立** — 见 §6,两个授权判定不得合并、不得互相回退。

### 1.4 路由表 (RouteTable) — 对外 path → 下游 + auth

> gateway 把对外路径分两类:**`/v1/**` 直透代理**(下游契约直接暴露)与 **`/me/**` BFF 聚合/代理**(gateway 拼装)。`internal` 路径 gateway **永不代理**(含 `/internal/ops/*`,SECURITY_DESIGN S3/S4);`webhook-sig`(`/webhooks/*`)✅已裁决经 gateway **raw streaming 反代**但不过 JWT 闸(S4)。

| 对外前缀 | 下游服务(:port) | 经 gateway? | 性质 |
|---|---|---|---|
| `/v1/auth/**` | account (:8081) | ✅ 透传(public;`password/change` 例外=jwt 闸) | 登录/注册/刷新/登出 + 改密/找回(★ ✅已裁决 O10:`POST /v1/auth/password/change`=jwt、`POST /v1/auth/password/reset`=public,one_time_token 由 operator 签发 30min 单次,详 account 文档 §2.1/§2.4);登录族限流 **5 req/min/IP**(SECURITY_DESIGN S6) |
| `/v1/products/:id`, `/v1/orders(/**)` | commerce (:8082) | ✅ 透传(public 读 / jwt 写) | 商品页(直链)+ 下单 |
| `/v1/payout(/**)` | payment (:8083) | ✅ 透传(jwt+owner) | USDT 代付 P1 |
| `/v1/assets/:asset_ref/download` | entitlement (:8084) | ✅ 透传(**jwt+entitlement**) | **buyer 下载路径**(见 §6) |
| `/v1/entitlements/check` | entitlement (:8084) | ✅ 透传(jwt+owner) | 权益查询 |
| `/v1/forge(/**)`, `/v1/skills/:id/(un)publish` | nailforge (:8085) | ✅ 透传(jwt / jwt+owner) | 锻造 + 发布 |
| `/v1/intents`, `/v1/discover` | discovery (:8086) | ⏸ **后置 P2** | 意图推荐(v0.2 不上) |
| `/me/**` | 多下游聚合 | ✅ **BFF 聚合/代理** | 用户工作台(见 §2、§5) |
| `/internal/**`(含 `/internal/ops/*`) | 各下游 | ❌ **永不代理**(路由表显式排除) | 服务间 = internal 网隔离 + `X-Internal-Token`(✅已裁决 见 SECURITY_DESIGN S3/S4;v0.2 不上 mTLS) |
| `/webhooks/*`(`wechat`=**GET** / `usdt`=POST) | payment (:8083) | ✅ **streaming raw 反代(不做 JWT)** | 支付回调;不缓冲、保 raw body/query(验签需原始字节)。✅已裁决 见 SECURITY_DESIGN S4(原「payment 直接对外」作废)。★ `/webhooks/wechat` 由 POST 改 **GET**(V免签 notify 实为 GET,✅已裁决 O12/X3,详 payment_integration_spec):gateway 反代**方法不限、原样透传**,query 串即 md5 验签载荷,同样不改写 |

> **v0.2 约束落点**:`discovery` 整块后置 → gateway 路由表里 `/v1/intents`、`/v1/discover`、`/me/recommendations` **全部标后置**;首发实现可返回 `503`/`{unavailable:true}` 占位或直接不注册路由(见 §8、§9)。

---

## 2. API 端点表 (Engineering · engineering.kernel — API contract · a4)

> 内容面:**engineering × kernel** = API contract。gateway 暴露三类端点:**`/me/*` 读模型聚合**(BFF 拼装) + **`/me/*` owner 命令代理** + **`/v1/**` 直透代理**。逐字抽自 `api_spec.md §7`(`/me/*`)与 §1–§6(`/v1/**` 透传契约)。
>
> **约定**(api_spec §0):`Auth ∈ {public, jwt, jwt+owner, jwt+entitlement}`;gateway 处理的所有 `/v1/**`+`/me/**` 都先经 JWT 闸(public 除外)。`X-Account-Id` 由 gateway 注入,下游信任。Idempotency 列:`header:Idempotency-Key`(透传客户端 UUID 给下游去重)/ `n/a (read)`(GET 天然幂等)。错误响应统一形 `{ "error": { "code", "message", "detail" } }`。

### 2.1 `/me/*` 读模型聚合 (BFF reads — gateway 拼装,a4·engineering.kernel) — 逐字 api_spec §7.1

> 每个 `/me/*` 路由从 JWT `sub` 解析主体(无 path-level account id),`jwt+owner` 隐式成立。下游某片不可用 → 该片降级(见 §5.4),不阻塞整页。

| Method | Path | Auth | Idempotency | Error codes | Composed-from (下游读) → Resp(read model) |
|---|---|---|---|---|---|
| GET | `/me/dashboard` | jwt | n/a (read) | `ErrNotFound`(片级,降级) | account `GET /v1/wallet/balance` + forge `GET /internal/forge-jobs?account_id=`(recent,小 limit) + commerce `GET /internal/orders?account_id=`(recent,小 limit) + entitlement `GET /internal/entitlements?account_id=`(count) + recommendations(top,后置) → `{wallet:{balance,available}, recent_jobs[], recent_orders[], library_count, recos[]}` |
| GET | `/me/wallet` | jwt | n/a (read) | `ErrNotFound` | account `GET /v1/wallet/balance` → `{balance, reserved, available}` |
| GET | `/me/wallet/ledger` | jwt | n/a (read) | `ErrNotFound` | account `GET /internal/ledger?account_id=`(★ ✅已裁决 O8,O3 分页透传) → `{items:[{delta, reason, ref_no, at}], cursor?}` |
| GET | `/me/skills` | jwt+owner | n/a (read) | `ErrNotFound` | forge `GET /internal/skills?account_id=`(★ ✅已裁决 O8,O3 分页透传) → `{items:[{id, name, version, publish_state, list_price, created_at}], cursor?}` |
| GET | `/me/skills/:id` | jwt+owner | n/a (read) | `SkillNotOwned`(403), `ErrNotFound` | forge `GET /internal/skills/:id`(★ ✅已裁决 关 G-01 收口,api_spec §5;gateway 持 `X-Account-Id` 前置比对返回体 `account_id`(=`skills.account_id`)做 owner 校验,不匹配 → 403 `SkillNotOwned`) → `Skill{id, manifest, artifact_ref?, publish_state, list_price, forge_job_id}` |
| GET | `/me/forge-jobs` | jwt+owner | n/a (read) | `ErrNotFound` | forge `GET /internal/forge-jobs?account_id=`(★ ✅已裁决 O8,O3 分页透传) → `{items:[{id, status, created_at, skill_id?}], cursor?}` |
| GET | `/me/forge-jobs/:id` | jwt+owner | n/a (read) | `ErrNotFound` | forge job detail + steps(下游既有读) → `ForgeJob{id, status, steps[], skill_id?}` |
| GET | `/me/orders` | jwt+owner | n/a (read) | `ErrNotFound` | commerce `GET /internal/orders?account_id=`(★ ✅已裁决 O8,O3 分页透传) → `{items:[{order_no, kind, status, amount, at}], cursor?}` |
| GET | `/me/orders/:order_no` | jwt+owner | n/a (read) | `ErrNotFound` | commerce order detail(下游既有读) → `Order{order_no, status, amount, snapshot}` |
| GET | `/me/library` | jwt+owner | n/a (read) | `ErrNotFound` | entitlement `GET /internal/entitlements?account_id=`(kind=asset;★ ✅已裁决 O8,O3 分页透传) → `{items:[{asset_ref, granted_at}], cursor?}`(`source_skill_name` 已删——entitlement 无此数据来源;前端要技能名时 P1 由 BFF 关联 forge `GET /internal/skills`) |
| GET | `/me/downloads` | jwt+owner | n/a (read) | `ErrNotFound` | entitlement `GET /internal/access-log?account_id=`(★ ✅已裁决 O8,O3 分页透传) → `{items:[{asset_ref, issued_at}], cursor?}` |
| GET | `/me/profile` | jwt | n/a (read) | `ErrNotFound` | account `GET /internal/profile?account_id=`(★ ✅已裁决 关 G-01 收口,api_spec §1.1) → `{account_id, status, identities:[{provider, provider_uid, linked_at}]}` |
| GET | `/me/recommendations` | jwt | n/a (read) | `RecommendationUnavailable` | ⏸ **后置 P2** · discovery latest `Recommendation` for self → `Recommendation{items[]}` 或 `{unavailable:true}` |

> **★ 下游 internal 读端点对照(✅已裁决 O8,G-01 收口)**:上表列表读此前只写「下游表」(下游 API 表中无对应端点,G-01);现六个下游分页读端点开列为权威对照——account `GET /internal/ledger`、commerce `GET /internal/orders`、forge `GET /internal/forge-jobs` 与 `GET /internal/skills`、entitlement `GET /internal/entitlements` 与 `GET /internal/access-log`(均带 `?account_id=`,auth=`internal`:internal 网 + `X-Internal-Token`,SECURITY_DESIGN S3/S4)。**与 §1.4「`/internal/**` 永不代理」不冲突**:那条排除的是对外**入站**路由;此处是 gateway 作为 BFF 客户端的**出站** internal 调用(同 owner 路径 `GET /internal/skills/:id/artifact-url` 先例,§6)。
> **分页透传(✅已裁决 O3)**:全站 GET 列表统一 cursor 分页——gateway 把 `?cursor=<base64(created_at,id)>&limit=20(默认,max 100)` **原样透传**下游,响应统一 `{items, cursor?}`(尾页省略 cursor);gateway 不重排、不缓存、不自造分页,read model 分页形状即下游形状。detail 读:`/me/skills/:id` 走 forge `GET /internal/skills/:id`、`/me/profile` 走 account `GET /internal/profile`(★ ✅已裁决 关 G-01 收口,契约见 api_spec §5 / §1.1);`/me/forge-jobs/:id` 与 `/me/orders/:order_no` 走下游既有 detail 读;均不在 O8 六列表端点内。

### 2.2 `/me/*` owner 命令代理 (BFF commands — proxied,a4) — 逐字 api_spec §7.2

| Method | Path | Auth | Idempotency | Proxies to | Error codes |
|---|---|---|---|---|---|
| GET | `/me/skills/:id/download` | **jwt+owner** | n/a (read; signs URL) | forge `GET /internal/skills/:id/artifact-url`(gateway owner 前置校验后) | `SkillNotOwned`(403), `ErrNotFound` |
| POST | `/me/skills/:id/publish` | jwt+owner | `header:Idempotency-Key`(透传) | forge `POST /v1/skills/:id/publish` | `SkillNotOwned`, `SkillNotForged`, `ValidationError` |
| POST | `/me/skills/:id/unpublish` | jwt+owner | `header:Idempotency-Key`(透传) | forge `POST /v1/skills/:id/unpublish` | `SkillNotOwned` |
| POST | `/me/profile/identities` | jwt | `header:Idempotency-Key`(透传) | account `linkIdentity`(POST) | `IdentityConflict`(409) |

> **owner 命令的幂等**:gateway 不自建幂等表(无 DB,§3),仅**透传** `Idempotency-Key` 头给下游;真正去重落在下游 `idempotency_keys` 表(backend_eng_spec §4.7 publish/unpublish dedup_window=24h、§4.1 link_identity=24h)。gateway 自身 GET 天然幂等。

### 2.3 `/v1/**` 直透代理 (proxy — 下游契约直接暴露) — 引用 api_spec §1–§6

> gateway 对 `/v1/**` 只做 **JWT 闸 + 注入 X-Account-Id + 路由 + 限流**,**不改 body / 不聚合**;契约即下游契约,完整定义在各服务文档,本表只列 gateway 关心的 auth/幂等透传与边界。

| Method | Path | Auth(gateway 闸) | Idempotency(透传) | 下游(svc) | gateway 边界备注 |
|---|---|---|---|---|---|
| POST | `/v1/auth/register \| login/* \| refresh \| logout \| password/reset` | public | 下游 body 键去重 | account | 无 token → 不校验,仅透传 + 登录族限流 **5 req/min/IP**(SECURITY_DESIGN S6;`logout` 为 S2 新增端点,`login/wechat` ⏸ P1;`password/reset` ★ ✅已裁决 O10,凭 operator 签发 one_time_token) |
| POST | `/v1/auth/password/change` | jwt | n/a(下游验旧密码即闸) | account | ★ ✅已裁决 O10:改密(验旧→argon2id 写新→吊销全 refresh family);注入 X-Account-Id |
| GET | `/v1/products/:id` | public | n/a (read) | commerce | 直链商品页(分享链,无 JWT) |
| POST | `/v1/orders` | jwt | `header:Idempotency-Key`(透传) | commerce | 注入 X-Account-Id |
| GET | `/v1/orders/:order_no` | jwt+owner | n/a (read) | commerce | 下游用 X-Account-Id 校 owner |
| POST | `/v1/forge` | jwt | `header:Idempotency-Key`(透传) | nailforge | 锻造提交(异步 202);成本 token 闸在 nailforge,gateway 限流是第一道闸 |
| GET | `/v1/forge/:id` | jwt+owner | n/a (read) | nailforge | — |
| POST | `/v1/skills/:id/publish \| unpublish` | jwt+owner | `header:Idempotency-Key`(透传) | nailforge | 与 `/me/skills/:id/(un)publish` 同下游端点 |
| GET | `/v1/entitlements/check` | jwt+owner | n/a (read) | entitlement | — |
| GET | `/v1/assets/:asset_ref/download` | **jwt+entitlement** | n/a (read; 下游签 URL) | entitlement | **buyer 路径**;gateway 只过 JWT,**权益判定 + 202/403 在 entitlement**(见 §6) |
| POST | `/v1/payout`, GET `/v1/payout/:no` | jwt+owner | `header:Idempotency-Key`(透传) | payment | USDT 代付 P1 |
| POST | `/v1/intents`, `/v1/discover` | jwt | `header:Idempotency-Key`(透传) | discovery | ⏸ **后置 P2**(v0.2 不注册或 503) |

> **不过 JWT 闸的边界端点(列此仅为边界完备)**:`/internal/**`(含 `/internal/ops/*`)gateway **永不代理**,服务间凭 `X-Internal-Token` + internal 网隔离(✅已裁决 见 SECURITY_DESIGN S3/S4) · `/webhooks/*` ✅已裁决经 gateway **streaming raw 反代**(不做 JWT、不缓冲,S4,见 §1.4) · `wallet.reserve/commit/release`(forge→account 内部同步,不在路由表) — 见 §1.4 与 §0.2。

---

## 3. gateway 无自有 DB (No own data store — 说明 · a4·engineering)

> 内容面:本服务**不出 DB schema**(对照 payment 服务有 `payment_db`)。这是有意的架构决定,不是遗漏。

### 3.1 为何无库
- ARCHITECTURE §5「拆分粒度 … gateway … 无(无状态)」+ §1 ①接入层 + TECH_DESIGN §2「gateway … 拥有的表 = 无(无状态)」+ backend_eng_spec §2「gateway … Owns(db)=none (stateless BFF)」。**四个事实源一致**:gateway 无库。
- 所有业务事实归各下游 BC 所有(account_db / commerce_db / payment_db / entitlement_db / forge_db / discovery_db,见 deployment_topology)。gateway **只读取/拼装,不拥有**。

### 3.2 因此 gateway 不需要的件(对照其它服务)
| 件 | 其它服务有 | gateway | 理由 |
|---|---|---|---|
| 自有表 / migrations | account/commerce/… 各有 | ❌ 无 | 无状态 |
| `outbox` 表 + relay poller | 每个有库的服务都有 | ❌ 无 | gateway 不产事件(§4) |
| `idempotency_keys` 表 | commerce/forge/… 有 | ❌ 无 | 命令幂等**透传**给下游(§2.2),不自建 |
| 事务边界(tx_boundary) | 每个写端点都有 | ❌ 无 | gateway 无写;读=`tx none` |
| 连接池 / DSN 配置 | 每服务连自己库 | ❌ 无 | 只配下游 service URL + JWT 验签公钥(`GATEWAY_JWT_PUBLIC_KEYS`,S1) |

### 3.3 gateway 唯一的"状态"
- **进程内**:路由表(静态配置)、限流计数器(内存/可选 Redis,见 §6.3)、JWT 验签公钥(env `GATEWAY_JWT_PUBLIC_KEYS`,PEM 列表最多 2 把,SECURITY_DESIGN S1)。
- **请求内**:`AccessClaims` / `X-Account-Id` / 拼装中的 `ReadModel`——**全部随请求生命周期消亡**,无持久化(承重不变式 §1.3-3 Stateless)。
- **限流计数器**若用进程内存 → 多副本不共享(单用户站可接受);若需跨副本一致 → 外置 Redis(**TBD**,见 §9)。这是 gateway 唯一可能引入外部状态的点,且非领域数据。

---

## 4. 事件 (Events — 一般不直接产/消 · a5·engineering.product)

> 内容面:**engineering × product** 的事件面。结论:**gateway 一般情况下不接 NATS、不产事件、不消事件。**

### 4.1 默认:不接事件总线
- backend_eng_spec §2 拓扑表逐字:`gateway … Events emitted (outbox) = —`(破折号=无)。gateway 无库 → 无 `outbox` 表 → 无 relay poller(§3.2)。
- 履约 saga(`PaymentSettled → OrderFulfilled → 加次/发权益`)完全在下游服务间经 NATS JetStream 流转(deployment_topology 的 `BUS -.NATS async.-> CMM/ACC/ENT/FRG/DSC`),**gateway 不参与**。
- gateway 与下游只有**同步 REST**一种关系(deployment_topology `GW --REST sync--> 各 svc`);它读下游的**当前状态**,不订阅状态变更事件。

### 4.2 读模型与最终一致性的交汇(承重:download race)
- gateway 是**读模型聚合器**,会撞上事件驱动履约的**最终一致性窗口**。最典型:buyer 付款已 settled、但 `AssetGranted` 事件尚未落地(grant in flight)。
- 此时 gateway **不靠订阅事件解决**,而是**透传下游的读侧消歧**:entitlement 在 `/v1/assets/:asset_ref/download` 上做 **202 `DownloadPending` + `Retry-After`**(grant 在途)vs **403 `AssetNotEntitled`**(从未购买)的三态判定(ddd delta_v3 §6 ADR-013)。gateway 只**原样转发** 202/403 + `Retry-After`,前端据此重试(见 §6)。
- 同理 `/me/dashboard` 等聚合读:某下游片暂不可用或数据在途 → 该片降级(§5.4),不阻塞整页,也不引入事件。

### 4.3 诚实开口(partial)
- **唯一可能的例外**:若未来要做"实时推送工作台更新"(SSE/WebSocket 把 `ForgeCompleted`/`OrderFulfilled` 推给前端),gateway **可能**需要作为只读消费者订阅 NATS。**v0.2 不做**(`/v1/forge` 已是 202 + 前端轮询 / nailforge 自有 SSE,TECH_DESIGN §3bis)。标 **TBD**,见 §9。当前结论:**gateway 不接 NATS**。

---

## 5. 下游 REST 聚合 + JWT (Downstream aggregation · a5·engineering.product — call chain)

> 内容面:**engineering × product** = API 调用链。gateway 怎么把一个 `/me/*` 请求 fan-out 到多个下游、怎么注入 JWT 派生头、怎么降级。

### 5.1 请求处理管线 (per request)
```
1. terminate TLS + parse bearer token
2. [public 路由] → 跳过 3-4,直接到 6(透传 + 限流)
3. verify JWT: EdDSA(Ed25519) 验签(header kid 从 GATEWAY_JWT_PUBLIC_KEYS 最多双钥中选择,SECURITY_DESIGN S1) + exp/iat;access 不做吊销 → 失败 401 AuthFailed(不区分过期/伪造)
4. derive Subject = claims.sub → set header X-Account-Id (strip 任何客户端传入的同名头,防伪造,不变式 §1.3-2)
5. rate-limit(按 X-Account-Id / IP,见 §6.3 of runtime)→ 超限 429
6. route:
   - /v1/**  → 单跳反代到下游(注入 X-Account-Id + 透传 Idempotency-Key)→ 原样回传 status/body
   - /me/**  → BFF handler(见 5.2/5.3)
   - /webhooks/** → streaming 反代到 payment:不做 JWT、不缓冲、保 raw body/query(验签需原始字节,SECURITY_DESIGN S4);方法原样透传(/webhooks/wechat=GET ✅已裁决 O12,query 串即验签载荷)
   - /internal/** → 永不代理(含 /internal/ops/*,路由表显式排除,SECURITY_DESIGN S3/S4)→ 404
7. propagate w3c traceparent(§7.3)+ 结构化日志(§7.1)
```

### 5.2 `/me/*` 读聚合 (fan-out + compose)
- **单下游读**(`/me/wallet`、`/me/skills`、`/me/orders` …):一跳 REST → 投影成读模型字段。gateway 不缓存领域数据(无状态)。
- **多下游读**(`/me/dashboard`):**并发** fan-out 到 account(balance)+ nailforge(recent jobs)+ commerce(recent orders)+ entitlement(library count)+ discovery(recos,后置)→ 在内存拼成一个 read model 返回。
- **下游契约即权威**:每个片的 DTO 名沿用下游 DDD 名(`Wallet/ForgeJob/Order/Entitlement/Recommendation`),frontend_eng_spec 直接吃这些 `/me/*` read model(backend_eng_spec §7.5「/me/* read models are the BFF contract」)。

### 5.3 owner 命令代理 (proxy with owner pre-check)
- `/me/skills/:id/publish|unpublish`、`/me/skills/:id/download`、`/me/profile/identities`:gateway 注入 X-Account-Id + 透传 `Idempotency-Key` → 转发到下游 `/v1/**` 或 `/internal/**` owner-resolved 端点。
- **owner 前置校验**:对 `/me/skills/:id/*`,gateway 把 owner 判定**委托下游**(下游用 X-Account-Id 比对 `skills.account_id`,返回 `SkillNotOwned` 403)。gateway 自身**不持有 skills 表**(无库),不能本地判 owner——它只保证 X-Account-Id 真实可信,真正的 owner predicate 在 nailforge(§6)。

### 5.4 降级策略 (graceful degradation)
| 场景 | gateway 行为 |
|---|---|
| `/me/dashboard` 某下游片超时/5xx | 该片置 `null`/空 + 标记 `degraded:[svc]`,**其余片正常返回**(不阻塞整页) |
| discovery 后置(P2 未上) | `recos` 片恒为空 / `{unavailable:true}`;`/me/recommendations` → `{unavailable:true}`(api_spec §7.1) |
| 单下游读端点(`/me/wallet`)下游不可用 | 原样回传下游 5xx/超时 → 503(不伪造数据) |
| 下游返回 202 `DownloadPending` | 原样转发 202 + `Retry-After`(最终一致窗口,见 §6) |

### 5.5 JWT 派生头契约 (注入下游的头)
| 头 | 值 | 法则 |
|---|---|---|
| `X-Account-Id` | `claims.sub` | 仅 gateway 注入;先 **strip** 客户端同名头(防伪造);下游信任(不变式 §1.3-2) |
| `traceparent` | w3c trace context | 贯穿 fan-out 的每一跳(§7.3) |
| `Idempotency-Key` | 客户端原值 | **透传**给下游去重表(gateway 不自建,§2.2/§3.2) |
| `Authorization` | (不透传原 bearer) | 下游不复验 JWT;信任 X-Account-Id(`internal` 信任边界) |

---

## 6. 授权判定:owner-vs-buyer (Runtime · runtime.kernel — 实现路径 · a7 · 内联 mermaid)

> ★ **本服务的承重设计**(不变式 §1.3-4)。同一个对象存储 blob,**两条授权路径、两个独立 predicate、禁合并禁互相回退**。逐字落自 api_spec §5.1 / §7.2、backend_eng_spec §3.1 / §4.7、ddd delta_v3 §6 ADR-013。
> 逻辑图(.mmd)由后续 `technical_diagram_forge` 出;本节内联 mermaid 表达判定逻辑。

### 6.1 两路对照表 (the load-bearing distinction)

| 维度 | **owner 路径(检索)** | **buyer 路径(下载)** |
|---|---|---|
| 入口(对外) | `GET /me/skills/:id/download`(BFF,gateway) | `GET /v1/assets/:asset_ref/download`(透传到 entitlement) |
| auth 等级 | `jwt+owner` | `jwt+entitlement` |
| 授权 predicate | `skills.account_id == X-Account-Id`(**所有权**) | active `kind=asset` entitlement for `(account_id, asset_ref)`(**资产权益**) |
| 查哪张表 | forge_db.`skills`(owner 列) | entitlement_db.`entitlements` |
| **不查什么** | **不查权益**(owner 没买过自己的 skill 也能取) | **不查所有权**(buyer 没锻造过也能下) |
| 下游端点 | gateway → forge `GET /internal/skills/:id/artifact-url`(owner-resolved) | entitlement `issue_buyer_download` |
| 失败码 | `SkillNotOwned`(403),`ErrNotFound` | `AssetNotEntitled`(403),`DownloadPending`(202) |
| 三态消歧 | 无(owner 是/否) | **有**:active 权益→签 URL;paid order grant 在途→**202**+`Retry-After`;从未购买→**403**(ADR-013) |
| 最终交付 | 二者都 `ObjectStorePort.SignGetURL(ref, ttl=10m)`(**同一 blob**) | 同左 |
| unpublish 影响 | 不撤(owner 永有) | 不撤(asset 权益 perpetual,delta_v3 §9) |

> **核心**:owner 路径**绝不**查 entitlements;buyer 路径**绝不**查 skill ownership。两个 predicate 独立成立,不互为兜底(backend_eng_spec §3.1)。

### 6.2 判定流程 (inline mermaid)

```mermaid
flowchart TD
    REQ_O["GET /me/skills/:id/download<br/>(owner path - jwt+owner)"]
    REQ_B["GET /v1/assets/:asset_ref/download<br/>(buyer path - jwt+entitlement)"]

    REQ_O --> GW1["gateway: verify JWT<br/>derive X-Account-Id = claims.sub"]
    GW1 --> FWD_O["proxy to forge<br/>GET /internal/skills/:id/artifact-url"]
    FWD_O --> OWN{"forge: skills.account_id<br/>== X-Account-Id ?"}
    OWN -->|"yes (ownership)"| SIGN_O["ObjectStorePort.SignGetURL(artifact_ref, 10m)"]
    OWN -->|"no"| E403O["403 SkillNotOwned"]
    SIGN_O --> URL["signed URL (same blob)"]

    REQ_B --> GW2["gateway: verify JWT<br/>derive X-Account-Id"]
    GW2 --> FWD_B["proxy to entitlement<br/>issue_buyer_download(asset_ref)"]
    FWD_B --> ENT{"entitlement: active kind=asset<br/>for (account_id, asset_ref) ?"}
    ENT -->|"active entitlement"| SIGN_B["ObjectStorePort.SignGetURL(asset_ref, 10m)<br/>+ AssetAccessIssued (audit)"]
    ENT -->|"no entitlement,<br/>but paid file order grant in flight"| E202["202 DownloadPending + Retry-After<br/>(ADR-013 eventual consistency)"]
    ENT -->|"no entitlement, no paid order"| E403B["403 AssetNotEntitled"]
    SIGN_B --> URL

    classDef ownp fill:#e8f0fe,stroke:#3367d6;
    classDef buyp fill:#eafbea,stroke:#1e8449;
    class REQ_O,GW1,FWD_O,OWN,SIGN_O,E403O ownp;
    class REQ_B,GW2,FWD_B,ENT,SIGN_B,E202,E403B buyp;
```

### 6.3 gateway 在两路里的精确角色(诚实边界)
- **owner 路径**:gateway 是**承载入口**(`/me/skills/:id/download` 是 BFF 路由)。但 owner predicate(`skills.account_id == self`)的**真正判定在 forge**——gateway 无 skills 表,只保证 X-Account-Id 可信并代理。gateway **不在本地合并 entitlement 判定**(承重不变式)。
- **buyer 路径**:gateway 只是**直透代理**(`/v1/assets/:asset_ref/download` 透传到 entitlement);权益判定 + 202/403 三态消歧**全在 entitlement**。gateway 仅过 JWT、注入 X-Account-Id、原样回传 202/403 + `Retry-After`。
- **gateway 的不可违反约束**:两条路由在 gateway 路由表里是**两个独立 entry、两个不同 auth 等级、两个不同下游**——绝不在 gateway 层把它们 collapse 成"先查 owner 再 fallback 查权益"的单一判定。

---

## 7. 可观测 + 测试 (Runtime · runtime.product + runtime.appearance · a8 — 含 owner-vs-buyer 四象限)

> 内容面:**runtime × product**(部署/限流)+ **runtime × appearance**(可观测/测试 = FM-DD-02 第 9 cell 近似补全)。逐字对齐 backend_eng_spec §5(o11y)、§6(test/rollout)。

### 7.1 部署形态 (runtime.product)
- **★ 部署定稿指针(✅已裁决 O1 → `eng_spec/ops_and_deploy.md` §0/§1)**:v0.2 = **单机 docker compose 定稿**,k8s/canary 降 P2;服务清单与**双网拓扑**(`edge` = 仅 front-proxy + web + gateway / `internal` = gateway + 全部后端 + postgres/nats/minio/观测栈;**只有 front-proxy 发布宿主端口 80/443**,`/internal/**` 与 `/metrics` 不在 front-proxy 路由白名单 → 公网不可达)、发布(`IMAGE_TAG` → `compose up -d` 滚动替换)与回滚流程,**一律以 ops_and_deploy §0/§1 为唯一权威**;本节下文「compose 起步 → k8s-ready」「多副本水平扩」按 P2 预案读。
- **无状态镜像**:多阶段 `Dockerfile (ARG SERVICE=gateway)` 编出 `cmd/gateway/main.go` 二进制;12-factor、独立部署(ARCHITECTURE §4)。compose 起步 → k8s-ready(P2 预案,见上方 O1 指针)。
- **配置(env)**:下游 6 个 service URL、JWT 验签公钥 `GATEWAY_JWT_PUBLIC_KEYS`(PEM 列表,最多 2 把,`kid` 选择,✅已裁决 见 SECURITY_DESIGN S1/S7)、限流参数、(可选)Redis 限流 URL。**密钥永不入库/yaml**(TECH_DESIGN §10)。
- **同源部署 + 前端接缝(✅已裁决 见 SECURITY_DESIGN S5/S4)**:front-proxy(Caddy)单域收口——`/` → web(Next.js),`/v1/*` `/me/*` `/webhooks/*` → gateway;compose 双网 `edge`(仅 front-proxy + gateway)/ `internal`(全部服务),**只有 front-proxy 向宿主机发布端口**。因此 **CORS 关闭**(gateway 不发 CORS 头,跨域天然失败即正确行为);CSP `default-src 'self'`(front-proxy 注入);凭据 = `Authorization: Bearer` 头,**无 cookie、无 CSRF token**(CSRF 天然免疫)。
- **健康检查**:`GET /healthz`(进程存活)+ (可选)`/readyz`(探下游可达性,只读探针,不阻塞)。
- **多副本**:无状态 → 可水平扩(单用户站通常 1-2 副本)。限流计数器若进程内则副本不共享(可接受)/ 需一致则外置 Redis(§3.3,TBD §9)。

### 7.2 限流 (rate-limit · runtime.product)
- **第一道成本闸**:gateway 入口限流是护毛利(R1 token 成本侵蚀,BUSINESS_LOGIC §4/§7)的第一道闸;真正的单次 token 上限在 nailforge(PRICING §3)。
- **维度**:按 `X-Account-Id`(已认证)+ 按 IP(public 端点,防注册/登录爆破)。
- **阈值(✅已裁决 见 SECURITY_DESIGN S6,替换原 TBD)**:全局 **100 req/min/IP**(D0 既有 429+Retry-After 落数值);登录族端点(`/v1/auth/**`)**5 req/min/IP**。account 层另有 per-identifier 连续失败 5 次锁 15min,不归 gateway。
- **算法**:令牌桶 / 滑窗(实现期任选,阈值数值如上钉死)。超限 → `429 Too Many Requests` + `Retry-After`。

### 7.3 可观测 (runtime.appearance · 对齐 backend_eng_spec §5)

> ✅observability_spec：指标/日志/告警唯一权威 = `eng_spec/observability_spec.md` §1.1（gateway 表）/§2/§4。

- **日志**:`slog` JSON 结构化 → stdout → docker json-file 50m×5(✅loki 落点降 P1,ops_and_deploy §3.5 / observability_spec §2.5;旧「→ loki」话术作废);必含字段 `timestamp, level, trace_id, span_id, service=gateway, endpoint, account_id_hash, latency_ms, status_code`(account id **hashed**,绝不落原值)。PII 红线:`jwt/refresh_token`、`wallet_signature`、`idempotency_key_body` 不落日志(全清单=observability_spec §2.3)。
- **指标(每端点)**:`http_requests_total{service=gateway, method, endpoint, status_code}` + `http_request_duration_seconds{...}`(histogram)→ `endpoints_with_metric_pct=100`。
  - 业务指标:`me_dashboard_degraded_total{svc}`(本服务新增,降级片计数)。✅`asset_downloads_total` **gateway 不发射**——owner 路埋点在 nailforge、buyer 路在 entitlement(observability_spec §1.9 #2),gateway 仅代理可经下游指标观测;`idempotent_replay_total{endpoint}` 仅在 gateway 自身做幂等重放处计(代理透传不计)。
- **追踪**:`w3c traceparent` 贯穿 fan-out 每一跳;root server span + 每个下游 REST 调用一个 child span(`endpoints_with_trace_pct=100`,backend_eng_spec §5.3)。
- **告警/SLO**:`http_5xx_rate > 1%`(page)、`http_p99_latency > 500ms`(read,ticket);SLO `availability ≥ 99.5%`、`p99 < 500ms (read)`(backend_eng_spec §5.4)。

### 7.4 ★ owner-vs-buyer 测试四象限 (runtime.appearance · 逐字 backend_eng_spec §6.2)

> 承重设计的验证:**两个授权 predicate 必须被证明是独立的**。四象限 = {owner / buyer} × {有权 / 无权}。

| 象限 | 场景 | 路径 | 期望 | 断言(独立性) |
|---|---|---|---|---|
| **(a) owner 有 · 未购买** | owner 从没"买"过自己的 skill | `GET /me/skills/:id/download` | **签 URL**(200/302) | 仅凭 `skills.account_id==self`;**不查 entitlements** |
| **(b) buyer 有 · 非 owner** | buyer 持 asset 权益、从没锻造 | `GET /v1/assets/:asset_ref/download` | **签 URL** + `AssetAccessIssued` | 仅凭 active 权益;**不查 skill ownership** |
| **(c) buyer 在途** | paid file order、grant 在途 | `GET /v1/assets/:asset_ref/download` | **202 DownloadPending** + `Retry-After` | ADR-013 最终一致窗口,非 error |
| **(d) stranger 无 · 无** | 既非 owner 又无权益 | **两条路径都试** | **两路都 403** | owner 路 `SkillNotOwned`;buyer 路 `AssetNotEntitled`;互不兜底 |

- 测试类型:contract test(每个 `/me/*` 端点 ≥1,fail_on_drift,backend_eng_spec §6.1)+ integration `owner_vs_buyer_download`(四象限,§6.2)。
- gateway 侧专测:JWT 伪造 X-Account-Id 被 strip(不变式 §1.3-2)、`/me/dashboard` 单片降级不阻塞整页、limit 超限 429。

### 7.5 灰度 + 回退 (runtime.product · backend_eng_spec §6.3)
- ✅已裁决(O1 → ops_and_deploy §0):原 canary `[1,5,25,50,100]` + auto-rollback(error_rate>1% / p99>800ms)+ `kubectl rollout undo` 话术**全部降 P2 预案**,v0.2 不实现。
- v0.2 发布/回退(ops_and_deploy §0.1):构建新镜像打 git-sha tag → `IMAGE_TAG` 更新 → `docker compose up -d` 滚动替换(gateway 单容器重建,秒级停机窗);出错回滚 = `IMAGE_TAG` 回写旧 tag 重 `up -d`。gateway 无 DB 迁移 → **无 db 回退步**(对比有库服务,这是 gateway 回退更简单的点);回滚时限目标 ≤15min。
- on-call top failure:① 下游大面积 5xx → gateway 入口 5xx 飙升 → 查下游;② JWT 公钥轮换不同步 → 全量 401 → 查 `GATEWAY_JWT_PUBLIC_KEYS` 双钥列表与 `kid`(轮换=新公钥先行加入,✅已裁决 见 SECURITY_DESIGN S1);③ 限流误伤 → 429 飙升 → 调阈值。

---

## 8. L1 / v0.2 对齐 (Alignment · a7 自检前置)

| L1 / v0.2 约束 | gateway 落点 | 一致? |
|---|---|---|
| ARCHITECTURE §0 v0.2:首发 **6 服务** | 路由表只接 6 个下游;discovery 后置(§1.4) | ✅ |
| v0.2:**Discovery 后置 P2** | `/v1/intents`、`/v1/discover`、`/me/recommendations` 全标后置(§1.4 / §2.1 / §2.3),首发 503 或 `{unavailable:true}` | ✅ |
| v0.2:**课程移出系统** | `/me/library` 只聚合 `kind=asset`(无 course 片);read model 无 course 字段(§2.1) | ✅ |
| v0.2:**退款移出系统** | 路由表无 `/v1/refund`(payment 服务亦不开,见 payment 文档 §0.3) | ✅ |
| v0.2:**USDT 固定 1:6** | gateway 不碰汇率(无报价聚合);`/v1/payout` 直透 payment | ✅(无关) |
| v0.2:**payout P1** | `/v1/payout(/**)` 在路由表(jwt+owner 直透),标 P1(§1.4) | ✅ |
| ARCHITECTURE §0 OUT:**无多租户/RBAC** | 无 path-level account id,`jwt+owner` 隐式(不变式 §1.3-1) | ✅ |
| ARCHITECTURE §3:**gateway 校验 JWT 下游信任** | §1.2 + §5.5(注入 X-Account-Id) | ✅ |
| TECH_DESIGN §3.2:**account 颁发 / gateway 校验** | §1.2(本文按 L2 落地;Ed25519 + 双公钥 `kid` 已定) | ✅(密钥分发 ✅已裁决 见 SECURITY_DESIGN S1) |
| backend_eng_spec §3.1:**owner-vs-buyer 独立** | §6 两路独立、禁合并(不变式 §1.3-4) | ✅ |
| ddd delta_v3 §6 ADR-013:**202/403 download race** | buyer 路径透传 202+Retry-After / 403(§6.2) | ✅ |

> **冲突裁决记录**:JWT 颁发归属——L1 ARCHITECTURE §3「gateway 颁发/校验 JWT」 vs L2 api_spec §1.1「token 生成落在 account auth 端点」。**按事实源优先级以 L2 落地**(account 颁发、gateway 校验),且与 TECH_DESIGN §3.2 一致;ARCHITECTURE §3 的「颁发」理解为"鉴权体系由 gateway 主导校验",非 gateway 进程生成 token。算法/密钥分发 ✅已裁决:EdDSA(Ed25519)+ `GATEWAY_JWT_PUBLIC_KEYS` 双公钥 `kid` 轮换(见 SECURITY_DESIGN S1,§9-1 已闭)。

---

## 9. 开口 / TBD (Open items · honest residuals — 禁伪)

| # | 开口 | 状态 | 阻塞? | 处置 |
|---|---|---|---|---|
| 1 | **JWT 验签算法 + 密钥分发 + 吊销策略**(原 HS256 vs 非对称) | **✅已裁决 见 SECURITY_DESIGN S1** | 否 | EdDSA(Ed25519);account 私钥签(`ACCOUNT_JWT_PRIVATE_KEY`)/ gateway env `GATEWAY_JWT_PUBLIC_KEYS` 最多 2 把并存、header `kid` 选验签钥、轮换=新公钥先行加入;access 不做吊销(15min 自然过期,无黑名单),见 §1.2 |
| 2 | **限流算法 + 阈值** | **阈值 ✅已裁决 见 SECURITY_DESIGN S6**;算法实现期任选 | 否 | 全局 100 req/min/IP、登录族 5 req/min/IP(§7.2);令牌桶/滑窗任选(policy not constant,继承 backend_eng_spec §7.6) |
| 3 | **限流计数器是否外置 Redis**(多副本一致 vs 进程内) | **TBD** | 否 | 单用户站 1-2 副本默认进程内;需一致再上 Redis(§3.3) |
| 4 | **gateway 是否需要订阅 NATS** 做实时推送(SSE/WS 工作台更新) | **partial · v0.2 不做** | 否 | 当前 `/v1/forge` 202+轮询足够(§4.3);未来要实时再议 |
| 5 | **`/me/dashboard` 降级语义细节**(片级 `null` vs 省略 vs `degraded` 标记的最终 read model 形状) | **partial** | 否 | §5.4 给了策略,具体 JSON 形状待 frontend_eng_spec 对齐 |
| 6 | **Discovery 后置占位的对外行为**(503 vs `{unavailable:true}` vs 不注册路由) | **TBD(后置)** | 否 | P2 上线前不实现;首发倾向 `{unavailable:true}`(前端无需特判错误) |
| 7 | **`/readyz` 是否探下游**(只读探针 vs 仅进程存活) | **TBD** | 否 | 倾向仅 `/healthz` 进程存活,避免下游抖动级联拖垮 gateway readiness |

> **本文与 L2 的诚实残差**:L2 backend_eng_spec 的契约是 `sign_off="derived"`(从 DDD 推导,非专家签署,§1)。gateway 文档继承该残差——`/me/*` read model 形状以 L2 api_spec §7 为准,与 DDD 名对齐,漂移风险由 §7.4 contract test(fail_on_drift)兜底。
> **FM-DD-02 标注**:3×3 矩阵 v0.1 缺 runtime.appearance 独立第 9 cell;本文将 runtime.appearance 折进 §6(授权判定可视化)+ §7.3/§7.4(可观测 + owner-vs-buyer 四象限测试)近似补全,非独立成节(诚实标注,非伪 100%)。

---

## A9. 设计文档质量自审 (audit_design_doc_quality · 禁伪 · K→D)

> design_doc_forge a9:3×3 矩阵完整性 + feature→docs 追踪链 + 三 facet 覆盖。**诚实评分,不伪 100%。**

### A9.1 matrix_completeness (3×3 · 9 cell)
| cell | 落点 | has_content | 备注 |
|---|---|---|---|
| construction.kernel | §0.1 IN / §1.1 核心对象 / §1.2 会话核 | ✅ | gateway 的"核"=会话/路由/读模型组合核 |
| construction.product | §0.2 OUT / §0.3 上下游 / §1.4 路由表 | ✅ | — |
| construction.appearance | §1.4 路由表(对外呈现序) | ✅ | 对外 path → 下游映射即 gateway 的"呈现序" |
| engineering.kernel | §2 API 端点表 / §3 无 DB | ✅ | API contract + (无)schema |
| engineering.product | §4 事件 / §5 调用链 | ✅ | call chain(fan-out)+ 事件结论(不接) |
| engineering.appearance | §2 error_codes 列 / §5.5 派生头 | ✅ | error codes + 注入头契约 |
| runtime.kernel | §6 owner-vs-buyer 判定(实现路径) | ✅ | implementation path(承重) |
| runtime.product | §7.1-7.2 部署/限流 / §7.5 灰度回退 | ✅ | deployment + rollback |
| runtime.appearance | §7.3-7.4 可观测 + owner-vs-buyer 四象限测试 | ✅(近似) | **FM-DD-02**:折进 §7,非独立 cell,诚实标注 |
- `matrix_coverage_pct = 100`(9/9,runtime.appearance 以 §7.3-7.4 近似覆盖,标注 FM-DD-02 已知 gap)。

### A9.2 traceability_check (feature → docs)
- `feature_to_kernel = traced`:gateway 职责(单入口/JWT/路由/BFF/owner-vs-buyer)→ §0-§1 核心对象/不变式/路由表,逐项 anchored 到 api_spec §7 / ARCHITECTURE §1。
- `feature_to_engineering = traced`:每个 `/me/*` + `/v1/**` 端点 → §2 表,逐字抽自 api_spec §7.1/§7.2 + §1-§6。
- `feature_to_runtime = traced`:owner-vs-buyer 判定 → §6;部署/限流/可观测/测试 → §7,对齐 backend_eng_spec §5/§6。
- `cross_doc_consistency`:与 payment 服务文档同源同结构(authority_chain / invariants_locked / a9 自审);JWT 颁发归属冲突已在 §8 显式裁决,无静默矛盾。

### A9.3 three_facet_coverage
- `technical_facet`:✅ 端点表 / 派生头 / 路由表 / mermaid 判定 / 指标 schema(§2/§5/§6/§7)。
- `business_facet`:✅ 护毛利限流(§7.2,BUSINESS_LOGIC §4)、owner-vs-buyer 业务语义(owner 自留 vs buyer 买断,§6.1)、v0.2 范畴(§8)。
- `agent_facet`:✅ a10 治理合约(下游)+ 承重不变式禁改名(`invariants_locked`)+ 禁伪 100% 自审。`agent_facet_present_pct ≈ 70`(主要集中在 a10 + 不变式,非每节都有)。

### A9.4 overall verdict
- `score = 86` / `verdict = CONDITIONAL_GO`。
- `blockers = []`(无硬阻塞)。
- `top_3_fixes`:① JWT 密钥分发方式定稿(§9-1)——✅已裁决 见 SECURITY_DESIGN S1(Ed25519 + 双公钥 `kid`);② `/me/dashboard` 降级 read model JSON 形状与 frontend_eng_spec 对齐(§9-5);③ Discovery 后置占位对外行为定稿(§9-6)。
- CONDITIONAL 理由:runtime.appearance 第 9 cell 近似补全(FM-DD-02)+ 继承 L2 derived-contract 残差(非伪 GO)。

---

## A10. DD 治理合约 (forge_dd_contract · D→D · ≤摘要)

> design_doc_forge a10:本服务文档的修改/扩充治理边界(仿 harness/experience/proposal admission 模式)。

```yaml
dd_agent_contract:
  schema_version: "0.2"
  scope:
    doc_path: docs/services/gateway/tech_design.md
    task_types: [dd_authoring, dd_review, dd_extension, dd_consistency_check]
    permission_levels: [read, write]
    expires_default: P30D
  identity_required: [framework, model, version, caller_id, attestation, dd_role]
  bound_principles:                 # v0.2 占位(PR-DD-05..09 待 v0.3 原料粉碎),hard 项已生效:
    - { pr_id: PR-DD-01, severity: hard, agent_facet_summary: "改 gateway 文档须保 3×3 矩阵 9 cell;runtime.appearance 折进 §7 须显式标 FM-DD-02" }
    - { pr_id: PR-DD-02, severity: hard, agent_facet_summary: "新增段须 anchored 到 api_spec/ARCHITECTURE/backend_eng_spec 事实源,不臆造" }
    - { pr_id: PR-DD-03, severity: soft, agent_facet_summary: "每节尽量含 technical/business/agent 三 facet" }
    - { pr_id: PR-DD-04, severity: hard, agent_facet_summary: "未签 DD contract 不得改本文" }
    - { pr_id: "PR-DD-05..09", severity: advisory, agent_facet_summary: "deferred to v0.3 origin extraction" }
  invariants_must_not_rename: [no_path_level_account_id, header_trust_boundary, stateless, owner_vs_buyer_independent]
  violation_policy: { hard: block_and_revert, soft: warn_and_log, cognitive_uncertainty: escalate_human }
hooks_spec:
  - { path: .dd-harness/hooks/pre-authoring.sh, triggers_on: [dd_authoring], checks: [matrix_9_cell_present, authority_chain_present] }
  - { path: .dd-harness/hooks/pre-extension.sh, triggers_on: [dd_extension], checks: [no_invariant_rename, traceability_to_source] }
  - { path: .dd-harness/hooks/pre-handoff.sh, triggers_on: [dd_consistency_check], checks: [v0_2_scope_align, owner_vs_buyer_not_merged], chain_to: "technical_diagram_forge (出 gateway 逻辑 .mmd)" }
```
**admission_doc_summary**:本文是 gateway 服务 L3 自包含技术方案,锻造自 design_doc_forge.S0.2。改本文须签 DD contract(≥6 身份字段),保 3×3 矩阵 9 cell、承重不变式不改名(no_path_level_account_id / header_trust_boundary / stateless / owner_vs_buyer_independent)、新增段 anchored 到事实源不臆造、对齐 v0.2 范畴(6 服务/Discovery 后置/无课程退款)。owner-vs-buyer 两路授权判定禁合并。逻辑图由后续 technical_diagram_forge 出。hard 违规 block_and_revert,认知不确定 escalate_human。
