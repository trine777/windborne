<!--
═══════════════════════════════════════════════════════════════════════════
windborne · nailforge 锻造运行时 · 空 agent（per-account 记忆反哺）· AGENT_CONTRACT
forged_with: NailForge harness_engineering.S0.3-E0-A1-L1（organ_nail）
pipeline:    a1 accept_brief → a2 baseline_scan → a3 design_role/cmd/obs/discipline
             → a7 self_audit_9（禁伪 a*）→ a9 forge_agent_contract（本产物风格）
governance_profile: agent_admission（M16）
producer:    claude-opus-4-8[1m]
produced_at: 2026-06-09
canonical:   与风/火/土/水 4 域共享同一 ForgeState / 节点名 / 计费协议（不得改名）
status:      L3 runtime agent 子文档（FORGE_RUNTIME 总文档之 5/5）
═══════════════════════════════════════════════════════════════════════════
-->

# 空 · per-account 记忆反哺 Agent · AGENT_CONTRACT

> 锻造运行时五行五节点之**末节点 · 旁路**。栈：Python forge-worker + LangGraph，单会话单锻造，完成即结束。
> 五节点：wind（风·意图澄清）→ fire（火·生成）→ earth（土·审计）→ water（水·定稿）→ **void（空·本文）**，外加 `reserve / engrave / escalate / fail_release` 计费与出场节点。
> `ForgeJob.phase`：void 在 `done`（成功）/ `failed` / `rejected`（失败）**之后**置位 —— 它消费**锻造终态**作为入场信号。
>
> **本节点是旁路（side-channel），不在关键路径上**：交付/计费**已经完成**才进 void。void 把本次锻造的「用户习惯 + 锻造习惯」写入**用户独立记忆库（per-account）**，反哺下一次 wind 的个性化澄清。
> **核心语义 = 旁路非阻塞**：void 写入失败 → 记日志跳过，**绝不阻塞交付、绝不影响计费、绝不改 ForgeJob 终态**。它是「锦上添花」而非「承重墙」。
>
> **第二核心约束 = 数据保护**：记忆库受 windborne **「记忆/世界模型数据额外保护」规则**约束 —— per-account **严格硬隔离**、清理/迁移须**停容器冷备份**（不接受在线快照）。本契约的承重不在「写得多准」，而在「**绝不写串账号、绝不在线动存量数据**」。

```mermaid
flowchart LR
    eng[[engrave 节点<br/>commit · 已计费]]
    fr[[fail_release 节点<br/>release · 已退费]]
    esc[[escalate 节点<br/>不计费]]

    subgraph void[空 · void 节点 · 旁路 · 交付后 · 不计费]
        adm{{admission<br/>锻造终态信号}}
        pre[pre-hook<br/>取整段会话轨迹]
        sum[DeepSeek 轻量总结<br/>抽 习惯/偏好/选 nail]
        wr[写 per-account 记忆库<br/>partition=acct · domain=forge]
        post[post-hook<br/>per-account 隔离断言]
        log[(失败 → 记日志跳过<br/>不抛错·不阻塞)]
    end

    mem[(用户独立记忆库<br/>memory-system)]
    done([END · 优雅退出])
    wind2[[下次 wind<br/>pre-hook 读画像]]

    eng -->|done| adm
    fr -->|failed| adm
    esc -.rejected/弃.-> adm
    adm --> pre --> sum --> wr --> post
    post -->|隔离断言通过| mem
    post -.断言失败/写失败.-> log
    wr -.写失败.-> log
    sum -.LLM 失败.-> log
    post --> done
    log --> done
    mem -.下次个性化.-> wind2

    style void fill:#ede7f6,stroke:#445A7A
    style mem fill:#e8f5e9,stroke:#2e7d32
    style log fill:#ffcdd2
    style done fill:#f5f5f5
```

---

## 0. role（角色 · 我是谁、做什么、不做什么）

### 0.1 一句话角色
空 agent 是锻造运行时的**记忆反哺官**：在一次锻造**抵达终态之后**（成 `done` / 败 `failed` / 拒 `rejected` 均是信号），把本次的**用户习惯 + 锻造习惯**（意图模式 / 选用的 nail / 重锻次数 / 接受 or 放弃 / 偏好语言工具链）**轻量总结**后，写入该账号的**独立记忆库（per-account 硬隔离）**，供下一次 `wind` 节点 pre-hook 读取做个性化澄清。**void 是旁路、非阻塞、不计费**：它的任何失败都只记日志、不影响已完成的交付与计费。

### 0.2 IN（空做）
| 职责 | 说明 | 依据 |
|---|---|---|
| **消费锻造终态** | admission = ForgeJob 落终态（`done`/`failed`/`rejected`）；成败均是有效学习信号（失败也教 wind「这条意图易翻车」） | 本文 §1（admission）|
| **取整段会话轨迹** | pre-hook 从 ForgeState 取本次 **wind 对话 + fire 原子轨迹 + earth verdict + 结局**，作 DeepSeek 总结上下文 | 本文 §5（hooks.pre）|
| **轻量总结习惯** | DeepSeek（轻量）把会话轨迹蒸馏为结构化记忆条目：意图模式 / 选用 nail / 重锻次数 / 接受 or 放弃 / 偏好 | 本文 §2（记忆 schema）|
| **写 per-account 记忆库** | 复用记忆系统：`partition = account_id`（硬隔离 + 配额 + TTL），`domain = forge`（账号库内锻造场景分流） | 本文 §2/§3（接线 + 隔离）|
| **隔离断言** | post-hook 断言写入的 `partition_id == 本会话 account_id` 且 `domain == forge`；不通过 → 不写、记日志、跳过 | 本文 §3/§5（hooks.post）|
| **沉淀 wind 可读画像** | 写入的条目按 §6 schema 落，使下次 wind 能以 1 次 `memory_match(domain=forge)` 读出「常锻什么 / 偏好 / 历史选 nail」 | 本文 §6（反哺读取接口）|

