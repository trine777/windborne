# v3 转换器 nail vs NailForge ppt_agent_v5_substance · 深度差异比对

> 触发：站主手动实测反馈（原话）「但效果相对forgenail的ppt_v5效果不ok，体现在文案 以及 图示上，帮忙比对差异」。
> 比对对象：
> - **v3**：`manual_run/windborne_ppt_nail_v3_transformer.md`（forge `84ffa497`，转换器范式，引用 4 条演示领域质源 + 1 条 generic 审计模式）
> - **v5**：NailForge `warehouse/content_workshop/ppt_agent_v5_substance/organ.yaml`（S0.1-E0-A0-L1-Q3）+ 其 required 质源 `ppt_bakeoff/design_philosophy_lib.md`（旁邻 `fengyin_design_lib.md`）
> IP 边界：v5 侧内容一律**名称/结构/要点级引用**，零正文拷贝。v3 侧与 windborne 自有质源可全文引证。
> 性质：纯分析，不重锻、不改代码。

---

## 0. 结论先行

差距不在流水线执行（v3 锻造链 done+accepted、溯源齐全），而在**供给侧与契约侧**：

1. **v5 的质源给的是"怎么写得好/做得好看"的正面范式与流派参数**（选 1 设计哲学方向→具体排版/配色/字体锚点；语言风格正例；写死的反 slop 负面清单）；**v3 的 4 条矿给的是"怎么不出错"的纪律禁则**（断言标题/数字溯源/禁 5 个空话词/版面保底值）。禁则封住下限，封不出上限——站主感知的"文案不如"主要源于此。
2. **图示维度 v3 出现契约级自我阉割**：fire 转换器契约"领域断言零虚构"被 v3 泛化到表现形式，nail 不适用边界明文排除"不在素材中出现的图像、图表或数据可视化"——v5 的分镜步骤反向强制每页一个视觉主体。一禁一逼，图示差距直接拉开。
3. **v5 的形质二分（substance 执行时拉质源全文）避免了 v3 的蒸馏有损**：v3 把矿在锻造时压缩固化进 nail 文本，执行 agent 看到的是二手摘要。

---

## 1. 文案维度差异表（v5 有 vs v3 缺/浅）

| # | v5 侧供给（要点级） | v3 现状（可全文核对） | 差距定性 | 根因 |
|---|---|---|---|---|
| W1 | **流派语感锚点**：design_philosophy_lib 收录 5 流派×约 20 个设计哲学方向（信息建筑/运动诗学/极简/实验先锋/东方哲学五派，逐条挂具体工作室/名师风格名与排版语感特征）；organ a6 强制"按主题调性选 1 个方向"再展开 | 无任何风格方向概念。`tone` 仅 4 值枚举（formal/professional/technical/narrative），无任何展开为语感的规则 | **缺整层** | **A**（商用检索面缺矿；该矿已以 internal_only 在库，manifest #4） |
| W2 | **品牌调性 DNA**：fengyin_design_lib 以六句美学内核句给出可直接迁移的调性锚（克制/静默/笃定一类语感基因），并给一句话总纲 | 无调性锚点 | **缺** | **A**（internal_only 在库，manifest #5） |
| W3 | **正面语感范式**：fengyin 语言风格节明确"写成什么样"——口吻正例（平实、像同事娓娓道来）、标题风格谱系取舍（温和说明式何时优于宣言/断言式，并给对照示例）、句式节奏（少排比/绝对化/感叹）、人称习惯（"我们这样想/你可以"） | 反空话判则 `cbbac85f` 全部 7 条是**禁则+纪律**：禁标签式标题、禁 5 个空话词、数字溯源、矛盾显面、收益限定、备注口语化、标题略读测试。**没有一条正面写法范式**——站主猜测证实：只有禁则没有语感范式 | **浅**——执行 agent 知道"不写什么"，不知道"写成什么样" | **A 为主**（缺语感正面矿）+ **B**（fire 的 nail 输出契约六段里没有 Style & Voice 段位，即使有矿也没有蒸馏指令位） |
| W4 | **反 slop 清单深度**：a7 是专职质检门 atom，对写死的负面清单逐条扫；清单点名到具体视觉/排版痕迹（如紫渐变、emoji 图标、以 Inter 作 display 字一类 AI 惯用痕迹），并给正面替代（现代色彩空间、精选 serif display、精准网格分栏、战略性留白） | 空话清单只有 5 个**英文**词（synergy/leverage/empower/holistic/cutting-edge）——封闭短表、可平移绕过、中文空话零覆盖；a7 检查项偏结构纪律（标题断言/条目数/溯源），无审美扫描 | **浅** | **A**（清单矿浅）+ **B**（earth 审计无审美/反 slop 维度） |
| W5 | 标题=论点（a5 一句话："标题=论点·不堆砌"） | v3 同样强制断言标题且更细（含验收判据 #3、#8 略读测试） | **基本对齐**，不计缺 | — |

