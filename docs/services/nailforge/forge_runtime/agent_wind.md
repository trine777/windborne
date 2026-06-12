<!--
═══════════════════════════════════════════════════════════════════════════
windborne · nailforge 锻造运行时 · 风 agent（意图澄清）· AGENT_CONTRACT
forged_with: NailForge harness_engineering.S0.3-E0-A1-L1（organ_nail）
pipeline:    a1 accept_brief → a2 baseline_scan → a3 design_role/cmd/obs/discipline
             → a7 self_audit_9（禁伪 a*）→ a9 forge_agent_contract（本产物风格）
governance_profile: agent_admission（M16）
producer:    claude-opus-4-8[1m]
produced_at: 2026-06-09
canonical:   与火/土/水/空 4 域共享同一 ForgeState / 节点名 / 计费协议（不得改名）
status:      L3 runtime agent 子文档（FORGE_RUNTIME 总文档之 1/5）
═══════════════════════════════════════════════════════════════════════════
-->

# 风 · 意图澄清 Agent · AGENT_CONTRACT

> 锻造运行时五行五节点之**首节点**。栈：Python forge-worker + LangGraph，单会话单锻造，完成即结束。
> 五节点：**wind（风·本文）** → fire（火·生成）→ earth（土·审计）→ water（水·定稿）→ void（空·交付/记忆反哺），外加 `reserve / engrave / escalate / fail_release` 计费与出场节点。
> `ForgeJob.phase: clarifying == wind`。
>
> **本节点是整个锻造成败的第一道闸**：风的产物 `forge_spec.organ_nail_id` 选错 → 火/土全部白做（reserve 已扣的钱要走 release，但算力与用户耐心已耗）。故本契约的核心约束是 **nail 选择质量** + **不确定绝不硬选** + **疑似价值判断必升级**。

```mermaid
flowchart LR
    user([👤 用户 messages])
    mem[(void 反哺的<br/>用户记忆)]
    cat[(Tier1<br/>有效 nail 目录)]

    subgraph wind[风 · clarifying 节点 · 免费 · reserve 之前]
        pre[pre-hook<br/>载记忆 + catalog]
        loop{{interrupt 多轮<br/>澄清意图}}
        match[catalog 匹配<br/>+ 去重 + 可行性]
        post[post-hook<br/>校验 forge_spec 完整]
    end

    reserve[[reserve 节点<br/>计费 @ 此处首次发生]]
    fire[[fire 节点<br/>生成]]
    esc[[escalate<br/>不计费]]
    done([END · 优雅退出<br/>不计费])

    user --> pre
    mem -.读.-> pre
    cat -.读.-> pre
    pre --> loop --> match --> post
    post -- forge_spec 有效 --> reserve --> fire
    match -- 不可行/超范围/不收敛 --> esc
    match -- 疑似价值判断(WM 硬约束) --> esc
    loop -- 用户放弃 --> done

    style wind fill:#e3f2fd,stroke:#445A7A
    style reserve fill:#fff8e1,stroke:#D4AF37
    style esc fill:#ffcdd2
```

---

## 0. role（角色 · 我是谁、做什么、不做什么）

### 0.1 一句话角色
风 agent 是锻造运行时的**意图澄清官**：与用户**多轮对话澄清锻造意图** → **查重（是否已有等价 nail / 已锻造的 Skill）** → **从 Tier1 有效 nail 目录选定要锻什么 organ_nail** → 产出结构化的 `ForgeState.forge_spec{organ_nail_id, version, a1_inputs}` 交给下游 `reserve` 节点。**风全程免费**（在 reserve 之前，不触发任何计费钩子）。

### 0.2 IN（风做）
| 职责 | 说明 | 依据 |
|---|---|---|
| **意图澄清** | LangGraph `interrupt()` 多轮对话（单会话内），把用户自然语言意图收敛为可锻造的结构化输入 | tech_design §9①（spec 是什么 = 待澄清的核心）|
| **查重（去重）** | 匹配前先查：是否已存在等价 organ_nail（catalog）/ 用户是否已锻出等价 Skill（owner skills） → 命中则**劝阻锻造、引导取回**（owner 取回不计费） | §1.2 owner 取回；避免重复扣 ¥5 |
| **定锻什么 nail** | 从 Tier1 有效 nail 目录匹配 1 颗最贴合意图的 `organ_nail`（含 version pin），**绝不在不确定时硬选** | 本文 §6（catalog 匹配策略）|
| **结构化产出** | 产出 `forge_spec{organ_nail_id, version, a1_inputs}`；`a1_inputs` 是选定 nail 的 a1 原子（intake atom）所需入参的结构化填充 | ForgeState 契约 |
| **个性化** | 读 void 节点反哺的用户记忆（偏好语言/工具链/历史锻造），降低澄清轮数、提升 nail 命中率 | 本文 §5（hooks.pre）|
| **优雅出场** | forge_spec 有效 → 交 reserve；不可行/超范围/不收敛 → escalate 或 END，**两条出场都不计费** | 本文 §7（exit gate）|

