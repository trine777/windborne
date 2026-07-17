"use client";

/**
 * 客户端 i18n provider。初始 locale 由服务端 layout 读 cookie 传入（SSR/CSR 一致,无闪烁）。
 * 切换语言:写 cookie + 更新 <html lang dir> + 重渲染。
 * t(path):点路径取词;当前 locale 缺 key → 回退默认 locale → 回退 path 本身（增量迁移安全）。
 */
import {
  createContext,
  useCallback,
  useContext,
  useMemo,
  useState,
  type ReactNode,
} from "react";
import { ar, en, zh } from "./dictionaries";
import {
  type Locale,
  defaultLocale,
  dir,
  LOCALE_COOKIE,
  normalizeLocale,
} from "./config";

const dictionaries = { zh, ar, en } as const;

type TVars = Record<string, string | number>;
type I18nValue = {
  locale: Locale;
  setLocale: (l: Locale) => void;
  t: (path: string, vars?: TVars) => string;
};

const I18nContext = createContext<I18nValue | null>(null);

function getByPath(obj: unknown, path: string): string | undefined {
  let cur: unknown = obj;
  for (const key of path.split(".")) {
    if (cur == null || typeof cur !== "object") return undefined;
    cur = (cur as Record<string, unknown>)[key];
  }
  return typeof cur === "string" ? cur : undefined;
}

export function LocaleProvider({
  initialLocale,
  children,
}: {
  initialLocale: Locale;
  children: ReactNode;
}) {
  const [locale, setLocaleState] = useState<Locale>(initialLocale);

  const setLocale = useCallback((next: Locale) => {
    const l = normalizeLocale(next);
    setLocaleState(l);
    if (typeof document !== "undefined") {
      document.cookie = `${LOCALE_COOKIE}=${l}; path=/; max-age=31536000; samesite=lax`;
      document.documentElement.lang = l;
      document.documentElement.dir = dir(l);
    }
  }, []);

  const t = useCallback(
    (path: string, vars?: TVars) => {
      let s =
        getByPath(dictionaries[locale], path) ??
        getByPath(dictionaries[defaultLocale], path) ??
        path;
      if (vars) {
        for (const [k, v] of Object.entries(vars)) {
          s = s.replace(new RegExp(`\\{${k}\\}`, "g"), String(v));
        }
      }
      return s;
    },
    [locale],
  );

  const value = useMemo<I18nValue>(
    () => ({ locale, setLocale, t }),
    [locale, setLocale, t],
  );

  return <I18nContext.Provider value={value}>{children}</I18nContext.Provider>;
}

export function useI18n(): I18nValue {
  const ctx = useContext(I18nContext);
  if (!ctx) throw new Error("useI18n must be used within <LocaleProvider>");
  return ctx;
}

/** 取翻译函数。用法:const t = useT(); t("landing.heroTitle") */
export function useT() {
  return useI18n().t;
}

/** 取当前语言 + 切换器。用法:const { locale, setLocale } = useLocale() */
export function useLocale() {
  const { locale, setLocale } = useI18n();
  return { locale, setLocale };
}
