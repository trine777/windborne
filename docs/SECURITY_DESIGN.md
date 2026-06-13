# 认证与安全设计 (SECURITY_DESIGN) · v0.2

> 产出: 2026-06-10 · 关闭 REVIEW_GAPS B3 批次（G-13/G-14/G-15/G-16/G-17/G-18）。
> 本文是认证机制与横切安全的**权威定稿**；api_spec / migration_plan / SCOPE / gateway·account L3 按 §9 回写矩阵对齐。
> 既有不变量不变: account 颁发 JWT / gateway 校验注入 X-Account-Id / strip 伪造头 / `no_path_level_account_id` / `header_trust_boundary`。

---

## S1. JWT 机制定稿（G-13）

| 项 | 裁决 | 备注 |
|---|---|---|
| 算法 | **EdDSA (Ed25519)** | SYSTEM_DESIGN T4「倾向非对称」落定；私钥泄露面最小、签验快、Go x/crypto 原生 |
| 私钥持有 | 仅 account 服务 | env `ACCOUNT_JWT_PRIVATE_KEY`（PEM, PKCS8） |
| 公钥分发 | gateway env `GATEWAY_JWT_PUBLIC_KEYS`（PEM 列表，最多 2 把并存） | 轮换: 新私钥上线前，公钥先行加入 gateway 列表；JWT header `kid` 选择验签钥 |
| access TTL | **15min**（env `JWT_ACCESS_TTL`，默认 900s） | 短 TTL ⇒ access 不做吊销 |
| claims | `{sub, iat, exp, iss:"account", aud:"windborne-gw", jti, ver:1, kid(header)}` | 既有锁定（SYSTEM_DESIGN 风域），不含 role/provider |
| access 吊销 | **不做**（15min 自然过期） | 需要立即踢出时吊销 refresh + 等 access 过期；单用户站可接受 |
| 验签失败 | 401 AuthFailed，gateway 层统一 | 不区分过期/伪造（防探测） |

## S2. refresh token 子系统（G-14）

**账本式轮换 refresh**，account_db 新表：

```sql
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
-- down: DROP TABLE refresh_tokens;
```

语义（全部在 account 服务实现）：
- **签发**：登录成功 `issueTokens(account_id)` → access(15m) + refresh（256bit 随机，base64url；只回传明文，库存 hash；新 family_id）。
- **轮换**：`POST /v1/auth/refresh {refresh}` → 查 hash：有效且未消耗 → 旧行 `rotated_to=新id`，发新 access+refresh（同 family）。**一次一换，旧 refresh 立刻失效**。
- **重用检测**：收到 `rotated_to 非 NULL 或 revoked_at 非 NULL` 的 refresh → 该 family 全部 `revoked_at=now()` + 401 + 告警 `refresh_reuse_total`（被盗信号）。
- **登出**：`POST /v1/auth/logout {refresh}`（新增端点，public+body 凭证）→ 该行 revoke → 200（幂等）。
- **清理**：account 例行 job 删 `expires_at < now()-7d` 行。
- 过期/未知 → 401 AuthFailed。

## S3. operator 面鉴权（G-15，含 G-33 鉴权半边）

单用户站**不引入 RBAC/role claim**。裁决：
- operator 读面/动作（SCOPE §6 的 8 读面+7 动作）一律落 **`/internal/ops/*`** 端点，归各 owner 服务实现，**不经 gateway 暴露**（gateway 不配置该前缀路由）。
- 鉴权 = **`X-Internal-Token`**（见 S4）。操作入口 = 站主在服务器上用 CLI（`wbctl`，P0 可用 curl 脚本代替）直连服务内网端口。
- 需要审计的动作（mark-reviewed / force-release / freeze-payout）请求体必带 `note`，服务端落审计日志（slog audit=true）。
- P2 若做 Web 后台再升级为独立 operator 身份。

## S4. 服务间认证与端口拓扑（G-16）

v0.2 单机 compose，**网络隔离 + 共享静态令牌**双层（不上 mTLS——单机内网收益低、运维成本高，P2 多机时再议）：

