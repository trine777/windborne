import type { Metadata } from "next";
import "./globals.css";
import { Providers } from "./providers";

export const metadata: Metadata = {
  title: "windborne — 把你的意图，锻成可执行的技能",
  description:
    "自然语言进 → AI 编程工具产物出 · 分钟级深度锻造。注册即得 1 次免费锻造。",
};

export default function RootLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <html lang="zh-CN">
      <body className="min-h-screen antialiased">
        <Providers>{children}</Providers>
      </body>
    </html>
  );
}
