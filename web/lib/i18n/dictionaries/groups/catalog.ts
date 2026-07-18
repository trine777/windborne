/** 命名空间:catalog（资产库 library + 购买 buy + 支付 pay）。用法:t("catalog.xxx")。 */
export const en: Record<string, string> = {
  // —— 资产库列表 library/page.tsx ——
  libraryTitle: "Asset library",
  emptyHint: "Your library is empty. Skills you forge or items you buy will appear here",
  goForge: "Start a forge",
  viewPack: "View document bundle",
  backToLibrary: "← Back to library",
  grantedAt: "Added on {date}",
  viewDetail: "View details →",
  buyEntry: "Buy here →",
  delete: "Delete",
  removeFromLibrary: "Remove from library",
  removePaidWarning:
    "This purchased asset will disappear from your library, but your entitlement will remain. Contact support to restore it later.",
  toastDeleted: "Removed from library",

  // —— 下载按钮 7 态（library 列表 + 详情共用） ——
  download: "Download",
  downloadStarted: "Download started",
  downloadPreparing: "Preparing…",
  downloadDenied: "You don't have permission to download this file",
  downloadGone: "Delisted — download stopped",
  downloadUnavailable: "Temporarily unavailable, retrying in {sec}s",
  downloadTimeout: "Preparation timed out, tap to retry",
  downloadStoppedGone:
    "This file is no longer available. Your entitlement remains; contact support to restore access",

  // —— 资产详情 library/[ref]/page.tsx ——
  positioning: "Overview",
  assetRef: "Asset ID",
  category: "Category",
  addedAt: "Added on",

  // —— 商品页 buy/[productId]/page.tsx ——
  back: "← Back",
  packTitle: "Cognitive atomism document bundle",
  packPending: "Document bundle · details coming soon",
  buyTerms: "One-time purchase · download anytime · non-refundable; exceptional cases are handled by support",
  contentsTitle: "Contents",
  manifestPreview: "▸ manifest preview",

  // —— 购买交互 buy/[productId]/buy-client.tsx ——
  payMethod: "Payment method",
  payWechat: "WeChat scan",
  payUsdt: "USDT",
  chainTron: "TRON (TRC-20)",
  chainBsc: "BSC (BEP-20)",
  usdtRateNote: "USDT is charged at a fixed rate of 1 USDT = ¥6; the amount due includes a unique trailing digit",
  usdtBscNote: "; the BSC chain supports one-tap payment via MetaMask / OKX Wallet",
  notPurchasable: "This item is currently unavailable for purchase",
  buy: "Buy",
  reorder: "Reorder",
  afterPayHint: "Goes to your library automatically after payment, ready to download",

  // —— 支付收银台 pay/[orderNo]/page.tsx ——
  orderNotFound: "Order not found",
  viewOrders: "View orders",
  orderExpired: "Order expired, the QR code is no longer valid",
  reorder2: "Reorder",
  expiredPaidNote: "If you paid after it expired, your payment is not lost — please email",
  contactOwner: "contact support",
  expiredPaidNoteTail: " for a manual check",
  done: "Done",
  doneNailPack: "Payment complete. Your files are ready in the library",
  doneCredits: "Payment complete. Credits have been added to your wallet",
  ctaGoLibrary: "Go to library to download",
  ctaViewWallet: "View wallet balance",
  orderNo: "Order {orderNo}",
  remaining: "Left ",
  goPayBtcpay: "Pay now (BTCPay checkout)",
  btcpayNote: "The checkout opens in a new window; please transfer the exact amount shown (TRON network); on-chain confirmation takes about 36 seconds",
  payWindowEnded: "The payment window has ended, please do not pay again; if you already paid, please",
  contactOwnerShort: "contact support",
  paidStalled: "Crediting is taking longer than expected. Stay here or check your order again later",
  manualRefresh: "Manual refresh",
  paidCrediting: "Payment received, crediting…",
  waitingPayment: "◌ Waiting for payment…",
  legacyPaymentRetiredTitle: "This payment method has been retired",
  legacyPaymentRetiredBody:
    "On-chain payment is no longer accepted. Do not transfer to the old address or checkout. Create a new order and pay in CNY instead.",
  legacyPaymentRetiredCta: "Create a new CNY order",

  // —— BSC 收银面板 components/pay/BscPayPanel.tsx ——
  bscStepConnecting: "Connecting wallet…",
  bscStepSwitching: "Switching to BNB Smart Chain…",
  bscStepSending: "Confirm the transfer in your wallet…",
  bscPayWith: "Pay directly with {wallet}",
  bscAutoSwitchNote: "Will auto-switch to BNB Smart Chain and send the exact USDT amount",
  bscTxSubmitted: "Transfer submitted, awaiting on-chain confirmation (about 45s)",
  bscTxSubmittedHint: "Submitted transaction {tx}; this page updates automatically once credited",
  bscPayFailed: "Wallet payment did not complete; you can transfer manually to the address below",
  bscQrAria: "BSC USDT receiving QR code",
  bscCopiedAddress: "Receiving address copied",
  bscCopyAddress: "Copy address",
  bscNetworkNote: "USDT on the {network} network only — sending on the wrong chain cannot be auto-credited; on-chain confirmation takes about 45s",

  // —— 微信二维码面板 components/pay/QrPanel.tsx ——
  qrWechatAria: "WeChat payment QR code",
  qrCopiedLink: "Payment link copied",
  qrCopyLink: "Copy link",

  // —— 应付金额展示 components/pay/AmountNotice.tsx ——
  amountPayCny: "Please pay",
  amountPayUsdt: "Amount due",
  amountCopy: "Copy",
  amountCopiedAmount: "Amount due copied",
  amountDiffersNote:
    "The payable amount may differ from the list price (¥{amount}) by up to about ¥0.09. The unique ending identifies your order; pay the amount above exactly. It doesn't affect your entitlement or discount tier",
  amountExactNote:
    "Please pay this exact amount — the actual amount may differ from the list price by a few cents to identify your order; overpaying or underpaying cannot be auto-credited",
  amountManualInputNote:
    "After scanning, manually enter the exact amount above; a mismatch cannot be auto-credited",
  amountWechatNote:
    "Open WeChat “Scan”, scan to pay; the amount is filled in automatically — just confirm",
  amountUsdtExactNote:
    "Please transfer this exact amount; the trailing digits identify your order",

  // —— 资产内容物清单 components/library/AssetContents.tsx ——
  contentsListTitle: "File manifest",
  copiedSha256: "sha256 copied",
  copyFailed: "Copy failed, please select the text manually",
  copyShaAria: "Copy sha256 of {path}",
  fileCount: "{n} files",

  // —— 资产库行内清单 components/library/LibraryInlineContents.tsx ——
  loadingContents: "Loading manifest…",

  // ——— catalog.ts 数据文案（资产分类 / 市场状态 / nail_pack 定位与内容物）———
  // 资产分类标签（ASSET_CATEGORY_LABELS，闭集与后端一致）
  categorySkill: "Skill",
  categoryDataset: "Dataset",
  categoryPrompt: "Prompt",
  categoryDoc: "Document",
  categoryOther: "Other",

  // 市场化状态标注（MARKET_STATUS_LABEL / NOTE）
  marketStatusLabel: "Marketplace · coming soon",
  marketStatusNote:
    "Listing for sale is a later capability. For now, turning something into an asset only files it as a private entry in your personal library and it isn't traded externally.",

  // nail_pack 商品定位（NAIL_PACK_POSITIONING）
  nailPackPositioning:
    "Independent-workshop theory · buy once, load it into your own agent and use it without limit",

  // nail_pack 内容物清单（NAIL_PACK_CONTENTS）
  nailPackContents1:
    "Cognitive-atom theory document set (36 .md files: axiom base / unified axioms / deductive baseline / grounded theory / process reports / stress tests)",
  nailPackContents2: "manifest.json (file manifest and licensing notes)",

  // 锻成钉标准化内容物（NAIL_STANDARD_CONTENTS）
  nailStandardContents1:
    "SKILL.md — task contract and agent-skills entry (required)",
  nailStandardContents2:
    "AGENTS.md — execution context, workflow guidance, and acceptance checks (required)",
  nailStandardContents3: "README.md — human-readable usage guide",
  nailStandardContents4:
    "manifest.json — file manifest and licensing notes (name / version / forge_id / files[] / spec)",

  // 资产库友好标题（libraryItemView，购买成套包）
  libraryNailPackTitle: "Cognitive atomism document bundle",

  // 折扣阶梯展示表（RECHARGE_DISCOUNT_LADDER；range 为数值标签不动，label 为折扣说明）
  discountLabelFull: "List price",
  discountLabel80: "20% off",
  discountLabel65: "35% off",
};

