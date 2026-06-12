/**
 * 登录页（UX §3.2 / INTERACTION §1.2-§1.3）：双 tab——密码 / 钱包签名（TronLink）。
 * 无微信登录入口（范围闸 S8）。成功 → 双 token 落地 → next 跳转（默认 /forge）。
 */
"use client";

import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { Fragment, Suspense, useEffect, useRef, useState } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import * as Tabs from "@radix-ui/react-tabs";
import { loginPassword, walletChallenge, walletVerify } from "@/lib/api/endpoints/auth";
import { ApiError } from "@/lib/api/client";
import { useAuthStore } from "@/lib/auth/store";
import { loginSchema, type LoginForm } from "@/lib/auth/schemas";
import { errorView } from "@/lib/errors";
import { SITE_CONTACT_MAILTO } from "@/lib/site";
import { toast } from "@/lib/toast";
import { Button } from "@/components/ui/Button";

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

// ---- TronLink 最小类型（窗口注入，INTERACTION §1.3） ----
interface TronWebLike {
  defaultAddress?: { base58?: string };
  trx: { signMessageV2: (msg: string) => Promise<string> };
}
interface TronLinkLike {
  request: (args: { method: string }) => Promise<unknown>;
}
declare global {
  interface Window {
    tronWeb?: TronWebLike;
    tronLink?: TronLinkLike;
  }
}

const TAB_CLS =
  "flex-1 border-b-2 border-transparent px-3 py-2 text-sm text-[var(--ws-ink-soft)] data-[state=active]:border-[var(--ws-accent)] data-[state=active]:text-[var(--ws-ink)]";

export default function LoginPage() {
  return (
    <Suspense fallback={null}>
      <LoginInner />
    </Suspense>
  );
}

function LoginInner() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const next = searchParams.get("next") ?? "/forge";
  const setSession = useAuthStore((s) => s.setSession);

  const onAuthed = (jwt: string, refresh: string) => {
    setSession(jwt, refresh); // 双写：store(内存) + localStorage["wb_refresh"]
    router.replace(next);
  };

  return (
    <div className="rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-6">
      <Tabs.Root defaultValue="password">
        <Tabs.List className="mb-4 flex border-b border-[var(--ws-line)]">
          <Tabs.Trigger value="password" className={TAB_CLS}>
            密码
          </Tabs.Trigger>
          <Tabs.Trigger value="wallet" className={TAB_CLS}>
            钱包签名
          </Tabs.Trigger>
        </Tabs.List>
        <Tabs.Content value="password">
          <PasswordLogin onAuthed={onAuthed} />
        </Tabs.Content>
        <Tabs.Content value="wallet">
          <WalletLogin onAuthed={onAuthed} />
        </Tabs.Content>
      </Tabs.Root>
      <p className="mt-4 text-center text-xs text-[var(--ws-ink-soft)]">
        还没有账号？{" "}
        <Link
          href={`/register${next !== "/forge" ? `?next=${encodeURIComponent(next)}` : ""}`}
          className="text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]"
        >
          注册 →
        </Link>
      </p>
    </div>
  );
}

// ---------------------------------------------------------------------------
// 密码 tab（§1.2：zod 只查非空——不泄露密码策略）
// ---------------------------------------------------------------------------

