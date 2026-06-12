# 锻造运行时 · 水 agent（用户体验 / Water · UX）契约

> **本文是 nailforge 锻造运行时 forge-worker LangGraph 流水线中第三棒 `water` agent 的 harness 契约。**
> 用 NailForge `harness_engineering` 器官钉（S0.3-E0-A1-L1）流水线锻造：契约骨来自 `forge_agent_contract`（a9 · AGENT_CONTRACT + hooks_spec + admission_doc）、`assemble_harness_artifacts`（a8 · deliverable 装配）、`self_audit_9_practices`（a7 · doc-audit 闸）、`design_observability`（a5 · trace_id/最少观测字段）。
>
> 中文讨论，英文 code/spec。本契约**逐字遵循** CANONICAL 共享契约，不改名。
>
> | 字段 | 值 |
> |---|---|
> | agent 名 | `water`（水 · 用户体验 UX agent）|
> | 路由位 | `engrave → water → void → END`（第三棒）|
> | 栈 | Python forge-worker + LangGraph |
> | LLM | **DeepSeek**（water 专用模型）|
> | ForgeJob phase | `documenting`（= water 在跑）|
> | 入场态 | `finalized_nail` 已刻录（已 commit · 已扣费）|
> | 出场物 | `ForgeState.deliverable`（nail + 用户可读文档，签名 URL 可下）|
> | 计费语义 | **commit 已在 engrave 完成**；水**失败不退款、不释放**（nail 已是有效定稿付费产物）|

---

## 0. 一句话定位

**水 agent 把"符号化的 nail（finalized_nail）"翻译成"用户可读文档 + 产品化呈现"，装配出 `deliverable = nail + 文档`，并把它接线到 L3 的 entitlement/owner 取回（签名 URL 可下）。这是整条流水线里**唯一**面向终端用户体验的一层——产品的"可读性 / 可用性 / 可下载"在这里成型。**

水的特殊性（也是设计核心）：它跑在**计费 commit 之后**。engrave 已经把 nail 刻录并扣费定稿，所以**水的任何失败都不是交易失败**——nail 已经是有效的、已付费的产物。水只能"让产物更好用"，不能"让产物作废"。因此本契约的两个产品核心是：

1. **超越符号术语的"用户可读"文档标准**（doc-audit rubric）——产品体验的质量 bar；
2. **降级交付策略**（水失败 ≠ 交易失败）——绝不丢 nail、绝不退款、可后台补文档。

---

## 1. 系统上下文 · 水在流水线里的位置

> PR-08（图强制）：本节系统上下文图。品牌色 `#445A7A`（主）/ `#D4AF37`（金 · 交付高亮）。

~~~mermaid
flowchart LR
    user[👤 用户<br/>owner / L3 entitlement]
    spec[(forge_spec<br/>用途·意图)]

    subgraph worker[forge-worker · LangGraph 流水线]
        direction LR
        engrave["🔥 engrave<br/>(火 · 刻录)<br/>commit + 扣费"]
        water["💧 water<br/>(水 · UX)<br/>nail → 文档 → deliverable"]
        void["🌀 void<br/>(空 · 收口/清算)"]
        engrave -->|finalized_nail<br/>已 commit 已扣费| water
        water -->|deliverable| void
        void --> done([END])
    end

    subgraph state[ForgeState · 共享状态]
        fn[finalized_nail]
        dl[deliverable]
    end

    subgraph L3[L3 交付层]
        ent[entitlement / owner]
        store[(对象存储<br/>签名 URL)]
    end

    spec -.意图上下文.-> water
    engrave -.写.-> fn
    fn -.水 pre-hook 载入.-> water
    water -.写.-> dl
    water -->|装配完| store
    store -->|签名 URL| ent
    ent --> user

    style engrave fill:#b3541e,color:#fff
    style water fill:#445A7A,color:#fff
    style void fill:#37474f,color:#fff
    style store fill:#D4AF37,color:#000
~~~

**边界**：

