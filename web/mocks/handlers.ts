/**
 * MSW v2 handlers（ACCEPTANCE D1）：覆盖前端全部调用端点（lib/api/endpoints/* + lib/auth/refresh.ts）。
 * 形逐字来源 = docs/eng_spec/api_spec.md：
 *   - 错误体一律 {error:{code,message}}，错误码字面 = §0.1 O4 闭集
 *   - 分页 = §0.2 {items, cursor?}（cursor 不透明令牌）
 *   - 202 DownloadPending + Retry-After（§4）；202 forge 受理（§5）
 *   - pay_info 统一形 {pay_amount, qr?|checkout_link?, is_auto?, expires_at}（§2 ✅B1）
 * 场景分支/时间线推进见 ./scenarios.ts。
 */
import { delay, http, HttpResponse } from "msw";
import type { ForgeJobListItem, Order, OrderListItem, PayInfo } from "@/lib/api/types";
import { MOCK_ACCOUNT_ID, productsFixture, profileFixture, signedUrlFor } from "./fixtures";
import {
  dashboardView,
  forgeView,
  getScenario,
  mockStore,
  nextDownloadStep,
  nextSeq,
  orderStatus,
  walletView,
  type MockForgeJob,
  type MockOrder,
} from "./scenarios";

const LATENCY_MS = 150;
const MOCK_EMAIL_VERIFICATION_CODE = "123456";

// ---------------------------------------------------------------------------
// 工具
// ---------------------------------------------------------------------------

function err(code: string, message: string, status: number, detail?: unknown) {
  return HttpResponse.json(
    { error: { code, message, ...(detail !== undefined ? { detail } : {}) } },
    { status },
  );
}

function issueTokens() {
  const n = nextSeq();
  return {
    jwt: `mock_jwt_${n}_${Math.random().toString(36).slice(2, 8)}`,
    refresh: `mock_refresh_${n}_${Math.random().toString(36).slice(2, 8)}`,
  };
}

/** 受保护端点 Bearer 守卫；forceExpireOnce = 一次性 401（演示单飞行轮换） */
function authGuard(request: Request): Response | null {
  if (mockStore.forceExpireOnce) {
    mockStore.forceExpireOnce = false;
    return err("AuthFailed", "access token expired", 401);
  }
  const auth = request.headers.get("Authorization") ?? "";
  if (!/^Bearer mock_jwt_/.test(auth)) {
    return err("AuthFailed", "missing or invalid access token", 401);
  }
  return null;
}

/** §0.2 cursor 分页：cursor = base64("i:<offset>")，缺省 = 无下一页 */
function paginate<T>(all: T[], url: URL): { items: T[]; cursor?: string } {
  const limit = Math.min(
    Math.max(parseInt(url.searchParams.get("limit") ?? "20", 10) || 20, 1),
    100,
  );
  let offset = 0;
  const cur = url.searchParams.get("cursor");
  if (cur) {
    try {
      const decoded = atob(cur);
      if (decoded.startsWith("i:")) offset = parseInt(decoded.slice(2), 10) || 0;
    } catch {
      offset = 0;
    }
  }
  const items = all.slice(offset, offset + limit);
  const next = offset + limit;
  return next < all.length ? { items, cursor: btoa(`i:${next}`) } : { items };
}

/** 字符串金额 + 分差（CNY reallyPrice 错位演示，±0.09 内） */
function reallyPrice(amount: string, seq: number): string {
  const cents = Math.round(parseFloat(amount) * 100) + ((seq % 19) - 9);
  return (cents / 100).toFixed(2);
}

/**
 * 自填充值报价（镜像后端 shared/pricing；权威仍在后端）：阶梯折扣 + USDT 整数取整。
 * 返回 {amount_rmb, credits, discount_label, forge_times, usdt_amount} 或 {error}。
 */
function rechargeQuoteOrError(
  raw: string,
):
  | { amount_rmb: string; credits: number; discount_label: string; forge_times: number; usdt_amount: number }
  | { error: string } {
  const t = String(raw).trim();
  if (!/^\d+(\.\d{1,2})?$/.test(t)) return { error: "金额格式无效，请输入最多两位小数的数字" };
  const fen = Math.round(parseFloat(t) * 100);
  if (fen < 500) return { error: "充值金额最低 ¥5" };
  if (fen > 5_000_000) return { error: "单次充值金额超过上限 ¥50000" };
  // 阶梯：N>=1000 → 0.65（×20/13）；600<=N<1000 → 0.8（×5/4）；else 原价。
  let credits = fen;
  let label = "原价";
  if (fen >= 100_000) {
    credits = Math.floor((fen * 20) / 13);
    label = "6.5折";
  } else if (fen >= 60_000) {
    credits = Math.floor((fen * 5) / 4);
    label = "8折";
  }
  return {
    amount_rmb: (fen / 100).toFixed(2),
    credits,
    discount_label: label,
    forge_times: Math.floor(credits / 500),
    usdt_amount: Math.max(1, Math.floor(fen / 600)), // floor(¥N / 6)
  };
}

