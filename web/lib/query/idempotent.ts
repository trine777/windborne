/**
 * 幂等键 mutation 包装（INTERACTION_SPEC §0.3）：
 * - 键在 mutation 实例创建时生成一次（crypto.randomUUID() 存入 ref），而非每次 mutate
 * - 重试 = 重放：失败后复用同键（服务端 idempotency_keys 去重 → 不会双下单/双锻造）
 * - 成功 = 意图完结 → 预备下一个新键
 * - 例外（必须换键）：ProviderUnavailable / ErrAmountSlotExhausted 后的重试 = 重新下单 → resetIntent()
 *   （ForgeQueueSaturated 相反：同键重放）
 * - 表单 dirty 后再提交 = 新业务意图 → 提交前调 resetIntent()
 */
"use client";

import { useMutation, type UseMutationOptions } from "@tanstack/react-query";
import { useRef } from "react";
import { ApiError } from "@/lib/api/client";

export function useIdempotentMutation<TIn, TOut>(
  fn: (vars: TIn, idempotencyKey: string) => Promise<TOut>,
  options?: Omit<UseMutationOptions<TOut, ApiError, TIn>, "mutationFn">,
) {
  const keyRef = useRef<string>(crypto.randomUUID());
  const m = useMutation<TOut, ApiError, TIn>({
    ...options,
    mutationFn: (v: TIn) => fn(v, keyRef.current),
    onSuccess: (data, vars, onMutateResult, context) => {
      keyRef.current = crypto.randomUUID(); // 成功=意图完结，预备下一个新意图
      return options?.onSuccess?.(data, vars, onMutateResult, context);
    },
  });
  /** 显式换新意图（换键 + reset） */
  const resetIntent = () => {
    keyRef.current = crypto.randomUUID();
    m.reset();
  };
  return { ...m, resetIntent };
}
