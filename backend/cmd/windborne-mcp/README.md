# windborne-mcp — Windborne 锻造 MCP Server

把 Windborne 的公网锻造面(gateway `/v1/**` + `/me/**`)封装成 MCP(Model Context
Protocol)stdio server,让 Cursor / Claude Desktop / 任意 MCP 客户端里的 agent 可以
直接提交锻造、轮询进度、下载 nail 包、**升级已有 nail**、自查钱包余额。

- 零依赖:协议层手写(tools-only profile 只需 initialize / tools/list / tools/call),
  无第三方 SDK,跟随 `backend/` 的 Go 工具链构建与测试。
- 凭证只进 env,不进任何持久化;server 内部负责密码登录 + access token(15min TTL)
  到期后的 refresh 轮换与重登录,工具调用方无感。
- 实现:`backend/internal/mcp/`(协议 `server.go` / API 客户端 `client.go` /
  工具 `tools.go` / nail 包解析 `nailpack.go`),入口 `backend/cmd/windborne-mcp`。

## 获取二进制

**推荐:直接下载预编译二进制(无需 Go 工具链)。** 登录后访问站内
[`/me/mcp`](https://windborneos.com/me/mcp) 下载区,会自动识别你的 OS/arch 给出推荐版本;
或直接走同源公开端点(免登录,mcp_access_spec §9):

```bash
# 自动选平台示例(macOS Apple 芯片):
curl -fsSL -o ~/bin/windborne-mcp https://windborneos.com/v1/mcp/releases/darwin/arm64
chmod +x ~/bin/windborne-mcp
# macOS 首次运行被 Gatekeeper 拦截时去隔离:
xattr -d com.apple.quarantine ~/bin/windborne-mcp 2>/dev/null || true
```

平台矩阵:`darwin/arm64`、`darwin/amd64`、`linux/amd64`、`linux/arm64`、`windows/amd64`。
版本与 sha256 见 `https://windborneos.com/v1/mcp/releases/manifest.json` 与
`/v1/mcp/releases/checksums.txt`(可 `shasum -a 256 -c checksums.txt` 校验)。

### 兜底:从源码构建(需 Go 工具链)

```bash
cd backend && go build -o ~/bin/windborne-mcp ./cmd/windborne-mcp
```

## 配置(env)

| 变量 | 必填 | 说明 |
|---|---|---|
| `WINDBORNE_BASE_URL` | 否 | gateway 地址,默认 `https://windborneos.com`;本地联调指 `http://127.0.0.1:18088` |
| `WINDBORNE_PROVIDER_UID` | 推荐 | 登录账号(邮箱)。与 `WINDBORNE_PASSWORD` 成对,server 自动登录+续期,**最稳** |
| `WINDBORNE_PASSWORD` | 推荐 | 登录密码 |
| `WINDBORNE_JWT` | 可选 | 预签 access token 直用。注意 access TTL 仅 15min 且无法续期,只适合一次性短会话 |

### Cursor(`~/.cursor/mcp.json` 或项目 `.cursor/mcp.json`)

```json
{
  "mcpServers": {
    "windborne": {
      "command": "/Users/you/bin/windborne-mcp",
      "env": {
        "WINDBORNE_BASE_URL": "https://windborneos.com",
        "WINDBORNE_PROVIDER_UID": "you@example.com",
        "WINDBORNE_PASSWORD": "your-password"
      }
    }
  }
}
```

### Claude Desktop(`claude_desktop_config.json`)

```json
{
  "mcpServers": {
    "windborne": {
      "command": "/Users/you/bin/windborne-mcp",
      "env": {
        "WINDBORNE_BASE_URL": "https://windborneos.com",
        "WINDBORNE_PROVIDER_UID": "you@example.com",
        "WINDBORNE_PASSWORD": "your-password"
      }
    }
  }
}
```

## 工具清单

| 工具 | 作用 | 关键参数 | 对应端点 |
|---|---|---|---|
| `forge_submit` | 提交锻造订单 | `intent_brief`(≤4000 字符)、`materials_ref?`、`idempotency_key?` | `POST /v1/forge` |
| `forge_status` | 查进度:状态/当前节点/已完成节点/重锻轮次/token 消耗/flags/验收态,终态给 `skill_id` 或 `fail_reason` 解释 | `forge_id` | `GET /v1/forge/:id` |
| `forge_result` | 终态取产物:签名 URL + 把 `nail_pack.zip` 下载到本地路径 | `forge_id`、`output_dir?` | `GET /me/skills/:id/download` |
| `nail_upgrade` | 升级已有 nail(见下) | `upgrade_brief` + 三选一 `nail_path` / `skill_id` / `asset_ref`,`idempotency_key?` | 组装后走 `POST /v1/forge` |
| `wallet_balance` | 钱包自查:balance/reserved/available/free_forge_quota | — | `GET /me/wallet` |

**没有 `materials_search`**:原料场检索 `/internal/materials/search` 是 internal 网内
端点(api_spec §5.2),gateway 从不代理 `/internal/**`,对外没有可封装的检索面;锻造
流水线的 materials 节点会自动用它,agent 不需要直接调。

## 升级 nail 的工作方式

后端**没有专门的升级/重锻端点**——forge_jobs 的 "reforge 轮次" 是单次锻造 job 内部
fire⇄earth 的审查回炼循环,不是跨 nail 的升级语义。所以升级 = **带着旧 nail 的要点
重新下单**:

1. 取旧包:本地 `nail_pack.zip` 路径,或 `skill_id`(自己锻的,owner 下载),或
   `asset_ref`(买来的包,权益下载);
2. 解析 `manifest.json`(锻造规格 spec)与 `SKILL.md`;
3. 组装升级版 intent_brief:`升级诉求(永不截断) + 原锻造规格摘要(超预算时截断)`,
   总长卡在 4000 字符 gate 内;
4. 提交新锻造订单(正常计费),产出一个**新的** nail 包/skill,旧 nail 不受影响。

## 计费提示

- 一炉 = 预留 **500 credits**(账号有 `free_forge_quota` 时首炉免费);锻造成功扣除,
  失败/超时自动退还。`nail_upgrade` 是新订单,同样计费。
- 余额不足时 `forge_submit` 返回结构化错误 `ErrInsufficient`(advice 提示先查
  `wallet_balance`);充值走站内购买 credits pack,MCP 不代购。
- 轮询礼仪:gateway 限流 100 req/min/IP,建议 `forge_status` 间隔 ≥5s(单炉典型
  3-8 分钟)。

## 错误形态

工具失败以 MCP `isError` 结果返回结构化 JSON:
`{"error_code","http_status","message","advice"}`,error_code 即 api_spec §0.1 闭集
(`ErrInsufficient` / `ErrTokenBudgetExceeded` / `TooManyActiveSessions` /
`ForgeQueueSaturated` / `AssetNotEntitled` / `DownloadPending` …),终态 failed 的
`fail_reason`(如 `insufficient_materials` 缺料驳回、`escalate_abort` 重锻轮次耗尽)
附带中文解释与下一步建议。

## 测试

```bash
cd backend && go test ./internal/mcp/        # 单测(协议/客户端/工具/nail 包解析)
SMOKE_SKIP_BUILD=1 scripts/mcp_smoke.sh      # 集成:compose.test 栈 + 真 MCP 客户端序列
```

集成冒烟证据见 `docs/integration/2026-06-13_mcp/`。
