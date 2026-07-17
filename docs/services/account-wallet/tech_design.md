---
# windborne · L3 技术方案 (Technical Design) · 服务: account-wallet
# Forged with NailForge `design_doc_forge.S0.2-E0-A0-L1`
#   pipeline: a1→a2→a3 (kernel: construct/product/appearance)
#          → a4→a5→a6 (engineering: construct/product/appearance)
#          → a7→a8       (runtime: construct/product)   [FM-DD-02: runtime.appearance 折进 §7]
#          → a9 audit (3×3 矩阵完整性 + 追踪链 + 三 facet) → a10 dd_agent_contract
# governance_profile: lightweight (PR-DD-04 admission v0.3 才 hard 生效)
service: account-wallet
bounded_contexts: [Account/Identity, Account/Wallet]
binary: account (port 8081, account_db)
envelope:
  producer: claude-opus-4-8[1m]
  produced_at: "2026-06-09T00:00:00Z"
  expires_at: "2027-06-09T00:00:00Z"
  recheck_at: "2026-12-09T00:00:00Z"
  audience: [backend_engineer_implementing, tech_lead_reviewing, agent_consuming_this_dd]
  source_kind: design_synthesis
  confidence: 0.82
source_truth:   # 逐字遵循；冲突以 L1 §0 v0.2 + 业务为准
  L1:   [docs/ARCHITECTURE.md (§0 v0.2 最高优先), docs/SECURITY_DESIGN.md, docs/PRICING_AND_BILLING.md]
  biz:  [docs/BUSINESS_LOGIC.md, docs/PRICING_AND_BILLING.md]
  L2:   [docs/ddd/design_doc.md (v1 §5/§7), docs/ddd/design_doc_delta_v3.md (§2/§5/§8/§11),
         docs/ddd/repositories/repository_account.yaml, docs/ddd/repositories/repository_wallet.yaml,
         docs/ddd/repositories/repository_ports_v3.yaml,
         docs/ddd/adrs/ADR-008-idempotency-invariant.adr.md, docs/ddd/adrs/ADR-011-account-identity-interactions.adr.md,
         docs/eng_spec/api_spec.md (§1), docs/eng_spec/migration_plan.md (§1), docs/eng_spec/backend_eng_spec.md (§4.1/§4.2),
         docs/diagrams/raw_source/state_reservation.mmd, docs/ddd/diagrams/seq_login.mmd, docs/ddd/diagrams/seq_account_merge.mmd]
honesty_floor: |
  诚实标注 partial/TBD;不伪造。原最大残留:`free_forge_quota` / `reserve_free|commit_free|release_free`
  (首锻免费) 在 PRICING(业务源)已锁——✅已同步(6/10): migration_plan §1.3/§1.4 已落
  (argon2id 注 + `free_forge_quota` 列 + `uq_credential_password` 均已在);GAP 标注见 §3.9 / §8 / §9。
---

# windborne · account-wallet 服务技术方案 (L3)

> 本文是 **account-wallet** 单服务的「怎么造」(L3 技术方案),落在 `platform/cmd/account` 一个二进制 +
> `account_db` 一个库内的 **两个 BC**:**Account/Identity**(身份)与 **Account/Wallet**(钱包,Wallet 核心子域)。
> 用 NailForge `design_doc_forge` 锻造:3×3 矩阵(construction × engineering × runtime)×(kernel × product × appearance),
> 末端 a9 自审 + a10 治理合约。逻辑图后续由 `technical_diagram_forge` 出;§6 已内联两张 mermaid。
> **逐字遵循事实源,冲突以 L1 `ARCHITECTURE.md §0 v0.2` + 业务决策为准,不臆造。**

---

## 0. 职责边界 (Scope · 这服务做什么 / 不做什么)

account-wallet 是 6 服务首发栈里的 **核心服务**(L1 §0 v0.2:`account+wallet(充值折扣+首免)`)。一个 Go 二进制
`account`(:8081)、一个 `account_db`,内含 **两个有界上下文**,强事务耦合但 **聚合分离**(by-id 引用)。

### 0.1 IN(本服务负责)

| 域 | 职责 | 源 |
|---|---|---|
| **Account/Identity** | 注册 / 3-provider 登录(独立账号+密码 / 钱包签名 / 微信 OAuth)/ 一账号绑多身份 / linkIdentity 冲突→409 / 账号 active↔suspended | L1 §5、ADR-011、seq_login、seq_account_merge |
| **Account/Identity** | NonceStore 单次防重放(issue + consumeOnce);Credential(password hash) | ADR-011、repository_ports_v3.NonceStore |
| **Account/Identity** | **JWT/refresh 签发**:`issueTokens(account_id)`(EdDSA/Ed25519,access 15min)+ refresh 轮换/重用检测族吊销/logout(`refresh_tokens` 账本,§3.10);Gateway 只**验签**并注入 `X-Account-Id`,下游信任 ✅已裁决 见 SECURITY_DESIGN S1/S2 | api_spec §0、L1 §1、SECURITY_DESIGN S1/S2 |
| **Account/Wallet** | credits 余额(内部 **fen** 记账)、append-only `credit_ledger`、`UNIQUE(account_id,ref_no)` 幂等 | PRICING §0/§1、ADR-008、migration_plan §1.5 |
| **Account/Wallet** | **reserve / commit / release** 两阶段 + **late-commit-after-release 守卫(ErrResNotHeld)** | state_reservation.mmd、ADR-008、design_doc §7 |
| **Account/Wallet** | reservation **TTL sweep** → `CreditsReleased{cause=ttl_sweep}` | delta_v3 §8、backend_eng_spec §4.2 |
| **Account/Wallet** | **充值折扣换算** `credits=floor(N×100/d)`(d∈{1.0,0.8,0.65})写入 ledger(消费 fulfilment 事件) | PRICING §0/§1/§2 |
| **Account/Wallet** | **首锻免费 `free_forge_quota`**:`reserve_free / commit_free / release_free`(失败不消耗额度) | PRICING §0/§3/§7(★ L2 未落,本 L3 补,见 §9) |
| **Account/Wallet** | outbox(account_db)+ NATS JetStream 发布域事件 | ADR-004、migration_plan §1.8 |

### 0.2 OUT(明确不做 · 由别的服务/外置)

- ❌ **充值入账逻辑本身**(创建支付单 / 微信 V免签 / USDT BTCPay / 金额匹配 / mismatch→quarantine)→ **payment 服务**;wallet 只在 `PaymentSettled→OrderFulfilled` 事件落地后,由 `credit`(internal,事件消费方)入账。Wallet credit **绝不开放外部直充**(防欺诈,L1 §3.3 / api_spec §1.2)。
- ❌ **接收上游已算好的 `credits` 数**(旧两可方案,作废)——✅已裁决(2026-06-10 F-06/F-11):折扣归算在**本服务消费侧**,commerce 只传 `amount_rmb`(`OrderFulfilled` **不含 `credits` 字段**);account 按 `credits=floor(amount_rmb×100/d)` 计算后幂等 `Credit`(折扣档 `d` 由单次充值额定,PRICING §1;见 §4.2 + §8.2 ALN-3)。
- ❌ 锻造流水线 / DeepSeek / 单次 token 闸 → **nailforge 服务**;wallet 只提供 reserve/commit/release/free 这条 **唯一同步钱包路径** 给 Forge。
- ❌ 退款(系统外,邮件人工)、payout(payment BC P1)、JWT **验签**(Gateway 持公钥 `GATEWAY_JWT_PUBLIC_KEYS` 验签;**签发在本服务**,旧「JWT 颁发/校验=Gateway」表述作废 ✅已裁决 见 SECURITY_DESIGN S1)、多租户/团队/RBAC(L1 §0 OUT)。

### 0.3 边界硬规则(不变量,不改名)

1. `credit_ledger UNIQUE(account_id, ref_no)` —— 幂等硬地板,重复 ref_no = no-op 返回先前事实。
2. **ErrResNotHeld 守卫** —— 对已 `released` 的 reservation 做 `Commit` 一律拒绝,绝不静默重扣;`Release` after `committed` 对称拒绝。
3. **TTL sweep** —— `held` 且 `now>expiresAt` → auto release,发 `CreditsReleased{cause=ttl_sweep}`。
4. **outbox** —— save(root+children)与发事件在同一 tx;relay 扫 outbox 投 NATS,标 `sent_at`。
5. **首免失败不消耗**:`release_free` 不减 `free_forge_quota`(下次仍免)。

---

## 1. 领域模型 (kernel · construct/product) — Account + Wallet 两聚合

> a1/a2:核心对象 + 法则(what the system IS / what it MEANS)。两聚合在同库同服务,**一聚合一事务**,by-id 引用。
> Wallet 的身份就是 `AccountId`(1:1)。源:design_doc §5/§7、delta_v3 §11、repository_account/wallet.yaml。

### 1.1 Account 聚合 (Account/Identity 核心子域)

```
Account (root)
 ├─ id: AccountId (uuid_v7)
 ├─ status: active | suspended            // suspended 不能认证(403);无 delete,审计留痕
 ├─ Identity[] (child)                    // 一账号绑多身份
 │    ├─ provider: account | wallet | wechat
 │    ├─ providerUid: string              // email/手机 | 钱包地址 | 微信 openid
 │    └─ unionId: string?                 // 微信跨 app(openid per-app vs unionId,运维配置,TBD)
 └─ Credential[] (child)
      ├─ kind: password                   // at most one password credential
      └─ hash: string                     // argon2id(淘汰 bcrypt 选项 ✅已裁决 见 SECURITY_DESIGN S6),绝不明文
```

**行为方法(语义方法,无 public setter):**
- `register(identity) → AccountRegistered{accountId, provider}` — 首次注册,INV `unique(provider, providerUid)` 全局。
- `linkIdentity(identity) → IdentityLinked{accountId, provider, providerUid}` — 绑第二身份;**目标 `(provider,providerUid)` 已属另一账号 → 409 IdentityConflict**(无静默合并/窃取);已属本账号 → 幂等 200 no-op。
- `verifyPassword(hash)` — 常数时间比较(constant-time)。
- `suspend() → AccountSuspended{accountId}` — `active → suspended`(可逆,保留账本/审计;已 suspended → 幂等 no-op;事件名在 ADR-011 glossary)。**触发面 = operator 动作** `POST /internal/ops/accounts/:id/suspend`(§2.4)✅已裁决(O9/O10)。
- `unsuspend() → AccountUnsuspended{accountId}` ★ — `suspended → active`(对称回边;已 active → 幂等 no-op;事件为本波补,对称命名)。触发面 = operator 动作 `POST /internal/ops/accounts/:id/unsuspend`(§2.4)。**suspended 触发面就此闭合** ✅已裁决(O9/O10,G-66):ADR-011 将 suspension triggers 列为 tuning param 而未给触发方,现裁决 operator 运营面为**唯一触发面**(无自动风控触发,v0.2)。

