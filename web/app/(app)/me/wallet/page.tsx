/**
 * 钱包（UX §3.9 / INTERACTION §3.1 ✅裁决 M8：充值就地完成全流程）：
 * 余额卡 + 三档卡 + provider 双卡 + 下单跳收银台 + ledger 无限滚动。
 * 钱包轮询：存在未终态订单（placed/paid）时 5s，平时 focus refetch（§0.4）。
 */
"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import {
  useInfiniteQuery,
  useQuery,
  useQueryClient,
  type InfiniteData,
} from "@tanstack/react-query";
import { getWallet, listLedger } from "@/lib/api/endpoints/wallet";
import { createOrder } from "@/lib/api/endpoints/orders";
import type { OrderListItem, Page, Provider } from "@/lib/api/types";
import { errorView } from "@/lib/errors";
import { qk } from "@/lib/query/keys";
import { onOrderPlaced } from "@/lib/query/invalidation";
import { useIdempotentMutation } from "@/lib/query/idempotent";
import { RECHARGE_TIERS, type RechargeTier } from "@/lib/catalog";
import {
  creditsToYuan,
  formatCredits,
  formatDateTime,
  formatDelta,
  ledgerReasonText,
  truncateRef,
} from "@/lib/format";
import { Button } from "@/components/ui/Button";
import { Card } from "@/components/ui/Card";
import { Chip } from "@/components/ui/Chip";
import { InfiniteSentinel } from "@/components/ui/InfiniteSentinel";
import { ListSkeleton, Skeleton } from "@/components/ui/Skeleton";
import { OnchainWalletCard } from "@/components/wallet/OnchainWalletCard";

