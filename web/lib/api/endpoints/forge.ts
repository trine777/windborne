/**
 * Forge BC（api_spec §5）+ gateway BFF 锻造读面（§7.1）。
 */
import { apiFetch } from "@/lib/api/client";
import type {
  AbandonResult,
  AttachmentView,
  ForgeAccepted,
  ForgeJob,
  ForgeJobListItem,
  Page,
} from "@/lib/api/types";

/**
 * POST /v1/forge → 202 {forge_id, status:"queued"}（202 不是错误，正常返回）。
 * v0.2 提交 body 仅 {intent_brief}（✅裁决 M2：materials_ref 不出现在 UI）。
 * 必带 Idempotency-Key（INTERACTION §0.3）。
 */
export function createForge(
  input: { intent_brief: string; attachment_draft_id?: string },
  idempotencyKey: string,
): Promise<ForgeAccepted> {
  return apiFetch<ForgeAccepted>("/v1/forge", {
    method: "POST",
    body: input,
    idempotencyKey,
  });
}

/** 上传回执（forge-0008 §A）：draft_id 首传由后端生成，后续传同一个聚合 */
export interface AttachmentUploadResult {
  draft_id: string;
  attachment: AttachmentView;
}

/**
 * POST /v1/forge/attachments（multipart）→ 201 {draft_id, attachment}。
 * 首次上传不带 draftId（后端生成），后续传同一 draftId 聚合到一组；
 * 提交锻造时把 draft_id 作为 attachment_draft_id 带上即原子绑定。
 */
export function uploadForgeAttachment(
  file: File,
  draftId?: string,
): Promise<AttachmentUploadResult> {
  const form = new FormData();
  form.append("file", file);
  if (draftId) form.append("draft_id", draftId);
  return apiFetch<AttachmentUploadResult>("/v1/forge/attachments", {
    method: "POST",
    formData: form,
  });
}

/** GET /v1/forge/attachments?draft_id= → {items}（提交页回显已传附件） */
export function listForgeAttachments(
  draftId: string,
): Promise<{ items: AttachmentView[] }> {
  return apiFetch<{ items: AttachmentView[] }>(
    `/v1/forge/attachments?draft_id=${encodeURIComponent(draftId)}`,
  );
}

/** DELETE /v1/forge/attachments/:id → 200（仅未绑定的附件可删） */
export function deleteForgeAttachment(id: string): Promise<{ deleted: boolean }> {
  return apiFetch<{ deleted: boolean }>(
    `/v1/forge/attachments/${encodeURIComponent(id)}`,
    { method: "DELETE" },
  );
}

/**
 * POST /v1/forge/:id/clarify → 200 ForgeJob（澄清回答，零扣费；回 queued 续锻）。
 * skip=true 表示跳过澄清，按已声明默认继续。
 */
export function answerForgeClarify(
  id: string,
  input: { turn_id: string; answer?: string; skip?: boolean },
): Promise<ForgeJob> {
  return apiFetch<ForgeJob>(`/v1/forge/${encodeURIComponent(id)}/clarify`, {
    method: "POST",
    body: input,
  });
}

/**
 * POST /v1/forge/:id/decomposition → 200 ForgeJob（分解选择闸决策，
 * forge_order_loop_spec §13.4）。计费 commit 发生在本次决策之后；幂等。
 * action="continue"：按当前档对全部 N 个包计费（over_limit 时被后端拒，须先裁剪）。
 * action="subset"：keep_indices 勾选保留的包下标（≤max_packages），按裁后档位计费。
 */
export function decideForgeDecomposition(
  id: string,
  input: { action: "continue" | "subset"; keep_indices?: number[] },
): Promise<ForgeJob> {
  return apiFetch<ForgeJob>(
    `/v1/forge/${encodeURIComponent(id)}/decomposition`,
    { method: "POST", body: input },
  );
}

/** GET /v1/forge/:id（轮询：2s 起，30s 后退 5s，终态停——FRONTEND §6） */
export function getForgeJob(id: string): Promise<ForgeJob> {
  return apiFetch<ForgeJob>(`/v1/forge/${encodeURIComponent(id)}`);
}

/** POST /v1/forge/:id/abandon → 200 {status:"rejected"|"failed"}（天然幂等，终态重放返当前态） */
export function abandonForge(id: string): Promise<AbandonResult> {
  return apiFetch<AbandonResult>(
    `/v1/forge/${encodeURIComponent(id)}/abandon`,
    { method: "POST", body: {} },
  );
}

/** GET /me/forge-jobs（cursor 分页 O3） */
export function listForgeJobs(cursor?: string): Promise<Page<ForgeJobListItem>> {
  const q = cursor ? `?cursor=${encodeURIComponent(cursor)}` : "";
  return apiFetch<Page<ForgeJobListItem>>(`/me/forge-jobs${q}`);
}