/** CNY → USDT 6dp（base+δ） */
function usdtAmount(amountCny: string, seq: number): { base: string; pay: string } {
  const base = parseFloat(amountCny) / 7.2;
  const delta = ((seq % 50) + 1) * 0.000001;
  return { base: base.toFixed(6), pay: (base + delta).toFixed(6) };
}

// ---------------------------------------------------------------------------
// Auth（api_spec §1.1；register/login/refresh/logout/password change+reset）
// ---------------------------------------------------------------------------

const authHandlers = [
  // POST /v1/auth/email/verification/start → 200 同形响应；固定 mock 验证码 123456
  http.post("/v1/auth/email/verification/start", async ({ request }) => {
    await delay(LATENCY_MS);
    const body = (await request.json()) as { email?: string };
    const email = body.email?.trim() ?? "";
    if (!/^\S+@\S+\.\S+$/.test(email)) {
      return err("ValidationError", "email must be valid", 400);
    }
    return HttpResponse.json({
      masked_email: email.replace(/^(.).*(.@.*)$/, "$1***$2"),
      expires_in: 600,
      resend_after: 60,
    });
  }),

  // POST /v1/auth/register → 201 {account_id, jwt, refresh} | 409 IdentityConflict
  http.post("/v1/auth/register", async ({ request }) => {
    await delay(LATENCY_MS);
    const body = (await request.json()) as {
      provider?: string;
      provider_uid?: string;
      credential?: string | { password?: string };
      email_verification_code?: string;
    };
    // provider 闭集 = account|wallet（与后端 Register/migration 0001 CHECK 同源）；
    // 2026-06-13 修复：旧前端误发 "password" 在真后端必 400，mock 不再放行
    const password =
      typeof body.credential === "string" ? body.credential : body.credential?.password;
    if (body.provider !== "account" || !body.provider_uid || !password) {
      return err("ValidationError", "provider/provider_uid/credential are required", 400);
    }
    // ✅R3：仅邮箱形约束（与后端 Register 同源；S11.1，裁决 2026-06-13 取消手机号）
    if (!/^\S+@\S+\.\S+$/.test(body.provider_uid)) {
      return err("ValidationError", "provider_uid must be an email", 400);
    }
    if (!body.email_verification_code) {
      return err("EmailVerificationRequired", "email verification code is required", 400);
    }
    if (body.email_verification_code !== MOCK_EMAIL_VERIFICATION_CODE) {
      return err("EmailVerificationInvalid", "email verification code invalid", 401);
    }
    // 固定触发位：provider_uid = "taken@example.com" 演示已注册分支
    if (body.provider_uid === "taken@example.com") {
      return err("IdentityConflict", "identity already bound to another account", 409);
    }
    return HttpResponse.json(
      { account_id: MOCK_ACCOUNT_ID, ...issueTokens() },
      { status: 201 },
    );
  }),

  // POST /v1/auth/login/password → 200 {jwt, refresh}；场景 fail/locked/suspended
  http.post("/v1/auth/login/password", async () => {
    await delay(LATENCY_MS);
    const s = getScenario().login;
    if (s === "fail") return err("AuthFailed", "invalid credentials", 401);
    // 423 锁定对外同 AuthFailed 文案（SECURITY_DESIGN S6，不泄露锁定）
    if (s === "locked") return err("AuthFailed", "invalid credentials", 423);
    if (s === "suspended") return err("AccountSuspended", "account suspended", 403);
    return HttpResponse.json(issueTokens());
  }),

  // POST /v1/auth/login/wallet/challenge → 200 {nonce, expires_at}
  http.post("/v1/auth/login/wallet/challenge", async () => {
    await delay(LATENCY_MS);
    return HttpResponse.json({
      nonce: `nonce_${nextSeq()}_${Math.random().toString(36).slice(2, 10)}`,
      expires_at: new Date(Date.now() + 5 * 60_000).toISOString(),
    });
  }),

  // POST /v1/auth/login/wallet/verify → 200 {jwt, refresh}；signature 哨兵值演示错误分支
  http.post("/v1/auth/login/wallet/verify", async ({ request }) => {
    await delay(LATENCY_MS);
    const body = (await request.json()) as { nonce?: string; signature?: string };
    if (body.signature === "expired") return err("NonceExpired", "nonce expired", 401);
    if (body.signature === "replay") return err("NonceReplay", "nonce already consumed", 409);
    if (body.signature === "bad") return err("AuthFailed", "signature verify failed", 401);
    const s = getScenario().login;
    if (s === "suspended") return err("AccountSuspended", "account suspended", 403);
    return HttpResponse.json(issueTokens());
  }),

  // POST /v1/auth/refresh → 账本式轮换：一次一换；重用已消耗 token = 整族吊销 + 401
  http.post("/v1/auth/refresh", async ({ request }) => {
    await delay(LATENCY_MS);
    const body = (await request.json()) as { refresh?: string };
    const token = body.refresh ?? "";
    if (mockStore.familyRevoked) {
      return err("AuthFailed", "refresh family revoked", 401);
    }
    if (mockStore.consumedRefresh.has(token)) {
      // 重用检测：该 family 整族吊销
      mockStore.familyRevoked = true;
      return err("AuthFailed", "refresh reuse detected, family revoked", 401);
    }
    if (!/^mock_refresh_/.test(token)) {
      return err("AuthFailed", "unknown refresh token", 401);
    }
    mockStore.consumedRefresh.add(token); // 旧值作废（rotated_to）
    return HttpResponse.json(issueTokens());
  }),

  // POST /v1/auth/logout → 幂等 200 {}
  http.post("/v1/auth/logout", async ({ request }) => {
    await delay(LATENCY_MS);
    const body = (await request.json().catch(() => ({}))) as { refresh?: string };
    if (body.refresh) mockStore.consumedRefresh.add(body.refresh);
    return HttpResponse.json({});
  }),

  // POST /v1/auth/password/change → 200 {}（成功吊销全部 refresh family ✅O10）
  http.post("/v1/auth/password/change", async ({ request }) => {
    await delay(LATENCY_MS);
    const guard = authGuard(request);
    if (guard) return guard;
    const body = (await request.json()) as { old_password?: string };
    // 固定触发位：old_password = "wrong-old!!" 演示旧密码错分支
    if (body.old_password === "wrong-old!!") {
      return err("AuthFailed", "old password incorrect", 401);
    }
    mockStore.familyRevoked = true;
    return HttpResponse.json({});
  }),

  // POST /v1/auth/password/forgot → 恒 200 {} 防枚举（✅R2-3，S11.2）：
  // 已注册/未注册邮箱、非邮箱标识响应同形；仅缺字段 ValidationError
  http.post("/v1/auth/password/forgot", async ({ request }) => {
    await delay(LATENCY_MS);
    const body = (await request.json()) as { provider_uid?: string };
    if (!body.provider_uid) {
      return err("ValidationError", "provider_uid is required", 400);
    }
    return HttpResponse.json({});
  }),

  // POST /v1/auth/password/reset → 200 {}；token 哨兵值演示无效分支
  http.post("/v1/auth/password/reset", async ({ request }) => {
    await delay(LATENCY_MS);
    const body = (await request.json()) as { one_time_token?: string };
    const t = body.one_time_token ?? "";
    if (t === "invalid" || t === "expired" || t === "used" || t.length < 4) {
      return err("AuthFailed", "one_time_token invalid, expired or used", 401);
    }
    mockStore.familyRevoked = true;
    return HttpResponse.json({});
  }),
];

