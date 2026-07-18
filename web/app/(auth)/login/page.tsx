/**
 * 登录页（UX §3.2 / INTERACTION §1.2-§1.3）：双 tab——密码 / 钱包签名。
 * 钱包签名支持 EVM 注入钱包（MetaMask / 币安 Web3 钱包，EIP-1193 +
 * personal_sign）与 TronLink（验签适配 P1 待补）。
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
import {
  discoverWallets,
  isUserRejected,
  type DetectedWallet,
} from "@/lib/wallet/eip1193";
import { evmChallengeAndSign, type EvmFlowStep } from "@/lib/wallet/evmFlow";
import { useAuthStore } from "@/lib/auth/store";
import { safeNext } from "@/lib/auth/safe-next";
import { loginSchema, type LoginForm } from "@/lib/auth/schemas";
import { errorView } from "@/lib/errors";
import { SITE_CONTACT_MAILTO } from "@/lib/site";
import { toast } from "@/lib/toast";
import { useT } from "@/lib/i18n/provider";
import { Button } from "@/components/ui/Button";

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
  const t = useT();
  const router = useRouter();
  const searchParams = useSearchParams();
  const next = safeNext(searchParams.get("next"));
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
            {t("auth.tabPassword")}
          </Tabs.Trigger>
          <Tabs.Trigger value="wallet" className={TAB_CLS}>
            {t("auth.tabWallet")}
          </Tabs.Trigger>
        </Tabs.List>
        <Tabs.Content value="password">
          <PasswordLogin onAuthed={onAuthed} />
        </Tabs.Content>
        <Tabs.Content value="wallet">
          <div className="flex flex-col gap-5">
            <EvmWalletLogin onAuthed={onAuthed} />
            <div className="flex items-center gap-3 text-xs text-[var(--ws-ink-faint)]">
              <span className="h-px flex-1 bg-[var(--ws-line)]" />
              {t("auth.or")}
              <span className="h-px flex-1 bg-[var(--ws-line)]" />
            </div>
            <WalletLogin onAuthed={onAuthed} />
          </div>
        </Tabs.Content>
      </Tabs.Root>
      <p className="mt-4 text-center text-xs text-[var(--ws-ink-soft)]">
        {t("auth.noAccountPrompt")}{" "}
        <Link
          href={`/register${next !== "/forge" ? `?next=${encodeURIComponent(next)}` : ""}`}
          className="text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]"
        >
          {t("auth.registerLink")}
        </Link>
      </p>
    </div>
  );
}

// ---------------------------------------------------------------------------
// 密码 tab（§1.2：邮箱只做语法校验；账号存在性仍由统一 AuthFailed 防枚举）
// ---------------------------------------------------------------------------

function PasswordLogin({
  onAuthed,
}: {
  onAuthed: (jwt: string, refresh: string) => void;
}) {
  const t = useT();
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
        setFormError(t("auth.loginBadCredentials")); // 423 锁定对外同文案（S6）
      } else if (e instanceof ApiError && e.code === "AccountSuspended") {
        setFormError(t("auth.accountSuspended"));
      } else {
        setFormError(errorView(e, t).message); // L1：兜底文案走 errors.ts 单源
      }
      setSubmitting(false);
    }
  });

  return (
    // noValidate：统一由 zod 输出本地化邮箱语法错误，避免浏览器文案不一致。
    <form onSubmit={onSubmit} noValidate className="flex flex-col gap-3">
      {formError ? (
        <p
          className="rounded-[var(--ws-radius-sm)] border px-3 py-2 text-xs"
          style={{ borderColor: "var(--ws-error)", color: "var(--ws-error)" }}
        >
          {withContactLink(formError, t("auth.contactOwner"))}
        </p>
      ) : null}
      {/* label 同注册（R3 仅邮箱，裁决 2026-06-13）；zod 仍只查非空，不向探测者泄露格式策略 */}
      <label htmlFor="login_uid" className="text-xs text-[var(--ws-ink-soft)]">
        {t("auth.emailLabel")}
      </label>
      <input
        id="login_uid"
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
      <label htmlFor="login_password" className="text-xs text-[var(--ws-ink-soft)]">
        {t("auth.passwordLabel")}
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
          {t(formState.errors.password.message ?? "")}
        </p>
      ) : null}
      <Button
        type="submit"
        variant="primary"
        loading={submitting}
        className="mt-2 max-md:min-h-11"
      >
        {t("auth.loginButton")}
      </Button>
      <p className="text-center text-xs text-[var(--ws-ink-soft)]">
        {t("auth.forgotPasswordPrompt")}{" "}
        <Link
          href="/reset"
          className="text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]"
        >
          {t("auth.forgotPasswordLink")}
        </Link>
      </p>
    </form>
  );
}

