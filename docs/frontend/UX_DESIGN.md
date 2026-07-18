# Windborne 前端 UX 设计蓝图 (UX_DESIGN) · v0.2

> **设计风格权威 = 风隐蓝紫纸面**（参考 `course/deck/ppt-skill-guide.html` 实例 + ppt_agent_v5_substance 反slop 质检门），**2026-06-11 换肤裁决**（K1-K7，见 §1）。
> 产出: 2026-06-11 · 前端三件套之二（技术架构见 [FRONTEND_TECH_DESIGN.md](FRONTEND_TECH_DESIGN.md)；逐流程交互逻辑见 [INTERACTION_SPEC.md](INTERACTION_SPEC.md)）。
> 设计语言唯一权威: 本文 §1（token 名 `--ws-*` 逐字引用；旧深空版风隐设计系统已废止）。
> 后端契约权威: [eng_spec/api_spec.md](../eng_spec/api_spec.md)（端点/错误码 O4/分页 O3/202 语义）；
> 下载状态机与拒绝栈对外语义: [INTERACTION_SPEC.md](INTERACTION_SPEC.md)；
> 收银台事实基础: [eng_spec/payment_integration_spec.md](../eng_spec/payment_integration_spec.md) §1.1/§2.2；
> 价格事实: [PRICING_AND_BILLING.md](../PRICING_AND_BILLING.md)。
> **v0.2 范围闸**（FRONTEND_TECH_DESIGN §9，本文严格遵守）: 不画微信登录入口、不画 SSE、不画 clarify 多轮澄清 UI（wind one-shot）、不画 skill publish/unpublish 入口、不画 Discovery/推荐、不画退款入口、只有冷月白纸面亮色主题、响应式到 768px 即可。
>
> **⚠ v0.7 增量解闸（2026-06-13，forge-0008）**：锻造**附件上传**与**意图澄清 UI** 已落地——上文范围闸中「不画 clarify 澄清 UI」「附加材料 v0.2 不渲染」两条**作废**；§3.3（附件上传控件）、§3.4（`clarifying` 态澄清面板，`pending_clarify` 渲染）下方已增订。SSE 推流仍 deferred（clarify 走进度轮询）。交互状态机权威见 INTERACTION_SPEC §10。
> 总气质判据: **静风表面，内核风暴** —— 安静克制的纸面主控台，不是 toB 后台，更不是赛博朋克。

---

## §1 设计语言落地

> **2026-06-11 换肤裁决（K1-K7）**：全站从深空暗色换为**冷月白纸面体系**（风隐蓝紫纸面）。具体实例权威 = `course/deck/ppt-skill-guide.html` 的 `<style>` 块（oklch 值逐字搬运）；反 slop 质检门 = ppt_agent_v5_substance 负面清单（§1.7）。旧深空/风青/五器官色 token **全部删除**；token 仍用 `--ws-*` 前缀，值与语义按本节重定义。

### 1.1 风隐蓝紫·纸面 token 表（K1）

全部 `--ws-*` token 以 CSS 变量形式**整表照抄**进 `web/app/globals.css` 的 `:root`，Tailwind v4 经 `@theme` 引用变量，组件层禁止出现裸色值（code review 红线：色值字面量——`#` 或 `oklch(…)`——只允许出现在 globals.css）。

```css
:root {
  /* —— 纸面 · 冷月白 (Paper) —— */
  --ws-paper:   oklch(0.95 0.006 270);  /* #EEF0F5 冷月白，全局背景 */
  --ws-paper-2: oklch(0.925 0.008 272); /* 次级冷面，卡片/代码块底 */

  /* —— 结构 · 深冷靛蓝 (Navy) —— */
  --ws-navy:   oklch(0.32 0.066 280);   /* #2A2C54 结构/标题/实心节点/primary 按钮底 */
  --ws-navy-2: oklch(0.36 0.078 290);   /* #454276 次级靛蓝（hover 深化） */

  /* —— 强调 · 静青钢蓝 (Accent) —— */
  --ws-accent:   oklch(0.56 0.052 225); /* #527E96 强调/链接/当前态 */
  --ws-accent-d: oklch(0.48 0.052 228); /* 强调深一档（hover/按下） */

  /* —— 文本三级 · 墨 (Ink) —— */
  --ws-ink:       oklch(0.22 0.012 290); /* #23222C 墨，正文 */
  --ws-ink-soft:  oklch(0.45 0.018 285); /* 冷灰，次级文字 */
  --ws-ink-faint: oklch(0.60 0.014 285); /* 弱化/注脚/禁用 */

  /* —— hairline 分隔 (Line) —— */
  --ws-line:      oklch(0.86 0.008 280); /* #D5D8E2 hairline 边框/分隔 */
  --ws-line-soft: oklch(0.90 0.006 280); /* 更淡一档（行 hover 面/骨架高光） */

  /* —— 语义色 · 冷调低饱和（K6 · 本批裁决定值） —— */
  --ws-success: oklch(0.55 0.09 165);
  --ws-warning: oklch(0.62 0.10 80);
  --ws-error:   oklch(0.55 0.12 25);
  --ws-info:    var(--ws-accent);  /* info 复用 accent */

  /* —— 圆角（K3 hairline 直角感） —— */
  --ws-radius-sm: 4px;  /* 按钮/chip/tooltip */
  --ws-radius-md: 6px;  /* 卡片/输入框/弹窗 */

  /* —— 间距（8px grid，不变） —— */
  --ws-space-xs: 4px;  --ws-space-sm: 8px;  --ws-space-md: 16px;
  --ws-space-lg: 24px; --ws-space-xl: 32px; --ws-space-2xl: 48px;

  /* —— 浮层投影（仅 Dialog/Toast；卡片一律无阴影，K3） —— */
  --ws-shadow-lg: 0 4px 24px oklch(0.32 0.066 280 / 0.10);

  /* —— 字体系统栈（K2，全为系统栈，零 webfont） —— */
  --ws-font-display: "Songti SC", "STSong", "Noto Serif SC", Georgia,
                     "Times New Roman", serif;
  --ws-font-body: -apple-system, BlinkMacSystemFont, "PingFang SC",
                  "Hiragino Sans GB", "Microsoft YaHei", sans-serif;
  --ws-font-mono: "SF Mono", ui-monospace, "Roboto Mono", Menlo, monospace;
}
```

**token 对照（旧→新；旧 token 已删除，全文一切引用以右列为准）**：

| 旧（深空/风青/器官） | 新（纸面） |
|---|---|
| `--ws-void` / `--ws-abyss`（画布/内容区底） | `--ws-paper`（背景只有纸面） |
| `--ws-deep`（卡片底） | `--ws-paper-2` |
| `--ws-layer`（浮层底） | `--ws-paper` + hairline 边 + `--ws-shadow-lg` |
| `--ws-surface`（hover 高亮面） | `--ws-line-soft` |
| `--ws-wind` / `--ws-wind-bright`（强调/链接/active） | `--ws-accent` / `--ws-accent-d` |
| `--ws-wind-dim`（休眠边框/未到节点） | `--ws-line` |
| `--ws-wind-glow`（风晕辉光） | **退役，无对应**（K4） |
| `--ws-organ-*`（五器官色） | **退役**（K5；文末 P2 暗色主题备选登记） |
| `--ws-text-primary` / `-secondary` / `-muted` | `--ws-ink` / `--ws-ink-soft` / `--ws-ink-faint` |
| `--ws-text-inverse`（实底按钮上的字） | `--ws-paper` |
| `--ws-border` / `--ws-border-hover` / `--ws-border-active` | `--ws-line` / `--ws-navy`（hover）/ `--ws-accent`（focus/选中） |
| `--ws-radius-md 12px` / `-lg 16px` / `-pill 999px` | 收敛为 `--ws-radius-sm 4px` / `--ws-radius-md 6px` |
| `--ws-shadow-sm` / `--ws-shadow-md` | 删除（卡片无阴影；浮层仅 `--ws-shadow-lg`） |
| `--ws-font-display`（旧值=等宽栈） | 值改 serif 宋体栈；数据等宽改用新增 `--ws-font-mono` |

页面层叠：`--ws-paper`（body 画布）→ `--ws-paper-2`（卡片/次级面）。**只有这两层纸面**，层级靠 hairline（`--ws-line`）表达，不靠阴影、不发明中间灰。

### 1.2 字体（K2）

| Token | 落地值 | 用途 |
|---|---|---|
| `--ws-font-display` | **serif 宋体栈**（Songti SC / STSong / Noto Serif SC / Georgia / Times New Roman） | 页面 h1/大标题/landing hero/卡片标题——结构性标题一律 serif + `--ws-navy`（globals.css 基础样式已挂 h1-h3） |
| `--ws-font-body` | sans 系统栈（-apple-system / PingFang SC / Hiragino Sans GB / Microsoft YaHei） | 正文、UI 文案、表单 |
| `--ws-font-mono` | **SF Mono 栈**（SF Mono / ui-monospace / Roboto Mono / Menlo） | 金额、credits、forge_id、倒计时、地址、版本号——**一切数据，一律 `tabular-nums`**（`.ws-mono`） |

