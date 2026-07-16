# ARCHITECTURE.md 实现对照

源文档：`docs/ARCHITECTURE.md`

结论：`部分一致`。领域拆分和基础设施主干正确，但工程目录、技术栈和运行单元仍保留 v0.1 描述。

## 一致项

- Gateway 作为公共入口，后端按 account、commerce、payment、entitlement、nailforge 边界拆分。
- PostgreSQL database-per-service、NATS JetStream、MinIO、Next.js 的总体方向已实现。
- credits 钱包与 asset 权益两类核心抽象已实现。
- 支付 Provider、outbox 事件履约、Forge reserve/commit/release 主链已实现。
- Discovery、课程、订阅和自动退款仍未进入 v0.2 运行栈。

## 漂移项

| ID | 优先级 | 文档声明 | 当前实现 | 状态 |
|---|---:|---|---|---|
| ARCH-01 | P2 | 后端位于 `platform/` | 正式实现位于 `backend/`，`platform/` 已废弃 | 开放 |
| ARCH-02 | P2 | HTTP 使用 Gin，数据层使用 GORM | 实现使用标准库 `net/http` ServeMux 与 `pgx/v5` | 开放 |
| ARCH-03 | P2 | 首发运行面按“6 服务”描述 | 实际部署为六个核心服务，加 `forge-worker`、`admin`、`embedding` | 开放 |
| ARCH-04 | P2 | 身份入口仍把微信登录列为 v0.2 IN | 实现只提供邮箱账号与钱包签名；微信登录已 deferred | 开放 |
| ARCH-05 | P2 | 工程树和“下一步编码”措辞仍像未实现状态 | 项目已有完整后端、前端、迁移、部署和运维实现 | 开放 |

## 建议

- 将本文件定位为“领域架构”而非“当前工程结构”，删除实现细节或同步至 `backend/ + net/http + pgx`。
- 服务数量改成“六个核心领域服务 + worker/admin/embedding 支撑单元”。
- 将历史框架内容移动到版本化归档，避免与 README 的现行入口竞争。