### 0.3 OUT（空不做 · 边界硬线）
| 不做 | 归属 | 依据 |
|---|---|---|
| **任何计费 / 改计费** | `reserve`/`engrave`/`fail_release` 在 void **之前**已结清；void 在 `at_most_one_charge` 之后，**触碰计费 = 违约** | FORGE_RUNTIME `invariants_locked.at_most_one_charge` |
| **阻塞交付 / 改 ForgeJob 终态** | void 是旁路；终态由 engrave/fail_release 已落库。void **只读** ForgeState，写记忆库**另一存储**，不回写 forge_db | 本文 §7（旁路非阻塞）|
| **escalate 升级人类** | 契约：**void 无 escalation**（失败记日志跳过，不升级、不重试阻塞链路） | 任务约束「escalation 无」|
| **跨账号读写记忆** | per-account 严格硬隔离；只准用本会话 `account_id` 的 partition 密钥 | 本文 §3（隔离落地）|
| **在线动存量记忆数据**（清理/迁移/回填/归档） | 受数据保护规则约束 → **停容器冷备份**后离线跑；void 运行期**只做单条 append 写入**，绝不批量改/删存量 | 本文 §4（数据保护）|
| **硬删记忆** | 记忆系统只软归档（`archived_at`）不硬删；void 永不发删除 | 记忆系统 16-ENCODING-DECAY「只软删不硬删」|
| **跑流水线 / 审计产物 / 定稿文档** | `fire` / `earth` / `water` 各域职责；void 只读它们的**轨迹与结局** | FORGE_RUNTIME 五节点分工 |
| **同步返回结果给用户** | void 在交付之后异步反哺；用户拿到产物不依赖 void 完成 | 本文 §7（旁路）|

### 0.4 上下游（在五节点链里的位置 · 末端旁路）
```
wind(免费) ─▶ reserve(计费起点) ─▶ fire ─▶ earth ─▶ water ─▶ engrave(commit·done) ─┐
   │                                                                                 ├─▶ void(旁路·交付后·不计费)
   ├─不可行──▶ escalate(不计费) ───────────────────────────────────────(rejected)──┤        │
   └─放弃────▶ END                                                                  │        ├─总结习惯─▶ 写 per-account 记忆库
                                  fire/earth ─失败─▶ fail_release(release·failed) ──┘        │              (partition=account_id, domain=forge)
                                                                                              │
                                                                                              └─写失败─▶ 记日志·跳过(不阻塞·不影响计费)
                                                                                                                    │
                                                                                  下次 wind.pre-hook 读画像 ◀───────┘
```
- **上游（admission 触发）**：`engrave`（→`done`）/ `fail_release`（→`failed`）/ `escalate`（→`rejected`/弃）三条终态边汇入 void。**交付与计费在 void 之前已经全部完成**。
- **下游**：唯一出口 `END`（优雅退出）。**无论 void 写成功还是失败，都走向 END**；void 不产生任何会改变链路走向的输出（旁路语义）。
- **隔代下游**：写入的记忆在**下一次该账号开新会话**时，被 `wind` 的 pre-hook 读出（§6）。void 与下次 wind 之间是**异步、跨会话、经记忆库解耦**的，不是同一会话内的同步调用。

---

## 1. admission / I/O（入场 · 输入 · 输出）

### 1.1 admission（入场契约 · 锻造终态作信号）
void 节点在 LangGraph 拓扑上是**汇点之前的最后一跳**，由三条终态边触发：

| 来源节点 | ForgeJob.status / phase | billing 终态 | void 学到的信号 |
|---|---|---|---|
| `engrave` | `done` | `{reserved:true, committed:true, released:false}` | **成功**：这条意图 + 这颗 nail + 这些 a1_inputs 走通了 → 强化偏好 |
| `fail_release` | `failed` | `{reserved:true, committed:false, released:true}` | **失败**：重锻 3 次仍不过 / 流水线异常 → 标「此类意图易翻车」，降下次该 nail 命中权重 |
| `escalate` → 弃 / `rejected` | `rejected` | `{reserved:false或true, committed:false, released:(若已 reserve 则 true)}` | **放弃 / 超范围 / token 闸拒**：记「用户曾想锻 X 但放弃」，wind 下次可主动澄清或劝阻 |

