# Windborne · 技术闭环设计（agent 运维）· v0.1

> 建立: 2026-06-12 · 站主裁决语义：「agent 运维，指的是 hermes agent 根据环境上下文，来执行对应操作，不是内嵌」。
> 即：运维主体 = Hermes agent（外部 agent 进程），不是人照手册操作，也不是把运维逻辑内嵌进业务服务。
> 本文是 agent 运维形态的唯一权威；runbook 正本在 `docs/ops/runbooks/`；部署细节仍以 `eng_spec/ops_and_deploy.md` 为准（彼文 §9 指向本文）。
> 业务闭环 = 姊妹篇 `docs/ops/business_loop.md`。

---

## §1 Hermes agent 调研结论

**找到了。** Hermes agent = NousResearch 开源 agent（站主本机 `/Users/trine/hermes-agent` 源码 + `~/.hermes` 已配置实例，gateway 进程在跑、Telegram 通道已接）。与本设计相关的能力面：

| 能力 | 形态 | 对 windborne 运维的意义 |
|---|---|---|
| 技能（skill） | `SKILL.md`（agentskills.io 标准，YAML front-matter + markdown 指令） | runbook 写成 agent 可加载的指令文档即可被消费，无需写代码 |
| 执行 | shell 工具，六种 terminal backend（**local / SSH** / Docker / Modal…） | agent 可在 compose 宿主上直接跑 `scripts/*.sh`，读 exit code 判断 |
| 调度 | 内置 cron scheduler（自然语言定义周期任务） | 周期巡检（采上下文→判断→处置/上报）由 Hermes cron 承载，windborne 侧零代码 |
| 消息 | Telegram/Discord 等 gateway | Alertmanager 告警通道 = **Discord**（2026-06-12 改裁，ops_and_deploy §3.2）；Hermes 同样支持 Discord gateway——告警与 agent 可同介质，站主可直接把告警转给 agent 处置 |
| 记忆/学习 | 跨会话记忆 + skill 自改进 | 处置经验可沉淀（对应 NailForge X2「失败必写回 K 域」公设） |

**注**：`/Users/trine/agent_course/` 内 rg 无 hermes 命中；NailForge 仓内命中仅为 SkillsMP 采集物（外部同名 repo）与 deck 文案（描述「Nail 是 Hermes Agent 的可复用扩展包」——印证 Hermes=站主的 agent 运行时定位）。Hermes 实体在 `/Users/trine/hermes-agent`，以上结论以该仓 README/skills 实证为准。

## §2 形态裁决：环境上下文 → 判断规则 → 执行

```mermaid
flowchart LR
  subgraph 环境上下文层
    CTX[scripts/ops_context.sh<br/>一键采样 JSON]
    AM[Alertmanager<br/>Discord page/ticket]
    LOG[docker compose logs<br/>结构化 slog]
  end
  subgraph Hermes agent
    H{读取上下文<br/>按 runbook 判据路由}
  end
  subgraph 操作层
    REL[scripts/release.sh]
    RB[scripts/rollback.sh]
    RES[scripts/restore_pg.sh]
    MISC[备份/巡检/工单 SQL]
  end
  CTX --> H
  AM -->|站主转发或 cron 轮询| H
  LOG --> H
  H -->|runbook 前置检查通过| REL & RB & RES & MISC
  REL & RB & RES -->|OPS_RESULT + exit code| H
  H -->|处置报告/升级| OWNER[站主消息端<br/>Telegram/Discord]
```

三条契约（windborne 侧的「agent 接口」）：

1. **上下文契约**：`scripts/ops_context.sh` 输出单份 JSON（栈状态/健康/firing 告警/当前 IMAGE_TAG/备份新鲜度/磁盘），是 agent 的标准环境读数入口；exit 0=采样成功（内容可含 degraded 字段），exit 2=用法错。
2. **runbook 契约**：`docs/ops/runbooks/*.md` 按统一 schema 写（front-matter: trigger/authorization/preconditions + 步骤含命令与判据 + 回滚条件 + 升级条件），格式规范见 `runbooks/README.md`。**面向 agent 消费**：判据全部机器可验（exit code / PromQL 阈值 / 状态探测命令），不写"视情况而定"。
3. **操作契约**：变更类脚本统一输出 `OPS_STEP <name> OK|FAIL ...` 行 + 末行 `OPS_RESULT OK|FAIL`；exit 0=成功，1=步骤失败（按 runbook 回滚条件处理），2=用法/前置不满足（不产生副作用，可安全重试）。

### 2.1 授权边界（v0.2 裁决）

