/**
 * C6：format/catalog 纯函数（ACCEPTANCE C6）。
 * 时区敏感断言一律以本地构造的 Date 自洽（不钉死具体时区）。
 */
import { afterEach, describe, expect, it, vi } from "vitest";
import {
  creditsToYuan,
  formatCredits,
  formatDate,
  formatDateTime,
  formatDelta,
  formatDeltaYuan,
  ledgerReasonText,
  relativeTime,
  shortId,
  truncateRef,
} from "@/lib/format";
import {
  NAIL_PACK_CONTENTS,
  NAIL_PACK_PRODUCT_ID,
  NAIL_STANDARD_CONTENTS,
  RECHARGE_TIERS,
  assetContents,
  libraryItemView,
  rechargeDiscountLabelKey,
} from "@/lib/catalog";

/** 测试用恒等取词：返回 key 路径本身（带 vars 渲染），文案校验归 i18n 字典 */
const t = (path: string, vars?: Record<string, string | number>): string => {
  if (!vars) return path;
  let s = path;
  for (const [k, v] of Object.entries(vars)) {
    s = s.replace(new RegExp(`\\{${k}\\}`, "g"), String(v));
  }
  return s;
};

describe("C6 format 纯函数", () => {
  afterEach(() => {
    vi.useRealTimers();
  });

  it("formatCredits：千分位 + c 后缀（fen 原样，UX §2.1）", () => {
    expect(formatCredits(0)).toBe("0c");
    expect(formatCredits(500)).toBe("500c");
    expect(formatCredits(153_846)).toBe("153,846c");
  });

  it("creditsToYuan：¥1=100c，两位小数", () => {
    expect(creditsToYuan(500)).toBe("¥5.00");
    expect(creditsToYuan(12_000)).toBe("¥120.00");
    expect(creditsToYuan(1)).toBe("¥0.01");
  });

  it("shortId：…+末 8 位（✅验收 R1-1 修订：uuid_v7 前缀同日趋同，取随机尾段，省略号示意尾段）；短于阈值原样", () => {
    expect(shortId("forge_abcdef123456")).toBe("…ef123456");
    expect(shortId("abc")).toBe("abc");
    expect(shortId("forge_abcdef", 6)).toBe("…abcdef");
  });

  it("truncateRef：超长截断加省略号", () => {
    expect(truncateRef("asset_nailpack_v1")).toBe("asset_nailpa…");
    expect(truncateRef("short_ref")).toBe("short_ref");
  });

  it("relativeTime：刚刚/分钟/小时/昨天/日期（恒等 t 返回 key + 插值）", () => {
    vi.useFakeTimers();
    vi.setSystemTime(new Date("2026-06-11T12:00:00Z"));
    const ago = (ms: number) => new Date(Date.now() - ms).toISOString();
    expect(relativeTime(ago(30_000), t)).toBe("misc.timeJustNow");
    expect(relativeTime(ago(5 * 60_000), t)).toBe(t("misc.timeMinutesAgo", { min: 5 }));
    expect(relativeTime(ago(3 * 3_600_000), t)).toBe(t("misc.timeHoursAgo", { hours: 3 }));
    expect(relativeTime(ago(25 * 3_600_000), t)).toBe("misc.timeYesterday");
    // 超 24h → 纯数字日期（无需译）
    expect(relativeTime(ago(5 * 86_400_000), t)).toMatch(/^\d{2}-\d{2}$/);
    expect(relativeTime("not-a-date", t)).toBe("not-a-date");
  });

  it("formatDate / formatDateTime：本地时区自洽", () => {
    const d = new Date(2026, 0, 5, 9, 7); // 本地 2026-01-05 09:07
    expect(formatDate(d.toISOString())).toBe("2026-01-05");
    expect(formatDateTime(d.toISOString())).toBe("01-05 09:07");
    expect(formatDate("garbage")).toBe("garbage");
    expect(formatDateTime("garbage")).toBe("garbage");
  });

  it("ledgerReasonText：词表命中 → 字典 key + 未知原值透传（开口语义）", () => {
    expect(ledgerReasonText("forge_commit")).toBe("me.ledgerReasonForgeCommit");
    expect(ledgerReasonText("forge_commit_free")).toBe("me.ledgerReasonForgeCommitFree");
    expect(ledgerReasonText("recharge")).toBe("me.ledgerReasonRecharge");
    expect(ledgerReasonText("forge_release")).toBe("me.ledgerReasonForgeRelease");
    expect(ledgerReasonText("mystery_reason")).toBe("mystery_reason");
  });

  it("formatDelta：正负号 + 千分位（负号为 U+2212 中性减号）", () => {
    expect(formatDelta(10_000)).toBe("+10,000c");
    expect(formatDelta(-500)).toBe("−500c");
    expect(formatDelta(0)).toBe("+0c");
  });

  it("formatDeltaYuan：人民币作为 credits 变动的主显示单位", () => {
    expect(formatDeltaYuan(500)).toBe("+¥5.00");
    expect(formatDeltaYuan(-125)).toBe("−¥1.25");
  });

  it("阿拉伯语数字使用本地数字字形", () => {
    expect(formatCredits(12_000, "ar")).toContain("١٢");
    expect(formatDelta(-500, "ar")).toContain("٥٠٠");
  });
});

