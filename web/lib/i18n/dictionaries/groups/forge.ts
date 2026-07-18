/** 命名空间:forge（锻造列表 + 锻造详情进度）。用法:t("forge.xxx")。 */
export const en: Record<string, string> = {
  // 工作台（forge/page.tsx）
  workbenchTitle: "Forge workbench",
  freeFirstChip: "First forge free",
  freeFirstChipTitle: "Your first forge is free, and failed attempts aren't charged",
  lowBalanceChip: "Low balance",
  priceFree: "Free",
  priceCredits: "¥5",
  budgetExceededNote: " (not charged this time)",
  tooManyActiveLink: "View forges in progress",
  hintTakesMinutes:
    "Deep forging usually takes a few minutes — submit and come back anytime to check progress",
  startWithPrice: "Start forging · {price}",
  historyTitle: "Forge history",
  historyEmpty:
    "No forges yet. Describe what you want to build; your first forge is free",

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
    "Your draft is saved. Top up, then return here to continue",
  thinkAgain: "Keep editing",
  goTopUp: "Top up",

  // 进度页（forge/[id]/page.tsx）
  pageTitle: "{status} · Forge {short} · windborne",
  forgeNotFound: "Forge not found",
  backToWorkbench: "Back to workbench",
  noSuchForge: "No such forge",
  backToWorkbenchArrow: "← Back to workbench",
  originalIntent: "Forge request",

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
  abandonTitle: "Abandon this forge?",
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
  clarifySubmit: "Submit and continue",
  clarifyStale: "The questions changed. Refreshing…",
  clarifyClosed: "This forge is no longer in the clarification stage",

  // 分解选择闸面板
  decompChip: "Confirm forge scope",
  decompHint:
    "This intent splits into {count} independently deliverable skill packages — confirm before billing (no charge before you confirm)",
  decompPricing:
    "Billing follows a tier by independent package count: every {perUnit} packages = 1 forge / {unitPrice}; cap {maxPackages} packages / {maxUnits} forges / {maxPrice}. Check the packages you want to keep — fewer packages means a lower tier.",
  decompKeepAria: "Keep: {title}",
  decompKeptCount: "Currently keeping {kept} / {count} packages · ",
  decompOverCap: "Over the cap (max {max})",
  decompKeepAtLeastOne: "Keep at least 1 package",
  decompTierSummary: "{units} forges / {price}",
  decompSubsetButton:
    "Downgrade to the selected {kept} packages ({units} forges / {price})",
  decompContinueBlocked: "Too many packages, trim to ≤{max}",
  decompContinueButton:
    "Continue at the current tier ({units} forges / {price})",
  decompOverLimitToast: "Keep at most {max} packages, please trim some more",
  decompInsufficientToast:
    "Balance is insufficient to bill at the current tier. The free quota only covers 1 forge ({unitPrice}) — you can trim to ≤{perUnit} packages to use the full free quota, or top up first",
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
  downloadNotFound: "File missing. Please contact support",
  downloadUnavailable: "Temporarily unavailable, retrying automatically",
  downloadButton: "Download skill package",
  viewInMySkills: "View in My skills →",
  freeQuotaUsed: "First-forge free quota used",

  // failed 终态
  failedChip: "Forge failed",
  failedReviewLabel: "Why it failed",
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
  stepClarifyLabel: "Check intent completeness",
  stepClarifyBrief: "Continue automatically when no key details are missing",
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
  freeFirstChipTitle: "首次锻造免费，失败不扣费",
  lowBalanceChip: "余额不足",
  priceFree: "免费",
  priceCredits: "¥5",
  budgetExceededNote: "（本次未扣费）",
  tooManyActiveLink: "查看进行中的锻造",
  hintTakesMinutes: "一次锻造通常需要几分钟",
  startWithPrice: "开始锻造 · {price}",
  historyTitle: "锻造记录",
  historyEmpty: "还没有锻造记录。描述你想实现的能力，首次锻造免费",
  intentRequired: "请填写锻造意图",
  intentTooLong: "需求描述超过 4,000 字，请精简后重试",
  invalidRequest: "部分内容不符合要求，请检查后重试",
  uploadNotSupported: "暂不支持此类附件，请改用支持的文件格式",
  insufficientTitle: "余额不足",
  insufficientAvailable: "（当前可用 {amount}）",
  draftKept: "草稿已保存。充值后返回此页即可继续",
  thinkAgain: "继续编辑",
  goTopUp: "去充值",
  pageTitle: "{status} · 锻造 {short} · windborne",
  forgeNotFound: "未找到该锻造记录",
  backToWorkbench: "返回锻造台",
  noSuchForge: "该锻造记录不存在或已被移除",
  backToWorkbenchArrow: "← 返回锻造台",
  originalIntent: "锻造需求",
  copyIdTitle: "点击复制完整锻造编号",
  copyIdAria: "锻造 {short}，点击复制完整编号",
  copyIdLabel: "锻造 {short}",
  copied: "已复制",
  copiedSr: "已复制完整锻造编号",
  rejectedChip: "已取消",
  rejectedWithReason: "本次锻造已取消：{reason}。未扣费",
  rejectedNoReason: "本次锻造已取消，未扣费",
  ctaTrimIntent: "精简意图后重试",
  abandonTrigger: "放弃本次锻造",
  abandonTitle: "确认放弃本次锻造？",
  abandonBody: "锻造会立即停止，预留额度将自动退回。",
  abandonContinue: "继续锻造",
  abandonConfirm: "确认放弃",
  abandonNotFound: "该锻造已结束或不存在",
  clarifyChip: "需要澄清",
  clarifyHint: "补充以下信息，帮助系统更准确地理解你的需求。回答前不会扣费",
  clarifyPlaceholder: "补充你的答案…",
  clarifyAria: "澄清答复",
  clarifySkip: "按默认方案继续",
  clarifySubmit: "提交并继续",
  clarifyStale: "问题已更新，正在刷新…",
  clarifyClosed: "澄清阶段已结束",
  decompChip: "确认锻造范围",
  decompHint: "该需求可拆为 {count} 个独立技能包。请在计费前确认要保留的内容，确认前不会扣费。",
  decompPricing: "按技能包数量阶梯计费：每 {perUnit} 个包计 1 次锻造（{unitPrice}）；单次最多 {maxPackages} 个包，共 {maxUnits} 次锻造、{maxPrice}。减少保留数量可降低计费档位。",
  decompKeepAria: "选择子技能 {title}",
  decompKeptCount: "当前保留 {kept}/{count} 个包 · ",
  decompOverCap: "一次最多选择 {max} 个",
  decompKeepAtLeastOne: "至少保留一个子技能",
  decompTierSummary: "{units} 次锻造 / {price}",
  decompSubsetButton: "仅保留所选 {kept} 个包（{units} 次锻造 / {price}）",
  decompContinueBlocked: "包数量过多，请精简至 ≤{max}",
  decompContinueButton: "按当前档位继续（{units} 次锻造 / {price}）",
  decompOverLimitToast: "最多保留 {max} 个包，请继续精简",
  decompInsufficientToast: "余额不足以支付当前档位。免费额度仅覆盖 1 次锻造（{unitPrice}）；请精简至不超过 {perUnit} 个包，或先充值",
  decompStaleToast: "锻造范围已更新，正在刷新…",
  attachmentsDigest: "本次锻造的参考附件（{count}）",
  attachmentFedAsMaterial: "作为锻造材料",
  attachmentSourceOnly: "仅作来源参考",
  currentNodePrefix: "当前：{node}",
  estimatedWait: "预计还需约 {min} 分钟",
  leaveHint: "可以离开此页，稍后从锻造记录返回",
  doneChip: "锻造完成",
  forgedName: "已生成：{name}",
  downloadStarted: "已开始下载",
  downloadTimeout: "准备超时，点击重试",
  downloadNotFound: "文件缺失，请联系支持",
  downloadUnavailable: "下载暂不可用，系统将自动重试",
  downloadButton: "下载技能包",
  viewInMySkills: "前往“我的技能”查看 →",
  freeQuotaUsed: "已使用首锻免费额度",
  failedChip: "锻造失败",
  failedReviewLabel: "失败原因",
  reforge: "重新锻造",
  attachmentsLabel: "参考附件",
  attachmentsLabelHint: "可选 · 用于补充背景和约束",
  attachmentsUploading: "正在上传…",
  attachmentsAdd: "添加附件",
  attachmentsMaxCount: "最多上传 {max} 个附件",
  attachmentsOverSize: "“{name}”超过 {max} 限制",
  attachmentSourceOnlyInline: " · 仅作来源参考，不直接写入产物",
  attachmentRemove: "移除附件",
  attachmentsHelp: "支持 md、txt、csv、json、pdf 和图片；单个不超过 5MB，最多 5 个",
  intentPlaceholder: "描述你想实现的能力，并说明输入、输出和使用场景…",
  intentAria: "锻造意图描述",
  timelineLabel: "锻造进度：{nodes}，当前 {current}",
  timelineEnded: "流程已结束",
  stepLogLabel: "步骤日志",
  stepLogProcess: "处理过程",
  stepLogTotalTerminal: "共计 ",
  stepLogTotalRunning: "已用时 ",
  stepStateLive: "进行中",
  stepStateError: "失败",
  stepStateOk: "完成",
  nodeQueueLabel: "排队",
  nodeQueueActive: "等待处理",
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
  statusRejected: "已取消",
  stepStateStarted: "进行中",
  stepStateDone: "完成",
  stepStateErr: "异常",
  stepWindLabel: "解析意图",
  stepWindBrief: "梳理目标、对象和边界",
  stepMaterialsLabel: "整理材料",
  stepMaterialsBrief: "检索并整理相关材料",
  stepClarifyLabel: "检查需求完整性",
  stepClarifyBrief: "无关键信息缺失时自动继续",
  stepConfirmLabel: "确认范围",
  stepConfirmBrief: "确认本次要交付的技能范围",
  stepDecomposeLabel: "拆解任务",
  stepDecomposeBrief: "将复杂意图拆成可执行单元",
  stepReserveLabel: "预留额度",
  stepReserveBrief: "为本次锻造预留所需额度",
  stepFireLabel: "生成技能",
  stepFireBrief: "生成技能主体与配套资源",
  stepLintLabel: "规范检查",
  stepLintBrief: "检查结构、格式和完整性",
  stepEarthLabel: "质量审校",
  stepEarthBrief: "验证产物是否满足交付标准",
  stepEngraveLabel: "生成文档",
  stepEngraveBrief: "整理并封装最终产物",
  stepWaterLabel: "保存产物",
  stepWaterBrief: "上传文件并建立下载权益",
  stepVoidLabel: "完成结算",
  stepVoidBrief: "扣除或退回预留额度",
  stepEscalateLabel: "人工处理",
  stepEscalateBrief: "等待人工处理异常情况",
  failTtlRelease: "锻造超时，已自动结束",
  failPipelineError: "锻造流程发生异常，请重新尝试",
  failAuditFailed: "质量审校未通过——本次锻造未达到交付标准",
  failTokenBudgetExceeded: "需求超出单次锻造上限，请缩小范围后重试",
  failAcceptTimeout: "接单超时，任务未能开始",
  failEnqueueLost: "任务提交失败，请重新尝试",
  failEscalateAbort: "锻造已转人工处理，请稍后查看",
  failArtifactUploadFailed: "产物保存失败，请重新尝试",
  failInsufficientMaterials: "参考信息不足，本次锻造未开始。请补充相关材料后重试",
  failPlanRejected: "锻造方案未确认，本次锻造未开始。请调整需求后重试",
  failClarifyTimeout: "澄清问题超时未答，本次锻造已取消且未扣费",
  failDecomposeTimeout: "锻造范围超时未确认，本次锻造已取消且未扣费",
  failFallback: "本次锻造未能完成",
};