export default function WalletPage() {
  const router = useRouter();
  const qc = useQueryClient();
  const [tier, setTier] = useState<RechargeTier>(RECHARGE_TIERS[0]);
  const [provider, setProvider] = useState<Provider>("wechat_vmq"); // 默认微信（§3.1）

  // 存在未终态订单（placed/paid）→ 5s 轮询（§0.4；以 orders 列表缓存判定）
  const wallet = useQuery({
    queryKey: qk.wallet,
    queryFn: getWallet,
    refetchInterval: () => {
      const orders = qc.getQueryData<InfiniteData<Page<OrderListItem>>>(qk.orders);
      const hasOpen = orders?.pages
        .flatMap((p) => p.items)
        .some((o) => o.status === "placed" || o.status === "paid");
      return hasOpen ? 5_000 : false;
    },
  });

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
  const err = order.error ?? null;
  const view = err ? errorView(err) : null;
  const reorderable =
    err?.code === "ProviderUnavailable" || err?.code === "ErrAmountSlotExhausted";

  const ledger = useInfiniteQuery({
    queryKey: qk.walletLedger,
    queryFn: ({ pageParam }) => listLedger(pageParam),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last) => last.cursor ?? undefined,
  });
  const entries = ledger.data?.pages.flatMap((p) => p.items) ?? [];

  return (
    <div className="ws-fade-up flex flex-col gap-8">
      <h1 className="text-2xl">钱包</h1>

      {/* 余额卡：主数 = available 等宽大数；reserved 次要 + tooltip */}
      <Card>
        {wallet.isLoading ? (
          <Skeleton className="h-10 w-48" />
        ) : wallet.data ? (
          <div className="flex flex-wrap items-baseline gap-6">
            <div>
              <span className="text-sm text-[var(--ws-ink-soft)]">可用 </span>
              <span className="ws-mono text-[32px] leading-[1.2]">
                {formatCredits(wallet.data.available)}
              </span>
              <p className="mt-1 text-xs text-[var(--ws-ink-faint)]">
                ≈ {creditsToYuan(wallet.data.available)}
              </p>
            </div>
            <span
              className="text-sm text-[var(--ws-ink-soft)]"
              title="锻造进行中预留的金额"
            >
              预留 <span className="ws-mono">{formatCredits(wallet.data.reserved)}</span>
            </span>
            {wallet.data.free_forge_quota > 0 ? (
              <Chip tone="info">首锻免费 ×{wallet.data.free_forge_quota}</Chip>
            ) : null}
          </div>
        ) : (
          <p className="text-sm text-[var(--ws-ink-faint)]">余额暂时不可用</p>
        )}
      </Card>

      {/* 充值区（就地完成全流程 ✅裁决 M8） */}
      <section>
        <h2 className="mb-3 text-lg">充值</h2>
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
          {RECHARGE_TIERS.map((t) => {
            const selected = t.product_id === tier.product_id;
            return (
              <button
                key={t.product_id}
                onClick={() => setTier(t)}
                aria-pressed={selected}
                className="flex flex-col gap-1 rounded-[var(--ws-radius-md)] border bg-[var(--ws-paper-2)] p-4 text-left transition-colors"
                style={{
                  // 选中态只用 --ws-accent 边框（✅裁决 C；辉光体系已退役 K4）
                  borderColor: selected ? "var(--ws-accent)" : "var(--ws-line)",
                }}
              >
                <span className="ws-mono text-xl">¥{t.price_yuan}</span>
                <span className="ws-mono text-sm text-[var(--ws-ink-soft)]">
                  {t.credits.toLocaleString("en-US")}c
                </span>
                <span className="text-xs text-[var(--ws-ink-faint)]">
                  {t.discount_label} · {t.unit_label} · 约可锻 {t.forge_times} 次
                </span>
              </button>
            );
          })}
        </div>

        <div className="mt-4 flex items-center gap-3">
          <span className="text-sm text-[var(--ws-ink-soft)]">支付方式</span>
          {(
            [
              ["wechat_vmq", "微信支付"],
              ["usdt_btcpay", "USDT-TRON"],
              ["usdt_bsc", "USDT-BSC"],
            ] as const
          ).map(([p, label]) => (
            <button
              key={p}
              onClick={() => setProvider(p)}
              aria-pressed={provider === p}
              className="rounded-[var(--ws-radius-md)] border bg-[var(--ws-paper-2)] px-4 py-2 text-sm transition-colors"
              style={{
                borderColor:
                  provider === p ? "var(--ws-accent)" : "var(--ws-line)",
              }}
            >
              {provider === p ? "● " : "○ "}
              {label}
            </button>
          ))}
        </div>

        {provider === "usdt_btcpay" ? (
          <p className="mt-2 text-xs text-[var(--ws-ink-faint)]">
            USDT 走 TRON 链（TRC-20），下单后跳收银台扫码或复制地址转账。
            MetaMask / 币安 Web3 钱包扩展不支持 TRON 链，请使用支持 TRON 的钱包
            （如 TronLink、币安 App 内 TRON 网络）完成转账；或改选 USDT-BSC
            用 MetaMask / 币安钱包一键直付。
          </p>
        ) : null}
        {provider === "usdt_bsc" ? (
          <p className="mt-2 text-xs text-[var(--ws-ink-faint)]">
            USDT 走 BNB Smart Chain（BEP-20），下单后在收银台可用 MetaMask /
            币安钱包扩展一键直付（自动切链、自动带入精确金额），也可复制地址手动转账。
          </p>
        ) : null}

        {view ? (
          <div
            className="mt-3 flex items-center justify-between rounded-[var(--ws-radius-md)] border px-3 py-2 text-xs"
            style={{ borderColor: "var(--ws-error)", color: "var(--ws-error)" }}
          >
            <span>
              {view.message}
              {reorderable ? "，或换一种支付方式" : null}
            </span>
            {reorderable ? (
              <button
                className="shrink-0 underline"
                onClick={() => {
                  order.resetIntent(); // 重新下单 = 新幂等键（§0.3 例外，P5）
                  order.mutate({ product_id: tier.product_id, provider });
                }}
              >
                重新下单
              </button>
            ) : null}
          </div>
        ) : null}

        <div className="mt-4">
          <Button
            variant="primary"
            loading={order.isPending}
            onClick={() => order.mutate({ product_id: tier.product_id, provider })}
          >
            充值 ¥{tier.price_yuan}
          </Button>
        </div>
      </section>

      {/* 链上钱包（MetaMask / 币安 Web3 钱包连接 + 地址绑定） */}
      <OnchainWalletCard />

      {/* 流水（账本词系；金额中性色 + 等宽右对齐） */}
      <section>
        <h2 className="mb-3 text-lg">流水</h2>
        {ledger.isLoading ? (
          <ListSkeleton />
        ) : ledger.isError ? (
          <div className="flex items-center justify-between rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-4 text-sm">
            <span style={{ color: "var(--ws-error)" }}>
              {errorView(ledger.error).message}
            </span>
            <button className="underline" onClick={() => void ledger.refetch()}>
              重试
            </button>
          </div>
        ) : entries.length === 0 ? (
          <div className="rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-8 text-center text-sm text-[var(--ws-ink-soft)]">
            还没有流水。充值或开始第一炉后，这里会记下每一笔
          </div>
        ) : (
          <div className="flex flex-col rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)]">
            {entries.map((e, i) => (
              <div
                key={`${e.ref_no}-${i}`}
                className="flex items-center gap-4 border-b border-[var(--ws-line)] px-4 py-2.5 text-sm last:border-b-0"
              >
                <span className="ws-mono w-24 shrink-0 text-right">
                  {formatDelta(e.delta)}
                </span>
                <span className="w-24 shrink-0 text-[var(--ws-ink-soft)]">
                  {ledgerReasonText(e.reason)}
                </span>
                <span className="ws-mono min-w-0 flex-1 truncate text-[var(--ws-ink-faint)]">
                  {truncateRef(e.ref_no)}
                </span>
                <span className="ws-mono shrink-0 text-xs text-[var(--ws-ink-faint)]">
                  {formatDateTime(e.at)}
                </span>
              </div>
            ))}
          </div>
        )}
        <InfiniteSentinel
          hasNextPage={Boolean(ledger.hasNextPage)}
          isFetchingNextPage={ledger.isFetchingNextPage}
          fetchNextPage={() => void ledger.fetchNextPage()}
          loadedCount={entries.length}
        />
      </section>
    </div>
  );
}