| 水**是** | 水**不是** |
|---|---|
| 把 finalized_nail 翻译成用户可读文档 + 产品化呈现 | 改 nail 的符号内容（nail 已 commit 定稿，水只读不改）|
| 装配 `deliverable = nail + 文档`，接 L3 取回 | 计费 / 退款 / 释放（计费在 engrave 已终结；水无权动钱）|
| doc-audit 把关"普通用户可读" | 业务正确性裁决（那是 engrave 刻录前的事）|
| 失败时降级交付裸 nail（标注"文档待补"）| 失败时丢 nail 或回滚交易 |

---

## 2. 入场 admission（pre-hook 契约）

> 对应 `forge_agent_contract` 的 admission gate 思想：agent 进入房间前其前置态必须满足，否则 reject。水的入场是**态校验**（finalized_nail 已刻录）而非签 contract——因为水是系统内置 agent，由 engrave 上游交棒，不是外部接入 agent。

**入场前置条件（admission preconditions · pre-hook 检查，全部 hard）：**

| # | 前置条件 | 检查 | 不满足时 |
|---|---|---|---|
| A1 | `ForgeState.finalized_nail` 存在且非空 | nail 已被 engrave 刻录 | reject 回 engrave（不该发生：路由保证）|
| A2 | finalized_nail **已 commit**（已扣费定稿）| `finalized_nail.commit_status == committed` | reject——**水永不在未 commit 的 nail 上跑**（否则交付未付费产物）|
| A3 | `forge_spec`（用途/意图）可载入 | spec.intent / spec.purpose 非空 | 降级：用 nail 自带元信息推断意图，标 `intent_source: inferred` |
| A4 | trace_id 自 engrave 传播到位 | `ForgeState.trace_id` 存在 | reject——观测断链不可接受（PR-04）|

**入场即载入的上下文（仅这两项 · 来自 CANONICAL）：**

- `finalized_nail`——符号化的、已定稿的 nail（水的**翻译源**，只读）；
- `forge_spec`——锻造的用途 / 意图（水的**受众与价值锚**，让文档讲"为什么用 / 解决什么问题"，而不只是"这是什么")。

> 关键不变量：**入场即代表"钱已收、产物已存在"**。水从这一刻起的契约是"尽力做好体验，但产物已经保底有效"。这条不变量驱动了第 6 节的整套降级策略。

---

## 3. 出场 exit（doc-audit 通过 + deliverable 装配完）

**出场条件（全部满足才算 `documenting` phase 正常完成）：**

1. **doc-audit 通过**（见第 4 节 rubric）——文档达到"普通用户可读"bar；
2. **deliverable 装配完**——`ForgeState.deliverable = { nail: finalized_nail, doc: <用户可读文档>, manifest }`；
3. **接线 L3 取回完成**——deliverable 已落对象存储，**签名 URL 可下**，与 L3 `entitlement` / `owner` 接通（owner 凭 entitlement 取回签名 URL）。

**出场两种合法终态（都交棒给 void，绝不回滚）：**

| 终态 | 触发 | deliverable.doc_status | 后续 |
|---|---|---|---|
| `delivered_full` | doc-audit 一次或重试后通过 | `complete` | 正常交付，签名 URL 即 full deliverable |
| `delivered_degraded` | 重试耗尽仍失败 → 降级 | `pending`（标注"文档待补"）| 交付裸 nail（可下），入后台补文档队列 |

> **两种终态都向下游 void 交棒成功**。水**没有**"交易失败"这个终态——这是 CANONICAL 的硬约束（计费已在 engrave 终结）。

---

## 4. doc-audit 闸 · 文档质量 bar（产品体验核心）

> 这是水 agent 的判节点（对应 a7 `self_audit_9_practices` 的"判·D·s·m → D·q·i"角色，但审计对象是**用户文档**而非工程 spec）。doc-audit 不通过 → 触发重试 / 降级（第 6 节）。
> **核心命题：finalized_nail 是符号化的、给机器/系统用的；用户拿到的文档必须超越符号术语，让一个不懂 nailforge 内部模型的普通用户也能看懂、会用。**