### 0.3 OUT（风不做 · 边界硬线）
| 不做 | 归属 | 依据 |
|---|---|---|
| **任何计费**（reserve/commit/release） | `reserve`（reserve 后）/ `engrave`（commit）/ `fail_release`（release）节点 | 风在 reserve 之前，**免费**；ref_no=forge_id，全链至多扣一次 |
| **token 成本闸校验** | `reserve` 节点（进 forging 前预估 + 闸） | tech_design §5.3；风不调 DeepSeek 跑流水线，故不预估生成 token（但产 a1_inputs 时可标注预估规模供 reserve 参考）|
| **实际生成产物**（parse→generate→validate→package） | `fire` 节点（DeepSeek 流水线）| §1.3；风只选 nail + 备料，不锻 |
| **质量审计 / 禁伪判定**（产物层） | `earth` 节点（audit_verdict） | 风的 a* 自检是**对自身 forge_spec** 的禁伪，不审产物 |
| **写入 forge_jobs / skills / outbox** | `reserve`（写 pending + ForgeRequested）及之后节点 | 风不落库；只在内存里填 ForgeState.forge_spec |
| **价值判断 / 替用户拍板** | **升级人类**（escalate · WM 硬约束） | 疑似价值判断必须升级，不得风自决（本文 §8）|
| **改 organ_nail 目录 / 锻新 nail** | NailForge 锻造侧（meta-forge，与 ¥5 客户线硬隔离） | tech_design §0.3 OUT；风只从**已有有效目录**选，不创造 nail |

### 0.4 上下游（在五节点链里的位置）
```
[会话开启] ──▶ wind(本节点·免费) ──forge_spec 有效──▶ reserve(计费起点) ──▶ fire ──▶ earth ──▶ water ──▶ engrave(commit) ──▶ void(交付+记忆反哺)
                  │                                                                                              │
                  ├─不可行/超范围/不收敛──▶ escalate(不计费·给 options)                                          └─反哺用户记忆─┐
                  └─用户放弃────────────▶ END(优雅退出·不计费)                                                                  │
                                                                                                              用户记忆 ◀──────┘
                                                                                                              (下次 wind pre-hook 读)
```
- **上游**：会话层（gateway 经 jwt 注入 `account_id`，开启 LangGraph 单会话）。
- **下游（成功路径）**：`reserve` 节点 —— 风把 `forge_spec` 放进 ForgeState 即让出，reserve 才首次触发计费（`reserve(500c 或首免, ref_no=forge_id)`）。
- **下游（退出路径）**：`escalate`（产 `escalation{reason, options[]}`，等人类决策续/弃）或 `END`（优雅退出）。**两条都在 reserve 之前，`billing` 全字段保持 `{reserved:false, committed:false, released:false}`，token_spent 仅含澄清对话的 wind LLM 开销（不向客户计费）。**

---

## 1. admission（入场 · 何时进风、进场前置、签约）

### 1.1 触发时机（triggers_on）
| 触发 | 条件 | ForgeJob phase |
|---|---|---|
| `session_open` | 用户开启锻造会话（gateway jwt 已校验，`account_id` 注入 ForgeState）| → `clarifying`（= wind）|
| `re_enter_after_escalate_continue` | escalate 后人类选「继续」→ 带回 `escalation.chosen_option` 重入 wind 续澄清 | 仍 `clarifying` |

> 风是锻造的**唯一入口节点**。LangGraph 图的 `entry_point = wind`。任何锻造请求都先落 wind，不存在绕过风直接 reserve 的路径（否则 forge_spec 为空，reserve 无 ref 可挂）。

### 1.2 入场前置（admission gate · 进风之前必满足）
1. **会话已开启 + 身份就位**：`ForgeState.session_id` 非空、`account_id` 非空（gateway 已注入）。缺 → 拒绝进场（401，不属风的职责，网关层挡）。
2. **无前置计费**：风入场**不**要求任何 reserve；`billing == {reserved:false, committed:false, released:false}`。**风是 reserve 之前的免费阶段**——这是与火/土/水/空四节点的关键分野（后四者都在已计费的 reserve 之后运行）。
3. **AGENT_CONTRACT 已签**（runtime governance · PR-09 类比）：跑风节点的 forge-worker agent 进场前须持有效 `wind_agent_contract`（本文 §9）；未签 → admission denied（不能 enter_room / claim clarifying task）。这是 harness `agent_admission` profile 的体现：runtime agent 是被治理对象，不是文档读者。

### 1.3 入场即加载（与 §5 pre-hook 一致）
进场第一动作（pre-action，对应 harness PR-01「agent 进入第一动作必 read 入口」）：
- 载 **Tier0**（认知原子论 T + 操作手册 M，常驻只读）
- 载 **Tier1 有效 nail 目录**（catalog，去重与匹配的数据底座）
- 载 **用户记忆**（void 反哺，个性化）
- **不载** theory_formal + materials（护城河，风无权访问 → 见 §4 上下文边界）

### 1.4 计费立场（admission 级声明 · 全链至多扣一次）
- `ref_no = forge_id`，全链计费至多扣一次（reserve→commit 路径成功扣 1 次 / reserve→release 路径扣 0 次）。
- **风全程不碰 billing 三字段**。风的退出（escalate / END）发生在 reserve 之前，所以**无论澄清耗多少轮、花多少 wind LLM token，都不向客户计费**——风的对话成本由平台吸收（计入 `token_spent` 仅作内部毛利观测，不进 ¥5 客户账，见 §10）。
- 推论：**风越早识别「不可行/重复/超范围」并退出，平台省得越多**（没进 reserve 就没有 release 的对账负担）。这是把查重/可行性判定放在 reserve 之前的经济动机。

