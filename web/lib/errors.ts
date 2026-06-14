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
  | { kind: "retry"; label: "重试" } // 复用原 mutation（同幂等键）
  | { kind: "reorder"; label: "重新下单" } // reset 后新幂等键（INTERACTION §3.2 例外分支）
  | { kind: "recharge"; label: "去充值"; href: "/me/wallet" }
  | { kind: "login"; label: "去登录"; href: "/login" }
  | { kind: "contact"; label: "联系站主"; href: string } // H1：mailto 真链接（lib/site.ts 单源）
  | { kind: "field"; field: string }; // 就地表单错，不出 toast

export interface ErrorViewResult {
  message: string;
  action: Action;
}

/** UX §5.2 #15：网络错误（fetch 失败/超时，无响应体）；HTTP 500/解析失败同此（§0.2） */
export const NETWORK_ERROR_MESSAGE = "网络不稳，没能联系上主控台——检查连接后重试";
/** UX §5.2 #14：gateway 限流 429（无业务 code） */
export const RATE_LIMITED_MESSAGE = "操作太频繁了，请稍候再试";

/** code → 定稿文案 + 动作（UX §5.2 定稿表逐字；表外条目以 INTERACTION_SPEC 定稿文案补齐并注明出处） */
const ERROR_TABLE: Record<string, ErrorViewResult> = {
  // #1
  ErrInsufficient: {
    message: "余额不足——本次锻造需 500c（¥5）",
    action: { kind: "recharge", label: "去充值", href: "/me/wallet" },
  },
  // #2
  ErrTokenBudgetExceeded: {
    message: "这个意图太大了，超出单炉预算。请精简描述，或拆成几炉分开锻",
    action: { kind: "field", field: "intent_brief" },
  },
  // #4（none + UI 附「查看进行中的炉次」→ /me）
  TooManyActiveSessions: {
    message: "同时进行的炉次已达上限——等当前的锻完再开新炉",
    action: { kind: "none" },
  },
  // #5（同幂等键重放）
  ForgeQueueSaturated: {
    message: "锻造队列已满，稍后再试。你没有被扣费",
    action: { kind: "retry", label: "重试" },
  },
  // #6（统一文案：不泄露账号存在性；423 锁定同此，S6。触发面分支由表单内联处理）
  AuthFailed: {
    message: "账号或凭证不正确",
    action: { kind: "none" },
  },
  // #7
  IdentityConflict: {
    message: "该身份已绑定其他账号",
    action: { kind: "login", label: "去登录", href: "/login" },
  },
  EmailUnavailable: {
    message: "邮件服务暂未开通，暂时无法发送验证码",
    action: { kind: "contact", label: "联系站主", href: SITE_CONTACT_MAILTO },
  },
  EmailVerificationRequired: {
    message: "请先获取邮箱验证码",
    action: { kind: "none" },
  },
  EmailVerificationInvalid: {
    message: "验证码不正确，请核对后再试",
    action: { kind: "none" },
  },
  EmailVerificationExpired: {
    message: "验证码已过期，请重新发送",
    action: { kind: "none" },
  },
  // #8（非错误：按钮态「准备中…」，不弹 toast——hook 内消化，此条仅防御）
  DownloadPending: {
    message: "准备中…",
    action: { kind: "none" },
  },
  // #9（按钮转 denied 态 + 购买入口 ✅裁决 C）
  AssetNotEntitled: {
    message: "当前账号没有这个文件的下载权益",
    action: { kind: "none" },
  },
  // #10（✅裁决 M7：采纳 INTERACTION 措辞）
  AssetGone: {
    message: "下载已停止——该文件已不可用，你的权益仍在，请联系站主恢复",
    action: { kind: "contact", label: "联系站主", href: SITE_CONTACT_MAILTO },
  },
  // #11
  ProviderUnavailable: {
    message: "支付通道暂时不可用，本次下单未生效——请稍后重新下单",
    action: { kind: "reorder", label: "重新下单" },
  },
  // #12
  ErrAmountSlotExhausted: {
    message: "这个金额档位现在有点拥挤，请稍等片刻再下单",
    action: { kind: "reorder", label: "重新下单" },
  },
  // #13（无子码默认；子码细化见 VALIDATION_SUB_TABLE）
  ValidationError: {
    message: "请求内容不合法",
    action: { kind: "none" },
  },
  // ——— UX §5.2 表外、INTERACTION_SPEC 定稿的补充 ———
  // INTERACTION §0.1-5
  AccountSuspended: {
    message: "账号已停用，请联系站主",
    action: { kind: "contact", label: "联系站主", href: SITE_CONTACT_MAILTO },
  },
  // UX §3.2（§1.3 自动重挑战一次，正常不触达 UI）
  NonceExpired: {
    message: "签名已过期，重新发起",
    action: { kind: "retry", label: "重试" },
  },
  // INTERACTION §1.3
  NonceReplay: {
    message: "签名请求已失效，请重试",
    action: { kind: "retry", label: "重试" },
  },
  // UX §3.5
  ProductDelisted: {
    message: "该商品当前不可购买",
    action: { kind: "none" },
  },
  // UX §4.3 404
  ErrNotFound: {
    message: "这里没有东西——风把它吹走了",
    action: { kind: "none" },
  },
  // UX §3.7 unavailable 态（hook 内退避自动重试）
  ObjectStoreUnavailable: {
    message: "暂不可用，自动重试中",
    action: { kind: "none" },
  },
  // 正常 UI 不可达，出现即工程面（INTERACTION §0.2）
  SkillNotOwned: {
    message: "主控台遇到了一个意外错误",
    action: { kind: "retry", label: "重试" },
  },
  // 资产化前置：技能未锻成（无 artifact_ref），无法入库
  SkillNotForged: {
    message: "这枚技能还没锻成，暂时无法资产化",
    action: { kind: "none" },
  },
};

