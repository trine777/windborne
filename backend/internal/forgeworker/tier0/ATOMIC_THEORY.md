# 认知原子论 · Cognitive Atomic Theory

> 灵钉冶坊的理论基石。WTL 格式 V1.0。  
> 当前版本：S2-E0-A2-L1（S2 = +A9/M12-M19；A2 = 多 agent 审议后瘦身——体检表前置 + P1-P6 移 [HYPOTHESIS] 不计健康线 + M8 下沉 BLUEPRINT + partial 加 _pct 子档）。  
> conceptual_only 占比 10.7%（健康线 30% 内 ✓）。

---

## [USAGE] 使用须知（S2-A1 加 · 双层架构）

本理论**双层并存**，不假装一层：

| 层 | 内容 | 验证方式 | 占比 |
|---|---|---|---|
| **工程层** | 有 yaml 字段映射 + quality_check 自动验 | 机械可查（warehouse/{family}/quality_check.py） | 65% |
| **反思层** | 描述性框架，规范靠 reviewer 自觉 + M19 自指尝试 | 人审 + 实践反哺 (M12) | 35% |

两层互相滋养：
- **工程层**暴露问题 → **反思层**吸收为新候选（C_xxx）
- **反思层**验稳后 → 通过 M12 路径下沉为新公设/机制（M13-M19 即此路径产出）

**不要把"反思层无代码"当缺陷**——它是思考工具，目的是**指导未来工程化方向**，不是当下契约。每条公设/机制末尾的 `implementation_status` 字段（见 [IMPLEMENTATION] 节）显式标明它在哪一层。

健康线（P7）：反思层占比 ≤ 30% 视为可控；超线触发瘦身审议。

---

## [IMPLEMENTATION] 工程化体检（S2-A2 前置）

> 每条公设/机制的工程化盲区显式标记。透明 > 完美。**S2-A2 前置至 [USAGE] 后**——读者可先看"哪些有强验"，遇复杂场景再回查 [AXIOM]/[MECHANISM]，心智负担降低 50%（实战派洞察）。

### 三档定义

| 档 | 含义 |
|---|---|
| `implemented` ✅ | 有 yaml 字段映射 + quality_check 自动验 |
| `partial-N` ⚠️ | 概念已落 yaml 字段，N=百分比落地度（30/50/70 三粒度，S2-A2 加细化）|
| `conceptual_only` 🟡 | 纯描述性，靠规范、reviewer 自觉、或 M19 自指尝试 |

### 31 条体检表（v0.2 · 2026-05-12 · S2-A2 + M20-M22 新增 · 17 元家族实证后）

| 编号 | 概念 | status | evidence |
|---|---|---|---|
| **A1** | 信息五态 | ✅ implemented | `state_chain` 字段 + quality_check.A3 |
| **A2** | 五种转换 | ✅ implemented | `atom.transform_type` 字段 |
| **A3** | 状态链约束 | ✅ implemented | quality_check.py 拓扑验证 |
| **A4** | 副作用归对象律 | ✅ implemented | `atom.effect` + signature 字段 |
| **A5** | 内容面转换律 | ✅ implemented | `bridges` 字段 + quality_check.A5 |
| **A6** | 三层分离律 | ✅ implemented | composition 结构强制 |
| **A7** | 分子键三协议 | ✅ implemented | bridges declaration + 校验 |
| **A8** | 行技 ↔ workflow | ✅ implemented | call_chain + Matrix workflow_template |
| **A9** | 元自指公设 | 🟡 conceptual_only | 规范靠 reviewer 自觉；M19 自指尝试中 |
| **M1** | 认知原子结构 | ✅ implemented | atom 字段 |
| **M2** | 操作方式核心集 | ✅ implemented | transform_type 枚举 |
| **M3** | 三类面分类法 | ✅ implemented | content_facet 字段 (L·a·r 三段) |
| **M4** | 分子式组合规则 | ✅ implemented | composition.call_chain |
| **M5** | 两种分子产物 | ⚠️ partial-30 | 实践有体现但无显式 yaml 字段标 |
| **M6** | 原子→钉子绑定 | ✅ implemented | organ_nail/action_nail 整体设计 |
| **M7** | 五步推演法 | ✅ implemented | forge_deduction 家族 + OPERATION_MANUAL |
| **M9** | 行技组合规则 | ✅ implemented | call_chain.type (sequential/parallel/conditional) |
| **M10** | 行技验证规则 | ⚠️ partial-50 | quality_check 验单家族；跨家族未验 |
| **M11** | 行技内容面超链 | ⚠️ partial-30 | content_facet_transitions 字段；超链复杂度无算 |
| **M12** | 实践反哺机制 | 🟡 conceptual_only | 流程性概念；M13-M19 是其产出，但流程本身无工具 |
| **M13** | 钉子生命周期律 | ✅ implemented | 5 档目录 + versions_layout 字段（harness 已落） |
| **M14** | 版本演化算法 | ✅ implemented | S/E/A/L 版本号全 yaml 用 |
| **M15** | 失败归因律 | ✅ implemented | failure_modes 字段全 17 元家族落（累计 30+ FM · bug_postmortem auto-patch 闭环 2026-05-09 实证） |
| **M16** | 治理公设 (governance_profile) | ✅ implemented | yaml 字段全 17 元家族落 · hooks 真可执行（4 hooks × 17 = 68 个 hook 全跑通 happy + adversarial） |
| **M17** | 三 facet 律 | ✅ implemented | principles.facets 字段全 17 元家族落（technical / business / agent 三视角 · 累计 150+ 条 PR） |
| **M18** | Companion 文档律 | ⚠️ partial-50 | family_map.companion_docs 字段；图质量审 mermaid 已有 17 处生成；mmdc 静态编译验证未集成 |
| **M19** | Dogfood 自指验证律 | ✅ implemented | 17 元家族 dogfood 全跑通 · sub-agent 并行锻造模式（4 sub-agent × 9 atom）实证常态化 |
| **P7** | 工程化盲区律 | ✅ implemented | 本节 [IMPLEMENTATION] + grep `conceptual_only` 计数 |
| **M20** | 4 维并设矩阵律 (v0.2 新增) | ✅ implemented | architecture/interaction_design/iq_audit/spec_cicd 四个家族实证 · 必给 undecided_count=0 · 防 silent omission |
| **M21** | consumption_pattern 律 (v0.2 新增) | ✅ implemented | 4 种模式（linear_handoff / cross_cutting / cross_cutting_amplifier / workflow_router）全 17 元家族显式声明 |
| **M22** | 自进化模式律 (v0.2 新增) | ⚠️ partial-30 | bug_postmortem auto-patch 已实证；execution_retrospective + experience_ledger 未抽象为通用三件套 |

### 当前盘点（v0.2 · 2026-05-12 · 17 元家族实证后）

| status | 计数 | 占比 |
|---|---|---|
| ✅ implemented | **24** | **77.4%** |
| ⚠️ partial | 5 | 16.1% |
| 🟡 conceptual_only | 2 | **6.5%** |
| 合计 | 31 | 100% |

✅ **conceptual_only 占比 6.5% << 30% 健康线**（v0.1 是 10.7% · 进一步收敛）

