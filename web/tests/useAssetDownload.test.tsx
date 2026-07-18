/**
 * C4：useAssetDownload 七态状态机（ACCEPTANCE C4 / INTERACTION §4.1 / 水域 J2）。
 * fake timers 驱动：202 指数退避→200 / 403 / 410 / 503 退避 / 5min 封顶 timeout / 过期重签。
 * signed_url 用 hash URL（jsdom 仅实现 hash 导航，避免 window.location.assign 噪音）。
 */
import type { ReactNode } from "react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { act, renderHook } from "@testing-library/react";
import { useAssetDownload } from "@/components/download/useAssetDownload";
import { LocaleProvider } from "@/lib/i18n/provider";

/** i18n provider 包裹（hook 内 errorView/toast 经 useT 取词；默认 locale ar 即可） */
const wrapper = ({ children }: { children: ReactNode }) => (
  <LocaleProvider initialLocale="ar">{children}</LocaleProvider>
);

type Spec =
  | { status: 200; body?: unknown }
  | { status: 202; retryAfter?: string }
  | { status: 403 | 410 | 503; code: string };

function makeRes(spec: Spec): Response {
  if (spec.status === 200) {
    return new Response(
      JSON.stringify(
        spec.body ?? {
          signed_url: "#mock-signed-download",
          expires_at: new Date(Date.now() + 600_000).toISOString(),
        },
      ),
      { status: 200, headers: { "Content-Type": "application/json" } },
    );
  }
  if (spec.status === 202) {
    return new Response(
      JSON.stringify({ error: { code: "DownloadPending", message: "grant in flight" } }),
      {
        status: 202,
        headers: {
          "Content-Type": "application/json",
          ...(spec.retryAfter ? { "Retry-After": spec.retryAfter } : {}),
        },
      },
    );
  }
  return new Response(
    JSON.stringify({ error: { code: spec.code, message: "mock" } }),
    { status: spec.status, headers: { "Content-Type": "application/json" } },
  );
}

let queue: Spec[] = [];
let fetchMock: ReturnType<typeof vi.fn>;

async function flush() {
  await act(async () => {
    await vi.advanceTimersByTimeAsync(0);
  });
}

async function advance(ms: number) {
  await act(async () => {
    await vi.advanceTimersByTimeAsync(ms);
  });
}