**不变量(Account):**
- INV-A1 `unique(provider, providerUid)` 跨所有 identities(DB 唯一索引兜底)。
- INV-A2 at most one Credential of `kind=password`。
- INV-A3 suspended 账号 authenticate 一律 403。

**领域端口(domain port,impl 在 infra,domain 不 import SDK):**
- `NonceStore`:`Issue(address) → Nonce`(单次、短 TTL)、`ConsumeOnce(address, nonce) → error`(用过/过期 → `ErrNonceReplayed`)。INV:一个 nonce 至多被消费一次(首次 ConsumeOnce 即烧毁)。
- `WeChatProvider`:`Exchange(code) → WeChatIdentity{openid, unionId}`;ACL 把微信外部模型隔到 Identity VO,错误翻译成 `AuthProviderError`。WeChat SDK **只在** `account/infra`。

### 1.2 Wallet 聚合 (Account/Wallet 核心子域)

```
Wallet (root) · identity = AccountId (1:1)
 ├─ accountId: AccountId
 ├─ balance: Credits (fen, int64 ≥ 0)
 ├─ reserved: Credits (fen, ≥ 0, ≤ balance)
 ├─ freeForgeQuota: int (≥ 0, 首发=1) ★ 业务源补建模,见 §9 GAP
 ├─ Reservation[] (child)
 │    ├─ id: ReservationId (uuid_v7)
 │    ├─ amount: Credits (> 0)
 │    ├─ refNo: RefNo (= job_id;幂等键)
 │    ├─ state: held → committed | released   // committed/released 终态
 │    ├─ kind: paid | free                     // ★ free=首免预留,见 §9
 │    └─ expiresAt: timestamptz                // TTL sweep 锚点
 └─ CreditLedgerEntry[] (child, append-only)
      ├─ delta: Credits (+ credit / − debit)
      ├─ reason: string                        // recharge | forge_commit | ...
      └─ refNo: RefNo                          // UNIQUE(account_id, ref_no)
```

**行为方法(语义方法,无 public setter):**

| 方法 | 语义 | 发事件 | 不变量守卫 |
|---|---|---|---|
| `Credit(amount, refNo)` | 充值入账(fulfilment 事件触发) | `WalletCredited` | 幂等 by `(account_id,ref_no)`:重复 = no-op 返回先前事实;`balance += amount`(`amount≥0` 保 `balance≥0`) |
| `Reserve(amount, refNo)` | 付费锻造预留 | `CreditsReserved` | 幂等 by refNo;`available()=balance−reserved < amount → ErrInsufficient`;`reserved += amount`(保 `reserved≤balance`) |
| `Commit(reservationId)` | 锻造成功提交扣费 | `CreditsCommitted` | `state≠held → ErrResNotHeld`(★ 含 late-commit-after-release);`balance −= amount; reserved −= amount; state=committed` |
| `Release(reservationId)` | 锻造失败/TTL 释放 | `CreditsReleased{cause}` | `state≠held → ErrResNotHeld`;`reserved −= amount`(balance 不变);`state=released` |
| `ReserveFree(refNo)` ★ | 首免预留(免费额度) | `CreditsReserved{kind=free}` | `freeForgeQuota>0` 才成立;不动 balance/reserved(免费不占余额) |
| `CommitFree(reservationId)` ★ | 首免成功 | `CreditsCommitted{kind=free}` | `state≠held → ErrResNotHeld`;`freeForgeQuota −= 1`;不扣 credits |
| `ReleaseFree(reservationId)` ★ | 首免失败 | `CreditsReleased{kind=free,cause}` | `state≠held → ErrResNotHeld`;**`freeForgeQuota` 不变(下次仍免)**;state=released |

★ = `free_forge_quota` 路径,源 PRICING §0/§3/§7;L2 DDD/migration 未落,本 L3 补,见 §9 GAP-FFQ。

**不变量(Wallet,不改名):**
- INV-W1 `balance ≥ 0`。
- INV-W2 `reserved ≤ balance`(⇒ `available() ≥ 0`)。
- INV-W3 **`credit_ledger UNIQUE(account_id, ref_no)`** —— Credit/Reserve dedup 用「真索引查表」(不是 v1 stub `return false/nil`);竞态时 Save tx 撞唯一约束回滚,repo 当 no-op 返回先前事实(不是 error)。
- INV-W4 Reservation 终态:`held → committed | released`,committed/released 终态;Commit/Release by `reservationId` + 终态幂等(replay 安全)。
- INV-W5 **ErrResNotHeld 守卫(late-commit-after-release)**:对已 `released` 的 reservation 做 `Commit` 拒绝(`ErrResNotHeld`),绝不静默重扣;`Release` after `committed` 对称拒绝。慢锻造在 TTL sweep 释放后才回来的 commit 必须 fail-closed。
- INV-W6(★ 首免)`freeForgeQuota ≥ 0`;`commit_free` 成功才 `−1`,`release_free` 不减(失败不消耗)。

### 1.3 值对象 (VO · 不可变, equals-by-value, ctor 校验, 无 setter)

| VO | BC | 校验/语义 |
|---|---|---|
| `Credits` | Wallet | `value:int64 ≥ 0`;fen 单位;`add/sub/lt`(包内) |
| `RefNo` | Wallet | 非空;幂等 dedup 键 |
| `AccountId` | Account | valid uuid_v7 |
| `ReservationId` | Wallet | uuid_v7(time-ordered) |
| `Nonce` | Account/Identity | `{value, expiresAt}`;单次挑战 |

> **Credits 不是 Money**(glossary:aliases_forbidden = Token/Coin/Money)。Money 是 payment BC 的法币/USDT VO,不在本服务领域内。Credits 内部以 **fen** 记账,展示折算成元(1 credit = ¥0.01;1 次标准锻造 = 500 fen-credit = ¥5)。

### 1.4 呈现序 · 通用语言面 (kernel · appearance)

agent / 新人读本服务时,这些是「外部看得见」的稳定词与态:

- **对外可见状态**:Account `active|suspended`;Reservation `held|committed|released`(held 是唯一非终态;expired 实质是 released 变体——hold 退回、balance 不变)。
- **对外可见量**:`balance / reserved / available`(`available = balance − reserved`,展示折成元);`free_forge_quota`(剩余首免次数)。
- **稳定词(不改名,drift-watch)**:credit(同义词野生:次数/点数/points/quota = DRIFT;禁用 Token/Coin/Money)、reserve/commit/release、refNo、nonce、IdentityConflict。
- **三 facet 速记**:technical=Go 聚合/端口/schema/事件;business=按次计费、首锻免费、充值打折拿更多 credit、签名登录防重放;agent=接本服务必走 internal 同步 reserve/commit/release(唯一同步钱包路径)、credit 只走 fulfilment、改 schema 走 §3 expand/contract + 信贷账本冷备份。

---

## 2. API 端点表 (engineering · product) — 完整调用链

> a5:每端点 input→output。**约定**(api_spec §0):Gateway 校验 JWT 并注入 `X-Account-Id`,下游信任。
> auth 列:`public`(无 JWT)/`jwt`/`jwt+owner`(且须拥有目标资源)/`internal`(服务间,不经 Gateway,头 `X-Internal-Token == env INTERNAL_TOKEN` + internal 网络隔离;旧「mTLS/网络策略」作废 ✅已裁决 见 SECURITY_DESIGN S4)。
> 错误体统一 `{ "error": { "code", "message", "detail" } }`。**所有 wallet 写都 `serializable / single_aggregate(Wallet)`**。

### 2.1 Account/Identity 端点 (`/v1/auth/**`, `/v1/account/**`)

| Method | Path | Auth | Idempotency-Key | tx | Error codes | Req → Resp |
|---|---|---|---|---|---|---|
| POST | `/v1/auth/register` | public | `body:provider+provider_uid`(unique floor) | `serializable / single_aggregate(Account)` | `IdentityConflict`, `ValidationError` | `{provider, provider_uid, credential?}` → `201 {account_id, jwt, refresh}` |
| POST | `/v1/auth/login/password` | public | n/a(read-verify) | none | `AuthFailed`, `AccountSuspended` | `{provider_uid, password}` → `200 {jwt, refresh}` |
| POST | `/v1/auth/login/wallet/challenge` | public | `body:address`(nonce 单次) | `read_committed / single_aggregate(Nonce issue)` | `ValidationError` | `{address, chain}` → `200 {nonce, expires_at}` |
| POST | `/v1/auth/login/wallet/verify` | public | `body:address+nonce`(consumeOnce) | `serializable / single_aggregate(Nonce consume)` | `NonceReplay`, `NonceExpired`, `AuthFailed`, `AccountSuspended` | `{address, chain, nonce, signature}` → `200 {jwt, refresh}` |
| POST | `/v1/auth/login/wechat` ⚠ **P1 deferred(S8)** | public | `provider:code` | `serializable / single_aggregate(Account)`;WeChat exchange **在 tx 外** | `AuthFailed`, `ProviderUnavailable`, `AccountSuspended` | `{code}` → `200 {jwt, refresh, account_id}`(端点砍出 v0.2 ✅已裁决 见 SECURITY_DESIGN S8) |
| POST | `/v1/auth/refresh` | public | `body:refresh`(一次一换,旧行 `rotated_to=新id` 即消耗) | `serializable / refresh_tokens 账本(§3.10)` | `AuthFailed`(过期/未知/重用,不区分) | `{refresh}` → `200 {jwt, refresh}`(轮换发新 access+refresh,同 family;**重用检测**:收到已消耗/已吊销 refresh → 整 family `revoked_at=now()` + 401 + 告警 `refresh_reuse_total`;✅已裁决 见 SECURITY_DESIGN S2) |
| POST | `/v1/auth/logout` | public | `body:refresh`(revoke 幂等) | `read_committed / refresh_tokens 账本(§3.10)` | (无 — revoke 幂等,重复 logout 仍 `200`) | `{refresh}` → `200 {}`(该行 `revoked_at=now()`;★ 新增端点,public+body 凭证 ✅已裁决 见 SECURITY_DESIGN S2) |
| POST | `/v1/auth/password/change` ★ | jwt | n/a(验旧即闸) | `serializable / single_aggregate(Account)`(credentials + refresh_tokens 同库同 tx) | `AuthFailed`(旧密码错;锁定 423 对外仍 AuthFailed 文案,§6.3), `ValidationError`(新密码不符 §6.3 策略) | `{old_password, new_password}` → `200 {}`(验旧[常数时间]→argon2id 写新→**吊销该账号全部 refresh family**;★ 新增端点 ✅已裁决 O10) |
| POST | `/v1/auth/password/reset` ★ | public | `body:one_time_token`(单次,消费即焚) | `serializable / single_aggregate(Account)`(credentials + refresh_tokens 同库同 tx) | `AuthFailed`(token 无效/过期/已用,不区分), `ValidationError` | `{one_time_token, new_password}` → `200 {}`(argon2id 写新 + 吊销全部 refresh family;**reset token = operator 签发,30min 单次**,见 §2.4;★ 新增端点 ✅已裁决 O10) |
| POST | `/v1/account/identities` | jwt | `header:Idempotency-Key`(24h) | `serializable / single_aggregate(Account)` | `IdentityConflict`(409), `NonceReplay`, `NonceExpired` | `{provider, ...nonce/signature/code}` → `201 linked` / `200 already linked` |
| GET | `/internal/profile` ★ | internal(gateway BFF) | n/a(read) | none | `ErrNotFound`, `ValidationError`(缺 account_id) | `?account_id=` → `200 {account_id, status, identities:[{provider, provider_uid, linked_at}]}`(供 gateway BFF `/me/profile` 下游读;★ ✅已裁决 关 G-01 收口,契约 = api_spec §1.1 同名行) |

