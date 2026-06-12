/**
 * 按钮五级体系（UX §1.6 · 2026-06-11 换肤裁决）：
 * Primary（navy 实底白字，主操作，每屏至多一个）/ Secondary（hairline 边）/ Ghost /
 * Danger（error 实底，仅 abandon）/ Wind（导出名保留兼容引用，语义 = accent 变体：
 * accent 边字，下载/数据流操作）。
 * 圆角一律 4px（K3 hairline 直角感）；loading = accent hairline 加载条
 * （全站无 spinner——旋转图形不属风隐词汇，UX §4.2）。
 */
import * as React from "react";

export type ButtonVariant = "primary" | "secondary" | "ghost" | "danger" | "wind";

const BASE =
  "inline-flex items-center justify-center gap-2 rounded-[var(--ws-radius-sm)] px-5 h-10 text-sm font-medium whitespace-nowrap transition-colors disabled:opacity-50 disabled:cursor-not-allowed select-none";

const VARIANTS: Record<ButtonVariant, string> = {
  primary:
    "bg-[var(--ws-navy)] text-[var(--ws-paper)] hover:bg-[var(--ws-navy-2)]",
  secondary:
    "bg-transparent border border-[var(--ws-line)] text-[var(--ws-ink)] hover:border-[var(--ws-navy)]",
  ghost:
    "bg-transparent text-[var(--ws-ink-soft)] hover:text-[var(--ws-ink)]",
  danger: "bg-[var(--ws-error)] text-[var(--ws-paper)] hover:opacity-90",
  // wind = accent 变体（旧名兼容保留）：accent 边字
  wind: "bg-transparent border border-[var(--ws-accent)] text-[var(--ws-accent)] hover:border-[var(--ws-accent-d)] hover:text-[var(--ws-accent-d)]",
};

/** 供 Link 等非 button 元素套用按钮外观（server component 可用） */
export function buttonClasses(
  variant: ButtonVariant = "secondary",
  className = "",
): string {
  return `${BASE} ${VARIANTS[variant]} ${className}`;
}

export interface ButtonProps
  extends React.ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: ButtonVariant;
  loading?: boolean;
}

export function Button({
  variant = "secondary",
  loading = false,
  disabled,
  className = "",
  children,
  ...rest
}: ButtonProps) {
  return (
    <button
      className={buttonClasses(variant, className)}
      disabled={disabled || loading}
      {...rest}
    >
      {loading ? <span className="ws-windbar w-6 shrink-0" aria-hidden /> : null}
      {children}
    </button>
  );
}
