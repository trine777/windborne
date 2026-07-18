/**
 * 钱包（UX §3.9 / INTERACTION §3.1 ✅裁决 M8：充值就地完成全流程）：
 * 余额卡 + 自填金额充值（实时折扣预览）+ 微信支付 + 下单跳收银台 + ledger 无限滚动。
 * 钱包轮询：存在未终态订单（placed/paid）时 5s，平时 focus refetch（§0.4）。
 * 折扣/到账积分一律以后端 /v1/recharge/preview 为准；前端不自算（防篡改，PRICING §0/§1）。
 */
"use client";

import { useRouter } from "next/navigation";
import { useEffect, useMemo, useState } from "react";
import {
  useInfiniteQuery,
  useQuery,
  useQueryClient,
  type InfiniteData,
} from "@tanstack/react-query";
import { getWallet, listLedger } from "@/lib/api/endpoints/wallet";
import { createOrder, previewRecharge } from "@/lib/api/endpoints/orders";
import type { OrderListItem, Page } from "@/lib/api/types";
import { errorView } from "@/lib/errors";
import { qk } from "@/lib/query/keys";
import { onOrderPlaced } from "@/lib/query/invalidation";
import { useIdempotentMutation } from "@/lib/query/idempotent";
import {
  RECHARGE_PRODUCT_ID,
  RECHARGE_MIN_YUAN,
  RECHARGE_MAX_YUAN,
  RECHARGE_DISCOUNT_LADDER,
  rechargeDiscountLabelKey,
} from "@/lib/catalog";
import {
  creditsToYuan,
  formatCredits,
  formatDateTime,
  formatDelta,
  formatDeltaYuan,
  ledgerReasonText,
  truncateRef,
} from "@/lib/format";

/** 充值快捷金额（锚定现有三点折扣，点选填入输入框；权威折扣仍由后端算） */
const RECHARGE_PRESETS = [100, 600, 1000] as const;

/**
 * 自填金额本地校验：数字、最多两位小数、¥5–¥50000（与后端 bounds 同口径）。
 * 错误返回字典 key（+ 插值参数），由组件用 t() 渲染人话错误。
 */
function validateAmount(raw: string): {
  value?: string;
  errorKey?: string;
  errorVars?: Record<string, string | number>;
} {
  const t = raw.trim();
  if (t === "") return {};
  if (!/^\d+(\.\d{1,2})?$/.test(t))
    return { errorKey: "me.walletAmountErrFormat" };
  const n = Number(t);
  if (n < RECHARGE_MIN_YUAN)
    return { errorKey: "me.walletAmountErrMin", errorVars: { min: RECHARGE_MIN_YUAN } };
  if (n > RECHARGE_MAX_YUAN)
    return {
      errorKey: "me.walletAmountErrMax",
      errorVars: { max: RECHARGE_MAX_YUAN },
    };
  return { value: t };
}

/** 简易防抖：输入停止 350ms 后才触发后端预览，避免逐字打字打 N 个请求 */
function useDebounced<T>(value: T, delay = 350): T {
  const [debounced, setDebounced] = useState(value);
  useEffect(() => {
    const id = setTimeout(() => setDebounced(value), delay);
    return () => clearTimeout(id);
  }, [value, delay]);
  return debounced;
}
import { Button } from "@/components/ui/Button";
import { Card } from "@/components/ui/Card";
import { Chip } from "@/components/ui/Chip";
import { InfiniteSentinel } from "@/components/ui/InfiniteSentinel";
import { ListSkeleton, Skeleton } from "@/components/ui/Skeleton";
import { useLocale, useT } from "@/lib/i18n/provider";

