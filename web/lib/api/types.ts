/**
 * api_spec DTO 手写镜像（FRONTEND_TECH_DESIGN §7；codegen 后替换）。
 * 字段一律 snake_case 透传，不做 camel 转换。
 */

// ---------------------------------------------------------------------------
// 错误码闭集（api_spec §0.1 / §8；INTERACTION_SPEC §0.2 闭集全覆盖）
// ---------------------------------------------------------------------------

export type ApiErrorCode =
  | "ValidationError"
  | "AuthFailed"
  | "NonceExpired"
  | "NonceReplay"
  | "ErrInsufficient"
  | "AssetNotEntitled"
  | "SkillNotOwned"
  | "AccountSuspended"
  | "ErrNotFound"
  | "IdentityConflict"
  | "EmailUnavailable"
  | "EmailVerificationRequired"
  | "EmailVerificationInvalid"
  | "EmailVerificationExpired"
  | "ForgeSessionClosed" // clarify 族，v0.2 范围闸外
  | "ClarifyTurnStale" // clarify 族，v0.2 范围闸外
  | "Gone" // clarify 族，v0.2 范围闸外
  | "AssetGone"
  | "ErrTokenBudgetExceeded"
  | "ErrAmountMismatch" // webhook 侧码，前端不触达（仅为闭集完整）
  | "TooManyActiveSessions"
  | "ForgeQueueSaturated"
  | "ProviderUnavailable"
  | "ObjectStoreUnavailable"
  | "ErrAmountSlotExhausted"
  | "ProductDelisted"
  | "SkillNotForged" // publish 守卫，v0.2 范围闸外
  | "DownloadPending" // 202：唯一以 code 形态出现的非错响应
  | "RecommendationUnavailable"; // P2 不部署

/** ValidationError 400 子码（api_spec §0.1） */
export type ValidationSubCode =
  | "INTENT_REQUIRED"
  | "INTENT_TOO_LONG"
  | "UPLOAD_NOT_SUPPORTED";

/** 客户端本地合成码（非 wire 闭集）：网络层错 / gateway 限流 429 无业务 code / 500 兜底 */
export type ClientErrorCode = "NetworkError" | "RateLimited" | "InternalError";

/** 统一错误响应形（api_spec §0） */
export interface ApiErrorBody {
  error: { code: string; message: string; detail?: unknown };
}

// ---------------------------------------------------------------------------
// 分页（api_spec §0.2 ✅O3）：cursor 是不透明令牌，客户端不得解析
// ---------------------------------------------------------------------------

export interface Page<T> {
  items: T[];
  cursor?: string;
}

// ---------------------------------------------------------------------------
// Auth（api_spec §1.1）
// ---------------------------------------------------------------------------

export interface AuthTokens {
  jwt: string;
  refresh: string;
  account_id?: string;
}

export interface EmailVerificationStart {
  masked_email: string;
  expires_in: number;
  resend_after: number;
}

export interface WalletChallenge {
  nonce: string;
  /** 服务端构造的规范签名消息（域名 + 地址 + nonce + 过期时间），EVM 链 personal_sign 的签名载荷 */
  message: string;
  expires_at: string;
}

/** 钱包登录/绑定支持的链：tron=TronLink（P1 验签待补）；evm=MetaMask/币安钱包等 EIP-1193 注入 */
export type WalletChain = "tron" | "evm";

export interface BoundIdentity {
  provider: string;
  provider_uid: string;
  linked_at: string;
}

export interface Profile {
  account_id: string;
  status: string;
  identities: Array<{ provider: string; provider_uid: string; linked_at: string }>;
}

// ---------------------------------------------------------------------------
// Forge（api_spec §5；FORGE_DOMAIN_RESOLUTION R1/R7 闭集）
// ---------------------------------------------------------------------------

export type ForgeStatus =
  | "pending"
  | "queued"
  | "clarifying"
  | "forging"
  | "done"
  | "failed"
  | "rejected";

/** enum6（api_spec §5.2）；时间轴只消费前四个进行态 */
export type ForgePhase =
  | "clarifying"
  | "forging"
  | "auditing"
  | "documenting"
  | "done"
  | "failed";