// ---------------------------------------------------------------------------
// /me/* 读模型（api_spec §7.1；O3 分页）
// ---------------------------------------------------------------------------

/** 在途炉次 + 历史合成列表（最新优先） */
function forgeJobList(): ForgeJobListItem[] {
  const live: ForgeJobListItem[] = [...mockStore.forgeJobs.values()]
    .sort((a, b) => b.accepted_at - a.accepted_at)
    .map((j) => {
      const v = forgeView(j);
      return {
        id: j.id,
        status: v.status,
        created_at: new Date(j.accepted_at).toISOString(),
        skill_id: v.skill_id,
      };
    });
  const liveIds = new Set(live.map((l) => l.id));
  return [...live, ...mockStore.forgeHistory.filter((h) => !liveIds.has(h.id))];
}

function orderList(): OrderListItem[] {
  const live: OrderListItem[] = [...mockStore.orders.values()]
    .sort((a, b) => b.placed_at - a.placed_at)
    .map((o) => ({
      order_no: o.order_no,
      kind: o.kind,
      status: orderStatus(o),
      amount: o.amount,
      at: new Date(o.placed_at).toISOString(),
    }));
  const liveIds = new Set(live.map((l) => l.order_no));
  return [...live, ...mockStore.orderHistory.filter((h) => !liveIds.has(h.order_no))];
}

