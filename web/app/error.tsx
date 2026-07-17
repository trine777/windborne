/**
 * 全局 error boundary（UX §4.3）：不展示堆栈/内部细节（对齐 api_spec §0.1）。
 */
"use client";

import Link from "next/link";
import { Button, buttonClasses } from "@/components/ui/Button";
import { useT } from "@/lib/i18n/provider";

export default function GlobalError({
  reset,
}: {
  error: Error & { digest?: string };
  reset: () => void;
}) {
  const t = useT();
  return (
    <main className="flex min-h-screen flex-col items-center justify-center gap-6 px-6">
      <p className="text-base text-[var(--ws-ink-soft)]">
        {t("misc.errorTitle")}
      </p>
      <div className="flex gap-3">
        <Button variant="secondary" onClick={() => reset()}>
          {t("common.retry")}
        </Button>
        <Link href="/" className={buttonClasses("ghost")}>
          {t("misc.errorBackHome")}
        </Link>
      </div>
    </main>
  );
}
