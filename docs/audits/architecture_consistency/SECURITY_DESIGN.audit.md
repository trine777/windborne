# SECURITY_DESIGN.md 实现对照

源文档：`docs/SECURITY_DESIGN.md`

结论：`不一致`。JWT、内部 token 和 header 清洗基本实现，但存在两个实际公网边界偏移。

## 一致项

- account 使用 Ed25519 私钥签发 JWT，gateway 使用公钥验证。
- Gateway 会删除外部传入的身份覆盖头和 `X-Internal-Token`。
- `/internal/**` 在 Gateway 中显式返回 404。
- 下游 `/internal/**` 由 `X-Internal-Token` 中间件保护。
- webhook 不经过 JWT，并保留 raw body/query 交给 payment 验签。
- `/me/**` BFF 强制用 JWT subject 覆盖 `account_id`。

## 漂移项

| ID | 优先级 | 文档安全边界 | 当前实现 | 风险 | 状态 |
|---|---:|---|---|---|---|
| SEC-01 | P0 | wallet reserve/commit/release/credit 仅 Forge/事件内部调用 | Gateway 将全部 `/v1/wallet/**` 作为 JWT 路由代理；account 的写接口路径也不是 `/internal/**`，不会触发 internal guard | 登录用户可调用资金写接口，body 中的 `account_id`/`reservation_id` 未绑定 JWT subject | 开放 |
| SEC-02 | P0 | `/admin/**` 不经公网，只允许 internal/SSH | Next.js `app/admin/[...path]/route.ts` 将公开同源 `/admin/**` 代理到 admin，`/ops` 页面在浏览器持有 ADMIN_TOKEN | 管理面暴露模型从“网络隔离+token”变成“公网+token”，与威胁模型不同 | 开放 |

## 修复方向

### SEC-01

建议同时做两层：

1. Gateway 仅允许 `GET /v1/wallet/balance`，拒绝其余 `/v1/wallet/**`。
2. account 将写接口迁到 `/internal/wallet/**`，或为这些现有路径增加显式 internal-token guard。

### SEC-02

需要先裁决产品形态：

- 若坚持 SSH-only：删除生产 `/ops` 页面和 Next `/admin/**` 代理。
- 若接受 Web 管理台：更新 SECURITY_DESIGN/admin_console_spec，并增加额外保护，如独立管理域、IP allowlist、短会话而非浏览器长期输入静态 token。