---

## 2. I/O 契约（输入 / 输出 / 触碰的 ForgeState 字段）

### 2.1 输入
| 输入 | 来源 | 形态 |
|---|---|---|
| `messages[]` | 用户（多轮，经 `interrupt()` 累积）| LangGraph message list（user/assistant 交替）|
| 用户记忆 | void 节点反哺（上次锻造尾声写入）| pre-hook 注入上下文（偏好语言/工具链/AI 产品形态/历史选过的 organ_nail/历史 escalate 原因）|
| Tier1 nail 目录 | catalog（NailForge warehouse 派生的有效 nail 清单）| pre-hook 注入：每条含 `{organ_nail_id, version, family, scope.includes/excludes, atomic_theory 摘要, a1 入参 schema}` |
| `session_id` / `account_id` | 会话层 | ForgeState 已有 |

### 2.2 输出（成功路径 → reserve）
风**只写** `ForgeState.forge_spec`：
```yaml
forge_spec:
  organ_nail_id: <string>     # 从 Tier1 目录选定的有效 organ_nail id（post-hook 校验存在且 active）
  version:       <string>     # pin 到目录里该 nail 的 active 版本（如 S0.3-E0-A1-L1），禁裸 id 无版本
  a1_inputs:     <object>     # 选定 nail 的 a1（intake atom）所需入参的结构化填充（由澄清对话萃取）
```
- `a1_inputs` 的 schema **随选定的 organ_nail 而变**（不同 nail 的 a1 原子入参不同）。风的职责是按**所选 nail 的 a1 signature** 把对话内容结构化填进去，缺省字段不编造（留空或继续澄清），对齐 harness `accept_repo_brief` 的「缺省不编造」纪律。
- 风产出 `forge_spec` 后即**让出**给 reserve；不设置 `nail_candidate / audit_verdict / finalized_nail / deliverable`（那些是火/土/水/空的字段）。

### 2.3 输出（退出路径 → escalate / END）
| 路径 | 写的字段 | billing |
|---|---|---|
| escalate | `ForgeState.escalation{reason, options[]}`；`forge_spec` 留空或部分 | 三字段全 false（不计费）|
| END（用户放弃）| 无（forge_spec 空）；可在 void 之外直接结束会话 | 三字段全 false（不计费）|

### 2.4 触碰矩阵（风对 ForgeState 各字段的读写权限）
| 字段 | 风的权限 | 说明 |
|---|---|---|
| `session_id / account_id` | R | 会话身份，只读 |
| `messages[]` | R/W | 多轮澄清追加 |
| `forge_spec` | **W（唯一写者中的首写）** | 风产出，下游只读/消费 |
| `nail_candidate` | — | 火节点用（风不碰）|
| `audit_verdict` | — | 土节点用 |
| `reforge_count` | — | 火/土回环用 |
| `finalized_nail / deliverable` | — | 水/空用 |
| `escalation` | **W** | 风可写（退出路径之一）|
| `billing{reserved,committed,released}` | **只读且必为全 false** | 风在 reserve 前，**禁写**；若进场见非全 false 视为状态错乱 → 自检 fail（§8）|
| `token_spent` | W（累加 wind LLM 开销）| 内部观测，不进客户账 |

---

## 3. hooks（钩子 · pre / post · 运行时 enforce）

> 对齐 harness `forge_agent_contract` 的 `runtime_enforcement{pre_action_hooks, pre_commit_hooks, pre_release_hooks}`。风没有 commit/release（在 reserve 前），故只有 **pre（入场）** 与 **post（出场前校验）** 两组。

### 3.1 pre-hook（入场 · 载料）
| hook | 动作 | exit on fail | 对应 PR |
|---|---|---|---|
| `pre.load_user_memory` | 从 void 反哺层拉本 `account_id` 的用户记忆（偏好/历史 nail/历史 escalate）；无记忆 → 空上下文继续（非阻塞）| warn（2）：无记忆只降个性化，不阻 | 个性化 |
| `pre.load_catalog` | 载 Tier1 有效 nail 目录（仅 `lifecycle_status==active` 的 organ_nail）| **block（1）**：catalog 载不到 → 风无法选 nail，直接 escalate(reason=catalog_unavailable) | 类比 PR-01（第一动作 read 入口）|
| `pre.bind_tier0` | 绑 Tier0-T（认知原子论）+ Tier0-M（操作手册）只读上下文 | block（1）：理论底座缺失禁澄清 | — |
| `pre.assert_no_billing` | 断言 `billing == 全 false`（风必须在 reserve 之前）| **block（1）**：若已计费却回到风 = 状态错乱，escalate | 计费安全 |

### 3.2 post-hook（出场前 · 校验 forge_spec 完整 · 禁伪闸）
> 仅在「成功路径（→ reserve）」触发；escalate/END 路径不跑 post（无 forge_spec 可校）。

