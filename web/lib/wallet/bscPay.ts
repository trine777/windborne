/**
 * BSC(BNB Smart Chain)BEP-20 USDT 直付流(收银台 usdt_bsc 轨)。
 *
 * 走 EIP-1193 注入钱包(MetaMask / 欧易 OKX 等):切链到 BSC(0x38,缺链
 * 自动 wallet_addEthereumChain)→ eth_sendTransaction 调 USDT 合约
 * transfer(收款地址, 金额)。ERC-20 calldata 手工编码,零运行时依赖
 * (与 eip1193.ts 同选型纪律)。
 *
 * 金额纪律:BEP-20 USDT 是 **18 decimals**(TRON USDT 是 6)——
 * pay_amount(6dp 字符串)经 usdtToWei 精确放大,全程 BigInt 无浮点。
 */
import { connectWallet, type Eip1193Provider } from "@/lib/wallet/eip1193";

export const BSC_CHAIN_ID_HEX = "0x38"; // 56
export const BSC_USDT_CONTRACT = "0x55d398326f99059fF775485246999027B3197955";
export const BSC_USDT_DECIMALS = 18;

/** wallet_addEthereumChain 参数(钱包未添加 BSC 时自动补链) */
export const BSC_CHAIN_PARAMS = {
  chainId: BSC_CHAIN_ID_HEX,
  chainName: "BNB Smart Chain",
  nativeCurrency: { name: "BNB", symbol: "BNB", decimals: 18 },
  rpcUrls: ["https://bsc-dataseed.binance.org"],
  blockExplorerUrls: ["https://bscscan.com"],
} as const;

/**
 * USDT 十进制金额字符串 → 18-decimals 原始单位(BigInt)。
 * 精确换算:小数位右补零至 18 位;超过 18 位小数视为非法输入。
 */
export function usdtToWei(amount: string): bigint {
  const m = /^(\d+)(?:\.(\d+))?$/.exec(amount.trim());
  if (!m) throw new Error(`invalid USDT amount: ${amount}`);
  const [, intPart, fracPart = ""] = m;
  if (fracPart.length > BSC_USDT_DECIMALS) {
    throw new Error(`amount has more than ${BSC_USDT_DECIMALS} decimals: ${amount}`);
  }
  return BigInt(intPart + fracPart.padEnd(BSC_USDT_DECIMALS, "0"));
}

/** ERC-20 transfer(address,uint256) calldata:selector a9059cbb + 2×32 字节参数 */
export function encodeErc20Transfer(to: string, amountWei: bigint): string {
  const addr = to.toLowerCase().replace(/^0x/, "");
  if (!/^[0-9a-f]{40}$/.test(addr)) throw new Error(`invalid address: ${to}`);
  if (amountWei < 0n) throw new Error("negative amount");
  return (
    "0xa9059cbb" +
    addr.padStart(64, "0") +
    amountWei.toString(16).padStart(64, "0")
  );
}

/** EIP-681 支付 URI(无钱包时的二维码内容,兼容主流移动端钱包扫码) */
export function bscUsdtPaymentUri(to: string, amount: string): string {
  return `ethereum:${BSC_USDT_CONTRACT}@56/transfer?address=${to}&uint256=${usdtToWei(amount).toString()}`;
}

/** 钱包未添加目标链时 wallet_switchEthereumChain 的标准错误码 */
function isUnrecognizedChain(e: unknown): boolean {
  return (
    typeof e === "object" &&
    e !== null &&
    "code" in e &&
    (e as { code: unknown }).code === 4902
  );
}

/** 切换到 BSC;钱包没有该链则先 wallet_addEthereumChain 再切 */
export async function ensureBscChain(provider: Eip1193Provider): Promise<void> {
  try {
    await provider.request({
      method: "wallet_switchEthereumChain",
      params: [{ chainId: BSC_CHAIN_ID_HEX }],
    });
  } catch (e) {
    if (!isUnrecognizedChain(e)) throw e;
    await provider.request({
      method: "wallet_addEthereumChain",
      params: [BSC_CHAIN_PARAMS],
    });
    await provider.request({
      method: "wallet_switchEthereumChain",
      params: [{ chainId: BSC_CHAIN_ID_HEX }],
    });
  }
}

export type BscPayStep = "connecting" | "switching" | "sending";

/**
 * 完整直付时序:连接 → 切链 → transfer 转账,返回交易哈希。
 * 用户在钱包弹窗取消会抛 EIP-1193 4001(调用方用 isUserRejected 判定);
 * 上链后的入账确认由收银台既有 3s 订单轮询闭环,本函数不等确认。
 */
export async function payBscUsdt(
  provider: Eip1193Provider,
  toAddress: string,
  amount: string,
  onStep?: (step: BscPayStep) => void,
): Promise<string> {
  onStep?.("connecting");
  const from = await connectWallet(provider);
  onStep?.("switching");
  await ensureBscChain(provider);
  onStep?.("sending");
  return provider.request<string>({
    method: "eth_sendTransaction",
    params: [
      {
        from,
        to: BSC_USDT_CONTRACT,
        value: "0x0",
        data: encodeErc20Transfer(toAddress, usdtToWei(amount)),
      },
    ],
  });
}
