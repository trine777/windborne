/**
 * CSR 鉴权区布局（FRONTEND §3）：AuthGuard——挂载时无 access → 静默 refreshOnce()
 * 一次 → 失败跳 /login?next=（无中间报错闪烁，UX §4.3）。
 * 顶栏 = UX §2.1：logo + 锻造/资产库 + 钱包余额徽章 + 头像菜单。
 * 移动端（<768px，UX §2.2 / B14）：导航与头像菜单收进 ☰ 抽屉（paper 全高右抽屉 +
 * hairline 左边线，含登出）；余额徽章保留在顶栏。
 */
"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import * as DropdownMenu from "@radix-ui/react-dropdown-menu";
import * as Dialog from "@radix-ui/react-dialog";
import { Menu, X } from "lucide-react";
import { useAuthStore } from "@/lib/auth/store";
import { refreshOnce, logout } from "@/lib/auth/refresh";
import { getWallet } from "@/lib/api/endpoints/wallet";
import { qk } from "@/lib/query/keys";
import { formatCredits, creditsToYuan } from "@/lib/format";
import { Skeleton } from "@/components/ui/Skeleton";

/** 头像菜单/抽屉共用账户项（UX §2.1） */
const ACCOUNT_ITEMS: ReadonlyArray<readonly [string, string]> = [
  ["总览", "/me"],
  ["钱包", "/me/wallet"],
  ["我的技能", "/me/skills"],
  ["订单", "/me/orders"],
  ["MCP 接入", "/me/mcp"],
  ["意见反馈", "/me/feedback"],
  ["设置", "/me/settings"],
];

