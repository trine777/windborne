/** AssetGone remains terminal for polling, but a restored object is retryable. */
import type { ReactNode } from "react";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { LocaleProvider } from "@/lib/i18n/provider";
import { en } from "@/lib/i18n/dictionaries";
import LibraryPage from "@/app/(app)/library/page";
import AssetDetailPage from "@/app/(app)/library/[ref]/page";

const assetRef = "nail_packs/workshop-theory-pack-v1.tar.gz";
const trigger = vi.fn();

vi.mock("next/navigation", () => ({
  useParams: () => ({ ref: encodeURIComponent(assetRef) }),
}));

vi.mock("@/components/download/useAssetDownload", () => ({
  useAssetDownload: () => ({ state: { phase: "gone" }, trigger, retry: trigger }),
}));

vi.mock("@/components/ui/InfiniteSentinel", () => ({
  InfiniteSentinel: () => null,
}));

vi.mock("@/lib/api/endpoints/assets", () => ({
  listLibrary: vi.fn(async () => ({
    items: [{ asset_ref: assetRef, granted_at: "2026-07-17T09:26:19Z" }],
  })),
  getAssetDetail: vi.fn(async () => ({
    asset_ref: assetRef,
    title: "Cognitive atomism document bundle",
    tags: [],
    granted_at: "2026-07-17T09:26:19Z",
  })),
  removeLibraryAsset: vi.fn(),
}));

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

async function expectManualRetry() {
  const button = await screen.findByRole("button", { name: en.catalog.download });
  expect((button as HTMLButtonElement).disabled).toBe(false);
  fireEvent.click(button);
  expect(trigger).toHaveBeenCalledTimes(1);
}

describe("restored asset download", () => {
  beforeEach(() => trigger.mockClear());
  afterEach(() => cleanup());

  it("keeps the library-row AssetGone button enabled for manual retry", async () => {
    render(wrap(<LibraryPage />));
    await expectManualRetry();
  });

  it("keeps the detail-page AssetGone button enabled for manual retry", async () => {
    render(wrap(<AssetDetailPage />));
    await waitFor(() => expect(screen.queryByText("Cognitive atomism document bundle")).toBeTruthy());
    await expectManualRetry();
  });
});
