/** English dictionary. Canonical shape — `zh` and `ar` must mirror keys. */
export const en = {
  lang: { label: "Language", zh: "中文", ar: "العربية", en: "English" },

  common: {
    appName: "windborne",
    login: "Log in",
    register: "Sign up",
    logout: "Log out",
    free: "Free",
    startForge: "Start forging",
    back: "Back",
    loading: "Loading…",
    save: "Save",
    cancel: "Cancel",
    submit: "Submit",
    confirm: "Confirm",
    retry: "Retry",
    close: "Close",
    menu: "Menu",
  },

  nav: {
    forge: "Forge",
    library: "Library",
  },

  account: {
    overview: "Overview",
    wallet: "Wallet",
    skills: "My skills",
    orders: "Orders",
    mcp: "MCP access",
    feedback: "Feedback",
    settings: "Settings",
  },

  shell: {
    accountMenu: "Account menu",
    avatar: "Me",
    freeForgeLeft: "You have 1 free forge left",
    walletApproxSr: "approximately {amount}",
    openMenu: "Open menu",
    closeMenu: "Close menu",
  },

  landing: {
    metaTitle: "windborne — Forge your intent into an executable skill",
    metaDescription:
      "Natural language in → AI coding-tool artifacts out · deep forging in minutes. Sign up and get 1 free forge.",
    heroTitle: "Turn your intent into an executable skill",
    heroSub:
      "Natural language in → AI coding-tool artifacts out · deep forging in minutes",
    ctaFirst: "Forge your first batch free →",
    noRecharge: "Sign up and get 1 free forge — no top-up needed",
    headerCta: "Forge your first batch free",
    tier1Title: "First batch",
    tier1Price: "Free",
    tier1Sub: "Test the winds",
    tier2Title: "¥5 / forge",
    perForge: "/ forge",
    tier2Sub: "Top-up discounts",
    tier2Discount: "600 → 20% off · 1000 → 35% off",
    tier2Cta: "Top up",
    tier3Title: "¥5000 pack",
    tier3Sub: "Cognitive-atom theory document set (several .md files)",
    tier3Cta: "View contents",
    howTitle: "How forging works",
    howNote: "A forge usually takes a few minutes — it's really working",
    bottomTitle: "Forge a batch first, test the winds",
    footerContact: "Contact",
  },
};

// 值放宽为 string（非字面量）,这样 ar 只需结构一致、文案自由。
export type Dictionary = typeof en;
export default en;