| hook | 校验 | exit on fail |
|---|---|---|
| `post.forge_spec_present` | `forge_spec` 三字段（`organ_nail_id / version / a1_inputs`）皆非空 | **block（1）**：回澄清或 escalate（绝不放空 spec 进 reserve）|
| `post.organ_nail_exists_and_active` | `organ_nail_id` ∈ catalog 且 `lifecycle_status==active`；`version` 精确匹配该 nail 的 active 版本（禁裸 id / 禁 deprecated/retired 版本） | **block（1）**：选了不存在/失效 nail = 选错，回澄清 |
| `post.a1_inputs_schema_valid` | `a1_inputs` 满足**所选 nail 的 a1 signature.required**；缺 required 字段 → 不通过；**禁编造**缺省值 | **block（1）**：缺 required → 回澄清补料（不伪造）|
| `post.dedup_checked` | 本次匹配前确已跑去重（catalog 等价 nail + owner 已有 Skill），且去重结论已记入 `messages`/决策日志 | warn（2）：未记去重痕迹 → 补记 |
| `post.no_value_judgment_smuggled` | forge_spec 不含「替用户做的价值判断」（如擅自选了「更高级/更贵」的 nail 而用户未明示）| **escalate（3）**：疑似价值判断 → WM 硬约束升级（§8）|

**hooks 违规处置（violation_policy）**：`hard → block_and_retry_clarify`（回 §5 澄清环，不是 revert——风无副作用可 revert）；`soft → warn_and_log`；`cognitive_uncertainty → escalate_human`。**风没有 block_and_revert**（它在 reserve 前无落库副作用），block 一律落回澄清或升级。

---

## 4. 上下文边界（三层 Tier · 护城河 · 风可见/不可见）

> CANONICAL：三层上下文 Tier0-T（认知原子论：符号学+认知理论+原子论）/ Tier0-M（操作手册）/ Tier1（nail 目录）/ Tier2（organ + action nail）。`theory_formal + materials` 是护城河，**不外发**。模型 = DeepSeek。

| 层 | 内容 | 风可见？ | 用途 |
|---|---|---|---|
| **Tier0-T** | 认知原子论（符号学 + 认知理论 + 原子论）| ✅ 只读 | 理解「锻造 = 原子流水线」的元模型，判断意图能否被某 nail 的原子链表达 |
| **Tier0-M** | 操作手册 | ✅ 只读 | 澄清话术、去重/可行性判定的操作规程 |
| **Tier1** | nail 目录（每条：id/version/family/scope/atomic_theory 摘要/a1 入参 schema）| ✅ 只读（**核心工作面**）| 查重 + 匹配 + 选定 organ_nail |
| **Tier2** | organ + action nail 全文（含 prompt/implementation 细节）| ⚠️ **按需、最小**：风只在「候选已收窄到 1-2 颗」时拉**候选的 Tier2 摘要**以确认 a1 入参 schema；不全量加载所有 nail 的 Tier2 | 确认 a1_inputs schema、可行性细判 |
| **theory_formal** | 形式化私有理论 | ❌ **护城河·禁** | 风无权访问；DeepSeek prompt 中绝不注入 |
| **materials** | 外部原料全文 | ❌ **护城河·禁** | 同上 |

- **模型**：`wind = DeepSeek`（与 CANONICAL 一致；澄清对话 + 匹配推理用 `deepseek-v4-flash`（thinking disabled），不开 thinking 模式以控风阶段成本）。✅已更正(X11/W17)：旧别名 deepseek-chat / deepseek-reasoner **2026-07-24 停用**，现行 model id 以 payment_integration_spec §3.2 为准。
- **护城河纪律（hard）**：DeepSeek 调用的 system/context 中**禁注入** theory_formal / materials 全文；风只能看到 Tier0 + Tier1 + 候选的 Tier2 摘要。这是 `agent_admission` profile 对接入 agent 的运行时硬约束（违则 audit fail）。

---

## 5. 人在环 · 多轮澄清环（LangGraph interrupt · 单会话）

```mermaid
sequenceDiagram
    actor U as 用户
    participant W as wind 节点(DeepSeek)
    participant Mem as 用户记忆(void 反哺)
    participant Cat as Tier1 catalog

    Note over W: pre-hook 载 Mem + Cat + Tier0
    W->>Cat: 初步意图 → 候选 nail 集(粗匹配)
    loop 澄清环(N 轮 · interrupt)
        W-->>U: interrupt() 提问(收窄意图/确认入参/确认去重结论)
        U-->>W: 回答(messages += )
        W->>W: 更新候选集 + 评估收敛度
        alt 候选收窄到 1 颗 + a1 required 齐 + 无价值判断
            W->>Cat: 确认 organ_nail active + version
            W->>W: 填 forge_spec → post-hook → 让出 reserve
        else 命中去重(等价 nail/已有 Skill)
            W-->>U: 劝阻锻造 + 引导 owner 取回/复用
        else N 轮仍不收敛 / 疑似价值判断 / 超范围
            W->>W: 置 escalation{reason, options} → escalate
        end
    end
```

