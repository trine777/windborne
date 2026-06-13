/**
 * 预编译二进制下载区（mcp_access_spec §9）：从同源公开端点
 * /v1/mcp/releases/* 拉清单，自动识别用户 OS/arch 高亮推荐项，列出全平台
 * 直链 + sha256 + 版本。全程自托管于 windborneos.com，用户无需 Git/Go。
 * 清单未发布（404）时静默降级为提示，由页面的「从源码构建」兜底承接。
 */
"use client";

import { useEffect, useMemo, useState } from "react";
import { Download } from "lucide-react";
import { CopyBlock } from "@/components/mcp/CopyBlock";
import { toast } from "@/lib/toast";
import {
  getMcpReleaseManifest,
  mcpReleaseDownloadPath,
  MCP_RELEASE_CHECKSUMS_PATH,
} from "@/lib/api/endpoints/mcp";
import type { McpReleaseManifest, McpReleasePlatform } from "@/lib/api/types";

const PLATFORM_LABEL: Record<string, string> = {
  "darwin/arm64": "macOS · Apple 芯片 (arm64)",
  "darwin/amd64": "macOS · Intel (amd64)",
  "linux/amd64": "Linux · x86_64 (amd64)",
  "linux/arm64": "Linux · arm64",
  "windows/amd64": "Windows · x86_64 (amd64)",
};

function platformLabel(os: string, arch: string): string {
  return PLATFORM_LABEL[`${os}/${arch}`] ?? `${os} · ${arch}`;
}

/** 尽力识别浏览器所在平台；Mac 的 UA 常把 Apple 芯片伪报为 Intel，故默认 arm64。 */
function detectPlatform(): { os: string; arch: string } | null {
  if (typeof navigator === "undefined") return null;
  const s = `${navigator.userAgent ?? ""} ${navigator.platform ?? ""}`.toLowerCase();
  let os: string | null = null;
  if (s.includes("win")) os = "windows";
  else if (s.includes("mac") || s.includes("iphone") || s.includes("ipad")) os = "darwin";
  else if (s.includes("linux") || s.includes("android")) os = "linux";
  if (!os) return null;
  let arch = "amd64";
  if (s.includes("arm64") || s.includes("aarch64")) arch = "arm64";
  else if (os === "darwin") arch = "arm64";
  return { os, arch };
}

