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
import { useState } from "react";
import { Card } from "@/components/ui/Card";
import { Button } from "@/components/ui/Button";
import { Chip } from "@/components/ui/Chip";
import { CopyBlock } from "@/components/mcp/CopyBlock";
import { DownloadPanel } from "@/components/mcp/DownloadPanel";
import { useT } from "@/lib/i18n/provider";
import { refreshOnce } from "@/lib/auth/refresh";
import { toast } from "@/lib/toast";

const BUILD_CMD = `cd backend && go build -o ~/bin/windborne-mcp ./cmd/windborne-mcp`;

const CURSOR_JSON = `{
  "mcpServers": {
    "windborne": {
      "command": "/Users/you/bin/windborne-mcp",
      "env": {
        "WINDBORNE_BASE_URL": "https://windborneos.com",
        "WINDBORNE_JWT": "paste-a-fresh-token-from-step-3"
      }
    }
  }
}`;

const CLAUDE_JSON = CURSOR_JSON;

function jwtConfig(token: string): string {
  return `{
  "mcpServers": {
    "windborne": {
      "command": "/Users/you/bin/windborne-mcp",
      "env": {
        "WINDBORNE_BASE_URL": "https://windborneos.com",
        "WINDBORNE_JWT": "${token}"
      }
    }
  }
}`;
}

/** 工具清单：desc/params 存字典 key，渲染时 t()（name/参数枚举为 wire，不译） */
const TOOLS: ReadonlyArray<{
  name: string;
  descKey: string;
  paramsKey: string;
}> = [
  { name: "forge_submit", descKey: "me.mcpToolSubmitDesc", paramsKey: "me.mcpToolSubmitParams" },
  { name: "forge_status", descKey: "me.mcpToolStatusDesc", paramsKey: "me.mcpToolStatusParams" },
  { name: "forge_result", descKey: "me.mcpToolResultDesc", paramsKey: "me.mcpToolResultParams" },
  { name: "nail_upgrade", descKey: "me.mcpToolUpgradeDesc", paramsKey: "me.mcpToolUpgradeParams" },
  { name: "wallet_balance", descKey: "me.mcpToolWalletDesc", paramsKey: "me.mcpToolWalletParams" },
];

function StepNum({ n }: { n: number }) {
  return (
    <span className="ws-mono mr-2 inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-full border border-[var(--ws-line)] text-xs text-[var(--ws-ink-soft)]">
      {n}
    </span>
  );
}

