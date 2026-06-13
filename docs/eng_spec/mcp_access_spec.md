# Windborne · MCP 接入 Spec(windborne-mcp)

> 2026-06-13 落地。站主裁决:「开启下 mcp,agent 可以调用 mcp 锻造,升级 nail」。
> 本 spec 是 MCP 接入面的设计正本;使用文档见 `backend/cmd/windborne-mcp/README.md`,
> 集成证据见 `docs/integration/2026-06-13_mcp/`。

## 1. 定位与边界

- **windborne-mcp 是一个纯客户端**:stdio 形态的 MCP server,跑在用户/agent 本机,
  以普通用户身份走公网 gateway(`/v1/**` + `/me/**`)。它**不引入任何新后端端点、
  不触 internal 网、不改计费语义**——后端面对 MCP 调用与面对 web 前端完全同形。
- 协议:MCP tools-only profile(initialize / ping / tools/list / tools/call),
  newline-delimited JSON-RPC over stdio;协议版本协商支持 2024-11-05 / 2025-03-26 /
  2025-06-18。手写实现(~200 行),零第三方依赖——理由:tools-only 面足够小,
  自有实现比引 SDK 维护成本更低,且与 backend Go 工具链(build/vet/test)同质量门。
- 代码:`backend/internal/mcp/`(`server.go` 协议层 / `client.go` 认证客户端 /
  `tools.go` 工具层 / `nailpack.go` nail 包解析与升级 brief 组装),入口
  `backend/cmd/windborne-mcp/main.go`。

## 2. 认证与会话(env-only)

| env | 语义 |
|---|---|
| `WINDBORNE_BASE_URL` | gateway 基址,默认 `https://windborneos.com` |
| `WINDBORNE_PROVIDER_UID` + `WINDBORNE_PASSWORD` | 推荐通道:server 启动后惰性 `POST /v1/auth/login/password`,持有 `{jwt, refresh}`;任意请求 401 → 先 `POST /v1/auth/refresh` 轮换(S2 账本式),refresh 族被吊销则回退重登录,**单次重试**后透传错误 |
| `WINDBORNE_JWT` | 替代通道:预签 access token 直用(15min TTL 不可续期,仅短会话) |

选择密码通道为「最稳」的依据:access TTL 15min(api_spec §0)对长锻造会话(3-8min/炉
+ 轮询)必然跨期;refresh 30d + 一次一换语义已在 account 服务落地,客户端按规约消费即可。
凭证只存进程内存,不落盘。

## 3. 工具契约(5 工具)

| 工具 | 上游端点 | 入参 | 出参要点 |
|---|---|---|---|
| `forge_submit` | `POST /v1/forge` | `intent_brief`(必填,客户端预检 ≤4000 字符)、`materials_ref?`、`idempotency_key?`(透传 `Idempotency-Key` 头) | `{forge_id, status, billing, next}` |
| `forge_status` | `GET /v1/forge/:id` | `forge_id` | JobView 投影:`status/phase/current_node/nodes_done[]/reforge_round{round,max}/tokens_spent/flags/acceptance_state`;done → `skill_id` + 取产物提示,failed/rejected → `fail_reason` + 闭集中文解释 |
| `forge_result` | `GET /me/skills/:id/download`(owner 路径) | `forge_id`、`output_dir?` | 校验终态 done → 由 `skill_id` 取签名 URL → 下载 `nail_pack.zip` 落本地 → `{skill_id, signed_url, expires_at, local_path, bytes, nail{name,version}}` |
| `nail_upgrade` | 组装后 `POST /v1/forge` | `upgrade_brief`(必填)+ 三选一 `nail_path`(本地 zip)/ `skill_id`(owner 下载)/ `asset_ref`(buyer 权益下载 `GET /v1/assets/:ref/download`)、`idempotency_key?` | `{forge_id, status, upgraded_from{name,version,forge_id}, intent_brief(组装结果,可审计), billing, next}` |
| `wallet_balance` | `GET /me/wallet` | — | `{balance, reserved, available, free_forge_quota}` + 计费注释 |

**`materials_search` 刻意不提供**:`/internal/materials/search` 是 internal 网内
端点(api_spec §5.2),gateway 从不代理 `/internal/**`(S4),对外没有检索面;
锻造流水线 materials 节点内部自动调用,agent 无需直达。若 P 后续把检索面开到
`/v1/**`,在 `tools.go` 加一个工具即可。

## 4. 「升级 nail」语义裁定(本 spec 的关键裁决)

**调研结论:后端没有专门的升级/重锻端点。**`forge_jobs` 的 reforge 概念
(`progress.reforge_round`,FORGE_DOMAIN_RESOLUTION R5)是**单次锻造 job 内部**
fire⇄earth 审查驳回后的回炼轮次(MAX_REFORGE 顶格则 `escalate_abort`),与
「升级一个已交付 nail」无关;skills 行不可变,version 由锻造产物自带。

因此升级走**新订单组装**:

1. 取旧包字节(三选一来源,见 §3);
2. `ParseNailPack`:解析 `manifest.json`(`name/version/forge_id/spec`——spec 是
   confirm 节点的锻造规格全文)与 `SKILL.md`;
