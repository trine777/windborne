/**
 * 商品页购买交互（INTERACTION §3.1）：前端固定微信支付（O5 provider 必传）→
 * POST /v1/orders（Idempotency-Key）→ 201 → 跳 /pay/[orderNo]。
 * 未登录点购买：401 → 拦截器轮换失败 → 自动跳 /login?next=（§0.1）。
 */
"use client";

import { useRouter } from "next/navigation";
import { useQueryClient } from "@tanstack/react-query";
import { useT } from "@/lib/i18n/provider";
import { createOrder } from "@/lib/api/endpoints/orders";
import type { Product } from "@/lib/api/types";
import { errorView } from "@/lib/errors";
import { useIdempotentMutation } from "@/lib/query/idempotent";
import { onOrderPlaced } from "@/lib/query/invalidation";
import { Button } from "@/components/ui/Button";

export function BuyClient({
  productId,
  product,
}: {
  productId: string;
  product: Product | null;
}) {
  const t = useT();
  const router = useRouter();
  const qc = useQueryClient();

  const order = useIdempotentMutation(
    (vars: { product_id: string; provider: "wechat_vmq" }, key: string) =>
      createOrder(vars, key),
    {
      onSuccess: (o) => {
        onOrderPlaced(qc);
        router.push(`/pay/${o.order_no}`);
      },
    },
  );

  const notPurchasable =
    product !== null && !product.purchasable;
  const err = order.error ?? null;
  const view = err ? errorView(err, t) : null;
  const reorderable =
    err?.code === "ProviderUnavailable" || err?.code === "ErrAmountSlotExhausted";

  return (
    <div className="mt-6 flex flex-col gap-4">
      <div>
        <h2 className="mb-2 text-base">{t("catalog.payMethod")}</h2>
        <div className="flex gap-4 text-sm">
          <span className="rounded-[var(--ws-radius-md)] border border-[var(--ws-accent)] bg-[var(--ws-paper-2)] px-4 py-2">
            ● {t("catalog.payWechat")}
          </span>
        </div>
      </div>

      {notPurchasable || err?.code === "ProductDelisted" ? (
        <p className="text-sm text-[var(--ws-ink-soft)]">
          {t("catalog.notPurchasable")}
        </p>
      ) : (
        <Button
          variant="primary"
          loading={order.isPending}
          onClick={() =>
            order.mutate({ product_id: productId, provider: "wechat_vmq" })
          }
        >
          {t("catalog.buy")} {product ? `¥${product.price}` : ""}
        </Button>
      )}

      {view && err?.code !== "ProductDelisted" ? (
        <div
          className="flex items-center justify-between rounded-[var(--ws-radius-md)] border px-3 py-2 text-xs"
          style={{ borderColor: "var(--ws-error)", color: "var(--ws-error)" }}
        >
          <span>{view.message}</span>
          {reorderable ? (
            <button
              className="shrink-0 underline"
              onClick={() => {
                order.resetIntent(); // 重新下单 = 新幂等键（§0.3 例外）
                order.mutate({ product_id: productId, provider: "wechat_vmq" });
              }}
            >
              {t("catalog.reorder")}
            </button>
          ) : null}
        </div>
      ) : null}

      <p className="text-center text-xs text-[var(--ws-ink-faint)]">
        {t("catalog.afterPayHint")}
      </p>
    </div>
  );
}
