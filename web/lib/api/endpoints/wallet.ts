/**
 * Wallet 读面 + dashboard 读模型（api_spec §7.1，gateway BFF）。
 */
import { apiFetch } from "@/lib/api/client";
import type { Dashboard, LedgerEntry, Page, Wallet } from "@/lib/api/types";

/** GET /me/wallet → {balance, reserved, available, free_forge_quota}（O8 透传 quota） */
export function getWallet(): Promise<Wallet> {
  return apiFetch<Wallet>("/me/wallet");
}

/** GET /me/wallet/ledger（cursor 分页 O3） */
export function listLedger(cursor?: string): Promise<Page<LedgerEntry>> {
  const q = cursor ? `?cursor=${encodeURIComponent(cursor)}` : "";
  return apiFetch<Page<LedgerEntry>>(`/me/wallet/ledger${q}`);
}

/** GET /me/dashboard（degraded 分区 = 数据键缺失，开口#4） */
export function getDashboard(): Promise<Dashboard> {
  return apiFetch<Dashboard>("/me/dashboard");
}
