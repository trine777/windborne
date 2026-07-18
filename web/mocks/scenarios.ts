/**
 * Mock 场景注入器（ACCEPTANCE D2）：模块级内存 store + 场景开关。
 *
 * 开关三入口（优先级从低到高）：
 *   1. 默认值（DEFAULT_SCENARIO）
 *   2. localStorage["wb_mock"]（JSON，持久跨刷新）
 *   3. URL 参数 ?mock=key:value,key:value（一次性，启动时合并并回写 localStorage）
 * 编程接口：worker 启动后挂 window.__wbMock = { get, set, reset, expireAccess }；
 * 单测/验收可直接 import { mockStore, setScenario } 操作。用法见 web/README.md。
 *
 * 时间线推进一律「惰性时间计算」（读时按 created_at + 配置时长推导状态，无定时器）：
 *   - forge: queued →(queue_ms)→ forging[clarifying→forging→auditing→documenting 每相 phase_ms]
 *            → done | failed(reason) （scenario.forge_outcome 可配）
 *   - order: placed →(paid_after_ms)→ paid →(fulfilled_after_ms)→ fulfilled；或 expired
 *   - download: 按 asset_ref 的尝试序列（"202"|"200"|"403"|"410"|"503"）逐次出牌
 */
import {
  assetDetailsFixture,
  dashboardFixture,
  forgeJobsFixture,
  ledgerFixture,
  libraryFixture,
  ordersFixture,
  PRODUCT_CREDITS,
  productsFixture,
  skillDetailsFixture,
  skillsFixture,
  walletFixture,
} from "./fixtures";
import type {
  AssetDetail,
  ForgeJobListItem,
  LedgerEntry,
  LibraryItem,
  OrderListItem,
  PayInfo,
  LegacyProvider,
  Provider,
  Skill,
  SkillDetail,
  Wallet,
} from "@/lib/api/types";

// ---------------------------------------------------------------------------
// 场景配置
// ---------------------------------------------------------------------------

export type ForgeOutcome =
  | "done"
  | `failed:${string}` // failed:audit_failed 等 8 值 fail_reason
  | "rejected";

export type DownloadStep = "202" | "200" | "403" | "410" | "503";

export interface Scenario {
  /** 锻造终局（默认 done）；failed:<fail_reason> 走 8 值文案 */
  forge_outcome: ForgeOutcome;
  /** 排队时长 ms（默认 3000） */
  forge_queue_ms: number;
  /** 每个 phase 时长 ms（默认 4000；四相 = clarifying/forging/auditing/documenting） */
  forge_phase_ms: number;
  /** POST /v1/forge 受理面强制错误：ok | insufficient(402) | budget(422) | sessions(429) | saturated(503) */
  forge_accept: "ok" | "insufficient" | "budget" | "sessions" | "saturated";
  /** 配额耗尽开关：true 时钱包 free_forge_quota 钉 0（D2「配额耗尽」） */
  quota_exhausted: boolean;

  /** placed→paid 时长 ms（默认 8000）；-1 = 永不（演示 expired 终态） */
  pay_paid_after_ms: number;
  /** paid→fulfilled 时长 ms（默认 4000）；-1 = 停在 paid（演示 10min 封顶） */
  pay_fulfilled_after_ms: number;
  /** 下单面强制错误：ok | provider(503 ProviderUnavailable) | slot(503 ErrAmountSlotExhausted) */
  order_create: "ok" | "provider" | "slot";

  /** 登录面：ok | fail(401 AuthFailed) | locked(423 对外仍 AuthFailed) | suspended(403) */
  login: "ok" | "fail" | "locked" | "suspended";

  /** 下载 7 态序列（按 asset_ref 覆写；"default" 为兜底）。序列耗尽后重复最后一项 */
  download: Record<string, DownloadStep[]>;

  /** dashboard 降级：要抹掉的键（如 ["recent_orders","library_count"]） */
  dashboard_missing: string[];
}

export const DEFAULT_SCENARIO: Scenario = {
  forge_outcome: "done",
  forge_queue_ms: 3_000,
  forge_phase_ms: 4_000,
  forge_accept: "ok",
  quota_exhausted: false,
  pay_paid_after_ms: 8_000,
  pay_fulfilled_after_ms: 4_000,
  order_create: "ok",
  login: "ok",
  download: {
    default: ["200"],
    // 资产库 fixture 自带演示位：grant 在途两轮 202 → 200
    asset_demo_pending: ["202", "202", "200"],
  },
  dashboard_missing: [],
};

const LS_KEY = "wb_mock";

let scenario: Scenario = structuredClone(DEFAULT_SCENARIO);

export function getScenario(): Scenario {
  return scenario;
}

/** 编程接口：合并改写场景（验收/单测用） */
export function setScenario(patch: Partial<Scenario>): Scenario {
  scenario = { ...scenario, ...patch, download: { ...scenario.download, ...patch.download } };
  persist();
  return scenario;
}