> 登录三轨细节见 §6 没有(§6 留给 wallet 计算;登录防爆破/凭据参数例外,见 §6.3)、见 `seq_login.mmd` / `seq_account_merge.mmd`(后续 technical_diagram_forge 出本服务专图)。
> 钱包签名:挑战→签名→verify;`NonceStore.consumeOnce` 在 verify 时烧毁,再 recover signer 校验 `signer==address`。
> linkIdentity:挑战同登录;冲突守卫在 attach 前 lookup `(provider,providerUid)` owner。
> ★ B3 收口(2026-06-10):`login/wechat` 标 **P1 deferred** ✅已裁决 见 SECURITY_DESIGN S8/G-67(个人主体拿不到微信开放平台网站应用资质,砍出 v0.2;`identities.provider` CHECK **保留 'wechat' 枚举值**,建表不收窄,P1 启用零迁移,§3.2 不动)。`logout` 为新增端点;`refresh`/`logout` 语义详见下方 issueTokens 块。
> ★ O10/S11 收口(账号生命周期 ✅已裁决):v0.2 改密/找回如上两行——`password/change` 成功即**全端登出**(吊销全部 refresh family);找回 = 邮箱自助链 + operator 兜底:`one_time_token` 可由 `POST /v1/auth/password/forgot` 或 `POST /internal/ops/accounts/:id/reset-credential`(§2.4)签发,**30min TTL、单次消费**。注册 = 邮箱归属验证闭环:`POST /v1/auth/email/verification/start` 签发 6 位验证码（TTL 10min,5 次尝试）到 `email_verification_challenges`，`POST /v1/auth/register` 必带 `email_verification_code` 并同事务消费；dev/test SMTP 未配置时 start 返回 `EmailUnavailable`，prod 缺 SMTP 则 account 启动拒绝。注销不做(ADR-011,suspend 代替 delete)。

**issueTokens — JWT 签发与 refresh 轮换(✅已裁决 见 SECURITY_DESIGN S1/S2)**:上表各登录/注册端点回包的 `{jwt, refresh}` 由本服务 `issueTokens(account_id)` 签发(gateway 只验签,见 §5.3):

- **access 签发(S1)**:算法 **EdDSA (Ed25519)**;私钥仅 account 服务持有(env `ACCOUNT_JWT_PRIVATE_KEY`,PEM, PKCS8);access TTL **15min**(env `JWT_ACCESS_TTL`,默认 900s);claims `{sub, iat, exp, iss:"account", aud:"windborne-gw", jti, ver:1, kid(header)}` 既有锁定不变,不含 role/provider;access **不做吊销**(15min 自然过期;需要立即踢出时吊销 refresh + 等 access 过期)。
- **refresh 签发(S2)**:登录成功 `issueTokens(account_id)` → access(15m) + refresh(256bit 随机,base64url;只回传明文,库存 hash;新 family_id);默认 30d(env `REFRESH_TTL`);账本 = §3.10 `refresh_tokens`。
- **轮换(S2)**:`POST /v1/auth/refresh {refresh}` → 查 hash:有效且未消耗 → 旧行 `rotated_to=新id`,发新 access+refresh(同 family)。**一次一换,旧 refresh 立刻失效**。
- **重用检测(S2)**:收到 `rotated_to 非 NULL 或 revoked_at 非 NULL` 的 refresh → 该 family 全部 `revoked_at=now()` + 401 + 告警 `refresh_reuse_total`(被盗信号)。
- **登出(S2)**:`POST /v1/auth/logout {refresh}` → 该行 revoke → 200(**幂等**:过期/未知/重复 logout 一律 `200`,与 §2.1 logout 行「无 error codes」一致,无 401 分支)。**清理**:account 例行 job 删 `expires_at < now()-7d` 行(§7.1)。
- **refresh 失败语义(B3 cosmetic 拆出 ✅已裁决)**:「refresh 过期/未知 → 401 AuthFailed」**仅适用 `POST /v1/auth/refresh`**(与重用检测同走 401,不区分原因,防探测);logout **不适用**该句——revoke 幂等,未知/过期 refresh 提交 logout 仍 `200`。

### 2.2 Account/Wallet 端点 (`/v1/wallet/**`) — reserve/commit/release 是**唯一同步钱包路径**

| Method | Path | Auth | Idempotency-Key | tx | Error codes | Req → Resp |
|---|---|---|---|---|---|---|
| POST | `/internal/wallet/reserve` | internal(Forge→Wallet) | `body:(account_id,ref_no)` → `reservations` | `serializable / single_aggregate(Wallet)` | `ErrInsufficient`, `ValidationError` | `{account_id, amount, ref_no}` → `200 {reservation_id, state:"held", expires_at}` |
| POST | `/internal/wallet/commit` | internal | `body:reservation_id`(终态守卫) | `serializable / single_aggregate(Wallet)` | `ErrUnknownRes`, `ErrResNotHeld` | `{reservation_id}` → `200 {state:"committed"}` |
| POST | `/internal/wallet/release` | internal | `body:reservation_id`(终态守卫) | `serializable / single_aggregate(Wallet)` | `ErrUnknownRes`, `ErrResNotHeld` | `{reservation_id}` → `200 {state:"released"}` |
| POST | `/internal/wallet/credit` | internal(仅事件 fulfilment) | `body:(account_id,ref_no)` → `credit_ledger UNIQUE` | `serializable / single_aggregate(Wallet)` | (无 — 重复是 **no-op 返回先前事实**) | `{account_id, amount, ref_no}` → `200 {balance, ledger_id}` |
| GET | `/v1/wallet/balance` | jwt+owner | n/a(read) | none | `ErrNotFound` | `?account_id` → `200 {balance, reserved, available, free_forge_quota}` |
| GET | `/internal/ledger` ★ | internal(gateway BFF) | n/a(read) | none | `ValidationError`(缺 account_id / cursor 非法) | `?account_id=&cursor=&limit=` → `200 {items:[{delta, reason, ref_no, at}], cursor?}`(`at` = `credit_ledger.created_at` 投影,字段名以 api_spec §1.2 为准;★ 新增 ✅已裁决 O8/O3,G-01 收口) |

> ★ `/internal/ledger`(✅已裁决 O8/O3):供 gateway BFF `/me/wallet/ledger` 的下游分页读面(G-01 收口);调用方 = gateway(internal 网 + `X-Internal-Token`,SECURITY_DESIGN S3/S4)。**O3 cursor 分页**:`?cursor=<base64(created_at,id)>&limit=20(默认,max 100)`,按 `(created_at DESC, id)` 排序走 §3.5 `ix_ledger_account_created`(id 作 tiebreak,实现期可补进索引);响应统一 `{items, cursor?}`(尾页省略 cursor)。

### 2.3 ★ 首免端点 (`/internal/wallet/reserve-free` 等)

| Method | Path | Auth | Idempotency-Key | tx | Error codes | Req → Resp |
|---|---|---|---|---|---|---|
| POST | `/internal/wallet/reserve-free` | internal(Forge→Wallet) | `body:(account_id,ref_no)` → `reservations` | `serializable / single_aggregate(Wallet)` | `ErrNoFreeQuota`(无剩余首免), `ValidationError` | `{account_id, ref_no}` → `200 {reservation_id, state:"held", kind:"free", expires_at}` |
| POST | `/internal/wallet/commit-free` | internal | `body:reservation_id`(终态守卫) | `serializable / single_aggregate(Wallet)` | `ErrUnknownRes`, `ErrResNotHeld` | `{reservation_id}` → `200 {state:"committed", free_forge_quota}` |
| POST | `/internal/wallet/release-free` | internal | `body:reservation_id`(终态守卫) | `serializable / single_aggregate(Wallet)` | `ErrUnknownRes`, `ErrResNotHeld` | `{reservation_id}` → `200 {state:"released", free_forge_quota_unchanged:true}` |

> **设计决策**:首免不复用付费 reserve(避免「免费额度也占 balance」语义混淆)——付费走 `reserve/commit/release`(动 balance/reserved),首免走 `reserve_free/commit_free/release_free`(动 `free_forge_quota`,不动余额)。Forge 侧先判 `free_forge_quota>0` 选路径(见 §6 mermaid 首免分支)。
> **替代方案(可选,标 TBD)**:不开独立端点,在 `reserve` 加 `kind` 参数复用 `reservations.kind` 列。本 L3 取「独立端点」为主方案(语义清晰、计费审计干净);最终在 codegen 前与 nailforge 服务对齐(§9)。

> **Wallet credit 永不开放外部直充**(防欺诈,L1 §3.3 / TECH_DESIGN §5);只被「充值 fulfilment 事件消费方」到达。`reserve/commit/release(-free)` 是 `internal`,因为只有 Forge 在用户等锻造结果时同步调它们。

### 2.4 ★ operator 运营面端点 (`/internal/ops/accounts/**`) — ✅已裁决 O9/O10(G-66 收口)

> operator 契约总表(8 读面 + 7 动作 + 本组新增 suspend/unsuspend/reset-credential)落 `api_spec §9`;本表只列 account-wallet 承接的三行。auth = `internal`(operator 经 internal 网 + `X-Internal-Token`;gateway **永不代理** `/internal/ops/*`,SECURITY_DESIGN S3/S4)。**动作 POST 必带 `{note}`**(运营留痕,O9;缺 note → 400 ValidationError),note 落结构化日志(§7.3 PII 规则不变)。

