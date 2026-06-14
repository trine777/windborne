/**
 * MSW fixture 种子数据（ACCEPTANCE D4）：与 lib/api/types.ts DTO 同形，snake_case 透传。
 * 形逐字来源 = docs/eng_spec/api_spec.md；product_id 对齐 lib/catalog.ts 构建时商品配置。
 */
import type {
  AssetDetail,
  Dashboard,
  ForgeJobListItem,
  LedgerEntry,
  LibraryItem,
  OrderListItem,
  Product,
  Profile,
  Skill,
  SkillDetail,
  Wallet,
} from "@/lib/api/types";
import { NAIL_PACK_PRODUCT_ID, RECHARGE_TIERS } from "@/lib/catalog";

const [TIER_100, TIER_600, TIER_1000] = RECHARGE_TIERS;

/** 固定 mock 账号 */
export const MOCK_ACCOUNT_ID = "acc_mock_0001";

export const profileFixture: Profile = {
  account_id: MOCK_ACCOUNT_ID,
  status: "active",
  identities: [
    {
      provider: "account",
      provider_uid: "windrider@example.com",
      linked_at: "2026-05-01T08:00:00Z",
    },
  ],
};

/** 初始钱包：有余额、首免未用（scenarios 可改写） */
export const walletFixture: Wallet = {
  balance: 12_000,
  reserved: 0,
  available: 12_000,
  free_forge_quota: 1,
};

/** Products（api_spec §2 Product 形；id 单源 = lib/catalog.ts，与后端 seed 对齐） */
export const productsFixture: Record<string, Product> = {
  [TIER_100.product_id]: {
    id: TIER_100.product_id,
    kind: "credits_pack",
    price: "100.00",
    currency: "CNY",
    grant_spec: { kind: "credits", amount_rmb: "100.00", credits: TIER_100.credits },
    purchasable: true,
  },
  [TIER_600.product_id]: {
    id: TIER_600.product_id,
    kind: "credits_pack",
    price: "600.00",
    currency: "CNY",
    grant_spec: { kind: "credits", amount_rmb: "600.00", credits: TIER_600.credits },
    purchasable: true,
  },
  [TIER_1000.product_id]: {
    id: TIER_1000.product_id,
    kind: "credits_pack",
    price: "1000.00",
    currency: "CNY",
    grant_spec: { kind: "credits", amount_rmb: "1000.00", credits: TIER_1000.credits },
    purchasable: true,
  },
  [NAIL_PACK_PRODUCT_ID]: {
    id: NAIL_PACK_PRODUCT_ID,
    kind: "nail_pack",
    price: "5000.00",
    currency: "CNY",
    asset_ref: "asset_nailpack_v1",
    grant_spec: { kind: "file", asset_ref: "asset_nailpack_v1" },
    purchasable: true,
  },
};

/** product_id → 到账 credits（credits_pack 履约入账用，对齐 PRICING 档位） */
export const PRODUCT_CREDITS: Record<string, number> = {
  [TIER_100.product_id]: TIER_100.credits,
  [TIER_600.product_id]: TIER_600.credits,
  [TIER_1000.product_id]: TIER_1000.credits,
};

function iso(minutesAgo: number): string {
  return new Date(Date.now() - minutesAgo * 60_000).toISOString();
}

/** 历史流水（45 条，覆盖无限滚动 ≥2 页） */
export const ledgerFixture: LedgerEntry[] = Array.from({ length: 45 }, (_, i) => {
  const kinds: Array<Pick<LedgerEntry, "delta" | "reason">> = [
    { delta: -500, reason: "forge_commit" },
    { delta: 10_000, reason: "recharge" },
    { delta: 0, reason: "forge_commit_free" },
    { delta: 500, reason: "forge_release" },
  ];
  const k = kinds[i % kinds.length];
  return {
    delta: k.delta,
    reason: k.reason,
    ref_no: `ref_${String(1000 + i)}`,
    at: iso(30 + i * 90),
  };
});

/** 炉次 id：uuid_v7 风格（R1.5-F6：demo 数据贴近真实 wire 形，短码=…+末 8 位才有辨识意义） */
export function forgeHistId(i: number): string {
  return `0196f3a2-${i.toString(16).padStart(4, "0")}-7c44-9e1a-${i
    .toString(16)
    .padStart(12, "0")}`;
}

/** 历史炉次（25 条；倒序最新优先，含全部终态/进行态混合） */
export const forgeJobsFixture: ForgeJobListItem[] = Array.from(
  { length: 25 },
  (_, i) => {
    const statuses = ["done", "failed", "done", "rejected", "done"] as const;
    return {
      id: forgeHistId(i),
      status: statuses[i % statuses.length],
      created_at: iso(60 + i * 240),
      skill_id:
        statuses[i % statuses.length] === "done"
          ? `skill_hist_${String(i).padStart(4, "0")}`
          : undefined,
    };
  },
);

