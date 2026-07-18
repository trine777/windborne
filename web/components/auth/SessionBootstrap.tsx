"use client";

import { useEffect } from "react";
import { refreshOnce } from "@/lib/auth/refresh";
import { useAuthStore } from "@/lib/auth/store";

/**
 * Restores the in-memory access token on every route, including public pages.
 * Previously this lived only inside the authenticated app layout, so reloading
 * the landing page always looked logged out even when a valid refresh token
 * was still persisted.
 */
export function SessionBootstrap() {
  const status = useAuthStore((state) => state.status);

  useEffect(() => {
    if (status !== "unknown") return;
    const restore = () => {
      void refreshOnce();
    };
    restore();
    // If the first attempt failed at the network layer, refreshOnce deliberately
    // preserves the token and status=unknown. Retry when connectivity returns.
    window.addEventListener("online", restore);
    return () => window.removeEventListener("online", restore);
  }, [status]);

  return null;
}
