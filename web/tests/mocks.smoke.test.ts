/**
 * mock 层冒烟（ACCEPTANCE D1/D2/D4 验收支撑）：msw/node 直接驱动 handlers，
 * 验证 wire 形逐字（错误体/分页/202+Retry-After/pay_info）与场景时间线推进。
 * 时间推进不走 fake timers（msw delay 用真实定时器），直接回拨 store 内时间戳。
 */
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";
import { setupServer } from "msw/node";
import { handlers } from "@/mocks/handlers";
import {
  mockStore,
  resetScenario,
  setScenario,
} from "@/mocks/scenarios";
import { NAIL_PACK_PRODUCT_ID, RECHARGE_TIERS } from "@/lib/catalog";

const CREDITS_100 = RECHARGE_TIERS[0].product_id;

const server = setupServer(...handlers);
// jsdom 环境：相对路径 handler 解析到 location.origin，请求必须同源
const BASE = window.location.origin;
const AUTH = { Authorization: "Bearer mock_jwt_test" };

function get(path: string, headers: Record<string, string> = AUTH) {
  return fetch(`${BASE}${path}`, { headers });
}
function post(path: string, body: unknown, headers: Record<string, string> = {}) {
  return fetch(`${BASE}${path}`, {
    method: "POST",
    headers: { "Content-Type": "application/json", ...AUTH, ...headers },
    body: JSON.stringify(body),
  });
}

beforeAll(() => server.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  server.resetHandlers();
  resetScenario(); // 场景 + 内存 store 全复位
});
afterAll(() => server.close());

describe("D1 wire 形逐字", () => {
  it("错误体一律 {error:{code,message}}；未带 Bearer → 401 AuthFailed", async () => {
    const res = await get("/me/wallet", {});
    expect(res.status).toBe(401);
    const body = await res.json();
    expect(body).toMatchObject({
      error: { code: "AuthFailed", message: expect.any(String) },
    });
  });

  it("O3 分页：{items, cursor?}，cursor 不透明令牌，到底缺省", async () => {
    const p1 = await (await get("/me/wallet/ledger?limit=20")).json();
    expect(p1.items).toHaveLength(20);
    expect(typeof p1.cursor).toBe("string");
    const p2 = await (
      await get(`/me/wallet/ledger?limit=20&cursor=${encodeURIComponent(p1.cursor)}`)
    ).json();
    expect(p2.items).toHaveLength(20);
    const p3 = await (
      await get(`/me/wallet/ledger?limit=20&cursor=${encodeURIComponent(p2.cursor)}`)
    ).json();
    expect(p3.items.length).toBeGreaterThan(0); // 45 条 → 第三页 5 条
    expect(p3.cursor).toBeUndefined();
  });

  it("钱包透传 free_forge_quota（O8）；products 形含 grant_spec/purchasable", async () => {
    const w = await (await get("/me/wallet")).json();
    expect(w).toMatchObject({
      balance: expect.any(Number),
      reserved: expect.any(Number),
      available: expect.any(Number),
      free_forge_quota: expect.any(Number),
    });
    const p = await (await get(`/v1/products/${CREDITS_100}`, {})).json();
    expect(p).toMatchObject({
      id: CREDITS_100,
      kind: "credits_pack",
      price: "100.00",
      currency: "CNY",
      purchasable: true,
    });
    const missing = await get("/v1/products/nonexistent", {});
    expect(missing.status).toBe(404);
    expect((await missing.json()).error.code).toBe("ErrNotFound");
  });
});

