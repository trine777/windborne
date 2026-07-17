/**
 * 命名空间:auth（登录/注册/重置）。由 auth 迁移 agent 填充。
 * 用法:t("auth.xxx")。两侧 key 必须一致。
 */
export const en: Record<string, string> = {
  // 共享锚点词（withContactLink 切分用同一 key 的值）
  contactOwner: "contact the owner",

  // 登录页 tabs
  tabPassword: "Password",
  tabWallet: "Wallet signature",
  or: "or",

  // 登录页 — 表单
  emailLabel: "Email",
  passwordLabel: "Password",
  loginButton: "Log in",
  forgotPasswordPrompt: "Forgot your password?",
  forgotPasswordLink: "Recover with a reset code →",
  noAccountPrompt: "Don't have an account yet?",
  registerLink: "Sign up →",

  // 登录页 — 密码错误
  loginBadCredentials: "Incorrect account or password",
  accountSuspended: "This account has been suspended, please contact the owner",

  // EVM 钱包登录 — 步骤标签
  evmDiscovering: "Detecting wallet…",
  evmConnecting: "Connecting wallet…",
  evmSigning: "Waiting for wallet signature…",
  evmVerifying: "Verifying signature…",
  evmLoginButton: "Log in with MetaMask / OKX Wallet",
  evmPickPrompt: "Multiple wallets detected, please choose:",
  evmConfirmInWallet: "Please confirm the signature in your wallet popup",
  evmFirstUseHint:
    "First time? Sign up and log in first, then bind your address on the “Wallet” page to enable wallet-signature login",

  // EVM 钱包登录 — 错误
  evmAuthFailed:
    "Signature verification failed, or this address is not bound to an account. Please log in with a password first, bind the address on the “Wallet” page, then use wallet login",
  signatureExpiredRetry: "The signature has expired, please try again",
  signatureInvalidRetry: "The signature request is no longer valid, please try again",
  walletAddressInvalid: "Invalid wallet address format",
  evmNotDetected:
    "No EVM injected wallet detected. Please install the MetaMask or OKX Wallet extension first",

  // TronLink 钱包登录
  tronMissingPrompt: "TronLink wallet extension not detected. Please install it first:",
  tronWebsite: "TronLink website ↗",
  tronLoginButton: "Log in with TronLink",
  tronConnecting: "Connecting wallet…",
  tronSigning: "Waiting for wallet signature…",
  tronVerifying: "Verifying signature…",
  tronConfirmInWallet: "Please confirm the signature in TronLink",

  // 钱包登录 — toast / 过渡文案
  toastCancelled: "Cancelled",
  toastSignCancelled: "Signature cancelled",
  toastConnectCancelled: "Connection cancelled",
  signatureExpiredReissuing: "The signature has expired, reissuing…",
  signatureExpiredReissue: "The signature has expired, reissue it",
  signatureVerifyFailed: "Signature verification failed",

  // 注册页
  registerTitle: "Sign up",
  identityConflict: "This identity is already bound to another account",
  goLogin: "Go to log in",
  confirmPasswordLabel: "Confirm password",
  emailCodeLabel: "Email verification code",
  emailCodePlaceholder: "6 digits",
  sendCode: "Send code",
  resendCode: "Resend code",
  resendCodeCountdown: "Resend ({cooldown}s)",
  codeSentHint: "A code has been sent to {email}, valid for {minutes} minutes",
  emailVerifyHint:
    "You must verify ownership of the email before signing up; the code is valid once within 10 minutes",
  registerButton: "Sign up",
  hasAccountPrompt: "Already have an account?",
  loginLink: "Log in →",
  registerBonus: "⬡ Get 1 free forge on sign-up — take a look at the flames first",

  // 注册页 — 错误
  enterValidEmailFirst: "Please enter a valid email before sending the code",
  emailUnavailableSend:
    "Email service is not yet available, so the code can't be sent. Please try again later or contact the owner",
  rateLimited: "Sending too frequently, please try again shortly",
  emailFormatInvalid: "Invalid email format",
  registerValidation:
    "Invalid email format, or the password doesn't meet the requirements (at least 10 characters)",
  emailVerificationRequired: "Please get the email verification code first",
  emailCodeInvalid: "Incorrect code, please check and try again",
  emailCodeExpired: "The code has expired, please resend it",
  emailUnavailableRegister:
    "Email service is not yet available, so registration verification can't be completed",

  // 找回密码页
  resetTitle: "Recover password",
  resetContactPrompt: "Didn't receive the email or having other issues? Please",
  requestEmailLabel: "① Registered email",
  sendResetCode: "Send reset code",
  resendResetCode: "Resend reset code",
  resetCodeSentHint:
    "⬡ If this email is registered, a reset code has been sent (valid for 30 minutes); please check your inbox",
  haveResetCodeHint: "Already have a reset code? Fill in the form below directly",
  resetCodeLabel: "② Reset code",
  newPasswordLabel: "New password",
  resetButton: "Reset password",
  resetSuccess: "Password reset, please log in with your new password",
  resetCodeInvalid:
    "The reset code is invalid or has expired, please resend it or contact the owner",
  requestInvalid: "The request content is invalid",
};

