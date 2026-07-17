# Windborne

独立站基座：一套「账户 + 钱包 + 订单 + 权益」中台，首发支撑 agent 技能生产 SaaS、credits 充值和 ¥5000 nail 文件包，支付层可插拔（个人微信免签 + USDT 非托管）。

## 子项目

| 目录 | 角色 | 技术栈 |
|------|------|--------|
| [`backend/`](backend/) | **后端（正式实现）**：六微服务（gateway/account/commerce/payment/entitlement/nailforge-control）+ forge-worker + admin（管理台：用户反馈/LLM 池观察/指标总览，`docs/eng_spec/admin_console_spec.md`），账户/钱包/订单/支付/权益/锻造全链路 | Go 1.25 + Postgres(pgx) + NATS JetStream + MinIO + Prometheus |
| [`deploy/`](deploy/) | **部署形态**：单机 docker compose（edge/internal 双网 + Caddy 白名单 + 观测栈含 Grafana）与 E2E 测试编排 | Docker Compose + Caddy + Prometheus/Alertmanager/Grafana |
| [`web/`](web/) | **前端**：锻造工作台 + 充值/购买 + 统一收银台（尚未建仓） | Next.js (React) |
| [`platform/`](platform/) | v0.1 废弃骨架（仅历史参考，见 [`platform/DEPRECATED.md`](platform/DEPRECATED.md)） | — |

## 核心抽象：首发两类商品 = credits + asset

首发商品本质都是「付费或首免 → 获得可消费权益」，中台把差异收敛成 `Wallet` 与 `Entitlement`：

| 产品 | 权益类型 | 落地 |
|------|----------|------|
| 自助锻造 | `credits` | 钱包余额 + 首锻免费 + reserve/commit/release |
| credits 充值包 | `credits` | 支付成功后按折扣换算入账 |
| ¥5000 nail 文件包 | `asset` | asset 权益 + 签名 URL 下载 |

Discovery、课程、订阅和退款自动化均后置或系统外。新增产品 = 新增一种权益消费方或扩展 entitlement kind，不动支付与账户主干。

## 支付层（可插拔 Provider）

| Provider | 用途 | 资金 |
|----------|------|------|
| `wechat_vmq` | 个人微信（V免签监控型） | 直进你自己的收款码 |
| `usdt_btcpay` | USDT（BTCPay 非托管） | 直进你自己的链上钱包 |

> ⚠️ 合规提醒：个人微信免签为灰色方案、且微信对个人收款持续收紧；USDT 无 KYC 收款面向欧盟客户在 MiCA 下需牌照。详见各子项目 README 与此前调研结论。两条支付轨面向不同客群（国内微信 vs 海外/加密），前端按客群分流。

## 数据流

```
前端 (web)
  │  POST /v1/orders {product, provider}
  ▼
gateway → commerce ── payment(/internal/intents) ──▶ V免签 / BTCPay
  │                                                      │
  │  ◀────────── webhook 回调(/webhooks/wechat|usdt) ────┘
  ▼
  verify → settle → OrderFulfilled 事件（outbox→JetStream）：
  credits_pack → account 消费入账 credits
  nail_pack    → entitlement 消费发 asset 权益（签名 URL 下载）

锻造主链：
web → gateway → nailforge-control → forge.jobs → forge-worker(DeepSeek)
  → 成功 commit/commit-free + 落 skill/artifact
  → 失败 release/release-free
```

## 快速开始

```bash
# 1. 配置环境（必填项见文件内注释；JWT 密钥对可用 genkeys 生成）
cp .env.example .env
cd backend && go run ./cmd/genkeys   # 输出 ACCOUNT_JWT_PRIVATE_KEY / GATEWAY_JWT_PUBLIC_KEYS，填入 .env

# 2. 构建镜像并启动整套后端（postgres/nats/minio/观测栈/六服务+worker）
make release && make up

# 3. 验证
make ci      # go vet + go test + secret scan
make e2e     # 全链路验收冒烟（独立测试栈 + 支付 provider mocks）

# 前端（尚未建仓）
cd web && cp .env.example .env.local && npm install && npm run dev
```

常用运维入口：`make migrate-<svc> DIRECTION=down N=1`（人工回滚）、`make backup`（PG 日备 + MinIO 周备）、`scripts/pack_nail`（nail_pack 确定性打包）。

## 后端实现入口

> **权威链（冲突裁决顺序，已锁定）**: L1 v0.2（ARCHITECTURE §0 + BUSINESS_LOGIC + PRICING_AND_BILLING）> 实现入口（MICROSERVICE_BACKEND_SCOPE + eng_spec/）> 各 services/*/tech_design.md（L3）> ddd/ 历史层。

- 文档导航与治理规则: [`docs/README.md`](docs/README.md)
- 微服务首发范围与验收矩阵: [`docs/MICROSERVICE_BACKEND_SCOPE.md`](docs/MICROSERVICE_BACKEND_SCOPE.md)
- 架构范围锁定: [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md)
- API 契约: [`docs/eng_spec/api_spec.md`](docs/eng_spec/api_spec.md)
- DB 迁移计划: [`docs/eng_spec/migration_plan.md`](docs/eng_spec/migration_plan.md)
- 事件接线（subject/JetStream/payload schema）: [`docs/eng_spec/event_wire_spec.md`](docs/eng_spec/event_wire_spec.md)
- 锻造域裁决（R1–R8）: [`docs/FORGE_DOMAIN_RESOLUTION.md`](docs/FORGE_DOMAIN_RESOLUTION.md)
- 认证/会话/内部信道: [`docs/SECURITY_DESIGN.md`](docs/SECURITY_DESIGN.md)
- 当前未决清单（唯一活台账）: [`docs/OPEN_ISSUES.md`](docs/OPEN_ISSUES.md)
