/**
 * Landing（UX §3.1，价值阶梯叙事）：hero + 价值阶梯三卡 + 五域静态流程 + 页脚。
 * i18n：server component 读 cookie 本地化（getServerT）；中文默认，阿语 RTL。
 * 价格事实 = PRICING_AND_BILLING §0/§1。文案主动管理时长预期（不写「秒出」）。
 */
import Link from "next/link";
import { buttonClasses } from "@/components/ui/Button";
import { NAIL_PACK_PRODUCT_ID } from "@/lib/catalog";
import { TIMELINE_NODES } from "@/lib/forge/timeline";
import { SITE_CONTACT_MAILTO } from "@/lib/site";
import { LanguageSwitcher } from "@/components/LanguageSwitcher";
import { BrandLogo } from "@/components/BrandLogo";
import { LegalLinks } from "@/components/LegalLinks";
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
            <BrandLogo />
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
          <span className="hidden sm:block">
            <Link href="/register" className={buttonClasses("secondary")}>
              {t("landing.headerCta")}
            </Link>
          </span>
        </div>
      </header>

      {/* hero：价值主张 + 可读产品证明，同屏回答「是什么」与「会产出什么」 */}
      <section className="ws-grid-bg relative mx-auto max-w-[1080px] overflow-hidden px-6 py-16 md:py-24">
        <div className="ws-fade-up relative grid items-center gap-12 md:grid-cols-[1.05fr_0.95fr]">
          <div>
            <p className="ws-kicker text-[var(--ws-accent)]">
              {t("landing.heroEyebrow")}
            </p>
            <h1 className="mt-4 text-[36px] leading-[1.15] md:text-[44px]">
              {t("landing.heroTitle")}
            </h1>
            <p className="mt-5 max-w-xl text-base leading-7 text-[var(--ws-ink-soft)]">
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

          <div className="border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-5">
            <div className="flex items-center justify-between border-b border-[var(--ws-line)] pb-3">
              <span className="ws-kicker text-[var(--ws-ink-soft)]">
                {t("landing.proofKicker")}
              </span>
              <span className="ws-mono text-xs text-[var(--ws-success)]">
                {t("landing.proofStatus")}
              </span>
            </div>
            <div className="py-4">
              <p className="ws-kicker text-[var(--ws-ink-faint)]">
                {t("landing.proofInputLabel")}
              </p>
              <p className="mt-2 text-sm leading-6 text-[var(--ws-ink)]">
                “{t("landing.proofInput")}”
              </p>
            </div>
            <div className="border-t border-[var(--ws-line)] pt-4">
              <p className="ws-kicker text-[var(--ws-ink-faint)]">
                {t("landing.proofOutputLabel")}
              </p>
              <div className="mt-3 grid grid-cols-2 gap-px border border-[var(--ws-line)] bg-[var(--ws-line)]">
                {["proofFile1", "proofFile2", "proofFile3", "proofFile4"].map(
                  (key) => (
                    <span
                      key={key}
                      className="ws-mono bg-[var(--ws-paper)] px-3 py-2 text-xs text-[var(--ws-ink-soft)]"
                    >
                      {t(`landing.${key}`)}
                    </span>
                  ),
                )}
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* 价值阶梯：免费试用/按炉使用为主路径，成套包是独立商品 */}
      <section className="mx-auto max-w-[1080px] px-6 py-14">
        <p className="ws-kicker text-[var(--ws-accent)]">
          {t("landing.pricingKicker")}
        </p>
        <h2 className="mt-3 text-2xl">{t("landing.pricingTitle")}</h2>
        <div className="mt-8 grid grid-cols-1 gap-6 md:grid-cols-2">
        <div className="flex flex-col gap-2 rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-4 transition-colors hover:border-[var(--ws-navy)]">
          <p className="ws-kicker text-[var(--ws-accent)]">{t("landing.tier1Badge")}</p>
          <h3 className="text-lg">{t("landing.tier1Title")}</h3>
          <p className="ws-mono text-2xl">{t("landing.tier1Price")}</p>
          <p className="text-sm text-[var(--ws-ink-soft)]">
            {t("landing.tier1Sub")}
          </p>
          <Link href="/forge" className={`${buttonClasses("secondary")} mt-auto`}>
            {t("common.startForge")}
          </Link>
        </div>
        <div className="flex flex-col gap-2 rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-4 transition-colors hover:border-[var(--ws-navy)]">
          <p className="ws-kicker text-[var(--ws-accent)]">{t("landing.tier2Badge")}</p>
          <h3 className="text-lg">{t("landing.tier2Title")}</h3>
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
        <div className="flex flex-col gap-4 rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper)] p-5 transition-colors hover:border-[var(--ws-navy)] md:col-span-2 md:flex-row md:items-center">
          <div className="flex-1">
            <p className="ws-kicker text-[var(--ws-accent)]">{t("landing.tier3Badge")}</p>
            <h3 className="mt-2 text-lg">{t("landing.tier3Title")}</h3>
            <p className="mt-1 text-sm text-[var(--ws-ink-soft)]">
              {t("landing.tier3Sub")}
            </p>
          </div>
          <Link
            href={`/buy/${NAIL_PACK_PRODUCT_ID}`}
            className={buttonClasses("secondary")}
          >
            {t("landing.tier3Cta")}
          </Link>
        </div>
        </div>
      </section>

      {/* 使用场景：不虚构行业数据，只解释可验证的产品用途 */}
      <section className="border-y border-[var(--ws-line)] bg-[var(--ws-paper-2)]">
        <div className="mx-auto max-w-[1080px] px-6 py-14">
          <p className="ws-kicker text-[var(--ws-accent)]">
            {t("landing.useCasesKicker")}
          </p>
          <h2 className="mt-3 text-2xl">{t("landing.useCasesTitle")}</h2>
          <div className="mt-8 grid gap-8 md:grid-cols-3">
            {[1, 2, 3].map((n) => (
              <article key={n} className="border-s-2 border-[var(--ws-accent)] ps-4">
                <h3 className="text-base">{t(`landing.useCase${n}Title`)}</h3>
                <p className="mt-2 text-sm leading-6 text-[var(--ws-ink-soft)]">
                  {t(`landing.useCase${n}Body`)}
                </p>
              </article>
            ))}
          </div>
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

      {/* 信任条 + FAQ：回答首次购买前最常见的四个问题 */}
      <section className="mx-auto max-w-[1080px] px-6 py-14">
        <div className="grid gap-px border border-[var(--ws-line)] bg-[var(--ws-line)] sm:grid-cols-2 lg:grid-cols-4">
          {[1, 2, 3, 4].map((n) => (
            <p
              key={n}
              className="bg-[var(--ws-paper-2)] px-4 py-3 text-center text-sm text-[var(--ws-ink-soft)]"
            >
              {t(`landing.trust${n}`)}
            </p>
          ))}
        </div>
        <div className="mx-auto mt-14 max-w-2xl">
          <h2 className="text-center text-2xl">{t("landing.faqTitle")}</h2>
          <div className="mt-6 divide-y divide-[var(--ws-line)] border-y border-[var(--ws-line)]">
            {[1, 2, 3, 4].map((n) => (
              <details key={n} className="group py-4">
                <summary className="cursor-pointer list-none text-sm font-medium">
                  {t(`landing.faq${n}Q`)}
                </summary>
                <p className="mt-3 text-sm leading-6 text-[var(--ws-ink-soft)]">
                  {t(`landing.faq${n}A`)}
                </p>
              </details>
            ))}
          </div>
        </div>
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
      <footer className="mx-auto flex max-w-[1080px] flex-wrap items-center justify-center gap-4 px-6 py-10 text-xs text-[var(--ws-ink-faint)]">
        <LegalLinks />
        <span>·</span>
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
