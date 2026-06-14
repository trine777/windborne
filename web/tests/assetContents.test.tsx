/**
 * 资产「内容物清单」真实逐文件清单渲染（站主要求 2026-06-14）：
 * - 有 manifest.files[] → 渲染真实 path/人类可读大小/sha256 截断（可复制）；
 * - 无 files[] → 优雅降级到 catalog 标准化结构描述（NAIL_STANDARD_CONTENTS）。
 * 另含 formatBytes / shortHash 纯函数边界。
 */
import { describe, expect, it } from "vitest";
import { render, screen } from "@testing-library/react";
import { AssetContents } from "@/components/library/AssetContents";
import { libraryItemView, NAIL_STANDARD_CONTENTS } from "@/lib/catalog";
import { formatBytes, shortHash } from "@/lib/format";

describe("formatBytes 人类可读字节", () => {
  it("分档与去尾零", () => {
    expect(formatBytes(0)).toBe("0 B");
    expect(formatBytes(512)).toBe("512 B");
    expect(formatBytes(1024)).toBe("1 KB");
    expect(formatBytes(1536)).toBe("1.5 KB");
    expect(formatBytes(1024 * 1024)).toBe("1 MB");
    expect(formatBytes(5 * 1024 * 1024 + 512 * 1024)).toBe("5.5 MB");
  });
  it("非法值兜底", () => {
    expect(formatBytes(-1)).toBe("0 B");
    expect(formatBytes(Number.NaN)).toBe("0 B");
  });
});

describe("shortHash sha256 截断", () => {
  it("超长截断加省略号，短值原样", () => {
    expect(shortHash("a".repeat(64))).toBe("aaaaaaaaaaaa…");
    expect(shortHash("abc")).toBe("abc");
  });
});

describe("AssetContents 内容物清单", () => {
  const forgedNail = libraryItemView(
    "skills/f8879e2c-377c-4ac0-badc-a2232f5be44d/nail_pack.zip",
  );

  it("锻成钉 nail_pack.zip 不误判 isNailPack", () => {
    expect(forgedNail.isNailPack).toBe(false);
  });

  it("有 manifest.files[]：渲染真实逐文件清单（路径+大小+sha256 截断）", () => {
    const files = [
      { path: "SKILL.md", bytes: 4096, sha256: "a".repeat(64) },
      { path: "AGENTS.md", bytes: 2048, sha256: "b".repeat(64) },
    ];
    const { container } = render(
      <AssetContents manifestFiles={files} fallbackView={forgedNail} />,
    );
    const text = container.textContent ?? "";
    expect(text).toContain("SKILL.md");
    expect(text).toContain("AGENTS.md");
    expect(text).toContain("4 KB");
    expect(text).toContain("2 KB");
    expect(text).toContain("2 个文件");
    // sha256 截断展示（前 12 位 + 省略号）
    expect(screen.getByText("aaaaaaaaaaaa…")).toBeTruthy();
    // 复制按钮带完整 sha256 的 title，便于复制
    const copyBtn = screen.getByLabelText("复制 SKILL.md 的 sha256");
    expect(copyBtn.getAttribute("title")).toBe("a".repeat(64));
    // 不应回落到标准化结构描述
    expect(text).not.toContain(NAIL_STANDARD_CONTENTS[0]);
  });

  it("无 files[]：优雅降级到标准化结构描述", () => {
    const { container } = render(
      <AssetContents manifestFiles={undefined} fallbackView={forgedNail} />,
    );
    const text = container.textContent ?? "";
    expect(text).toContain(NAIL_STANDARD_CONTENTS[0]);
    expect(text).not.toContain("个文件");
  });

  it("files[] 为空数组：同样降级（不报错）", () => {
    const { container } = render(
      <AssetContents manifestFiles={[]} fallbackView={forgedNail} />,
    );
    expect(container.textContent ?? "").toContain(NAIL_STANDARD_CONTENTS[0]);
  });
});
