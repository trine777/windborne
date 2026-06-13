/**
 * EVM 钱包「连接 → challenge → personal_sign」共用时序（登录与绑定共用,
 * INTERACTION §1.3 同族）。签名载荷 = 服务端返回的规范 message（域名 +
 * 地址 + nonce + 过期时间）,后端按同一模板重建后 ecrecover 验签。
 */
import { walletChallenge } from "@/lib/api/endpoints/auth";
import {
  connectWallet,
  personalSign,
  type Eip1193Provider,
} from "@/lib/wallet/eip1193";

export type EvmFlowStep = "connecting" | "challenging" | "signing";

export interface EvmSignedChallenge {
  address: string;
  nonce: string;
  signature: string;
}

/**
 * 走完连接+challenge+签名三步,返回 verify/bind 所需材料。
 * 用户在钱包弹窗取消会抛 EIP-1193 4001（调用方用 isUserRejected 判定）。
 */
export async function evmChallengeAndSign(
  provider: Eip1193Provider,
  onStep: (step: EvmFlowStep) => void,
): Promise<EvmSignedChallenge> {
  onStep("connecting");
  const address = await connectWallet(provider);
  onStep("challenging");
  const { nonce, message } = await walletChallenge({ address, chain: "evm" });
  onStep("signing");
  const signature = await personalSign(provider, address, message);
  return { address, nonce, signature };
}
