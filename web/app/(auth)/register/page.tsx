/**
 * 注册页（UX §3.2 / INTERACTION §1.1）：同登录布局换文案；
 * 邮箱验证码闭环：先发验证码，注册时必须带 email_verification_code。
 */
"use client";

import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { Suspense, useEffect, useState } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { register as apiRegister, startEmailVerification } from "@/lib/api/endpoints/auth";
import { ApiError } from "@/lib/api/client";
import { useAuthStore } from "@/lib/auth/store";
import { safeNext } from "@/lib/auth/safe-next";
import { registerSchema, type RegisterForm } from "@/lib/auth/schemas";
import { errorView } from "@/lib/errors";
import { useT } from "@/lib/i18n/provider";
import { Button } from "@/components/ui/Button";

const FALLBACK_RESEND_COOLDOWN_S = 60;

export default function RegisterPage() {
  return (
    <Suspense fallback={null}>
      <RegisterInner />
    </Suspense>
  );
}

function RegisterInner() {
  const t = useT();
  const router = useRouter();
  const searchParams = useSearchParams();
  const next = safeNext(searchParams.get("next"));
  const setSession = useAuthStore((s) => s.setSession);

  const [conflict, setConflict] = useState<string | null>(null); // IdentityConflict 顶部 alert
  const [formError, setFormError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [sendingCode, setSendingCode] = useState(false);
  const [sentHint, setSentHint] = useState<string | null>(null);
  const [cooldown, setCooldown] = useState(0);

  const { register, handleSubmit, formState, getValues } = useForm<RegisterForm>({
    resolver: zodResolver(registerSchema),
    defaultValues: { accept_terms: false },
  });

  useEffect(() => {
    if (cooldown <= 0) return;
    const t = setTimeout(() => setCooldown((s) => s - 1), 1000);
    return () => clearTimeout(t);
  }, [cooldown]);

  const sendCode = async () => {
    const email = getValues("provider_uid")?.trim();
    if (!email || formState.errors.provider_uid) {
      setFormError(t("auth.enterValidEmailFirst"));
      return;
    }
    setConflict(null);
    setFormError(null);
    setSendingCode(true);
    try {
      const res = await startEmailVerification({ email });
      setSentHint(
        t("auth.codeSentHint", {
          email: res.masked_email,
          minutes: Math.round(res.expires_in / 60),
        }),
      );
      setCooldown(res.resend_after || FALLBACK_RESEND_COOLDOWN_S);
      document.getElementById("reg_email_code")?.focus();
    } catch (e) {
      if (e instanceof ApiError && e.code === "EmailUnavailable") {
        setFormError(t("auth.emailUnavailableSend"));
      } else if (e instanceof ApiError && e.code === "RateLimited") {
        setFormError(t("auth.rateLimited"));
        setCooldown(e.retryAfterSec ?? FALLBACK_RESEND_COOLDOWN_S);
      } else if (e instanceof ApiError && e.code === "ValidationError") {
        setFormError(t("auth.emailFormatInvalid"));
      } else {
        setFormError(errorView(e, t).message);
      }
    } finally {
      setSendingCode(false);
    }
  };

  const onSubmit = handleSubmit(async (values) => {
    setConflict(null);
    setFormError(null);
    setSubmitting(true);
    try {
      const tokens = await apiRegister({
        provider: "account",
        provider_uid: values.provider_uid,
        credential: { password: values.credential },
        email_verification_code: values.email_verification_code,
      });
      setSession(tokens.jwt, tokens.refresh); // ①store ②localStorage ③status
      router.replace(next);
    } catch (e) {
      if (e instanceof ApiError && e.code === "IdentityConflict") {
        setConflict(values.provider_uid);
      } else if (e instanceof ApiError && e.code === "ValidationError") {
        // 注册场景的 400 几乎只有标识/密码不合规两类，给人话而非通用文案
        setFormError(t("auth.registerValidation"));
      } else if (e instanceof ApiError && e.code === "EmailVerificationRequired") {
        setFormError(t("auth.emailVerificationRequired"));
      } else if (e instanceof ApiError && e.code === "EmailVerificationInvalid") {
        setFormError(t("auth.emailCodeInvalid"));
      } else if (e instanceof ApiError && e.code === "EmailVerificationExpired") {
        setFormError(t("auth.emailCodeExpired"));
      } else if (e instanceof ApiError && e.code === "EmailUnavailable") {
        setFormError(t("auth.emailUnavailableRegister"));
      } else {
        setFormError(errorView(e, t).message); // L1：兜底文案走 errors.ts 单源
      }
      setSubmitting(false);
    }
  });

  const loginHref = `/login?next=${encodeURIComponent(next)}`;

  return (
    <div className="flex flex-col gap-4">
      <div className="rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-6">
        <h1 className="mb-4 text-lg">{t("auth.registerTitle")}</h1>
        {conflict ? (
          <p
            className="mb-3 rounded-[var(--ws-radius-sm)] border px-3 py-2 text-xs"
            style={{ borderColor: "var(--ws-error)", color: "var(--ws-error)" }}
          >
            {/* L3：IdentityConflict 用 UX §5.2 #7 正稿 */}
            {t("auth.identityConflict")}{" "}
            <Link href={loginHref} className="underline">
              {t("auth.goLogin")}
            </Link>
          </p>
        ) : null}
        {formError ? (
          <p
            className="mb-3 rounded-[var(--ws-radius-sm)] border px-3 py-2 text-xs"
            style={{ borderColor: "var(--ws-error)", color: "var(--ws-error)" }}
          >
            {formError}
          </p>
        ) : null}
        {/* noValidate：格式提示单源走 zod（「邮箱格式不正确」），不出浏览器原生气泡 */}
        <form onSubmit={onSubmit} noValidate className="flex flex-col gap-3">
          {/* ✅R3：标识即找回通道，仅邮箱（S11.1，裁决 2026-06-13） */}
          <label htmlFor="reg_uid" className="text-xs text-[var(--ws-ink-soft)]">
            {t("auth.emailLabel")}
          </label>
          <input
            id="reg_uid"
            className="ws-input max-md:min-h-11"
            type="email"
            autoComplete="email"
            {...register("provider_uid")}
          />
          {formState.errors.provider_uid ? (
            <p className="text-xs" style={{ color: "var(--ws-error)" }}>
              {t(formState.errors.provider_uid.message ?? "")}
            </p>
          ) : null}
          <label htmlFor="reg_credential" className="text-xs text-[var(--ws-ink-soft)]">
            {t("auth.passwordLabel")}
          </label>
          <input
            id="reg_credential"
            className="ws-input max-md:min-h-11"
            type="password"
            autoComplete="new-password"
            {...register("credential")}
          />
          {formState.errors.credential ? (
            <p className="text-xs" style={{ color: "var(--ws-error)" }}>
              {t(formState.errors.credential.message ?? "")}
            </p>
          ) : null}
          <label htmlFor="reg_confirm" className="text-xs text-[var(--ws-ink-soft)]">
            {t("auth.confirmPasswordLabel")}
          </label>
          <input
            id="reg_confirm"
            className="ws-input max-md:min-h-11"
            type="password"
            autoComplete="new-password"
            {...register("confirm")}
          />
          {formState.errors.confirm ? (
            <p className="text-xs" style={{ color: "var(--ws-error)" }}>
              {t(formState.errors.confirm.message ?? "")}
            </p>
          ) : null}
          <div className="mt-1 grid gap-2 sm:grid-cols-[1fr_auto]">
            <div className="flex flex-col gap-2">
              <label htmlFor="reg_email_code" className="text-xs text-[var(--ws-ink-soft)]">
                {t("auth.emailCodeLabel")}
              </label>
              <input
                id="reg_email_code"
                className="ws-input ws-mono max-md:min-h-11"
                inputMode="numeric"
                autoComplete="one-time-code"
                placeholder={t("auth.emailCodePlaceholder")}
                {...register("email_verification_code")}
              />
            </div>
            <Button
              type="button"
              variant="secondary"
              loading={sendingCode}
              disabled={cooldown > 0}
              className="self-end max-md:min-h-11"
              onClick={sendCode}
            >
              {cooldown > 0
                ? t("auth.resendCodeCountdown", { cooldown })
                : sentHint
                  ? t("auth.resendCode")
                  : t("auth.sendCode")}
            </Button>
          </div>
          {formState.errors.email_verification_code ? (
            <p className="text-xs" style={{ color: "var(--ws-error)" }}>
              {t(formState.errors.email_verification_code.message ?? "")}
            </p>
          ) : null}
          {sentHint ? (
            <p className="text-xs" style={{ color: "var(--ws-info)" }}>
              ⬡ {sentHint}
            </p>
          ) : (
            <p className="text-xs text-[var(--ws-ink-soft)]">
              {t("auth.emailVerifyHint")}
            </p>
          )}
          <label className="flex min-h-11 items-start gap-2 text-xs leading-5 text-[var(--ws-ink-soft)]">
            <input
              type="checkbox"
              className="mt-1 h-4 w-4 shrink-0"
              {...register("accept_terms")}
            />
            <span>
              {t("auth.acceptTermsPre")}{" "}
              <Link href="/legal#terms" target="_blank" className="text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]">
                {t("legal.termsLink")}
              </Link>
              {t("auth.acceptTermsJoin")}
              <Link href="/legal#privacy" target="_blank" className="text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]">
                {t("legal.privacyLink")}
              </Link>
            </span>
          </label>
          {formState.errors.accept_terms ? (
            <p className="text-xs" style={{ color: "var(--ws-error)" }}>
              {t(formState.errors.accept_terms.message ?? "")}
            </p>
          ) : null}
          <Button
            type="submit"
            variant="primary"
            loading={submitting}
            className="mt-2 max-md:min-h-11"
          >
            {t("auth.registerButton")}
          </Button>
        </form>
        <p className="mt-4 text-center text-xs text-[var(--ws-ink-soft)]">
          {t("auth.hasAccountPrompt")}{" "}
          <Link
            href={loginHref}
            className="text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]"
          >
            {t("auth.loginLink")}
          </Link>
        </p>
      </div>
      {/* 唯一卖点位，一行结束（UX §3.2） */}
      <p className="text-center text-xs" style={{ color: "var(--ws-info)" }}>
        {t("auth.registerBonus")}
      </p>
    </div>
  );
}