export default function McpAccessPage() {
  const t = useT();
  const [temporaryToken, setTemporaryToken] = useState<string | null>(null);
  const [generatingToken, setGeneratingToken] = useState(false);

  async function generateTemporaryToken() {
    setGeneratingToken(true);
    const token = await refreshOnce();
    setGeneratingToken(false);
    if (!token) {
      toast("error", t("me.mcpTokenFailed"));
      return;
    }
    setTemporaryToken(token);
    toast("success", t("me.mcpTokenReady"));
  }
  return (
    <div className="ws-fade-up flex flex-col gap-8">
      <header className="flex flex-col gap-3">
        <h1 className="text-2xl">{t("me.mcpTitle")}</h1>
        <p className="max-w-[680px] text-sm leading-relaxed text-[var(--ws-ink-soft)]">
          {t("me.mcpIntro1")}
          <strong className="text-[var(--ws-ink)]">{t("me.mcpIntroBold")}</strong>
          {t("me.mcpIntro2")}
        </p>
      </header>

      {/* 1. 下载二进制 */}
      <section className="flex flex-col gap-3">
        <h2 className="flex items-center text-lg">
          <StepNum n={1} />
          {t("me.mcpStep1Title")}
        </h2>
        <p className="text-sm text-[var(--ws-ink-soft)]">
          {t("me.mcpStep1Desc1")}
          <strong className="text-[var(--ws-ink)]">{t("me.mcpStep1DescBold")}</strong>
          {t("me.mcpStep1Desc2")}
        </p>
        <DownloadPanel />

        <details className="mt-1">
          <summary className="cursor-pointer text-xs text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]">
            {t("me.mcpBuildFromSource")}
          </summary>
          <div className="mt-2 flex flex-col gap-2">
            <p className="text-xs text-[var(--ws-ink-faint)]">
              {t("me.mcpBuildDevNote")}
            </p>
            <CopyBlock code={BUILD_CMD} label={t("me.mcpBuildLabel")} language="bash" />
            <p className="text-xs text-[var(--ws-ink-faint)]">
              {t("me.mcpBuildResult1")}<span className="ws-mono">~/bin/windborne-mcp</span>{t("me.mcpBuildResult2")}
              <span className="ws-mono">command</span>{t("me.mcpBuildResult3")}
            </p>
          </div>
        </details>
      </section>

      {/* 2. 配置 mcp.json */}
      <section className="flex flex-col gap-4">
        <h2 className="flex items-center text-lg">
          <StepNum n={2} />
          {t("me.mcpStep2Title")}
        </h2>
        <p className="text-sm text-[var(--ws-ink-soft)]">
          {t("me.mcpStep2Desc1")}
          <span className="ws-mono">command</span>{t("me.mcpStep2Desc2")}
        </p>

        <div className="flex flex-col gap-2">
          <h3 className="text-sm font-medium">Cursor</h3>
          <p className="text-xs text-[var(--ws-ink-faint)]">
            {t("me.mcpCursorPathHint1")}<span className="ws-mono">~/.cursor/mcp.json</span>{t("me.mcpCursorPathHint2")}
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
          {t("me.mcpStep3Title")}
        </h2>
        <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
          <Card>
            <div className="mb-2 flex items-center gap-2">
              <h3 className="text-sm font-medium">{t("me.mcpAuthJwtTitle")}</h3>
              <Chip tone="success" dot={false}>
                {t("me.mcpAuthRecommended")}
              </Chip>
            </div>
            <p className="text-sm text-[var(--ws-ink-soft)]">
              {t("me.mcpAuthJwtDesc1")}<span className="ws-mono">WINDBORNE_JWT</span>{t("me.mcpAuthJwtDesc2")}
            </p>
            <Button
              variant="secondary"
              className="mt-3"
              loading={generatingToken}
              onClick={() => void generateTemporaryToken()}
            >
              {t("me.mcpGenerateToken")}
            </Button>
            {temporaryToken ? (
              <div className="mt-3">
                <CopyBlock
                  code={jwtConfig(temporaryToken)}
                  label={t("me.mcpAuthJwtLabel")}
                  language="json"
                />
              </div>
            ) : null}
          </Card>
          <Card>
            <div className="mb-2 flex items-center gap-2">
              <h3 className="text-sm font-medium">{t("me.mcpAuthEmailTitle")}</h3>
              <Chip tone="warning" dot={false}>
                {t("me.mcpAuthLegacy")}
              </Chip>
            </div>
            <p className="text-sm text-[var(--ws-ink-soft)]">
              {t("me.mcpAuthEmailDesc1")}<span className="ws-mono">WINDBORNE_PROVIDER_UID</span>{t("me.mcpAuthEmailDesc2")}
              <span className="ws-mono">WINDBORNE_PASSWORD</span>{t("me.mcpAuthEmailDesc3")}
            </p>
          </Card>
        </div>
        <div
          className="rounded-[var(--ws-radius-md)] border px-3 py-2 text-xs leading-relaxed"
          style={{ borderColor: "var(--ws-warning)", color: "var(--ws-ink-soft)" }}
        >
          <strong style={{ color: "var(--ws-warning)" }}>{t("me.mcpSecurityLabel")}</strong>
          {t("me.mcpSecurityDesc1")}<span className="ws-mono">.cursor/mcp.json</span>{t("me.mcpSecurityDesc2")}
          <span className="ws-mono">.gitignore</span>
        </div>
      </section>

      {/* 4. 工具清单 */}
      <section className="flex flex-col gap-3">
        <h2 className="flex items-center text-lg">
          <StepNum n={4} />
          {t("me.mcpStep4Title")}
        </h2>
        <div className="overflow-x-auto rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)]">
          <table className="w-full min-w-[640px] border-collapse text-sm">
            <thead>
              <tr className="border-b border-[var(--ws-line)] text-start text-xs text-[var(--ws-ink-faint)]">
                <th className="px-4 py-2.5 font-medium">{t("me.mcpColTool")}</th>
                <th className="px-4 py-2.5 font-medium">{t("me.mcpColPurpose")}</th>
                <th className="px-4 py-2.5 font-medium">{t("me.mcpColParams")}</th>
              </tr>
            </thead>
            <tbody>
              {TOOLS.map((tool) => (
                <tr
                  key={tool.name}
                  className="border-b border-[var(--ws-line)] last:border-b-0 align-top"
                >
                  <td className="px-4 py-3">
                    <span className="ws-mono text-[var(--ws-accent)]">{tool.name}</span>
                  </td>
                  <td className="px-4 py-3 text-[var(--ws-ink-soft)]">{t(tool.descKey)}</td>
                  <td className="px-4 py-3">
                    <span className="ws-mono text-xs text-[var(--ws-ink-faint)]">
                      {t(tool.paramsKey)}
                    </span>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
        <p className="text-xs text-[var(--ws-ink-faint)]">
          {t("me.mcpNoMaterialTool")}
        </p>
      </section>

      {/* 5. 计费 */}
      <section className="flex flex-col gap-3">
        <h2 className="flex items-center text-lg">
          <StepNum n={5} />
          {t("me.mcpStep5Title")}
        </h2>
        <Card>
          <ul className="flex flex-col gap-2 text-sm text-[var(--ws-ink-soft)]">
            <li>
              {t("me.mcpBilling1Pre")}<span className="ws-mono" title="500 credits">¥5</span>
              {t("me.mcpBilling1Post")}
            </li>
            <li>{t("me.mcpBilling2")}</li>
            <li>
              {t("me.mcpBilling3Pre")}
              <span className="ws-mono">forge_status</span>{t("me.mcpBilling3Post")}
            </li>
          </ul>
          <div className="mt-4">
            <Link
              href="/me/wallet"
              className="text-sm text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]"
            >
              {t("me.mcpGoWallet")}
            </Link>
          </div>
        </Card>
      </section>

      {/* 6. 常见错误 */}
      <section className="flex flex-col gap-3">
        <h2 className="flex items-center text-lg">
          <StepNum n={6} />
          {t("me.mcpStep6Title")}
        </h2>
        <div className="flex flex-col gap-2 text-sm">
          <div className="rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-3">
            <span className="ws-mono text-xs text-[var(--ws-ink-faint)]">
              ErrInsufficient
            </span>
            <p className="mt-1 text-[var(--ws-ink-soft)]">
              {t("me.mcpErrInsufficientDesc1")}<span className="ws-mono">wallet_balance</span>{t("me.mcpErrInsufficientDesc2")}
              <Link
                href="/me/wallet"
                className="text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]"
              >
                {" "}
                {t("me.mcpErrInsufficientWallet")}{" "}
              </Link>
              {t("me.mcpErrInsufficientDesc3")}
            </p>
          </div>
          <div className="rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-3">
            <span className="ws-mono text-xs text-[var(--ws-ink-faint)]">
              insufficient_materials
            </span>
            <p className="mt-1 text-[var(--ws-ink-soft)]">
              {t("me.mcpErrMaterialsDesc")}
            </p>
          </div>
          <div className="rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-3">
            <span className="ws-mono text-xs text-[var(--ws-ink-faint)]">
              TooManyActiveSessions
            </span>
            <p className="mt-1 text-[var(--ws-ink-soft)]">
              {t("me.mcpErrSessionsDesc")}
            </p>
          </div>
        </div>
        <p className="text-xs text-[var(--ws-ink-faint)]">
          {t("me.mcpErrFooter")}
        </p>
      </section>
    </div>
  );
}
