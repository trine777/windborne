"use client";

import Link from "next/link";
import { buttonClasses } from "@/components/ui/Button";
import { useAuthStore } from "@/lib/auth/store";
import { useT } from "@/lib/i18n/provider";

/** Landing-header actions that reflect the session restored by SessionBootstrap. */
export function AuthHeaderActions() {
  const status = useAuthStore((state) => state.status);
  const t = useT();

  if (status === "unknown") {
    return (
      <span
        className="h-10 w-36 animate-pulse rounded-[var(--ws-radius-sm)] bg-[var(--ws-line-soft)]"
        aria-label={t("auth.restoringSession")}
      />
    );
  }

  if (status === "authed") {
    return (
      <Link href="/forge" className={buttonClasses("primary")}>
        {t("auth.continueToWorkspace")}
      </Link>
    );
  }

  return (
    <>
      <Link href="/login" className={buttonClasses("ghost")}>
        {t("common.login")}
      </Link>
      <span className="hidden sm:block">
        <Link href="/register" className={buttonClasses("secondary")}>
          {t("landing.headerCta")}
        </Link>
      </span>
    </>
  );
}