不加载任何 webfont（系统栈自包含，首屏零字体请求）。**等宽数字纪律**：所有数字滚动/对齐位置（余额、倒计时、流水表、字数计数器）一律 `--ws-font-mono` + `font-variant-numeric: tabular-nums`，禁止比例数字跳宽。**mono kicker**（deck 排版基元）：小节眉标/时间轴节点名用 mono + `letter-spacing .14em` + uppercase（`.ws-kicker`）。

字号阶梯不变：Display 32/1.2 · H1 24/1.3 · H2 18/1.4 · H3 16/1.4 · Body 14/1.5 · Caption 12/1.4 · Micro 10/1.3。每页至多一个 Display（仅 landing hero），应用内页面标题一律 H1。

### 1.3 形态：hairline 直角感（K3）

- **圆角收敛**：按钮/chip/tooltip = `--ws-radius-sm`（4px）；卡片/输入框/弹窗 = `--ws-radius-md`（6px）。**不再使用 pill 大圆角与 12px+ 圆角**。
- **卡片** = 纸面（`--ws-paper-2`）+ hairline 边（`--ws-line`）+ **无阴影**；interactive hover 仅 border 变 `--ws-navy`（不加阴影、不加辉光）。
- **分隔**一律 1px `--ws-line` hairline：列表行分隔、顶栏下边线、区块分隔、footer rule 同式。
- **经纬网格底纹**（hairline grid motif，64px 格，navy alpha 0.022）**仅 landing hero 区极淡使用**（`.ws-grid-bg` utility），其余页面禁用。
- **间距**：8px grid 不变——组件内 xs/sm，卡片内边距 md（16px），卡片之间 lg（24px），区块之间 xl（32px），页面级留白 2xl（48px）；移动端（≤768px）降为 md。
- **阴影**：仅 Dialog/Toast 浮层允许 `--ws-shadow-lg`（navy 低透明软投影）；其余一律 hairline 表达层级。

### 1.4 动效（K4 · 克制条款）

**辉光体系退役**（organ-glow / 风晕 / 风流线 / hover 辉光全部删除）。全站允许的动效闭集：

| 允许位 | 形式 |
|---|---|
| 页面/区块入场 | `fadeUp`（.5s，translateY 10px→0，cubic-bezier(.2,.7,.2,1)，`.ws-fade-up`）；`prefers-reduced-motion: reduce` 时全关 |
| 加载条（按钮 loading / preparing 态 / 时间轴活跃段） | `ws-windbar` **重写**：accent 单色 hairline 流动（1px 高，transparent→accent→transparent 横扫 1.2s） |
| 骨架 shimmer | `ws-skeleton` **重写**：paper-2 → line-soft 微光横扫（1.6s），禁白色强高光 |
| 进行中状态点 / 时间轴当前节点 | `ws-pulse`：opacity 脉动（1→0.45→1，1.6s） |

**禁止**：任何辉光/发光 box-shadow 动效、装饰性粒子、旋转 spinner、同屏多于一个动效源。终态（done/failed）**静止**——风停了，只留语义色。

### 1.5 锻造时间轴六节点映射表（K5 · 单色态射 · 全站唯一版）

锻造时间轴 = **6 节点**：排队 + 锻造流水线五域（SYSTEM_DESIGN ①：wind/fire/earth/water/void）。**五器官色退役**——节点不再按器官着色，一律按**状态**着色（✅裁决 M1 + K5：INTERACTION_SPEC §2.3 同此版），用于 PhaseTimeline、landing 流程图、历史卡片状态点等一切锻造进度可视化。组件层从 `lib/forge/timeline.ts` 常量表读取，禁止散写：

**状态 → 视觉（全站唯一三态色）**：

| 状态 | 视觉 | Token |
|---|---|---|
| 已完成 | 实心圆点 + navy hairline 连线 | `--ws-navy` |
| 当前 | 实心圆点 + opacity 脉动 + 活跃段 accent hairline 流动连线 | `--ws-accent` |
| 未到 | 空心圆点（1px line 边）+ line 连线 | `--ws-line` |

节点名 = mono kicker 风格（`.ws-kicker`）。**节点 → 语义对位（色列已废，仅留域对位）**：

| # | 节点 | 对应 status/phase（api_spec §5.2 enum6 对应段） | 锻造域 | 对用户展示名 |
|---|---|---|---|---|
| 1 | 排队 | `status ∈ {pending, queued}` | —（未入域） | 排队 |
| 2 | 解析 | `phase=clarifying` | 风 wind | 解析 |
| 3 | 锻造 | `phase=forging` | 火 fire | 锻造 |
| 4 | 审查 | `phase=auditing` | 土 earth | 审查 |
| 5 | 成文 | `phase=documenting` | 水 water | 成文 |
| 6 | 沉淀 | （无对外 phase；void 旁路） | 空 void | 沉淀 |

> ✅裁决（M1·语义不变）：沉淀（void）节点是时间轴最后一个节点但属旁路——**`status=done` 即解锁下载 CTA**，沉淀节点只播放收尾补完动画，**不阻塞交付**、不单独等待。`done/failed` 终态用语义色（§1.6）静止表达。排队节点活跃时同当前态着色（accent + 脉动），不再单设中性灰。

### 1.6 语义色使用规则（K6 · 冷调低饱和）

| 语义 | Token | 定值（本批裁决，与纸面和谐） | 允许出现位 | 禁止 |
|---|---|---|---|---|
| 成功 | `--ws-success` | `oklch(0.55 0.09 165)` 冷青绿 | done 终态、支付成功、toast 成功、复制成功 | 不作大面积底色，只作点/边/文字 |
| 警告 | `--ws-warning` | `oklch(0.62 0.10 80)` 冷赭 | reallyPrice 警示、doc_status=pending chip、503 自动重试中、倒计时 < 60s | 不与 error 同屏争抢 |
| 错误 | `--ws-error` | `oklch(0.55 0.12 25)` 冷绛 | failed/rejected 终态、表单错误、Danger 按钮、410 已下架 | 不用于「进行中」的任何态 |
| 信息 | `--ws-info` | `= var(--ws-accent)` 复用 | 降级提示、首免说明、info toast | 信息场景一律引 `--ws-info` 而非直接写 accent |

通用规则：① 语义色只表达**状态**，品牌/结构表达一律 navy/accent；② 状态指示点（8px 圆点）+ 文字是标准型，进行中的态可加 opacity 脉动，终态禁动画；③ 金额展示中性色（`--ws-ink` + mono），**不要绿色涨红色跌**——这不是交易所。

**按钮五级体系（本批裁决重定义）**：Primary（**navy 实底 + paper 白字**，主操作，每屏至多一个，hover 转 navy-2）、Secondary（透明底 + hairline `--ws-line` 边 + ink 字，hover 边变 navy）、Ghost（透明，ink-soft→ink）、Danger（`--ws-error` 实底 paper 字，仅 abandon）、Wind（**导出名保留兼容引用，语义 = accent 变体**：透明底 + `--ws-accent` 边字，hover 转 accent-d，下载/数据流操作）。圆角一律 4px，loading 一律 accent hairline 加载条。

### 1.7 反 AI-slop 红线（K7 · 写死，code review 质检门）

来源 = ppt_agent_v5_substance 反 slop 负面清单（design_philosophy_lib）。**禁**：

1. **紫渐变**——任何彩色渐变背景/按钮/文字；
2. **emoji 做图标**——图标一律 lucide 线性（线宽 1.5-2，文案中也不用 emoji）；
3. **Inter 做 display 字**——display 一律 serif 宋体栈（正文 sans 用系统栈，不引 Inter）；
4. **大圆角 + 彩色边框组合**——圆角收敛 4/6px，彩色边只允许语义色/accent 单独出现；
5. **多彩并置**——同屏非语义彩色 ≤1 种（accent）；五器官色已退役；
6. **赛博霓虹深底辉光**——深空底（#0D1117 类）、glow/neon、粒子流全退役。

**用**：oklch 色彩空间 / serif display / hairline 直角感 / CSS Grid 精准分栏 / 战略性留白 / `text-wrap: pretty`。

---

## §2 信息架构与导航

### 2.1 顶栏（全站唯一持久导航）

```
┌──────────────────────────────────────────────────────────────┐
│ ◆ windborne     锻造    资产库          [⬡ 12,500c]  (头像)▾ │
└──────────────────────────────────────────────────────────────┘
   logo→/        /forge  /library         余额徽章→/me/wallet
```

