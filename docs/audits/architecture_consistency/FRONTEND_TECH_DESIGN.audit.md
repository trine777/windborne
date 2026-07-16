# FRONTEND_TECH_DESIGN.md 实现对照

源文档：`docs/frontend/FRONTEND_TECH_DESIGN.md`

结论：`部分一致`。普通用户 API 边界清晰，但管理台和服务端商品读取引入了额外运行拓扑。

## 一致项

- 前端使用 Next.js App Router、React Query、统一 `apiFetch`、Bearer 注入和 refresh 单飞行。
- 浏览器业务 API 使用同源相对路径。
- `/me/**` 页面与 BFF API 的 Accept header 分流已同时落实在 Caddy 与 dev rewrite。
- API endpoint 文件按 auth、wallet、orders、forge、assets、skills、feedback、MCP 拆分。
- 401、202、Retry-After、幂等键和结构化错误处理与交互文档一致。

## 漂移项

| ID | 优先级 | 设计边界 | 当前实现 | 状态 |
|---|---:|---|---|---|
| FE-01 | P1 | Web 不直接访问 internal admin 服务 | Web 容器加入 internal，并通过 `ADMIN_API_BASE` 访问 admin | 开放 |
| FE-02 | P0 | 管理面不是公网 Web 功能 | `/ops` 页面和 `/admin/**` route handler 构成公网管理台 | 开放 |
| FE-03 | P2 | 生产前端完全同源且无独立 API base | 商品服务端构建读取仍依赖 `NEXT_PUBLIC_API_BASE`；缺失时退回静态占位 | 开放 |
| FE-04 | P2 | 前端文档早期语言以中文 UI 为主 | 当前实现改为阿拉伯语默认、英语切换和 RTL；需补国际化架构章节 | 开放 |

## 建议

- 将 i18n、RTL、locale cookie 和 SSR/CSR 一致性加入正式前端设计。
- 管理台访问模型应由 admin/security 文档裁决后再同步前端设计。
- 商品页服务端读取应明确采用内部服务 URL、Gateway URL，还是静态 catalog，避免 `NEXT_PUBLIC_*` 同时承担构建期服务地址。
