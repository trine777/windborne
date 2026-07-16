/** 命名空间:forge（锻造列表 + 锻造详情进度）。用法:t("forge.xxx")。 */
export const en: Record<string, string> = {
  // 工作台（forge/page.tsx）
  workbenchTitle: "Forge workbench",
  freeFirstChip: "First forge free",
  freeFirstChipTitle: "Your first forge is free — failures don't cost anything",
  lowBalanceChip: "Low balance",
  priceFree: "Free",
  priceCredits: "500c",
  budgetExceededNote: " (not charged this time)",
  tooManyActiveLink: "View forges in progress",
  hintTakesMinutes:
    "Deep forging usually takes a few minutes — submit and come back anytime to check progress",
  startWithPrice: "Start forging · {price}",
  historyTitle: "Forge history",
  historyEmpty:
    "The forge is still cold. Your first batch is free — write down your intent",

  // 提交校验（IntentInput zod；在页面用 t(key) 解析）
  intentRequired: "Write down your intent first",
  intentTooLong: "Intent description exceeds the 4,000-character limit",
  invalidRequest: "The request content is invalid",

  // 附件不支持 toast
  uploadNotSupported: "Attachments aren't supported in this version yet",

  // 402 余额不足弹层
  insufficientTitle: "Insufficient balance",
  insufficientAvailable: " (currently available {amount})",
  draftKept:
    "Your draft stays on this page — it'll be restored automatically once you've topped up and returned",
  thinkAgain: "Let me reconsider",
  goTopUp: "Top up",

  // 进度页（forge/[id]/page.tsx）
  pageTitle: "{status} · Forge {short} · windborne",
  forgeNotFound: "Forge not found",
  backToWorkbench: "Back to workbench",
  noSuchForge: "No such forge",
  backToWorkbenchArrow: "← Back to workbench",
  originalIntent: "Original intent",

  // 复制炉次编号
  copyIdTitle: "Click to copy the full forge ID",
  copyIdAria: "Forge {short}, click to copy the full ID",
  copyIdLabel: "Forge {short}",
  copied: "✓ Copied",
  copiedSr: "Full forge ID copied",

  // rejected 终态
  rejectedChip: "Cancelled",
  rejectedWithReason: "This forge was cancelled: {reason}. No charge",
  rejectedNoReason: "This forge was cancelled, no charge",
  ctaTrimIntent: "Back to workbench to trim intent",

  // 放弃确认弹窗
  abandonTrigger: "Abandon this forge",
  abandonTitle: "Abandon this batch?",
  abandonBody:
    "Forging will stop immediately. Abandoning a forge in progress won't be charged.",
  abandonContinue: "Keep forging",
  abandonConfirm: "Abandon",
  abandonNotFound: "Forge not found",

  // 澄清问答面板
  clarifyChip: "Needs clarification",
  clarifyHint:
    "Add a little more detail so the forge fits your intent better (no charge before you answer)",
  clarifyPlaceholder: "Answer the questions above here…",
  clarifyAria: "Clarification answer",
  clarifySkip: "Skip and continue with defaults",
  clarifySubmit: "Submit and continue forging",
  clarifyStale: "The clarification was updated, refreshing",
  clarifyClosed: "This forge is no longer in the clarification stage",

  // 分解选择闸面板
  decompChip: "Confirm forge scope",
  decompHint:
    "This intent splits into {count} independently deliverable skill packages — confirm before billing (no charge before you confirm)",
  decompPricing:
    "Billing follows a tier by independent package count: every {perUnit} packages = 1 forge / {unitCredits} credits; cap {maxPackages} packages / {maxUnits} forges / {maxCredits} credits. Check the packages you want to keep — fewer packages means a lower tier.",
  decompKeepAria: "Keep: {title}",
  decompKeptCount: "Currently keeping {kept} / {count} packages · ",
  decompOverCap: "Over the cap (max {max})",
  decompKeepAtLeastOne: "Keep at least 1 package",
  decompTierSummary: "{units} forges / {credits} credits",
  decompSubsetButton:
    "Downgrade to the selected {kept} packages ({units} forges / {credits} credits)",
  decompContinueBlocked: "Too many packages, trim to ≤{max}",
  decompContinueButton:
    "Continue at the current tier ({units} forges / {credits} credits)",
  decompOverLimitToast: "Keep at most {max} packages, please trim some more",
  decompInsufficientToast:
    "Balance is insufficient to bill at the current tier. The free quota only covers 1 forge ({unitCredits} credits) — you can trim to ≤{perUnit} packages to use the full free quota, or top up first",
  decompStaleToast: "The scope gate was updated, refreshing",

  // 附件摘要
  attachmentsDigest: "Reference attachments for this forge ({count})",
  attachmentFedAsMaterial: "Fed in as material",
  attachmentSourceOnly: "Cited as source only",

  // 进行态状态行
  currentNodePrefix: "Now: {node}",
  estimatedWait: "About {min} minutes remaining",
  leaveHint:
    "Forging is a deep, minutes-long job — you can leave this page, the result will stay here",

  // done 终态
  doneChip: "Forge complete",
  forgedName: "Forged: {name} ",
  downloadStarted: "Download started",
  downloadTimeout: "Preparation timed out, click to retry",
  downloadNotFound: "File missing, please contact the owner",
  downloadUnavailable: "Temporarily unavailable, retrying automatically",
  downloadButton: "Download skill package",
  viewInMySkills: "View in My skills →",
  freeQuotaUsed: "First-forge free quota used",

  // failed 终态
  failedChip: "Forge failed",
  failedReviewLabel: "Review feedback for this failure (for reference)",
  reforge: "Forge again",

  // 附件上传控件（AttachmentUploader）
  attachmentsLabel: "Reference attachments",
  attachmentsLabelHint: "Optional · fed to the forge as extra material",
  attachmentsUploading: "Uploading…",
  attachmentsAdd: "Add attachment",
  attachmentsMaxCount: "Upload at most {max} attachments",
  attachmentsOverSize: "“{name}” exceeds the {max} limit",
  attachmentSourceOnlyInline: " · cited as source only",
  attachmentRemove: "Remove",
  attachmentsHelp:
    "Supports md / txt / csv / json (fed as material) and pdf / images (source only); each ≤5MB, up to 5",

  // 意图输入区（IntentInput）
  intentPlaceholder:
    "Describe the capability you want to forge. Be clear about the input, the output, and the scenario it's used in…",
  intentAria: "Forge intent description",

  // 时间轴（PhaseTimeline）
  timelineLabel: "Forge progress: {nodes}, currently {current}",
  timelineEnded: "ended",

  // 步骤流（StepLog）
  stepLogLabel: "Forge step log",
  stepLogProcess: "Process",
  stepLogTotalTerminal: "Total ",
  stepLogTotalRunning: "Elapsed ",
  stepStateLive: ", in progress",
  stepStateError: ", error",
  stepStateOk: ", done",

  // ——— timeline.ts 数据文案（六节点展示名/活跃文案，TIMELINE_NODES）———
  nodeQueueLabel: "Queue",
  nodeQueueActive: "In queue",
  nodeParseLabel: "Parse",
  nodeParseActive: "Parsing intent",
  nodeForgeLabel: "Forge",
  nodeForgeActive: "Forging",
  nodeAuditLabel: "Review",
  nodeAuditActive: "Quality review",
  nodeDocumentLabel: "Document",
  nodeDocumentActive: "Generating docs",
  nodeSettleLabel: "Settle",
  nodeSettleActive: "Settling",

  // 历史/列表状态 chip（statusChip）
  statusPending: "In queue",
  statusClarifying: "Needs clarification",
  statusForging: "Forging",
  statusDone: "Forged",
  statusFailed: "Failed",
  statusRejected: "Cancelled",

  // step.state 展示（STEP_STATE_TEXT）
  stepStateStarted: "In progress",
  stepStateDone: "Done",
  stepStateErr: "Error",

  // 细粒度流水节点 label + brief（STEP_NODE_DETAIL；不泄露内部实现）
  stepWindLabel: "Parse intent",
  stepWindBrief: "Sort out your requirements and plan the forge",
  stepMaterialsLabel: "Gather materials",
  stepMaterialsBrief: "Retrieve relevant material from the material yard",
  stepClarifyLabel: "Await clarification",
  stepClarifyBrief: "We need a little more from you before continuing",
  stepConfirmLabel: "Confirm the plan",
  stepConfirmBrief: "Finalize the plan and check whether the materials are sufficient",
  stepDecomposeLabel: "Split skill packages",
  stepDecomposeBrief:
    "Split the intent into independently deliverable skill packages and set the billing tier",
  stepReserveLabel: "Reserve quota",
  stepReserveBrief: "Lock the quota this forge needs",
  stepFireLabel: "Forge and shape",
  stepFireBrief: "Forge the skill content from the materials",
  stepLintLabel: "Structure check",
  stepLintBrief: "Check the symbol legend and file integrity",
  stepEarthLabel: "Quality review",
  stepEarthBrief: "Review whether the content is compliant and up to standard",
  stepEngraveLabel: "Engrave and file",
  stepEngraveBrief: "Package the skill bundle and archive it",
  stepWaterLabel: "Write the guide",
  stepWaterBrief: "Generate human-facing usage documentation",
  stepVoidLabel: "Settle and wrap up",
  stepVoidBrief: "A final settling before wrapping up",
  stepEscalateLabel: "Escalate for ruling",
  stepEscalateBrief: "Repeatedly below standard — handing over for human ruling",

  // fail_reason 文案（FAIL_REASON_TEXT + 兜底）
  failTtlRelease: "The forge timed out and was terminated",
  failPipelineError: "The forge run hit an exception",
  failAuditFailed: "Quality review didn't pass — this forge didn't meet the delivery standard",
  failTokenBudgetExceeded: "The forge scale exceeded the budget and was terminated",
  failAcceptTimeout: "Intake timed out, the task couldn't start",
  failEnqueueLost: "Task dispatch failed",
  failEscalateAbort: "The forge needed human ruling and was halted",
  failArtifactUploadFailed: "Saving the artifact failed",
  failInsufficientMaterials:
    "Not enough material — this forge didn't enter the fire. Add relevant material and forge again",
  failPlanRejected:
    "The forge plan wasn't confirmed — this one didn't enter the fire. Adjust the intent and forge again",
  failClarifyTimeout:
    "The clarification question timed out without an answer — this forge was cancelled. No charge",
  failDecomposeTimeout:
    "The forge-scope confirmation timed out without action — this forge was cancelled. No charge",
  failFallback: "The forge couldn't be completed",
};

