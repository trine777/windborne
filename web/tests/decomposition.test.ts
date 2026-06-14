/**
 * 分解数量阶梯计费的前端档位推导（forge_order_loop_spec §13.4）。
 * 必须与后端 DecompUnits 阶梯逐字一致：1-5=1 次/500、6-10=2 次/1000、
 * 11-15=3 次/1500、>15 标记 over_limit。
 */
import { describe, expect, it } from "vitest";
import { decompTier } from "@/lib/forge/decomposition";

describe("decompTier 阶梯（perUnit=5, maxUnits=3, unitCredits=500）", () => {
  const t = (n: number) => decompTier(n, 5, 3, 500);

  it("1-5 包 → 1 次 / 500", () => {
    for (const n of [1, 2, 5]) {
      expect(t(n)).toEqual({ count: n, units: 1, credits: 500, over_limit: false });
    }
  });

  it("6-10 包 → 2 次 / 1000", () => {
    for (const n of [6, 9, 10]) {
      expect(t(n)).toEqual({ count: n, units: 2, credits: 1000, over_limit: false });
    }
  });

  it("11-15 包 → 3 次 / 1500", () => {
    for (const n of [11, 14, 15]) {
      expect(t(n)).toEqual({ count: n, units: 3, credits: 1500, over_limit: false });
    }
  });

  it(">15 包 → 封顶 3 次但标记 over_limit（须裁剪）", () => {
    expect(t(16)).toEqual({ count: 16, units: 3, credits: 1500, over_limit: true });
    expect(t(99).over_limit).toBe(true);
  });

  it("0 包退化为 1 次（下限保护）", () => {
    expect(t(0)).toEqual({ count: 0, units: 1, credits: 500, over_limit: false });
  });

  it("配置可变：perUnit=3 / maxUnits=2 时阶梯随之收紧", () => {
    expect(decompTier(3, 3, 2, 500)).toEqual({ count: 3, units: 1, credits: 500, over_limit: false });
    expect(decompTier(4, 3, 2, 500)).toEqual({ count: 4, units: 2, credits: 1000, over_limit: false });
    expect(decompTier(7, 3, 2, 500).over_limit).toBe(true); // 上限 6 包
  });
});
