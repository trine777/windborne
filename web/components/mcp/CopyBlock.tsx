/**
 * 可复制代码块（MCP 接入页用）：纸面深底 + hairline 边 + 等宽字（K2/K3），
 * 右上角复制按钮一键拷贝 → toast 反馈。纯展示组件，不引数据。
 */
"use client";

import { useState } from "react";
import { Check, Copy } from "lucide-react";
import { toast } from "@/lib/toast";
import { useT } from "@/lib/i18n/provider";

export function CopyBlock({
  code,
  label,
  language,
}: {
  code: string;
  /** 块上方的小节眉标（如 "~/.cursor/mcp.json"） */
  label?: string;
  /** 仅作可达性提示，不做语法高亮 */
  language?: string;
}) {
  const t = useT();
  const [copied, setCopied] = useState(false);

  const onCopy = () => {
    void navigator.clipboard.writeText(code).then(
      () => {
        setCopied(true);
        toast("success", t("me.copyBlockCopied"));
        window.setTimeout(() => setCopied(false), 1600);
      },
      () => toast("error", t("me.copyBlockCopyFailed")),
    );
  };

  return (
    <div className="overflow-hidden rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper)]">
      <div className="flex items-center justify-between border-b border-[var(--ws-line)] bg-[var(--ws-paper-2)] px-3 py-1.5">
        <span className="ws-mono text-xs text-[var(--ws-ink-faint)]">
          {label ?? language ?? t("me.copyBlockFallback")}
        </span>
        <button
          onClick={onCopy}
          className="inline-flex items-center gap-1 text-xs text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]"
          aria-label={t("me.copyBlockAria")}
        >
          {copied ? (
            <Check size={12} aria-hidden />
          ) : (
            <Copy size={12} aria-hidden />
          )}
          {copied ? t("me.copyBlockDone") : t("me.copyBlockCopy")}
        </button>
      </div>
      <pre className="ws-mono overflow-x-auto px-3 py-3 text-xs leading-relaxed text-[var(--ws-ink)]">
        <code>{code}</code>
      </pre>
    </div>
  );
}
