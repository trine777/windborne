/**
 * 构建时商品配置（INTERACTION_SPEC §3.1：单用户站商品固定，product_id 来自构建时商品配置；
 * seed 由站主离线制备 ✅O11）。id 与后端启动 seed 对齐
 * （backend/internal/commerce/usecase/seed.go，固定 UUID）。
 * 价格事实 = PRICING_AND_BILLING §0/§1：首锻免费；¥100=10,000c 原价；¥600=75,000c 8折；
 * ¥1000=153,846c 6.5折；¥5000 nail_pack 成套包。
 */

export const NAIL_PACK_PRODUCT_ID = "9e7b3c61-84d5-4a2f-b1c8-6f0a4d9e2b02";

export interface RechargeTier {
  product_id: string;
  price_yuan: number;
  credits: number;
  discount_label: string;
  /** 等效单价（展示用） */
  unit_label: string;
  /** 可锻次数（500c/锻） */
  forge_times: number;
}

/**
 * nail_pack 商品定位与内容物清单单源（✅站主澄清 2026-06-12：包 = 独立工坊
 * 理论（认知原子论 md 文档集），一次性买断的内容商品，不是软件服务）。
 * 商品页与资产库共用；实物由 scripts/build_nail_pack.sh 制备（PRICING §5 IP 边界）。
 */
// 以下面向用户的展示文案改为字典 key（catalog 命名空间），渲染处经 t() 取词。
export const NAIL_PACK_POSITIONING = "catalog.nailPackPositioning";

export const NAIL_PACK_CONTENTS: readonly string[] = [
  "catalog.nailPackContents1",
  "catalog.nailPackContents2",
] as const;

/**
 * 锻成钉的标准化内容物（NailForge §11.1 / backend forgeworker/package.go 单源）：
 * 每颗锻成的钉都按这套固定命名打包——SKILL.md 任务契约 + AGENTS.md 执行 agent
 * 运维上下文为强制文件（缺一即 reject-and-reforge），README.md 人读说明，
 * manifest.json 为生成器自有的文件清单/授权元数据，nail_pack.zip 为交付单体。
 *
 * 注：这里是「标准化命名/类型」描述，对所有锻成钉通用且为真；逐文件精确清单
 * （manifest.files[]：path/bytes/sha256）已由 /me/library/detail 透出（entitlement
 * 读对象存储 manifest.json sibling）。本常量现仅作降级兜底：非 nail 包资产或
 * 旧包（无 manifest 对象）时，详情页 AssetContents 回落到这套标准化结构描述。
 */
export const NAIL_STANDARD_CONTENTS: readonly string[] = [
  "catalog.nailStandardContents1",
  "catalog.nailStandardContents2",
  "catalog.nailStandardContents3",
  "catalog.nailStandardContents4",
] as const;

export interface LibraryItemView {
  title: string;
  subtitle?: string;
  isNailPack: boolean;
}

/**
 * 资产内容物清单（按 asset 派生，✅站主反馈 2026-06-14：不再对每颗钉写死认知
 * 原子论那套）：
 * - 购买所得的认知原子论成套包（isNailPack）→ 其真实内容 = 认知原子论 md 文档集；
 * - 其余锻成/资产化的钉 → NailForge 标准化 nail 包结构（每颗钉通用且为真）。
 */
export function assetContents(view: LibraryItemView): readonly string[] {
  return view.isNailPack ? NAIL_PACK_CONTENTS : NAIL_STANDARD_CONTENTS;
}

/**
 * 市场化状态标注（站主新要求）：资产上架售卖是后续能力，本期不开发；
 * 资产库列表/详情仅作占位标注，文案沿用仓储词系。
 */
// 面向用户的展示文案 → 字典 key（catalog 命名空间），渲染处 t()。
export const MARKET_STATUS_LABEL = "catalog.marketStatusLabel";
export const MARKET_STATUS_NOTE = "catalog.marketStatusNote";

/**
 * 资产分类 → 字典 key（说明性展示用，闭集与后端一致）。
 * 键（skill/dataset/...）为 wire 分类逻辑值不动；值改为 catalog 命名空间 key。
 */
export const ASSET_CATEGORY_LABELS: Record<string, string> = {
  skill: "catalog.categorySkill",
  dataset: "catalog.categoryDataset",
  prompt: "catalog.categoryPrompt",
  doc: "catalog.categoryDoc",
  other: "catalog.categoryOther",
};

/** category → 展示 key（未知分类回落分类原值，由渲染处 t() 兜底回显） */
export function assetCategoryLabel(category?: string): string {
  if (!category) return ASSET_CATEGORY_LABELS.skill;
  return ASSET_CATEGORY_LABELS[category] ?? category;
}

