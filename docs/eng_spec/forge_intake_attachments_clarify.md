# Forge intake: attachments + intent clarification (设计正本)

> 站主需求「锻造，缺少附件的上传，用户意图的澄清」。给锻造进件补两项能力，落地于
> Forge BC（nailforge svc + forge-worker pipeline）+ gateway 透传 + web 前端。本文是
> 简短设计正本；端点契约回写 `api_spec.md §5`，流水线语义回写 `forge_order_loop_spec.md`，
> 前端交互回写 `UX_DESIGN/INTERACTION_SPEC`。

转换器范式底座不变：DeepSeek 是转换器（检索原料 + 转换），不凭空创作。两项能力都顺着
这条线设计——**附件 = 用户带入的额外原料**（要在 nail 做 provenance 标注），**澄清 = 在
扣费/进 fire 之前补全意图**（与 confirm 原料充分性闸协同：澄清补意图，confirm 判原料）。

---

## A. 附件上传（额外原料/上下文）

### 通道
前端 → gateway（`/v1/forge/*` 既有 JWT 路由，注入 `X-Account-Id`，反代直通 multipart）
→ nailforge（持 `objectstore.Store`）→ MinIO。无需改 gateway 路由表。

### 端点
| Method | Path | Auth | 说明 |
|---|---|---|---|
| POST | `/v1/forge/attachments` | jwt | multipart `file`（+ 可选 `draft_id`）→ `201 {draft_id, attachment:{id,filename,content_type,size_bytes,kind}}`；首传不带 draft_id 服务端生成 |
| GET | `/v1/forge/attachments?draft_id=` | jwt+owner | 列出该 draft 自己上传的附件（提交页回显/删除前置） |
| DELETE | `/v1/forge/attachments/{id}` | jwt+owner | 删除未绑定附件（提交前可撤） |
| GET | `/internal/forge/{id}/attachments` | internal | forge-worker 读取：含 `extracted_text`（文本类）/ 元信息（二进制类） |

`POST /v1/forge` 扩 1 个可选入参 `attachment_draft_id`：受理成功时把该 draft 下、属本账号、
未绑定的附件原子绑定到新 `forge_id`（`MaterialsRef` 复用既有列承载 draft 关联留作 P2）。

### 限制（合理默认，env 可调）
- 单文件 ≤ `FORGE_ATTACHMENT_MAX_BYTES`（默认 5 MiB）。
- 每 forge ≤ `FORGE_ATTACHMENT_MAX_COUNT`（默认 5）。
- 类型白名单：文本类 `text/markdown text/plain text/csv application/json`（直接抽取正文喂流水线）；
  二进制类 `application/pdf image/png image/jpeg image/webp image/gif`（**只记录元信息**，当前 LLM
  不解析图片/pdf，nail 注明「来源=用户附件（未机读）」，不假装解析）。白名单外 → `400 ValidationError`。

### 对象布局 / 存储
- 对象键：`forge_attachments/<draft_id>/<attachment_id>__<sanitized-filename>`（每次 forge 一个
  命名空间）。
- 表 `forge_attachments`：`id, draft_id, account_id, forge_id?(绑定后填), filename, content_type,
  size_bytes, object_key, kind(text|binary), extracted_text?, created_at`。归属 = `account_id`，
  越权读/删 → `ErrNotFound`（不泄存在性）。

### 进入流水线（forge-worker）
worker `Run` 起手经 control plane `Attachments(forgeID)` 取附件 → 渲染 `attachmentsCtx`：
文本类内联正文（rune cap）、二进制类列元信息（filename/type/size + 未机读说明）。注入：
- **wind**：解析意图时把附件作为补充上下文；
- **confirm**：原料充分性判定把附件计为「用户带入的原料」（[intent]-类来源，可补足缺料）；
- **fire**：作为可引用 provenance 源，引用记 `[source: attachment <filename>]`。
- **manifest**：`manifest.attachments = [{filename, content_type, kind}]`，nail 产物显式标注用户
  附件来源——附件不被无声吞掉。

---

## B. 用户意图澄清（复活 deferred 的 clarify）

### 计费纪律（先讲，因为它决定状态机落点）
既有计费链：受理时 `reserve`（仅**预留**不扣），engrave 时 `commit`（**才扣**），失败 `release`
（零扣）。**澄清发生在 fire/commit 之前，全程只持 reserve hold，绝不 commit**——天然满足
「澄清阶段不扣费」，与零扣费驳回一致。澄清完成后进入正式锻造（fire→commit）再按现有计费。

### 状态机
`forge_jobs.status` 闭集加 `clarifying`：`pending → queued → (clarifying ⇄ queued) → forging
→ done|failed|rejected`。`clarifying` 为非终态（计入活跃会话闸）。

无交互阻塞的 worker 设计（worker 是无状态 JetStream 拉取消费者，不能挂起等用户）：
1. worker 跑 wind 后做**澄清路由判定**（LLM 自判，路由决策，符合操作手册口径）：wind 输出
   可附 `{"clarify":{"needed":bool,"questions":[..]}}`；若 needed 且还有澄清轮次余额且
   `CLARIFY_ENABLED`，worker 调 `POST /internal/forge/{id}/clarify-request`（落 `forge_clarify_turns`
   一行 pending + job 翻 `clarifying`），随后**结束本条消息**（ack，reserve 继续持有）。
2. 用户 `POST /v1/forge/{id}/clarify {clarify_turn_id, answer|skip}` 回答 → 记 answer、job 翻
   `queued`、**重新入队**（Nats-Msg-Id 带轮次后缀避开 2min 去重窗）。worker 再取，wind 看到
   澄清 Q&A 历史（control plane `ClarifyHistory`），按轮次已用直通不再澄清（或至多
   `CLARIFY_MAX_ROUNDS` 轮），继续 fire。
3. **超时**：后台 sweeper 把 `clarifying` 超 `CLARIFY_DEADLINE`（默认 24h）未答的 job → `release`
   + `rejected(fail_reason=clarify_timeout)`（零扣）。**跳过**：用户答 `skip:true` 直接进锻造（按
   wind 的声明式假设兜底，不破坏「一把过」体验）。

### 触发纪律（不破坏一把过）
意图清晰时 wind 判 `clarify.needed=false` → 不打断直通（既有体验不变）。澄清仅在意图模糊/
信息不足时触发，由 LLM 判定。与 reforge 轮次 / acceptance / flags 上报正交不冲突
（clarify 在 fire 之前，flags 从 materials_retrieved 起算未受影响）。

### 端点
| Method | Path | Auth | 说明 |
|---|---|---|---|
| POST | `/v1/forge/{id}/clarify` | jwt+owner | `{clarify_turn_id, answer?, skip?}` → `200` job 视图；守卫：非 `clarifying`/终态→`ForgeSessionClosed`(409)，非最新 pending turn→`ClarifyTurnStale`(409) |
| POST | `/internal/forge/{id}/clarify-request` | internal | worker 提问：`{questions:[..]}` → 落 turn + job→clarifying |

`GET /v1/forge/{id}` 增 `pending_clarify?: {turn_id, questions:[..], asked_at}`（status=clarifying 时）。

### 表
`forge_clarify_turns`：`id, forge_id, turn_seq, questions jsonb, answer?, status(pending|answered|
skipped|expired), created_at, answered_at?`。

---

## 与在途 P0 的隔离
另一 agent 在修 `/me/wallet` 登录态鉴权（gateway/前端 auth）。本任务不动 auth 中间件 / wallet
文件；gateway 仅复用既有 `/v1/forge/*` 路由（零改动）。发布交由后续统一 CD，本波只到代码改好
+ 本地验证。
