/**
 * 纸面 shimmer 骨架（UX §4.2 · K4）：paper-2 底，paper-2→line-soft 微光横扫 1.6s。
 * 形态对位：列表 = 卡片形 ×3；大数 = 单条短骨架。
 */
import * as React from "react";

export function Skeleton({
  className = "",
  ...rest
}: React.HTMLAttributes<HTMLDivElement>) {
  return <div className={`ws-skeleton ${className}`} aria-hidden {...rest} />;
}

/** 列表加载态标准型：卡片形骨架 ×3（INTERACTION §5.3，布局与真实行同构防跳动） */
export function ListSkeleton({ rows = 3 }: { rows?: number }) {
  return (
    <div className="flex flex-col gap-3">
      {Array.from({ length: rows }).map((_, i) => (
        <Skeleton key={i} className="h-16 w-full rounded-[var(--ws-radius-md)]" />
      ))}
    </div>
  );
}
