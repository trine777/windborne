/** 命名空间:catalog（资产库 library + 购买 buy + 支付 pay）。用法:t("catalog.xxx")。 */
export const en: Record<string, string> = {
  // —— 资产库列表 library/page.tsx ——
  libraryTitle: "Asset library",
  emptyHint: "Your library is empty — items appear here after you forge or buy",
  goForge: "Go forge",
  viewPack: "Browse the pack",
  backToLibrary: "← Back to library",
  grantedAt: "Added on {date}",
  viewDetail: "View details →",
  buyEntry: "Buy here →",
  delete: "Delete",
  removeFromLibrary: "Remove from library",
  removePaidWarning:
    "This is an asset you purchased; removing it keeps your entitlement, and the site owner can restore it later.",
  toastDeleted: "Deleted",

  // —— 下载按钮 7 态（library 列表 + 详情共用） ——
  download: "Download",
  downloadStarted: "Download started",
  downloadPreparing: "Preparing…",
  downloadDenied: "This account has no download entitlement for this file",
  downloadGone: "Delisted — download stopped",
  downloadUnavailable: "Temporarily unavailable, retrying in {sec}s",
  downloadTimeout: "Preparation timed out, tap to retry",
  downloadStoppedGone:
    "Download stopped — this file is no longer available; your entitlement remains, please contact the owner to restore it",

  // —— 资产详情 library/[ref]/page.tsx ——
  positioning: "Positioning",
  assetRef: "Asset ID",
  category: "Category",
  addedAt: "Added on",

  // —— 商品页 buy/[productId]/page.tsx ——
  back: "← Back",
  packTitle: "Bundled nail-pack file",
  packPending: "Bundle · details soon",
  buyTerms: "One-time purchase · re-downloadable forever · non-refundable (refunds handled manually by email)",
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
  contactOwner: "contact the owner",
  expiredPaidNoteTail: " for a manual check",
  done: "Done",
  doneNailPack: "Added — your files are ready in the library",
  doneCredits: "Credited — credits added to your wallet",
  ctaGoLibrary: "Go to library to download",
  ctaViewWallet: "View wallet balance",
  orderNo: "Order {orderNo}",
  remaining: "Left ",
  goPayBtcpay: "Pay now (BTCPay checkout)",
  btcpayNote: "The checkout opens in a new window; please transfer the exact amount shown (TRON network); on-chain confirmation takes about 36 seconds",
  payWindowEnded: "The payment window has ended, please do not pay again; if you already paid, please",
  contactOwnerShort: "contact the owner",
  paidStalled: "Crediting is delayed; you can stay on this page or check the order page later",
  manualRefresh: "Manual refresh",
  paidCrediting: "Payment received, crediting…",
  waitingPayment: "◌ Waiting for payment…",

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
    "The actual amount may differ from the list price (¥{amount}) by a few cents (max about ±0.09 under concurrency), which is a normal order-matching trailing difference — please pay the amount above exactly as shown; your entitlement is granted at the list price (discount tiers are based on the business amount; the trailing difference does not affect it)",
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
    "SKILL.md — the task contract (this nail's capability spec / agent-skills entry, required)",
  nailStandardContents2:
    "AGENTS.md — the executing agent's ops context (environment probing / situational routing / acceptance self-check, required)",
  nailStandardContents3: "README.md — human-readable usage guide",
  nailStandardContents4:
    "manifest.json — file manifest and licensing notes (name / version / forge_id / files[] / spec)",

  // 资产库友好标题（libraryItemView，购买成套包）
  libraryNailPackTitle: "Bundled nail-pack file",

  // 折扣阶梯展示表（RECHARGE_DISCOUNT_LADDER；range 为数值标签不动，label 为折扣说明）
  discountLabelFull: "List price",
  discountLabel80: "20% off",
  discountLabel65: "35% off",
};

