/**
 * 命名空间:auth（登录/注册/重置）。由 auth 迁移 agent 填充。
 * 用法:t("auth.xxx")。两侧 key 必须一致。
 */
export const en: Record<string, string> = {
  // 共享锚点词（withContactLink 切分用同一 key 的值）
  contactOwner: "contact support",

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
  loginBadCredentials:
    "Email or password is incorrect. If you haven't signed up yet, create an account first",
  restoringSession: "Restoring session",
  continueToWorkspace: "Continue to workspace",
  accountSuspended: "This account has been suspended. Please contact support",

  // EVM 钱包登录 — 步骤标签
  evmDiscovering: "Detecting wallet…",
  evmConnecting: "Connecting wallet…",
  evmSigning: "Waiting for wallet signature…",
  evmVerifying: "Verifying signature…",
  evmLoginButton: "Log in with MetaMask / OKX Wallet",
  evmPickPrompt: "Multiple wallets detected. Choose one to continue:",
  evmGenericWallet: "Browser wallet",
  evmConfirmInWallet: "Confirm the signature request in your wallet",
  evmFirstUseHint:
    "New to wallet login? Sign up with email first, then bind your address on the Wallet page",

  // EVM 钱包登录 — 错误
  evmAuthFailed:
    "This address isn't bound to an account, or the signature couldn't be verified. Log in with your password, bind the address on the Wallet page, and try again",
  signatureExpiredRetry: "The signature has expired, please try again",
  signatureInvalidRetry: "The signature request is no longer valid, please try again",
  walletAddressInvalid: "Invalid wallet address format",
  evmNotDetected:
    "No compatible browser wallet detected. Install MetaMask or OKX Wallet, then try again",

  // TronLink 钱包登录
  tronMissingPrompt: "TronLink wasn't detected. Install the extension, then try again:",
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
  registerBonus: "⬡ Create an account and get your first forge free",
  acceptTermsPre: "I have read and agree to the",
  acceptTermsJoin: " and ",

  // 注册页 — 错误
  enterValidEmailFirst: "Please enter a valid email before sending the code",
  emailUnavailableSend:
    "We couldn't send the verification code. Try again later or contact support",
  rateLimited: "Sending too frequently, please try again shortly",
  emailFormatInvalid: "Invalid email format",
  registerValidation:
    "Invalid email format, or the password doesn't meet the requirements (at least 10 characters)",
  emailVerificationRequired: "Please get the email verification code first",
  emailCodeInvalid: "Incorrect code, please check and try again",
  emailCodeExpired: "The code has expired, please resend it",
  emailUnavailableRegister:
    "Email verification is temporarily unavailable. Please try again later",

  // 找回密码页
  resetTitle: "Recover password",
  resetContactPrompt: "Didn't receive the email or need help?",
  requestEmailLabel: "① Registered email",
  sendResetCode: "Send reset code",
  resendResetCode: "Resend reset code",
  resetCodeSentHint:
    "If an account uses this email, we'll send a reset code valid for 30 minutes. Check your inbox and spam folder",
  haveResetCodeHint: "Already have a reset code? Fill in the form below directly",
  resetCodeLabel: "② Reset code",
  newPasswordLabel: "New password",
  resetButton: "Reset password",
  resetSuccess: "Password reset, please log in with your new password",
  resetCodeInvalid:
    "This reset code is invalid or has expired. Request a new code or contact support",
  requestInvalid: "The request content is invalid",

  // 本地表单校验（Zod message 保存这些 key，页面再经 t() 解析）
  validationPasswordMin: "Password must be at least 10 characters",
  validationPasswordMax: "Password must be no more than 256 characters",
  validationAccountMax: "Email must be no more than 254 characters",
  validationEmailFormat: "Invalid email format",
  validationCodeSixDigits: "Enter the 6-digit verification code",
  validationTermsRequired: "Read and accept the terms and privacy policy to continue",
  validationPasswordsMismatch: "The two passwords do not match",
  validationAccountRequired: "Enter your email",
  validationPasswordRequired: "Enter your password",
  validationCurrentPasswordRequired: "Enter your current password",
  validationNewPasswordDifferent: "The new password must differ from the current password",
  validationRegisteredEmailRequired: "Enter your registered email",
  validationValidEmailRequired: "Enter a valid email",
  validationResetCodeRequired: "Enter the reset code",
};