export const ar: Record<string, string> = {
  // 工作台
  workbenchTitle: "منضدة الصياغة",
  freeFirstChip: "الصياغة الأولى مجانًا",
  freeFirstChipTitle: "صياغتك الأولى مجانية، ولا تُحتسب المحاولات الفاشلة",
  lowBalanceChip: "الرصيد منخفض",
  priceFree: "مجانًا",
  priceCredits: "¥5",
  budgetExceededNote: " (لم يُخصم هذه المرة)",
  tooManyActiveLink: "عرض عمليات الصياغة الجارية",
  hintTakesMinutes:
    "تستغرق الصياغة العميقة عادةً بضع دقائق — أرسلها وعُد في أي وقت لمتابعة التقدّم",
  startWithPrice: "ابدأ الصياغة · {price}",
  historyTitle: "سجلّ الصياغة",
  historyEmpty: "لا توجد عمليات صياغة بعد. صِف ما تريد بناءه؛ صياغتك الأولى مجانية",

  // 提交校验
  intentRequired: "اكتب نيّتك أولًا",
  intentTooLong: "وصف النيّة يتجاوز الحدّ الأقصى البالغ 4000 حرف",
  invalidRequest: "محتوى الطلب غير صالح",

  // 附件不支持 toast
  uploadNotSupported: "المرفقات غير مدعومة في هذا الإصدار بعد",

  // 402 余额不足弹层
  insufficientTitle: "الرصيد غير كافٍ",
  insufficientAvailable: " (المتاح حاليًا {amount})",
  draftKept: "حُفظت مسوّدتك. اشحن الرصيد ثم عُد إلى هنا للمتابعة",
  thinkAgain: "متابعة التعديل",
  goTopUp: "اشحن الرصيد",

  // 进度页
  pageTitle: "{status} · الصياغة {short} · windborne",
  forgeNotFound: "الصياغة غير موجودة",
  backToWorkbench: "العودة إلى المنضدة",
  noSuchForge: "لا توجد عملية صياغة بهذا المعرّف",
  backToWorkbenchArrow: "العودة إلى المنضدة →",
  originalIntent: "طلب الصياغة",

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
  abandonTitle: "هل تريد التخلّي عن هذه الصياغة؟",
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
  clarifySubmit: "إرسال ومتابعة",
  clarifyStale: "تغيّرت الأسئلة. جارٍ التحديث…",
  clarifyClosed: "لم تعد هذه الصياغة في مرحلة التوضيح",

  // 分解选择闸面板
  decompChip: "تأكيد نطاق الصياغة",
  decompHint:
    "تنقسم هذه النيّة إلى {count} حزم مهارات قابلة للتسليم باستقلالية — أكِّد قبل المحاسبة (لا خصم قبل التأكيد)",
  decompPricing:
    "تتبع المحاسبة شريحةً حسب عدد الحزم المستقلة: كل {perUnit} حزم = صياغة واحدة / {unitPrice}؛ الحدّ الأقصى {maxPackages} حزمة / {maxUnits} صياغات / {maxPrice}. اختر الحزم التي تريد الاحتفاظ بها — كلما قلّت الحزم انخفضت الشريحة.",
  decompKeepAria: "الاحتفاظ: {title}",
  decompKeptCount: "محتفظٌ حاليًا بـ {kept} / {count} حزم · ",
  decompOverCap: "تجاوز الحدّ الأقصى (بحدّ أقصى {max})",
  decompKeepAtLeastOne: "احتفظ بحزمة واحدة على الأقل",
  decompTierSummary: "{units} صياغات / {price}",
  decompSubsetButton:
    "خفّض إلى الحزم المختارة {kept} ({units} صياغات / {price})",
  decompContinueBlocked: "حزم كثيرة جدًا، اختصرها إلى ≤{max}",
  decompContinueButton:
    "متابعة بالشريحة الحالية ({units} صياغات / {price})",
  decompOverLimitToast: "احتفظ بـ {max} حزم كحدّ أقصى، يُرجى اختصار المزيد",
  decompInsufficientToast:
    "الرصيد غير كافٍ للمحاسبة بالشريحة الحالية. تغطّي الحصة المجانية صياغة واحدة فقط ({unitPrice}) — يمكنك الاختصار إلى ≤{perUnit} حزم لاستهلاك الحصة المجانية كاملةً، أو الشحن أولًا",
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
  downloadNotFound: "الملف مفقود. يُرجى التواصل مع الدعم",
  downloadUnavailable: "غير متاح مؤقتًا، تُعاد المحاولة تلقائيًا",
  downloadButton: "تنزيل حزمة المهارة",
  viewInMySkills: "العرض في مهاراتي ←",
  freeQuotaUsed: "تم استخدام الحصة المجانية للصياغة الأولى",

  // failed 终态
  failedChip: "فشلت الصياغة",
  failedReviewLabel: "سبب الإخفاق",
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
  stepClarifyLabel: "التحقق من اكتمال الطلب",
  stepClarifyBrief: "تتم المتابعة تلقائيًا عند عدم نقص تفاصيل أساسية",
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
