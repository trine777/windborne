/**
 * 字典注册表:核心命名空间（en.ts/ar.ts:lang/common/nav/account/shell/landing）
 * + 分组命名空间（groups/*：auth/forge/me/catalog/misc，可并行各填各的文件）。
 * provider.tsx / server.ts 从这里取合并后的 { ar, en }。
 */
import { en as enCore } from "./en";
import { ar as arCore } from "./ar";
import * as auth from "./groups/auth";
import * as forge from "./groups/forge";
import * as me from "./groups/me";
import * as catalog from "./groups/catalog";
import * as misc from "./groups/misc";
import * as errors from "./groups/errors";

export const en = {
  ...enCore,
  auth: auth.en,
  forge: forge.en,
  me: me.en,
  catalog: catalog.en,
  misc: misc.en,
  errors: errors.en,
};

export const ar = {
  ...arCore,
  auth: auth.ar,
  forge: forge.ar,
  me: me.ar,
  catalog: catalog.ar,
  misc: misc.ar,
  errors: errors.ar,
};

export type Dictionary = typeof en;
