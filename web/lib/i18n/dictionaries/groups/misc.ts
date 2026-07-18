/** 命名空间:misc（ops/admin/error/not-found + 共享组件杂项）。用法:t("misc.xxx")。 */
export const en: Record<string, string> = {
  // app/error.tsx — 全局错误边界
  errorTitle: "Something went wrong",
  errorBackHome: "Return home",
  retry: "Retry",

  // app/not-found.tsx — 404
  notFoundTitle: "We couldn't find this page",
  notFoundBackHome: "Return home",
  notFoundBackWorkbench: "Return to workbench",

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
  reachedEnd: "That's everything",

  // components/ui/DeleteConfirmModal.tsx — 删除确认弹窗
  deleteConfirmQuestion: "Delete “{item}”?",
  deleteConfirmWord: "delete",
  deleteConfirmSoftNote:
    "This removes the item from your list. Its files and entitlement remain, and support can restore it later.",
  deleteConfirmTypePrompt: "Type “{word}” to confirm",
  deleteConfirmTypeAria: "Type {word} to confirm",
  deleteConfirmButton: "Confirm delete",

  // lib/format.ts — relativeTime 相对时间（历史炉次卡片）
  timeJustNow: "just now",
  timeMinutesAgo: "{min} min ago",
  timeHoursAgo: "{hours} h ago",
  timeYesterday: "yesterday",
};

export const zh: Record<string, string> = {
  ...en,
  errorTitle: "页面出现异常",
  errorBackHome: "返回首页",
  retry: "重试",
  notFoundTitle: "未找到该页面",
  notFoundBackHome: "返回首页",
  notFoundBackWorkbench: "返回锻造台",
  opsTitle: "课程产品运营台",
  opsConnect: "连接",
  opsRefresh: "刷新",
  opsMetricOpenFeedback: "待处理反馈",
  opsMetricKeyErrors: "异常的 API 池密钥",
  opsMetricOpenMaterials: "待补材料缺口",
  opsMetricLlmCost: "今日 LLM 成本",
  opsFeedbackTitle: "用户反馈",
  opsFeedbackSubtitle: "课程交付、支付与锻造质量问题",
  opsFeedbackNotePlaceholder: "处理备注",
  opsFeedbackEmpty: "还没有反馈",
  opsKeyPoolTitle: "API 池",
  opsKeyPoolSubtitle: "DeepSeek 中继",
  opsKeyPoolMetrics: "指标",
  opsKeyPoolDegraded: "降级",
  opsKeyPoolNotConnected: "未连接",
  opsMaterialsTitle: "补矿工单",
  opsMaterialsSubtitle: "课程质量缺口与高频材料需求",
  opsMaterialsEmpty: "没有待处理缺口",
  opsOverviewTitle: "运营指标",
  opsOverviewSubtitle: "适合单人课程产品的健康视图",
  opsOverviewPrometheus: "prometheus",
  opsOverviewDegraded: "降级",
  opsOverviewRowServicesUp: "在线服务",
  opsOverviewRow5xx: "5xx 比例",
  opsOverviewRowOrders24h: "24 小时订单",
  opsOverviewRowPaid24h: "24 小时已支付",
  opsOverviewRowFulfilled24h: "24 小时已履约",
  opsOverviewRowKeySwitch1h: "1 小时密钥切换",
  reachedEnd: "已显示全部内容",
  deleteConfirmQuestion: "删除“{item}”？",
  deleteConfirmWord: "删除",
  deleteConfirmSoftNote: "该项目会从列表中移除，但文件和权益仍会保留；需要恢复时请联系支持。",
  deleteConfirmTypePrompt: "输入“{word}”以确认",
  deleteConfirmTypeAria: "输入 {word} 以确认",
  deleteConfirmButton: "确认删除",
  timeJustNow: "刚刚",
  timeMinutesAgo: "{min} 分钟前",
  timeHoursAgo: "{hours} 小时前",
  timeYesterday: "昨天",
};

export const ar: Record<string, string> = {
  // app/error.tsx — 全局错误边界
  errorTitle: "حدث خطأ ما",
  errorBackHome: "العودة إلى الرئيسية",
  retry: "إعادة المحاولة",

  // app/not-found.tsx — 404
  notFoundTitle: "تعذّر العثور على هذه الصفحة",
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
  reachedEnd: "هذا كل المحتوى",

  // components/ui/DeleteConfirmModal.tsx — 删除确认弹窗
  deleteConfirmQuestion: "حذف «{item}»؟",
  deleteConfirmWord: "حذف",
  deleteConfirmSoftNote:
    "سيُزال العنصر من قائمتك، لكن ملفاته واستحقاقه سيبقيان محفوظين، ويمكن للدعم استعادته لاحقًا.",
  deleteConfirmTypePrompt: "اكتب «{word}» للتأكيد",
  deleteConfirmTypeAria: "اكتب {word} للتأكيد",
  deleteConfirmButton: "تأكيد الحذف",

  // lib/format.ts — relativeTime 相对时间
  timeJustNow: "الآن",
  timeMinutesAgo: "قبل {min} دقيقة",
  timeHoursAgo: "قبل {hours} ساعة",
  timeYesterday: "أمس",
};
