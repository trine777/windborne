/**
 * Toast 渲染件（UX §4.1）：Radix Toast，右上堆叠 ≤3 条（队列在 lib/toast.ts）。
 * 语义色左边线 + 纸面底 + hairline 边 + 浮层投影（K3：仅浮层允许投影）。
 */
"use client";

import * as RadixToast from "@radix-ui/react-toast";
import Link from "next/link";
import { useToastStore, type ToastKind } from "@/lib/toast";

const KIND_COLOR: Record<ToastKind, string> = {
  success: "var(--ws-success)",
  error: "var(--ws-error)",
  info: "var(--ws-info)",
};

export function ToastHost() {
  const items = useToastStore((s) => s.items);
  const dismiss = useToastStore((s) => s.dismiss);

  return (
    <RadixToast.Provider swipeDirection="right">
      {items.map((t) => (
        <RadixToast.Root
          key={t.id}
          duration={t.duration}
          onOpenChange={(open) => {
            if (!open) dismiss(t.id);
          }}
          className="flex items-center justify-between gap-3 rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper)] px-4 py-3 shadow-[var(--ws-shadow-lg)]"
          style={{ borderLeft: `2px solid ${KIND_COLOR[t.kind]}` }}
        >
          <RadixToast.Description className="text-sm text-[var(--ws-ink)]">
            {t.message}
          </RadixToast.Description>
          {t.action ? (
            <RadixToast.Action altText={t.action.label} asChild>
              {t.action.href ? (
                <Link
                  href={t.action.href}
                  className="shrink-0 text-xs text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]"
                >
                  {t.action.label}
                </Link>
              ) : (
                <button
                  onClick={t.action.onClick}
                  className="shrink-0 text-xs text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]"
                >
                  {t.action.label}
                </button>
              )}
            </RadixToast.Action>
          ) : null}
        </RadixToast.Root>
      ))}
      <RadixToast.Viewport className="fixed right-4 top-4 z-50 flex w-80 max-w-[calc(100vw-2rem)] flex-col gap-2 outline-none" />
    </RadixToast.Provider>
  );
}