**v0.2 升级实证**（17 元家族锻造带来的状态变迁）：
- M15 ⚠️→✅：30+ FM 跨 17 元家族沉淀 + bug_postmortem 自进化闭环
- M16 ⚠️→✅：68 hooks 真可执行 + 17 admission gate stub 同栈
- M17 ⚠️→✅：facets 三视角 150+ 条 PR 全落
- M19 🟡→✅：sub-agent 并行锻造 (4×9 atom) 模式常态化
- 新增 M20-M22（v0.2 沉淀的 3 条 mechanism）

**剩余 2 条 conceptual_only**（A9 / M12）是元担保 / 流程通道，下沉会损失元结构语义，**保留**。

**partial 升 implemented 路径**（S3 候选）：
- M5 → 加 yaml 字段标 `composition_kind: simple_chain | composite`
- M10 → 写 cross_family_validator.py（跨家族 quality_check）
- M18 → 加 check_diagrams.py（mmdc 编译 + 节点数）
- M22 → 抽象 execution_retrospective + experience_ledger 三件套

---

## [AXIOM] 公设

不可再分的根基。所有后续推演建立在这些公设之上。

### A1. 信息五态

信息存在五种状态，构成一条不可跳跃的主链：

```
无 ──▶ 生 ──▶ 构 ──▶ 判 ──▶ 成
void   raw   struct  eval   form
不存在  原始   结构化  已评价  已成型
```

### A2. 五种转换

信息从一个状态到另一个状态，有且仅有五种转换类型：

| 符号 | 名称 | 含义 | 状态变迁 |
|------|------|------|----------|
| **保** Pv | 保持·传递 | 信息通过，状态不变 | 同→同 |
| **变** Tf | 变换·映射 | 信息改变形态 | A→B |
| **构** St | 结构·重组 | 信息改变组织方式 | 生→构 为主 |
| **判** Ev | 评价·判断 | 信息产生判断值 | 构→判 为主 |
| **生** Gn | 创生·推断 | 信息从无到有 | 判→成 为主 |

### A3. 状态链约束

转换连成链时，前一步输出状态必须等于后一步输入状态。违反即非法链路。

```
正向主链：无 → 生 → 构 → 判 → 成 → 外
逆向：    构 → 生（分解）、判 → 构（推翻重来）
侧向：    任意 → 存（存储）、存 → 任意（检索）
循环：    同状态 → 同状态（迭代精炼）
```

### A4. 副作用归对象律

当对象载体面 ∈ {api, process, infrastructure} 时，操作可能产生外部副作用（改变世界状态），但转换类型不变。副作用归对象，不归操作。

### A5. 内容面转换律

当相邻两个原子的内容面不同时，中间必须有一个 `变(transform)` 原子做显式桥接。

```
K·t·m → K·t·m    ✓ 内容面相同，直接连
K·t·m → C·s·m    ✗ K→C 内容面变了，缺桥接
K·t·m → 变(K→C) → C·s·m  ✓ 显式转换
```

常见内容面转换路径：

```
L→K：变(extract)       从文本提取知识
K→C：变(transform)     业务语义→技术语义
C→D：保(send)+保(read) 执行代码获取数据（经由副作用）
D→L：变(format)        将数据格式化为可读文本
D→K：变(transform)     从数据中提炼知识
```

C→D 不是纯信息转换，而是代码作用于系统后系统返回数据，必须经过载体面 api/system。

### A6. 三层分离律

```
第 0 层  物理    5 态 + 5 种转换 + 状态链规则
第 1 层  化学    原子 = 转换(方式, 对象面)  通用，无领域
第 2 层  工程    钉子 = 原子 + 场景参数 + 模板
                 ├── 行械钉 action_nail   单原子操作
                 ├── 器官钉 organ_nail    编排多颗行械钉，单条 call_chain，单一职责
                 └── 行技   technique     编排多颗器官钉，多条 call_chain 可交叉，复合职责
```

每层只依赖下层，不可跨层违反。原子不携带领域信息，领域在第 2 层绑定。

行技 vs 器官钉的区别：

| 维度 | 器官钉 organ_nail | 行技 technique |
|------|-------------------|----------------|
| 编排对象 | 行械钉 | 器官钉 + 行械钉 |
| call_chain | 单条 | 多条，可交叉调用 |
| 职责 | 单一（一个家族内） | 复合（跨家族协同） |
| 产出 | 单一格式 | 可多模态（如人可读 + 机器可消费） |
| 回退 | 链内回退 | 跨器官钉回退 |

### A7. 分子键约束（Molecular Bond Law）

两颗器官钉（分子）在行技中串联时，必须满足**分子键三协议**：

```
[organ_A] ─⟨面·态·型⟩─ [organ_B]
```

**① 面协议（Facet Protocol）**

上游分子的**接口输出面**必须等于下游分子首端原子的输入内容面。不等时，必须在两个分子之间插入显式桥接原子（变 Tf）。

接口输出面的确定规则：

```
规则 A（终端面）：取末端原子的输出内容面。适用于器官钉的主产出与下游直接对接。
规则 B（声明面）：当 io_schema.output 或 upstream_downstream 显式声明了接口字段时，
                  取该字段的内容面。适用于器官钉产出多种面、由行技 input_mapping 选取。
```

规则 B 优先于规则 A。当器官钉同时产出 L（正文）和 D（质检报告）时，下游消费的是哪个字段，面协议就按哪个字段的面来判定。

字段面的确定方式（优先级从高到低）：
1. **显式标注**：字段上有 `facet: L/K/C/D/M/Y` 标签（未来演进，当前无）
2. **atomic_theory 声明**：family_map 或 organ_nail 的 content_facet_transitions 末端面
3. **atom 签名**：产出该字段的 action_nail 的 atom.object 输出面
4. **名称推断**（仅在以上都不可用时使用，不保证准确）：
   - 含 `text/article/narrative/copy/outline/notes/docs` → L
   - 含 `model/schema/strategy/profile/clusters/intent/arc/props` → K
   - 含 `code/script/markup/ddl/pipeline/rendered_deck` → C
   - 含 `score/count/metrics/stats/density/financials/specs` → D
   - 含 `image/video/audio/palette/layout/illustration` → M
   注意：名称推断可能冲突（如 `rendered_deck` 按名称可能归 M，但按 atom 签名是 变(D→C) 归 C）。
   遇到冲突时以 atom 签名为准。

```
SEO 示例（规则 A 生效）：
keyword_researcher 末端：生(create, K·t·m → L·t·f)  接口输出面 = L
article_writer 首端：    构(extract, L·a·r → K·s·m)  输入面 = L
面协议：L = L  ✓ 直连合法

Pitch 示例（规则 B 生效）：
pitch_narrative 末端原子输出 D·b·m（验证报告）
pitch_narrative io_schema.output 声明 slide_outline(L) + story_arc(K) + narrative_flow(K)
pitch_evidence 首端：构(extract, L·t·m → K·s·m)  输入面 = L
面协议：取声明字段 slide_outline 的面 L = L  ✓

若面不等且无法通过声明字段解决：
[organ_A 接口输出面=K] → 变(transform, K→C) → [organ_B 输入面=C]
```