| Method | Path | Auth | Idempotency-Key | tx | Error codes | Req → Resp |
|---|---|---|---|---|---|---|
| POST | `/internal/ops/accounts/:id/suspend` | internal(operator) | n/a(状态机幂等:已 suspended → 200 no-op) | `serializable / single_aggregate(Account)` | `ErrNotFound`, `ValidationError`(缺 note) | `{note}` → `200 {status:"suspended"}`(响应形态以 api_spec §9 为准;域方法 `suspend()`,§1.1) |
| POST | `/internal/ops/accounts/:id/unsuspend` | internal(operator) | n/a(对称幂等:已 active → 200 no-op) | `serializable / single_aggregate(Account)` | `ErrNotFound`, `ValidationError`(缺 note) | `{note}` → `200 {status:"active"}`(响应形态以 api_spec §9 为准;域方法 `unsuspend()`,§1.1) |
| POST | `/internal/ops/accounts/:id/reset-credential` | internal(operator) | n/a(重复调用=签发新 token;旧未用 token 自然过期) | `serializable / single_aggregate(Account)` | `ErrNotFound`, `ValidationError`(缺 note) | `{note}` → `200 {one_time_token, expires_at}`(响应形态以 api_spec §9 为准;**30min TTL、单次消费**,站主人工发给用户,配套公开端点 `POST /v1/auth/password/reset`,§2.1)|

> ★ 本节是 suspended 态的**唯一触发面**(ADR-011 tuning param 收口,§1.1)+ 找回密码的 operator 兜底入口(O10)。suspended 生效面:INV-A3(authenticate 一律 403)即时生效;已签发 access 自然过期(15min,S1),需立即踢出时同时吊销该账号 refresh family(operator 手册见 api_spec §9)。

---

## 3. DB Schema (engineering · kernel) — `account_db` · up/down + 约束 + 索引

> 源:`migration_plan.md §1`(逐字对齐 §1.1-§1.8),工具 `golang-migrate`(版本化 SQL;GORM AutoMigrate 仅脚手架)。
> Money=`numeric(38,8)`(本服务无 Money);**Credits=`bigint`(fen)**;ids=`uuid`(uuid_v7,应用生成);status=`text` + `CHECK`。
> `created_at/updated_at = timestamptz default now()`。**database-per-service:account_db 内部用 FK,跨库一律 by-id**,无跨库 FK/join。
> **PR-BE-SPEC-02 地板:每张表 up+down 双向**(`migrations_with_down_pct=100`)。
> ★ §3.4/§3.6 含本 L3 对 `free_forge_quota` 的补建模(L2 migration_plan 未含,见 §9 GAP-FFQ)。

### 3.1 accounts
```sql
-- up
CREATE TABLE accounts (
  id          uuid PRIMARY KEY,
  status      text NOT NULL DEFAULT 'active' CHECK (status IN ('active','suspended')),
  created_at  timestamptz NOT NULL DEFAULT now(),
  updated_at  timestamptz NOT NULL DEFAULT now()
);
-- down
DROP TABLE accounts;
```

### 3.2 identities  (IdentityConflict 的 unique floor)
```sql
-- up
CREATE TABLE identities (
  id           uuid PRIMARY KEY,
  account_id   uuid NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,   -- 聚合内 FK
  provider     text NOT NULL CHECK (provider IN ('account','wallet','wechat')),
  provider_uid text NOT NULL,
  union_id     text,                                                       -- 微信 unionId(可空)
  linked_at    timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_identity_provider UNIQUE (provider, provider_uid)          -- ★ INV-A1 全局唯一(撑 409 IdentityConflict)
);
CREATE INDEX ix_identities_account ON identities (account_id);
-- down
DROP TABLE identities;
```

### 3.3 credentials  (at most one password / account)
```sql
-- up
CREATE TABLE credentials (
  id          uuid PRIMARY KEY,
  account_id  uuid NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
  kind        text NOT NULL DEFAULT 'password' CHECK (kind IN ('password')),
  hash        text NOT NULL,           -- argon2id(m=64MiB,t=3,p=2 ✅已裁决 见 SECURITY_DESIGN S6);★ NEVER plaintext
  created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ix_credentials_account ON credentials (account_id);
-- INV-A2 "at most one password credential per account":首发用 partial unique 兜底(migration_plan 未显式给,补)
CREATE UNIQUE INDEX uq_credential_password ON credentials (account_id) WHERE kind = 'password';
-- down
DROP INDEX uq_credential_password;
DROP TABLE credentials;
```
> 注:`uq_credential_password` 是本 L3 为显式落地 INV-A2 而补的 partial unique——✅已同步(6/10): migration_plan §1.3 已落该约束——见 §8 对齐注 ALN-1。

### 3.4 wallets  (★ + free_forge_quota,见 GAP-FFQ)
```sql
-- up
CREATE TABLE wallets (
  account_id       uuid PRIMARY KEY,        -- 逻辑 ref accounts.id(独立聚合,设计上无 FK)
  balance          bigint NOT NULL DEFAULT 0 CHECK (balance >= 0),                       -- INV-W1
  reserved         bigint NOT NULL DEFAULT 0 CHECK (reserved >= 0 AND reserved <= balance), -- INV-W2
  free_forge_quota integer NOT NULL DEFAULT 1 CHECK (free_forge_quota >= 0),             -- ★ 首锻免费,首发=1 (INV-W6)
  updated_at       timestamptz NOT NULL DEFAULT now()
);
-- down
DROP TABLE wallets;
```
> ★ `free_forge_quota` 列:✅已同步(6/10): **migration_plan §1.4 wallets 表已落此列**(`DEFAULT 1 CHECK (free_forge_quota >= 0)`);PRICING §0/§3/§7 锁定首锻免费且失败不消耗。回填见 §8 ALN-2 / 部署见 §7。
> 注意 `reserved <= balance` 这条 CHECK **只约束付费预留**;首免预留 `kind=free` 不进 `reserved`(走 `free_forge_quota`),故不破该约束。

### 3.5 credit_ledger  (★ 幂等硬地板 — ADR-008 / INV-W3)
```sql
-- up
CREATE TABLE credit_ledger (
  id          uuid PRIMARY KEY,
  account_id  uuid NOT NULL,
  delta       bigint NOT NULL,         -- + credit / - debit (fen)
  reason      text NOT NULL,           -- recharge | forge_commit | ...
  ref_no      text NOT NULL,
  created_at  timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_ledger_acct_ref UNIQUE (account_id, ref_no)   -- ★ dedup 地板;重复 => no-op 返回先前事实
);
CREATE INDEX ix_ledger_account_created ON credit_ledger (account_id, created_at DESC);  -- /me/wallet/ledger 分页
-- down
DROP TABLE credit_ledger;
```
> **首免 commit 不写 credit_ledger**(没有 fen 流动);若需审计首免,走 outbox 事件 `CreditsCommitted{kind=free}`,不污染信贷账本(保 ledger = 真金 fen 流水)。

### 3.6 reservations  (终态守卫在 domain;DB 记 state · ★ + kind)
```sql
-- up
CREATE TABLE reservations (
  id          uuid PRIMARY KEY,
  account_id  uuid NOT NULL,
  amount      bigint NOT NULL CHECK (amount >= 0),   -- 付费 >0;免费可 0(见注)
  ref_no      text NOT NULL,
  kind        text NOT NULL DEFAULT 'paid' CHECK (kind IN ('paid','free')),  -- ★ 首免分支,见 GAP-FFQ
  state       text NOT NULL DEFAULT 'held' CHECK (state IN ('held','committed','released')),  -- INV-W4
  expires_at  timestamptz NOT NULL,
  created_at  timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_reservation_acct_ref UNIQUE (account_id, ref_no)   -- 幂等 Reserve
);
CREATE INDEX ix_reservations_sweep ON reservations (state, expires_at) WHERE state = 'held';  -- ★ TTL sweep 扫描
-- down
DROP TABLE reservations;
```
> ★ migration_plan §1.6 的 `amount CHECK (amount > 0)` 与 `kind` 列:本 L3 把 CHECK 放宽到 `>= 0`(首免预留 amount=0,因为不占余额),并加 `kind` 列区分 paid/free(原 §1.6 无 kind 列)——见 §8 ALN-2。
> **late-commit-after-release 守卫不靠 DB,靠 domain `state≠held → ErrResNotHeld`**;DB 的 `state` 列是真相记录,sweep 的 partial index `WHERE state='held'` 让扫描只碰活跃 hold。

### 3.7 nonces  (单次防重放;亦可改 Redis 原生 TTL)
```sql
-- up
CREATE TABLE nonces (
  address     text NOT NULL,
  nonce       text NOT NULL,
  issued_at   timestamptz NOT NULL DEFAULT now(),
  consumed_at timestamptz,             -- 非空 = 已烧毁
  expires_at  timestamptz NOT NULL,
  CONSTRAINT pk_nonce PRIMARY KEY (address, nonce)   -- 单次:consumeOnce set consumed_at,再用即拒
);
CREATE INDEX ix_nonces_expiry ON nonces (expires_at);
-- down
DROP TABLE nonces;
```
> `ConsumeOnce`:`UPDATE nonces SET consumed_at=now() WHERE address=$1 AND nonce=$2 AND consumed_at IS NULL AND expires_at>now()`;影响 0 行 ⇒ `ErrNonceReplayed`(用过或过期)。可替换为 Redis `SET NX EX`,语义等价。

### 3.8 outbox  (account_db;每服务库同模板)
```sql
-- up
CREATE TABLE outbox (
  id            uuid PRIMARY KEY,
  aggregate_id  uuid NOT NULL,
  event_type    text NOT NULL,
  payload       jsonb NOT NULL,
  occurred_at   timestamptz NOT NULL DEFAULT now(),
  sent_at       timestamptz
);
CREATE INDEX ix_outbox_unsent ON outbox (occurred_at) WHERE sent_at IS NULL;  -- relay 扫未发
-- down
DROP TABLE outbox;
```
> save(root+children)与 INSERT outbox 在同一 tx;独立 relay 扫 `sent_at IS NULL` 投 NATS JetStream,投后标 `sent_at`。

### 3.9 约束 / 索引 / 幂等汇总 (account_db)