export function resetScenario(): Scenario {
  scenario = structuredClone(DEFAULT_SCENARIO);
  if (typeof window !== "undefined") window.localStorage.removeItem(LS_KEY);
  resetMockState();
  return scenario;
}

function persist(): void {
  if (typeof window === "undefined") return;
  try {
    window.localStorage.setItem(LS_KEY, JSON.stringify(scenario));
  } catch {
    /* 容量/隐私模式失败可忽略 */
  }
}

/**
 * URL 参数解析：?mock=forge_outcome:failed:audit_failed,login:fail,quota_exhausted:1
 * （value 内允许再出现冒号；数值/布尔自动转型；download 序列写法 download.asset_x:202.202.200）
 */
export function applyScenarioFromUrl(search: string): void {
  const mock = new URLSearchParams(search).get("mock");
  if (!mock) return;
  const patch: Record<string, unknown> = {};
  const download: Record<string, DownloadStep[]> = {};
  for (const pair of mock.split(",")) {
    const i = pair.indexOf(":");
    if (i < 0) continue;
    const key = pair.slice(0, i).trim();
    const raw = pair.slice(i + 1).trim();
    if (key.startsWith("download.")) {
      download[key.slice("download.".length)] = raw.split(".") as DownloadStep[];
      continue;
    }
    if (/^-?\d+$/.test(raw)) patch[key] = parseInt(raw, 10);
    else if (raw === "true" || raw === "1") patch[key] = true;
    else if (raw === "false" || raw === "0") patch[key] = false;
    else patch[key] = raw;
  }
  if (Object.keys(download).length) patch.download = download;
  setScenario(patch as Partial<Scenario>);
}

/** worker 启动时：localStorage 持久场景 → URL 一次性覆写 */
export function initScenariosFromEnvironment(): void {
  if (typeof window === "undefined") return;
  try {
    const saved = window.localStorage.getItem(LS_KEY);
    if (saved) scenario = { ...scenario, ...(JSON.parse(saved) as Partial<Scenario>) };
  } catch {
    /* 坏数据忽略 */
  }
  applyScenarioFromUrl(window.location.search);
}

// ---------------------------------------------------------------------------
// 内存 store（模块级；hard reload 即重置，fixture 种子兜底）
// ---------------------------------------------------------------------------

export interface MockForgeJob {
  id: string;
  intent_brief: string;
  accepted_at: number;
  /** 受理时快照场景（之后改场景不影响在途炉） */
  outcome: ForgeOutcome;
  queue_ms: number;
  phase_ms: number;
  /** 计费是否走首免（受理时快照） */
  free: boolean;
  /** abandon 落定的终态（优先于时间推导） */
  forced_terminal?: "rejected" | "failed";
  /** 终态结算是否已入账（commit/release 恰一次） */
  settled: boolean;
  idempotency_key?: string;
}

export interface MockOrder {
  order_no: string;
  product_id: string;
  kind: "credits_pack" | "nail_pack";
  provider: Provider | LegacyProvider;
  amount: string;
  currency: "CNY" | "USDT";
  placed_at: number;
  expires_at: number;
  paid_after_ms: number;
  fulfilled_after_ms: number;
  pay_info: PayInfo;
  fulfilled_settled: boolean;
  idempotency_key?: string;
}

interface MockState {
  wallet: Wallet;
  ledger: LedgerEntry[];
  forgeJobs: Map<string, MockForgeJob>;
  forgeHistory: ForgeJobListItem[];
  orders: Map<string, MockOrder>;
  orderHistory: OrderListItem[];
  skills: Skill[];
  skillDetails: Map<string, SkillDetail>;
  library: LibraryItem[];
  /** 资产详情读模型（asset_ref → 资产化表单），entitlement.asset_details 镜像 */
  assetDetails: Map<string, AssetDetail>;
  /** 下载尝试计数（asset_ref → 已出牌次数） */
  downloadAttempts: Map<string, number>;
  /** refresh 轮换：已消耗 token 集（重用 = 整族吊销）+ 整族吊销标记 */
  consumedRefresh: Set<string>;
  familyRevoked: boolean;
  /** 一次性强制 401（演示/触发单飞行轮换） */
  forceExpireOnce: boolean;
  seq: number;
}

function freshState(): MockState {
  return {
    wallet: { ...walletFixture },
    ledger: [...ledgerFixture],
    forgeJobs: new Map(),
    forgeHistory: [...forgeJobsFixture],
    orders: new Map(),
    orderHistory: [...ordersFixture],
    skills: [...skillsFixture],
    skillDetails: new Map(Object.entries(skillDetailsFixture)),
    library: [...libraryFixture],
    assetDetails: new Map(Object.entries(assetDetailsFixture)),
    downloadAttempts: new Map(),
    consumedRefresh: new Set(),
    familyRevoked: false,
    forceExpireOnce: false,
    seq: 0,
  };
}

