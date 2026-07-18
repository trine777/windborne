"use client";

import { useEffect, useState } from "react";
import { QueryClientProvider } from "@tanstack/react-query";
import { getQueryClient } from "@/lib/query/client";
import { ToastHost } from "@/components/ui/Toast";
import { LocaleProvider } from "@/lib/i18n/provider";
import { defaultLocale, type Locale } from "@/lib/i18n/config";
import { SessionBootstrap } from "@/components/auth/SessionBootstrap";

/**
 * mock 模式（ACCEPTANCE D3）：仅 dev 且 NEXT_PUBLIC_MOCK=1 时启用（A5 口径
 * `NEXT_PUBLIC_MOCK=1 npm run dev`）。守卫必须以 `process.env.NODE_ENV !== "production"`
 * 字面直写在 if 条件里（NODE_ENV 恒被构建器内联为常量）——production 构建该 if 为
 * 解析期死分支，webpack 跳过 import("@/mocks/browser") 依赖收集 → msw 零入产物。
 * 注意：NEXT_PUBLIC_MOCK 未定义时不会被内联，单靠它不能保证死分支消除，故双守卫。
 */
const MOCK_ENABLED =
  process.env.NODE_ENV !== "production" && process.env.NEXT_PUBLIC_MOCK === "1";

function useMockWorker(): boolean {
  const [ready, setReady] = useState(!MOCK_ENABLED);
  useEffect(() => {
    let cancelled = false;
    if (
      process.env.NODE_ENV !== "production" &&
      process.env.NEXT_PUBLIC_MOCK === "1"
    ) {
      void import("@/mocks/browser")
        .then(({ startWorker }) =>
          "serviceWorker" in navigator ? startWorker() : undefined,
        )
        .catch(() => undefined) // 启动失败不阻塞渲染（请求落网络层错，UI 自行兜底）
        .finally(() => {
          if (!cancelled) setReady(true);
        });
    }
    return () => {
      cancelled = true;
    };
  }, []);
  return ready;
}

export function Providers({
  children,
  initialLocale = defaultLocale,
}: {
  children: React.ReactNode;
  initialLocale?: Locale;
}) {
  const queryClient = getQueryClient();
  // mock 模式下 worker 就绪前不渲染页面树，避免首批请求漏过拦截
  const mockReady = useMockWorker();
  return (
    <LocaleProvider initialLocale={initialLocale}>
      <QueryClientProvider client={queryClient}>
        {mockReady ? (
          <>
            <SessionBootstrap />
            {children}
          </>
        ) : null}
        <ToastHost />
      </QueryClientProvider>
    </LocaleProvider>
  );
}
