/**
 * 资产详情（skills_rename_assetize_spec §B 前端）：展示资产化表单信息 +
 * asset_ref（资产标识）+ 下载/使用入口（既有 useAssetDownload 7 态）。
 * ref 路由段 = encodeURIComponent(asset_ref)；market 状态占位标注（本期不开发上架）。
 */
"use client";

import Link from "next/link";
import { useParams } from "next/navigation";
import { useQuery } from "@tanstack/react-query";
import { getAssetDetail } from "@/lib/api/endpoints/assets";
import {
  ASSET_CATEGORY_LABELS,
  MARKET_STATUS_LABEL,
  MARKET_STATUS_NOTE,
  NAIL_PACK_PRODUCT_ID,
  assetCategoryLabel,
  assetContents,
  libraryItemView,
} from "@/lib/catalog";
import { errorView } from "@/lib/errors";
import { formatDate } from "@/lib/format";
import { qk } from "@/lib/query/keys";
import {
  useAssetDownload,
  type DownloadState,
} from "@/components/download/useAssetDownload";
import { Button, buttonClasses } from "@/components/ui/Button";
import { Chip } from "@/components/ui/Chip";
import { ListSkeleton } from "@/components/ui/Skeleton";

function downloadButton(state: DownloadState): {
  label: string;
  disabled: boolean;
  loading: boolean;
  color?: string;
} {
  switch (state.phase) {
    case "idle":
      return { label: "下载", disabled: false, loading: false };
    case "requesting":
    case "downloading":
      return { label: "下载", disabled: true, loading: true };
    case "done":
      return { label: "已开始下载", disabled: false, loading: false, color: "var(--ws-success)" };
    case "preparing":
      return { label: "准备中…", disabled: true, loading: true };
    case "denied":
      return {
        label: "当前账号没有这个文件的下载权益",
        disabled: true,
        loading: false,
        color: "var(--ws-error)",
      };
    case "gone":
      return { label: "已下架，下载已停止", disabled: true, loading: false, color: "var(--ws-error)" };
    case "unavailable":
      return {
        label: `暂不可用，${state.nextRetryInSec}s 后自动重试`,
        disabled: true,
        loading: false,
        color: "var(--ws-warning)",
      };
    case "timeout":
      return { label: "准备超时，点击重试", disabled: false, loading: false, color: "var(--ws-warning)" };
  }
}