const meHandlers = [
  http.get("/me/profile", async ({ request }) => {
    await delay(LATENCY_MS);
    return authGuard(request) ?? HttpResponse.json(profileFixture);
  }),

  http.get("/me/dashboard", async ({ request }) => {
    await delay(LATENCY_MS);
    return authGuard(request) ?? HttpResponse.json(dashboardView());
  }),

  http.get("/me/wallet", async ({ request }) => {
    await delay(LATENCY_MS);
    return authGuard(request) ?? HttpResponse.json(walletView());
  }),

  http.get("/me/wallet/ledger", async ({ request }) => {
    await delay(LATENCY_MS);
    return (
      authGuard(request) ??
      HttpResponse.json(paginate(mockStore.ledger, new URL(request.url)))
    );
  }),

  http.get("/me/forge-jobs", async ({ request }) => {
    await delay(LATENCY_MS);
    return (
      authGuard(request) ??
      HttpResponse.json(paginate(forgeJobList(), new URL(request.url)))
    );
  }),

  http.get("/me/orders", async ({ request }) => {
    await delay(LATENCY_MS);
    return (
      authGuard(request) ??
      HttpResponse.json(paginate(orderList(), new URL(request.url)))
    );
  }),

  http.get("/me/skills", async ({ request }) => {
    await delay(LATENCY_MS);
    return (
      authGuard(request) ??
      HttpResponse.json(paginate(mockStore.skills, new URL(request.url)))
    );
  }),

  // 注意先于 /me/skills/:id 注册 download 路由（MSW 按注册序匹配）
  http.get("/me/skills/:id/download", async ({ request, params }) => {
    await delay(LATENCY_MS);
    const guard = authGuard(request);
    if (guard) return guard;
    const id = String(params.id);
    const detail = mockStore.skillDetails.get(id);
    if (!detail) return err("ErrNotFound", "skill not found", 404);
    // owner 路径永不 202（水域 §3）；场景键 "skill:<id>" 支持 503/403 注入
    const step = getScenario().download[`skill:${id}`]
      ? nextDownloadStep(`skill:${id}`)
      : "200";
    if (step === "503") return err("ObjectStoreUnavailable", "object store unavailable", 503);
    if (step === "403") return err("SkillNotOwned", "not the owner of this skill", 403);
    return HttpResponse.json(signedUrlFor(detail.artifact_ref ?? id));
  }),

  http.get("/me/skills/:id", async ({ request, params }) => {
    await delay(LATENCY_MS);
    const guard = authGuard(request);
    if (guard) return guard;
    const detail = mockStore.skillDetails.get(String(params.id));
    if (!detail) return err("ErrNotFound", "skill not found", 404);
    return HttpResponse.json(detail);
  }),

  // POST /me/skills/:id/rename → 同时改列表名 + 详情 manifest.name（版本不变）
  http.post("/me/skills/:id/rename", async ({ request, params }) => {
    await delay(LATENCY_MS);
    const guard = authGuard(request);
    if (guard) return guard;
    const id = String(params.id);
    const detail = mockStore.skillDetails.get(id);
    const listItem = mockStore.skills.find((s) => s.id === id);
    if (!detail && !listItem) return err("ErrNotFound", "skill not found", 404);
    const body = (await request.json()) as { name?: string };
    const name = (body.name ?? "").trim();
    if (!name || [...name].length > 80) {
      return err("ValidationError", "name is required and must be at most 80 runes", 400);
    }
    if (listItem) listItem.name = name;
    if (detail) detail.manifest = { ...detail.manifest, name };
    const version = listItem?.version ?? String(detail?.manifest.version ?? "");
    return HttpResponse.json({ id, name, version });
  }),

  // DELETE /me/skills/:id → 软删技能（forge-0010 §决策1）：从列表 + 详情移除
  // （内存 store 删除模拟软删隐藏；底层文件/记录在真实后端保留）。204。
  http.delete("/me/skills/:id", async ({ request, params }) => {
    await delay(LATENCY_MS);
    const guard = authGuard(request);
    if (guard) return guard;
    const id = String(params.id);
    const idx = mockStore.skills.findIndex((s) => s.id === id);
    const hadDetail = mockStore.skillDetails.has(id);
    if (idx < 0 && !hadDetail) return err("ErrNotFound", "skill not found", 404);
    if (idx >= 0) mockStore.skills.splice(idx, 1);
    mockStore.skillDetails.delete(id);
    return new HttpResponse(null, { status: 204 });
  }),

  // POST /me/skills/:id/assetize → 幂等授予资产权益 + asset_details upsert
  http.post("/me/skills/:id/assetize", async ({ request, params }) => {
    await delay(LATENCY_MS);
    const guard = authGuard(request);
    if (guard) return guard;
    const id = String(params.id);
    const detail = mockStore.skillDetails.get(id);
    if (!detail) return err("ErrNotFound", "skill not found", 404);
    const artifactRef = detail.artifact_ref;
    if (!artifactRef) return err("SkillNotForged", "skill artifact is not ready", 409);
    const body = (await request.json()) as {
      title?: string;
      summary?: string;
      category?: string;
      tags?: string[];
      positioning?: string;
    };
    const title = (body.title ?? "").trim();
    if (!title || [...title].length > 120) {
      return err("ValidationError", "title is required", 400);
    }
    const category = body.category ?? "skill";
    if (!["skill", "dataset", "prompt", "doc", "other"].includes(category)) {
      return err("ValidationError", "invalid category", 400);
    }
    const tags = (body.tags ?? []).map((t) => t.trim()).filter(Boolean);
    if (tags.length > 12 || tags.some((t) => [...t].length > 24)) {
      return err("ValidationError", "too many or too long tags", 400);
    }
    const now = new Date().toISOString();
    const existing = mockStore.assetDetails.get(artifactRef);
    const stored = {
      asset_ref: artifactRef,
      title,
      summary: (body.summary ?? "").trim(),
      category: category as "skill",
      tags,
      positioning: (body.positioning ?? "").trim(),
      source_skill_id: id,
      granted_at: existing?.granted_at ?? now,
      updated_at: now,
    };
    mockStore.assetDetails.set(artifactRef, stored);
    // 幂等授予 library 条目（首次入库）
    if (!mockStore.library.some((l) => l.asset_ref === artifactRef)) {
      mockStore.library.unshift({
        asset_ref: artifactRef,
        granted_at: now,
        doc_status: detail.doc_status,
      });
    }
    return HttpResponse.json(stored);
  }),

  // 资产详情读（先于 /me/library 无所谓——MSW 按完整 pathname 精确匹配）：
  // owner 维度，asset_ref 走 query；无权益 → 403；有权益无表单 → 最小详情。
  http.get("/me/library/detail", async ({ request }) => {
    await delay(LATENCY_MS);
    const guard = authGuard(request);
    if (guard) return guard;
    const assetRef = new URL(request.url).searchParams.get("asset_ref") ?? "";
    if (!assetRef) return err("ValidationError", "asset_ref is required", 400);
    const owned = mockStore.library.find((l) => l.asset_ref === assetRef);
    if (!owned) {
      return err("AssetNotEntitled", "no active entitlement for this asset", 403);
    }
    // nail 包资产（asset_ref 形如 skills/<id>/nail_pack.zip）透出真实逐文件清单
    // manifest.files[]（后端 entitlement 读对象存储 manifest.json sibling）；
    // 非 nail 包资产省略 manifest，前端回落标准化结构描述。
    const manifest = assetRef.endsWith("/nail_pack.zip")
      ? {
          manifest: {
            // 真实 files[] 仅含 LLM 产出文件；manifest.json / nail_pack.zip 为
            // 生成器自有，buildManifest 不计入（forgeworker invalidPackagePath）。
            files: [
              { path: "SKILL.md", bytes: 4096, sha256: "a".repeat(64) },
              { path: "AGENTS.md", bytes: 2048, sha256: "b".repeat(64) },
              { path: "README.md", bytes: 1536, sha256: "c".repeat(64), role: "doc" },
            ],
          },
        }
      : {};
    const detail = mockStore.assetDetails.get(assetRef);
    if (!detail) {
      return HttpResponse.json({
        asset_ref: assetRef,
        tags: [],
        granted_at: owned.granted_at,
        ...manifest,
      });
    }
    return HttpResponse.json({ ...detail, granted_at: owned.granted_at, ...manifest });
  }),

  // DELETE /me/library/detail?asset_ref= → 软移除资产库条目（entitlement-0003 §决策2）：
  // 从 library 列表移除（内存 store 删除模拟软隐藏；底层权益记录在真实后端保留）。
  // 无权益 → 403。204。
  http.delete("/me/library/detail", async ({ request }) => {
    await delay(LATENCY_MS);
    const guard = authGuard(request);
    if (guard) return guard;
    const assetRef = new URL(request.url).searchParams.get("asset_ref") ?? "";
    if (!assetRef) return err("ValidationError", "asset_ref is required", 400);
    const idx = mockStore.library.findIndex((l) => l.asset_ref === assetRef);
    if (idx < 0) {
      return err("AssetNotEntitled", "no active entitlement for this asset", 403);
    }
    mockStore.library.splice(idx, 1);
    return new HttpResponse(null, { status: 204 });
  }),

  http.get("/me/library", async ({ request }) => {
    await delay(LATENCY_MS);
    const guard = authGuard(request);
    if (guard) return guard;
    // enrich：LEFT JOIN asset_details（缺省则保持基础形，前端走 catalog 兜底）
    const enriched = mockStore.library.map((it) => {
      const d = mockStore.assetDetails.get(it.asset_ref);
      return d
        ? {
            ...it,
            title: d.title,
            summary: d.summary,
            category: d.category,
            tags: d.tags,
            positioning: d.positioning,
            source_skill_id: d.source_skill_id,
          }
        : it;
    });
    return HttpResponse.json(paginate(enriched, new URL(request.url)));
  }),
];

