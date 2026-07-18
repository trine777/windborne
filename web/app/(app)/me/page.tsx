/**
 * Dashboard（UX §3.8）：GET /me/dashboard 一次取四区；四区皆是入口，不承载操作。
 * 降级态：对应数据键缺失 → 分区灰显不阻塞，绝不整页报错（开口#4）。
 */
"use client";

import Link from "next/link";
import { useQuery } from "@tanstack/react-query";
import { getDashboard, getWallet } from "@/lib/api/endpoints/wallet";
import { qk } from "@/lib/query/keys";
import { creditsToYuan, formatCredits, relativeTime, shortId, truncateRef } from "@/lib/format";
import { statusChip } from "@/lib/forge/timeline";
import { Card } from "@/components/ui/Card";
import { Chip } from "@/components/ui/Chip";
import { Skeleton } from "@/components/ui/Skeleton";
import { buttonClasses } from "@/components/ui/Button";
import { useLocale, useT } from "@/lib/i18n/provider";

/** 订单状态 → 字典 key（M6：enum 仅 wire，展示走 t()） */
const ORDER_STATUS_KEY: Record<string, string> = {
  placed: "me.orderStatusPlaced",
  paid: "me.orderStatusPaid",
  fulfilled: "me.orderStatusFulfilled",
  expired: "me.orderStatusExpired",
};

function Degraded() {
  const t = useT();
  return (
    <p className="text-sm text-[var(--ws-ink-faint)]">{t("me.dashSectionUnavailable")}</p>
  );
}

export default function DashboardPage() {
  const t = useT();
  const { locale } = useLocale();
  const q = useQuery({ queryKey: qk.dashboard, queryFn: getDashboard });
  const wallet = useQuery({ queryKey: qk.wallet, queryFn: getWallet });
  const d = q.data;

  return (
    <div className="ws-fade-up flex flex-col gap-6">
      <h1 className="text-2xl">{t("me.dashTitle")}</h1>
      <div className="grid grid-cols-1 gap-6 md:grid-cols-2">
        {/* 余额卡 */}
        <Card>
          <h2 className="mb-3 text-base text-[var(--ws-ink-soft)]">{t("me.dashAvailableBalance")}</h2>
          {q.isLoading ? (
            <Skeleton className="h-8 w-32" />
          ) : d?.wallet ? (
            <>
              <p
                className="ws-mono text-[32px] leading-[1.2]"
                title={formatCredits(d.wallet.available, locale)}
              >
                {creditsToYuan(d.wallet.available)}
              </p>
              {wallet.data && wallet.data.free_forge_quota > 0 ? (
                <p className="mt-1 text-xs" style={{ color: "var(--ws-info)" }}>
                  {t("me.dashFreeForge", { n: wallet.data.free_forge_quota })}
                </p>
              ) : null}
              <div className="mt-3 flex gap-3">
                <Link href="/me/wallet" className={buttonClasses("secondary")}>
                  {t("me.dashTopUp")}
                </Link>
                <Link href="/me/wallet" className={buttonClasses("ghost")}>
                  {t("me.dashDetails")}
                </Link>
              </div>
            </>
          ) : (
            <Degraded />
          )}
        </Card>

        {/* 最近炉次 */}
        <Card>
          <h2 className="mb-3 text-base text-[var(--ws-ink-soft)]">{t("me.dashRecentJobs")}</h2>
          {q.isLoading ? (
            <Skeleton className="h-16 w-full" />
          ) : d?.recent_jobs ? (
            d.recent_jobs.length === 0 ? (
              <p className="text-sm text-[var(--ws-ink-faint)]">{t("me.dashNoJobs")}</p>
            ) : (
              <div className="flex flex-col gap-2">
                {d.recent_jobs.slice(0, 3).map((job) => {
                  const chip = statusChip(job.status);
                  return (
                    <Link
                      key={job.id}
                      href={`/forge/${job.id}`}
                      className="flex items-center justify-between text-sm hover:text-[var(--ws-accent)]"
                    >
                      <span className="flex items-center gap-2">
                        <span className="ws-mono">{shortId(job.id)}</span>
                        <Chip color={chip.color} pulse={chip.pulse}>
                          {t(chip.labelKey)}
                        </Chip>
                      </span>
                      <span className="text-xs text-[var(--ws-ink-faint)]">
                        {relativeTime(job.created_at, t, locale)}
                      </span>
                    </Link>
                  );
                })}
              </div>
            )
          ) : (
            <Degraded />
          )}
          <Link
            href="/forge"
            className="mt-3 block text-right text-xs text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]"
          >
            {t("me.dashAllJobs")}
          </Link>
        </Card>

        {/* 资产 */}
        <Card>
          <h2 className="mb-3 text-base text-[var(--ws-ink-soft)]">{t("me.dashAssets")}</h2>
          {q.isLoading ? (
            <Skeleton className="h-8 w-16" />
          ) : d?.library_count !== undefined ? (
            <p className="ws-mono text-[32px] leading-[1.2]">
              {d.library_count} <span className="text-base">{t("me.dashAssetsUnit")}</span>
            </p>
          ) : (
            <Degraded />
          )}
          <Link
            href="/library"
            className="mt-3 block text-end text-xs text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]"
          >
            {t("me.dashToLibrary")}
          </Link>
        </Card>

        {/* 最近订单 */}
        <Card>
          <h2 className="mb-3 text-base text-[var(--ws-ink-soft)]">{t("me.dashRecentOrders")}</h2>
          {q.isLoading ? (
            <Skeleton className="h-16 w-full" />
          ) : d?.recent_orders ? (
            d.recent_orders.length === 0 ? (
              <p className="text-sm text-[var(--ws-ink-faint)]">{t("me.dashNoOrders")}</p>
            ) : (
              <div className="flex flex-col gap-2">
                {d.recent_orders.slice(0, 3).map((o) => (
                  <div
                    key={o.order_no}
                    className="flex items-center justify-between text-sm"
                  >
                    <span className="ws-mono">◦ {truncateRef(o.order_no)}</span>
                    <span className="text-xs text-[var(--ws-ink-soft)]">
                      {ORDER_STATUS_KEY[o.status] ? t(ORDER_STATUS_KEY[o.status]) : o.status}{" "}
                      <span className="ws-mono">¥{o.amount}</span>
                    </span>
                  </div>
                ))}
              </div>
            )
          ) : (
            <Degraded />
          )}
          <Link
            href="/me/orders"
            className="mt-3 block text-end text-xs text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]"
          >
            {t("me.dashAllOrders")}
          </Link>
        </Card>
      </div>
    </div>
  );
}