3. `BuildUpgradeBrief`:`升级诉求(永不截断) + 原 spec 摘要(无 spec 时回退
   SKILL.md;超预算从尾部截断并打标)`,总长卡 `INTENT_MAX_CHARS=4000` gate 内,
   头部显式声明「保留既有能力,在此基础上升级」+ 旧包 name/version/forge_id 溯源;
4. `POST /v1/forge` 正常下单——**新 forge、新 skill、新 artifact,正常计费
   (500 credits / free quota),旧 nail 与既有权益不受任何影响**。

不新增后端端点的理由:锻造流水线本身就是「intent → 规格确认 → 锻造」,旧包要点
进 intent 即复用全部既有质量门(confirm 监理、materials RAG、earth 审查、验收);
专门端点(如 fork-from-skill)收益只是省一次包下载,留作 P2 再议。

## 5. 错误形态

工具失败 = MCP `CallToolResult.isError=true` + 结构化 JSON 文本
`{error_code, http_status, message, advice}`:

- `error_code` 直通 api_spec §0.1 闭集;advice 表覆盖 `ErrInsufficient`(402,指引
  wallet_balance 自查)/ `ErrTokenBudgetExceeded` / `ValidationError` /
  `TooManyActiveSessions` / `ForgeQueueSaturated` / `AuthFailed` / `ErrNotFound` /
  `SkillNotOwned` / `AssetNotEntitled` / `DownloadPending`(202 在途,重试同调用)/
  `RateLimited`(gateway S6);
- 终态 failed 的 `fail_reason` 闭集(pipeline:`insufficient_materials` /
  `plan_rejected` / `escalate_abort` / `ttl_release` / `flags_incomplete` /
  `*_failed`)逐项配中文解释与下一步动作;
- 协议级错误(未知工具/坏参数/未知方法)按 JSON-RPC -32601/-32602/-32700。

## 6. 测试与证据

- 单测 `backend/internal/mcp/*_test.go`:协议握手/版本协商/tools list+call/isError
  分流/未知方法;客户端登录-复用-401 刷新重试-错误解码-Idempotency-Key 透传-
  asset_ref 转义;nail 包解析与升级 brief 预算(截断保升级诉求);五工具参数校验、
  JobView 投影、产物下载落盘、升级链路、错误 advice。
- 集成 `scripts/mcp_smoke.sh` + `scripts/mcp_smoke_driver.py`(真 MCP 客户端序列,
  compose.test 栈):wallet → submit → poll → result 下载 → **nail_upgrade(本地
  zip)→ 二次锻造 → 升级包下载** → 错误路径 → 计费核对(首炉 free quota、二炉扣
  500)。证据 `docs/integration/2026-06-13_mcp/`。

## 7. 运维注意

- gateway 限流 100 req/min/IP(S6):README 要求轮询间隔 ≥5s;`RateLimited` 有 advice。
- MCP server 与 web 前端共享同一账号体系与配额——`TooManyActiveSessions`(429)
  对 agent 并发多炉是预期挡板。
- 生产二进制分发:当前 = 用户自 `go build`(README);打包进 release 工具链留 P1。

## 8. Web 接入说明页(站点前端落地)

> 2026-06-13 落地。站主指令:「添加 MCP 配置页说明」——在登录后账户区给用户一个照着接
> 入的说明页。

- **落点**:`web/app/(app)/me/mcp/page.tsx`,路由 `/me/mcp`,挂在账户区(`(app)` 组,
  走现有 AuthGuard——未登录静默 refresh 一次失败跳 `/login`)。入口加在账户菜单与移动
  抽屉的 `ACCOUNT_ITEMS`(`web/app/(app)/layout.tsx`):「MCP 接入」,位于「订单」与
  「意见反馈」之间。选账户区而非营销区,因为接入必须用用户自己的账号凭证。
- **内容**(全部以本 spec 与 `backend/cmd/windborne-mcp/README.md` 为权威,真实性纪律
  下不编造未实现的功能/分发):MCP 一句话定位 + 5 工具能做什么;一键复制的 mcp.json
  配置块(Cursor `~/.cursor/mcp.json` 与 Claude Desktop,含 `WINDBORNE_BASE_URL`
  默认 + 凭证占位);二进制获取以 README 现状为准(用户自 `go build`,未承诺 release
  分发);鉴权双通道(邮箱+密码推荐 / JWT 短会话)+ 凭证只写本机 mcp.json 安全提示;
  工具清单表;计费提示(一炉 500 credits / 首免 / 轮询 ≥5s)+ 钱包充值入口链接;常见
  错误人话说明(`ErrInsufficient` / `insufficient_materials` / `TooManyActiveSessions`)。
- **复用组件**:新增 `web/components/mcp/CopyBlock.tsx`(复制即 toast,复用站点
  `--ws-*` token 样式);其余用既有 `Card`/`Chip`/`Button`/`toast`。纯前端新增 +
  layout 加一个菜单项,未触后端、未触 forge/wallet/pricing/payment 在途文件。
- **质量门**:web typecheck + vitest(72) + `next build`(`/me/mcp` 预渲染静态)全绿;
  本地 mock 栈浏览器实测页面渲染与一键复制正常。
