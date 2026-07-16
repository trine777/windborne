/**
 * 商品页购买交互（INTERACTION §3.1）：provider 单选（下单时锁定，O5 必传）→
 * POST /v1/orders（Idempotency-Key）→ 201 → 跳 /pay/[orderNo]。
 * 未登录点购买：401 → 拦截器轮换失败 → 自动跳 /login?next=（§0.1）。
 */
"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { useT } from "@/lib/i18n/provider";
import { createOrder } from "@/lib/api/endpoints/orders";
import type { Product, Provider } from "@/lib/api/types";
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
  const [provider, setProvider] = useState<Provider>("wechat_vmq");
  const isUsdt = provider !== "wechat_vmq";

  const order = useIdempotentMutation(
    (vars: { product_id: string; provider: Provider }, key: string) =>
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
          <label className="flex cursor-pointer items-center gap-2">
            <input
              type="radio"
              name="provider"
              checked={provider === "wechat_vmq"}
              onChange={() => setProvider("wechat_vmq")}
            />
            {t("catalog.payWechat")}
          </label>
          <label className="flex cursor-pointer items-center gap-2">
            <input
              type="radio"
              name="provider"
              checked={isUsdt}
              onChange={() => setProvider("usdt_btcpay")}
            />
            {t("catalog.payUsdt")}
          </label>
        </div>
        {isUsdt ? (
          <>
            {/* 链选择(下单时锁定):TRON = BTCPay 托管收银台;BSC = 自建
                地址直收,MetaMask/币安钱包可在收银台一键直付 */}
            <div className="mt-3 flex gap-4 text-sm">
              <label className="flex cursor-pointer items-center gap-2">
                <input
                  type="radio"
                  name="usdt-chain"
                  checked={provider === "usdt_btcpay"}
                  onChange={() => setProvider("usdt_btcpay")}
                />
                {t("catalog.chainTron")}
              </label>
              <label className="flex cursor-pointer items-center gap-2">
                <input
                  type="radio"
                  name="usdt-chain"
                  checked={provider === "usdt_bsc"}
                  onChange={() => setProvider("usdt_bsc")}
                />
                {t("catalog.chainBsc")}
              </label>
            </div>
            <p className="mt-2 text-xs text-[var(--ws-ink-soft)]">
              {t("catalog.usdtRateNote")}
              {provider === "usdt_bsc" ? t("catalog.usdtBscNote") : ""}
            </p>
          </>
        ) : null}
      </div>

      {notPurchasable || err?.code === "ProductDelisted" ? (
        <p className="text-sm text-[var(--ws-ink-soft)]">
          {t("catalog.notPurchasable")}
        </p>
      ) : (
        <Button
          variant="primary"
          loading={order.isPending}
          onClick={() => order.mutate({ product_id: productId, provider })}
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
                order.mutate({ product_id: productId, provider });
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
