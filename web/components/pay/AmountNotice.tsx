/**
 * 应付金额显著展示 + 精确支付警示（✅裁决 B1：应付额单源 = pay_info.pay_amount；
 * order.amount = 不含尾差的标价。文案 = INTERACTION §3.3/§3.4，✅裁决 C「一分钱」措辞作废）。
 */
"use client";

import { Copy } from "lucide-react";
import type { Currency, PayInfo } from "@/lib/api/types";
import { toast } from "@/lib/toast";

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
  const isCny = currency === "CNY";
  const differs = payInfo.pay_amount !== listAmount;

  return (
    <div className="flex flex-col gap-3">
      {/* 金额主位只展示 pay_amount（Display 32px 等宽） */}
      <p className="text-center text-base text-[var(--ws-ink-soft)]">
        {isCny ? "请支付" : "应付"}{" "}
        <span className="ws-mono text-[32px] leading-[1.2] text-[var(--ws-ink)]">
          {isCny ? `¥${payInfo.pay_amount}` : `${payInfo.pay_amount} USDT`}
        </span>
        {!isCny ? (
          <button
            className="ml-2 inline-flex items-center gap-1 align-middle text-xs text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]"
            onClick={() => {
              void navigator.clipboard.writeText(payInfo.pay_amount);
              toast("info", "已复制应付金额");
            }}
          >
            <Copy size={12} aria-hidden /> 复制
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
                实付金额与标价（¥{listAmount}
                ）可能相差几分钱（并发错位最大约
                ±0.09），属正常的订单识别尾差——请务必按上方金额原样支付，到账权益按标价计算（折扣档按业务额取档，尾差不影响）
              </div>
            ) : (
              <p className="text-center text-xs" style={{ color: "var(--ws-warning)" }}>
                请精确支付此金额——实付金额与标价可能相差几分钱，用于识别你的订单；多付或少付都无法自动入账
              </p>
            )}
            {payInfo.is_auto === 1 ? (
              <div
                className="rounded-[var(--ws-radius-md)] border px-3 py-2 text-xs leading-relaxed"
                style={{ borderColor: "var(--ws-warning)", color: "var(--ws-warning)" }}
              >
                扫码后请手动输入与上方完全一致的金额，金额不符将无法自动到账
              </div>
            ) : null}
          </>
        ) : (
          // 微信支付官方轨道：金额内嵌在二维码中，无尾差、无需手输
          <p className="text-center text-xs text-[var(--ws-ink-soft)]">
            打开微信「扫一扫」扫码支付，金额已自动带入，确认支付即可
          </p>
        )
      ) : (
        <p className="text-center text-xs" style={{ color: "var(--ws-warning)" }}>
          请按此金额精确转账，尾数用于识别你的订单
        </p>
      )}
    </div>
  );
}