/**
 * 购买所得的认知原子论成套包（commerce nail_pack SKU），非 NailForge 锻成钉。
 * 锻成钉交付物固定为 `skills/<forge_id>/nail_pack.zip`——虽文件名含 nail_pack，
 * 但内容 = SKILL.md/AGENTS.md 等，绝不应走认知原子论 36 份 md 兜底。
 */
export function isPurchasedNailPack(assetRef: string): boolean {
  if (/^skills\/[^/]+\/nail_pack\.zip$/i.test(assetRef)) {
    return false;
  }
  if (assetRef.startsWith("nail_packs/")) {
    return true;
  }
  return /nail[-_]pack/i.test(assetRef);
}

/**
 * asset_ref → 资产库展示视图（✅R3-UX1：友好标题，v0.2 无 BFF 关联的前端兜底单源）。
 * 购买成套包（nail_packs/... 等）→ 商品名 + 定位句；锻成钉 skills/<forge_id>/nail_pack.zip
 * 与其余资产 → 末段文件名去扩展名。真实标题来源（BFF 关联 grant→order→product）为 P1。
 */
export function libraryItemView(assetRef: string): LibraryItemView {
  if (isPurchasedNailPack(assetRef)) {
    // title/subtitle 为 catalog 命名空间字典 key，渲染处经 t() 取词。
    return {
      title: "catalog.libraryNailPackTitle",
      subtitle: NAIL_PACK_POSITIONING,
      isNailPack: true,
    };
  }
  const base = assetRef.split("/").pop() ?? assetRef;
  const title = base.replace(/\.(tar\.gz|tgz|zip|md|json)$/i, "");
  return { title: title || assetRef, isNailPack: false };
}

/**
 * 自填金额充值（站主裁决 2026-06-13：固定三档 → 用户自填金额，保留阶梯优惠）。
 * 充值复用 credits_pack 基础 SKU（= ¥100 档 product_id，后端按自填 amount 定价），
 * 折扣与到账积分一律后端 /v1/recharge/preview + 下单时权威计算（PRICING §0/§1）。
 * 这里只放展示常量；真值（折扣表/积分换算/USDT 取整）全部在后端单源。
 */
export const RECHARGE_PRODUCT_ID = "3c8e5b2a-1f64-4d7e-8b93-5a1c7e4f9d03";
export const RECHARGE_MIN_YUAN = 5;
export const RECHARGE_MAX_YUAN = 50_000;
/** 1 次锻造 = 500c = ¥5（PRICING §0；仅前端展示用，权威在后端） */
export const FORGE_COST_CREDITS = 500;

/**
 * 折扣阶梯展示表（说明性；权威折扣计算在后端 shared/pricing）。
 * range = 数值金额标签（保留，非译文）；label = 折扣说明字典 key（catalog 命名空间，渲染处 t()）。
 */
export const RECHARGE_DISCOUNT_LADDER: ReadonlyArray<{
  range: string;
  label: string;
}> = [
  { range: "¥5 – ¥599", label: "catalog.discountLabelFull" },
  { range: "¥600 – ¥999", label: "catalog.discountLabel80" },
  { range: "¥1000+", label: "catalog.discountLabel65" },
] as const;

/** 后端当前返回中文展示标签；在 API 提供稳定 code 前先收敛为字典 key。 */
const RECHARGE_DISCOUNT_LABEL_KEYS: Readonly<Record<string, string>> = {
  原价: "catalog.discountLabelFull",
  "8折": "catalog.discountLabel80",
  "6.5折": "catalog.discountLabel65",
};

export function rechargeDiscountLabelKey(label: string): string {
  return RECHARGE_DISCOUNT_LABEL_KEYS[label] ?? label;
}

export const RECHARGE_TIERS: readonly RechargeTier[] = [
  {
    product_id: "3c8e5b2a-1f64-4d7e-8b93-5a1c7e4f9d03",
    price_yuan: 100,
    credits: 10_000,
    discount_label: "catalog.discountLabelFull",
    unit_label: "¥5/forge",
    forge_times: 20,
  },
  {
    product_id: "5d4f1a9c-2b87-4f3e-9a61-0c2d8f5e7a01",
    price_yuan: 600,
    credits: 75_000,
    discount_label: "catalog.discountLabel80",
    unit_label: "¥4/forge",
    forge_times: 150,
  },
  {
    product_id: "7f2a9d4e-6c31-48b5-a2e7-9b0d3f6c8e04",
    price_yuan: 1000,
    credits: 153_846,
    discount_label: "catalog.discountLabel65",
    unit_label: "¥3.25/forge",
    forge_times: 307,
  },
] as const;