function PasswordLogin({
  onAuthed,
}: {
  onAuthed: (jwt: string, refresh: string) => void;
}) {
  const [formError, setFormError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const { register, handleSubmit, formState } = useForm<LoginForm>({
    resolver: zodResolver(loginSchema),
  });

  const onSubmit = handleSubmit(async (values) => {
    setFormError(null);
    setSubmitting(true);
    try {
      const tokens = await loginPassword(values);
      onAuthed(tokens.jwt, tokens.refresh);
    } catch (e) {
      if (e instanceof ApiError && e.code === "AuthFailed") {
        setFormError("账号或密码不正确"); // 423 锁定对外同文案（S6）
      } else if (e instanceof ApiError && e.code === "AccountSuspended") {
        setFormError("账号已停用，请联系站主");
      } else {
        setFormError(errorView(e).message); // L1：兜底文案走 errors.ts 单源
      }
      setSubmitting(false);
    }
  });

  return (
    <form onSubmit={onSubmit} className="flex flex-col gap-3">
      {formError ? (
        <p
          className="rounded-[var(--ws-radius-sm)] border px-3 py-2 text-xs"
          style={{ borderColor: "var(--ws-error)", color: "var(--ws-error)" }}
        >
          {withContactLink(formError)}
        </p>
      ) : null}
      {/* label 同注册（R2-2），但校验不收紧——存量账号可登录 */}
      <label htmlFor="login_uid" className="text-xs text-[var(--ws-ink-soft)]">
        邮箱 / 手机号
      </label>
      <input
        id="login_uid"
        className="ws-input max-md:min-h-11"
        autoComplete="username"
        {...register("provider_uid")}
      />
      {formState.errors.provider_uid ? (
        <p className="text-xs" style={{ color: "var(--ws-error)" }}>
          {formState.errors.provider_uid.message}
        </p>
      ) : null}
      <label htmlFor="login_password" className="text-xs text-[var(--ws-ink-soft)]">
        密码
      </label>
      <input
        id="login_password"
        className="ws-input max-md:min-h-11"
        type="password"
        autoComplete="current-password"
        {...register("password")}
      />
      {formState.errors.password ? (
        <p className="text-xs" style={{ color: "var(--ws-error)" }}>
          {formState.errors.password.message}
        </p>
      ) : null}
      <Button
        type="submit"
        variant="primary"
        loading={submitting}
        className="mt-2 max-md:min-h-11"
      >
        登 录
      </Button>
      <p className="text-center text-xs text-[var(--ws-ink-soft)]">
        忘记密码？{" "}
        <Link
          href="/reset"
          className="text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]"
        >
          用重置码找回 →
        </Link>
      </p>
    </form>
  );
}

// ---------------------------------------------------------------------------
// 钱包签名 tab（§1.3 完整时序：idle→connecting→challenging→signing→verifying→authed）
// ---------------------------------------------------------------------------

type WalletStep =
  | "idle"
  | "wallet_missing"
  | "connecting"
  | "challenging"
  | "signing"
  | "verifying";

function WalletLogin({
  onAuthed,
}: {
  onAuthed: (jwt: string, refresh: string) => void;
}) {
  const [step, setStep] = useState<WalletStep>("idle");
  const [error, setError] = useState<string | null>(null);
  // nonce 在 expires_at 前仍可重签：拒签后重入直接从步 3 起（§1.3）
  const nonceRef = useRef<{ nonce: string; address: string } | null>(null);
  const reChallengedRef = useRef(false); // NonceExpired 自动重挑战恰好一次

  useEffect(() => {
    // 步 0：挂载时探测 TronLink
    if (typeof window !== "undefined" && !(window.tronLink ?? window.tronWeb)) {
      setStep("wallet_missing");
    }
  }, []);

  async function signAndVerify(address: string, nonce: string): Promise<void> {
    setStep("signing");
    let signature: string;
    try {
      signature = await window.tronWeb!.trx.signMessageV2(nonce);
    } catch {
      toast("info", "已取消签名");
      setStep("idle"); // nonce 保留，重入从步 3 起
      return;
    }
    setStep("verifying");
    try {
      const tokens = await walletVerify({ address, chain: "tron", nonce, signature });
      nonceRef.current = null;
      onAuthed(tokens.jwt, tokens.refresh);
    } catch (e) {
      if (e instanceof ApiError && e.code === "NonceExpired") {
        // 过期 nonce 分支：自动重发 challenge 恰好一次
        if (!reChallengedRef.current) {
          reChallengedRef.current = true;
          setError("签名已过期，正在重新发起…");
          nonceRef.current = null;
          await challengeAndSign(address);
          return;
        }
        setError("签名已过期，重新发起");
      } else if (e instanceof ApiError && e.code === "NonceReplay") {
        setError("签名请求已失效，请重试");
        nonceRef.current = null; // 从步 2 重走
      } else if (e instanceof ApiError && e.code === "AuthFailed") {
        setError("签名验证失败");
      } else if (e instanceof ApiError && e.code === "AccountSuspended") {
        setError("账号已停用，请联系站主");
      } else {
        setError(errorView(e).message); // L1：兜底文案走 errors.ts 单源
      }
      setStep("idle");
    }
  }

  async function challengeAndSign(address: string): Promise<void> {
    setStep("challenging");
    try {
      const { nonce } = await walletChallenge({ address, chain: "tron" });
      nonceRef.current = { nonce, address };
      await signAndVerify(address, nonce);
    } catch (e) {
      if (e instanceof ApiError && e.code === "ValidationError") {
        setError("钱包地址格式异常");
      } else {
        setError(errorView(e).message); // L1：兜底文案走 errors.ts 单源
      }
      setStep("idle");
    }
  }

  async function start(): Promise<void> {
    setError(null);
    // 拒签后保留的 nonce：直接从步 3 重签
    if (nonceRef.current) {
      await signAndVerify(nonceRef.current.address, nonceRef.current.nonce);
      return;
    }
    setStep("connecting");
    try {
      await window.tronLink?.request({ method: "tron_requestAccounts" });
    } catch {
      toast("info", "已取消连接");
      setStep("idle");
      return;
    }
    const address = window.tronWeb?.defaultAddress?.base58;
    if (!address) {
      toast("info", "已取消连接");
      setStep("idle");
      return;
    }
    await challengeAndSign(address);
  }

  if (step === "wallet_missing") {
    return (
      <div className="flex flex-col gap-3">
        <p className="text-sm text-[var(--ws-ink-soft)]">
          未检测到 TronLink 钱包扩展。请先安装：
        </p>
        <a
          href="https://www.tronlink.org/"
          target="_blank"
          rel="noopener noreferrer"
          className="text-sm text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]"
        >
          TronLink 官网 ↗
        </a>
        <Button variant="primary" disabled className="max-md:min-h-11">
          TronLink 登录
        </Button>
      </div>
    );
  }

  const busy = step !== "idle";
  const label =
    step === "signing"
      ? "等待钱包签名…"
      : step === "verifying"
        ? "验证签名中…"
        : step === "challenging" || step === "connecting"
          ? "连接钱包中…"
          : "TronLink 登录";

  return (
    <div className="flex flex-col gap-3">
      {error ? (
        <p
          className="rounded-[var(--ws-radius-sm)] border px-3 py-2 text-xs"
          style={{ borderColor: "var(--ws-error)", color: "var(--ws-error)" }}
        >
          {withContactLink(error)}
        </p>
      ) : null}
      {step === "signing" ? (
        <p className="text-xs text-[var(--ws-ink-soft)]">
          请在 TronLink 中确认签名
        </p>
      ) : null}
      <Button
        variant="primary"
        loading={busy}
        className="max-md:min-h-11"
        onClick={() => void start()}
      >
        {label}
      </Button>
    </div>
  );
}