| 约束 | 表 | 保证 | 源 |
|---|---|---|---|
| `uq_identity_provider UNIQUE(provider, provider_uid)` | identities | INV-A1 全局唯一身份 → 409 IdentityConflict | migration_plan §1.2 |
| `uq_credential_password UNIQUE(account_id) WHERE kind='password'` | credentials | INV-A2 一账号至多一密码凭据 | ★ 本 L3 补(ALN-1) |
| `uq_ledger_acct_ref UNIQUE(account_id, ref_no)` | credit_ledger | INV-W3 充值/credit dedup,重复=no-op 返回先前事实 | migration_plan §1.5、ADR-008 |
| `uq_reservation_acct_ref UNIQUE(account_id, ref_no)` | reservations | 幂等 Reserve | migration_plan §1.6 |
| `ix_reservations_sweep (state,expires_at) WHERE state='held'` | reservations | TTL sweep 高效扫活跃 hold | migration_plan §1.6 |
| `pk_nonce PK(address, nonce)` + `consumed_at` | nonces | 单次防重放 | migration_plan §1.7、ADR-011 |
| `CHECK reserved <= balance` | wallets | INV-W2 | migration_plan §1.4 |
| `CHECK free_forge_quota >= 0` + `DEFAULT 1` | wallets | INV-W6 首免额度 | ★ 本 L3 补(GAP-FFQ) |
| `CHECK kind IN ('paid','free')` | reservations | 首免分支区分 | ★ 本 L3 补(GAP-FFQ) |
| `uq_refresh_hash UNIQUE(token_hash)` + `ix_refresh_family WHERE revoked_at IS NULL` | refresh_tokens | refresh 明文永不落库(库存 sha256 hash);轮换链/重用检测按 family 整族吊销 | ★ SECURITY_DESIGN S2(G-14,§3.10) |

> **跨服务 FK 规则**:`account_id / ref_no(=order 支付单号或 job_id)` 是普通 id 列,跨库经 NATS 事件对账。FK **只在聚合内**(`identities→accounts`、`credentials→accounts`)。`wallets / credit_ledger / reservations` 与 `accounts` **设计上不连 FK**(Wallet 是独立聚合,by-id 引用)。

### 3.10 refresh_tokens  (★ 账本式轮换 refresh — ✅已裁决 见 SECURITY_DESIGN S2;B3 收口新增,编号后置以保 §3.1-§3.9 不动)
```sql
-- up
CREATE TABLE refresh_tokens (
  id           uuid PRIMARY KEY,                 -- uuid_v7
  account_id   uuid NOT NULL,
  family_id    uuid NOT NULL,                    -- 登录时生成；轮换链共享，重用检测按 family 整族吊销
  token_hash   text NOT NULL,                    -- sha256(token)；明文永不落库
  issued_at    timestamptz NOT NULL DEFAULT now(),
  expires_at   timestamptz NOT NULL,             -- 默认 30d (env REFRESH_TTL)
  rotated_to   uuid,                             -- 轮换后指向新 token id（非 NULL 即已消耗）
  revoked_at   timestamptz,                      -- logout / 重用检测 / operator 吊销
  CONSTRAINT uq_refresh_hash UNIQUE (token_hash)
);
CREATE INDEX ix_refresh_account ON refresh_tokens (account_id, expires_at);
CREATE INDEX ix_refresh_family  ON refresh_tokens (family_id) WHERE revoked_at IS NULL;
-- down
DROP TABLE refresh_tokens;
```
> DDL 逐字取自 SECURITY_DESIGN S2;`account_id` 是普通 id 列**不连 FK**(同上方跨服务 FK 规则口径,refresh 账本独立于 Account 聚合)。签发/轮换/重用检测/logout 语义见 §2.1 issueTokens 块;migration_plan §1 按 SECURITY_DESIGN S9 同步加表。greenfield expand 步,`data_loss_risk=none`。

### 3.11 one_time_tokens  (★ password reset 单次令牌 — ✅已落 migration_plan §1.11,O10/G-66 收口;up/down 同形镜像)
```sql
-- up
CREATE TABLE one_time_tokens (
  id          uuid PRIMARY KEY,
  account_id  uuid NOT NULL,
  token_hash  text NOT NULL UNIQUE,
  purpose     text NOT NULL CHECK (purpose IN ('password_reset')),
  issued_at   timestamptz NOT NULL DEFAULT now(),
  expires_at  timestamptz NOT NULL,
  consumed_at timestamptz
);
CREATE INDEX ix_ott_expiry ON one_time_tokens (expires_at);
-- down
DROP TABLE one_time_tokens;
```
> **30min TTL、单次消费**(consumed_at 非空即已用)、**operator 签发**(§2.4 `reset-credential` → §2.1 `POST /v1/auth/password/reset`;api_spec §9.2)。token 明文不落库,存 sha256 hash(单次+TTL 语义同 §3.7 nonces);清理随 refresh_tokens 例行 job(§7.1)。`account_id` 普通 id 列**不连 FK**(同 §3.9 跨服务 FK 规则口径)。greenfield expand 步,`data_loss_risk=none`。

---

## 4. 事件契约 in/out (engineering · integration) — outbox + NATS JetStream

> ADR-004:过去时不可变事实 + 完整 `EventMetadata{event_id, occurred_at, causation_id, correlation_id, version}`;
> outbox 模式解 state-based 栈的 dual-write;**至少一次投递**,消费方幂等。本服务发的事件由 §3.8 outbox relay 投出。

### 4.1 OUT — 本服务发布的事件 (account_db.outbox → NATS)

| 事件 | 触发 | 关键载荷 | 消费方 |
|---|---|---|---|
| `AccountRegistered` | `register()` | `{accountId, provider}` | (审计;首发无强消费) |
| `IdentityLinked` | `linkIdentity()` 成功 | `{accountId, provider, providerUid}` | (审计) |
| `AccountSuspended` ★ | `suspend()`(operator 动作,§2.4) | `{accountId}` | (审计;事件名在 ADR-011 glossary,✅已裁决 O9/O10) |
| `AccountUnsuspended` ★ | `unsuspend()`(operator 动作,§2.4) | `{accountId}` | (审计;对称回边,本波补,✅已裁决 O9/O10) |
| `WalletCredited` | `Credit()` | `{accountId, amount, refNo}` | (审计 / 看板) |
| `CreditsReserved` | `Reserve()` / `ReserveFree()` | `{accountId, reservationId, amount, refNo, kind?}` | nailforge(关联 job) |
| `CreditsCommitted` | `Commit()` / `CommitFree()` | `{accountId, reservationId, kind?}` | nailforge / 毛利核算 |
| `CreditsReleased{cause}` | `Release()` / `ReleaseFree()` / **TTL sweep** | `{accountId, reservationId, cause, kind?}` | **nailforge**(消费 `cause=ttl_sweep` → `ForgeJob forging→failed(reason=ttl_release)`,杀死 dead state,delta_v3 §8) |

> `cause ∈ {forge_fail, ttl_sweep}`;`kind ∈ {paid, free}`(★ free 来自 GAP-FFQ)。`CreditsReleased{cause=ttl_sweep}` 是 GAP-T 的关键边:Forge 据它把卡在 `forging` 的 job 失败化,**幂等 by reservationId**;与 INV-W5 终态守卫复合——sweep 释放后,慢锻造回来的 late `Commit` 被 `ErrResNotHeld` 拒绝。

### 4.2 IN — 本服务消费的事件 / 同步入口

| 来源 | 入口 | 行为 | 幂等键 |
|---|---|---|---|
| commerce `OrderFulfilled{account_id, kind, ref: order_no, amount_rmb?, asset_ref?}`(kind∈{credits, file},**D7 锁定形态,不含 `credits` 字段**;本服务只处理 `kind=credits`,其它 kind Ack no-op) | → durable `account-order_fulfilled`(subject `commerce.evt.order_fulfilled`,WB_COMMERCE 流,event_wire_spec §1/§2.2)→ 内部消费方调 `POST /internal/wallet/credit` | account 按 `credits=floor(amount_rmb×100/d)` 计算后 `Credit(ref_no=order_no)` 入账(折扣档 `d` 见 PRICING §1) | `(account_id, ref_no)` ledger UNIQUE |
| nailforge(同步 REST,唯一同步钱包路径) | `POST /v1/wallet/{reserve,commit,release}` 及 `{reserve,commit,release}-free` | 两阶段预留/提交/释放 + 首免 | reservation `(account_id, ref_no)` / `reservation_id` + 终态守卫 |
| cron/内部 sweeper | TTL sweep(扫 `reservations WHERE state='held' AND expires_at<now()`) | 逐条 `Release`,发 `CreditsReleased{cause=ttl_sweep}` | `reservation_id` 终态守卫(已终态则 no-op) |

> **充值折扣换算的归属(对齐注 ALN-3 · ✅已裁决)**:`credits = floor(amount_rmb×100/d)`(d 由单次充值额定:`N<600→1.0 / 600≤N<1000→0.8 / N≥1000→0.65`,PRICING §1 折扣档)。归算在 **account 消费侧**,commerce 只传 `amount_rmb`(`OrderFulfilled` 不含 `credits` 字段)——2026-06-10 F-06/F-11 收口,权威=MICROSERVICE_BACKEND_SCOPE §3.2/§3.3 + api_spec §2 + event_wire_spec §1。`floor` 取整在内部 fen 完成(损失 <¥0.01,忽略,PRICING §7)。换算流程在 §6 mermaid ① 画出(本服务本地算 credits 后幂等 `Credit`)。

---

## 5. ACL / 外部系统 (engineering · external boundary)

> 所有外部系统都在 **ACL 端口** 后;`account/domain` **不 import** 任何外部 SDK(hexagonal;design_doc §1、ADR-011)。
> import-boundary 由 CI lint 强制(残留风险:目前 design-level,见 §9)。

### 5.1 钱包签名校验 (wallet signature login/link)

- **端口**:`NonceStore`(domain) — `Issue(address) → Nonce` / `ConsumeOnce(address, nonce) → error`。adapter:`account/infra` 的 `RedisNonceAdapter` 或 `DbNonceAdapter`(§3.7 nonces 表)。
- **流程(防重放)**:`challenge` 发 nonce(单次、短 TTL)→ 用户用私钥签 nonce → `verify`:先 `ConsumeOnce`(烧毁;用过/过期 → `NonceReplay`/`NonceExpired`),再 `recover signer from signature`,校验 `signer == address`(INV:signer equals address)。captured signature 无法重放——nonce 首用即烧。
- **签名恢复**:EVM/TRON 走 secp256k1 ecrecover(SIWE 风格,do_not_cite);具体 chain 与曲线在 adapter 里实现,domain 只见 `{address, chain, nonce, signature}` 与「signer 是否等于 address」的布尔。
- nonce TTL = **5min**,单次消费(既有 ConsumeOnce 语义不变)✅已裁决 见 SECURITY_DESIGN S6。**TBD**:chain 集合(EVM/TRON)——runtime 配置(delta_v3 minor)。

### 5.2 微信 OAuth (WeChat login)

