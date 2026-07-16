/**
 * 滚动加载 sentinel（INTERACTION §5.2）：IntersectionObserver rootMargin 200px；
 * 加载中尾部 1 行 skeleton + accent hairline 加载条；到底且总数>0 → 「已经到底了」。
 */
"use client";

import { useEffect, useRef } from "react";
import { Skeleton } from "./Skeleton";
import { useT } from "@/lib/i18n/provider";

export function InfiniteSentinel({
  hasNextPage,
  isFetchingNextPage,
  fetchNextPage,
  loadedCount,
}: {
  hasNextPage: boolean;
  isFetchingNextPage: boolean;
  fetchNextPage: () => void;
  loadedCount: number;
}) {
  const t = useT();
  const ref = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    const io = new IntersectionObserver(
      (entries) => {
        if (
          entries.some((e) => e.isIntersecting) &&
          hasNextPage &&
          !isFetchingNextPage
        ) {
          fetchNextPage();
        }
      },
      { rootMargin: "200px" },
    );
    io.observe(el);
    return () => io.disconnect();
  }, [hasNextPage, isFetchingNextPage, fetchNextPage]);

  return (
    <div ref={ref} className="py-3">
      {isFetchingNextPage ? (
        <div className="flex flex-col gap-2">
          <Skeleton className="h-12 w-full" />
          <div className="ws-windbar w-full" />
        </div>
      ) : !hasNextPage && loadedCount > 0 ? (
        <p className="text-center text-xs text-[var(--ws-ink-faint)]">
          {t("misc.reachedEnd")}
        </p>
      ) : null}
    </div>
  );
}
