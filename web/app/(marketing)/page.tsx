/**
 * Landing（UX §3.1，价值阶梯叙事）：hero + 价值阶梯三卡 + 五域静态流程 + 页脚。
 * i18n：server component 读 cookie 本地化（getServerT）；阿语默认 RTL。
 * 价格事实 = PRICING_AND_BILLING §0/§1。文案主动管理时长预期（不写「秒出」）。
 */
import Link from "next/link";
import { buttonClasses } from "@/components/ui/Button";
import { NAIL_PACK_PRODUCT_ID } from "@/lib/catalog";
import { TIMELINE_NODES } from "@/lib/forge/timeline";
import { SITE_CONTACT_MAILTO } from "@/lib/site";
import { LanguageSwitcher } from "@/components/LanguageSwitcher";
import { getServerT } from "@/lib/i18n/server";

export default async function LandingPage() {
  const { t } = await getServerT();
  // 五域流程 = 六节点表去掉排队节点（节点 2-6），静态 navy 实心（UX §3.1 / K5）
  const flowNodes = TIMELINE_NODES.filter((n) => n.index >= 2);

  return (
    <div className="min-h-screen bg-[var(--ws-paper)]">
      {/* 顶栏（未登录态，UX §2.1）：导航项 + 语言切换 + Ghost 登录 + Primary CTA */}
      <header className="mx-auto flex h-14 max-w-[1080px] items-center justify-between px-6">
        <div className="flex items-center gap-8">
          <Link href="/" className="whitespace-nowrap text-base font-medium">
            ◆ windborne
          </Link>
          <nav className="hidden gap-6 text-sm text-[var(--ws-ink-soft)] md:flex">
            <Link href="/forge" className="hover:text-[var(--ws-ink)]">
              {t("nav.forge")}
            </Link>
            <Link href="/library" className="hover:text-[var(--ws-ink)]">
              {t("nav.library")}
            </Link>
          </nav>
        </div>
        <div className="flex items-center gap-3">
          <LanguageSwitcher />
          <Link href="/login" className={buttonClasses("ghost")}>
            {t("common.login")}
          </Link>
          <Link
            href="/register"
            className={buttonClasses("secondary", "hidden sm:inline-flex")}
          >
            {t("landing.headerCta")}
          </Link>
        </div>
      </header>

      {/* hero */}
      <section className="ws-grid-bg relative mx-auto max-w-[1080px] overflow-hidden px-6 py-24 text-center">
        <div className="ws-fade-up relative">
          <h1 className="text-[32px] leading-[1.2]">{t("landing.heroTitle")}</h1>
          <p className="mt-4 text-sm text-[var(--ws-ink-soft)]">
            {t("landing.heroSub")}
          </p>
          <div className="mt-8">
            <Link href="/register" className={buttonClasses("primary")}>
              {t("landing.ctaFirst")}
            </Link>
          </div>
          <p className="mt-3 text-xs text-[var(--ws-ink-faint)]">
            {t("landing.noRecharge")}
          </p>
        </div>
      </section>

      {/* 价值阶梯三卡 */}
      <section className="mx-auto grid max-w-[1080px] grid-cols-1 gap-6 px-6 py-8 md:grid-cols-3">
        <div className="flex flex-col gap-2 rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-4 transition-colors hover:border-[var(--ws-navy)]">
          <h2 className="text-lg">{t("landing.tier1Title")}</h2>
          <p className="ws-mono text-2xl">{t("landing.tier1Price")}</p>
          <p className="text-sm text-[var(--ws-ink-soft)]">
            {t("landing.tier1Sub")}
          </p>
          <Link href="/forge" className={`${buttonClasses("secondary")} mt-auto`}>
            {t("common.startForge")}
          </Link>
        </div>
        <div className="flex flex-col gap-2 rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-4 transition-colors hover:border-[var(--ws-navy)]">
          <h2 className="text-lg">{t("landing.tier2Title")}</h2>
          <p className="text-sm text-[var(--ws-ink-soft)]">
            {t("landing.tier2Sub")}
          </p>
          <p className="ws-mono text-sm text-[var(--ws-ink-soft)]">
            {t("landing.tier2Discount")}
          </p>
          <Link
            href="/me/wallet"
            className={`${buttonClasses("secondary")} mt-auto`}
          >
            {t("landing.tier2Cta")}
          </Link>
        </div>
        <div className="flex flex-col gap-2 rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-4 transition-colors hover:border-[var(--ws-navy)]">
          <h2 className="text-lg">{t("landing.tier3Title")}</h2>
          <p className="text-sm text-[var(--ws-ink-soft)]">
            {t("landing.tier3Sub")}
          </p>
          <Link
            href={`/buy/${NAIL_PACK_PRODUCT_ID}`}
            className={`${buttonClasses("secondary")} mt-auto`}
          >
            {t("landing.tier3Cta")}
          </Link>
        </div>
      </section>

      {/* 锻造如何工作（五域静态流程） */}
      <section className="mx-auto max-w-[1080px] px-6 py-12">
        <h2 className="mb-8 text-center text-lg">{t("landing.howTitle")}</h2>
        <div className="mx-auto flex max-w-xl items-start">
          {flowNodes.map((node, i) => (
            <div key={node.id} className="flex flex-1 items-start">
              {i > 0 ? (
                <div className="flex h-2.5 flex-1 items-center" aria-hidden>
                  <div className="h-px w-full bg-[var(--ws-line)]" />
                </div>
              ) : null}
              <div className="flex flex-col items-center gap-2 px-1">
                <span
                  className="block h-2.5 w-2.5 rounded-full"
                  style={{ backgroundColor: "var(--ws-navy)" }}
                  aria-hidden
                />
                <span className="ws-kicker text-[var(--ws-ink-soft)]">
                  {t(node.label)}
                </span>
              </div>
            </div>
          ))}
        </div>
        <p className="mt-6 text-center text-sm text-[var(--ws-ink-soft)]">
          {t("landing.howNote")}
        </p>
      </section>

      {/* 底部 CTA */}
      <section className="mx-auto max-w-[1080px] px-6 py-16 text-center">
        <div className="border-t border-[var(--ws-line)] pt-12">
          <h2 className="text-lg">{t("landing.bottomTitle")}</h2>
          <p className="mt-2 text-sm text-[var(--ws-ink-soft)]">
            {t("landing.noRecharge")}
          </p>
          <div className="mt-6">
            <Link href="/register" className={buttonClasses("primary")}>
              {t("landing.ctaFirst")}
            </Link>
          </div>
        </div>
      </section>

      {/* 页脚 */}
      <footer className="mx-auto flex max-w-[1080px] items-center justify-center gap-4 px-6 py-10 text-xs text-[var(--ws-ink-faint)]">
        <a
          href={SITE_CONTACT_MAILTO}
          className="text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]"
        >
          {t("landing.footerContact")}
        </a>
        <span>·</span>
        <span>© windborne</span>
      </footer>
    </div>
  );
}
