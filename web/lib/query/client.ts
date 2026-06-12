/**
 * QueryClient 单例（浏览器侧）：lib 层（auth/refresh）需要在组件树外执行 queryClient.clear()，
 * 因此以模块级单例供 Providers 与 lib 共享。服务端每次新建（避免请求间串缓存）。
 * 全局默认 = INTERACTION_SPEC §0.4：失焦暂停轮询 + 回焦 refetch（收银台页单独覆写）。
 */
import { QueryClient } from "@tanstack/react-query";

let browserClient: QueryClient | undefined;

function makeQueryClient(): QueryClient {
  return new QueryClient({
    defaultOptions: {
      queries: {
        refetchOnWindowFocus: true, // §0.4：回焦立即 refetch 一次后恢复间隔
        refetchIntervalInBackground: false, // §0.4：失焦/隐藏页即暂停轮询
        staleTime: 15_000,
        retry: (failureCount, error) => {
          // 4xx 业务分支不重试（ApiError.http 鸭子类型，避免 lib 环依赖）
          const http = (error as { http?: number }).http;
          if (typeof http === "number" && http >= 400 && http < 500) return false;
          return failureCount < 2;
        },
      },
      mutations: { retry: false }, // 重试语义由幂等键机制接管（§0.3）
    },
  });
}

export function getQueryClient(): QueryClient {
  if (typeof window === "undefined") return makeQueryClient();
  return (browserClient ??= makeQueryClient());
}
