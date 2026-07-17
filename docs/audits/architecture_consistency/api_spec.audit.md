# api_spec.md 实现对照

源文档：`docs/eng_spec/api_spec.md`

结论：`部分一致`。P0/P1 契约漂移已关闭，只保留 API 清单维护方式的 P2 治理项。

## 一致项

- auth、wallet balance、products、recharge preview、orders、webhooks、entitlement、Forge、附件、澄清、分解、材料、反馈等主要路由均有实现。
- Gateway `/me/**` BFF 的账户、钱包、订单、Forge、技能、资产库和下载读面与文档一致。
- 分页、错误结构、JWT subject 注入和 internal token 的公共框架已实现。
- 微信支付 APIv3、V免签、BTCPay 与 BSC provider 路由均存在。

## 漂移项

| ID | 优先级 | 契约 | 当前实现 | 状态 |
|---|---:|---|---|---|
| API-01 | P0 | wallet mutation 为 internal | 路径统一为 `/internal/wallet/*`；Gateway 只公开 balance | 已修复 |
| API-02 | P1 | `GET /internal/intents/:intent_id` | 已注册并通过 internal guard；响应排除 ops-only 字段 | 已修复 |
| API-03 | P2 | api_spec 被当作完整路由清单 | 软删除、部分管理面与演进能力分散在专项 spec，主表维护成本已经较高 | 开放 |

## 修复证据

- `backend/internal/gateway/gateway_test.go` 覆盖全部旧 wallet mutation 公网路径必须 404。
- `backend/internal/account/app/http_test.go` 覆盖缺/错/正确 internal token。
- `backend/internal/payment/http/handler_test.go` 覆盖 intent read token 与字段最小化。

## 建议

- 将 AuthLevel 变成可执行路由元数据或生成测试，避免“文档写 internal、代码按路径默认 JWT”的失配。
- 增加 Gateway 负向契约测试：公网调用 wallet mutation 必须返回 404/403。
- 对所有 api_spec `internal` 行自动与 Gateway route table 做差集校验。
