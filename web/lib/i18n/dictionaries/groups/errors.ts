/**
 * 命名空间:errors（全站错误码 → 用户文案单源）。用法:t("errors.xxx")。
 * 文案唯一定稿源 = UX_DESIGN §5.2 / INTERACTION_SPEC §0.2；称谓统一「站主」。
 * key 即错误码（errorView 内 code → t("errors."+code)），子码 / 兜底另列。
 * 阿语用地道 MSA。
 */
export const en: Record<string, string> = {
  // 兜底：网络错误 / HTTP 500 / 解析失败（UX §5.2 #15 · §0.2）
  network: "Network's shaky — couldn't reach the control tower. Check your connection and retry",
  // 限流 429 无业务码（UX §5.2 #14）；带 Retry-After 秒数走 rateLimitedSec
  rateLimited: "That was a bit too fast — please wait a moment and try again",
  rateLimitedSec: "That was a bit too fast — please wait a moment and try again ({sec}s)",

  // 错误码表（与 ERROR_TABLE 逐条对位）
  ErrInsufficient: "Not enough balance — this forge needs 500c (¥5)",
  ErrTokenBudgetExceeded:
    "This intent is too large — it exceeds a single forge's budget. Trim the description, or split it into a few separate forges",
  TooManyActiveSessions:
    "You've hit the limit on simultaneous forges — finish a running one before starting a new batch",
  ForgeQueueSaturated: "The forge queue is full, try again shortly. You weren't charged",
  AuthFailed: "Wrong account or credentials",
  IdentityConflict: "This identity is already bound to another account",
  EmailUnavailable: "Email service isn't available yet, so verification codes can't be sent for now",
  EmailVerificationRequired: "Please get an email verification code first",
  EmailVerificationInvalid: "The verification code is incorrect, please check and try again",
  EmailVerificationExpired: "The verification code has expired, please resend",
  DownloadPending: "Preparing…",
  AssetNotEntitled: "This account doesn't hold the download entitlement for this file",
  AssetGone:
    "Download stopped — this file is no longer available. Your entitlement still stands; please contact the owner to restore it",
  ProviderUnavailable:
    "The payment channel is temporarily unavailable, so this order didn't go through — please reorder shortly",
  ErrAmountSlotExhausted:
    "This amount tier is a bit crowded right now, please wait a moment and reorder",
  ValidationError: "The request content is invalid",
  AccountSuspended: "This account has been suspended, please contact the owner",
  NonceExpired: "The signature has expired, start again",
  NonceReplay: "The signature request is no longer valid, please retry",
  ProductDelisted: "This product can't be purchased right now",
  ErrNotFound: "Nothing here — the wind carried it away",
  ObjectStoreUnavailable: "Temporarily unavailable, retrying automatically",
  SkillNotOwned: "The control tower hit an unexpected error",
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
  network: "网络异常，请稍后重试",
  rateLimited: "请求过于频繁，请稍后重试",
  rateLimitedSec: "请求过于频繁，请在 {sec} 秒后重试",
  ErrInsufficient: "余额不足，请先充值",
  ErrTokenBudgetExceeded: "锻造规模超出预算，请缩小范围后重试",
  TooManyActiveSessions: "同时进行的锻造过多，请等待已有炉次完成",
  ForgeQueueSaturated: "锻造队列繁忙，请稍后重试",
  AuthFailed: "身份验证失败，请重新登录",
  IdentityConflict: "该身份已绑定其他账号",
  EmailUnavailable: "邮件服务暂不可用",
  EmailVerificationRequired: "请先完成邮箱验证",
  EmailVerificationInvalid: "邮箱验证码错误",
  EmailVerificationExpired: "邮箱验证码已过期",
  DownloadPending: "文件仍在准备中，请稍后重试",
  AssetNotEntitled: "当前账号没有该资产的下载权益",
  AssetGone: "该资产已下架",
  ProviderUnavailable: "上游服务暂不可用，请稍后重试",
  ErrAmountSlotExhausted: "当前支付金额名额已用完，请重新下单",
  ValidationError: "提交内容不符合要求，请检查后重试",
  AccountSuspended: "账号已停用，请联系站主",
  NonceExpired: "签名已过期，请重新发起",
  NonceReplay: "签名请求已失效，请重试",
  ProductDelisted: "商品已下架",
  ErrNotFound: "请求的内容不存在",
  ObjectStoreUnavailable: "文件存储暂不可用，请稍后重试",
  SkillNotOwned: "该技能不属于当前账号",
  SkillNotForged: "该技能尚未锻造完成",
  INTENT_REQUIRED: "请填写锻造意图",
  INTENT_TOO_LONG: "锻造意图过长，请精简后重试",
  UPLOAD_NOT_SUPPORTED: "当前不支持上传此类文件",
  forgeFailedWithReason: "本次锻造失败：{reason}。",
  forgeFailedNoReason: "本次锻造失败。",
  forgeFailedBillingFree: "预留的首锻免费额度已退回，可再次免费锻造。",
  forgeFailedBillingPaid: "未扣除任何 credits——预留的额度已自动退回。",
  forgeFailedBillingUnknown: "未扣除任何 credits。",
};

