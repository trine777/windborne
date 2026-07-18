import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { cleanup, render, waitFor } from "@testing-library/react";
import { SessionBootstrap } from "@/components/auth/SessionBootstrap";
import { useAuthStore, WB_REFRESH_KEY } from "@/lib/auth/store";

describe("global session bootstrap", () => {
  beforeEach(() => {
    vi.unstubAllGlobals();
    window.localStorage.clear();
    useAuthStore.setState({ access: null, status: "unknown" });
  });

  afterEach(() => cleanup());

  it("restores an authenticated session even on a public route", async () => {
    window.localStorage.setItem(WB_REFRESH_KEY, "persisted-refresh");
    vi.stubGlobal(
      "fetch",
      vi.fn(async () =>
        new Response(JSON.stringify({ jwt: "restored-jwt", refresh: "rotated-refresh" }), {
          status: 200,
          headers: { "Content-Type": "application/json" },
        }),
      ),
    );

    render(<SessionBootstrap />);

    await waitFor(() => expect(useAuthStore.getState().status).toBe("authed"));
    expect(useAuthStore.getState().access).toBe("restored-jwt");
    expect(window.localStorage.getItem(WB_REFRESH_KEY)).toBe("rotated-refresh");
  });

  it("keeps a persisted session on transient refresh failure", async () => {
    window.localStorage.setItem(WB_REFRESH_KEY, "still-valid-refresh");
    vi.stubGlobal("fetch", vi.fn(async () => new Response("unavailable", { status: 503 })));

    render(<SessionBootstrap />);

    await waitFor(() => expect(fetch).toHaveBeenCalledTimes(1));
    expect(useAuthStore.getState().status).toBe("unknown");
    expect(window.localStorage.getItem(WB_REFRESH_KEY)).toBe("still-valid-refresh");
  });
});
