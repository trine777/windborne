/**
 * Toast store（UX_DESIGN §4.1）：右上堆叠 ≤3 条；成功 3s / 错误 6s / info 4s；
 * 同 code（dedupeKey）去重，轮询失败不刷屏。渲染件 = components/ui/Toast.tsx（Radix Toast）。
 */
import { create } from "zustand";

export type ToastKind = "success" | "error" | "info";

export interface ToastAction {
  label: string;
  href?: string;
  onClick?: () => void;
}

export interface ToastItem {
  id: string;
  kind: ToastKind;
  message: string;
  action?: ToastAction;
  duration: number;
  dedupeKey: string;
}

const DURATIONS: Record<ToastKind, number> = {
  success: 3_000,
  error: 6_000,
  info: 4_000,
};

const MAX_TOASTS = 3;

interface ToastStore {
  items: ToastItem[];
  push: (t: {
    kind: ToastKind;
    message: string;
    action?: ToastAction;
    dedupeKey?: string;
  }) => void;
  dismiss: (id: string) => void;
}

export const useToastStore = create<ToastStore>()((set, get) => ({
  items: [],
  push: (t) => {
    const dedupeKey = t.dedupeKey ?? t.message;
    if (get().items.some((i) => i.dedupeKey === dedupeKey)) return; // 同 code 去重
    const item: ToastItem = {
      id:
        typeof crypto !== "undefined" && "randomUUID" in crypto
          ? crypto.randomUUID()
          : String(Date.now() + Math.random()),
      kind: t.kind,
      message: t.message,
      action: t.action,
      duration: DURATIONS[t.kind],
      dedupeKey,
    };
    set((s) => ({ items: [...s.items, item].slice(-MAX_TOASTS) }));
  },
  dismiss: (id) => set((s) => ({ items: s.items.filter((i) => i.id !== id) })),
}));

export function toast(
  kind: ToastKind,
  message: string,
  opts?: { action?: ToastAction; dedupeKey?: string },
): void {
  useToastStore.getState().push({ kind, message, ...opts });
}
