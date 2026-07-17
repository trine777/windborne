/** 命名空间:misc（ops/admin/error/not-found + 共享组件杂项）。用法:t("misc.xxx")。 */
export const en: Record<string, string> = {
  // app/error.tsx — 全局错误边界
  errorTitle: "The console hit an unexpected error",
  errorBackHome: "Back to home",

  // app/not-found.tsx — 404
  notFoundTitle: "Nothing here — the wind blew it away",
  notFoundBackHome: "Back to home",
  notFoundBackWorkbench: "Back to workbench",

  // app/ops/page.tsx — 头部
  opsTitle: "Course product operations console",
  opsConnect: "Connect",
  opsRefresh: "Refresh",

  // app/ops/page.tsx — 指标卡
  opsMetricOpenFeedback: "Open feedback",
  opsMetricKeyErrors: "API pool keys with errors",
  opsMetricOpenMaterials: "Pending material gaps",
  opsMetricLlmCost: "LLM cost today",

  // app/ops/page.tsx — 反馈面板
  opsFeedbackTitle: "User feedback",
  opsFeedbackSubtitle: "Course delivery, payment, and forge quality issues",
  opsFeedbackNotePlaceholder: "Handling note",
  opsFeedbackEmpty: "No feedback yet",

  // app/ops/page.tsx — API 池面板
  opsKeyPoolTitle: "API pool",
  opsKeyPoolSubtitle: "DeepSeek relay",
  opsKeyPoolMetrics: "metrics",
  opsKeyPoolDegraded: "degraded",
  opsKeyPoolNotConnected: "Not connected",

  // app/ops/page.tsx — 补矿工单面板
  opsMaterialsTitle: "Material requests",
  opsMaterialsSubtitle: "Course quality gaps and frequent material requests",
  opsMaterialsEmpty: "No open gaps",

  // app/ops/page.tsx — 运营指标面板
  opsOverviewTitle: "Operations metrics",
  opsOverviewSubtitle: "A health view sized for a solo course product",
  opsOverviewPrometheus: "prometheus",
  opsOverviewDegraded: "degraded",
  opsOverviewRowServicesUp: "Services up",
  opsOverviewRow5xx: "5xx rate",
  opsOverviewRowOrders24h: "Orders 24h",
  opsOverviewRowPaid24h: "Paid 24h",
  opsOverviewRowFulfilled24h: "Fulfilled 24h",
  opsOverviewRowKeySwitch1h: "key switch 1h",

  // components/ui/InfiniteSentinel.tsx — 到底提示
  reachedEnd: "You've reached the end",

  // components/ui/DeleteConfirmModal.tsx — 删除确认弹窗
  deleteConfirmQuestion: "Delete “{item}”?",
  deleteConfirmSoftNote:
    "This removes it from the list (soft delete); the files and records stay in the backend and can be restored by contacting the owner.",
  deleteConfirmTypePrompt: "Type “{word}” to confirm",
  deleteConfirmTypeAria: "Type {word} to confirm",
  deleteConfirmButton: "Confirm delete",

  // lib/format.ts — relativeTime 相对时间（历史炉次卡片）
  timeJustNow: "just now",
  timeMinutesAgo: "{min} min ago",
  timeHoursAgo: "{hours} h ago",
  timeYesterday: "yesterday",
};

export const ar: Record<string, string> = {
  // app/error.tsx — 全局错误边界
  errorTitle: "واجهت لوحة التحكم خطأً غير متوقع",
  errorBackHome: "العودة إلى الرئيسية",

  // app/not-found.tsx — 404
  notFoundTitle: "لا شيء هنا — لقد ذهبت به الريح",
  notFoundBackHome: "العودة إلى الرئيسية",
  notFoundBackWorkbench: "العودة إلى منضدة العمل",

  // app/ops/page.tsx — 头部
  opsTitle: "لوحة تشغيل منتج الدورات",
  opsConnect: "اتصال",
  opsRefresh: "تحديث",

  // app/ops/page.tsx — 指标卡
  opsMetricOpenFeedback: "ملاحظات قيد المعالجة",
  opsMetricKeyErrors: "مفاتيح المجمّع ذات الأخطاء",
  opsMetricOpenMaterials: "فجوات المواد المعلّقة",
  opsMetricLlmCost: "تكلفة النموذج اليوم",

  // app/ops/page.tsx — 反馈面板
  opsFeedbackTitle: "ملاحظات المستخدمين",
  opsFeedbackSubtitle: "مشكلات تسليم الدورات والدفع وجودة التشكيل",
  opsFeedbackNotePlaceholder: "ملاحظة المعالجة",
  opsFeedbackEmpty: "لا توجد ملاحظات بعد",

  // app/ops/page.tsx — API 池面板
  opsKeyPoolTitle: "مجمّع الواجهة البرمجية",
  opsKeyPoolSubtitle: "مُرحِّل DeepSeek",
  opsKeyPoolMetrics: "مقاييس",
  opsKeyPoolDegraded: "متدهور",
  opsKeyPoolNotConnected: "غير متصل",

  // app/ops/page.tsx — 补矿工单面板
  opsMaterialsTitle: "طلبات المواد",
  opsMaterialsSubtitle: "فجوات جودة الدورات وطلبات المواد المتكررة",
  opsMaterialsEmpty: "لا توجد فجوات مفتوحة",

  // app/ops/page.tsx — 运营指标面板
  opsOverviewTitle: "مقاييس التشغيل",
  opsOverviewSubtitle: "نظرة صحية بحجم مناسب لمنتج دورات فردي",
  opsOverviewPrometheus: "prometheus",
  opsOverviewDegraded: "متدهور",
  opsOverviewRowServicesUp: "الخدمات نشطة",
  opsOverviewRow5xx: "معدل 5xx",
  opsOverviewRowOrders24h: "الطلبات 24س",
  opsOverviewRowPaid24h: "المدفوعة 24س",
  opsOverviewRowFulfilled24h: "المنجَزة 24س",
  opsOverviewRowKeySwitch1h: "تبديل المفاتيح 1س",

  // components/ui/InfiniteSentinel.tsx — 到底提示
  reachedEnd: "لقد وصلت إلى النهاية",

  // components/ui/DeleteConfirmModal.tsx — 删除确认弹窗
  deleteConfirmQuestion: "حذف «{item}»؟",
  deleteConfirmSoftNote:
    "يؤدي هذا إلى إزالته من القائمة (حذف ناعم)؛ تبقى الملفات والسجلات في الخادم ويمكن استعادتها بالتواصل مع المالك.",
  deleteConfirmTypePrompt: "اكتب «{word}» للتأكيد",
  deleteConfirmTypeAria: "اكتب {word} للتأكيد",
  deleteConfirmButton: "تأكيد الحذف",

  // lib/format.ts — relativeTime 相对时间
  timeJustNow: "الآن",
  timeMinutesAgo: "قبل {min} دقيقة",
  timeHoursAgo: "قبل {hours} ساعة",
  timeYesterday: "أمس",
};
