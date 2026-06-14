/**
 * 展示格式化小工具。等宽数字纪律见 UX §1.2：数字一律 --ws-font-mono 或 tabular-nums。
 */

/** credits 展示：fen 值按 c 原样展示（UX §2.1） */
export function formatCredits(n: number): string {
  return `${n.toLocaleString("en-US")}c`;
}

/** credits → ¥（PRICING：¥1 = 100c；hover tooltip 换算） */
export function creditsToYuan(n: number): string {
  return `¥${(n / 100).toFixed(2)}`;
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

/** 简易相对时间（历史炉次卡片） */
export function relativeTime(iso: string): string {
  const t = new Date(iso).getTime();
  if (Number.isNaN(t)) return iso;
  const diff = Date.now() - t;
  const min = Math.floor(diff / 60_000);
  if (min < 1) return "刚刚";
  if (min < 60) return `${min} 分钟前`;
  const hours = Math.floor(min / 60);
  if (hours < 24) return `${hours} 小时前`;
  const days = Math.floor(hours / 24);
  if (days === 1) return "昨天";
  const d = new Date(t);
  return `${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
}

/** 日期展示（YYYY-MM-DD） */
export function formatDate(iso: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
}

/** 流水时间（MM-DD HH:mm） */
export function formatDateTime(iso: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return `${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")} ${String(d.getHours()).padStart(2, "0")}:${String(d.getMinutes()).padStart(2, "0")}`;
}

/**
 * ledger reason → 中文词表（UX §3.9 账本词系）。
 * R2 联调收口：wire enum 定稿 = recharge | forge_commit
 * （backend/internal/account/domain/account.go；首免与 release 不落 ledger 行）。
 * 其余键为前向兼容保留；未知值显示原值。
 */
const LEDGER_REASON_TEXT: Record<string, string> = {
  forge_commit: "锻造扣费",
  forge_commit_free: "首锻免费",
  recharge: "充值到账",
  forge_release: "锻造释放",
  credit: "充值到账",
};

export function ledgerReasonText(reason: string): string {
  return LEDGER_REASON_TEXT[reason] ?? reason;
}

/** delta 符号展示（金额中性色，不渲染盈亏情绪——UX §1.6） */
export function formatDelta(delta: number): string {
  const sign = delta >= 0 ? "+" : "−";
  return `${sign}${Math.abs(delta).toLocaleString("en-US")}c`;
}

/**
 * 人类可读字节数（资产内容物清单文件大小）：1024 进制（B/KB/MB），<1KB 整数 B，
 * 其余保留一位小数去尾零。负值/NaN 兜底原样 0 B。
 */
export function formatBytes(bytes: number): string {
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
  return `${rounded.replace(/\.0$/, "")} ${units[unit]}`;
}

/** sha256 截断展示（内容物清单：前 12 位 + 省略号；完整值供复制） */
export function shortHash(hash: string, len = 12): string {
  return hash.length > len ? `${hash.slice(0, len)}…` : hash;
}
