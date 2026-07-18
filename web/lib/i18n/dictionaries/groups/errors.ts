/**
 * 命名空间:errors（全站错误码 → 用户文案单源）。用法:t("errors.xxx")。
 * 文案唯一定稿源 = UX_DESIGN §5.2 / INTERACTION_SPEC §0.2；用户支持称谓统一为「支持」。
 * key 即错误码（errorView 内 code → t("errors."+code)），子码 / 兜底另列。
 * 阿语用地道 MSA。
 */
export const en: Record<string, string> = {
  // 兜底：网络错误 / HTTP 500 / 解析失败（UX §5.2 #15 · §0.2）
  network: "We couldn't connect. Check your network and try again",
  // 限流 429 无业务码（UX §5.2 #14）；带 Retry-After 秒数走 rateLimitedSec
  rateLimited: "Too many requests. Wait a moment and try again",
  rateLimitedSec: "Too many requests. Try again in {sec}s",

  // 错误码表（与 ERROR_TABLE 逐条对位）
  ErrInsufficient: "Your available balance is too low. Top up or use a smaller forge scope",
  ErrTokenBudgetExceeded:
    "This request exceeds a single forge's limit. Narrow the scope or split it into separate forges",
  TooManyActiveSessions:
    "You've reached the concurrent forge limit. Wait for a running forge to finish, then try again",
  ForgeQueueSaturated: "The forge queue is busy. Try again shortly; you weren't charged",
  AuthFailed: "Authentication failed. Sign in again and retry",
  IdentityConflict: "This identity is already bound to another account",
  EmailUnavailable: "Email verification is temporarily unavailable. Try again later",
  EmailVerificationRequired: "Please get an email verification code first",
  EmailVerificationInvalid: "The verification code is incorrect, please check and try again",
  EmailVerificationExpired: "The verification code has expired, please resend",
  DownloadPending: "Your download is still being prepared. Try again shortly",
  AssetNotEntitled: "This account doesn't hold the download entitlement for this file",
  AssetGone:
    "This file is no longer available. Your entitlement remains; contact support to restore access",
  ProviderUnavailable:
    "The payment service is temporarily unavailable. No order was placed; try again shortly",
  ErrAmountSlotExhausted:
    "This payment amount is temporarily unavailable. Wait a moment and create a new order",
  ValidationError: "Some information is invalid. Check your input and try again",
  AccountSuspended: "This account has been suspended. Contact support for help",
  NonceExpired: "The signature has expired, start again",
  NonceReplay: "The signature request is no longer valid, please retry",
  ProductDelisted: "This product is currently unavailable for purchase",
  ErrNotFound: "The requested content couldn't be found",
  ObjectStoreUnavailable: "File storage is temporarily unavailable. We'll retry automatically",
  SkillNotOwned: "You don't have access to this skill",
  SkillNotForged: "This skill hasn't been forged yet, so it can't be added as an asset for now",

  // ValidationError 子码（UX §5.2 #13）
  INTENT_REQUIRED: "Write down your intent first",
  INTENT_TOO_LONG: "The intent description exceeds the 4,000-character limit",
  UPLOAD_NOT_SUPPORTED: "Attachments aren't supported yet",

  // 锻造 failed 终态安抚（forgeFailedNotice）
  forgeFailedWithReason: "This forge failed: {reason}. ",
  forgeFailedNoReason: "This forge failed. ",
  forgeFailedBillingFree:
    "The reserved first-forge free quota has been returned — you can forge for free again.",
  forgeFailedBillingPaid:
    "No credits were deducted — the reserved quota has been returned automatically.",
  forgeFailedBillingUnknown: "No credits were deducted.",
};

export const zh: Record<string, string> = {
  ...en,
  network: "连接失败，请检查网络后重试",
  rateLimited: "操作过于频繁，请稍后重试",
  rateLimitedSec: "操作过于频繁，请在 {sec} 秒后重试",
  ErrInsufficient: "可用余额不足，请充值或缩小锻造范围",
  ErrTokenBudgetExceeded: "该需求超出单次锻造上限，请缩小范围或拆分后重试",
  TooManyActiveSessions: "已达到并发锻造上限，请等待进行中的任务结束后重试",
  ForgeQueueSaturated: "锻造队列繁忙，请稍后重试；本次未扣费",
  AuthFailed: "身份验证失败，请重新登录",
  IdentityConflict: "该身份已绑定其他账号",
  EmailUnavailable: "邮箱验证暂不可用，请稍后重试",
  EmailVerificationRequired: "请先完成邮箱验证",
  EmailVerificationInvalid: "邮箱验证码不正确，请检查后重试",
  EmailVerificationExpired: "邮箱验证码已过期，请重新获取",
  DownloadPending: "文件仍在准备中，请稍后重试",
  AssetNotEntitled: "当前账号没有该资产的下载权益",
  AssetGone: "文件已不可用，但下载权益仍保留；请联系支持恢复",
  ProviderUnavailable: "支付服务暂不可用，订单未创建；请稍后重试",
  ErrAmountSlotExhausted: "当前支付金额暂不可用，请稍后重新下单",
  ValidationError: "提交内容不符合要求，请检查后重试",
  AccountSuspended: "账号已停用，请联系支持",
  NonceExpired: "签名已过期，请重新发起",
  NonceReplay: "签名请求已失效，请重试",
  ProductDelisted: "该商品暂不可购买",
  ErrNotFound: "未找到请求的内容",
  ObjectStoreUnavailable: "文件存储暂不可用，系统将自动重试",
  SkillNotOwned: "当前账号无权访问该技能",
  SkillNotForged: "该技能尚未锻造完成",
  INTENT_REQUIRED: "请填写锻造意图",
  INTENT_TOO_LONG: "锻造意图过长，请精简后重试",
  UPLOAD_NOT_SUPPORTED: "当前不支持上传此类文件",
  forgeFailedWithReason: "本次锻造失败：{reason}。",
  forgeFailedNoReason: "本次锻造失败。",
  forgeFailedBillingFree: "预留的首锻免费额度已退回，可再次免费锻造。",
  forgeFailedBillingPaid: "未扣除额度，预留部分已自动退回。",
  forgeFailedBillingUnknown: "本次未扣除额度。",
};