describe("D2 auth：refresh 轮换语义 + 登录场景", () => {
  it("一次一换；旧 refresh 重放 = 重用检测 → 整族吊销 401", async () => {
    const login = await (await post("/v1/auth/login/password", { provider_uid: "u", password: "p" })).json();
    const r1 = login.refresh as string;
    const rot = await post("/v1/auth/refresh", { refresh: r1 });
    expect(rot.status).toBe(200);
    const { jwt, refresh: r2 } = await rot.json();
    expect(jwt).toMatch(/^mock_jwt_/);
    expect(r2).not.toBe(r1);
    // 重用已消耗 r1 → 401 + 整族吊销
    const reuse = await post("/v1/auth/refresh", { refresh: r1 });
    expect(reuse.status).toBe(401);
    expect((await reuse.json()).error.code).toBe("AuthFailed");
    // 族内新 token r2 也已吊销
    const after = await post("/v1/auth/refresh", { refresh: r2 });
    expect(after.status).toBe(401);
  });

  it("登录失败/锁定（423 对外同 AuthFailed）/停用场景", async () => {
    setScenario({ login: "fail" });
    const fail = await post("/v1/auth/login/password", { provider_uid: "u", password: "x" });
    expect(fail.status).toBe(401);
    expect((await fail.json()).error.code).toBe("AuthFailed");

    setScenario({ login: "locked" });
    const locked = await post("/v1/auth/login/password", { provider_uid: "u", password: "x" });
    expect(locked.status).toBe(423);
    expect((await locked.json()).error.code).toBe("AuthFailed"); // S6 不泄露锁定

    setScenario({ login: "suspended" });
    const susp = await post("/v1/auth/login/password", { provider_uid: "u", password: "x" });
    expect(susp.status).toBe(403);
    expect((await susp.json()).error.code).toBe("AccountSuspended");
  });

  it("注册标识形约束（✅R3 仅邮箱）：邮箱过、手机号/其余 ValidationError", async () => {
    for (const uid of ["alice", "13800138000", "17665043359"]) {
      const bad = await post("/v1/auth/register", {
        provider: "account",
        provider_uid: uid,
        credential: { password: "long-enough-pass" },
        email_verification_code: "123456",
      });
      expect(bad.status).toBe(400);
      expect((await bad.json()).error.code).toBe("ValidationError");
    }

    // 2026-06-13 修复回归钉：provider 闭集 = account|wallet，旧值 "password" 必拒
    const badProvider = await post("/v1/auth/register", {
      provider: "password",
      provider_uid: "alice@example.com",
      credential: { password: "long-enough-pass" },
      email_verification_code: "123456",
    });
    expect(badProvider.status).toBe(400);
    expect((await badProvider.json()).error.code).toBe("ValidationError");

    const ok = await post("/v1/auth/register", {
      provider: "account",
      provider_uid: "alice@example.com",
      credential: { password: "long-enough-pass" },
      email_verification_code: "123456",
    });
    expect(ok.status).toBe(201);

    const conflict = await post("/v1/auth/register", {
      provider: "account",
      provider_uid: "taken@example.com",
      credential: { password: "long-enough-pass" },
      email_verification_code: "123456",
    });
    expect(conflict.status).toBe(409);
    expect((await conflict.json()).error.code).toBe("IdentityConflict");

    const missingCode = await post("/v1/auth/register", {
      provider: "account",
      provider_uid: "need-code@example.com",
      credential: { password: "long-enough-pass" },
    });
    expect(missingCode.status).toBe(400);
    expect((await missingCode.json()).error.code).toBe("EmailVerificationRequired");

    const badCode = await post("/v1/auth/register", {
      provider: "account",
      provider_uid: "need-code@example.com",
      credential: { password: "long-enough-pass" },
      email_verification_code: "000000",
    });
    expect(badCode.status).toBe(401);
    expect((await badCode.json()).error.code).toBe("EmailVerificationInvalid");
  });

  it("忘记密码恒 200 防枚举（✅R2-3）：已注册/未注册/非邮箱标识同形", async () => {
    for (const uid of ["someone@example.com", "nobody@example.com", "13800138000"]) {
      const res = await post("/v1/auth/password/forgot", { provider_uid: uid });
      expect(res.status).toBe(200);
      expect(await res.json()).toEqual({});
    }
    const missing = await post("/v1/auth/password/forgot", {});
    expect(missing.status).toBe(400);
    expect((await missing.json()).error.code).toBe("ValidationError");
  });
});