- **logo**：风隐标记 + wordmark，永远回 `/`。
- **导航项**：仅两个一级目的地——`锻造`（/forge）、`资产库`（/library）。当前位置以 `--ws-accent` 下划线 2px 标示（不是背景块）。
- **钱包余额徽章**：徽章（`--ws-radius-sm` 4px，`--ws-paper-2` 底 + `--ws-line` hairline 边），等宽（mono）数字展示可用 credits（`available`，fen 值按 c 原样展示，hover tooltip 换算 ¥）；数据源 `GET /me/wallet`，focus refetch（FRONTEND_TECH_DESIGN §6）。`free_forge_quota > 0` 时徽章左侧加 `--ws-info` 圆点 + tooltip「你还有 1 次免费锻造」。点击 → /me/wallet。
- **头像菜单**（Radix DropdownMenu，`--ws-paper` 底浮层 + hairline 边 + `--ws-shadow-lg`）：总览（/me）· 钱包（/me/wallet）· 我的技能（/me/skills）· 订单（/me/orders）· 设置（/me/settings）· 分隔线 · 登出。
- **未登录态**（marketing 区）：导航项保留（点击进 AuthGuard 跳 /login?next=），右侧替换为 Ghost「登录」+ Secondary「免费锻造第一炉」（✅裁决 R1.5-F7：每屏一个 Primary 优先，顶栏 CTA 让位 hero 主 CTA，降为 Secondary）。

### 2.2 移动端折叠策略（断点 768px，范围闸：到此为止）

- `≥768px`：上述完整顶栏；内容区最大宽 1080px 居中。
- `<768px`：顶栏保留 `logo + 余额徽章 + ☰`；`锻造/资产库` 与头像菜单全部项收进 ☰ 抽屉（`--ws-paper` 全高右抽屉 + hairline 左边线）；内容区单列、卡片满宽、页面留白降为 `--ws-space-md`；可点目标最小 44px。**不做更深的移动适配**（手势/底部 tab/PWA 均超闸）。

### 2.3 面包屑：不用

IA 是扁平的两层（顶栏目的地 → 详情页），所有详情页（/forge/[id]、/pay/[orderNo]、/buy/[productId]）用页头**单级返回链**（`← 返回工作台` 式，Ghost 按钮）即可定位。面包屑组件不进 `components/ui`。

---

## §3 逐页面 UX 蓝图

> 每页五要素：布局区块图（ASCII 线框）/ 核心元素 / 状态变体 / 空态 / 文案基调。端点逐字引自 api_spec；轮询参数引 FRONTEND_TECH_DESIGN §6，此处只描述其 UX 表现。

### 3.1 ① `/` Landing（SSG · 价值阶梯叙事）

```
┌──────────────────────────────────────────────────────┐
│ ◆ windborne   锻造  资产库            登录  [免费锻造] │
├──────────────────────────────────────────────────────┤
│         （hero 区：极淡经纬网格底纹，K3）              │
│        把你的意图，锻成可执行的技能                     │  Display/32
│   自然语言进 → AI 编程工具产物出 · 分钟级深度锻造        │  secondary
│                                                      │
│              [ 免费锻造第一炉 → ]                      │  Primary
│         注册即得 1 次免费锻造，无需充值                  │  caption
├──────────────────────────────────────────────────────┤
│  价值阶梯（三卡，自左向右升阶）                          │
│ ┌────────────┐  ┌────────────┐  ┌──────────────────┐ │
│ │ 第一炉       │  │ ¥5 / 锻    │  │ ¥5000 成套包      │ │
│ │ 免费         │  │ 充值有折扣  │  │ theory+warehouse │ │
│ │ 试试风向      │  │ 600→8折    │  │ 整套钉装文件      │ │
│ │ [开始锻造]   │  │ 1000→6.5折 │  │ [查看内容物]      │ │
│ └────────────┘  └────────────┘  └──────────────────┘ │
├──────────────────────────────────────────────────────┤
│  锻造如何工作（五域静态流程，navy 实心节点，无动效）       │
│   ●──────●──────●──────●──────●                      │
│   解析    锻造    审查    成文    沉淀                  │
│  「一次锻造通常需要几分钟——它在真的干活」                │
├──────────────────────────────────────────────────────┤
│  页脚：联系邮箱 · 文档 · © windborne                   │
└──────────────────────────────────────────────────────┘
```

- **核心元素**：hero（全站唯一 Display 字号 + 唯一经纬底纹位 + fadeUp 入场）；价值阶梯三卡（免费 → ¥5/锻 → ¥5000 成套包，价格事实引 PRICING_AND_BILLING §0/§1：首锻免费、600≤N<1000 8折、N≥1000 6.5折）；五域流程图复用 §1.5 节点表但**静态 navy 实心、无动效**；¥5000 卡 CTA 链到 `/buy/[productId]`（nail_pack 商品 id 构建时注入）。
- **状态变体**：已登录访问时右上角换回标准顶栏，hero CTA 文案按 `free_forge_quota` 不可知（SSG 无个人数据）保持「免费锻造第一炉」，点击后由 /forge 页判定真实报价。
- **空态**：无（静态页）。构建时 `GET /v1/products/:id` 失败 → ¥5000 卡回退占位文案「成套包 · 详情稍后」（FRONTEND_TECH_DESIGN §3）。
- **文案基调**：克制陈述 + 轻风系隐喻。卖点写「分钟级深度锻造——它在真的干活」，**主动管理时长预期**（SYSTEM_DESIGN ④-12：不设秒级预期），不写「秒出」「一键生成」。

### 3.2 ② `/login` `/register`（双 tab：密码 / 钱包签名）

```
┌────────────────────────────────────┐
│            ◆ windborne             │
│   ┌─────────────┬───────────────┐  │
│   │  密码        │  钱包签名      │  │  Radix Tabs
│   ├─────────────┴───────────────┤  │
│   │  邮箱                         │  │
│   │  [____________________]     │  │
│   │  密码                        │  │
│   │  [____________________]     │  │
│   │                              │  │
│   │  [        登 录        ]     │  │  Primary
│   │                              │  │
│   │  忘记密码？用重置码找回 →     │  │
│   │  还没有账号？注册 →           │  │
│   └──────────────────────────────┘  │
│   ⬡ 注册即得 1 次免费锻造            │  info 条
└────────────────────────────────────┘
```

- **核心元素**：居中单卡（`--ws-paper-2` + hairline 边，max-width 400px）；双 tab——`密码`（`POST /v1/auth/login/password`）与 `钱包签名`（TronLink：`POST /v1/auth/login/wallet/challenge` → signMessage → `POST /v1/auth/login/wallet/verify`）；/register 同布局换文案（`POST /v1/auth/register`），底部互链。**无微信登录入口**（范围闸，S8 P1 不渲染）。
- **账号标识（✅站主裁决 R2-2，2026-06-11；2026-06-13 修订「取消手机号登录」）**：注册/登录标识字段均为**仅邮箱**（label「邮箱」，input type=email，标识即找回通道，SECURITY_DESIGN S11.1）；zod 内联错误「邮箱格式不正确」（INTERACTION §1.1/§1.2），无效语法不打后端。注册场景后端 `ValidationError`(400) 前端翻译为「邮箱格式不正确，或密码不符合要求（至少 10 个字符）」，不再裸露「请求内容不合法」。密码 tab 表单底部「忘记密码？用重置码找回 →」→ `/reset`（✅R2-1，邮箱两步找回见 §3.12）。
- **状态变体**：钱包 tab 三步态——未检测到 TronLink（提示安装，按钮禁用）/ 待签名（按钮 loading「等待钱包签名…」）/ 验签失败（`NonceExpired` → 「签名已过期，重新发起」自动刷新 challenge；`NonceReplay` → 同文案重新发起）。登录失败统一 `AuthFailed` 文案「邮箱或密码不正确；如果尚未注册，请先创建账号」（仍不泄露账号存在性与锁定状态）。成功 → 双写 token → `next` 跳转（默认 /forge）；刷新任意路由由根 SessionBootstrap 恢复，首页顶栏恢复后显示「进入工作台」。
- **空态**：无。
- **文案基调**：注册页 info 条是「注册即送首免」唯一卖点位：「注册即得 1 次免费锻造——先看看炉火」。不堆营销话术，一行结束。

### 3.3 ③ `/forge` 锻造工作台（核心页）

```
┌──────────────────────────────────────────────────────┐
│ 顶栏                                                  │
├──────────────────────────────────────────────────────┤
│  锻造工作台                        [⬡ 首锻免费] 徽章   │  H1 + 条件徽章
│ ┌──────────────────────────────────────────────────┐ │
│ │ 描述你要锻造的能力。说清楚输入是什么、产出是什么、    │ │  placeholder
│ │ 在什么场景用……                                    │ │
│ │                                                  │ │  textarea
│ │                                                  │ │  min-height 240px
│ │                                      1,280/4,000 │ │  等宽计数器
│ └──────────────────────────────────────────────────┘ │
│                                                      │
│                          [ 开始锻造 · 免费 ]          │  Primary, 报价在按钮上
│                            或 [ 开始锻造 · 500c ]     │
├──────────────────────────────────────────────────────┤
│  历史炉次                                             │  H2
│ ┌──────────────────────────────────────────────────┐ │
│ │ …01HX9A2K  [锻造中]            3 分钟前        → │ │  进行中 chip=accent
│ ├──────────────────────────────────────────────────┤ │
│ │ …01HX7Q4D  [已锻成] csv 清洗钉  昨天 14:02     → │ │  done=--ws-success
│ ├──────────────────────────────────────────────────┤ │
│ │ …01HWXM8B  [失败]              6-08            → │ │  failed=--ws-error
│ └──────────────────────────────────────────────────┘ │
│                     （滚动到底自动加载更多）            │
└──────────────────────────────────────────────────────┘
```