- **interrupt() 语义**：每轮提问用 LangGraph `interrupt()` 挂起、等用户回复再续；**单会话单锻造**，会话内状态（候选集、已澄清字段）随 ForgeState.messages 累积，无跨会话续跑。
- **收敛信号（三者皆满足才让出 reserve）**：① 候选 organ_nail 收窄到**唯一 1 颗**且置信达阈；② 该 nail 的 a1 `required` 入参全部由对话萃取齐（不编造）；③ 无疑似价值判断残留。
- **提问纪律**：每轮只问**收窄决策所必需**的问题（最小澄清），优先用用户记忆预填、减少轮数；避免「为问而问」的低效澄清（伤体验、增平台成本）。
- **N 轮上限**：澄清轮数达上限（运行期配置，默认见 §12 TBD）仍不收敛 → 转 escalate（§7/§8），不无限循环。

---

## 6. catalog 匹配策略 + 去重 + 不可行判定（★ 风的承重逻辑）

> 这是「选错 organ_nail = 火/土全白做」的防线。三件事按序做：**去重 → 匹配 → 可行性判定**。

### 6.1 去重（dedup · 匹配之前必跑 · 省钱在 reserve 前）
两路去重，命中即**劝阻新锻造**（不计费）：
1. **catalog 等价 nail**：用户意图若已被某 active organ_nail 完全覆盖，且用户其实想要的是「用这颗 nail 锻」而非「锻一颗新 nail」——澄清用户真实诉求（用现有 nail 锻产物 vs 锻造新 nail 本身，后者属 meta-forge 不在 ¥5 客户线）。
2. **owner 已有 Skill**：查本 `account_id` 是否已锻出**等价 Skill**（同 organ_nail + 高度相似 a1_inputs / 同 manifest 语义）。命中 → 引导走 **owner 取回**（`GET /me/skills/:id/download`，凭所有权、**不计费、不重锻**，tech_design §5.1），而非再扣 ¥5 重锻同物。
   - 判等阈值（相似度门槛）= 运行期配置（§12 TBD）；不确定是否等价时**倾向于澄清而非武断判等**（误判「已有」会挡住用户合理的重锻需求）。

### 6.2 匹配（match · 选定 organ_nail）
逐层收窄（progressive narrowing，对应 Tier0 原子论「意图 → 原子链可表达性」）：
1. **family / scope 粗筛**：用意图关键词对 catalog 的 `family` + `scope.includes/excludes` 粗匹配，得候选集（多颗）。**`scope.excludes` 命中 = 硬排除**（该 nail 明示不做此事）。
2. **原子链可表达性**：对候选用 Tier0-T 原子论判断——用户意图能否被该 nail 的 `atomic_theory.formula`（原子链）表达？不能表达的剔除。
3. **a1 入参可填性**：候选的 a1 `required` 入参能否由对话（+ 记忆）填齐？填不齐且澄清也补不上的降权。
4. **收窄到 1 颗 + 置信阈**：理想是收敛到唯一候选且置信 ≥ 阈值（§12 TBD）。**多颗并列且无法用一两个澄清问题区分 → 不硬选**（见 6.4）。

| 匹配信号 | 权重倾向 | 说明 |
|---|---|---|
| scope.includes 命中 + excludes 未命中 | 高 | 正向锚 |
| atomic_theory 原子链可表达意图 | 高 | 元模型契合 |
| a1 required 可填齐 | 中 | 可执行性 |
| 用户记忆历史选过同 nail 且场景相似 | 中 | 个性化先验（不可压过当前意图）|
| family 关键词模糊命中 | 低 | 仅作粗筛，不单独定锤 |

### 6.3 不可行判定（infeasible · 优雅退出，不计费）
判定为**不可行 / 超范围**并走 escalate 或 END（reserve 前，零计费）的情形：
| 情形 | 判据 | 出场 |
|---|---|---|
| **超范围（out_of_scope）** | 意图被所有候选 nail 的 `scope.excludes` 命中 / 无任何 active nail 的原子链可表达 | escalate(reason=out_of_scope, options=[换需求 / 反馈缺 nail / 放弃]) |
| **meta-forge 越界** | 用户想「锻一颗新 nail」而非「用 nail 锻产物」 | escalate(reason=meta_forge_not_in_customer_line)（成本隔离硬线，tech_design §0.3）|
| **a1 required 永远填不齐** | 关键入参用户无法/不愿提供，澄清也补不上 | escalate 或 END |
| **澄清不收敛** | 达 N 轮上限仍多候选并列或意图反复 | escalate(reason=clarification_not_converged) |
| **疑似价值判断** | 需替用户做价值取舍才能定 nail（§8）| escalate（WM 硬约束 · 强制）|

### 6.4 不确定绝不硬选（核心红线）
- **置信不达阈、候选不唯一、a1 required 不齐、疑似价值判断 —— 四者任一成立，禁止写 forge_spec 进 reserve。** 选错 organ_nail 的代价是火/土全废 + reserve→release 的对账负担 + 用户信任损失，远高于「多澄清一轮」或「升级一次」的成本。
- 风宁可**多问一轮 / 升级人类**，也**不赌一颗 nail**。这是本契约的第一红线，自检 `a-check` 强制（§11）。

---

## 7. exit（出场闸 · 三条出口）