export const zh: Record<string, string> = {
  ...en,
  contactOwner: "联系站主",
  tabPassword: "密码",
  tabWallet: "钱包签名",
  or: "或",
  emailLabel: "邮箱",
  passwordLabel: "密码",
  loginButton: "登录",
  forgotPasswordPrompt: "忘记密码？",
  forgotPasswordLink: "用重置码找回 →",
  noAccountPrompt: "还没有账号？",
  registerLink: "注册 →",
  loginBadCredentials: "账号或密码错误",
  accountSuspended: "账号已停用，请联系站主",
  evmDiscovering: "正在检测钱包…",
  evmConnecting: "正在连接钱包…",
  evmSigning: "等待钱包签名…",
  evmVerifying: "正在验证签名…",
  evmLoginButton: "使用 MetaMask / OKX Wallet 登录",
  evmPickPrompt: "检测到多个钱包，请选择：",
  evmConfirmInWallet: "请在钱包弹窗中确认签名",
  evmFirstUseHint: "首次使用？请先注册并登录，再到“钱包”页绑定地址，即可使用钱包签名登录",
  evmAuthFailed: "签名验证失败或该地址未绑定账号。请先用密码登录，在“钱包”页绑定地址后再使用钱包登录",
  signatureExpiredRetry: "签名已过期，请重试",
  signatureInvalidRetry: "签名请求已失效，请重试",
  walletAddressInvalid: "钱包地址格式异常",
  evmNotDetected: "未检测到 EVM 钱包，请先安装 MetaMask 或 OKX Wallet 扩展",
  tronMissingPrompt: "未检测到 TronLink 钱包扩展，请先安装：",
  tronWebsite: "TronLink 官网 ↗",
  tronLoginButton: "使用 TronLink 登录",
  tronConnecting: "正在连接钱包…",
  tronSigning: "等待钱包签名…",
  tronVerifying: "正在验证签名…",
  tronConfirmInWallet: "请在 TronLink 中确认签名",
  toastCancelled: "已取消",
  toastSignCancelled: "已取消签名",
  toastConnectCancelled: "已取消连接",
  signatureExpiredReissuing: "签名已过期，正在重新发起…",
  signatureExpiredReissue: "签名已过期，请重新发起",
  signatureVerifyFailed: "签名验证失败",
  registerTitle: "注册",
  identityConflict: "该身份已绑定其他账号",
  goLogin: "去登录",
  confirmPasswordLabel: "确认密码",
  emailCodeLabel: "邮箱验证码",
  emailCodePlaceholder: "6 位数字",
  sendCode: "发送验证码",
  resendCode: "重新发送验证码",
  resendCodeCountdown: "重新发送（{cooldown}s）",
  codeSentHint: "验证码已发送至 {email}，{minutes} 分钟内有效",
  emailVerifyHint: "注册前需要验证邮箱归属；验证码 10 分钟内单次有效",
  registerButton: "注册",
  hasAccountPrompt: "已有账号？",
  loginLink: "登录 →",
  registerBonus: "⬡ 注册即得 1 次免费锻造——先看看炉火",
  enterValidEmailFirst: "请先填写有效邮箱，再发送验证码",
  emailUnavailableSend: "邮件服务暂未开通，暂时无法发送验证码。请稍后再试或联系站主",
  rateLimited: "发送太频繁了，请稍候再试",
  emailFormatInvalid: "邮箱格式不正确",
  registerValidation: "邮箱格式不正确，或密码不符合要求（至少 10 个字符）",
  emailVerificationRequired: "请先获取邮箱验证码",
  emailCodeInvalid: "验证码错误，请检查后重试",
  emailCodeExpired: "验证码已过期，请重新发送",
  emailUnavailableRegister: "邮件服务暂未开通，暂时无法完成注册验证",
  resetTitle: "找回密码",
  resetContactPrompt: "没有收到邮件或遇到其他问题？请",
  requestEmailLabel: "① 注册邮箱",
  sendResetCode: "发送重置码",
  resendResetCode: "重新发送重置码",
  resetCodeSentHint: "⬡ 如果该邮箱已注册，重置码已发送（30 分钟内有效），请查收邮件",
  haveResetCodeHint: "已有重置码？直接填写下方表单",
  resetCodeLabel: "② 重置码",
  newPasswordLabel: "新密码",
  resetButton: "重置密码",
  resetSuccess: "密码已重置，请使用新密码登录",
  resetCodeInvalid: "重置码无效或已过期，请重新发送或联系站主",
  requestInvalid: "请求内容无效",
};

