/**
 * 微信轨二维码面板（UX §3.6 / INTERACTION §3.3）：react-qr-code（SVG）真渲染
 * pay_info.qr（V免签 payUrl 字符串）为 ~240px 大图；纸面白底 + navy 前景 + hairline 边框容器
 * （A3 纪律：色值经 --ws-* token 引用，不写字面量）。pay_amount 显著展示归 AmountNotice（F2）。
 * masked = 本地倒计时归零防护遮罩（INTERACTION §3.2：服务端状态是唯一真相，遮罩不翻转状态）。
 */
"use client";

import QRCode from "react-qr-code";
import { Copy } from "lucide-react";
import { toast } from "@/lib/toast";
import { SITE_CONTACT_MAILTO } from "@/lib/site";

export function QrPanel({
  payUrl,
  masked = false,
}: {
  payUrl: string;
  masked?: boolean;
}) {
  return (
    <div className="relative mx-auto w-[272px]">
      <div className="flex flex-col items-center gap-3 rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper)] p-4">
        <QRCode
          value={payUrl}
          size={240}
          bgColor="var(--ws-paper)"
          fgColor="var(--ws-navy)"
          aria-label="微信支付二维码"
        />
        <button
          className="inline-flex items-center gap-1 text-xs text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]"
          onClick={() => {
            void navigator.clipboard.writeText(payUrl);
            toast("info", "已复制支付链接");
          }}
        >
          <Copy size={12} aria-hidden /> 复制链接
        </button>
      </div>
      {masked ? (
        <div className="absolute inset-0 flex items-center justify-center rounded-[var(--ws-radius-md)] bg-[var(--ws-paper)]/90 p-4">
          <p className="text-center text-sm text-[var(--ws-ink-soft)]">
            支付窗口已结束，请勿再付款；如已付款请
            <a
              href={SITE_CONTACT_MAILTO}
              className="text-[var(--ws-accent)] underline hover:text-[var(--ws-accent-d)]"
            >
              联系站主
            </a>
          </p>
        </div>
      ) : null}
    </div>
  );
}