export const ar: Record<string, string> = {
  // 兜底
  network: "الشبكة غير مستقرة — تعذّر الوصول إلى مركز التحكّم. تحقّق من اتصالك وأعد المحاولة",
  // 限流
  rateLimited: "هذا سريع بعض الشيء — يُرجى الانتظار لحظةً والمحاولة مجدّدًا",
  rateLimitedSec: "هذا سريع بعض الشيء — يُرجى الانتظار لحظةً والمحاولة مجدّدًا ({sec}ث)",

  // 错误码表
  ErrInsufficient: "الرصيد غير كافٍ — تتطلّب هذه الصياغة 500c (¥5)",
  ErrTokenBudgetExceeded:
    "هذه النيّة كبيرة جدًا — تتجاوز ميزانية الصياغة الواحدة. اختصر الوصف، أو قسّمها إلى عدّة عمليات صياغة منفصلة",
  TooManyActiveSessions:
    "بلغت الحدّ الأقصى لعمليات الصياغة المتزامنة — أكمل عمليةً جاريةً قبل بدء دفعة جديدة",
  ForgeQueueSaturated: "طابور الصياغة ممتلئ، أعد المحاولة بعد قليل. لم يُخصم منك شيء",
  AuthFailed: "الحساب أو بيانات الاعتماد غير صحيحة",
  IdentityConflict: "هذه الهوية مرتبطة بالفعل بحساب آخر",
  EmailUnavailable: "خدمة البريد غير متاحة بعد، لذا يتعذّر إرسال رموز التحقّق حاليًا",
  EmailVerificationRequired: "يُرجى الحصول على رمز تحقّق البريد أولًا",
  EmailVerificationInvalid: "رمز التحقّق غير صحيح، يُرجى التأكّد والمحاولة مجدّدًا",
  EmailVerificationExpired: "انتهت صلاحية رمز التحقّق، يُرجى إعادة الإرسال",
  DownloadPending: "جارٍ التحضير…",
  AssetNotEntitled: "لا يملك هذا الحساب صلاحية تنزيل هذا الملف",
  AssetGone:
    "توقّف التنزيل — لم يعد هذا الملف متاحًا. ما تزال صلاحيتك قائمة؛ يُرجى التواصل مع المالك لاستعادته",
  ProviderUnavailable:
    "قناة الدفع غير متاحة مؤقتًا، لذا لم يُنفَّذ هذا الطلب — يُرجى إعادة الطلب بعد قليل",
  ErrAmountSlotExhausted:
    "هذه الشريحة من المبلغ مزدحمة بعض الشيء الآن، يُرجى الانتظار لحظةً وإعادة الطلب",
  ValidationError: "محتوى الطلب غير صالح",
  AccountSuspended: "تم تعليق هذا الحساب، يُرجى التواصل مع المالك",
  NonceExpired: "انتهت صلاحية التوقيع، ابدأ من جديد",
  NonceReplay: "لم يعد طلب التوقيع صالحًا، يُرجى إعادة المحاولة",
  ProductDelisted: "لا يمكن شراء هذا المنتج الآن",
  ErrNotFound: "لا شيء هنا — حملته الريح بعيدًا",
  ObjectStoreUnavailable: "غير متاح مؤقتًا، تُعاد المحاولة تلقائيًا",
  SkillNotOwned: "واجه مركز التحكّم خطأً غير متوقّع",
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
