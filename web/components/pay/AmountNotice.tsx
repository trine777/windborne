/**
 * 应付金额显著展示 + 精确支付警示（✅裁决 B1：应付额单源 = pay_info.pay_amount；
 * order.amount = 不含尾差的标价。文案 = INTERACTION §3.3/§3.4，✅裁决 C「一分钱」措辞作废）。
 */
"use client";

import { Copy } from "lucide-react";
import type { Currency, PayInfo } from "@/lib/api/types";
import { toast } from "@/lib/toast";
import { useT } from "@/lib/i18n/provider";

export function AmountNotice({
  payInfo,
  listAmount,
  currency,
}: {
  payInfo: PayInfo;
  /** 商品标价（order.amount，不含尾差） */
  listAmount: string;
  currency: Currency;
}) {
  const t = useT();
  const isCny = currency === "CNY";
  const differs = payInfo.pay_amount !== listAmount;

  return (
    <div className="flex flex-col gap-3">
      {/* 金额主位只展示 pay_amount（Display 32px 等宽） */}
      <p className="text-center text-base text-[var(--ws-ink-soft)]">
        {isCny ? t("catalog.amountPayCny") : t("catalog.amountPayUsdt")}{" "}
        <span className="ws-mono text-[32px] leading-[1.2] text-[var(--ws-ink)]">
          {isCny ? `¥${payInfo.pay_amount}` : `${payInfo.pay_amount} USDT`}
        </span>
        {!isCny ? (
          <button
            className="ml-2 inline-flex items-center gap-1 align-middle text-xs text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]"
            onClick={() => {
              void navigator.clipboard.writeText(payInfo.pay_amount);
              toast("info", t("catalog.amountCopiedAmount"));
            }}
          >
            <Copy size={12} aria-hidden /> {t("catalog.amountCopy")}
          </button>
        ) : null}
      </p>

      {isCny ? (
        differs || payInfo.is_auto === 1 ? (
          // V免签轨道：存在订单识别尾差 / 需要用户手输金额
          <>
            {differs ? (
              <div
                className="rounded-[var(--ws-radius-md)] border px-3 py-2 text-xs leading-relaxed"
                style={{ borderColor: "var(--ws-warning)", color: "var(--ws-warning)" }}
              >
                {t("catalog.amountDiffersNote", { amount: listAmount })}
              </div>
            ) : (
              <p className="text-center text-xs" style={{ color: "var(--ws-warning)" }}>
                {t("catalog.amountExactNote")}
              </p>
            )}
            {payInfo.is_auto === 1 ? (
              <div
                className="rounded-[var(--ws-radius-md)] border px-3 py-2 text-xs leading-relaxed"
                style={{ borderColor: "var(--ws-warning)", color: "var(--ws-warning)" }}
              >
                {t("catalog.amountManualInputNote")}
              </div>
            ) : null}
          </>
        ) : (
          // 微信支付官方轨道：金额内嵌在二维码中，无尾差、无需手输
          <p className="text-center text-xs text-[var(--ws-ink-soft)]">
            {t("catalog.amountWechatNote")}
          </p>
        )
      ) : (
        <p className="text-center text-xs" style={{ color: "var(--ws-warning)" }}>
          {t("catalog.amountUsdtExactNote")}
        </p>
      )}
    </div>
  );
}
