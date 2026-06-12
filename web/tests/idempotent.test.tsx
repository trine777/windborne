/**
 * C3：useIdempotentMutation（ACCEPTANCE C3 / INTERACTION §0.3）。
 * - 重试 = 同键重放；resetIntent = 显式换键；成功 = 预备新键。
 */
import { describe, expect, it } from "vitest";
import { act, renderHook } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import type { ReactNode } from "react";
import { useIdempotentMutation } from "@/lib/query/idempotent";
import { ApiError } from "@/lib/api/client";

function makeWrapper() {
  const qc = new QueryClient({
    defaultOptions: { mutations: { retry: false } },
  });
  return function Wrapper({ children }: { children: ReactNode }) {
    return <QueryClientProvider client={qc}>{children}</QueryClientProvider>;
  };
}

describe("C3 useIdempotentMutation 幂等键语义", () => {
  it("失败重试同键；resetIntent 换键；成功后预备新键", async () => {
    const keys: string[] = [];
    let shouldFail = true;
    const fn = async (_v: number, key: string): Promise<string> => {
      keys.push(key);
      if (shouldFail) {
        throw new ApiError("ForgeQueueSaturated", 503, "queue full");
      }
      return "ok";
    };

    const { result } = renderHook(() => useIdempotentMutation(fn), {
      wrapper: makeWrapper(),
    });

    // ① 首次提交失败（K1）
    await act(async () => {
      await result.current.mutateAsync(1).catch(() => undefined);
    });
    // ② 重试 = 同键重放（ForgeQueueSaturated 语义：同键，§0.3）
    await act(async () => {
      await result.current.mutateAsync(1).catch(() => undefined);
    });
    expect(keys).toHaveLength(2);
    expect(keys[1]).toBe(keys[0]);

    // ③ resetIntent = 显式换键（ProviderUnavailable/ErrAmountSlotExhausted 重新下单语义）
    act(() => {
      result.current.resetIntent();
    });
    await act(async () => {
      await result.current.mutateAsync(2).catch(() => undefined);
    });
    expect(keys).toHaveLength(3);
    expect(keys[2]).not.toBe(keys[1]);

    // ④ 再次重试仍同键，直至成功
    shouldFail = false;
    await act(async () => {
      await result.current.mutateAsync(2);
    });
    expect(keys).toHaveLength(4);
    expect(keys[3]).toBe(keys[2]);

    // ⑤ 成功 = 意图完结 → 下一次 mutate 用新键
    await act(async () => {
      await result.current.mutateAsync(3);
    });
    expect(keys).toHaveLength(5);
    expect(keys[4]).not.toBe(keys[3]);
  });

  it("键为 UUID 形（crypto.randomUUID 生成）且实例创建即就绪", async () => {
    const keys: string[] = [];
    const fn = async (_v: null, key: string) => {
      keys.push(key);
      return null;
    };
    const { result } = renderHook(() => useIdempotentMutation(fn), {
      wrapper: makeWrapper(),
    });
    await act(async () => {
      await result.current.mutateAsync(null);
    });
    expect(keys[0]).toMatch(
      /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i,
    );
  });
});