- compose 两个网络：`edge`（仅 front-proxy + gateway）与 `internal`（全部服务 + Postgres + NATS）。**只有 front-proxy 向宿主机发布端口**；gateway 只入 edge+internal；其余服务无宿主机端口映射。
- 全部 `/internal/**` 端点要求头 `X-Internal-Token == env INTERNAL_TOKEN`（64hex 随机，全服务共享一枚，compose 注入）；缺失/不符 → 403。gateway **永不**代理 `/internal/**`（路由表显式排除）。
- **payment 双面暴露收口**：webhook 公网入口走 `front-proxy → gateway → payment /webhooks/*`（gateway 对该前缀**不做 JWT**、不 strip 签名所需原始体——streaming 反代保 raw body 供 HMAC）；payment 的 `/internal/*` 只在 internal 网可达。payment 进程单端口即可，双面性由网络层+路径前缀区分。
- forge-worker（Python）→ 控制面回调同样带 `X-Internal-Token`。

## S5. CORS / CSRF / 前端凭据（G-17）

- **同源部署**：front-proxy（Caddy）单域名收口：`/` → Next.js（web），`/v1/* /me/* /webhooks/*` → gateway。**因此 CORS 关闭（不发 CORS 头）**；跨域请求天然失败即正确行为。
- **CSRF**：凭据走 `Authorization: Bearer`（不用 cookie）→ CSRF 天然免疫，不引入 csrf token。
- **前端 token 存放**：access 仅存内存（模块级变量）；refresh 存 `localStorage`。⚠️ 接受的风险敞口：XSS 可窃 refresh——缓解 = Next.js 默认转义 + 不引入第三方脚本 + CSP `default-src 'self'`（front-proxy 注入）。单用户站此风险可接受，P2 可改 httpOnly cookie + BFF 模式。
- 401 处理：前端拦截器自动用 refresh 换新 access 重放一次；refresh 也 401 → 跳登录。

## S6. 登录防爆破与凭据参数（G-18）

| 项 | 裁决（env 键 = 左列大写） |
|---|---|
| 密码哈希 | **argon2id**，m=64MiB, t=3, p=2（库: alexedwards/argon2id）；淘汰 bcrypt 选项 |
| 密码策略 | 最小 10 字符，无复杂度规则（NIST 风格），最长 256 |
| 登录限流 | gateway 层 5 req/min/IP（登录族端点）；account 层每 identifier 连续失败 5 次 → 锁 15min（`login_lockouts` 内存表+TTL 即可，不落库）→ 423 仍返回 AuthFailed 文案（不泄露锁定状态） |
| nonce TTL | 5min，单次消费（既有 ConsumeOnce） |
| refresh TTL | 30d（S2） |
| webhook 验签 | 既有（V免签 md5 / BTCPay HMAC raw-bytes + 定时比较），不变 |
| 全局限流 | gateway 100 req/min/IP（D0 既有 429+Retry-After 落数值） |

## S7. 密钥清单（并入 .env 总表——B6 G-31 引用本节）

`ACCOUNT_JWT_PRIVATE_KEY` · `GATEWAY_JWT_PUBLIC_KEYS` · `JWT_ACCESS_TTL=900` · `REFRESH_TTL=720h` · `INTERNAL_TOKEN` · `ARGON2_MEMORY=65536,ARGON2_TIME=3,ARGON2_THREADS=2` · `LOGIN_LOCKOUT_THRESHOLD=5,LOGIN_LOCKOUT_MINUTES=15` · `SMTP_HOST,SMTP_PORT=587,SMTP_USER,SMTP_PASS,SMTP_FROM`（S11 注册验证 + 邮箱自助找回共同发信通道；开门营业 P0，未配置时注册验证码 start fail-closed）。
托管：v0.2 全部 env（compose `.env` 文件，权限 600）；Vault/KMS 列 P2（SYSTEM_DESIGN ④A.8 的 v0.2 临时落点=env 文件 + 异地加密备份）。

## S8. 微信 OAuth 存废（联动 B4 G-67，先记结论）

**砍出 v0.2**：个人主体拿不到微信开放平台网站应用资质（TECH_DESIGN §12 已有降级语句「拿不到就先邮箱/手机」）。回写：api_spec §1.1 / backend_eng_spec / account-wallet L3 的 `login/wechat` 行标 **P1 deferred（资质前置）**；identities.provider CHECK 保留 'wechat' 枚举值（建表不收窄，P1 启用零迁移）。

## S9. 回写矩阵