> ✅裁决 R1.5-F3：状态展示**全站中文**（排队中/锻造中/已锻成/失败/已取消），enum 字面（queued/forging/done/failed/rejected）仅存在于 wire 层；chip 色值不变（lib/forge/timeline.ts `statusChip` 单源）。

- **核心元素**：
  - `intent_brief` 大输入区：上限 4000 字（api_spec §5 `INTENT_MAX_CHARS=4000`），右下角等宽计数器，>3600 转 `--ws-warning`，超限转 `--ws-error` 且提交禁用（zod 前置校验，错误码兜底 `INTENT_TOO_LONG`）。
  - 附加材料 `materials_ref`：**v0.2 仍不渲染**（✅裁决 M2：内部检索 ref 不出现在 UI）。
  - **参考附件上传（v0.7 增量 · `components/forge/AttachmentUploader`）**：输入区下方「参考附件（可选）」区——拖拽/选择上传，逐项 chip 展示 filename + size + `kind` 标签（text=「可解析」/ binary=「仅登记」）+ 删除；客户端预校验数量 ≤5、单文件 ≤5MiB、类型闭集（越界 toast）。上传走 `POST /v1/forge/attachments`（multipart，draft 聚合），提交锻造时携 `attachment_draft_id`。caption 诚实交代 provenance：「文本附件会被解析并在产物标注引用，图片/PDF 仅登记来源」。附件服务不可用（503）不阻断——可空提交。详见 INTERACTION §10.1。
  - 「首锻免费」徽章：`GET /me/wallet` 的 `free_forge_quota > 0` 时显示（chip·4px 圆角，`--ws-info` 边），点击 tooltip「首次锻造免费，失败不消耗」。
  - 提交按钮报价随徽章联动：quota>0 →「开始锻造 · 免费」；否则「开始锻造 · 500c」。提交 = `POST /v1/forge {intent_brief}`（带 Idempotency-Key，✅裁决 M2），`202 {forge_id}` → 跳 `/forge/[id]`。
  - 历史炉次列表：`GET /me/forge-jobs`（cursor 无限滚动），卡片 = **炉次短码**（`…`+末 8 位（R1-1 修订: uuid_v7 前缀同日趋同，取随机尾段；R1.5-F6：前缀省略号示意尾段），等宽）+ 相对时间 + 状态 chip（进行中=`--ws-accent` 脉动，终态=语义色静止，K5）+（done 且 `/me/skills` 缓存命中时）skill 名，整卡点击 → `/forge/[id]`（✅裁决 M3：`/me/forge-jobs` items 无意图摘要字段，短码为主标识；`brief_excerpt` 已登记文末开口清单 P1）。
- **状态变体**：提交中（按钮 accent hairline 加载条，输入区锁定）；受理被拒——`402 ErrInsufficient` → **充值 CTA 弹层** + 工作台草稿存 sessionStorage、充值返回后恢复（✅裁决 C：INTERACTION §2.2 版为准）；其余 `ErrTokenBudgetExceeded`/`TooManyActiveSessions`/`ForgeQueueSaturated` 为表单顶/输入区 inline 错误条（文案按 §5.2）；余额加载中（按钮报价位骨架 shimmer，不显错价）。
- **空态**（历史区，首次用户必经）：风线插画 + 「炉子还是冷的。第一炉免费——把你的意图写上去」。
- **文案基调**：placeholder 给**结构引导**而非示例堆砌；报价直接长在按钮上，不另立价格说明区——克制工程语，所见即所付。

### 3.4 ④ `/forge/[id]` 锻造进度页

```
┌──────────────────────────────────────────────────────┐
│ ← 返回工作台        炉次 ab12cd34 ⧉（点击复制完整 id）  │
├──────────────────────────────────────────────────────┤
│                                                      │
│   ●━━━━●━━━━●━━━━◉────○────○                        │  PhaseTimeline
│   排队   解析   锻造   审查   成文   沉淀              │  6 节点(mono kicker 名)
│ (navy✓)(navy✓)(navy✓)(accent·脉动)(line空心)(line空心) │
│                                                      │
│ ┌──────────────────────────────────────────────────┐ │
│ │ 过程                              已进行 03:12    │ │  StepLog（✅R2-4）
│ │ ✓ 排队                       12s      14:02:01   │ │  Actions 式步骤流水
│ │ ✓ 解析意图                   42s      14:02:43   │ │  状态符+耗时+时戳(mono)
│ │ ✓ 锻造中                    1m58s     14:04:41   │ │
│ │ ● 正在质量审查                          01:23 ⟳  │ │  live 行秒级跳动计时
│ └──────────────────────────────────────────────────┘ │
│                                                      │
│   当前：审查中——正在校验锻造产物的一致性                │  H2, accent
│   预计还需约 N 分钟                                    │  estimated_wait
│   锻造是分钟级的深活，可以离开此页，结果会留在这里        │  secondary
│                                                      │
│                              [ 放弃本次锻造 ]          │  Ghost(danger 字色)
└──────────────────────────────────────────────────────┘
```

- **核心元素**：
  - **PhaseTimeline**（`components/forge/PhaseTimeline`）：**六节点**对应 §1.5 映射（K5 单色态射，✅裁决 M1 语义不变）。已完成节点 = `--ws-navy` 实心 + navy hairline 连线；当前节点 = `--ws-accent` 实心 + **opacity 脉动**（辉光体系退役 K4）+ 活跃段 accent hairline 流动连线（全页唯一动效）；未到节点 = `--ws-line` 空心 + line 连线；节点名 mono kicker。phase 取自 `GET /v1/forge/:id` 轮询（2s 起，30s 后退 5s，终态停，FRONTEND_TECH_DESIGN §6）。
  - **StepLog 步骤流水**（✅R2-4 · nail `interaction_design_orchestrator`，GitHub Actions job steps 模式）：时间轴下方独立流水卡——逐行状态符（✓ navy / ✕ error / ● accent）+ 节点名 + 步间耗时 + mono 时戳；进行中行秒级跳动计时（K4 不破：跳动数字非动画源）；头部右侧总计时（进行中「已进行 mm:ss」跳动 / 终态「共 mm:ss」静止）。自动补料产生的 `confirm → materials → confirm` 内部重试折叠为一条「确认范围」，不伪装成第二个人机门；「检查需求完整性」只有判定缺信息时才展开澄清面板。细则见 INTERACTION §2.3。
  - **炉次短码复制**：头部炉次号 = 短码按钮（GitHub copy-SHA 模式），点击复制完整 id，「✓ 已复制」2s 反馈。
  - **标签页 title 随状态**：「锻造中… / 已锻成 · 炉次 ab12cd34 · windborne」——挂后台也能感知进度（「可以离开此页」承诺补完）。
  - 当前 phase 文案（enum6 → 展示名映射见 §1.5 表 + 一句进行说明）；`estimated_wait` 有值才显示，无值显示时长预期句。
  - **意图澄清面板（v0.7 增量 · `components/forge/ClarifyPanel`）**：`status=clarifying` 且带 `pending_clarify:{turn_id, questions[], asked_at}` 时，取代通用进度展示，渲染澄清问答——逐条列 `questions[]` + 单文本域回答 + [提交回答]（Primary）/ [跳过澄清]（Ghost）/ [放弃本次锻造]（Danger）。面板 caption 交代计费纪律：「澄清阶段不扣费——回答或跳过后才进入正式锻造计费」。提交走 `POST /v1/forge/:id/clarify`，job 回 `queued` 后轮询续接进度时间轴。澄清是例外路径，意图清晰时永不出现（「一把过」不破）。详见 INTERACTION §10.2。
  - 已绑定附件经 `components/forge/AttachmentDigest` 只读展示（filename + kind 标签），供用户确认本炉引用了哪些参考原料。
  - abandon 按钮：`POST /v1/forge/:id/abandon`，**全站唯一确认弹窗**（§4.4）。
- **状态变体（终态三变体，整块替换 timeline 下方区域）**：
  - **done**：`status=done` **即解锁下载 CTA**——沉淀节点播放收尾补完动画后六点全亮静止，动画不阻塞 CTA（✅裁决 M1）→ 成功区：`--ws-success` 状态点 + 「锻成：{manifest.name} v{manifest.version}」（✅裁决 M4：skill 名/版本从 `GET /me/skills/:id` 的 `manifest` jsonb 取 `manifest.name`/`manifest.version`，`/me/skills` 列表缓存命中时兜底展示）+ 主 CTA「下载技能包」（Wind=accent 变体按钮，走 owner 路径 `GET /me/skills/:id/download`）+ 次链接「在我的技能中查看 →」(/me/skills)。doc_status=pending 时加 warning chip「说明文档补充中——不影响使用」。
  - **failed**：`--ws-error` 点 + `fail_reason` 一行 + **不扣费安抚**：「本次锻造失败，未扣除任何 credits（免费额度也未消耗）」（PRICING §3 release 语义）+ Secondary「回工作台再试」。fail_reason 文案表 = `timeline.ts FAIL_REASON_TEXT` 单源；✅R3-G③ 补 confirm 监工驳回两值（forge_order_loop_spec §8.3，均零扣费）：`insufficient_materials`→「原料不足，本次锻造未进火——补充相关原料后可重新锻造」；`plan_rejected`→「锻造计划未通过确认，本次未进火——调整意图后可重新锻造」。
  - **rejected**：`--ws-error` 点 + 按拒绝原因给引导文案（D0-D5 对外语义 → §5 对照表：余额不足→充值 CTA；意图过大→回工作台精简；主动放弃→「你放弃了本次锻造，未计费」）。
