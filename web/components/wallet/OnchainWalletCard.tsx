/**
 * 钱包签名登录设置（/me/settings）：EIP-1193 钱包（MetaMask / OKX Wallet）
 * 连接 + 签名绑定地址到当前账号。只用于认证，不提供付款、充值或收款。
 *
 * 时序（与登录页钱包 tab 同族,INTERACTION §1.3）：
 * 发现 provider →（多枚时选择）→ eth_requestAccounts → challenge →
 * personal_sign(服务端 message) → POST /me/profile/identities。
 */
"use client";

import { useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { bindWalletIdentity, getProfile } from "@/lib/api/endpoints/auth";
import { ApiError } from "@/lib/api/client";
import { qk } from "@/lib/query/keys";
import { onWalletIdentityBound } from "@/lib/query/invalidation";
import { errorView } from "@/lib/errors";
import { toast } from "@/lib/toast";
import { useT } from "@/lib/i18n/provider";
import {
  discoverWallets,
  isUserRejected,
  shortAddress,
  type DetectedWallet,
} from "@/lib/wallet/eip1193";
import { evmChallengeAndSign, type EvmFlowStep } from "@/lib/wallet/evmFlow";
import { Button } from "@/components/ui/Button";
import { Card } from "@/components/ui/Card";
import { Chip } from "@/components/ui/Chip";
import { Skeleton } from "@/components/ui/Skeleton";

type Step = "idle" | "discovering" | "picking" | EvmFlowStep | "binding";

export function OnchainWalletCard() {
  const t = useT();
  const qc = useQueryClient();
  const STEP_LABEL: Record<Exclude<Step, "idle" | "picking">, string> = {
    discovering: t("me.onchainStepDiscovering"),
    connecting: t("me.onchainStepConnecting"),
    challenging: t("me.onchainStepChallenging"),
    signing: t("me.onchainStepSigning"),
    binding: t("me.onchainStepBinding"),
  };
  const [step, setStep] = useState<Step>("idle");
  const [wallets, setWallets] = useState<DetectedWallet[]>([]);
  const [error, setError] = useState<string | null>(null);

  const profile = useQuery({ queryKey: qk.profile, queryFn: getProfile });
  const bound =
    profile.data?.identities.filter((i) => i.provider === "wallet") ?? [];

  async function bindWith(wallet: DetectedWallet): Promise<void> {
    setError(null);
    try {
      const signed = await evmChallengeAndSign(wallet.provider, setStep);
      setStep("binding");
      const identity = await bindWalletIdentity({
        provider: "wallet",
        chain: "evm",
        ...signed,
      });
      onWalletIdentityBound(qc);
      toast("success", t("me.onchainBoundToast", { address: shortAddress(identity.provider_uid) }));
      setStep("idle");
    } catch (e) {
      if (isUserRejected(e)) {
        toast("info", t("me.onchainCanceled"));
      } else if (e instanceof ApiError && e.code === "IdentityConflict") {
        setError(t("me.onchainErrConflict"));
      } else if (e instanceof ApiError && e.code === "NonceExpired") {
        setError(t("me.onchainErrNonceExpired"));
      } else if (e instanceof ApiError && e.code === "NonceReplay") {
        setError(t("me.onchainErrNonceReplay"));
      } else if (e instanceof ApiError && e.code === "AuthFailed") {
        setError(t("me.onchainErrAuthFailed"));
      } else if (e instanceof ApiError && e.code === "ValidationError") {
        setError(t("me.onchainErrValidation"));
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
      setError(t("me.onchainErrNoWallet"));
      return;
    }
    if (found.length === 1) {
      await bindWith(found[0]);
      return;
    }
    setWallets(found);
    setStep("picking"); // MetaMask 与币安钱包共存：用户点选
  }

  const busy = step !== "idle" && step !== "picking";

  return (
    <Card>
      <div className="flex flex-col gap-3">
        <div className="flex items-center justify-between">
          <h2 className="text-lg">{t("me.onchainTitle")}</h2>
          {step === "picking" ? (
            <button
              className="text-xs text-[var(--ws-ink-soft)] underline"
              onClick={() => setStep("idle")}
            >
              {t("common.cancel")}
            </button>
          ) : (
            <Button
              variant="secondary"
              loading={busy}
              onClick={() => void start()}
            >
              {busy ? STEP_LABEL[step as Exclude<Step, "idle" | "picking">] : t("me.onchainBindAddress")}
            </Button>
          )}
        </div>

        <p className="text-xs text-[var(--ws-ink-faint)]">
          {t("me.onchainIntro")}
        </p>

        {step === "picking" ? (
          <div className="flex flex-wrap gap-2">
            {wallets.map((w) => (
              <button
                key={w.id}
                onClick={() => void bindWith(w)}
                className="flex items-center gap-2 rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] px-4 py-2 text-sm transition-colors hover:border-[var(--ws-accent)]"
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
        ) : null}

        {step === "signing" ? (
          <p className="text-xs text-[var(--ws-ink-soft)]">{t("me.onchainSignPrompt")}</p>
        ) : null}

        {error ? (
          <p
            className="rounded-[var(--ws-radius-sm)] border px-3 py-2 text-xs"
            style={{ borderColor: "var(--ws-error)", color: "var(--ws-error)" }}
          >
            {error}
          </p>
        ) : null}

        {profile.isLoading ? (
          <Skeleton className="h-6 w-64" />
        ) : bound.length === 0 ? (
          <p className="text-xs text-[var(--ws-ink-soft)]">{t("me.onchainNoneBound")}</p>
        ) : (
          <div className="flex flex-col gap-1.5">
            {bound.map((i) => (
              <div key={i.provider_uid} className="flex items-center gap-3 text-sm">
                <Chip tone={i.provider_uid.startsWith("0x") ? "success" : "neutral"} dot={false}>
                  {i.provider_uid.startsWith("0x") ? "EVM" : "TRON"}
                </Chip>
                <span className="ws-mono min-w-0 truncate" title={i.provider_uid}>
                  {shortAddress(i.provider_uid)}
                </span>
              </div>
            ))}
          </div>
        )}
      </div>
    </Card>
  );
}