/** fail_reason 闭集（FORGE_DOMAIN_RESOLUTION R7；前端对未知值走兜底行，INTERACTION §2.4） */
export type ForgeFailReason =
  | "ttl_release"
  | "pipeline_error"
  | "audit_failed"
  | "token_budget_exceeded"
  | "accept_timeout"
  | "enqueue_lost"
  | "escalate_abort"
  | "artifact_upload_failed"
  | "clarify_timeout"
  | "decompose_timeout"
  | (string & {});

/** steps[] 项 wire 形未在 api_spec 定稿（§5.2 forge_steps），按 codegen 收口前的宽松形透传 */
export interface ForgeStep {
  node?: string;
  phase?: string;
  state?: string;
  at?: string;
  [k: string]: unknown;
}

/** 待回答的澄清回合（forge-0008 §B）；仅 status=clarifying 时出现 */
export interface PendingClarify {
  turn_id: string;
  questions: string[];
  asked_at: string;
}

/** 一个独立交付的 SKILL 包（分解计划，forge_order_loop_spec §13.4）。
 * nail = 这些独立包的数量，不是包内部的 hidden_atomic 原子步。 */
export interface DecompositionPackage {
  title: string;
  responsibilities?: string[];
}

/** 当前包数对应的计费档位（500 预留单元数 + credits + 是否超上限） */
export interface DecompTier {
  count: number;
  units: number;
  credits: number;
  over_limit: boolean;
}

/** 选择闸（forge_order_loop_spec §13.4）：分解计划 N>每档包数时在计费前弹出，
 * 展示全部 N 个独立包 + 两个操作的档位数学（按当前档继续 / 勾选子集降档）。
 * 仅 status=clarifying 且分解计划 pending 时出现。 */
export interface PendingDecomposition {
  packages: DecompositionPackage[];
  proposed_count: number;
  /** 按当前档继续会计费的档位；over_limit=true 时 continue 被禁用，必须裁到 ≤max_packages */
  current_tier: DecompTier;
  packages_per_unit: number;
  max_units: number;
  max_packages: number;
  unit_credits: number;
}

/** 已结算（或待决）的分解决策回显（详情时间线用） */
export interface DecompositionView {
  packages: DecompositionPackage[];
  proposed_count: number;
  status: "pending" | "decided";
  selected_indices?: number[];
  billed_count?: number;
  billed_units?: number;
  credits?: number;
}

/** forge 附件摘要（forge-0008 §A）；JobView.attachments + 上传回执 */
export interface AttachmentView {
  id: string;
  filename: string;
  content_type: string;
  /** text=正文已喂流水线；binary=仅记元信息（LLM 不机读） */
  kind: "text" | "binary";
  size_bytes: number;
}

export interface ForgeJob {
  id: string;
  status: ForgeStatus;
  phase?: ForgePhase;
  steps: ForgeStep[];
  skill_id?: string;
  fail_reason?: ForgeFailReason;
  /** 用户提交的原始意图（JobView 回显，B-intent）；详情页展示用 */
  intent_brief?: string;
  /** 终态失败的实质说明（forge_order_loop_spec §A-2）：escalate→abort 时
   * 携带最后一次 earth critique 摘要，告诉站主"为什么没通过" */
  fail_detail?: string;
  /** 本次锻造持有的计费类型 free|paid（释放后仍保留）；失败文案据此条件化（B-1） */
  reservation_kind?: "free" | "paid";
  /** 预计等待（分钟级展示；wire 形以 codegen 为准） */
  estimated_wait?: number;
  /** 受理时刻（JobView wire 实有；已进行计时/步骤耗时基准 ✅R2-4） */
  created_at?: string;
  /** 待回答的澄清回合（forge-0008 §B）；status=clarifying 时驱动问答 UI */
  pending_clarify?: PendingClarify;
  /** 待决的分解选择闸（forge_order_loop_spec §13.4）；status=clarifying 且
   * 分解计划 N>每档包数时驱动选择闸 UI（与 pending_clarify 互斥出现） */
  pending_decomposition?: PendingDecomposition;
  /** 已决/待决的分解计划回显（时间线展示 N 个独立包 + 计费档位） */
  decomposition?: DecompositionView;
  /** 绑定到本次锻造的用户附件（forge-0008 §A） */
  attachments?: AttachmentView[];
}

/** POST /v1/forge → 202 */
export interface ForgeAccepted {
  forge_id: string;
  status: "queued";
}

/** POST /v1/forge/:id/abandon → 200 */
export interface AbandonResult {
  status: "rejected" | "failed";
}

