/**
 * auth store（FRONTEND_TECH_DESIGN §5）：
 * - access（15min）只存内存（zustand，不持久化）
 * - refresh（30d）存 localStorage["wb_refresh"]
 * - setSession：先写 store 后写 storage，两写之间无 await（INTERACTION §0.1 硬规则 1）
 */
import { create } from "zustand";

export const WB_REFRESH_KEY = "wb_refresh";

export type AuthStatus = "unknown" | "authed" | "anon";

interface AuthState {
  access: string | null;
  status: AuthStatus;
  setSession: (jwt: string, refresh: string) => void;
  clearSession: () => void;
}

export const useAuthStore = create<AuthState>()((set) => ({
  access: null,
  status: "unknown",
  setSession: (jwt, refresh) => {
    set({ access: jwt, status: "authed" }); // ① store.access = jwt（内存）
    if (typeof window !== "undefined") {
      // ② 新 refresh 立即覆写 localStorage（一次一换，旧值作废）
      window.localStorage.setItem(WB_REFRESH_KEY, refresh);
    }
  },
  clearSession: () => {
    set({ access: null, status: "anon" });
    if (typeof window !== "undefined") {
      window.localStorage.removeItem(WB_REFRESH_KEY);
    }
  },
}));
