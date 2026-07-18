/**
 * 忘记密码 · 邮箱两步找回页（公开页 · ✅裁决 M5 + R2-3 改版；UX §3.12 / INTERACTION §1.6）：
 * 第一步输入注册邮箱发重置码（恒 200 防枚举，同形提示 + 60s 冷却）；
 * 第二步重置码 + 新密码兑换。成功 → toast → /login（后端已吊销全 refresh family，不自动登录）。
 */
"use client";

import { useRouter } from "next/navigation";
import { Fragment, useEffect, useState } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { forgotPassword, resetPassword } from "@/lib/api/endpoints/auth";
import { ApiError } from "@/lib/api/client";
import {
  forgotSchema,
  resetSchema,
  type ForgotForm,
  type ResetForm,
} from "@/lib/auth/schemas";
import { errorView } from "@/lib/errors";
import { SITE_CONTACT_MAILTO } from "@/lib/site";
import { toast } from "@/lib/toast";
import { useT } from "@/lib/i18n/provider";
import { Button } from "@/components/ui/Button";

const RESEND_COOLDOWN_S = 60;

/** H1：错误文案中的「联系站主」渲染为 mailto 真链接（文案保持不变,accent 色） */
function withContactLink(text: string, contactLabel: string): React.ReactNode {
  const parts = text.split(contactLabel);
  if (parts.length === 1) return text;
  return parts.map((p, i) => (
    <Fragment key={i}>
      {i > 0 ? (
        <a
          href={SITE_CONTACT_MAILTO}
          className="text-[var(--ws-accent)] underline hover:text-[var(--ws-accent-d)]"
        >
          {contactLabel}
        </a>
      ) : null}
      {p}
    </Fragment>
  ));
}

export default function ResetPage() {
  const t = useT();
  return (
    <div className="rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-6">
      <h1 className="mb-4 text-lg">{t("auth.resetTitle")}</h1>
      <RequestStep />
      <hr className="my-5 border-[var(--ws-line)]" />
      <RedeemStep />
      <p className="mt-5 text-center text-xs text-[var(--ws-ink-soft)]">
        {t("auth.resetContactPrompt")}{" "}
        <a
          href={SITE_CONTACT_MAILTO}
          className="text-[var(--ws-accent)] underline hover:text-[var(--ws-accent-d)]"
        >
          {t("auth.contactOwner")}
        </a>
      </p>
    </div>
  );
}

// ---------------------------------------------------------------------------
// 第一步：请求重置码（§1.6 request 段：idle→requesting→sent；恒 200 防枚举）
// ---------------------------------------------------------------------------

function RequestStep() {
  const t = useT();
  const [requesting, setRequesting] = useState(false);
  const [sent, setSent] = useState(false);
  const [cooldown, setCooldown] = useState(0);
  const [netError, setNetError] = useState<string | null>(null);
  const { register, handleSubmit, formState } = useForm<ForgotForm>({
    resolver: zodResolver(forgotSchema),
  });

  useEffect(() => {
    if (cooldown <= 0) return;
    const t = setTimeout(() => setCooldown((s) => s - 1), 1000);
    return () => clearTimeout(t);
  }, [cooldown]);

  const onSubmit = handleSubmit(async (values) => {
    setNetError(null);
    setRequesting(true);
    try {
      await forgotPassword({ provider_uid: values.provider_uid });
      // 防枚举纪律：成功提示永远同形，不区分账号存在性（S11.2）
      setSent(true);
      setCooldown(RESEND_COOLDOWN_S);
      // 自动聚焦第二步重置码输入（§1.6）
      document.getElementById("one_time_token")?.focus();
    } catch (e) {
      setNetError(errorView(e, t).message); // L1：兜底文案走 errors.ts 单源
    } finally {
      setRequesting(false);
    }
  });

  return (
    <form onSubmit={onSubmit} className="flex flex-col gap-3">
      {netError ? (
        <p
          className="rounded-[var(--ws-radius-sm)] border px-3 py-2 text-xs"
          style={{ borderColor: "var(--ws-error)", color: "var(--ws-error)" }}
        >
          {withContactLink(netError, t("auth.contactOwner"))}
        </p>
      ) : null}
      <label htmlFor="forgot_uid" className="text-xs text-[var(--ws-ink-soft)]">
        {t("auth.requestEmailLabel")}
      </label>
      <input
        id="forgot_uid"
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
      <Button
        type="submit"
        variant="primary"
        loading={requesting}
        disabled={cooldown > 0}
        className="max-md:min-h-11"
      >
        {cooldown > 0
          ? t("auth.resendCodeCountdown", { cooldown })
          : sent
            ? t("auth.resendResetCode")
            : t("auth.sendResetCode")}
      </Button>
      {sent ? (
        <p className="text-xs" style={{ color: "var(--ws-info)" }}>
          {t("auth.resetCodeSentHint")}
        </p>
      ) : (
        <p className="text-xs text-[var(--ws-ink-soft)]">
          {t("auth.haveResetCodeHint")}
        </p>
      )}
    </form>
  );
}