- **端口**:`WeChatProvider`(domain) — `Exchange(code) → WeChatIdentity{openid, unionId}`。adapter:`account/infra` 的 `WeChatOAuthAdapter`(微信 SDK **只在这里**)。
- **ACL 翻译**:WeChat `{openid, unionId}` → `Identity{provider=wechat, providerUid=openid, unionId}`;WeChat 错误 → 域 `AuthProviderError`(→ `ProviderUnavailable`)。
- **登录归属**:`Exchange(code)` **在 tx 外**(per_external_call);拿到 identity 后,已绑账号 → 返回现有;首次 → `Account.register(wechat identity)` 发 `AccountRegistered`,在 `serializable / single_aggregate(Account)` tx 内。
- **TBD**:openid(per-app)vs unionId(跨 app)的账号解析策略 —— 建模为 Identity 字段,不固定规则,runtime 配置(ADR-011 / delta_v3 minor)。
- **★ P1 deferred**(✅已裁决 见 SECURITY_DESIGN S8/G-67):微信 OAuth **砍出 v0.2**(个人主体拿不到微信开放平台网站应用资质);本节端口/ACL 设计保留供 P1 启用,`identities.provider` CHECK 保留 'wechat' 枚举值(建表不收窄,P1 启用零迁移)。

### 5.3 上游信任 (Gateway)

- Gateway 校验 JWT,注入 `X-Account-Id`,下游 **信任** 该 header(api_spec §0)。`jwt+owner` 端点(如 `/v1/wallet/balance`)校验 `resource.account_id == X-Account-Id`。职责切分:本服务**签发** JWT(EdDSA/Ed25519,私钥 env `ACCOUNT_JWT_PRIVATE_KEY` 仅本服务持有,见 §2.1 issueTokens 块),Gateway 只**验签**(公钥 `GATEWAY_JWT_PUBLIC_KEYS`);旧「本服务不自己颁/校 JWT」表述作废 ✅已裁决 见 SECURITY_DESIGN S1。

---

## 6. 业务计算逻辑 (kernel/engineering · 内联 mermaid)

> 逻辑图后续由 `technical_diagram_forge` 出本服务专图;此处内联两张「计算逻辑」mermaid 作为权威源。
> 标签内 **不用 U+00B7 中点、不用分号**(沿 raw_source/state_reservation.mmd 约定)。

### 6.1 ① 充值 → credits(折扣换算 `floor(N×100/d)`)

> 注:支付轨/收款/对账在 **payment 服务**(本服务 OUT)。本图聚焦「结算成功后 → credits 入钱包」这一段,折扣公式是本服务关心的计算核心;入账由 `Wallet.Credit` 幂等落地。源:PRICING §1/§2。

```mermaid
flowchart TD
  A["PaymentSettled -> OrderFulfilled kind=credits, amount_rmb=N, ref=order_no"] --> D{"折扣档 by N"}
  D -->|"N < 600"| d0["d = 1.0 原价"]
  D -->|"600 <= N < 1000"| d1["d = 0.8 八折"]
  D -->|"N >= 1000"| d2["d = 0.65 六五折"]
  d0 --> E["credits = floor(N x 100 / d) fen-credit"]
  d1 --> E
  d2 --> E
  E --> F{"credit_ledger 已有 account_id, ref_no ?"}
  F -->|"是 重复投递"| NOP["no-op 返回先前 WalletCredited 事实 幂等"]
  F -->|"否"| G["Wallet.Credit amount=credits, ref_no -> credit_ledger +credits"]
  G --> H["balance += credits 发 WalletCredited"]
  NOP --> END["完成 余额可用"]
  H --> END
```

> 等效:N=100,d=1.0 → 10000 fen(20 次);N=600,d=0.8 → 75000 fen(150 次);N=1000,d=0.65 → 153846 fen(307 次)。「打折 = 同样钱拿更多 credit」。除不尽时 fen 记账 floor,损失 <¥0.01 忽略(PRICING §7)。

### 6.2 ② reserve / commit / release + 首免分支

> 源:state_reservation.mmd + PRICING §3 + ADR-008(终态守卫)。**首免与付费两条路径分离**:首免动 `free_forge_quota`(不占余额),付费动 `balance/reserved`。失败一律 release(本就不扣,非退款)。

```mermaid
flowchart TD
  A["nailforge 提交锻造 job_id, account_id"] --> T{"单次 token 预算闸 在 nailforge 侧"}
  T -->|"超上限"| REJ["拒绝 提示降规模 成本闸 本服务不参与"]
  T -->|"OK"| Q{"free_forge_quota > 0 ?"}

  Q -->|"是 首锻免费"| FR["ReserveFree ref_no=job_id -> reservation kind=free state=held 不占 balance"]
  Q -->|"否 付费"| RS["Reserve 500 fen ref_no=job_id"]
  RS --> RB{"available = balance - reserved >= 500 ?"}
  RB -->|"否"| INS["ErrInsufficient 402 提示充值 job rejected"]
  RB -->|"是"| HELD["reservation kind=paid state=held reserved += 500"]

  FR --> RUN["执行 DeepSeek 锻造流水线"]
  HELD --> RUN
  RUN --> S{"锻造成功 ?"}

  S -->|"成功 免费路径"| CF["CommitFree -> free_forge_quota -= 1 不扣 credits 发 CreditsCommitted kind=free"]
  S -->|"成功 付费路径"| CC["Commit -> balance -= 500 reserved -= 500 写 ledger ref_no=job_id 发 CreditsCommitted"]
  S -->|"失败 或 异常"| RL{"哪条路径 ?"}
  RL -->|"免费"| RLF["ReleaseFree -> free_forge_quota 不变 下次仍免 发 CreditsReleased cause=forge_fail kind=free"]
  RL -->|"付费"| RLP["Release -> reserved -= 500 balance 不变 发 CreditsReleased cause=forge_fail"]

  SWEEP["TTL sweep now > expires_at"] --> TS["auto Release held -> released 发 CreditsReleased cause=ttl_sweep"]
  TS --> LATE{"慢锻造回来后 late Commit ?"}
  LATE -->|"reservation 已 released"| GUARD["ErrResNotHeld 拒绝 绝不静默重扣 late-commit-after-release 守卫"]

  CF --> DONE["落 forge_db.skills owner=account_id 交付"]
  CC --> DONE
  RLF --> ENDF["失败 不计费 不消耗首免"]
  RLP --> ENDF
  GUARD --> ENDF
```

> 关键:held 是唯一非终态;committed/released 终态;Commit/Release by reservationId 幂等。**首免失败 `release_free` 不减 `free_forge_quota`**(PRICING §7「首锻失败 → 免费额度不消耗」)。`ErrResNotHeld` 守卫保证 sweep 与慢 commit 竞态时不重扣(INV-W5)。

### 6.3 ③ 登录防爆破与凭据参数 (✅已裁决 见 SECURITY_DESIGN S6,G-18)

> 登录族端点(§2.1)的安全业务规则;数值为闭集,逐字取自 SECURITY_DESIGN S6,改动走 SECURITY_DESIGN S10(站主可改项 3)。

| 项 | 裁决(SECURITY_DESIGN S6) |
|---|---|
| 密码哈希 | **argon2id**,m=64MiB, t=3, p=2(库: alexedwards/argon2id);**淘汰 bcrypt 选项**(§1.1/§3.3 旧 argon2/bcrypt 二选一表述作废) |
| 密码策略 | 最小 10 字符,无复杂度规则(NIST 风格),最长 256 |
| 登录限流 | gateway 层 5 req/min/IP(登录族端点);**account 层每 identifier 连续失败 5 次 → 锁 15min**(`login_lockouts` 内存表+TTL 即可,不落库)→ 423 仍返回 AuthFailed 文案(**不泄露锁定状态**) |
| nonce TTL | 5min,单次消费(既有 ConsumeOnce,§3.7/§5.1) |
| refresh TTL | 30d(SECURITY_DESIGN S2,§3.10) |
| env(SECURITY_DESIGN S7) | `ARGON2_MEMORY=65536,ARGON2_TIME=3,ARGON2_THREADS=2` · `LOGIN_LOCKOUT_THRESHOLD=5,LOGIN_LOCKOUT_MINUTES=15` |

---

## 7. 运行时:实现路径 + 部署 + 可观测 + 测试 (runtime · kernel/product/appearance)

> a7/a8 + FM-DD-02 折入(runtime.appearance = 可观测/告警面在此一并给)。源:backend_eng_spec §5/§6、migration_plan §8、L1 §3/§4。

### 7.1 实现路径 (runtime · kernel)

- **分层(hexagonal_ports_adapters)**:`account/domain`(零框架,Account+Wallet 聚合 + VO + 端口)← `account/app`(handlers/saga/consumers)← `account/infra`(GORM + NATS relay + RedisNonceAdapter + WeChatOAuthAdapter)+ `account/interface`(Gin)。**domain 不 import gorm/gin/微信SDK/Redis**。
- **二进制 / 库**:`platform/cmd/account/main.go`(:8081),`account_db`(Postgres,database-per-service)。monorepo 单 go.mod 多二进制(L1 §4)。
- **持久化**:`WalletRepository.Save` 在一个 tx 内 upsert wallet 行 + reservation 行 + append ledger 行 + INSERT outbox(`PullEvents()`),commit 后由 relay 投 NATS;`AccountRepository.Save` 同模式(root + Identity + Credential children + outbox)。**一聚合一事务**。
- **唯一同步外呼**:Forge→Wallet 的 reserve/commit/release(-free)走 REST,在 Forge 侧 **本地 tx 外** 调;本服务这边每个调用本身是一个 `serializable / single_aggregate(Wallet)` tx。
- **TTL sweeper**:cron / 内部 ticker 扫 `ix_reservations_sweep`,逐条 `Release`,幂等(终态 no-op)。另:`refresh_tokens` 例行清理 job 删 `expires_at < now()-7d` 行(SECURITY_DESIGN S2,§3.10)。
- **ledger_invariant_audit job**(✅关 G-20 对内审计半边):account 服务内 job,**daily 02:00**,逐账户断言 `wallets.balance == (SELECT COALESCE(SUM(delta),0) FROM credit_ledger WHERE account_id=w.account_id) AND wallets.reserved == (SELECT COALESCE(SUM(amount),0) FROM reservations WHERE account_id=w.account_id AND state='held')`;任一账户违反 → 发 `ledger_invariant_violation` page 告警(§7.3)。周期登记 ops_and_deploy §5.4。
- **stub 替换硬要求(ADR-008)**:design_doc §7 的 `seenRef()/findByRef()` 是空 stub(`return false/nil`),**实现时必须换成对 `credit_ledger` + 活跃 reservation 的真索引查表**;late-commit-after-release 测试是验收闸(§7.4)。

### 7.2 部署 + 回滚 (runtime · product)