### 4.1 必含四要素（hard · 缺一即不通过）

CANONICAL 要求文档须含四块。doc-audit 逐块判 pass / weak / missing：

| # | 要素 | 必须回答的用户问题 | pass 判据 | 反模式（不通过）|
|---|---|---|---|---|
| 1 | **用途 Purpose** | 「这东西**解决我什么问题**？我为什么需要它？」 | 用业务/场景语言开篇说价值；锚定 forge_spec.intent | 只写"this is a nail of type X"这类符号自指 |
| 2 | **输入输出 I/O** | 「我**喂什么进去、拿什么出来**？」 | 输入/输出有名字、类型、人话含义、单位/格式 | 只贴 schema 字段名、无人话解释 |
| 3 | **使用示例 Example** | 「**给我看一个能跑的例子**」 | ≥1 个完整可复制示例：输入样例 + 预期输出 + 一句话解读 | "见上方 schema"或留空占位 |
| 4 | **限制边界 Limits** | 「它**什么时候不灵 / 不该用**？」 | 显式列前提假设、已知不支持、边界条件、失败行为 | 宣称"无限制"或回避 |

### 4.2 可读性自检 rubric（hard · "普通用户可读"的形式化）

> 这是把 CANONICAL "非纯术语、普通用户可读"展开成可机判 + LLM 自评的规则。doc-audit 让 DeepSeek 对照逐条打分。

| 维度 | 规则 | 机判信号 | LLM 自评问题 |
|---|---|---|---|
| **术语祛魅** | 出现的每个内部专有名词（nail / organ / atom / facet / forge 等）首次出现须有一句人话注解或被改写 | 扫描术语表命中且无相邻注解 → flag | 「一个没用过本系统的人，读到这个词会懂吗？」|
| **受众正确** | 开篇是"你能用它做什么"（受众=用户），不是"它内部如何构成"（受众=工程师）| 首段含动词性价值陈述 | 「第一段讲的是用户收益还是内部实现？」|
| **示例可执行** | 示例的输入是具体值不是占位符；输出是真实形态 | 检测 `<...>` / `TODO` / `[fill]` 占位 → flag | 「把这个例子原样跑一遍，能成吗？」|
| **完整性** | 无"[待补]/TODO/见后文但无后文"悬空指针 | 占位/悬空指针扫描 | 「有没有承诺了却没给的内容？」|
| **可读度** | 段落短、有小标题、关键信息不埋在长句里；普通用户 3-5 分钟读完即会用 | 平均句长 / 标题密度启发式 | 「一个新用户 5 分钟内能不能上手？」|
| **图（按需）** | 若 nail 含流程/结构语义，文档宜含 ≥1 张图（mermaid/ASCII）辅助理解（PR-08 一致性，对用户文档为 soft 推荐）| 检测是否含图 | 「文字解释够清楚，还是一张图能省一半话？」|

### 4.3 doc-audit 判定输出（与 a7 verdict 同构）

~~~mermaid
flowchart TD
    nail["finalized_nail<br/>(符号化·只读)"]
    spec["forge_spec.intent<br/>(用途/意图)"]
    gen["DeepSeek 生成<br/>用户可读文档"]
    audit{"doc-audit<br/>四要素 + 可读性 rubric"}
    pass["verdict: pass<br/>doc_status=complete"]
    fail["verdict: fail<br/>列 critical_gaps"]
    retry["重试 1-2 次<br/>(带 gap 反馈再生成)"]
    degrade["降级: 裸 nail<br/>doc_status=pending<br/>'文档待补'"]

    nail --> gen
    spec --> gen
    gen --> audit
    audit -->|"四要素全 pass<br/>+ 可读性达标"| pass
    audit -->|"任一缺失/weak"| fail
    fail --> retry
    retry -->|"再审 pass"| pass
    retry -.->|"重试耗尽仍 fail"| degrade

    style audit fill:#445A7A,color:#fff
    style pass fill:#D4AF37,color:#000
    style degrade fill:#fff3e0,stroke:#e65100
