/**
 * 订单（UX §3.11）：状态 chip 四态；placed 行内「去支付 →」；
 * 行点击 → 详情浮层（只读：金额/商品快照/状态）。
 */
"use client";

import Link from "next/link";
import { useState } from "react";
import { useInfiniteQuery, useQuery } from "@tanstack/react-query";
import * as Dialog from "@radix-ui/react-dialog";
import { getOrder, listOrders } from "@/lib/api/endpoints/orders";
import type { Order, OrderListItem, OrderSnapshot, OrderStatus } from "@/lib/api/types";
import { errorView } from "@/lib/errors";
import { qk } from "@/lib/query/keys";
import { formatDate, truncateRef } from "@/lib/format";
import { Chip, type ChipTone } from "@/components/ui/Chip";
import { InfiniteSentinel } from "@/components/ui/InfiniteSentinel";
import { ListSkeleton, Skeleton } from "@/components/ui/Skeleton";
import { useLocale, useT } from "@/lib/i18n/provider";

/** t 函数类型 */
type TFn = (path: string, vars?: Record<string, string | number>) => string;

/** kind → 字典 key（M6 / R1.5-F3：enum 仅 wire，展示走 t()） */
const KIND_KEY: Record<string, string> = {
  credits_pack: "me.ordersKindCreditsPack",
  nail_pack: "me.ordersKindNailPack",
};

/** 状态 chip 视觉态 + 文案 key（label 渲染时 t()） */
const STATUS_CHIP: Record<OrderStatus, { tone: ChipTone; labelKey: string; pulse: boolean }> = {
  placed: { tone: "info", labelKey: "me.ordersStatusPlaced", pulse: false },
  paid: { tone: "info", labelKey: "me.ordersStatusPaid", pulse: true },
  fulfilled: { tone: "success", labelKey: "me.ordersStatusFulfilled", pulse: false },
  expired: { tone: "neutral", labelKey: "me.ordersStatusExpired", pulse: false },
};

export default function OrdersPage() {
  const t = useT();
  const [detail, setDetail] = useState<OrderListItem | null>(null);
  const q = useInfiniteQuery({
    queryKey: qk.orders,
    queryFn: ({ pageParam }) => listOrders(pageParam),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last) => last.cursor ?? undefined,
  });
  const items = q.data?.pages.flatMap((p) => p.items) ?? [];

  return (
    <div className="ws-fade-up flex flex-col gap-4">
      <h1 className="text-2xl">{t("me.ordersTitle")}</h1>
      {q.isLoading ? (
        <ListSkeleton />
      ) : q.isError ? (
        <div className="flex items-center justify-between rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-4 text-sm">
          <span style={{ color: "var(--ws-error)" }}>{errorView(q.error, t).message}</span>
          <button className="underline" onClick={() => void q.refetch()}>
            {t("common.retry")}
          </button>
        </div>
      ) : items.length === 0 ? (
        <div className="rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-12 text-center text-sm text-[var(--ws-ink-soft)]">
          {t("me.ordersEmpty")}
        </div>
      ) : (
        <div className="flex flex-col rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)]">
          {items.map((o) => (
            <OrderRow key={o.order_no} order={o} onOpen={() => setDetail(o)} />
          ))}
        </div>
      )}
      <InfiniteSentinel
        hasNextPage={Boolean(q.hasNextPage)}
        isFetchingNextPage={q.isFetchingNextPage}
        fetchNextPage={() => void q.fetchNextPage()}
        loadedCount={items.length}
      />
      <OrderDetailDialog item={detail} onClose={() => setDetail(null)} />
    </div>
  );
}

function OrderRow({
  order,
  onOpen,
}: {
  order: OrderListItem;
  onOpen: () => void;
}) {
  const t = useT();
  const { locale } = useLocale();
  const chip = STATUS_CHIP[order.status];
  return (
    <div className="flex items-center justify-between gap-4 border-b border-[var(--ws-line)] px-4 py-3 last:border-b-0">
      <button
        onClick={onOpen}
        className="flex min-w-0 flex-1 flex-col items-start gap-1 text-start hover:opacity-90"
      >
        <span className="flex items-center gap-2">
          <span className="ws-mono text-sm">{truncateRef(order.order_no)}</span>
          <span className="text-xs text-[var(--ws-ink-faint)]">
            {KIND_KEY[order.kind] ? t(KIND_KEY[order.kind]) : order.kind}
          </span>
        </span>
        <span className="flex items-center gap-2 text-xs text-[var(--ws-ink-soft)]">
          <span className="ws-mono">¥{order.amount}</span>
          <Chip tone={chip.tone} pulse={chip.pulse}>
            {t(chip.labelKey)}
          </Chip>
          <span className="text-[var(--ws-ink-faint)]">{formatDate(order.at, locale)}</span>
        </span>
      </button>
      {order.status === "placed" ? (
        <Link
          href={`/pay/${order.order_no}`}
          className="shrink-0 text-sm text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]"
        >
          {t("me.ordersGoPay")}
        </Link>
      ) : null}
    </div>
  );
}

