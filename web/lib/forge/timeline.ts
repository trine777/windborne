/**
 * 锻造时间轴六节点常量表（UX_DESIGN §1.5 / INTERACTION_SPEC §2.3 ✅裁决 M1·全站唯一版；
 * 2026-06-11 换肤裁决 K5：五器官色退役——已完成=navy 实心、当前=accent 实心+opacity 脉动、
 * 未到=line 空心；器官色映射降级为「P2 暗色主题备选」（UX_DESIGN 文末登记）。
 * 组件层从本表读取，禁止散写。
 */
import type { ForgePhase, ForgeStatus } from "@/lib/api/types";

export type TimelineNodeId =
  | "queue"
  | "parse"
  | "forge"
  | "audit"
  | "document"
  | "settle";

export interface TimelineNode {
  /** 节点序（1-6） */
  index: 1 | 2 | 3 | 4 | 5 | 6;
  id: TimelineNodeId;
  /** 对用户展示名（UX §1.5） */
  label: string;
  /** 节点活跃文案（INTERACTION §2.3） */
  activeText: string;
  /** 锻造域（SYSTEM_DESIGN ①）；排队未入域 = null */
  domain: "wind" | "fire" | "earth" | "water" | "void" | null;
}

export const TIMELINE_NODES: readonly TimelineNode[] = [
  { index: 1, id: "queue", label: "排队", activeText: "排队中", domain: null },
  { index: 2, id: "parse", label: "解析", activeText: "解析意图", domain: "wind" },
  { index: 3, id: "forge", label: "锻造", activeText: "锻造中", domain: "fire" },
  { index: 4, id: "audit", label: "审查", activeText: "质量审查", domain: "earth" },
  {
    index: 5,
    id: "document",
    label: "成文",
    activeText: "生成文档",
    domain: "water",
  },
  { index: 6, id: "settle", label: "沉淀", activeText: "沉淀", domain: "void" },
] as const;

/** K5 节点状态色（全站唯一来源；--ws-* token 逐字引用） */
export const NODE_DONE_COLOR = "var(--ws-navy)"; // 已完成 = navy 实心
export const NODE_ACTIVE_COLOR = "var(--ws-accent)"; // 当前 = accent 实心 + opacity 脉动
export const NODE_TODO_COLOR = "var(--ws-line)"; // 未到 = line 空心

/** phase → 节点序（enum6 进行态对位） */
const PHASE_NODE: Partial<Record<ForgePhase, number>> = {
  clarifying: 2,
  forging: 3,
  auditing: 4,
  documenting: 5,
};

export const TERMINAL_STATUSES: ReadonlySet<ForgeStatus> = new Set([
  "done",
  "failed",
  "rejected",
]);

/** steps[] 行的最小形（node/phase 透传）；与 api/types ForgeStep 结构兼容。 */
type StepLike = { node?: string; phase?: string };

/**
 * 单个 step 的 node/phase → 六节点序（1-6），无法对位返回 0。
 * 复用 domain 五器官对位（fire→3 / earth→4 / wind→2 / water→5 / void→6）+
 * engrave 归「成文」段；其余辅助节点（materials/clarify/confirm/decompose/
 * reserve/lint…）回落 step.phase → PHASE_NODE。
 */
function stepCoarseIndex(node?: string, phase?: string): number {
  if (node) {
    const byDomain = TIMELINE_NODES.find((n) => n.domain === node);
    if (byDomain) return byDomain.index;
    if (node === "engrave") return 5; // 铭刻落档 → 成文段
  }
  return (phase && PHASE_NODE[phase as ForgePhase]) || 0;
}

/**
 * steps[] 已抵达的最远六节点序（单调，1-6；空/无法对位返回 0）。
 * 进度条单调化的依据——fire↔earth 回炉（R5/MaxReforge）时 worker 把 phase
 * 退回 forging，但既然已审查过，进度条就不该从「审查」退回「锻造」。
 */
export function reachedNodeIndex(steps?: ReadonlyArray<StepLike>): number {
  if (!steps) return 0;
  let max = 0;
  for (const s of steps) {
    const idx = stepCoarseIndex(s.node, s.phase);
    if (idx > max) max = idx;
  }
  return max;
}

/**
 * 当前活跃节点序：
 * - pending/queued → 1（✅裁决 C：pending 按 queued 同等处理）
 * - forging → 按 phase 对位（缺省回 2，等 worker 首个 phase 回调）
 * - done → 6（沉淀为旁路收尾：status=done 即解锁下载 CTA，动画不阻塞 ✅裁决 M1）
 * - failed/rejected → null（终态静止——风停了，只留语义色）
 */