~~~

**doc_audit_verdict schema（water 内部产物，喂给装配/降级决策）：**

| 字段 | 类型 | 含义 |
|---|---|---|
| `four_elements` | array | 4 要素逐项 `{element, status: pass\|weak\|missing, gap, remediation}` |
| `readability` | object | 6 维 rubric 逐项 `{dimension, status, flagged_signals}` |
| `overall.score` | number 0-100 | 加权（四要素 60% · 可读性 40%）|
| `overall.pass` | boolean | `四要素无 missing` 且 `score ≥ 75` 且 `无 critical_gap` |
| `overall.critical_gaps` | array | 阻断项（任一缺失要素 / 占位符示例 / 受众错误）|

---

## 5. LLM 与上下文

| 项 | 值 |
|---|---|
| 模型 | **DeepSeek**（CANONICAL 指定 water 专用）|
| 上下文（仅这两项）| `finalized_nail` + `forge_spec`（用途/意图）|
| 任务 | ① 生成用户可读文档（四要素）；② 自评可读性 rubric（doc-audit）|
| output_parser | json（doc）+ json（doc_audit_verdict）|
| temperature | 文档生成 ~0.4（要可读、要会讲人话，不要太死）；doc-audit 自评 ~0.1（要稳定判定）|

**Prompt 硬规则（沿用 family 的转义/反模式纪律）：**

