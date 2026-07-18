/**
 * 商品页（UX §3.5，SSG · 仅 nail_pack ✅裁决 M8——credits 充值在 /me/wallet 就地完成）。
 * 构建时拉 GET /v1/products/:id（服务端，需 NEXT_PUBLIC_API_BASE 绝对地址）；
 * 失败回退占位（FRONTEND §3：单用户站商品固定）。购买交互在 BuyClient（客户端）。
 */
import Link from "next/link";
import type { Product } from "@/lib/api/types";
import { NAIL_PACK_CONTENTS, NAIL_PACK_POSITIONING } from "@/lib/catalog";
import { getServerT } from "@/lib/i18n/server";
import { BuyClient } from "./buy-client";

async function fetchProduct(productId: string): Promise<Product | null> {
  // Server-side fetches use the private Compose DNS name. The public base is
  // retained only as an explicit deployment override; an empty browser base
  // must not turn the production catalogue into a purchasable placeholder.
  const base =
    process.env.INTERNAL_API_BASE ??
    process.env.NEXT_PUBLIC_API_BASE ??
    "http://gateway:8080";
  try {
    const res = await fetch(
      `${base}/v1/products/${encodeURIComponent(productId)}`,
		{ cache: "no-store" },
    );
    if (!res.ok) return null; // ErrNotFound / ProductDelisted → 回退占位
    return (await res.json()) as Product;
  } catch {
    return null;
  }
}

export default async function BuyPage({
  params,
}: {
  params: Promise<{ productId: string }>;
}) {
  const { productId } = await params;
  const product = await fetchProduct(productId);
  const { t } = await getServerT();

  return (
    <div className="ws-fade-up mx-auto min-h-screen max-w-[640px] px-6 py-8">
      <Link
        href="/"
        className="text-sm text-[var(--ws-ink-soft)] hover:text-[var(--ws-ink)]"
      >
        {t("catalog.back")}
      </Link>

      <h1 className="mt-6 text-2xl">{t("catalog.packTitle")}</h1>
      {product ? (
        <p className="ws-mono mt-2 text-[32px] leading-[1.2]">
          ¥{product.price}
        </p>
      ) : (
        <p className="mt-2 text-base text-[var(--ws-ink-soft)]">
          {t("catalog.packPending")}
        </p>
      )}
      <p className="mt-1 text-sm text-[var(--ws-ink-soft)]">
        {t(NAIL_PACK_POSITIONING)}
      </p>
      <p className="mt-1 text-xs text-[var(--ws-ink-soft)]">
        {t("catalog.buyTerms")}
      </p>

      {/* 内容物清单（catalog 单源 NAIL_PACK_CONTENTS——与资产库共用；
          IP 边界：theory_formal/ 与 warehouse/ 均不入包——PRICING §5；
          ✅站主澄清 2026-06-12: 包 = 独立工坊理论，一次性买断内容商品 */}
      <div className="mt-6 rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-4">
        <h2 className="mb-3 text-base">{t("catalog.contentsTitle")}</h2>
        <ul className="ws-mono flex flex-col gap-1 text-sm text-[var(--ws-ink-soft)]">
          {NAIL_PACK_CONTENTS.map((line) => (
            <li key={line}>{t(line)}</li>
          ))}
        </ul>
        {product?.grant_spec !== undefined && product?.grant_spec !== null ? (
          <details className="mt-3 border-t border-[var(--ws-line)] pt-3">
            <summary className="cursor-pointer text-xs text-[var(--ws-ink-soft)]">
              {t("catalog.manifestPreview")}
            </summary>
            <pre className="ws-mono mt-2 overflow-x-auto text-xs text-[var(--ws-ink-faint)]">
              {JSON.stringify(product.grant_spec, null, 2)}
            </pre>
          </details>
        ) : null}
      </div>

      <BuyClient productId={productId} product={product} />
    </div>
  );
}
