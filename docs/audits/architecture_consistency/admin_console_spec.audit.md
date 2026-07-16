# admin_console_spec.md 实现对照

源文档：`docs/eng_spec/admin_console_spec.md`

结论：`不一致`。后端数据与鉴权实现基本一致，但访问拓扑与文档的 SSH-only 设计不同。

## 一致项

- admin 使用独立 `admin_db`。
- feedback、幂等表、用户提交/读取和管理接口均已实现。
- `/admin/**` 由独立 `X-Admin-Token` 守卫。
- admin 不接 NATS，通过 Prometheus 与 nailforge internal API 获取观察数据。
- Gateway 只代理 `/v1/feedback*`，不代理 `/admin/**`。

## 漂移项

| ID | 优先级 | 文档声明 | 当前实现 | 状态 |
|---|---:|---|---|---|
| ADMIN-01 | P0 | admin 仅 internal，Caddy/gateway 均不路由，站主通过 SSH 使用 | Next.js 提供 `/admin/[...path]` 同源代理，Caddy fallback 会把公网 `/admin/**` 交给 Web | 开放 |
| ADMIN-02 | P1 | 操作面主要是 internal curl/API | `/ops` 是完整浏览器管理页面，ADMIN_TOKEN 存在 sessionStorage | 开放 |
| ADMIN-03 | P2 | 网络表描述 web 不接 admin | compose 让 web 加入 internal，并配置 `ADMIN_API_BASE` | 开放 |

## 风险说明

后端 token 验证仍有效，因此不是无鉴权暴露；但网络隔离这一层已不存在，静态 ADMIN_TOKEN 成为公网管理面的主要防线，威胁模型必须重新评估。

## 建议

- 若保留 Web 管理台，应升级为正式设计：独立管理域、IP allowlist、CSRF/Origin 策略、短期管理会话和审计。
- 若维持原文设计，应移除生产 `/ops` 和 `/admin/**` Next 代理。
