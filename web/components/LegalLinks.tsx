"use client";

import Link from "next/link";
import { useT } from "@/lib/i18n/provider";

export function LegalLinks({ className = "" }: { className?: string }) {
  const t = useT();
  return (
    <span className={`inline-flex flex-wrap items-center justify-center gap-x-3 gap-y-1 ${className}`}>
      <Link href="/legal#terms" className="hover:text-[var(--ws-accent)]">{t("legal.termsLink")}</Link>
      <Link href="/legal#privacy" className="hover:text-[var(--ws-accent)]">{t("legal.privacyLink")}</Link>
      <Link href="/legal#refund" className="hover:text-[var(--ws-accent)]">{t("legal.refundLink")}</Link>
    </span>
  );
}