// ---------------------------------------------------------------------------
// EVM 钱包登录（MetaMask / 币安 Web3 钱包；EIP-1193 + personal_sign）
// 时序同 §1.3：发现→（多枚选择）→连接→challenge→签名→verify→authed。
// 前提：地址已在 /me/wallet 绑定到账号（未绑定 → AuthFailed 引导文案）。
// ---------------------------------------------------------------------------

type EvmStep = "idle" | "discovering" | "picking" | EvmFlowStep | "verifying";

// 步骤 → 字典 key（label 在组件内经 t(key) 取本地化文案）
const EVM_STEP_KEY: Record<Exclude<EvmStep, "idle" | "picking">, string> = {
  discovering: "auth.evmDiscovering",
  connecting: "auth.evmConnecting",
  challenging: "auth.evmConnecting",
  signing: "auth.evmSigning",
  verifying: "auth.evmVerifying",
};

function EvmWalletLogin({
  onAuthed,
}: {
  onAuthed: (jwt: string, refresh: string) => void;
}) {
  const t = useT();
  const [step, setStep] = useState<EvmStep>("idle");
  const [wallets, setWallets] = useState<DetectedWallet[]>([]);
  const [error, setError] = useState<string | null>(null);

  async function loginWith(wallet: DetectedWallet): Promise<void> {
    setError(null);
    try {
      const signed = await evmChallengeAndSign(wallet.provider, setStep);
      setStep("verifying");
      const tokens = await walletVerify({ chain: "evm", ...signed });
      onAuthed(tokens.jwt, tokens.refresh);
    } catch (e) {
      if (isUserRejected(e)) {
        toast("info", t("auth.toastCancelled"));
      } else if (e instanceof ApiError && e.code === "AuthFailed") {
        setError(t("auth.evmAuthFailed"));
      } else if (e instanceof ApiError && e.code === "NonceExpired") {
        setError(t("auth.signatureExpiredRetry"));
      } else if (e instanceof ApiError && e.code === "NonceReplay") {
        setError(t("auth.signatureInvalidRetry"));
      } else if (e instanceof ApiError && e.code === "AccountSuspended") {
        setError(t("auth.accountSuspended"));
      } else if (e instanceof ApiError && e.code === "ValidationError") {
        setError(t("auth.walletAddressInvalid"));
      } else {
        setError(errorView(e, t).message);
      }
      setStep("idle");
    }
  }

  async function start(): Promise<void> {
    setError(null);
    setStep("discovering");
    const found = await discoverWallets();
    if (found.length === 0) {
      setStep("idle");
      setError(t("auth.evmNotDetected"));
      return;
    }
    if (found.length === 1) {
      await loginWith(found[0]);
      return;
    }
    setWallets(found);
    setStep("picking");
  }

  const busy = step !== "idle" && step !== "picking";

  return (
    <div className="flex flex-col gap-3">
      {error ? (
        <p
          className="rounded-[var(--ws-radius-sm)] border px-3 py-2 text-xs"
          style={{ borderColor: "var(--ws-error)", color: "var(--ws-error)" }}
        >
          {withContactLink(error, t("auth.contactOwner"))}
        </p>
      ) : null}
      {step === "signing" ? (
        <p className="text-xs text-[var(--ws-ink-soft)]">{t("auth.evmConfirmInWallet")}</p>
      ) : null}
      {step === "picking" ? (
        <div className="flex flex-col gap-2">
          <p className="text-xs text-[var(--ws-ink-soft)]">{t("auth.evmPickPrompt")}</p>
          {wallets.map((w) => (
            <button
              key={w.id}
              onClick={() => void loginWith(w)}
              className="flex items-center gap-2 rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] px-4 py-2 text-sm transition-colors hover:border-[var(--ws-accent)] max-md:min-h-11"
            >
              {w.icon ? (
                // EIP-6963 图标是 data URI，next/image 不适用
                // eslint-disable-next-line @next/next/no-img-element
                <img src={w.icon} alt="" className="h-4 w-4" />
              ) : null}
              {t(w.name)}
            </button>
          ))}
        </div>
      ) : (
        <Button
          variant="primary"
          loading={busy}
          className="max-md:min-h-11"
          onClick={() => void start()}
        >
          {busy
            ? t(EVM_STEP_KEY[step as Exclude<EvmStep, "idle" | "picking">])
            : t("auth.evmLoginButton")}
        </Button>
      )}
      <p className="text-center text-xs text-[var(--ws-ink-faint)]">
        {t("auth.evmFirstUseHint")}
      </p>
    </div>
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
  const t = useT();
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
      toast("info", t("auth.toastSignCancelled"));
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
          setError(t("auth.signatureExpiredReissuing"));
          nonceRef.current = null;
          await challengeAndSign(address);
          return;
        }
        setError(t("auth.signatureExpiredReissue"));
      } else if (e instanceof ApiError && e.code === "NonceReplay") {
        setError(t("auth.signatureInvalidRetry"));
        nonceRef.current = null; // 从步 2 重走
      } else if (e instanceof ApiError && e.code === "AuthFailed") {
        setError(t("auth.signatureVerifyFailed"));
      } else if (e instanceof ApiError && e.code === "AccountSuspended") {
        setError(t("auth.accountSuspended"));
      } else {
        setError(errorView(e, t).message); // L1：兜底文案走 errors.ts 单源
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
        setError(t("auth.walletAddressInvalid"));
      } else {
        setError(errorView(e, t).message); // L1：兜底文案走 errors.ts 单源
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
      toast("info", t("auth.toastConnectCancelled"));
      setStep("idle");
      return;
    }
    const address = window.tronWeb?.defaultAddress?.base58;
    if (!address) {
      toast("info", t("auth.toastConnectCancelled"));
      setStep("idle");
      return;
    }
    await challengeAndSign(address);
  }

  if (step === "wallet_missing") {
    return (
      <div className="flex flex-col gap-3">
        <p className="text-sm text-[var(--ws-ink-soft)]">
          {t("auth.tronMissingPrompt")}
        </p>
        <a
          href="https://www.tronlink.org/"
          target="_blank"
          rel="noopener noreferrer"
          className="text-sm text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]"
        >
          {t("auth.tronWebsite")}
        </a>
        <Button variant="primary" disabled className="max-md:min-h-11">
          {t("auth.tronLoginButton")}
        </Button>
      </div>
    );
  }

  const busy = step !== "idle";
  const label =
    step === "signing"
      ? t("auth.tronSigning")
      : step === "verifying"
        ? t("auth.tronVerifying")
        : step === "challenging" || step === "connecting"
          ? t("auth.tronConnecting")
          : t("auth.tronLoginButton");

  return (
    <div className="flex flex-col gap-3">
      {error ? (
        <p
          className="rounded-[var(--ws-radius-sm)] border px-3 py-2 text-xs"
          style={{ borderColor: "var(--ws-error)", color: "var(--ws-error)" }}
        >
          {withContactLink(error, t("auth.contactOwner"))}
        </p>
      ) : null}
      {step === "signing" ? (
        <p className="text-xs text-[var(--ws-ink-soft)]">
          {t("auth.tronConfirmInWallet")}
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
