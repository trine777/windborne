# Web 国际化与主分支整合开发留痕

日期：2026-07-16

分支：`main`

工作目录：`/Users/trine/windborne`

## 1. 本轮目标

1. 为沙特市场建立阿拉伯语优先、英语可切换的 Web 国际化基础。
2. 将主要用户页面和通用组件从硬编码文案迁移到统一字典。
3. 保持阿拉伯语 RTL 与英语 LTR 的 SSR/CSR 渲染方向一致。
4. 整合本地 `main` 与 `origin/main` 的分叉历史，保留本地 Forge 改动并消解重复的部署补丁。

## 2. 开发内容

### 2.1 国际化基础设施

- 新增 `web/lib/i18n/`：
  - `config.ts`：语言集合、默认语言、RTL 判断和 locale cookie。
  - `server.ts`：服务端读取 locale，设置首屏语言和方向。
  - `provider.tsx`：客户端 locale context、切换和翻译函数。
  - `dictionaries/`：阿拉伯语、英语字典及按业务域拆分的词条组。
- 新增 `web/components/LanguageSwitcher.tsx`。
- 根 layout 根据 locale 设置 `<html lang>` 与 `<html dir>`，Provider 接收服务端初始语言，避免客户端切换闪烁。
- locale 写入一年期 `locale` cookie，切换时同步更新 DOM 的 `lang` 和 `dir`。

### 2.2 页面与组件迁移

迁移范围覆盖：

- 营销首页、商品购买页。
- 登录、注册、重置密码。
- Forge 工作台、Forge 详情和步骤时间线。
- Library 列表、详情及资产内容。
- 个人中心、钱包、订单、技能、MCP、设置和反馈。
- 收银台及微信二维码、BSC/USDT 支付组件。
- 全局错误页、404、Ops 页面、Modal、下载提示等通用交互。

同时调整格式化、错误映射、产品目录和 Forge 时间线文案，使动态状态信息也通过 locale 输出。

### 2.3 测试调整

- 更新错误映射与 Forge 时间线快照。
- 更新依赖可见文案的组件测试。
- 增加 EIP-1193 钱包交互测试。
- 增加国际化测试渲染辅助函数。

## 3. 分支整合记录

整合前状态：

- 本地 `main`：`a81647a`，相对 `origin/main` 为 ahead 2 / behind 2。
- 共同基点：`6675c32`。
- 远端 `origin/main`：`4b7e1a7`，通过 PR merge 纳入部署提交 `8141e38`。
- 本地存在等价部署提交 `a81647a`，以及需要保留的 Forge 提交 `a0d5e77`。

整合策略：

1. 当前 Web 国际化改动和本留痕文档先形成独立提交。
2. 将本地提交 rebase 到 `origin/main`。
3. 由 Git 跳过与上游等价的部署补丁，保留 Forge 和 Web 国际化提交。
4. 不纳入 `.tmp/`、历史实验材料、集成证据和演示产物；这些文件继续留在工作区，等待单独归档决策。

整合结果：

- `git fetch origin --prune` 后确认 `origin/main` 仍为 `4b7e1a7`。
- `git rebase origin/main` 成功完成，无文件冲突。
- Git 识别并跳过已由上游纳入的等价提交 `a81647a`。
- Forge 提交从 `a0d5e77` 重放为 `727ce7e`。
- 整合后 `main` 相对 `origin/main` 为 ahead 2 / behind 0，两笔提交分别为 Forge DAG lint 与本轮 Web 国际化。

## 4. 校验记录

整合前已执行：

| 校验 | 结果 |
|---|---|
| `cd web && npm run typecheck` | 通过 |
| `cd web && npm test` | 15 个测试文件、105 个测试通过 |
| `cd web && npm run build` | Next.js 生产构建通过 |
| `cd backend && go test ./...` | 通过 |
| `cd backend && go vet ./...` | 通过 |
| `scripts/secret_scan.sh` | clean |
| `git diff --check` | 通过 |

整合后复验：

- `npm test`：15 个测试文件、105 个测试通过。
- `npm run build`：Next.js 生产构建通过。
- `npm run typecheck`：在生产构建完成后单独执行，通过。
- `go test ./...` 与 `go vet ./...`：通过；测试中的 `httptest` 需要本机回环端口权限。
- `scripts/secret_scan.sh` 与 `git diff --check`：通过。

说明：`npm run typecheck` 不应与 `npm run build` 并行执行，因为两者会同时访问 `.next/types`，可能产生临时文件竞态。

## 5. 后续事项

- 对阿拉伯语页面进行真实浏览器 RTL 视觉走查，重点检查表单、金额、二维码、时间线和弹窗。
- 将 README 中“前端尚未建仓”的旧描述更新为当前 Next.js 实现状态。
- 对未跟踪的实验、联调和压测证据按“应入库 / 应忽略 / 应外部归档”分类处理。
- 真实支付、真实 LLM 和 Docker 全栈 E2E 仍应作为发布前独立验收项。
