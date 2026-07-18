"use client";

/** 三语切换器。选项顺序由 config.locales 统一维护。 */
import { localeNames, locales, type Locale } from "@/lib/i18n/config";
import { useLocale } from "@/lib/i18n/provider";
import { useRouter } from "next/navigation";

export function LanguageSwitcher({ className = "" }: { className?: string }) {
  const { locale, setLocale } = useLocale();
  const router = useRouter();
  return (
    <select
      value={locale}
      onChange={(event) => {
        setLocale(event.target.value as Locale);
        // 刷新 server components / metadata；客户端组件仍由 Provider 即时更新。
        router.refresh();
      }}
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
