/**
 * owner 下载 hook（INTERACTION_SPEC §4.2）：GET /me/skills/:id/download。
 * owner 永不 202（artifact_ref 在 engrave 已落定，无 grant 在途）——无 preparing/gone 态；
 * owner 用 404 而非 403 表达不存在（水域 6 态）。503 退避同 §4.1（封顶 5min）；
 * 过期 URL 静默重签 = 重入 trigger。
 */
"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { requestOwnerSkillDownloadRaw } from "@/lib/api/endpoints/skills";
import type { SignedUrl } from "@/lib/api/types";
import { NETWORK_ERROR_MESSAGE_KEY } from "@/lib/errors";
import { useT } from "@/lib/i18n/provider";
import { toast } from "@/lib/toast";

export type OwnerDownloadState =
  | { phase: "idle" }
  | { phase: "requesting" }
  | { phase: "downloading" }
  | { phase: "done"; expiresAt: string }
  | { phase: "notfound" } // 404 ErrNotFound
  | { phase: "denied" } // 403 SkillNotOwned（正常 UI 不可达，工程面）
  | { phase: "unavailable"; nextRetryInSec: number } // 503，退避同 §4.1
  | { phase: "timeout" };

const TOTAL_CAP_SEC = 300;
const DONE_REVERT_MS = 2_000;

function backoffSec(attempt: number): number {
  return Math.min(3 * 2 ** attempt, 30);
}

export function useOwnerSkillDownload(skillId: string): {
  state: OwnerDownloadState;
  trigger: () => void;
  retry: () => void;
} {
  const t = useT();
  const [state, setState] = useState<OwnerDownloadState>({ phase: "idle" });
  const stateRef = useRef<OwnerDownloadState>(state);
  const abortRef = useRef<AbortController | null>(null);
  const timerRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  const set = useCallback((s: OwnerDownloadState) => {
    stateRef.current = s;
    setState(s);
  }, []);

  useEffect(() => {
    return () => {
      abortRef.current?.abort();
      if (timerRef.current) clearTimeout(timerRef.current);
    };
  }, []);

  const run = useCallback(
    async (startedAt: number, attempt: number, signal: AbortSignal) => {
      const elapsed = () => Math.floor((Date.now() - startedAt) / 1000);
      let res: Response;
      try {
        res = await requestOwnerSkillDownloadRaw(skillId, signal);
      } catch {
        if (signal.aborted) return;
        const ra = backoffSec(attempt);
        if (elapsed() + ra > TOTAL_CAP_SEC) {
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
        window.location.assign(body.signed_url);
        set({ phase: "done", expiresAt: body.expires_at });
        timerRef.current = setTimeout(() => {
          if (stateRef.current.phase === "done") set({ phase: "idle" });
        }, DONE_REVERT_MS);
        return;
      }

      if (res.status === 404) {
        set({ phase: "notfound" }); // 「文件缺失，请联系站主」（UX §3.10）
        return;
      }
      if (res.status === 403) {
        // SkillNotOwned：正常 UI 不可达，出现即工程面（上报日志位）
        console.error("[owner-download] SkillNotOwned for skill", skillId);
        set({ phase: "denied" });
        return;
      }
      if (res.status === 503) {
        const ra = backoffSec(attempt);
        if (elapsed() + ra > TOTAL_CAP_SEC) {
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
      // owner 永不 202；其余皆工程面
      toast("error", t(NETWORK_ERROR_MESSAGE_KEY), { dedupeKey: "owner_dl" });
      set({ phase: "idle" });
    },
    [skillId, set, t],
  );

  const trigger = useCallback(() => {
    const p = stateRef.current.phase;
    if (p === "requesting" || p === "downloading") return;
    abortRef.current?.abort();
    if (timerRef.current) clearTimeout(timerRef.current);
    const ac = new AbortController();
    abortRef.current = ac;
    set({ phase: "requesting" });
    void run(Date.now(), 0, ac.signal);
  }, [run, set]);

  return { state, trigger, retry: trigger };
}
