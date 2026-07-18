/**
 * 单飞行轮换 + 会话清理 + 登出（INTERACTION_SPEC §0.1 / §1.4；FRONTEND_TECH_DESIGN §5）。
 * refreshOnce() 为模块级 promise 单例：进行中则返回同一 promise；settle 后清空引用。
 */
import { useAuthStore, WB_REFRESH_KEY } from "./store";
import { getQueryClient } from "@/lib/query/client";

let inflight: Promise<string | null> | null = null;

/** 并发请求共享同一次轮换；成功返回新 access jwt，失败返回 null（已执行会话清理） */
export function refreshOnce(): Promise<string | null> {
  if (inflight) return inflight;
  inflight = doRefresh().finally(() => {
    inflight = null;
  });
  return inflight;
}

async function doRefresh(): Promise<string | null> {
  if (typeof window === "undefined") return null;

  // localStorage is shared by every tab, while the module-level `inflight`
  // promise is not. Because refresh tokens rotate exactly once, two tabs
  // refreshing together would otherwise reuse the same old token and make the
  // backend revoke the whole family. Web Locks serializes that critical
  // section across tabs; each waiter re-reads localStorage after acquiring it.
  if (typeof navigator !== "undefined" && navigator.locks) {
    return navigator.locks.request("windborne-auth-refresh", doRefreshUnlocked);
  }
  return doRefreshUnlocked();
}

async function doRefreshUnlocked(): Promise<string | null> {
  const refresh = window.localStorage.getItem(WB_REFRESH_KEY);
  if (!refresh) {
    dropSession();
    return null;
  }
  let res: Response;
  try {
    res = await fetch("/v1/auth/refresh", {
      method: "POST",
      headers: { "Content-Type": "application/json", Accept: "application/json" },
      body: JSON.stringify({ refresh }),
    });
  } catch {
    // 网络层失败：不清会话（refresh 仍可能有效），由调用方决定去向
    return null;
  }
  if (!res.ok) {
    // Only an authentication rejection proves the persisted session is bad.
    // A transient 429/5xx must not turn a page refresh into a logout.
    if (res.status === 401 || res.status === 403) dropSession();
    return null;
  }
  const body = (await res.json()) as { jwt: string; refresh: string };
  // 先写 store 后写 storage（setSession 内同步两写，无 await）——新 refresh 立即覆写
  useAuthStore.getState().setSession(body.jwt, body.refresh);
  return body.jwt;
}

/** 会话清理（§0.1 右列 ①-③）：清 store + 删 wb_refresh + queryClient.clear()，不导航 */
export function dropSession(): void {
  useAuthStore.getState().clearSession(); // 含删 localStorage["wb_refresh"]
  getQueryClient().clear();
}

/** §0.1 右列 ④：跳 /login?next=<当前路径> */
export function redirectToLogin(): void {
  if (typeof window === "undefined") return;
  const next = encodeURIComponent(
    window.location.pathname + window.location.search,
  );
  window.location.replace(`/login?next=${next}`);
}

/** AccountSuspended 全局兜底后段（§0.1-5）：登出清理 → 跳 / */
export function purgeSessionAndGoHome(): void {
  dropSession();
  if (typeof window !== "undefined") window.location.replace("/");
}

/**
 * 登出（§1.4）：① POST /v1/auth/logout {refresh}（fire-and-forget，无视结果——revoke 幂等）
 * ② 清 zustand ③ 删 wb_refresh ④ queryClient.clear() ⑤ 跳 /
 */
export function logout(): void {
  if (typeof window === "undefined") return;
  const refresh = window.localStorage.getItem(WB_REFRESH_KEY);
  if (refresh) {
    void fetch("/v1/auth/logout", {
      method: "POST",
      headers: { "Content-Type": "application/json", Accept: "application/json" },
      body: JSON.stringify({ refresh }),
      keepalive: true,
    }).catch(() => undefined);
  }
  dropSession();
  window.location.replace("/");
}
