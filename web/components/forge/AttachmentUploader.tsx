/**
 * 附件上传控件（forge-0008 §A / INTERACTION §2.1）：
 * - 用户带入的「额外原料」：文本类（md/txt/csv/json）正文喂流水线，
 *   二进制（pdf/图片）仅记元信息并在 nail 标注 provenance（不假装解析）。
 * - 上传走 /v1/forge/attachments（multipart），首传由后端生成 draft_id，
 *   后续聚合同一 draft_id；提交锻造时把 draft_id 作 attachment_draft_id 原子绑定。
 * - 限制：单文件 ≤5MiB、至多 5 个（与后端默认对齐；越限后端回 UPLOAD_NOT_SUPPORTED）。
 */
"use client";

import { useEffect, useRef, useState } from "react";
import {
  deleteForgeAttachment,
  listForgeAttachments,
  uploadForgeAttachment,
} from "@/lib/api/endpoints/forge";
import type { AttachmentView } from "@/lib/api/types";
import { errorView } from "@/lib/errors";
import { formatBytes } from "@/lib/format";
import { useLocale, useT } from "@/lib/i18n/provider";

export const ATTACHMENT_MAX_COUNT = 5;
export const ATTACHMENT_MAX_BYTES = 5 * 1024 * 1024;
export const ATTACHMENT_ACCEPT =
  ".md,.txt,.csv,.json,.pdf,.png,.jpg,.jpeg,.webp,.gif," +
  "text/markdown,text/plain,text/csv,application/json,application/pdf," +
  "image/png,image/jpeg,image/webp,image/gif";

export function AttachmentUploader({
  disabled = false,
  initialDraftId,
  onDraftIdChange,
}: {
  disabled?: boolean;
  /** Restores the server-owned draft after a recharge round trip. */
  initialDraftId?: string;
  /** 首个附件上传成功后回传 draft_id；全部删除后回传 undefined */
  onDraftIdChange: (draftId: string | undefined) => void;
}) {
  const t = useT();
  const { locale } = useLocale();
  const [items, setItems] = useState<AttachmentView[]>([]);
  const [draftId, setDraftId] = useState<string | undefined>();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const inputRef = useRef<HTMLInputElement>(null);
  const restoredDraftRef = useRef<string | undefined>(undefined);

  useEffect(() => {
    if (!initialDraftId || restoredDraftRef.current === initialDraftId) return;
    restoredDraftRef.current = initialDraftId;
    let cancelled = false;
    setBusy(true);
    setError(null);
    void listForgeAttachments(initialDraftId)
      .then((res) => {
        if (cancelled) return;
        setDraftId(initialDraftId);
        setItems(res.items);
        onDraftIdChange(res.items.length > 0 ? initialDraftId : undefined);
      })
      .catch((e) => {
        if (!cancelled) setError(errorView(e, t).message);
      })
      .finally(() => {
        if (!cancelled) setBusy(false);
      });
    return () => {
      cancelled = true;
    };
  }, [initialDraftId, onDraftIdChange, t]);

  async function onFiles(files: FileList | null) {
    if (!files || files.length === 0) return;
    setError(null);
    let nextDraft = draftId;
    const accepted = [...files];
    for (const file of accepted) {
      if (items.length >= ATTACHMENT_MAX_COUNT) {
        setError(t("forge.attachmentsMaxCount", { max: ATTACHMENT_MAX_COUNT }));
        break;
      }
      if (file.size > ATTACHMENT_MAX_BYTES) {
        setError(
          t("forge.attachmentsOverSize", {
            name: file.name,
            max: formatBytes(ATTACHMENT_MAX_BYTES, locale),
          }),
        );
        continue;
      }
      setBusy(true);
      try {
        const res = await uploadForgeAttachment(file, nextDraft);
        nextDraft = res.draft_id;
        setDraftId(res.draft_id);
        onDraftIdChange(res.draft_id);
        setItems((prev) => [...prev, res.attachment]);
      } catch (e) {
        setError(errorView(e, t).message);
      } finally {
        setBusy(false);
      }
    }
    if (inputRef.current) inputRef.current.value = "";
  }

  async function remove(id: string) {
    setError(null);
    try {
      await deleteForgeAttachment(id);
    } catch (e) {
      setError(errorView(e, t).message);
      return;
    }
    setItems((prev) => {
      const next = prev.filter((a) => a.id !== id);
      if (next.length === 0) {
        setDraftId(undefined);
        onDraftIdChange(undefined);
      }
      return next;
    });
  }

  const full = items.length >= ATTACHMENT_MAX_COUNT;

  return (
    <div className="mt-4">
      <div className="flex items-center justify-between">
        <label className="text-sm text-[var(--ws-ink-soft)]">
          {t("forge.attachmentsLabel")}
          <span className="ms-2 text-xs text-[var(--ws-ink-faint)]">
            {t("forge.attachmentsLabelHint")}
          </span>
        </label>
        <button
          type="button"
          className="text-xs underline text-[var(--ws-accent)] disabled:opacity-50 disabled:no-underline"
          disabled={disabled || busy || full}
          onClick={() => inputRef.current?.click()}
        >
          {busy ? t("forge.attachmentsUploading") : t("forge.attachmentsAdd")}
        </button>
        <input
          ref={inputRef}
          type="file"
          multiple
          accept={ATTACHMENT_ACCEPT}
          className="hidden"
          disabled={disabled || busy || full}
          onChange={(e) => void onFiles(e.target.files)}
        />
      </div>

      {items.length > 0 ? (
        <ul className="mt-2 flex flex-col gap-1">
          {items.map((a) => (
            <li
              key={a.id}
              className="flex items-center justify-between rounded-[var(--ws-radius-sm)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] px-3 py-2 text-xs"
            >
              <span className="flex min-w-0 items-center gap-2">
                <span className="truncate">{a.filename}</span>
                <span className="shrink-0 text-[var(--ws-ink-faint)]">
                  {formatBytes(a.size_bytes, locale)}
                  {a.kind === "binary"
                    ? t("forge.attachmentSourceOnlyInline")
                    : ""}
                </span>
              </span>
              <button
                type="button"
                className="ms-3 shrink-0 underline text-[var(--ws-ink-soft)] hover:text-[var(--ws-error)] disabled:opacity-50"
                disabled={disabled}
                onClick={() => void remove(a.id)}
              >
                {t("forge.attachmentRemove")}
              </button>
            </li>
          ))}
        </ul>
      ) : (
        <p className="mt-2 text-xs text-[var(--ws-ink-faint)]">
          {t("forge.attachmentsHelp")}
        </p>
      )}

      {error ? (
        <p className="mt-2 text-xs" style={{ color: "var(--ws-error)" }}>
          {error}
        </p>
      ) : null}
    </div>
  );
}
