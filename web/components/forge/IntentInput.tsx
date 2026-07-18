/**
 * intent_brief 大输入区（UX §3.3 / INTERACTION §2.1）：
 * - 上限 4000 字（api_spec §5 INTENT_MAX_CHARS=4000，按 Unicode code point 计）
 * - 右下角等宽计数器：>3600 转 --ws-warning，超限转 --ws-error 且提交禁用
 * - zod 前置校验（本地镜像 INTENT_REQUIRED / INTENT_TOO_LONG）
 */
"use client";

import { z } from "zod";
import { useLocale, useT } from "@/lib/i18n/provider";
import { localeTags } from "@/lib/i18n/config";

export const INTENT_MAX_CHARS = 4000;
export const INTENT_WARN_THRESHOLD = 3600;

/** Unicode code point 计数（INTERACTION §2.1） */
export function intentLength(s: string): number {
  return [...s].length;
}

/**
 * 本地镜像校验；错误文案 = UX §5.2 #13 子码定稿。
 * schema 在模块级、无 hook 上下文：message 存「字典 key」,由调用方（page.tsx）
 * 用 t(key) 解析后再展示。
 */
export const intentBriefSchema = z
  .string()
  .refine((v) => v.trim().length > 0, { message: "forge.intentRequired" })
  .refine((v) => intentLength(v) <= INTENT_MAX_CHARS, {
    message: "forge.intentTooLong",
  });

export function IntentInput({
  value,
  onChange,
  disabled = false,
  error,
}: {
  value: string;
  onChange: (v: string) => void;
  disabled?: boolean;
  error?: string | null;
}) {
  const t = useT();
  const { locale } = useLocale();
  const n = intentLength(value);
  const over = n > INTENT_MAX_CHARS;
  const warn = !over && n > INTENT_WARN_THRESHOLD;
  const counterColor = over
    ? "var(--ws-error)"
    : warn
      ? "var(--ws-warning)"
      : "var(--ws-ink-faint)";

  return (
    <div className="relative">
      <textarea
        className="ws-input min-h-[240px] resize-y pb-8"
        placeholder={t("forge.intentPlaceholder")}
        value={value}
        onChange={(e) => onChange(e.target.value)}
        disabled={disabled}
        aria-invalid={Boolean(error) || over}
        aria-label={t("forge.intentAria")}
        aria-describedby={error ? "intent-brief-error" : undefined}
      />
      <span
        className="ws-mono pointer-events-none absolute bottom-3 end-3 text-xs"
        style={{ color: counterColor }}
      >
        {n.toLocaleString(localeTags[locale])}/{INTENT_MAX_CHARS.toLocaleString(localeTags[locale])}
      </span>
      {error ? (
        <p
          id="intent-brief-error"
          className="mt-2 text-xs"
          style={{ color: "var(--ws-error)" }}
        >
          {error}
        </p>
      ) : null}
    </div>
  );
}
