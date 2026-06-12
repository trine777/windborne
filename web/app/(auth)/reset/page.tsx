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
import { Button } from "@/components/ui/Button";

const RESEND_COOLDOWN_S = 60;

/** H1：错误文案中的「联系站主」渲染为 mailto 真链接（文案保持不变，accent 色） */
function withContactLink(text: string): React.ReactNode {
  const parts = text.split("联系站主");
  if (parts.length === 1) return text;
  return parts.map((p, i) => (
    <Fragment key={i}>
      {i > 0 ? (
        <a
          href={SITE_CONTACT_MAILTO}
          className="text-[var(--ws-accent)] underline hover:text-[var(--ws-accent-d)]"
        >
          联系站主
        </a>
      ) : null}
      {p}
    </Fragment>
  ));
}

export default function ResetPage() {
  return (
    <div className="rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-6">
      <h1 className="mb-4 text-lg">找回密码</h1>
      <RequestStep />
      <hr className="my-5 border-[var(--ws-line)]" />
      <RedeemStep />
      <p className="mt-5 text-center text-xs text-[var(--ws-ink-soft)]">
        手机号注册的账号暂不支持自助找回，请{" "}
        <a
          href={SITE_CONTACT_MAILTO}
          className="text-[var(--ws-accent)] underline hover:text-[var(--ws-accent-d)]"
        >
          联系站主
        </a>
      </p>
    </div>
  );
}

// ---------------------------------------------------------------------------
// 第一步：请求重置码（§1.6 request 段：idle→requesting→sent；恒 200 防枚举）
// ---------------------------------------------------------------------------

function RequestStep() {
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
      setNetError(errorView(e).message); // L1：兜底文案走 errors.ts 单源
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
          {withContactLink(netError)}
        </p>
      ) : null}
      <label htmlFor="forgot_uid" className="text-xs text-[var(--ws-ink-soft)]">
        ① 注册邮箱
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
          {formState.errors.provider_uid.message}
        </p>
      ) : null}
      <Button
        type="submit"
        variant="primary"
        loading={requesting}
        disabled={cooldown > 0}
        className="max-md:min-h-11"
      >
        {cooldown > 0 ? `重新发送（${cooldown}s）` : sent ? "重新发送重置码" : "发送重置码"}
      </Button>
      {sent ? (
        <p className="text-xs" style={{ color: "var(--ws-info)" }}>
          ⬡ 如果该邮箱已注册，重置码已发送（30 分钟内有效），请查收邮件
        </p>
      ) : (
        <p className="text-xs text-[var(--ws-ink-soft)]">
          已有重置码？直接填写下方表单
        </p>
      )}
    </form>
  );
}

// ---------------------------------------------------------------------------
// 第二步：兑换（§1.6 redeem 段，原 M5 规格不变：idle→submitting→done|error）
// ---------------------------------------------------------------------------

function RedeemStep() {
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
      toast("success", "密码已重置，请用新密码登录");
      router.replace("/login");
    } catch (e) {
      if (e instanceof ApiError && e.code === "AuthFailed") {
        // token 无效/过期/已用（S11.2 邮箱链或站主签发，TTL 30min 单次有效）
        setTopError("重置码无效或已过期，请重新发送或联系站主");
      } else if (e instanceof ApiError && e.code === "ValidationError") {
        setTopError("请求内容不合法");
      } else {
        setTopError(errorView(e).message); // L1：兜底文案走 errors.ts 单源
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
          {withContactLink(topError)}
        </p>
      ) : null}
      <label htmlFor="one_time_token" className="text-xs text-[var(--ws-ink-soft)]">
        ② 重置码
      </label>
      <input
        id="one_time_token"
        className="ws-input ws-mono max-md:min-h-11"
        {...register("one_time_token")}
      />
      {formState.errors.one_time_token ? (
        <p className="text-xs" style={{ color: "var(--ws-error)" }}>
          {formState.errors.one_time_token.message}
        </p>
      ) : null}
      <label htmlFor="reset_new_password" className="text-xs text-[var(--ws-ink-soft)]">
        新密码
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
          {formState.errors.new_password.message}
        </p>
      ) : null}
      <Button
        type="submit"
        variant="primary"
        loading={submitting}
        className="mt-2 max-md:min-h-11"
      >
        重置密码
      </Button>
    </form>
  );
}
