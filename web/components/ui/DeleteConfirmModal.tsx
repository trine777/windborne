/**
 * 破坏性删除确认弹窗（站主裁决「输入删除确认」）：行内「删除」按钮 → 打开本弹窗 →
 * 用户必须在输入框手输 confirmWord（默认取当前语言的确认词）才解锁确认按钮（input.trim() 精确
 * 等于 confirmWord 才 enable，否则禁用）。这是破坏性操作的摩擦设计。
 *
 * 软删·可恢复（决策1/2）：删除只从列表移除，对象存储/权益记录保留，误删可联系站主恢复。
 * 弹窗对被删对象给可恢复说明；付费资产额外提示（warning）权益仍保留。
 */
"use client";

import * as React from "react";
import { Button } from "@/components/ui/Button";
import { Modal } from "@/components/ui/Modal";
import { useT } from "@/lib/i18n/provider";

export interface DeleteConfirmModalProps {
  /** 弹窗标题（如「删除技能」「从资产库移除」） */
  title: string;
  /** 被删对象名（高亮展示，提示用户删的是什么） */
  itemLabel: string;
  /** 解锁确认按钮所需手输词；缺省时使用当前语言的 misc.deleteConfirmWord */
  confirmWord?: string;
  /** 付费资产等额外提示文案（如「这是你购买的资产，移除后权益仍保留」） */
  warning?: string;
  /** 确认删除回调（mutation 触发处） */
  onConfirm: () => void;
  onClose: () => void;
  /** 删除在途：锁住输入/按钮/关闭 */
  busy?: boolean;
}

const inputClass =
  "w-full rounded-[var(--ws-radius-sm)] border border-[var(--ws-line)] bg-[var(--ws-paper)] px-3 py-2 text-sm focus:border-[var(--ws-accent)] focus:outline-none";

export function DeleteConfirmModal({
  title,
  itemLabel,
  confirmWord,
  warning,
  onConfirm,
  onClose,
  busy = false,
}: DeleteConfirmModalProps) {
  const t = useT();
  const requiredWord = confirmWord ?? t("misc.deleteConfirmWord");
  const [typed, setTyped] = React.useState("");
  // 精确匹配：input.trim() === 当前语言确认词才解锁。
  const unlocked = typed.trim() === requiredWord;
  // 问句模板含 {item} 占位：用哨兵 token 在占位处切开，让对象名以 font-medium 高亮渲染。
  const ITEM_SENTINEL = "\u0000";
  const [questionBefore, questionAfter = ""] = t("misc.deleteConfirmQuestion", {
    item: ITEM_SENTINEL,
  }).split(ITEM_SENTINEL);

  return (
    <Modal open title={title} onClose={onClose} busy={busy}>
      <form
        className="flex flex-col gap-3"
        onSubmit={(e) => {
          e.preventDefault();
          if (unlocked && !busy) onConfirm();
        }}
      >
        <p className="text-sm text-[var(--ws-ink)]">
          {questionBefore}
          <span className="font-medium">{itemLabel}</span>
          {questionAfter}
        </p>
        <p className="text-xs text-[var(--ws-ink-soft)]">
          {t("misc.deleteConfirmSoftNote")}
        </p>
        {warning ? (
          <p
            className="rounded-[var(--ws-radius-sm)] border px-3 py-2 text-xs"
            style={{
              color: "var(--ws-warning)",
              borderColor: "var(--ws-warning)",
            }}
          >
            {warning}
          </p>
        ) : null}
        <label className="flex flex-col gap-1">
          <span className="text-xs text-[var(--ws-ink-soft)]">
            {t("misc.deleteConfirmTypePrompt", { word: requiredWord })}
          </span>
          <input
            className={inputClass}
            value={typed}
            autoFocus
            onChange={(e) => setTyped(e.target.value)}
            placeholder={requiredWord}
            aria-label={t("misc.deleteConfirmTypeAria", { word: requiredWord })}
            disabled={busy}
          />
        </label>
        <div className="flex justify-end gap-2">
          <Button type="button" variant="ghost" onClick={onClose} disabled={busy}>
            {t("common.cancel")}
          </Button>
          {/* 危险色确认按钮：input 非当前确认词时禁用（摩擦设计核心） */}
          <Button type="submit" variant="danger" loading={busy} disabled={!unlocked}>
            {t("misc.deleteConfirmButton")}
          </Button>
        </div>
      </form>
    </Modal>
  );
}
