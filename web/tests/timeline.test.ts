/**
 * C5：timeline.ts 六节点映射快照（ACCEPTANCE C5 / INTERACTION §2.3 / ✅裁决 M1·K5）。
 * status/phase → 活跃节点 index + 六节点视觉态矩阵 + chip + fail_reason 文案。
 */
import { describe, expect, it } from "vitest";
import type { ForgePhase, ForgeStatus } from "@/lib/api/types";
import {
  activeNodeIndex,
  elapsedClock,
  FAIL_REASON_FALLBACK,
  FAIL_REASON_TEXT,
  failReasonText,
  NODE_ACTIVE_COLOR,
  NODE_DONE_COLOR,
  NODE_TODO_COLOR,
  nodeVisualState,
  reachedNodeIndex,
  statusChip,
  stepClock,
  stepDuration,
  TIMELINE_NODES,
} from "@/lib/forge/timeline";

/** 测试用恒等取词：返回 key 路径本身，便于断言「映射到哪个 key」（文案归 i18n 字典覆盖） */
const t = (path: string): string => path;

const STATUSES: ForgeStatus[] = [
  "pending",
  "queued",
  "clarifying",
  "forging",
  "done",
  "failed",
  "rejected",
];
const PHASES: Array<ForgePhase | undefined> = [
  undefined,
  "clarifying",
  "forging",
  "auditing",
  "documenting",
];

