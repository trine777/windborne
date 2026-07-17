import type { Dictionary } from "./en";

/** القاموس العربي (اللغة الافتراضية · RTL). يجب أن يطابق مفاتيح en. */
export const ar: Dictionary = {
  lang: { label: "اللغة", ar: "العربية", en: "English" },

  common: {
    appName: "windborne",
    login: "تسجيل الدخول",
    register: "إنشاء حساب",
    logout: "تسجيل الخروج",
    free: "مجانًا",
    startForge: "ابدأ الصياغة",
    back: "رجوع",
    loading: "جارٍ التحميل…",
    save: "حفظ",
    cancel: "إلغاء",
    submit: "إرسال",
    confirm: "تأكيد",
    retry: "إعادة المحاولة",
    close: "إغلاق",
    menu: "القائمة",
  },

  nav: {
    forge: "الصياغة",
    library: "المكتبة",
  },

  account: {
    overview: "نظرة عامة",
    wallet: "المحفظة",
    skills: "مهاراتي",
    orders: "الطلبات",
    mcp: "اتصال MCP",
    feedback: "الملاحظات",
    settings: "الإعدادات",
  },

  shell: {
    accountMenu: "قائمة الحساب",
    avatar: "أنا",
    freeForgeLeft: "لديك صياغة مجانية واحدة متبقية",
    walletApproxSr: "ما يعادل {amount}",
    openMenu: "افتح القائمة",
    closeMenu: "أغلق القائمة",
  },

  landing: {
    metaTitle: "windborne — صُغ نيّتك إلى مهارة قابلة للتنفيذ",
    metaDescription:
      "لغة طبيعية تدخل ← مُخرجات أدوات البرمجة بالذكاء الاصطناعي تخرج · صياغة عميقة خلال دقائق. سجّل واحصل على صياغة مجانية واحدة.",
    heroTitle: "حوّل نيّتك إلى مهارة قابلة للتنفيذ",
    heroSub:
      "لغة طبيعية تدخل ← مُخرجات أدوات البرمجة بالذكاء الاصطناعي تخرج · صياغة عميقة خلال دقائق",
    ctaFirst: "اصنع دفعتك الأولى مجانًا ←",
    noRecharge: "سجّل واحصل على صياغة مجانية واحدة — دون أي شحن",
    headerCta: "اصنع دفعتك الأولى مجانًا",
    tier1Title: "الدفعة الأولى",
    tier1Price: "مجانًا",
    tier1Sub: "جرّب اتجاه الريح",
    tier2Title: "٥ ¥ / صياغة",
    perForge: "/ صياغة",
    tier2Sub: "خصومات عند الشحن",
    tier2Discount: "600 ← خصم 20٪ · 1000 ← خصم 35٪",
    tier2Cta: "اشحن رصيدك",
    tier3Title: "حزمة ٥٠٠٠ ¥",
    tier3Sub: "مجموعة وثائق نظرية الذرّات المعرفية (عدّة ملفات md)",
    tier3Cta: "اطّلع على المحتويات",
    howTitle: "كيف تعمل الصياغة",
    howNote: "تستغرق الصياغة عادةً بضع دقائق — إنها تعمل بالفعل",
    bottomTitle: "اصنع دفعة أولًا وجرّب اتجاه الريح",
    footerContact: "تواصل معنا",
  },
};

export default ar;
