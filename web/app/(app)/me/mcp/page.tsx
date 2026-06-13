/**
 * MCP 接入说明页（站主裁决「添加 MCP 配置页说明」）：面向已登录用户，教他们把自己的
 * agent（Cursor / Claude Desktop / 任意 MCP 客户端）接到 Windborne 锻造。
 *
 * 内容真实性纪律：工具名/参数/鉴权/默认值/计费一律以 backend/cmd/windborne-mcp/README.md
 * 与 docs/eng_spec/mcp_access_spec.md 为准。分发 = 自托管预编译二进制（同源
 * /v1/mcp/releases/*，mcp_access_spec §9），源码构建仅作兜底。
 */
"use client";

import Link from "next/link";
import { Card } from "@/components/ui/Card";
import { Chip } from "@/components/ui/Chip";
import { CopyBlock } from "@/components/mcp/CopyBlock";
import { DownloadPanel } from "@/components/mcp/DownloadPanel";

const BUILD_CMD = `cd backend && go build -o ~/bin/windborne-mcp ./cmd/windborne-mcp`;

const CURSOR_JSON = `{
  "mcpServers": {
    "windborne": {
      "command": "/Users/you/bin/windborne-mcp",
      "env": {
        "WINDBORNE_BASE_URL": "https://windborneos.com",
        "WINDBORNE_PROVIDER_UID": "you@example.com",
        "WINDBORNE_PASSWORD": "your-password"
      }
    }
  }
}`;

const CLAUDE_JSON = CURSOR_JSON;

const JWT_JSON = `{
  "mcpServers": {
    "windborne": {
      "command": "/Users/you/bin/windborne-mcp",
      "env": {
        "WINDBORNE_BASE_URL": "https://windborneos.com",
        "WINDBORNE_JWT": "eyJhbGci..."
      }
    }
  }
}`;

const TOOLS: ReadonlyArray<{
  name: string;
  desc: string;
  params: string;
}> = [
  {
    name: "forge_submit",
    desc: "提交一炉锻造订单",
    params: "intent_brief（≤4000 字符）、materials_ref?、idempotency_key?",
  },
  {
    name: "forge_status",
    desc: "查进度：状态 / 当前节点 / 已完成节点 / 重锻轮次 / token 消耗 / 验收态；终态给 skill_id 或 fail_reason",
    params: "forge_id",
  },
  {
    name: "forge_result",
    desc: "终态取产物：签名 URL + 把 nail_pack.zip 下载到本地路径",
    params: "forge_id、output_dir?",
  },
  {
    name: "nail_upgrade",
    desc: "升级已有 nail（带旧包要点重新下单，产出新 nail，旧的不受影响）",
    params: "upgrade_brief + 三选一 nail_path / skill_id / asset_ref、idempotency_key?",
  },
  {
    name: "wallet_balance",
    desc: "钱包自查",
    params: "balance / reserved / available / free_forge_quota（无入参）",
  },
];

function StepNum({ n }: { n: number }) {
  return (
    <span className="ws-mono mr-2 inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-full border border-[var(--ws-line)] text-xs text-[var(--ws-ink-soft)]">
      {n}
    </span>
  );
}

