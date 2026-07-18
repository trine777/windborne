/**
 * 资产「内容物清单」（站主要求 2026-06-14：详情页展示这颗钉逐个文件的真实清单）。
 * - 有 manifest.files[]（nail 包资产，后端 /me/library/detail 透出）→ 渲染真实
 *   逐文件清单：路径 + 人类可读大小 + sha256 截断展示（可一键复制完整值）；
 * - 无 files[]（非 nail 包资产 / 后端暂未透出）→ 优雅降级到 catalog 标准化结构
 *   描述（assetContents 兜底），绝不报错。
 */
"use client";

import { useState } from "react";
import { Check, Copy } from "lucide-react";
import type { AssetFile } from "@/lib/api/types";
import { assetContents, type LibraryItemView } from "@/lib/catalog";
import { formatBytes, shortHash } from "@/lib/format";
import { toast } from "@/lib/toast";
import { useLocale, useT } from "@/lib/i18n/provider";

function FileRow({ file }: { file: AssetFile }) {
  const t = useT();
  const { locale } = useLocale();
  const [copied, setCopied] = useState(false);
  const canCopy = file.sha256.length > 0;

  const onCopy = () => {
    void navigator.clipboard.writeText(file.sha256).then(
      () => {
        setCopied(true);
        toast("success", t("catalog.copiedSha256"));
        window.setTimeout(() => setCopied(false), 1600);
      },
      () => toast("error", t("catalog.copyFailed")),
    );
  };

  return (
    <li className="flex flex-wrap items-center gap-x-3 gap-y-1 border-b border-[var(--ws-line)] py-2 last:border-b-0">
      <span className="ws-mono min-w-0 flex-1 break-all text-[var(--ws-ink)]">
        {file.path}
      </span>
      {file.role ? (
        <span className="text-xs text-[var(--ws-ink-faint)]">{file.role}</span>
      ) : null}
      <span className="ws-mono shrink-0 text-xs tabular-nums text-[var(--ws-ink-soft)]">
        {formatBytes(file.bytes, locale)}
      </span>
      {canCopy ? (
        <button
          onClick={onCopy}
          title={file.sha256}
          aria-label={t("catalog.copyShaAria", { path: file.path })}
          className="ws-mono inline-flex shrink-0 items-center gap-1 text-xs text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]"
        >
          {copied ? <Check size={11} aria-hidden /> : <Copy size={11} aria-hidden />}
          {shortHash(file.sha256)}
        </button>
      ) : null}
    </li>
  );
}

export function AssetContents({
  manifestFiles,
  fallbackView,
  /** 列表页 <details> 内联：省略顶栏标题与分隔线，由外层 summary 承担 */
  compact,
}: {
  manifestFiles?: AssetFile[];
  fallbackView: LibraryItemView;
  compact?: boolean;
}) {
  const t = useT();
  const hasReal = Array.isArray(manifestFiles) && manifestFiles.length > 0;

  return (
    <div
      className={
        compact
          ? "mt-1 flex flex-col gap-1"
          : "flex flex-col gap-1 border-t border-[var(--ws-line)] pt-4"
      }
    >
      {!compact ? (
        <span className="flex items-center justify-between text-xs text-[var(--ws-ink-faint)]">
          {t("catalog.contentsListTitle")}
          {hasReal ? (
            <span className="ws-mono tabular-nums">
              {t("catalog.fileCount", { n: manifestFiles!.length })}
            </span>
          ) : null}
        </span>
      ) : hasReal ? (
        <span className="ws-mono text-xs tabular-nums text-[var(--ws-ink-faint)]">
          {t("catalog.fileCount", { n: manifestFiles!.length })}
        </span>
      ) : null}
      {hasReal ? (
        <ul className="flex flex-col text-sm">
          {manifestFiles!.map((f) => (
            <FileRow key={f.path} file={f} />
          ))}
        </ul>
      ) : (
        <ul className="flex flex-col gap-0.5 text-sm text-[var(--ws-ink-soft)]">
          {assetContents(fallbackView).map((line) => (
            <li key={line}>· {t(line)}</li>
          ))}
        </ul>
      )}
    </div>
  );
}
