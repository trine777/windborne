/**
 * 买家资产库（UX §3.7 / INTERACTION §4.1/§5）：友好标题为主行（catalog
 * libraryItemView 单源映射 ✅R3-UX1），asset_ref 降为次行等宽；nail_pack 行带
 * 「查看内容物」入口（商品页清单）；下载按钮 = useAssetDownload 7 态。
 * 真实标题（BFF 关联）为 P1。
 */
"use client";

import * as React from "react";
import Link from "next/link";
import { useInfiniteQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { listLibrary, removeLibraryAsset } from "@/lib/api/endpoints/assets";
import type { LibraryItem } from "@/lib/api/types";
import { errorView } from "@/lib/errors";
import { qk } from "@/lib/query/keys";
import { formatDate } from "@/lib/format";
import { toast } from "@/lib/toast";
import {
  isPurchasedNailPack,
  MARKET_STATUS_LABEL,
  NAIL_PACK_PRODUCT_ID,
  libraryItemView,
} from "@/lib/catalog";
import { LibraryInlineContents } from "@/components/library/LibraryInlineContents";
import {
  useAssetDownload,
  type DownloadState,
} from "@/components/download/useAssetDownload";
import { Button, buttonClasses } from "@/components/ui/Button";
import { Chip } from "@/components/ui/Chip";
import { DeleteConfirmModal } from "@/components/ui/DeleteConfirmModal";
import { InfiniteSentinel } from "@/components/ui/InfiniteSentinel";
import { ListSkeleton } from "@/components/ui/Skeleton";

export default function LibraryPage() {
  const q = useInfiniteQuery({
    queryKey: qk.library,
    queryFn: ({ pageParam }) => listLibrary(pageParam),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last) => last.cursor ?? undefined,
  });
  const items = q.data?.pages.flatMap((p) => p.items) ?? [];

  return (
    <div className="ws-fade-up flex flex-col gap-4">
      <h1 className="text-2xl">资产库</h1>

      {q.isLoading ? (
        <ListSkeleton />
      ) : q.isError ? (
        <div className="flex items-center justify-between rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-4 text-sm">
          <span style={{ color: "var(--ws-error)" }}>{errorView(q.error).message}</span>
          <button className="underline" onClick={() => void q.refetch()}>
            重试
          </button>
        </div>
      ) : items.length === 0 ? (
        <div className="flex flex-col items-center gap-4 rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-12">
          <p className="text-sm text-[var(--ws-ink-soft)]">
            资产库还是空的——锻造或购买后会出现在这里
          </p>
          <div className="flex gap-3">
            <Link href="/forge" className={buttonClasses("secondary")}>
              去锻造
            </Link>
            <Link
              href={`/buy/${NAIL_PACK_PRODUCT_ID}`}
              className={buttonClasses("ghost")}
            >
              看看成套包
            </Link>
          </div>
        </div>
      ) : (
        <div className="flex flex-col rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)]">
          {items.map((item) => (
            <LibraryRow key={item.asset_ref} item={item} />
          ))}
        </div>
      )}

      <InfiniteSentinel
        hasNextPage={Boolean(q.hasNextPage)}
        isFetchingNextPage={q.isFetchingNextPage}
        fetchNextPage={() => void q.fetchNextPage()}
        loadedCount={items.length}
      />
    </div>
  );
}

/** 7 态按钮视觉映射（UX §3.7 表 / INTERACTION §4.1） */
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

