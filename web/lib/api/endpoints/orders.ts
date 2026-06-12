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
} from "@/lib/api/types";

/** GET /v1/products/:id（public；marketing 构建时为主，客户端兜底） */
export function getProduct(id: string): Promise<Product> {
  return apiFetch<Product>(`/v1/products/${encodeURIComponent(id)}`);
}

/**
 * POST /v1/orders → 201 Order{order_no, status:"placed", amount, currency, pay_info}。
 * provider 必传（✅O5）；必带 Idempotency-Key（INTERACTION §0.3）。
 */
export function createOrder(
  input: { product_id: string; provider: Provider },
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