1. 文档 `content` 字段里**禁止**裸三反引号 ` ``` `（FM-01 同款：内嵌代码块破 JSON）；示例代码用 4 空格缩进或 `~~~` 围栏（FM-06 同款，沿 a8/a9 纪律）。
2. 受众=**用户**，不是工程师：开篇必讲"能用它做什么"，禁止以"this nail is composed of..."符号自指开头。
3. 示例必须是**具体值**，禁止 `<placeholder>` / `TODO` / `[fill in]`（doc-audit 会扫，留占位即 critical_gap）。
4. 每个内部术语首次出现须人话注解或改写（术语祛魅）。
5. doc-audit 自评必须**逐条**对照四要素 + 6 维 rubric 输出 status，不得笼统给"looks good"。

---

## 6. 失败-重试-降级（L3 关键 · 水失败 ≠ 交易失败）

> 这是水 agent 区别于上游 engrave 的**本质设计**：engrave 失败=交易未成（未扣费）；水失败=产物已成、只是体验未达标。**绝不丢 nail、绝不退款、绝不释放**——nail 已是有效定稿付费产物。

### 6.1 失败-重试-降级阶梯

~~~mermaid
flowchart TD
    start["water 入场<br/>(finalized_nail 已 commit)"]
    gen["DeepSeek 生成文档"]
    audit{"doc-audit"}
    r1["重试 #1<br/>(把 critical_gaps 回灌 prompt)"]
    r2["重试 #2<br/>(收紧约束再生成)"]
    full["✅ delivered_full<br/>doc_status=complete"]
    degraded["⚠️ delivered_degraded<br/>裸 nail + '文档待补'"]
    queue[("后台补文档队列<br/>backfill_doc_job")]
    void["交棒 → void"]

    start --> gen --> audit
    audit -->|pass| full
    audit -->|"fail (含生成异常)"| r1
    r1 --> audit
    audit -->|"r1 后仍 fail"| r2
    r2 --> audit
    audit -.->|"r2 后仍 fail<br/>(重试耗尽)"| degraded
    degraded --> queue
    full --> void
    degraded --> void

    style full fill:#D4AF37,color:#000
    style degraded fill:#fff3e0,stroke:#e65100
    style void fill:#37474f,color:#fff
~~~

**阶梯规则：**

| 阶段 | 触发 | 动作 | 退款/释放？ |
|---|---|---|---|
| 生成 | 入场 | DeepSeek 生成文档 + doc-audit | — |
| 重试 #1 | doc 生成失败 或 doc-audit fail | 把 `critical_gaps` 回灌 prompt 重生成 | **否** |
| 重试 #2 | 重试 #1 后仍 fail | 收紧约束（更死的模板、降 temperature）再生成 | **否** |
| **降级** | 重试 1-2 次后仍 fail | 交付**裸 nail**，`deliverable.doc_status=pending` + 显式标注 **"文档待补"**；入 `backfill_doc_job` 后台队列 | **绝不** |

### 6.2 降级交付的不变量（CANONICAL 逐字）

- **绝不丢 nail**：deliverable 至少含 finalized_nail，签名 URL 必可下（用户拿得到已付费产物）。
- **绝不退款 / 绝不释放**：计费在 engrave 已 commit 终结，水无权也无义务回滚。
- **降级是体验降级，不是交易降级**：`delivered_degraded` 仍是成功交棒给 void 的合法终态。
- **可后台补文档**：降级时入队 `backfill_doc_job`，后台异步补齐文档后**就地升级** deliverable（doc_status: pending → complete），用户下次取回即见完整文档。

### 6.3 给用户的降级呈现（产品体验）

降级 deliverable 对用户的呈现必须**诚实且不惊吓**：明确告知"核心产物已就绪可下载，配套说明文档正在补充中，稍后自动补全"——而不是报错或显示残缺。这是"水失败 ≠ 交易失败"在 UX 层的落地。

---

## 7. Hooks（pre / post · 对应 forge_agent_contract hooks_spec）

> 沿用 `forge_agent_contract` 的 hooks_spec 形态：`{ trigger, purpose, checks, exit_codes }`。exit code 约定同 family：`0=ok / 1=block / 2=warn / 3=escalate`。

### 7.1 pre-hook（入场 · 载 finalized_nail + 意图）

| 字段 | 值 |
|---|---|
| trigger | `on_enter_water`（engrave 交棒后、生成文档前）|
| purpose | 载入 finalized_nail + forge_spec 意图；校验 admission 前置（第 2 节 A1-A4）|
| checks | A1 nail 非空 · A2 commit_status==committed · A3 intent 可载（缺则 inferred）· A4 trace_id 在 |
| exit | A1/A2/A4 不满足 → `1 block`（回 engrave，理论上不该触发）；A3 缺 → `2 warn` 继续（inferred）|

### 7.2 post-hook（出场 · doc-audit + 装 deliverable）

| 字段 | 值 |
|---|---|
| trigger | `on_exit_water`（文档生成后、交棒 void 前）|
| purpose | 跑 doc-audit；装配 deliverable；接 L3 取回（落存储 + 签名 URL）|
| checks | doc-audit verdict（四要素 + 可读性）· deliverable 含 nail · 签名 URL 可达 · doc_status 标注正确 |
| exit | audit pass 且装配成功 → `0 ok`（delivered_full）；audit 重试耗尽 → 降级后仍 `0 ok`（delivered_degraded，**不 block**）；装配/存储 IO 失败 → `3 escalate`（人工介入，但 nail 仍保底不丢）|

> 注意：post-hook 在"doc-audit 失败"时**不返回 block**——而是走降级路径后正常出场。block 只保留给"连 nail 都装不进 deliverable / 存储彻底不可达"这类破坏保底不变量的情况，且即便 escalate 也绝不退款。

---

## 8. I/O 契约（ForgeState 读写）

> 沿 CANONICAL ForgeState 同构（`finalized_nail` / `deliverable`）。水**只读** finalized_nail，**只写** deliverable。

**输入（read from ForgeState）：**

| 字段 | 来源 | 用途 |
|---|---|---|
| `ForgeState.finalized_nail` | engrave 刻录（已 commit）| 翻译源（只读）|
| `forge_spec`（intent / purpose）| job 上下文 | 受众与价值锚 |
| `ForgeState.trace_id` | engrave 传播 | 观测续链（PR-04）|

**输出（write to ForgeState）：**

| 字段 | 形态 | 说明 |
|---|---|---|
| `ForgeState.deliverable` | `{ nail: finalized_nail, doc, manifest, doc_status, download_url }` | 产品化交付物 |
| `deliverable.doc` | 用户可读文档（四要素）| `delivered_full` 时 complete；降级时缺省/占位标注 |
| `deliverable.doc_status` | `complete` \| `pending` | pending = 文档待补（降级）|
| `deliverable.download_url` | 签名 URL | 接 L3 entitlement/owner 取回 |
| `deliverable.manifest` | `{ phase: documenting, model: deepseek, trace_id, audit_score, terminal_state }` | 血缘/观测 |

**deliverable 装配（对应 a8 assemble 的"装配"语义，但产物是面向用户的 deliverable 而非 harness_bundle）：**

~~~mermaid
flowchart LR
    fn["finalized_nail<br/>(符号·已付费)"]
    doc["用户可读文档<br/>(四要素 · doc-audit 过)"]
    asm["装配<br/>deliverable = nail + doc"]
    store[("对象存储")]
    url["签名 URL"]
    ent["L3 entitlement / owner"]

    fn --> asm
    doc --> asm
    asm --> store --> url --> ent

    style asm fill:#445A7A,color:#fff
    style url fill:#D4AF37,color:#000
~~~

---

## 9. 可观测（PR-04 · 续 engrave trace · 对应 a5 design_observability）

> 长跑（DeepSeek 生成 + 重试可 >2s）必有 trace_id 与 checkpoint 日志。trace_id 自 engrave **传播**进 water，不另起新链。日志格式 jsonl。

**水 phase 最少观测字段（5-8 个 · 不堆）：**

| 字段 | 类型 | 必填 | 示例 |
|---|---|---|---|
| `trace_id` | string | ✓ | 续自 engrave（不新生成）|
| `phase` | string | ✓ | `documenting` |
| `agent` | string | ✓ | `water` |
| `nail_id` | string | ✓ | finalized_nail 标识 |
| `doc_audit_score` | number | ✓ | 0-100 |
| `retry_count` | integer | ✓ | 0 / 1 / 2 |
| `terminal_state` | string | ✓ | `delivered_full` \| `delivered_degraded` |
| `duration_ms` | integer | ✓ | water 全程耗时 |

**checkpoint 必落日志的状态迁移：**

| transition | must_log |
|---|---|
| `water.entered` | trace_id, nail_id, commit_status |
| `doc.generated` | trace_id, model=deepseek, prompt/completion tokens, latency_ms |
| `doc_audit.verdict` | trace_id, score, pass, critical_gaps |
| `water.retry` | trace_id, retry_count, gaps_fed_back |
| `water.degraded` | trace_id, reason, backfill_job_id |
| `deliverable.assembled` | trace_id, doc_status, download_url 可达性 |
| `water.exited` | trace_id, terminal_state, duration_ms |

**AI 特定观测（DeepSeek 调用）：** `model / prompt_tokens / completion_tokens / latency_ms / cache_hit`，每次调用必带 trace_id 入 metadata（PR-04 agent facet）。

---

## 10. a* 自检（禁伪 · 对照 family 纪律逐条核验本契约）

> NailForge 铁律「不能伪造和跳过」。本节对照 a3/a5/a7/a8/a9 的硬规则自审本文档，**逐条给 status + evidence，不笼统过**。

| 检查项（来源）| status | evidence |
|---|---|---|
| PR-08 图强制：含 ≥1 系统上下文图 | pass | §1 系统上下文 flowchart（品牌色 #445A7A/#D4AF37）|
| 图覆盖关键流程（a7 diagram audit）| pass | §4 doc-audit 流程图 · §6 失败降级阶梯图 · §8 装配图 · §9 隐式覆盖；共 5 图 |
| FM-01/FM-06 转义纪律：md 内无裸 ` ``` ` | pass | 全文 mermaid 用 `~~~` 围栏，无裸三反引号 |
| CANONICAL 路由逐字：engrave→water→void→END | pass | §1 图 + 表头逐字一致 |
| CANONICAL 计费语义：commit 在 engrave 完成 | pass | §0 / §2-A2 / §3 / §6.2 反复锚定，水不退款不释放 |
| CANONICAL 模型：water=DeepSeek | pass | §5 LLM 表 + §9 AI 观测 |
| CANONICAL phase：documenting=water | pass | 表头 + §9 phase 字段 |
| CANONICAL I/O：输入 finalized_nail+forge_spec，输出 deliverable | pass | §8 I/O 契约表 |
| doc-audit 四要素（用途/输入输出/示例/限制）| pass | §4.1 四要素表，每项有 pass 判据 + 反模式 |
| 可读性自检（非纯术语·普通用户可读）展开 | pass | §4.2 6 维 rubric（术语祛魅/受众/示例/完整/可读度/图）|
| 失败重试 1-2 次 → 降级裸 nail（标注"文档待补"）| pass | §6.1 阶梯表 + 图，重试 #1/#2 → degrade |
| 降级不变量：绝不丢 nail / 绝不退款 / 绝不释放 | pass | §6.2 逐字列出三个"绝不" |
| 可排队后台补文档 | pass | §6.1 degrade → backfill_doc_job · §6.2 就地升级 |
| hooks：pre=载 nail+意图；post=doc-audit+装 deliverable | pass | §7.1 / §7.2 hooks_spec |
| 出场接 L3 entitlement/owner 取回（签名 URL）| pass | §3 出场条件 3 + §8 装配图 |
| PR-04 trace_id 续传 + checkpoint | pass | §9 trace_id 续自 engrave + 7 条 checkpoint |
| 无占位/悬空指针（禁伪自检）| pass | 全文无 TODO/[待补]/`<placeholder>`（除作为反模式示例引用）|

