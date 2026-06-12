/**
 * 全局 error boundary（UX §4.3）：不展示堆栈/内部细节（对齐 api_spec §0.1）。
 */
"use client";

import Link from "next/link";
import { Button, buttonClasses } from "@/components/ui/Button";

export default function GlobalError({
  reset,
}: {
  error: Error & { digest?: string };
  reset: () => void;
}) {
  return (
    <main className="flex min-h-screen flex-col items-center justify-center gap-6 px-6">
      <p className="text-base text-[var(--ws-ink-soft)]">
        主控台遇到了一个意外错误
      </p>
      <div className="flex gap-3">
        <Button variant="secondary" onClick={() => reset()}>
          重试
        </Button>
        <Link href="/" className={buttonClasses("ghost")}>
          回首页
        </Link>
      </div>
    </main>
  );
}
