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

export const zh: Record<string, string> = {
  ...en,
  workbenchTitle: "锻造台",
  freeFirstChip: "首锻免费",
  freeFirstChipTitle: "你的第一炉免费——失败不扣费",
  lowBalanceChip: "余额不足",
  priceFree: "免费",
  priceCredits: "500c",
  budgetExceededNote: "（本次未扣费）",
  tooManyActiveLink: "查看进行中的锻造",
  hintTakesMinutes: "一次锻造通常需要几分钟",
  startWithPrice: "开始锻造 · {price}",
  historyTitle: "锻造记录",
  historyEmpty: "还没有锻造记录",
  intentRequired: "请填写锻造意图",
  intentTooLong: "锻造意图过长，请精简后重试",
  invalidRequest: "请求内容无效，请检查后重试",
  uploadNotSupported: "当前不支持上传此类文件",
  insufficientTitle: "余额不足",
  insufficientAvailable: "当前可用余额：{amount}",
  draftKept: "你的草稿已保留",
  thinkAgain: "再想想",
  goTopUp: "去充值",
  pageTitle: "{status} · 炉次 {short} · windborne",
  forgeNotFound: "锻造不存在",
  backToWorkbench: "返回锻造台",
  noSuchForge: "没有找到这个炉次",
  backToWorkbenchArrow: "← 返回锻造台",
  originalIntent: "原始意图",
  copyIdTitle: "点击复制完整炉次编号",
  copyIdAria: "炉次 {short}，点击复制完整编号",
  copyIdLabel: "炉次 {short}",
  copied: "已复制",
  copiedSr: "已复制完整炉次编号",
  rejectedChip: "未入炉",
  rejectedWithReason: "本次锻造未开始：{reason}",
  rejectedNoReason: "本次锻造未进入炉火",
  ctaTrimIntent: "精简意图后重试",
  abandonTrigger: "放弃本炉",
  abandonTitle: "确认放弃本炉？",
  abandonBody: "放弃后本炉将停止，预留额度会自动退回。",
  abandonContinue: "继续锻造",
  abandonConfirm: "确认放弃",
  abandonNotFound: "炉次已结束或不存在",
  clarifyChip: "需要澄清",
  clarifyHint: "回答下面的问题，帮助炉火准确理解你的意图。",
  clarifyPlaceholder: "补充你的答案…",
  clarifyAria: "澄清答复",
  clarifySkip: "跳过",
  clarifySubmit: "提交答复",
  clarifyStale: "该澄清问题已失效，请刷新页面",
  clarifyClosed: "澄清阶段已结束",
  decompChip: "确认锻造范围",
  decompHint: "该意图可拆为 {count} 个独立交付的技能包——计费前请先确认（确认前不扣费）。",
  decompPricing: "按独立包数量阶梯计费：每 {perUnit} 个包 = 1 炉 / {unitCredits} credits；上限 {maxPackages} 个包 / {maxUnits} 炉 / {maxCredits} credits。减少保留数量会降低计费档位。",
  decompKeepAria: "选择子技能 {title}",
  decompKeptCount: "当前保留 {kept}/{count} 个包 · ",
  decompOverCap: "一次最多选择 {max} 个",
  decompKeepAtLeastOne: "至少保留一个子技能",
  decompTierSummary: "{units} 炉 / {credits} credits",
  decompSubsetButton: "降级为所选 {kept} 个包（{units} 炉 / {credits} credits）",
  decompContinueBlocked: "包数量过多，请精简至 ≤{max}",
  decompContinueButton: "按当前档位继续（{units} 炉 / {credits} credits）",
  decompOverLimitToast: "最多保留 {max} 个包，请继续精简",
  decompInsufficientToast: "余额不足以按当前档位计费。免费额度仅覆盖 1 炉（{unitCredits} credits）；可精简至 ≤{perUnit} 个包，或先充值",
  decompStaleToast: "该范围确认已失效，请刷新页面",
  attachmentsDigest: "本炉参考附件（{count}）",
  attachmentFedAsMaterial: "作为锻造材料",
  attachmentSourceOnly: "仅作来源参考",
  currentNodePrefix: "当前：{node}",
  estimatedWait: "预计还需约 {min} 分钟",
  leaveHint: "可以离开此页，稍后从锻造记录返回",
  doneChip: "锻造完成",
  forgedName: "已生成：{name}",
  downloadStarted: "已开始下载",
  downloadTimeout: "准备超时，点击重试",
  downloadNotFound: "文件不存在，请联系站主",
  downloadUnavailable: "下载暂不可用",
  downloadButton: "下载钉装包",
  viewInMySkills: "在“我的技能”中查看",
  freeQuotaUsed: "已使用首锻免费额度",
  failedChip: "锻造失败",
  failedReviewLabel: "失败说明",
  reforge: "重新锻造",
  attachmentsLabel: "附件材料",
  attachmentsLabelHint: "可选",
  attachmentsUploading: "正在上传…",
  attachmentsAdd: "添加附件",
  attachmentsMaxCount: "最多上传 {max} 个附件",
  attachmentsOverSize: "“{name}”超过 {max} 限制",
  attachmentSourceOnlyInline: "仅作来源参考，不直接写入产物",
  attachmentRemove: "移除附件",
  attachmentsHelp: "支持文本、文档和常见代码文件",
  intentPlaceholder: "描述你想锻造的技能、使用场景和期望结果…",
  intentAria: "锻造意图描述",
  timelineLabel: "锻造进度：{nodes}，当前 {current}",
  timelineEnded: "锻造流程已结束",
  stepLogLabel: "步骤日志",
  stepLogProcess: "处理过程",
  stepLogTotalTerminal: "共计 ",
  stepLogTotalRunning: "已用时 ",
  stepStateLive: "进行中",
  stepStateError: "失败",
  stepStateOk: "完成",
  nodeQueueLabel: "排队",
  nodeQueueActive: "等待炉火",
  nodeParseLabel: "解析",
  nodeParseActive: "理解意图",
  nodeForgeLabel: "锻造",
  nodeForgeActive: "生成技能",
  nodeAuditLabel: "审校",
  nodeAuditActive: "检查质量",
  nodeDocumentLabel: "成文",
  nodeDocumentActive: "整理产物",
  nodeSettleLabel: "结算",
  nodeSettleActive: "完成结算",
  statusPending: "等待中",
  statusClarifying: "待澄清",
  statusForging: "锻造中",
  statusDone: "已完成",
  statusFailed: "失败",
  statusRejected: "未入炉",
  stepStateStarted: "开始",
  stepStateDone: "完成",
  stepStateErr: "异常",
  stepWindLabel: "风 · 捕捉意图",
  stepWindBrief: "解析目标、对象与边界",
  stepMaterialsLabel: "矿 · 汇集材料",
  stepMaterialsBrief: "检索并整理相关材料",
  stepClarifyLabel: "问 · 澄清意图",
  stepClarifyBrief: "补齐影响交付的关键信息",
  stepConfirmLabel: "界 · 确认范围",
  stepConfirmBrief: "确认本炉要交付的技能范围",
  stepDecomposeLabel: "分 · 拆解任务",
  stepDecomposeBrief: "将复杂意图拆成可执行单元",
  stepReserveLabel: "筹 · 预留额度",
  stepReserveBrief: "为本次锻造预留所需额度",
  stepFireLabel: "火 · 深度锻造",
  stepFireBrief: "生成技能主体与配套资源",
  stepLintLabel: "尺 · 规范检查",
  stepLintBrief: "检查结构、格式和完整性",
  stepEarthLabel: "土 · 质量审校",
  stepEarthBrief: "验证产物是否满足交付标准",
  stepEngraveLabel: "刻 · 生成文档",
  stepEngraveBrief: "整理并封装最终产物",
  stepWaterLabel: "水 · 保存产物",
  stepWaterBrief: "上传文件并建立下载权益",
  stepVoidLabel: "空 · 完成结算",
  stepVoidBrief: "扣除或退回预留额度",
  stepEscalateLabel: "裁 · 人工裁决",
  stepEscalateBrief: "等待人工处理异常情况",
  failTtlRelease: "锻造超时，已自动结束",
  failPipelineError: "锻造流程发生异常",
  failAuditFailed: "质量审校未通过——本次锻造未达到交付标准",
  failTokenBudgetExceeded: "锻造规模超出预算，流程已终止",
  failAcceptTimeout: "接单超时，任务未能开始",
  failEnqueueLost: "任务分发失败",
  failEscalateAbort: "锻造需要人工裁决，已暂停",
  failArtifactUploadFailed: "产物保存失败",
  failInsufficientMaterials: "材料不足——本炉未进入炉火。请补充相关材料后重试",
  failPlanRejected: "锻造方案未确认——本炉未进入炉火。请调整意图后重试",
  failClarifyTimeout: "澄清问题超时未答——本炉已取消，不扣费",
  failDecomposeTimeout: "锻造范围超时未确认——本炉已取消，不扣费",
  failFallback: "本次锻造未能完成",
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
