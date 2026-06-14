/**
 * query key 命名表（INTERACTION_SPEC §6.1，唯一来源，禁散写字面量）。
 *
 * | key                    | 端点                       | 形态     |
 * |------------------------|----------------------------|----------|
 * | ['wallet']             | GET /me/wallet             | query    |
 * | ['wallet','ledger']    | GET /me/wallet/ledger      | infinite |
 * | ['forge','job', id]    | GET /v1/forge/:id          | query（轮询） |
 * | ['forge','jobs']       | GET /me/forge-jobs         | infinite |
 * | ['orders']             | GET /me/orders             | infinite |
 * | ['orders', orderNo]    | GET /v1/orders/:order_no   | query（收银台轮询） |
 * | ['skills']             | GET /me/skills             | infinite |
 * | ['skills', id]         | GET /me/skills/:id         | query    |
 * | ['library']            | GET /me/library            | infinite |
 * | ['dashboard']          | GET /me/dashboard          | query    |
 * | ['profile']            | GET /me/profile            | query    |
 * | ['products', id]       | GET /v1/products/:id       | query    |
 * | ['feedback']           | GET /v1/feedback           | infinite |
 * | ['feedback', id]       | GET /v1/feedback/:id       | query    |
 */
export const qk = {
  wallet: ["wallet"] as const,
  walletLedger: ["wallet", "ledger"] as const,
  forgeJobs: ["forge", "jobs"] as const,
  orders: ["orders"] as const,
  skills: ["skills"] as const,
  library: ["library"] as const,
  dashboard: ["dashboard"] as const,
  profile: ["profile"] as const,
  feedback: ["feedback"] as const,
  forgeJob: (id: string) => ["forge", "job", id] as const,
  order: (orderNo: string) => ["orders", orderNo] as const,
  skill: (id: string) => ["skills", id] as const,
  assetDetail: (assetRef: string) => ["library", assetRef] as const,
  product: (id: string) => ["products", id] as const,
  feedbackItem: (id: string) => ["feedback", id] as const,
  rechargePreview: (amount: string) => ["recharge", "preview", amount] as const,
};