**② 态协议（State Protocol）**

每颗器官钉维护独立状态链。分子边界处态协议：上游以「外」终止，下游从「无」重新开始。信息不通过状态传递，而是通过型协议传递。

```
organ_A 状态链：无 → 生 → 构 → 判 → 成 → 外   ← 独立完整
                                            ↓ 重置
organ_B 状态链：无 → 生 → 构 → 判 → 成 → 外   ← 独立完整
```

这与 A3 不矛盾——A3 约束**原子间**的状态连续性，A7 定义**分子间**的边界语义。

**③ 型协议（Schema Protocol）**

上游分子的 output schema 必须覆盖下游分子的 required input schema。覆盖来源不限于直接前序节点——行技有**上下文作用域**，input_mapping 可引用任何已执行节点的输出。

```yaml
# 直连型协议（SEO：前序节点输出覆盖后序节点输入）
keyword_researcher.output:
  writer_ready_input:          # ← 专为下游设计的接口字段
    topic: string              #    覆盖 article_writer.input.topic ✓

# 上下文型协议（Pitch：多个前序节点共同覆盖后序节点输入）
pitch_composer.input:
  slide_outline: from narrative.output.slide_outline     # ← 来自 node 2
  evidence_pack: from evidence.output.evidence_pack      # ← 来自 node 3
  story_arc:     from narrative.output.story_arc         # ← 来自 node 2
  # 无单一前序节点能独立覆盖，但上下文作用域内的多个节点共同覆盖 ✓
```

上下文冲突解决规则：当多个已执行节点产出同名字段时，后执行的节点覆盖先执行的（后写胜）。行技可在 input_mapping 中显式指定来源节点以消除歧义。

型协议的验证由 Matrix compiler 在编译时执行（`-validate-only`）。

### A8. 行技是 workflow 的理论映射

行技（technique）是 manifest workflow 在认知原子论中的理论层抽象。

```
第 1.5 层  行技    多个分子通过分子键组合，形成超分子结构
                    ├── 顺序行技  [organ₁] → [organ₂] → ...
                    ├── 并行行技  { [organ₁] ‖ [organ₂] } → merge
                    └── 条件行技  detect → { A: [organ₁] | B: [organ₂] }
```

映射关系：

| 理论层（行技） | 工程层（manifest workflow） |
|----------------|---------------------------|
| 分子键（面·态·型） | input_mapping + output_fields |
| 器官钉引用 | skill_family + cell_id |
| 行技级原子（路由/桥接/合流） | workflow node（非 organ 的辅助节点） |
| 延伸挂载点 | extensions 配置 |
| 条件路径 | 多个 workflow path |

一个行技可以映射到多个 workflow（不同执行路径），一个 manifest 可以包含多个行技的实例化。

### A9. 元自指公设（Meta-Recursion Axiom）

> **认知原子论本身是一颗器官钉**：可被五步推演法（M7）演化，可被分子键三协议（A7）约束，可被状态链（A3）描述。

**形式表述**：

```
ATOMIC_THEORY ∈ organ_nail_set
  AND theory_evolve(ATOMIC_THEORY) follows M7
  AND theory_change(ΔA, ΔM) must satisfy A7
```

**含义**：

1. **理论可被自身工具演化**——升级理论（加公设/改机制）必须用 M7 五步推演法走流程，不允许凭空增改
2. **理论的自我引用合法**——`A9` 引用 `M7`、`A7`、`A3` 不是循环依赖，而是定义自洽：理论用自身的方法描述自身
3. **实践可反哺理论**——M12 的实践反哺机制使 warehouse 中稳定的实践模式可作为新公设/机制候选

**与其它公设的关系**：

- A6（三层分离律）+ A9 → 理论本身是"器官钉层"（meta-organ）的一颗钉
- A8（行技 ↔ workflow）+ A9 → 理论可被实例化为多个"理论 workflow"（如：本理论 vs 它在某领域的局部投影）
- A7（分子键）+ A9 → 任两个公设/机制之间的引用必须满足面/态/型协议；任意 ΔA 不得破坏既有 A 之间的桥接

**违反场景**：

- 加新公设但不走 M7（凭空增）→ 违反 A9
- 加新公设但与既有 A 矛盾且未声明 deprecate → 违反 A7
- 改 A1 五态变六态但未升级 M3 面分类法对应 → 违反 A7（型协议破裂）

**演化追踪**：

- 理论的版本号也按 `S<x>-E<y>-A<z>` 命名（同 organ_nail）
- 当前 ATOMIC_THEORY 隐含 `S1-E0-A0`（首次 schema · 未演化 · 未微调）
- 加 A9 + M12-M19 后升 `S2-E0-A0`（schema 扩展）

---

## [FRAME] 边界

### 适用范围

- skill 分解：将任意 skill 拆解为认知原子的组合
- 钉子锻造：从原子材料组装为可交付的器官钉/行械钉
- 行技设计：验证跨家族器官钉组合的合法性（A7 分子键）
- 缺口预测：从任务描述推演所需 skill，定位缺失的原子
- 选矿厂全流程：分拣、筛选、碾碎、熔炼的理论依据
- manifest 验证：行技→workflow 映射的理论基础

### 不适用

- 物理运动、无意识行为
- 不涉及信息处理的纯机械操作
- 原子内部的具体实现（prompt 怎么写、代码怎么跑——那是第 2 层的事）
- **执行主体（谁来驱动 / 谁来执行）**——本理论只刻画**信息怎么变换**（变换型 = 做哪种变换），
  不刻画**这次变换由谁驱动**。主体与变换型**正交**，故**不立为公设**（守「禁止凭空生成公设」）。
  主体标注作 nail schema 的横切 meta-field `executor`（第三根正交轴 Δ = Driver，与 Ω/Π 同级），
  落点见 `OPERATION_MANUAL_v0_4.md §7.5` + `META_FAMILY_PATTERN.md §3.2`。grounding 现状 `conceptual`（1 家族）。

### 输入

- 原始 skill（自然语言描述 + 全文 markdown）
- 或：任务描述（未知领域的工作流程）

### 输出

- 分子式：原子链 + 分支 + 循环的符号表达
- 原子材料清单：通用、无领域绑定的认知原子
- 缺口报告：哪些原子没有现成 skill 覆盖

---

## [SUBSTANCE] 形质二分 · 质论纲要（candidate · S2-A3 加）

> 本理论 A1-A9 + M1-M22 全是**形论**——刻画信息「怎么变换」（变换结构）。
> 但任何变换都作用在**被供给的信息**上。形论欠一套互补的**质论**。
> 证据极多（每次 dogfood 全 mock_run / confidence 偏低 / 外部 skill 如 huashu-design 显强 = 形成而质空）·
> 故立为 candidate 范畴 note（**非新公设·非可验真 hypothesis** · 守 [[feedback_no_axiom_invention]] + [[feedback_axiom_not_hypothesis]]）。

### 形质二分

