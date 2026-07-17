/**
 * 404（UX §4.3）：风线断开图形 + 「这里没有东西——风把它吹走了」。
 */
import Link from "next/link";
import { buttonClasses } from "@/components/ui/Button";
import { getServerT } from "@/lib/i18n/server";

export default async function NotFound() {
  const { t } = await getServerT();
  return (
    <main className="flex min-h-screen flex-col items-center justify-center gap-6 px-6">
      {/* 一条 --ws-line 线在中点断开 */}
      <div className="flex w-64 items-center gap-4" aria-hidden>
        <div className="h-px flex-1 bg-[var(--ws-line)]" />
        <div className="h-px flex-1 bg-[var(--ws-line)]" />
      </div>
      <p className="text-base text-[var(--ws-ink-soft)]">
        {t("misc.notFoundTitle")}
      </p>
      <div className="flex gap-3">
        <Link href="/" className={buttonClasses("secondary")}>
          {t("misc.notFoundBackHome")}
        </Link>
        <Link href="/forge" className={buttonClasses("ghost")}>
          {t("misc.notFoundBackWorkbench")}
        </Link>
      </div>
    </main>
  );
}