/** GET /me/forge-jobs items（无意图摘要字段 ✅裁决 M3；brief_excerpt 为 P1 开口） */
export interface ForgeJobListItem {
  id: string;
  status: ForgeStatus;
  created_at: string;
  skill_id?: string;
}

// ---------------------------------------------------------------------------
// Commerce / Payment（api_spec §2；pay_info 统一形 ✅裁决 B1）
// ---------------------------------------------------------------------------

/** 新订单只允许人民币支付轨；历史链上 provider 只存在于服务端旧数据中。 */
export type Provider = "wechat_vmq";
/** @deprecated 仅用于旧订单读取、迁移 fixture 与退役提示。 */
export type LegacyProvider = "usdt_btcpay" | "usdt_bsc";
export type ProductKind = "credits_pack" | "nail_pack";
export type Currency = "CNY" | "USDT";
export type OrderStatus = "placed" | "paid" | "fulfilled" | "expired";

/**
 * pay_info 统一形（✅裁决 B1）：`pay_amount` = 用户应付精确额（CNY 轨 = V免签 reallyPrice；
 * USDT 轨 = base+δ，6dp）——应付额单源；`order.amount` = 商品标价（不含尾差）。
 */
export interface PayInfo {
  pay_amount: string;
  qr?: string;
  checkout_link?: string;
  is_auto?: 0 | 1;
  expires_at: string;
  /** @deprecated 历史链上订单只读兼容；新订单不得生成。 */
  address?: string;
  /** @deprecated 历史链上订单只读兼容；新订单不得生成。 */
  chain?: string;
}

export interface OrderSnapshot {
  kind: ProductKind;
  [k: string]: unknown;
}

export interface Order {
  order_no: string;
  status: OrderStatus;
  /** Money = decimal string（api_spec §0）；标价，不含尾差 */
  amount: string;
  currency: Currency;
  snapshot?: OrderSnapshot;
  /** status=placed 时透传（✅裁决 B1：硬刷新可恢复 QR/checkout_link） */
  pay_info?: PayInfo;
}

/** GET /me/orders items */
export interface OrderListItem {
  order_no: string;
  kind: ProductKind;
  status: OrderStatus;
  amount: string;
  at: string;
}

export interface Product {
  id: string;
  kind: ProductKind;
  price: string;
  currency: Currency;
  asset_ref?: string;
  grant_spec: unknown;
  purchasable: boolean;
}

/**
 * GET /v1/recharge/preview?amount=N（commerce；后端权威报价，前端不自算折扣）：
 * 自填充值金额 → 到账积分 + 命中折扣档 + 约可锻次数 + USDT 整数应付额。
 * credits 按人民币金额×折扣算，不受 USDT 取整影响（PRICING §0/§1/§4）。
 */
export interface RechargeQuote {
  /** 规范化人民币金额（2 位小数），如 "888.00" */
  amount_rmb: string;
  /** 到账积分（fen-credit） */
  credits: number;
  /** 命中的折扣档中文标签："原价" / "8折" / "6.5折" */
  discount_label: string;
  /** 约可锻次数（credits / 500） */
  forge_times: number;
  /** USDT 轨整数应付额 = floor(¥N / 6)；δ 尾数下单时由后端叠加 */
  usdt_amount: number;
}

// ---------------------------------------------------------------------------
// Wallet（api_spec §1.2/§7.1；credits = integer）
// ---------------------------------------------------------------------------

export interface Wallet {
  balance: number;
  reserved: number;
  available: number;
  free_forge_quota: number;
}

export interface LedgerEntry {
  delta: number;
  reason: string;
  ref_no: string;
  at: string;
}

// ---------------------------------------------------------------------------
// Skill / Library（api_spec §5/§7.1）
// ---------------------------------------------------------------------------

export type DocStatus = "pending" | "complete";

/** GET /me/skills items（list_price wire 补齐但 v0.2 不渲染 ✅裁决 C；doc_status 为开口#1 可选） */
export interface Skill {
  id: string;
  name: string;
  version: string;
  publish_state: string;
  list_price?: unknown;
  doc_status?: DocStatus;
  created_at: string;
}

export interface SkillManifest {
  name?: string;
  version?: string;
  [k: string]: unknown;
}

