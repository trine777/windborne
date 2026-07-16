---
runbook: local_test
trigger: 本机首次搭建、分支切换后联调、核心业务回归
authorization: auto
risk: low
---

# 本地长期测试环境

## 定位与边界

本环境用于持续联调、浏览器验收和回归测试：

| 环境 | 数据生命周期 | 外部依赖 |
|---|---|---|
| `make e2e` | 每次默认清空 | 支付 Mock、DeepSeek Mock |
| `make localtest-up` | 默认长期保留 | 支付 Mock、DeepSeek Mock |
| staging / production | 运维策略管理 | 真实或预发布凭据 |

`deploy/compose.localtest.yml` 是独立 Compose，不叠加生产 Compose，也不读取
`.env` 或 `.env.staging`。私密配置只存放在被 Git 忽略的 `.env.localtest`。

Postgres、NATS JetStream、MinIO 使用独立持久卷。所有宿主机端口只绑定
`127.0.0.1`。默认不启动 embedding 和监控套件，以控制长期常驻资源；材料检索按代码
既有策略降级到全文检索。

## Preconditions

依次执行，全部 exit 0 才继续：

```bash
docker info
docker compose version
go version
openssl version
curl --version
python3 --version
```

默认端口为：

| 地址 | 用途 |
|---|---|
| `http://127.0.0.1:18080` | Caddy + Web，同源访问 Gateway |
| `http://127.0.0.1:18088` | Gateway 直连 |
| `http://127.0.0.1:18089` | V免签 Mock |
| `http://127.0.0.1:18090` | BTCPay Mock |
| `http://127.0.0.1:18091` | Admin API |
| `http://127.0.0.1:19000` | MinIO S3 / 签名下载 |
| `http://127.0.0.1:19001` | MinIO Console |

端口冲突时修改 `.env.localtest` 的 `LOCALTEST_*_PORT`。修改 Web 或 MinIO 端口时，
同时更新 `PUBLIC_BASE_URL` 或 `MINIO_PUBLIC_ENDPOINT`。

## Steps

首次搭建或更新当前代码：

```bash
make localtest-up
```

成功判据：命令 exit 0，且 `make localtest-ps` 中所有服务为 `running` / `healthy`。

该命令会幂等执行以下动作：

1. 从 `.env.localtest.example` 创建 `.env.localtest`；
2. 生成本地专用内部令牌、数据库密码、MinIO 与 JWT 密钥；
3. 校验 Compose；
4. 从当前检出代码构建并启动服务；
5. 复用已有持久卷。

已有 `.env.localtest` 不会被覆盖；新版模板新增的缺失键会以模板默认值追加，仍为
`__GENERATE__` 的字段会生成本地值。JWT 公私钥任一侧不完整时会成对重生成。

日常操作：

```bash
make localtest-ps
make localtest-logs SVC=forge-worker
make localtest-down
```

`localtest-down` 保留所有数据。只有确认本地测试数据可删除时才执行：

```bash
make localtest-nuke
```

## Verify

先检查对外表面：

```bash
make localtest-health
```

成功判据：exit 0，末行输出 `local-test health OK`。

再执行非破坏性核心金线：

```bash
make localtest-smoke
```

成功判据：exit 0，末尾输出 `LOCALTEST SMOKE PASSED`。金线覆盖：

`注册 → Mock 支付 → 钱包到账 → Mock 锻造 → 技能入库`

冒烟测试使用唯一账号，不关闭环境、不清空数据。

## Rollback / Cancel

取消本次启动但保留状态：

```bash
make localtest-down
```

若新代码无法读取旧测试数据，先切回原分支并再次执行 `make localtest-up`。确认数据无需
保留后，才允许 `make localtest-nuke && make localtest-up`。

临时数据库备份：

```bash
docker compose -p windborne-localtest --env-file .env.localtest \
  -f deploy/compose.localtest.yml exec -T postgres \
  pg_dumpall -U postgres > localtest-pg.sql
```

MinIO 中的重要手工产物需另行导出；本地卷不作为唯一存档。

## Escalate

满足任一条件时停止重试并提交以下证据：

- 同一服务连续 3 次启动后仍 `unhealthy`；
- 数据迁移失败且测试数据不能删除；
- `.env.localtest` 丢失但旧 Postgres 卷必须保留；
- 冒烟测试在相同阶段连续失败 3 次。

证据命令：

```bash
make localtest-ps
make localtest-config
docker compose -p windborne-localtest --env-file .env.localtest \
  -f deploy/compose.localtest.yml logs --tail 200
```

附带当前 Git SHA、失败命令 exit code、首次错误行。`.env.localtest` 含本地密钥，不得
附在工单或聊天中。

## 长期维护规则

- 新增必填变量时同步更新 `.env.localtest.example` 与 Compose。
- 模板只允许安全默认值或 `__GENERATE__`，禁止提交真实凭据。
- 保持 `MIGRATE_ON_START=true`，向前迁移随服务启动验证。
- 合并或切换分支后固定运行 `localtest-up`、`localtest-health`、`localtest-smoke`。
- 容器日志按单文件 10 MB、保留 3 个文件轮转。
- `.env.localtest` 丢失时不要直接生成新数据库密码；优先恢复文件，否则重置旧卷中的
  密码或在确认可丢数据后重建。

## Changelog

- 2026-07-16：建立独立持久化本地测试栈、Mock 金线和维护约束。