/** ValidationError 子码 → 文案 + 字段（UX §5.2 #13） */
export const VALIDATION_SUB_TABLE: Record<
  ValidationSubCode,
  { message: string; field: string }
> = {
  INTENT_REQUIRED: { message: "先写下你的意图", field: "intent_brief" },
  INTENT_TOO_LONG: { message: "意图描述超过 4000 字上限", field: "intent_brief" },
  UPLOAD_NOT_SUPPORTED: { message: "暂不支持上传附件", field: "" },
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

/** 分发函数（INTERACTION §0.2）：UI 统一经此取展示物 */
export function errorView(e: unknown): ErrorViewResult {
  if (!(e instanceof ApiError)) {
    return { message: NETWORK_ERROR_MESSAGE, action: { kind: "retry", label: "重试" } };
  }
  if (e.code === "ValidationError") {
    const sub = validationSubCode(e);
    if (sub) {
      const { message, field } = VALIDATION_SUB_TABLE[sub];
      return {
        message,
        action: field ? { kind: "field", field } : { kind: "none" },
      };
    }
    return ERROR_TABLE.ValidationError;
  }
  if (e.code === "RateLimited" || (e.http === 429 && !(e.code in ERROR_TABLE))) {
    // #14：有 Retry-After 时显示秒数
    const message = e.retryAfterSec
      ? `${RATE_LIMITED_MESSAGE}（${e.retryAfterSec}s）`
      : RATE_LIMITED_MESSAGE;
    return { message, action: { kind: "none" } };
  }
  const hit = ERROR_TABLE[e.code];
  if (hit) return hit;
  // NetworkError / InternalError / 未知码 → #15（message 不透出内部细节）
  return { message: NETWORK_ERROR_MESSAGE, action: { kind: "retry", label: "重试" } };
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
  failReasonText?: string,
  reservationKind?: "free" | "paid",
): string {
  const head = failReasonText ? `本次锻造失败：${failReasonText}。` : "本次锻造失败。";
  const billing =
    reservationKind === "free"
      ? "预留的首锻免费额度已退回，可再次免费锻造。"
      : reservationKind === "paid"
        ? "未扣除任何 credits——预留的额度已自动退回。"
        : "未扣除任何 credits。";
  return head + billing;
}
