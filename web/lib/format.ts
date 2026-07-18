/**
 * 展示格式化小工具。等宽数字纪律见 UX §1.2：数字一律 --ws-font-mono 或 tabular-nums。
 */
import { localeTags, type Locale } from "@/lib/i18n/config";

function integer(value: number, locale: Locale, minimumIntegerDigits = 1): string {
  return new Intl.NumberFormat(localeTags[locale], {
    maximumFractionDigits: 0,
    minimumIntegerDigits,
    useGrouping: false,
  }).format(value);
}

/** credits 展示：fen 值按 c 原样展示（UX §2.1） */
export function formatCredits(n: number, locale: Locale = "en"): string {
  return `${new Intl.NumberFormat(localeTags[locale]).format(n)}c`;
}

/** credits → ¥（PRICING：¥1 = 100c；hover tooltip 换算） */
export function creditsToYuan(n: number): string {
  return `¥${(n / 100).toFixed(2)}`;
}

/** credits 变动值 → 人民币主显示；credits 仅保留在 title/明细辅助信息中。 */
export function formatDeltaYuan(delta: number): string {
  const sign = delta >= 0 ? "+" : "−";
  return `${sign}¥${(Math.abs(delta) / 100).toFixed(2)}`;
}

/**
 * 炉次短码：`…` + 末 8 位（✅验收 R1-1 修订：uuid_v7 前缀为时间戳高位，同日炉次前 8 位
 * 几乎相同不可辨；末位为随机段。F6：前缀省略号示意「这是长 id 的尾段」）。
 */
export function shortId(id: string, len = 8): string {
  return id.length > len ? `…${id.slice(-len)}` : id;
}

/** 截断展示（asset_ref / order_no 等等宽截断） */
export function truncateRef(ref: string, len = 12): string {
  return ref.length > len ? `${ref.slice(0, len)}…` : ref;
}

/**
 * 简易相对时间（历史炉次卡片）。文案经 t() 取词（misc 命名空间）：
 * t = i18n 取词函数（支持 {min}/{hours} 插值）；超 24h 回落纯数字日期（MM-DD，无需译）。
 */
export function relativeTime(
  iso: string,
  t: (path: string, vars?: Record<string, string | number>) => string,
  locale: Locale = "en",
): string {
  const ms = new Date(iso).getTime();
  if (Number.isNaN(ms)) return iso;
  const diff = Date.now() - ms;
  const min = Math.floor(diff / 60_000);
  if (min < 1) return t("misc.timeJustNow");
  if (min < 60) return t("misc.timeMinutesAgo", { min });
  const hours = Math.floor(min / 60);
  if (hours < 24) return t("misc.timeHoursAgo", { hours });
  const days = Math.floor(hours / 24);
  if (days === 1) return t("misc.timeYesterday");
  const d = new Date(ms);
  return `${integer(d.getMonth() + 1, locale, 2)}-${integer(d.getDate(), locale, 2)}`;
}

/** 日期展示（YYYY-MM-DD） */
export function formatDate(iso: string, locale: Locale = "en"): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return `${integer(d.getFullYear(), locale, 4)}-${integer(d.getMonth() + 1, locale, 2)}-${integer(d.getDate(), locale, 2)}`;
}

/** 流水时间（MM-DD HH:mm） */
export function formatDateTime(iso: string, locale: Locale = "en"): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return `${integer(d.getMonth() + 1, locale, 2)}-${integer(d.getDate(), locale, 2)} ${integer(d.getHours(), locale, 2)}:${integer(d.getMinutes(), locale, 2)}`;
}

/**
 * ledger reason → 字典 key 词表（UX §3.9 账本词系；me 命名空间，渲染处 t()）。
 * R2 联调收口：wire enum 定稿 = recharge | forge_commit
 * （backend/internal/account/domain/account.go；首免与 release 不落 ledger 行）。
 * 键（reason）为 wire enum 逻辑值不动；其余键为前向兼容保留；未知值回落原值（渲染处 t() 兜底回显）。
 */
const LEDGER_REASON_TEXT: Record<string, string> = {
  forge_commit: "me.ledgerReasonForgeCommit",
  forge_commit_free: "me.ledgerReasonForgeCommitFree",
  recharge: "me.ledgerReasonRecharge",
  forge_release: "me.ledgerReasonForgeRelease",
  credit: "me.ledgerReasonCredit",
};

/** reason → 展示 key（未知值回落原值，由渲染处 t() 兜底回显） */
export function ledgerReasonText(reason: string): string {
  return LEDGER_REASON_TEXT[reason] ?? reason;
}

/** delta 符号展示（金额中性色，不渲染盈亏情绪——UX §1.6） */
export function formatDelta(delta: number, locale: Locale = "en"): string {
  const sign = delta >= 0 ? "+" : "−";
  return `${sign}${new Intl.NumberFormat(localeTags[locale]).format(Math.abs(delta))}c`;
}

/**
 * 人类可读字节数（资产内容物清单文件大小）：1024 进制（B/KB/MB），<1KB 整数 B，
 * 其余保留一位小数去尾零。负值/NaN 兜底原样 0 B。
 */
export function formatBytes(bytes: number, locale: Locale = "en"): string {
  if (!Number.isFinite(bytes) || bytes < 0) return "0 B";
  if (bytes < 1024) return `${bytes} B`;
  const units = ["KB", "MB", "GB"];
  let value = bytes / 1024;
  let unit = 0;
  while (value >= 1024 && unit < units.length - 1) {
    value /= 1024;
    unit++;
  }
  const rounded = value < 10 ? value.toFixed(1) : value.toFixed(0);
  const localized = new Intl.NumberFormat(localeTags[locale], {
    maximumFractionDigits: value < 10 ? 1 : 0,
  }).format(Number(rounded));
  return `${localized} ${units[unit]}`;
}

/** sha256 截断展示（内容物清单：前 12 位 + 省略号；完整值供复制） */
export function shortHash(hash: string, len = 12): string {
  return hash.length > len ? `${hash.slice(0, len)}…` : hash;
}
