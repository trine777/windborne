/**
 * 状态 chip（UX §1.6 · K3）：4px 直角感圆角 + hairline 边；状态点（8px 圆点）+ 文字是标准型；
 * 进行中的态可加 pulse，终态禁动画。
 */
import * as React from "react";

export type ChipTone = "info" | "warning" | "error" | "success" | "neutral";

const TONE_COLOR: Record<ChipTone, string> = {
  info: "var(--ws-info)",
  warning: "var(--ws-warning)",
  error: "var(--ws-error)",
  success: "var(--ws-success)",
  neutral: "var(--ws-ink-faint)",
};

export interface ChipProps {
  tone?: ChipTone;
  /** 自定义色（K5 节点态色等），优先于 tone */
  color?: string;
  /** 进行中 pulse（终态禁用） */
  pulse?: boolean;
  /** 显示 8px 状态点 */
  dot?: boolean;
  className?: string;
  title?: string;
  children: React.ReactNode;
}

export function Chip({
  tone = "neutral",
  color,
  pulse = false,
  dot = true,
  className = "",
  title,
  children,
}: ChipProps) {
  const c = color ?? TONE_COLOR[tone];
  return (
    <span
      title={title}
      className={`inline-flex items-center gap-1.5 whitespace-nowrap rounded-[var(--ws-radius-sm)] border px-2.5 py-0.5 text-xs ${className}`}
      style={{ borderColor: "var(--ws-line)", color: c }}
    >
      {dot ? (
        <span
          aria-hidden
          className={`inline-block h-2 w-2 rounded-full ${pulse ? "ws-pulse" : ""}`}
          style={{ backgroundColor: c }}
        />
      ) : null}
      {children}
      {/* M2：title 仅 hover 可见——读屏经 sr-only 同步可达 */}
      {title ? <span className="sr-only">（{title}）</span> : null}
    </span>
  );
}