export let mockStore: MockState = freshState();

export function resetMockState(): void {
  mockStore = freshState();
}

export function nextSeq(): number {
  return ++mockStore.seq;
}

// ---------------------------------------------------------------------------
// 惰性时间线推导
// ---------------------------------------------------------------------------

const PHASES = ["clarifying", "forging", "auditing", "documenting"] as const;

export interface ForgeView {
  status: "queued" | "forging" | "done" | "failed" | "rejected";
  phase?: (typeof PHASES)[number] | "done" | "failed";
  steps: Array<{ node: string; phase: string; state: string; at: string }>;
  fail_reason?: string;
  skill_id?: string;
  estimated_wait?: number;
}

/** 按 elapsed 推导炉次视图；终态首次到达时做钱包结算（恰一次） */
export function forgeView(job: MockForgeJob, now = Date.now()): ForgeView {
  if (job.forced_terminal) {
    settleForge(job, job.forced_terminal === "failed" ? "failed" : "rejected");
    return {
      status: job.forced_terminal,
      steps: [],
      fail_reason: job.forced_terminal === "failed" ? "escalate_abort" : undefined,
    };
  }
  const elapsed = now - job.accepted_at;
  if (elapsed < job.queue_ms) {
    return {
      status: "queued",
      steps: [],
      estimated_wait: Math.max(1, Math.ceil((job.queue_ms - elapsed) / 60_000)),
    };
  }
  const phaseElapsed = elapsed - job.queue_ms;
  const phaseIdx = Math.floor(phaseElapsed / job.phase_ms);
  const stepAt = (i: number) =>
    new Date(job.accepted_at + job.queue_ms + i * job.phase_ms).toISOString();
  if (phaseIdx < PHASES.length) {
    // failed 场景在 auditing 相提前出局（更贴近 audit_failed 真实时序）
    if (job.outcome.startsWith("failed:") && phaseIdx >= 2) {
      const reason = job.outcome.slice("failed:".length) || "pipeline_error";
      settleForge(job, "failed");
      return {
        status: "failed",
        phase: "failed",
        fail_reason: reason,
        steps: PHASES.slice(0, 3).map((p, i) => ({
          node: p,
          phase: p,
          state: i < 2 ? "ok" : "error",
          at: stepAt(i),
        })),
      };
    }
    return {
      status: "forging",
      phase: PHASES[phaseIdx],
      steps: PHASES.slice(0, phaseIdx).map((p, i) => ({
        node: p,
        phase: p,
        state: "ok",
        at: stepAt(i),
      })),
    };
  }
  // 走满四相
  if (job.outcome === "rejected") {
    settleForge(job, "rejected");
    return { status: "rejected", steps: [] };
  }
  if (job.outcome.startsWith("failed:")) {
    const reason = job.outcome.slice("failed:".length) || "pipeline_error";
    settleForge(job, "failed");
    return {
      status: "failed",
      phase: "failed",
      fail_reason: reason,
      steps: PHASES.map((p, i) => ({ node: p, phase: p, state: "ok", at: stepAt(i) })),
    };
  }
  settleForge(job, "done");
  return {
    status: "done",
    phase: "done",
    skill_id: skillIdForJob(job.id),
    steps: PHASES.map((p, i) => ({ node: p, phase: p, state: "ok", at: stepAt(i) })),
  };
}

export function skillIdForJob(forgeId: string): string {
  return `skill_of_${forgeId}`;
}

/** 终态结算恰一次：done=commit(扣 500/消耗首免+建 skill 行)；failed/rejected=release(全复原) */
function settleForge(job: MockForgeJob, terminal: "done" | "failed" | "rejected"): void {
  if (job.settled) return;
  job.settled = true;
  const w = mockStore.wallet;
  if (terminal === "done") {
    if (job.free) {
      w.free_forge_quota = Math.max(0, w.free_forge_quota - 1);
      mockStore.ledger.unshift({
        delta: 0,
        reason: "forge_commit_free",
        ref_no: job.id,
        at: new Date().toISOString(),
      });
    } else {
      w.reserved -= 500;
      w.balance -= 500;
      w.available = w.balance - w.reserved;
      mockStore.ledger.unshift({
        delta: -500,
        reason: "forge_commit",
        ref_no: job.id,
        at: new Date().toISOString(),
      });
    }
    const sid = skillIdForJob(job.id);
    const name = `forged-${job.id.slice(-6)}`;
    const created = new Date().toISOString();
    mockStore.skills.unshift({
      id: sid,
      name,
      version: "1.0.0",
      publish_state: "draft",
      doc_status: "pending",
      created_at: created,
    });
    mockStore.skillDetails.set(sid, {
      id: sid,
      account_id: "acc_mock_0001",
      manifest: { name, version: "1.0.0" },
      artifact_ref: `asset_${sid}`,
      publish_state: "draft",
      doc_status: "pending",
      bundle_state: "ready",
      forge_job_id: job.id,
      created_at: created,
    });
  } else if (!job.free) {
    // release：预留复原（首免 release-free 不动 quota）
    w.reserved -= 500;
    w.available = w.balance - w.reserved;
    mockStore.ledger.unshift({
      delta: 0,
      reason: "forge_release",
      ref_no: job.id,
      at: new Date().toISOString(),
    });
  }
  // 历史列表行翻终态
  const hist = mockStore.forgeHistory.find((h) => h.id === job.id);
  if (hist) {
    hist.status = terminal;
    if (terminal === "done") hist.skill_id = skillIdForJob(job.id);
  }
}

