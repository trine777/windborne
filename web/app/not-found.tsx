/**
 * 404（UX §4.3）：风线断开图形 + 「这里没有东西——风把它吹走了」。
 */
import Link from "next/link";
import { buttonClasses } from "@/components/ui/Button";

export default function NotFound() {
  return (
    <main className="flex min-h-screen flex-col items-center justify-center gap-6 px-6">
      {/* 一条 --ws-line 线在中点断开 */}
      <div className="flex w-64 items-center gap-4" aria-hidden>
        <div className="h-px flex-1 bg-[var(--ws-line)]" />
        <div className="h-px flex-1 bg-[var(--ws-line)]" />
      </div>
      <p className="text-base text-[var(--ws-ink-soft)]">
        这里没有东西——风把它吹走了
      </p>
      <div className="flex gap-3">
        <Link href="/" className={buttonClasses("secondary")}>
          回首页
        </Link>
        <Link href="/forge" className={buttonClasses("ghost")}>
          回工作台
        </Link>
      </div>
    </main>
  );
}