export const ar: Record<string, string> = {
  // 工作台
  workbenchTitle: "منضدة الصياغة",
  freeFirstChip: "الصياغة الأولى مجانًا",
  freeFirstChipTitle: "صياغتك الأولى مجانية — لا تُكلّفك المحاولات الفاشلة شيئًا",
  lowBalanceChip: "الرصيد منخفض",
  priceFree: "مجانًا",
  priceCredits: "500c",
  budgetExceededNote: " (لم يُخصم هذه المرة)",
  tooManyActiveLink: "عرض عمليات الصياغة الجارية",
  hintTakesMinutes:
    "تستغرق الصياغة العميقة عادةً بضع دقائق — أرسلها وعُد في أي وقت لمتابعة التقدّم",
  startWithPrice: "ابدأ الصياغة · {price}",
  historyTitle: "سجلّ الصياغة",
  historyEmpty: "ما زالت المنضدة باردة. دفعتك الأولى مجانية — اكتب نيّتك",

  // 提交校验
  intentRequired: "اكتب نيّتك أولًا",
  intentTooLong: "وصف النيّة يتجاوز الحدّ الأقصى البالغ 4000 حرف",
  invalidRequest: "محتوى الطلب غير صالح",

  // 附件不支持 toast
  uploadNotSupported: "المرفقات غير مدعومة في هذا الإصدار بعد",

  // 402 余额不足弹层
  insufficientTitle: "الرصيد غير كافٍ",
  insufficientAvailable: " (المتاح حاليًا {amount})",
  draftKept: "تبقى مسوّدتك في هذه الصفحة — وتُستعاد تلقائيًا بعد الشحن والعودة",
  thinkAgain: "سأعيد التفكير",
  goTopUp: "اشحن الرصيد",

  // 进度页
  pageTitle: "{status} · الصياغة {short} · windborne",
  forgeNotFound: "الصياغة غير موجودة",
  backToWorkbench: "العودة إلى المنضدة",
  noSuchForge: "لا توجد عملية صياغة بهذا المعرّف",
  backToWorkbenchArrow: "← العودة إلى المنضدة",
  originalIntent: "النيّة الأصلية",

  // 复制炉次编号
  copyIdTitle: "انقر لنسخ معرّف الصياغة الكامل",
  copyIdAria: "الصياغة {short}، انقر لنسخ المعرّف الكامل",
  copyIdLabel: "الصياغة {short}",
  copied: "✓ تم النسخ",
  copiedSr: "تم نسخ معرّف الصياغة الكامل",

  // rejected 终态
  rejectedChip: "أُلغيت",
  rejectedWithReason: "أُلغيت هذه الصياغة: {reason}. دون خصم",
  rejectedNoReason: "أُلغيت هذه الصياغة، دون خصم",
  ctaTrimIntent: "العودة إلى المنضدة لاختصار النيّة",

  // 放弃确认弹窗
  abandonTrigger: "التخلّي عن هذه الصياغة",
  abandonTitle: "هل تتخلّى عن هذه الدفعة؟",
  abandonBody: "ستتوقّف الصياغة فورًا. لا يُخصم شيء عند التخلّي عن صياغة جارية.",
  abandonContinue: "متابعة الصياغة",
  abandonConfirm: "التخلّي",
  abandonNotFound: "الصياغة غير موجودة",

  // 澄清问答面板
  clarifyChip: "بحاجة إلى توضيح",
  clarifyHint:
    "أضِف القليل من التفاصيل لتكون الصياغة أقرب إلى نيّتك (لا خصم قبل أن تجيب)",
  clarifyPlaceholder: "أجب عن الأسئلة أعلاه هنا…",
  clarifyAria: "إجابة التوضيح",
  clarifySkip: "تخطٍّ ومتابعة بالإعدادات الافتراضية",
  clarifySubmit: "أرسل وتابع الصياغة",
  clarifyStale: "تم تحديث التوضيح، جارٍ التحديث",
  clarifyClosed: "لم تعد هذه الصياغة في مرحلة التوضيح",

  // 分解选择闸面板
  decompChip: "تأكيد نطاق الصياغة",
  decompHint:
    "تنقسم هذه النيّة إلى {count} حزم مهارات قابلة للتسليم باستقلالية — أكِّد قبل المحاسبة (لا خصم قبل التأكيد)",
  decompPricing:
    "تتبع المحاسبة شريحةً حسب عدد الحزم المستقلة: كل {perUnit} حزم = صياغة واحدة / {unitCredits} رصيدًا؛ الحدّ الأقصى {maxPackages} حزمة / {maxUnits} صياغات / {maxCredits} رصيدًا. اختر الحزم التي تريد الاحتفاظ بها — كلما قلّت الحزم انخفضت الشريحة.",
  decompKeepAria: "الاحتفاظ: {title}",
  decompKeptCount: "محتفظٌ حاليًا بـ {kept} / {count} حزم · ",
  decompOverCap: "تجاوز الحدّ الأقصى (بحدّ أقصى {max})",
  decompKeepAtLeastOne: "احتفظ بحزمة واحدة على الأقل",
  decompTierSummary: "{units} صياغات / {credits} رصيدًا",
  decompSubsetButton:
    "خفّض إلى الحزم المختارة {kept} ({units} صياغات / {credits} رصيدًا)",
  decompContinueBlocked: "حزم كثيرة جدًا، اختصرها إلى ≤{max}",
  decompContinueButton:
    "متابعة بالشريحة الحالية ({units} صياغات / {credits} رصيدًا)",
  decompOverLimitToast: "احتفظ بـ {max} حزم كحدّ أقصى، يُرجى اختصار المزيد",
  decompInsufficientToast:
    "الرصيد غير كافٍ للمحاسبة بالشريحة الحالية. تغطّي الحصة المجانية صياغة واحدة فقط ({unitCredits} رصيدًا) — يمكنك الاختصار إلى ≤{perUnit} حزم لاستهلاك الحصة المجانية كاملةً، أو الشحن أولًا",
  decompStaleToast: "تم تحديث بوابة النطاق، جارٍ التحديث",

  // 附件摘要
  attachmentsDigest: "المرفقات المرجعية لهذه الصياغة ({count})",
  attachmentFedAsMaterial: "أُدخِلت كمادة خام",
  attachmentSourceOnly: "مُشار إليها كمصدر فقط",

  // 进行态状态行
  currentNodePrefix: "الآن: {node}",
  estimatedWait: "يتبقّى نحو {min} دقائق",
  leaveHint:
    "الصياغة عمل عميق يستغرق دقائق — يمكنك مغادرة هذه الصفحة، وستبقى النتيجة هنا",

  // done 终态
  doneChip: "اكتملت الصياغة",
  forgedName: "تمّت صياغة: {name} ",
  downloadStarted: "بدأ التنزيل",
  downloadTimeout: "انتهت مهلة التحضير، انقر لإعادة المحاولة",
  downloadNotFound: "الملف مفقود، يُرجى التواصل مع المالك",
  downloadUnavailable: "غير متاح مؤقتًا، تُعاد المحاولة تلقائيًا",
  downloadButton: "تنزيل حزمة المهارة",
  viewInMySkills: "العرض في مهاراتي ←",
  freeQuotaUsed: "تم استخدام الحصة المجانية للصياغة الأولى",

  // failed 终态
  failedChip: "فشلت الصياغة",
  failedReviewLabel: "ملاحظات المراجعة لهذا الإخفاق (للاطّلاع)",
  reforge: "أعِد الصياغة",

  // 附件上传控件
  attachmentsLabel: "المرفقات المرجعية",
  attachmentsLabelHint: "اختياري · تُغذّى للصياغة كمادة إضافية",
  attachmentsUploading: "جارٍ الرفع…",
  attachmentsAdd: "إضافة مرفق",
  attachmentsMaxCount: "ارفع {max} مرفقات كحدّ أقصى",
  attachmentsOverSize: "«{name}» يتجاوز الحدّ {max}",
  attachmentSourceOnlyInline: " · مُشار إليه كمصدر فقط",
  attachmentRemove: "إزالة",
  attachmentsHelp:
    "يدعم md / txt / csv / json (تُغذّى كمادة) و pdf / الصور (مصدر فقط)؛ كلٌّ ≤5 ميغابايت، حتى 5",

  // 意图输入区
  intentPlaceholder:
    "صِف القدرة التي تريد صياغتها. وضّح المُدخل والمُخرج والسياق الذي ستُستخدم فيه…",
  intentAria: "وصف نيّة الصياغة",

  // 时间轴
  timelineLabel: "تقدّم الصياغة: {nodes}، حاليًا {current}",
  timelineEnded: "انتهت",

  // 步骤流
  stepLogLabel: "سجلّ خطوات الصياغة",
  stepLogProcess: "العملية",
  stepLogTotalTerminal: "الإجمالي ",
  stepLogTotalRunning: "المنقضي ",
  stepStateLive: "، قيد التنفيذ",
  stepStateError: "، خطأ",
  stepStateOk: "، اكتملت",

  // ——— timeline.ts 数据文案（六节点） ———
  nodeQueueLabel: "الانتظار",
  nodeQueueActive: "في الطابور",
  nodeParseLabel: "التحليل",
  nodeParseActive: "تحليل النيّة",
  nodeForgeLabel: "الصياغة",
  nodeForgeActive: "جارٍ الصياغة",
  nodeAuditLabel: "المراجعة",
  nodeAuditActive: "مراجعة الجودة",
  nodeDocumentLabel: "التوثيق",
  nodeDocumentActive: "إنشاء الوثائق",
  nodeSettleLabel: "الترسيخ",
  nodeSettleActive: "الترسيخ",

  // 历史/列表状态 chip
  statusPending: "في الطابور",
  statusClarifying: "بحاجة إلى توضيح",
  statusForging: "جارٍ الصياغة",
  statusDone: "تمّت الصياغة",
  statusFailed: "فشلت",
  statusRejected: "أُلغيت",

  // step.state 展示
  stepStateStarted: "قيد التنفيذ",
  stepStateDone: "اكتملت",
  stepStateErr: "خطأ",

  // 细粒度流水节点 label + brief
  stepWindLabel: "تحليل النيّة",
  stepWindBrief: "ترتيب متطلّباتك والتخطيط للصياغة",
  stepMaterialsLabel: "جمع المواد",
  stepMaterialsBrief: "استرجاع المواد ذات الصلة من ساحة المواد",
  stepClarifyLabel: "بانتظار التوضيح",
  stepClarifyBrief: "نحتاج منك المزيد قليلًا قبل المتابعة",
  stepConfirmLabel: "تأكيد الخطّة",
  stepConfirmBrief: "إقرار الخطّة والتحقّق من كفاية المواد",
  stepDecomposeLabel: "تقسيم حزم المهارات",
  stepDecomposeBrief:
    "تقسيم النيّة إلى حزم مهارات قابلة للتسليم باستقلالية وتحديد شريحة المحاسبة",
  stepReserveLabel: "حجز الحصة",
  stepReserveBrief: "قفل الحصة التي تتطلّبها هذه الصياغة",
  stepFireLabel: "الصياغة والتشكيل",
  stepFireBrief: "صياغة محتوى المهارة من المواد",
  stepLintLabel: "فحص البنية",
  stepLintBrief: "فحص مفتاح الرموز وسلامة الملفّات",
  stepEarthLabel: "مراجعة الجودة",
  stepEarthBrief: "مراجعة مدى توافق المحتوى ومطابقته للمعايير",
  stepEngraveLabel: "النقش والأرشفة",
  stepEngraveBrief: "تغليف حزمة المهارة وأرشفتها",
  stepWaterLabel: "كتابة الدليل",
  stepWaterBrief: "إنشاء وثائق الاستخدام الموجّهة للبشر",
  stepVoidLabel: "الترسيخ والإنهاء",
  stepVoidBrief: "ترسيخ أخير قبل الإنهاء",
  stepEscalateLabel: "الإحالة للبتّ",
  stepEscalateBrief: "لم تبلغ المعيار مرارًا — تُحال للبتّ البشري",

  // fail_reason 文案
  failTtlRelease: "انتهت مهلة الصياغة وأُنهيت",
  failPipelineError: "واجه تنفيذ الصياغة استثناءً",
  failAuditFailed: "لم تجتز مراجعة الجودة — لم تبلغ هذه الصياغة معيار التسليم",
  failTokenBudgetExceeded: "تجاوز حجم الصياغة الميزانية فأُنهيت",
  failAcceptTimeout: "انتهت مهلة الاستلام، تعذّر بدء المهمّة",
  failEnqueueLost: "فشل إرسال المهمّة",
  failEscalateAbort: "احتاجت الصياغة إلى بتّ بشري فتوقّفت",
  failArtifactUploadFailed: "فشل حفظ المُخرَج",
  failInsufficientMaterials:
    "المواد غير كافية — لم تدخل هذه الصياغة النار. أضِف موادّ ذات صلة ثم أعِد الصياغة",
  failPlanRejected:
    "لم تُؤكَّد خطّة الصياغة — لم تدخل هذه المرة النار. عدّل النيّة ثم أعِد الصياغة",
  failClarifyTimeout: "انتهت مهلة سؤال التوضيح دون إجابة — أُلغيت هذه الصياغة دون خصم",
  failDecomposeTimeout: "انتهت مهلة تأكيد نطاق الصياغة دون إجراء — أُلغيت هذه الصياغة دون خصم",
  failFallback: "تعذّر إكمال الصياغة",
};
