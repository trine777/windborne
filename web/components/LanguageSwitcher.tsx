"use client";

/** 语言切换器（双语 ar⇄en 简单切换）。显示「另一种语言」的名字,点击切换。 */
import { localeNames } from "@/lib/i18n/config";
import { useLocale } from "@/lib/i18n/provider";

export function LanguageSwitcher({ className = "" }: { className?: string }) {
  const { locale, setLocale } = useLocale();
  const other = locale === "ar" ? "en" : "ar";
  return (
    <button
      type="button"
      onClick={() => setLocale(other)}
      aria-label={`Switch language to ${localeNames[other]}`}
      className={`inline-flex h-8 items-center rounded-[var(--ws-radius-sm,6px)] px-2 text-sm text-[var(--ws-ink-soft)] transition-colors hover:text-[var(--ws-ink)] ${className}`}
    >
      {localeNames[other]}
    </button>
  );
}