export const ar: Record<string, string> = {
  // 共享锚点词（withContactLink 切分用同一 key 的值）
  contactOwner: "التواصل مع المالك",

  // 登录页 tabs
  tabPassword: "كلمة المرور",
  tabWallet: "توقيع المحفظة",
  or: "أو",

  // 登录页 — 表单
  emailLabel: "البريد الإلكتروني",
  passwordLabel: "كلمة المرور",
  loginButton: "تسجيل الدخول",
  forgotPasswordPrompt: "هل نسيت كلمة المرور؟",
  forgotPasswordLink: "الاسترداد برمز إعادة التعيين ←",
  noAccountPrompt: "ليس لديك حساب بعد؟",
  registerLink: "إنشاء حساب ←",

  // 登录页 — 密码错误
  loginBadCredentials: "الحساب أو كلمة المرور غير صحيحة",
  accountSuspended: "تم إيقاف هذا الحساب، يُرجى التواصل مع المالك",

  // EVM 钱包登录 — 步骤标签
  evmDiscovering: "جارٍ الكشف عن المحفظة…",
  evmConnecting: "جارٍ الاتصال بالمحفظة…",
  evmSigning: "في انتظار توقيع المحفظة…",
  evmVerifying: "جارٍ التحقق من التوقيع…",
  evmLoginButton: "تسجيل الدخول عبر MetaMask / محفظة OKX",
  evmPickPrompt: "تم اكتشاف عدة محافظ، يُرجى الاختيار:",
  evmConfirmInWallet: "يُرجى تأكيد التوقيع في نافذة المحفظة المنبثقة",
  evmFirstUseHint:
    "أول مرة؟ أنشئ حسابًا وسجّل الدخول أولًا، ثم اربط عنوانك في صفحة «المحفظة» لتفعيل تسجيل الدخول بتوقيع المحفظة",

  // EVM 钱包登录 — 错误
  evmAuthFailed:
    "فشل التحقق من التوقيع، أو أن هذا العنوان غير مرتبط بحساب. يُرجى تسجيل الدخول بكلمة المرور أولًا، ثم ربط العنوان في صفحة «المحفظة»، وبعدها استخدم تسجيل الدخول بالمحفظة",
  signatureExpiredRetry: "انتهت صلاحية التوقيع، يُرجى المحاولة مرة أخرى",
  signatureInvalidRetry: "لم يعد طلب التوقيع صالحًا، يُرجى المحاولة مرة أخرى",
  walletAddressInvalid: "تنسيق عنوان المحفظة غير صحيح",
  evmNotDetected:
    "لم يتم اكتشاف محفظة EVM مُضمَّنة. يُرجى تثبيت إضافة MetaMask أو محفظة OKX أولًا",

  // TronLink 钱包登录
  tronMissingPrompt: "لم يتم اكتشاف إضافة محفظة TronLink. يُرجى تثبيتها أولًا:",
  tronWebsite: "الموقع الرسمي لـ TronLink ↗",
  tronLoginButton: "تسجيل الدخول عبر TronLink",
  tronConnecting: "جارٍ الاتصال بالمحفظة…",
  tronSigning: "في انتظار توقيع المحفظة…",
  tronVerifying: "جارٍ التحقق من التوقيع…",
  tronConfirmInWallet: "يُرجى تأكيد التوقيع في TronLink",

  // 钱包登录 — toast / 过渡文案
  toastCancelled: "تم الإلغاء",
  toastSignCancelled: "تم إلغاء التوقيع",
  toastConnectCancelled: "تم إلغاء الاتصال",
  signatureExpiredReissuing: "انتهت صلاحية التوقيع، جارٍ إعادة الإرسال…",
  signatureExpiredReissue: "انتهت صلاحية التوقيع، أعد الإرسال",
  signatureVerifyFailed: "فشل التحقق من التوقيع",

  // 注册页
  registerTitle: "إنشاء حساب",
  identityConflict: "هذه الهوية مرتبطة بالفعل بحساب آخر",
  goLogin: "الانتقال إلى تسجيل الدخول",
  confirmPasswordLabel: "تأكيد كلمة المرور",
  emailCodeLabel: "رمز التحقق عبر البريد الإلكتروني",
  emailCodePlaceholder: "٦ أرقام",
  sendCode: "إرسال الرمز",
  resendCode: "إعادة إرسال الرمز",
  resendCodeCountdown: "إعادة الإرسال ({cooldown}ث)",
  codeSentHint: "تم إرسال رمز إلى {email}، صالح لمدة {minutes} دقيقة",
  emailVerifyHint:
    "يجب التحقق من ملكية البريد الإلكتروني قبل إنشاء الحساب؛ الرمز صالح لمرة واحدة خلال ١٠ دقائق",
  registerButton: "إنشاء حساب",
  hasAccountPrompt: "هل لديك حساب بالفعل؟",
  loginLink: "تسجيل الدخول ←",
  registerBonus: "⬡ احصل على عملية صهر مجانية واحدة عند التسجيل — ألقِ نظرة على اللهب أولًا",

  // 注册页 — 错误
  enterValidEmailFirst: "يُرجى إدخال بريد إلكتروني صالح قبل إرسال الرمز",
  emailUnavailableSend:
    "خدمة البريد الإلكتروني غير متاحة حاليًا، لذا تعذّر إرسال الرمز. يُرجى المحاولة لاحقًا أو التواصل مع المالك",
  rateLimited: "الإرسال متكرر جدًا، يُرجى المحاولة بعد قليل",
  emailFormatInvalid: "تنسيق البريد الإلكتروني غير صحيح",
  registerValidation:
    "تنسيق البريد الإلكتروني غير صحيح، أو أن كلمة المرور لا تستوفي المتطلبات (١٠ أحرف على الأقل)",
  emailVerificationRequired: "يُرجى الحصول على رمز التحقق عبر البريد الإلكتروني أولًا",
  emailCodeInvalid: "الرمز غير صحيح، يُرجى التحقق والمحاولة مرة أخرى",
  emailCodeExpired: "انتهت صلاحية الرمز، يُرجى إعادة الإرسال",
  emailUnavailableRegister:
    "خدمة البريد الإلكتروني غير متاحة حاليًا، لذا تعذّر إكمال التحقق للتسجيل",

  // 找回密码页
  resetTitle: "استرداد كلمة المرور",
  resetContactPrompt: "لم تستلم البريد الإلكتروني أو واجهت مشكلات أخرى؟ يُرجى",
  requestEmailLabel: "① البريد الإلكتروني المسجَّل",
  sendResetCode: "إرسال رمز إعادة التعيين",
  resendResetCode: "إعادة إرسال رمز إعادة التعيين",
  resetCodeSentHint:
    "⬡ إذا كان هذا البريد الإلكتروني مسجَّلًا، فقد تم إرسال رمز إعادة التعيين (صالح لمدة ٣٠ دقيقة)؛ يُرجى التحقق من بريدك",
  haveResetCodeHint: "هل لديك رمز إعادة تعيين بالفعل؟ املأ النموذج أدناه مباشرة",
  resetCodeLabel: "② رمز إعادة التعيين",
  newPasswordLabel: "كلمة المرور الجديدة",
  resetButton: "إعادة تعيين كلمة المرور",
  resetSuccess: "تمت إعادة تعيين كلمة المرور، يُرجى تسجيل الدخول بكلمة المرور الجديدة",
  resetCodeInvalid:
    "رمز إعادة التعيين غير صالح أو منتهي الصلاحية، يُرجى إعادة الإرسال أو التواصل مع المالك",
  requestInvalid: "محتوى الطلب غير صالح",
};