describe("C4 useAssetDownload 七态状态机", () => {
  beforeEach(() => {
    vi.useFakeTimers();
    queue = [];
    fetchMock = vi.fn(async () => makeRes(queue.shift() ?? { status: 200 }));
    vi.stubGlobal("fetch", fetchMock);
  });

  afterEach(() => {
    vi.useRealTimers();
    vi.unstubAllGlobals();
  });

  it("202(Retry-After=2) → preparing → 200 → done → 2s 后回 idle", async () => {
    queue = [{ status: 202, retryAfter: "2" }, { status: 200 }];
    const { result } = renderHook(() => useAssetDownload("asset_a"), { wrapper });
    expect(result.current.state.phase).toBe("idle");

    act(() => result.current.trigger());
    await flush();
    expect(result.current.state).toEqual({
      phase: "preparing",
      retryAfterSec: 2,
      elapsedSec: 0,
    });

    await advance(2_000);
    expect(result.current.state.phase).toBe("done");
    expect(fetchMock).toHaveBeenCalledTimes(2);

    await advance(2_000); // DONE_REVERT_MS
    expect(result.current.state.phase).toBe("idle");
  });

  it("202 头缺省 → 本地指数 3,6 退避；在途态不可重入", async () => {
    queue = [{ status: 202 }, { status: 202 }, { status: 200 }];
    const { result } = renderHook(() => useAssetDownload("asset_b"), { wrapper });
    act(() => result.current.trigger());
    await flush();
    expect(result.current.state).toMatchObject({ phase: "preparing", retryAfterSec: 3 });

    // preparing 在途重入 = no-op（不重置计时窗）
    act(() => result.current.trigger());
    expect(fetchMock).toHaveBeenCalledTimes(1);

    await advance(3_000);
    expect(result.current.state).toMatchObject({ phase: "preparing", retryAfterSec: 6 });
    await advance(6_000);
    expect(result.current.state.phase).toBe("done");
    expect(fetchMock).toHaveBeenCalledTimes(3);
  });

  it("403 AssetNotEntitled → denied", async () => {
    queue = [{ status: 403, code: "AssetNotEntitled" }];
    const { result } = renderHook(() => useAssetDownload("asset_c"), { wrapper });
    act(() => result.current.trigger());
    await flush();
    expect(result.current.state).toEqual({ phase: "denied" });
  });

  it("410 AssetGone → gone（终态，重入仍可走 trigger 重置）", async () => {
    queue = [{ status: 410, code: "AssetGone" }, { status: 200 }];
    const { result } = renderHook(() => useAssetDownload("asset_d"), { wrapper });
    act(() => result.current.trigger());
    await flush();
    expect(result.current.state).toEqual({ phase: "gone" });

    // Support may restore the object after the terminal 410. Manual retry
    // must re-enter the request path without requiring a page reload.
    act(() => result.current.trigger());
    await flush();
    expect(result.current.state.phase).toBe("done");
    expect(fetchMock).toHaveBeenCalledTimes(2);
  });

  it("503 ObjectStoreUnavailable → unavailable 退避 → 200 done", async () => {
    queue = [{ status: 503, code: "ObjectStoreUnavailable" }, { status: 200 }];
    const { result } = renderHook(() => useAssetDownload("asset_e"), { wrapper });
    act(() => result.current.trigger());
    await flush();
    expect(result.current.state).toEqual({ phase: "unavailable", nextRetryInSec: 3 });
    await advance(3_000);
    expect(result.current.state.phase).toBe("done");
  });

  it("Retry-After 超出 5min 封顶窗 → timeout；retry 重入重置计时窗", async () => {
    queue = [{ status: 202, retryAfter: "301" }, { status: 200 }];
    const { result } = renderHook(() => useAssetDownload("asset_f"), { wrapper });
    act(() => result.current.trigger());
    await flush();
    expect(result.current.state).toEqual({ phase: "timeout" });

    // timeout 态 CTA：retry === trigger，重置计时窗后正常完成
    act(() => result.current.retry());
    await flush();
    expect(result.current.state.phase).toBe("done");
  });

  it("反复 202 累计逼近 5min 封顶 → timeout", async () => {
    // 每轮 Retry-After 60s：0+60, 60+60, … 240+60=300 不超；300+60>300 → 第 6 轮 timeout
    queue = Array.from({ length: 6 }, () => ({ status: 202, retryAfter: "60" }) as Spec);
    const { result } = renderHook(() => useAssetDownload("asset_g"), { wrapper });
    act(() => result.current.trigger());
    await flush();
    for (let i = 0; i < 5; i += 1) {
      expect(result.current.state.phase).toBe("preparing");
      await advance(60_000);
    }
    expect(result.current.state).toEqual({ phase: "timeout" });
    expect(fetchMock).toHaveBeenCalledTimes(6);
  });

  it("过期重签 = done 回 idle 后重入 trigger 重调端点（无中间态）", async () => {
    queue = [{ status: 200 }, { status: 200 }];
    const { result } = renderHook(() => useAssetDownload("asset_h"), { wrapper });
    act(() => result.current.trigger());
    await flush();
    expect(result.current.state.phase).toBe("done");
    await advance(2_000);
    expect(result.current.state.phase).toBe("idle");

    // signed_url 已过期不缓存：重入即重调端点重签
    act(() => result.current.trigger());
    await flush();
    expect(result.current.state.phase).toBe("done");
    expect(fetchMock).toHaveBeenCalledTimes(2);
  });
});
