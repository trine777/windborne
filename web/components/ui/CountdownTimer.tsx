/**
 * 倒计时（收银台）：mm:ss 等宽（--ws-font-mono ✅裁决 C）；<60s 转 --ws-warning（UX §1.6）；
 * 归零回调恰好一次（本地归零只做防护遮罩，不做状态翻转——INTERACTION §3.2）。
 */
"use client";

import { useEffect, useRef, useState } from "react";

function remainingSec(expiresAt: string): number {
  const t = new Date(expiresAt).getTime();
  if (Number.isNaN(t)) return 0;
  return Math.max(0, Math.floor((t - Date.now()) / 1000));
}

export function CountdownTimer({
  expiresAt,
  onZero,
  className = "",
}: {
  expiresAt: string;
  onZero?: () => void;
  className?: string;
}) {
  const [sec, setSec] = useState(() => remainingSec(expiresAt));
  const firedRef = useRef(false);

  useEffect(() => {
    firedRef.current = false;
    setSec(remainingSec(expiresAt));
    const timer = setInterval(() => {
      setSec(remainingSec(expiresAt));
    }, 500);
    return () => clearInterval(timer);
  }, [expiresAt]);

  useEffect(() => {
    if (sec === 0 && !firedRef.current) {
      firedRef.current = true;
      onZero?.();
    }
  }, [sec, onZero]);

  const mm = String(Math.floor(sec / 60)).padStart(2, "0");
  const ss = String(sec % 60).padStart(2, "0");
  const warning = sec > 0 && sec < 60;

  return (
    <span
      className={`ws-mono ${className}`}
      style={{ color: warning ? "var(--ws-warning)" : "var(--ws-ink)" }}
    >
      {mm}:{ss}
    </span>
  );
}
