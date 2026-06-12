/**
 * Forge BC（api_spec §5）+ gateway BFF 锻造读面（§7.1）。
 */
import { apiFetch } from "@/lib/api/client";
import type {
  AbandonResult,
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
  input: { intent_brief: string },
  idempotencyKey: string,
): Promise<ForgeAccepted> {
  return apiFetch<ForgeAccepted>("/v1/forge", {
    method: "POST",
    body: input,
    idempotencyKey,
  });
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
