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
- 生产二进制分发:**自托管预编译二进制**(§9 落地,2026-06-13)——发布管线交叉编译
  多平台二进制上传 MinIO,gateway 公开端点 `GET /v1/mcp/releases/*` 同源分发;
  `go build` 退居源码兜底。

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
  默认 + 凭证占位);二进制获取 = **预编译下载区为主路径**(§9:自动识别 OS/arch
  高亮推荐、列全平台直链 + sha256 + 版本 + 赋权/去隔离指引),「从源码构建」折叠兜底;
  鉴权双通道(邮箱+密码推荐 / JWT 短会话)+ 凭证只写本机 mcp.json 安全提示;
  工具清单表;计费提示(一炉 500 credits / 首免 / 轮询 ≥5s)+ 钱包充值入口链接;常见
  错误人话说明(`ErrInsufficient` / `insufficient_materials` / `TooManyActiveSessions`)。
- **复用组件**:新增 `web/components/mcp/CopyBlock.tsx`(复制即 toast,复用站点
  `--ws-*` token 样式);其余用既有 `Card`/`Chip`/`Button`/`toast`。纯前端新增 +
  layout 加一个菜单项,未触后端、未触 forge/wallet/pricing/payment 在途文件。
- **质量门**:web typecheck + vitest(72) + `next build`(`/me/mcp` 预渲染静态)全绿;
  本地 mock 栈浏览器实测页面渲染与一键复制正常。

## 9. 预编译二进制自托管分发(站主裁决:仅凭网站即可下到可运行二进制)

> 2026-06-13 落地。站主追加约束:面向「只有网站访问、没有 Git/GitHub、也没有 Go
> 工具链」的普通用户——必须仅凭 windborneos.com 就能下到能直接运行的二进制。

### 9.1 机制选型:自托管(MinIO + gateway 公开路由),非 GitHub Release

候选 B(GitHub Release assets)**作废**:本仓库为 GitHub Free **私库**,release 资产
下载需 GitHub 鉴权,普通访客拉不到——与「仅凭网站即可下载」直接冲突。

选 **A · 自托管**,理由 = 完全复用既有基建,改动小、运维稳:

- 栈内已有 MinIO(`deploy/docker-compose.yml`)+ 既有 artifact 分发先例(skills/assets
  签名下载,OPEN_ISSUES §7.5);
- gateway 已是 Go 反向代理且支持 `public`(免 JWT)路由,加一条公开下载路由零新组件;
- 产物**流式经 gateway 回源**(非 302 跳 storage 子域),下载链路始终在 apex
  `windborneos.com` 同源上,既不暴露对象存储、也不被 `/me/*` 鉴权拦截。

### 9.2 下载端点(gateway,公开,免 JWT)

`backend/internal/gateway/releases.go`,在 `ServeHTTP` 中先于 `routeFor` / `/me/*` 命中:

| 路由 | 产物 | Content-Type | 说明 |
|---|---|---|---|
| `GET /v1/mcp/releases`(或 `/manifest.json`) | manifest.json | `application/json` | 版本 + 平台矩阵 + 各平台 sha256/size |
| `GET /v1/mcp/releases/checksums.txt` | checksums.txt | `text/plain` | 标准 `<sha256>  <filename>`,可 `shasum -a 256 -c` |
| `GET /v1/mcp/releases/{os}/{arch}` | 二进制 | `application/octet-stream` | `Content-Disposition: attachment`,文件名 `windborne-mcp_<os>_<arch>[.exe]` |

- 平台 allow-list = `darwin/{arm64,amd64}` / `linux/{amd64,arm64}` / `windows/amd64`;
  非清单平台 404,allow-list 同时杜绝路径穿越/任意对象读取。
- 对象键**无版本、`mcp-releases/current/` 前缀就地覆盖**:gateway 不需知道版本串即可
  服务「最新」,版本只活在 manifest.json / checksums.txt 内容里。键 = `<os>_<arch>`
  /`manifest.json`/`checksums.txt`。
- gateway 通过 `objectstore.(*MinIO).Open`(新增,流式 `GetObject`+`Stat`)读 MinIO 内网
  端点;缺对象 → `ErrObjectNotFound` → 404(区分发布在途 vs 故障 502)。无 MinIO 凭证
  (dev)退化为内存 store,端点 404 至发布。`Cache-Control: public, max-age=300`。

### 9.3 发布管线(交叉编译 + 上传)

- `scripts/build_mcp_release.sh [VERSION] [OUT_DIR]`:对矩阵 `GOOS/GOARCH go build
  -trimpath -ldflags "-s -w -X main.version=<tag>"`,产物 `windborne-mcp_<os>_<arch>[.exe]`
  + `checksums.txt` + `manifest.json`(`{version, built_at, platforms[]{os,arch,
  filename,sha256,size}}`)。优先用宿主 `go`,缺失则用 `golang:1.25-alpine` 容器(对齐
  `backend/Dockerfile`),发布机只需 Docker。产物落 `dist/mcp`(已 gitignore,二进制不入 git)。
- `scripts/publish_mcp_release.sh [OUT_DIR]`:用 `minio/mc` 容器**共享 minio 容器网络
  命名空间**(`--network container:<minio_cid>`)免去网络名耦合,凭 `.env` 的
  `MINIO_*` 上传到 `mcp-releases/current/`(版本无关键)。
- 集成点:`scripts/release.sh` 末尾新增 best-effort 步 `mcp_release`(verify 之后,
  失败仅告警不拖垮已健康的发布);`make mcp-release` 供手动重跑。

### 9.4 Web 下载区(§8 页面 §1 改造)

`web/components/mcp/DownloadPanel.tsx`(client):挂载拉 manifest → **自动识别 OS/arch**
(navigator.userAgent/platform;Mac UA 常伪报 Intel,故 darwin 默认推 arm64 并提示 Intel
选 amd64)高亮推荐项 + 大号下载按钮 → 列全平台直链(`<a download>`,同源)+ size +
可点击复制的 sha256 + 版本 + checksums.txt 链接 → 「下载后(赋权 chmod +x / macOS
去隔离 `xattr -d com.apple.quarantine` / 放固定路径填 command 绝对路径)」`CopyBlock`
指引。manifest 未发布(404)静默降级,由折叠的「从源码构建」兜底。复用既有 `CopyBlock`
与 `--ws-*` token,与原页观感一致。

### 9.5 发布后验证清单(CD 真正产出二进制后)

1. `curl -fsS https://windborneos.com/v1/mcp/releases/manifest.json | jq .version` 出当次 tag;
2. `curl -fsSL -o /tmp/wbmcp https://windborneos.com/v1/mcp/releases/darwin/arm64` 且
   `shasum -a 256 /tmp/wbmcp` 与 manifest/checksums 对得上;
3. 任挑一 linux 产物 `chmod +x` 后跑(无凭证应打印 WARN 并停在 stdio,即二进制可执行);
4. 浏览器开 `/me/mcp`:下载区显示版本、推荐项高亮、各平台直链 200、sha256 复制可用;
5. 确认下载全程同源 `windborneos.com`、未登录也可拉(免 JWT)。