**v3 反向优势（公平记录）**：数字溯源、矛盾诚实显面、收益范围限定、略读测试、讲者备注判则、10 条可程序化验收——v5 organ 没有这类内容事实纪律条款（其质检门偏审美）。理想态 = v5 的语感/工艺供给 ∪ v3 的事实纪律，两者不冲突。

## 2. 图示维度差异表（v5 有 vs v3 缺/浅）

| # | v5 侧供给（要点级） | v3 现状 | 差距定性 | 根因 |
|---|---|---|---|---|
| V1 | **分镜 atom**：a4 storyboard 独立步骤，每页"一个主张+一个视觉主体"——图示是每页一等公民，文案与视觉逐页耦合规划 | 锚点规则（`e5b797be` 第 1 条）只要求"每页**存在**一个视觉锚点"，且大数字/短表/列表均可充数；a6 中锚点仅是"建议"。无逐页分镜步骤 | **浅一层**：锚点存在性 ≠ 视觉主体构造 | **C**（atom 分工结构）+ A |
| V2 | **流派参数锚**：a6 拉质源选定方向后展开为带数字的具体参数（留白比例、网格制度、字重对比、配色构成等流派锚点） | `e5b797be` 是通用保底规则：中性底+主色+至多 1 强调、留白≥1/3、字号≥18px、行宽 60-70 字符——**保证不出错，没有方向感**，产出趋向"安全平庸" | **缺流派参数层** | **A**（internal_only 在库） |
| V3 | **CSS 图形工艺**：反 slop 清单落到 CSS 工艺层（现代色彩空间、display 字体选择、Grid 精准分栏、战略留白；点名禁一批 AI 惯用视觉痕迹） | `eae74168` 全部 7 条是 **deck 机械工程**（单文件/翻页/notes/打印/体积/可访问性），无任何视觉工艺条款；且唯一字体规则 "system font stack only" **反向锁死了 display 字体表达**——把"零外部请求"工程约束误绑成字体美学约束 | **缺整层 + 自写矿内含反美学条款** | **A**（缺工艺矿；`eae74168` 矿质需修订） |
| V4 | **图示生成的间接强制**：v5 也没有显式"图型选择学"（何时用图/什么数据配什么图型，design_philosophy_lib 同样不含），但 a4 分镜强制每页视觉主体 + V2/V3 工艺供给，实际产出**敢做图、做出来不丑** | `e5b797be` 第 5 条有图表克制规则（去网格线杂讯、takeaway 直接标在图上、只高亮承载信息的系列）——但前提是图已存在；无"何时用图/图型选择/如何在零依赖 HTML 里构造图（纯 CSS bar、SVG 流程图）"。**更致命**：v3 nail 不适用边界第 1 条明文排除"不在素材中出现的图像、图表或数据可视化"，理由是"不引入外部领域知识"——把**溯源纪律（不虚构数据）过度泛化成不构造图示**（图示是已有数据的表现形式，不是新领域断言） | **双重缺口**：图示构造矿两边都缺（补了即反超点）；v3 还契约层自废 | **A**（图示构造矿，双方皆缺）+ **B 为主**（fire 溯源契约+scope 排除条款诱导模型把表现形式划进领域虚构禁区） |
| V5 | 渲染→截图→验证闭环 | v5 自报缺（omissions 诚实声明未做）；v3 也无 | 两边都缺，不计差 | — |

