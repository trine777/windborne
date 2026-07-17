# Windborne Implementation Spec（代码实态层）

本目录由当前代码、迁移和部署文件反向抽取，回答“仓库里的系统现在实际是什么”。它不是产品目标，也不替代 `docs/eng_spec/` 的设计契约。

## 1. 快照边界

- 抽取日期：2026-07-16
- Git 基线：`2b900e0d7975cbdcfd28caf59832168049aab414`
- 工作树：有未提交改动；本层记录的是“上述提交 + 当前工作树”的联合实态
- 代码事实源：`backend/`、`backend/migrations/`、`deploy/`、`web/`
- 设计对照源：`docs/eng_spec/`、`docs/services/`、`docs/frontend/`

如果本文与代码冲突，以代码为“当前行为”；如果本文与设计规范冲突，不自动把实现合理化，而是登记到
[实现漂移审计](../audits/architecture_consistency/implementation_spec.audit.md)。
按模块和严重级别查看全部开放问题，使用
[实现问题台账](../audits/architecture_consistency/ISSUES_BY_MODULE.md)。

## 2. 文档地图

- [runtime_topology.md](runtime_topology.md)：进程、容器、网络、端口、健康面和资源上限。
- [http_and_trust.md](http_and_trust.md)：Caddy、gateway、BFF、服务路由和身份注入边界。
- [data_and_events.md](data_and_events.md)：数据库实体、迁移、事件、JetStream、outbox 和消费者。
- [config_and_jobs.md](config_and_jobs.md)：代码默认值、生产启动门槛和周期任务。
- [frontend_surface.md](frontend_surface.md)：Next 路由、客户端依赖、i18n 与 admin 转发面。
- [source_manifest.sha256](source_manifest.sha256)：本次反向抽取所覆盖源码的指纹。

## 3. 回写 Loop

代码合入后执行：

```bash
./scripts/implementation_spec_loop.sh check
```

如果指纹变化，按以下顺序闭环：

1. 从变更代码重新抽取事实，更新本目录对应文档。
2. 与 `eng_spec/`、服务设计和前端设计对照。
3. 合理且已批准的变化回写设计规范；未批准或危险的变化写入实现漂移审计。
4. 运行测试、Markdown 链接检查和 `git diff --check`。
5. 最后刷新基线：

```bash
./scripts/implementation_spec_loop.sh refresh
./scripts/implementation_spec_loop.sh check
```

`refresh` 只表示“已重新审阅这些源码”，不表示漂移已经解决。开放漂移必须保留在审计文件中，直到代码或设计真正收口。

## 4. 变更纪律

以下代码变化必须更新本层：

- 新增、删除或改名 HTTP 路由、页面路由、事件、消费者、数据库表或迁移。
- 修改默认配置、生产必填配置、端口、网络、健康检查或资源上限。
- 修改 gateway/Caddy/Next proxy 的公开面或身份头处理。
- 修改后台任务周期、超时、重试、保留期或降级策略。
- 修改前端 locale、RTL、认证入口或 admin 访问方式。

文案、测试数据和纯重构如果不改变运行行为，可以只刷新指纹并在评审中注明“无 Spec 语义变化”。