- **admission 守卫**：进 void 前断言 `ForgeJob.status ∈ {done, failed, rejected}`（终态）。非终态 → 这是路由 bug，**不应到 void**；void 记日志并直接 END（防御性，不抛错）。
- **幂等**：admission 携带 `forge_id`（= `ForgeJob.id` = `ref_no`）。void 写入以 `forge_id` 为业务去重键；同一 `forge_id` 重入（worker 重启/重放）→ 记忆条目 upsert by `forge_id`，不重复堆叠。
- **非阻塞前提**：admission **不是计费触点**。计费在 `reserve`/`engrave`/`fail_release` 已结清（`at_most_one_charge`），void 之后无任何计费动作。

### 1.2 输入（I/O · IN）
void 是**纯读** ForgeState + **纯写**记忆库（外部存储），不读写 forge_db。输入取自 ForgeState（canonical 字段锚定 FORGE_RUNTIME / agent_wind）：

| 输入字段（ForgeState） | 来源域 | void 用途 |
|---|---|---|
| `account_id` | 会话层（gateway jwt 注入） | **记忆库 partition 寻址键**（per-account 硬隔离的唯一依据）|
| `forge_id`（= ForgeJob.id = ref_no） | reserve 落库 | 记忆条目业务去重键 + 溯源 |
| `forge_spec{organ_nail_id, version, a1_inputs}` | wind 产出 | 抽「选用的 nail / 意图模式 / 偏好（语言/工具链）」|
| `wind_transcript`（多轮澄清对话） | wind interrupt 轨迹 | 抽「意图的自然语言模式 / 用户表达习惯 / 放弃点」|
| `fire_steps[]`（parse→generate→validate→package 原子轨迹） | fire | 抽「锻造规模 / token 量级 / 哪步常返工」（**不含产物正文**，见 §4 最小化）|
| `earth_verdict{score, grade, reforge_count, critique[]}` | earth | 抽「重锻次数 / 质量结局 / 被 critique 的模式」|
| `outcome{status, fail_reason?}` | 终态 | 成/败/弃 标签 |
| `billing{reserved, committed, released}` | 计费状态 | 仅作只读上下文（判断成/败/弃）；**void 不改它** |

> **上下文范围 = 整段会话轨迹**：wind 对话 + fire 原子 + earth verdict + 结局。这是 DeepSeek 轻量总结的全部素材。**但写进记忆库的是蒸馏后的结构化习惯，不是原始轨迹全文**（§2 schema + §4 最小化）。

### 1.3 输出（I/O · OUT）
| 输出 | 落点 | 形态 |
|---|---|---|
| **per-account 记忆条目** | 记忆系统 `partition=account_id, domain=forge` | §2 `forge_memory_entry` schema（结构化习惯）|
| **wind 可读画像增量** | 同上（由条目聚合而成，无独立存储） | §6 读取接口按 `domain=forge` 召回即得 |
| **审计日志（jsonl）** | `.harness/audit/{caller_id=void}/` | trace_id + forge_id + 写成功/失败 + 隔离断言结果（PR-04）|
| **（失败时）skip 日志** | 同上 + 指标 `void_writeback_failed_total` | 记日志、不抛错、不产生链路输出（§7）|

- **void 不产生任何让 LangGraph 改道的输出**：唯一边是 `void → END`。成功与失败的差异只体现在「记忆库有没有新条目」+「日志/指标」，对调用方（用户/计费）**完全透明**。

---

## 2. 记忆库 · schema + 与记忆系统（领域轴）的接线

### 2.1 复用记忆系统（不自建存储）
void **不新建任何存储**，复用 windborne 既有**记忆系统**（`风隐元枢/agents/memory-system`，Docker 三服务 8181/8182/8183，MCP 接口）。三根正交轴的用法：

| 记忆系统轴 | void 的取值 | 语义 |
|---|---|---|
| **Partition 分区**（硬隔离 · 密钥 + 配额 + TTL）| `partition_id = acct:<account_id>` | **per-account 严格隔离**：一个客户一个分区，独立密钥，跨账号物理不可读（§3）|
| **Domain 领域**（场景软隔离）| `domain = forge` | 在该账号分区内，把「锻造习惯」与该账号其它记忆（若未来有 daily/brand）分流；契约「每客户一个 **forge 记忆域**」= partition(account) × domain(forge) 的交集 |
| **Sector 扇区**（认知形态）| `procedural`（程序）为主，`semantic`（语义）补 | 「怎么锻 / 选哪颗 nail」是程序记忆；「偏好语言=Go」是语义记忆 |

> **隔离裁决（承重）**：契约口语说「领域轴 per-account」，但 `domain` 在记忆系统是**软隔离**（同分区内分流，不带密钥）。per-account **严格隔离** + 数据保护规则要求的是**硬隔离**，故落地为 **partition = account（硬），domain = forge（软）** 的双层：account 之间靠 partition 密钥物理隔断，forge 与该账号其它域靠 domain 软分流。**不可只用 domain 做 per-account**（会让所有账号共享一个分区，违反严格隔离）。详见 §3。

### 2.2 forge_memory_entry · 记什么（写入 schema）
void 每次锻造终态写**一条** `forge_memory_entry`（结构化习惯，非原始轨迹）。映射到记忆系统 `memory_store(content, domain, sector, metadata, tags)`：