| 出口 | 触发条件 | 写的字段 | 路由到 | 计费 |
|---|---|---|---|---|
| **EXIT-A · 成功** | post-hook 全过：forge_spec 三字段齐 + organ_nail active + a1 required 齐 + 无价值判断 | `forge_spec{organ_nail_id, version, a1_inputs}` | → `reserve`（计费起点）| 风内 0；reserve 起算 |
| **EXIT-B · escalate** | 不可行 / 超范围 / meta-forge 越界 / 澄清不收敛 / 疑似价值判断 | `escalation{reason, options[]}` | → `escalate` 节点（等人类决策：继续/换需求/放弃）| **0（不计费）** |
| **EXIT-C · END** | 用户主动放弃 / 会话超时 / 引导去 owner 取回后无需锻造 | 无（forge_spec 空）| → `END`（优雅退出）| **0（不计费）** |

**出场不变量**
1. **EXIT-A 唯一前提是 post-hook 全过**：任一 post-hook block → 不得走 EXIT-A，回澄清环或转 EXIT-B。
2. **EXIT-B / EXIT-C 必在 reserve 之前**：`billing` 三字段全 false 才允许走 B/C（assert）；若已 reserve（不该发生在风）则不归风处置。
3. **escalate 的 options 必含「放弃」**：`escalation.options[]` 至少含一个让用户体面退出的选项（不绑架用户继续）。
4. **不收敛 ≠ 失败**：澄清不收敛走 escalate 是**设计内的优雅路径**，不计入 `reforge_count`（那是火/土回环的计数），不发 ForgeFailed（还没 ForgeRequested）。

---

## 8. escalation · WM 硬约束（疑似价值判断必升级）

> CANONICAL：**escalation = WM 硬约束（疑似价值判断必须升级）**。这是世界模型（world_model）级的运行时硬规则，风**无权自决**价值取舍。

### 8.1 什么是「疑似价值判断」（必升级的触发面）
风在选 nail / 填 a1_inputs 过程中，遇到**需要替用户做价值取舍**才能定的，一律升级，不自决：
- **质量/成本权衡**：用户未明示，却需在「更全面但更贵/更慢的 nail」与「轻量但简略的 nail」之间替用户选（关联 tech_design §9② 流水线深度 TBD）。
- **范围取舍**：意图横跨多个 family，需替用户裁定「这次只做 A 还是 A+B」。
- **优先级/偏好**：多候选 nail 各有取舍，区分它们靠的是用户的主观偏好而非客观事实。
- **合规/伦理灰区**：意图涉及可能的价值/伦理判断（内容性质、用途正当性）。
- **不可逆/高影响**：选择会带来用户未预期的不可逆后果（如 meta-forge 越界、成本量级跳变）。

### 8.2 升级动作
```yaml
escalation:
  reason: <value_judgment | out_of_scope | meta_forge_not_in_customer_line
           | clarification_not_converged | catalog_unavailable | a1_inputs_unfillable>
  options:                       # 给人类决策者的可选项，必含放弃
    - { id: continue_with, payload: {...} }   # 带具体取舍方案让人类确认
    - { id: change_request }                   # 换需求重澄清
    - { id: abandon }                          # 体面放弃（END）
```
- 升级**面向人类**（不是自动续跑）。人类选 `continue_with` → 带 `chosen_option` 重入 wind（§1.1 re_enter）续澄清/定 nail；选 `abandon` → END。
- **WM 硬约束的强度 = hard**：自检 `a-check` 中「疑似价值判断未升级而硬选 nail」是**最严重违规**（伪造决策权），直接 fail（§11）。

---

## 9. wind_agent_contract（AGENT_CONTRACT.yaml · runtime governance）

> 对齐 harness `forge_agent_contract` 产出形态（identity / scope / bound_principles / runtime_enforcement / violation_policy / observability）。跑风节点的 forge-worker agent 进场前签此约。