export const zh: Record<string, string> = {
  ...en,
  libraryTitle: "资产库",
  emptyHint: "资产库还是空的。锻造出的技能和购买的内容会保存在这里",
  goForge: "开始锻造",
  viewPack: "查看文档成套包",
  backToLibrary: "← 返回资产库",
  grantedAt: "入库于 {date}",
  viewDetail: "查看详情 →",
  buyEntry: "购买入口 →",
  delete: "删除",
  removeFromLibrary: "从资产库移除",
  removePaidWarning: "移除后，该付费资产将不再显示，但购买权益仍会保留。需要恢复时请联系支持。",
  toastDeleted: "已从资产库移除",
  download: "下载",
  downloadStarted: "已开始下载",
  downloadPreparing: "准备中…",
  downloadDenied: "当前账号无权下载该文件",
  downloadGone: "已下架，下载已停止",
  downloadUnavailable: "暂不可用，{sec}s 后自动重试",
  downloadTimeout: "准备超时，点击重试",
  downloadStoppedGone: "文件已不可用，但下载权益仍保留；请联系支持恢复",
  positioning: "内容简介",
  assetRef: "资产标识",
  category: "分类",
  addedAt: "入库时间",
  back: "← 返回",
  packTitle: "认知原子理论文档成套包",
  packPending: "文档成套包 · 详情即将上线",
  buyTerms: "一次购买 · 随时重新下载 · 数字商品不支持退款；特殊情况请联系支持",
  contentsTitle: "内容物清单",
  manifestPreview: "▸ manifest 预览",
  payMethod: "支付方式",
  payWechat: "微信扫码",
  payUsdt: "USDT",
  chainTron: "TRON（TRC-20）",
  chainBsc: "BSC（BEP-20）",
  usdtRateNote: "USDT 按 1 USDT = ¥6 固定汇率计价，应付金额带有唯一尾数",
  usdtBscNote: "；BSC 链支持 MetaMask / OKX Wallet 一键支付",
  notPurchasable: "当前商品暂不可购买",
  buy: "购买",
  reorder: "重新下单",
  afterPayHint: "支付后自动入库，可在资产库下载",
  orderNotFound: "订单不存在",
  viewOrders: "查看订单",
  orderExpired: "订单已过期，二维码已失效",
  reorder2: "重新下单",
  expiredPaidNote: "如果你已在过期后付款，款项不会丢失——请邮件",
  contactOwner: "联系支持",
  expiredPaidNoteTail: "人工核对",
  done: "已完成",
  doneNailPack: "支付完成，文件已加入资产库",
  doneCredits: "支付完成，额度已加入钱包",
  ctaGoLibrary: "去资产库下载",
  ctaViewWallet: "查看钱包余额",
  orderNo: "订单 {orderNo}",
  remaining: "剩余 ",
  goPayBtcpay: "立即支付（BTCPay 收银台）",
  btcpayNote: "收银台将在新窗口打开；请按显示金额精确转账（TRON 网络），链上确认约需 36 秒",
  payWindowEnded: "支付窗口已结束，请勿再次付款；如已付款请",
  contactOwnerShort: "联系支持",
  paidStalled: "入账时间超出预期，可留在本页等待或稍后查看订单",
  manualRefresh: "手动刷新",
  paidCrediting: "已收到付款，正在入账…",
  waitingPayment: "◌ 等待支付中…",
  legacyPaymentRetiredTitle: "该支付方式已退役",
  legacyPaymentRetiredBody: "链上收款已停止，请勿向旧地址或旧收银台转账。请重新创建订单并使用人民币支付。",
  legacyPaymentRetiredCta: "重新创建人民币订单",
  bscStepConnecting: "正在连接钱包…",
  bscStepSwitching: "正在切换到 BNB Smart Chain…",
  bscStepSending: "请在钱包中确认转账…",
  bscPayWith: "使用 {wallet} 直接支付",
  bscAutoSwitchNote: "将自动切换到 BNB Smart Chain 并按精确金额发起 USDT 转账",
  bscTxSubmitted: "转账已提交，等待链上确认（约 45 秒）",
  bscTxSubmittedHint: "交易 {tx} 已提交，入账后本页会自动更新",
  bscPayFailed: "钱包支付未完成，可改用下方地址手动转账",
  bscQrAria: "BSC USDT 收款二维码",
  bscCopiedAddress: "已复制收款地址",
  bscCopyAddress: "复制地址",
  bscNetworkNote: "仅限 {network} 网络的 USDT——转错链无法自动入账；链上确认约需 45 秒",
  qrWechatAria: "微信支付二维码",
  qrCopiedLink: "已复制支付链接",
  qrCopyLink: "复制链接",
  amountPayCny: "请支付",
  amountPayUsdt: "应付金额",
  amountCopy: "复制",
  amountCopiedAmount: "已复制应付金额",
  amountDiffersNote: "应付金额可能与标价（¥{amount}）相差不超过约 ¥0.09。尾数用于匹配订单，请严格按上方金额支付，不影响权益和折扣档位。",
  amountExactNote: "请严格按上方金额支付，系统会通过尾数自动匹配订单。",
  amountManualInputNote: "转账时请手动输入完整金额，不要四舍五入。",
  amountWechatNote: "请使用微信扫描二维码，并按上方金额完成支付。",
  amountUsdtExactNote: "请按上方 USDT 金额精确转账，勿修改尾数。",
  contentsListTitle: "内容物清单",
  copiedSha256: "已复制 sha256",
  copyFailed: "复制失败，请手动选择文本",
  copyShaAria: "复制 {path} 的 sha256",
  fileCount: "{n} 个文件",
  loadingContents: "加载清单…",
  categorySkill: "技能",
  categoryDataset: "数据集",
  categoryPrompt: "提示词",
  categoryDoc: "文档",
  categoryOther: "其他",
  marketStatusLabel: "市场状态",
  marketStatusNote: "当前为私有资产，仅你可见",
  nailPackPositioning: "独立工坊理论文档集；一次购买，可加载到自己的 Agent 中反复使用",
  nailPackContents1: "认知原子理论文档集（36 个 .md 文件，涵盖公理基础、推演基线、扎根理论、过程报告与压力测试）",
  nailPackContents2: "manifest.json（文件清单与许可说明）",
  nailStandardContents1: "SKILL.md — 任务契约与技能入口（必需）",
  nailStandardContents2: "AGENTS.md — 执行 Agent 的环境、流程与验收说明（必需）",
  nailStandardContents3: "README.md — 面向使用者的操作指南",
  nailStandardContents4: "manifest.json — 文件清单、版本与许可说明",
  libraryNailPackTitle: "认知原子理论文档成套包",
  discountLabelFull: "原价",
  discountLabel80: "8 折",
  discountLabel65: "65 折",
};