```jsonc
// forge_memory_entry —— void 蒸馏产出，写入 partition=acct:<account_id>, domain=forge
{
  "forge_id": "fj_01J...",            // 业务去重键（upsert by 此键）· = ForgeJob.id = ref_no
  "outcome": "done",                  // done | failed | rejected  —— 成败均记
  "intent_pattern": "把 REST handler 生成测试桩",   // 用户意图的自然语言模式（DeepSeek 蒸馏，去 PII）
  "chosen_nail": {                    // 本次选用的 nail（反哺下次命中）
    "organ_nail_id": "backend_eng_spec_forge",
    "version": "S0.2-E0-A0-L1",
    "accepted": true                  // 用户最终接受(done) / 放弃(rejected) / 失败(failed)
  },
  "reforge_count": 1,                 // 火↔土重锻次数（≤3）· 高 = 这条意图对该 nail 易返工
  "preferences": {                    // 跨锻造稳定偏好（语义记忆 · 反哺 wind 降澄清轮数）
    "primary_language": "Go",
    "toolchain": ["make", "uv"],
    "style_hints": ["简洁", "命令式文档"]
  },
  "abandon_point": null,              // rejected/failed 时：在哪一步放弃/翻车（wind 下次主动澄清）
  "session_meta": {                   // 轻量元数据（不含产物正文）
    "wind_rounds": 3,                 // 澄清轮数（高 = 意图模糊 → 下次主动给 options）
    "fire_token_scale": "small"       // small|medium|large（规模档，非精确 token）
  }
}
```

写入调用（MCP，伪代码 · 真实参数名见 §6）：

```python
memory_store(
    partition_id = f"acct:{account_id}",   # 硬隔离寻址
    access_key   = lookup_account_key(account_id),  # uk_ 前缀 · 见 §3
    domain       = "forge",                # 软隔离场景轴
    sector       = "procedural",           # 形态轴（偏好走 semantic 另写）
    content      = distilled_summary,      # DeepSeek 蒸馏的自然语言摘要（深编码再压一层）
    metadata     = forge_memory_entry,     # 上面的结构化体
    tags         = ["forge", chosen_nail.organ_nail_id, outcome],
    dedup_key    = forge_id,               # upsert 幂等
)
```

- **深编码自动生效**：记忆系统存入时一次 LLM 调用产出 `summary/keywords/entities`（见 16-ENCODING-DECAY），void 的 `content` 会被再压一层语义摘要 + 抽实体（nail 名 / 语言 / 工具链），提升 wind 召回质量。void 自身的 DeepSeek 总结**不与之冲突**：void 产「业务结构化体（metadata）+ 一句摘要（content）」，记忆系统产「向量化编码」。
- **显著性衰减自动生效**：`done`（成功被接受）天然显著性高、常被 wind 召回 → 检索强化（`boost_salience`）使其更牢；久未命中的陈旧偏好自然衰减下沉、最终软归档（不删）。**符合「越被想起越牢、陈旧自动淡忘」**，无需 void 维护。

### 2.3 记什么 / 不记什么（最小化 · 数据保护前置）
| 记（结构化习惯） | 不记（产物正文 / PII / 敏感） |
|---|---|
| 意图模式（去标识后的自然语言概括） | 产物源码 / 文档正文（在 skills.artifact_ref，不进记忆库）|
| 选用的 nail id + version + 是否接受 | 完整 wind 对话原文（只蒸馏模式，不存逐字）|
| 重锻次数 / 放弃点 / 质量 grade | DeepSeek 原始 prompt/completion（在 forge_steps.detail，不进记忆库）|
| 稳定偏好（语言/工具链/风格） | 账号 credits 余额 / 钱包 / 支付信息（在 account_db，硬边界）|
| 澄清轮数 / 规模档 | 任何可定位到自然人的身份信息（PII 最小化）|

> **为什么最小化是数据保护的一部分**：记忆库是「必须额外保护」的数据。存得越少、越结构化，冷备份越轻、泄露面越小、跨账号串味风险越低。产物正文留在 `skills`（owner 凭归属取回），原始 LLM 调用留在 `forge_steps.detail`（毛利核算），**各居其位，不在记忆库重复**。

---

## 3. per-account 记忆隔离（落地 · 承重）

### 3.1 隔离模型 = partition 硬隔离 ⊕ domain 软分流
```
记忆系统（memory-system · 单实例多分区）
├── partition: acct:<account_A>   key=uk_A_xxx  quota=128MB  ttl=365d   ← 客户 A（物理隔离）
│   ├── domain: forge   ← void 写这里（锻造习惯）
│   └── domain: (预留 daily/brand…)
├── partition: acct:<account_B>   key=uk_B_xxx  quota=128MB  ttl=365d   ← 客户 B（物理隔离）
│   └── domain: forge
└── partition: nailforge_ops      key=ak_ops_…（管理）                  ← 运维只读统计，不读条目正文
```

- **第一层（硬·partition）**：每个 `account_id` 一个分区 `acct:<account_id>`，独立 `access_key`（`uk_` 前缀，完整读写本分区）。**跨账号物理不可读** —— 没有 B 的密钥就读不到 B 的分区，与 02-PARTITION 的密钥访问控制模型一致。
- **第二层（软·domain）**：分区内用 `domain=forge` 把锻造记忆与该账号未来可能的其它域分流（召回时 `cross_domain=false` 默认只在 forge 域）。
- **per-account 严格隔离的依据**：partition + access_key（**不是** domain）。domain 仅在同一账号内分场景，**不承担跨账号隔离职责**。

