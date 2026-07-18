/**
 * 登录注册布局（无鉴权，UX §3.2）：居中单卡，max-width 400px。
 */
import Link from "next/link";
import { BrandLogo } from "@/components/BrandLogo";

export default function AuthLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <main className="flex min-h-screen flex-col items-center justify-center gap-6 px-6 py-12">
      <Link href="/" className="text-base font-medium">
        <BrandLogo />
      </Link>
      {/* fadeUp 区块入场一次（K4；prefers-reduced-motion 全关） */}
      <div className="ws-fade-up w-full max-w-[400px]">{children}</div>
    </main>
  );
}