function fmtSize(bytes: number): string {
  if (!bytes) return "";
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

function shortSha(sha: string): string {
  return sha.length > 20 ? `${sha.slice(0, 12)}…${sha.slice(-6)}` : sha;
}

function setupCommand(p: McpReleasePlatform | null): string {
  const name = p?.filename ?? "windborne-mcp_<os>_<arch>";
  if (p?.os === "windows") {
    return [
      "# Windows：把下载的 .exe 放到固定目录，例如",
      "#   C:\\Users\\you\\bin\\windborne-mcp.exe",
      "# 然后在下面 mcp.json 的 command 字段填它的绝对路径。",
    ].join("\n");
  }
  return [
    `chmod +x ~/Downloads/${name}`,
    "# macOS 首次运行被 Gatekeeper 拦截时，去掉隔离属性：",
    `xattr -d com.apple.quarantine ~/Downloads/${name} 2>/dev/null || true`,
    "# 建议移到固定路径，mcp.json 的 command 填它的绝对路径：",
    `mkdir -p ~/bin && mv ~/Downloads/${name} ~/bin/windborne-mcp`,
  ].join("\n");
}

export function DownloadPanel() {
  const [status, setStatus] = useState<"loading" | "ready" | "unavailable">("loading");
  const [manifest, setManifest] = useState<McpReleaseManifest | null>(null);

  useEffect(() => {
    let alive = true;
    getMcpReleaseManifest().then(
      (m) => {
        if (!alive) return;
        setManifest(m);
        setStatus("ready");
      },
      () => {
        if (alive) setStatus("unavailable");
      },
    );
    return () => {
      alive = false;
    };
  }, []);

  const detected = useMemo(detectPlatform, []);
  const recommended = useMemo(() => {
    if (!manifest || !detected) return null;
    return (
      manifest.platforms.find((p) => p.os === detected.os && p.arch === detected.arch) ??
      manifest.platforms.find((p) => p.os === detected.os) ??
      null
    );
  }, [manifest, detected]);

  const copySha = (sha: string) => {
    void navigator.clipboard.writeText(sha).then(
      () => toast("success", "已复制 sha256"),
      () => toast("error", "复制失败"),
    );
  };

  if (status === "loading") {
    return (
      <p className="text-sm text-[var(--ws-ink-faint)]">正在获取最新版本…</p>
    );
  }

  if (status === "unavailable" || !manifest) {
    return (
      <div
        className="rounded-[var(--ws-radius-md)] border px-3 py-2 text-xs leading-relaxed"
        style={{ borderColor: "var(--ws-line)", color: "var(--ws-ink-soft)" }}
      >
        预编译二进制暂未就绪（可能正在发布中）。可先用下方「从源码构建」获取，或稍后刷新本页重试。
      </div>
    );
  }

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-[var(--ws-ink-faint)]">
        <span>
          版本 <span className="ws-mono text-[var(--ws-ink-soft)]">{manifest.version}</span>
        </span>
        {manifest.built_at ? <span>构建于 {manifest.built_at}</span> : null}
        <a
          href={MCP_RELEASE_CHECKSUMS_PATH}
          className="text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]"
        >
          checksums.txt
        </a>
      </div>

      {recommended ? (
        <a
          href={mcpReleaseDownloadPath(recommended.os, recommended.arch)}
          download
          className="inline-flex w-fit items-center gap-2 rounded-[var(--ws-radius-md)] border border-[var(--ws-accent)] bg-[var(--ws-accent)] px-4 py-2.5 text-sm text-[var(--ws-paper)] transition-opacity hover:opacity-90"
        >
          <Download size={16} aria-hidden />
          下载推荐版本 · {platformLabel(recommended.os, recommended.arch)}
        </a>
      ) : (
        <p className="text-xs text-[var(--ws-ink-faint)]">
          未能自动识别你的系统，请从下表手动选择对应平台。
        </p>
      )}

      <div className="overflow-x-auto rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)]">
        <table className="w-full min-w-[560px] border-collapse text-sm">
          <thead>
            <tr className="border-b border-[var(--ws-line)] text-left text-xs text-[var(--ws-ink-faint)]">
              <th className="px-4 py-2.5 font-medium">平台</th>
              <th className="px-4 py-2.5 font-medium">下载</th>
              <th className="px-4 py-2.5 font-medium">大小</th>
              <th className="px-4 py-2.5 font-medium">sha256</th>
            </tr>
          </thead>
          <tbody>
            {manifest.platforms.map((p) => {
              const isRec =
                recommended != null && p.os === recommended.os && p.arch === recommended.arch;
              return (
                <tr
                  key={`${p.os}/${p.arch}`}
                  className="border-b border-[var(--ws-line)] align-middle last:border-b-0"
                  style={isRec ? { background: "var(--ws-paper)" } : undefined}
                >
                  <td className="px-4 py-3">
                    {platformLabel(p.os, p.arch)}
                    {isRec ? (
                      <span className="ml-2 text-xs text-[var(--ws-accent)]">已识别</span>
                    ) : null}
                  </td>
                  <td className="px-4 py-3">
                    <a
                      href={mcpReleaseDownloadPath(p.os, p.arch)}
                      download
                      className="inline-flex items-center gap-1 text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]"
                    >
                      <Download size={13} aria-hidden />
                      下载
                    </a>
                  </td>
                  <td className="px-4 py-3 text-[var(--ws-ink-faint)]">{fmtSize(p.size)}</td>
                  <td className="px-4 py-3">
                    <button
                      onClick={() => copySha(p.sha256)}
                      title={`点击复制完整 sha256：${p.sha256}`}
                      className="ws-mono text-xs text-[var(--ws-ink-faint)] hover:text-[var(--ws-accent)]"
                    >
                      {shortSha(p.sha256)}
                    </button>
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>

      <div className="flex flex-col gap-2">
        <p className="text-xs text-[var(--ws-ink-faint)]">
          下载后赋予可执行权限并放到固定路径（macOS 需去隔离），随后把它的绝对路径填进下面的{" "}
          <span className="ws-mono">command</span>：
        </p>
        <CopyBlock code={setupCommand(recommended)} label="下载后（赋权 + 去隔离）" language="bash" />
      </div>
    </div>
  );
}