export function activeNodeIndex(
  status: ForgeStatus,
  phase?: ForgePhase,
  steps?: ReadonlyArray<StepLike>,
): number | null {
  switch (status) {
    case "pending":
    case "queued":
      return 1;
    case "clarifying":
      // 澄清发生在解析节点（wind 后、进火前）：停在解析节点等待用户回答。
      return 2;
    case "forging": {
      // 单调化：fire↔earth 回炉（R5）时 worker 把 phase 退回 forging，进度条不应
      // 从「审查」倒退回「锻造」——取「当前 phase 节点」与「steps 已抵达最远节点」较大者。
      const cur = (phase && PHASE_NODE[phase]) || 2;
      return Math.max(cur, reachedNodeIndex(steps));
    }
    case "done":
      return 6;
    case "failed":
    case "rejected":
      return null;
  }
}

export type NodeVisualState = "done" | "active" | "todo";

/** 单节点视觉态（INTERACTION §2.3 节点视觉规则） */
export function nodeVisualState(
  node: TimelineNode,
  status: ForgeStatus,
  phase?: ForgePhase,
  steps?: ReadonlyArray<StepLike>,
): NodeVisualState {
  if (status === "done") return "done"; // 六点全亮静止
  const active = activeNodeIndex(status, phase, steps);
  if (active === null) {
    // failed/rejected：已到达段静止实心，其余 todo（无任何动效）。
    // 单调：含 steps 已抵达最远节点，回炉后失败也不让进度倒退。
    const reached = Math.max((phase && PHASE_NODE[phase]) || 1, reachedNodeIndex(steps));
    return node.index <= reached ? "done" : "todo";
  }
  if (node.index < active) return "done";
  if (node.index === active) return "active";
  return "todo";
}

/**
 * 历史炉次/列表的状态 chip（UX §3.3；R1.5-F3 裁决：状态展示全站中文，enum 仅 wire）。
 * 注：/me/forge-jobs 列表项无 phase（开口#2 brief_excerpt 同源），
 * 进行中以 accent 表达（K5 当前态色）；终态语义色静止。
 */
export function statusChip(status: ForgeStatus): {
  label: string;
  color: string;
  pulse: boolean;
} {
  switch (status) {
    case "pending":
    case "queued":
      return { label: "排队中", color: "var(--ws-ink-faint)", pulse: true };
    case "clarifying":
      return { label: "待澄清", color: "var(--ws-warning)", pulse: true };
    case "forging":
      return { label: "锻造中", color: "var(--ws-accent)", pulse: true };
    case "done":
      return { label: "已锻成", color: "var(--ws-success)", pulse: false };
    case "failed":
      return { label: "失败", color: "var(--ws-error)", pulse: false };
    case "rejected":
      return { label: "已取消", color: "var(--ws-error)", pulse: false };
  }
}

// ---------------------------------------------------------------------------
// steps[] 行展示映射（M7：node/phase → 中文节点名，state → 中文态；未知值跳过不渲染）
// ---------------------------------------------------------------------------

/**
 * phase enum → 节点名（PHASE_NODE 对位复用）；node id → 节点名（六节点表）。
 * R2 联调实测 wire node 词表 = wind|reserve|fire|earth|engrave|water|void|escalate
 * （backend/internal/nailforge/domain.go）：五域名经 domain 对位映射；
 * reserve/engrave/escalate 等辅助节点返回 null，由调用方回落 step.phase。
 */
export function stepNodeLabel(value?: string): string | null {
  if (!value) return null;
  const byId = TIMELINE_NODES.find((n) => n.id === value);
  if (byId) return byId.label;
  const byDomain = TIMELINE_NODES.find((n) => n.domain === value);
  if (byDomain) return byDomain.label;
  const idx = PHASE_NODE[value as ForgePhase];
  if (idx) return TIMELINE_NODES[idx - 1].label;
  return null;
}

/** step.state → 中文展示（R1.5-F3 同源：未知值不渲染该段） */
export const STEP_STATE_TEXT: Record<string, string> = {
  started: "进行中",
  ok: "完成",
  error: "出错",
};

/**
 * 流水节点逐节点中文标签 + 一句简述（站主线上反馈：步骤流以前对 wire 的
 * 12 个节点只认 domain 五器官，wind/materials/confirm 都落在 phase=clarifying
 * 上而坍缩成同一句「解析」——站主看不出每步在做什么）。
 * 这里给每个 wire 节点一个有意义的展示文案；StepLog 优先按 node 命中本表，
 * 命中不了再回落 stepNodeLabel(node/phase) 的粗粒度六节点名（无简述）。
 * wire 节点闭集见 backend/internal/nailforge/domain.go（NodeWind…NodeFailRelease）。
 * 文案面向用户、不泄露内部实现：不出现 RAG/LLM/token/commit 等字样。
 */