// ---------------------------------------------------------------------------
// Forge（api_spec §5）
// ---------------------------------------------------------------------------

const forgeIdemKeys = new Map<string, string>(); // Idempotency-Key → forge_id

const forgeHandlers = [
  // POST /v1/forge → 202 {forge_id, status:"queued"}；错误分支全集 §2.2
  http.post("/v1/forge", async ({ request }) => {
    await delay(LATENCY_MS);
    const guard = authGuard(request);
    if (guard) return guard;
    const body = (await request.json()) as { intent_brief?: string };
    const brief = (body.intent_brief ?? "").trim();
    if (!brief) {
      return err("ValidationError", "intent_brief is required", 400, "INTENT_REQUIRED");
    }
    if ([...brief].length > 4000) {
      return err("ValidationError", "intent_brief exceeds 4000 chars", 400, "INTENT_TOO_LONG");
    }
    const s = getScenario();
    if (s.forge_accept === "budget") {
      return err("ErrTokenBudgetExceeded", "intent exceeds single-forge token budget", 422);
    }
    if (s.forge_accept === "sessions") {
      return err("TooManyActiveSessions", "too many active forge sessions", 429);
    }
    if (s.forge_accept === "saturated") {
      return err("ForgeQueueSaturated", "forge queue saturated", 503);
    }
    // 幂等重放：同键返回同 forge_id（idempotency_keys 去重语义）
    const idem = request.headers.get("Idempotency-Key");
    if (idem && forgeIdemKeys.has(idem)) {
      return HttpResponse.json(
        { forge_id: forgeIdemKeys.get(idem), status: "queued" },
        { status: 202 },
      );
    }
    // 计费受理：首免优先；否则 reserve 500（available 不足 → 402）
    const w = walletView();
    const free = w.free_forge_quota > 0;
    if (s.forge_accept === "insufficient" || (!free && w.available < 500)) {
      return err("ErrInsufficient", "insufficient credits for forge", 402);
    }
    if (!free) {
      mockStore.wallet.reserved += 500;
      mockStore.wallet.available = mockStore.wallet.balance - mockStore.wallet.reserved;
    }
    const id = `forge_m${String(nextSeq()).padStart(4, "0")}`;
    const job: MockForgeJob = {
      id,
      intent_brief: brief,
      accepted_at: Date.now(),
      outcome: s.forge_outcome,
      queue_ms: s.forge_queue_ms,
      phase_ms: s.forge_phase_ms,
      free,
      settled: false,
      idempotency_key: idem ?? undefined,
    };
    mockStore.forgeJobs.set(id, job);
    mockStore.forgeHistory.unshift({
      id,
      status: "queued",
      created_at: new Date(job.accepted_at).toISOString(),
    });
    if (idem) forgeIdemKeys.set(idem, id);
    return HttpResponse.json({ forge_id: id, status: "queued" }, { status: 202 });
  }),

  // POST /v1/forge/:id/abandon → 200 {status}（天然幂等；终态重放返当前态）
  http.post("/v1/forge/:id/abandon", async ({ request, params }) => {
    await delay(LATENCY_MS);
    const guard = authGuard(request);
    if (guard) return guard;
    const job = mockStore.forgeJobs.get(String(params.id));
    if (!job) {
      const hist = mockStore.forgeHistory.find((h) => h.id === String(params.id));
      if (hist && (hist.status === "failed" || hist.status === "rejected")) {
        return HttpResponse.json({ status: hist.status });
      }
      if (hist) return HttpResponse.json({ status: "rejected" });
      return err("ErrNotFound", "forge job not found", 404);
    }
    const v = forgeView(job);
    if (v.status === "done" || v.status === "failed" || v.status === "rejected") {
      // 终态重放返当前态（done 不在 abandon 返回闭集，按 R7 mock 折中返 failed 形）
      return HttpResponse.json({
        status: v.status === "done" ? "failed" : v.status,
      });
    }
    // pending/queued → rejected；forging → fail_release → failed（R7）
    job.forced_terminal = v.status === "queued" ? "rejected" : "failed";
    const after = forgeView(job); // 触发结算
    return HttpResponse.json({ status: after.status });
  }),

  // GET /v1/forge/:id → ForgeJob（时间线惰性推进）
  http.get("/v1/forge/:id", async ({ request, params }) => {
    await delay(LATENCY_MS);
    const guard = authGuard(request);
    if (guard) return guard;
    const id = String(params.id);
    const job = mockStore.forgeJobs.get(id);
    if (job) {
      const v = forgeView(job);
      return HttpResponse.json({
        id,
        status: v.status,
        ...(v.phase ? { phase: v.phase } : {}),
        steps: v.steps,
        ...(v.skill_id ? { skill_id: v.skill_id } : {}),
        ...(v.fail_reason ? { fail_reason: v.fail_reason } : {}),
        ...(v.estimated_wait !== undefined ? { estimated_wait: v.estimated_wait } : {}),
        // JobView wire 实有 created_at（✅R2-4 计时基准）
        created_at: new Date(job.accepted_at).toISOString(),
      });
    }
    const hist = mockStore.forgeHistory.find((h) => h.id === id);
    if (hist) {
      return HttpResponse.json({
        id,
        status: hist.status,
        steps: [],
        ...(hist.skill_id ? { skill_id: hist.skill_id } : {}),
        ...(hist.status === "failed" ? { fail_reason: "pipeline_error" } : {}),
        created_at: hist.created_at,
      });
    }
    return err("ErrNotFound", "forge job not found", 404);
  }),
];

