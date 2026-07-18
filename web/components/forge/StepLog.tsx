/**
 * 锻造步骤流（✅R2-4 · UX §3.4 步骤流升级 / INTERACTION §2.3）：
 * GitHub Actions job steps 式垂直流水——逐行状态符（✓ navy / ✕ error / ● accent）+
 * 节点名 + mono 时戳 + 步间耗时（steps[].at 推导，created_at 为首步基准）。
 * 进行中行 = accent 实心点 + 秒级跳动计时（K4 动效纪律：不加第二动效源，
 * 时间跳动即活感；页面唯一动画源仍是 PhaseTimeline）。
 * 头部右侧 = 已进行总计时（进行中跳动；终态静止为总耗时）。
 * M7 同源：node/phase 经 timeline.ts 中文 label 映射，未知值跳过不渲染。
 */
"use client";

import * as React from "react";
import type { ForgeJob, ForgeStep } from "@/lib/api/types";
import {
  TERMINAL_STATUSES,
  TIMELINE_NODES,
  activeNodeIndex,
  elapsedClock,
  stepClock,
  stepDuration,
  stepNodeView,
} from "@/lib/forge/timeline";
import { useT } from "@/lib/i18n/provider";

interface StepRow {
  key: string;
  /** 节点名字典 key（forge 命名空间；渲染处经 t() 取词） */
  label: string;
  /** 节点一句简述字典 key（细粒度节点表命中时有；粗粒度回落/合成行无；渲染处 t()） */
  brief?: string;
  state: "ok" | "error" | "live";
  /** 本地时钟（ok/error 行） */
  clock: string | null;
  /** 步间耗时（ok/error 行；首行基准 = created_at） */
  duration: string | null;
  /** live 行计时起点（epoch ms） */
  liveSince?: number;
}

function parseAt(iso?: string): number | null {
  if (!iso) return null;
  const t = new Date(iso).getTime();
  return Number.isNaN(t) ? null : t;
}

/** steps[] + 状态 → 流水行（纯函数；未知 node/phase 行按 M7 跳过） */
function buildRows(job: ForgeJob): StepRow[] {
  const rows: StepRow[] = [];
  const createdAt = parseAt(job.created_at);
  let prevAt = createdAt;
  let lastStartedConsumed = false;
  let confirmRowIndex: number | null = null;
  let confirmBaselineAt: number | null = null;

  const steps = job.steps ?? [];
  steps.forEach((s: ForgeStep, i: number) => {
    const node = typeof s.node === "string" ? s.node : undefined;
    const view = stepNodeView(
      node,
      typeof s.phase === "string" ? s.phase : undefined,
    );
    if (!view) return;
    const { label, brief } = view;
    const at = parseAt(typeof s.at === "string" ? s.at : undefined);
    const isLast = i === steps.length - 1;

    // confirm may run more than once when the backend widens material recall.
    // That is one logical user-facing scope check, not multiple confirmations.
    // Fold its retry trace into the original row and hide the material refresh
    // nested inside it; the raw attempts remain available in backend traces.
    if (confirmRowIndex !== null && (node === "confirm" || node === "materials")) {
      const current = rows[confirmRowIndex];
      if (!current) return;

      if (node === "materials") {
        if (s.state === "error") {
          rows[confirmRowIndex] = {
            ...current,
            state: "error",
            clock: stepClock(typeof s.at === "string" ? s.at : undefined),
            duration:
              at !== null && confirmBaselineAt !== null
                ? stepDuration(at - confirmBaselineAt)
                : null,
            liveSince: undefined,
          };
          if (at !== null) prevAt = at;
        } else if (isLast && !TERMINAL_STATUSES.has(job.status)) {
          rows[confirmRowIndex] = {
            ...current,
            state: "live",
            clock: null,
            duration: null,
            liveSince: at ?? prevAt ?? Date.now(),
          };
          lastStartedConsumed = true;
        }
        return;
      }

      if (s.state === "started") {
        if (isLast && !TERMINAL_STATUSES.has(job.status)) {
          rows[confirmRowIndex] = {
            ...current,
            state: "live",
            clock: null,
            duration: null,
            liveSince: at ?? prevAt ?? Date.now(),
          };
          lastStartedConsumed = true;
        }
        return;
      }
      if (s.state !== "ok" && s.state !== "error") return;
      rows[confirmRowIndex] = {
        ...current,
        state: s.state,
        clock: stepClock(typeof s.at === "string" ? s.at : undefined),
        duration:
          at !== null && confirmBaselineAt !== null
            ? stepDuration(at - confirmBaselineAt)
            : null,
        liveSince: undefined,
      };
      if (at !== null) prevAt = at;
      return;
    }

    if (s.state === "started") {
      // 真 wire 的进行中步：仅末尾行升级为 live 跳动行，其余跳过（历史噪音）
      if (isLast && !TERMINAL_STATUSES.has(job.status)) {
        rows.push({
          key: `step_${i}`,
          label,
          brief,
          state: "live",
          clock: null,
          duration: null,
          liveSince: at ?? prevAt ?? Date.now(),
        });
        lastStartedConsumed = true;
      }
      return;
    }
    if (s.state !== "ok" && s.state !== "error") return;
    rows.push({
      key: `step_${i}`,
      label,
      brief,
      state: s.state,
      clock: stepClock(typeof s.at === "string" ? s.at : undefined),
      duration:
        at !== null && prevAt !== null ? stepDuration(at - prevAt) : null,
    });
    if (node === "confirm") {
      confirmRowIndex = rows.length - 1;
      confirmBaselineAt = prevAt;
    }
    if (at !== null) prevAt = at;
  });

  // 进行中且 wire 未给 started 行 → 合成 live 行（排队/当前节点 activeText）
  if (!TERMINAL_STATUSES.has(job.status) && !lastStartedConsumed) {
    const active = activeNodeIndex(job.status, job.phase);
    const node = active ? TIMELINE_NODES[active - 1] : null;
    if (node) {
      rows.push({
        key: "live",
        label: node.activeText,
        state: "live",
        clock: null,
        duration: null,
        liveSince: prevAt ?? Date.now(),
      });
    }
  }
  return rows;
}

