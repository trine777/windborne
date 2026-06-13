/**
 * 数据失效矩阵（INTERACTION_SPEC §6.2）：mutation/观测到的事件 → invalidate。
 * 页面禁止散写 invalidate 组合，一律调用本表函数。
 */
import type { QueryClient } from "@tanstack/react-query";
import type { ProductKind } from "@/lib/api/types";
import { qk } from "./keys";

function inv(qc: QueryClient, key: readonly unknown[]): void {
  void qc.invalidateQueries({ queryKey: key });
}

/** POST /me/profile/identities 成功 → ['profile']（新增钱包绑定行） */
export function onWalletIdentityBound(qc: QueryClient): void {
  inv(qc, qk.profile);
}

/** POST /v1/forge 成功 202 → ['forge','jobs'] ['wallet'] ['dashboard']（新 job + reserve 占用） */
export function onForgeAccepted(qc: QueryClient): void {
  inv(qc, qk.forgeJobs);
  inv(qc, qk.wallet);
  inv(qc, qk.dashboard);
}

/** 进度轮询观测到 status=done → ['wallet'] ['skills'] ['forge','jobs'] ['dashboard']（commit/commit_free 扣费、新 skill 行） */
export function onForgeDone(qc: QueryClient): void {
  inv(qc, qk.wallet);
  inv(qc, qk.skills);
  inv(qc, qk.forgeJobs);
  inv(qc, qk.dashboard);
}

/** 进度轮询观测到 status=failed/rejected → ['wallet'] ['forge','jobs'] ['dashboard']（release 复原，含首免配额复原） */
export function onForgeFailedOrRejected(qc: QueryClient): void {
  inv(qc, qk.wallet);
  inv(qc, qk.forgeJobs);
  inv(qc, qk.dashboard);
}

/** POST /v1/forge/:id/abandon 成功 → ['forge','job', id]（乐观后校正）['forge','jobs'] ['wallet'] */
export function onAbandonSettled(qc: QueryClient, id: string): void {
  inv(qc, qk.forgeJob(id));
  inv(qc, qk.forgeJobs);
  inv(qc, qk.wallet);
}

/** POST /v1/orders 成功 201 → ['orders']（新订单行） */
export function onOrderPlaced(qc: QueryClient): void {
  inv(qc, qk.orders);
}

/** 收银台观测到 status=fulfilled（按商品类型分支） */
export function onOrderFulfilled(
  qc: QueryClient,
  orderNo: string,
  kind: ProductKind,
): void {
  if (kind === "credits_pack") {
    inv(qc, qk.wallet);
    inv(qc, qk.walletLedger);
  } else {
    inv(qc, qk.library);
  }
  inv(qc, qk.orders);
  inv(qc, qk.order(orderNo));
  inv(qc, qk.dashboard);
}

/** 收银台观测到 status=expired → ['orders'] ['orders',orderNo]（终态落列表） */
export function onOrderExpired(qc: QueryClient, orderNo: string): void {
  inv(qc, qk.orders);
  inv(qc, qk.order(orderNo));
}

/** POST /v1/feedback 成功 201 → ['feedback']（新反馈行） */
export function onFeedbackSubmitted(qc: QueryClient): void {
  inv(qc, qk.feedback);
}

/** 改密成功 / 登出 / refresh 终败 / AccountSuspended → 全清（会话边界） */
export function onSessionBoundary(qc: QueryClient): void {
  qc.clear();
}