export const ar: Record<string, string> = {
  // 兜底
  network: "تعذّر الاتصال. تحقّق من الشبكة وحاول مجددًا",
  // 限流
  rateLimited: "طلبات كثيرة جدًا. انتظر قليلًا وحاول مجددًا",
  rateLimitedSec: "طلبات كثيرة جدًا. حاول مجددًا بعد {sec} ثانية",

  // 错误码表
  ErrInsufficient: "رصيدك المتاح غير كافٍ. اشحن الرصيد أو قلّص نطاق الصياغة",
  ErrTokenBudgetExceeded:
    "يتجاوز هذا الطلب حدّ الصياغة الواحدة. قلّص النطاق أو قسّمه إلى عمليات منفصلة",
  TooManyActiveSessions:
    "بلغت الحدّ الأقصى لعمليات الصياغة المتزامنة. انتظر اكتمال عملية جارية ثم حاول مجددًا",
  ForgeQueueSaturated: "طابور الصياغة مشغول. حاول بعد قليل؛ لم يُخصم منك شيء",
  AuthFailed: "فشلت المصادقة. سجّل الدخول مجددًا ثم أعد المحاولة",
  IdentityConflict: "هذه الهوية مرتبطة بالفعل بحساب آخر",
  EmailUnavailable: "التحقق عبر البريد غير متاح مؤقتًا. حاول لاحقًا",
  EmailVerificationRequired: "يُرجى الحصول على رمز تحقّق البريد أولًا",
  EmailVerificationInvalid: "رمز التحقّق غير صحيح، يُرجى التأكّد والمحاولة مجدّدًا",
  EmailVerificationExpired: "انتهت صلاحية رمز التحقّق، يُرجى إعادة الإرسال",
  DownloadPending: "ما زال التنزيل قيد التحضير. حاول بعد قليل",
  AssetNotEntitled: "لا يملك هذا الحساب صلاحية تنزيل هذا الملف",
  AssetGone:
    "لم يعد الملف متاحًا، لكن استحقاقك محفوظ. تواصل مع الدعم لاستعادة الوصول",
  ProviderUnavailable:
    "خدمة الدفع غير متاحة مؤقتًا. لم يُنشأ الطلب؛ حاول بعد قليل",
  ErrAmountSlotExhausted:
    "مبلغ الدفع هذا غير متاح مؤقتًا. انتظر قليلًا وأنشئ طلبًا جديدًا",
  ValidationError: "بعض المعلومات غير صالحة. راجع المدخلات وحاول مجددًا",
  AccountSuspended: "تم إيقاف هذا الحساب. تواصل مع الدعم للمساعدة",
  NonceExpired: "انتهت صلاحية التوقيع، ابدأ من جديد",
  NonceReplay: "لم يعد طلب التوقيع صالحًا، يُرجى إعادة المحاولة",
  ProductDelisted: "هذا المنتج غير متاح للشراء حاليًا",
  ErrNotFound: "تعذّر العثور على المحتوى المطلوب",
  ObjectStoreUnavailable: "تخزين الملفات غير متاح مؤقتًا. سنحاول تلقائيًا",
  SkillNotOwned: "لا تملك صلاحية الوصول إلى هذه المهارة",
  SkillNotForged: "لم تُصَغ هذه المهارة بعد، لذا يتعذّر إضافتها كأصل حاليًا",

  // ValidationError 子码
  INTENT_REQUIRED: "اكتب نيّتك أولًا",
  INTENT_TOO_LONG: "وصف النيّة يتجاوز الحدّ الأقصى البالغ 4000 حرف",
  UPLOAD_NOT_SUPPORTED: "المرفقات غير مدعومة بعد",

  // 锻造 failed 终态安抚
  forgeFailedWithReason: "فشلت هذه الصياغة: {reason}. ",
  forgeFailedNoReason: "فشلت هذه الصياغة. ",
  forgeFailedBillingFree:
    "أُعيدت الحصة المجانية المحجوزة للصياغة الأولى — يمكنك الصياغة مجانًا مجدّدًا.",
  forgeFailedBillingPaid: "لم تُخصم أيّ أرصدة — أُعيدت الحصة المحجوزة تلقائيًا.",
  forgeFailedBillingUnknown: "لم تُخصم أيّ أرصدة.",
};
