/**
 * BSC(BEP-20 USDT)收银面板(usdt_bsc 轨):
 * - 有 EIP-1193 钱包(MetaMask/币安)→「用钱包直接支付」:切链 0x38 →
 *   USDT 合约 transfer(收款地址, 金额),上链后由既有 3s 订单轮询闭环;
 * - 无钱包 → 收款地址 + EIP-681 二维码人工转账(应付金额展示归 AmountNotice)。
 * masked = 本地倒计时归零防护遮罩(与 QrPanel 同纪律,不翻转状态)。
 */
"use client";

import { useEffect, useState } from "react";
import QRCode from "react-qr-code";
import { Copy, Wallet } from "lucide-react";
import type { PayInfo } from "@/lib/api/types";
import {
  discoverWallets,
  isUserRejected,
  shortAddress,
  type DetectedWallet,
} from "@/lib/wallet/eip1193";
import { bscUsdtPaymentUri, payBscUsdt, type BscPayStep } from "@/lib/wallet/bscPay";
import { toast } from "@/lib/toast";
import { SITE_CONTACT_MAILTO } from "@/lib/site";
import { Button } from "@/components/ui/Button";
import { useT } from "@/lib/i18n/provider";

const STEP_KEY: Record<BscPayStep, string> = {
  connecting: "catalog.bscStepConnecting",
  switching: "catalog.bscStepSwitching",
  sending: "catalog.bscStepSending",
};

export function BscPayPanel({
  payInfo,
  masked = false,
}: {
  payInfo: PayInfo;
  masked?: boolean;
}) {
  const t = useT();
  const address = payInfo.address ?? "";
  const [wallets, setWallets] = useState<DetectedWallet[]>([]);
  const [step, setStep] = useState<BscPayStep | null>(null);
  const [txHash, setTxHash] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    void discoverWallets().then((found) => {
      if (!cancelled) setWallets(found);
    });
    return () => {
      cancelled = true;
    };
  }, []);

  const pay = async (wallet: DetectedWallet) => {
    try {
      const hash = await payBscUsdt(wallet.provider, address, payInfo.pay_amount, setStep);
      setTxHash(hash);
      toast("info", t("catalog.bscTxSubmitted"));
    } catch (e) {
      if (!isUserRejected(e)) {
        toast("error", t("catalog.bscPayFailed"));
      }
    } finally {
      setStep(null);
    }
  };

  return (
    <div className="relative flex flex-col gap-4">
      {/* 钱包直付(检测到 EIP-1193 注入钱包时) */}
      {wallets.length > 0 && !txHash ? (
        <div className="flex flex-col gap-2">
          {wallets.slice(0, 3).map((w) => (
            <Button
              key={w.id}
              variant="primary"
              disabled={masked || step !== null}
              loading={step !== null}
              onClick={() => void pay(w)}
            >
              <Wallet size={14} aria-hidden />
              {step ? t(STEP_KEY[step]) : t("catalog.bscPayWith", { wallet: t(w.name) })}
            </Button>
          ))}
          <p className="text-center text-xs text-[var(--ws-ink-soft)]">
            {t("catalog.bscAutoSwitchNote")}
          </p>
        </div>
      ) : null}

      {txHash ? (
        <p className="ws-mono break-all text-center text-xs text-[var(--ws-ink-soft)]">
          {t("catalog.bscTxSubmittedHint", { tx: shortAddress(txHash) })}
        </p>
      ) : null}

      {/* 人工转账兜底:地址 + EIP-681 二维码 */}
      <div className="flex flex-col items-center gap-3 rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper)] p-4">
        <QRCode
          value={bscUsdtPaymentUri(address, payInfo.pay_amount)}
          size={180}
          bgColor="var(--ws-paper)"
          fgColor="var(--ws-navy)"
          aria-label={t("catalog.bscQrAria")}
        />
        <p className="ws-mono break-all text-center text-xs text-[var(--ws-ink)]">{address}</p>
        <button
          className="inline-flex items-center gap-1 text-xs text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]"
          onClick={() => {
            void navigator.clipboard.writeText(address);
            toast("info", t("catalog.bscCopiedAddress"));
          }}
        >
          <Copy size={12} aria-hidden /> {t("catalog.bscCopyAddress")}
        </button>
        <p className="text-center text-xs text-[var(--ws-ink-soft)]">
          {t("catalog.bscNetworkNote", { network: "BNB Smart Chain(BEP-20)" })}
        </p>
      </div>

      {masked ? (
        <div className="absolute inset-0 flex items-center justify-center rounded-[var(--ws-radius-md)] bg-[var(--ws-paper)]/90 p-4">
          <p className="text-center text-sm text-[var(--ws-ink-soft)]">
            {t("catalog.payWindowEnded")}
            <a
              href={SITE_CONTACT_MAILTO}
              className="text-[var(--ws-accent)] underline hover:text-[var(--ws-accent-d)]"
            >
              {t("catalog.contactOwnerShort")}
            </a>
          </p>
        </div>
      ) : null}
    </div>
  );
}
