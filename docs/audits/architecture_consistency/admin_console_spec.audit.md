# admin_console_spec.md 实现对照

源文档：`docs/eng_spec/admin_console_spec.md`

结论：`一致`。访问拓扑已恢复为 SSH/受控内网，浏览器静态 token 管理台不再进入生产表面。

## 一致项

- admin 使用独立 `admin_db`。
- feedback、幂等表、用户提交/读取和管理接口均已实现。
- `/admin/**` 由独立 `X-Admin-Token` 守卫。
- admin 不接 NATS，通过 Prometheus 与 nailforge internal API 获取观察数据。
- Gateway 只代理 `/v1/feedback*`，不代理 `/admin/**`。

## 漂移项

| ID | 优先级 | 文档声明 | 当前实现 | 状态 |
|---|---:|---|---|---|
| ADMIN-01 | P0 | admin 仅 internal，Caddy/gateway 均不路由，站主通过 SSH 使用 | Caddy 显式 deny；Web admin route 已删除 | 已修复 |
| ADMIN-02 | P1 | 操作面主要是 internal curl/API | `/ops` 已删除，不再在浏览器保存静态 token | 已修复 |
| ADMIN-03 | P2 | web 不接 admin | Web 只接 edge，`ADMIN_API_BASE` 已移除 | 已修复 |

未来如恢复 Web 管理台，必须作为新能力重新设计独立域、网络入口和短会话认证，不能回退为公开 Web 转发静态 token。