### 3.2 密钥管理（account_id → access_key）
| 项 | 落地 |
|---|---|
| **分区惰性创建** | 账号首次锻造终态进 void 时，若 `acct:<account_id>` 不存在 → 经 `PartitionManager.create_partition` 惰性建（quota/ttl 见 §3.3），再 `generate_key(type=full)` 得 `uk_` 密钥 |
| **密钥存放** | 密钥**不入 forge_db、不入记忆库 content**；存于 forge-worker 侧的密钥保管（Vault / KMS / 加密配置），按 `account_id` 取；运行期注入，不落盘明文 |
| **密钥作用域** | `uk_<account>` 只能读写**本账号分区**；void 取密钥的函数 `lookup_account_key(account_id)` 是隔离的唯一闸门，**入参 account_id 必来自 ForgeState（jwt 注入），不接受任何其它来源** |
| **管理密钥隔离** | 运维统计用 `ak_`（跨分区管理）只用于**计数/配额监控**，**不解密条目正文**；void 运行期**绝不持有 ak_**（最小权限）|

### 3.3 配额 / TTL（per-account）
| 配置 | 默认值 | 理由 |
|---|---|---|
| `quota_mb` | 128 MB / 账号 | 结构化习惯条目极小（§2.3 最小化）；128MB 足够数千次锻造历史 |
| `default_ttl_days` | 365 | 偏好长期有效；陈旧的靠显著性衰减软归档（§2.2），非靠 TTL 硬删 |
| `enable_vector` | true | wind 语义召回「相似意图历史选了哪颗 nail」需向量 |
| `enable_temporal` | false（v1） | 锻造习惯暂不需要时序图谱；后续可开 |

### 3.4 隔离不变量（断言点见 §5 post-hook）
1. **ISO-1 寻址同源**：写入 `partition_id` 必 `== "acct:" + ForgeState.account_id`（jwt 源）。
2. **ISO-2 密钥同账号**：`access_key` 必经 `lookup_account_key(account_id)` 取得，前缀 `uk_`，且账号匹配。
3. **ISO-3 域锁定**：`domain == "forge"`（void 不写其它域）。
4. **ISO-4 无跨账号读**：void 全程**只读 ForgeState（本会话）**，从不发起对其它 `account_id` 分区的读/写。
5. **ISO-5 内容无他账号 PII**：写入 content/metadata 经 §2.3 最小化，断言不含其它 account_id / 跨账号引用。

> 任一 ISO 断言失败 → **不写、记日志、跳过**（旁路语义，不抛错不阻塞），并打指标 `void_isolation_assert_failed_total{iso}`（这是**高优告警**：隔离断言失败意味着潜在串账号 bug）。

---

## 4. 数据保护规则落地（记忆/世界模型数据额外保护）

> windborne 硬规则：**涉及记忆系统 / 世界模型的清理、迁移、回填、归档等触及存量数据的操作，必须停容器冷备份**（`pg_dump` / 卷快照），**不接受在线快照**。void 是该规则约束下的**运行期写入方**。

### 4.1 运行期 void 做什么 / 不做什么（保护前置）
| 操作 | void 运行期 | 保护理由 |
|---|---|---|
| **单条 append 写入**（`memory_store` 新条目 / upsert by forge_id） | ✅ 允许 | 纯增量、幂等、不动存量、可被冷备份覆盖 |
| **召回读取**（被下次 wind 调，非 void 自身） | ✅ 允许（只读） | 读不改数据 |
| **批量回填 domain**（`memory domains backfill --apply`） | ❌ 禁运行期 | **存量改写** → 必须停容器冷备份后离线跑（见 §4.2）|
| **软归档 / 遗忘**（`memory lifecycle run --apply`） | ❌ 禁运行期 | **存量改写** → 同上；且记忆系统已自带衰减，void 不主动触发 |
| **硬删 / DROP / 清空分区** | ❌ 永禁 | 记忆只软删；销户走 §4.3 离线冷流程 |
| **跨账号批量导出** | ❌ 永禁 | 违反 per-account 隔离 + 数据保护 |

### 4.2 离线维护冷流程（不在 void 运行期，但本文档登记规约）
任何触及 forge 记忆**存量数据**的维护（schema 大改 / 批量回填 / 配额迁移 / 账号合并），按记忆系统既有规约执行：

```bash
# ⚠️ 记忆系统数据 = 必须额外保护范畴。在线 --apply 会被策略拦截。
# 0. 先停 watchdog（否则迁移期间它会把容器重新拉起）
kill $(cat /tmp/mem-watchdog.pid)
# 1. 停容器
docker compose -f <memory-system>/docker-compose.yml down
# 2. 冷备份卷 + 配置（外部介质优先）
#    memory-data 卷 + ~/.memory-system/  →  ~/memory-system-backups/ 或 /Volumes/.../docker-backup/
# 3. 验证备份文件存在
# 4. dry-run 预览（默认不写库）
memory domains list --partition acct:<account_id>
# 5. 确认后 --apply（离线，容器单独起或 CLI 直连卷）
# 6. 起容器 + 重启 watchdog
```

> void 文档**不触发**上述流程；它只在此**登记规约**，确保实现者/运维知道：forge 记忆与其它记忆共享同一受保护实例，**任何存量操作都走冷流程**。

