/**
 * 统一弹窗（UX §1.6 · K3 hairline 直角感）：Radix Dialog 负责 portal、焦点陷阱、
 * Esc、焦点恢复和滚动锁；本组件只保留站内视觉与 busy 关闭门禁。
 */
"use client";

import * as React from "react";
import * as Dialog from "@radix-ui/react-dialog";
import { useT } from "@/lib/i18n/provider";

export interface ModalProps {
  open: boolean;
  title: string;
  onClose: () => void;
  children: React.ReactNode;
  /** 关闭按钮/遮罩点击是否禁用（提交在途时锁住） */
  busy?: boolean;
}

export function Modal({ open, title, onClose, children, busy = false }: ModalProps) {
  const t = useT();
  const returnFocusRef = React.useRef<HTMLElement | null>(null);
  return (
    <Dialog.Root
      open={open}
      onOpenChange={(nextOpen) => {
        if (!nextOpen && !busy) onClose();
      }}
    >
      <Dialog.Portal>
        <Dialog.Overlay className="fixed inset-0 z-50 bg-[var(--ws-ink)]/30 backdrop-blur-[1px]" />
        <Dialog.Content
          aria-describedby={undefined}
          className="ws-fade-up fixed left-1/2 top-1/2 z-50 flex max-h-[calc(100dvh-2rem)] w-[calc(100vw-2rem)] max-w-lg -translate-x-1/2 -translate-y-1/2 flex-col gap-4 overflow-y-auto rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-5 shadow-[var(--ws-shadow-lg)]"
          onEscapeKeyDown={(event) => {
            if (busy) event.preventDefault();
          }}
          onOpenAutoFocus={() => {
            returnFocusRef.current =
              document.activeElement instanceof HTMLElement
                ? document.activeElement
                : null;
          }}
          onCloseAutoFocus={(event) => {
            // Modal 的触发按钮在 Root 外部，显式恢复到打开前的焦点元素。
            event.preventDefault();
            returnFocusRef.current?.focus();
            returnFocusRef.current = null;
          }}
          onPointerDownOutside={(event) => {
            if (busy) event.preventDefault();
          }}
          onInteractOutside={(event) => {
            if (busy) event.preventDefault();
          }}
        >
          <div className="flex items-center justify-between gap-4">
            <Dialog.Title className="text-lg">{title}</Dialog.Title>
            <Dialog.Close asChild disabled={busy}>
              <button
                className="text-[var(--ws-ink-faint)] hover:text-[var(--ws-ink)] disabled:opacity-40"
                disabled={busy}
                aria-label={t("common.close")}
              >
                ✕
              </button>
            </Dialog.Close>
          </div>
          {children}
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
}