export const ar: Record<string, string> = {
  // —— 资产库列表 library/page.tsx ——
  libraryTitle: "مكتبة الأصول",
  emptyHint: "مكتبتك فارغة — ستظهر العناصر هنا بعد الصياغة أو الشراء",
  goForge: "ابدأ الصياغة",
  viewPack: "تصفّح الحزمة",
  backToLibrary: "← العودة إلى المكتبة",
  grantedAt: "أُضيف في {date}",
  viewDetail: "عرض التفاصيل ←",
  buyEntry: "الشراء من هنا ←",
  delete: "حذف",
  removeFromLibrary: "إزالة من المكتبة",
  removePaidWarning:
    "هذا أصل قمت بشرائه، وإزالته تُبقي على استحقاقك، ويمكن لمالك الموقع إعادته لاحقًا.",
  toastDeleted: "تم الحذف",

  // —— 下载按钮 7 态（library 列表 + 详情共用） ——
  download: "تنزيل",
  downloadStarted: "بدأ التنزيل",
  downloadPreparing: "جارٍ التحضير…",
  downloadDenied: "لا يملك هذا الحساب استحقاق تنزيل لهذا الملف",
  downloadGone: "تمت إزالته — توقّف التنزيل",
  downloadUnavailable: "غير متاح مؤقتًا، ستُعاد المحاولة بعد {sec} ثانية",
  downloadTimeout: "انتهت مهلة التحضير، اضغط لإعادة المحاولة",
  downloadStoppedGone:
    "توقّف التنزيل — لم يعد هذا الملف متاحًا؛ استحقاقك لا يزال قائمًا، يُرجى التواصل مع المالك لاستعادته",

  // —— 资产详情 library/[ref]/page.tsx ——
  positioning: "بيان التموضع",
  assetRef: "معرّف الأصل",
  category: "التصنيف",
  addedAt: "وقت الإضافة",

  // —— 商品页 buy/[productId]/page.tsx ——
  back: "← رجوع",
  packTitle: "حزمة ملفات المسامير المجمّعة",
  packPending: "حزمة · التفاصيل قريبًا",
  buyTerms: "شراء لمرة واحدة · قابل لإعادة التنزيل دائمًا · غير قابل للاسترداد (يُعالَج الاسترداد يدويًا عبر البريد)",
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
  contactOwner: "التواصل مع المالك",
  expiredPaidNoteTail: " للتحقق اليدوي",
  done: "اكتمل",
  doneNailPack: "تمت الإضافة — ملفاتك جاهزة في المكتبة",
  doneCredits: "تمّ الإيداع — أُضيفت الأرصدة إلى محفظتك",
  ctaGoLibrary: "اذهب إلى المكتبة للتنزيل",
  ctaViewWallet: "عرض رصيد المحفظة",
  orderNo: "الطلب {orderNo}",
  remaining: "المتبقّي ",
  goPayBtcpay: "ادفع الآن (صفحة دفع BTCPay)",
  btcpayNote: "ستُفتح صفحة الدفع في نافذة جديدة؛ يُرجى تحويل المبلغ المعروض بدقّة (شبكة TRON)؛ يستغرق التأكيد على السلسلة نحو 36 ثانية",
  payWindowEnded: "انتهت نافذة الدفع، يُرجى عدم الدفع مرة أخرى؛ وإذا كنت قد دفعت بالفعل فيُرجى",
  contactOwnerShort: "التواصل مع المالك",
  paidStalled: "تأخّر الإيداع؛ يمكنك البقاء في هذه الصفحة أو التحقّق من صفحة الطلب لاحقًا",
  manualRefresh: "تحديث يدوي",
  paidCrediting: "تمّ استلام الدفعة، جارٍ الإيداع…",
  waitingPayment: "◌ في انتظار الدفع…",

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
    "قد يختلف المبلغ الفعلي عن السعر المعلن (¥{amount}) ببضعة سنتات (بحد أقصى نحو ±0.09 عند التزامن)، وهو فرق تذييل طبيعي لمطابقة الطلب — يُرجى دفع المبلغ أعلاه تمامًا كما هو معروض؛ يُمنح استحقاقك بالسعر المعلن (تُحتسب فئات الخصم على المبلغ التجاري، ولا يؤثّر فرق التذييل عليها)",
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
    "SKILL.md — عقد المهمّة (مواصفات قدرة هذه المسمار / مدخل agent-skills، إلزامي)",
  nailStandardContents2:
    "AGENTS.md — سياق تشغيل الوكيل المنفِّذ (استكشاف البيئة / التوجيه السياقي / الفحص الذاتي للقبول، إلزامي)",
  nailStandardContents3: "README.md — دليل استخدام مقروء للبشر",
  nailStandardContents4:
    "manifest.json — قائمة الملفّات وبيان الترخيص (name / version / forge_id / files[] / spec)",

  // 资产库友好标题
  libraryNailPackTitle: "حزمة ملفّات المسامير المجمّعة",

  // 折扣阶梯展示表
  discountLabelFull: "السعر الكامل",
  discountLabel80: "خصم 20%",
  discountLabel65: "خصم 35%",
};