| 文件 | 动作 |
|---|---|
| eng_spec/api_spec.md | §0 Auth 约定补 EdDSA/15m/X-Internal-Token 语义；§1.1 加 `POST /v1/auth/logout` 行、refresh 行补轮换+重用检测语义、login/wechat 标 P1；operator 面注记 §S3 |
| eng_spec/migration_plan.md | §1 account_db 加 refresh_tokens 表（S2 DDL） |
| services/account-wallet/tech_design.md | §2.1 端点表（logout/refresh 语义/wechat P1）；§3 DDL 加 refresh_tokens；issueTokens 小节并入 S1/S2；§6 防爆破参数（S6） |
| services/gateway/tech_design.md | JWT 验签=Ed25519+双公钥 kid 轮换；/internal 排除规则；/webhooks raw-body 反代不做 JWT；限流数值（S6）；同源部署+CSP（S5） |
| MICROSERVICE_BACKEND_SCOPE.md | §2.2 Secret store 行对齐 S7；§3.1 gateway 职责补 /internal 排除 + webhook raw 反代；§3.2 account 端点表加 logout、wechat 标 P1、Owns 加 refresh_tokens；§6 operator 面加「鉴权=S3（internal-only + X-Internal-Token + note 审计）」 |
| SYSTEM_DESIGN.md | ④A.1 JWT 项标 ✅已裁决(EdDSA, SECURITY_DESIGN S1)；④A.8 Vault 项标 ✅v0.2=env 文件落点(S7) |

## S10. 站主可改项

1. Ed25519 ↔ RS256（若未来有只支持 RSA 的边缘组件）
2. refresh 存放 localStorage ↔ httpOnly cookie+BFF（更安但要做 cookie 域名/CSRF 设计）
3. 锁定阈值/TTL 数值
4. 微信 OAuth 砍出 v0.2（若你能拿到资质，恢复成本=一个 adapter + 端点去 P1 标）

## S11. 账号标识收紧与邮箱自助找回（✅站主裁决 2026-06-11 · R2-2/R2-3，关 G-66 找回半边）

### S11.1 账号标识 = 仅邮箱（R2-2 · ✅站主裁决 2026-06-13 修订「取消手机号登录」）

- `provider=account` 的注册标识 `provider_uid` **必须是邮箱**：
  邮箱 = 基本形 `^\S+@\S+\.\S+$`（不做 RFC 全量校验，发信成败即最终校验）。
  ~~手机号~~：**已取消**（2026-06-13 裁决；v0.2 无短信通道，手机号标识无法承担找回职责，前端文案曾承诺「邮箱 / 手机号」与生产行为不一致——统一收口为仅邮箱）。
- **双闸**：前端 zod 内联错误（INTERACTION §1.1）+ 后端 `Register` 校验 `ValidationError`（防绕过表单直打 API）。登录端点**不收紧**（按任意 `provider_uid` 精确匹配——存量/钱包账号不受影响）。
- 不加独立 email 列——`identities.provider_uid` 即标识本体，**零迁移**；标识同时是找回通道地址。
- 存量非邮箱账号（dev 阶段样本）不迁移不阻断，仅失去自助找回能力（走 operator 兜底）。

### S11.2 忘记密码 = 邮箱验证自助链（R2-3）

```
/login「忘记密码」→ /reset 第一步: 输入注册邮箱
  → POST /v1/auth/password/forgot {provider_uid}   恒 200 {}（防枚举）
      账号存在且形如邮箱 → 签发 one_time_token(purpose=password_reset, TTL 30min, 单次)
                          → SMTP 发重置码邮件（含 ${PUBLIC_BASE_URL}/reset 指引）
      账号不存在 / 非邮箱标识 → 不发信，响应同形
  → /reset 第二步: 重置码 + 新密码 → POST /v1/auth/password/reset（既有端点不变）
```

- **令牌复用既有机制**：与 operator `reset-credential`（§9.2/O10）同一张 `one_time_tokens` 表、同一purpose、同一兑换端点——operator 签发链保留为兜底（邮箱不可达场景）。重复 forgot 请求 = 重新签发新码，旧码并存至各自 TTL 自然过期（单次消费互斥不变）。
- **防枚举**：响应恒 `200 {}`，不区分账号存在性；发信失败（SMTP 故障）同样恒 200，仅记 ERROR 日志 + `account_reset_mail_failures_total` 计数。
- **限频**：`/v1/auth/password/forgot` 纳入 gateway 登录族限流（S6：5 req/min/IP）。
- **发信通道**：SMTP（S7 键）；dev 未配置 → 重置码落 INFO 日志（仅 dev 取码用，prod 永不落日志）。生产未配置 SMTP 时，找回链仍按防枚举口径恒 200 但实际不发信；注册验证码 start 按 S11.3 fail-closed 返回 `503 EmailUnavailable`。开门营业前必须补齐 SMTP。
- **邮件内容**：纯文本，重置码 + 30 分钟时效说明 + `/reset` 页指引；不含任何账户敏感信息。