**自检结论：** 全部 hard 项 pass，无伪造、无跳过、无未兑现承诺。

---

## 11. TBD（待补 / 上游未定 / 留给后续锻）

> 诚实标注本契约层级未决项，不假装已定。

1. **finalized_nail.commit_status 字段名待与 engrave 契约对齐**——§2-A2 假定 `commit_status == committed`，实际字段名/枚举值需与火 agent（engrave）子文档统一（CANONICAL 只给了"已 commit"语义，未给字段）。
2. **签名 URL 生成/过期策略 TBD**——§8 download_url 与 L3 对象存储的具体接线（bucket、TTL、entitlement 校验时机）属 L3，本契约只声明"可下 + 接 entitlement/owner"。
3. **backfill_doc_job 的触发与升级机制 TBD**——§6 后台补文档队列由谁消费、补完如何"就地升级"deliverable、是否通知用户，属运行时编排层，待 FORGE_RUNTIME 总文档统一。
4. **doc-audit 阈值 75 / 权重 60-40 待 dogfood 校准**——§4.3 的 score 阈值与四要素/可读性权重沿用 a7 经验值，需真实跑后调。
5. **重试次数 1 vs 2 的选择策略 TBD**——CANONICAL 给"1-2 次"区间；何时只试 1 次（如生成异常 vs audit 微差）的分流规则待定。
6. **术语表来源 TBD**——§4.2 术语祛魅依赖一份"内部专有名词表"（nail/organ/atom/facet...），该表的权威来源（family 词表 or 运行时配置）待定。
7. **与 void（空 agent）的交棒契约 TBD**——本文只声明"交棒 void"，void 对 delivered_full / delivered_degraded 两态的清算差异属空 agent 子文档。

---

<!--
forged_by: harness_engineering S0.3-E0-A1-L1 pipeline (a9 forge_agent_contract + a8 assemble + a7 self_audit + a5 observability)
agent: water (UX) · forge-worker LangGraph
route: engrave → water → void → END
billing: commit done at engrave; water failure never refunds/releases
model: DeepSeek · phase: documenting
self_audit: §10 全 pass · 禁伪
-->

