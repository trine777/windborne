/**
 * 意见反馈（OPEN_ISSUES R3-G⑦ 收口）：
 * - 提交表单（Dialog）：category 下拉 + content 1..4000 字 + 可选联系方式，
 *   POST /v1/feedback 带 Idempotency-Key（INTERACTION §0.3：重试=重放，dirty=换键）。
 * - 我的反馈列表（U1，cursor 分页）+ 详情浮层（U2）：状态徽章、站主回复（reply）。
 * 未登录由 (app) 布局 AuthGuard 统一引导 /login。
 */
"use client";

import { useRef, useState } from "react";
import { useInfiniteQuery, useQuery, useQueryClient } from "@tanstack/react-query";
import * as Dialog from "@radix-ui/react-dialog";
import {
  createFeedback,
  getMyFeedback,
  listMyFeedback,
} from "@/lib/api/endpoints/feedback";
import type {
  FeedbackCategory,
  FeedbackItem,
  FeedbackStatus,
} from "@/lib/api/types";
import { errorView } from "@/lib/errors";
import { SITE_DISCORD_INVITE } from "@/lib/site";
import { qk } from "@/lib/query/keys";
import { useIdempotentMutation } from "@/lib/query/idempotent";
import { onFeedbackSubmitted } from "@/lib/query/invalidation";
import { formatDateTime } from "@/lib/format";
import { toast } from "@/lib/toast";
import { Button } from "@/components/ui/Button";
import { Chip, type ChipTone } from "@/components/ui/Chip";
import { InfiniteSentinel } from "@/components/ui/InfiniteSentinel";
import { ListSkeleton, Skeleton } from "@/components/ui/Skeleton";
import { useLocale, useT } from "@/lib/i18n/provider";

/** category → 字典 key（M6：enum 仅 wire，展示走 t()） */
const CATEGORY_KEY: Record<FeedbackCategory, string> = {
  general: "me.feedbackCatGeneral",
  bug: "me.feedbackCatBug",
  billing: "me.feedbackCatBilling",
  feature: "me.feedbackCatFeature",
  abuse: "me.feedbackCatAbuse",
};

const CATEGORY_OPTIONS = Object.entries(CATEGORY_KEY) as Array<
  [FeedbackCategory, string]
>;

/** 状态 chip 视觉态 + 文案 key（label 渲染时 t()） */
const STATUS_CHIP: Record<FeedbackStatus, { tone: ChipTone; labelKey: string; pulse: boolean }> = {
  new: { tone: "info", labelKey: "me.feedbackStatusNew", pulse: false },
  triaged: { tone: "warning", labelKey: "me.feedbackStatusTriaged", pulse: true },
  resolved: { tone: "success", labelKey: "me.feedbackStatusResolved", pulse: false },
};

const MAX_CONTENT = 4000;
const MAX_CONTACT = 200;

export default function FeedbackPage() {
  const t = useT();
  const [detailId, setDetailId] = useState<string | null>(null);
  const q = useInfiniteQuery({
    queryKey: qk.feedback,
    queryFn: ({ pageParam }) => listMyFeedback(pageParam),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last) => last.cursor ?? undefined,
  });
  const items = q.data?.pages.flatMap((p) => p.items) ?? [];

  return (
    <div className="ws-fade-up flex flex-col gap-4">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl">{t("me.feedbackTitle")}</h1>
        <SubmitFeedbackDialog />
      </div>
      <p className="text-sm text-[var(--ws-ink-soft)]">
        {t("me.feedbackLead")}
      </p>
      {/* B-discord：进产品讨论社区的克制入口 */}
      <p className="text-sm text-[var(--ws-ink-soft)]">
        {t("me.feedbackDiscordPrompt")}
        <a
          href={SITE_DISCORD_INVITE}
          target="_blank"
          rel="noopener noreferrer"
          className="text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]"
        >
          {t("me.feedbackDiscordLink")}
        </a>
      </p>
      {q.isLoading ? (
        <ListSkeleton />
      ) : q.isError ? (
        <div className="flex items-center justify-between rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-4 text-sm">
          <span style={{ color: "var(--ws-error)" }}>{errorView(q.error, t).message}</span>
          <button className="underline" onClick={() => void q.refetch()}>
            {t("common.retry")}
          </button>
        </div>
      ) : items.length === 0 ? (
        <div className="rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-12 text-center text-sm text-[var(--ws-ink-soft)]">
          {t("me.feedbackEmpty")}
        </div>
      ) : (
        <div className="flex flex-col rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)]">
          {items.map((fb) => (
            <FeedbackRow key={fb.id} fb={fb} onOpen={() => setDetailId(fb.id)} />
          ))}
        </div>
      )}
      <InfiniteSentinel
        hasNextPage={Boolean(q.hasNextPage)}
        isFetchingNextPage={q.isFetchingNextPage}
        fetchNextPage={() => void q.fetchNextPage()}
        loadedCount={items.length}
      />
      <FeedbackDetailDialog id={detailId} onClose={() => setDetailId(null)} />
    </div>
  );
}