describe("D2 forge：202 受理 + 时间线推进 + 结算", () => {
  it("202 受理（幂等键重放同 forge_id）→ queued → forging(phase) → done(skill_id+首免消耗)", async () => {
    const key = "11111111-1111-4111-8111-111111111111";
    const acc = await post("/v1/forge", { intent_brief: "做一个周报技能" }, { "Idempotency-Key": key });
    expect(acc.status).toBe(202);
    const { forge_id, status } = await acc.json();
    expect(status).toBe("queued");

    // 同键重放 → 同 forge_id（idempotency_keys 去重）
    const replay = await post("/v1/forge", { intent_brief: "做一个周报技能" }, { "Idempotency-Key": key });
    expect((await replay.json()).forge_id).toBe(forge_id);

    const job = mockStore.forgeJobs.get(forge_id)!;
    expect(job.free).toBe(true); // fixture 首免 quota=1

    // 排队中
    let v = await (await get(`/v1/forge/${forge_id}`)).json();
    expect(v.status).toBe("queued");
    expect(v.estimated_wait).toBeGreaterThan(0);

    // 回拨时间：进入第 2 相（forging）
    job.accepted_at -= job.queue_ms + job.phase_ms + 100;
    v = await (await get(`/v1/forge/${forge_id}`)).json();
    expect(v).toMatchObject({ status: "forging", phase: "forging" });
    expect(v.steps).toHaveLength(1); // clarifying 已完成入 steps

    // 回拨到走满四相 → done
    job.accepted_at -= 4 * job.phase_ms;
    v = await (await get(`/v1/forge/${forge_id}`)).json();
    expect(v.status).toBe("done");
    expect(v.skill_id).toBeTruthy();
    expect(v.steps).toHaveLength(4);

    // 首免消耗恰一次 + 新技能行落库
    const w = await (await get("/me/wallet")).json();
    expect(w.free_forge_quota).toBe(0);
    const skills = await (await get("/me/skills")).json();
    expect(skills.items[0].id).toBe(v.skill_id);
    const detail = await (await get(`/me/skills/${v.skill_id}`)).json();
    expect(detail.manifest.name).toBeTruthy();
  });

  it("failed 场景：fail_reason 透传 + 首免不消耗；abandon queued → rejected", async () => {
    setScenario({ forge_outcome: "failed:audit_failed" });
    const acc = await (await post("/v1/forge", { intent_brief: "x" })).json();
    const job = mockStore.forgeJobs.get(acc.forge_id)!;
    job.accepted_at -= job.queue_ms + 3 * job.phase_ms; // 到 auditing 相出局
    const v = await (await get(`/v1/forge/${acc.forge_id}`)).json();
    expect(v).toMatchObject({ status: "failed", fail_reason: "audit_failed" });
    expect((await (await get("/me/wallet")).json()).free_forge_quota).toBe(1); // release-free 不动 quota

    // 新炉 abandon（queued 态）→ rejected
    const acc2 = await (await post("/v1/forge", { intent_brief: "y" })).json();
    const ab = await (await post(`/v1/forge/${acc2.forge_id}/abandon`, {})).json();
    expect(ab.status).toBe("rejected");
  });

  it("受理面错误：402/422/429/503 + 400 子码", async () => {
    setScenario({ forge_accept: "insufficient" });
    const r402 = await post("/v1/forge", { intent_brief: "x" });
    expect(r402.status).toBe(402);
    expect((await r402.json()).error.code).toBe("ErrInsufficient");

    setScenario({ forge_accept: "budget" });
    expect((await (await post("/v1/forge", { intent_brief: "x" })).json()).error.code).toBe(
      "ErrTokenBudgetExceeded",
    );
    setScenario({ forge_accept: "sessions" });
    expect((await post("/v1/forge", { intent_brief: "x" })).status).toBe(429);
    setScenario({ forge_accept: "saturated" });
    expect((await (await post("/v1/forge", { intent_brief: "x" })).json()).error.code).toBe(
      "ForgeQueueSaturated",
    );

    setScenario({ forge_accept: "ok" });
    const empty = await post("/v1/forge", { intent_brief: "   " });
    expect(empty.status).toBe(400);
    expect((await empty.json()).error.detail).toBe("INTENT_REQUIRED");
    const long = await post("/v1/forge", { intent_brief: "锻".repeat(4001) });
    expect((await long.json()).error.detail).toBe("INTENT_TOO_LONG");
  });
});

