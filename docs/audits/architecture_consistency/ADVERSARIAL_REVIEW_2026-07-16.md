# P0/P1 对抗性审查

日期：2026-07-16

结论：两个 P0 攻击面已关闭；P1 运行语义与金线修复通过全量、race 和 E2E 验证。未发现新的开放 P0。唯一开放 P1 是缺真实支付商户凭证的 staging 发布验证。

## 1. 资金边界

尝试路径：

- 登录用户直接调用旧 `/v1/wallet/reserve*`、commit、release、credit。
- 伪造 `X-Internal-Token` 或从公网覆盖身份头。
- Forge client 误用旧路径或漏 internal token。

结果：

- Gateway 对所有旧 mutation 路径返回 404，只允许精确 balance。
- account mutation 只注册在 `/internal/wallet/*`；缺/错 token 为 403。
- Gateway 继续清洗客户端提供的内部/身份头。
- Nailforge client 的七个资金动作均有路径与 token 契约测试。

## 2. Admin 绕过

尝试路径：

- 访问 `/ops`、`/admin`、`/admin/*`。
- 借 Web 的 internal 网络连接转发到 admin。
- 在浏览器存储长期静态 admin token。

结果：

- Next route/page 已删除，production build 路由表不含 operator/admin。
- Caddy 在 Web fallback 前显式 404。
- Web 只接 edge，无法连接 internal admin。
- Admin 仍要求独立 token，入口为 SSH/受控内网。

## 3. Outbox 停滞与顺序

攻击/故障模型：

- aggregate A 永久 publish 失败，观察 aggregate B 是否饥饿。
- publish 失败时检查是否跳行、乱序或 200ms 热循环。
- context 取消发生在退避期间。
- sent rows 大量积累。

结果：

- aggregate 先 claim 后由独立 worker 处理；查询排除 in-flight aggregate，避免 A 的大量行占满 SQL limit 后遮住 B。
- 活动 aggregate publisher 默认封顶 100，避免 NATS 全面故障时 goroutine 每 200ms 无界增长。
- aggregate 内保持行序；失败行原地 1s→30s 退避，不标 sent、不跳行。
- cancel 会中断 timer，且不会误标 sent。
- 每小时以 1000 行为批次清理 7 天前 sent rows。
- `go test -race` 通过。

## 4. 启动与恢复

- `MIGRATE_ON_START=false`：shared runtime、legacy startup、admin main 都不会调用迁移 hook。
- prod SMTP 缺失：account 启动拒绝，避免 `/healthz` 全绿但注册不可用。
- Go forge-worker 明确无状态；恢复依赖 JetStream redelivery、控制面幂等回调和对象存储，不依赖未使用的 `forge_worker_db`。

## 5. Forge 与成本

- Mock fixture 使用 canonical atom tag，生产等价 lint 开关下 happy path 通过。
- SSE 未实现时不再注册占位 route，避免能力扫描误报。
- DeepSeek 成本按响应 model 选择 Flash/Pro 价卡；未知模型用 Pro 保守回退。
- 真实 `deepseek-v4-pro` 最小 completion 通过：9 prompt tokens、1 completion token、finish=stop、内容 OK。

## 6. 测试环境隔离

原 smoke 固定 Compose project `windborne-test` 和端口，既会端口冲突，也可能让 `down -v` 清理另一个同名栈。现支持：

- 独立 `TEST_COMPOSE_PROJECT`；
- gateway/VMQ/BTCPay/admin/MinIO 全端口覆盖；
- network 名随 project 计算；
- signed URL host 与 MinIO 测试端口同步。

隔离配置下完整 E2E 通过。

## 7. 验证证据

- Go 全仓测试：通过。
- Go vet：通过。
- 关键包 race：通过；macOS linker 仅有已知 `LC_DYSYMTAB` warning，无测试失败。
- Web typecheck：通过。
- Web tests：15 files / 105 tests 通过；保留一条既有 React `act(...)` warning。
- production Web build：通过，路由表无 `/ops`、`/admin`。
- Compose production config：通过（未注入 secrets 时仅有预期缺省 warning）。
- Caddy production/Fly 配置：均 valid。
- 完整 E2E：`E2E SMOKE PASSED`。

## 8. 剩余 P1：真实 provider 验证

本机 `.env` 没有完整微信、BTCPay 或 BSC 商户凭证，因此不能完成真实资金轨。发布前在 staging 逐轨记录：

1. intent 创建与 provider reference；
2. 真实入账或测试网交易；
3. webhook 与 poller 收敛到同一 settle-once 点；
4. OrderFulfilled 与钱包/权益履约；
5. 对账与迟到/金额不符分支；
6. 完整真实 Forge 的 model、usage、cost 与产物证据（API 最小 completion 已通过）。