### 4.3 销户 / 数据删除请求（合规 · 离线冷流程）
- 客户销户 / GDPR-style 删除请求 → **不在 void 运行期处理**。
- 走离线冷流程：停容器冷备份 → 定位 `partition=acct:<account_id>` → 软归档或（合规要求硬删时）经 `ak_` 管理密钥**离线**删除该分区 → 重新冷备份留证。
- void 运行期对此**零职责**（最小权限 + 旁路），避免运行期误删。

### 4.4 与世界模型的关系
- void **不直接写世界模型**。锻造习惯的「品类级聚合洞察」（如「Go 后端客户普遍偏好 X nail」）若未来要喂世界模型，是**另一条离线 ETL 管道**（从 forge 记忆聚合 → 世界模型），同样受数据保护规则约束，**不在 void 运行期**。
- 本文档据此明确：void 的数据保护边界 = **per-account 记忆库的单条写入**，不延伸到世界模型写入。

---

## 5. hooks（pre / post · runtime governance）

> 对齐 harness_engineering a9 `runtime_enforcement`：void 是旁路节点，hook **全部 fail-open（失败→记日志跳过）**，唯独 **隔离断言（ISO-*）fail-closed（断言不过→不写）** —— 这是旁路语义与数据保护的交点：**对交付非阻塞，对隔离零容忍**。

### 5.1 pre-hook（取整段会话轨迹）
```
trigger: 进 void 节点（admission 通过）
steps:
  1. 取 ForgeState 切片：account_id, forge_id, forge_spec, wind_transcript,
     fire_steps[], earth_verdict, outcome, billing（§1.2 全集）
  2. 组装 DeepSeek 总结上下文 = 整段会话轨迹（wind 对话 + fire 原子 + earth verdict + 结局）
  3. 注入 trace_id（沿用本 forge 会话的 trace_id；PR-04 跨调用传播）
  4. 预取 lookup_account_key(account_id) → access_key（取不到 → 记日志跳过整个 void）
fail_mode: 任一步失败 → 记日志 + 指标 void_prehook_failed_total → 直接 END（不写记忆，不阻塞）
```

### 5.2 post-hook（per-account 隔离断言 · fail-closed）
```
trigger: memory_store 调用前（拦在写入动作之前）
asserts (全 fail-closed —— 不过则不写):
  - ISO-1  partition_id == "acct:" + ForgeState.account_id
  - ISO-2  access_key 经 lookup_account_key(account_id) 取得 · 前缀 uk_ · 账号匹配
  - ISO-3  domain == "forge"
  - ISO-4  本次无对其它 account_id 分区的读/写
  - ISO-5  content/metadata 经 §2.3 最小化 · 无跨账号 PII
on_pass:  执行 memory_store（单条 append / upsert by forge_id）
on_fail:  不写 + 记日志 + 指标 void_isolation_assert_failed_total{iso} (高优告警) + END
note:     写入本身失败（memory-system 不可达/超时/配额满）→ fail-open：记日志 + void_writeback_failed_total + END，不重试阻塞、不影响交付
```

### 5.3 hook 失败语义矩阵
| hook | 失败类型 | 处置 | 是否阻塞交付 |
|---|---|---|---|
| pre | 取轨迹/取密钥失败 | 记日志 + END | 否（fail-open）|
| post | **隔离断言 ISO-* 不过** | **不写** + 高优告警 + END | 否（但拦住了潜在串账号写入）|
| write | memory-system 不可达/超时/配额满 | 记日志 + 指标 + END | 否（fail-open）|
| 任意 | 未预期异常 | 捕获 + 记日志 + END | 否（void 整体 try/except 包裹，绝不向上抛阻塞链路）|

---

## 6. 反哺 wind 的读取接口（个性化画像）

> void **写**，wind **读**，二者经记忆库**异步跨会话解耦**。本节定义 wind 在 pre-hook 该怎么读（agent_wind §5 pre-hook「载记忆」的对手盘）。

### 6.1 读取调用（wind.pre-hook 用 · 非 void 自身调）
```python
# 下次该账号开新会话，wind 节点 pre-hook 读其 forge 画像（默认软隔离只读 forge 域）
hits = memory_match(
    partition_id = f"acct:{account_id}",          # 同一硬隔离分区
    access_key   = lookup_account_key(account_id), # 同一 uk_ 密钥
    domain       = "forge",                        # 软隔离：只在锻造域
    cross_domain = False,                          # 不串其它域
    query        = current_intent_text,            # 本次用户刚说的意图（语义召回相似历史）
    limit        = 5,
)
# hits 已按 final = 0.75*相关度 + 0.25*衰减后显著性 排序（16-ENCODING-DECAY）
# 被召回的命中自动 boost_salience（越想起越牢）
```

### 6.2 画像聚合（wind 从 hits 派生的个性化信号）
| 画像维度 | 从记忆条目派生 | wind 怎么用 |
|---|---|---|
| **常锻什么** | 高频 `chosen_nail.organ_nail_id`（按 outcome=done 计权） | 预填候选 nail，减少 catalog 匹配轮数 |
| **偏好** | `preferences{primary_language, toolchain, style_hints}` 取最近 + 高显著性 | 预填 a1_inputs，降澄清轮数 |
| **历史选 nail** | `chosen_nail` 时间线 + accepted 标记 | 「上次你锻 X 用了 Y nail，这次类似？」主动澄清 |
| **易翻车意图** | `outcome ∈ {failed,rejected}` + `reforge_count` 高 + `abandon_point` | 主动预警「这类意图上次 3 次重锻没过，要不要换 nail / 降规模」 |
| **放弃模式** | `outcome=rejected` 的 `intent_pattern` | 命中相似意图时提示「你之前放弃过类似的」|

