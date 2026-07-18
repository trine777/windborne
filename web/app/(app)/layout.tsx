/**
 * CSR 鉴权区布局（FRONTEND §3）：AuthGuard——挂载时无 access → 静默 refreshOnce()
 * 一次 → 失败跳 /login?next=（无中间报错闪烁，UX §4.3）。
 * 顶栏 = UX §2.1：logo + 锻造/资产库 + 语言切换 + 钱包余额徽章 + 头像菜单。
 * i18n：use client → useT()；导航/账户项存「字典 key」,渲染时 t(key)。
 */
"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import * as DropdownMenu from "@radix-ui/react-dropdown-menu";
import * as Dialog from "@radix-ui/react-dialog";
import { Menu, User, X } from "lucide-react";
import { useAuthStore } from "@/lib/auth/store";
import { refreshOnce, logout } from "@/lib/auth/refresh";
import { getWallet } from "@/lib/api/endpoints/wallet";
import { qk } from "@/lib/query/keys";
import { formatCredits, creditsToYuan } from "@/lib/format";
import { Skeleton } from "@/components/ui/Skeleton";
import { useLocale, useT } from "@/lib/i18n/provider";
import { LanguageSwitcher } from "@/components/LanguageSwitcher";
import { BrandLogo } from "@/components/BrandLogo";

/** 头像菜单/抽屉共用账户项：[字典 key, href]（UX §2.1） */
const ACCOUNT_ITEMS: ReadonlyArray<readonly [string, string]> = [
  ["account.overview", "/me"],
  ["account.wallet", "/me/wallet"],
  ["account.skills", "/me/skills"],
  ["account.orders", "/me/orders"],
  ["account.mcp", "/me/mcp"],
  ["account.feedback", "/me/feedback"],
  ["account.settings", "/me/settings"],
];

const NAV_ITEMS: ReadonlyArray<readonly [string, string]> = [
  ["nav.forge", "/forge"],
  ["nav.library", "/library"],
];

export default function AppLayout({ children }: { children: React.ReactNode }) {
  return (
    <AuthGuard>
      <AppHeader />
      <main className="mx-auto w-full max-w-[1080px] px-4 py-8 md:px-12">
        {children}
      </main>
    </AuthGuard>
  );
}

