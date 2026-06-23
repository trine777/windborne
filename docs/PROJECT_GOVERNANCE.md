# windborne 项目治理(repo / docs / box / pipeline 落点规则)

未来任何人/agent 拿不准「这东西放哪、要不要分库、改了走哪条 CI」时,看这一页。
本文是**制品**(repo 文件);对应的**决策与演进轨迹**在 box(见 §5)。

## 1. 仓库结构:monorepo(已裁决,不分库)

windborne **应用本体一个仓**(`backend/` + `web/` + `deploy/` + `docs/` + `scripts/`)。

**为什么不分库**:
- **原子部署单元**:整套 docker compose 一起滚到一台 Vultr,`release.sh` 一次构建全部、一次 rollout。没有「独立部署的服务」。
- **共享 Go module**:8 个后端服务同一 `backend/go.mod` + `internal/shared/`(config/migrate/契约)。
- **跨切改一次提交**:动 gateway+account+共享契约 = 一个 PR。
- **一条版本两道闸**:同一个 sha 走 预发布→发布;多仓 = 多版本时间线,这条保证就没了。
- **spec 驱动**:代码注释引用 `forge_order_loop_spec §13.4` 等,**spec 与代码必须同源同版本**(见 §2/§3)。

**已经分开的(边界画对了)**:`box-model`、`world-model` 是各自独立 repo;BTCPay 是第三方,跑在另一台机。

## 2. 文档分层(决定放哪)

| 层 | 例子 | 落点 | 因为 |
|---|---|---|---|
| **A·工程 spec(被代码引用)** | api_spec / forge_order_loop_spec / SECURITY_DESIGN / ops_and_deploy / config_reference / runbooks | **monorepo,随代码走** | 同源同版本,代码 `§` 引用它,改契约=spec+代码一个 PR |
| **B·产品/商业** | 定价、市场、路演 deck、vps 选型采购 | **repo `docs/` 或外置**(单独 docs 仓 / Notion) | 不同受众/节奏,不与代码同版本;**但仍是「制品」,不进 box** |
| **轨迹层** | 决策/演进/任务/devlog | **box 符径** | 见 §3;与 A/B **正交**,box 永远指向制品 |

## 3. 仓 ↔ box 边界(核心规则,被工具属性强制)

> **box-mcp 不是文档库**:无全文检索、只做精确符号/标签查、content 是小块元数据。
> **spec 正文物理上塞不进 box。** 所以边界不是判断题:

> **仓 = 制品(现状,the WHAT,可 `git diff`)** · **box = 轨迹(为什么+状态+下一步,只能 `append`)**

**决策测试(一问归类)**:半年后想知道这事,我去 **read 一份文件**(→仓)还是 **query 历史/状态**(→box)?

| 东西 | 落点 |
|---|---|
| spec/设计正文、runbook、API 契约、代码 | **仓(git)** |
| 决定/否决了什么/假设/待解问题 | **box**(D/Q/H) |
| 任务、进度、谁卡谁、dev/evo/ctx 路径 | **box**(T/程辙) |
| 「本次做了啥」流水(devlog) | **box**(O),指向仓里制品 |
| 指向 spec 的指针(`§13.4` 在哪个 commit/关系) | **box**(关系符+ref),**存指针不存正文** |

**两条反模式**:
1. ❌ 把 spec 正文复制进 box → 双源漂移 + box 不是文档库。box 只放指针+决策。
2. ❌ 把「为什么这么定/卡在哪」只写代码注释或聊天 → 上下文一压缩就没。那是 box 的活。

**一句话**:**能 `git diff` 的进仓,只能 `append` 的进 box;box 永远指向仓,不复制仓。**

## 4. 流水线治理:monorepo 内 path 过滤,不是分库

「多个流水线」的好处用 **CI 按路径分道** 拿,不拆仓(`.github/workflows/ci.yml`):
- `backend/**` → go build/vet/test + migrate dryrun
- `web/**` → web typecheck/test
- `deploy/**` `Makefile` `scripts/**` → compose 校验
- `docs/**` `**/*.md` → docs 道(轻量检查)
- `secret_scan` → 始终跑(安全闸,不设路径门)

机制:一个 `changes` job 用 paths-filter 出 outputs,各重 job `if:` 按路径跳过(**job 级 `if` 跳过=工作流仍运行、对 required check 安全**,不会像 workflow 级 `paths:` 那样卡住 PR)。
**部署流水线保持统一**(部署单元统一:一个 compose 栈、一个版本)——发布/回滚不分道。

## 5. 决策记录(轨迹在 box)

本治理的裁决记录在 box `windborne-devlog`(`box_trace topic=governance`),`D` 决策项**指向本文件**——
正是 §3 规则的活样板:规则正文进仓(本文),决策+指针进 box。相关轨迹:
`topic=deploy-path / version-control / cutover-inplace / ops-encapsulation`。
