/**
 * 锻造进度页（UX §3.4 / INTERACTION §2.3-§2.6 · ✅R2-4 步骤流升级）：
 * - PhaseTimeline 六节点概览 + StepLog 步骤流水（Actions 式：状态符/时戳/耗时/跳动计时）
 * - 轮询 2s 起、30s 后 5s、终态停（§0.4）；轮询出错（非 404）→ 错误条 + 重试出口
 * - 标签页 title 随状态（挂后台可感知锻成）；炉次短码点击复制完整 id
 * - abandon = 全站唯一确认弹窗（Radix AlertDialog，UX §4.4）+ 乐观更新（§2.5）
 * - 三终态：done（status=done 即解锁下载 CTA ✅裁决 M1）/ failed / rejected
 */
"use client";

import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { useEffect, useRef, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import * as AlertDialog from "@radix-ui/react-alert-dialog";
import {
  abandonForge,
  answerForgeClarify,
  decideForgeDecomposition,
  getForgeJob,
} from "@/lib/api/endpoints/forge";
import { getSkill } from "@/lib/api/endpoints/skills";
import { getWallet } from "@/lib/api/endpoints/wallet";
import { ApiError } from "@/lib/api/client";
import type {
  ForgeJob,
  ForgeStatus,
  PendingDecomposition,
} from "@/lib/api/types";
import { decompTier } from "@/lib/forge/decomposition";
import {
  TIMELINE_NODES,
  TERMINAL_STATUSES,
  activeNodeIndex,
  failReasonText,
  statusChip,
} from "@/lib/forge/timeline";
import { shortId } from "@/lib/format";
import { errorView, forgeFailedNotice } from "@/lib/errors";
import { toast } from "@/lib/toast";
import { qk } from "@/lib/query/keys";
import {
  onAbandonSettled,
  onForgeDone,
  onForgeFailedOrRejected,
} from "@/lib/query/invalidation";
import { PhaseTimeline } from "@/components/forge/PhaseTimeline";
import { StepLog } from "@/components/forge/StepLog";
import { useOwnerSkillDownload } from "@/components/download/useOwnerSkillDownload";
import { Button, buttonClasses } from "@/components/ui/Button";
import { Chip } from "@/components/ui/Chip";
import { Skeleton } from "@/components/ui/Skeleton";

export default function ForgeProgressPage() {
  const { id } = useParams<{ id: string }>();
  const router = useRouter();
  const qc = useQueryClient();
  const pollStartRef = useRef(Date.now());
  const settledRef = useRef<ForgeStatus | null>(null);

  const q = useQuery({
    queryKey: qk.forgeJob(id),
    queryFn: () => getForgeJob(id),
    refetchInterval: (query) => {
      const s = query.state.data?.status;
      if (s && TERMINAL_STATUSES.has(s)) return false; // 终态停
      return Date.now() - pollStartRef.current < 30_000 ? 2_000 : 5_000;
    },
  });
  const job = q.data;

  // 终态观测 → 失效矩阵（§6.2，恰好一次）
  useEffect(() => {
    const s = job?.status;
    if (!s || !TERMINAL_STATUSES.has(s) || settledRef.current === s) return;
    settledRef.current = s;
    if (s === "done") onForgeDone(qc);
    else onForgeFailedOrRejected(qc);
  }, [job?.status, qc]);

  // ✅R2-4：标签页 title 随状态（「可以离开此页」的承诺补完——挂后台也能感知锻成）
  useEffect(() => {
    if (!job?.status) return;
    const original = document.title;
    document.title = `${statusChip(job.status).label} · 炉次 ${shortId(id)} · windborne`;
    return () => {
      document.title = original;
    };
  }, [job?.status, id]);

  // abandon（§2.5）：乐观更新 + 响应实际终态覆写 + 失败回滚
  const abandon = useMutation<
    { status: "rejected" | "failed" },
    Error,
    void,
    { prev?: ForgeJob }
  >({
    mutationFn: () => abandonForge(id),
    onMutate: async () => {
      await qc.cancelQueries({ queryKey: qk.forgeJob(id) });
      const prev = qc.getQueryData<ForgeJob>(qk.forgeJob(id));
      if (prev) {
        qc.setQueryData<ForgeJob>(qk.forgeJob(id), { ...prev, status: "rejected" });
      }
      return { prev };
    },
    onSuccess: (res) => {
      // forging 段 abandon 走 fail_release 可能返 failed（R7）；UI 文案统一「已取消，未扣费」
      const cur = qc.getQueryData<ForgeJob>(qk.forgeJob(id));
      if (cur) qc.setQueryData<ForgeJob>(qk.forgeJob(id), { ...cur, status: res.status });
      onAbandonSettled(qc, id);
    },
    onError: (e, _v, ctx) => {
      if (ctx?.prev) qc.setQueryData(qk.forgeJob(id), ctx.prev);
      if (e instanceof ApiError && e.code === "ErrNotFound") {
        toast("error", "锻造不存在");
      } else {
        // abandon 天然幂等，可放心重发
        toast("error", errorView(e).message, {
          action: { label: "重试", onClick: () => abandon.mutate() },
          dedupeKey: "abandon_retry",
        });
      }
    },
  });

  // 404 空态
  if (q.isError && q.error instanceof ApiError && q.error.code === "ErrNotFound") {
    return (
      <div className="flex flex-col items-center gap-4 py-24">
        <p className="text-base text-[var(--ws-ink-soft)]">没有这个炉次</p>
        <Link href="/forge" className={buttonClasses("secondary")}>
          返回工作台
        </Link>
      </div>
    );
  }

  // ✅R2-4：非 404 查询错误 = error 子状态（此前永远骨架屏 = dead-end）
  if (!job && q.isError) {
    return (
      <div className="flex flex-col items-center gap-4 py-24">
        <p className="text-sm" style={{ color: "var(--ws-error)" }}>
          {errorView(q.error).message}
        </p>
        <div className="flex items-center gap-3">
          <Button variant="secondary" onClick={() => void q.refetch()}>
            重试
          </Button>
          <Link
            href="/forge"
            className="text-sm text-[var(--ws-ink-soft)] hover:text-[var(--ws-ink)]"
          >
            返回工作台
          </Link>
        </div>
      </div>
    );
  }

  if (!job) {
    return (
      <div className="flex flex-col gap-6">
        <Skeleton className="h-6 w-48" />
        <Skeleton className="h-24 w-full" />
      </div>
    );
  }

  // 头部「当前：X」与 StepLog live 行显示真实当前节点（回炉时即「锻造中」，与
  // 详细日志一致）；只有粗粒度进度条 PhaseTimeline 单调化（传 steps）。
  const active = activeNodeIndex(job.status, job.phase);
  const activeNode = active ? TIMELINE_NODES[active - 1] : null;
  const abandonable = ["pending", "queued", "clarifying", "forging"].includes(
    job.status,
  );
  const clarifying = job.status === "clarifying";

  return (
    <div className="ws-fade-up flex flex-col gap-8">
      <div className="flex items-center justify-between">
        <Link
          href="/forge"
          className="text-sm text-[var(--ws-ink-soft)] hover:text-[var(--ws-ink)]"
        >
          ← 返回工作台
        </Link>
        <CopyForgeId id={job.id} />
      </div>

      {/* 原始意图回显（B-intent）：让站主在进度页随时看到本炉要锻什么 */}
      {job.intent_brief ? (
        <div className="rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-4">
          <p className="mb-1 text-xs text-[var(--ws-ink-faint)]">原始意图</p>
          <p className="whitespace-pre-wrap text-sm text-[var(--ws-ink-soft)]">
            {job.intent_brief}
          </p>
        </div>
      ) : null}

      <PhaseTimeline job={job} />

      {/* ✅R2-4：Actions 式步骤流水（状态符 + 时戳 + 步间耗时 + 跳动计时） */}
      <StepLog job={job} />

      {/* 用户附件摘要（forge-0008 §A）：作为本炉额外原料的来源标注 */}
      {job.attachments && job.attachments.length > 0 ? (
        <AttachmentDigest attachments={job.attachments} />
      ) : null}

      {/* 分解选择闸（forge_order_loop_spec §13.4）：N 个独立 SKILL 包 > 每档包数时，
          在计费前让站主二选一（按当前档继续 / 勾选子集降档）；与澄清问答互斥 */}
      {clarifying && job.pending_decomposition ? (
        <div className="flex flex-col gap-3">
          <DecompositionGatePanel id={job.id} gate={job.pending_decomposition} />
          <div className="self-end">
            <AbandonDialog
              onConfirm={() => abandon.mutate()}
              pending={abandon.isPending}
            />
          </div>
        </div>
      ) : null}

      {/* 澄清问答（forge-0008 §B）：进火前补全意图，回答零扣费 */}
      {clarifying && job.pending_clarify && !job.pending_decomposition ? (
        <div className="flex flex-col gap-3">
          <ClarifyPanel
            id={job.id}
            turnId={job.pending_clarify.turn_id}
            questions={job.pending_clarify.questions}
          />
          <div className="self-end">
            <AbandonDialog
              onConfirm={() => abandon.mutate()}
              pending={abandon.isPending}
            />
          </div>
        </div>
      ) : null}

      {/* 进行态：当前 phase 文案 + estimated_wait + 时长预期句（M1：状态行对读屏播报） */}
      {!TERMINAL_STATUSES.has(job.status) && !clarifying ? (
        <div
          role="status"
          aria-live="polite"
          className="flex flex-col items-center gap-3 py-4"
        >
          {activeNode ? (
            // 当前态色 = accent（K5）；排队节点中性 ink-soft
            <h2 className="text-lg" style={{ color: activeNode.index === 1 ? "var(--ws-ink-soft)" : "var(--ws-accent)" }}>
              当前：{activeNode.activeText}
            </h2>
          ) : null}
          {job.estimated_wait != null ? (
            <p className="ws-mono text-sm text-[var(--ws-ink-soft)]">
              预计还需约 {job.estimated_wait} 分钟
            </p>
          ) : null}
          {/* L10：恢复 UX §3.4 锚例句语气 */}
          <p className="text-sm text-[var(--ws-ink-soft)]">
            锻造是分钟级的深活，可以离开此页，结果会留在这里
          </p>
          {abandonable ? (
            <div className="mt-4 self-end">
              <AbandonDialog
                onConfirm={() => abandon.mutate()}
                pending={abandon.isPending}
              />
            </div>
          ) : null}
        </div>
      ) : null}

      {job.status === "done" ? <DonePanel job={job} /> : null}
      {job.status === "failed" ? <FailedPanel job={job} /> : null}
      {job.status === "rejected" ? <RejectedPanel job={job} /> : null}
    </div>
  );
}

/**
 * 炉次短码 + 点击复制完整 id（✅R2-4，GitHub copy-SHA 模式）：
 * 复制成功 → ✓ 反馈 2s 自动还原；剪贴板不可用（非 https 等）静默忽略。
 */
function CopyForgeId({ id }: { id: string }) {
  const [copied, setCopied] = useState(false);
  return (
    <button
      type="button"
      title="点击复制完整炉次编号"
      aria-label={`炉次 ${shortId(id)}，点击复制完整编号`}
      className="ws-mono text-sm text-[var(--ws-ink-soft)] hover:text-[var(--ws-ink)]"
      onClick={() => {
        navigator.clipboard
          ?.writeText(id)
          .then(() => {
            setCopied(true);
            setTimeout(() => setCopied(false), 2000);
          })
          .catch(() => {});
      }}
    >
      炉次 {shortId(id)}{" "}
      <span
        aria-hidden
        style={{ color: copied ? "var(--ws-success)" : "var(--ws-ink-faint)" }}
      >
        {copied ? "✓ 已复制" : "⧉"}
      </span>
      <span aria-live="polite" className="sr-only">
        {copied ? "已复制完整炉次编号" : ""}
      </span>
    </button>
  );
}

/**
 * rejected 终态（M5 / UX §3.4）：有 fail_reason（wire 已有：accept_timeout/enqueue_lost 等）
 * 经 failReasonText 映射展示 + 按原因给 CTA（余额不足类→充值；token 闸→回工作台精简）；
 * 无值维持原文案。
 */
function RejectedPanel({ job }: { job: ForgeJob }) {
  const reason = job.fail_reason;
  const cta = !reason
    ? { href: "/forge", label: "返回工作台" }
    : reason.includes("insufficient")
      ? { href: "/me/wallet", label: "去充值" }
      : reason === "token_budget_exceeded"
        ? { href: "/forge", label: "回工作台精简意图" }
        : { href: "/forge", label: "返回工作台" };

  return (
    <div className="flex flex-col items-center gap-4 rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-8">
      <Chip tone="error">已取消</Chip>
      <p className="text-sm text-[var(--ws-ink-soft)]">
        {reason
          ? `该锻造已取消：${failReasonText(reason)}。未扣费`
          : "该锻造已取消，未扣费"}
      </p>
      <Link href={cta.href} className={buttonClasses("secondary")}>
        {cta.label}
      </Link>
    </div>
  );
}

/** 全站唯一确认弹窗（UX §4.4）：[继续锻造]（Secondary，默认焦点）· [放弃]（Danger） */
function AbandonDialog({
  onConfirm,
  pending,
}: {
  onConfirm: () => void;
  pending: boolean;
}) {
  return (
    <AlertDialog.Root>
      <AlertDialog.Trigger asChild>
        <button
          className="text-sm hover:underline"
          style={{ color: "var(--ws-error)" }}
          disabled={pending}
        >
          放弃本次锻造
        </button>
      </AlertDialog.Trigger>
      <AlertDialog.Portal>
        <AlertDialog.Overlay className="fixed inset-0 z-40 bg-[var(--ws-navy)]/30" />
        <AlertDialog.Content className="fixed left-1/2 top-1/2 z-50 w-[360px] -translate-x-1/2 -translate-y-1/2 rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper)] p-6 shadow-[var(--ws-shadow-lg)]">
          <AlertDialog.Title className="text-base">放弃这一炉？</AlertDialog.Title>
          <AlertDialog.Description className="mt-2 text-sm text-[var(--ws-ink-soft)]">
            锻造将立即终止。进行中的炉次放弃后不会扣费。
          </AlertDialog.Description>
          <div className="mt-5 flex justify-end gap-3">
            <AlertDialog.Cancel asChild>
              <Button variant="secondary" autoFocus>
                继续锻造
              </Button>
            </AlertDialog.Cancel>
            <AlertDialog.Action asChild>
              <Button variant="danger" onClick={onConfirm}>
                放弃
              </Button>
            </AlertDialog.Action>
          </div>
        </AlertDialog.Content>
      </AlertDialog.Portal>
    </AlertDialog.Root>
  );
}

/**
 * 澄清问答面板（forge-0008 §B）：worker 判定意图模糊时停在进火前，
 * 列出针对性问题让用户回答；回答/跳过均零扣费，回 queued 后自动续锻。
 */
function ClarifyPanel({
  id,
  turnId,
  questions,
}: {
  id: string;
  turnId: string;
  questions: string[];
}) {
  const qc = useQueryClient();
  const [answer, setAnswer] = useState("");

  const submit = useMutation<ForgeJob, Error, { skip: boolean }>({
    mutationFn: ({ skip }) =>
      answerForgeClarify(id, {
        turn_id: turnId,
        answer: skip ? undefined : answer,
        skip,
      }),
    onSuccess: (updated) => {
      // 回 queued：写回缓存让轮询无缝接续（状态机 clarifying → queued → forging）
      qc.setQueryData<ForgeJob>(qk.forgeJob(id), updated);
    },
    onError: (e) => {
      if (e instanceof ApiError && e.code === "ClarifyTurnStale") {
        toast("error", "澄清已更新，正在刷新", { dedupeKey: "clarify_stale" });
        void qc.invalidateQueries({ queryKey: qk.forgeJob(id) });
        return;
      }
      if (e instanceof ApiError && e.code === "ForgeSessionClosed") {
        toast("error", "该锻造已不在澄清阶段", { dedupeKey: "clarify_closed" });
        void qc.invalidateQueries({ queryKey: qk.forgeJob(id) });
        return;
      }
      toast("error", errorView(e).message, { dedupeKey: "clarify_err" });
    },
  });

  const pending = submit.isPending;
  return (
    <div className="flex flex-col gap-4 rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-6">
      <div className="flex items-center gap-3">
        <Chip tone="warning">需要澄清</Chip>
        <span className="text-sm text-[var(--ws-ink-soft)]">
          再补充一点信息，锻造会更贴合你的意图（回答前不扣费）
        </span>
      </div>
      <ul className="flex list-disc flex-col gap-1 pl-5 text-sm">
        {questions.map((qn, i) => (
          <li key={i}>{qn}</li>
        ))}
      </ul>
      <textarea
        className="ws-input min-h-[120px] resize-y"
        placeholder="在这里回答上面的问题……"
        value={answer}
        onChange={(e) => setAnswer(e.target.value)}
        disabled={pending}
        aria-label="澄清回答"
      />
      <div className="flex items-center justify-end gap-3">
        <Button
          variant="ghost"
          disabled={pending}
          onClick={() => submit.mutate({ skip: true })}
        >
          跳过，按默认继续
        </Button>
        <Button
          variant="primary"
          loading={pending}
          disabled={answer.trim().length === 0}
          onClick={() => submit.mutate({ skip: false })}
        >
          提交并继续锻造
        </Button>
      </div>
    </div>
  );
}

/**
 * 分解选择闸面板（forge_order_loop_spec §13.4）：进火前、计费 commit 前停下，
 * 展示分解计划提出的全部 N 个独立 SKILL 包，让站主二选一——
 *  (a) 按当前档继续：对全部 N 个包按阶梯计费（>上限时禁用，必须先裁剪）；
 *  (b) 勾选保留子集降档：保留 ≤max_packages 个包，按裁后档位计费（如裁到 ≤5 → 1 次/500）。
 * 决策落库后才提交计费；幂等。
 */
function DecompositionGatePanel({
  id,
  gate,
}: {
  id: string;
  gate: PendingDecomposition;
}) {
  const qc = useQueryClient();
  const router = useRouter();
  const perUnit = gate.packages_per_unit;
  const maxUnits = gate.max_units;
  const maxPackages = gate.max_packages;
  const unitCredits = gate.unit_credits;

  // 子集勾选态：默认全选（= 按当前档继续的等价集）。
  const [kept, setKept] = useState<boolean[]>(() =>
    gate.packages.map(() => true),
  );
  const keepIndices = kept
    .map((on, i) => (on ? i : -1))
    .filter((i) => i >= 0);
  const keepCount = keepIndices.length;
  const allKept = keepCount === gate.packages.length;

  const subsetTier = decompTier(keepCount, perUnit, maxUnits, unitCredits);
  const continueBlocked = gate.current_tier.over_limit;
  const subsetBlocked = keepCount === 0 || subsetTier.over_limit;

  const decide = useMutation<
    ForgeJob,
    Error,
    { action: "continue" | "subset" }
  >({
    mutationFn: ({ action }) =>
      decideForgeDecomposition(id, {
        action,
        keep_indices: action === "subset" ? keepIndices : undefined,
      }),
    onSuccess: (updated) => {
      qc.setQueryData<ForgeJob>(qk.forgeJob(id), updated);
    },
    onError: (e) => {
      if (e instanceof ApiError && e.code === "DECOMP_OVER_LIMIT") {
        toast("error", `最多保留 ${maxPackages} 个包，请再裁剪一些`, {
          dedupeKey: "decomp_over",
        });
        return;
      }
      if (e instanceof ApiError && e.code === "ErrInsufficient") {
        toast(
          "error",
          `余额不足以按当前档计费。免费额度只抵 1 次（${unitCredits} credits）——可裁到 ≤${perUnit} 个包用满免费额度，或先去充值`,
          {
            action: {
              label: "去充值",
              onClick: () => router.push("/me/wallet"),
            },
            dedupeKey: "decomp_insufficient",
          },
        );
        return;
      }
      if (
        e instanceof ApiError &&
        (e.code === "ClarifyTurnStale" || e.code === "ForgeSessionClosed")
      ) {
        toast("error", "选择闸已更新，正在刷新", { dedupeKey: "decomp_stale" });
        void qc.invalidateQueries({ queryKey: qk.forgeJob(id) });
        return;
      }
      toast("error", errorView(e).message, { dedupeKey: "decomp_err" });
    },
  });

  const pending = decide.isPending;
  return (
    <div className="flex flex-col gap-4 rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-6">
      <div className="flex items-center gap-3">
        <Chip tone="warning">确认锻造范围</Chip>
        <span className="text-sm text-[var(--ws-ink-soft)]">
          这次意图会拆成 {gate.proposed_count} 个可独立交付的技能包，计费前由你确认（确认前不扣费）
        </span>
      </div>

      <p className="text-xs text-[var(--ws-ink-faint)]">
        计费按独立包数量阶梯：每 {perUnit} 个包 = 1 次锻造 / {unitCredits} credits；
        上限 {maxPackages} 个包 / {maxUnits} 次 / {maxUnits * unitCredits} credits。
        勾选你要保留的包，包越少档位越低。
      </p>

      <ul className="flex flex-col gap-2">
        {gate.packages.map((p, i) => (
          <li
            key={i}
            className="flex items-start gap-3 rounded-[var(--ws-radius-sm)] border border-[var(--ws-line)] bg-[var(--ws-paper)] p-3"
          >
            <input
              type="checkbox"
              className="mt-1"
              checked={kept[i]}
              disabled={pending}
              aria-label={`保留：${p.title}`}
              onChange={(e) =>
                setKept((prev) => {
                  const next = [...prev];
                  next[i] = e.target.checked;
                  return next;
                })
              }
            />
            <div className="flex flex-col gap-1">
              <span className="text-sm">{p.title}</span>
              {p.responsibilities && p.responsibilities.length > 0 ? (
                <ul className="list-disc pl-5 text-xs text-[var(--ws-ink-soft)]">
                  {p.responsibilities.map((r, ri) => (
                    <li key={ri}>{r}</li>
                  ))}
                </ul>
              ) : null}
            </div>
          </li>
        ))}
      </ul>

      <div
        className="ws-mono text-sm text-[var(--ws-ink-soft)]"
        role="status"
        aria-live="polite"
      >
        当前保留 {keepCount} / {gate.proposed_count} 个包 ·{" "}
        {subsetBlocked && subsetTier.over_limit
          ? `超过上限（最多 ${maxPackages}）`
          : keepCount === 0
            ? "至少保留 1 个包"
            : `${subsetTier.units} 次锻造 / ${subsetTier.credits} credits`}
      </div>

      <div className="flex flex-wrap items-center justify-end gap-3">
        <Button
          variant="secondary"
          loading={pending && decide.variables?.action === "subset"}
          disabled={pending || subsetBlocked || allKept}
          onClick={() => decide.mutate({ action: "subset" })}
        >
          按所选 {keepCount} 个包降档（{subsetTier.units} 次 / {subsetTier.credits} credits）
        </Button>
        <Button
          variant="primary"
          loading={pending && decide.variables?.action === "continue"}
          disabled={pending || continueBlocked}
          onClick={() => decide.mutate({ action: "continue" })}
        >
          {continueBlocked
            ? `包太多，请裁到 ≤${maxPackages} 个`
            : `按当前档继续（${gate.current_tier.units} 次 / ${gate.current_tier.credits} credits）`}
        </Button>
      </div>
    </div>
  );
}

/** 用户附件摘要（forge-0008 §A）：展示本炉带入的额外原料及其入料方式 */
function AttachmentDigest({
  attachments,
}: {
  attachments: NonNullable<ForgeJob["attachments"]>;
}) {
  return (
    <div className="rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-4">
      <p className="mb-2 text-sm text-[var(--ws-ink-soft)]">
        本次锻造的参考附件（{attachments.length}）
      </p>
      <ul className="flex flex-col gap-1 text-xs">
        {attachments.map((a) => (
          <li key={a.id} className="flex items-center gap-2">
            <span className="truncate">{a.filename}</span>
            <span className="shrink-0 text-[var(--ws-ink-faint)]">
              {a.kind === "text" ? "已作为原料喂入" : "仅作来源标注"}
            </span>
          </li>
        ))}
      </ul>
    </div>
  );
}

/** done 终态（§2.4）：manifest 取名/版本（✅裁决 M4）+ owner 下载 CTA + doc_status chip */
function DonePanel({ job }: { job: ForgeJob }) {
  const skillId = job.skill_id ?? "";
  const skillQ = useQuery({
    queryKey: qk.skill(skillId),
    queryFn: () => getSkill(skillId),
    enabled: skillId !== "",
  });
  const download = useOwnerSkillDownload(skillId);

  const name = skillQ.data?.manifest?.name ?? "";
  const version = skillQ.data?.manifest?.version ?? "";

  // 首免消耗提示（§2.6）：done 后观测 quota 1→0（本次为首免）→ toast「已使用首锻免费额度」
  const wallet = useQuery({ queryKey: qk.wallet, queryFn: getWallet });
  const prevQuotaRef = useRef<number | null>(null);
  useEffect(() => {
    const quota = wallet.data?.free_forge_quota;
    if (quota === undefined) return;
    if (prevQuotaRef.current !== null && prevQuotaRef.current > 0 && quota === 0) {
      toast("info", "已使用首锻免费额度", { dedupeKey: "free_quota_used" });
    }
    prevQuotaRef.current = quota;
  }, [wallet.data?.free_forge_quota]);

  const dl = download.state.phase;
  return (
    <div className="flex flex-col items-center gap-4 rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-8">
      <Chip tone="success">锻造完成</Chip>
      {skillQ.isLoading ? (
        <Skeleton className="h-5 w-48" />
      ) : name ? (
        <p className="text-base">
          锻成：{name} {version ? <span className="ws-mono">v{version}</span> : null}
        </p>
      ) : null}
      <div className="flex flex-wrap items-center justify-center gap-3">
        <Button
          variant="wind"
          loading={dl === "requesting" || dl === "downloading"}
          disabled={dl === "unavailable"}
          onClick={download.trigger}
        >
          {dl === "done"
            ? "已开始下载"
            : dl === "timeout"
              ? "准备超时，点击重试"
              : dl === "notfound"
                ? "文件缺失，请联系站主"
                : dl === "unavailable"
                  ? "暂不可用，自动重试中"
                  : "下载技能包"}
        </Button>
      </div>
      <Link
        href="/me/skills"
        className="text-sm text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]"
      >
        在我的技能中查看 →
      </Link>
    </div>
  );
}

/** failed 终态（§2.4）：fail_reason 文案表 + 不扣费安抚 + 重新锻造（新幂等键 = 新计费，DEC-4） */
function FailedPanel({ job }: { job: ForgeJob }) {
  const router = useRouter();
  return (
    <div className="flex flex-col items-center gap-4 rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-8">
      <Chip tone="error">锻造失败</Chip>
      <p className="text-sm text-[var(--ws-ink-soft)]">
        {forgeFailedNotice(failReasonText(job.fail_reason), job.reservation_kind)}
      </p>
      {/* A-2：透出最后一次审查意见，告诉站主"为什么没通过" */}
      {job.fail_detail ? (
        <div className="w-full max-w-prose rounded-[var(--ws-radius-sm)] border border-[var(--ws-line)] bg-[var(--ws-paper)] p-3">
          <p className="mb-1 text-xs text-[var(--ws-ink-faint)]">
            本次未通过的审查意见（供参考）
          </p>
          <p className="whitespace-pre-wrap text-xs text-[var(--ws-ink-soft)]">
            {job.fail_detail}
          </p>
        </div>
      ) : null}
      <Button
        variant="primary"
        onClick={() => {
          // 预填原 intent_brief：优先 wire 回显（B-intent），回落到提交时存的
          // sessionStorage 镜像（老炉次/离线场景）。
          const brief =
            job.intent_brief ??
            sessionStorage.getItem(`wb_forge_brief_${job.id}`) ??
            "";
          if (brief) sessionStorage.setItem("wb_forge_draft", brief);
          router.push("/forge");
        }}
      >
        重新锻造
      </Button>
    </div>
  );
}
