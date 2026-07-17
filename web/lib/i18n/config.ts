/**
 * i18n 配置（沙特市场:阿拉伯语优先）。
 * 双语 = ar（默认·RTL）+ en。中文留在代码注释,不进 UI 字典。
 * 切换语言写 cookie `locale`,服务端 layout 读 cookie 设 <html lang dir>（无闪烁）。
 */
export const locales = ["ar", "en"] as const;
export type Locale = (typeof locales)[number];

/** 阿拉伯语放第一位:既是数组首项,也是默认。 */
export const defaultLocale: Locale = "ar";

/** RTL 语言集（阿语 RTL,英语 LTR）。 */
const rtlLocales: ReadonlyArray<Locale> = ["ar"];

export function isRtl(locale: Locale): boolean {
  return rtlLocales.includes(locale);
}

export function dir(locale: Locale): "rtl" | "ltr" {
  return isRtl(locale) ? "rtl" : "ltr";
}

/** 语言切换器里显示的本地化名称。 */
export const localeNames: Record<Locale, string> = {
  ar: "العربية",
  en: "English",
};

export const LOCALE_COOKIE = "locale";

export function normalizeLocale(value: string | undefined | null): Locale {
  return value === "en" || value === "ar" ? value : defaultLocale;
}
