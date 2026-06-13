/**
 * 认证表单 zod 规则（INTERACTION_SPEC §1.1/§1.2/§1.5/§1.6，与后端 D2/ValidationError 同源手写）。
 */
import { z } from "zod";

/** SECURITY_DESIGN：最小 10 / 最长 256，NIST 风格无复杂度规则 */
export const password = z
  .string()
  .min(10, "密码至少 10 个字符")
  .max(256, "密码最长 256 字符");

const EMAIL_RE = /^\S+@\S+\.\S+$/;

/**
 * ✅R3（SECURITY_DESIGN S11.1，裁决 2026-06-13「取消手机号登录」）：注册标识仅限邮箱——
 * 标识即找回通道，v0.2 只有邮件通道。前端 zod + 后端 Register ValidationError 双闸；
 * 登录侧不收紧（存量账号可登录）。
 */
export const providerUid = z
  .string()
  .trim()
  .max(254, "账号最长 254 字符")
  .refine((v) => EMAIL_RE.test(v), "邮箱格式不正确");

/** §1.1 注册 */
export const registerSchema = z
  .object({
    provider_uid: providerUid,
    credential: password,
    confirm: z.string(),
    email_verification_code: z
      .string()
      .trim()
      .regex(/^\d{6}$/, "请输入 6 位验证码"),
  })
  .refine((v) => v.confirm === v.credential, {
    path: ["confirm"],
    message: "两次输入不一致",
  });
export type RegisterForm = z.infer<typeof registerSchema>;

/** §1.2 登录：只查非空（不做长度/格式细校验——避免向探测者泄露密码策略） */
export const loginSchema = z.object({
  provider_uid: z.string().min(1, "请输入账号"),
  password: z.string().min(1, "请输入密码"),
});
export type LoginForm = z.infer<typeof loginSchema>;

/** §1.5 改密 */
export const changePasswordSchema = z
  .object({
    old_password: z.string().min(1, "请输入当前密码"),
    new_password: password,
    confirm: z.string(),
  })
  .refine((v) => v.confirm === v.new_password, {
    path: ["confirm"],
    message: "两次输入不一致",
  })
  .refine((v) => v.new_password !== v.old_password, {
    path: ["new_password"],
    message: "新密码不能与当前密码相同",
  });
export type ChangePasswordForm = z.infer<typeof changePasswordSchema>;

/** §1.6 第一步：请求重置码（✅R2-3，邮箱自助链；恒 200 防枚举） */
export const forgotSchema = z.object({
  provider_uid: z
    .string()
    .trim()
    .min(1, "请输入注册邮箱")
    .refine((v) => EMAIL_RE.test(v), "请输入有效邮箱"),
});
export type ForgotForm = z.infer<typeof forgotSchema>;

/** §1.6 第二步：重置码兑换（✅裁决 M5） */
export const resetSchema = z.object({
  one_time_token: z.string().trim().min(1, "请输入重置码"),
  new_password: password,
});
export type ResetForm = z.infer<typeof resetSchema>;
