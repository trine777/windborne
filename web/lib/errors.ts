/**
 * O4 错误码 → UI 文案表。
 * 文案唯一定稿源 = UX_DESIGN §5.2（✅裁决 M7：全站用户文案单源，称谓统一「站主」）；
 * 动作建议/重试语义 = INTERACTION_SPEC §0.2 分发表。
 * UI 统一经 errorView() 取展示物，禁止散落硬编码文案。
 */
import { ApiError } from "@/lib/api/client";
import type { ValidationSubCode } from "@/lib/api/types";
import { SITE_CONTACT_MAILTO } from "@/lib/site";

export type Action =
  | { kind: "none" }
  | { kind: "retry"; labelKey: "common.retry" } // 复用原 mutation（同幂等键）
  | { kind: "reorder"; labelKey: "catalog.reorder" } // reset 后新幂等键（INTERACTION §3.2 例外分支）
  | { kind: "recharge"; labelKey: "me.walletTopUp"; href: "/me/wallet" }
  | { kind: "login"; labelKey: "auth.goLogin"; href: "/login" }
  | { kind: "contact"; labelKey: "auth.contactOwner"; href: string } // H1：mailto 真链接（lib/site.ts 单源）
  | { kind: "field"; field: string }; // 就地表单错，不出 toast

export interface ErrorViewResult {
  /** 已翻译的展示文案（errorView 内经 t() 取词；UI 直接渲染） */
  message: string;
  action: Action;
}

/**
 * 取词函数形（与 i18n provider 的 useT() 兼容；server t 不传 vars 仍可用）。
 * errorView/forgeFailedNotice 接此参，把错误码 → t("errors.xxx")，文案单源进 errors 命名空间。
 */
export type TFunc = (path: string, vars?: Record<string, string | number>) => string;

/** UX §5.2 #15：网络错误（fetch 失败/超时，无响应体）；HTTP 500/解析失败同此（§0.2）。key 见 errors 命名空间 */
export const NETWORK_ERROR_MESSAGE_KEY = "errors.network";
/** UX §5.2 #14：gateway 限流 429（无业务 code）。key 见 errors 命名空间 */
export const RATE_LIMITED_MESSAGE_KEY = "errors.rateLimited";

/** code → 文案 key + 动作（UX §5.2 定稿表；message 文案搬入 errors 命名空间，code 即 key 末段） */
const ERROR_TABLE: Record<string, { messageKey: string; action: Action }> = {
  // #1
  ErrInsufficient: {
    messageKey: "errors.ErrInsufficient",
    action: { kind: "recharge", labelKey: "me.walletTopUp", href: "/me/wallet" },
  },
  // #2
  ErrTokenBudgetExceeded: {
    messageKey: "errors.ErrTokenBudgetExceeded",
    action: { kind: "field", field: "intent_brief" },
  },
  // #4（none + UI 附「查看进行中的炉次」→ /me）
  TooManyActiveSessions: {
    messageKey: "errors.TooManyActiveSessions",
    action: { kind: "none" },
  },
  // #5（同幂等键重放）
  ForgeQueueSaturated: {
    messageKey: "errors.ForgeQueueSaturated",
    action: { kind: "retry", labelKey: "common.retry" },
  },
  // #6（统一文案：不泄露账号存在性；423 锁定同此，S6。触发面分支由表单内联处理）
  AuthFailed: {
    messageKey: "errors.AuthFailed",
    action: { kind: "none" },
  },
  // #7
  IdentityConflict: {
    messageKey: "errors.IdentityConflict",
    action: { kind: "login", labelKey: "auth.goLogin", href: "/login" },
  },
  EmailUnavailable: {
    messageKey: "errors.EmailUnavailable",
    action: { kind: "contact", labelKey: "auth.contactOwner", href: SITE_CONTACT_MAILTO },
  },
  EmailVerificationRequired: {
    messageKey: "errors.EmailVerificationRequired",
    action: { kind: "none" },
  },
  EmailVerificationInvalid: {
    messageKey: "errors.EmailVerificationInvalid",
    action: { kind: "none" },
  },
  EmailVerificationExpired: {
    messageKey: "errors.EmailVerificationExpired",
    action: { kind: "none" },
  },
  // #8（非错误：按钮态「准备中…」，不弹 toast——hook 内消化，此条仅防御）
  DownloadPending: {
    messageKey: "errors.DownloadPending",
    action: { kind: "none" },
  },
  // #9（按钮转 denied 态 + 购买入口 ✅裁决 C）
  AssetNotEntitled: {
    messageKey: "errors.AssetNotEntitled",
    action: { kind: "none" },
  },
  // #10（✅裁决 M7：采纳 INTERACTION 措辞）
  AssetGone: {
    messageKey: "errors.AssetGone",
    action: { kind: "contact", labelKey: "auth.contactOwner", href: SITE_CONTACT_MAILTO },
  },
  // #11
  ProviderUnavailable: {
    messageKey: "errors.ProviderUnavailable",
    action: { kind: "reorder", labelKey: "catalog.reorder" },
  },
  // #12
  ErrAmountSlotExhausted: {
    messageKey: "errors.ErrAmountSlotExhausted",
    action: { kind: "reorder", labelKey: "catalog.reorder" },
  },
  // #13（无子码默认；子码细化见 VALIDATION_SUB_TABLE）
  ValidationError: {
    messageKey: "errors.ValidationError",
    action: { kind: "none" },
  },
  // ——— UX §5.2 表外、INTERACTION_SPEC 定稿的补充 ———
  // INTERACTION §0.1-5
  AccountSuspended: {
    messageKey: "errors.AccountSuspended",
    action: { kind: "contact", labelKey: "auth.contactOwner", href: SITE_CONTACT_MAILTO },
  },
  // UX §3.2（§1.3 自动重挑战一次，正常不触达 UI）
  NonceExpired: {
    messageKey: "errors.NonceExpired",
    action: { kind: "retry", labelKey: "common.retry" },
  },
  // INTERACTION §1.3
  NonceReplay: {
    messageKey: "errors.NonceReplay",
    action: { kind: "retry", labelKey: "common.retry" },
  },
  // UX §3.5
  ProductDelisted: {
    messageKey: "errors.ProductDelisted",
    action: { kind: "none" },
  },
  // UX §4.3 404
  ErrNotFound: {
    messageKey: "errors.ErrNotFound",
    action: { kind: "none" },
  },
  // UX §3.7 unavailable 态（hook 内退避自动重试）
  ObjectStoreUnavailable: {
    messageKey: "errors.ObjectStoreUnavailable",
    action: { kind: "none" },
  },
  // 正常 UI 不可达，出现即工程面（INTERACTION §0.2）
  SkillNotOwned: {
    messageKey: "errors.SkillNotOwned",
    action: { kind: "retry", labelKey: "common.retry" },
  },
  // 资产化前置：技能未锻成（无 artifact_ref），无法入库
  SkillNotForged: {
    messageKey: "errors.SkillNotForged",
    action: { kind: "none" },
  },
};

