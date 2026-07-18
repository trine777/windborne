import Image from "next/image";

export function BrandLogo({ className = "" }: { className?: string }) {
  return (
    <span
      className={`inline-flex items-center gap-2 whitespace-nowrap text-base font-medium text-[var(--ws-ink)] ${className}`}
    >
      <Image
        src="/brand/windborne-mark-64.png"
        width={24}
        height={24}
        alt=""
        aria-hidden
        priority
        className="h-6 w-6 shrink-0"
      />
      <span>windborne</span>
    </span>
  );
}