- **编排**:docker-compose 起步(`Dockerfile ARG SERVICE=account`),结构 k8s-ready;无状态、12-factor、独立镜像独立库(L1 §3/§4)。
- **迁移**:`golang-migrate`,expand → migrate_data → contract → verify(migration_plan §8)。`rollback_command = migrate -path migrations/account -database $DSN down 1`;`rollback_window=15min`;`rollback_dry_run_required=true`。
- **★ 信贷账本冷备份(MEMORY 硬规则)**:任何触及 `credit_ledger` / `wallets`(credits 记账)的 **破坏性 contract step**(drop 有数据的列等)**必须先冷 `pg_dump account_db` 到 `backups/account_db_<ts>.dump`(留 30 天)**,绝不在线单改。GAP-FFQ 的 `free_forge_quota` / `reservations.kind` 是 **expand(加可空/带默认列)**,向后兼容、`data_loss_risk=none`;只有未来 drop 这些列才触发冷备份纪律。
- **canary**:money 面 → `canary_required`,steps `[1,5,25,50,100]`,step 10m,auto_rollback `error_rate>1% 或 p99>800ms`,手动 promote;TTR ≤15min;月度演练。

### 7.3 可观测 (runtime · appearance · O11y)

> ✅observability_spec：指标/日志/告警唯一权威 = `eng_spec/observability_spec.md` §1.2（account 表）/§2/§4；本节为速览，旧名已按彼文 §1.8 修正。

- **日志**:Go `slog` JSON → stdout;必含 `timestamp, level, trace_id, span_id, service, endpoint, account_id_hash, latency_ms, status_code`(9 字段基线=observability_spec §2.1;account_id **hash**,绝不裸)。PII redaction:`password, credential_hash, jwt/refresh, wallet_signature, nonce, one_time_token`(全清单=observability_spec §2.3)。
- **指标**:每端点 `http_requests_total` + `http_request_duration_seconds`(`endpoints_with_metric_pct=100`)。业务指标:`wallet_reservations_total{kind,result}`(✅旧 `wallet_reserve_total` 作废)、`wallet_commits_total{kind,result}`(✅吸收旧 `free_forge_commit_total`=kind=free)、`wallet_releases_total{kind,cause}`(✅吸收旧 `ttl_sweep_released_total`=cause=ttl_sweep)、`wallet_credit_total`、`late_commit_rejected_total`(唯一发射点=本服务,observability_spec §1.9)、`idempotent_replay_total{endpoint}`、`refresh_reuse_total`(refresh 重用检测=被盗信号,SECURITY_DESIGN S2)、★`auth_login_failures_total{reason}`/`auth_lockouts_total`/`auth_registrations_total{provider}`/`ledger_invariant_violations`(gauge,daily audit job 数据面)(observability_spec §1.2 新增)。
- **trace**:w3c_traceparent;span 含 `db_call`、`external_api`(WeChat / Redis nonce)、`nats_publish` / `nats_consume`。
- **关键告警**:`late_commit_rejected`(`increase(late_commit_rejected_total[10m])>0` → ticket;非 0 即异常,说明 sweep/commit 竞态在发生,核对是否符合预期)、`http_5xx_rate`(page)、`outbox_lag`(`outbox_unsent_rows>100` → ticket)、`refresh_reuse`(`increase(refresh_reuse_total[10m])>0` → ticket;触发即整 family 已吊销,核对是否被盗,SECURITY_DESIGN S2)、`ledger_invariant_violation`(daily ledger_invariant_audit job 断言失败 → **page**;账本不变量被破坏=最高优先级,§7.1;✅关 G-20)。

### 7.4 测试 (runtime · appearance · 必覆盖三个关键场景)

| # | 场景 | 步骤 | 断言 |
|---|---|---|---|
| **T1 ★ late-commit-after-release** | sweep 释放后慢 commit 被守卫拒 | `Reserve(ref=job)` → TTL `Release`(或 sweep)→ 迟到 `Commit(reservation_id)` | 返回 `ErrResNotHeld`;wallet **未扣**(balance 不变);`late_commit_rejected_total += 1`;`ForgeJob → failed(ttl_release)` |
| **T2 ★ 首免失败复原** | 首免锻造失败不消耗额度 | wallet `free_forge_quota=1` → `ReserveFree(ref=job)` → 锻造失败 → `ReleaseFree` | `free_forge_quota` 仍 = 1(下次仍免);balance 不变;reservation `released`;无 ledger 写 |
| **T3 ★ 幂等双投递** | 同 ref_no 充值事件投两次只入账一次 | `OrderFulfilled(kind=credits, ref=X)` 投递两次(NATS at-least-once)→ 各按 `floor(amount_rmb×100/d)` 算 credits 触发 `Credit(amount, X)` | 钱包 **只 +一次**(`uq_ledger_acct_ref` 地板 + ledger dedup);第二次 no-op 返回先前 `WalletCredited`;`idempotent_replay_total += 1` |
| T4 幂等 Reserve | 同 ref_no reserve 两次返回同一 reservation | `Reserve(ref=job)` ×2 | 返回同一 `reservation_id`;只 hold 一次 |
| T5 nonce 防重放 | 用过/过期 nonce 拒绝 | `challenge` → `verify` ×2(第二次同 nonce)| 第二次 `NonceReplay`(401);captured signature 不可重放 |
| T6 IdentityConflict | 绑他人已占身份 → 409 | accountA 已绑 wallet W;accountB `linkIdentity(W)` | `409 IdentityConflict`;无静默合并;同账号重绑 → 幂等 200 |
| T7 commit-free 成功 | 首免成功扣额度 | `free_forge_quota=1` → `ReserveFree` → `CommitFree` | `free_forge_quota=0`;balance 不变;不写 ledger;发 `CreditsCommitted{kind=free}` |
| T8 余额不足 | reserve 超 available | `available < amount` 时 `Reserve(amount)` | `ErrInsufficient`(402);reserved 不变 |
| T9 迁移 down 可逆 | up→down 回到原 schema | CI 对 account 每张表 up 后 down | schema 回原态,代表行集 round-trip(PR-BE-SPEC-02) |

> 契约测试:每端点 ≥1,`fail_on_drift=true`,golden 对 §1 derived DTO/event 名(backend_eng_spec §6.1)。

---

## 8. L1 / v0.2 / pricing 对齐 (traceability)

> PR-DD-02:每段设计可追溯到 L1/业务源。本节列对齐 + 补建模注(ALN-*)。

### 8.1 对齐核对

| 约束(源) | 本 L3 落点 | 状态 |
|---|---|---|
| 单用户、无多租户/团队/RBAC(L1 §0 OUT) | 无 tenant/role 列;`X-Account-Id` 即客户 | ✅ traced |
| 6 服务首发,`account+wallet(充值折扣+首免)`(L1 §0 v0.2) | 一二进制两 BC,§0 IN/OUT | ✅ traced |
| 身份 3 provider,一账号绑多身份(L1 §5、ADR-011) | §1.1 Account + §2.1 端点 + §5 ACL | ✅ traced |
| credit=¥0.01(fen),标准锻造=500c,首免(PRICING §0/§1) | §1.2/§1.3 fen 记账,§6 mermaid | ✅ traced |
| 充值折扣 `<600 原价/600≤N<1000 八折/N≥1000 六五折`,`floor(N×100/d)`(PRICING §0/§2) | §4.2 消费侧归算 + §6 mermaid ①(account 按 `amount_rmb` 本地算 credits,ALN-3) | ✅ traced(归算已裁决,见 ALN-3) |
| reserve/commit/release + 失败 release 复原(PRICING §3、ADR-002) | §1.2 方法 + §6 mermaid ② | ✅ traced |
| `credit_ledger UNIQUE(account_id,ref_no)`、ErrResNotHeld、TTL sweep、outbox(不变量) | §0.3 + §1.2 INV + §3.5/§3.6/§3.8 | ✅ traced(不改名) |
| 首锻免费 `free_forge_quota`,失败不消耗(PRICING §0/§3/§7) | §1.2★ + §2.3 + §3.4/§3.6 + §6 mermaid ② + T2/T7 | ⚠ **partial:L2 未落,本 L3 补建模**(ALN-2 / GAP-FFQ) |
| 认证安全 B3 收口:JWT EdDSA 签发在本服务 / refresh 轮换账本 / logout / wechat P1 / argon2id 防爆破(SECURITY_DESIGN S1/S2/S6/S8,G-13/14/18/67) | §0.1/§0.2 + §2.1(issueTokens 块+logout 行)+ §3.10 + §5.1-§5.3 + §6.3 | ✅ traced(✅已裁决 2026-06-10) |

### 8.2 补建模注 (ALN-*) — 本 L3 相对 L2 的增量(诚实标)

- **ALN-1**(credentials.INV-A2):design_doc §5 声明「at most one Credential of kind=password」,但 migration_plan §1.3 建表未加约束。本 L3 补 `uq_credential_password UNIQUE(account_id) WHERE kind='password'`(§3.3),落地该不变量。**纯收紧,向后兼容**。
- **ALN-2**(首免 schema):migration_plan §1.4 `wallets` 无 `free_forge_quota` 列、§1.6 `reservations` 无 `kind` 列且 `amount CHECK(>0)`。本 L3 按「L1+业务为准」补 `wallets.free_forge_quota int DEFAULT 1 CHECK(≥0)`、`reservations.kind`、放宽 `amount CHECK(≥0)`(§3.4/§3.6)。回填:存量钱包(若有)`free_forge_quota` 默认 1;greenfield 直接建。expand 步,`data_loss_risk=none`。
- **ALN-3**(折扣归算位置 · ✅已裁决):`floor(N×100/d)` 公式权威在 PRICING §2 + 本文 §6 mermaid ①。「N→d→credits」的归算落在 **本服务(account)消费侧**,commerce 只传 `amount_rmb`(`OrderFulfilled` **不含 `credits` 字段**)——2026-06-10 F-06/F-11 收口,权威=MICROSERVICE_BACKEND_SCOPE §3.2/§3.3 + api_spec §2 + event_wire_spec §1。本服务按 `credits=floor(amount_rmb×100/d)` 本地算后幂等 `Credit`(§4.2);折扣逻辑全站单源在此,commerce/payment 不重复实现。旧「接收已算好的 `credits`」两可方案作废(§9 GAP-DISCOUNT-LOC 同步收口)。

---

## 9. 开口 / TBD (honest residuals · 不阻塞但需跟踪)