describe("C6 catalog 构建时商品配置", () => {
  it("后端折扣展示值先映射为三语字典 key", () => {
    expect(rechargeDiscountLabelKey("原价")).toBe("catalog.discountLabelFull");
    expect(rechargeDiscountLabelKey("8折")).toBe("catalog.discountLabel80");
    expect(rechargeDiscountLabelKey("6.5折")).toBe("catalog.discountLabel65");
    expect(rechargeDiscountLabelKey("future-code")).toBe("future-code");
  });

  it("nail_pack 商品 id 固定（= 后端 seed UUID）", () => {
    expect(NAIL_PACK_PRODUCT_ID).toBe("9e7b3c61-84d5-4a2f-b1c8-6f0a4d9e2b02");
  });

  it("三档卡与 PRICING 对齐：id 唯一、credits/单价/可锻次数自洽（500c/锻）", () => {
    expect(RECHARGE_TIERS).toHaveLength(3);
    const ids = RECHARGE_TIERS.map((t) => t.product_id);
    expect(new Set(ids).size).toBe(3);
    expect(ids).toEqual([
      "3c8e5b2a-1f64-4d7e-8b93-5a1c7e4f9d03",
      "5d4f1a9c-2b87-4f3e-9a61-0c2d8f5e7a01",
      "7f2a9d4e-6c31-48b5-a2e7-9b0d3f6c8e04",
    ]);
    for (const t of RECHARGE_TIERS) {
      expect(t.forge_times).toBe(Math.floor(t.credits / 500));
      expect(t.credits).toBeGreaterThan(0);
      expect(t.price_yuan).toBeGreaterThan(0);
    }
    // 档位事实（PRICING §0/§1）
    expect(RECHARGE_TIERS[0]).toMatchObject({ price_yuan: 100, credits: 10_000 });
    expect(RECHARGE_TIERS[1]).toMatchObject({ price_yuan: 600, credits: 75_000 });
    expect(RECHARGE_TIERS[2]).toMatchObject({ price_yuan: 1000, credits: 153_846 });
  });
});

describe("C6 catalog 资产内容物清单（站主反馈 2026-06-14）", () => {
  it("libraryItemView：购买成套包 → isNailPack；锻成钉 nail_pack.zip 不误判", () => {
    expect(libraryItemView("nail_packs/cognitive_atomism_v1.zip").isNailPack).toBe(true);
    expect(libraryItemView("assets/nail-pack-x").isNailPack).toBe(true);
    const forged = libraryItemView(
      "skills/f8879e2c-377c-4ac0-badc-a2232f5be44d/nail_pack.zip",
    );
    expect(forged.isNailPack).toBe(false);
    expect(forged.title).toBe("nail_pack");
    const skill = libraryItemView("skills/ppt-deck-builder.tar.gz");
    expect(skill.isNailPack).toBe(false);
    expect(skill.title).toBe("ppt-deck-builder");
  });

  it("assetContents：成套包用认知原子论文档集，锻成钉用 NailForge 标准化结构", () => {
    // 购买所得的认知原子论成套包 → 其真实内容
    expect(assetContents(libraryItemView("nail_packs/x.zip"))).toBe(NAIL_PACK_CONTENTS);
    // 锻成钉（含 skills/*/nail_pack.zip）→ 标准化 nail 包结构，而非认知原子论
    const forgedZip = assetContents(
      libraryItemView("skills/f8879e2c-377c-4ac0-badc-a2232f5be44d/nail_pack.zip"),
    );
    expect(forgedZip).toBe(NAIL_STANDARD_CONTENTS);
    // 内容物现为字典 key（catalog 命名空间）；认知原子论 key 仅在 NAIL_PACK_CONTENTS。
    expect(forgedZip).not.toContain(NAIL_PACK_CONTENTS[0]);
    const forged = assetContents(libraryItemView("skills/ppt.tar.gz"));
    expect(forged).toBe(NAIL_STANDARD_CONTENTS);
    expect(forged).not.toContain(NAIL_PACK_CONTENTS[0]);
    // 标准化结构 4 条（SKILL.md/AGENTS.md/README.md/manifest.json，NailForge §11.1）
    expect(forged).toHaveLength(4);
    expect(forged).toEqual([
      "catalog.nailStandardContents1",
      "catalog.nailStandardContents2",
      "catalog.nailStandardContents3",
      "catalog.nailStandardContents4",
    ]);
  });
});
