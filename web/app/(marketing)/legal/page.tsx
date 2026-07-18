import Link from "next/link";
import { BrandLogo } from "@/components/BrandLogo";
import { SITE_CONTACT_EMAIL, SITE_CONTACT_MAILTO } from "@/lib/site";
import { getServerT } from "@/lib/i18n/server";

const GROUPS = [
  { id: "terms", title: "legal.termsTitle", prefix: "terms" },
  { id: "privacy", title: "legal.privacyTitle", prefix: "privacy" },
  { id: "refund", title: "legal.refundTitle", prefix: "refund" },
] as const;

export default async function LegalPage() {
  const { t } = await getServerT();
  return (
    <main className="mx-auto min-h-screen max-w-[800px] px-6 py-10">
      <Link href="/" className="inline-flex"><BrandLogo /></Link>
      <header className="mt-12 border-b border-[var(--ws-line)] pb-8">
        <h1 className="text-3xl">{t("legal.title")}</h1>
        <p className="mt-4 text-sm leading-7 text-[var(--ws-ink-soft)]">{t("legal.lead")}</p>
        <p className="mt-2 text-xs text-[var(--ws-ink-faint)]">{t("legal.updated")}</p>
      </header>

      {GROUPS.map((group) => (
        <section id={group.id} key={group.id} className="scroll-mt-6 border-b border-[var(--ws-line)] py-10">
          <h2 className="text-2xl">{t(group.title)}</h2>
          <div className="mt-6 grid gap-6 sm:grid-cols-2">
            {[1, 2, 3, 4].map((n) => (
              <article key={n}>
                <h3 className="text-base">{t(`legal.${group.prefix}${n}Title`)}</h3>
                <p className="mt-2 text-sm leading-7 text-[var(--ws-ink-soft)]">
                  {t(`legal.${group.prefix}${n}Body`)}
                </p>
              </article>
            ))}
          </div>
        </section>
      ))}

      <section className="py-10">
        <h2 className="text-xl">{t("legal.contactTitle")}</h2>
        <p className="mt-3 text-sm text-[var(--ws-ink-soft)]">
          {t("legal.contactBody").replace("{email}", "")}
          <a href={SITE_CONTACT_MAILTO} className="text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]">
            {SITE_CONTACT_EMAIL}
          </a>
        </p>
      </section>
    </main>
  );
}