> V4 的 B 定性依据：fire 契约原文 "A domain claim that appears in neither the materials nor the intent must not appear in the nail"（`pipeline.go` firePrompt）+ scope-exclusion 条款只约束"排除须带理由"，未告知"表现工艺不算领域断言"——模型保守解释后自我设禁，且 earth 无任何维度会驳回这种自废（反而符合溯源审计方向）。

## 3. 根因归类统计

| 根因 | 项 | 计数 |
|---|---|---|
| **A 质源缺矿** | W1 流派语感锚、W2 调性 DNA、W3 正面语感范式、W4 slop 清单浅、V2 流派参数、V3 CSS 工艺（含 `eae74168` 矿质缺陷）、V4 图示构造矿（注：此矿 v5 也缺） | **7**（文案 4 / 图示 3） |
| **B fire/wind/earth 契约缺维度** | W3 输出契约无 Style&Voice 段位、W4 earth 无审美维度、V4 表现工艺被误划领域禁区（主因） | **3** |
| **C v5 结构性优势** | V1 分镜独立 atom；形质二分整体——substance `fetch_at: execution` 质源全文执行时注入（v3 锻造时蒸馏固化，矿 7 条规则压成 nail 内几行，有损）+ 质源 Q 版本独立演进（v5 Q1→Q3 形不动换质；v3 改质源须整钉重锻） | **2** |

权重判断：**文案差距 A 为主**（语感矿整层缺位）；**图示差距 B+A 并重**（契约自废是显性破口，工艺矿缺位决定即便放开画图也画不好）；C 是放大器（即便补齐矿，蒸馏有损仍会磨掉细节）。

## 4. 改进路径（按根因，标注落点）

### 补矿（A）——落点：`/internal/ops/materials` 自写入库，零 warehouse 拷贝

| # | 矿 | 内容类型 | 备注 |
|---|---|---|---|
| A-1 | 文案语感正面判则（商用） | 标题风格谱系×场景（断言式/温和说明式何时用哪种）、口吻正例、句式节奏判则、**中文+英文空话扩展清单** | 补 W3/W4；参考 fengyin 语言风格节的**结构**自写，不拷贝其品牌表述 |
| A-2 | 设计方向锚点库（商用） | 公域设计流派（瑞士网格/极简/编辑式排版/东方留白等公开体系）+ 每派带数字的排版/配色/字重参数锚 + 调性→流派选择规则 | 补 W1/V2；design_philosophy_lib 引用的本就是公开工作室风格，自写公域版无 IP 负担 |
| A-3 | 图示构造判则（商用） | 何时用图（对比/趋势/构成/流程/架构判定表）、图型选择学、零依赖 HTML 内构造工艺（纯 CSS bar/列、内联 SVG 流程图）、图表反 slop | 补 V4；**v5 也缺这矿，补了即反超点** |
| A-4 | 修订 `eae74168` | "system font stack only" → "零外部请求前提下的字体策略"（系统栈兜底 + 允许内嵌/精选 display 字体） | 修 V3 的反美学条款 |
| A-5 | **站主待拍板**：两条 internal_only 矿放开评估 | ① `design_philosophy_lib`（manifest #4）放开 ≈ 直接补 A-2 + W4 反 slop 清单；它是第三方风格汇编快照（v5 自标 third_party_verified、置信上限受限），放开风险较低。② `fengyin_design_lib`（manifest #5）放开 ≈ 补 A-1 调性语感；但它蒸馏自品牌 culture_manifesto，**放开=品牌私有美学进入商用锻造面**——若放开建议只放"语言风格/结构方法"节，品牌专有意象与配色铁律不放 | **不自行改级，放开与否留站主**；A-1/A-2 自写路线不依赖此项拍板 |

### 改契约（B）——落点：`backend/internal/forgeworker/pipeline.go` prompt 契约层