// ---------------------------------------------------------------------------
// 第二步：兑换（§1.6 redeem 段，原 M5 规格不变：idle→submitting→done|error）
// ---------------------------------------------------------------------------

function RedeemStep() {
  const t = useT();
  const router = useRouter();
  const [topError, setTopError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const { register, handleSubmit, formState } = useForm<ResetForm>({
    resolver: zodResolver(resetSchema),
  });

  const onSubmit = handleSubmit(async (values) => {
    setTopError(null);
    setSubmitting(true);
    try {
      await resetPassword(values);
      toast("success", t("auth.resetSuccess"));
      router.replace("/login");
    } catch (e) {
      if (e instanceof ApiError && e.code === "AuthFailed") {
        // token 无效/过期/已用（S11.2 邮箱链或站主签发，TTL 30min 单次有效）
        setTopError(t("auth.resetCodeInvalid"));
      } else if (e instanceof ApiError && e.code === "ValidationError") {
        setTopError(t("auth.requestInvalid"));
      } else {
        setTopError(errorView(e, t).message); // L1：兜底文案走 errors.ts 单源
      }
      setSubmitting(false);
    }
  });

  return (
    <form onSubmit={onSubmit} className="flex flex-col gap-3">
      {topError ? (
        <p
          className="rounded-[var(--ws-radius-sm)] border px-3 py-2 text-xs"
          style={{ borderColor: "var(--ws-error)", color: "var(--ws-error)" }}
        >
          {withContactLink(topError, t("auth.contactOwner"))}
        </p>
      ) : null}
      <label htmlFor="one_time_token" className="text-xs text-[var(--ws-ink-soft)]">
        {t("auth.resetCodeLabel")}
      </label>
      <input
        id="one_time_token"
        className="ws-input ws-mono max-md:min-h-11"
        {...register("one_time_token")}
      />
      {formState.errors.one_time_token ? (
        <p className="text-xs" style={{ color: "var(--ws-error)" }}>
          {t(formState.errors.one_time_token.message ?? "")}
        </p>
      ) : null}
      <label htmlFor="reset_new_password" className="text-xs text-[var(--ws-ink-soft)]">
        {t("auth.newPasswordLabel")}
      </label>
      <input
        id="reset_new_password"
        className="ws-input max-md:min-h-11"
        type="password"
        autoComplete="new-password"
        {...register("new_password")}
      />
      {formState.errors.new_password ? (
        <p className="text-xs" style={{ color: "var(--ws-error)" }}>
          {t(formState.errors.new_password.message ?? "")}
        </p>
      ) : null}
      <Button
        type="submit"
        variant="primary"
        loading={submitting}
        className="mt-2 max-md:min-h-11"
      >
        {t("auth.resetButton")}
      </Button>
    </form>
  );
}
