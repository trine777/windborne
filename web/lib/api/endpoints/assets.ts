/**
 * Entitlement BC — 买家资产（api_spec §4 + §7.1）。
 * 下载端点返回原始 Response：7 态 hook（components/download/useAssetDownload）需要
 * 读 status（200/202/403/410/503）与 Retry-After 头自行分支（INTERACTION §4.1）。
 */
import { apiFetch, apiFetchRaw } from "@/lib/api/client";
import type { LibraryItem, Page } from "@/lib/api/types";

/** GET /me/library（cursor 分页 O3） */
export function listLibrary(cursor?: string): Promise<Page<LibraryItem>> {
  const q = cursor ? `?cursor=${encodeURIComponent(cursor)}` : "";
  return apiFetch<Page<LibraryItem>>(`/me/library${q}`);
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
