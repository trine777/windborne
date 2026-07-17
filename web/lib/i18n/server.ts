/**
 * 服务端取词（server component 用）。读 cookie 定 locale,直接用字典。
 * 注意:调用 cookies() 会让该路由变为动态渲染（dynamic）——landing 等 SEO 面据此本地化 SSR。
 * 客户端组件请改用 useT()（见 provider.tsx）。
 */
import { cookies } from "next/headers";
import { ar, en, zh } from "./dictionaries";
import {
  type Locale,
  defaultLocale,
  LOCALE_COOKIE,
  normalizeLocale,
} from "./config";

const dicts = { zh, ar, en } as const;

function getByPath(obj: unknown, path: string): string | undefined {
  let cur: unknown = obj;
  for (const key of path.split(".")) {
    if (cur == null || typeof cur !== "object") return undefined;
    cur = (cur as Record<string, unknown>)[key];
  }
  return typeof cur === "string" ? cur : undefined;
}

export async function getLocale(): Promise<Locale> {
  const c = await cookies();
  return normalizeLocale(c.get(LOCALE_COOKIE)?.value);
}

export async function getServerT(): Promise<{
  locale: Locale;
  t: (path: string) => string;
}> {
  const locale = await getLocale();
  const t = (path: string) =>
    getByPath(dicts[locale], path) ??
    getByPath(dicts[defaultLocale], path) ??
    path;
  return { locale, t };
}
