import { ar, en, zh } from "./dictionaries";
import {
  type Locale,
  defaultLocale,
  localeTags,
  normalizeLocale,
} from "./config";

const dictionaries = { zh, ar, en } as const;
type TVars = Record<string, string | number>;

function getByPath(obj: unknown, path: string): string | undefined {
  let current: unknown = obj;
  for (const key of path.split(".")) {
    if (current == null || typeof current !== "object") return undefined;
    current = (current as Record<string, unknown>)[key];
  }
  return typeof current === "string" ? current : undefined;
}

export function translate(locale: Locale, path: string, vars?: TVars): string {
  let value =
    getByPath(dictionaries[locale], path) ??
    getByPath(dictionaries[defaultLocale], path) ??
    path;
  if (vars) {
    for (const [key, raw] of Object.entries(vars)) {
      const replacement =
        typeof raw === "number"
          ? new Intl.NumberFormat(localeTags[locale]).format(raw)
          : raw;
      value = value.replace(new RegExp(`\\{${key}\\}`, "g"), replacement);
    }
  }
  return value;
}

/** Provider 外的客户端基础设施（如 API 拦截器）使用当前文档语言取词。 */
export function translateDocument(path: string, vars?: TVars): string {
  const locale =
    typeof document === "undefined"
      ? defaultLocale
      : normalizeLocale(document.documentElement.lang);
  return translate(locale, path, vars);
}
