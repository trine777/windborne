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

export default function SettingsPage() {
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
      toast("success", "密码已修改，请重新登录");
      dropSession();
      router.replace("/login");
    } catch (e) {
      if (e instanceof ApiError && e.code === "AuthFailed") {
        setError("old_password", { message: "当前密码不正确" });
      } else if (e instanceof ApiError && e.code === "ValidationError") {
        setError("new_password", { message: "请求内容不合法" });
      } else {
        toast("error", errorView(e).message); // L1：兜底文案走 errors.ts 单源
      }
      setSubmitting(false);
    }
  });

  return (
    <div className="ws-fade-up flex max-w-[480px] flex-col gap-6">
      <h1 className="text-2xl">设置</h1>

      <Card>
        <h2 className="mb-4 text-base">修改密码</h2>
        <form onSubmit={onSubmit} className="flex flex-col gap-3">
          <label htmlFor="old_password" className="text-xs text-[var(--ws-ink-soft)]">
            旧密码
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
              {formState.errors.old_password.message}
            </p>
          ) : null}
          <label htmlFor="new_password" className="text-xs text-[var(--ws-ink-soft)]">
            新密码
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
              {formState.errors.new_password.message}
            </p>
          ) : null}
          <label htmlFor="confirm_password" className="text-xs text-[var(--ws-ink-soft)]">
            确认新密码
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
              {formState.errors.confirm.message}
            </p>
          ) : null}
          <div className="mt-2 flex items-center gap-3">
            <Button type="submit" variant="secondary" loading={submitting}>
              保存新密码
            </Button>
          </div>
          {/* 后果敏感区：先说后做（UX §3.11） */}
          <p className="text-xs text-[var(--ws-ink-faint)]">
            保存后所有设备将退出登录，需要用新密码重新登录
          </p>
        </form>
      </Card>

      <Card>
        <h2 className="mb-4 text-base">退出登录</h2>
        <button
          onClick={() => logout()}
          className="text-sm hover:underline"
          style={{ color: "var(--ws-error)" }}
        >
          登出
        </button>
      </Card>
    </div>
  );
}
