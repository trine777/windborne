/**
 * Account BC — Identity（api_spec §1.1）。
 * 这些端点全部在 401 拦截白名单内（INTERACTION §0.1-3）：401 = AuthFailed 业务分支直抛。
 * refresh/logout 的调用入口在 lib/auth/refresh.ts（单飞行/会话清理职责内聚），此处不重复导出。
 */
import { apiFetch } from "@/lib/api/client";
import type {
  AuthTokens,
  BoundIdentity,
  EmailVerificationStart,
  Profile,
  WalletChain,
  WalletChallenge,
} from "@/lib/api/types";

/**
 * POST /v1/auth/register → 201 {account_id, jwt, refresh}
 * provider 闭集 = account|wallet（identities.provider CHECK，migration 0001）。
 * 2026-06-13 修复：此前误发 "password" 被后端 ValidationError 全量拒绝。
 */
export function register(input: {
  provider: "account";
  provider_uid: string;
  credential: { password: string };
  email_verification_code: string;
}): Promise<AuthTokens> {
  return apiFetch<AuthTokens>("/v1/auth/register", { method: "POST", body: input });
}

/** POST /v1/auth/email/verification/start → 200 {masked_email, expires_in, resend_after} */
export function startEmailVerification(input: {
  email: string;
}): Promise<EmailVerificationStart> {
  return apiFetch<EmailVerificationStart>("/v1/auth/email/verification/start", {
    method: "POST",
    body: input,
  });
}

/** POST /v1/auth/login/password → 200 {jwt, refresh} */
export function loginPassword(input: {
  provider_uid: string;
  password: string;
}): Promise<AuthTokens> {
  return apiFetch<AuthTokens>("/v1/auth/login/password", {
    method: "POST",
    body: input,
  });
}

/** POST /v1/auth/login/wallet/challenge → 200 {nonce, message, expires_at} */
export function walletChallenge(input: {
  address: string;
  chain: WalletChain;
}): Promise<WalletChallenge> {
  return apiFetch<WalletChallenge>("/v1/auth/login/wallet/challenge", {
    method: "POST",
    body: input,
  });
}

/** POST /v1/auth/login/wallet/verify → 200 {jwt, refresh} */
export function walletVerify(input: {
  address: string;
  chain: WalletChain;
  nonce: string;
  signature: string;
}): Promise<AuthTokens> {
  return apiFetch<AuthTokens>("/v1/auth/login/wallet/verify", {
    method: "POST",
    body: input,
  });
}

/**
 * POST /me/profile/identities → 200 {provider, provider_uid, linked_at}
 * 登录态绑定钱包地址（api_spec §7.2 linkIdentity）：同一 challenge/签名族,
 * 一地址只属于一个账号（409 IdentityConflict）,同账号重绑幂等。
 */
export function bindWalletIdentity(input: {
  provider: "wallet";
  address: string;
  chain: WalletChain;
  nonce: string;
  signature: string;
}): Promise<BoundIdentity> {
  return apiFetch<BoundIdentity>("/me/profile/identities", {
    method: "POST",
    body: input,
  });
}

/** POST /v1/auth/password/change → 200 {}（成功后服务端吊销全部 refresh family ✅O10） */
export function changePassword(input: {
  old_password: string;
  new_password: string;
}): Promise<Record<string, never>> {
  return apiFetch("/v1/auth/password/change", { method: "POST", body: input });
}

/** POST /v1/auth/password/forgot → 恒 200 {}（✅R2-3 防枚举；邮箱账号发重置码邮件，TTL 30min 单次） */
export function forgotPassword(input: {
  provider_uid: string;
}): Promise<Record<string, never>> {
  return apiFetch("/v1/auth/password/forgot", { method: "POST", body: input });
}

/** POST /v1/auth/password/reset → 200 {}（✅裁决 M5；token 由邮箱自助链或站主签发，TTL 30min 单次有效） */
export function resetPassword(input: {
  one_time_token: string;
  new_password: string;
}): Promise<Record<string, never>> {
  return apiFetch("/v1/auth/password/reset", { method: "POST", body: input });
}

/** GET /me/profile */
export function getProfile(): Promise<Profile> {
  return apiFetch<Profile>("/me/profile");
}
