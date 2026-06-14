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

/** category 中文展示名（M6：全站中文展示，enum 仅 wire） */
const CATEGORY_TEXT: Record<FeedbackCategory, string> = {
  general: "一般反馈",
  bug: "问题缺陷",
  billing: "充值计费",
  feature: "功能建议",
  abuse: "滥用举报",
};

const CATEGORY_OPTIONS = Object.entries(CATEGORY_TEXT) as Array<
  [FeedbackCategory, string]
>;

const STATUS_CHIP: Record<FeedbackStatus, { tone: ChipTone; label: string; pulse: boolean }> = {
  new: { tone: "info", label: "已提交", pulse: false },
  triaged: { tone: "warning", label: "处理中", pulse: true },
  resolved: { tone: "success", label: "已处理", pulse: false },
};

const MAX_CONTENT = 4000;
const MAX_CONTACT = 200;

export default function FeedbackPage() {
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
        <h1 className="text-2xl">意见反馈</h1>
        <SubmitFeedbackDialog />
      </div>
      <p className="text-sm text-[var(--ws-ink-soft)]">
        遇到问题或有建议都可以在这里告诉站主，处理结果会以回复形式显示在对应反馈里
      </p>
      {/* B-discord：进产品讨论社区的克制入口 */}
      <p className="text-sm text-[var(--ws-ink-soft)]">
        想和其他用户一起交流、追踪产品进展？
        <a
          href={SITE_DISCORD_INVITE}
          target="_blank"
          rel="noopener noreferrer"
          className="text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]"
        >
          加入产品讨论 Discord 社区 →
        </a>
      </p>
      {q.isLoading ? (
        <ListSkeleton />
      ) : q.isError ? (
        <div className="flex items-center justify-between rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-4 text-sm">
          <span style={{ color: "var(--ws-error)" }}>{errorView(q.error).message}</span>
          <button className="underline" onClick={() => void q.refetch()}>
            重试
          </button>
        </div>
      ) : items.length === 0 ? (
        <div className="rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-12 text-center text-sm text-[var(--ws-ink-soft)]">
          还没有提交过反馈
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
  const chip = STATUS_CHIP[fb.status];
  return (
    <button
      onClick={onOpen}
      className="flex items-center justify-between gap-4 border-b border-[var(--ws-line)] px-4 py-3 text-left last:border-b-0 hover:opacity-90"
    >
      <span className="flex min-w-0 flex-1 flex-col gap-1">
        <span className="flex items-center gap-2">
          <span className="text-xs text-[var(--ws-ink-faint)]">
            {CATEGORY_TEXT[fb.category] ?? fb.category}
          </span>
          {fb.reply ? (
            <span className="text-xs" style={{ color: "var(--ws-accent)" }}>
              站主已回复
            </span>
          ) : null}
        </span>
        <span className="truncate text-sm">{fb.content}</span>
        <span className="flex items-center gap-2 text-xs text-[var(--ws-ink-soft)]">
          <Chip tone={chip.tone} pulse={chip.pulse}>
            {chip.label}
          </Chip>
          <span className="ws-mono text-[var(--ws-ink-faint)]">
            {formatDateTime(fb.created_at)}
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
          <Dialog.Title className="text-base">反馈详情</Dialog.Title>
          {q.isLoading ? (
            <Skeleton className="mt-4 h-32 w-full" />
          ) : q.isError ? (
            <p className="mt-4 text-sm" style={{ color: "var(--ws-error)" }}>
              {errorView(q.error).message}
            </p>
          ) : fb ? (
            <div className="mt-4 flex flex-col gap-3 text-sm">
              <p className="flex items-center gap-2">
                <span className="text-[var(--ws-ink-soft)]">
                  {CATEGORY_TEXT[fb.category] ?? fb.category}
                </span>
                {chip ? (
                  <Chip tone={chip.tone} pulse={chip.pulse}>
                    {chip.label}
                  </Chip>
                ) : null}
              </p>
              <p className="whitespace-pre-wrap rounded-[var(--ws-radius-sm)] bg-[var(--ws-paper-2)] p-3">
                {fb.content}
              </p>
              {fb.reply ? (
                <div>
                  <p className="text-[var(--ws-ink-soft)]">站主回复：</p>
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
                    ? "站主已处理，未留下文字回复"
                    : "站主回复后会显示在这里"}
                </p>
              )}
              <p className="text-xs text-[var(--ws-ink-faint)]">
                提交于 <span className="ws-mono">{formatDateTime(fb.created_at)}</span>
                {fb.updated_at !== fb.created_at ? (
                  <>
                    ，更新于{" "}
                    <span className="ws-mono">{formatDateTime(fb.updated_at)}</span>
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
        toast("success", "反馈已提交，站主处理后会在这里回复");
        setOpen(false);
        setCategory("general");
        setContent("");
        setContact("");
        lastSubmittedRef.current = null;
      },
      onError: (e) => {
        toast("error", errorView(e).message);
      },
    },
  );

  function submit() {
    const trimmed = content.trim();
    const trimmedContact = contact.trim();
    if (trimmed.length === 0) {
      setFieldError("请填写反馈内容");
      return;
    }
    if (trimmed.length > MAX_CONTENT) {
      setFieldError(`反馈内容最多 ${MAX_CONTENT} 字`);
      return;
    }
    if (trimmedContact.length > MAX_CONTACT) {
      setFieldError(`联系方式最多 ${MAX_CONTACT} 字`);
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
        <Button variant="primary">提交反馈</Button>
      </Dialog.Trigger>
      <Dialog.Portal>
        <Dialog.Overlay className="fixed inset-0 z-40 bg-[var(--ws-navy)]/30" />
        <Dialog.Content
          aria-describedby={undefined}
          className="fixed left-1/2 top-1/2 z-50 max-h-[85vh] w-[480px] max-w-[calc(100vw-2rem)] -translate-x-1/2 -translate-y-1/2 overflow-y-auto rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper)] p-6 shadow-[var(--ws-shadow-lg)]"
        >
          <Dialog.Title className="text-base">提交反馈</Dialog.Title>
          <div className="mt-4 flex flex-col gap-3">
            <label htmlFor="fb_category" className="text-xs text-[var(--ws-ink-soft)]">
              分类
            </label>
            <select
              id="fb_category"
              className="ws-input"
              value={category}
              onChange={(e) => setCategory(e.target.value as FeedbackCategory)}
            >
              {CATEGORY_OPTIONS.map(([value, label]) => (
                <option key={value} value={value}>
                  {label}
                </option>
              ))}
            </select>
            <label htmlFor="fb_content" className="text-xs text-[var(--ws-ink-soft)]">
              反馈内容
            </label>
            <textarea
              id="fb_content"
              className="ws-input min-h-32 resize-y"
              placeholder="说说你遇到的问题或想要的改进（最多 4000 字）"
              maxLength={MAX_CONTENT}
              value={content}
              onChange={(e) => setContent(e.target.value)}
            />
            <label htmlFor="fb_contact" className="text-xs text-[var(--ws-ink-soft)]">
              联系方式（可选，便于站主回访）
            </label>
            <input
              id="fb_contact"
              className="ws-input"
              placeholder="邮箱 / 微信号等"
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
                <Button variant="ghost">取消</Button>
              </Dialog.Close>
              <Button
                variant="primary"
                loading={mutation.isPending}
                onClick={submit}
              >
                提交
              </Button>
            </div>
          </div>
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
}