/**
 * M6：快照白名单行（kind 中文名 / 标价 / 币种）。
 * 仅渲染白名单内已知字段——未知字段一律不显，不再 JSON 整包透出。
 */
function snapshotRows(snap: OrderSnapshot, order: Order, t: TFn): Array<[string, string]> {
  const rows: Array<[string, string]> = [];
  const kindText = KIND_KEY[snap.kind] ? t(KIND_KEY[snap.kind]) : undefined;
  if (kindText) rows.push([t("me.ordersFieldProduct"), kindText]);
  const price = snap.price ?? order.amount;
  if (typeof price === "string" || typeof price === "number") {
    rows.push([t("me.ordersFieldPrice"), String(price)]);
  }
  const currency = snap.currency ?? order.currency;
  if (typeof currency === "string") rows.push([t("me.ordersFieldCurrency"), currency]);
  return rows;
}

/** 详情浮层（只读，UX §3.11：金额/商品快照/时间/状态）：GET /v1/orders/:order_no */
function OrderDetailDialog({
  item,
  onClose,
}: {
  item: OrderListItem | null;
  onClose: () => void;
}) {
  const t = useT();
  const { locale } = useLocale();
  const orderNo = item?.order_no ?? null;
  const q = useQuery({
    queryKey: qk.order(orderNo ?? "_"),
    queryFn: () => getOrder(orderNo as string),
    enabled: orderNo !== null,
  });
  const effectiveStatus = q.data?.status ?? item?.status;
  const chip = effectiveStatus ? STATUS_CHIP[effectiveStatus] : null;

  return (
    <Dialog.Root open={item !== null} onOpenChange={(open) => !open && onClose()}>
      <Dialog.Portal>
        <Dialog.Overlay className="fixed inset-0 z-40 bg-[var(--ws-navy)]/30" />
        <Dialog.Content
          aria-describedby={undefined}
          className="fixed left-1/2 top-1/2 z-50 w-[400px] max-w-[calc(100vw-2rem)] -translate-x-1/2 -translate-y-1/2 rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper)] p-6 shadow-[var(--ws-shadow-lg)]"
        >
          <Dialog.Title className="ws-mono text-base">{t("me.ordersDetailTitle", { no: orderNo ?? "" })}</Dialog.Title>
          {item ? (
            <div className="mt-4 flex flex-col gap-2 text-sm">
              <p>
                <span className="text-[var(--ws-ink-soft)]">{t("me.ordersFieldProduct")}: </span>
                <span className="ws-mono">{KIND_KEY[item.kind] ? t(KIND_KEY[item.kind]) : item.kind}</span>
              </p>
              <p>
                <span className="text-[var(--ws-ink-soft)]">{t("me.ordersFieldAmount")}: </span>
                <span className="ws-mono">
                  {q.data
                    ? q.data.currency === "USDT"
                      ? `${q.data.amount} USDT`
                      : `¥${q.data.amount}`
                    : `¥${item.amount}`}
                </span>
              </p>
              <p className="flex items-center gap-2">
                <span className="text-[var(--ws-ink-soft)]">{t("me.ordersFieldStatus")}: </span>
                {chip ? (
                  <Chip tone={chip.tone} pulse={chip.pulse}>
                    {t(chip.labelKey)}
                  </Chip>
                ) : null}
                {effectiveStatus === "placed" ? (
                  <Link
                    href={`/pay/${item.order_no}`}
                    className="text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]"
                  >
                    {t("me.ordersGoPay")}
                  </Link>
                ) : null}
              </p>
              <p>
                <span className="text-[var(--ws-ink-soft)]">{t("me.ordersFieldTime")}: </span>
                <span className="ws-mono">{formatDate(item.at, locale)}</span>
              </p>
              {q.isLoading ? (
                <Skeleton className="h-24 w-full" />
              ) : q.data?.snapshot ? (
                // M6：快照白名单字段行渲染（kind 中文名/标价/币种；未知字段不显，不整包透出）
                <div>
                  <p className="text-[var(--ws-ink-soft)]">{t("me.ordersSnapshotTitle")}: </p>
                  <div className="mt-1 flex flex-col gap-1 rounded-[var(--ws-radius-sm)] bg-[var(--ws-paper-2)] p-2 text-xs">
                    {snapshotRows(q.data.snapshot, q.data, t).map(([k, v]) => (
                      <p key={k}>
                        <span className="text-[var(--ws-ink-soft)]">{k}: </span>
                        <span className="ws-mono">{v}</span>
                      </p>
                    ))}
                  </div>
                </div>
              ) : q.isError ? (
                <p className="text-sm" style={{ color: "var(--ws-error)" }}>
                  {errorView(q.error, t).message}
                </p>
              ) : null}
            </div>
          ) : null}
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
}