/** 秒级 tick（仅进行中挂载；终态/无 live 行不起 interval） */
function useNowTick(enabled: boolean): number {
  const [now, setNow] = React.useState(() => Date.now());
  React.useEffect(() => {
    if (!enabled) return;
    const t = setInterval(() => setNow(Date.now()), 1000);
    return () => clearInterval(t);
  }, [enabled]);
  return now;
}

const STATE_GLYPH: Record<StepRow["state"], { glyph: string; color: string }> = {
  ok: { glyph: "✓", color: "var(--ws-navy)" },
  error: { glyph: "✕", color: "var(--ws-error)" },
  live: { glyph: "●", color: "var(--ws-accent)" },
};

export function StepLog({ job }: { job: ForgeJob }) {
  const t = useT();
  const terminal = TERMINAL_STATUSES.has(job.status);
  const rows = buildRows(job);
  const now = useNowTick(!terminal);

  const createdAt = parseAt(job.created_at);
  // 总计时：进行中 = now - created_at 跳动；终态 = 末步 at - created_at 静止
  let total: string | null = null;
  if (createdAt !== null) {
    if (!terminal) {
      total = elapsedClock(now - createdAt);
    } else {
      const lastAt = [...(job.steps ?? [])]
        .map((s) => parseAt(typeof s.at === "string" ? s.at : undefined))
        .filter((t): t is number => t !== null)
        .pop();
      total = lastAt !== undefined ? elapsedClock(lastAt - createdAt) : null;
    }
  }

  if (rows.length === 0 && total === null) return null;

  return (
    <section
      aria-label={t("forge.stepLogLabel")}
      className="rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)]"
    >
      <header className="flex items-center justify-between border-b border-[var(--ws-line)] px-4 py-2">
        <span className="ws-kicker text-[var(--ws-ink-soft)]">
          {t("forge.stepLogProcess")}
        </span>
        {total ? (
          <span className="ws-mono text-xs text-[var(--ws-ink-soft)]">
            {terminal
              ? t("forge.stepLogTotalTerminal")
              : t("forge.stepLogTotalRunning")}
            {total}
          </span>
        ) : null}
      </header>
      {rows.length > 0 ? (
        <ol className="flex flex-col">
          {rows.map((row) => {
            const g = STATE_GLYPH[row.state];
            const liveText =
              row.state === "live" && row.liveSince !== undefined
                ? elapsedClock(now - row.liveSince)
                : null;
            return (
              <li
                key={row.key}
                className="flex items-center gap-3 border-b border-[var(--ws-line-soft)] px-4 py-2 text-sm last:border-b-0"
              >
                <span
                  aria-hidden
                  className="ws-mono w-4 shrink-0 text-center text-xs"
                  style={{ color: g.color }}
                >
                  {g.glyph}
                </span>
                <span className="flex min-w-0 flex-1 flex-col">
                  <span
                    className="truncate"
                    style={{
                      color:
                        row.state === "live"
                          ? "var(--ws-accent)"
                          : "var(--ws-ink)",
                    }}
                  >
                    {t(row.label)}
                    <span className="sr-only">
                      {row.state === "live"
                        ? t("forge.stepStateLive")
                        : row.state === "error"
                          ? t("forge.stepStateError")
                          : t("forge.stepStateOk")}
                    </span>
                  </span>
                  {row.brief ? (
                    <span className="truncate text-xs text-[var(--ws-ink-faint)]">
                      {t(row.brief)}
                    </span>
                  ) : null}
                </span>
                {row.state === "live" ? (
                  // 秒级跳动 = 活感来源（K4：非动画动效源）
                  <span className="ws-mono shrink-0 text-xs text-[var(--ws-accent)]">
                    {liveText}
                  </span>
                ) : (
                  <span className="ws-mono flex shrink-0 items-baseline gap-3 text-xs text-[var(--ws-ink-faint)]">
                    {row.duration ? <span>{row.duration}</span> : null}
                    {row.clock ? <span>{row.clock}</span> : null}
                  </span>
                )}
              </li>
            );
          })}
        </ol>
      ) : null}
    </section>
  );
}
