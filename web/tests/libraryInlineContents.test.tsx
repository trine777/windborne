/**
 * 资产库列表行内「内容物清单」：展开懒加载 detail，优先 manifest.files[]。
 */
import { describe, expect, it, vi, beforeEach, afterEach } from "vitest";
import type { ReactNode } from "react";
import { render, screen, waitFor, fireEvent, cleanup } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { LibraryInlineContents } from "@/components/library/LibraryInlineContents";
import { libraryItemView, NAIL_PACK_CONTENTS } from "@/lib/catalog";
import { LocaleProvider } from "@/lib/i18n/provider";
import { en } from "@/lib/i18n/dictionaries";

// NAIL_PACK_CONTENTS[0] 现在是字典 key（"catalog.nailPackContents1"）；
// 组件经 t() 渲染英文文案，断言用字典源 en.catalog.* 取对应英文值。
const packLine0 =
  en.catalog[
    NAIL_PACK_CONTENTS[0].split(".")[1] as keyof typeof en.catalog
  ];

const ASSET_REF = "skills/f8879e2c-377c-4ac0-badc-a2232f5be44d/nail_pack.zip";

vi.mock("@/lib/api/endpoints/assets", () => ({
  getAssetDetail: vi.fn(),
}));

import { getAssetDetail } from "@/lib/api/endpoints/assets";

const mockedGetAssetDetail = vi.mocked(getAssetDetail);

function wrap(ui: ReactNode) {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  return (
    <LocaleProvider initialLocale="en">
      <QueryClientProvider client={client}>{ui}</QueryClientProvider>
    </LocaleProvider>
  );
}

describe("LibraryInlineContents 列表行内清单", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  afterEach(() => {
    cleanup();
  });

  it("展开后拉 detail：有 manifest.files[] 时显示 SKILL.md 等，非认知原子论兜底", async () => {
    mockedGetAssetDetail.mockResolvedValue({
      asset_ref: ASSET_REF,
      tags: [],
      granted_at: "2026-06-14T00:00:00Z",
      manifest: {
        files: [
          { path: "SKILL.md", bytes: 4096, sha256: "a".repeat(64) },
          { path: "AGENTS.md", bytes: 2048, sha256: "b".repeat(64) },
          { path: "README.md", bytes: 1024, sha256: "c".repeat(64) },
        ],
      },
    });

    render(
      wrap(
        <LibraryInlineContents
          assetRef={ASSET_REF}
          fallbackView={libraryItemView(ASSET_REF)}
        />,
      ),
    );

    fireEvent.click(screen.getByText(en.catalog.contentsListTitle));

    await waitFor(() => {
      expect(screen.getByText("SKILL.md")).toBeTruthy();
    });
    expect(screen.getByText("AGENTS.md")).toBeTruthy();
    expect(screen.getByText("README.md")).toBeTruthy();
    expect(screen.getByText(en.catalog.fileCount.replace("{n}", "3"))).toBeTruthy();
    expect(screen.queryByText(packLine0)).toBeNull();
    expect(mockedGetAssetDetail).toHaveBeenCalledWith(ASSET_REF);
  });

  it("锻成钉 fallbackView 不误判为成套包（无 manifest 时降级标准化结构）", async () => {
    mockedGetAssetDetail.mockResolvedValue({
      asset_ref: ASSET_REF,
      tags: [],
      granted_at: "2026-06-14T00:00:00Z",
    });

    render(
      wrap(
        <LibraryInlineContents
          assetRef={ASSET_REF}
          fallbackView={libraryItemView(ASSET_REF)}
        />,
      ),
    );

    fireEvent.click(screen.getByText(en.catalog.contentsListTitle));

    await waitFor(() => {
      expect(
        screen.getByText(
          (_, element) =>
            element?.tagName === "LI" &&
            Boolean(element.textContent?.includes(en.catalog.nailStandardContents1)),
        ),
      ).toBeTruthy();
    });
    // 不应出现成套包（认知原子论 = Cognitive-atom theory）文案
    expect(screen.queryByText(/Cognitive-atom theory/)).toBeNull();
  });
});
