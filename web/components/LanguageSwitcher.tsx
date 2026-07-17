"use client";

/** 三语切换器。选项顺序由 config.locales 统一维护。 */
import { localeNames, locales, type Locale } from "@/lib/i18n/config";
import { useLocale } from "@/lib/i18n/provider";

export function LanguageSwitcher({ className = "" }: { className?: string }) {
  const { locale, setLocale } = useLocale();
  return (
    <select
      value={locale}
      onChange={(event) => setLocale(event.target.value as Locale)}
      aria-label="语言 / اللغة / Language"
      className={`h-8 cursor-pointer rounded-[var(--ws-radius-sm,6px)] border-0 bg-transparent px-2 text-sm text-[var(--ws-ink-soft)] outline-none transition-colors hover:text-[var(--ws-ink)] focus-visible:ring-2 focus-visible:ring-[var(--ws-accent)] ${className}`}
    >
      {locales.map((item) => (
        <option key={item} value={item}>
          {localeNames[item]}
        </option>
      ))}
    </select>
  );
}