/** ValidationError 子码 → 文案 key + 字段（UX §5.2 #13；文案搬入 errors 命名空间） */
export const VALIDATION_SUB_TABLE: Record<
  ValidationSubCode,
  { messageKey: string; field: string }
> = {
  INTENT_REQUIRED: { messageKey: "errors.INTENT_REQUIRED", field: "intent_brief" },
  INTENT_TOO_LONG: { messageKey: "errors.INTENT_TOO_LONG", field: "intent_brief" },
  UPLOAD_NOT_SUPPORTED: { messageKey: "errors.UPLOAD_NOT_SUPPORTED", field: "" },
};

const SUB_CODES: ValidationSubCode[] = [
  "INTENT_REQUIRED",
  "INTENT_TOO_LONG",
  "UPLOAD_NOT_SUPPORTED",
];

/** 从 ApiError.detail 提取 ValidationError 子码（wire detail 形以 codegen 为准，防御式扫描） */
export function validationSubCode(e: ApiError): ValidationSubCode | null {
  const d = e.detail;
  if (typeof d === "string" && (SUB_CODES as string[]).includes(d)) {
    return d as ValidationSubCode;
  }
  if (d && typeof d === "object") {
    for (const key of ["code", "sub_code", "subcode", "reason"]) {
      const v = (d as Record<string, unknown>)[key];
      if (typeof v === "string" && (SUB_CODES as string[]).includes(v)) {
        return v as ValidationSubCode;
      }
    }
  }
  return null;
}

/** 分发函数（INTERACTION §0.2）：UI 统一经此取展示物。t = i18n 取词函数（错误文案进 errors 命名空间） */
export function errorView(e: unknown, t: TFunc): ErrorViewResult {
  if (!(e instanceof ApiError)) {
    return { message: t(NETWORK_ERROR_MESSAGE_KEY), action: { kind: "retry", labelKey: "common.retry" } };
  }
  if (e.code === "ValidationError") {
    const sub = validationSubCode(e);
    if (sub) {
      const { messageKey, field } = VALIDATION_SUB_TABLE[sub];
      return {
        message: t(messageKey),
        action: field ? { kind: "field", field } : { kind: "none" },
      };
    }
    return { message: t(ERROR_TABLE.ValidationError.messageKey), action: ERROR_TABLE.ValidationError.action };
  }
  if (e.code === "RateLimited" || (e.http === 429 && !(e.code in ERROR_TABLE))) {
    // #14：有 Retry-After 时显示秒数
    const message = e.retryAfterSec
      ? t("errors.rateLimitedSec", { sec: e.retryAfterSec })
      : t(RATE_LIMITED_MESSAGE_KEY);
    return { message, action: { kind: "none" } };
  }
  const hit = ERROR_TABLE[e.code];
  if (hit) return { message: t(hit.messageKey), action: hit.action };
  // NetworkError / InternalError / 未知码 → #15（message 不透出内部细节）
  return { message: t(NETWORK_ERROR_MESSAGE_KEY), action: { kind: "retry", labelKey: "common.retry" } };
}

// ---------------------------------------------------------------------------
// 非错误码的高频定稿文案（UX §5.2 尾注：与上表同源维护）
// ---------------------------------------------------------------------------

/**
 * 锻造 failed 终态安抚（fail_reason 文案表见 lib/forge/timeline.ts
 * FAIL_REASON_TEXT）。计费说明依据本次实际持有的预留类型条件化（B-1）：
 * - free：本炉持有首锻免费额度，失败已退回 → 仍可再次免费锻造；
 * - paid：本炉为付费预留，失败已退回 credits。此时**不**再声称"免费额度未消耗"——
 *   该号免费额度可能早被更早一炉用掉，旧文案会误导；
 * - 未知（缺字段）：仅给中性的"未扣除任何 credits"，不对免费额度下断言。
 */
export function forgeFailedNotice(
  t: TFunc,
  failReasonText?: string,
  reservationKind?: "free" | "paid",
): string {
  const head = failReasonText
    ? t("errors.forgeFailedWithReason", { reason: failReasonText })
    : t("errors.forgeFailedNoReason");
  const billing =
    reservationKind === "free"
      ? t("errors.forgeFailedBillingFree")
      : reservationKind === "paid"
        ? t("errors.forgeFailedBillingPaid")
        : t("errors.forgeFailedBillingUnknown");
  return head + billing;
}