describe("D2 支付：pay_info 双轨 + placed→paid→fulfilled 推进", () => {
  it("wechat 轨：qr + pay_amount（±0.09 错位）+ expires_at；推进到 fulfilled 入账", async () => {
    const res = await post("/v1/orders", { product_id: CREDITS_100, provider: "wechat_vmq" });
    expect(res.status).toBe(201);
    const order = await res.json();
    expect(order).toMatchObject({ status: "placed", amount: "100.00", currency: "CNY" });
    expect(order.pay_info.qr).toMatch(/^wxp:/);
    expect(Math.abs(parseFloat(order.pay_info.pay_amount) - 100)).toBeLessThanOrEqual(0.09);
    expect(order.pay_info.expires_at).toBeTruthy();

    const live = mockStore.orders.get(order.order_no)!;
    const before = (await (await get("/me/wallet")).json()).balance;

    live.placed_at -= live.paid_after_ms + 100; // → paid
    let v = await (await get(`/v1/orders/${order.order_no}`)).json();
    expect(v.status).toBe("paid");
    expect(v.pay_info).toBeUndefined(); // 非 placed 不返回 pay_info

    live.placed_at -= live.fulfilled_after_ms; // → fulfilled
    v = await (await get(`/v1/orders/${order.order_no}`)).json();
    expect(v.status).toBe("fulfilled");
    const after = (await (await get("/me/wallet")).json()).balance;
    expect(after - before).toBe(10_000); // credits_pack_100 入账

    const list = await (await get("/me/orders")).json();
    expect(list.items[0]).toMatchObject({ order_no: order.order_no, status: "fulfilled" });
  });

  it("usdt 轨：checkout_link + 6dp；provider 缺失 → 400；503 双场景", async () => {
    const ok = await (
      await post("/v1/orders", { product_id: NAIL_PACK_PRODUCT_ID, provider: "usdt_btcpay" })
    ).json();
    // R2 联调对齐：order.amount/currency 保持商品 CNY 标价；USDT 应付额仅在 pay_info
    expect(ok.currency).toBe("CNY");
    expect(ok.amount).toBe("5000.00");
    expect(ok.pay_info.checkout_link).toMatch(/^https:/);
    expect(ok.pay_info.pay_amount).toMatch(/^\d+\.\d{6}$/); // 6dp = base+δ

    const bad = await post("/v1/orders", { product_id: CREDITS_100 });
    expect(bad.status).toBe(400);
    expect((await bad.json()).error.code).toBe("ValidationError");

    setScenario({ order_create: "provider" });
    const p503 = await post("/v1/orders", { product_id: CREDITS_100, provider: "wechat_vmq" });
    expect(p503.status).toBe(503);
    expect((await p503.json()).error.code).toBe("ProviderUnavailable");
    setScenario({ order_create: "slot" });
    expect(
      (await (await post("/v1/orders", { product_id: CREDITS_100, provider: "wechat_vmq" })).json())
        .error.code,
    ).toBe("ErrAmountSlotExhausted");
  });

  it("nail_pack fulfilled → library 授权落行", async () => {
    const order = await (
      await post("/v1/orders", { product_id: NAIL_PACK_PRODUCT_ID, provider: "wechat_vmq" })
    ).json();
    const live = mockStore.orders.get(order.order_no)!;
    // fixture 已含 asset_nailpack_v1，先移除以验证授权写入
    mockStore.library = mockStore.library.filter((l) => l.asset_ref !== "asset_nailpack_v1");
    live.placed_at -= live.paid_after_ms + live.fulfilled_after_ms + 100;
    await get(`/v1/orders/${order.order_no}`);
    const lib = await (await get("/me/library")).json();
    expect(lib.items.some((l: { asset_ref: string }) => l.asset_ref === "asset_nailpack_v1")).toBe(true);
  });
});

