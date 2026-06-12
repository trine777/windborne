/**
 * Forge BC — owner 技能读面 + owner 下载（api_spec §7.1/§7.2）。
 * publish/unpublish 入口为 P2 范围闸外，不提供调用函数。
 */
import { apiFetch, apiFetchRaw } from "@/lib/api/client";
import type { Page, Skill, SkillDetail } from "@/lib/api/types";

/** GET /me/skills（cursor 分页 O3） */
export function listSkills(cursor?: string): Promise<Page<Skill>> {
  const q = cursor ? `?cursor=${encodeURIComponent(cursor)}` : "";
  return apiFetch<Page<Skill>>(`/me/skills${q}`);
}

/** GET /me/skills/:id（✅裁决 M4：技能名/版本 = manifest.name / manifest.version） */
export function getSkill(id: string): Promise<SkillDetail> {
  return apiFetch<SkillDetail>(`/me/skills/${encodeURIComponent(id)}`);
}

/**
 * GET /me/skills/:id/download（owner 路径，凭所有权签 URL，永不 202——水域 §3）→ 原始 Response。
 * 200 {signed_url, expires_at} | 404 ErrNotFound | 403 SkillNotOwned（工程面） | 503。
 */
export function requestOwnerSkillDownloadRaw(
  skillId: string,
  signal?: AbortSignal,
): Promise<Response> {
  return apiFetchRaw(`/me/skills/${encodeURIComponent(skillId)}/download`, {
    signal,
  });
}