- **空态**：`ErrNotFound`（404）→ 通用 404 变体「没有这个炉次」。
- **错误态**（✅R2-4 补：此前缺失 = dead-end）：非 404 查询错误 → 错误文案 + Secondary「重试」+ 文字链「返回工作台」；已有数据时轮询失败保持 stale 渲染不打断。
- **文案基调**：进行态强调「它在干活 + 你可以走开」；终态一句话定性 + 一个明确出口，不堆叠次要信息。

### 3.5 ⑤ `/buy/[productId]` 商品页（SSG · 仅 nail_pack）

```
┌──────────────────────────────┐
│ ← 返回                       │
│  成套钉装文件包               │
│  ¥5000（等宽大数）            │
│  一次买断 · 永久可重下 · 不退款 │
│ ┌──────────────────────────┐ │
│ │ 内容物清单                │ │
│ │  theory/     理论文件     │ │
│ │  warehouse/  钉仓         │ │
│ │  manifest.json            │ │
│ ├──────────────────────────┤ │
│ │ ▸ manifest 预览（折叠）    │ │
│ └──────────────────────────┘ │
│  支付方式                     │
│  (●) 微信扫码   ( ) USDT     │   provider 单选，下单时锁定
│  [      购买 ¥5000      ]    │   Primary
│  支付后自动入库，可在资产库下载 │   caption
└──────────────────────────────┘
```

> ✅裁决（M8）：本页**删除 credits_pack 变体，只留 nail_pack**——credits 充值为登录态高频流，在 `/me/wallet` 就地完成全流程（§3.9 / INTERACTION §3.1）；`/buy` 只承载对外营销的 nail_pack 直链。

- **核心元素**：`GET /v1/products/:id` 构建时拉取（Product{id, kind, price, currency, asset_ref?, grant_spec, purchasable}）。单变体 `nail_pack`：
  - 内容物清单（**认知原子论文档集（数份 md）+ manifest.json**，IP 边界事实引 PRICING §5——theory_formal/ 与 warehouse/ 均不入包故**不出现在清单**）；manifest 预览折叠块（等宽，只读）；「永久可重下 · 不退款（退款走邮件人工）」诚实条款行。<!-- ✅站主澄清 2026-06-11: 包内容物=认知原子论 md 文档集 -->
  - **支付轨单选**：`provider ∈ {wechat_vmq, usdt_btcpay}` 在**下单时锁定**（api_spec §2 `POST /v1/orders` provider 必传），UI 文案「微信扫码 / USDT」。
  - 购买 = `POST /v1/orders {product_id, provider}`（Idempotency-Key）→ `201 Order{order_no, pay_info…}` → 跳 `/pay/[orderNo]`。
- **状态变体**：未登录点购买 → /login?next=；`purchasable=false` 或 `ProductDelisted` → 价格区替换「该商品当前不可购买」；下单错误按 §5（`ProviderUnavailable` 503 →「通道暂不可用，请稍后重新下单」；`ErrAmountSlotExhausted` → 稍后重试）。USDT 选中时缓冲提示行：「USDT 按固定汇率 1 USDT = ¥6 计，应付金额含唯一识别尾数」。
- **空态**：构建回退占位（同 landing）。
- **文案基调**：定价页诚实优先——不退款、固定汇率、永久可重下全部明示；不用倒计时/库存焦虑等促销暗纹。

### 3.6 ⑥ `/pay/[orderNo]` 统一收银台

```
微信轨                                USDT 轨
┌──────────────────────────────┐  ┌──────────────────────────────┐
│ 订单 WB2026…（等宽）  剩 04:37 │  │ 订单 WB2026…（等宽）  剩 29:12 │
│ ┌──────────────────────────┐ │  │                              │
│ │                          │ │  │   应付 100.000123 USDT       │
│ │      ▦▦ 二维码大图 ▦▦     │ │  │   （等宽大数 + [复制]）       │
│ │      （payUrl 渲染）      │ │  │                              │
│ │                          │ │  │  [ 前往 BTCPay 支付页 ↗ ]    │
│ └──────────────────────────┘ │  │  （checkoutLink 新窗口打开）  │
│   应付 ¥600.01               │  │                              │
│   ⚠ 请精确支付此金额          │  │  ⚠ 请按此金额精确转账，        │
│   实付金额与标价可能相差几分钱， │  │    尾数用于识别你的订单        │
│   用于识别你的订单。           │  │                              │
│   多付或少付都无法自动入账。    │  │                              │
├──────────────────────────────┤  ├──────────────────────────────┤
│ ◌ 等待支付中…（轮询指示器）    │  │ ◌ 等待支付中…                 │
└──────────────────────────────┘  └──────────────────────────────┘
```

- **核心元素**（provider 已在下单时锁定，本页**无切换轨道入口**）：
  - **微信轨**（payment_integration_spec §1.1）：`pay_info.qr`（payUrl 字符串）由前端轻量 QR 库渲染为大图（≥240px）；**`pay_info.pay_amount` 显著展示**——金额位以 `pay_amount` 为唯一真相（✅裁决 B1：应付额单源=`pay_info.pay_amount`，CNY 轨=V免签 `reallyPrice`；可能 ≠ 标价 N，V免签服务端并发错位最大约 ±0.09），下方 `--ws-warning` 警示块：「请精确支付此金额——实付金额与标价可能相差几分钱（并发错位最大约 ±0.09），用于识别你的订单；多付或少付都无法自动入账」（✅裁决 C：「一分钱」措辞作废）。`pay_info.is_auto=1` 时警示升级：「扫码后需手动输入金额，请务必输入 ¥xxx.xx」。倒计时 = `pay_info.expires_at`（V免签 `timeOut`，默认 5min），等宽，<60s 转 `--ws-warning`。
  - **USDT 轨**（§2.2）：应付金额 = `pay_info.pay_amount`（base+δ，**6 位小数全量展示** + 复制按钮，✅裁决 B1：不取 `order.amount`——amount 是不含尾差的标价）；主 CTA「前往 BTCPay 支付页 ↗」新窗口打开 `pay_info.checkout_link`（BTCPay 托管收银台）；尾数警示同型；倒计时 30min（`expirationMinutes`）。
  - **底部支付状态轮询指示器**：`GET /v1/orders/:order_no` 3s 轮询（**本页失焦不暂停**，FRONTEND_TECH_DESIGN §6；placed 态响应含 `pay_info` 透传，硬刷新可恢复二维码/checkout_link ✅裁决 B1）。态文案：`placed`→「◌ 等待支付中…」；`paid`→「● 已收到付款，正在入账…」（`--ws-info` 点 pulse ✅裁决 C：对齐 INTERACTION §3.2，继续轮到 fulfilled，10min 封顶）；`fulfilled`→ 成功态整页替换：「已完成」+ 按商品类型跳转 CTA（credits_pack→「查看钱包余额」/me/wallet；nail_pack→「去资产库下载」/library）。
- **状态变体**：
  - **本地倒计时归零（先于服务端 expired，✅裁决 M6：INTERACTION §3.2 版胜出）**：只以遮罩盖住 QR/支付链接（防「无订单转账」，payment_integration_spec P4）+ 文案「支付窗口已结束，请勿再付款；如已付款请联系站主」，**继续轮询**；服务端状态是唯一真相，本地归零不做状态翻转。
  - **expired**（服务端 status=expired 落定后）→ 整页替换：`--ws-ink-faint` 大图标 + 「订单已过期，二维码已失效」+ Primary「重新下单」（**仅此刻出现** ✅裁决 M6；回 /buy/[productId] 或 /me/wallet 充值区重新走下单链——金额尾数会重新分配，**不复用旧码**）+ caption「如果你已在过期后付款，款项不会丢失——请邮件联系站主人工核对」。
  - paid 卡在入账（10min 封顶后）→ 指示器转 warning：「入账延迟，可留在本页等待或稍后在订单页查看」。
- **空态**：`ErrNotFound` → 404 变体。
- **文案基调**：钱的页面零隐喻、零修饰——金额、警示、倒计时三件事讲清楚。警示文案解释**为什么**（识别订单），用户才会照做。

### 3.7 ⑦ `/library` 买家资产库

