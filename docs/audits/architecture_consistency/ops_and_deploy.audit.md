# ops_and_deploy.md 实现对照

源文档：`docs/eng_spec/ops_and_deploy.md`

结论：`部分一致`。Web/admin 的 P0/P1 网络漂移已关闭，只保留旧 Python worker 段落等 P2 文档债。

## 一致项

- 单机 Docker Compose、edge/internal 双网、Caddy、Postgres、NATS、MinIO、Prometheus、Grafana、Alertmanager 已实现。
- 六个核心服务、Go forge-worker、admin、embedding 均在 compose 中。
- 服务使用 git-sha 镜像 tag，Makefile 提供 release/staging/rollback 入口。
- admin 使用独立数据库且不连接 NATS。
- forge-worker 当前不连接 forge_worker_db，compose 中已有明确注释。

## 漂移项

| ID | 优先级 | 文档声明 | 当前实现 | 状态 |
|---|---:|---|---|---|
| OPS-01 | P0 | admin `/admin/**` 仅 internal + SSH curl | Web bridge 已删除，Caddy 显式 deny | 已修复 |
| OPS-02 | P1 | web 只在 edge，不进入 internal | compose 中 Web 只接 edge | 已修复 |
| OPS-03 | P2 | 镜像表仍写 Python worker，后续章节才登记 Go 偏离 | 实际只有 Go worker 镜像链 | 开放 |
| OPS-04 | P2 | Python fixture、uv/pytest CI 仍作为当前段落出现 | 当前 CI 全部走 Go | 开放 |
| OPS-05 | P2 | “只有 front-proxy 发布端口”作为总述 | Grafana 发布 loopback 端口；文档后文已登记例外 | 已解释 |

## 建议

- 将 Python worker 内容移入 P1 预案附录，当前运行章节只保留 Go worker。
- 把 compose 文件设为部署单元与网络的执行真相，文档通过生成表或校验脚本引用。
