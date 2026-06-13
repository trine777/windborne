/**
 * Commerce BC（api_spec §2）+ gateway BFF 订单读面（§7.1）。
 */
import { apiFetch } from "@/lib/api/client";
import type {
  Order,
  OrderListItem,
  Page,
  Product,
  Provider,
  RechargeQuote,
} from "@/lib/api/types";

/** GET /v1/products/:id（public；marketing 构建时为主，客户端兜底） */
export function getProduct(id: string): Promise<Product> {
  return apiFetch<Product>(`/v1/products/${encodeURIComponent(id)}`);
}

/**
 * GET /v1/recharge/preview?amount=N（public；后端权威折扣报价）。
 * 自填充值金额的实时预览单源——前端不复制折扣表，避免两套真相。
 */
export function previewRecharge(amount: string): Promise<RechargeQuote> {
  return apiFetch<RechargeQuote>(
    `/v1/recharge/preview?amount=${encodeURIComponent(amount)}`,
  );
}

/**
 * POST /v1/orders → 201 Order{order_no, status:"placed", amount, currency, pay_info}。
 * provider 必传（✅O5）；必带 Idempotency-Key（INTERACTION §0.3）。
 * amount 可选：credits_pack 自填金额充值时传人民币金额（元）；折扣与到账积分
 * 一律后端按金额计算，前端不传积分/折扣（防篡改，PRICING §0/§1）。
 */
export function createOrder(
  input: { product_id: string; provider: Provider; amount?: string },
  idempotencyKey: string,
): Promise<Order> {
  return apiFetch<Order>("/v1/orders", {
    method: "POST",
    body: input,
    idempotencyKey,
  });
}

/** GET /v1/orders/:order_no（jwt+owner；placed 态含 pay_info 透传 ✅B1；收银台 3s 轮询） */
export function getOrder(orderNo: string): Promise<Order> {
  return apiFetch<Order>(`/v1/orders/${encodeURIComponent(orderNo)}`);
}

/** GET /me/orders（cursor 分页 O3） */
export function listOrders(cursor?: string): Promise<Page<OrderListItem>> {
  const q = cursor ? `?cursor=${encodeURIComponent(cursor)}` : "";
  return apiFetch<Page<OrderListItem>>(`/me/orders${q}`);
}