export const STEP_NODE_DETAIL: Record<string, { label: string; brief: string }> = {
  wind: { label: "解析意图", brief: "梳理你的需求，规划锻造方案" },
  materials: { label: "取原料", brief: "从原料场检索相关素材" },
  clarify: { label: "等待澄清", brief: "需要你补充一点信息再继续" },
  confirm: { label: "确认方案", brief: "核定方案并判断原料是否充分" },
  decompose: { label: "拆分技能包", brief: "把意图拆成可独立交付的技能包并核定计费档位" },
  reserve: { label: "预留额度", brief: "锁定本次锻造所需额度" },
  fire: { label: "锻造成型", brief: "依据原料锻造技能内容" },
  lint: { label: "结构校验", brief: "检查符号图例与文件完整性" },
  earth: { label: "质量审查", brief: "审查内容是否合规达标" },
  engrave: { label: "铭刻落档", brief: "封装技能包并归档" },
  water: { label: "撰写说明", brief: "生成面向人的使用文档" },
  void: { label: "沉淀收尾", brief: "结束前的收尾沉淀" },
  escalate: { label: "复核裁夺", brief: "多次未达标，转交人工裁夺" },
};

/**
 * 步骤行展示（label + 可选简述）：先按细粒度节点表命中（每个 wire 节点独立
 * 文案，解决坍缩成「解析」），命中不了回落粗粒度六节点名（node→domain/id、
 * 再 phase），仍无则返回 null 由调用方跳过该行。fail_release 等无映射节点
 * 维持「跳过」语义（终态由失败/取消面板单独承载文案）。
 */
export function stepNodeView(
  node?: string,
  phase?: string,
): { label: string; brief?: string } | null {
  if (node && STEP_NODE_DETAIL[node]) return STEP_NODE_DETAIL[node];
  const label = stepNodeLabel(node) ?? stepNodeLabel(phase);
  return label ? { label } : null;
}

// ---------------------------------------------------------------------------
// 步骤流时间工具（✅R2-4 步骤流升级：steps[].at / created_at 推导，单源禁散写）
// ---------------------------------------------------------------------------

const pad2 = (n: number) => String(n).padStart(2, "0");

/** ISO → 本地 "HH:mm:ss"（步骤流时戳列）；不可解析返回 null */
export function stepClock(iso?: string): string | null {
  if (!iso) return null;
  const t = new Date(iso);
  if (Number.isNaN(t.getTime())) return null;
  return `${pad2(t.getHours())}:${pad2(t.getMinutes())}:${pad2(t.getSeconds())}`;
}

/** 步间耗时紧凑形："<1s" / "42s" / "3m12s" / "1h02m"；负值/NaN 返回 null */
export function stepDuration(ms: number): string | null {
  if (!Number.isFinite(ms) || ms < 0) return null;
  const s = Math.round(ms / 1000);
  if (s < 1) return "<1s";
  if (s < 60) return `${s}s`;
  const m = Math.floor(s / 60);
  const rs = s % 60;
  if (m < 60) return rs > 0 ? `${m}m${pad2(rs)}s` : `${m}m`;
  const h = Math.floor(m / 60);
  return `${h}h${pad2(m % 60)}m`;
}

/** 已进行计时钟形："mm:ss"，满小时 "h:mm:ss"（跳动行/头部计时共用） */
export function elapsedClock(ms: number): string {
  const s = Math.max(0, Math.floor(ms / 1000));
  const h = Math.floor(s / 3600);
  const m = Math.floor((s % 3600) / 60);
  const sec = s % 60;
  return h > 0 ? `${h}:${pad2(m)}:${pad2(sec)}` : `${pad2(m)}:${pad2(sec)}`;
}

/** fail_reason 8 值文案表（INTERACTION §2.4；FORGE_DOMAIN_RESOLUTION 闭集，未知值走兜底） */
export const FAIL_REASON_TEXT: Record<string, string> = {
  ttl_release: "锻造超时已终止",
  pipeline_error: "锻造执行出现异常",
  audit_failed: "质量审查未通过，本次锻造未达交付标准",
  token_budget_exceeded: "锻造规模超出预算被终止",
  accept_timeout: "受理超时，任务未能开始",
  enqueue_lost: "任务投递失败",
  escalate_abort: "锻造需要人工裁夺而中止",
  artifact_upload_failed: "产物保存失败",
  // R3 受控扩集（forge_order_loop_spec §8.3：confirm 监工驳回，均零扣费）
  insufficient_materials: "原料不足，本次锻造未进火——补充相关原料后可重新锻造",
  plan_rejected: "锻造计划未通过确认，本次未进火——调整意图后可重新锻造",
  // forge-0008 §B：澄清超时未回答，预留已释放零扣费
  clarify_timeout: "澄清问题超时未回答，本次锻造已取消——未扣费",
  // forge_order_loop_spec §13.4：分解选择闸超时未确认，预留已释放零扣费
  decompose_timeout: "锻造范围确认超时未操作，本次锻造已取消——未扣费",
};

export const FAIL_REASON_FALLBACK = "锻造未能完成";

export function failReasonText(reason?: string): string {
  if (!reason) return FAIL_REASON_FALLBACK;
  return FAIL_REASON_TEXT[reason] ?? FAIL_REASON_FALLBACK;
}