// ---------------------------------------------------------------------------
// Commerce / 收银台（api_spec §2；pay_info ✅B1）
// ---------------------------------------------------------------------------

const orderIdemKeys = new Map<string, string>(); // Idempotency-Key → order_no

function buildPayInfo(provider: "wechat_vmq" | "usdt_btcpay", amountCny: string, orderNo: string, seq: number): { amount: string; currency: "CNY" | "USDT"; pay_info: PayInfo } {
  if (provider === "wechat_vmq") {
    return {
      amount: amountCny,
      currency: "CNY",
      pay_info: {
        pay_amount: reallyPrice(amountCny, seq),
        qr: `wxp://f2f0mockpayurl-${orderNo}-${seq}`,
        is_auto: seq % 3 === 0 ? 1 : 0,
        expires_at: new Date(Date.now() + 5 * 60_000).toISOString(),
      },
    };
  }
  // R2 联调对齐：真 wire 的 order.amount/currency 保持商品标价（CNY 标价不变），
  // 仅 pay_info.pay_amount 为 USDT 应付额（base+δ，6dp）——应付额单源 ✅B1。
  const { pay } = usdtAmount(amountCny, seq);
  return {
    amount: amountCny,
    currency: "CNY",
    pay_info: {
      pay_amount: pay,
      checkout_link: `https://btcpay.example.invalid/i/mock_${orderNo}`,
      expires_at: new Date(Date.now() + 30 * 60_000).toISOString(),
    },
  };
}