| # | 修改 | 建议措辞方向 |
|---|---|---|
| B-1 | fire 加**表现工艺豁免**条款 | 在 "Your own knowledge may shape structure, organisation and wording only" 后补：图示/版式/图型选择属表现形式（presentation craft），允许由质源规则+通用工艺构造已有数据的可视化；禁止的是无源**数据**，不是图示本身；scope 排除"图示构造"视为能力边界误划，earth 应驳 |
| B-2 | fireNailContract 六段扩 **Style & Voice 段位** | nail 须含从质源蒸馏的语感判则段（正面范式+负面清单双栏）；检索面无语感矿时显式声明降级（"本钉无语感质源，文案仅受纪律禁则约束"），让缺矿可见而非沉默 |
| B-3 | wind 必需原料清单显式含**表现工艺质源类型** | required-materials checklist 当前只会列领域知识类；交付物为人读媒介（deck/报告/页面）时强制追加 [yard] 行：视觉判则矿、语感判则矿、图示构造矿——检索不到则进 missing_materials 报缺，而非沉默降级 |
| B-4 | earth 加**审美/反 slop 维度** + 确定性兜底 | earth 增一条 fail 维度（人读交付物模板违反质源负面清单）；清单中可确定性化的部分（slop 词表/禁则元素正则）学 `symbollint.go` 模式做 fire 后 lint，不花 earth token |

### 结构演进（C）——只评估，不实施

**组合钉（organ + substance 执行时拉质源）值不值得做：**

- **v5 机制**：骨（atom 链）锻造时固定；质（质源）标 `required/optional`、`fetch_at: execution` 执行时拉全文；质源带独立 Q 版本（形不动换质）。
- **收益**：① 消除蒸馏有损（v3 把 4 条矿压进 nail 几行，执行 agent 拿二手摘要）；② 质源独立升级免重锻；③ 按 brief 类型选择性拉源。
- **代价**：nail 不再是自包含单文件——下游 agent 须能访问原料场或交付时打包质源快照；与 windborne「nail=可下载商品」形态直接冲突（`pack_nail` 须扩为 nail+质源快照 bundle；质源 ip_grade 在交付面需二次把关；买家侧无原料场服务）。
- **评估结论**：**值得立项评估，但不建议直上**。低成本中间步可先验证核心收益：锻造时把 confirm 选中的质源**全文附录**进 nail（零蒸馏损耗、仍自包含单文件、改动只在 fire 契约+装配层），实测"全文注入 vs 蒸馏摘要"的质量增量；增量显著再评估完整 organ+action 形态（**大改，站主拍板**）。

### 优先级建议

图示破口最浅最痛：**B-1（一段话契约修改）+ A-3（一条新矿）** 预计性价比最高；文案语感：**A-1 + B-2** 成对落地（只补矿不给蒸馏段位、或只给段位无矿，都不闭环）；A-5 拍板可让 A-1/A-2 走捷径但非阻塞。

---

## 附 · 证据指针

- v3 nail：`manual_run/windborne_ppt_nail_v3_transformer.md`（出处表引用 4 质源 material id）
- v3 质源原文：种子 `…-005`（叙事结构）见 `backend/migrations/forge/0004_materials_governance.up.sql`；自写 3 条（`e5b797be` 视觉 / `cbbac85f` 反空话 / `eae74168` HTML 工艺）经 ops intake 入库，原文见锻造会话留痕（external_id：`ppt-visual-design-judgment-001` / `ppt-anti-generic-content-001` / `html-deck-craft-001`）
- v5 侧（只读，要点级）：`windborneos/NailForge/warehouse/content_workshop/ppt_agent_v5_substance/organ.yaml`、`ppt_bakeoff/{design_philosophy_lib,fengyin_design_lib}.md`
- internal_only 入库登记：`docs/ops/materials_import_manifest.md` #4/#5
- fire/wind/earth 契约原文：`backend/internal/forgeworker/pipeline.go`（windPrompt/firePrompt/fireNailContract/earthPrompt）
