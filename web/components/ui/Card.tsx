/**
 * 卡片（UX §1.3 · K3）：纸面（--ws-paper-2）+ hairline 边（--ws-line）+ 无阴影；
 * interactive 时 hover 仅 border 变 navy（不加阴影不加辉光）。
 */
import * as React from "react";

export interface CardProps extends React.HTMLAttributes<HTMLDivElement> {
  interactive?: boolean;
}

export function Card({
  interactive = false,
  className = "",
  children,
  ...rest
}: CardProps) {
  const hover = interactive
    ? "transition-colors hover:border-[var(--ws-navy)] cursor-pointer"
    : "";
  return (
    <div
      className={`bg-[var(--ws-paper-2)] border border-[var(--ws-line)] rounded-[var(--ws-radius-md)] p-4 ${hover} ${className}`}
      {...rest}
    >
      {children}
    </div>
  );
}