/** 订单状态惰性推导；fulfilled 首次到达时履约恰一次（credits 入账 / library 授权） */
export function orderStatus(
  o: MockOrder,
  now = Date.now(),
): "placed" | "paid" | "fulfilled" | "expired" {
  const elapsed = now - o.placed_at;
  const paidAt = o.paid_after_ms < 0 ? Infinity : o.paid_after_ms;
  if (elapsed < paidAt) {
    return now >= o.expires_at ? "expired" : "placed";
  }
  const fulfilledAt =
    o.fulfilled_after_ms < 0 ? Infinity : paidAt + o.fulfilled_after_ms;
  if (elapsed < fulfilledAt) return "paid";
  settleOrder(o);
  return "fulfilled";
}

function settleOrder(o: MockOrder): void {
  if (o.fulfilled_settled) return;
  o.fulfilled_settled = true;
  const w = mockStore.wallet;
  if (o.kind === "credits_pack") {
    const credits = PRODUCT_CREDITS[o.product_id] ?? 0;
    w.balance += credits;
    w.available = w.balance - w.reserved;
    mockStore.ledger.unshift({
      delta: credits,
      reason: "recharge",
      ref_no: o.order_no,
      at: new Date().toISOString(),
    });
  } else {
    const asset = productsFixture[o.product_id]?.asset_ref ?? "asset_nailpack_v1";
    if (!mockStore.library.some((l) => l.asset_ref === asset)) {
      mockStore.library.unshift({
        asset_ref: asset,
        granted_at: new Date().toISOString(),
        doc_status: "complete",
      });
    }
  }
  const hist = mockStore.orderHistory.find((h) => h.order_no === o.order_no);
  if (hist) hist.status = "fulfilled";
}

/** 下载场景出牌：按 asset_ref 取序列，第 n 次尝试取第 n 张（耗尽重复末张） */
export function nextDownloadStep(assetRef: string): DownloadStep {
  const seq =
    scenario.download[assetRef] ?? scenario.download.default ?? (["200"] as DownloadStep[]);
  const n = mockStore.downloadAttempts.get(assetRef) ?? 0;
  mockStore.downloadAttempts.set(assetRef, n + 1);
  return seq[Math.min(n, seq.length - 1)];
}

/** dashboard 按场景抹键（降级灰显演示） */
export function dashboardView(): Record<string, unknown> {
  const base: Record<string, unknown> = {
    ...dashboardFixture,
    wallet: {
      balance: mockStore.wallet.balance,
      available: mockStore.wallet.available,
    },
    recent_jobs: mockStore.forgeHistory.slice(0, 5),
    recent_orders: mockStore.orderHistory.slice(0, 5),
    library_count: mockStore.library.length,
  };
  for (const k of scenario.dashboard_missing) delete base[k];
  return base;
}

/** 钱包视图（quota_exhausted 开关钉 0） */
export function walletView(): Wallet {
  const w = mockStore.wallet;
  return scenario.quota_exhausted ? { ...w, free_forge_quota: 0 } : { ...w };
}

// ---------------------------------------------------------------------------
// window.__wbMock 控制面（编程接口，控制面板 UI 后置）
// ---------------------------------------------------------------------------

export interface WbMockControl {
  get: () => Scenario;
  set: (patch: Partial<Scenario>) => Scenario;
  reset: () => Scenario;
  /** 下一个受保护请求强制 401 一次（演示单飞行轮换重放） */
  expireAccess: () => void;
  /** 清内存 store（保留场景配置） */
  resetState: () => void;
}

declare global {
  interface Window {
    __wbMock?: WbMockControl;
  }
}

export function exposeMockControl(): void {
  if (typeof window === "undefined") return;
  window.__wbMock = {
    get: getScenario,
    set: setScenario,
    reset: resetScenario,
    expireAccess: () => {
      mockStore.forceExpireOnce = true;
    },
    resetState: resetMockState,
  };
}
