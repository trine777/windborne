/**
 * 锻造时间轴（UX §3.4 / INTERACTION §2.3 · 2026-06-11 换肤裁决 K5）：
 * 六节点单色体系——已完成 = navy 实心 + navy hairline 连线；
 * 当前 = accent 实心 + opacity 脉动（辉光体系退役）+ 活跃段 accent hairline 流动；
 * 未到 = line 空心 + line 连线。节点名 = mono kicker 风格。
 * 常量一律取自 lib/forge/timeline.ts（✅裁决 M1 全站唯一版，禁散写）。
 * 终态静止：failed/rejected 即刻静止；done 由沉淀节点播放一次收尾补完动画
 * （✅裁决 M1，不阻塞下载 CTA）后六点全亮静止。
 */
"use client";

import * as React from "react";
import type { ForgeJob } from "@/lib/api/types";
import {
  TIMELINE_NODES,
  NODE_DONE_COLOR,
  NODE_ACTIVE_COLOR,
  NODE_TODO_COLOR,
  nodeVisualState,
  activeNodeIndex,
} from "@/lib/forge/timeline";
import { useT } from "@/lib/i18n/provider";

/** 沉淀收尾补完动画时长（一次性，之后终态静止——K4） */
const SETTLE_ANIMATION_MS = 1_600;

export function PhaseTimeline({ job }: { job: ForgeJob }) {
  const t = useT();
  // done 收尾：沉淀节点短暂 active（accent 脉动 + 活跃段流动）→ 静止全亮
  const [settled, setSettled] = React.useState(false);
  React.useEffect(() => {
    if (job.status !== "done") {
      setSettled(false);
      return;
    }
    const t = setTimeout(() => setSettled(true), SETTLE_ANIMATION_MS);
    return () => clearTimeout(t);
  }, [job.status]);

  const settling = job.status === "done" && !settled;
  const active = settling ? 6 : job.status === "done" ? null : activeNodeIndex(job.status, job.phase, job.steps);

  // L12：节点行整体作一张「进度图」语义化（内部圆点/连线为装饰）。
  // 节点 label 取自 timeline.ts 数据（现为字典 key，多处共用，本任务范围外不改其结构）——
  // 渲染处经 t() 取词。
  const timelineLabel = t("forge.timelineLabel", {
    nodes: TIMELINE_NODES.map((n) => t(n.label)).join("→"),
    current: active ? t(TIMELINE_NODES[active - 1].label) : t("forge.timelineEnded"),
  });

  return (
    <div className="w-full">
      {/* F1：dot 行与标签分层——connector 与 dot 同高（h-2.5）行内垂直居中，
          连线穿过圆点圆心（DOM 结构对中，无魔法 margin） */}
      <div className="flex w-full items-start" role="img" aria-label={timelineLabel}>
        {TIMELINE_NODES.map((node, i) => {
          const baseState = nodeVisualState(node, job.status, job.phase, job.steps);
          // done 收尾窗口内沉淀节点临时呈当前态（✅裁决 M1 收尾补完动画）
          const state = settling && node.index === 6 ? "active" : baseState;
          const isActive = state === "active";

          const dotStyle: React.CSSProperties =
            state === "todo"
              ? {
                  backgroundColor: "transparent",
                  border: `1px solid ${NODE_TODO_COLOR}`,
                }
              : {
                  backgroundColor: isActive ? NODE_ACTIVE_COLOR : NODE_DONE_COLOR,
                };

          // 连线：到当前活跃节点的一段 = accent hairline 流动；已完成段 = navy；未到段 = line
          const connector =
            i === 0 ? null : (
              <div className="flex h-2.5 flex-1 items-center" aria-hidden>
                {active !== null && node.index === active ? (
                  <div className="ws-windbar w-full" />
                ) : state === "done" ? (
                  <div
                    className="h-px w-full"
                    style={{ backgroundColor: NODE_DONE_COLOR }}
                  />
                ) : (
                  <div
                    className="h-px w-full"
                    style={{ backgroundColor: NODE_TODO_COLOR }}
                  />
                )}
              </div>
            );

          return (
            <React.Fragment key={node.id}>
              {connector}
              <div className="flex flex-col items-center gap-2 px-1">
                <span
                  className={`block h-2.5 w-2.5 rounded-full ${isActive ? "ws-pulse" : ""}`}
                  style={dotStyle}
                  aria-hidden
                />
                <span
                  className="ws-kicker"
                  style={{
                    color:
                      state === "todo"
                        ? "var(--ws-ink-faint)"
                        : isActive
                          ? NODE_ACTIVE_COLOR
                          : NODE_DONE_COLOR,
                  }}
                >
                  {t(node.label)}
                </span>
              </div>
            </React.Fragment>
          );
        })}
      </div>
      {/* steps[] 流水已升级为独立 StepLog 组件（✅R2-4：Actions 式步骤流 +
          耗时推导），由进度页在时间轴下方渲染；本组件收窄为纯六点概览。 */}
    </div>
  );
}