| ID | 开口 | 影响 | 处置 |
|---|---|---|---|
| **GAP-FFQ** | 首锻免费(`free_forge_quota` / `reserve_free|commit_free|release_free`)在 **PRICING(业务源)已锁**,但 **L2 DDD design_doc + migration_plan + api_spec 均未落**。本 L3 已按 L1+业务补全建模(§1.2/§2.3/§3.4/§3.6/§6/§7.4) | 中:codegen 直接依赖本 L3 的补建模;若不回写 L2,L2↔L3 出现源漂移 | **回写 L2**:把 GAP-FFQ 作为 `design_doc_delta_v4` + `migration_plan` 增量补回 DDD 层(下一步 codegen 前);或在 L1→L2 一致性审查(任务 #33)中收口 |
| **GAP-DISCOUNT-LOC**(✅已裁决) | 原开口「`floor(N×100/d)` 折扣换算的归算服务(commerce vs payment)未定」——已裁决:归算在 **account 消费侧**,commerce 只传 `amount_rmb`(`OrderFulfilled` 不含 `credits` 字段) | 无(已收口):本服务 §4.2/§6.1 即落点,跨服务契约以 event_wire_spec §1/§5.2(E8 D7 锁定形态)为准 | ✅已裁决(2026-06-10 F-06/F-11 收口):权威=MICROSERVICE_BACKEND_SCOPE §3.2/§3.3 + api_spec §2 + event_wire_spec §1;见 §8.2 ALN-3 |
| GAP-FREE-ENDPOINT | 首免是开独立端点(主方案)还是复用 `reserve` 加 `kind` 参数(备选) | 低:两者语义等价,影响 API 形状 | 与 nailforge 服务对齐(§2.3) |
| GAP-LINT | 「domain 不 import 外部 SDK」目前 design-level | 中:无 import-boundary lint 则 ACL 纯净度靠人盯 | code 加 import-boundary lint(CI) |
| GAP-TUNING | ~~nonce TTL~~(✅已裁决=5min 单次消费,SECURITY_DESIGN S6,§5.1/§6.3)、~~reservation TTL~~(✅已裁决 SYSTEM_DESIGN ④C19: `RESERVATION_TTL`=15m,不上续约,接受偶发 ttl_release;config_reference §6)、首发 `free_forge_quota=1` 是否可配 | 低 | runtime config,非固定常量(nonce/reservation TTL 已收口,余一项保留) |
| GAP-CREDIT-EXPIRE | credit 是否过期(PRICING §8 #7 尾「待定」) | 低:首发不做过期 | 递延;若做需加 sweep + 事件 |
| GAP-WECHAT-RESOLVE | openid(per-app)vs unionId(跨 app)账号解析策略 | 低:建模为 Identity 字段;且微信 OAuth 已标 P1 deferred(✅已裁决 见 SECURITY_DESIGN S8,§2.1/§5.2),本开口随 P1 一并递延 | runtime config(ADR-011) |

---

## a9 · 设计文档质量自审 (audit_design_doc_quality · 3×3 矩阵 + 追踪链 + 三 facet · 禁伪)

> design_doc_forge a9:诚实 verdict,不假 100%。

### a9.1 matrix_completeness(3×3 矩阵覆盖)

| cell | 落点 | 有内容 |
|---|---|---|
| construction.kernel | §1(Account+Wallet 聚合 + 不变量 + VO) | ✅ |
| construction.product | §1.2 行为方法表(产品语义) | ✅ |
| construction.appearance | §1.4 通用语言面 | ✅ |
| engineering.kernel | §3 DB schema(up/down + 约束 + 索引) | ✅ |
| engineering.product | §2 API 端点表(完整调用链) | ✅ |
| engineering.appearance | §4 事件 in/out + §5 ACL/外部(集成面) | ✅ |
| runtime.kernel | §7.1 实现路径 | ✅ |
| runtime.product | §7.2 部署 + 回滚 | ✅ |
| runtime.appearance | §7.3 可观测 + §7.4 测试(FM-DD-02 折入,本 L3 已补,**非缺**) | ✅ |

`matrix_coverage_pct = 100`(9/9 cell;§6 计算逻辑 + §0 边界 + §8 对齐 + §9 TBD 为额外增强)。
> 注:design_doc_forge v0.1 原 8 doc 缺 runtime.appearance(FM-DD-02);本 L3 在 §7.3/§7.4 显式补齐第 9 cell。

### a9.2 traceability_check(feature → 三层追踪)

- `feature_to_kernel = traced`(§1 每聚合/不变量挂 PRICING/ADR/design_doc §5/§7)。
- `feature_to_engineering = traced`(§2 挂 api_spec §1、§3 挂 migration_plan §1、§4 挂 ADR-004)。
- `feature_to_runtime = traced`(§7 挂 backend_eng_spec §5/§6、migration_plan §8、MEMORY 冷备份规则)。
- `cross_doc_consistency`:发现并显式记录 **L2↔业务源漂移**(GAP-FFQ:首免在 PRICING 有、L2 无)——未掩盖,标 §8.2 ALN-2 + §9 GAP-FFQ,**未伪造一致**。

### a9.3 three_facet_coverage(每段三 facet)

- `technical`(API/schema/事件/Go 分层):§1-§5、§7.1 全覆盖 ≈ 100%。
- `business`(按次计费/首免/折扣/防重放价值):§0.1、§1.4、§6、§8 覆盖 ≈ 90%。
- `agent`(agent 接本服务约束):§0.3、§1.4 速记、§2.2 唯一同步路径、a10 合约 ≈ 70%(达标 ≥50%)。

### a9.4 principle_audit(9 PR-DD-* · v0.2 多为占位,诚实标)

| PR | status | evidence |
|---|---|---|
| PR-DD-01 三 by 三完整 | pass | 9/9 cell(a9.1) |
| PR-DD-02 traceability | pass | 三层皆 traced + 漂移诚实记录(a9.2) |
| PR-DD-03 三 facet | pass | 三 facet 均 ≥50%(a9.3) |
| PR-DD-04 dd_admission | partial | a10 合约 schema 给出;lightweight,runtime gate v0.3 才 hard |
| PR-DD-05..09 | deferred | v0.3 原料粉碎后定(skill 占位) |

### a9.5 overall

- `score = 88`,`verdict = CONDITIONAL_GO`。
- `blockers = []`。
- `top_3_fixes`:(1) **回写 GAP-FFQ 到 L2**(design_doc_delta_v4 + migration 增量),消除 L2↔L3 源漂移;(2) ~~与 commerce/payment 定折扣归算位置(GAP-DISCOUNT-LOC)~~ ✅已裁决(2026-06-10 F-06/F-11:归算在本服务消费侧,见 §8.2 ALN-3);(3) code 加 import-boundary lint(GAP-LINT)。
- **honest residual**:本 L3 含相对 L2 的 **补建模**(首免),诚实标注而非假装 L2 已有;这是 CONDITIONAL_GO(非 GO)的主因。

---

## a10 · DD 治理合约 (forge_dd_contract · agent 接本 DD 修改/扩充任务前必签)

```yaml
dd_agent_contract:
  schema_version: "0.2"
  doc_paths: ["docs/services/account-wallet/tech_design.md"]
  identity_required: [framework, model, version, caller_id, attestation, dd_role]   # dd_role ∈ {tech_lead, backend_engineer, design_lead}
  scope_template:
    task_types: [dd_authoring, dd_review, dd_extension, dd_consistency_check]
    permission_levels: [read, write]
    expires_default: P30D
  bound_principles:    # v0.2 占位 severity per skill;真共性 v0.3 抽
    - { pr_id: PR-DD-01, severity: hard,     agent_facet_summary: "改本 DD 不得漏 3x3 任一 cell(含 runtime.appearance §7.3/§7.4)" }
    - { pr_id: PR-DD-02, severity: hard,     agent_facet_summary: "新增段必须挂 L1/业务/L2 源;发现源漂移须显式标 GAP,禁伪造一致" }
    - { pr_id: PR-DD-03, severity: soft,     agent_facet_summary: "每段保 technical/business/agent 三 facet" }
    - { pr_id: PR-DD-04, severity: hard,     agent_facet_summary: "未签本合约不得改本 DD(lightweight,v0.3 runtime 强制)" }
    - { pr_id: PR-DD-05, severity: advisory, agent_facet_summary: "deferred to v0.3 origin extraction" }
    - { pr_id: PR-DD-06, severity: advisory, agent_facet_summary: "deferred to v0.3 origin extraction" }
    - { pr_id: PR-DD-07, severity: advisory, agent_facet_summary: "deferred to v0.3 origin extraction" }
    - { pr_id: PR-DD-08, severity: advisory, agent_facet_summary: "deferred to v0.3 origin extraction" }
    - { pr_id: PR-DD-09, severity: advisory, agent_facet_summary: "deferred to v0.3 origin extraction" }
  domain_specific_guards:    # 本服务不变量,改 DD 时不得违
    - "不改名:credit_ledger UNIQUE(account_id,ref_no) / ErrResNotHeld 守卫 / TTL sweep / outbox"
    - "Wallet credit 不得开放外部直充;reserve/commit/release 保持唯一同步钱包路径"
    - "首免失败不消耗 free_forge_quota(release_free 不减)"
    - "改 credit_ledger / wallets schema(破坏性)前须冷 pg_dump account_db(MEMORY 规则)"
  runtime_enforcement:
    pre_authoring_hooks: [".dd-harness/hooks/pre-authoring.sh (check 3x3 + traceability)"]
    pre_extension_hooks: [".dd-harness/hooks/pre-extension.sh (check domain_specific_guards 不被改名)"]
    pre_handoff_hooks:   [".dd-harness/hooks/pre-handoff.sh (chain_to: backend_code_forge / technical_diagram_forge)"]
    violation_callback: "block_and_revert (hard) / warn_and_log (soft) / escalate_human (cognitive_uncertainty)"
  observability:
    trace_id_propagation: required
    audit_log_path_template: ".dd-harness/audit/{caller_id}/"
hooks_spec_status: pending_emit (emit_dd_hooks.py 待 v0.3)
admission_doc_summary: |
  account-wallet L3 技术方案治理合约(lightweight)。agent 接本 DD 的 authoring/review/extension/consistency 任务前须出示
  6 字段身份(framework/model/version/caller_id/attestation/dd_role)。硬约束:保 3x3 矩阵完整(含 runtime.appearance)、
  每段挂源且发现源漂移须显式标 GAP(禁伪一致)、不改本服务不变量名(credit_ledger UNIQUE / ErrResNotHeld / TTL sweep /
  outbox)、Wallet credit 不开放外部直充、首免失败不消耗额度、改信贷 schema 前冷备份。违反 hard 则 block_and_revert,
  soft 则 warn_and_log,认知不确定则 escalate_human。v0.2 lightweight:runtime gate 透明,v0.3 升 admission 强制。
```

---

> **锻造完成**(design_doc_forge.S0.2 · a1→a10)。verdict = CONDITIONAL_GO(88)。逻辑图后续由 technical_diagram_forge 出本服务专图;§6 已内联两张计算逻辑 mermaid 作权威源。最大残留 = GAP-FFQ(首免 L2 未落,本 L3 已补,需回写)。