describe("D2 下载 7 态序列", () => {
  it("默认演示位：202+Retry-After ×2 → 200 {signed_url, expires_at}", async () => {
    const r1 = await get("/v1/assets/asset_demo_pending/download");
    expect(r1.status).toBe(202);
    expect(r1.headers.get("Retry-After")).toBe("3");
    expect((await r1.json()).error.code).toBe("DownloadPending");
    const r2 = await get("/v1/assets/asset_demo_pending/download");
    expect(r2.status).toBe(202);
    const r3 = await get("/v1/assets/asset_demo_pending/download");
    expect(r3.status).toBe(200);
    const body = await r3.json();
    expect(body.signed_url).toBeTruthy();
    expect(body.expires_at).toBeTruthy();
  });

  it("无权益 → 403；场景注入 410/503/序列耗尽重复末张", async () => {
    const denied = await get("/v1/assets/not_owned_ref/download");
    expect(denied.status).toBe(403);
    expect((await denied.json()).error.code).toBe("AssetNotEntitled");

    setScenario({ download: { asset_demo_plain: ["503", "410"] } });
    const r503 = await get("/v1/assets/asset_demo_plain/download");
    expect(r503.status).toBe(503);
    expect((await r503.json()).error.code).toBe("ObjectStoreUnavailable");
    const r410 = await get("/v1/assets/asset_demo_plain/download");
    expect(r410.status).toBe(410);
    expect((await r410.json()).error.code).toBe("AssetGone");
    // 序列耗尽重复末张（gone 终态稳定）
    expect((await get("/v1/assets/asset_demo_plain/download")).status).toBe(410);
  });

  it("owner 下载：永不 202；404 ErrNotFound；503 可注入", async () => {
    const ok = await get("/me/skills/skill_hist_0000/download");
    expect(ok.status).toBe(200);
    expect((await ok.json()).signed_url).toBeTruthy();

    const nf = await get("/me/skills/skill_unknown/download");
    expect(nf.status).toBe(404);
    expect((await nf.json()).error.code).toBe("ErrNotFound");

    setScenario({ download: { "skill:skill_hist_0002": ["503", "200"] } });
    expect((await get("/me/skills/skill_hist_0002/download")).status).toBe(503);
    expect((await get("/me/skills/skill_hist_0002/download")).status).toBe(200);
  });
});

describe("D2 dashboard 降级 + 配额耗尽", () => {
  it("dashboard_missing 抹键 → 分区灰显数据源", async () => {
    setScenario({ dashboard_missing: ["recent_orders", "library_count"] });
    const d = await (await get("/me/dashboard")).json();
    expect(d.wallet).toBeDefined();
    expect(d.recent_jobs).toBeDefined();
    expect(d.recent_orders).toBeUndefined();
    expect(d.library_count).toBeUndefined();
  });

  it("quota_exhausted → 钱包 quota 钉 0，余额不足时 forge 402", async () => {
    setScenario({ quota_exhausted: true });
    const w = await (await get("/me/wallet")).json();
    expect(w.free_forge_quota).toBe(0);
    // 余额清到 500 以下 → 受理 402（真实路径，非 forge_accept 强制）
    mockStore.wallet.balance = 100;
    mockStore.wallet.available = 100;
    const res = await post("/v1/forge", { intent_brief: "x" });
    expect(res.status).toBe(402);
    expect((await res.json()).error.code).toBe("ErrInsufficient");
  });
});

