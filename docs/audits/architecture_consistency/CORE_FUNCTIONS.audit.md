# 核心功能确认

确认日期：2026-07-16

代码基线：`50b344a`

结论：核心业务模块均有实现且模块测试充分，但当前不能判定为“完整金线可交付”。认证、充值支付和钱包入账的跨服务链路已实跑通过；Forge happy path 在完整 E2E 中失败，另有两项 P0 公网边界问题。

## 功能矩阵

| 核心功能 | 实现 | 模块测试 | 本轮全链结果 | 结论 |
|---|---|---|---|---|
| 邮箱验证、注册、登录、JWT refresh/logout | 有 | 通过 | 注册与邮箱验证通过 | 已确认 |
| EVM 钱包签名登录与绑定 | 有 | 通过 | 本轮金线未执行钱包登录 | 模块确认 |
| CNY 下单与支付 intent | 有 | 通过 | VMQ mock 下单、签名回调通过 | 已确认 |
| USDT BTCPay/BSC 支付 | 有 | 通过 | 本轮金线在 Forge 前使用 CNY，未实跑 USDT | 模块确认 |
| PaymentSettled → OrderFulfilled → 钱包入账 | 有 | 通过 | 余额从 0 入账至 75000 credits | 已确认 |
| 钱包 reserve/commit/release 与首锻免费 | 有 | 通过 | free reserve 与失败 release 通过 | 逻辑确认，公网边界不安全 |
| Forge 受理、材料、确认、分解、lint、计费 | 有 | 通过 | 运行到 lint，连续重锻后 `escalate_abort` | 未通过完整 happy path |
| 技能包生成与 owner 下载 | 有 | 通过 | 因 Forge 提前失败，本轮未到达 | 模块确认 |
| nail_pack 购买、entitlement、buyer 下载 | 有 | 通过 | 因脚本 fail-fast，本轮未到达 | 模块确认 |
| 资产化、重命名、技能/资产软删除 | 有 | 通过 | 前端 mock 与后端模块测试通过 | 模块确认 |
| 用户反馈与管理处理 | 有 | 通过 | 本轮因 Forge 提前失败未到达 | 模块确认，访问边界不安全 |
| 前端生产构建与交互测试 | 有 | 105 tests | build/typecheck 通过 | 已确认 |

## 本轮执行证据

### 通过

- `go test ./...`
- `go vet ./...`
- `npm test`：15 个测试文件、105 个测试通过
- `npm run build`
- `npm run typecheck`
- E2E 已实际通过：
  - 邮箱验证码申请与注册。
  - credits 商品读取与 CNY 下单。
  - V免签 mock 真实签名回调。
  - `PaymentSettled → commerce paid/fulfilled → account credit`。
  - 钱包结果：`balance=75000`、`available=75000`、`free_forge_quota=1`。
  - Forge 创建、free reservation、wind/materials/clarify/confirm/decompose/reserve/fire/lint 节点运行。
  - Forge 失败后 free reservation 正确 release，未消耗首免。

### 未通过

`scripts/e2e_smoke.sh` 在首个 Forge happy path 失败：

- 终态：`failed`
- `fail_reason`：`escalate_abort`
- 失败门：deterministic theory-conformance lint
- 重锻：6 次 fire/lint 后耗尽
- 计费：free reservation 已 release，资金不变量保持

## Forge E2E 根因

生产配置默认：

- `FORGE_GRANULARITY_LINT=true`
- conformance lint 会随该开关执行

E2E 使用的 `MockDeepSeek` 生成：

```text
## Execution Steps
1. mock step.
```

当前 lint 强制每个步骤以 canonical atom tag 结束，例如：

```text
1. mock step [構 · 無→構 · L·s·m]
```

单元测试 `TestPipelineSuccessPath` 没有发现该问题，因为 `newTestPipeline` 未开启 `GranularityLintEnabled`，与 compose/生产默认不同。

因此当前问题属于：

1. mock fixture 落后于 Forge 契约；
2. happy-path 单测未使用生产等价开关；
3. E2E 才首次覆盖真实默认组合。

## 上线阻塞项

| ID | 优先级 | 阻塞 |
|---|---:|---|
| CORE-01 | P0 | Gateway 暴露 wallet mutation，登录用户可触达内部资金接口 |
| CORE-02 | P0 | `/admin/**` 和 `/ops` 的公网访问模型与 SSH-only 安全设计冲突 |
| CORE-03 | P1 | 默认 mock E2E Forge happy path 失败，后半链无法回归 |
| CORE-04 | P1 | 真实微信、BTCPay/BSC 和真实 DeepSeek 不在本轮自动验收范围 |

## 当前判断

- “代码有没有核心功能”：有。
- “模块逻辑是否大体可用”：是，测试覆盖较强。
- “核心商业前半链是否实跑”：是，注册→支付→履约→钱包入账已通过。
- “完整 Forge→技能→资产交付金线是否确认”：否。
- “当前是否可直接按文档安全上线”：否，需先关闭 CORE-01、CORE-02、CORE-03。
