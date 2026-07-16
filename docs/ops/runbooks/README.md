# runbooks/ · agent 可消费运维剧本（格式规范）

> 消费主体 = Hermes agent（`docs/ops/agent_ops_loop.md` §2），站主为升级终点。
> 写法约束：判据必须机器可验（exit code / PromQL / 探测命令），禁止"视情况而定"类措辞。

## 文档 schema（每份 runbook 必含）

```yaml
---
runbook: <id>
trigger: <什么环境上下文触发本剧本：告警名 / 指令 / cron>
authorization: auto | confirm_required   # agent_ops_loop §2.1 授权级别
risk: low | medium | high
---
```

正文五段（按序）：

1. **Preconditions** — 前置检查表：每行 = 检查命令 + 通过判据（exit 0 / 输出匹配）。任一不过 → 终止，不产生副作用（X1 公设）。
2. **Steps** — 操作步骤：每步 = 命令 + 成功判据 + 失败时跳转（重试 n 次 / 转回滚段 / 升级）。
3. **Verify** — 终态验证：命令 + 判据。
4. **Rollback / Cancel** — 本剧本副作用的取消路径（X4 公设）；无副作用则写 `none`。
5. **Escalate** — 升级条件 + 升级时必须附带的证据（OPS_STEP 输出 / logs 片段 / ops_context JSON）。

## 操作脚本输出契约（scripts/ 侧）

- 逐步输出 `OPS_STEP <name> OK|FAIL <detail>`；末行 `OPS_RESULT OK|FAIL`。
- exit 0 = 成功；1 = 步骤失败（看 Rollback 段）；2 = 用法/前置不满足（无副作用，可修参重试）。

## 目录

| runbook | trigger | authorization |
|---|---|---|
| `production_launch.md` | 站主上线指令（一次性：裸机 → 全栈 → 金线） | **confirm_required** |
| `release.md` | 发布指令 / 候选 tag 就绪 | auto（staging 闸内） |
| `rollback.md` | 发布验证失败 / A1 等 page 告警归因新版本 | auto（回已知好 tag）|
| `restore_pg.md` | 数据损坏 / 恢复演练 cron | **confirm_required** |
| `alert_dispatch.md` | 任一 A1-A33 告警 firing | 按行内标注 |
| `feedback_triage.md` | 反馈积压巡检（BL-1） | auto（只读+归类建议） |
| `material_review.md` | 缺矿工单巡检（BL-4）/ 蒸馏复核 | 复核动作 confirm_required |
| `local_test.md` | 本机长期联调 / 分支切换后回归 | auto |

维护规则（X2 公设）：每次真实处置后，把新发现的判据/坑回写对应 runbook 并在文尾 changelog 记一行。
