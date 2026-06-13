/**
 * 统一收银台（UX §3.6 / INTERACTION §3.2-§3.4）：
 * - GET /v1/orders/:order_no 3s 轮询，本页失焦不暂停（§0.4 收银台例外）
 * - provider 已在下单时锁定，本页无切换入口；placed 态 pay_info 透传可恢复（✅裁决 B1）
 * - 本地倒计时归零 = 防护遮罩，继续轮询；服务端状态是唯一真相（✅裁决 M6）
 * - paid 自进入起 10min 封顶；fulfilled 按 kind 失效 + 跳转；expired 仅此刻出现「重新下单」
 */
"use client";

import Link from "next/link";
import { useParams } from "next/navigation";
import { useEffect, useRef, useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { ExternalLink } from "lucide-react";
import { getOrder } from "@/lib/api/endpoints/orders";
import { ApiError } from "@/lib/api/client";
import type { OrderStatus } from "@/lib/api/types";
import { qk } from "@/lib/query/keys";
import { onOrderExpired, onOrderFulfilled } from "@/lib/query/invalidation";
import { NAIL_PACK_PRODUCT_ID } from "@/lib/catalog";
import { SITE_CONTACT_MAILTO } from "@/lib/site";
import { QrPanel } from "@/components/pay/QrPanel";
import { BscPayPanel } from "@/components/pay/BscPayPanel";
import { AmountNotice } from "@/components/pay/AmountNotice";
import { CountdownTimer } from "@/components/ui/CountdownTimer";
import { Button, buttonClasses } from "@/components/ui/Button";
import { Skeleton } from "@/components/ui/Skeleton";

const PAID_CAP_MS = 600_000; // paid 起 10min 封顶（§3.2）

export default function PayPage() {
  const { orderNo } = useParams<{ orderNo: string }>();
  const qc = useQueryClient();

  const [masked, setMasked] = useState(false); // 本地倒计时归零防护遮罩
  const [stalled, setStalled] = useState(false); // paid 超 10min 入账延迟
  const paidSinceRef = useRef<number | null>(null);
  const settledRef = useRef<OrderStatus | null>(null);

  const q = useQuery({
    queryKey: qk.order(orderNo),
    queryFn: () => getOrder(orderNo),
    refetchInterval: (query) => {
      const o = query.state.data;
      if (!o) return 3_000;
      if (o.status === "fulfilled" || o.status === "expired") return false;
      if (
        o.status === "paid" &&
        paidSinceRef.current !== null &&
        Date.now() - paidSinceRef.current > PAID_CAP_MS
      ) {
        return false; // 10min 封顶停轮询
      }
      return 3_000;
    },
    refetchIntervalInBackground: true, // §0.4 收银台例外：用户极可能切去微信/BTCPay
  });
  const order = q.data;

  // paid 进入时间戳 + 10min 封顶转 stalled
  useEffect(() => {
    if (order?.status === "paid" && paidSinceRef.current === null) {
      paidSinceRef.current = Date.now();
      const t = setTimeout(() => setStalled(true), PAID_CAP_MS);
      return () => clearTimeout(t);
    }
    return undefined;
  }, [order?.status]);

  // 终态观测（恰好一次）→ 失效矩阵（§3.2/§6.2）；fulfilled 成功态出 CTA，不自动跳转
  useEffect(() => {
    if (!order || settledRef.current === order.status) return;
    if (order.status === "fulfilled") {
      settledRef.current = "fulfilled";
      onOrderFulfilled(qc, order.order_no, order.snapshot?.kind ?? "credits_pack");
    }
    if (order.status === "expired") {
      settledRef.current = "expired";
      onOrderExpired(qc, order.order_no);
    }
  }, [order, qc]);

  // 返回检测（§3.4）：visibilitychange/focus → 立即 refetch，不等下一个 3s tick
  useEffect(() => {
    const onBack = () => {
      void qc.refetchQueries({ queryKey: qk.order(orderNo) });
    };
    window.addEventListener("focus", onBack);
    document.addEventListener("visibilitychange", onBack);
    return () => {
      window.removeEventListener("focus", onBack);
      document.removeEventListener("visibilitychange", onBack);
    };
  }, [orderNo, qc]);

  // 404 空态
  if (q.isError && q.error instanceof ApiError && q.error.code === "ErrNotFound") {
    return (
      <div className="flex flex-col items-center gap-4 py-24">
        <p className="text-base text-[var(--ws-ink-soft)]">订单不存在</p>
        <Link href="/me/orders" className={buttonClasses("secondary")}>
          查看订单
        </Link>
      </div>
    );
  }

  if (!order) {
    return (
      <div className="mx-auto flex max-w-[420px] flex-col gap-4">
        <Skeleton className="h-6 w-full" />
        <Skeleton className="h-64 w-full" />
      </div>
    );
  }

  const kind = order.snapshot?.kind ?? "credits_pack";

  // expired（服务端落定后）：整页替换，重新下单仅此刻出现（✅裁决 M6，不复用旧码）
  if (order.status === "expired") {
    return (
      <div className="ws-fade-up mx-auto flex max-w-[420px] flex-col items-center gap-4 py-16 text-center">
        <p className="text-4xl text-[var(--ws-ink-faint)]" aria-hidden>
          ◌
        </p>
        <p className="text-base">订单已过期，二维码已失效</p>
        <Link
          href={kind === "nail_pack" ? `/buy/${NAIL_PACK_PRODUCT_ID}` : "/me/wallet"}
          className={buttonClasses("primary")}
        >
          重新下单
        </Link>
        <p className="text-xs text-[var(--ws-ink-faint)]">
          如果你已在过期后付款，款项不会丢失——请邮件
          <a
            href={SITE_CONTACT_MAILTO}
            className="text-[var(--ws-accent)] underline hover:text-[var(--ws-accent-d)]"
          >
            联系站主
          </a>
          人工核对
        </p>
      </div>
    );
  }

  // fulfilled：成功态整页替换 + 按 kind 跳转 CTA（success 点静止，K4 终态禁动画；不自动跳）
  if (order.status === "fulfilled") {
    return (
      <div className="ws-fade-up mx-auto flex max-w-[420px] flex-col items-center gap-4 py-16 text-center">
        <span
          className="h-3 w-3 rounded-full"
          style={{ backgroundColor: "var(--ws-success)" }}
          aria-hidden
        />
        <p className="text-base">已完成</p>
        <p className="text-sm text-[var(--ws-ink-soft)]">
          {kind === "nail_pack"
            ? "已入库——文件已在资产库就绪"
            : "已到账——credits 已计入钱包"}
        </p>
        <Link
          href={kind === "nail_pack" ? "/library" : "/me/wallet"}
          className={buttonClasses("primary")}
        >
          {kind === "nail_pack" ? "去资产库下载" : "查看钱包余额"}
        </Link>
      </div>
    );
  }

  const payInfo = order.pay_info;
  const isBsc = payInfo?.chain === "bsc"; // usdt_bsc 自建轨:地址直收
  const isUsdt = Boolean(payInfo?.checkout_link); // usdt_btcpay 轨:托管收银台
  const isPaid = order.status === "paid";

  return (
    <div className="ws-fade-up mx-auto flex max-w-[420px] flex-col gap-6">
      <div className="flex items-center justify-between">
        <span className="ws-mono text-sm text-[var(--ws-ink-soft)]">
          订单 {order.order_no}
        </span>
        {payInfo && !isPaid ? (
          <span className="text-sm">
            剩 <CountdownTimer expiresAt={payInfo.expires_at} onZero={() => setMasked(true)} />
          </span>
        ) : null}
      </div>

      {/* 支付面板：paid 后收起（§3.2） */}
      {!isPaid && payInfo ? (
        isBsc ? (
          <div className="flex flex-col gap-4 rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-6">
            <AmountNotice payInfo={payInfo} listAmount={order.amount} currency="USDT" />
            <BscPayPanel payInfo={payInfo} masked={masked} />
          </div>
        ) : isUsdt ? (
          <div className="relative flex flex-col gap-4 rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-6">
            <AmountNotice payInfo={payInfo} listAmount={order.amount} currency="USDT" />
            <Button
              variant="primary"
              disabled={masked}
              onClick={() =>
                window.open(payInfo.checkout_link, "_blank", "noopener")
              }
            >
              前往支付（BTCPay 收银台）
              <ExternalLink size={14} aria-hidden />
            </Button>
            <p className="text-center text-xs text-[var(--ws-ink-soft)]">
              将在新窗口打开收银台，请按页面金额精确转账（TRON
              网络）；链上确认约需 36 秒
            </p>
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
        ) : (
          <div className="flex flex-col gap-4 rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-6">
            <QrPanel payUrl={payInfo.qr ?? ""} masked={masked} />
            <AmountNotice payInfo={payInfo} listAmount={order.amount} currency="CNY" />
          </div>
        )
      ) : null}

      {/* 底部支付状态轮询指示器（M1：状态变化对读屏播报） */}
      <div
        role="status"
        aria-live="polite"
        className="flex items-center justify-center gap-2 border-t border-[var(--ws-line)] pt-4 text-sm"
      >
        {isPaid ? (
          stalled ? (
            <>
              <span style={{ color: "var(--ws-warning)" }}>
                入账延迟，可留在本页等待或稍后在订单页查看
              </span>
              <button
                className="text-xs underline"
                onClick={() => void q.refetch()}
              >
                手动刷新
              </button>
            </>
          ) : (
            <>
              <span
                className="ws-pulse h-2 w-2 rounded-full"
                style={{ backgroundColor: "var(--ws-info)" }}
                aria-hidden
              />
              <span style={{ color: "var(--ws-info)" }}>已收到付款，正在入账…</span>
            </>
          )
        ) : (
          <span className="text-[var(--ws-ink-soft)]">◌ 等待支付中…</span>
        )}
      </div>
    </div>
  );
}
