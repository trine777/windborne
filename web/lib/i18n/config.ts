/**
 * 前端语言配置。数组顺序同时决定语言选择器的展示顺序。
 * 切换语言写 cookie `locale`,服务端 layout 读 cookie 设 <html lang dir>（无闪烁）。
 */
export const locales = ["zh", "ar", "en"] as const;
export type Locale = (typeof locales)[number];

/** 中文为默认语言。 */
export const defaultLocale: Locale = "zh";

/** RTL 语言集（阿语 RTL，中文和英语 LTR）。 */
const rtlLocales: ReadonlyArray<Locale> = ["ar"];

export function isRtl(locale: Locale): boolean {
  return rtlLocales.includes(locale);
}

export function dir(locale: Locale): "rtl" | "ltr" {
  return isRtl(locale) ? "rtl" : "ltr";
}

/** 语言切换器里显示的本地化名称。 */
export const localeNames: Record<Locale, string> = {
  zh: "中文",
  ar: "العربية",
  en: "English",
};

/** Intl 使用的完整区域标记；UI locale 仍保持稳定短码。 */
export const localeTags: Record<Locale, string> = {
  zh: "zh-CN",
  ar: "ar-SA",
  en: "en-US",
};

export const LOCALE_COOKIE = "locale";

export function normalizeLocale(value: string | undefined | null): Locale {
  return locales.includes(value as Locale) ? (value as Locale) : defaultLocale;
}