const NAV_ITEMS: ReadonlyArray<readonly [string, string]> = [
  ["锻造", "/forge"],
  ["资产库", "/library"],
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
  const router = useRouter();
  const pathname = usePathname();
  const [ready, setReady] = useState(false);

  useEffect(() => {
    if (access) {
      setReady(true);
      return;
    }
    let cancelled = false;
    void refreshOnce().then((jwt) => {
      if (cancelled) return;
      if (jwt) {
        setReady(true);
      } else {
        router.replace(`/login?next=${encodeURIComponent(pathname)}`);
      }
    });
    return () => {
      cancelled = true;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [access]);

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
            ◆ windborne
          </Link>
          {/* 桌面导航（<768px 收进抽屉，UX §2.2） */}
          <nav className="hidden gap-6 md:flex">
            {NAV_ITEMS.map(([label, href]) => (
              <Link
                key={href}
                href={href}
                className={navCls(href)}
                aria-current={pathname.startsWith(href) ? "page" : undefined}
              >
                {label}
              </Link>
            ))}
          </nav>
        </div>
        <div className="flex items-center gap-4">
          {/* 钱包余额徽章：等宽数字展示可用 credits，hover 换算 ¥；quota>0 → info 圆点 */}
          <Link
            href="/me/wallet"
            className="flex items-center gap-2 rounded-[var(--ws-radius-sm)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] px-3 py-1"
            title={
              wallet.data ? `≈ ${creditsToYuan(wallet.data.available)}` : undefined
            }
          >
            {wallet.data && wallet.data.free_forge_quota > 0 ? (
              <>
                <span
                  className="h-2 w-2 rounded-full"
                  style={{ backgroundColor: "var(--ws-info)" }}
                  title="你还有 1 次免费锻造"
                  aria-hidden
                />
                {/* M2：tooltip 信息对读屏可达 */}
                <span className="sr-only">你还有 1 次免费锻造</span>
              </>
            ) : null}
            {wallet.data ? (
              <span className="ws-mono text-sm">
                ⬡ {formatCredits(wallet.data.available)}
                {/* M2：hover ¥换算对读屏可达 */}
                <span className="sr-only">
                  ，约合 {creditsToYuan(wallet.data.available)}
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
                className="hidden h-8 w-8 items-center justify-center rounded-[var(--ws-radius-sm)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] text-xs text-[var(--ws-ink-soft)] md:flex"
                aria-label="账户菜单"
              >
                我
              </button>
            </DropdownMenu.Trigger>
            <DropdownMenu.Portal>
              <DropdownMenu.Content
                align="end"
                sideOffset={6}
                className="z-50 min-w-40 rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper)] p-1 shadow-[var(--ws-shadow-lg)]"
              >
                {ACCOUNT_ITEMS.map(([label, href]) => (
                  <DropdownMenu.Item key={href} asChild>
                    <Link
                      href={href}
                      className="block rounded-[var(--ws-radius-sm)] px-3 py-1.5 text-sm text-[var(--ws-ink-soft)] hover:bg-[var(--ws-line-soft)] hover:text-[var(--ws-ink)] data-[highlighted]:bg-[var(--ws-line-soft)] data-[highlighted]:text-[var(--ws-ink)]"
                    >
                      {label}
                    </Link>
                  </DropdownMenu.Item>
                ))}
                <DropdownMenu.Separator className="my-1 h-px bg-[var(--ws-line)]" />
                <DropdownMenu.Item asChild>
                  <button
                    onClick={() => logout()}
                    className="block w-full rounded-[var(--ws-radius-sm)] px-3 py-1.5 text-left text-sm hover:bg-[var(--ws-line-soft)] data-[highlighted]:bg-[var(--ws-line-soft)] data-[highlighted]:text-[var(--ws-ink)]"
                    style={{ color: "var(--ws-error)" }}
                  >
                    登出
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
 * 移动端 ☰ 抽屉（UX §2.2 / B14）：paper 全高右抽屉 + hairline 左边线（卡片纪律：
 * 层级靠 hairline，不加投影），含两个一级导航 + 头像菜单全部项 + 登出；
 * 可点目标 ≥44px；右滑入（ws-drawer-in，prefers-reduced-motion 关）。
 */
function MobileDrawer({ pathname }: { pathname: string }) {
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
          aria-label="打开菜单"
        >
          <Menu size={20} strokeWidth={1.75} aria-hidden />
        </button>
      </Dialog.Trigger>
      <Dialog.Portal>
        <Dialog.Overlay className="fixed inset-0 z-40 bg-[var(--ws-navy)]/30 md:hidden" />
        <Dialog.Content
          aria-describedby={undefined}
          className="ws-drawer-in fixed inset-y-0 right-0 z-50 flex w-[280px] max-w-[80vw] flex-col border-l border-[var(--ws-line)] bg-[var(--ws-paper)] px-4 py-3 md:hidden"
        >
          <div className="flex items-center justify-between border-b border-[var(--ws-line)] pb-2">
            <Dialog.Title className="ws-kicker text-[var(--ws-ink-soft)]">
              菜单
            </Dialog.Title>
            <Dialog.Close asChild>
              <button
                className="flex h-11 w-11 items-center justify-center text-[var(--ws-ink-soft)] hover:text-[var(--ws-ink)]"
                aria-label="关闭菜单"
              >
                <X size={20} strokeWidth={1.75} aria-hidden />
              </button>
            </Dialog.Close>
          </div>
          <nav className="flex flex-col">
            {NAV_ITEMS.map(([label, href]) => (
              <Link
                key={href}
                href={href}
                className={itemCls(href)}
                aria-current={pathname.startsWith(href) ? "page" : undefined}
              >
                {label}
              </Link>
            ))}
            {ACCOUNT_ITEMS.map(([label, href]) => (
              <Link key={href} href={href} className={itemCls(href)}>
                {label}
              </Link>
            ))}
            <button
              onClick={() => logout()}
              className="flex min-h-11 items-center px-2 text-left text-sm"
              style={{ color: "var(--ws-error)" }}
            >
              登出
            </button>
          </nav>
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
}