function FeedbackRow({ fb, onOpen }: { fb: FeedbackItem; onOpen: () => void }) {
  const t = useT();
  const { locale } = useLocale();
  const chip = STATUS_CHIP[fb.status];
  return (
    <button
      onClick={onOpen}
      className="flex items-center justify-between gap-4 border-b border-[var(--ws-line)] px-4 py-3 text-start last:border-b-0 hover:opacity-90"
    >
      <span className="flex min-w-0 flex-1 flex-col gap-1">
        <span className="flex items-center gap-2">
          <span className="text-xs text-[var(--ws-ink-faint)]">
            {CATEGORY_KEY[fb.category] ? t(CATEGORY_KEY[fb.category]) : fb.category}
          </span>
          {fb.reply ? (
            <span className="text-xs" style={{ color: "var(--ws-accent)" }}>
              {t("me.feedbackOwnerReplied")}
            </span>
          ) : null}
        </span>
        <span className="truncate text-sm">{fb.content}</span>
        <span className="flex items-center gap-2 text-xs text-[var(--ws-ink-soft)]">
          <Chip tone={chip.tone} pulse={chip.pulse}>
            {t(chip.labelKey)}
          </Chip>
          <span className="ws-mono text-[var(--ws-ink-faint)]">
            {formatDateTime(fb.created_at, locale)}
          </span>
        </span>
      </span>
    </button>
  );
}

