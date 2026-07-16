# api_spec.md 实现对照

源文档：`docs/eng_spec/api_spec.md`

结论：`不一致`。绝大多数业务路由已实现，但钱包内部鉴权契约没有落实，且存在一个明确缺失端点。

## 一致项

- auth、wallet balance、products、recharge preview、orders、webhooks、entitlement、Forge、附件、澄清、分解、材料、反馈等主要路由均有实现。
- Gateway `/me/**` BFF 的账户、钱包、订单、Forge、技能、资产库和下载读面与文档一致。
- 分页、错误结构、JWT subject 注入和 internal token 的公共框架已实现。
- 微信支付 APIv3、V免签、BTCPay 与 BSC provider 路由均存在。

## 漂移项

| ID | 优先级 | 契约 | 当前实现 | 状态 |
|---|---:|---|---|---|
| API-01 | P0 | `/v1/wallet/reserve*`、commit、release、credit 的 Auth 为 `internal` | Gateway 对全部 `/v1/wallet/**` 只要求 JWT；account 端只保护 `/internal/**` | 开放 |
| API-02 | P1 | `GET /internal/intents/:intent_id` | payment 未注册该路由 | 开放 |
| API-03 | P2 | api_spec 被当作完整路由清单 | 软删除、部分管理面与演进能力分散在专项 spec，主表维护成本已经较高 | 开放 |

## API-01 代码证据

- `backend/internal/gateway/gateway.go`：`/v1/wallet/**` 全部路由到 account，`public=false` 只代表 JWT。
- `backend/internal/account/app/http.go`：资金写接口注册在 `/v1/wallet/**`。
- `backend/internal/shared/service/runtime.go`：internal guard 只检查 `/internal/**`。
- wallet 写 handler 直接使用请求 body 中的 `account_id` 或 `reservation_id`。

## 建议

- 将 AuthLevel 变成可执行路由元数据或生成测试，避免“文档写 internal、代码按路径默认 JWT”的失配。
- 增加 Gateway 负向契约测试：公网调用 wallet mutation 必须返回 404/403。
- 对所有 api_spec `internal` 行自动与 Gateway route table 做差集校验。