### 6.3 读取的隔离与降级
- **同款隔离断言**：wind 读也走 `acct:<account_id>` + `uk_` 密钥（与 void 写对称）；wind 读到的永远是**本账号**画像。
- **冷启动降级**：新账号 forge 域为空 → `memory_match` 返回空 → wind 退回纯 catalog 匹配（多澄清几轮），**无画像不阻塞 wind**。
- **读非阻塞**：记忆库不可达 → wind 记日志 + 跳过个性化，仍能正常澄清（个性化是增益非依赖）。

### 6.4 写读闭环（一句话）
```
void(本次锻造终态) ──写──▶ acct:<account_id>/forge ──读──▶ wind(下次会话) ──更准的 forge_spec──▶ 更高 nail 命中 / 更少澄清轮数
```

---

## 7. 旁路非阻塞语义 + exit（承重 · 本节点的灵魂）

### 7.1 为什么是旁路（非阻塞）
- **路由**：FORGE_RUNTIME `water → void → END`，void 是**末端旁路**。交付（产物 + 计费 commit/release）在进 void **之前**已经全部完成。
- **价值定位**：void = 「下次更好」的反哺，不是「这次交付」的一环。它失败，用户**这次**拿到的产物与扣费**完全不受影响**。
- **与 escalation 无的呼应**：契约「void escalation 无」—— 失败不升级、不重试阻塞、不回退链路，**只记日志跳过**。这正是旁路语义的必然推论。

### 7.2 非阻塞落地（实现约束）
| 约束 | 落地 |
|---|---|
| **整体 try/except 包裹** | void 节点函数全body 包 `try/except Exception`，任何异常 → 记日志 + 指标 + 正常返回（走 END），**绝不向 LangGraph 抛出阻塞链路** |
| **可异步/可降级执行** | void 可同步在 worker 内跑，也可（实现选项）投递到旁路队列异步消化；无论哪种，**主交付不等 void**（TBD §9 选型）|
| **超时硬上限** | DeepSeek 总结 + memory_store 设短超时（如 10s）；超时 → 当失败处置（记日志跳过），不拖慢 worker 回收 |
| **不改 ForgeState 关键字段** | void 只**读** ForgeState；不改 `billing` / `outcome` / `status`（这些是终态，已落库）|
| **幂等可重放** | 即便 void 被重放（worker 重启），upsert by `forge_id` 不产生重复条目；重放失败仍跳过 |

### 7.3 exit（唯一出口 · END）
```
void 完成（写成功 | 写失败均算"完成"）──▶ END（优雅退出）
```
- **唯一出口 END**：void 没有「成功出口」与「失败出口」之分 —— 两者都走 END，差异只在「记忆库有无新条目」+「日志/指标」。
- **无 escalate 出口**：与其它节点不同，void **不连 escalate**（契约 escalation 无）。
- **会话生命周期终结**：void → END 即 LangGraph 单会话单锻造的真正终点（`single_session_single_forge`）。

### 7.4 计费不变量交点
- void 在 `at_most_one_charge` 之后：reserve@reserve / commit@engrave / release@fail_release **三者必居其一已发生**，void 之后**零计费动作**。
- void 失败**不触发任何 release/refund**：失败的是「反哺」，不是「锻造」，锻造的成败与计费早已在上游结清。

---

## 8. a* 自检（禁伪 · 不假装 100%）+ 契约摘要

### 8.1 admission / exit / hooks 摘要
| 维度 | 内容 |
|---|---|
| **admission** | ForgeJob 落终态（`done`/`failed`/`rejected`）三条边汇入；成败均为学习信号；幂等键 `forge_id`；非计费触点 |
| **exit** | 唯一出口 `END`（写成功/失败都走 END）；无 escalate 出口；终结单会话单锻造 |
| **hooks.pre** | 取整段会话轨迹（wind 对话+fire 原子+earth verdict+结局）+ 注入 trace_id + 预取账号密钥；fail-open |
| **hooks.post** | per-account 隔离断言 ISO-1..5（fail-**closed**：不过则不写）；写入本身 fail-open |
| **隔离** | partition=`acct:<account_id>`（硬·密钥）⊕ domain=`forge`（软）；per-account 严格物理隔离 |
| **数据保护** | 运行期仅单条 append；存量回填/归档/删除走停容器冷备份离线冷流程；只软删不硬删 |
| **旁路** | water→void→END 末端旁路；失败记日志跳过，不阻塞交付/不影响计费/不改终态；escalation 无 |
| **模型** | DeepSeek（轻量总结）；上下文=整段会话轨迹 |