describe("C5 timeline 六节点映射", () => {
  it("六节点常量表形状（index/id/label/domain）", () => {
    expect(TIMELINE_NODES).toHaveLength(6);
    expect(TIMELINE_NODES.map((n) => [n.index, n.id, n.label, n.domain])).toMatchSnapshot();
  });

  it("K5 状态色 token 字面（全站唯一来源）", () => {
    expect({ NODE_DONE_COLOR, NODE_ACTIVE_COLOR, NODE_TODO_COLOR }).toEqual({
      NODE_DONE_COLOR: "var(--ws-navy)",
      NODE_ACTIVE_COLOR: "var(--ws-accent)",
      NODE_TODO_COLOR: "var(--ws-line)",
    });
  });

  it("status×phase → 活跃节点 index + 六节点视觉态 全矩阵快照", () => {
    const matrix: Record<string, unknown> = {};
    for (const status of STATUSES) {
      for (const phase of PHASES) {
        const key = `${status}${phase ? `/${phase}` : ""}`;
        matrix[key] = {
          active: activeNodeIndex(status, phase),
          nodes: TIMELINE_NODES.map((n) => nodeVisualState(n, status, phase)),
        };
      }
    }
    expect(matrix).toMatchSnapshot();
  });

  it("关键锚点（规格逐字）：pending/queued→1、forging 缺 phase→2、done→6、终态→null", () => {
    expect(activeNodeIndex("pending")).toBe(1);
    expect(activeNodeIndex("queued")).toBe(1);
    expect(activeNodeIndex("forging")).toBe(2);
    expect(activeNodeIndex("forging", "documenting")).toBe(5);
    expect(activeNodeIndex("done")).toBe(6);
    expect(activeNodeIndex("failed", "auditing")).toBeNull();
    expect(activeNodeIndex("rejected")).toBeNull();
    // done = 六点全亮静止
    expect(
      TIMELINE_NODES.map((n) => nodeVisualState(n, "done", "done" as ForgePhase)),
    ).toEqual(["done", "done", "done", "done", "done", "done"]);
    // failed@auditing：已到达段静止实心（1-4），其余 todo
    expect(TIMELINE_NODES.map((n) => nodeVisualState(n, "failed", "auditing"))).toEqual([
      "done",
      "done",
      "done",
      "done",
      "todo",
      "todo",
    ]);
  });

  it("fire↔earth 回炉进度条单调：审查后重炼不退回锻造（站主线上反馈）", () => {
    // 回炉链：…fire(进火)→earth(审查)→fire(重炼,phase 退回 forging)
    const reforgeSteps = [
      { node: "wind" },
      { node: "materials" },
      { node: "confirm", phase: "clarifying" },
      { node: "reserve" },
      { node: "fire" },
      { node: "earth" },
      { node: "fire" }, // 第二次进火，worker phase 退回 forging
    ];
    // steps 已抵达最远 = 审查(4)
    expect(reachedNodeIndex(reforgeSteps)).toBe(4);
    // 不传 steps（向后兼容）：仍按瞬时 phase = 锻造(3)
    expect(activeNodeIndex("forging", "forging")).toBe(3);
    // 传 steps：单调 max → 审查(4)，不从审查退回锻造
    expect(activeNodeIndex("forging", "forging", reforgeSteps)).toBe(4);
    // 进度条视觉：锻造(3)=done、审查(4)=active、其后 todo
    expect(
      TIMELINE_NODES.map((n) => nodeVisualState(n, "forging", "forging", reforgeSteps)),
    ).toEqual(["done", "done", "done", "active", "todo", "todo"]);
    // 失败态也单调：回炉后 audit_failed 不让进度退回锻造（审查段已点亮）
    expect(
      TIMELINE_NODES.map((n) => nodeVisualState(n, "failed", "forging", reforgeSteps)),
    ).toEqual(["done", "done", "done", "done", "todo", "todo"]);
    // 空 steps / 未对位节点：reachedNodeIndex 返 0，行为不变
    expect(reachedNodeIndex(undefined)).toBe(0);
    expect(reachedNodeIndex([{ node: "unknown_node" }])).toBe(0);
  });

  it("statusChip 六态快照", () => {
    expect(
      Object.fromEntries(STATUSES.map((s) => [s, statusChip(s)])),
    ).toMatchSnapshot();
  });

  it("fail_reason 12 值文案（R3 扩 confirm 驳回两值 + forge-0008 澄清超时 + 分解闸超时）+ 未知值/缺省兜底", () => {
    expect(Object.keys(FAIL_REASON_TEXT)).toHaveLength(12);
    expect(FAIL_REASON_TEXT).toMatchSnapshot();
    // reason → 字典 key（恒等 t 返回 key 路径；文案校验归 i18n 字典）
    expect(failReasonText(t, "audit_failed")).toBe("forge.failAuditFailed");
    expect(failReasonText(t, "insufficient_materials")).toBe(
      "forge.failInsufficientMaterials",
    );
    expect(failReasonText(t, "plan_rejected")).toBe("forge.failPlanRejected");
    expect(failReasonText(t, "clarify_timeout")).toBe("forge.failClarifyTimeout");
    expect(failReasonText(t, "decompose_timeout")).toBe("forge.failDecomposeTimeout");
    expect(failReasonText(t, "some_future_reason")).toBe(FAIL_REASON_FALLBACK);
    expect(failReasonText(t, undefined)).toBe(FAIL_REASON_FALLBACK);
  });

  // ✅R2-4：步骤流时间工具（StepLog 单源）
  it("stepDuration 紧凑形：<1s/秒/分/时 + 非法值 null", () => {
    expect(stepDuration(300)).toBe("<1s");
    expect(stepDuration(42_000)).toBe("42s");
    expect(stepDuration(192_000)).toBe("3m12s");
    expect(stepDuration(180_000)).toBe("3m");
    expect(stepDuration(3_720_000)).toBe("1h02m");
    expect(stepDuration(-1)).toBeNull();
    expect(stepDuration(Number.NaN)).toBeNull();
  });

  it("elapsedClock 钟形：mm:ss，满小时 h:mm:ss，负值钉 00:00", () => {
    expect(elapsedClock(0)).toBe("00:00");
    expect(elapsedClock(83_000)).toBe("01:23");
    expect(elapsedClock(3_661_000)).toBe("1:01:01");
    expect(elapsedClock(-5_000)).toBe("00:00");
  });

  it("stepClock：ISO → 本地 HH:mm:ss；不可解析 null", () => {
    expect(stepClock("2026-06-12T00:00:00Z")).toMatch(/^\d{2}:\d{2}:\d{2}$/);
    expect(stepClock("not-a-date")).toBeNull();
    expect(stepClock(undefined)).toBeNull();
  });
});
