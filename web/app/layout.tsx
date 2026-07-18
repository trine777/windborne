import type { Metadata } from "next";
import { cookies } from "next/headers";
import { Cairo } from "next/font/google";
import "./globals.css";
import { Providers } from "./providers";
import {
  dir,
  normalizeLocale,
  LOCALE_COOKIE,
  type Locale,
} from "@/lib/i18n/config";
import { ar, en, zh } from "@/lib/i18n/dictionaries";

// 阿拉伯语字体（含拉丁子集）。仅当主体字体缺阿语字形时按 fallback 生效（见 globals.css）。
const cairo = Cairo({
  subsets: ["arabic", "latin"],
  variable: "--font-arabic",
  display: "swap",
});

const dicts = { zh, ar, en } as const;

async function readLocale(): Promise<Locale> {
  // cookies() 在 Next 15 为 async；await 对 14 的同步返回也安全。
  const c = await cookies();
  return normalizeLocale(c.get(LOCALE_COOKIE)?.value);
}

export async function generateMetadata(): Promise<Metadata> {
  const locale = await readLocale();
  const d = dicts[locale].landing;
  return {
    title: d.metaTitle,
    description: d.metaDescription,
    icons: {
      icon: [
        {
          url: "/brand/windborne-mark-64.png",
          type: "image/png",
          sizes: "64x64",
        },
      ],
      apple: [
        {
          url: "/brand/windborne-mark-192.png",
          type: "image/png",
          sizes: "192x192",
        },
      ],
    },
  };
}

export default async function RootLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  const locale = await readLocale();
  return (
    <html lang={locale} dir={dir(locale)} className={cairo.variable}>
      <body className="min-h-screen antialiased">
        <Providers initialLocale={locale}>{children}</Providers>
      </body>
    </html>
  );
}