export const zh: Record<string, string> = {
  ...en,
  contactOwner: "联系支持",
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
  loginBadCredentials: "邮箱或密码不正确；如果尚未注册，请先创建账号",
  restoringSession: "正在恢复登录状态",
  continueToWorkspace: "进入工作台",
  accountSuspended: "账号已停用，请联系支持",
  evmDiscovering: "正在检测钱包…",
  evmConnecting: "正在连接钱包…",
  evmSigning: "等待钱包签名…",
  evmVerifying: "正在验证签名…",
  evmLoginButton: "使用 MetaMask / OKX Wallet 登录",
  evmPickPrompt: "检测到多个钱包，请选择一个继续：",
  evmGenericWallet: "浏览器钱包",
  evmConfirmInWallet: "请在钱包中确认签名请求",
  evmFirstUseHint: "首次使用钱包登录？请先用邮箱注册，再到“钱包”页绑定地址",
  evmAuthFailed: "该地址尚未绑定账号，或签名验证失败。请先用密码登录，在“钱包”页绑定地址后重试",
  signatureExpiredRetry: "签名已过期，请重试",
  signatureInvalidRetry: "签名请求已失效，请重试",
  walletAddressInvalid: "钱包地址格式异常",
  evmNotDetected: "未检测到兼容的钱包。请安装 MetaMask 或 OKX Wallet 后重试",
  tronMissingPrompt: "未检测到 TronLink，请安装扩展后重试：",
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
  registerBonus: "⬡ 注册即享首次锻造免费",
  acceptTermsPre: "我已阅读并同意",
  acceptTermsJoin: "和",
  enterValidEmailFirst: "请先填写有效邮箱，再发送验证码",
  emailUnavailableSend: "验证码发送失败，请稍后重试或联系支持",
  rateLimited: "发送太频繁了，请稍候再试",
  emailFormatInvalid: "邮箱格式不正确",
  registerValidation: "邮箱格式不正确，或密码不符合要求（至少 10 个字符）",
  emailVerificationRequired: "请先获取邮箱验证码",
  emailCodeInvalid: "验证码错误，请检查后重试",
  emailCodeExpired: "验证码已过期，请重新发送",
  emailUnavailableRegister: "邮箱验证暂不可用，请稍后重试",
  resetTitle: "找回密码",
  resetContactPrompt: "没有收到邮件或需要帮助？",
  requestEmailLabel: "① 注册邮箱",
  sendResetCode: "发送重置码",
  resendResetCode: "重新发送重置码",
  resetCodeSentHint: "如果该邮箱已注册，我们会发送 30 分钟内有效的重置码。请检查收件箱和垃圾邮件",
  haveResetCodeHint: "已有重置码？直接填写下方表单",
  resetCodeLabel: "② 重置码",
  newPasswordLabel: "新密码",
  resetButton: "重置密码",
  resetSuccess: "密码已重置，请使用新密码登录",
  resetCodeInvalid: "重置码无效或已过期，请重新获取或联系支持",
  requestInvalid: "请求内容无效",
  validationPasswordMin: "密码至少 10 个字符",
  validationPasswordMax: "密码最长 256 个字符",
  validationAccountMax: "邮箱最长 254 个字符",
  validationEmailFormat: "邮箱格式不正确",
  validationCodeSixDigits: "请输入 6 位验证码",
  validationTermsRequired: "请先阅读并同意服务条款和隐私政策",
  validationPasswordsMismatch: "两次输入不一致",
  validationAccountRequired: "请输入邮箱",
  validationPasswordRequired: "请输入密码",
  validationCurrentPasswordRequired: "请输入当前密码",
  validationNewPasswordDifferent: "新密码不能与当前密码相同",
  validationRegisteredEmailRequired: "请输入注册邮箱",
  validationValidEmailRequired: "请输入有效邮箱",
  validationResetCodeRequired: "请输入重置码",
};

