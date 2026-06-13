/**
 * BSC 直付流单测:金额 18-decimals 换算、ERC-20 transfer calldata 编码、
 * EIP-681 URI,以及 mock EIP-1193 钱包走完「连接→切链→sendTransaction」
 * 时序(含缺链 4902 → addEthereumChain 补链分支)的 calldata 正确性断言。
 */
import { describe, expect, it } from "vitest";
import {
  BSC_CHAIN_ID_HEX,
  BSC_USDT_CONTRACT,
  bscUsdtPaymentUri,
  encodeErc20Transfer,
  ensureBscChain,
  payBscUsdt,
  usdtToWei,
} from "@/lib/wallet/bscPay";
import type { Eip1193Provider } from "@/lib/wallet/eip1193";

const TO = "0xAbCd000000000000000000000000000000001234";

describe("usdtToWei(18 decimals — TRON USDT 是 6,不可混)", () => {
  it("整数与 6dp 金额精确放大", () => {
    expect(usdtToWei("1")).toBe(10n ** 18n);
    expect(usdtToWei("100.000001")).toBe(100000001n * 10n ** 12n);
    expect(usdtToWei("0.000001")).toBe(10n ** 12n);
  });

  it("无浮点误差(0.1 + δ 类金额)", () => {
    expect(usdtToWei("33.333334")).toBe(33333334n * 10n ** 12n);
  });

  it("拒绝非法输入与超精度", () => {
    expect(() => usdtToWei("abc")).toThrow();
    expect(() => usdtToWei("-1")).toThrow();
    expect(() => usdtToWei("1." + "1".repeat(19))).toThrow();
  });
});

describe("encodeErc20Transfer", () => {
  it("selector + 32 字节地址 + 32 字节金额", () => {
    const data = encodeErc20Transfer(TO, usdtToWei("100.000001"));
    expect(data.startsWith("0xa9059cbb")).toBe(true);
    expect(data.length).toBe(2 + 8 + 64 + 64);
    // 地址参数:左补零小写
    expect(data.slice(10, 74)).toBe(
      "000000000000000000000000" + TO.slice(2).toLowerCase(),
    );
    // 金额参数:100.000001e18 = 0x56bc75e2d63ed3a400... 用 BigInt 回读校验
    expect(BigInt("0x" + data.slice(74))).toBe(usdtToWei("100.000001"));
  });

  it("拒绝坏地址", () => {
    expect(() => encodeErc20Transfer("0x1234", 1n)).toThrow();
  });
});

describe("bscUsdtPaymentUri(EIP-681)", () => {
  it("指向 USDT 合约 @56 transfer,金额为 wei 十进制", () => {
    expect(bscUsdtPaymentUri(TO, "100.000001")).toBe(
      `ethereum:${BSC_USDT_CONTRACT}@56/transfer?address=${TO}&uint256=${(
        100000001n *
        10n ** 12n
      ).toString()}`,
    );
  });
});

/** 录制式 mock EIP-1193 provider */
function mockProvider(opts?: { missingChain?: boolean }) {
  const calls: Array<{ method: string; params?: unknown[] }> = [];
  let chainAdded = false;
  const provider: Eip1193Provider = {
    async request<T>(args: { method: string; params?: unknown[] }): Promise<T> {
      calls.push(args);
      switch (args.method) {
        case "eth_requestAccounts":
          return ["0xfeed000000000000000000000000000000000001"] as T;
        case "wallet_switchEthereumChain":
          if (opts?.missingChain && !chainAdded) {
            throw Object.assign(new Error("Unrecognized chain"), { code: 4902 });
          }
          return null as T;
        case "wallet_addEthereumChain":
          chainAdded = true;
          return null as T;
        case "eth_sendTransaction":
          return "0xtxhash" as T;
        default:
          throw new Error(`unexpected method ${args.method}`);
      }
    },
  };
  return { provider, calls };
}

describe("payBscUsdt(mock EIP-1193 全流程)", () => {
  it("连接 → 切链 → transfer calldata 正确", async () => {
    const { provider, calls } = mockProvider();
    const steps: string[] = [];
    const hash = await payBscUsdt(provider, TO, "100.000001", (s) => steps.push(s));

    expect(hash).toBe("0xtxhash");
    expect(steps).toEqual(["connecting", "switching", "sending"]);
    expect(calls.map((c) => c.method)).toEqual([
      "eth_requestAccounts",
      "wallet_switchEthereumChain",
      "eth_sendTransaction",
    ]);

    const switchParams = calls[1].params?.[0] as { chainId: string };
    expect(switchParams.chainId).toBe(BSC_CHAIN_ID_HEX);

    const tx = calls[2].params?.[0] as {
      from: string;
      to: string;
      value: string;
      data: string;
    };
    expect(tx.from).toBe("0xfeed000000000000000000000000000000000001");
    expect(tx.to).toBe(BSC_USDT_CONTRACT); // 调合约,不是直接转收款地址
    expect(tx.value).toBe("0x0"); // 不带原生 BNB
    expect(tx.data).toBe(encodeErc20Transfer(TO, usdtToWei("100.000001")));
  });

  it("钱包缺 BSC 链:4902 → addEthereumChain → 再切链", async () => {
    const { provider, calls } = mockProvider({ missingChain: true });
    await ensureBscChain(provider);
    expect(calls.map((c) => c.method)).toEqual([
      "wallet_switchEthereumChain",
      "wallet_addEthereumChain",
      "wallet_switchEthereumChain",
    ]);
    const added = calls[1].params?.[0] as { chainId: string; rpcUrls: string[] };
    expect(added.chainId).toBe(BSC_CHAIN_ID_HEX);
    expect(added.rpcUrls.length).toBeGreaterThan(0);
  });

  it("用户拒绝(4001)原样上抛,由 UI 静默处理", async () => {
    const provider: Eip1193Provider = {
      async request<T>(): Promise<T> {
        throw Object.assign(new Error("User rejected"), { code: 4001 });
      },
    };
    await expect(payBscUsdt(provider, TO, "1")).rejects.toMatchObject({ code: 4001 });
  });
});