function orderToDto(o: MockOrder): Order {
  const status = orderStatus(o);
  return {
    order_no: o.order_no,
    status,
    amount: o.amount,
    currency: o.currency,
    snapshot: { kind: o.kind, product_id: o.product_id },
    ...(status === "placed" ? { pay_info: o.pay_info } : {}),
  };
}

const commerceHandlers = [
  // GET /v1/products/:id（public）
  http.get("/v1/products/:id", async ({ params }) => {
    await delay(LATENCY_MS);
    const p = productsFixture[String(params.id)];
    if (!p) return err("ErrNotFound", "product not found", 404);
    if (!p.purchasable) return err("ProductDelisted", "product delisted", 404);
    return HttpResponse.json(p);
  }),

  // GET /v1/recharge/preview?amount=N（public）：后端权威折扣报价
  http.get("/v1/recharge/preview", async ({ request }) => {
    await delay(LATENCY_MS);
    const amount = new URL(request.url).searchParams.get("amount") ?? "";
    if (amount.trim() === "")
      return err("ValidationError", "amount query parameter is required", 400);
    const q = rechargeQuoteOrError(amount);
    if ("error" in q) return err("ValidationError", q.error, 400);
    return HttpResponse.json(q);
  }),

  // POST /v1/orders → 201 Order；provider 必传校验（O5）+ 场景 503 分支
  http.post("/v1/orders", async ({ request }) => {
    await delay(LATENCY_MS);
    const guard = authGuard(request);
    if (guard) return guard;
    const body = (await request.json()) as { product_id?: string; provider?: string; amount?: string };
    if (body.provider !== "wechat_vmq" && body.provider !== "usdt_btcpay") {
      return err("ValidationError", "provider is required and must be one of wechat_vmq | usdt_btcpay", 400);
    }
    const product = productsFixture[body.product_id ?? ""];
    if (!product) return err("ValidationError", "unknown product_id", 400);
    if (!product.purchasable) return err("ProductDelisted", "product delisted", 404);
    // 自填金额充值（credits_pack）：用自填额定价，后端权威校验 ¥5–¥50000 边界。
    let price = product.price;
    if (body.amount !== undefined && body.amount !== "") {
      if (product.kind !== "credits_pack") {
        return err("ValidationError", "amount only applies to credits_pack", 400);
      }
      const r = rechargeQuoteOrError(body.amount);
      if ("error" in r) return err("ValidationError", r.error, 400);
      price = r.amount_rmb;
    }
    const s = getScenario();
    if (s.order_create === "provider") {
      return err("ProviderUnavailable", "payment provider unavailable", 503);
    }
    if (s.order_create === "slot") {
      return err("ErrAmountSlotExhausted", "amount slot exhausted, retry later", 503);
    }
    const idem = request.headers.get("Idempotency-Key");
    if (idem && orderIdemKeys.has(idem)) {
      const prior = mockStore.orders.get(orderIdemKeys.get(idem)!);
      if (prior) return HttpResponse.json(orderToDto(prior), { status: 201 });
    }
    const seq = nextSeq();
    const orderNo = `ord_m${String(seq).padStart(4, "0")}`;
    const built = buildPayInfo(body.provider, price, orderNo, seq);
    const order: MockOrder = {
      order_no: orderNo,
      product_id: product.id,
      kind: product.kind,
      provider: body.provider,
      amount: built.amount,
      currency: built.currency,
      placed_at: Date.now(),
      expires_at: new Date(built.pay_info.expires_at).getTime(),
      paid_after_ms: s.pay_paid_after_ms,
      fulfilled_after_ms: s.pay_fulfilled_after_ms,
      pay_info: built.pay_info,
      fulfilled_settled: false,
      idempotency_key: idem ?? undefined,
    };
    mockStore.orders.set(orderNo, order);
    mockStore.orderHistory.unshift({
      order_no: orderNo,
      kind: order.kind,
      status: "placed",
      amount: order.amount,
      at: new Date(order.placed_at).toISOString(),
    });
    if (idem) orderIdemKeys.set(idem, orderNo);
    return HttpResponse.json(orderToDto(order), { status: 201 });
  }),

  // GET /v1/orders/:order_no（placed 含 pay_info 透传 ✅B1；收银台 3s 轮询源）
  http.get("/v1/orders/:order_no", async ({ request, params }) => {
    await delay(LATENCY_MS);
    const guard = authGuard(request);
    if (guard) return guard;
    const orderNo = String(params.order_no);
    const live = mockStore.orders.get(orderNo);
    if (live) {
      const dto = orderToDto(live);
      // 历史行状态同步（expired 等非 settle 路径）
      const hist = mockStore.orderHistory.find((h) => h.order_no === orderNo);
      if (hist && hist.status !== dto.status) hist.status = dto.status;
      return HttpResponse.json(dto);
    }
    const hist = mockStore.orderHistory.find((h) => h.order_no === orderNo);
    if (hist) {
      return HttpResponse.json({
        order_no: hist.order_no,
        status: hist.status,
        amount: hist.amount,
        currency: "CNY",
        snapshot: { kind: hist.kind },
      } satisfies Order);
    }
    return err("ErrNotFound", "order not found", 404);
  }),
];