### S11.3 注册邮箱归属验证（✅2026-06-13）

```
/register 输入邮箱+密码
  → POST /v1/auth/email/verification/start {email}
      未注册邮箱 → 签发 email_verification_challenges(purpose=register_verify, code_hash, TTL 10min)
                 → SMTP/LogMailer 发送 6 位数字验证码
      已注册邮箱 → 响应同形，不发送注册码（避免账号存在性枚举）
      SMTP 未配置 → 503 EmailUnavailable（不得静默放行注册）
  → POST /v1/auth/register {provider:"account", provider_uid, credential:{password}, email_verification_code}
      正确且未过期 → 同事务消费 challenge + 创建账号
```

- **存储**：专表 `email_verification_challenges`，字段含 `email/code_hash/purpose/expires_at/attempts/consumed_at/request_ip`；验证码明文只在邮件/日志 fallback 中出现，数据库只存哈希。
- **约束**：6 位数字码，TTL 10 分钟，最多尝试 5 次；正确注册后一次性消费，已消费/过期/尝试耗尽均不可复用。
- **限频**：同邮箱 60s 重发闸；同 IP 简单 1 分钟 10 次；gateway 将 start 纳入登录族限流（S6）。
- **SMTP 策略**：dev/test 可用 `LogMailer` 打 INFO 取码；prod 若没有 SMTP_*，start 返回 `503 EmailUnavailable`，当前站点不会硬编码绕过验证码。开门营业前必须配置 `SMTP_HOST/SMTP_USER/SMTP_PASS/SMTP_FROM`。

## S12. 钱包签名登录与地址绑定（✅2026-06-13 钱包绑定波；EVM=MetaMask/币安 Web3 钱包）

- **挑战消息单源**：`/v1/auth/login/wallet/challenge` 返回服务端构造的规范文本 `message` =
  **域名（PUBLIC_BASE_URL host，反钓鱼锚）+ 地址 + nonce + 过期时间（RFC3339）**；verify/bind 侧由
  nonce 行（地址、expires_at）按同一模板重建——客户端无法篡改签名语义。
- **验签分派**（`ChainVerifier`，account svc 内）：`chain="evm"` → EIP-191 personal_sign 信封
  `keccak256("\x19Ethereum Signed Message:\n"+len+msg)` + **secp256k1 ecrecover**（decred/secp256k1 纯 Go 实现，
  无 cgo/go-ethereum 依赖），恢复公钥推导地址（`keccak256(pub[1:])[12:]`）与声称地址大小写不敏感比对；
  其余 chain 回退 v0.2 ed25519 占位（**TRON/TronLink 的 secp256k1+TRON 前缀适配仍是 P1 缺口**——现存
  TronLink 登录 tab 验签必失败，见 OPEN_ISSUES）。
- **防重放**：nonce 单次消费（ConsumeOnce，验签失败也先烧掉）+ TTL（`NONCE_TTL` 默认 5min）+
  消息含过期时间；登录/绑定共用同一 nonces 表与时序。爆破计入 S6 锁定（地址为锁定键）。
- **地址归一化**：EVM 地址强制 `^0x[0-9a-f]{40}$` 小写落库（`identities.provider_uid`）,
  `uq_identity_provider` 唯一约束 = **一地址至多属一账号**（一账号可绑多地址）；同账号重绑幂等。
- **绑定面**：`POST /me/profile/identities`（jwt）→ account `/v1/profile/identities`
  （gateway 注入 `X-Account-Id`，主体永远来自 JWT sub）；绑定后该地址可走钱包签名登录。
- **零私钥接触**：前端只调 EIP-1193 `eth_requestAccounts` + `personal_sign`，不收集助记词/私钥；
  签名仅证地址所有权，不发起任何链上交易。USDT 充值仍走 BTCPay 收银台（TRON 链，与本节登录/绑定无耦合）。
