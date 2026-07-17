/**
 * 测试助手：用 LocaleProvider 包裹被测组件，满足 useT()/useI18n() 的上下文依赖。
 * 默认 "en" locale（断言可读、与英文字典对位）；renderHook 场景用 i18nWrapper。
 */
import { render, type RenderOptions } from "@testing-library/react";
import { LocaleProvider } from "@/lib/i18n/provider";
import type { Locale } from "@/lib/i18n/config";
import type { ReactElement, ReactNode } from "react";

export function i18nWrapper(locale: Locale = "en") {
  return ({ children }: { children: ReactNode }) => (
    <LocaleProvider initialLocale={locale}>{children}</LocaleProvider>
  );
}

export function renderL(
  ui: ReactElement,
  locale: Locale = "en",
  options?: RenderOptions,
) {
  return render(
    <LocaleProvider initialLocale={locale}>{ui}</LocaleProvider>,
    options,
  );
}