/** 详情浮层（U2）：全文 + 状态 + 站主回复 */
function FeedbackDetailDialog({
  id,
  onClose,
}: {
  id: string | null;
  onClose: () => void;
}) {
  const t = useT();
  const { locale } = useLocale();
  const q = useQuery({
    queryKey: qk.feedbackItem(id ?? "_"),
    queryFn: () => getMyFeedback(id as string),
    enabled: id !== null,
  });
  const fb = q.data;
  const chip = fb ? STATUS_CHIP[fb.status] : null;

  return (
    <Dialog.Root open={id !== null} onOpenChange={(open) => !open && onClose()}>
      <Dialog.Portal>
        <Dialog.Overlay className="fixed inset-0 z-40 bg-[var(--ws-navy)]/30" />
        <Dialog.Content
          aria-describedby={undefined}
          className="fixed left-1/2 top-1/2 z-50 max-h-[80vh] w-[480px] max-w-[calc(100vw-2rem)] -translate-x-1/2 -translate-y-1/2 overflow-y-auto rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper)] p-6 shadow-[var(--ws-shadow-lg)]"
        >
          <Dialog.Title className="text-base">{t("me.feedbackDetailTitle")}</Dialog.Title>
          {q.isLoading ? (
            <Skeleton className="mt-4 h-32 w-full" />
          ) : q.isError ? (
            <p className="mt-4 text-sm" style={{ color: "var(--ws-error)" }}>
              {errorView(q.error, t).message}
            </p>
          ) : fb ? (
            <div className="mt-4 flex flex-col gap-3 text-sm">
              <p className="flex items-center gap-2">
                <span className="text-[var(--ws-ink-soft)]">
                  {CATEGORY_KEY[fb.category] ? t(CATEGORY_KEY[fb.category]) : fb.category}
                </span>
                {chip ? (
                  <Chip tone={chip.tone} pulse={chip.pulse}>
                    {t(chip.labelKey)}
                  </Chip>
                ) : null}
              </p>
              <p className="whitespace-pre-wrap rounded-[var(--ws-radius-sm)] bg-[var(--ws-paper-2)] p-3">
                {fb.content}
              </p>
              {fb.reply ? (
                <div>
                  <p className="text-[var(--ws-ink-soft)]">{t("me.feedbackOwnerReply")}: </p>
                  <p
                    className="mt-1 whitespace-pre-wrap rounded-[var(--ws-radius-sm)] border p-3"
                    style={{ borderColor: "var(--ws-accent)" }}
                  >
                    {fb.reply}
                  </p>
                </div>
              ) : (
                <p className="text-xs text-[var(--ws-ink-faint)]">
                  {fb.status === "resolved"
                    ? t("me.feedbackResolvedNoReply")
                    : t("me.feedbackReplyPending")}
                </p>
              )}
              <p className="text-xs text-[var(--ws-ink-faint)]">
                {t("me.feedbackSubmittedAt")}
                <span className="ws-mono">{formatDateTime(fb.created_at, locale)}</span>
                {fb.updated_at !== fb.created_at ? (
                  <>
                    {t("me.feedbackUpdatedAt")}
                    <span className="ws-mono">{formatDateTime(fb.updated_at, locale)}</span>
                  </>
                ) : null}
              </p>
            </div>
          ) : null}
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
}

/** 提交表单浮层（A1）：每屏唯一 primary 主操作 */
function SubmitFeedbackDialog() {
  const t = useT();
  const qc = useQueryClient();
  const [open, setOpen] = useState(false);
  const [category, setCategory] = useState<FeedbackCategory>("general");
  const [content, setContent] = useState("");
  const [contact, setContact] = useState("");
  const [fieldError, setFieldError] = useState<string | null>(null);
  const lastSubmittedRef = useRef<string | null>(null);

  const mutation = useIdempotentMutation(
    (
      vars: { category: FeedbackCategory; content: string; contact?: string },
      key: string,
    ) => createFeedback(vars, key),
    {
      onSuccess: () => {
        onFeedbackSubmitted(qc); // §6.2：['feedback']
        toast("success", t("me.feedbackSubmittedToast"));
        setOpen(false);
        setCategory("general");
        setContent("");
        setContact("");
        lastSubmittedRef.current = null;
      },
      onError: (e) => {
        toast("error", errorView(e, t).message);
      },
    },
  );

  function submit() {
    const trimmed = content.trim();
    const trimmedContact = contact.trim();
    if (trimmed.length === 0) {
      setFieldError(t("me.feedbackErrEmpty"));
      return;
    }
    if (trimmed.length > MAX_CONTENT) {
      setFieldError(t("me.feedbackErrContentMax", { max: MAX_CONTENT }));
      return;
    }
    if (trimmedContact.length > MAX_CONTACT) {
      setFieldError(t("me.feedbackErrContactMax", { max: MAX_CONTACT }));
      return;
    }
    setFieldError(null);
    const payload = {
      category,
      content: trimmed,
      ...(trimmedContact ? { contact: trimmedContact } : {}),
    };
    // 表单 dirty 后再提交 = 新业务意图 → 换新幂等键（INTERACTION §0.3）
    const fingerprint = JSON.stringify(payload);
    if (lastSubmittedRef.current !== null && lastSubmittedRef.current !== fingerprint) {
      mutation.resetIntent();
    }
    lastSubmittedRef.current = fingerprint;
    mutation.mutate(payload);
  }

  return (
    <Dialog.Root open={open} onOpenChange={setOpen}>
      <Dialog.Trigger asChild>
        <Button variant="primary">{t("me.feedbackSubmit")}</Button>
      </Dialog.Trigger>
      <Dialog.Portal>
        <Dialog.Overlay className="fixed inset-0 z-40 bg-[var(--ws-navy)]/30" />
        <Dialog.Content
          aria-describedby={undefined}
          className="fixed left-1/2 top-1/2 z-50 max-h-[85vh] w-[480px] max-w-[calc(100vw-2rem)] -translate-x-1/2 -translate-y-1/2 overflow-y-auto rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper)] p-6 shadow-[var(--ws-shadow-lg)]"
        >
          <Dialog.Title className="text-base">{t("me.feedbackSubmit")}</Dialog.Title>
          <div className="mt-4 flex flex-col gap-3">
            <label htmlFor="fb_category" className="text-xs text-[var(--ws-ink-soft)]">
              {t("me.feedbackCategoryLabel")}
            </label>
            <select
              id="fb_category"
              className="ws-input"
              value={category}
              onChange={(e) => setCategory(e.target.value as FeedbackCategory)}
            >
              {CATEGORY_OPTIONS.map(([value, labelKey]) => (
                <option key={value} value={value}>
                  {t(labelKey)}
                </option>
              ))}
            </select>
            <label htmlFor="fb_content" className="text-xs text-[var(--ws-ink-soft)]">
              {t("me.feedbackContentLabel")}
            </label>
            <textarea
              id="fb_content"
              className="ws-input min-h-32 resize-y"
              placeholder={t("me.feedbackContentPlaceholder")}
              maxLength={MAX_CONTENT}
              value={content}
              onChange={(e) => setContent(e.target.value)}
            />
            <label htmlFor="fb_contact" className="text-xs text-[var(--ws-ink-soft)]">
              {t("me.feedbackContactLabel")}
            </label>
            <input
              id="fb_contact"
              className="ws-input"
              placeholder={t("me.feedbackContactPlaceholder")}
              maxLength={MAX_CONTACT}
              value={contact}
              onChange={(e) => setContact(e.target.value)}
            />
            {fieldError ? (
              <p className="text-xs" style={{ color: "var(--ws-error)" }}>
                {fieldError}
              </p>
            ) : null}
            <div className="mt-2 flex items-center justify-end gap-3">
              <Dialog.Close asChild>
                <Button variant="ghost">{t("common.cancel")}</Button>
              </Dialog.Close>
              <Button
                variant="primary"
                loading={mutation.isPending}
                onClick={submit}
              >
                {t("common.submit")}
              </Button>
            </div>
          </div>
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
}
