# platform/ · v0.1 草稿骨架废弃声明

> ⚠️ **v0.1 历史代码（已被 v0.2 修订，2026-06-10 标注）**: 本目录现有全部 Go 代码（`internal/` + `go.mod`）为 v0.1 草稿骨架，与现行设计全面冲突，自本文起整体废弃。现行权威: `docs/` 全量设计（权威链 L1 v0.2 > MICROSERVICE_BACKEND_SCOPE + eng_spec/ > services/*/tech_design.md > ddd/ 历史层，见 `docs/OPEN_ISSUES.md` §0 与 `docs/ddd/design_doc_delta_v4.md` §0.2）。

## 裁决

- **废弃**：`platform/internal/` 现有代码不修补、不增量演进，**任何实现不得以此为基**。
- **codegen 全新生成**：后端代码以 `docs/` 为唯一源（实现入口 + L3 tech_design）从零生成。
- **历史留痕**：现有文件保留不删除，仅作 v0.1 思路考古；凡与 docs/ 冲突处一律以 docs/ 为准。
- 本声明关闭 `docs/OPEN_ISSUES.md` §2 B5 中 **G-58 的 platform/ 骨架裁决半边**（事件 wire 登记半边已由 event_wire_spec 落地）。

## 与现行设计的冲突取证（5 处）

| # | 文件 | 骨架现状 | 现行权威口径 |
|---|------|----------|--------------|
| 1 | `internal/account/model.go` | `ID uint` + `gorm:"primaryKey"` 自增 uint 主键；模型集仅 Account/Wallet/CreditLedger，**无 reservations 表**、无 `wallets.free_forge_quota`、无 identities/credentials/refresh_tokens | migration_plan 全站 **uuid_v7 主键**；reservations（含 `kind ∈ {paid,free}`）与 `free_forge_quota` 是首锻免费/预留计费的承载（migration_plan §1.4/§1.6）；refresh_tokens 见 SECURITY_DESIGN S2 |
| 2 | `internal/shared/bus/bus.go` | **core NATS**（`nats.Connect` + 裸 `Publish` + `QueueSubscribe`，at-most-once，handler 失败仅记日志）；发布在 DB 事务外直发，**无 outbox** | **JetStream** durable consumer + `MaxDeliver=5` + dead_events 落表 + outbox relay（event_wire_spec §1/§4） |
| 3 | `internal/shared/events/events.go` | **dotted subject** 字面量 `payment.settled` / `order.fulfilled`；`OrderFulfilled{ProductKind: credits_pack/course/subscription_plan, Credits, DurationDays}` | subject 规范如 `commerce.evt.order_fulfilled`（event_wire_spec subject 对照表）；OrderFulfilled **D7 锁定形态** `{account_id, kind: credits\|file, ref(=order_no), amount_rmb?, asset_ref?}` **不含 credits 字段**（折扣归算在 account 消费侧）；course/subscription_plan 已 descope |
| 4 | `internal/shared/config/config.go` | 拓扑停留在四服务互指 URL（account/commerce/payment/entitlement），缺 gateway/nailforge-control/forge-worker；零认证配置（无 EdDSA JWT 密钥、无 X-Internal-Token）、零 forge 配置（无 FORGE_TOKEN_BUDGET 等） | 现行六服务 + Python forge-worker 拓扑（MICROSERVICE_BACKEND_SCOPE）；.env 口径见 SECURITY_DESIGN S7、token 闸见 FORGE_DOMAIN_RESOLUTION R4 |
| 5 | `go.mod` + 目录结构 | module 仅含 `internal/`，**无任何 `cmd/` 入口**（v0.1 README 的 `go run ./cmd/server` 指向不存在路径）；Gin+GORM 为 v0.1 选型快照 | 服务入口与选型以 codegen 时的实现入口 + L3 为准 |

## 对 codegen 的指令

生成源 = `docs/MICROSERVICE_BACKEND_SCOPE.md` + `docs/eng_spec/{api_spec, migration_plan, event_wire_spec}` + 各 `docs/services/*/tech_design.md`；专项裁决以 `docs/FORGE_DOMAIN_RESOLUTION.md`（锻造域）、`docs/SECURITY_DESIGN.md`（认证）为准。**不读取、不参考本目录任何现有 .go 文件。**

---

*标注: 2026-06-10 · REVIEW_GAPS B5 文档治理批次（G-58 半边）。*
