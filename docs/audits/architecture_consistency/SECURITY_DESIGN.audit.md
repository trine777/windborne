# SECURITY_DESIGN.md 实现对照

源文档：`docs/SECURITY_DESIGN.md`

结论：`一致`。本轮两个 P0 公网边界偏移均已关闭。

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
| SEC-01 | P0 | wallet reserve/commit/release/credit 仅 Forge/事件内部调用 | Gateway 仅代理精确 balance；mutation 已迁到 `/internal/wallet/*` 并要求 internal token | 公网旧路径 404，缺/错 token 403 | 已修复 |
| SEC-02 | P0 | `/admin/**` 不经公网，只允许 internal/SSH | 删除 Next `/ops` 与 `/admin/**`；Web 只接 edge；Caddy 显式 deny | 生产管理面恢复为网络隔离 + token | 已修复 |

## 验证

- `go test ./internal/gateway/... ./internal/account/... ./internal/nailforge/...`
- Web production build route table 不含 `/ops`、`/admin`。
- 两份 Caddyfile 均通过 `caddy validate`。