/** owner 技能（3 条：1 条 doc pending，2 条 complete） */
export const skillsFixture: Skill[] = [
  {
    id: "skill_hist_0000",
    name: "csv-pivot-reporter",
    version: "1.0.0",
    publish_state: "draft",
    doc_status: "pending",
    created_at: iso(60),
  },
  {
    id: "skill_hist_0002",
    name: "weekly-ops-digest",
    version: "1.2.0",
    publish_state: "draft",
    doc_status: "complete",
    created_at: iso(540),
  },
  {
    id: "skill_hist_0004",
    name: "invoice-ocr-extract",
    version: "2.0.1",
    publish_state: "draft",
    doc_status: "complete",
    created_at: iso(1020),
  },
];

export const skillDetailsFixture: Record<string, SkillDetail> = {
  skill_hist_0000: {
    id: "skill_hist_0000",
    account_id: MOCK_ACCOUNT_ID,
    manifest: { name: "csv-pivot-reporter", version: "1.0.0" },
    artifact_ref: "asset_skill_0000",
    publish_state: "draft",
    doc_status: "pending",
    bundle_state: "ready",
    forge_job_id: forgeHistId(0),
    created_at: iso(60),
  },
  skill_hist_0002: {
    id: "skill_hist_0002",
    account_id: MOCK_ACCOUNT_ID,
    manifest: { name: "weekly-ops-digest", version: "1.2.0" },
    artifact_ref: "asset_skill_0002",
    publish_state: "draft",
    doc_status: "complete",
    bundle_state: "ready",
    forge_job_id: forgeHistId(2),
    created_at: iso(540),
  },
  skill_hist_0004: {
    id: "skill_hist_0004",
    account_id: MOCK_ACCOUNT_ID,
    manifest: { name: "invoice-ocr-extract", version: "2.0.1" },
    artifact_ref: "asset_skill_0004",
    publish_state: "draft",
    doc_status: "complete",
    bundle_state: "ready",
    forge_job_id: forgeHistId(4),
    created_at: iso(1020),
  },
};

/** 买家资产库（3 条；asset_demo_* 供下载 7 态场景注入） */
export const libraryFixture: LibraryItem[] = [
  { asset_ref: "asset_nailpack_v1", granted_at: iso(120), doc_status: "complete" },
  { asset_ref: "asset_demo_pending", granted_at: iso(300), doc_status: "pending" },
  { asset_ref: "asset_demo_plain", granted_at: iso(2880), doc_status: "complete" },
];

/**
 * 资产详情（asset_ref → 资产化表单）：种一条已资产化条目演示 enrich，
 * 其余库条目缺详情走 catalog 兜底。资产化 mock 会向此 Map 写入新条目。
 */
export const assetDetailsFixture: Record<string, AssetDetail> = {
  asset_demo_plain: {
    asset_ref: "asset_demo_plain",
    title: "周报自动化技能",
    summary: "把一周运营数据汇总成一份可读周报。",
    category: "skill",
    tags: ["运营", "周报", "自动化"],
    positioning: "适合每周要交周报的运营同学，载入自己的 agent 直接用。",
    source_skill_id: "skill_hist_0004",
    granted_at: iso(2880),
    updated_at: iso(60),
  },
};

/** 历史订单（15 条四态混合；order_no 同取 uuid 风格，R1.5-F6） */
export const ordersFixture: OrderListItem[] = Array.from({ length: 15 }, (_, i) => {
  const statuses = ["fulfilled", "expired", "fulfilled", "paid", "placed"] as const;
  const kinds = ["credits_pack", "nail_pack"] as const;
  return {
    order_no: `0196f4d1-${i.toString(16).padStart(4, "0")}-7b02-8f3c-${i
      .toString(16)
      .padStart(12, "0")}`,
    kind: kinds[i % 2],
    status: statuses[i % statuses.length],
    amount: i % 2 === 0 ? "100.00" : "5000.00",
    at: iso(180 + i * 360),
  };
});

export const dashboardFixture: Dashboard = {
  wallet: { balance: walletFixture.balance, available: walletFixture.available },
  recent_jobs: forgeJobsFixture.slice(0, 5),
  recent_orders: ordersFixture.slice(0, 5),
  library_count: libraryFixture.length,
};

/** 签名 URL 模板（download 200 响应；指向静态占位，jsdom/浏览器都可导航） */
export function signedUrlFor(ref: string): { signed_url: string; expires_at: string } {
  return {
    signed_url: `/mock-assets/${encodeURIComponent(ref)}.zip?sig=mock`,
    expires_at: new Date(Date.now() + 10 * 60_000).toISOString(),
  };
}