export const ar: Record<string, string> = {
  // 共享锚点词（withContactLink 切分用同一 key 的值）
  contactOwner: "التواصل مع الدعم",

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
  loginBadCredentials:
    "البريد الإلكتروني أو كلمة المرور غير صحيحة. إذا لم تكن مسجلاً، فأنشئ حسابًا أولاً",
  restoringSession: "جارٍ استعادة الجلسة",
  continueToWorkspace: "المتابعة إلى مساحة العمل",
  accountSuspended: "تم إيقاف هذا الحساب. يُرجى التواصل مع الدعم",

  // EVM 钱包登录 — 步骤标签
  evmDiscovering: "جارٍ الكشف عن المحفظة…",
  evmConnecting: "جارٍ الاتصال بالمحفظة…",
  evmSigning: "في انتظار توقيع المحفظة…",
  evmVerifying: "جارٍ التحقق من التوقيع…",
  evmLoginButton: "تسجيل الدخول عبر MetaMask / محفظة OKX",
  evmPickPrompt: "تم اكتشاف عدة محافظ. اختر واحدة للمتابعة:",
  evmGenericWallet: "محفظة المتصفح",
  evmConfirmInWallet: "أكّد طلب التوقيع في محفظتك",
  evmFirstUseHint:
    "جديد في تسجيل الدخول بالمحفظة؟ أنشئ حسابًا بالبريد أولًا، ثم اربط عنوانك في صفحة «المحفظة»",

  // EVM 钱包登录 — 错误
  evmAuthFailed:
    "هذا العنوان غير مرتبط بحساب، أو تعذّر التحقق من التوقيع. سجّل الدخول بكلمة المرور، واربط العنوان في صفحة «المحفظة»، ثم حاول مجددًا",
  signatureExpiredRetry: "انتهت صلاحية التوقيع، يُرجى المحاولة مرة أخرى",
  signatureInvalidRetry: "لم يعد طلب التوقيع صالحًا، يُرجى المحاولة مرة أخرى",
  walletAddressInvalid: "تنسيق عنوان المحفظة غير صحيح",
  evmNotDetected:
    "لم تُكتشف محفظة متصفح متوافقة. ثبّت MetaMask أو محفظة OKX ثم حاول مجددًا",

  // TronLink 钱包登录
  tronMissingPrompt: "لم يُكتشف TronLink. ثبّت الإضافة ثم حاول مجددًا:",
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
  registerBonus: "⬡ أنشئ حسابًا واحصل على صياغتك الأولى مجانًا",
  acceptTermsPre: "قرأت وأوافق على",
  acceptTermsJoin: " و",

  // 注册页 — 错误
  enterValidEmailFirst: "يُرجى إدخال بريد إلكتروني صالح قبل إرسال الرمز",
  emailUnavailableSend:
    "تعذّر إرسال رمز التحقق. حاول لاحقًا أو تواصل مع الدعم",
  rateLimited: "الإرسال متكرر جدًا، يُرجى المحاولة بعد قليل",
  emailFormatInvalid: "تنسيق البريد الإلكتروني غير صحيح",
  registerValidation:
    "تنسيق البريد الإلكتروني غير صحيح، أو أن كلمة المرور لا تستوفي المتطلبات (١٠ أحرف على الأقل)",
  emailVerificationRequired: "يُرجى الحصول على رمز التحقق عبر البريد الإلكتروني أولًا",
  emailCodeInvalid: "الرمز غير صحيح، يُرجى التحقق والمحاولة مرة أخرى",
  emailCodeExpired: "انتهت صلاحية الرمز، يُرجى إعادة الإرسال",
  emailUnavailableRegister:
    "التحقق عبر البريد غير متاح مؤقتًا. حاول لاحقًا",

  // 找回密码页
  resetTitle: "استرداد كلمة المرور",
  resetContactPrompt: "لم تستلم الرسالة أو تحتاج إلى مساعدة؟",
  requestEmailLabel: "① البريد الإلكتروني المسجَّل",
  sendResetCode: "إرسال رمز إعادة التعيين",
  resendResetCode: "إعادة إرسال رمز إعادة التعيين",
  resetCodeSentHint:
    "إذا كان هذا البريد مرتبطًا بحساب، فسنرسل رمزًا صالحًا لمدة ٣٠ دقيقة. تحقّق من صندوق الوارد والبريد غير المرغوب فيه",
  haveResetCodeHint: "هل لديك رمز إعادة تعيين بالفعل؟ املأ النموذج أدناه مباشرة",
  resetCodeLabel: "② رمز إعادة التعيين",
  newPasswordLabel: "كلمة المرور الجديدة",
  resetButton: "إعادة تعيين كلمة المرور",
  resetSuccess: "تمت إعادة تعيين كلمة المرور، يُرجى تسجيل الدخول بكلمة المرور الجديدة",
  resetCodeInvalid:
    "رمز إعادة التعيين غير صالح أو منتهي الصلاحية. اطلب رمزًا جديدًا أو تواصل مع الدعم",
  requestInvalid: "محتوى الطلب غير صالح",
  validationPasswordMin: "يجب ألا تقل كلمة المرور عن ١٠ أحرف",
  validationPasswordMax: "يجب ألا تزيد كلمة المرور على ٢٥٦ حرفًا",
  validationAccountMax: "يجب ألا يزيد البريد الإلكتروني على ٢٥٤ حرفًا",
  validationEmailFormat: "تنسيق البريد الإلكتروني غير صحيح",
  validationCodeSixDigits: "أدخل رمز التحقق المكوّن من ٦ أرقام",
  validationTermsRequired: "اقرأ الشروط وسياسة الخصوصية ووافق عليهما للمتابعة",
  validationPasswordsMismatch: "كلمتا المرور غير متطابقتين",
  validationAccountRequired: "أدخل بريدك الإلكتروني",
  validationPasswordRequired: "أدخل كلمة المرور",
  validationCurrentPasswordRequired: "أدخل كلمة المرور الحالية",
  validationNewPasswordDifferent: "يجب أن تختلف كلمة المرور الجديدة عن الحالية",
  validationRegisteredEmailRequired: "أدخل بريدك الإلكتروني المسجّل",
  validationValidEmailRequired: "أدخل بريدًا إلكترونيًا صالحًا",
  validationResetCodeRequired: "أدخل رمز إعادة التعيين",
};
