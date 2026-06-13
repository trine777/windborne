/**
 * EIP-1193 注入钱包接入（MetaMask / 币安 Web3 钱包 / 其它 EVM 注入钱包）。
 *
 * 选型说明：本系统只需要「连接（eth_requestAccounts）+ 消息签名
 * （personal_sign）」两个动作，不做链上读写，因此不引入 viem/wagmi
 * 等重依赖——直接面向 EIP-1193 provider 编程，零运行时依赖。
 *
 * 多 provider 共存（MetaMask 与币安钱包同装）按 EIP-6963 发现协议
 * 枚举所有注入 provider，UI 层给出选择；不支持 EIP-6963 的旧扩展
 * 回退 window.ethereum（含 providers 数组约定）。
 */

export interface Eip1193Provider {
  request<T = unknown>(args: { method: string; params?: unknown[] }): Promise<T>;
  isMetaMask?: boolean;
  /** 币安 Web3 钱包旧版注入标记 */
  isBinance?: boolean;
  /** 多扩展共存时部分钱包聚合的 provider 数组（非标准但广泛存在） */
  providers?: Eip1193Provider[];
}

export interface DetectedWallet {
  /** EIP-6963 rdns 或回退 key，用于去重与列表 key */
  id: string;
  /** 展示名（如 MetaMask / Binance Wallet） */
  name: string;
  /** EIP-6963 data URI 图标（回退发现无图标） */
  icon?: string;
  provider: Eip1193Provider;
}

interface Eip6963AnnounceEvent extends Event {
  detail: {
    info: { uuid: string; name: string; icon: string; rdns: string };
    provider: Eip1193Provider;
  };
}

declare global {
  interface Window {
    ethereum?: Eip1193Provider;
  }
}

/** EIP-1193 用户拒绝（连接或签名弹窗点了取消） */
export function isUserRejected(e: unknown): boolean {
  return (
    typeof e === "object" &&
    e !== null &&
    "code" in e &&
    (e as { code: unknown }).code === 4001
  );
}

function legacyName(p: Eip1193Provider): string {
  if (p.isMetaMask) return "MetaMask";
  if (p.isBinance) return "Binance Wallet";
  return "浏览器钱包";
}

/**
 * 枚举可用的 EVM 注入钱包。EIP-6963 是事件驱动协议：广播
 * requestProvider 后在短窗口内收集 announceProvider 应答；窗口结束
 * 再合并 window.ethereum 回退（按 provider 实例去重）。
 */
export function discoverWallets(timeoutMs = 250): Promise<DetectedWallet[]> {
  if (typeof window === "undefined") return Promise.resolve([]);
  return new Promise((resolve) => {
    const found: DetectedWallet[] = [];
    const seen = new Set<Eip1193Provider>();
    const onAnnounce = (e: Event) => {
      const { info, provider } = (e as Eip6963AnnounceEvent).detail ?? {};
      if (!provider || seen.has(provider)) return;
      seen.add(provider);
      found.push({ id: info.rdns ?? info.uuid, name: info.name, icon: info.icon, provider });
    };
    window.addEventListener("eip6963:announceProvider", onAnnounce);
    window.dispatchEvent(new Event("eip6963:requestProvider"));
    setTimeout(() => {
      window.removeEventListener("eip6963:announceProvider", onAnnounce);
      // 回退：不支持 EIP-6963 的注入（含 providers 聚合数组）
      const legacy = window.ethereum;
      const candidates = legacy?.providers?.length ? legacy.providers : legacy ? [legacy] : [];
      for (const [i, p] of candidates.entries()) {
        if (seen.has(p)) continue;
        seen.add(p);
        found.push({ id: `legacy-${i}`, name: legacyName(p), provider: p });
      }
      // MetaMask / 币安 靠前，便于一键直连
      const rank = (w: DetectedWallet) =>
        /metamask/i.test(w.name) ? 0 : /binance/i.test(w.name) ? 1 : 2;
      resolve(found.sort((a, b) => rank(a) - rank(b)));
    }, timeoutMs);
  });
}

/** eth_requestAccounts → 首账号地址（用户取消抛 4001，由调用方处理） */
export async function connectWallet(provider: Eip1193Provider): Promise<string> {
  const accounts = await provider.request<string[]>({ method: "eth_requestAccounts" });
  const address = accounts?.[0];
  if (!address) throw new Error("wallet returned no account");
  return address;
}

/** personal_sign（EIP-191）：消息以 UTF-8 hex 传入，返回 65 字节 r||s||v hex 签名 */
export function personalSign(
  provider: Eip1193Provider,
  address: string,
  message: string,
): Promise<string> {
  const bytes = new TextEncoder().encode(message);
  const hex = "0x" + Array.from(bytes, (b) => b.toString(16).padStart(2, "0")).join("");
  return provider.request<string>({ method: "personal_sign", params: [hex, address] });
}

/** 0x 地址中段省略展示（0x1234…abcd） */
export function shortAddress(address: string): string {
  return address.length > 12 ? `${address.slice(0, 6)}…${address.slice(-4)}` : address;
}