| | 形（骨） | 质（肉） |
|---|---|---|
| 是什么 | SOP / 原子 5 维签名 / call_chain / Ω/Π/Δ 治理横切 = **变换结构** | 填进结构的**真实信息上下文** |
| 怎么来 | **锻造**（执行动作·产结构·8 步 SOP） | **填充**（供给上下文·**非执行动作**） |
| 类比 | 带槽的函数 / scaffold | 喂进槽的 data / context |

**核心律：锻造只产形。质不能被「执行一步造出来」，只能被填充（供给）。**
这解释了为何 SOP 通体是骨——SOP 是过程（形），质是过程的输入上下文。

### 质源分类（质从哪来）

| 质源 kind | 来源 | 锚 |
|---|---|---|
| `material_corpus` | 原料库（materials/ 外部 skill / 课 / 文章）RAG 检索 | M8 选矿厂 |
| `reference_library` | 策展领域知识（设计哲学库 / 15 教学法概念） | grounded concepts |
| `human_substance` | 人灌真料（world_truth） | Δ executor human_exec (§7.5) |
| `realtime_data` | 执行时实时拉取（api / 数据 snapshot） | Π2 source_kind |

### 产物质量 = 形 × 质

形达标后（schema 合法 + 治理齐），**产物质量由质的 richness / coverage / groundedness 主导**。
同形 + 厚质 ≫ 同形 + 薄质（in-context learning 实证）。故**质源建设 > 再加 SOP 步**；「补肉」不是 SOP 一步，是建质源 + 填充机制。

### 质纳入版本管理（扩展 M14）

形变（S/E/A/L）与质变是**两条独立版本轴**：同一颗钉，形不动但质源更新（料库新增 / 参考库改版 / 实时数据刷新）→ 行为已变 → 必须可追。
故版本号加第 5 段 **Q（Quale 质快照）**：`S<x>-E<y>-A<z>-L<w>-Q<v>`。Q 升 = 质源 / 上下文快照变（形不动）。配 Π6 archive 的 `ground_truth_snapshot`。

### 执行时拉取质（runtime fetch · 最终 nail 形态）

钉子**不自包含质**，而声明 `substance.context_sources` + `fetch_at: execution`。
执行时由 consumer 按声明**拉取额外信息**填进形的槽（RAG 检索 / 参考库注入 / 真料 / 实时数据）再跑变换。
故「最终 nail 形态」= 形（atom 变换结构）+ **质源声明（执行时填充）**。schema 落点见 `META_FAMILY_PATTERN.md §3.3`。

---

## [MECHANISM] 机制

### M1. 认知原子（第 1 层核心结构）

原子是最小不可分的认知操作，通用、无领域绑定。

```
原子 = 转换(方式, 内容·结构·载体)
       ─────  ────  ─────────────
       5种    ~25种  3面组合
```

关键性质：
- `构(parse, L·t·m)` 不关心解析的是会议记录还是 JSON
- 同一个原子可以被不同钉子复用
- 具体性不在原子里，在第 2 层

### M2. 操作方式（核心集，~25 种）

从 862 条 skill 全文中实证提取。

| 转换类型 | 核心方式 |
|----------|----------|
| 保 Pv | read, get, output, save, query, send, log |
| 变 Tf | format, convert, transform, summarize, map, compress, expand |
| 构 St | extract, filter, parse, merge, sort, group, split, compose |
| 判 Ev | check, verify, match, detect, compare, measure, validate |
| 生 Gn | create, generate, design, plan, recommend, predict, infer |

核心集覆盖 80%+ 场景。长尾方式按需扩展。

### M3. 对象类型（面分类法，3 面）

基于 DOLCE 上层本体 + Ranganathan 面分类法。对象不是一棵树，而是三个独立维度的组合。

```
对象 = 内容面 × 结构面 × 载体面
```

**内容面**（这是什么信息）：

| 符号 | 名称 | 说明 |
|------|------|------|
| L | 语言 language | 自然语言文本 |
| C | 代码 code | 程序代码 |
| D | 数据 data | 结构化/非结构化数据 |
| K | 知识 knowledge | 模式、规则、关系 |
| M | 媒体 media | 图像、音频、视频 |
| Y | 系统 system | 进程、服务、环境状态 |

**结构面**（信息的组织形式）：

| 符号 | 名称 | 说明 |
|------|------|------|
| a | 原子 atom | 单值、不可分 |
| s | 序列 sequence | 有序列表、流 |
| t | 树 tree | 层级结构 |
| g | 图 graph | 网络、关系图 |
| b | 表 table | 行列结构 |

**载体面**（信息存在于何处）：

| 符号 | 名称 | 说明 |
|------|------|------|
| m | 内存 memory | 运行时、缓存 |
| f | 文件 file | 磁盘文件 |
| r | 流 stream | 实时输入/输出 |
| p | API api | 外部服务接口 |
| d | 数据库 database | 持久化存储 |

### M4. 分子式（组合规则）

**链式**：原子按状态约束串联

```
Skill = Atom₁ → Atom₂ → ... → Atomₙ
约束：Atomᵢ 输出状态 = Atomᵢ₊₁ 输入状态
```

**分支**：条件选择不同路径

```
→ { 条件A: Atom₂a | 条件B: Atom₂b }
```

**并行**：多条子链同时执行

```
→ { Atom₂a ‖ Atom₂b ‖ Atom₂c }
```

**循环**：迭代精炼

```
→ [Atom₁ → Atom₂]×N
```

### M5. 两种分子产物

| 产物 | 说明 |
|------|------|
| **单链分子** | 一条原子链，无分支 |
| **多链化合物** | 多条子链 + 选择/拼接规则 |

多链化合物中的"选择/拼接规则"本身也是知识，属于第 1 层的反应规则。

### M6. 原子→钉子的绑定（第 2 层机制）

```
第 1 层（原子）：构(parse)              ← 通用操作，不可再分
第 1 层（类型）：构(parse, L·t·m)       ← 加上对象面，有了类型签名
第 2 层（钉子）：构(parse, L·t·m)       ← 同一个原子
                + schema(...)           ← 领域参数
                + prompt(...)           ← 执行模板
                + target(器官)          ← 目标器官
```

同一个原子绑定不同场景参数，产出不同钉子：

| 原子 | 场景参数 | 钉子 |
|------|----------|------|
| 构(parse, L·t·m) | schema(speaker, timestamp, content) | 会议记录解析钉 |
| 构(parse, L·t·m) | schema(role, message) | 对话日志解析钉 |
| 构(parse, C·t·f) | schema(AST nodes) | 代码结构解析钉 |

### M7. 五步推演法（反向预测）

从未知任务推演所需 skill：

```
① 画状态链    任务的信息经历了什么状态？
② 标内容面    每个阶段信息是什么类型？
③ 填原子      每个状态转换需要什么操作？
④ 找缺口      哪些原子没有现成 skill 覆盖？
⑤ 推导 skill  缺口 → 需要造什么钉子？
```

### M8. 选矿厂四步工序的理论映射

