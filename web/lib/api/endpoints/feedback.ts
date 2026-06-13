/**
 * 用户反馈（admin_console_spec §3 A1 提交 + U1/U2 读取）：
 * gateway JWT 校验后注入 X-Account-Id 转发 admin 服务，仅本人可读。
 */
import { apiFetch } from "@/lib/api/client";
import type {
  FeedbackCategory,
  FeedbackCreated,
  FeedbackItem,
  Page,
} from "@/lib/api/types";

/** POST /v1/feedback → 201（必带 Idempotency-Key，INTERACTION §0.3） */
export function createFeedback(
  input: { category: FeedbackCategory; content: string; contact?: string },
  idempotencyKey: string,
): Promise<FeedbackCreated> {
  return apiFetch<FeedbackCreated>("/v1/feedback", {
    method: "POST",
    body: input,
    idempotencyKey,
  });
}

/** GET /v1/feedback（cursor 分页 O3；仅当前账号自己的反馈） */
export function listMyFeedback(cursor?: string): Promise<Page<FeedbackItem>> {
  const q = cursor ? `?cursor=${encodeURIComponent(cursor)}` : "";
  return apiFetch<Page<FeedbackItem>>(`/v1/feedback${q}`);
}

/** GET /v1/feedback/:id（归属校验：非本人 404，与不存在同形） */
export function getMyFeedback(id: string): Promise<FeedbackItem> {
  return apiFetch<FeedbackItem>(`/v1/feedback/${encodeURIComponent(id)}`);
}
