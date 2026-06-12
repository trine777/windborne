/**
 * Landing（UX §3.1，SSG·价值阶梯叙事）：hero（全站唯一 Display 字号 + 唯一
 * 经纬网格底纹位，K3）+ 价值阶梯三卡 + 五域静态流程（navy 实心节点，K5）+ 页脚。
 * 价格事实 = PRICING_AND_BILLING §0/§1。文案主动管理时长预期（不写「秒出」）。
 */
import Link from "next/link";
import { buttonClasses } from "@/components/ui/Button";
import { NAIL_PACK_PRODUCT_ID } from "@/lib/catalog";
import { TIMELINE_NODES } from "@/lib/forge/timeline";
import { SITE_CONTACT_MAILTO } from "@/lib/site";

export default function LandingPage() {
  // 五域流程 = 六节点表去掉排队节点（节点 2-6），静态 navy 实心（UX §3.1 / K5）
  const flowNodes = TIMELINE_NODES.filter((n) => n.index >= 2);

  return (
    <div className="min-h-screen bg-[var(--ws-paper)]">
      {/* 顶栏（未登录态，UX §2.1）：导航项保留，右侧 Ghost 登录 + Primary CTA */}
      <header className="mx-auto flex h-14 max-w-[1080px] items-center justify-between px-6">
        <div className="flex items-center gap-8">
          <Link href="/" className="whitespace-nowrap text-base font-medium">
            ◆ windborne
          </Link>
          {/* ≤768px 收起导航项防溢出（范围闸：marketing 区无抽屉，仅折叠） */}
          <nav className="hidden gap-6 text-sm text-[var(--ws-ink-soft)] md:flex">
            <Link href="/forge" className="hover:text-[var(--ws-ink)]">
              锻造
            </Link>
            <Link href="/library" className="hover:text-[var(--ws-ink)]">
              资产库
            </Link>
          </nav>
        </div>
        <div className="flex items-center gap-3">
          <Link href="/login" className={buttonClasses("ghost")}>
            登录
          </Link>
          {/* <640px 收起头部 CTA 防溢出（hero 主 CTA 仍在首屏）；
              R1.5-F7 裁决：每屏一个 Primary 优先，顶栏 CTA 降为 Secondary，让位 hero */}
          <Link
            href="/register"
            className={buttonClasses("secondary", "hidden sm:inline-flex")}
          >
            免费锻造第一炉
          </Link>
        </div>
      </header>

      {/* hero：经纬网格底纹（全站唯一底纹位，K3 极淡使用）+ fadeUp 区块入场一次（K4） */}
      <section className="ws-grid-bg relative mx-auto max-w-[1080px] overflow-hidden px-6 py-24 text-center">
        <div className="ws-fade-up relative">
          <h1 className="text-[32px] leading-[1.2]">
            把你的意图，锻成可执行的技能
          </h1>
          <p className="mt-4 text-sm text-[var(--ws-ink-soft)]">
            自然语言进 → AI 编程工具产物出 · 分钟级深度锻造
          </p>
          <div className="mt-8">
            <Link href="/register" className={buttonClasses("primary")}>
              免费锻造第一炉 →
            </Link>
          </div>
          <p className="mt-3 text-xs text-[var(--ws-ink-faint)]">
            注册即得 1 次免费锻造，无需充值
          </p>
        </div>
      </section>

      {/* 价值阶梯三卡（自左向右升阶） */}
      <section className="mx-auto grid max-w-[1080px] grid-cols-1 gap-6 px-6 py-8 md:grid-cols-3">
        <div className="flex flex-col gap-2 rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-4 transition-colors hover:border-[var(--ws-navy)]">
          <h2 className="text-lg">第一炉</h2>
          <p className="ws-mono text-2xl">免费</p>
          <p className="text-sm text-[var(--ws-ink-soft)]">试试风向</p>
          <Link href="/forge" className={`${buttonClasses("secondary")} mt-auto`}>
            开始锻造
          </Link>
        </div>
        <div className="flex flex-col gap-2 rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-4 transition-colors hover:border-[var(--ws-navy)]">
          <h2 className="text-lg">¥5 / 锻</h2>
          <p className="text-sm text-[var(--ws-ink-soft)]">充值有折扣</p>
          <p className="ws-mono text-sm text-[var(--ws-ink-soft)]">
            600→8折 · 1000→6.5折
          </p>
          <Link
            href="/me/wallet"
            className={`${buttonClasses("secondary")} mt-auto`}
          >
            去充值
          </Link>
        </div>
        <div className="flex flex-col gap-2 rounded-[var(--ws-radius-md)] border border-[var(--ws-line)] bg-[var(--ws-paper-2)] p-4 transition-colors hover:border-[var(--ws-navy)]">
          <h2 className="text-lg">¥5000 成套包</h2>
          {/* ✅站主澄清 2026-06-11: 包内容物=认知原子论 md 文档集 */}
          <p className="text-sm text-[var(--ws-ink-soft)]">
            认知原子论成套文档（数份 md）
          </p>
          <Link
            href={`/buy/${NAIL_PACK_PRODUCT_ID}`}
            className={`${buttonClasses("secondary")} mt-auto`}
          >
            查看内容物
          </Link>
        </div>
      </section>

      {/* 锻造如何工作（五域静态流程，navy 实心节点，无动效，K5） */}
      <section className="mx-auto max-w-[1080px] px-6 py-12">
        <h2 className="mb-8 text-center text-lg">锻造如何工作</h2>
        {/* F1：dot 行与标签分层——connector 与 dot 同高行内垂直居中，连线穿过圆点圆心 */}
        <div className="mx-auto flex max-w-xl items-start">
          {flowNodes.map((node, i) => (
            <div key={node.id} className="flex flex-1 items-start">
              {i > 0 ? (
                <div className="flex h-2.5 flex-1 items-center" aria-hidden>
                  <div className="h-px w-full bg-[var(--ws-line)]" />
                </div>
              ) : null}
              <div className="flex flex-col items-center gap-2 px-1">
                <span
                  className="block h-2.5 w-2.5 rounded-full"
                  style={{ backgroundColor: "var(--ws-navy)" }}
                  aria-hidden
                />
                <span className="ws-kicker text-[var(--ws-ink-soft)]">
                  {node.label}
                </span>
              </div>
            </div>
          ))}
        </div>
        <p className="mt-6 text-center text-sm text-[var(--ws-ink-soft)]">
          「一次锻造通常需要几分钟——它在真的干活」
        </p>
      </section>

      {/* 底部 CTA（B1：CTA 跳注册） */}
      <section className="mx-auto max-w-[1080px] px-6 py-16 text-center">
        <div className="border-t border-[var(--ws-line)] pt-12">
          <h2 className="text-lg">先锻一炉，看看风向</h2>
          <p className="mt-2 text-sm text-[var(--ws-ink-soft)]">
            注册即得 1 次免费锻造，无需充值
          </p>
          <div className="mt-6">
            <Link href="/register" className={buttonClasses("primary")}>
              免费锻造第一炉 →
            </Link>
          </div>
        </div>
      </section>

      {/* 页脚（H1：联系邮箱 = mailto 真链接；「文档」无落地页已删） */}
      <footer className="mx-auto flex max-w-[1080px] items-center justify-center gap-4 px-6 py-10 text-xs text-[var(--ws-ink-faint)]">
        <a
          href={SITE_CONTACT_MAILTO}
          className="text-[var(--ws-accent)] hover:text-[var(--ws-accent-d)]"
        >
          联系邮箱
        </a>
        <span>·</span>
        <span>© windborne</span>
      </footer>
    </div>
  );
}
