/**
 * 资产详情（skills_rename_assetize_spec §B 前端）：展示资产化表单信息 +
 * asset_ref（资产标识）+ 下载/使用入口（既有 useAssetDownload 7 态）。
 * ref 路由段 = encodeURIComponent(asset_ref)；market 状态占位标注（本期不开发上架）。
 */
"use client";

import Link from "next/link";
import { useParams } from "next/navigation";
import { useQuery } from "@tanstack/react-query";
import { useLocale, useT } from "@/lib/i18n/provider";
import { getAssetDetail } from "@/lib/api/endpoints/assets";
import {
  ASSET_CATEGORY_LABELS,
  MARKET_STATUS_LABEL,
  MARKET_STATUS_NOTE,
  NAIL_PACK_PRODUCT_ID,
  assetCategoryLabel,
  libraryItemView,
} from "@/lib/catalog";
import { AssetContents } from "@/components/library/AssetContents";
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

function downloadButton(
  state: DownloadState,
  t: (path: string, vars?: Record<string, string | number>) => string,
): {
  label: string;
  disabled: boolean;
  loading: boolean;
  color?: string;
} {
  switch (state.phase) {
    case "idle":
      return { label: t("catalog.download"), disabled: false, loading: false };
    case "requesting":
    case "downloading":
      return { label: t("catalog.download"), disabled: true, loading: true };
    case "done":
      return { label: t("catalog.downloadStarted"), disabled: false, loading: false, color: "var(--ws-success)" };
    case "preparing":
      return { label: t("catalog.downloadPreparing"), disabled: true, loading: true };
    case "denied":
      return {
        label: t("catalog.downloadDenied"),
        disabled: true,
        loading: false,
        color: "var(--ws-error)",
      };
    case "gone":
      // A withdrawn blob may later be restored by support. Keep 410 terminal
      // (no automatic retry), but leave an explicit manual retry path so the
      // user does not need to hard-refresh the page after recovery.
      return { label: t("catalog.download"), disabled: false, loading: false, color: "var(--ws-error)" };
    case "unavailable":
      return {
        label: t("catalog.downloadUnavailable", { sec: state.nextRetryInSec }),
        disabled: true,
        loading: false,
        color: "var(--ws-warning)",
      };
    case "timeout":
      return { label: t("catalog.downloadTimeout"), disabled: false, loading: false, color: "var(--ws-warning)" };
  }
}

export default function AssetDetailPage() {
  const t = useT();
  const { locale } = useLocale();
  const params = useParams<{ ref: string }>();
  const assetRef = decodeURIComponent(
    Array.isArray(params.ref) ? params.ref[0] : params.ref,
  );

  const q = useQuery({
    queryKey: qk.assetDetail(assetRef),
    queryFn: () => getAssetDetail(assetRef),
  });

  const { state, trigger } = useAssetDownload(assetRef);
  const btn = downloadButton(state, t);
  const fallback = libraryItemView(assetRef);
  const detail = q.data;
  // fallback.title 为字典 key（catalog 命名空间）；真实后端标题优先且不译，回落时 t() 取词。
  const title = detail?.title?.trim() || t(fallback.title);
  const tags = detail?.tags ?? [];

  return (
    <div className="ws-fade-up flex flex-col gap-4">
      <Link href="/library" className="text-xs text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]">
        {t("catalog.backToLibrary")}
      </Link>

      {q.isLoading ? (
        <ListSkeleton />
      ) : q.isError ? (
        <div className="flex flex-col gap-3 rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-6 text-sm">
          <span style={{ color: "var(--ws-error)" }}>{errorView(q.error, t).message}</span>
          {(q.error as { code?: string })?.code === "AssetNotEntitled" ? (
            <Link
              href={`/buy/${NAIL_PACK_PRODUCT_ID}`}
              className="text-xs text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]"
            >
              {t("catalog.buyEntry")}
            </Link>
          ) : (
            <button className="self-start underline" onClick={() => void q.refetch()}>
              {t("common.retry")}
            </button>
          )}
        </div>
      ) : (
        <div className="flex flex-col gap-5 rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-6">
          <div className="flex flex-wrap items-start justify-between gap-3">
            <div className="flex min-w-0 flex-col gap-2">
              <h1 className="text-2xl">{title}</h1>
              <span className="flex flex-wrap items-center gap-2">
                <Chip tone="info">{t(assetCategoryLabel(detail?.category))}</Chip>
                {/* 标签即全文，不传 title——否则 Chip 会再渲染一份 sr-only
                    「（市场化 · 敬请期待）」造成重复显示。 */}
                <Chip tone="neutral">{t(MARKET_STATUS_LABEL)}</Chip>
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
              <span className="text-xs text-[var(--ws-ink-faint)]">{t("catalog.positioning")}</span>
              <p className="text-sm text-[var(--ws-ink-soft)]">{detail.positioning}</p>
            </div>
          ) : null}

          {/* 内容物清单：优先渲染后端透出的真实逐文件清单（manifest.files[]：
              path/bytes/sha256，来源 = 锻造时 forgeworker 落库的 manifest.json，
              entitlement /internal/assets 读对象存储 sibling 透出）。无 files[]
              （非 nail 包资产 / 旧包）→ 优雅降级到 catalog 标准化结构描述。 */}
          <AssetContents manifestFiles={detail?.manifest?.files} fallbackView={fallback} />

          <dl className="grid grid-cols-1 gap-2 border-t border-[var(--ws-line)] pt-4 text-xs sm:grid-cols-2">
            <div className="flex flex-col gap-1">
              <dt className="text-[var(--ws-ink-faint)]">{t("catalog.assetRef")}</dt>
              <dd className="ws-mono break-all text-[var(--ws-ink-soft)]">{assetRef}</dd>
            </div>
            <div className="flex flex-col gap-1">
              <dt className="text-[var(--ws-ink-faint)]">{t("catalog.category")}</dt>
              <dd className="text-[var(--ws-ink-soft)]">
                {t(ASSET_CATEGORY_LABELS[detail?.category ?? "skill"] ?? detail?.category ?? "")}
              </dd>
            </div>
            {detail?.granted_at ? (
              <div className="flex flex-col gap-1">
                <dt className="text-[var(--ws-ink-faint)]">{t("catalog.addedAt")}</dt>
                <dd className="text-[var(--ws-ink-soft)]">{formatDate(detail.granted_at, locale)}</dd>
              </div>
            ) : null}
          </dl>

          {/* 市场化占位（本期不开发上架售卖，仅预留位） */}
          <div className="rounded-[var(--ws-radius-sm)] border border-dashed border-[var(--ws-line)] p-4">
            <span className="flex items-center gap-2 text-sm">
              <Chip tone="neutral">{t(MARKET_STATUS_LABEL)}</Chip>
            </span>
            <p className="mt-2 text-xs text-[var(--ws-ink-faint)]">{t(MARKET_STATUS_NOTE)}</p>
          </div>

          {state.phase === "denied" ? (
            <Link
              href={`/buy/${NAIL_PACK_PRODUCT_ID}`}
              className={buttonClasses("ghost", "self-start")}
            >
              {t("catalog.buyEntry")}
            </Link>
          ) : null}
          {state.phase === "gone" ? (
            <span className="text-xs" style={{ color: "var(--ws-error)" }}>
              {t("catalog.downloadStoppedGone")}
            </span>
          ) : null}
        </div>
      )}
    </div>
  );
}
