/**
 * 链上钱包卡（/me/wallet）：EIP-1193 钱包（MetaMask / 币安 Web3 钱包）
 * 连接 + 签名绑定地址到当前账号。绑定后该地址可在登录页直接钱包签名登录。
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

const STEP_LABEL: Record<Exclude<Step, "idle" | "picking">, string> = {
  discovering: "检测钱包中…",
  connecting: "连接钱包中…",
  challenging: "获取签名请求…",
  signing: "等待钱包签名…",
  binding: "绑定地址中…",
};

export function OnchainWalletCard() {
  const qc = useQueryClient();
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
      toast("success", `已绑定 ${shortAddress(identity.provider_uid)}`);
      setStep("idle");
    } catch (e) {
      if (isUserRejected(e)) {
        toast("info", "已取消");
      } else if (e instanceof ApiError && e.code === "IdentityConflict") {
        setError("该地址已绑定到其他账号。一个地址只能属于一个账号");
      } else if (e instanceof ApiError && e.code === "NonceExpired") {
        setError("签名已过期，请重新发起");
      } else if (e instanceof ApiError && e.code === "NonceReplay") {
        setError("签名请求已失效，请重试");
      } else if (e instanceof ApiError && e.code === "AuthFailed") {
        setError("签名验证失败");
      } else if (e instanceof ApiError && e.code === "ValidationError") {
        setError("钱包地址格式异常");
      } else {
        setError(errorView(e).message);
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
      setError(
        "未检测到 EVM 注入钱包。请先安装 MetaMask 或币安 Web3 钱包浏览器扩展",
      );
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
          <h2 className="text-lg">链上钱包</h2>
          {step === "picking" ? (
            <button
              className="text-xs text-[var(--ws-ink-soft)] underline"
              onClick={() => setStep("idle")}
            >
              取消
            </button>
          ) : (
            <Button
              variant="secondary"
              loading={busy}
              onClick={() => void start()}
            >
              {busy ? STEP_LABEL[step as Exclude<Step, "idle" | "picking">] : "绑定钱包地址"}
            </Button>
          )}
        </div>

        <p className="text-xs text-[var(--ws-ink-faint)]">
          连接 MetaMask / 币安 Web3 钱包并签名一条验证消息（不发起链上交易、不产生费用），
          将地址绑定到当前账号；绑定后可在登录页用钱包签名直接登录。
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
                {w.name}
              </button>
            ))}
          </div>
        ) : null}

        {step === "signing" ? (
          <p className="text-xs text-[var(--ws-ink-soft)]">请在钱包弹窗中确认签名</p>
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
          <p className="text-xs text-[var(--ws-ink-soft)]">还没有绑定的钱包地址</p>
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
