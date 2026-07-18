/**
 * apiFetch 统一包装（FRONTEND_TECH_DESIGN §4；INTERACTION_SPEC §0.1 单飞行轮换重放）。
 * - 自动注入 `Authorization: Bearer <access>`（auth store 读取）+ `Content-Type: application/json`
 * - 非 2xx 解析 `{error:{code,message,detail}}` → 抛 ApiError{code, http, message, detail}
 * - 202 不是错误：按正常返回处理，由交互层决定轮询
 * - 幂等键：调用方传 idempotencyKey → `Idempotency-Key` 头
 * - 401 → refreshOnce() 单飞行轮换 → 重放恰好一次（_replayed 标记，绝不二次轮换）
 */
import { useAuthStore } from "@/lib/auth/store";
import {
  dropSession,
  purgeSessionAndGoHome,
  redirectToLogin,
  refreshOnce,
} from "@/lib/auth/refresh";
import { toast } from "@/lib/toast";
import { translateDocument } from "@/lib/i18n/translate";
import type { ApiErrorBody } from "./types";

/** 同源（SECURITY_DESIGN S5）：客户端永远走相对路径；dev 由 next.config rewrites 代理到 gateway */
export const API_BASE = "";

export class ApiError extends Error {
  readonly code: string;
  readonly http: number;
  readonly detail?: unknown;
  /** 429/202 等响应的 Retry-After（秒），有则带出 */
  readonly retryAfterSec?: number;

  constructor(
    code: string,
    http: number,
    message: string,
    detail?: unknown,
    retryAfterSec?: number,
  ) {
    super(message);
    this.name = "ApiError";
    this.code = code;
    this.http = http;
    this.detail = detail;
    this.retryAfterSec = retryAfterSec;
  }
}

export function isApiError(e: unknown): e is ApiError {
  return e instanceof ApiError;
}

/**
 * 401 拦截白名单（INTERACTION §0.1-3，防自循环）：这些公开端点的 401 = AuthFailed 业务分支，
 * 直接以 ApiError 抛给调用方，不触发轮换。
 */
const AUTH_WHITELIST: RegExp[] = [
  /^\/v1\/auth\/refresh$/,
  /^\/v1\/auth\/login\//,
  /^\/v1\/auth\/register$/,
  /^\/v1\/auth\/email\/verification\/start$/,
  /^\/v1\/auth\/logout$/,
  /^\/v1\/auth\/password\/reset$/, // ✅裁决 M5
];

function isWhitelisted(path: string): boolean {
  return AUTH_WHITELIST.some((r) => r.test(path));
}

export interface ApiFetchOptions {
  method?: string;
  body?: unknown;
  /** multipart 上传（附件 forge-0008 §A）：传 FormData 时不设 Content-Type，由浏览器带 boundary */
  formData?: FormData;
  idempotencyKey?: string;
  signal?: AbortSignal;
  /** 内部标记：401 重放恰好一次（INTERACTION §0.1 硬规则 2） */
  _replayed?: boolean;
}

function parseRetryAfter(v: string | null): number | undefined {
  if (!v) return undefined;
  const n = parseInt(v, 10);
  return Number.isFinite(n) && n >= 0 ? n : undefined;
}

export async function toApiError(res: Response): Promise<ApiError> {
  const retryAfterSec = parseRetryAfter(res.headers.get("Retry-After"));
  let body: ApiErrorBody | null = null;
  try {
    body = (await res.clone().json()) as ApiErrorBody;
  } catch {
    body = null; // 解析失败 → 本地合成码
  }
  const code =
    body?.error?.code ?? (res.status === 429 ? "RateLimited" : "InternalError");
  const message = body?.error?.message ?? `HTTP ${res.status}`;
  return new ApiError(code, res.status, message, body?.error?.detail, retryAfterSec);
}

/**
 * 低层封装：完成 Bearer 注入 + 401 单飞行轮换重放，返回原始 Response。
 * 供需要读 status/Retry-After 的调用方（useAssetDownload 7 态 hook 等）使用。
 */
export async function apiFetchRaw(
  path: string,
  opts: ApiFetchOptions = {},
): Promise<Response> {
  const { method = "GET", body, formData, idempotencyKey, signal, _replayed = false } = opts;

  const headers: Record<string, string> = { Accept: "application/json" };
  const access = useAuthStore.getState().access;
  if (access) headers.Authorization = `Bearer ${access}`;
  // multipart：不手设 Content-Type（浏览器自动带 multipart boundary）
  if (body !== undefined && formData === undefined) {
    headers["Content-Type"] = "application/json";
  }
  if (idempotencyKey) headers["Idempotency-Key"] = idempotencyKey;

  let res: Response;
  try {
    res = await fetch(`${API_BASE}${path}`, {
      method,
      headers,
      body:
        formData !== undefined
          ? formData
          : body !== undefined
            ? JSON.stringify(body)
            : undefined,
      signal,
    });
  } catch (cause) {
    if (signal?.aborted) throw cause;
    // 网络错误（fetch 失败/超时，无响应体）→ 本地合成码，文案 = UX §5.2 #15
    throw new ApiError("NetworkError", 0, "network error", cause);
  }

  if (res.status === 401 && !isWhitelisted(path)) {
    if (_replayed) {
      // 重放后仍 401 → 视同 refresh 失败路径，绝不二次轮换（§0.1）
      dropSession();
      redirectToLogin();
      throw await toApiError(res);
    }
    const jwt = await refreshOnce(); // 模块级单飞行，并发请求共享同一次轮换
    if (!jwt) {
      redirectToLogin();
      throw await toApiError(res);
    }
    return apiFetchRaw(path, { ...opts, _replayed: true }); // 重放恰好一次
  }

  return res;
}

export async function apiFetch<T>(
  path: string,
  opts: ApiFetchOptions = {},
): Promise<T> {
  const res = await apiFetchRaw(path, opts);

  if (res.ok) {
    // 202 含于 ok 区间：/v1/forge 受理、/v1/assets/:ref/download DownloadPending 均按正常返回
    if (res.status === 204) return undefined as T;
    return (await res.json()) as T;
  }

  const err = await toApiError(res);

  // §0.1-5 全局兜底：任意响应出现 AccountSuspended → toast + 登出清理 → 跳 /
  if (err.code === "AccountSuspended") {
    toast("error", translateDocument("errors.AccountSuspended"));
    const hasSession =
      useAuthStore.getState().access !== null ||
      (typeof window !== "undefined" &&
        window.localStorage.getItem("wb_refresh") !== null);
    if (hasSession) purgeSessionAndGoHome();
  }

  throw err;
}