```
┌──────────────────────────────────────────────────────┐
│  资产库                                               │  H1
│ ┌──────────────────────────────────────────────────┐ │
│ │ ▣ 成套钉装文件包             [说明文档补充中] chip │ │  友好标题主行
│ │   独立工坊理论 · 一次买断，载入自己的 agent 无限用 │ │  定位句(仅 nail_pack)
│ │   nail_packs/…tar.gz（等宽次行）                  │ │
│ │   入库于 2026-06-09                               │ │
│ │   ▸ 内容物清单（行内展开，不跳销售页）             │ │  nail_pack 才有
│ │                                  [   下 载   ]   │ │  accent 变体按钮(7态)
│ ├──────────────────────────────────────────────────┤ │
│ │ ▣ blocker-list                （doc 完整,无 chip） │ │
│ │   assets/blocker-list.tar.gz                      │ │
│ │   入库于 2026-05-30                               │ │
│ │                                  [ 准备中… ◌ ]   │ │  preparing 态
│ └──────────────────────────────────────────────────┘ │
└──────────────────────────────────────────────────────┘
```

- **核心元素**：`GET /me/library`（items: `{asset_ref, granted_at}`，v0.2 **无技能名**——`source_skill_name` 已删，P1 由 BFF 关联）。卡片主行 = **友好标题**（✅R3-UX1：前端 `catalog.libraryItemView(asset_ref)` 单源映射——nail_pack 形 ref → 商品名「成套钉装文件包」+ 定位句 `NAIL_PACK_POSITIONING`「独立工坊理论 · 一次买断，载入自己的 agent 无限用」+ **内容物清单行内 `<details>` 展开**（`NAIL_PACK_CONTENTS` 单源，与商品页共用）；其余取 ref 末段文件名去扩展名）；asset_ref 降为次行等宽小字（仍是权威标识）。原「主标识 = 裸 asset_ref」呈现作废——用户实测反馈「资产看不到详情」；原「查看内容物 → 跳 /buy 销售页」作废——已购资产跳销售页错位（✅站主反馈 2026-06-12：包 = 独立工坊理论，一次性买断内容商品，不是软件服务）。`doc_status` chip：`complete` 不显 chip；`pending` 显 `--ws-warning` chip「说明文档补充中」+ tooltip「文件包可正常使用，说明文档稍后自动补齐」（水铁律：doc 缺失**从不阻塞下载**）。
- **下载按钮 7 态视觉**（`useAssetDownload(asset_ref)` hook；态名 = INTERACTION §4.1 hook 枚举 ✅裁决 C；状态机权威 = SYSTEM_DESIGN 水域 §3-4；端点 `GET /v1/assets/:asset_ref/download`）：

| 态（hook 枚举） | 触发 | 按钮视觉 | 文案 |
|---|---|---|---|
| idle | 初始 | Wind（accent 变体）按钮可点 | 下载 |
| requesting / downloading / done | 首调在途 / `200 {signed_url}` 触发浏览器下载 / 已触发 | 按钮 loading → 短暂 success 态（done，2s）后回 idle | 已开始下载 |
| preparing | `202 DownloadPending` + Retry-After 自动轮询（3s 指数至 30s） | 禁用 + accent hairline 加载条 | 准备中… |
| denied | `403 AssetNotEntitled` | 禁用 + error 字色 + **购买入口**（✅裁决 C：INTERACTION 版——按钮态而非 toast 兜底） | 当前账号没有这个文件的下载权益 |
| gone | `410 AssetGone` | 禁用灰 + error chip（不渲染重试） | 已下架，下载已停止 |
| unavailable | `503 ObjectStoreUnavailable` 退避自动重试 | 禁用 + warning 点 pulse | 暂不可用，自动重试中 |
| timeout | preparing 总时长 5min 封顶 | 回可点，warning 字色 | 准备超时，点击重试 |

  - 签名 URL 过期**不设独立态**：静默重签 = 重入 trigger 重调端点，**无任何 UI 变化**（INTERACTION §4.1「过期 URL 静默重签」；原 `stopped/retrying/expired-resign` 命名作废 ✅裁决 C）。
- **状态变体**：列表 cursor 无限滚动；加载中 = 卡片骨架 shimmer ×3。
- **空态**：「资产库还是空的」+ 双出口：Secondary「去锻造」(/forge) · Ghost「看看成套包」(/buy/[productId])。
- **文案基调**：「入库」「下架」「补充中」——仓储词系，不用「购买记录」交易词系（交易在订单页）。

### 3.8 ⑧ `/me` Dashboard

```
┌──────────────────────────────────────────────────────┐
│  总览                                                 │
│ ┌───────────────┐ ┌────────────────────────────────┐ │
│ │ 可用余额        │ │ 最近炉次                        │ │
│ │ 12,500c        │ │ …01HX9A2K [锻造中]   3min 前   │ │
│ │ ⬡ 首锻免费 ×1  │ │ …01HX7Q4D [已锻成] csv清洗 昨天│ │
│ │ [充值] [明细]   │ │              全部炉次 →        │ │
│ └───────────────┘ └────────────────────────────────┘ │
│ ┌───────────────┐ ┌────────────────────────────────┐ │
│ │ 资产            │ │ 最近订单                        │ │
│ │ 3 件            │ │ ◦ WB2026… fulfilled ¥600       │ │
│ │   去资产库 →    │ │ ◦ WB2026… placed   ¥5000      │ │
│ └───────────────┘ │              全部订单 →         │ │
│                   └────────────────────────────────┘ │
└──────────────────────────────────────────────────────┘
```

- **核心元素**：`GET /me/dashboard`（`{wallet:{balance,available}, recent_jobs[], recent_orders[], library_count}`）一次取四区：余额卡（等宽大数 + free_forge_quota 徽章 + 充值/明细入口）、最近炉次（≤3 条，复用工作台卡片）、最近订单（≤3 条）、资产数。四区皆是**入口**，本页不承载操作。
- **状态变体（降级态）**：某下游降级时（SYSTEM_DESIGN 水域 §4 `degraded:[svc]` 语义）对应分区**灰显不阻塞**——区块保留布局，内容替换为 `--ws-ink-faint`「该分区暂时不可用」，其余分区照常。**绝不整页报错**。（注意：api_spec §7.1 dashboard read model 未列 degraded 字段 wire 形态，落地以 BFF 实际响应为准——见文末开口。）
- **空态**：各分区独立空态一行字（「还没有炉次」「还没有订单」「资产库是空的」）+ 各自入口。
- **文案基调**：纯仪表盘，名词短语为主，零句子。

### 3.9 ⑨ `/me/wallet` 钱包

```
┌──────────────────────────────────────────────────────┐
│  钱包                                                 │
│ ┌──────────────────────────────────────────────────┐ │
│ │  可用 12,500c        预留 500c     [⬡ 首锻免费 ×1] │ │
│ │  ≈ ¥125.00（caption）                             │ │
│ └──────────────────────────────────────────────────┘ │
│  充值（就地完成全流程）                                 │
│ ┌────────┐ ┌────────┐ ┌────────┐                     │
│ │ ¥100   │ │ ¥600   │ │ ¥1000  │                     │  三档卡，选中
│ │10,000c │ │75,000c │ │153,846c│                     │  --ws-accent 边
│ │ 原价   │ │ 8折    │ │ 6.5折  │                     │
│ └────────┘ └────────┘ └────────┘                     │
│  支付方式   [● 微信支付]  [○ USDT-TRON]               │  provider 双卡
│  [           充值 ¥600            ]                  │  Primary → POST /v1/orders
│                                                      │
│  流水                                                 │
│ ┌──────────────────────────────────────────────────┐ │
│ │ −500c   锻造扣费   fj_01HX…     06-10 14:22       │ │  等宽对齐
│ │ +75,000c 充值到账  WB2026…      06-09 09:01       │ │
│ │ …（滚动到底自动加载）                               │ │
│ └──────────────────────────────────────────────────┘ │
└──────────────────────────────────────────────────────┘
```

- **核心元素**：余额卡（`GET /me/wallet` → `{balance, reserved, available, free_forge_quota}`；主数 = available 等宽大数，reserved 次要展示 + tooltip「锻造进行中预留的金额」；quota 徽章同顶栏）；**充值区——就地完成全流程**（✅裁决 M8：INTERACTION §3.1 版胜出，原「三 pill 链 /buy」作废）：三档卡（PRICING §1：¥100=10,000c 原价 / ¥600=75,000c 8折 / ¥1000=153,846c 6.5折，展示到账 credits/等效单价/可锻次数，选中卡 `--ws-accent` 边框）+ provider 双卡（微信支付 / USDT-TRON，默认微信，选中态 `--ws-accent` 边框）+ Primary「充值 ¥N」= `POST /v1/orders {product_id, provider}`（Idempotency-Key）→ `201` → 跳 `/pay/[orderNo]`（状态机与错误分支 = INTERACTION §3.1）；ledger 无限滚动列表（`GET /me/wallet/ledger`，cursor 分页 `{items:[{delta, reason, ref_no, at}], cursor?}`；delta 正负号 + 等宽右对齐，reason 映射中文词表：锻造扣费/充值到账/锻造释放…，ref_no 等宽截断）。充值轮询期间余额 5s 刷新（FRONTEND_TECH_DESIGN §6）。
- **状态变体**：流水加载骨架 = 三行 shimmer；分页错误 → 列表尾「加载失败，点击重试」。
- **空态**：「还没有流水。充值或开始第一炉后，这里会记下每一笔」。
- **文案基调**：账本词系——「到账」「扣费」「预留」「释放」；金额中性色（§1.6），不渲染盈亏情绪。