export const ar: Record<string, string> = {
  // —— 资产库列表 library/page.tsx ——
  libraryTitle: "مكتبة الأصول",
  emptyHint: "مكتبتك فارغة. ستظهر هنا المهارات التي تصوغها والمحتويات التي تشتريها",
  goForge: "بدء صياغة",
  viewPack: "عرض حزمة الوثائق",
  backToLibrary: "العودة إلى المكتبة →",
  grantedAt: "أُضيف في {date}",
  viewDetail: "عرض التفاصيل ←",
  buyEntry: "الشراء من هنا ←",
  delete: "حذف",
  removeFromLibrary: "إزالة من المكتبة",
  removePaidWarning:
    "سيختفي هذا الأصل المدفوع من مكتبتك، لكن استحقاقك سيبقى محفوظًا. تواصل مع الدعم لاستعادته لاحقًا.",
  toastDeleted: "تمت الإزالة من المكتبة",

  // —— 下载按钮 7 态（library 列表 + 详情共用） ——
  download: "تنزيل",
  downloadStarted: "بدأ التنزيل",
  downloadPreparing: "جارٍ التحضير…",
  downloadDenied: "لا تملك صلاحية تنزيل هذا الملف",
  downloadGone: "تمت إزالته — توقّف التنزيل",
  downloadUnavailable: "غير متاح مؤقتًا، ستُعاد المحاولة بعد {sec} ثانية",
  downloadTimeout: "انتهت مهلة التحضير، اضغط لإعادة المحاولة",
  downloadStoppedGone:
    "لم يعد الملف متاحًا، لكن استحقاقك محفوظ. تواصل مع الدعم لاستعادة الوصول",

  // —— 资产详情 library/[ref]/page.tsx ——
  positioning: "نبذة",
  assetRef: "معرّف الأصل",
  category: "التصنيف",
  addedAt: "وقت الإضافة",

  // —— 商品页 buy/[productId]/page.tsx ——
  back: "رجوع →",
  packTitle: "حزمة وثائق نظرية الذرّة المعرفية",
  packPending: "حزمة وثائق · التفاصيل قريبًا",
  buyTerms: "شراء لمرة واحدة · تنزيل في أي وقت · غير قابل للاسترداد؛ يتولى الدعم الحالات الاستثنائية",
  contentsTitle: "قائمة المحتويات",
  manifestPreview: "▸ معاينة الـ manifest",

  // —— 购买交互 buy/[productId]/buy-client.tsx ——
  payMethod: "طريقة الدفع",
  payWechat: "مسح WeChat",
  payUsdt: "USDT",
  chainTron: "‏TRON ‏(TRC-20)",
  chainBsc: "‏BSC ‏(BEP-20)",
  usdtRateNote: "يُحتسب USDT بسعر صرف ثابت 1 USDT = ¥6، ويتضمّن المبلغ المستحق رقمًا أخيرًا مميّزًا",
  usdtBscNote: "؛ تدعم شبكة BSC الدفع المباشر بنقرة واحدة عبر MetaMask / محفظة OKX",
  notPurchasable: "هذا العنصر غير متاح للشراء حاليًا",
  buy: "شراء",
  reorder: "إعادة الطلب",
  afterPayHint: "يُضاف إلى مكتبتك تلقائيًا بعد الدفع، وجاهز للتنزيل",

  // —— 支付收银台 pay/[orderNo]/page.tsx ——
  orderNotFound: "الطلب غير موجود",
  viewOrders: "عرض الطلبات",
  orderExpired: "انتهت صلاحية الطلب، ولم يعد رمز QR صالحًا",
  reorder2: "إعادة الطلب",
  expiredPaidNote: "إذا دفعت بعد انتهاء الصلاحية، فلن تضيع أموالك — يُرجى مراسلة",
  contactOwner: "التواصل مع الدعم",
  expiredPaidNoteTail: " للتحقق اليدوي",
  done: "اكتمل",
  doneNailPack: "اكتمل الدفع. ملفاتك جاهزة في المكتبة",
  doneCredits: "اكتمل الدفع. أُضيف الرصيد إلى محفظتك",
  ctaGoLibrary: "اذهب إلى المكتبة للتنزيل",
  ctaViewWallet: "عرض رصيد المحفظة",
  orderNo: "الطلب {orderNo}",
  remaining: "المتبقّي ",
  goPayBtcpay: "ادفع الآن (صفحة دفع BTCPay)",
  btcpayNote: "ستُفتح صفحة الدفع في نافذة جديدة؛ يُرجى تحويل المبلغ المعروض بدقّة (شبكة TRON)؛ يستغرق التأكيد على السلسلة نحو 36 ثانية",
  payWindowEnded: "انتهت نافذة الدفع، يُرجى عدم الدفع مرة أخرى؛ وإذا كنت قد دفعت بالفعل فيُرجى",
  contactOwnerShort: "التواصل مع الدعم",
  paidStalled: "يستغرق الإيداع وقتًا أطول من المتوقع. ابقَ هنا أو راجع الطلب لاحقًا",
  manualRefresh: "تحديث يدوي",
  paidCrediting: "تمّ استلام الدفعة، جارٍ الإيداع…",
  waitingPayment: "◌ في انتظار الدفع…",
  legacyPaymentRetiredTitle: "تم إيقاف طريقة الدفع هذه",
  legacyPaymentRetiredBody:
    "لم يعد الدفع على السلسلة مقبولًا. لا تحوّل إلى العنوان أو صفحة الدفع القديمة؛ أنشئ طلبًا جديدًا وادفع باليوان الصيني.",
  legacyPaymentRetiredCta: "إنشاء طلب جديد باليوان الصيني",

  // —— BSC 收银面板 components/pay/BscPayPanel.tsx ——
  bscStepConnecting: "جارٍ الاتصال بالمحفظة…",
  bscStepSwitching: "التبديل إلى BNB Smart Chain…",
  bscStepSending: "يُرجى تأكيد التحويل في محفظتك…",
  bscPayWith: "ادفع مباشرة عبر {wallet}",
  bscAutoSwitchNote: "سيتم التبديل تلقائيًا إلى BNB Smart Chain وإرسال مبلغ USDT بالضبط",
  bscTxSubmitted: "تم إرسال التحويل، بانتظار التأكيد على السلسلة (نحو 45 ثانية)",
  bscTxSubmittedHint: "تم إرسال المعاملة {tx}؛ ستُحدَّث هذه الصفحة تلقائيًا بعد الإيداع",
  bscPayFailed: "لم يكتمل الدفع عبر المحفظة؛ يمكنك التحويل يدويًا إلى العنوان أدناه",
  bscQrAria: "رمز QR لاستلام USDT على BSC",
  bscCopiedAddress: "تم نسخ عنوان الاستلام",
  bscCopyAddress: "نسخ العنوان",
  bscNetworkNote: "‏USDT على شبكة {network} فقط — الإرسال على السلسلة الخطأ لا يمكن إيداعه تلقائيًا؛ يستغرق التأكيد على السلسلة نحو 45 ثانية",

  // —— 微信二维码面板 components/pay/QrPanel.tsx ——
  qrWechatAria: "رمز QR للدفع عبر WeChat",
  qrCopiedLink: "تم نسخ رابط الدفع",
  qrCopyLink: "نسخ الرابط",

  // —— 应付金额展示 components/pay/AmountNotice.tsx ——
  amountPayCny: "يُرجى الدفع",
  amountPayUsdt: "المبلغ المستحق",
  amountCopy: "نسخ",
  amountCopiedAmount: "تم نسخ المبلغ المستحق",
  amountDiffersNote:
    "قد يختلف المبلغ المستحق عن السعر المعلن (¥{amount}) بما لا يتجاوز نحو ¥0.09. تحدد الأرقام الأخيرة طلبك؛ ادفع المبلغ أعلاه بدقة. لا يؤثر ذلك في استحقاقك أو فئة الخصم",
  amountExactNote:
    "يُرجى دفع هذا المبلغ بالضبط — قد يختلف المبلغ الفعلي عن السعر المعلن ببضعة سنتات لتحديد طلبك؛ الزيادة أو النقصان لا يمكن إيداعهما تلقائيًا",
  amountManualInputNote:
    "بعد المسح، أدخِل يدويًا المبلغ المطابق تمامًا أعلاه؛ عدم التطابق لا يمكن إيداعه تلقائيًا",
  amountWechatNote:
    "افتح «مسح» في WeChat وامسح للدفع؛ يُدرَج المبلغ تلقائيًا — ما عليك سوى التأكيد",
  amountUsdtExactNote:
    "يُرجى تحويل هذا المبلغ بالضبط؛ تُستخدم الأرقام الأخيرة لتحديد طلبك",

  // —— 资产内容物清单 components/library/AssetContents.tsx ——
  contentsListTitle: "قائمة المحتويات",
  copiedSha256: "تم نسخ sha256",
  copyFailed: "تعذّر النسخ، يُرجى تحديد النص يدويًا",
  copyShaAria: "نسخ sha256 الخاص بـ {path}",
  fileCount: "{n} ملفات",

  // —— 资产库行内清单 components/library/LibraryInlineContents.tsx ——
  loadingContents: "جارٍ تحميل القائمة…",

  // ——— catalog.ts 数据文案 ———
  // 资产分类标签
  categorySkill: "مهارة",
  categoryDataset: "مجموعة بيانات",
  categoryPrompt: "موجّه",
  categoryDoc: "مستند",
  categoryOther: "أخرى",

  // 市场化状态标注
  marketStatusLabel: "السوق · قريبًا",
  marketStatusNote:
    "الإدراج للبيع قدرة لاحقة. حاليًا، تحويل عنصر إلى أصل يُدرجه فقط كبند خاصّ في مكتبتك الشخصية ولا يُتداول خارجيًا.",

  // nail_pack 商品定位
  nailPackPositioning:
    "نظرية الورشة المستقلّة · اشترِها مرّة واحدة، وحمّلها في وكيلك الخاصّ واستخدمها بلا حدود",

  // nail_pack 内容物清单
  nailPackContents1:
    "مجموعة وثائق نظرية الذرّة المعرفية (36 ملفّ md: الأساس البديهي / البديهيات الموحّدة / الخطّ الاستنتاجي الأساس / النظرية المتجذّرة / تقارير العملية / اختبارات الإجهاد)",
  nailPackContents2: "manifest.json (قائمة الملفّات وبيان الترخيص)",

  // 锻成钉标准化内容物
  nailStandardContents1:
    "SKILL.md — عقد المهمّة ومدخل agent-skills (مطلوب)",
  nailStandardContents2:
    "AGENTS.md — سياق التنفيذ وإرشادات سير العمل وفحوص القبول (مطلوب)",
  nailStandardContents3: "README.md — دليل استخدام مقروء للبشر",
  nailStandardContents4:
    "manifest.json — قائمة الملفّات وبيان الترخيص (name / version / forge_id / files[] / spec)",

  // 资产库友好标题
  libraryNailPackTitle: "حزمة وثائق نظرية الذرّة المعرفية",

  // 折扣阶梯展示表
  discountLabelFull: "السعر الكامل",
  discountLabel80: "خصم 20%",
  discountLabel65: "خصم 35%",
};
