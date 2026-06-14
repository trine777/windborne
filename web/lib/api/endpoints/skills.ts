/**
 * Forge BC — owner 技能读面 + owner 下载（api_spec §7.1/§7.2）。
 * publish/unpublish 入口为 P2 范围闸外，不提供调用函数。
 */
import { apiFetch, apiFetchRaw } from "@/lib/api/client";
import type {
  AssetDetail,
  AssetizeInput,
  Page,
  RenameSkillResult,
  Skill,
  SkillDetail,
} from "@/lib/api/types";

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

/**
 * POST /me/skills/:id/rename（skills_rename_assetize_spec §A）。
 * 改展示名（manifest.name 单源 + name 列同步），版本不变；owner 校验在后端。
 */
export function renameSkill(skillId: string, name: string): Promise<RenameSkillResult> {
  return apiFetch<RenameSkillResult>(`/me/skills/${encodeURIComponent(skillId)}/rename`, {
    method: "POST",
    body: { name },
  });
}

/**
 * POST /me/skills/:id/assetize（skills_rename_assetize_spec §B）：技能资产化为资产库条目。
 * gateway 解析 artifact_ref → entitlement 幂等授予 + asset_details 入库；返回资产详情。
 */
export function assetizeSkill(skillId: string, input: AssetizeInput): Promise<AssetDetail> {
  return apiFetch<AssetDetail>(`/me/skills/${encodeURIComponent(skillId)}/assetize`, {
    method: "POST",
    body: input,
  });
}

/**
 * DELETE /me/skills/:id（forge-0010 §决策1）：软删技能。
 * 后端只打 deleted_at 标记 + 从 /me/skills 列表隐藏，保留对象存储 nail_pack.zip，
 * 误删可由站主恢复；owner 校验在后端。204 No Content。
 */
export function deleteSkill(id: string): Promise<void> {
  return apiFetch<void>(`/me/skills/${encodeURIComponent(id)}`, { method: "DELETE" });
}
