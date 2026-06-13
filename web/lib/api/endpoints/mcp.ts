/**
 * windborne-mcp 自托管二进制分发（mcp_access_spec §9）。
 * 全程同源于 windborneos.com：清单 + 校验 + 二进制都由 gateway 公开端点提供，
 * 用户无需 Git/GitHub 或 Go 工具链即可下载到能直接运行的二进制。
 */
import { apiFetch } from "@/lib/api/client";
import type { McpReleaseManifest } from "@/lib/api/types";

/** 发布清单端点（公开，无需鉴权；未发布时 404） */
export const MCP_RELEASE_MANIFEST_PATH = "/v1/mcp/releases/manifest.json";
/** sha256 校验清单端点（公开） */
export const MCP_RELEASE_CHECKSUMS_PATH = "/v1/mcp/releases/checksums.txt";

/** 某平台二进制的同源直链：浏览器导航即下载（Content-Disposition: attachment） */
export function mcpReleaseDownloadPath(os: string, arch: string): string {
  return `/v1/mcp/releases/${encodeURIComponent(os)}/${encodeURIComponent(arch)}`;
}

/** GET /v1/mcp/releases/manifest.json → 平台矩阵 + 版本 + sha256（未发布 → 抛 ErrNotFound） */
export function getMcpReleaseManifest(): Promise<McpReleaseManifest> {
  return apiFetch<McpReleaseManifest>(MCP_RELEASE_MANIFEST_PATH);
}