| 级别 | 操作 | agent 权限 |
|---|---|---|
| 只读 | ops_context / logs / PromQL / 工单与反馈查询 | **自主执行**，无需确认 |
| 可逆变更 | release（staging 闸内）、rollback 到已知好 tag、重启单容器 | **自主执行 + 事后报告**（runbook 前置检查全过为准入） |
| 破坏性 | restore_pg（drop+restore）、migrate down、`down -v`、改 `.env` 密钥 | **必须站主逐次确认**（脚本侧 `--yes` 双闸：无该 flag 直接 exit 2） |
| 禁区 | 记忆系统/世界模型容器、`theory_formal/`、`warehouse/`、生产支付配置 | agent 不触碰（MEMORY 数据保护规则 + IP 边界） |

### 2.2 Hermes 侧接线（待站主执行，windborne 侧已就绪）

windborne 侧交付的是「上下文 + runbook + 脚本」三件套；Hermes 侧接线动作（站主拍板后约 10 分钟）：
1. 把 `docs/ops/runbooks/` 注册为 Hermes skill（或 prompt 中直接引用绝对路径——Hermes 在本机，可直读仓内文件）；
2. 建 Hermes cron：`每 30min 跑 ops_context.sh，按 alert_dispatch.md 路由，异常按 runbook 处置或升级站主`；
3. （可选）告警 Discord 频道拉 Hermes bot 进服务器（Hermes Discord gateway），告警消息直达 agent。

## §3 技术闭环现状盘点与断点

环路：代码 → 构建 → 测试 → 部署 → 监控 → 告警 → 处置 → 修复 → 再部署。

