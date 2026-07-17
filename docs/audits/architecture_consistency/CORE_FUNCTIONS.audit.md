# 核心功能确认

确认日期：2026-07-16

结论：P0 已清零，P1 代码/运行语义修复完成；完整 mock provider 金线已通过。唯一剩余 P1 是缺真实支付商户凭证的发布验证缺口。

## 功能矩阵

| 核心功能 | 本轮证据 | 结论 |
|---|---|---|
| 邮箱验证、注册、登录、JWT refresh/logout | 模块测试 + E2E 注册 | 已确认 |
| CNY 下单、签名 webhook、履约 | VMQ mock 使用真实签名算法，E2E 通过 | 已确认（mock provider） |
| PaymentSettled → OrderFulfilled → 钱包入账 | E2E balance=75000 | 已确认 |
| 钱包 reserve/commit/release/free | 模块、负向边界与 E2E | 已确认；mutation 仅 internal |
| Forge materials/clarify/confirm/lint/计费 | 生产等价开关 + E2E | 已确认 |
| 技能包、owner 下载、nail_pack entitlement | E2E 校验 zip 内容和下载 | 已确认 |
| 材料缺口→蒸馏→复核→可检索 | E2E | 已确认 |
| 用户反馈、Admin 处理、跨账号隔离 | E2E | 已确认；Admin 仅 internal |
| 前端 | typecheck、15 files / 105 tests、production build | 已确认 |
| 真实支付与真实 LLM 组合 | DeepSeek Pro 真实 completion 通过；无真实支付凭证 | payment verification gap |

## P0/P1 修复确认

- `CORE-01` / Wallet：已修复。Gateway 只公开 balance，资金命令位于 `/internal/wallet/*`。
- `CORE-02` / Admin：已修复。删除公开 Web bridge，Caddy deny，Web 只接 edge。
- `CORE-03` / Forge fixture：已修复。Mock 输出 canonical atom tag，完整 E2E 通过。
- `CORE-04` / 真实 provider：保留 `verification_gap`，不得以 mock 证据替代。

## 验证命令

- `go test ./...`
- `go vet ./...`
- `go test -race ./internal/shared/bus/... ./internal/gateway/... ./internal/account/... ./internal/nailforge/... ./internal/payment/... ./internal/admin/... ./internal/forgeworker/...`
- `npm run typecheck`
- `npm test -- --run`
- `scripts/e2e_smoke.sh`（隔离 Compose project/ports）→ `E2E SMOKE PASSED`
- 两份 Caddyfile `caddy validate` → valid
- DeepSeek Pro 真实 completion → model=pro、prompt=9、completion=1、finish=stop、content=OK

## 发布前仍需补证

在有真实凭证的 staging 逐轨验证微信支付 APIv3、BTCPay/TRON 或 BSC，至少记录创建 intent、provider 入账、webhook/poller 收敛、履约和对账证据。DeepSeek API 已真实调用；完整真实 Forge 的产物与成本证据可在同一 staging 发布验收中补齐。
