/**
 * 我的技能（owner 库，UX §3.10）：name + version（等宽）+ 锻成时间；
 * 下载走 owner 路径（useOwnerSkillDownload，永不 202）。
 * publish_state 仅数据保留，不渲染 publish/unpublish 入口（范围闸 P2）。
 */
"use client";

import * as React from "react";
import Link from "next/link";
import { useInfiniteQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import {
  assetizeSkill,
  deleteSkill,
  listSkills,
  renameSkill,
} from "@/lib/api/endpoints/skills";
import type { AssetCategory, Skill } from "@/lib/api/types";
import { errorView } from "@/lib/errors";
import { qk } from "@/lib/query/keys";
import { formatDate } from "@/lib/format";
import { ASSET_CATEGORY_LABELS } from "@/lib/catalog";
import { SITE_CONTACT_MAILTO } from "@/lib/site";
import { toast } from "@/lib/toast";
import {
  useOwnerSkillDownload,
  type OwnerDownloadState,
} from "@/components/download/useOwnerSkillDownload";
import { Button, buttonClasses } from "@/components/ui/Button";
import { DeleteConfirmModal } from "@/components/ui/DeleteConfirmModal";
import { InfiniteSentinel } from "@/components/ui/InfiniteSentinel";
import { Modal } from "@/components/ui/Modal";
import { ListSkeleton } from "@/components/ui/Skeleton";
import { useLocale, useT } from "@/lib/i18n/provider";

/** t 函数类型（传入 ownerButton 取按钮态文案） */
type TFn = (path: string, vars?: Record<string, string | number>) => string;

const NAME_MAX = 80;
const TITLE_MAX = 120;
const SUMMARY_MAX = 600;
const POSITIONING_MAX = 280;
const TAGS_MAX = 12;
const TAG_MAX = 24;

const CATEGORY_OPTIONS: AssetCategory[] = ["skill", "dataset", "prompt", "doc", "other"];

export default function SkillsPage() {
  const t = useT();
  const q = useInfiniteQuery({
    queryKey: qk.skills,
    queryFn: ({ pageParam }) => listSkills(pageParam),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last) => last.cursor ?? undefined,
  });
  const items = q.data?.pages.flatMap((p) => p.items) ?? [];

  return (
    <div className="ws-fade-up flex flex-col gap-4">
      <h1 className="text-2xl">{t("me.skillsTitle")}</h1>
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
        <div className="flex flex-col items-center gap-4 rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-12">
          <p className="text-sm text-[var(--ws-ink-soft)]">
            {t("me.skillsEmpty")}
          </p>
          <Link href="/forge" className={buttonClasses("primary")}>
            {t("me.skillsToForge")}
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
function ownerButton(state: OwnerDownloadState, t: TFn): {
  label: string;
  disabled: boolean;
  loading: boolean;
  color?: string;
} {
  switch (state.phase) {
    case "idle":
      return { label: t("me.skillsDownload"), disabled: false, loading: false };
    case "requesting":
    case "downloading":
      return { label: t("me.skillsDownload"), disabled: true, loading: true };
    case "done":
      return { label: t("me.skillsDownloadStarted"), disabled: false, loading: false, color: "var(--ws-success)" };
    case "notfound":
      return { label: t("me.skillsFileMissing"), disabled: true, loading: false, color: "var(--ws-error)" };
    case "denied":
      return { label: t("me.skillsDownloadUnavailable"), disabled: true, loading: false, color: "var(--ws-error)" };
    case "unavailable":
      return {
        label: t("me.skillsRetryIn", { n: state.nextRetryInSec }),
        disabled: true,
        loading: false,
        color: "var(--ws-warning)",
      };
    case "timeout":
      return { label: t("me.skillsTimeoutRetry"), disabled: false, loading: false, color: "var(--ws-warning)" };
  }
}

function SkillRow({ skill }: { skill: Skill }) {
  const t = useT();
  const { locale } = useLocale();
  const { state, trigger } = useOwnerSkillDownload(skill.id);
  const btn = ownerButton(state, t);
  const [renaming, setRenaming] = React.useState(false);
  const [assetizing, setAssetizing] = React.useState(false);
  const [deleting, setDeleting] = React.useState(false);
  const qc = useQueryClient();
  const del = useMutation({
    mutationFn: () => deleteSkill(skill.id),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: qk.skills });
      void qc.invalidateQueries({ queryKey: qk.skill(skill.id) });
      toast("success", t("me.skillsDeleted"));
      setDeleting(false);
    },
    onError: (e) => toast("error", errorView(e, t).message),
  });

  return (
    <div className="flex items-center justify-between gap-4 border-b border-[var(--ws-line)] px-4 py-3 last:border-b-0">
      <div className="flex min-w-0 flex-col gap-1">
        <span className="flex items-center gap-2">
          <span className="text-sm">「{skill.name}」</span>
          <span className="ws-mono text-sm text-[var(--ws-ink-soft)]">
            v{skill.version}
          </span>
        </span>
        <span className="text-xs text-[var(--ws-ink-faint)]">
          {t("me.skillsForgedAt", { date: formatDate(skill.created_at, locale) })}
        </span>
      </div>
      <div className="flex shrink-0 items-center gap-2">
        <Button variant="ghost" className="px-3" onClick={() => setRenaming(true)}>
          {t("me.skillsRename")}
        </Button>
        <Button variant="secondary" className="px-3" onClick={() => setAssetizing(true)}>
          {t("me.skillsAssetize")}
        </Button>
        <Button
          variant="ghost"
          className="px-3"
          style={{ color: "var(--ws-error)" }}
          onClick={() => setDeleting(true)}
        >
          {t("me.skillsDelete")}
        </Button>
        {state.phase === "notfound" ? (
          // H1：「联系站主」渲染为 mailto 真链接（禁用按钮内链接不可点，改为行内文案+链接）
          <span className="text-sm" style={{ color: "var(--ws-error)" }}>
            {t("me.skillsFileMissingInline")}
            <a
              href={SITE_CONTACT_MAILTO}
              className="text-[var(--ws-accent)] underline hover:text-[var(--ws-accent-d)]"
            >
              {t("me.skillsContactOwner")}
            </a>
          </span>
        ) : (
          <Button
            variant="wind"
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
      {renaming ? (
        <RenameModal skill={skill} onClose={() => setRenaming(false)} />
      ) : null}
      {assetizing ? (
        <AssetizeModal skill={skill} onClose={() => setAssetizing(false)} />
      ) : null}
      {deleting ? (
        <DeleteConfirmModal
          title={t("me.skillsDeleteTitle")}
          itemLabel={skill.name}
          onConfirm={() => del.mutate()}
          onClose={() => setDeleting(false)}
          busy={del.isPending}
        />
      ) : null}
    </div>
  );
}

function fieldLabel(text: string, hint?: string) {
  return (
    <span className="flex items-baseline justify-between text-xs text-[var(--ws-ink-soft)]">
      <span>{text}</span>
      {hint ? <span className="text-[var(--ws-ink-faint)]">{hint}</span> : null}
    </span>
  );
}

const inputClass =
  "w-full rounded-[var(--ws-radius-sm)] border border-[var(--ws-line)] bg-[var(--ws-paper)] px-3 py-2 text-sm focus:border-[var(--ws-accent)] focus:outline-none";

function RenameModal({ skill, onClose }: { skill: Skill; onClose: () => void }) {
  const t = useT();
  const qc = useQueryClient();
  const [name, setName] = React.useState(skill.name);
  const m = useMutation({
    mutationFn: (next: string) => renameSkill(skill.id, next),
    onSuccess: (res) => {
      void qc.invalidateQueries({ queryKey: qk.skills });
      void qc.invalidateQueries({ queryKey: qk.skill(skill.id) });
      toast("success", t("me.skillsRenamedTo", { name: res.name }));
      onClose();
    },
    onError: (e) => toast("error", errorView(e, t).message),
  });

  const trimmed = name.trim();
  const tooLong = [...trimmed].length > NAME_MAX;
  const valid = trimmed.length > 0 && !tooLong;

  return (
    <Modal open title={t("me.skillsRenameTitle")} onClose={onClose} busy={m.isPending}>
      <form
        className="flex flex-col gap-3"
        onSubmit={(e) => {
          e.preventDefault();
          if (valid) m.mutate(trimmed);
        }}
      >
        <label className="flex flex-col gap-1">
          {fieldLabel(t("me.skillsDisplayName"), `${[...trimmed].length}/${NAME_MAX}`)}
          <input
            className={inputClass}
            value={name}
            autoFocus
            onChange={(e) => setName(e.target.value)}
            placeholder={t("me.skillsNamePlaceholder")}
          />
        </label>
        <p className="text-xs text-[var(--ws-ink-faint)]">
          {t("me.skillsRenameNote", { version: skill.version })}
        </p>
        <div className="flex justify-end gap-2">
          <Button type="button" variant="ghost" onClick={onClose} disabled={m.isPending}>
            {t("common.cancel")}
          </Button>
          <Button type="submit" variant="primary" loading={m.isPending} disabled={!valid}>
            {t("common.save")}
          </Button>
        </div>
      </form>
    </Modal>
  );
}

function AssetizeModal({ skill, onClose }: { skill: Skill; onClose: () => void }) {
  const t = useT();
  const qc = useQueryClient();
  const [title, setTitle] = React.useState(skill.name);
  const [summary, setSummary] = React.useState("");
  const [category, setCategory] = React.useState<AssetCategory>("skill");
  const [tagsRaw, setTagsRaw] = React.useState("");
  const [positioning, setPositioning] = React.useState("");

  const tags = tagsRaw
    .split(/[,，\s]+/)
    .map((t) => t.trim())
    .filter(Boolean);
  const tagsTooMany = tags.length > TAGS_MAX;
  const tagTooLong = tags.some((t) => [...t].length > TAG_MAX);
  const trimmedTitle = title.trim();
  const valid =
    trimmedTitle.length > 0 &&
    [...trimmedTitle].length <= TITLE_MAX &&
    [...summary].length <= SUMMARY_MAX &&
    [...positioning].length <= POSITIONING_MAX &&
    !tagsTooMany &&
    !tagTooLong;

  const m = useMutation({
    mutationFn: () =>
      assetizeSkill(skill.id, {
        title: trimmedTitle,
        summary: summary.trim() || undefined,
        category,
        tags,
        positioning: positioning.trim() || undefined,
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: qk.library });
      toast("success", t("me.skillsAssetizedToast"), {
        action: { label: t("me.skillsAssetizeGoLibrary"), href: "/library" },
      });
      onClose();
    },
    onError: (e) => toast("error", errorView(e, t).message),
  });

  return (
    <Modal open title={t("me.skillsAssetizeTitle")} onClose={onClose} busy={m.isPending}>
      <form
        className="flex flex-col gap-3"
        onSubmit={(e) => {
          e.preventDefault();
          if (valid) m.mutate();
        }}
      >
        <p className="text-xs text-[var(--ws-ink-soft)]">
          {t("me.skillsAssetizeIntro", { name: skill.name })}
        </p>
        <label className="flex flex-col gap-1">
          {fieldLabel(t("me.skillsTitleLabel"), `${[...title].length}/${TITLE_MAX}`)}
          <input
            className={inputClass}
            value={title}
            autoFocus
            onChange={(e) => setTitle(e.target.value)}
            placeholder={t("me.skillsTitlePlaceholder")}
          />
        </label>
        <label className="flex flex-col gap-1">
          {fieldLabel(t("me.skillsSummaryLabel"), `${[...summary].length}/${SUMMARY_MAX}`)}
          <textarea
            className={`${inputClass} min-h-[72px] resize-y`}
            value={summary}
            onChange={(e) => setSummary(e.target.value)}
            placeholder={t("me.skillsSummaryPlaceholder")}
          />
        </label>
        <label className="flex flex-col gap-1">
          {fieldLabel(t("me.skillsCategoryLabel"))}
          <select
            className={inputClass}
            value={category}
            onChange={(e) => setCategory(e.target.value as AssetCategory)}
          >
            {CATEGORY_OPTIONS.map((c) => (
              <option key={c} value={c}>
                {t(ASSET_CATEGORY_LABELS[c])}
              </option>
            ))}
          </select>
        </label>
        <label className="flex flex-col gap-1">
          {fieldLabel(t("me.skillsTagsLabel"), t("me.skillsTagsHint", { max: TAGS_MAX }))}
          <input
            className={inputClass}
            value={tagsRaw}
            onChange={(e) => setTagsRaw(e.target.value)}
            placeholder={t("me.skillsTagsPlaceholder")}
          />
          {tagsTooMany || tagTooLong ? (
            <span className="text-xs" style={{ color: "var(--ws-error)" }}>
              {t("me.skillsTagsError", { maxTags: TAGS_MAX, maxTag: TAG_MAX })}
            </span>
          ) : null}
        </label>
        <label className="flex flex-col gap-1">
          {fieldLabel(t("me.skillsPositioningLabel"), `${[...positioning].length}/${POSITIONING_MAX}`)}
          <textarea
            className={`${inputClass} min-h-[56px] resize-y`}
            value={positioning}
            onChange={(e) => setPositioning(e.target.value)}
            placeholder={t("me.skillsPositioningPlaceholder")}
          />
        </label>
        <div className="flex justify-end gap-2">
          <Button type="button" variant="ghost" onClick={onClose} disabled={m.isPending}>
            {t("common.cancel")}
          </Button>
          <Button type="submit" variant="primary" loading={m.isPending} disabled={!valid}>
            {t("me.skillsAssetizeTitle")}
          </Button>
        </div>
      </form>
    </Modal>
  );
}