/** GET /me/skills/:id（✅裁决 M4：技能名/版本单源 = manifest jsonb） */
export interface SkillDetail {
  id: string;
  account_id?: string;
  name?: string;
  version?: string;
  manifest: SkillManifest;
  artifact_ref?: string;
  publish_state: string;
  doc_status?: DocStatus;
  bundle_state?: string;
  forge_job_id?: string;
  created_at?: string;
}

/** 资产分类闭集（skills_rename_assetize_spec §B） */
export type AssetCategory = "skill" | "dataset" | "prompt" | "doc" | "other";

/**
 * GET /me/library items：基础条目 + 资产化表单 enrich（LEFT JOIN asset_details）。
 * 表单字段缺省 = 该资产未资产化（如购买所得），前端回落 catalog 标题映射。
 */
export interface LibraryItem {
  asset_ref: string;
  granted_at: string;
  doc_status?: DocStatus;
  title?: string;
  summary?: string;
  category?: AssetCategory;
  tags?: string[];
  positioning?: string;
  source_skill_id?: string;
}

/**
 * nail 包内一个文件的真实清单项（后端 forgeworker buildManifest §11.3 单源：
 * path/bytes/sha256，mode/role 仅当 manifest 已带时透出）。
 */
export interface AssetFile {
  path: string;
  bytes: number;
  sha256: string;
  mode?: string;
  role?: string;
}

/**
 * 资产内容物 manifest（/me/library/detail 透出）：files[] = 这颗钉逐个文件的
 * 真实清单。仅 nail 包资产返回；非 nail 包（成套文档包等）省略，前端回落到
 * catalog 标准化结构描述。
 */
export interface AssetManifest {
  files: AssetFile[];
}

/** GET /me/library/detail + 资产化回执（skills_rename_assetize_spec §B） */
export interface AssetDetail {
  asset_ref: string;
  title?: string;
  summary?: string;
  category?: AssetCategory;
  tags: string[];
  positioning?: string;
  source_skill_id?: string;
  granted_at: string;
  updated_at?: string;
  /** 真实逐文件清单（nail 包资产）；缺省 → 回落标准化结构描述 */
  manifest?: AssetManifest;
}

/** POST /me/skills/:id/assetize 表单（资产详情录入） */
export interface AssetizeInput {
  title: string;
  summary?: string;
  category?: AssetCategory;
  tags?: string[];
  positioning?: string;
}

/** POST /me/skills/:id/rename → 200 */
export interface RenameSkillResult {
  id: string;
  name: string;
  version: string;
}

// ---------------------------------------------------------------------------
// 用户反馈（admin_console_spec §3 A1/U1/U2）
// ---------------------------------------------------------------------------

export type FeedbackCategory =
  | "general"
  | "bug"
  | "billing"
  | "feature"
  | "abuse";

export type FeedbackStatus = "new" | "triaged" | "resolved";

/** 用户侧投影（U1/U2）：reply 映射自 admin_note，站主未回复时整字段缺省 */
export interface FeedbackItem {
  id: string;
  category: FeedbackCategory;
  content: string;
  status: FeedbackStatus;
  reply?: string;
  created_at: string;
  updated_at: string;
}

/** POST /v1/feedback → 201 */
export interface FeedbackCreated {
  feedback_id: string;
  status: FeedbackStatus;
  created_at: string;
}

// ---------------------------------------------------------------------------
// 下载（api_spec §4/§7.2）
// ---------------------------------------------------------------------------

export interface SignedUrl {
  signed_url: string;
  expires_at: string;
}

// ---------------------------------------------------------------------------
// Dashboard（api_spec §7.1；degraded wire 形为开口#4——数据键缺失 = 分区灰显）
// ---------------------------------------------------------------------------

export interface Dashboard {
  wallet?: { balance: number; available: number };
  recent_jobs?: ForgeJobListItem[];
  recent_orders?: OrderListItem[];
  library_count?: number;
}

// ---------------------------------------------------------------------------
// windborne-mcp 自托管二进制分发（mcp_access_spec §9）
// GET /v1/mcp/releases/manifest.json — 公开、同源，发布管线产物
// ---------------------------------------------------------------------------

export interface McpReleasePlatform {
  os: string;
  arch: string;
  filename: string;
  sha256: string;
  size: number;
}

export interface McpReleaseManifest {
  version: string;
  built_at: string;
  platforms: McpReleasePlatform[];
}