// ---------------------------------------------------------------------------
// 买家下载（api_spec §4；7 态：202+Retry-After / 200 / 403 / 410 / 503）
// ---------------------------------------------------------------------------

const assetHandlers = [
  http.get("/v1/assets/:asset_ref/download", async ({ request, params }) => {
    await delay(LATENCY_MS);
    const guard = authGuard(request);
    if (guard) return guard;
    const ref = String(params.asset_ref);
    const entitled = mockStore.library.some((l) => l.asset_ref === ref);
    const hasOverride = Boolean(getScenario().download[ref]);
    // 无权益且无场景覆写 → 403 AssetNotEntitled（有覆写时按场景出牌，便于注入演示）
    if (!entitled && !hasOverride) {
      return err("AssetNotEntitled", "no active entitlement for this asset", 403);
    }
    const step = nextDownloadStep(ref);
    switch (step) {
      case "202":
        return HttpResponse.json(
          { error: { code: "DownloadPending", message: "grant in flight" } },
          { status: 202, headers: { "Retry-After": "3" } },
        );
      case "403":
        return err("AssetNotEntitled", "no active entitlement for this asset", 403);
      case "410":
        return err("AssetGone", "asset blob has been withdrawn", 410);
      case "503":
        return err("ObjectStoreUnavailable", "object store unavailable", 503);
      default:
        return HttpResponse.json(signedUrlFor(ref));
    }
  }),
];

// ---------------------------------------------------------------------------
// windborne-mcp 自托管二进制分发（mcp_access_spec §9）：公开端点，无需鉴权。
// ---------------------------------------------------------------------------

const MCP_PLATFORMS = [
  { os: "darwin", arch: "arm64", filename: "windborne-mcp_darwin_arm64" },
  { os: "darwin", arch: "amd64", filename: "windborne-mcp_darwin_amd64" },
  { os: "linux", arch: "amd64", filename: "windborne-mcp_linux_amd64" },
  { os: "linux", arch: "arm64", filename: "windborne-mcp_linux_arm64" },
  { os: "windows", arch: "amd64", filename: "windborne-mcp_windows_amd64.exe" },
] as const;

function mockSha(seed: string): string {
  let h = 0;
  for (const c of seed) h = (h * 31 + c.charCodeAt(0)) >>> 0;
  return h.toString(16).padStart(8, "0").repeat(8).slice(0, 64);
}

const mcpHandlers = [
  http.get("/v1/mcp/releases/manifest.json", async () => {
    await delay(LATENCY_MS);
    return HttpResponse.json({
      version: "mock-0001",
      built_at: new Date().toISOString(),
      platforms: MCP_PLATFORMS.map((p) => ({
        ...p,
        sha256: mockSha(p.filename),
        size: 6_000_000 + p.filename.length * 1000,
      })),
    });
  }),

  http.get("/v1/mcp/releases/checksums.txt", async () => {
    await delay(LATENCY_MS);
    const body = MCP_PLATFORMS.map((p) => `${mockSha(p.filename)}  ${p.filename}`).join("\n") + "\n";
    return new HttpResponse(body, { headers: { "Content-Type": "text/plain; charset=utf-8" } });
  }),

  http.get("/v1/mcp/releases/:os/:arch", async ({ params }) => {
    await delay(LATENCY_MS);
    const os = String(params.os);
    const arch = String(params.arch);
    const known = MCP_PLATFORMS.some((p) => p.os === os && p.arch === arch);
    if (!known) return err("ErrNotFound", "unsupported platform", 404);
    const filename = `windborne-mcp_${os}_${arch}${os === "windows" ? ".exe" : ""}`;
    return new HttpResponse(`mock-binary:${filename}`, {
      headers: {
        "Content-Type": "application/octet-stream",
        "Content-Disposition": `attachment; filename="${filename}"`,
      },
    });
  }),
];

export const handlers = [
  ...authHandlers,
  ...meHandlers,
  ...forgeHandlers,
  ...commerceHandlers,
  ...assetHandlers,
  ...mcpHandlers,
];
