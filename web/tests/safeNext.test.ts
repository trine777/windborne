import { describe, expect, it } from "vitest";
import { safeNext } from "@/lib/auth/safe-next";

describe("safeNext", () => {
  it.each([
    [null, "/forge"],
    ["", "/forge"],
    ["javascript:alert(1)", "/forge"],
    ["//evil.example/path", "/forge"],
    ["/%2f%2fevil.example", "/forge"],
    ["/\\evil.example", "/forge"],
    ["/%5cevil.example", "/forge"],
    ["/ok%00bad", "/forge"],
  ])("rejects unsafe target %s", (input, want) => {
    expect(safeNext(input)).toBe(want);
  });

  it.each(["/forge", "/me/orders?from=pay", "/library/item#files"])(
    "keeps local target %s",
    (target) => expect(safeNext(target)).toBe(target),
  );
});
