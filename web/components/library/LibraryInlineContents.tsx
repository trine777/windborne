/**
 * 资产库列表行内「内容物清单」：展开时懒加载 /me/library/detail 取 manifest.files[]，
 * 与详情页 AssetContents 同源，避免列表 API 不含 manifest 时只能走 catalog 兜底。
 */
"use client";

import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { getAssetDetail } from "@/lib/api/endpoints/assets";
import type { LibraryItemView } from "@/lib/catalog";
import { qk } from "@/lib/query/keys";
import { AssetContents } from "@/components/library/AssetContents";
import { useT } from "@/lib/i18n/provider";

export function LibraryInlineContents({
  assetRef,
  fallbackView,
}: {
  assetRef: string;
  fallbackView: LibraryItemView;
}) {
  const t = useT();
  const [open, setOpen] = useState(false);
  const q = useQuery({
    queryKey: qk.assetDetail(assetRef),
    queryFn: () => getAssetDetail(assetRef),
    enabled: open,
    staleTime: 60_000,
  });

  return (
    <details
      className="text-xs"
      onToggle={(e) => setOpen(e.currentTarget.open)}
    >
      <summary className="cursor-pointer text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]">
        {t("catalog.contentsListTitle")}
      </summary>
      {open ? (
        q.isLoading ? (
          <p className="mt-1 text-[var(--ws-ink-faint)]">{t("catalog.loadingContents")}</p>
        ) : (
          <AssetContents
            compact
            manifestFiles={q.data?.manifest?.files}
            fallbackView={fallbackView}
          />
        )
      ) : null}
    </details>
  );
}