export default function AssetDetailPage() {
  const params = useParams<{ ref: string }>();
  const assetRef = decodeURIComponent(
    Array.isArray(params.ref) ? params.ref[0] : params.ref,
  );

  const q = useQuery({
    queryKey: qk.assetDetail(assetRef),
    queryFn: () => getAssetDetail(assetRef),
  });

  const { state, trigger } = useAssetDownload(assetRef);
  const btn = downloadButton(state);
  const fallback = libraryItemView(assetRef);
  const detail = q.data;
  const title = detail?.title?.trim() || fallback.title;
  const tags = detail?.tags ?? [];

  return (
    <div className="ws-fade-up flex flex-col gap-4">
      <Link href="/library" className="text-xs text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]">
        ← 返回资产库
      </Link>

      {q.isLoading ? (
        <ListSkeleton />
      ) : q.isError ? (
        <div className="flex flex-col gap-3 rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-6 text-sm">
          <span style={{ color: "var(--ws-error)" }}>{errorView(q.error).message}</span>
          {errorView(q.error).message.includes("权益") ||
          (q.error as { code?: string })?.code === "AssetNotEntitled" ? (
            <Link
              href={`/buy/${NAIL_PACK_PRODUCT_ID}`}
              className="text-xs text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]"
            >
              购买入口 →
            </Link>
          ) : (
            <button className="self-start underline" onClick={() => void q.refetch()}>
              重试
            </button>
          )}
        </div>
      ) : (
        <div className="flex flex-col gap-5 rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-6">
          <div className="flex flex-wrap items-start justify-between gap-3">
            <div className="flex min-w-0 flex-col gap-2">
              <h1 className="text-2xl">{title}</h1>
              <span className="flex flex-wrap items-center gap-2">
                <Chip tone="info">{assetCategoryLabel(detail?.category)}</Chip>
                {/* 标签即全文，不传 title——否则 Chip 会再渲染一份 sr-only
                    「（市场化 · 敬请期待）」造成重复显示。 */}
                <Chip tone="neutral">{MARKET_STATUS_LABEL}</Chip>
              </span>
            </div>
            <Button
              variant="wind"
              className="shrink-0"
              disabled={btn.disabled}
              loading={btn.loading}
              onClick={trigger}
              style={btn.color ? { color: btn.color, borderColor: btn.color } : undefined}
            >
              {state.phase === "unavailable" ? (
                <span
                  className="ws-pulse inline-block h-2 w-2 rounded-full"
                  style={{ backgroundColor: "var(--ws-warning)" }}
                  aria-hidden
                />
              ) : null}
              <span role="status" aria-live="polite">
                {btn.label}
              </span>
            </Button>
          </div>

          {detail?.summary ? (
            <p className="text-sm text-[var(--ws-ink-soft)]">{detail.summary}</p>
          ) : null}

          {tags.length > 0 ? (
            <div className="flex flex-wrap gap-2">
              {tags.map((t) => (
                <Chip key={t} tone="neutral" dot={false}>
                  {t}
                </Chip>
              ))}
            </div>
          ) : null}

          {detail?.positioning ? (
            <div className="flex flex-col gap-1">
              <span className="text-xs text-[var(--ws-ink-faint)]">定位说明</span>
              <p className="text-sm text-[var(--ws-ink-soft)]">{detail.positioning}</p>
            </div>
          ) : null}

          {/* 内容物清单：按 asset 派生（catalog.assetContents）——成套包=认知原子论
              文档集；锻成/资产化的钉=NailForge 标准化 nail 包结构（SKILL.md/AGENTS.md/
              README.md/manifest.json，每颗钉通用且为真）。逐文件精确清单需后端透出
              manifest.files[]（当前 /me/library/detail 未返回）。 */}
          <div className="flex flex-col gap-1 border-t border-[var(--ws-line)] pt-4">
            <span className="text-xs text-[var(--ws-ink-faint)]">内容物清单</span>
            <ul className="flex flex-col gap-0.5 text-sm text-[var(--ws-ink-soft)]">
              {assetContents(fallback).map((line) => (
                <li key={line}>· {line}</li>
              ))}
            </ul>
          </div>

          <dl className="grid grid-cols-1 gap-2 border-t border-[var(--ws-line)] pt-4 text-xs sm:grid-cols-2">
            <div className="flex flex-col gap-1">
              <dt className="text-[var(--ws-ink-faint)]">资产标识</dt>
              <dd className="ws-mono break-all text-[var(--ws-ink-soft)]">{assetRef}</dd>
            </div>
            <div className="flex flex-col gap-1">
              <dt className="text-[var(--ws-ink-faint)]">分类</dt>
              <dd className="text-[var(--ws-ink-soft)]">
                {ASSET_CATEGORY_LABELS[detail?.category ?? "skill"] ?? detail?.category}
              </dd>
            </div>
            {detail?.granted_at ? (
              <div className="flex flex-col gap-1">
                <dt className="text-[var(--ws-ink-faint)]">入库时间</dt>
                <dd className="text-[var(--ws-ink-soft)]">{formatDate(detail.granted_at)}</dd>
              </div>
            ) : null}
          </dl>

          {/* 市场化占位（本期不开发上架售卖，仅预留位） */}
          <div className="rounded-[var(--ws-radius-sm)] border border-dashed border-[var(--ws-line)] p-4">
            <span className="flex items-center gap-2 text-sm">
              <Chip tone="neutral">{MARKET_STATUS_LABEL}</Chip>
            </span>
            <p className="mt-2 text-xs text-[var(--ws-ink-faint)]">{MARKET_STATUS_NOTE}</p>
          </div>

          {state.phase === "denied" ? (
            <Link
              href={`/buy/${NAIL_PACK_PRODUCT_ID}`}
              className={buttonClasses("ghost", "self-start")}
            >
              购买入口 →
            </Link>
          ) : null}
          {state.phase === "gone" ? (
            <span className="text-xs" style={{ color: "var(--ws-error)" }}>
              下载已停止——该文件已不可用，你的权益仍在，请联系站主恢复
            </span>
          ) : null}
        </div>
      )}
    </div>
  );
}
