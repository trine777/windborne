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

/** kind 中文展示名（M6 / R1.5-F3：全站中文展示，enum 仅 wire） */
const KIND_TEXT: Record<string, string> = {
  credits_pack: "credits 充值包",
  nail_pack: "成套钉装文件包",
};

const STATUS_CHIP: Record<OrderStatus, { tone: ChipTone; label: string; pulse: boolean }> = {
  placed: { tone: "info", label: "待支付", pulse: false },
  paid: { tone: "info", label: "入账中", pulse: true },
  fulfilled: { tone: "success", label: "已完成", pulse: false },
  expired: { tone: "neutral", label: "已过期", pulse: false },
};

export default function OrdersPage() {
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
      <h1 className="text-2xl">订单</h1>
      {q.isLoading ? (
        <ListSkeleton />
      ) : q.isError ? (
        <div className="flex items-center justify-between rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-4 text-sm">
          <span style={{ color: "var(--ws-error)" }}>{errorView(q.error).message}</span>
          <button className="underline" onClick={() => void q.refetch()}>
            重试
          </button>
        </div>
      ) : items.length === 0 ? (
        <div className="rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-12 text-center text-sm text-[var(--ws-ink-soft)]">
          还没有订单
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
  const chip = STATUS_CHIP[order.status];
  return (
    <div className="flex items-center justify-between gap-4 border-b border-[var(--ws-line)] px-4 py-3 last:border-b-0">
      <button
        onClick={onOpen}
        className="flex min-w-0 flex-1 flex-col items-start gap-1 text-left hover:opacity-90"
      >
        <span className="flex items-center gap-2">
          <span className="ws-mono text-sm">{truncateRef(order.order_no)}</span>
          <span className="text-xs text-[var(--ws-ink-faint)]">
            {KIND_TEXT[order.kind] ?? order.kind}
          </span>
        </span>
        <span className="flex items-center gap-2 text-xs text-[var(--ws-ink-soft)]">
          <span className="ws-mono">¥{order.amount}</span>
          <Chip tone={chip.tone} pulse={chip.pulse}>
            {chip.label}
          </Chip>
          <span className="text-[var(--ws-ink-faint)]">{formatDate(order.at)}</span>
        </span>
      </button>
      {order.status === "placed" ? (
        <Link
          href={`/pay/${order.order_no}`}
          className="shrink-0 text-sm text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]"
        >
          去支付 →
        </Link>
      ) : null}
    </div>
  );
}

/**
 * M6：快照白名单行（kind 中文名 / 标价 / 币种）。
 * 仅渲染白名单内已知字段——未知字段一律不显，不再 JSON 整包透出。
 */
function snapshotRows(snap: OrderSnapshot, order: Order): Array<[string, string]> {
  const rows: Array<[string, string]> = [];
  const kindText = KIND_TEXT[snap.kind];
  if (kindText) rows.push(["商品", kindText]);
  const price = snap.price ?? order.amount;
  if (typeof price === "string" || typeof price === "number") {
    rows.push(["标价", String(price)]);
  }
  const currency = snap.currency ?? order.currency;
  if (typeof currency === "string") rows.push(["币种", currency]);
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
  const orderNo = item?.order_no ?? null;
  const q = useQuery({
    queryKey: qk.order(orderNo ?? "_"),
    queryFn: () => getOrder(orderNo as string),
    enabled: orderNo !== null,
  });
  const chip = item ? STATUS_CHIP[item.status] : null;

  return (
    <Dialog.Root open={item !== null} onOpenChange={(open) => !open && onClose()}>
      <Dialog.Portal>
        <Dialog.Overlay className="fixed inset-0 z-40 bg-[var(--ws-navy)]/30" />
        <Dialog.Content
          aria-describedby={undefined}
          className="fixed left-1/2 top-1/2 z-50 w-[400px] max-w-[calc(100vw-2rem)] -translate-x-1/2 -translate-y-1/2 rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper)] p-6 shadow-[var(--ws-shadow-lg)]"
        >
          <Dialog.Title className="ws-mono text-base">订单 {orderNo}</Dialog.Title>
          {item ? (
            <div className="mt-4 flex flex-col gap-2 text-sm">
              <p>
                <span className="text-[var(--ws-ink-soft)]">商品：</span>
                <span className="ws-mono">{KIND_TEXT[item.kind] ?? item.kind}</span>
              </p>
              <p>
                <span className="text-[var(--ws-ink-soft)]">金额：</span>
                <span className="ws-mono">
                  {q.data
                    ? q.data.currency === "USDT"
                      ? `${q.data.amount} USDT`
                      : `¥${q.data.amount}`
                    : `¥${item.amount}`}
                </span>
              </p>
              <p className="flex items-center gap-2">
                <span className="text-[var(--ws-ink-soft)]">状态：</span>
                {chip ? (
                  <Chip tone={chip.tone} pulse={chip.pulse}>
                    {chip.label}
                  </Chip>
                ) : null}
                {item.status === "placed" ? (
                  <Link
                    href={`/pay/${item.order_no}`}
                    className="text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]"
                  >
                    去支付 →
                  </Link>
                ) : null}
              </p>
              <p>
                <span className="text-[var(--ws-ink-soft)]">时间：</span>
                <span className="ws-mono">{formatDate(item.at)}</span>
              </p>
              {q.isLoading ? (
                <Skeleton className="h-24 w-full" />
              ) : q.data?.snapshot ? (
                // M6：快照白名单字段行渲染（kind 中文名/标价/币种；未知字段不显，不整包透出）
                <div>
                  <p className="text-[var(--ws-ink-soft)]">商品快照：</p>
                  <div className="mt-1 flex flex-col gap-1 rounded-[var(--ws-radius-sm)] bg-[var(--ws-paper-2)] p-2 text-xs">
                    {snapshotRows(q.data.snapshot, q.data).map(([k, v]) => (
                      <p key={k}>
                        <span className="text-[var(--ws-ink-soft)]">{k}：</span>
                        <span className="ws-mono">{v}</span>
                      </p>
                    ))}
                  </div>
                </div>
              ) : q.isError ? (
                <p className="text-sm" style={{ color: "var(--ws-error)" }}>
                  {errorView(q.error).message}
                </p>
              ) : null}
            </div>
          ) : null}
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
}
