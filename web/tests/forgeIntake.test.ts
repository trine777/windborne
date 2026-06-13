/**
 * forge-0008 §A/§B 前端端点契约：
 * - uploadForgeAttachment 走 multipart（FormData，不手设 Content-Type）
 * - answerForgeClarify 走 JSON，命中 /v1/forge/:id/clarify
 */
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  answerForgeClarify,
  uploadForgeAttachment,
} from "@/lib/api/endpoints/forge";
import { useAuthStore } from "@/lib/auth/store";

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

describe("forge intake 端点契约", () => {
  beforeEach(() => {
    useAuthStore.setState({ access: "test-token" });
  });
  afterEach(() => {
    vi.restoreAllMocks();
    useAuthStore.setState({ access: null });
  });

  it("uploadForgeAttachment 发送 multipart FormData（无手设 Content-Type），带 draft_id", async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValue(
        jsonResponse({ draft_id: "d-1", attachment: { id: "a-1" } }, 201),
      );
    vi.stubGlobal("fetch", fetchMock);

    const file = new File(["hello ore"], "notes.md", { type: "text/markdown" });
    const res = await uploadForgeAttachment(file, "d-1");
    expect(res.draft_id).toBe("d-1");

    const [url, init] = fetchMock.mock.calls[0];
    expect(url).toBe("/v1/forge/attachments");
    expect(init.method).toBe("POST");
    expect(init.body).toBeInstanceOf(FormData);
    // 关键：multipart 不能手设 Content-Type（浏览器要自带 boundary）
    expect(init.headers["Content-Type"]).toBeUndefined();
    expect(init.headers.Authorization).toBe("Bearer test-token");
    const form = init.body as FormData;
    expect(form.get("draft_id")).toBe("d-1");
    expect(form.get("file")).toBeInstanceOf(File);
  });

  it("answerForgeClarify 走 JSON 命中 /v1/forge/:id/clarify", async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValue(jsonResponse({ id: "forge-1", status: "queued" }));
    vi.stubGlobal("fetch", fetchMock);

    await answerForgeClarify("forge-1", { turn_id: "t-1", answer: "json" });

    const [url, init] = fetchMock.mock.calls[0];
    expect(url).toBe("/v1/forge/forge-1/clarify");
    expect(init.method).toBe("POST");
    expect(init.headers["Content-Type"]).toBe("application/json");
    expect(JSON.parse(init.body as string)).toEqual({
      turn_id: "t-1",
      answer: "json",
    });
  });
});
