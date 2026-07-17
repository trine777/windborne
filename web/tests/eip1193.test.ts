/**
 * 钱包发现单测:重点验证「欧易 OKX」被正确识别 + 优先级(本轮 web3 支付目标)。
 * 覆盖:EIP-6963 发现 OKX、MetaMask/OKX 优先排序、OKX 专属注入 window.okxwallet
 * 回退、以及 legacyName 对 isOkxWallet/isOKExWallet 的识别。
 */
import { afterEach, describe, expect, it } from "vitest";
import { discoverWallets, type Eip1193Provider } from "@/lib/wallet/eip1193";

/** 合规 mock provider(满足 request<T> 泛型签名);extra 注入识别标记 */
function mk(extra: Partial<Eip1193Provider> = {}): Eip1193Provider {
  return {
    async request<T>(): Promise<T> {
      return null as T;
    },
    ...extra,
  };
}

/** 注册一个 EIP-6963 应答器:收到 requestProvider 即广播给定钱包的 announceProvider */
function announce(wallets: Array<{ name: string; rdns: string; provider: Eip1193Provider }>) {
  const handler = () => {
    for (const w of wallets) {
      window.dispatchEvent(
        new CustomEvent("eip6963:announceProvider", {
          detail: { info: { uuid: w.rdns, name: w.name, icon: "", rdns: w.rdns }, provider: w.provider },
        }),
      );
    }
  };
  window.addEventListener("eip6963:requestProvider", handler);
  return () => window.removeEventListener("eip6963:requestProvider", handler);
}

afterEach(() => {
  // 清理注入,避免用例间串味
  delete (window as { ethereum?: unknown }).ethereum;
  delete (window as { okxwallet?: unknown }).okxwallet;
});

describe("discoverWallets — 欧易 OKX 支持", () => {
  it("EIP-6963 发现 OKX,且 MetaMask 优先、OKX 次之(一键直连两主力)", async () => {
    const mm = mk();
    const okx = mk();
    const generic = mk();
    const off = announce([
      { name: "Some Wallet", rdns: "com.other.wallet", provider: generic },
      { name: "OKX Wallet", rdns: "com.okex.wallet", provider: okx },
      { name: "MetaMask", rdns: "io.metamask", provider: mm },
    ]);
    const found = await discoverWallets(15);
    off();

    expect(found.map((w) => w.name)).toEqual(["MetaMask", "OKX Wallet", "Some Wallet"]);
    // OKX 名下挂的是 OKX 的 provider 实例(后续 payBscUsdt 用它发交易)
    expect(found.find((w) => /okx/i.test(w.name))?.provider).toBe(okx);
  });

  it("无 EIP-6963 广播时,回退识别 window.okxwallet 专属注入为 OKX Wallet", async () => {
    const okx = mk({ isOkxWallet: true });
    (window as { okxwallet?: Eip1193Provider }).okxwallet = okx;

    const found = await discoverWallets(15);
    const okxEntry = found.find((w) => w.name === "OKX Wallet");
    expect(okxEntry).toBeDefined();
    expect(okxEntry?.provider).toBe(okx);
  });

  it("legacyName:window.ethereum 带 isOKExWallet(旧标记)也识别为 OKX Wallet", async () => {
    (window as { ethereum?: Eip1193Provider }).ethereum = mk({ isOKExWallet: true });
    const found = await discoverWallets(15);
    expect(found.some((w) => w.name === "OKX Wallet")).toBe(true);
  });

  it("MetaMask 与 OKX 同装:OKX 不被 MetaMask 抢占(window.okxwallet 额外纳入)", async () => {
    const mm = mk({ isMetaMask: true });
    const okx = mk({ isOkxWallet: true });
    (window as { ethereum?: Eip1193Provider }).ethereum = mm; // 注入冲突,ethereum 被 MetaMask 占
    (window as { okxwallet?: Eip1193Provider }).okxwallet = okx;

    const found = await discoverWallets(15);
    const names = found.map((w) => w.name);
    expect(names).toContain("MetaMask");
    expect(names).toContain("OKX Wallet");
    // 两主力都靠前(rank 0/1),排在最前两位
    expect(names.slice(0, 2).sort()).toEqual(["MetaMask", "OKX Wallet"].sort());
  });

  it("无任何注入钱包:返回空(走二维码人工转账兜底)", async () => {
    const found = await discoverWallets(15);
    expect(found).toEqual([]);
  });
});