export default function McpAccessPage() {
  return (
    <div className="ws-fade-up flex flex-col gap-8">
      <header className="flex flex-col gap-3">
        <h1 className="text-2xl">MCP 接入</h1>
        <p className="max-w-[680px] text-sm leading-relaxed text-[var(--ws-ink-soft)]">
          MCP（Model Context Protocol）是一个让 AI agent 调用外部能力的开放协议。接好
          windborne-mcp 后，你在 Cursor / Claude Desktop 里的 agent 就能直接{" "}
          <strong className="text-[var(--ws-ink)]">提交锻造、查进度、取产物、升级 nail、查钱包余额</strong>
          ——全部用你自己的账号与 credits，与网页端共用同一套配额。
        </p>
      </header>

      {/* 1. 下载二进制 */}
      <section className="flex flex-col gap-3">
        <h2 className="flex items-center text-lg">
          <StepNum n={1} />
          下载二进制
        </h2>
        <p className="text-sm text-[var(--ws-ink-soft)]">
          windborne-mcp 是一个本机运行的 stdio 程序。直接下载对应平台的预编译二进制即可——
          <strong className="text-[var(--ws-ink)]">无需 Git/GitHub，也无需 Go 工具链</strong>
          ，全部托管在本站。
        </p>
        <DownloadPanel />

        <details className="mt-1">
          <summary className="cursor-pointer text-xs text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]">
            或从源码构建（需 Go 工具链）
          </summary>
          <div className="mt-2 flex flex-col gap-2">
            <p className="text-xs text-[var(--ws-ink-faint)]">
              已装 Go 的开发者可自行构建，产物与上面下载的二进制等价：
            </p>
            <CopyBlock code={BUILD_CMD} label="构建（需 Go 工具链）" language="bash" />
            <p className="text-xs text-[var(--ws-ink-faint)]">
              构建完成后二进制位于 <span className="ws-mono">~/bin/windborne-mcp</span>，下面配置里的{" "}
              <span className="ws-mono">command</span> 字段填它的绝对路径。
            </p>
          </div>
        </details>
      </section>

      {/* 2. 配置 mcp.json */}
      <section className="flex flex-col gap-4">
        <h2 className="flex items-center text-lg">
          <StepNum n={2} />
          配置 mcp.json
        </h2>
        <p className="text-sm text-[var(--ws-ink-soft)]">
          把下面的配置块加进你的客户端配置文件，替换{" "}
          <span className="ws-mono">command</span> 路径、邮箱与密码。两个客户端的配置结构相同。
        </p>

        <div className="flex flex-col gap-2">
          <h3 className="text-sm font-medium">Cursor</h3>
          <p className="text-xs text-[var(--ws-ink-faint)]">
            全局 <span className="ws-mono">~/.cursor/mcp.json</span>，或项目级{" "}
            <span className="ws-mono">.cursor/mcp.json</span>
          </p>
          <CopyBlock code={CURSOR_JSON} label="~/.cursor/mcp.json" language="json" />
        </div>

        <div className="flex flex-col gap-2">
          <h3 className="text-sm font-medium">Claude Desktop</h3>
          <p className="text-xs text-[var(--ws-ink-faint)]">
            <span className="ws-mono">claude_desktop_config.json</span>
          </p>
          <CopyBlock
            code={CLAUDE_JSON}
            label="claude_desktop_config.json"
            language="json"
          />
        </div>
      </section>

      {/* 3. 鉴权 */}
      <section className="flex flex-col gap-3">
        <h2 className="flex items-center text-lg">
          <StepNum n={3} />
          鉴权
        </h2>
        <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
          <Card>
            <div className="mb-2 flex items-center gap-2">
              <h3 className="text-sm font-medium">邮箱 + 密码</h3>
              <Chip tone="success" dot={false}>
                推荐
              </Chip>
            </div>
            <p className="text-sm text-[var(--ws-ink-soft)]">
              填 <span className="ws-mono">WINDBORNE_PROVIDER_UID</span>（登录邮箱）和{" "}
              <span className="ws-mono">WINDBORNE_PASSWORD</span>，server 内部自动登录并在 token
              到期时续期，长锻造会话（单炉 3–8 分钟 + 轮询）全程无感，最稳。
            </p>
          </Card>
          <Card>
            <div className="mb-2 flex items-center gap-2">
              <h3 className="text-sm font-medium">JWT</h3>
              <Chip tone="neutral" dot={false}>
                短会话
              </Chip>
            </div>
            <p className="text-sm text-[var(--ws-ink-soft)]">
              填 <span className="ws-mono">WINDBORNE_JWT</span>（预签 access token）直用。注意
              access TTL 仅 15 分钟且无法续期，只适合一次性短会话。
            </p>
            <details className="mt-2">
              <summary className="cursor-pointer text-xs text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]">
                查看 JWT 配置写法
              </summary>
              <div className="mt-2">
                <CopyBlock code={JWT_JSON} label="env 改用 JWT" language="json" />
              </div>
            </details>
          </Card>
        </div>
        <div
          className="rounded-[var(--ws-radius-md)] border px-3 py-2 text-xs leading-relaxed"
          style={{ borderColor: "var(--ws-warning)", color: "var(--ws-ink-soft)" }}
        >
          <strong style={{ color: "var(--ws-warning)" }}>安全提示：</strong>
          凭证只写在你本机的 mcp.json 里（server 不落盘、不上传），请勿把含密码/JWT 的配置文件提交进
          Git 或分享给他人。建议项目级 <span className="ws-mono">.cursor/mcp.json</span> 时把它加进{" "}
          <span className="ws-mono">.gitignore</span>。
        </div>
      </section>

      {/* 4. 工具清单 */}
      <section className="flex flex-col gap-3">
        <h2 className="flex items-center text-lg">
          <StepNum n={4} />
          工具清单
        </h2>
        <div className="overflow-x-auto rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)]">
          <table className="w-full min-w-[640px] border-collapse text-sm">
            <thead>
              <tr className="border-b border-[var(--ws-line)] text-left text-xs text-[var(--ws-ink-faint)]">
                <th className="px-4 py-2.5 font-medium">工具</th>
                <th className="px-4 py-2.5 font-medium">作用</th>
                <th className="px-4 py-2.5 font-medium">关键参数</th>
              </tr>
            </thead>
            <tbody>
              {TOOLS.map((t) => (
                <tr
                  key={t.name}
                  className="border-b border-[var(--ws-line)] last:border-b-0 align-top"
                >
                  <td className="px-4 py-3">
                    <span className="ws-mono text-[var(--ws-accent)]">{t.name}</span>
                  </td>
                  <td className="px-4 py-3 text-[var(--ws-ink-soft)]">{t.desc}</td>
                  <td className="px-4 py-3">
                    <span className="ws-mono text-xs text-[var(--ws-ink-faint)]">
                      {t.params}
                    </span>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
        <p className="text-xs text-[var(--ws-ink-faint)]">
          没有原料检索工具：原料场是网内端点，锻造流水线会自动检索，agent 无需直接调用。
        </p>
      </section>

      {/* 5. 计费 */}
      <section className="flex flex-col gap-3">
        <h2 className="flex items-center text-lg">
          <StepNum n={5} />
          计费
        </h2>
        <Card>
          <ul className="flex flex-col gap-2 text-sm text-[var(--ws-ink-soft)]">
            <li>
              · 一炉预留 <span className="ws-mono">500 credits</span>
              （账号有首锻免费额度时首炉免费）；锻造成功扣除，失败/超时自动退还。
            </li>
            <li>· nail_upgrade 是新订单，同样按一炉计费。</li>
            <li>
              · 轮询礼仪：gateway 限流 100 req/min/IP，建议{" "}
              <span className="ws-mono">forge_status</span> 间隔 ≥ 5 秒。
            </li>
          </ul>
          <div className="mt-4">
            <Link
              href="/me/wallet"
              className="text-sm text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]"
            >
              去钱包充值 / 查余额 →
            </Link>
          </div>
        </Card>
      </section>

      {/* 6. 常见错误 */}
      <section className="flex flex-col gap-3">
        <h2 className="flex items-center text-lg">
          <StepNum n={6} />
          常见错误
        </h2>
        <div className="flex flex-col gap-2 text-sm">
          <div className="rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-3">
            <span className="ws-mono text-xs text-[var(--ws-ink-faint)]">
              ErrInsufficient
            </span>
            <p className="mt-1 text-[var(--ws-ink-soft)]">
              余额不足。先用 <span className="ws-mono">wallet_balance</span> 查可用额度，再到
              <Link
                href="/me/wallet"
                className="text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]"
              >
                {" "}
                钱包{" "}
              </Link>
              充值（MCP 不代购）。
            </p>
          </div>
          <div className="rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-3">
            <span className="ws-mono text-xs text-[var(--ws-ink-faint)]">
              insufficient_materials
            </span>
            <p className="mt-1 text-[var(--ws-ink-soft)]">
              缺料驳回：原料场没有足够素材支撑这次锻造，已自动退费。把 intent_brief
              写得更具体、或换个更有积累的方向再试。
            </p>
          </div>
          <div className="rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-3">
            <span className="ws-mono text-xs text-[var(--ws-ink-faint)]">
              TooManyActiveSessions
            </span>
            <p className="mt-1 text-[var(--ws-ink-soft)]">
              并发炉次过多。MCP 与网页端共用配额，等正在跑的炉次出终态后再提交新单。
            </p>
          </div>
        </div>
        <p className="text-xs text-[var(--ws-ink-faint)]">
          所有工具失败都会返回结构化 JSON（error_code / http_status / message / advice），按
          advice 提示处理即可。
        </p>
      </section>
    </div>
  );
}