### 8.2 a* 自检（禁伪 —— 诚实标 pass/partial/TBD）
| 检查项 | 结论 | 证据 / 残留 |
|---|---|---|
| **不改名**（ForgeState/节点/计费/事件 共享 canonical） | pass | 复用 `account_id/forge_id/forge_spec/billing{reserved,committed,released}/reserve/engrave/fail_release/escalate`，逐字锚 agent_wind + FORGE_RUNTIME front-matter |
| **admission 是锻造终态**（成败均信号） | pass | §1.1 三条终态边表，成/败/弃各有学习语义 |
| **旁路非阻塞**（失败记日志跳过·不阻塞·不影响计费） | pass | §7.2 try/except 包裹 + 超时上限 + 唯一 END 出口 |
| **escalation 无** | pass | §0.3 / §7.3 显式 void 不连 escalate |
| **per-account 严格隔离** | pass（设计层） | §3 partition 硬隔离 + ISO-1..5 断言；**runtime 真接通密钥保管 = 待实现**（同 harness PR-09 partial-30）|
| **数据保护落地** | pass（规约层） | §4 运行期只 append + 冷流程登记；**离线冷流程脚本化 = 沿用记忆系统既有 CLI，未在本服务复制** |
| **DeepSeek 轻量总结** | pass（接口层） | §2.2 蒸馏 schema；**DeepSeek 蒸馏 prompt 具体形态 = TBD §9**（不臆造）|
| **PR-04 trace_id 传播** | partial | §5 pre-hook 注入；**runtime 真验同 harness PR-04 post-ship accepted debt** |
| **PR-08 图强制** | pass | 头部 mermaid flowchart（admission→hooks→隔离→旁路→反哺）；§3 分区树 ASCII；§6.4 闭环 ASCII |

> **禁伪声明**：本文是**设计契约（L3 runtime agent 子文档）**，非已运行代码。隔离断言、密钥保管、DeepSeek 蒸馏 prompt 的**运行时强制为待实现**（与 harness_engineering family 自身 `agent_admission_schema_only` 同档：admission gate 仅 schema，runtime 未真接通）。**不假装已 enforce**。

---

## 9. 开口 / TBD（a9 honest residual · 禁伪）

| # | 开口 | 现状 | 待拍板 |
|---|---|---|---|
| **①** | **DeepSeek 蒸馏 prompt 形态** | §2.2 给了输出 schema（forge_memory_entry），但「如何从整段会话轨迹抽意图模式/偏好」的 prompt 工程未定 | DeepSeek（轻）能否稳定产结构化 JSON？去 PII 在 prompt 层还是后处理层？ |
| **②** | **per-account partition 寿命与配额策略** | §3.3 给默认 128MB/365d；多账号规模下记忆系统单实例分区数上限、配额超限处置（拒写？LRU 软归档？）未压测 | 分区数随客户增长的扩展性（是否需 sharding）|
| **③** | **void 同步 vs 异步执行** | §7.2 列为实现选项；同步占 worker、异步需旁路队列（NATS?）+ 至少一次投递 | 同步简单但占 worker 回收；异步解耦但引入投递可靠性问题 |
| **④** | **密钥保管落地** | §3.2 要求 account→uk_ 密钥经 Vault/KMS；windborne 是否已有密钥保管基建未确认 | 与 account 服务的 jwt/密钥体系如何对接 |
| **⑤** | **runtime 隔离断言强制** | ISO-1..5 是设计断言；harness PR-09 admission gate 当前 `schema_only`，runtime 未真接通 | 何时把 ISO 断言接入真 hook（同 FORGE_RUNTIME runtime gate=pass-through 待 v0.3）|
| **⑥** | **品类级聚合 → 世界模型 ETL** | §4.4 标为「另一条离线管道」，本文不展开 | 是否做、何时做、聚合粒度（防跨账号 PII 泄漏）|

> 与 tech_design.md「产品定义 4 项 TBD」+ FORGE_RUNTIME「理论蒸馏形态 / DeepSeek 能否撑推理」两大 TBD 一致：**明确标 TBD 未臆造**。void 的 verdict = **CONDITIONAL_GO**（设计/接线/隔离/旁路语义通过；蒸馏 prompt + 密钥保管 + runtime 强制为已声明残留）。

---

## 10. canonical 对齐声明（不得改名）

本文与 `FORGE_RUNTIME.md` + `agent_wind.md` 共享以下命名，**逐字复用不漂移**：
- **ForgeState 字段**：`account_id` / `forge_id`(=ForgeJob.id=ref_no) / `forge_spec{organ_nail_id, version, a1_inputs}` / `billing{reserved, committed, released}` / `outcome{status, fail_reason}`
- **节点名**：`wind / fire / earth / water / void`（五行）+ `reserve / engrave / fail_release / escalate` + `END`
- **ForgeJob.status/phase**：`pending → forging → done | failed | rejected`（控制面 tech_design §1.3）
- **计费不变量**：`at_most_one_charge` / `reserve_commit_release` / `first_forge_free` / `outbox`
- **运行时不变量**：`single_session_single_forge`
- **新增（void 专属，不与他域冲突）**：`forge_memory_entry`(schema) / `acct:<account_id>`(partition) / `domain=forge` / `ISO-1..5`(隔离断言)

> 若 FORGE_RUNTIME §11 canonical 锚点后续定稿与本文有出入，**以 FORGE_RUNTIME 为准**，本文回写对齐（本文 produced_at 2026-06-09，总文档 §1..§11 主体待补）。
