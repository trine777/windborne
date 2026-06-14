/**
 * 轻量弹窗（UX §1.6 · K3 hairline 直角感）：背板遮罩 + 居中卡片；
 * Esc / 点遮罩关闭；打开时锁 body 滚动。无第三方依赖（不引 Radix Dialog，
 * 与现有 Toast 体系并行即可）。
 */
"use client";

import * as React from "react";

export interface ModalProps {
  open: boolean;
  title: string;
  onClose: () => void;
  children: React.ReactNode;
  /** 关闭按钮/遮罩点击是否禁用（提交在途时锁住） */
  busy?: boolean;
}

export function Modal({ open, title, onClose, children, busy = false }: ModalProps) {
  React.useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape" && !busy) onClose();
    };
    document.addEventListener("keydown", onKey);
    const prev = document.body.style.overflow;
    document.body.style.overflow = "hidden";
    return () => {
      document.removeEventListener("keydown", onKey);
      document.body.style.overflow = prev;
    };
  }, [open, busy, onClose]);

  if (!open) return null;

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center p-4"
      role="dialog"
      aria-modal="true"
      aria-label={title}
    >
      <div
        className="absolute inset-0 bg-[var(--ws-ink)]/30 backdrop-blur-[1px]"
        aria-hidden
        onClick={() => {
          if (!busy) onClose();
        }}
      />
      <div className="ws-fade-up relative z-10 flex w-full max-w-lg flex-col gap-4 rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-5 shadow-xl">
        <div className="flex items-center justify-between gap-4">
          <h2 className="text-lg">{title}</h2>
          <button
            className="text-[var(--ws-ink-faint)] hover:text-[var(--ws-ink)] disabled:opacity-40"
            onClick={onClose}
            disabled={busy}
            aria-label="关闭"
          >
            ✕
          </button>
        </div>
        {children}
      </div>
    </div>
  );
}