| 环节 | 现状 | 断点 | 处置 |
|---|---|---|---|
| 代码→构建 | `make release`（git-sha tag 多阶段构建） | 无自动触发（无 CI workflows，repo 未上 GitHub） | **T-1 待拍板**：v0.2 由 agent 按指令跑 `make ci + release.sh`；GitHub+Actions 为 P1 候选 |
| 测试 | `make ci`（vet/test/secret_scan）+ `make e2e` + staging 金线 GL-1..5 | CI 为手动；§7.1/§7.2 testcontainers 残留 | 维持 OPEN_ISSUES §7.1/§7.2 登记；agent 发布前必跑 ci（release.sh 内置） |
| 部署 | ops_and_deploy §0.1 五步（手工 sed .env + up） | 无脚本载体，人工 sed 易错、无健康验证环 | **✅本波已修**：`scripts/release.sh`（含 ci→构建→staging 闸→IMAGE_TAG 写入→滚动→healthz 验证），runbook `release.md` |
| 监控 | Prometheus + A1-A33 + Grafana | 无（指标/告警体系完备） | — |
| 告警→处置 | Discord page/ticket 通道（等站主 webhook URL 落 .env 即通） | **observability_spec §4 引用的 runbooks/*.md 一份都不存在**——告警到了无处置剧本 | **✅本波已修（合并形态）**：`runbooks/alert_dispatch.md` 一表覆盖 A1-A33（初检命令+处置+升级判据）；单告警深度 runbook 按需增补 |
| 回滚 | §0.1 步骤 5 文字描述 | 无脚本、无演练记录 | **✅本波已修**：`scripts/rollback.sh` + runbook `rollback.md`；月度演练由 Hermes cron 承载（待接线） |
| 备份 | backup_pg.sh/backup_minio.sh + cron | **恢复无脚本、恢复演练从未做**（RTO≤2h 是纸面值） | **✅本波已修**：`scripts/restore_pg.sh` + runbook `restore_pg.md`；演练 = staging 栈上恢复昨日 dump（runbook §5，agent 可执行） |
| 修复→再部署 | — | 处置经验不沉淀 | runbook 维护规则：每次真实处置后由 agent/站主把新判据回写 runbook（对应 X2 公设） |
| 密钥 | .env 600 + 异地加密备份（S7） | Vault/KMS 已登记 P2 | 维持 |

### NailForge 可迁用的运维公设（设计依据）

| NailForge 公设 | 运维落地 |
|---|---|
| X1 判嵌-Bridge（桥接前必有判） | 每个变更脚本步骤前置检查（preconditions），失败即 exit 2 不产生副作用 |
| X4 Cancel-Pair（副作用必有取消配对） | release ↔ rollback；migrate up ↔ down+冷备；restore 前强制确认备份存在 |
| X5 Phase-Gate（阶段间质量门） | ci → staging 金线 → 生产 healthz 验证，三道门串联在 release.sh 内 |
| X2/L3 失败单调写回 | 处置后回写 runbook/OPEN_ISSUES；Hermes 自带跨会话记忆强化此环 |
| X3 trace_evidence | 脚本 OPS_STEP 行 + 时间戳 = 操作留痕，agent 报告引用 |

## §4 agent 周期巡检目录（Hermes cron 载体）

| 巡检 | 周期 | 读数 | 判据与动作 |
|---|---|---|---|
| 栈健康 | 30min | `ops_context.sh` | unhealthy 容器→查 logs→重启一次→仍坏升级站主；firing 告警→走 alert_dispatch |
| 备份新鲜度 | daily 09:00 | `.last_ok_pg` / `.last_ok_minio` 时间戳 | pg>26h 或 minio>8d → 手动补跑 backup → 仍败升级 |
| acceptance failed（顶 BL-2） | 1h | PromQL `increase(forge_acceptance_total{verdict="failed"}[1h])` | >0 → 取 forge_id 报站主（v0.2 人工介入裁决） |
| 缺矿工单（顶 BL-4） | daily | `GET /admin/material-requests`（open，seen_count 降序） | top 工单变化时报站主，附蒸馏建议 |
| 反馈积压（顶 BL-1） | daily | admin feedback 列表 new 状态计数 | >0 报站主并附 feedback_triage runbook 链接 |
| 恢复演练 | monthly | restore_pg.sh 于 staging project | OPS_RESULT FAIL → 升级（RTO 承诺失效） |
| 磁盘水位 | daily | ops_context.sh `disk` 字段 | >80% → 清理候选清单（旧镜像/旧备份）报站主确认 |

## §5 部署形态评估（结论留站主拍板）

| 维度 | A · 单机 docker compose（现状，O1 裁决） | B · Fly.io + Cloudflare（中止任务的方向） | C · 混合（compose 主体 + CF 仅 DNS/CDN） |
|---|---|---|---|
| 资产完成度 | **全链闭环已验收**：compose 生产/staging/test 三形态 + 观测 + 备份 + E2E + 金线 | 半成品：`deploy/fly/`（edge+2/10 服务）+ fly_*.sh 三脚本，未提交未验证 | A 基础上加 CF 免费层，增量极小 |
| 与 agent 运维的耦合 | **最优**——Hermes local/SSH backend 直达宿主，单一上下文面（一个 compose project = 全部状态） | 弱——状态散在 Fly 平台 API + CF API，agent 需学两套云面，ops_context 需重写 | 同 A |
| 单机风险 | 宿主单点（备份+RTO≤2h 兜底；异地备份 P1 在册） | 平台托管高可用 | 同 A |
| 成本/复杂度 | 已知、低 | 每服务一 app×10 + 平台计费 + 密钥分发重做（S7 形态不适配） | A+≈0 |
| 与既有裁决冲突 | 无（= O1） | 推翻 O1、§8 staging 形态、S4 双网模型、备份链全部重设计 | 无 |

**调研后推荐：A（维持单机 compose），CF 接入作 P1 增量（C 路线），Fly 整体降 P2 预案。**
理由：① NailForge 侧调研确认无任何云平台运维沉淀可迁用（见 business_loop §4），Fly 方向没有上游资产支撑；② agent 运维裁决（§2）下，compose 单宿主是 Hermes 最自然的执行面，Fly 会把闭环切成两半；③ Fly 资产完成度 20%，而 compose 链路已过验收——重写成本远大于收益。
**✅已拍板（2026-06-12）**：站主裁决走 **C 路线**（单机 compose + Cloudflare 入口层），并澄清当前机器为开发机、生产宿主待选购——容量判断与宿主选型正本 = `docs/ops/capacity_assessment.md`（T0/T1/T2 分级 + 触发条件），上线载体 = `runbooks/production_launch.md`。deploy/fly/ 与 scripts/fly_*.sh 按 T2 预案**归档入仓**（deploy/fly/README.md 注明完成度与启用条件）。Hermes 接线 = 站主暂缓（「暂时不用，先完成部署」），本文 §2.2 接线步骤保持就绪。销项记录见 OPEN_ISSUES §7.15。
注：agent 操作面（ops_context/release/rollback/restore + 巡检 cron）的执行宿主 = **生产机**（Hermes SSH backend 指向生产宿主），不是开发机。

---

> **DoD（本文验收）**：① Hermes（或任意 agent）仅凭 `ops_context.sh` 输出 + `runbooks/` 即可在无人指导下完成一次发布、一次回滚、一次单库恢复演练；② A1-A33 任一告警在 alert_dispatch.md 有初检命令与处置动作；③ §4 巡检目录每行的读数命令均可直接执行。
