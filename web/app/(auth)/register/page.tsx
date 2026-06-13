/**
 * 注册页（UX §3.2 / INTERACTION §1.1）：同登录布局换文案；
 * info 条 = 「注册即送首免」唯一卖点位。成功 201 → 双 token 落地 → next 跳转。
 */
"use client";

import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { Suspense, useState } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { register as apiRegister } from "@/lib/api/endpoints/auth";
import { ApiError } from "@/lib/api/client";
import { useAuthStore } from "@/lib/auth/store";
import { registerSchema, type RegisterForm } from "@/lib/auth/schemas";
import { errorView } from "@/lib/errors";
import { Button } from "@/components/ui/Button";

export default function RegisterPage() {
  return (
    <Suspense fallback={null}>
      <RegisterInner />
    </Suspense>
  );
}

function RegisterInner() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const next = searchParams.get("next") ?? "/forge";
  const setSession = useAuthStore((s) => s.setSession);

  const [conflict, setConflict] = useState<string | null>(null); // IdentityConflict 顶部 alert
  const [formError, setFormError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);

  const { register, handleSubmit, formState, getValues } = useForm<RegisterForm>({
    resolver: zodResolver(registerSchema),
  });

  const onSubmit = handleSubmit(async (values) => {
    setConflict(null);
    setFormError(null);
    setSubmitting(true);
    try {
      const tokens = await apiRegister({
        provider: "account",
        provider_uid: values.provider_uid,
        credential: { password: values.credential },
      });
      setSession(tokens.jwt, tokens.refresh); // ①store ②localStorage ③status
      router.replace(next);
    } catch (e) {
      if (e instanceof ApiError && e.code === "IdentityConflict") {
        setConflict(values.provider_uid);
      } else if (e instanceof ApiError && e.code === "ValidationError") {
        // 注册场景的 400 几乎只有标识/密码不合规两类，给人话而非通用文案
        setFormError("邮箱格式不正确，或密码不符合要求（至少 10 个字符）");
      } else {
        setFormError(errorView(e).message); // L1：兜底文案走 errors.ts 单源
      }
      setSubmitting(false);
    }
  });

  const loginHref = `/login?next=${encodeURIComponent(next)}`;

  return (
    <div className="flex flex-col gap-4">
      <div className="rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-6">
        <h1 className="mb-4 text-lg">注册</h1>
        {conflict ? (
          <p
            className="mb-3 rounded-[var(--ws-radius-sm)] border px-3 py-2 text-xs"
            style={{ borderColor: "var(--ws-error)", color: "var(--ws-error)" }}
          >
            {/* L3：IdentityConflict 用 UX §5.2 #7 正稿 */}
            该身份已绑定其他账号{" "}
            <Link href={loginHref} className="underline">
              去登录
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
            邮箱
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
              {formState.errors.provider_uid.message}
            </p>
          ) : null}
          <label htmlFor="reg_credential" className="text-xs text-[var(--ws-ink-soft)]">
            密码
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
              {formState.errors.credential.message}
            </p>
          ) : null}
          <label htmlFor="reg_confirm" className="text-xs text-[var(--ws-ink-soft)]">
            确认密码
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
              {formState.errors.confirm.message}
            </p>
          ) : null}
          <Button
            type="submit"
            variant="primary"
            loading={submitting}
            className="mt-2 max-md:min-h-11"
          >
            注 册
          </Button>
        </form>
        <p className="mt-4 text-center text-xs text-[var(--ws-ink-soft)]">
          已有账号？{" "}
          <Link
            href={loginHref}
            className="text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]"
          >
            登录 →
          </Link>
        </p>
      </div>
      {/* 唯一卖点位，一行结束（UX §3.2） */}
      <p className="text-center text-xs" style={{ color: "var(--ws-info)" }}>
        ⬡ 注册即得 1 次免费锻造——先看看炉火
      </p>
    </div>
  );
}