describe("技能重命名 + 资产化（skills_rename_assetize_spec）", () => {
  it("重命名：同时改列表名 + 详情 manifest.name，版本不变；空/超长 → 400", async () => {
    const before = await (await get("/me/skills/skill_hist_0002")).json();
    const res = await post("/me/skills/skill_hist_0002/rename", { name: "  周报精灵  " });
    expect(res.status).toBe(200);
    const out = await res.json();
    expect(out).toMatchObject({ id: "skill_hist_0002", name: "周报精灵", version: before.manifest.version });
    const after = await (await get("/me/skills/skill_hist_0002")).json();
    expect(after.manifest.name).toBe("周报精灵");
    const list = await (await get("/me/skills")).json();
    expect(list.items.find((s: { id: string }) => s.id === "skill_hist_0002").name).toBe("周报精灵");

    expect((await post("/me/skills/skill_hist_0002/rename", { name: "   " })).status).toBe(400);
    expect((await post("/me/skills/skill_hist_0002/rename", { name: "长".repeat(81) })).status).toBe(400);
  });

  it("资产化：入库 library + asset_details enrich + 详情读；幂等可改表单", async () => {
    const artifactRef = "asset_skill_0000"; // skill_hist_0000 的 artifact_ref
    const res = await post("/me/skills/skill_hist_0000/assetize", {
      title: "CSV 透视报表",
      summary: "把 CSV 透视成报表",
      category: "skill",
      tags: ["csv", "报表", "csv"],
      positioning: "数据同学日常用",
    });
    expect(res.status).toBe(200);
    const detail = await res.json();
    expect(detail).toMatchObject({ asset_ref: artifactRef, title: "CSV 透视报表", source_skill_id: "skill_hist_0000" });

    // library 出现该条目且 enrich 标题
    const lib = await (await get("/me/library")).json();
    const row = lib.items.find((l: { asset_ref: string }) => l.asset_ref === artifactRef);
    expect(row).toMatchObject({ asset_ref: artifactRef, title: "CSV 透视报表" });

    // 详情读
    const got = await (await get(`/me/library/detail?asset_ref=${encodeURIComponent(artifactRef)}`)).json();
    expect(got).toMatchObject({ asset_ref: artifactRef, title: "CSV 透视报表" });
    expect(got.granted_at).toBeTruthy();

    // 幂等改表单：library 不重复
    const before = lib.items.filter((l: { asset_ref: string }) => l.asset_ref === artifactRef).length;
    await post("/me/skills/skill_hist_0000/assetize", { title: "CSV 透视报表（改）" });
    const lib2 = await (await get("/me/library")).json();
    const after = lib2.items.filter((l: { asset_ref: string }) => l.asset_ref === artifactRef).length;
    expect(after).toBe(before);
    const got2 = await (await get(`/me/library/detail?asset_ref=${encodeURIComponent(artifactRef)}`)).json();
    expect(got2.title).toBe("CSV 透视报表（改）");
  });

  it("资产化校验：缺 title → 400；非法 category → 400", async () => {
    expect((await post("/me/skills/skill_hist_0004/assetize", {})).status).toBe(400);
    expect(
      (await post("/me/skills/skill_hist_0004/assetize", { title: "x", category: "weapon" })).status,
    ).toBe(400);
  });

  it("资产详情：无权益 asset_ref → 403 AssetNotEntitled；缺 asset_ref → 400", async () => {
    const denied = await get("/me/library/detail?asset_ref=not_owned_at_all");
    expect(denied.status).toBe(403);
    expect((await denied.json()).error.code).toBe("AssetNotEntitled");
    expect((await get("/me/library/detail")).status).toBe(400);
  });
});