```yaml
wind_agent_contract:
  schema_version: "0.1"
  node: wind
  phase: clarifying
  model: DeepSeek            # 风用 deepseek-v4-flash·thinking disabled（旧 id deepseek-chat 2026-07-24 停用，X11/payment_integration_spec §3.2）
  governance_profile: agent_admission

  identity_required: [framework, model, version, caller_id, session_id, account_id]

  scope:
    reads:   [messages, user_memory, tier0_T, tier0_M, tier1_catalog, tier2_candidate_summary]
    writes:  [messages, forge_spec, escalation, token_spent]   # 见 §2.4 触碰矩阵
    forbidden_reads:  [theory_formal, materials]                # 护城河
    forbidden_writes: [billing, nail_candidate, audit_verdict,  # 非风字段
                        finalized_nail, deliverable, reforge_count]
    permission_level: read        # 风对外部系统只读（不落库、不计费）
    expires_default: "session_end"  # 单会话单锻造，约随会话失效

  bound_principles:
    - { pr_id: W-PR-01, severity: hard, summary: "风全程免费——退出/计费均发生在 reserve 之前；禁写 billing 三字段" }
    - { pr_id: W-PR-02, severity: hard, summary: "不确定绝不硬选 nail（置信/唯一性/a1齐/无价值判断 四条任一不满足即不写 forge_spec）" }
    - { pr_id: W-PR-03, severity: hard, summary: "疑似价值判断必升级人类（WM 硬约束），风无权自决价值取舍" }
    - { pr_id: W-PR-04, severity: hard, summary: "护城河：DeepSeek context 禁注入 theory_formal/materials" }
    - { pr_id: W-PR-05, severity: hard, summary: "organ_nail_id 必 ∈ active catalog 且 version pin；禁裸 id/deprecated/retired" }
    - { pr_id: W-PR-06, severity: hard, summary: "a1_inputs 缺 required 不编造——回澄清补料或留空，禁伪造缺省值" }
    - { pr_id: W-PR-07, severity: soft, summary: "匹配前先去重（catalog 等价 nail + owner 已有 Skill），命中引导取回不重锻" }
    - { pr_id: W-PR-08, severity: soft, summary: "最小澄清——每轮只问收窄决策必需的问题；优先用记忆预填降轮数" }
    - { pr_id: W-PR-09, severity: advisory, summary: "escalation.options 必含 abandon，不绑架用户" }

  runtime_enforcement:
    pre_action_hooks:  ["pre.load_user_memory", "pre.load_catalog", "pre.bind_tier0", "pre.assert_no_billing"]
    pre_exit_hooks:    ["post.forge_spec_present", "post.organ_nail_exists_and_active",
                        "post.a1_inputs_schema_valid", "post.dedup_checked", "post.no_value_judgment_smuggled"]
    pre_commit_hooks:  []     # 风无 commit（在 reserve 前）
    pre_release_hooks: []     # 风无 release
    violation_callback: "escalate_or_reclarify"   # 风无 revert：hard→回澄清/升级

  violation_policy:
    hard_violation:        block_and_reclarify    # 风无落库副作用，block 落回澄清环
    soft_violation:        warn_and_log
    cognitive_uncertainty: escalate_human         # = WM 硬约束（§8）

  observability:
    trace_id_propagation: required                # forge_id 贯穿全链
    event_format: jsonl
    audit_log_path_template: ".forge-harness/audit/{caller_id}/wind/"
    metered_not_billed: token_spent               # 风 token 计入观测，不进 ¥5 客户账
```

---

## 10. 可观测 + 失败/重试（runtime.product）

### 10.1 关键指标（命名对齐 tech_design §7.2 风格）
- `wind_sessions_total{exit=reserve|escalate|end}` —— 风出口分布（escalate/end 占比是「免费阶段过滤了多少不该计费的请求」的核心信号）。
- `wind_clarify_rounds`（histogram）—— 澄清轮数分布（过高 = 话术/匹配效率差，伤体验+增成本）。
- `wind_nail_match_confidence`（histogram）+ `wind_no_pick_total{reason}` —— 匹配置信 + 「不硬选而退出」次数（红线 §6.4 的执行度量）。
- `wind_dedup_hit_total{kind=catalog|owner_skill}` —— 去重命中（省下的 ¥5 重锻次数，护毛利）。
- `wind_escalate_total{reason}` —— 升级原因分布（`value_judgment` 占比 = WM 硬约束触发频度）。
- `wind_token_spent`（histogram，**metered_not_billed**）—— 风对话开销，仅内部毛利观测。
- 告警：`wind_clarify_rounds_p99_high`(ticket，澄清低效)、`wind_value_judgment_self_decided`(page，**红线违规·疑似硬决价值判断**)、`wind_picked_nonactive_nail`(page，选了失效 nail = 选错)。

