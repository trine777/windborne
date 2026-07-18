/**
 * C1：refreshOnce 单飞行（ACCEPTANCE C1 / INTERACTION §0.1）。
 * - 并发 N 请求撞 401 → 轮换恰一次 + 全部重放成功（各恰一次，带新 access）
 * - refresh 401 → 清 store（access=null/status=anon）+ 删 wb_refresh
 * - 单飞行：进行中重入返回同一 promise
 */
import { beforeEach, describe, expect, it, vi } from "vitest";
import { apiFetch } from "@/lib/api/client";
import { refreshOnce } from "@/lib/auth/refresh";
import { useAuthStore, WB_REFRESH_KEY } from "@/lib/auth/store";

function jsonRes(status: number, body: unknown, headers?: Record<string, string>) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json", ...headers },
  });
}

const NEW_JWT = "mock_jwt_rotated";
const NEW_REFRESH = "mock_refresh_rotated";

describe("C1 refreshOnce 单飞行轮换重放", () => {
  beforeEach(() => {
    window.localStorage.clear();
    useAuthStore.getState().clearSession();
    vi.unstubAllGlobals();
  });

  it("并发 5 请求 401 → 轮换恰一次，全部重放成功", async () => {
    useAuthStore.getState().setSession("stale_jwt", "old_refresh");

    let refreshCalls = 0;
    const replayAuths: string[] = [];
    const fetchMock = vi.fn(
      async (input: RequestInfo | URL, init?: RequestInit) => {
        const url = String(input);
        if (url === "/v1/auth/refresh") {
          refreshCalls += 1;
          // 模拟在途窗口，让全部并发请求共享同一 inflight promise
          await new Promise((r) => setTimeout(r, 20));
          return jsonRes(200, { jwt: NEW_JWT, refresh: NEW_REFRESH });
        }
        const auth =
          (init?.headers as Record<string, string> | undefined)?.Authorization ?? "";
        if (auth === `Bearer ${NEW_JWT}`) {
          replayAuths.push(auth);
          return jsonRes(200, { ok: true, url });
        }
        return jsonRes(401, { error: { code: "AuthFailed", message: "expired" } });
      },
    );
    vi.stubGlobal("fetch", fetchMock);

    const results = await Promise.all([
      apiFetch<{ ok: boolean }>("/me/wallet"),
      apiFetch<{ ok: boolean }>("/me/library"),
      apiFetch<{ ok: boolean }>("/me/orders"),
      apiFetch<{ ok: boolean }>("/me/skills"),
      apiFetch<{ ok: boolean }>("/me/dashboard"),
    ]);

    // 轮换恰一次
    expect(refreshCalls).toBe(1);
    // 全部重放成功（各恰一次：5 首发 + 1 refresh + 5 重放）
    expect(results.every((r) => r.ok)).toBe(true);
    expect(replayAuths).toHaveLength(5);
    expect(fetchMock).toHaveBeenCalledTimes(11);
    // 新 token 双写落地（先 store 后 storage）
    expect(useAuthStore.getState().access).toBe(NEW_JWT);
    expect(window.localStorage.getItem(WB_REFRESH_KEY)).toBe(NEW_REFRESH);
  });

  it("refresh 401（过期/重用整族吊销）→ 清 store + 删 wb_refresh", async () => {
    useAuthStore.getState().setSession("stale_jwt", "revoked_refresh");
    vi.stubGlobal(
      "fetch",
      vi.fn(async () =>
        jsonRes(401, { error: { code: "AuthFailed", message: "family revoked" } }),
      ),
    );

    const jwt = await refreshOnce();

    expect(jwt).toBeNull();
    expect(useAuthStore.getState().access).toBeNull();
    expect(useAuthStore.getState().status).toBe("anon");
    expect(window.localStorage.getItem(WB_REFRESH_KEY)).toBeNull();
  });

  it("单飞行：进行中重入共享同一 promise，仍只轮换一次", async () => {
    useAuthStore.getState().setSession("stale_jwt", "old_refresh");
    let refreshCalls = 0;
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => {
        refreshCalls += 1;
        await new Promise((r) => setTimeout(r, 10));
        return jsonRes(200, { jwt: NEW_JWT, refresh: NEW_REFRESH });
      }),
    );

    const p1 = refreshOnce();
    const p2 = refreshOnce();
    expect(p1).toBe(p2); // 同一 inflight promise
    const [a, b] = await Promise.all([p1, p2]);
    expect(a).toBe(NEW_JWT);
    expect(b).toBe(NEW_JWT);
    expect(refreshCalls).toBe(1);

    // settle 后引用清空：再次调用是新一轮轮换
    await refreshOnce();
    expect(refreshCalls).toBe(2);
  });

  it("有 Web Locks 时把轮换放入跨标签页互斥区", async () => {
    useAuthStore.getState().setSession("stale_jwt", "old_refresh");
    const request = vi.fn(async (_name: string, callback: () => Promise<string | null>) =>
      callback(),
    );
    Object.defineProperty(window.navigator, "locks", {
      value: { request },
      configurable: true,
    });
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => jsonRes(200, { jwt: NEW_JWT, refresh: NEW_REFRESH })),
    );

    await expect(refreshOnce()).resolves.toBe(NEW_JWT);
    expect(request).toHaveBeenCalledTimes(1);
    expect(request.mock.calls[0]?.[0]).toBe("windborne-auth-refresh");

    Object.defineProperty(window.navigator, "locks", {
      value: undefined,
      configurable: true,
    });
  });

  it("无 wb_refresh 时不发请求，直接清会话返回 null", async () => {
    const fetchMock = vi.fn();
    vi.stubGlobal("fetch", fetchMock);
    const jwt = await refreshOnce();
    expect(jwt).toBeNull();
    expect(fetchMock).not.toHaveBeenCalled();
    expect(useAuthStore.getState().status).toBe("anon");
  });
});