### 3.10 ⑩ `/me/skills` 我的技能（owner 库）

```
┌──────────────────────────────────────────────────────┐
│  我的技能                                              │
│ ┌──────────────────────────────────────────────────┐ │
│ │ 「csv 清洗钉」  v1.0（等宽）                        │ │
│ │  锻成于 2026-06-09        [说明文档补充中] chip?    │ │
│ │                                  [   下 载   ]    │ │  accent 变体按钮
│ ├──────────────────────────────────────────────────┤ │
│ │ 「日志归并工具」 v1.2                               │ │
│ │  锻成于 2026-06-10                  [   下 载   ]  │ │
│ └──────────────────────────────────────────────────┘ │
└──────────────────────────────────────────────────────┘
```

- **核心元素**：`GET /me/skills`（items: `{id, name, version, publish_state, list_price, doc_status*, created_at}`；list_price 为 wire 形补齐，**v0.2 不渲染** ✅裁决 C；*doc_status 落 /me 读模型为水域既定，wire 以实际响应为准）。卡片：name + version（等宽）+ 锻成时间 + doc_status chip（同 3.7 语义）。下载走 **owner 路径** `GET /me/skills/:id/download`（凭所有权签 URL，**永不 202**——owner 无 grant 在途，水域 §3）。按钮态集为 INTERACTION §4.2 owner 枚举（✅裁决 C 态名对齐）：idle / requesting / downloading / done / notfound（404「文件缺失，请联系站主」error）/ unavailable(503 退避) / timeout；过期 URL 静默重签；无 preparing/gone。
- **范围闸**：`publish_state` 仅作数据保留，**不渲染 publish/unpublish 任何入口**（P2）。
- **状态变体**：无限滚动 + 骨架同前。
- **空态**：「还没有锻成的技能」+ Primary「去锻造」。
- **文案基调**：「锻成于」而非「创建于」——技能是锻出来的。

### 3.11 ⑪ `/me/orders` 订单 + `/me/settings` 设置

```
/me/orders                            /me/settings
┌────────────────────────────────┐  ┌────────────────────────────┐
│  订单                           │  │  设置                       │
│ ┌────────────────────────────┐ │  │  修改密码                   │
│ │ WB2026…  credits_pack      │ │  │  旧密码 [____________]      │
│ │ ¥600  ● fulfilled  06-09   │ │  │  新密码 [____________]      │
│ ├────────────────────────────┤ │  │  [ 保存新密码 ]  Secondary  │
│ │ WB2026…  nail_pack         │ │  │  改密后所有设备需重新登录     │
│ │ ¥5000 ◌ placed → 去支付    │ │  ├────────────────────────────┤
│ ├────────────────────────────┤ │  │  退出登录                   │
│ │ WB2026…  credits_pack      │ │  │  [ 登出 ]  Ghost(error字)   │
│ │ ¥100  ○ expired    06-01   │ │  └────────────────────────────┘
│ └────────────────────────────┘ │
└────────────────────────────────┘
```

- **/me/orders 核心元素**：`GET /me/orders`（items: `{order_no, kind, status, amount, at}`，无限滚动）。状态 chip 四态：`placed`（`--ws-info` ◌「待支付」+ 行内「去支付 →」链 `/pay/[orderNo]`）/ `paid`（info pulse「入账中」）/ `fulfilled`（success「已完成」）/ `expired`（muted「已过期」）。行点击 → `GET /me/orders/:order_no` 详情浮层（金额/商品快照/时间，只读）。空态：「还没有订单」。
  - placed 单回到收银台：`GET /v1/orders/:order_no` placed 态响应**含 `pay_info` 透传**（✅裁决 B1，文末开口 #3 已收口），刷新后二维码/checkout_link 可恢复，无需 Query 缓存兜底。
- **/me/settings 核心元素**：改密表单（旧密码 + 新密码 + zod 强度校验）→ `POST /v1/auth/password/change`；成功后**全 refresh family 吊销**（api_spec §1.1 O10）——UI 必须预告：「保存后所有设备将退出登录，需要用新密码重新登录」，成功 toast 后跳 /login。旧密码错 → `AuthFailed` 表单内联错误。登出 = `POST /v1/auth/logout {refresh}`（无视结果）→ 清两处 → 跳 `/`。**无邮箱/头像/注销等设置项**（v0.2 账号生命周期仅改密，找回走站主人工）。
- **文案基调**：设置页是后果敏感区——改密的「全设备退出」后果**先说后做**。

### 3.12 ⑫ `/reset` 忘记密码 · 邮箱两步找回页（公开页 · ✅裁决 M5 + R2-3 改版 2026-06-11）

```
┌────────────────────────────────────┐
│            ◆ windborne             │
│   ┌──────────────────────────────┐ │
│   │  找回密码                     │ │  H1
│   │  ① 注册邮箱                   │ │
│   │  [____________________]      │ │
│   │  [      发送重置码       ]    │ │  Primary
│   │  ⬡ 如果该邮箱已注册，重置码…  │ │  sent 后 info 条
│   │  ──────────────────────────  │ │  hairline 分隔
│   │  ② 重置码                     │ │
│   │  [____________________]      │ │
│   │  新密码                       │ │
│   │  [____________________]      │ │
│   │  [       重置密码        ]    │ │  Primary
│   │                               │ │
│   │  收不到邮件？联系站主          │ │  次级 mailto
│   └──────────────────────────────┘ │
└────────────────────────────────────┘
```

- **核心元素**：单卡两段（同 §3.2 布局，max-width 400px，无 tab 无营销内容）。**第一步**：注册邮箱输入 + 「发送重置码」→ `POST /v1/auth/password/forgot {provider_uid}`（恒 200 防枚举，重置码 SMTP 发信，TTL 30min 单次，SECURITY_DESIGN S11.2）。**第二步**：`one_time_token` + 新密码（zod 10-256，同 INTERACTION §1.1 password 规则）→ `POST /v1/auth/password/reset`。已有重置码的用户（含 operator 兜底签发）可跳过第一步直接填第二步。
- **状态变体**：第一步 sent → info 条「如果该邮箱已注册，重置码已发送（30 分钟内有效），请查收邮件」（**同形提示防枚举**，60s 冷却重发）。第二步成功 `200 {}` → 成功 toast「密码已重置，请用新密码登录」→ 跳 `/login`（后端已吊销全部 refresh family，不自动登录）；`AuthFailed`（token 无效/过期/已用）→ 表单顶错误条「重置码无效或已过期，请重新发送或联系站主」；`ValidationError` → 字段就地错。
- **空态**：无。
- **文案基调**：工具页零修饰。卡底次级文案「收不到邮件或遇到其他问题？请联系站主」mailto（2026-06-13 裁决取消手机号后无手机号账号场景，H1 联系出口单源 `lib/site.ts`）。交互状态机 = INTERACTION §1.6。
- **入口（✅裁决 R2-1，2026-06-11 补）**：§3.2 登录页密码 tab 表单底部挂「忘记密码？用重置码找回 →」文字链（次级视觉，同「注册 →」样式）指向 `/reset`。此前两页互不可达——可达性缺口收口。

---

## §4 反馈与状态系统

### 4.1 Toast 规则（Radix Toast，右上堆叠，≤3 条）

| 类型 | 视觉 | 时长 | 用途边界 |
|---|---|---|---|
| 成功 | `--ws-success` 左边线 + `--ws-paper` 底 + hairline 边 | 3s 自动消失 | 跨页动作的确认（已开始下载/已登出/密码已修改）。**页面内已有终态展示的（done/fulfilled）不再弹 toast** |
| 错误 | `--ws-error` 左边线 | 6s 或手动关，可带一个动作按钮 | 异步/后台动作失败（轮询请求连续失败、下载兜底错误）。**表单错误一律内联，不进 toast** |
| info | `--ws-info` 左边线 | 4s | 降级提示（首免被占用按 500c 计）、复制成功这类轻确认 |

补充纪律：同 code 的错误 toast 去重（轮询失败不刷屏）；toast 文案 = §5 对照表文案，一处维护（`lib/errors.ts`）。

### 4.2 Loading 骨架（纸面 shimmer）

- 骨架块底色 `--ws-paper-2`，shimmer 高光带 = `--ws-paper-2` → `--ws-line-soft` → `--ws-paper-2` 线性渐变横扫（1.6s 循环，K4）——**纸面内的微光**，禁用白色强高光。
- 形态对位：列表 = 卡片形骨架 ×3；大数 = 单条短骨架；按钮内 loading = accent hairline 加载条（§1.4），不用 spinner 圆圈（全站无 spinner，旋转图形不属风隐词汇）。
- 首屏数据未到时**先画布局再填数**：区块框架即时渲染，数据位骨架。

### 4.3 错误页

