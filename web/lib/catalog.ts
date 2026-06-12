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

export const RECHARGE_TIERS: readonly RechargeTier[] = [
  {
    product_id: "3c8e5b2a-1f64-4d7e-8b93-5a1c7e4f9d03",
    price_yuan: 100,
    credits: 10_000,
    discount_label: "原价",
    unit_label: "¥5/锻",
    forge_times: 20,
  },
  {
    product_id: "5d4f1a9c-2b87-4f3e-9a61-0c2d8f5e7a01",
    price_yuan: 600,
    credits: 75_000,
    discount_label: "8折",
    unit_label: "¥4/锻",
    forge_times: 150,
  },
  {
    product_id: "7f2a9d4e-6c31-48b5-a2e7-9b0d3f6c8e04",
    price_yuan: 1000,
    credits: 153_846,
    discount_label: "6.5折",
    unit_label: "¥3.25/锻",
    forge_times: 307,
  },
] as const;
