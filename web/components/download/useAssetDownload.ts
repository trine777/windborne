/**
 * 买家下载 7 态 hook（INTERACTION_SPEC §4.1；状态机权威 = SYSTEM_DESIGN 水域 §3-4 / J2）。
 * - 手写 setTimeout 循环（非 Query，§0.4）：失焦不暂停（5min 封顶自带止损），卸载时 abort
 * - 202 DownloadPending 按 Retry-After 轮询；头缺省 → 本地指数 3,6,12,24,30,30…
 * - 总封顶 5min（300s）转 timeout
 * - 200 → window.location.assign(signed_url)（同窗导航触发浏览器下载，不开新页）
 * - 过期 URL 静默重签 = 重入 trigger 重调端点，无任何 UI 变化（无独立态）
 * - 401 由 apiFetchRaw 单飞行轮换重放透明处理（§0.1）
 */
"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { ApiError } from "@/lib/api/client";
import { requestAssetDownloadRaw } from "@/lib/api/endpoints/assets";
import type { SignedUrl } from "@/lib/api/types";
import { errorView } from "@/lib/errors";
import { useT } from "@/lib/i18n/provider";
import { toast } from "@/lib/toast";

export type DownloadState =
  | { phase: "idle" }
  | { phase: "requesting" } // 首调在途
  | { phase: "preparing"; retryAfterSec: number; elapsedSec: number } // 202 轮询中
  | { phase: "downloading" } // 已拿 signed_url，触发浏览器下载
  | { phase: "done"; expiresAt: string }
  | { phase: "denied" } // 403 AssetNotEntitled
  | { phase: "gone" } // 410 AssetGone（终态，不重试）
  | { phase: "unavailable"; nextRetryInSec: number } // 503 退避中
  | { phase: "timeout" }; // 5min 封顶

const TOTAL_CAP_SEC = 300; // 5min 封顶（J2 既定）
const DONE_REVERT_MS = 2_000; // done 2s 后自动回 idle 允许重下（UX §3.7）

function backoffSec(attempt: number): number {
  return Math.min(3 * 2 ** attempt, 30);
}

function elapsedSec(startedAt: number): number {
  return Math.floor((Date.now() - startedAt) / 1000);
}

export function useAssetDownload(assetRef: string): {
  state: DownloadState;
  /** idle/done/denied/gone/unavailable/timeout 态可（重）入 */
  trigger: () => void;
  /** === trigger（语义别名，错误态 CTA 用） */
  retry: () => void;
} {
  const t = useT();
  const [state, setState] = useState<DownloadState>({ phase: "idle" });
  const stateRef = useRef<DownloadState>(state);
  const abortRef = useRef<AbortController | null>(null);
  const timerRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  const set = useCallback((s: DownloadState) => {
    stateRef.current = s;
    setState(s);
  }, []);

  // 路由卸载：abort + 清定时器（§0.4）
  useEffect(() => {
    return () => {
      abortRef.current?.abort();
      if (timerRef.current) clearTimeout(timerRef.current);
    };
  }, []);

  const run = useCallback(
    async (startedAt: number, attempt: number, signal: AbortSignal) => {
      let res: Response;
      try {
        res = await requestAssetDownloadRaw(assetRef, signal);
      } catch {
        if (signal.aborted) return;
        // 网络层错：按退避重试（与 503 同型），封顶共用 5min 计时窗
        const ra = backoffSec(attempt);
        if (elapsedSec(startedAt) + ra > TOTAL_CAP_SEC) {
          set({ phase: "timeout" });
          return;
        }
        set({ phase: "unavailable", nextRetryInSec: ra });
        timerRef.current = setTimeout(
          () => void run(startedAt, attempt + 1, signal),
          ra * 1000,
        );
        return;
      }
      if (signal.aborted) return;

      if (res.status === 200) {
        const body = (await res.json()) as SignedUrl;
        set({ phase: "downloading" });
        window.location.assign(body.signed_url); // 同窗导航触发下载，不开新页
        set({ phase: "done", expiresAt: body.expires_at });
        timerRef.current = setTimeout(() => {
          if (stateRef.current.phase === "done") set({ phase: "idle" });
        }, DONE_REVERT_MS);
        return;
      }

      if (res.status === 202) {
        // code=DownloadPending（非错，grant 在途）：Retry-After 头优先，缺省本地指数
        const raHeader = res.headers.get("Retry-After");
        const parsed = raHeader ? parseInt(raHeader, 10) : NaN;
        const ra =
          Number.isFinite(parsed) && parsed > 0 ? parsed : backoffSec(attempt);
        if (elapsedSec(startedAt) + ra > TOTAL_CAP_SEC) {
          set({ phase: "timeout" });
          return;
        }
        set({
          phase: "preparing",
          retryAfterSec: ra,
          elapsedSec: elapsedSec(startedAt),
        });
        timerRef.current = setTimeout(
          () => void run(startedAt, attempt + 1, signal),
          ra * 1000,
        );
        return;
      }

      // 错误分支以 error.code 为真相（HTTP 仅载体）
      let code = "";
      try {
        const body = (await res.json()) as { error?: { code?: string } };
        code = body.error?.code ?? "";
      } catch {
        code = "";
      }

      if (code === "AssetNotEntitled" || res.status === 403) {
        set({ phase: "denied" });
        return;
      }
      if (code === "AssetGone" || res.status === 410) {
        set({ phase: "gone" }); // 终态，不渲染重试
        return;
      }
      if (code === "ObjectStoreUnavailable" || res.status === 503) {
        const ra = backoffSec(attempt);
        if (elapsedSec(startedAt) + ra > TOTAL_CAP_SEC) {
          set({ phase: "timeout" });
          return;
        }
        set({ phase: "unavailable", nextRetryInSec: ra });
        timerRef.current = setTimeout(
          () => void run(startedAt, attempt + 1, signal),
          ra * 1000,
        );
        return;
      }
      // 400 ValidationError 等工程面：通用错误 toast，回 idle
      const err = new ApiError(code || "InternalError", res.status, code);
      toast("error", errorView(err, t).message, { dedupeKey: `dl_${code}` });
      set({ phase: "idle" });
    },
    [assetRef, set, t],
  );

  const trigger = useCallback(() => {
    const p = stateRef.current.phase;
    // 在途态不可重入；其余（含 done——重入即静默重签）可
    if (p === "requesting" || p === "preparing" || p === "downloading") return;
    abortRef.current?.abort();
    if (timerRef.current) clearTimeout(timerRef.current);
    const ac = new AbortController();
    abortRef.current = ac;
    set({ phase: "requesting" });
    void run(Date.now(), 0, ac.signal); // 重置计时窗
  }, [run, set]);

  return { state, trigger, retry: trigger };
}
