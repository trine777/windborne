/**
 * 我的技能（owner 库，UX §3.10）：name + version（等宽）+ 锻成时间 + doc chip；
 * 下载走 owner 路径（useOwnerSkillDownload，永不 202）。
 * publish_state 仅数据保留，不渲染 publish/unpublish 入口（范围闸 P2）。
 */
"use client";

import Link from "next/link";
import { useInfiniteQuery } from "@tanstack/react-query";
import { listSkills } from "@/lib/api/endpoints/skills";
import type { Skill } from "@/lib/api/types";
import {
  COPY_DOC_PENDING_CHIP,
  COPY_DOC_PENDING_TOOLTIP,
  errorView,
} from "@/lib/errors";
import { qk } from "@/lib/query/keys";
import { formatDate } from "@/lib/format";
import { SITE_CONTACT_MAILTO } from "@/lib/site";
import {
  useOwnerSkillDownload,
  type OwnerDownloadState,
} from "@/components/download/useOwnerSkillDownload";
import { Button, buttonClasses } from "@/components/ui/Button";
import { Chip } from "@/components/ui/Chip";
import { InfiniteSentinel } from "@/components/ui/InfiniteSentinel";
import { ListSkeleton } from "@/components/ui/Skeleton";

export default function SkillsPage() {
  const q = useInfiniteQuery({
    queryKey: qk.skills,
    queryFn: ({ pageParam }) => listSkills(pageParam),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last) => last.cursor ?? undefined,
  });
  const items = q.data?.pages.flatMap((p) => p.items) ?? [];

  return (
    <div className="ws-fade-up flex flex-col gap-4">
      <h1 className="text-2xl">我的技能</h1>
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
        <div className="flex flex-col items-center gap-4 rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-12">
          <p className="text-sm text-[var(--ws-ink-soft)]">
            还没有锻成的技能——去工作台开始第一次锻造（首锻免费）
          </p>
          <Link href="/forge" className={buttonClasses("primary")}>
            去锻造
          </Link>
        </div>
      ) : (
        <div className="flex flex-col rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)]">
          {items.map((s) => (
            <SkillRow key={s.id} skill={s} />
          ))}
        </div>
      )}
      <InfiniteSentinel
        hasNextPage={Boolean(q.hasNextPage)}
        isFetchingNextPage={q.isFetchingNextPage}
        fetchNextPage={() => void q.fetchNextPage()}
        loadedCount={items.length}
      />
    </div>
  );
}

/** owner 态集（INTERACTION §4.2）：无 preparing/gone */
function ownerButton(state: OwnerDownloadState): {
  label: string;
  disabled: boolean;
  loading: boolean;
  color?: string;
} {
  switch (state.phase) {
    case "idle":
      return { label: "下载", disabled: false, loading: false };
    case "requesting":
    case "downloading":
      return { label: "下载", disabled: true, loading: true };
    case "done":
      return { label: "已开始下载", disabled: false, loading: false, color: "var(--ws-success)" };
    case "notfound":
      return { label: "文件缺失，请联系站主", disabled: true, loading: false, color: "var(--ws-error)" };
    case "denied":
      return { label: "下载不可用", disabled: true, loading: false, color: "var(--ws-error)" };
    case "unavailable":
      return {
        label: `暂不可用，${state.nextRetryInSec}s 后自动重试`,
        disabled: true,
        loading: false,
        color: "var(--ws-warning)",
      };
    case "timeout":
      return { label: "准备超时，点击重试", disabled: false, loading: false, color: "var(--ws-warning)" };
  }
}

function SkillRow({ skill }: { skill: Skill }) {
  const { state, trigger } = useOwnerSkillDownload(skill.id);
  const btn = ownerButton(state);

  return (
    <div className="flex items-center justify-between gap-4 border-b border-[var(--ws-line)] px-4 py-3 last:border-b-0">
      <div className="flex min-w-0 flex-col gap-1">
        <span className="flex items-center gap-2">
          <span className="text-sm">「{skill.name}」</span>
          <span className="ws-mono text-sm text-[var(--ws-ink-soft)]">
            v{skill.version}
          </span>
          {skill.doc_status === "pending" ? (
            <Chip tone="warning" title={COPY_DOC_PENDING_TOOLTIP}>
              {COPY_DOC_PENDING_CHIP}
            </Chip>
          ) : null}
        </span>
        <span className="text-xs text-[var(--ws-ink-faint)]">
          锻成于 {formatDate(skill.created_at)}
        </span>
      </div>
      {state.phase === "notfound" ? (
        // H1：「联系站主」渲染为 mailto 真链接（禁用按钮内链接不可点，改为行内文案+链接）
        <span className="shrink-0 text-sm" style={{ color: "var(--ws-error)" }}>
          文件缺失，请
          <a
            href={SITE_CONTACT_MAILTO}
            className="text-[var(--ws-accent)] underline hover:text-[var(--ws-accent-d)]"
          >
            联系站主
          </a>
        </span>
      ) : (
        <Button
          variant="wind"
          className="shrink-0"
          disabled={btn.disabled}
          loading={btn.loading}
          onClick={trigger}
          style={btn.color ? { color: btn.color, borderColor: btn.color } : undefined}
        >
          {/* unavailable = 禁用 + warning 点 pulse（同 §4.1 视觉对位） */}
          {state.phase === "unavailable" ? (
            <span
              className="ws-pulse inline-block h-2 w-2 rounded-full"
              style={{ backgroundColor: "var(--ws-warning)" }}
              aria-hidden
            />
          ) : null}
          {/* M1 同型：按钮状态文案对读屏播报 */}
          <span role="status" aria-live="polite">
            {btn.label}
          </span>
        </Button>
      )}
    </div>
  );
}
