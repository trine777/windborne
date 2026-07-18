/**
 * 服务端取词（server component 用）。读 cookie 定 locale,直接用字典。
 * 注意:调用 cookies() 会让该路由变为动态渲染（dynamic）——landing 等 SEO 面据此本地化 SSR。
 * 客户端组件请改用 useT()（见 provider.tsx）。
 */
import { cookies } from "next/headers";
import {
  type Locale,
  LOCALE_COOKIE,
  normalizeLocale,
} from "./config";
import { translate } from "./translate";

export async function getLocale(): Promise<Locale> {
  const c = await cookies();
  return normalizeLocale(c.get(LOCALE_COOKIE)?.value);
}

export async function getServerT(): Promise<{
  locale: Locale;
  t: (path: string) => string;
}> {
  const locale = await getLocale();
  const t = (path: string) => translate(locale, path);
  return { locale, t };
}