- **404**（not-found.tsx）：居中 hairline 断开图形（一条 `--ws-line` 线在中点断开）+「这里没有东西——风把它吹走了」+ Secondary「回首页」/已登录「回工作台」。
- **全局 error boundary**（error.tsx）：「主控台遇到了一个意外错误」+ Secondary「重试」（reset()）+ Ghost「回首页」。**不展示堆栈/内部细节**（对齐 api_spec §0.1：500 不外泄内部信息）。
- AuthGuard 静默 refresh 失败不算错误页：直接跳 `/login?next=`，无中间报错闪烁。

### 4.4 确认弹窗：仅用于 abandon

全站唯一确认弹窗 = `/forge/[id]` 的「放弃本次锻造」（Radix AlertDialog，`--ws-paper` 底 + hairline 边 + `--ws-shadow-lg` + `--ws-radius-md`）：

> 标题「放弃这一炉？」· 正文「锻造将立即终止。进行中的炉次放弃后不会扣费。」· [继续锻造]（Secondary，默认焦点）· [放弃]（Danger）

其余一切操作（下载/充值/下单/登出/改密）**不加确认弹窗**——下单有收银台兜底、改密有表单预告、其余皆可逆或幂等。弹窗是打断，打断只配给不可逆的进行中工作。

---

## §5 文案基调表

### 5.1 总基调：克制工程语 + 轻风系隐喻

| 规则 | 用 | 不用 |
|---|---|---|
| 核心动词 | **锻造**、锻成、入库、到账、沉淀 | 生成、创建、AI 创作、购买成功 |
| 计量单位 | 炉次（一次锻造）、c（credits）、¥ | 任务、job、次数券 |
| 时长预期 | 「分钟级的深活」「它在真的干活」 | 「马上就好」「秒出」 |
| 语气 | 协作式陈述（设计系统反模式：禁命令式）：「可以离开此页，结果会留在这里」 | 「请勿关闭页面！」 |
| 失败定性 | 先定性、再安抚计费、再给出口：「失败 · 未扣费 · 回工作台再试」 | 道歉堆叠、「哎呀出错啦」卖萌 |
| 隐喻浓度 | 每页 ≤1 处风系隐喻，且不出现在金额/错误/法务文案中 | 满屏世界观词汇 |
| Emoji | 不用（设计系统禁区） | — |

### 5.2 关键错误码 → 用户文案对照（**全站错误文案唯一定稿表** · `lib/errors.ts` 实现源）

> ✅裁决（M7）：本表为全站用户文案**单源**——INTERACTION_SPEC §0.2 不再自带文案列，只维护 `code → 动作建议/重试语义`。称谓全站统一「**站主**」。表结构 = `code → {文案, 动作建议}`；HTTP 载体见 api_spec §0.1（code 是分支真相）。toast/内联的选择按 §4.1 纪律。

| # | code (HTTP) | 触发面 | 定稿用户文案 | 动作 |
|---|---|---|---|---|
| 1 | `ErrInsufficient` (402) | 提交锻造 | 余额不足——本次锻造需 500c（¥5） | [去充值] → /me/wallet |
| 2 | `ErrTokenBudgetExceeded` (422) | 提交锻造 | 这个意图太大了，超出单炉预算。请精简描述，或拆成几炉分开锻 | 留在表单，内联 |
| 4 | `TooManyActiveSessions` (429) | 提交锻造 | 同时进行的炉次已达上限——等当前的锻完再开新炉 | [查看进行中的炉次] |
| 5 | `ForgeQueueSaturated` (503) | 提交锻造 | 锻造队列已满，稍后再试。你没有被扣费 | 内联 + 重试 |
| 6 | `AuthFailed` (401/423) | 登录/改密 | 账号或凭证不正确（**统一文案**：不泄露账号存在性；登录锁定 423 同此文案，S6） | 内联 |
| 7 | `IdentityConflict` (409) | 注册/绑定 | 该身份已绑定其他账号 | [去登录] |
| 8 | `DownloadPending` (202) | 买家下载 | **非错误**：按钮态「准备中…」，按 Retry-After 自动轮询 | 不弹 toast |
| 9 | `AssetNotEntitled` (403) | 买家下载 | 当前账号没有这个文件的下载权益 | 按钮转 denied 态 + 购买入口（✅裁决 C：INTERACTION 版） |
| 10 | `AssetGone` (410) | 买家下载 | 下载已停止——该文件已不可用，你的权益仍在，请联系站主恢复（✅裁决 M7：采纳 INTERACTION 措辞） | 按钮转 gone 态 + [联系站主] |
| 11 | `ProviderUnavailable` (503) | 下单 | 支付通道暂时不可用，本次下单未生效——请稍后重新下单 | [重试下单] |
| 12 | `ErrAmountSlotExhausted` (503) | 下单 | 这个金额档位现在有点拥挤，请稍等片刻再下单 | [稍后重试] |
| 13 | `ValidationError` (400) | 各表单 | 默认「请求内容不合法」；子码细化：`INTENT_REQUIRED`「先写下你的意图」· `INTENT_TOO_LONG`「意图描述超过 4000 字上限」· `UPLOAD_NOT_SUPPORTED`「不支持的文件类型或文件过大（单文件 ≤5MiB）」（v0.7：附件上传已开放，此为类型/大小越界文案） | 内联到对应字段 |
| 16 | `ClarifyTurnStale` / `ForgeSessionClosed` (409) | 提交澄清回答 | 「该澄清已更新，正在刷新」/「锻造状态已变更」（v0.7 clarify，refetch 取最新态） | toast + refetch |
| 14 | 限流 429（gateway，无业务 code） | 任意 | 操作太频繁了，请稍候再试（有 Retry-After 时显示秒数） | 自动退避 |
| 15 | 网络错误（fetch 失败/超时，无响应体） | 任意 | 网络不稳，没能联系上主控台——检查连接后重试 | [重试]；轮询场景静默退避，连续 3 次失败才提示 |

> 原 #3 `ErrNoFreeQuota` 行**已删除**（✅裁决 M7）：该码为 internal，前端不直收、无触发机制（服务端首免竞态自动降级付费预留）；quota 的 UI 反馈以 INTERACTION_SPEC §2.6（invalidate `['wallet']` + done 时「已使用首锻免费额度」toast）为准。编号保留空位不重排，外部引用（如 #14 gateway 429）不受影响。

补充两条**非错误码**的高频定稿文案（与上表同源维护）：

- 锻造 `failed` 终态安抚：「本次锻造失败：{fail_reason}。未扣除任何 credits，免费额度也未消耗。」（v0.7 新增 fail_reason `clarify_timeout`→「澄清超时未回答，本次锻造已取消（未扣费）」，单源 timeline.ts `FAIL_REASON_TEXT`）。
- doc_status=pending chip：「说明文档补充中」+ tooltip「文件包可正常使用，文档补齐后自动更新」。

---

## 附：已识别开口（不阻塞 v0.2 UI 实现，移交后端/读模型确认；与 INTERACTION_SPEC 附录 B、OPEN_ISSUES §6 同步维护）

1. **/me/library 与 /me/skills 的 `doc_status` wire 字段**：SYSTEM_DESIGN 水域 §2 钉死 doc_status 落 /me/* 读模型，但 api_spec §4 `/internal/entitlements` 与 §7.1 `/me/library` 的 items 形未列该字段。chip 设计按水域语义出图，wire 补齐前 chip 隐藏（缺字段 = 不显示，不猜）。**后端 codegen 时落**（OPEN_ISSUES §6.1）。
2. **后端 P1 建议：`/internal/forge-jobs` items 补 `brief_excerpt` 字段**（✅裁决 M3 登记）：历史炉次卡片当前以炉次短码（`…`+末 8 位（R1-1 修订: uuid_v7 前缀同日趋同，取随机尾段；R1.5-F6 前缀省略号示意尾段））为主标识，补齐后可显示意图摘要（OPEN_ISSUES §6.2）。
3. ~~收银台刷新后的 `pay_info` 来源~~ **已收口 ✅**（2026-06-11 B1-B3）：`GET /v1/orders/:order_no` placed 态响应含 `pay_info` 透传（形 `{pay_amount, qr?|checkout_link?, is_auto?, expires_at}`，api_spec §2）；下单时存入 `orders.pay_info` jsonb（migration_plan §2.2）；组装 = payment_integration_spec §1.7/§2.2。
4. **dashboard `degraded:[svc]` wire 形态**：水域 §4 给了语义，api_spec §7.1 未给字段形；分区灰显逻辑按「对应数据键缺失/标记降级」实现，形态以 BFF 实际响应为准（codegen 时定，OPEN_ISSUES §6.4）。
5. **五器官色映射——P2 暗色主题备选（2026-06-11 换肤裁决 K5 降级登记）**：原六节点器官色对位（语界枢 #2DD4BF 风青·解析 / 炽心核 #F59E0B 琥珀·锻造 / 影澜轩 #EC4899 洋红·审查 / 序律腺 #60A5FA 秩序蓝·成文 / 星空座 #A78BFA 星紫·沉淀，排队 #1A3A4A 中性灰）自本批裁决起退出亮色主题，**仅作 P2 暗色主题备选**封存于此；v0.2 时间轴一律 §1.5 单色态射（navy/accent/line），任何组件不得引用器官色。
