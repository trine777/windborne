/**
 * 锻造工作台（UX §3.3 / INTERACTION §2.1-§2.2）：
 * intent_brief 大输入区 + 计价徽章 + 报价在按钮上 + 历史炉次无限滚动。
 * 402 ErrInsufficient → 充值 CTA 弹层 + 草稿存 sessionStorage（✅裁决 C）。
 */
"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useRef, useState } from "react";
import {
  useInfiniteQuery,
  useQuery,
  useQueryClient,
  type InfiniteData,
} from "@tanstack/react-query";
import * as Dialog from "@radix-ui/react-dialog";
import { createForge, listForgeJobs } from "@/lib/api/endpoints/forge";
import { getWallet } from "@/lib/api/endpoints/wallet";
import type { Page, Skill } from "@/lib/api/types";
import { errorView, validationSubCode } from "@/lib/errors";
import { toast } from "@/lib/toast";
import { qk } from "@/lib/query/keys";
import { onForgeAccepted } from "@/lib/query/invalidation";
import { useIdempotentMutation } from "@/lib/query/idempotent";
import { statusChip } from "@/lib/forge/timeline";
import { shortId, relativeTime } from "@/lib/format";
import {
  INTENT_MAX_CHARS,
  IntentInput,
  intentBriefSchema,
  intentLength,
} from "@/components/forge/IntentInput";
import { AttachmentUploader } from "@/components/forge/AttachmentUploader";
import { Button } from "@/components/ui/Button";
import { Chip } from "@/components/ui/Chip";
import { InfiniteSentinel } from "@/components/ui/InfiniteSentinel";
import { ListSkeleton, Skeleton } from "@/components/ui/Skeleton";
import { useLocale, useT } from "@/lib/i18n/provider";

const DRAFT_KEY = "wb_forge_draft";

interface StoredForgeDraft {
  intent: string;
  attachment_draft_id?: string;
}

function storeForgeDraft(intent: string, attachmentDraftId?: string) {
  const draft: StoredForgeDraft = { intent, attachment_draft_id: attachmentDraftId };
  sessionStorage.setItem(DRAFT_KEY, JSON.stringify(draft));
}