function LibraryRow({ item }: { item: LibraryItem }) {
  const { state, trigger } = useAssetDownload(item.asset_ref);
  const btn = downloadButton(state);
  // ✅R3-UX1：友好标题主行。资产化条目优先用 asset_details.title/summary，
  // 缺省回落 catalog 单源映射（购买所得资产）。asset_ref 降为次行 mono。
  const view = libraryItemView(item.asset_ref);
  const title = item.title?.trim() || view.title;
  const subtitle = item.summary?.trim() || view.subtitle;
  const detailHref = `/library/${encodeURIComponent(item.asset_ref)}`;

  const [deleting, setDeleting] = React.useState(false);
  const qc = useQueryClient();
  // 付费资产（购买所得成套包）额外提示：移除后权益仍保留（决策2）。
  // 自建的锻成钉（skills/<id>/nail_pack.zip）isPurchasedNailPack=false，不提示付费。
  const isPaid = isPurchasedNailPack(item.asset_ref);
  const del = useMutation({
    mutationFn: () => removeLibraryAsset(item.asset_ref),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: qk.library });
      void qc.invalidateQueries({ queryKey: qk.assetDetail(item.asset_ref) });
      toast("success", "已删除");
      setDeleting(false);
    },
    onError: (e) => toast("error", errorView(e).message),
  });

  return (
    <div className="flex items-center justify-between gap-4 border-b border-[var(--ws-line)] px-4 py-3 last:border-b-0">
      <div className="flex min-w-0 flex-1 flex-col gap-1">
        {/* F2：去 JS 截断，CSS truncate 自适应吃满行宽；F5：icon shrink-0 + chip 可下行 */}
        <span className="flex min-w-0 flex-wrap items-center gap-2">
          <span className="flex min-w-0 flex-1 items-center gap-1.5">
            <span className="shrink-0" aria-hidden>
              ▣
            </span>
            <Link href={detailHref} className="min-w-0 flex-1 truncate text-sm hover:text-[var(--ws-accent)]">
              {title}
            </Link>
          </span>
          {/* 市场化占位标注（本期不开发上架售卖）。标签即全文，不再传 title——
              否则 Chip 会再渲染一份 sr-only「（市场化 · 敬请期待）」造成重复。 */}
          <Chip tone="neutral">{MARKET_STATUS_LABEL}</Chip>
        </span>
        {subtitle ? (
          <span className="text-xs text-[var(--ws-ink-soft)]">{subtitle}</span>
        ) : null}
        <span className="ws-mono block truncate text-xs text-[var(--ws-ink-faint)]">
          {item.asset_ref}
        </span>
        <span className="flex items-center gap-3 text-xs text-[var(--ws-ink-faint)]">
          入库于 {formatDate(item.granted_at)}
          <Link href={detailHref} className="text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]">
            查看详情 →
          </Link>
        </span>
        {/* 展开时懒加载 detail API 的 manifest.files[]，与详情页 AssetContents 同源 */}
        <LibraryInlineContents assetRef={item.asset_ref} fallbackView={view} />
        {state.phase === "denied" ? (
          <Link
            href={`/buy/${NAIL_PACK_PRODUCT_ID}`}
            className="text-xs text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]"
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
      <div className="flex shrink-0 items-center gap-2">
        <Button
          variant="wind"
          disabled={btn.disabled}
          loading={btn.loading}
          onClick={trigger}
          style={btn.color ? { color: btn.color, borderColor: btn.color } : undefined}
        >
          {/* unavailable = 禁用 + warning 点 pulse（UX §3.7 表） */}
          {state.phase === "unavailable" ? (
            <span
              className="ws-pulse inline-block h-2 w-2 rounded-full"
              style={{ backgroundColor: "var(--ws-warning)" }}
              aria-hidden
            />
          ) : null}
          {/* M1：下载按钮状态文案对读屏播报 */}
          <span role="status" aria-live="polite">
            {btn.label}
          </span>
        </Button>
        <Button
          variant="ghost"
          className="px-3"
          style={{ color: "var(--ws-error)" }}
          onClick={() => setDeleting(true)}
        >
          删除
        </Button>
      </div>
      {deleting ? (
        <DeleteConfirmModal
          title="从资产库移除"
          itemLabel={title}
          warning={
            isPaid
              ? "这是你购买的资产，移除后权益仍保留，日后可由站主恢复显示。"
              : undefined
          }
          onConfirm={() => del.mutate()}
          onClose={() => setDeleting(false)}
          busy={del.isPending}
        />
      ) : null}
    </div>
  );
}