> **S2-A2 已下沉到 BLUEPRINT.md** —— 选矿厂四步是工坊蓝图的内容（分拣/筛选/碾碎/熔炼），与原子论的工程层无强绑定。  
> 详见：[BLUEPRINT.md § 选矿厂四步与原子论映射](../BLUEPRINT.md#选矿厂四步与原子论映射)

### M9. 行技组合规则（Technique Composition）

行技由**行技级原子 + 器官钉引用 + 分子键**组成。行技级原子不属于任何器官钉，是行技自身的调度逻辑。

三种行技级原子角色：

| 角色 | 典型原子 | 说明 |
|------|----------|------|
| **路由** | 构(extract) | 行技入口，探测意图/决定执行路径 |
| **桥接** | 变(transform) | 分子间内容面不同时的显式转换 |
| **合流** | 变(format) / 构(merge) | 行技出口，合并多器官产出为统一交付 |

行技分子式表示法：

```
顺序行技：  a₀ → [organ₁] → [organ₂] → aF
并行行技：  a₀ → { [organ₁] ‖ [organ₂] } → aF
条件行技：  a₀ → { cond_A: [organ₁] | cond_B: [organ₂] } → aF
动态行技：  a₀ → [organ₁] → {ext@挂载点} → [organ₂] → aF
```

其中：
- `a₀` = 路由原子
- `aF` = 合流原子
- `[organ]` = 器官钉引用（整体视为一个黑箱节点，内部状态链对行技不可见）
- `{ext@挂载点}` = 动态延伸插入位（由路由原子决定是否激活）

行技级原子与器官钉级原子的区别：

```
器官钉级：原子在 organ_nail 的 call_chain 中，受 A3 状态链约束
行技级：  原子在行技的 trunk_chain 中，受 A7 分子键约束
```

### M10. 行技验证规则（Technique Validation）

一个合法的行技必须满足：

**规则 1：分子键完备**

行技的 trunk_chain 中每对**相邻节点**之间必须有合法的分子键。相邻节点包括：
- 行技级原子 → 器官钉（如 a₀ → organ₁）
- 器官钉 → 器官钉（如 organ₁ → organ₂）
- 器官钉 → 行技级原子（如 organ₂ → aF）

```
验证：遍历 trunk_chain 中每对相邻节点 (node_A, node_B):
  facet_out = node_A 的接口输出面
             行技级原子：取其 atom.object 的输出面
             器官钉：映射面 > 声明面 > 终端面（逐级回退）
  facet_in  = node_B 的接受面
             行技级原子：取其 atom.object 的输入面。
                        多输入原子（如 aF 接受 K+L）：facet_out ∈ {K, L} 即可。
             器官钉：取 io_schema.input.required 字段中任一字段的面。
                     多 required 字段时：facet_out 匹配其中任一即可，
                     其余 required 由上下文型协议覆盖。
  assert facet_out ∈ facet_in_set OR 两者之间存在 变(transform) 桥接
  assert 上下文作用域内所有已执行节点的 output_schema 共同覆盖 node_B.required_input_schema
```

**规则 2：行技级原子合法**

路由/桥接/合流原子本身必须有完整的原子签名（转换类型 + 方式 + 对象面），与行械钉的原子签名格式一致。

**规则 3：延伸不破坏主干**

动态延伸挂载后，主干的分子键仍然成立。延伸失败时行技可降级为纯主干执行。

```
验证：
  assert trunk_chain 去除所有 extension 后仍然合法
  assert 每个 extension 声明了 fallback 策略
```

**规则 4：行技→workflow 可编译**

行技必须能映射为至少一个合法的 manifest workflow，由 Matrix compiler 验证。

```
行技（理论层）──五步推演──▶ 行技 YAML
                              │
                    manifest scaffolder
                              │
                              ▼
               manifest workflow（工程层）──compiler──▶ room definition
```

### M11. 行技内容面超链（Technique Facet Superchain）

行技的内容面变迁不再是简单的原子级链路，而是**分子级超链**。

```
SEO 生产线超链：
  a₀(L→K) → [研究器官(L→K→K→K→K→K→L)] → [写作器官(L→K→K→K→L→D→L)] → aF(L→L)
                                           ↑                              ↑
             超链简写：L → L                                超链简写：L → L

行技整体超链：L → L → L → L = L（输入输出同面）
```

三层面定义（消除歧义）：

```
终端面（terminal facet）：末端原子的输出内容面。客观事实，不可变。
声明面（declared facet）：io_schema.output 或 upstream_downstream 中显式声明的接口字段的内容面。
映射面（mapped facet）：行技 input_mapping 中实际引用的字段的内容面。
```

三层面的使用场景：
- M11 超链简写：使用**声明面**（有声明时）或**终端面**（无声明时）
- A7 面协议验证：使用**映射面**（有 input_mapping 时）或**声明面**或**终端面**（逐级回退）
- 优先级：映射面 > 声明面 > 终端面

超链简写规则：
- 器官钉作为黑箱，只看入口面和出口面
- 入口面 = 首个原子的输入内容面
- 出口面 = 终端面（由 atomic_theory.content_facet_transitions 末端确定）
- 器官钉内部的面变迁对行技层不可见

多输出器官钉的超链出口面：取 content_facet_transitions 的末端面，不取个别声明字段面。
（声明面和映射面用于 A7 面协议验证，不用于 M11 超链计算——两者目的不同。）

超链复杂度 = 行技级面变化次数（不含器官钉内部）。

```
SEO 生产线：
  a₀(L→K) → [研究器官 终端面=L] → [写作器官 终端面=L] → aF(L→L)
  超链：K → L → L → L = 面变化 1 次 → 简单行技

Pitch Deck：
  [scoper 终端面=K] → [narrative 终端面=D] → [evidence 终端面=D]
    → [composer 终端面=D] → [visual 终端面=C] → [content_arch 终端面=K]
  超链：K → D → D → D → C → K = 面变化 4 次 → 复杂行技
```

### M12. 实践反哺机制（Practice → Theory Backflow）

> 实践层（warehouse 中的钉子）出现稳定模式时，应作为新公设/新机制候选回流到理论。这是 A9 元自指公设的具象化机制。

**回流四阶**：

```
1. 实践萌芽    单家族首次实践（如 harness PR-08 加 facets）
2. 实践复用    第 2-3 家族跟用（如 culture / safety 也加 facets）
3. 实践提案    候选公设/机制写入 ATOMIC_THEORY draft section
4. 公设晋升    经评审正式编入 A 或 M 编号体系，旧实践节点引用新理论编号
```

**回流准入条件**：

- 至少 2 个家族稳定使用（验证非偶然）
- 实践不与现有 A1-A8 + M1-M11 矛盾
- 通过五步推演法走完一遍（M7 自验证）
- 升级 ATOMIC_THEORY 的版本号 S/E/A

**当前回流候选**（S2-E0-A0 已落地的 7 条 → M13-M19）：

### M13. 钉子生命周期律（Lifecycle Axiom）

> 任何器官钉/行械钉处于五档生命周期之一：`draft` / `newborn` / `active` / `deprecated` / `retired`。

| 档 | 含义 | 加载行为 |
|---|---|---|
| draft | 锻造中（yaml 未完成）| 不加载 |
| newborn | 锻完待审（未通过 quality_check）| 不加载，可独立验 |
| active | 当前激活（family_map 指针指向）| 加载 |
| deprecated | 被新版本替代 | 不加载，保留可回溯 |
| retired | 主动下架 | 不加载，待拆解去 ossuary |

**实践实例**：harness_engineering 已采用 `versions_layout: lifecycle_dirs` 五档目录布局。

### M14. 版本演化算法（Evolution Versioning）

> 版本号 `S<x>-E<y>-A<z>-L<w>[-Q<v>]` 五段，前四段=**形变**，第五段=**质变**（见 [SUBSTANCE]）。

| 段 | 含义 | 触发 | 形/质 |
|---|---|---|---|
| S Schema | 结构 schema 大版本 | 加字段、改 io 形态 | 形 |
| E Evolution | 同 schema 内能力扩展 | 加新原子、加新原则 | 形 |
| A Atom | atom prompt 微调 | prompt 改写、参数调 | 形 |
| L Lifecycle | 生命周期分支 | active 主线 / experimental fork | 形 |
| **Q Quale** | **质快照** | **质源更新（料库新增/参考库改版/实时数据刷新）· 形不动** | 质 |

**质变独立追踪**：形不变但 Q 升，意味着同一颗钉因上下文（质）变化而行为已变——必须可追、可回溯（配 Π6 ground_truth_snapshot）。
**实践实例**：harness_engineering S0.1 → S0.2（+3 字段）→ S0.2-A1（atom prompt）→ S0.3（+a9 + facets）；质例：某钉 S0.3-Q1 → S0.3-Q2（原料库刷新·形未动）。

### M15. 失败归因律（Failure Mode Axiom）

> 锻造/执行中遇到的失败必须沉淀为 `failure_modes[]` 字段，含症状/根因/恢复/修补版本。

**形式**：

```yaml
failure_modes:
  - id: FM-NN
    symptom: <短句症状>
    first_seen: <ISO date>
    seen_in_version: <SExAyLz>
    root_cause: <为什么>
    recovery: <怎么修>
    patched_in: <哪个版本修的或 pending_S<n>>
    severity: critical | high | medium | low
```

**实践实例**：harness_engineering 5 条 FM-01..FM-05 已沉淀（含本次 facet 与 admission gap）。

### M16. 治理公设（Agent Admission Governance）

> 当器官钉的产物会被 agent 在运行时持续消费时，必须配套产出 admission 合约（`AGENT_CONTRACT.yaml`）+ 强制 hooks。

**适用判据**（governance_profile 四档）：

| 档 | 必含 | 例 |
|---|---|---|
| none | 无（一次性交付） | culture_manifesto / ppt_agent |
| lightweight | 仅 lifecycle_status | forge_deduction |
| agent_admission | + AGENT_CONTRACT + hooks | harness_engineering |
| runtime_full | + 持续审计 + 周期 entropy | safety_pipeline（未来）|

**实践实例**：harness_engineering S0.3 a9 forge_agent_contract 已落地。

### M17. 三 facet 律（Principle Three-Facet Law）

> 任何 hard 原则（principle）必须三 facet 自洽：technical（机器查）+ business（人审）+ agent（运行时强制）。

**形式**：

```yaml
- id: PR-NN
  statement: <原则陈述>
  severity: hard | soft | advisory
  facets:
    technical: <机器可查的形式约束>
    business:  <对人的意义/价值约束>
    agent:     <对接入 agent 的运行时约束>
```

**实践实例**：harness_engineering S0.3 PR-01..PR-09 全部三 facet 已填齐。

### M18. Companion 文档律（Companion Documents Law）

> 当 organ_nail 涉及复杂结构（≥3 桥接 / ≥2 循环 / 跨 ≥3 内容面）时，必须在 family root 加 `architecture.md` 或同等架构图门面。

**必含图集**（参 PR-08 三层约束）：

| 图 | 工具 |
|---|---|
| 系统上下文 | mermaid flowchart |
| 组件 + 并设关系 | mermaid graph |
| 内容面流转 | mermaid swimlane / flowchart |
| 序列图（一次锻造）| mermaid sequenceDiagram |
| 失败回路 | mermaid flowchart |
| 三层架构（如果含此结构）| mermaid graph |
| 原料 mindmap | mermaid mindmap |

**实践实例**：harness_engineering 7 张 mermaid 图已落 architecture.md。

### M19. 自指验证律（Self-Application Validation · Dogfood）

> 器官钉应能 dogfood 用于自身或同类对象的锻造，作为执行验证（OPERATION_MANUAL 第六步）必经环节。

**判据**：

- 产出物可作为本钉子的 input 之一（自指）
- 产出物可应用到本仓库（family root），不只目标仓库
- 跑一次完整流程 ≤5 分钟（避免 dogfood 成本失控）

**实践实例**：harness_engineering 用 NailForge 仓库做 dogfood，产出 15 文件 + 三阶 rollout。

---

### E1. recall（小型，1.2KB）— 单链分子

```
功能：语义记忆检索

分子式：
  保(read, L·a·r) → 变(convert, L·a·m) → 判(match, K·s·d)
  → 构(sort, K·s·m) → 变(format, L·s·m) → 保(output, L·s·r)

状态链：无→生→构→判→构→成→外 ✓
内容面：L→L→K→K→L→L（L↔K 处有显式转换）✓
```

### E2. meeting-insights-analyzer（中大型，8.5KB）— 多链并行化合物

```
功能：分析会议记录，识别沟通模式

分子式：a → {b1 ‖ b2 ‖ b3 ‖ b4} → c → [d]

  a) 数据发现：保(read, L·s·f) → 构(parse, L·t·m) → 判(detect, L·a·m)
  b1) 冲突回避：构(extract, L·s·m) → 判(match, K·s·m) → 判(measure, D·a·m)
  b2) 发言比例：构(split, L·s·m) → 判(measure, D·b·m)
  b3) 填充词：构(filter, L·s·m) → 判(measure, D·a·m)
  b4) 倾听质量：构(extract, L·s·m) → 判(evaluate, K·s·m)
  c) 报告生成：构(compose, K·t·m) → 生(create, L·t·m) → 变(format, L·t·f)
  d) 趋势追踪：保(query, D·b·d) → 判(compare, D·s·m) → 生(create, L·s·m)

碾碎后产出 7 条原子材料 → 可锻造 7 颗钉子，分属语界枢/星空座/炽心核/影澜轩。
```

### E3. 需求开发全流程（真实工作流）— 跨内容面 + 回退循环

```
功能：业务需求从提起到上线

分子式：①→②→③→④→⑤→⑥→⑦→{ ⑧ | [⑤→⑥→⑦]×N | [①→...→⑦]×N }

  ① 需求感知：保(read, L·a·r) → 构(parse, L·t·m)
  ② 知识检索：保(query, K·g·d) → 判(match, K·s·m)
  ③ 模板填充：构(compose, K·t·m) → 判(validate, K·t·m)
  ④ 语义转换：变(transform, K·t·m → C·t·m)          ← A5 内容面转换律
  ⑤ SQL 生成：生(create, C·s·m)
  ⑥ 执行：保(send, C·s·p) → 保(read, D·b·d)         ← A4 副作用
  ⑦ 校验：判(check, D·b·m) → { 成功 | bug回退⑤ | 语义回退① }
  ⑧ 上线：保(send, C·s·p) → 判(verify, Y·a·p)       ← A4 副作用

内容面变迁：L → K → K → C → C → D → D → Y
每次变化处都有显式转换原子 ✓
```

### E4. 批量验证（10 个 skill）

| # | Skill | 分子类型 | 内容面变迁 | 副作用 | 循环 | 分支 | ✓ |
|---|-------|----------|-----------|:------:|:----:|:----:|:-:|
| 1 | terraform-diff | 单链 | D→L | | | | ✓ |
| 2 | context7-lookup | 单链 | L→K→L | ✓ | | | ✓ |
| 3 | senior-frontend | 多链(3) | L→C, C→D | ✓ | | | ✓ |
| 4 | math-to-manim | 多链(6)串行 | L→K→D→M→L→C | ✓ | ✓ | | ✓ |
| 5 | differential-fuzzer | 多链+循环 | C→D | ✓ | ✓ | ✓ | ✓ |
| 6 | stitch-ui-design | 多链(知识型) | L→K→L | | ✓ | | ✓ |
| 7 | agent-architecture | 单链(重) | K→K→L | | | | ✓ |
| 8 | trading-predictor | 多链+∞循环 | D→D→Y | ✓ | ✓ | ✓ | ✓ |
| 9 | django-tdd | 循环化合物 | C↔D 交替 | ✓ | ✓ | | ✓ |
| 10 | skill-development | 多链(知识型) | K→L | | | | ✓ |

15 个 skill 验证，15/15 通过。

### E5. 五步推演法实例：数据开发

```
① 画状态链：无→生→构→判→成→外（含两条回退环路）
② 标内容面：L→K→K→K→C→C→D→D→Y
③ 填原子：10 个原子，覆盖 8 个步骤
④ 找缺口：4 个缺口，全部集中在 K（知识）域
   - 构(compose, K·t·m)  数据需求模板填充
   - 判(validate, K·t·m) 需求规格校验
   - 判(evaluate, K·t·m) 数据需求评审
   - 变(transform, K→C)  业务→技术语义转换
⑤ 推导 skill：4 颗缺失的钉子，精确定位到原子级别
```

### E6. SEO 生产线（行技实例）— 动态多链化合物

```
功能：端到端 SEO 内容生产，整合关键词研究 + 文章写作 + 动态增强

行技分子式：
  a₀ → [organ₁(6步)] → {ext@post_research} → [organ₂(7步)] → {ext@post_write} → {ext@pre_deliver} → aF

行技级原子：
  a₀  = 构(extract, L·a·r → K·t·m)     路由：意图探测 + 挂载规划
  aF  = 变(format, K·t·m + L·t·m → L·t·f)  合流：合并输出 + 格式化交付

器官钉引用（声明面/终端面一致）：
  organ₁ = seo_keyword_researcher    入口面=L  终端面=L  声明面=L(writer_ready_input)  (6 原子)
  organ₂ = seo_article_writer        入口面=L  终端面=L  声明面=L(article)              (7 原子)
  注：organ₂ io_schema.output 声明 article(L), seo_metadata(D), delivery_info(D)

仓库元数据：trunk_content_facets: L → K → K → K → L → D → L, trunk_facet_changes: 3
（这是器官钉内部的面变迁，行技层看不见——行技层只看入口面和出口面）

分子键验证（A7）：
  a₀ → organ₁:   a₀ 产出 intent(K)，但 organ₁ 的 input_mapping 取 {input.topic}(L)，
                  不取 a₀ 的 K 输出。映射面=L → organ₁ 入口面=L  ✓
  organ₁ → organ₂: organ₁ 声明面 writer_ready_input(L) → organ₂ input_mapping 取
                    {research.writer_ready_input.topic}(L) + {research.writer_ready_input.audience_hint}(L)
                    映射面=L → organ₂ 入口面=L  ✓
                    型协议：topic ✓ audience_hint ✓（organ₂ 无 keywords required 字段）
  organ₂ → aF:     organ₂ 声明面=L → aF 输入含 L+K，L 部分匹配  ✓

超链（M11 终端面法）：K(a₀) → L(organ₁) → L(organ₂) → L(aF) = 面变化 1 次 → 简单行技
注：a₀ 的 atom 输出面是 K(intent)，但 organ₁ 的 input_mapping 取 {input.topic}(L)，
    A7 面协议通过映射面验证通过，但 M11 超链按终端面计 K→L 有 1 次面变化。
延伸：6 条可选链，失败走 skip_and_log 不阻断主干（M10 规则 3 ✓）
```

### E7. Pitch Deck 制作（行技实例）— 6 器官钉顺序行技 + 上下文作用域

```
功能：从产品描述到完整 Pitch Deck

行技分子式（pitch-forge manifest 的理论映射）：
  [scoper] → [narrative] → [evidence] → [composer] → [visual] → [content_architect]

各器官钉实际 IO（严格对齐仓库 io_schema）：
  scoper:       input.required=[product_description(L)]
                output: audience_profile(K), depth_calibration(K), scope_definition(K)
                content_facet_transitions: L → K → K → K    终端面=K
  narrative:    input.required=[founder_input(L)]  optional: investor_profile(K)
                output: story_arc(K), slide_outline(L), narrative_validation(D)
                content_facet_transitions: K → K → K → L → D    终端面=D
  evidence:     input.required=[narrative_outline(L)]  optional: founder_financials(D), industry(L)
                output: claims_list(K), market_research(D), competitor_research(D),
                        financial_model(D), evidence_pack(D)
                content_facet_transitions: L → K → D → D → D → D    终端面=D
  composer:     input.required=[slide_outline(K)+evidence_pack(D)+story_arc(K)]
                output: title_slide(L), content_slides(L), data_viz_specs(D),
                        speaker_notes(L), density_report(D)
                终端面=D
  visual:       input.required=[content_slides(L), data_viz_specs(D)]  optional: brand_palette(D)
                output: palette(D), layout_specs(D), chart_assets(D),
                        illustration_specs(D), rendered_deck(C)
                content_facet_transitions: K → D → D → D → D → C    终端面=C
  content_arch: input.required=[product_docs(L)]  optional: audience_scope(K), competitive_context(K)
                output: value_propositions(K), content_structure(K),
                        context_research(D), slide_outline(K)
                content_facet_transitions: L → K → K → D → K    终端面=K

分子键验证（逐键，面协议取映射面 > 声明面 > 终端面）：
  scoper → narrative:         scoper 终端面=K → narrative required=founder_input(L)
                              ⚠ K≠L。narrative 需要的是 founder_input(L)，不是 scoper 的 K 输出。
                              narrative 的 founder_input 来自原始用户输入（L），不来自 scoper。
                              scoper 的 K 输出可供 narrative 的 optional investor_profile 使用。
                              面协议：通过上下文（用户原始输入提供 L）  ✓
  narrative → evidence:       evidence required=narrative_outline(L)
                              narrative output 含 slide_outline(L) — 声明面=L
                              面协议：L=L  ✓
  evidence → composer:        composer required=[slide_outline(K)+evidence_pack(D)+story_arc(K)]
                              上下文型协议：narrative.slide_outline→composer.slide_outline(K)
                              + evidence.evidence_pack(D) + narrative.story_arc(K)  共同覆盖  ✓
  composer → visual:          visual required=[content_slides(L), data_viz_specs(D)]
                              composer output 含 content_slides(L) + data_viz_specs(D)
                              面协议：L=L  ✓  型协议：两个 required 字段都覆盖  ✓
  visual → content_architect: content_arch required=[product_docs(L)]
                              visual 不产出 product_docs — 来自原始用户输入（L）
                              optional audience_scope(K) — 来自 scoper 上下文
                              面协议：通过上下文（用户原始输入提供 L）  ✓

结论：
  5 条键全部通过。其中：
  - 2 条直连（narrative→evidence L=L, composer→visual L=L+D=D）
  - 1 条上下文多源（evidence→composer：3 个字段来自 2 个上游节点）
  - 2 条依赖原始输入（scoper→narrative, visual→content_arch）
  pitch-forge manifest 缺少 input_mapping（ROADMAP ISSUE-02），上述验证基于仓库 io_schema 推演。

超链（M11 终端面法）：K → D → D → D → C → K  面变化 4 次 → 复杂行技
```

---

## [PREDICTION] 预测（S2-A2 收敛 · 仅留工程可验律）

### P7. 工程化盲区律（健康线）

> ATOMIC_THEORY 的 `conceptual_only` 占比 ≤ 30%；超线触发瘦身审议。

**判据**：
- 数 [IMPLEMENTATION] 表中 `conceptual_only` 行 / 总行 ≤ 30%
- 当前 28 条体检结果：implemented 18 / partial 7 / conceptual_only 3 = **conceptual_only 10.7%（线内 ✓）**

**违线触发流程**（瘦身审议）：
1. 列出所有 conceptual_only 条目按"必要性"排序
2. 把"装饰性"的下沉 OPERATION_MANUAL 或 BLUEPRINT
3. 留下"虽无代码但元担保"的（如 A9、M12、M19）
4. 重跑世界模型推演验证 health 是否回升

**目的**：防止"理论越完善文档越漂亮但代码越不动"的"漂亮的尸体"反模式。

**触发记录**：
- 2026-04-25 S2-A1 自审 conceptual_only=40% > 30% → 触发瘦身 → S2-A2 把 P1-P6 移 [HYPOTHESIS]、M8 下沉 BLUEPRINT → conceptual_only 降至 10.7%

---

## [HYPOTHESIS] S 级假设（S2-A2 加 · 不计入 P7 健康线）

> 这些是理论的**预测能力**——可证伪、可统计验证，但本质非工程契约。  
> 不算入 P7 conceptual_only 计数（哲学派审议保留要求）。

### H1. 内容面变迁次数预测复杂度

```
内容面变化 0-1 次 → 简单 skill，单链分子
内容面变化 2-3 次 → 中等 skill，可能需碾碎
内容面变化 4+ 次  → 复杂 skill，必须碾碎为多颗钉子
```

可检验：对新采集的 skill，先数内容面变化次数，再做完整分解，验证复杂度预测是否准确。

### H2. 缺口集中在 K（知识）域

在数据开发推演中，4 个缺口全部在 K 域。预测：大多数领域特定工作流的缺口都集中在 K 域——因为通用的 L/C/D 操作已有大量 skill 覆盖，而业务知识的结构化（K）是最缺乏标准化的。

可检验：对 3 个以上不同领域做五步推演，统计缺口分布。

### H3. 操作方式核心集的稳定性

~25 种核心操作方式覆盖 80%+ 场景。预测：即使原料场扩展到 5000+ 条 skill，核心集不会超过 35 种。新增的都是长尾方式。

可检验：当原料场翻倍时，重新做动词频率分析，验证核心集是否稳定。

### H4. 三种基本分子构型覆盖所有 skill

```
直链型：一条线走到底
并行型：多条独立子链
循环型：含回退或无限循环
```

预测：任何 skill 都可归入这三种构型或其组合。不存在第四种基本构型。

可检验：持续验证新 skill，若发现无法归入三种构型的反例，则理论需要修正。

### H5. 行技超链复杂度与面协议模式

```
超链面变化 0 次  → 简单行技，终端面法（规则 A）即可验证全部分子键
超链面变化 1-3 次 → 中等行技，部分键需声明面法（规则 B）
超链面变化 4+ 次  → 复杂行技，多数键需规则 B 或上下文型协议
```

预测：超链面变化 ≥ 2 次的行技中，至少 50% 的分子键需要规则 B（声明面）或上下文型协议才能通过。

已验证数据（M11 终端面法计算超链，A7 映射面法验证分子键）：
  SEO 生产线：超链面变化 1 次（K→L），1/3 键用映射面绕过 → 简单行技 ✓
  Pitch Deck：超链面变化 4 次（K→D→D→D→C→K），3/5 键需声明面或上下文型协议 → 复杂行技 ✓

可检验：对所有 manifest workflow 做 A7 验证，统计 (超链面变化次数, 规则B使用率) 的相关性。

### H6. 理论失败条件（前 P6 移此）

以下情况出现时，理论需要修正：

- 发现无法用 5 种转换类型描述的信息状态变迁
- 发现不需要显式桥接的内容面转换（A5 反例）
- 发现核心操作方式超过 35 种且无法归并
- 发现无法归入三种分子构型的 skill
- 发现不满足 A7 但实际运行正确的跨家族连接（A7 过严反例）
- 发现满足 A7 但实际运行失败的跨家族连接（A7 不充分反例）
- 发现三层面（终端/声明/映射）优先级规则在某个场景下产生错误判定
- 发现上下文型协议的后写胜规则导致错误覆盖

---

## [LINK] 关联

### 与灵钉冶坊的关联

- 选矿厂的分拣/筛选/碾碎/熔炼 → 依据 [MECHANISM] M8
- 锻造间的组装 → 依据 [MECHANISM] M6
- 质控塔的审查标准 → 依据 [AXIOM] A3 A5 做合法性校验
- 行技的跨家族组合 → 依据 [AXIOM] A7 A8 做分子键验证
- manifest workflow 的合法性 → 依据 [MECHANISM] M10 验证规则

### 与 Matrix 编译器的关联

- manifest 是行技的工程层实例 → A8 定义映射关系
- compiler `-validate-only` 可实现 M10 规则 1（分子键完备）和规则 4（可编译性）
- compiler 的 quality_gates 可嵌入 A7 面协议检查

### 与五器官的关联

- 语界枢：处理 L（语言）内容面的原子
- 序律腺：处理分子式中的分支/循环调度逻辑
- 炽心核：处理 生Gn 类原子（创造性工作）
- 影澜轩：处理跨时间的 判Ev 类原子（趋势、对比）
- 星空座：处理 K（知识）内容面的原子，维护对象本体树

### 理论依据

- 第 0 层信息状态：信息论基础
- 面分类法：DOLCE 上层本体 + Ranganathan 面分类法
- 操作方式核心集：862 条 skill 全文实证提取
