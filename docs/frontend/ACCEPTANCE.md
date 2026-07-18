# 前端验收清单 (FRONTEND ACCEPTANCE) · v0.2

> 产出: 2026-06-11 · 验收人: 主 agent（质量与验收角色）；开发: 前端子 agent。
> 验收基准 = UX_DESIGN + INTERACTION_SPEC + FRONTEND_TECH_DESIGN §9 范围闸。
> **分离纪律**: 前端开发只允许改 `web/**` 与 `docs/frontend/**`；后端由其他 agent 并行开发，`docs/`(其余)/`platform/`/`backend/` 一律只读。
> 外部依赖授权: 站主已批准引用外部服务/库（QR 渲染库、MSW 等 npm 依赖可加；CDN/webfont 仍受反 slop 红线约束——零 webfont 维持）。
> 后端未就绪期间，功能验收一律在 **mock 模式**（MSW 拦截层）下进行；真后端联调属后续集成阶段。

## A. 横切硬闸（任一不过 = 验收失败）

- [ ] A1 `npx tsc --noEmit` 0 错误；`next build` 全路由通过
- [ ] A2 `vitest run` 全绿（lib 核心单测见 C 节）
- [ ] A3 旧深空 token 零残留；`#`/oklch 色值字面量只出现在 globals.css
- [ ] A4 反 slop 六红线（紫渐变/emoji 图标/Inter/大圆角彩边/多彩并置/霓虹辉光）grep+目检全过
- [ ] A5 mock 模式一键启动（`NEXT_PUBLIC_MOCK=1 npm run dev`），全部页面可走通主流程，控制台无未捕获错误
- [ ] A6 范围闸：无微信登录入口/无 SSE/无 clarify UI/无 publish 入口/无推荐位（FRONTEND_TECH_DESIGN §9）

## B. 逐页功能验收（mock 模式目检 + 交互走查）

| # | 页面 | 验收点 |
|---|---|---|
| B1 | `/` landing | 纸面 hero+经纬底纹+fadeUp；价值阶梯三卡；五域静态流程（蓝紫单色）；CTA 跳注册 |
| B2 | `/register` `/login` | 双 tab（密码/TronLink）；zod 内联错误；成功跳 next；锁定/失败统一 AuthFailed 文案；注册送首免提示 |
| B3 | `/reset` | token+新密码两输入；成功跳登录；无效 token 文案 |
| B4 | `/forge` 工作台 | 4000 字计数；首免徽章(quota>0)；按钮报价 500c/免费；402→充值弹层+草稿 sessionStorage 保全；422/429/503 内联错误；历史炉次短码列表无限滚动 |
| B5 | `/forge/[id]` | 六节点时间轴（navy 实心/accent 脉动/line 空心）随 mock 状态推进；estimated_wait；abandon AlertDialog 乐观更新；done（manifest 名+下载 CTA+doc pending chip）/failed（8 值文案+不扣费说明）/rejected 三终态 |
| B6 | `/me/wallet` | 余额大数 mono；首免徽章；三档卡+折扣标注；provider 双卡（选中=accent 边框无风晕）；下单→跳收银台；503 重新下单（换幂等键）；ledger 无限滚动 |
| B7 | `/pay/[orderNo]` | 微信轨：QR **真渲染**（pay_amount）+「请精确支付此金额」+「可能相差几分钱」+倒计时；USDT 轨：6dp 金额+checkout 新窗+返回 refetch；3s 轮询（失焦不停）；本地归零仅遮罩；服务端 expired 才出重新下单；paid→fulfilled→按 kind 跳转 |
| B8 | `/buy/[productId]` | 仅 nail_pack 变体（内容物/manifest 折叠）；下单 provider 选择 |
| B9 | `/library` | 7 态下载按钮全态可达（mock 注入 202/403/410/503/过期重签）；doc_status chip |
| B10 | `/me` dashboard | 四区；降级灰显不阻塞（mock 注入部分键缺失） |
| B11 | `/me/skills` | owner 下载（无 202）；doc chip；空态 CTA |
| B12 | `/me/orders` | 四态 chip；placed→去支付；详情浮层 |
| B13 | `/me/settings` | 改密成功→强制重登（清 token 跳登录） |
| B14 | 顶栏+移动端 | 余额徽章实时失效更新；≤768px 折叠抽屉可用；头像菜单（登出） |

## C. lib 核心单测（vitest，子 agent 交付）

- [ ] C1 `refreshOnce` 单飞行：同标签并发 N 请求只轮换一次；跨标签由 Web Locks 串行且不触发 reuse；全局 SessionBootstrap 在公共页可恢复；refresh 401→清 store，503/网络错保留 token
- [ ] C2 `ApiError` 解析与 `errorView` 映射：O4 全码覆盖快照
- [ ] C3 `useIdempotentMutation`：重试同键、`resetIntent` 换键
- [ ] C4 `useAssetDownload` 状态机：202(Retry-After 指数)→200/403/410/503/timeout/过期重签 七态转移
- [ ] C5 `timeline.ts` 六节点映射：status/phase→节点 index/色 token 快照
- [ ] C6 format/catalog 纯函数

