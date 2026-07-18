/**
 * C2：ApiError 解析与 errorView 映射（ACCEPTANCE C2 / INTERACTION §0.2 / api_spec §0.1 O4）。
 * O4 闭集全码快照 + ValidationError 子码 + 429 限流 + 网络层兜底。
 */
import { describe, expect, it } from "vitest";
import { ApiError, toApiError } from "@/lib/api/client";
import {
  errorView,
  NETWORK_ERROR_MESSAGE_KEY,
  RATE_LIMITED_MESSAGE_KEY,
  validationSubCode,
} from "@/lib/errors";

/**
 * 测试用恒等取词：返回 key 路径本身（带 vars 渲染），便于断言「映射到哪个 key」，
 * 与具体文案（en/ar 命名空间）解耦——文案归 i18n 字典覆盖，这里只验分发逻辑。
 */
const t = (path: string, vars?: Record<string, string | number>): string => {
  if (!vars) return path;
  let s = path;
  for (const [k, v] of Object.entries(vars)) {
    s = s.replace(new RegExp(`\\{${k}\\}`, "g"), String(v));
  }
  return s;
};

/** O4 闭集（api_spec §0.1）code → 载体 HTTP */
const O4_CODES: Array<[string, number]> = [
  ["DownloadPending", 202],
  ["ValidationError", 400],
  ["AuthFailed", 401],
  ["NonceExpired", 401],
  ["ErrInsufficient", 402],
  ["AssetNotEntitled", 403],
  ["SkillNotOwned", 403],
  ["AccountSuspended", 403],
  ["ErrNotFound", 404],
  ["ProductDelisted", 404],
  ["IdentityConflict", 409],
  ["NonceReplay", 409],
  ["ForgeSessionClosed", 409],
  ["ClarifyTurnStale", 409],
  ["SkillNotForged", 409],
  ["Gone", 410],
  ["AssetGone", 410],
  ["ErrTokenBudgetExceeded", 422],
  ["ErrAmountMismatch", 422],
  ["TooManyActiveSessions", 429],
  ["ProviderUnavailable", 503],
  ["ForgeQueueSaturated", 503],
  ["ObjectStoreUnavailable", 503],
  ["ErrAmountSlotExhausted", 503],
  ["RecommendationUnavailable", 503],
];

describe("C2 errorView O4 全码映射", () => {
  it("O4 闭集全码 → {message, action} 快照", () => {
    const table = Object.fromEntries(
      O4_CODES.map(([code, http]) => [
        code,
        errorView(new ApiError(code, http, "wire message"), t),
      ]),
    );
    expect(table).toMatchSnapshot();
  });

  it("ValidationError 三子码（detail 字符串/对象两种 wire 形）", () => {
    const subs = ["INTENT_REQUIRED", "INTENT_TOO_LONG", "UPLOAD_NOT_SUPPORTED"];
    const asString = Object.fromEntries(
      subs.map((s) => [s, errorView(new ApiError("ValidationError", 400, "m", s), t)]),
    );
    const asObject = Object.fromEntries(
      subs.map((s) => [
        s,
        errorView(new ApiError("ValidationError", 400, "m", { code: s }), t),
      ]),
    );
    expect(asString).toEqual(asObject);
    expect(asString).toMatchSnapshot();
    // 无子码 → 通用文案 + none
    expect(errorView(new ApiError("ValidationError", 400, "m"), t)).toMatchObject({
      action: { kind: "none" },
    });
  });

  it("validationSubCode 防御式扫描（string / code / sub_code / reason / 未知）", () => {
    const e = (detail: unknown) => new ApiError("ValidationError", 400, "m", detail);
    expect(validationSubCode(e("INTENT_REQUIRED"))).toBe("INTENT_REQUIRED");
    expect(validationSubCode(e({ code: "INTENT_TOO_LONG" }))).toBe("INTENT_TOO_LONG");
    expect(validationSubCode(e({ sub_code: "UPLOAD_NOT_SUPPORTED" }))).toBe(
      "UPLOAD_NOT_SUPPORTED",
    );
    expect(validationSubCode(e({ reason: "INTENT_REQUIRED" }))).toBe("INTENT_REQUIRED");
    expect(validationSubCode(e({ other: "x" }))).toBeNull();
    expect(validationSubCode(e(undefined))).toBeNull();
  });

  it("429 gateway 限流：无业务 code；有 Retry-After 时带秒数", () => {
    const plain = errorView(new ApiError("RateLimited", 429, "m"), t);
    expect(plain.message).toBe(RATE_LIMITED_MESSAGE_KEY);
    expect(plain.action).toEqual({ kind: "none" });
    const withRa = errorView(new ApiError("RateLimited", 429, "m", undefined, 30), t);
    // 带 Retry-After → 走 rateLimitedSec key + {sec} 插值
    expect(withRa.message).toBe(t("errors.rateLimitedSec", { sec: 30 }));
    // 429 载体 + 表外 code → 同限流处理
    const unknown429 = errorView(new ApiError("SomethingElse", 429, "m"), t);
    expect(unknown429.message).toBe(RATE_LIMITED_MESSAGE_KEY);
  });

  it("网络层错 / 500 / 未知码 → #15 兜底 retry", () => {
    expect(errorView(new TypeError("fetch failed"), t)).toEqual({
      message: NETWORK_ERROR_MESSAGE_KEY,
      action: { kind: "retry", labelKey: "common.retry" },
    });
    expect(errorView(new ApiError("NetworkError", 0, "network error"), t).message).toBe(
      NETWORK_ERROR_MESSAGE_KEY,
    );
    expect(errorView(new ApiError("InternalError", 500, "boom"), t).message).toBe(
      NETWORK_ERROR_MESSAGE_KEY,
    );
    expect(errorView(new ApiError("TotallyUnknownCode", 418, "m"), t).message).toBe(
      NETWORK_ERROR_MESSAGE_KEY,
    );
  });

  it("toApiError：错误体解析 + Retry-After + 解析失败合成码", async () => {
    const res = new Response(
      JSON.stringify({ error: { code: "ForgeQueueSaturated", message: "满了", detail: { q: 9 } } }),
      { status: 503, headers: { "Retry-After": "12" } },
    );
    const e = await toApiError(res);
    expect(e).toMatchObject({
      code: "ForgeQueueSaturated",
      http: 503,
      message: "满了",
      detail: { q: 9 },
      retryAfterSec: 12,
    });

    const garbled = await toApiError(new Response("<html>bad gateway</html>", { status: 500 }));
    expect(garbled.code).toBe("InternalError");

    const bare429 = await toApiError(new Response("", { status: 429 }));
    expect(bare429.code).toBe("RateLimited");
  });
});