export default function ForgeWorkbenchPage() {
  const router = useRouter();
  const qc = useQueryClient();
  const t = useT();
  const { locale } = useLocale();
  const [intent, setIntent] = useState("");
  const [attachmentDraftId, setAttachmentDraftId] = useState<string | undefined>();
  const [fieldError, setFieldError] = useState<string | null>(null);
  const [dialogDismissed, setDialogDismissed] = useState(false);
  const lastSubmittedRef = useRef<string | null>(null);
  const draftSavedRef = useRef(false);

  // 草稿恢复（402 充值往返 / failed 重新锻造预填）
  useEffect(() => {
    const saved = sessionStorage.getItem(DRAFT_KEY);
    if (!saved) return;
    try {
      const draft = JSON.parse(saved) as StoredForgeDraft;
      setIntent(draft.intent ?? "");
      setAttachmentDraftId(draft.attachment_draft_id);
    } catch {
      // Backward compatibility with the old intent-only draft format.
      setIntent(saved);
    }
  }, []);

  const wallet = useQuery({ queryKey: qk.wallet, queryFn: getWallet });
  const quota = wallet.data?.free_forge_quota ?? 0;
  const available = wallet.data?.available ?? 0;

  const mutation = useIdempotentMutation(
    (vars: { intent_brief: string; attachment_draft_id?: string }, key: string) =>
      createForge(vars, key),
    {
      onSuccess: (res, vars) => {
        sessionStorage.removeItem(DRAFT_KEY);
        // failed 终态「重新锻造」预填用（ForgeJob wire 无 intent_brief 字段）
        sessionStorage.setItem(`wb_forge_brief_${res.forge_id}`, vars.intent_brief);
        onForgeAccepted(qc); // §6.2：['forge','jobs'] ['wallet'] ['dashboard']
        router.push(`/forge/${res.forge_id}`);
      },
    },
  );

  const err = mutation.error ?? null;
  const sub = err?.code === "ValidationError" ? validationSubCode(err) : null;

  // 402 弹层：打开时存草稿（充值返回后恢复）
  const insufficientOpen = err?.code === "ErrInsufficient" && !dialogDismissed;
  useEffect(() => {
    if (insufficientOpen && !draftSavedRef.current) {
      draftSavedRef.current = true;
      storeForgeDraft(intent, attachmentDraftId);
    }
    if (!insufficientOpen) draftSavedRef.current = false;
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [insufficientOpen]);

  // UPLOAD_NOT_SUPPORTED 防御分支 → toast
  useEffect(() => {
    if (sub === "UPLOAD_NOT_SUPPORTED") {
      toast("error", t("forge.uploadNotSupported"), { dedupeKey: "upload_ns" });
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [sub]);

  function submit(sameKey = false) {
    const value = sameKey ? (lastSubmittedRef.current ?? intent) : intent;
    const parsed = intentBriefSchema.safeParse(value);
    if (!parsed.success) {
      // zod message 存的是字典 key（IntentInput schema）,这里解析为本地化文案
      const msgKey = parsed.error.issues[0]?.message ?? "forge.invalidRequest";
      setFieldError(t(msgKey));
      return;
    }
    setFieldError(null);
    setDialogDismissed(false);
    if (!sameKey) {
      // 表单 dirty 后再提交 = 新业务意图 → 换新幂等键（§0.3）
      if (lastSubmittedRef.current !== null && lastSubmittedRef.current !== value) {
        mutation.resetIntent();
      }
      lastSubmittedRef.current = value;
    }
    mutation.mutate({ intent_brief: value, attachment_draft_id: attachmentDraftId });
  }

  // 提交按钮报价：人民币为用户主单位；后端仍以 500 credits 记账。
  const priceLabel = wallet.isLoading
    ? null
    : quota > 0
      ? t("forge.priceFree")
      : t("forge.priceCredits");

  const jobs = useInfiniteQuery({
    queryKey: qk.forgeJobs,
    queryFn: ({ pageParam }) => listForgeJobs(pageParam),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last) => last.cursor ?? undefined,
  });
  const jobItems = jobs.data?.pages.flatMap((p) => p.items) ?? [];

  // done 且 /me/skills 缓存命中时兜底展示 skill 名（✅裁决 M3）
  function skillNameFromCache(skillId?: string): string | null {
    if (!skillId) return null;
    const cached = qc.getQueryData<InfiniteData<Page<Skill>>>(qk.skills);
    const hit = cached?.pages.flatMap((p) => p.items).find((s) => s.id === skillId);
    return hit?.name ?? null;
  }

  // 表单级 inline 错误条（§2.2；文案 = lib/errors 单源）
  const inlineCodes = new Set([
    "ErrTokenBudgetExceeded",
    "TooManyActiveSessions",
    "ForgeQueueSaturated",
  ]);
  const inlineError = err && inlineCodes.has(err.code) ? errorView(err, t) : null;

  return (
    <div className="ws-fade-up flex flex-col gap-8">
      <section>
        <div className="mb-4 flex items-center justify-between">
          <h1 className="text-2xl">{t("forge.workbenchTitle")}</h1>
          {wallet.isLoading ? (
            <Skeleton className="h-6 w-20" />
          ) : quota > 0 ? (
            <Chip tone="info" title={t("forge.freeFirstChipTitle")}>
              {t("forge.freeFirstChip")}
            </Chip>
          ) : available < 500 ? (
            <Chip tone="warning">{t("forge.lowBalanceChip")}</Chip>
          ) : null}
        </div>

        {inlineError ? (
          <div
            className="mb-3 flex items-center justify-between rounded-[var(--ws-radius-md)] border px-3 py-2 text-xs"
            style={{ borderColor: "var(--ws-warning)", color: "var(--ws-warning)" }}
          >
            <span>
              {inlineError.message}
              {err?.code === "ErrTokenBudgetExceeded"
                ? t("forge.budgetExceededNote")
                : null}
            </span>
            {err?.code === "ForgeQueueSaturated" ? (
              <button className="shrink-0 underline" onClick={() => submit(true)}>
                {t("common.retry")}
              </button>
            ) : err?.code === "TooManyActiveSessions" ? (
              <Link href="/me" className="shrink-0 underline">
                {t("forge.tooManyActiveLink")}
              </Link>
            ) : null}
          </div>
        ) : null}

        <IntentInput
          value={intent}
          onChange={(v) => {
            setIntent(v);
            setFieldError(null);
          }}
          disabled={mutation.isPending}
          error={fieldError ?? (sub && sub !== "UPLOAD_NOT_SUPPORTED" ? errorView(err, t).message : null)}
        />

        <AttachmentUploader
          disabled={mutation.isPending}
          initialDraftId={attachmentDraftId}
          onDraftIdChange={setAttachmentDraftId}
        />

        <p className="mt-4 text-xs text-[var(--ws-ink-soft)]">
          {t("forge.hintTakesMinutes")}
        </p>

        <div className="mt-4 flex justify-end">
          {/* L4：超 4000 字禁用提交（与计数器 error 态对位） */}
          <Button
            variant="primary"
            loading={mutation.isPending}
            disabled={intentLength(intent) > INTENT_MAX_CHARS}
            onClick={() => submit()}
          >
            {priceLabel
              ? t("forge.startWithPrice", { price: priceLabel })
              : t("common.startForge")}
          </Button>
        </div>
      </section>

      {/* 历史炉次（cursor 无限滚动；卡片 = 短码 + 相对时间 + 状态 chip ✅裁决 M3） */}
      <section>
        <h2 className="mb-3 text-lg">{t("forge.historyTitle")}</h2>
        {jobs.isLoading ? (
          <ListSkeleton />
        ) : jobs.isError ? (
          <div className="flex items-center justify-between rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-4 text-sm">
            <span style={{ color: "var(--ws-error)" }}>
              {errorView(jobs.error, t).message}
            </span>
            <button className="underline" onClick={() => void jobs.refetch()}>
              {t("common.retry")}
            </button>
          </div>
        ) : jobItems.length === 0 ? (
          <div className="rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-8 text-center text-sm text-[var(--ws-ink-soft)]">
            {t("forge.historyEmpty")}
          </div>
        ) : (
          <div className="flex flex-col rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)]">
            {jobItems.map((job) => {
              const chip = statusChip(job.status);
              const skillName =
                job.status === "done" ? skillNameFromCache(job.skill_id) : null;
              return (
                <Link
                  key={job.id}
                  href={`/forge/${job.id}`}
                  className="flex items-center justify-between border-b border-[var(--ws-line)] px-4 py-3 last:border-b-0 hover:bg-[var(--ws-line-soft)]"
                >
                  <span className="flex items-center gap-3">
                    <span className="ws-mono text-sm">{shortId(job.id)}</span>
                    <Chip color={chip.color} pulse={chip.pulse}>
                      {t(chip.labelKey)}
                    </Chip>
                    {skillName ? (
                      <span className="text-sm text-[var(--ws-ink-soft)]">
                        {skillName}
                      </span>
                    ) : null}
                  </span>
                  <span className="text-xs text-[var(--ws-ink-faint)]">
                    {relativeTime(job.created_at, t, locale)} →
                  </span>
                </Link>
              );
            })}
          </div>
        )}
        <InfiniteSentinel
          hasNextPage={Boolean(jobs.hasNextPage)}
          isFetchingNextPage={jobs.isFetchingNextPage}
          fetchNextPage={() => void jobs.fetchNextPage()}
          loadedCount={jobItems.length}
        />
      </section>

      {/* 402 充值 CTA 弹层（§2.2 ✅裁决 C） */}
      <Dialog.Root
        open={insufficientOpen}
        onOpenChange={(open) => {
          if (!open) setDialogDismissed(true);
        }}
      >
        <Dialog.Portal>
          <Dialog.Overlay className="fixed inset-0 z-40 bg-[var(--ws-navy)]/30" />
          <Dialog.Content className="fixed left-1/2 top-1/2 z-50 w-[360px] -translate-x-1/2 -translate-y-1/2 rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper)] p-6 shadow-[var(--ws-shadow-lg)]">
            <Dialog.Title className="text-base">
              {t("forge.insufficientTitle")}
            </Dialog.Title>
            {/* L2：弹层文案 = errors.ts #1 正稿（单源） */}
            <Dialog.Description className="mt-2 text-sm text-[var(--ws-ink-soft)]">
              {err ? errorView(err, t).message : ""}
              {t("forge.insufficientAvailable", {
                amount: `¥${(available / 100).toFixed(2)}`,
              })}
            </Dialog.Description>
            {/* 草稿保全提示（§2.2：工作台草稿存 sessionStorage，充值返回后恢复） */}
            <p className="mt-2 text-xs text-[var(--ws-ink-faint)]">
              {t("forge.draftKept")}
            </p>
            <div className="mt-5 flex justify-end gap-3">
              <Dialog.Close asChild>
                <Button variant="ghost">{t("forge.thinkAgain")}</Button>
              </Dialog.Close>
              <Button
                variant="primary"
                onClick={() => {
                  storeForgeDraft(intent, attachmentDraftId);
                  router.push("/me/wallet"); // L5：?intent=keep 死参数已删
                }}
              >
                {t("forge.goTopUp")}
              </Button>
            </div>
          </Dialog.Content>
        </Dialog.Portal>
      </Dialog.Root>
    </div>
  );
}