## D. mock 层验收（MSW）

- [ ] D1 handlers 覆盖前端用到的全部端点（api_spec 形逐字：分页 cursor/202+Retry-After/错误体 {error:{code,...}}）
- [ ] D2 场景注入：forge 状态推进时间线、支付 placed→paid→fulfilled、下载 7 态、登录 401/锁定、配额耗尽
- [ ] D3 仅 `NEXT_PUBLIC_MOCK=1` 时启用，生产构建零引入
- [ ] D4 fixture 数据与 lib/api/types.ts DTO 同形（snake_case）

## E. 验收记录

| 轮次 | 日期 | 结果 | 问题清单 |
|---|---|---|---|
| R1 | 2026-06-11 | **通过 ✅**（含 2 项发现，均已闭环） | 见下 |

**R1 详情**（验收人=主 agent，独立复跑+preview 目检）：
- **硬闸**: A1 tsc 0 错误+build 14 路由 ✅；A2 vitest 7 文件/52 测全绿 ✅；A3 token/裸色值 grep 干净（"Inter" 命中均为 refetchInterval 误报）✅；A4 反 slop 六红线 ✅；A5 mock 全流程控制台零告警 ✅；A6 范围闸 ✅。
- **目检走查**（mock 模式）: landing 纸面/宋体 hero/经纬底纹 ✓ → 登录 → 工作台（计数/首免徽章/按钮报价）✓ → 提交锻造 → 进度页 done 终态（六节点静止/manifest 名/doc chip/下载 CTA）✓ → 钱包（三档卡折扣标注/provider 双卡 accent 选中/aria-pressed）✓ → 下单 → **收银台 placed 态：真 QR + 请支付 ¥99.93 应付额单源 + 尾差警示块 + 04:47 倒计时** ✓ → paid 态 info 脉动 ✓ → 404 页在牌 ✓ → dashboard 四区 ✓ → 移动端汉堡抽屉（全导航+登出）✓。
- **发现 R1-1（已修）**: 炉次短码规则「forge_id 前 8 位」在 uuid_v7 下同日趋同不可辨 → 改**末 8 位**（lib/format.ts + 两份规格 + 测试同步，52 测复绿）。
- **发现 R1-2（已注记）**: mock 的 signed_url 顶层导航不经 MSW → 落 404，属 mock 局限非产品缺陷，web/README 已加判据说明。
- **开发轮裁决确认**: F2 报的两处任务书↔规格冲突（计数 warning 阈值 3600、归零遮罩文案）均裁定**以规格为准**，子 agent 处置正确。
- **结论**: 前端 v0.2 在 mock 模式下达到「开发完成」标准；真后端联调（B7 双轨真支付、download 真签名 URL）待后端 codegen 就绪后进 R2 集成验收。

| R1.5 | 2026-06-11 | **通过 ✅**（nail 驱动补审，发现全数闭环） | 见下 |

**R1.5 详情**（站主指令「注意调用nail」后补的 NailForge nail 驱动双审计 + 修复轮）：
- **审计方式**: 两个子 agent 分别由 `design_governance/agent_default_leakage_guard`（生成期·代码面，a1→a2→四路并行探测→a7→a8→a9）与 `design_governance/aesthetic_audit_orchestrator`（产物期·8 表面×2 断点实渲染）nail 流水线驱动，全部发现带 file:line / DOM 几何双证 + a9 禁伪自审。
- **泄露审计**: 0 critical / 2 high / 7 medium / 12 low；7 类已知 leak fingerprint 全未命中；6 条 regex 命中经锚核对压制为伪命中。
- **审美审计**: GO_WITH_WARNINGS 93/100（thesis 95/ruling 88/token 97）；反 slop 七红线 16 次实渲染零触犯；唯一 High=时间轴连线脱离圆点 13px。
- **修复轮**（全数闭环，浏览器实测）: H1 联系出口全站 mailto 落地（lib/site.ts 单源，资金异常路径 8+ 处变真链接）；H2 菜单键盘焦点可见；F1 时间轴连线 DOM 结构对中（实测穿圆心）；M1-M7（aria-live×4 文件/sr-only tooltip/accent-color/全局 focus-visible 锁 accent/rejected 按 fail_reason 分支+CTA/订单快照白名单/steps 中文映射）；L 系列 12 项 + F2/F5/F8 全清。
- **验收裁决三项**: F3 状态展示全站中文化、F7 顶栏未登录 CTA 降 secondary（每屏一个 Primary）、F6+R1-1 短码=`…`+forge_id 末 8 位（fixtures 改 uuid_v7 形）。均已回写 UX_DESIGN 裁决注。
- **闸复验**（验收人独立复跑）: tsc 0 错误、52 测全绿（contact href/中文 chip 两快照按预期更新）。
- **工作流变更**: 自本轮起 windborne 生产性工作子 agent 一律由 warehouse nail 驱动（前端走 dag_frontend.yaml 30 家族 DAG）。
