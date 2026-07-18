/**
 * 设置（UX §3.11 / INTERACTION §1.5）：改密（成功后强制重登——后果先说后做）+ 登出。
 * 无邮箱/头像/注销等设置项（v0.2 账号生命周期仅改密，找回走站主人工）。
 */
"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { changePassword } from "@/lib/api/endpoints/auth";
import { ApiError } from "@/lib/api/client";
import { dropSession, logout } from "@/lib/auth/refresh";
import { changePasswordSchema, type ChangePasswordForm } from "@/lib/auth/schemas";
import { errorView } from "@/lib/errors";
import { toast } from "@/lib/toast";
import { Button } from "@/components/ui/Button";
import { Card } from "@/components/ui/Card";
import { OnchainWalletCard } from "@/components/wallet/OnchainWalletCard";
import { useT } from "@/lib/i18n/provider";

export default function SettingsPage() {
  const t = useT();
  const router = useRouter();
  const [submitting, setSubmitting] = useState(false);
  const { register, handleSubmit, formState, setError } =
    useForm<ChangePasswordForm>({ resolver: zodResolver(changePasswordSchema) });

  const onSubmit = handleSubmit(async (values) => {
    setSubmitting(true);
    try {
      await changePassword({
        old_password: values.old_password,
        new_password: values.new_password,
      });
      // 成功后强制重登（§1.5）：toast → 清 store/storage/queryClient → /login（不带 next）
      toast("success", t("me.settingsPasswordChanged"));
      dropSession();
      router.replace("/login");
    } catch (e) {
      if (e instanceof ApiError && e.code === "AuthFailed") {
        setError("old_password", { message: t("me.settingsOldPasswordWrong") });
      } else if (e instanceof ApiError && e.code === "ValidationError") {
        setError("new_password", { message: t("me.settingsRequestInvalid") });
      } else {
        toast("error", errorView(e, t).message); // L1：兜底文案走 errors.ts 单源
      }
      setSubmitting(false);
    }
  });

  return (
    <div className="ws-fade-up flex max-w-[480px] flex-col gap-6">
      <h1 className="text-2xl">{t("me.settingsTitle")}</h1>

      <Card>
        <h2 className="mb-4 text-base">{t("me.settingsChangePassword")}</h2>
        <form onSubmit={onSubmit} className="flex flex-col gap-3">
          <label htmlFor="old_password" className="text-xs text-[var(--ws-ink-soft)]">
            {t("me.settingsOldPassword")}
          </label>
          <input
            id="old_password"
            className="ws-input"
            type="password"
            autoComplete="current-password"
            {...register("old_password")}
          />
          {formState.errors.old_password ? (
            <p className="text-xs" style={{ color: "var(--ws-error)" }}>
              {t(formState.errors.old_password.message ?? "")}
            </p>
          ) : null}
          <label htmlFor="new_password" className="text-xs text-[var(--ws-ink-soft)]">
            {t("me.settingsNewPassword")}
          </label>
          <input
            id="new_password"
            className="ws-input"
            type="password"
            autoComplete="new-password"
            {...register("new_password")}
          />
          {formState.errors.new_password ? (
            <p className="text-xs" style={{ color: "var(--ws-error)" }}>
              {t(formState.errors.new_password.message ?? "")}
            </p>
          ) : null}
          <label htmlFor="confirm_password" className="text-xs text-[var(--ws-ink-soft)]">
            {t("me.settingsConfirmPassword")}
          </label>
          <input
            id="confirm_password"
            className="ws-input"
            type="password"
            autoComplete="new-password"
            {...register("confirm")}
          />
          {formState.errors.confirm ? (
            <p className="text-xs" style={{ color: "var(--ws-error)" }}>
              {t(formState.errors.confirm.message ?? "")}
            </p>
          ) : null}
          <div className="mt-2 flex items-center gap-3">
            <Button type="submit" variant="secondary" loading={submitting}>
              {t("me.settingsSavePassword")}
            </Button>
          </div>
          {/* 后果敏感区：先说后做（UX §3.11） */}
          <p className="text-xs text-[var(--ws-ink-faint)]">
            {t("me.settingsPasswordNote")}
          </p>
        </form>
      </Card>

      {/* 钱包只作为登录方式，不属于充值/收款；统一放在账号安全设置。 */}
      <OnchainWalletCard />

      <Card>
        <h2 className="mb-4 text-base">{t("me.settingsLogoutTitle")}</h2>
        <button
          onClick={() => logout()}
          className="text-sm hover:underline"
          style={{ color: "var(--ws-error)" }}
        >
          {t("me.settingsLogout")}
        </button>
      </Card>
    </div>
  );
}