function AuthGuard({ children }: { children: React.ReactNode }) {
  const access = useAuthStore((s) => s.access);
  const status = useAuthStore((s) => s.status);
  const router = useRouter();
  const pathname = usePathname();
  const [ready, setReady] = useState(false);

  useEffect(() => {
    if (access) {
      setReady(true);
      return;
    }
    setReady(false);
    if (status === "anon") {
      router.replace(`/login?next=${encodeURIComponent(pathname)}`);
      return;
    }
    let cancelled = false;
    const restore = () => void refreshOnce().then((jwt) => {
      if (cancelled) return;
      if (jwt) {
        setReady(true);
      } else if (useAuthStore.getState().status === "anon") {
        router.replace(`/login?next=${encodeURIComponent(pathname)}`);
      }
    });
    restore();
    window.addEventListener("online", restore);
    return () => {
      cancelled = true;
      window.removeEventListener("online", restore);
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [access, status]);

  if (!ready) {
    // 先画布局再填数（UX §4.2）：骨架不闪错
    return (
      <div className="mx-auto max-w-[1080px] px-4 py-8 md:px-12">
        <Skeleton className="mb-6 h-10 w-full" />
        <Skeleton className="h-48 w-full" />
      </div>
    );
  }
  return <>{children}</>;
}

function AppHeader() {
  const t = useT();
  const { locale } = useLocale();
  const pathname = usePathname();
  const wallet = useQuery({ queryKey: qk.wallet, queryFn: getWallet });

  const navCls = (href: string) =>
    `border-b-2 pb-1 text-sm transition-colors ${
      pathname.startsWith(href)
        ? "border-[var(--ws-accent)] text-[var(--ws-ink)]"
        : "border-transparent text-[var(--ws-ink-soft)] hover:text-[var(--ws-ink)]"
    }`;

  return (
    <header className="border-b border-[var(--ws-line)] bg-[var(--ws-paper)]">
      <div className="mx-auto flex h-14 max-w-[1080px] items-center justify-between px-4 md:px-12">
        <div className="flex items-center gap-8">
          <Link href="/" className="whitespace-nowrap text-base font-medium">
            <BrandLogo />
          </Link>
          {/* 桌面导航（<768px 收进抽屉，UX §2.2） */}
          <nav className="hidden gap-6 md:flex">
            {NAV_ITEMS.map(([labelKey, href]) => (
              <Link
                key={href}
                href={href}
                className={navCls(href)}
                aria-current={pathname.startsWith(href) ? "page" : undefined}
              >
                {t(labelKey)}
              </Link>
            ))}
          </nav>
        </div>
        <div className="flex items-center gap-4">
          <LanguageSwitcher className="hidden md:inline-flex" />
          {/* 钱包余额徽章：人民币为用户主单位；credits 仅在 tooltip 辅助展示。 */}
          <Link
            href="/me/wallet"
            className="flex items-center gap-2 rounded-[var(--ws-radius-sm)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] px-3 py-1"
            title={wallet.data ? formatCredits(wallet.data.available, locale) : undefined}
          >
            {wallet.data && wallet.data.free_forge_quota > 0 ? (
              <>
                <span
                  className="h-2 w-2 rounded-full"
                  style={{ backgroundColor: "var(--ws-info)" }}
                  title={t("shell.freeForgeLeft")}
                  aria-hidden
                />
                {/* M2：tooltip 信息对读屏可达 */}
                <span className="sr-only">{t("shell.freeForgeLeft")}</span>
              </>
            ) : null}
            {wallet.data ? (
              <span className="ws-mono text-sm">
                {creditsToYuan(wallet.data.available)}
                {/* M2：hover ¥换算对读屏可达 */}
                <span className="sr-only">
                  {t("shell.walletApproxSr", {
                    amount: formatCredits(wallet.data.available, locale),
                  })}
                </span>
              </span>
            ) : (
              <Skeleton className="h-4 w-16" />
            )}
          </Link>
          {/* 头像菜单（Radix DropdownMenu，--ws-paper 底浮层；<768px 收进抽屉） */}
          <DropdownMenu.Root>
            <DropdownMenu.Trigger asChild>
              <button
                className="hidden h-8 w-8 items-center justify-center rounded-[var(--ws-radius-sm)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] text-[var(--ws-ink-soft)] transition-colors hover:border-[var(--ws-ink-soft)] hover:text-[var(--ws-ink)] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[var(--ws-accent)] md:flex"
                aria-label={t("shell.accountMenu")}
                title={t("shell.accountMenu")}
              >
                <User size={18} strokeWidth={1.75} aria-hidden />
              </button>
            </DropdownMenu.Trigger>
            <DropdownMenu.Portal>
              <DropdownMenu.Content
                align="end"
                sideOffset={6}
                className="z-50 min-w-40 rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper)] p-1 shadow-[var(--ws-shadow-lg)]"
              >
                {ACCOUNT_ITEMS.map(([labelKey, href]) => (
                  <DropdownMenu.Item key={href} asChild>
                    <Link
                      href={href}
                      className="block rounded-[var(--ws-radius-sm)] px-3 py-1.5 text-sm text-[var(--ws-ink-soft)] hover:bg-[var(--ws-line-soft)] hover:text-[var(--ws-ink)] data-[highlighted]:bg-[var(--ws-line-soft)] data-[highlighted]:text-[var(--ws-ink)]"
                    >
                      {t(labelKey)}
                    </Link>
                  </DropdownMenu.Item>
                ))}
                <DropdownMenu.Separator className="my-1 h-px bg-[var(--ws-line)]" />
                <DropdownMenu.Item asChild>
                  <button
                    onClick={() => logout()}
                    className="block w-full rounded-[var(--ws-radius-sm)] px-3 py-1.5 text-start text-sm hover:bg-[var(--ws-line-soft)] data-[highlighted]:bg-[var(--ws-line-soft)] data-[highlighted]:text-[var(--ws-ink)]"
                    style={{ color: "var(--ws-error)" }}
                  >
                    {t("common.logout")}
                  </button>
                </DropdownMenu.Item>
              </DropdownMenu.Content>
            </DropdownMenu.Portal>
          </DropdownMenu.Root>
          <MobileDrawer pathname={pathname} />
        </div>
      </div>
    </header>
  );
}

/**
 * 移动端 ☰ 抽屉（UX §2.2 / B14）：paper 全高抽屉（RTL 自动靠起始边）+ hairline 边线
 * （卡片纪律：层级靠 hairline，不加投影），含两个一级导航 + 头像菜单全部项 + 语言切换 + 登出；
 * 可点目标 ≥44px。
 */
function MobileDrawer({ pathname }: { pathname: string }) {
  const t = useT();
  const [open, setOpen] = useState(false);

  // 路由变化即收抽屉（导航后不留浮层）
  useEffect(() => {
    setOpen(false);
  }, [pathname]);

  const itemCls = (href: string) => {
    const active = href === "/me" ? pathname === "/me" : pathname.startsWith(href);
    return `flex min-h-11 items-center border-b border-[var(--ws-line)] px-2 text-sm ${
      active
        ? "text-[var(--ws-accent)]"
        : "text-[var(--ws-ink-soft)] hover:text-[var(--ws-ink)]"
    }`;
  };

  return (
    <Dialog.Root open={open} onOpenChange={setOpen}>
      <Dialog.Trigger asChild>
        <button
          className="flex h-11 w-11 items-center justify-center text-[var(--ws-ink-soft)] hover:text-[var(--ws-ink)] md:hidden"
          aria-label={t("shell.openMenu")}
        >
          <Menu size={20} strokeWidth={1.75} aria-hidden />
        </button>
      </Dialog.Trigger>
      <Dialog.Portal>
        <Dialog.Overlay className="fixed inset-0 z-40 bg-[var(--ws-navy)]/30 md:hidden" />
        <Dialog.Content
          aria-describedby={undefined}
          className="ws-drawer-in fixed inset-y-0 end-0 z-50 flex w-[280px] max-w-[80vw] flex-col border-s border-[var(--ws-line)] bg-[var(--ws-paper)] px-4 py-3 md:hidden"
        >
          <div className="flex items-center justify-between border-b border-[var(--ws-line)] pb-2">
            <Dialog.Title className="ws-kicker text-[var(--ws-ink-soft)]">
              {t("common.menu")}
            </Dialog.Title>
            <Dialog.Close asChild>
              <button
                className="flex h-11 w-11 items-center justify-center text-[var(--ws-ink-soft)] hover:text-[var(--ws-ink)]"
                aria-label={t("shell.closeMenu")}
              >
                <X size={20} strokeWidth={1.75} aria-hidden />
              </button>
            </Dialog.Close>
          </div>
          <nav className="flex flex-col">
            {NAV_ITEMS.map(([labelKey, href]) => (
              <Link
                key={href}
                href={href}
                className={itemCls(href)}
                aria-current={pathname.startsWith(href) ? "page" : undefined}
              >
                {t(labelKey)}
              </Link>
            ))}
            {ACCOUNT_ITEMS.map(([labelKey, href]) => (
              <Link key={href} href={href} className={itemCls(href)}>
                {t(labelKey)}
              </Link>
            ))}
            <div className="flex min-h-11 items-center px-2">
              <LanguageSwitcher className="px-0" />
            </div>
            <button
              onClick={() => logout()}
              className="flex min-h-11 items-center px-2 text-start text-sm"
              style={{ color: "var(--ws-error)" }}
            >
              {t("common.logout")}
            </button>
          </nav>
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
}