export default function WalletPage() {
  const t = useT();
  const { locale } = useLocale();
  const router = useRouter();
  const qc = useQueryClient();
  const [amount, setAmount] = useState("");

  const {
    value: validAmount,
    errorKey: amountErrorKey,
    errorVars: amountErrorVars,
  } = useMemo(() => validateAmount(amount), [amount]);
  const amountError = amountErrorKey ? t(amountErrorKey, amountErrorVars) : undefined;
  const debouncedAmount = useDebounced(validAmount);

  // 实时预览：后端权威折扣报价（金额合法时才请求）。前端不复制折扣表。
  const preview = useQuery({
    queryKey: qk.rechargePreview(debouncedAmount ?? ""),
    queryFn: () => previewRecharge(debouncedAmount as string),
    enabled: Boolean(debouncedAmount),
    staleTime: 60_000,
  });
  // 仅当预览对应的金额 = 当前合法输入时才展示，避免防抖窗口内显示上一次的数。
  const quote =
    debouncedAmount && debouncedAmount === validAmount ? preview.data : undefined;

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
    (vars: { product_id: string; provider: "wechat_vmq"; amount: string }, key: string) =>
      createOrder(vars, key),
    {
      onSuccess: (o) => {
        onOrderPlaced(qc);
        router.push(`/pay/${o.order_no}`);
      },
    },
  );
  const canSubmit = Boolean(validAmount) && !amountError;
  const submit = () => {
    if (!validAmount) return;
    order.mutate({
      product_id: RECHARGE_PRODUCT_ID,
      provider: "wechat_vmq",
      amount: validAmount,
    });
  };
  const err = order.error ?? null;
  const view = err ? errorView(err, t) : null;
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
      <h1 className="text-2xl">{t("me.walletTitle")}</h1>

      {/* 余额卡：人民币为主数；credits 仅作为可核对的辅助记账单位。 */}
      <Card>
        {wallet.isLoading ? (
          <Skeleton className="h-10 w-48" />
        ) : wallet.data ? (
          <div className="flex flex-wrap items-baseline gap-6">
            <div>
              <span className="text-sm text-[var(--ws-ink-soft)]">{t("me.walletAvailable")} </span>
              <span
                className="ws-mono text-[32px] leading-[1.2]"
                title={formatCredits(wallet.data.available, locale)}
              >
                {creditsToYuan(wallet.data.available)}
              </span>
              <p className="mt-1 text-xs text-[var(--ws-ink-faint)]">
                {t("me.walletInternalCredits", { credits: formatCredits(wallet.data.available, locale) })}
              </p>
            </div>
            <span
              className="text-sm text-[var(--ws-ink-soft)]"
              title={t("me.walletReservedHint")}
            >
              {t("me.walletReserved")} <span className="ws-mono">{creditsToYuan(wallet.data.reserved)}</span>
            </span>
            {wallet.data.free_forge_quota > 0 ? (
              <Chip tone="info">{t("me.walletFreeForge", { n: wallet.data.free_forge_quota })}</Chip>
            ) : null}
          </div>
        ) : (
          <p className="text-sm text-[var(--ws-ink-faint)]">{t("me.walletBalanceUnavailable")}</p>
        )}
      </Card>

      {/* 充值区（就地完成全流程 ✅裁决 M8；自填金额 + 后端权威折扣预览） */}
      <section>
        <h2 className="mb-3 text-lg">{t("me.walletTopUp")}</h2>

        {/* 金额输入 + 快捷档 */}
        <div className="flex flex-col gap-3">
          <label className="flex items-center gap-2 rounded-[var(--ws-radius-md)] border bg-[var(--ws-paper-2)] px-4 py-3"
            style={{ borderColor: amountError ? "var(--ws-error)" : "var(--ws-line)" }}
          >
            <span className="ws-mono text-xl text-[var(--ws-ink-soft)]">¥</span>
            <input
              type="text"
              inputMode="decimal"
              value={amount}
              onChange={(e) => setAmount(e.target.value)}
              placeholder={t("me.walletAmountPlaceholder", { min: RECHARGE_MIN_YUAN })}
              aria-label={t("me.walletAmountAria")}
              className="ws-mono w-full bg-transparent text-xl outline-none placeholder:text-[var(--ws-ink-faint)] placeholder:text-base"
            />
          </label>

          <div className="flex flex-wrap items-center gap-2">
            <span className="text-xs text-[var(--ws-ink-faint)]">{t("me.walletPresetLabel")}</span>
            {RECHARGE_PRESETS.map((p) => (
              <button
                key={p}
                onClick={() => setAmount(String(p))}
                aria-pressed={amount.trim() === String(p)}
                className="rounded-[var(--ws-radius-md)] border bg-[var(--ws-paper-2)] px-3 py-1 text-sm transition-colors"
                style={{
                  borderColor:
                    amount.trim() === String(p) ? "var(--ws-accent)" : "var(--ws-line)",
                }}
              >
                ¥{p}
              </button>
            ))}
          </div>
        </div>

        {/* 实时预览（后端权威报价） / 校验错误 / 折扣阶梯说明 */}
        {amountError ? (
          <p className="mt-3 text-xs" style={{ color: "var(--ws-error)" }}>
            {amountError}
          </p>
        ) : quote ? (
          <div className="mt-3 rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] px-4 py-3">
            <div className="flex flex-wrap items-baseline gap-x-6 gap-y-1">
              <span>
                <span className="text-sm text-[var(--ws-ink-soft)]">{t("me.walletCredited")} </span>
                <span className="ws-mono text-xl" title={formatCredits(quote.credits, locale)}>
                  {creditsToYuan(quote.credits)}
                </span>
              </span>
              <span className="text-sm text-[var(--ws-ink-soft)]">
                {t("me.walletDiscount")} <span className="text-[var(--ws-ink)]">{t(rechargeDiscountLabelKey(quote.discount_label))}</span>
              </span>
              <span className="text-sm text-[var(--ws-ink-soft)]">
                {t("me.walletForgeTimes", { n: quote.forge_times })}
              </span>
            </div>
          </div>
        ) : (
          <div className="mt-3 rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] px-4 py-3 text-xs text-[var(--ws-ink-faint)]">
            {t("me.walletLadderIntro")}
            {RECHARGE_DISCOUNT_LADDER.map((d, i) => (
              <span key={d.range}>
                {i > 0 ? " · " : " "}
                {d.range} {t(d.label)}
              </span>
            ))}
          </div>
        )}

        <div className="mt-4 flex items-center gap-3">
          <span className="text-sm text-[var(--ws-ink-soft)]">{t("me.walletPayMethod")}</span>
          <span className="rounded-[var(--ws-radius-md)] border border-[var(--ws-accent)] bg-[var(--ws-paper-2)] px-4 py-2 text-sm">
            ● {t("me.walletPayWechat")}
          </span>
        </div>

        {view ? (
          <div
            className="mt-3 flex items-center justify-between rounded-[var(--ws-radius-md)] border px-3 py-2 text-xs"
            style={{ borderColor: "var(--ws-error)", color: "var(--ws-error)" }}
          >
            <span>
              {view.message}
            </span>
            {reorderable ? (
              <button
                className="shrink-0 underline"
                onClick={() => {
                  order.resetIntent(); // 重新下单 = 新幂等键（§0.3 例外，P5）
                  submit();
                }}
              >
                {t("me.walletReorder")}
              </button>
            ) : null}
          </div>
        ) : null}

        <div className="mt-4">
          <Button
            variant="primary"
            loading={order.isPending}
            disabled={!canSubmit}
            onClick={submit}
          >
            {validAmount ? t("me.walletTopUpAmount", { amount: validAmount }) : t("me.walletTopUp")}
          </Button>
        </div>
      </section>

      {/* 流水（账本词系；金额中性色 + 等宽右对齐） */}
      <section>
        <h2 className="mb-3 text-lg">{t("me.walletLedgerTitle")}</h2>
        {ledger.isLoading ? (
          <ListSkeleton />
        ) : ledger.isError ? (
          <div className="flex items-center justify-between rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-4 text-sm">
            <span style={{ color: "var(--ws-error)" }}>
              {errorView(ledger.error, t).message}
            </span>
            <button className="underline" onClick={() => void ledger.refetch()}>
              {t("common.retry")}
            </button>
          </div>
        ) : entries.length === 0 ? (
          <div className="rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-8 text-center text-sm text-[var(--ws-ink-soft)]">
            {t("me.walletLedgerEmpty")}
          </div>
        ) : (
          <div className="flex flex-col rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)]">
            {entries.map((e, i) => (
              <div
                key={`${e.ref_no}-${i}`}
                className="flex items-center gap-4 border-b border-[var(--ws-line)] px-4 py-2.5 text-sm last:border-b-0"
              >
                <span
                  className="ws-mono w-24 shrink-0 text-end"
                  title={formatDelta(e.delta, locale)}
                >
                  {formatDeltaYuan(e.delta)}
                </span>
                <span className="w-24 shrink-0 text-[var(--ws-ink-soft)]">
                  {t(ledgerReasonText(e.reason))}
                </span>
                <span className="ws-mono min-w-0 flex-1 truncate text-[var(--ws-ink-faint)]">
                  {truncateRef(e.ref_no)}
                </span>
                <span className="ws-mono shrink-0 text-xs text-[var(--ws-ink-faint)]">
                  {formatDateTime(e.at, locale)}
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
