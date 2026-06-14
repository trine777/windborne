/**
 * Entitlement BC — 买家资产（api_spec §4 + §7.1）。
 * 下载端点返回原始 Response：7 态 hook（components/download/useAssetDownload）需要
 * 读 status（200/202/403/410/503）与 Retry-After 头自行分支（INTERACTION §4.1）。
 */
import { apiFetch, apiFetchRaw } from "@/lib/api/client";
import type { AssetDetail, LibraryItem, Page } from "@/lib/api/types";

/** GET /me/library（cursor 分页 O3） */
export function listLibrary(cursor?: string): Promise<Page<LibraryItem>> {
  const q = cursor ? `?cursor=${encodeURIComponent(cursor)}` : "";
  return apiFetch<Page<LibraryItem>>(`/me/library${q}`);
}

/**
 * GET /me/library/detail?asset_ref=（skills_rename_assetize_spec §B）：owner 维度资产详情。
 * asset_ref 走 query 避开对象 key 内 '/' 的路径切分；403 = 无权益。
 */
export function getAssetDetail(assetRef: string): Promise<AssetDetail> {
  return apiFetch<AssetDetail>(`/me/library/detail?asset_ref=${encodeURIComponent(assetRef)}`);
}

/**
 * DELETE /me/library/detail?asset_ref=（entitlement-0003 §决策2）：从资产库软移除条目。
 * asset_ref 走 query 避开对象 key 内 '/' 的路径切分。后端打 removed_at 标记 + 从
 * /me/library 列表隐藏，但底层付费权益记录保留（不影响已付费的所有权），日后可恢复。
 * 204 No Content。
 */
export function removeLibraryAsset(assetRef: string): Promise<void> {
  return apiFetch<void>(`/me/library/detail?asset_ref=${encodeURIComponent(assetRef)}`, {
    method: "DELETE",
  });
}

/**
 * GET /v1/assets/:asset_ref/download（jwt+entitlement）→ 原始 Response。
 * 200 {signed_url, expires_at} | 202 DownloadPending(+Retry-After) | 403 | 410 | 503。
 * 401 已由 apiFetchRaw 单飞行轮换重放透明处理（§0.1）。
 */
export function requestAssetDownloadRaw(
  assetRef: string,
  signal?: AbortSignal,
): Promise<Response> {
  return apiFetchRaw(`/v1/assets/${encodeURIComponent(assetRef)}/download`, {
    signal,
  });
}