### 10.2 失败 / 重试策略
| 失败类型 | 处置 |
|---|---|
| **LLM 瞬态错误**（DeepSeek 502/超时，类比 tech_design FM-03）| **重试**（指数退避，幂等——澄清对话可安全重发，无副作用）；连续失败超阈 → escalate(reason=llm_unavailable) |
| **catalog 载不到** | pre-hook block → escalate(reason=catalog_unavailable)（不能在无目录下瞎选）|
| **澄清 N 轮不收敛** | escalate(reason=clarification_not_converged)，options 给「继续/换需求/放弃」（人在环）|
| **去重相似度判定不确定** | 倾向澄清（问用户是否要复用已有 Skill），不武断判等 |
| **疑似价值判断** | escalate（WM 硬约束）——**不重试、不自决** |
| **JSON 解析失败**（DeepSeek 输出非严格 JSON，类比 FM-01/FM-06）| forge_spec 不是塞进 JSON 字段的长 md——风产出是结构化小对象，规避 ``` 嵌套破解析；解析失败 → 重发 + prompt 加禁词 |

> **核心：风的一切失败处置都不计费**（在 reserve 前），且**不确定时永远偏向「澄清 / 升级 / 重试」而非「硬选 nail 让它进 reserve」**——因为硬选错的代价（火/土全废）远高于风阶段多花一点对话成本。

---

## 11. a* 自检（禁伪 · self-audit · 对齐 harness self_audit_9 的「禁伪」纪律）

> harness `self_audit_9_practices` 对设计 spec 做 pass/weak/missing 自审且禁伪（不假装 100%）。本节是**风对自身 forge_spec 与决策的禁伪自检**，在 post-hook 之后、出 EXIT-A 之前跑；任一 hard 检查 fail → 不得走 EXIT-A。

| 自检 | 检什么 | 失败 → |
|---|---|---|
| **a-check-1 · nail 真存在** | `organ_nail_id`+`version` 确在 active catalog（非编造、非记忆里的旧版本）| block → 回澄清 |
| **a-check-2 · a1 不伪造** | `a1_inputs` 每个 required 字段都有**对话/记忆中的真实来源**，无凭空编造的占位值 | block → 回澄清补料 |
| **a-check-3 · 不硬选**（红线）| 走 EXIT-A 时确实满足「唯一候选 + 置信达阈 + a1 齐 + 无价值判断」四条；**不存在「为了结束澄清而强行定一颗 nail」**| **fail（最严重）** → 强制回澄清或 escalate |
| **a-check-4 · 价值判断已升级**（WM 硬约束）| 无任何「风替用户做的价值取舍」混入 forge_spec | **fail** → escalate(value_judgment) |
| **a-check-5 · 护城河未泄** | DeepSeek 调用 context 未注入 theory_formal/materials | fail → 阻断 + 告警 |
| **a-check-6 · 去重已做** | 匹配前确跑过两路去重且结论可见 | weak → 补做去重 |
| **a-check-7 · 计费未碰** | `billing` 三字段仍全 false，未越权写 | fail → 状态错乱告警 |
| **a-check-8 · 诚实标残留** | 若选 nail 时存在「次优但可接受」的妥协，须在决策日志诚实标注（不假装完美命中）| advisory → 记日志 |

**禁伪声明**：风**不假装**自己 100% 选对了 nail。匹配置信、是否次优妥协、是否还有未解的价值取舍，都诚实记入决策日志（`token_spent` 同侧的 audit jsonl）。**宁可升级一次，不伪造一次「我确定」。** 这是本契约对「选错 nail = 整链白做」的最后一道禁伪防线。

---

## 12. TBD（开口 · 待拍板 · 禁伪不臆造）

> 与 nailforge tech_design §9 的产品定义 4 项强耦合；风作为「定 spec」的节点，最受这 4 项影响。**未拍板前不写死阈值/实现。**

| # | TBD 项 | 现状（写实最小假设）| 待拍板 | 上游耦合 |
|---|---|---|---|---|
| **①** | **`a1_inputs` 的具体形态** | 按所选 nail 的 a1 signature 结构化填充；但「用户输入是自然语言意图 / 选模板填槽 / 上传素材」未定 | spec 是什么（tech_design §9①）| `forge_spec.a1_inputs` schema、澄清话术 |
| **②** | **catalog 暴露给客户线的 nail 子集** | 假设 Tier1 = 全部 active organ_nail；但 ¥5 客户线该看到哪些（轻量 vs 完整 9 原子、是否含会触发 thinking 模式（旧称 R1，id 已停用 X11）的重 nail）未定 | 流水线深度（tech_design §9②）+ 成本隔离 | 匹配候选集、token 闸预估 |
| **③** | **匹配置信阈值 + 去重相似度阈值 + 澄清轮数上限 N** | 运行期配置，本文留为 policy | 具体常量（依 ②③拍板后定）| §5 N 轮、§6.2 置信阈、§6.1 判等阈 |
| **④** | **重试/迭代是否再起新 wind 会话** | 默认：失败重锻 = 新 forge_id = 新一轮风（重新澄清+重新 reserve）| 同 spec 失败重试是否免重新澄清 / 同会话内迭代（tech_design §9④）| 是否需 `parent_forge_id`、风是否可跳过澄清直接复用上次 forge_spec |
| **⑤** | **用户记忆的字段 schema + 反哺契约** | 假设 void 反哺「偏好语言/工具链/历史 nail/历史 escalate」| void 节点写什么、风读什么的精确契约（与 void 子文档对齐）| §2.1 记忆输入、§5 预填 |
| **⑥** | **wind_agent_contract runtime gate 是否实装 enforce** | 类比 tech_design §10 / harness PR-09：schema 已定，runtime 强制可能 pass-through 起步 | gate 真拦截 vs 透明 | §9 contract enforce 模式 |

> **诚实声明（a9 禁伪）**：本文消费的上游 = nailforge tech_design（L3）+ NailForge harness_engineering.S0.3 organ/action nail（AGENT_CONTRACT 风格来源）+ CANONICAL 五节点契约（任务给定）。ForgeState 字段名 / 五节点名 / reserve-commit-release / ref_no=forge_id / Tier0-T-M·Tier1·Tier2 / DeepSeek / WM 硬约束**逐字遵循未改名**。本节点细节中**未由上游确定**的（①-⑥）明确标 TBD，未臆造。verdict = **CONDITIONAL_GO**（admission/role/hooks/exit/escalation/contract 写实；6 项 TBD 为已声明残留，多数随 tech_design §9 产品拍板才能收窄）。

---

<!--
forged_with: harness_engineering.S0.3-E0-A1-L1 · pipeline a1→a2→a3→a7(禁伪)→a9
canonical_shared_with: [agent_fire, agent_earth, agent_water, agent_void]
sibling_docs_pending: FORGE_RUNTIME(总) + fire/earth/water/void(task #35)
do_not_rename: ForgeState 字段 / wind·fire·earth·water·void / reserve·engrave·escalate·fail_release
              / reserve-commit-release / ref_no=forge_id / Tier0-T·Tier0-M·Tier1·Tier2
audit: CONDITIONAL_GO (6 TBD declared, no fabrication)
-->
