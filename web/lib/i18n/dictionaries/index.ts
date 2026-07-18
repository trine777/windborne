/**
 * 字典注册表:核心命名空间（zh.ts/en.ts/ar.ts:lang/common/nav/account/shell/landing）
 * + 分组命名空间（groups/*：auth/forge/me/catalog/misc，可并行各填各的文件）。
 * provider.tsx / server.ts 从这里取合并后的 { zh, ar, en }。
 */
import { zh as zhCore } from "./zh";
import { en as enCore } from "./en";
import { ar as arCore } from "./ar";
import * as auth from "./groups/auth";
import * as forge from "./groups/forge";
import * as me from "./groups/me";
import * as catalog from "./groups/catalog";
import * as misc from "./groups/misc";
import * as errors from "./groups/errors";
import * as legal from "./groups/legal";

export const en = {
  ...enCore,
  auth: auth.en,
  forge: forge.en,
  me: me.en,
  catalog: catalog.en,
  misc: misc.en,
  errors: errors.en,
  legal: legal.en,
};

export const ar = {
  ...arCore,
  auth: auth.ar,
  forge: forge.ar,
  me: me.ar,
  catalog: catalog.ar,
  misc: misc.ar,
  errors: errors.ar,
  legal: legal.ar,
};

export const zh = {
  ...zhCore,
  auth: auth.zh,
  forge: forge.zh,
  me: me.zh,
  catalog: catalog.zh,
  misc: misc.zh,
  errors: errors.zh,
  legal: legal.zh,
};

export type Dictionary = typeof en;
